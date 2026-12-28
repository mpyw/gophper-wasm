//go:build !arm64 && !amd64

package p126

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p125"
	"unsafe"
)

func Fn447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, X, Y, h, Z, z, aa, g, i, j, A, B, C int32
	var ab, p, ac, c, ad, D, ae, E, F, af, d, G, ag, k, ah, ai int32
	var H, aj, q, ak, al, am, r, an, I, ao, s, ap, J, K, aq, e int32
	var L, ar, l, as, at, N, au, t, av, aw, ax, u, n, ay, az, aA int32
	var aB, aC, aD, O, v, w, aE, x, y, aF, aG, P, aH, Q, R, aI int32
	var f, S, aJ, o, aK, aL, T, aM int32
	U = m.G0
	b = U - 16
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	W = Fn9560(m, V, 8580241, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = Fn9485(m, Y+1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = aa
	i = h
	j = 0
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch A {
	case 0:
		goto f
	default:
	case 10, 13:
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(A)
	B = 1
	g = g + B
	i = i + B
	goto d
b:
	m.G0 = b + 16
	return
a:
	return
c:
	Fn15598(m, x)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
i:
	if y != 0 {
		goto j
	}
	P = Fn14949(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q == 0 {
		goto k
	}
	f = Q
l:
	S = P
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+64))
	o = base.I32_rem_s(aJ+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = o
	aK = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if aK == o {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f+o<<2))) = S
	T = Fn14949(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if T != 0 {
		S = T
		goto m
	}
	goto b
p:
	if z == j {
		goto q
	}
	c = Fn16957(m, h, z-j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = Fn17006(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	n = Fn15014(m, r, u, u, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if n == 0 {
		O = -1
		goto t
	}
	az = Fn14583(m, 23328960, c+4, aw, ax, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn15645(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15016(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = az
t:
	v = r
	w = base.B2i32(0 < O)
e:
	Fn14205(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = v
	y = w
	goto c
f:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ab)
	goto p
g:
	C = 1
	g = g + C
	j = j + C
	goto d
q:
	p = 0
	Fn8924(m, p, 2, 9128722, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = p
	y = 0
	goto c
r:
	D = Fn14949(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if D != 0 {
		goto u
	}
v:
	q = 0
	Fn8924(m, q, 2, 9128736, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = q
	y = 0
	goto c
u:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if E == 0 {
		goto w
	}
	d = E
x:
	G = D
y:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+64))
	k = base.I32_rem_s(ag+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	ah = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ah == k {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = G
	H = Fn14949(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if H != 0 {
		G = H
		goto y
	}
	goto v
w:
	F = Fn9514(m, 1, 72)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	d = F
	goto x
z:
	ai = base.I32_rem_s(base.I32_extend8_s(k+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ai
	goto A
s:
	I = Fn14949(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if I == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if J == 0 {
		goto C
	}
	e = J
D:
	L = I
E:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+64))
	l = base.I32_rem_s(ar+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l
	as = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if as == l {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = L
	N = Fn14949(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if N != 0 {
		L = N
		goto E
	}
	t = 0
	Fn8924(m, t, 2, 8410176, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	v = 0
	w = t
	goto e
B:
	s = 0
	Fn8924(m, s, 2, 8410176, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	v = s
	w = 0
	goto e
C:
	K = Fn9514(m, 1, 72)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	e = K
	goto D
F:
	at = base.I32_rem_s(base.I32_extend8_s(l+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = at
	goto G
h:
	Fn9438(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	R = Fn9514(m, 1, 72)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	f = R
	goto l
n:
	aL = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aL
	goto o
}
func Fn844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, b, o, N, d, O, P, p, q, Q, e, f, R, S, r int32
	var s, T, g, t, h, u, v, w, U, V, x, W, y, X, i, z int32
	var A, Y, B, Z, aa, ab, C, ac, D, ad, ae, af, ag, ah, ai, aj int32
	var ak, E, al, am, an, F, ao, ap, G, aq, H, ar, as, I, at, au int32
	var av, aw, ax, ay, J, K, j, k, l, n, az int32
	_ = al
	c = 0
	L = m.G0
	b = L - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto g
	}
	d = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto h
	}
	p = 1
	q = Fn9542(m, d, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		J = d
		K = p
		goto e
	}
	e = q
i:
	f = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto j
	}
	r = 2
	s = Fn9542(m, f, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if s == 0 {
		J = f
		K = r
		goto e
	}
	g = s
k:
	t = 25531780
	if o == 2 {
		i = t
		goto b
	}
	h = l0 + 80
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if u != 4 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	y = x
m:
	if 0 <= y {
		i = b + 332
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 3, 8958312, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	m.G0 = b + 336
	return
c:
	Fn9525(m, n, k, 0, l, j)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
g:
	Fn9524(m, 2, 3)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		j = c
		k = c
		l = 0
		n = 1
		goto c
	}
a:
	return
e:
	j = J
	k = K
	l = 4
	n = 9
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	e = P
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
	goto k
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 48
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = e + 16
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = 0
	Z = Fn905(m, b+328, A, A+Y, B, B, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto n
	}
	C = g + 16
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = 0
	ad = Fn905(m, b+324, C, C+ac, D, D, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ai = Fn882(m, ag, ah, b+320, b+316, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+320))
	F = Fn896(m, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ap = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ap&64 != 0 {
		goto q
	}
	G = 262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	aq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	H = Fn896(m, aq, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	as = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if as&64 != 0 {
		goto s
	}
	I = 262
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	at = Fn11258(m, b+32, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
d:
	Fn890(m, b+328)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn890(m, b+324)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn890(m, b+320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn890(m, b+316)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[1])) = 0
	goto f
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+332))
	y = W
	goto m
l:
	v = 1
	if u == v {
		goto v
	}
	w = 3
	U = Fn9548(m, h, b+332, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto u
	}
	j = h
	k = w
	l = v
	n = 9
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	i = t
	goto b
n:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
o:
	Fn9533(m, 2, 8922241, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
p:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	E = 0
	al = Fn10001(m, ak, E, 8632827, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
q:
	G = 6
	goto r
s:
	I = 6
	goto t
}
func Fn904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, c, C, ai, D, aj, ak, al, E, am, k, l, F, G, H int32
	var g, an, n, ao, ap, aq, I, ar, o, as, J, p, at, q, au, K int32
	var h, av, aw, ax, r, s, ay, az, t, aA, aB, aC, aD, aE, e, aF int32
	var aG, f, aH, L, aI, u, v, N, O, P, Q, R, S, w, aJ, T int32
	var x, aK, aL, aM, U, y, d, aN, i, aO, aP, aQ, aR, aS, aT, V int32
	var aU, aV, W, aW, aX, aY, j, aZ, a0, a1, X, Y, Z, a2, z, A int32
	var aa, B, ab, ac, ad, ae, af, ag, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb int32
	_, _, _ = aK, aQ, a6
	ah = m.G0
	b = ah - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = base.B2i32(C == 1)
	if C == 1 {
		goto b
	}
	D = 1
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	if c == aj {
		g = D
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = ak + al
	if E == 0 {
		g = D
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = am
	l = E - 1
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = base.B2i32(F == 0)
	if F != 0 {
		g = G
		goto c
	}
	H = 1
	if l != 0 {
		k = k + H
		l = l - H
		goto f
	}
	g = G
c:
	if g != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = Fn876(m, c, ap, aq, 1)
	a = m.M
	if I == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = p
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = at + 1
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = au + 1
	K = 1
	h = Fn888(m, K, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = 5
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(ax)
	if uint32(J) < uint32(l1) {
		goto i
	}
	r = J
j:
	if I == -1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = t
	aA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aA + 1
	Fn893(m, b+12, 10)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn893(m, b+8, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn899(m, aE, h, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn890(m, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L != 0 {
		goto l
	}
	w = f
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aJ != 0 {
		goto n
	}
	T = w
o:
	x = T
d:
	aK = Fn897(m, aH, x, b+12, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn890(m, b+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = 3
p:
	y = r + 1
	d = U
e:
	Fn890(m, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = Fn881(m, aP, i, b+12, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = Fn875(m, aS, aT, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn890(m, b+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	W = Fn899(m, V, h, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn890(m, b+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = Fn906(m, W, aY, d+1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn890(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(d) < uint32(X) {
		goto q
	}
	Y = X
r:
	Z = a1 + Y
	if Z != 0 {
		goto s
	}
	ae = 1
t:
	if ae == 0 {
		goto e
	}
	if uint32(d) < uint32(y) {
		goto u
	}
	Fn890(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	a6 = Fn881(m, a4, a5, l0, r)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn890(m, b+12)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn890(m, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn890(m, b+4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn890(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return ai ^ 1
g:
	Fn890(m, l0)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = ao + 1
		goto b
	}
a:
	return 0
h:
	Fn890(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = as + 1
	goto b
i:
	r = l1
	goto j
k:
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = az
	goto p
l:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = f
	v = aI
	N = L
v:
	if 214748364 < u {
		x = f
		goto d
	}
	O = u * 10
	P = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if P^2147483647 < O {
		x = f
		goto d
	}
	Q = 1
	R = O + P
	S = N - Q
	if S != 0 {
		u = R
		v = v + Q
		N = S
		goto v
	}
	w = R
	goto m
n:
	T = 0 - w
	goto o
q:
	Y = d
	goto r
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = a2
	A = Z
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aa == 0 {
		goto x
	}
	ac = 1
	ad = base.B2i32(A == ac) & base.B2i32(aa == ac)
y:
	ae = ad
	goto t
x:
	B = 1
	ab = A - B
	if ab != 0 {
		z = z + B
		A = ab
		goto w
	}
	ad = B
	goto y
u:
	af = d * 3
	if uint32(af) < uint32(y) {
		goto z
	}
	ag = y
A:
	d = ag
	goto e
z:
	ag = af
	goto A
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bv, ai, aj, H, ak, al, I, l, J, am, K, an, L, c, e, N int32
	var ao, w, bw, ap, O, x, bx, y, z, aq, A, r, by, ar, P, as int32
	var at, n, b, d, au, av, aw, Q, bz, bA, B, bB, ax, R, C, bC int32
	var ay, az, aA, S, s, aB, T, U, aC, bD, bE, V, aD, aE, aF, aG int32
	var aH, f, g, bF, o, bG, aI, bH, bI, aJ, bJ, bK, aK, bL, bM, aL int32
	var bN, bO, aM, bP, bQ, aN, bR, bS, aO, bT, bU, aP, aQ, t, W, D int32
	var bV, aR, aS, aT, E, u, aU, X, Y, aV, bW, bX, Z, aW, aX, aY int32
	var aa, aZ, h, i, bY, p, bZ, a0, b0, b1, a1, b2, b3, a2, b4, b5 int32
	var a3, b6, b7, a4, b8, b9, a5, ca, cb, a6, cc, cd, a7, a8, a9, F int32
	var ab, G, ce, ba, bb, bc, ac, v, bd, ad, ae, be, cf, cg, af, bf int32
	var bg, bh, bi, bj, j, k, ch, q, ci, bk, cj, ck, bl, cl, cm, bm int32
	var cn, co, bn, cp, cq, bo, cr, cs, bp, ct, cu, bq, cv, cw, br, bs int32
	var ag, cx, bt, ah, cy, bu int32
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bv - 43 {
	case 0, 2:
		goto h
	default:
		ai = l1
	}
i:
	aj = ai - 1
	H = aj
	ak = aj
j:
	al = 1
	I = ak + al
	l = H + al
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if J == 48 {
		H = l
		ak = I
		goto j
	}
	if uint32((J-48)&255) <= 9 {
		goto k
	}
	L = J
	c = l
l:
	if base.B2i32(L&255 != 46)&base.B2i32(l2 != c) != 0 {
		goto c
	}
	if L&255 == 46 {
		goto m
	}
	if l4 != 0 {
		goto n
	}
o:
	as = 0
	at = 0
p:
	n = 0
	b = as
	d = at
a:
	if I != n+c {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cx + bt
	return bt
h:
	ai = l1 + 1
	goto i
k:
	am = l
r:
	K = am + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((an-48)&255) < 10 {
		am = K
		goto r
	}
	L = an
	c = K
	goto l
d:
	return bu
c:
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cy + 1
	bu = 0
	goto d
m:
	e = c + 1
	if l2 != e {
		goto s
	}
	O = 0
	if l4 == O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	n = O
	b = e
	d = e
	goto a
b:
	z = y - 1
	aq = y + c
	if l5 != 0 {
		goto u
	}
	if uint32(z) <= uint32(l3) {
		goto v
	}
	A = l3 - z + y
	if l3 == 0 {
		goto w
	}
	if 2 <= A {
		goto x
	}
y:
	if 0 < A {
		goto z
	}
	P = A
A:
	n = P - 1
	b = P + c
	d = e
	goto a
B:
	x = w
C:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c-1+x))))
	if bx == 48 {
		goto D
	}
	y = x
	goto b
s:
	N = 0
E:
	ao = 1
	w = N + ao
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+N+ao))))
	if uint32((bw-48)&255) < 10 {
		N = w
		goto E
	}
	if w+c != l2 {
		goto c
	}
	if l4 != 0 {
		goto F
	}
G:
	ap = 1
	if uint32(w) < 2 {
		y = ap
		goto b
	}
	goto B
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = w - 1
	goto G
t:
	n = O
	b = e
	d = e
	goto a
D:
	if base.B2i32(x < 3) == 0 {
		x = x - 1
		goto C
	}
	y = ap
	goto b
u:
	n = z
	b = aq
	d = e
	goto a
v:
	n = z
	b = aq
	d = e
	goto a
w:
	as = c + A
	at = e
	goto p
H:
	n = r
	b = c + (r + 1)
	d = e
	goto a
x:
	r = l3
I:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r+c))))
	if by != 48 {
		goto H
	}
	ar = 1
	if 2 < r+ar {
		r = r - ar
		goto I
	}
	goto y
z:
	P = 1
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto o
q:
	au = 1
	av = c - I
	if l == c {
		goto J
	}
	aw = av
K:
	Q = Fn889(m, aw, n)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = base.B2i32(bA == 45)
	B = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if l == c {
		goto M
	}
	t = l + av
	if uint32(H+5) <= uint32(t) {
		goto N
	}
	E = B
	u = l
O:
	if uint32(t) <= uint32(u) {
		F = E
		goto e
	}
	aU = (t - u) & 7
	if aU == 0 {
		goto P
	}
	X = E
	Y = u
	aV = aU
Q:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bX = bW ^ 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bX)
	Z = 1
	aW = Y + Z
	aX = X + Z
	aY = aV - Z
	if aY != 0 {
		X = aX
		Y = aW
		aV = aY
		goto Q
	}
	aa = aX
	aZ = aW
R:
	if 4294967288 < uint32(u-t) {
		F = aa
		goto e
	}
	h = aa
	i = aZ
S:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = 48
	bZ = bY ^ p
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bZ)
	a0 = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a0))))
	b1 = b0 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a0))) = uint8(b1)
	a1 = 2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a1))))
	b3 = b2 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a1))) = uint8(b3)
	a2 = 3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a2))))
	b5 = b4 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a2))) = uint8(b5)
	a3 = 4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a3))))
	b7 = b6 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a3))) = uint8(b7)
	a4 = 5
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a4))))
	b9 = b8 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a4))) = uint8(b9)
	a5 = 6
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i+a5))))
	cb = ca ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a5))) = uint8(cb)
	a6 = 7
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i+a6))))
	cd = cc ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a6))) = uint8(cd)
	a7 = 8
	a8 = h + a7
	a9 = i + a7
	if a9 != t {
		h = a8
		i = a9
		goto S
	}
	F = a8
e:
	if n == 0 {
		bu = au
		goto d
	}
	if uint32(d+4) <= uint32(b) {
		goto T
	}
	ac = F
	v = d
U:
	if uint32(b) <= uint32(v) {
		goto f
	}
	bd = (b - v) & 7
	if bd == 0 {
		goto V
	}
	ad = ac
	ae = v
	be = bd
W:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cg = cf ^ 48
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cg)
	af = 1
	bf = ae + af
	bg = ad + af
	bh = be - af
	if bh != 0 {
		ad = bg
		ae = bf
		be = bh
		goto W
	}
	bi = bg
	bj = bf
X:
	if 4294967288 < uint32(v-b) {
		goto f
	}
	j = bi
	k = bj
Y:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q = 48
	ci = ch ^ q
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ci)
	bk = 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k+bk))))
	ck = cj ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bk))) = uint8(ck)
	bl = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k+bl))))
	cm = cl ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bl))) = uint8(cm)
	bm = 3
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(k+bm))))
	co = cn ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(co)
	bn = 4
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k+bn))))
	cq = cp ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(cq)
	bo = 5
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k+bo))))
	cs = cr ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bo))) = uint8(cs)
	bp = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k+bp))))
	cu = ct ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bp))) = uint8(cu)
	bq = 7
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(k+bq))))
	cw = cv ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bq))) = uint8(cw)
	br = 8
	bs = k + br
	if bs != b {
		j = j + br
		k = bs
		goto Y
	}
f:
	return 1
J:
	aw = au
	goto K
L:
	return 0
M:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bB)
	ax = B + 1
	if uint32(d+4) <= uint32(b) {
		goto Z
	}
	S = ax
	s = d
aa:
	if uint32(b) <= uint32(s) {
		goto g
	}
	aB = (b - s) & 7
	if aB == 0 {
		goto ab
	}
	T = S
	U = s
	aC = aB
ac:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bE = bD ^ 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bE)
	V = 1
	aD = U + V
	aE = T + V
	aF = aC - V
	if aF != 0 {
		T = aE
		U = aD
		aC = aF
		goto ac
	}
	aG = aE
	aH = aD
ad:
	if 4294967288 < uint32(s-b) {
		goto g
	}
	f = aG
	g = aH
ae:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = 48
	bG = bF ^ o
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bG)
	aI = 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g+aI))))
	bI = bH ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aI))) = uint8(bI)
	aJ = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+aJ))))
	bK = bJ ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aJ))) = uint8(bK)
	aK = 3
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g+aK))))
	bM = bL ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aK))) = uint8(bM)
	aL = 4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g+aL))))
	bO = bN ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aL))) = uint8(bO)
	aM = 5
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g+aM))))
	bQ = bP ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aM))) = uint8(bQ)
	aN = 6
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+aN))))
	bS = bR ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aN))) = uint8(bS)
	aO = 7
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+aO))))
	bU = bT ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aO))) = uint8(bU)
	aP = 8
	aQ = g + aP
	if aQ != b {
		f = f + aP
		g = aQ
		goto ae
	}
g:
	return 1
Z:
	R = ax
	C = d
af:
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bC ^ 808464432
	ay = 4
	az = C + ay
	aA = R + ay
	if uint32(C+8) <= uint32(b) {
		R = aA
		C = az
		goto af
	}
	S = aA
	s = az
	goto aa
ab:
	aG = S
	aH = s
	goto ad
N:
	W = B
	D = l
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bV ^ 808464432
	aR = 4
	aS = D + aR
	aT = W + aR
	if uint32(D+8) <= uint32(t) {
		W = aT
		D = aS
		goto ag
	}
	E = aT
	u = aS
	goto O
P:
	aa = E
	aZ = u
	goto R
T:
	ab = F
	G = d
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce ^ 808464432
	ba = 4
	bb = G + ba
	bc = ab + ba
	if uint32(G+8) <= uint32(b) {
		ab = bc
		G = bb
		goto ah
	}
	ac = bc
	v = bb
	goto U
V:
	bi = ac
	bj = v
	goto X
}
func Fn1776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, f, p, t, q, u, i, v, w, x, Q, R, y, z, j int32
	var S, T, A, B, U, V, W, C, k, c, X, Y, D, E, F, Z int32
	var g, aa, ab, ac, ad, ae, af, ag, ah, G, H, l, ai, I, aj, J int32
	var ak, al, am, an, K, L, ao, ap, aq, ar, N, h, as, at, au, av int32
	var n, r, O, P, s, aw, ax, ay, az, aA, aB, e int32
	var aC, o, aD, aE int64
	_ = aA
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if p&128 != 0 {
		goto j
	}
	if l5 == 0 {
		h = f
		goto g
	}
	if p&256 == 0 {
		goto k
	}
	h = f
g:
	as = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	at = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	Fn1732(m, l2, -1, 0, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	O = h
	P = h
l:
	s = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aw&1 == s {
		e = s
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+152))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+168))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+152))
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = l5
	*(*int32)(unsafe.Add(a, uint32(d+-36))) = P
	*(*int32)(unsafe.Add(a, uint32(d+-40))) = ay
	*(*int64)(unsafe.Add(a, uint32(d+-48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = Fn27900(m, az, 9326335, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = s
b:
	m.G0 = b - -64
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	O = n
	P = r
	goto l
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = av + f
	r = f
	goto d
j:
	t = 0
	q = t - f
	if p&6 != 0 {
		goto m
	}
	u = t
n:
	if u != 0 {
		h = q
		goto g
	}
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if v != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q == -1 {
		l = 0
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if R&61440 != 32768 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	if uint32(y) < uint32(z) {
		goto p
	}
	j = z
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = j
	if j == 0 {
		goto r
	}
	B = Fn9485(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = B
	if B == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	C = V - W
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = C
	k = 0
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	X = base.B2i32(c < k)
	if c < k {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	if Y <= c {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if D == 0 {
		goto s
	}
	E = D + c*20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 0 <= F {
		g = F
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if Z != 1 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 8
	o = -1
f:
	if o != -1 {
		goto t
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Fn9438(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = 0
h:
	G = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = G
	H = G
v:
	l = H
e:
	if l == -1 {
		e = i
		goto b
	}
	if l4 != 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aj == -1 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if uint32(L) < uint32(I) {
		e = i
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Fn1732(m, l2, -1, 0, ao, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = aq - ar
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	n = N
	r = q
	goto d
m:
	u = l5
	goto n
o:
	w = -1
	if v == w {
		goto y
	}
	x = 0
z:
	l = x
	goto e
y:
	x = w
	goto z
p:
	j = y
	goto q
r:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Fn9438(m, S)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		A = 0
		*(*int32)(unsafe.Add(a, uint32(l3)+164)) = A
		l = A
		goto e
	}
a:
	return 0
c:
	aa = Fn12000(m, g)
	a = m.M
	if aa != 0 {
		goto A
	}
	aC = Fn27710(m, g, base.I64_extend_i32_s(C), k)
	a = m.M
	o = aC
	goto f
i:
	if X == 0 {
		g = c
		goto c
	}
	o = -1
	goto f
s:
	g = c
	goto c
A:
	*(*int32)(unsafe.Add(a, _consts[8])) = 70
	o = -1
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	ae = Fn12017(m, ab, ac, ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if ae == af {
		H = k
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	Fn1746(m, l0, 8431929, d+-16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = i
	goto b
x:
	J = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	if uint32(J) < uint32(I) {
		e = i
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	Fn1732(m, l2, -1, 0, ak, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = am - an
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	n = K
	r = q
	goto d
}
func Fn2310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, K, b, L, N, O, P, c, Q, R, S, T, U, s, V, W int32
	var X, Y, Z, i, t, j, u, aa, v, w, x, ab, ac, d, ad, ae int32
	var af, y, z, A, ag, e, ah, g, p, k, ai, aj, ak, al, am, an int32
	var ao, ap, f, B, C, q, h, aq, l, ar, D, as, at, E, au, av int32
	var F, aw, ax, r, G, H, n, ay, az, I, J, aA, aB int32
	_ = Y
	o = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	N = Fn9560(m, L, 8744565, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn11251(m, 25536168, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if S&1 == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if T&1 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s != 0 {
		goto h
	}
i:
	Fn9533(m, 3, 8898213, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	Fn9533(m, 1, 8696607, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
c:
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = Fn9569(m, l1, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if j != 0 {
		goto j
	}
	ab = Fn9493(m, 1, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = ab
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[ae].(func(*base.Module, int32, int32))(m, d, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i-12))) = d
	*(*int32)(unsafe.Add(a, uint32(i-16))) = c
	y = i - 4
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = A
	if A&1 == z {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = Fn9485(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if g != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if uint32(g) < uint32(k) {
		goto n
	}
	if k == 0 {
		f = g
		goto d
	}
	base.MemoryCopy(m, e, p+16, k)
	f = g
d:
	if f == 0 {
		goto e
	}
	B = f & 3
	C = 0
	if 4 <= uint32(f) {
		goto o
	}
	G = C
p:
	H = B
	n = G + e
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	az = ay ^ 54
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(az)
	I = 1
	J = H - I
	if J != 0 {
		H = J
		n = n + I
		goto q
	}
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[aA].(func(*base.Module, int32, int32, int32))(m, d, e, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	goto b
g:
	Fn9533(m, 1, 8898254, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
h:
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if V != 0 {
		goto c
	}
	goto i
j:
	u = Fn9493(m, 1, j+t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = 1
	w = j - u&(j-v)
	x = u + w
	*(*uint8)(unsafe.Add(a, uint32(x-v))) = uint8(w)
	d = x
	goto k
l:
	base.MemoryFill(m, e, int32(0), g)
	goto m
n:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, d, p+16, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[ak].(func(*base.Module, int32, int32))(m, e, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[an].(func(*base.Module, int32, int32))(m, d, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = ap
	goto d
o:
	q = C
r:
	h = q + e
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = 54
	ar = aq ^ l
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ar)
	D = h + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = as ^ l
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	E = h + 2
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	av = au ^ l
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(av)
	F = h + 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ax = aw ^ l
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ax)
	r = q + 4
	if f&-4 != r {
		q = r
		goto r
	}
	if B == 0 {
		goto e
	}
	G = r
	goto p
}
func Fn2652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, H, b, I, n, J, g, K, L, o, N, O, h, P, Q, p int32
	var R, S, i, T, U, q, V, W, j, r, X, Y, Z, aa, k, ab int32
	var ac, s, ad, ae, l, t, u, v, af, w, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, x, aq, ar, as, at, au, av, aw, ax, ay, c, y int32
	var z, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, d, e, A, B, C int32
	var D, E, F, G, aJ int32
	_ = aD
	f = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn2371(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-7) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 4 {
		goto i
	}
	o = 1
	N = Fn9548(m, g, b+28, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = g
		e = o
		goto b
	}
j:
	h = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto k
	}
	p = 2
	R = Fn9548(m, h, b+24, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = h
		e = p
		goto b
	}
l:
	i = l0 + 80
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if T == 4 {
		goto m
	}
	q = 3
	V = Fn9548(m, i, b+20, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = i
		e = q
		goto b
	}
n:
	j = l0 + 96
	r = 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if X == r {
		goto o
	}
	Z = Fn9548(m, j, b+16, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = j
		e = r
		goto b
	}
p:
	k = l0 + 112
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ab == 4 {
		goto q
	}
	s = 5
	ad = Fn9548(m, k, b+12, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = k
		e = s
		goto b
	}
r:
	if n != 5 {
		goto s
	}
t:
	v = Fn25405(m, 256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if v != 0 {
		goto u
	}
	c = 0
c:
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = Fn2649(m, c, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = y
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(z)
	if c == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.T0[aH].(func(*base.Module, int32))(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
a:
	return
e:
	Fn9525(m, G, E, 0, F, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
h:
	Fn9524(m, 5, 6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	D = f
	E = f
	F = 0
	G = 1
	goto e
f:
	D = A
	E = B
	F = C
	G = 9
	goto e
b:
	A = d
	B = e
	C = 0
	goto f
i:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	goto r
g:
	x = Fn25405(m, 256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if x == 0 {
		c = 0
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = Fn23252(m, x, ar, as, at, au, av, aw, b+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = ax
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	goto g
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = Fn23251(m, v, ai, aj, ak, al, am, b+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto c
x:
	w = 6
	ag = Fn9548(m, l, b+8, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto g
	}
	A = l
	B = w
	C = u
	goto f
s:
	l = l0 + 128
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if t == 4 {
		goto w
	}
	u = 1
	if t != u {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto t
v:
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = Fn9569(m, l1, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(z)
	*(*int32)(unsafe.Add(a, _consts[10])) = y
	*(*int32)(unsafe.Add(a, uint32(aF-8))) = c
	goto d
}
func Fn2659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, b, A, B, C, D, n, o, E, F, G, g, p, H, q int32
	var I, r, J, s, K, L, d, N, O, P, Q, t, h, i, u, R int32
	var j, S, v, w, T, k, U, e, V, c, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, l, at, au, av, aw, ax, ay, az, x, aA, y, aB, aC int32
	_, _, _ = N, aw, aB
	f = 0
	z = m.G0
	b = z - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	Fn2371(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b+n))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	if C == 8 {
		goto e
	}
	o = 0
f:
	E = Fn9561(m, B, o, 8533135, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	p = g - 16
	Fn2371(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = g - 8
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I == 0 {
		goto g
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24307284
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = g - 12
	N = Fn2390(m, b+32, K, L, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[14])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Q {
		goto h
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	h = base.I32_extend16_s(t)
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t&17 != 0 {
		j = f
		goto d
	}
	if h&2 != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h < 0 {
		goto j
	}
	v = h >> 5
k:
	w = 0
	T = m.G0
	k = T + -64
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= w {
		goto l
	}
m:
	m.G0 = k - -64
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[14])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az <= 0 {
		goto n
	}
	x = 8785287
o:
	Fn2379(m, p, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	y = s
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	aB = Fn26647(m, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	return
a:
	return
e:
	o = l0 + n
	goto f
g:
	r = 0
	Fn11869(m, r, 8597536, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
n:
	y = 3
	goto p
h:
	x = 9173186
	goto o
i:
	j = b + 38
	goto d
j:
	v = S
	goto k
l:
	e = Fn26634(m, k, j, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i != 0 {
		goto q
	}
	l = w
r:
	if u == 6 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
b:
	aw = Fn26647(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto m
q:
	c = Fn12103(m, i, 23915624, 23892336, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != 0 {
		goto t
	}
	ar = Fn12103(m, i, 23915624, 23933360, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = ar
	goto r
t:
	switch u {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	goto b
z:
	am = Fn26680(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+124))
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, c, am, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
y:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+220))
	m.T0[ak].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
x:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+192))
	m.T0[ah].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+184))
	m.T0[ae].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+188))
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
u:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+180))
	m.T0[Y].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+188))
	m.T0[au].(func(*base.Module, int32, int32, int32))(m, l, e, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2684(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, b, r, s, e, t, u, v, w, x, y, z, A, B, f int32
	var C, g, h, D, E, F, i, G, H, j, I, k, J, K, L, N int32
	var l, O, P, n, Q, d, o, R, S, T, U, p, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _ = w, R
	c = 0
	q = m.G0
	b = q - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 252
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 236
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 228
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	if s == 8 {
		goto g
	}
	e = c
h:
	t = Fn9561(m, r, e, 8999500, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if 157 <= uint32(v) {
		goto i
	}
	f = b + 144
	base.MemoryFill(m, f, int32(0), int32(80))
	Fn2680(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if h == 0 {
		goto d
	}
	Fn2363(m, b+248, b+244, g, h, b+144|4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if E <= 0 {
		goto e
	}
	Fn2376(m, 1, 9172919)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 256
	return
g:
	e = l0 + 16
	goto h
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	w = Fn11843(m, b+144, 0, 8517996, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn2376(m, 1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if G != 0 {
		goto j
	}
	j = Fn2382(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j
	k = j
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+248))
	K = *(*int32)(unsafe.Add(a, uint32(b)+244))
	L = Fn24970(m, J, K, k, b+72, b+144|4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	l = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if l == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if O == 0 {
		goto f
	}
	Fn9438(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if 0 < n {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2683(m, b+144, ae, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2681(m, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i
	goto e
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+232))
	k = H
	goto k
l:
	if n == 65799 {
		goto m
	}
	Fn2379(m, 0, 8923575)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn23931(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn2381(m, b+60, b+72)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d != 0 {
		goto o
	}
	o = 8589145
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	R = Fn11843(m, b+68, 0, 9232614, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	p = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, _consts[14])) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn2379(m, 0, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9438(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto n
o:
	o = d + 16
	goto p
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, R, d, S, p, T, U, V, A, W, q, X, Y, i, B, Z int32
	var aa, r, ab, s, ac, ad, ae, af, ag, C, ah, ai, aj, t, u, ak int32
	var D, j, E, F, al, G, e, H, I, g, k, J, K, v, L, N int32
	var l, h, O, w, am, an, x, ao, ap, aq, P, ar, as, Q, at, au int32
	var av, c, f, y, aw, ax, ay, n, az, aA, aB, b int32
	var z float64
	o = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto k
	}
	t = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	u = 12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ak != 45 {
		b = u
		goto a
	}
	if uint32(t) < uint32(l3) {
		goto l
	}
	Fn3067(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	x = Fn3066(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if x == 0 {
		goto m
	}
	P = 1
	ar = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if ar != 10 {
		c = x
		f = P
		goto c
	}
	Fn3067(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	Q = Fn3066(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if Q != 0 {
		c = Q
		f = P
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	b = av
a:
	m.G0 = d + 16
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	b = o
	goto a
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	b = aB
	goto a
e:
	Fn3067(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	b = 0
	goto a
c:
	y = 12
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aw != 14 {
		b = y
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ax != 0 {
		b = y
		goto a
	}
	if f != 0 {
		goto o
	}
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_gt(z, float64(2.147483647e+09)) != 0 {
		n = 2147483647
		goto h
	}
	if base.F64_lt(z, float64(-2.147483648e+09)) != 0 {
		n = -2147483647
		goto h
	}
	n = base.I32_trunc_sat_f64_s(z)
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	if f != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0 - n
	goto e
k:
	Fn3067(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	p = Fn3066(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if p == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if A == 10 {
		goto q
	}
	i = p
	B = A
r:
	switch B - 12 {
	case 0:
		goto s
	default:
		goto d
	case 2:
		goto t
	}
b:
	return 0
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+52))
	b = V
	goto a
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	switch aa - 43 {
	case 0:
		goto u
	default:
		goto d
	case 2:
		r = 1
		goto i
	}
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if Z != 0 {
		c = i
		f = 0
		goto c
	}
	goto d
q:
	Fn3067(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	q = Fn3066(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if q == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+56))
	i = q
	B = Y
	goto r
i:
	Fn3067(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	s = Fn3066(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if s == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if af != 10 {
		c = s
		f = r
		goto c
	}
	Fn3067(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	C = Fn3066(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if C != 0 {
		c = C
		f = r
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	b = aj
	goto a
u:
	r = 2
	goto i
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	b = ae
	goto a
l:
	D = d + 12
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = j + (l3 - t)
	F = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch al - 43 {
	case 0:
		G = o
		goto j
	default:
		e = j
		H = o
	case 2:
		goto w
	}
x:
	if uint32(E) <= uint32(e) {
		l = e
		h = F
		goto f
	}
	I = E - e
	g = e
	k = F
	J = I
y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((K-58)&255) < 246 {
		l = g
		h = k
		goto f
	}
	v = k*10 + K - 48
	if v < 0 {
		goto z
	}
	L = 1
	N = J - L
	if N != 0 {
		g = g + L
		k = v
		J = N
		goto y
	}
	l = e + I
	h = v
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	O = 0
	if H != 0 {
		goto A
	}
	w = h
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O - w
	if w < 0 {
		b = u
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(l3) <= uint32(am) {
		goto e
	}
	b = u
	goto a
j:
	e = j + 1
	H = G
	goto x
w:
	G = 1
	goto j
z:
	l = g - 1
	h = k
	goto f
A:
	w = O - h
	goto B
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	b = aq
	goto a
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if ay != 0 {
		b = y
		goto a
	}
	goto g
	goto g
}
func Fn3316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, g, D, t, j, f, b, E, u, l, n, d, v, w, x, y int32
	var z, c, o, A, B, k, h, F, p, q, i, G, r, C, e int32
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	if uint32(l0) < uint32(l1) {
		goto f
	}
	j = l0
g:
	if j == l1 {
		e = j
		goto a
	}
	f = j
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if uint32(f) < uint32(l1) {
		goto i
	}
	l = f
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	n = l
k:
	if uint32(l1) <= uint32(n) {
		goto l
	}
	d = n
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = v - 9
	if 23 < uint32(w) {
		goto b
	}
	if int32(1)<<(uint(w)%32)&8388635 == 0 {
		goto b
	}
	x = d + 1
	if x != l1 {
		d = x
		goto m
	}
	return l1
a:
	return e
f:
	g = l0
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch D - 9 {
	case 0, 1, 3, 4, 23, 38:
		goto o
	default:
		f = g
		goto h
	case 53:
		goto p
	}
q:
	j = l1
	goto g
o:
	t = g + 1
	if t != l1 {
		g = t
		goto n
	}
	goto q
p:
	return g + 1
c:
	z = y + 1
	if uint32(l1) <= uint32(z) {
		goto r
	}
	c = z
s:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = o - 9
	if 23 < uint32(A) {
		goto d
	}
	if int32(1)<<(uint(A)%32)&8388635 == 0 {
		goto d
	}
	B = c + 1
	if B != l1 {
		c = B
		goto s
	}
	return l1
i:
	b = f
t:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch E - 9 {
	case 0, 1, 3, 4, 23:
		goto u
	default:
	case 38, 53:
		goto v
	case 52:
		goto w
	}
x:
	u = b + 1
	if u != l1 {
		b = u
		goto t
	}
	l = l1
	goto j
w:
	if f == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	y = b
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return b
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	n = b + 1
	goto k
l:
	return l1
b:
	if d == l1 {
		e = d
		goto a
	}
	if v != 61 {
		e = d
		goto a
	}
	y = d
	goto c
r:
	return l1
d:
	if c == l1 {
		e = c
		goto a
	}
	switch o - 34 {
	case 0, 5:
		goto y
	default:
	case 28:
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	q = c + 1
	if uint32(l1) <= uint32(q) {
		C = q
		goto z
	}
	i = q
A:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch G - 9 {
	case 0, 1, 3, 4, 23, 53:
		goto e
	default:
	}
	r = i + 1
	if uint32(r) < uint32(l1) {
		i = r
		goto A
	}
	C = r
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = C
	goto a
y:
	k = c + 1
	if k == l1 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	h = k
B:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o == F {
		goto C
	}
	p = h + 1
	if uint32(p) < uint32(l1) {
		h = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	return p
C:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	return h + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	return i
	goto e
}
func Fn3668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, c, l, r, e, s, n, o, h, p, j, k, E, t, F int32
	var G, u, i, g, v, w, x, H, I, y, J, f, K, L, N, O int32
	var P, Q, R, S, T, z, U, V, A, W, q, B, X, C, Y, b int32
	d = 0
	D = m.G0
	c = D - 544
	m.G0 = c
	if l1 == 22730240 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = v
	w = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if x != 0 {
		goto g
	}
	y = 8
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+12, c+540, c+16, y, c+y)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L == -1 {
		b = d
		goto a
	}
	if f == 1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N == -1 {
		b = d
		goto a
	}
	if f == 2 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O == -1 {
		b = d
		goto a
	}
	if f == 3 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P == -1 {
		b = d
		goto a
	}
	if f == 4 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q == -1 {
		b = d
		goto a
	}
	if f == 5 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if R == -1 {
		b = d
		goto a
	}
	if f == 6 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if S == -1 {
		b = d
		goto a
	}
	if f == 7 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if T == -1 {
		b = d
		goto a
	}
b:
	z = 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if U == 0 {
		b = z
		goto a
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+12, c+540, c+16, 128, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	if A == 0 {
		goto d
	}
	q = c + 16
	B = A
i:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X != -1 {
		goto j
	}
	b = 0
a:
	m.G0 = c + 544
	return b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&512 != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto l
	}
m:
	if l&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l | 512
	b = 1
	goto a
k:
	b = 1
	goto a
l:
	e = l0 + 16
	s = r
o:
	n = s - 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = base.I32_extend8_s(o)
	if 0 <= h {
		i = e
		g = n
		goto c
	}
	if uint32((h+11)&255) < 203 {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o&63)+uint32(_consts[15]))))
	if uint32(n) < uint32(p) {
		b = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if j&192 != 128 {
		b = d
		goto a
	}
	k = n - p
	switch p - 2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	if o&62 == 0 {
		b = d
		goto a
	}
	i = e + 1
	g = k
c:
	if g != 0 {
		e = i + 1
		s = g
		goto o
	}
	goto m
q:
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -65 < F {
		b = d
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < G {
		b = d
		goto a
	}
	if base.B2i32(j&48 == 0)&base.B2i32(h == -16) != 0 {
		b = d
		goto a
	}
	u = e + 3
	if h != -12 {
		i = u
		g = k
		goto c
	}
	if 143 < uint32(j) {
		b = d
		goto a
	}
	i = u
	g = k
	goto c
p:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -65 < E {
		b = d
		goto a
	}
	if base.B2i32(j&32 == 0)&base.B2i32(h == -32) != 0 {
		b = d
		goto a
	}
	t = e + 2
	if h != -19 {
		i = t
		g = k
		goto c
	}
	if uint32(j) <= 159 {
		i = t
		g = k
		goto c
	}
	b = d
	goto a
n:
	b = 1
	goto a
g:
	H = m.T0[x].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		b = H
		goto a
	}
e:
	return 0
r:
	b = z
	goto a
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if Y != 0 {
		goto h
	}
	goto r
j:
	C = B - 1
	if C != 0 {
		q = q + 4
		B = C
		goto i
	}
	goto d
	goto d
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, p, z, A, B, C, D, E, s, ad, ae, F, G, t, u int32
	var v, H, b, d, h, c, j, e, af, ag, w, q, r, I, J, K int32
	var L, N, O, x, ah, ai, P, Q, R, aj, ak, S, T, U, V, W int32
	var X, y, al, am, Y, Z, i, aa, an, ab, ao, ap, aq, f, g, ac int32
	var k, l int32
	n = l1 << 1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(o-p) < uint32(n) {
		goto e
	}
	t = p
	u = o
f:
	if l1 == 0 {
		k = t
		l = u
		goto b
	}
	v = l0
	H = l1
	b = t
	d = u
	h = n + 2
g:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(c) <= 969 {
		goto h
	}
	if uint32(c+-8192) <= 1602 {
		j = c<<2 + 22507040
		goto c
	}
	if uint32(c-12032) <= 1237 {
		j = c<<2 + 22498096
		goto c
	}
	if uint32(c-19712) <= 21157 {
		j = c<<2 + 22472336
		goto c
	}
	if 485 < uint32(c-65024) {
		goto i
	}
	j = c<<2 + 22375728
c:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto j
	}
i:
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3932(m, c, 2760, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	w = h - 4
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(w) <= uint32(q-r) {
		f = r
		g = q
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	J = 1
	K = q - I - 16
	L = int32(uint32(K) >> (uint(J) % 32))
	if uint32(w) < uint32(L) {
		goto l
	}
	N = w
m:
	O = N + K
	x = Fn9502(m, I, J, O, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if x == 0 {
		k = r
		l = q
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	P = 16
	Q = x + P
	f = Q + (r - ai) - P
	g = Q + O
a:
	ac = H - 1
	if ac != 0 {
		v = v + 4
		H = ac
		b = f
		d = g
		h = h - 2
		goto g
	}
	k = f
	l = g
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	A = 1
	B = o - z - 16
	C = int32(uint32(B) >> (uint(A) % 32))
	if uint32(n) < uint32(C) {
		goto n
	}
	D = n
o:
	E = D + B
	s = Fn9502(m, z, A, E, 17)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	if s == 0 {
		k = p
		l = o
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = s
	F = 16
	G = s + F
	t = G + (p - ae) - F
	u = G + E
	goto f
n:
	D = C
	goto o
d:
	return
j:
	if uint32(e) <= 131071 {
		goto p
	}
	if uint32(d-b) < uint32(h) {
		goto q
	}
	i = b
	aa = d
r:
	an = 142
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(an)
	ab = 128
	ao = e | ab
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(ao)
	ap = int32(uint32(e)>>16) - 96
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(ap)
	aq = int32(uint32(e)>>8) | ab
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aq)
	f = i + 4
	g = aa
	goto a
h:
	j = c<<2 + 22535920
	goto c
k:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(af)
	f = b + 1
	g = d
	goto a
l:
	N = L
	goto m
p:
	if !(uint32(e) <= 127) {
		R = 128
		aj = e | R
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aj)
		ak = int32(uint32(e)>>8) | R
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ak)
		f = b + 2
		g = d
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	f = b + 1
	g = d
	goto a
q:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = d - S - 16
	V = int32(uint32(U) >> (uint(T) % 32))
	if uint32(h) < uint32(V) {
		goto s
	}
	W = h
t:
	X = W + U
	y = Fn9502(m, S, T, X, 17)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if y == 0 {
		k = b
		l = d
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = y
	Y = 16
	Z = y + Y
	i = Z + (b - am) - Y
	aa = Z + X
	goto r
s:
	W = V
	goto t
}
func Fn4212(m *base.Module, l0 int32) {
	a := m.M
	var o, g, F, G, H, I, J, b, K, L, N, O, P, Q, R, p int32
	var S, q, e, T, r, U, V, h, W, X, s, Y, i, t, u, c int32
	var d, Z, aa, ab, ac, ad, v, ae, af, ag, w, f, x, y, z, j int32
	var ah, ai, A, aj, B, ak, al, am, k, C, an, ao, l, D, n, E int32
	var ap, aq, ar int32
	_, _, _ = V, Z, ao
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g | 16
	if g&8 != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto f
	}
	if g&4 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b) < 9 {
		goto b
	}
	t = 0 - i
	if uint32(int32(uint32(t)>>2)) <= uint32(b) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = t
h:
	if uint32(b) < uint32(int32(uint32(c)>>2)) {
		c = int32(uint32(c) >> 1)
		goto h
	}
	d = c << 2
	Z = 25544004
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + aa
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = ab + (d+b*24+4)&-8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - c
	if d != 0 {
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = ad * 24
	if v != 0 {
		goto k
	}
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if af&64 == 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w == 0 {
		goto c
	}
	f = 8
	x = 0
	y = w
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = z + f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah != 0 {
		goto p
	}
	k = y
q:
	C = x + 1
	if uint32(C) < uint32(k) {
		f = f + 24
		x = C
		y = k
		goto o
	}
c:
	return
e:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+264)))
	if G != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 22752100 - J<<2
		return
	}
	H = *(*int32)(unsafe.Add(a, _consts[17]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H - I<<2 + 100
	return
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9438(m, K+L<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+264)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q | 8
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	if P != 0 {
		goto r
	}
	p = R + 108
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	return
a:
	return
r:
	p = 22752108
	goto s
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = S << 2
	e = b<<4 - q
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = T + q
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U&64 != 0 {
		goto t
	}
	W = Fn4225(m, r, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = W
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s - Y<<2
	return
t:
	V = 25544004
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = h + (e+7)&-8
	if e != 0 {
		goto v
	}
w:
	s = h
	goto u
v:
	base.MemoryCopy(m, h, r, e)
	goto w
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = 25544004
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	D = i << 2
	n = b*24 - D
	*(*int32)(unsafe.Add(a, _consts[18])) = l + (n+4)&-8
	E = D + an
	if n != 0 {
		goto x
	}
y:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&64 == 0 {
		goto z
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l - ar<<2
	goto c
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, ac-d, int32(255), d)
	goto j
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, ae, u, v)
	goto l
m:
	Fn9438(m, u+i<<2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 8
	aj = *(*int32)(unsafe.Add(a, uint32(j+A)))
	B = (ai | aj) << 2
	ak = *(*int32)(unsafe.Add(a, uint32(z+B)))
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(al+B))) = f - A
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = am
	goto q
x:
	base.MemoryCopy(m, l, E, n)
	goto y
z:
	Fn9438(m, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4236(m *base.Module, l0 int32) {
	a := m.M
	var b float64
	var c, d, e, f int32
	b = *(*float64)(unsafe.Add(a, _consts[19]))
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, _consts[21]))
	if base.F64_le(b, base.F64_div(base.F64_convert_i32_u(d), base.F64_convert_i32_s(e))) != 0 {
		goto a
	}
b:
	return
a:
	Fn4237(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
	return
}
func Fn4738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, ah, ai, C, D, aj, E, ak, al, am, an, F, G, H int32
	var ao, ap, aq, ar, as, at, I, n, J, o, p, au, K, av, d, L int32
	var N, O, P, q, e, r, f, s, aw, ax, t, Q, R, S, i, j int32
	var ay, az, aA, T, c, aB, g, u, aC, U, v, w, x, V, W, X int32
	var y, Y, z, aD, aE, Z, aF, aG, A, aH, aI, aJ, aK, aL, aa, aM int32
	var k, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, l, aX, aY, aZ, a0 int32
	var ab, a1, B, ac, a2, a3, h, ad, a4, ae, a5 int32
	_, _, _, _, _, _, _ = ak, ao, as, aI, aQ, aV, a3
	af = m.G0
	b = af - 96
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 88
	ah = Fn9560(m, ag, 9066092, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto j
	}
	am = Fn4810(m, C+16, D, 0, 8, b+84, b+92)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, _consts[22]))
	if I != 0 {
		d = I
		goto d
	}
	n = 0
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	if J == n {
		d = n
		goto d
	}
	o = J
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		goto m
	}
n:
	K = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if K != 0 {
		o = K
		goto l
	}
	d = n
d:
	if d == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(L) < 7 {
		goto c
	}
	N = d + 16
	O = 9214035
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if P != 0 {
		goto o
	}
	S = O
p:
	i = S
	j = 0
e:
	ay = Fn27806(m, j)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aA = Fn27806(m, az)
	a = m.M
	if ay-aA != 0 {
		goto c
	}
	T = 0
	c = Fn4836(m, N, L, T, 2, T)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g != c {
		goto q
	}
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		A = g
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		A = g
		goto g
	}
	Fn9438(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = aG
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aH = *(*int32)(unsafe.Add(a, _consts[24]))
	aI = Fn10001(m, aH, 0, 8769933, b - -64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
j:
	aj = *(*int32)(unsafe.Add(a, _consts[24]))
	E = 0
	ak = Fn10001(m, aj, E, 9286072, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	F = *(*int32)(unsafe.Add(a, _consts[24]))
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	as = Fn10001(m, F, 0, 9283697, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	ao = Fn10001(m, F, 0, 8578625, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+229)))
	if aN&1 != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+176))
	if aS != 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aX&64 == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, _consts[25])) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	Fn4813(m, k)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = 16
	a1 = m.G0
	B = a1 - ab
	m.G0 = B
	ac = Fn27732(m, a0+ab, B+12, 25709156, 25709160, 1)
	a = m.M
	if ac == -1 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[27]))
	a3 = Fn27728(m, ac, a2)
	a = m.M
y:
	m.G0 = B + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad&64 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto f
	}
	if ad&128 != 0 {
		goto z
	}
	Fn9438(m, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	av = *(*int32)(unsafe.Add(a, uint32(p)+104))
	d = av
	goto d
m:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au != 1 {
		goto A
	}
	goto n
o:
	q = d + 17
	e = O
	r = 6
	f = P
B:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 0 {
		i = e
		j = f
		goto e
	}
	if r == 0 {
		i = e
		j = f
		goto e
	}
	if f != s {
		goto C
	}
D:
	t = 1
	Q = e + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != 0 {
		q = q + t
		e = Q
		r = r - t
		f = R
		goto B
	}
	S = Q
	goto p
C:
	aw = Fn27806(m, f)
	a = m.M
	ax = Fn27806(m, s)
	a = m.M
	if aw != ax {
		i = e
		j = f
		goto e
	}
	goto D
h:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&64 != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u != aC {
		goto h
	}
	U = 16
	v = 0
	if u == v {
		z = v
		goto i
	}
	w = c + U
	x = g + U
	V = u
E:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if W == X {
		goto F
	}
	z = W - X
i:
	if z != 0 {
		goto h
	}
	goto r
F:
	y = 1
	Y = V - y
	if Y != 0 {
		w = w + y
		x = x + y
		V = Y
		goto E
	}
	z = v
	goto i
t:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[24]))
	aQ = Fn10001(m, aP, 0, 9254738, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
u:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = Fn10001(m, aU, 0, 9254803, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
v:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[8])) = 44
	goto y
z:
	Fn27978(m, h)
	a = m.M
	goto f
}
func Fn5228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, c, O, P, b, Q, R, S, T, U, V, W, d, w, n, x int32
	var X, Y, y, o, Z, aa, ab, ac, ad, p, e, i, ae, z, af, A int32
	var ag, ah, ai, q, B, aj, ak, al, am, C, an, ao, ap, j, aq, D int32
	var E, r, f, s, h, F, t, G, H, k, l, I, J, ar, as, at int32
	var u, au, av, g, aw, ax, K, ay, v, az, L, aA int32
	_, _ = R, ao
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if O == 8 {
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, _consts[28]))
	R = Fn9980(m, Q, 8413189, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
j:
	W = m.G0
	d = W - 16
	m.G0 = d
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == w {
		goto k
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if Y&8 == 0 {
		goto l
	}
	y = 10
m:
	o = 0
	Fn9525(m, y, n, o, o, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = -1
d:
	m.G0 = d + 16
	if p == -1 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ae&2 != 0 {
		goto o
	}
	aj = Fn5446(m, b, i, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		goto e
	}
	Fn9438(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	T = Fn5545(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto j
	}
	Fn5012(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto i
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(P-8)))
	if b != 0 {
		goto p
	}
	goto h
a:
	return
l:
	aa = Fn5308(m, d, n, l0+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		p = -1
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ad
	p = 0
	goto d
k:
	x = 1
	Fn9524(m, x, -1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = x
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	Fn9438(m, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if C == 0 {
		goto q
	}
	if C&2 != 0 {
		goto f
	}
	j = Fn5458(m, b, c+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if j != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z != 0 {
		goto t
	}
u:
	Fn11741(m, b+136, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+140))
	q = ai
	B = ah
v:
	if e != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + q
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+144))
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(af-A) {
		q = A
		B = z
		goto v
	}
	goto u
w:
	base.MemoryCopy(m, q+B, i, e)
	goto x
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = Fn5465(m, l0, l1, b, 0, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = Fn5549(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u))) = 3825
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(av)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aw != 10 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if L&65280 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	goto b
r:
	D = 9121617
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E == 0 {
		goto z
	}
	r = j + 1
	f = D
	s = 6
	h = E
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != F {
		k = f
		l = h
		goto c
	}
	if F == 0 {
		k = f
		l = h
		goto c
	}
	if s == 0 {
		k = f
		l = h
		goto c
	}
	t = 1
	G = f + t
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H != 0 {
		r = r + t
		f = G
		s = s - t
		h = H
		goto A
	}
	k = G
	l = 0
c:
	I = k
	J = l
B:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	Fn9438(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if J-ar == 0 {
		goto f
	}
	goto s
z:
	I = D
	J = 0
	goto B
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if K&65280 == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
	goto b
}
func Fn5334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bc, b, h, bd, be, bf, bg, bh, bi, d, G, al, H, am, I, p int32
	var q, J, bj, bk, an, ao, ap, v, w, bl, bm, bn, x, r, bo, bp int32
	var K, L, bq, aq, br, N, O, bs, ar, P, s, t, j, bt, as, bu int32
	var Q, R, bv, at, bw, S, T, bx, au, y, av, k, l, aw, by, bz int32
	var i, bA, ax, bB, bC, ay, bD, bE, az, bF, bG, c, e, U, z, bH int32
	var aA, n, aB, f, bI, aC, aD, A, aE, V, W, bJ, bK, aF, B, aG int32
	var bL, X, aH, aI, aJ, aK, Y, bM, aL, bN, aM, C, aN, Z, aa, bO int32
	var bP, aO, D, aP, bQ, ab, aQ, aR, aS, aT, ac, bR, aU, bS, aV, aW int32
	var ad, aX, ae, af, bT, aY, E, aZ, a0, ag, bU, bV, ah, a1, a2, ai int32
	var bW, a3, bX, g, bY, u, a4, bZ, b0, a5, b1, a6, b2, a7, F, b3 int32
	var b4, b5, a8, b6, a9, b7, ba, b8, b9, aj, ak, ca, cb, cc, o int32
	var cd float64
	var ce, bb int64
	_ = ca
	bc = m.G0
	b = bc - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	h = Fn9493(m, 1, 80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	bf = Fn9560(m, be, 8771517, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == -1 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	if G == 0 {
		goto g
	}
	al = 8875294
	H = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am == H {
		v = al
		w = H
		goto h
	}
	I = l2 + 1
	p = al
	q = am
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J == 0 {
		goto r
	}
	if q == J {
		goto j
	}
	bj = Fn27806(m, q)
	a = m.M
	bk = Fn27806(m, J)
	a = m.M
	if bj == bk {
		goto j
	}
	v = p
	w = q
h:
	bl = Fn27806(m, w)
	a = m.M
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bn = Fn27806(m, bm)
	a = m.M
	if bl-bn != 0 {
		goto s
	}
	x = d + 32
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bo&4 != 0 {
		goto t
	}
	if r != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
k:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = bt & 4
	if as != 0 {
		goto v
	}
	if uint32(t) <= uint32(j) {
		k = s
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = j
	T = bw + j*24 + 8
w:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bx != 0 {
		y = S
		goto l
	}
	au = S + 1
	if t != au {
		S = au
		T = T + 24
		goto w
	}
	k = s
c:
	l = k
x:
	if l == 0 {
		goto y
	}
	bz = m.G0
	i = bz - 288
	m.G0 = i
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch bA - 4 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		c = 5
		e = 8414839
		goto d
	case 4:
		goto C
	default:
	}
	c = 0
	e = 9355702
d:
	U = 0
	if c <= U {
		n = U
		goto m
	}
	z = U
D:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	if bH == 123 {
		n = z
		goto m
	}
	aA = z + 1
	if c != aA {
		z = aA
		goto D
	}
E:
	if c <= 0 {
		goto F
	}
	aD = 0
	if c != 1 {
		goto G
	}
	aK = e
	Y = aD
H:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = 8
	bN = int32(*(*uint16)(unsafe.Add(a, uint32((bM^int32(uint32(Y&65280)>>(uint(aL)%32)))<<1)+uint32(_consts[29]))))
	g = bN ^ Y<<(uint(aL)%32)
b:
	m.G0 = i + 288
	bY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = g & 16383
	a4 = bY
I:
	bZ = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, a4, l2, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a5 != 0 {
		goto J
	}
K:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b9
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	if u != 16384 {
		goto L
	}
	ak = 0
	if l5 == ak {
		o = ak
		goto e
	}
	ca = 25709960
	ce = *(*int64)(unsafe.Add(a, _consts[30]))
	bb = ce*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[30])) = bb
	cb = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(bb)>>33)), int32(16383))
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cb)
	o = ak
e:
	m.G0 = b + 32
	return o
a:
	return 0
p:
	Fn9438(m, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	o = -1
	goto e
g:
	Fn9438(m, h)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	o = -1
	goto e
M:
	v = ao
	w = H
	goto h
r:
	v = p
	w = q
	goto h
j:
	an = 1
	ao = p + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ap != 0 {
		I = I + an
		p = ao
		q = ap
		goto q
	}
	goto M
s:
	u = 16384
	a4 = G
	goto I
i:
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	goto k
n:
	P = r
	goto i
u:
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = 0
	O = br + 8
N:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bs != 0 {
		P = N
		goto i
	}
	ar = N + 1
	if r != ar {
		N = ar
		O = O + 24
		goto N
	}
	goto n
O:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = 0
	L = bp + 8
P:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bq != 0 {
		P = K
		goto i
	}
	aq = K + 1
	if r != aq {
		K = aq
		L = L + 16
		goto P
	}
	goto n
t:
	if r != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto k
l:
	if uint32(t) <= uint32(y) {
		k = s
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if as != 0 {
		goto Q
	}
	k = av + y*24
	goto c
v:
	if uint32(t) <= uint32(j) {
		k = s
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = j
	R = bu + j<<4 + 8
R:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bv != 0 {
		y = Q
		goto l
	}
	at = Q + 1
	if t != at {
		Q = at
		R = R + 16
		goto R
	}
	k = s
	goto c
Q:
	l = av + y<<4
	goto x
y:
	aw = 0
	Fn8924(m, aw, 2, 8591496, aw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto g
C:
	c = 6
	e = 8492499
	goto d
A:
	cd = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = cd
	az = i + 32
	bF = Fn9111(m, az, 255, 8772133, i+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c = bF
	e = az
	goto d
z:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	ay = i + 32
	bD = Fn9111(m, ay, 255, 8961680, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = bD
	e = ay
	goto d
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	c = bB
	e = ax + 16
	goto d
S:
	if f <= 0 {
		goto T
	}
	aV = e + n
	aW = 0
	if f != 1 {
		goto U
	}
	a2 = aV
	ai = aW
V:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	a3 = 8
	bX = int32(*(*uint16)(unsafe.Add(a, uint32((bW^int32(uint32(ai&65280)>>(uint(a3)%32)))<<1)+uint32(_consts[29]))))
	g = bX ^ ai<<(uint(a3)%32)
	goto b
f:
	if c <= 0 {
		goto W
	}
	aM = 0
	if c != 1 {
		goto X
	}
	aT = e
	ac = aM
Y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = 8
	bS = int32(*(*uint16)(unsafe.Add(a, uint32((bR^int32(uint32(ac&65280)>>(uint(aU)%32)))<<1)+uint32(_consts[29]))))
	g = bS ^ ac<<(uint(aU)%32)
	goto b
Z:
	if n^-1+c == f {
		goto f
	}
	if f != 0 {
		goto S
	}
	goto f
m:
	if c == n {
		goto E
	}
	aB = n + 1
	if c <= aB {
		goto f
	}
	f = 0
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+(e+aB)))))
	if bI == 125 {
		goto Z
	}
	aC = f + 1
	if n^-1+c != aC {
		f = aC
		goto aa
	}
	goto f
F:
	g = 0
	goto b
G:
	A = e
	aE = c & 2147483646
	V = aD
ab:
	W = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+W))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aF = 65280
	B = 8
	aG = int32(*(*uint16)(unsafe.Add(a, uint32((bK^int32(uint32(V&aF)>>(uint(B)%32)))<<(uint(W)%32))+uint32(_consts[29]))))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32((bJ^int32(uint32((aG^V<<(uint(B)%32))&aF)>>(uint(B)%32)))<<(uint(W)%32))+uint32(_consts[29]))))
	X = bL ^ aG<<(uint(B)%32)
	aH = 2
	aI = A + aH
	aJ = aE - aH
	if aJ != 0 {
		A = aI
		aE = aJ
		V = X
		goto ab
	}
	if c&1 == 0 {
		g = X
		goto b
	}
	aK = aI
	Y = X
	goto H
W:
	g = 0
	goto b
X:
	C = e
	aN = c & 2147483646
	Z = aM
ac:
	aa = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C+aa))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aO = 65280
	D = 8
	aP = int32(*(*uint16)(unsafe.Add(a, uint32((bP^int32(uint32(Z&aO)>>(uint(D)%32)))<<(uint(aa)%32))+uint32(_consts[29]))))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32((bO^int32(uint32((aP^Z<<(uint(D)%32))&aO)>>(uint(D)%32)))<<(uint(aa)%32))+uint32(_consts[29]))))
	ab = bQ ^ aP<<(uint(D)%32)
	aQ = 2
	aR = C + aQ
	aS = aN - aQ
	if aS != 0 {
		C = aR
		aN = aS
		Z = ab
		goto ac
	}
	if c&1 == 0 {
		g = ab
		goto b
	}
	aT = aR
	ac = ab
	goto Y
T:
	g = 0
	goto b
U:
	ad = aV
	aX = f & 2147483646
	ae = aW
ad:
	af = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+af))))
	aY = 65280
	E = 8
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32((bT^int32(uint32(ae&aY)>>(uint(E)%32)))<<(uint(af)%32))+uint32(_consts[29]))))
	a0 = 2
	ag = ad + a0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aZ^ae<<(uint(E)%32))&aY)>>(uint(E)%32))^bU)<<(uint(af)%32))+uint32(_consts[29]))))
	ah = bV ^ aZ<<(uint(E)%32)
	a1 = aX - a0
	if a1 != 0 {
		ad = ag
		aX = a1
		ae = ah
		goto ad
	}
	if f&1 == 0 {
		g = ah
		goto b
	}
	a2 = ag
	ai = ah
	goto V
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l5 != 0 {
		goto ae
	}
	a6 = 0
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = a5
	F = b2
ag:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if b3 == 0 {
		goto o
	}
	Fn5482(m, b+16, F, l1, a6)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+14)))
	if base.B2i32(l5 == 0)|base.B2i32(u&65535 == 16384)|base.B2i32(b5 == u) != 0 {
		goto o
	}
	a8 = 0
	Fn8924(m, a8, 2, 8454719, a8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 != 0 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto g
ae:
	a6 = b + 14
	goto af
o:
	ba = a7 - 1
	if ba != 0 {
		a7 = ba
		F = F + (b1<<1&8 ^ 24)
		goto ag
	}
	goto K
ah:
	Fn9438(m, a9)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto ai
L:
	aj = 0
	if l5 == aj {
		o = aj
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(u)
	o = aj
	goto e
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, as, b, at, au, av, F, r, G, aw, H, I, h, i, j, J int32
	var n, k, ax, ay, l, K, L, az, g, N, O, P, s, t, Q, aA int32
	var R, aB, S, u, T, v, aC, aD, aE, aF, aG, w, U, V, x, y int32
	var W, aH, X, aI, Y, z, Z, A, aJ, aa, ab, ac, B, C, ad, aK int32
	var ae, aL, af, D, ag, E, aM, aN, aO, aP, aQ, aR, aS, aT, d, e int32
	var c, f, ah, ai, aj, p, q, ak, al, am, an, ao, ap, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, aq, a4, a5, a6, a7, ar int32
	o = 0
	as = m.G0
	b = as - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	au = Fn9560(m, at, 8993357, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != -1 {
		goto h
	}
	ar = -1
i:
	m.G0 = b + 48
	return ar
a:
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	H = -1
	I = 0
	h = H
	i = H
	j = o
	J = G
	n = aw
	k = o
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ax&4 != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	l = ay
	K = n + 24
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if L == 0 {
		d = h
		e = i
		c = j
		f = k
		goto b
	}
	if l == 0 {
		d = h
		e = i
		c = j
		f = k
		goto b
	}
	if L == 10 {
		goto m
	}
	g = n
n:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N == 5 {
		goto o
	}
	w = N
p:
	if w == 6 {
		goto q
	}
	aa = w
r:
	if aa != 4 {
		d = h
		e = i
		c = j
		f = k
		goto b
	}
	ab = l + 16
	ac = 8721510
	if ab == ac {
		goto s
	}
	B = ab
	C = ac
	ad = 4
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[31]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[31]))))
	if ae == af {
		goto u
	}
	E = ae - af
d:
	if E != 0 {
		d = h
		e = i
		c = j
		f = k
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aM != 4 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	d = h
	e = i
	c = 1
	f = aN
b:
	ah = J - 1
	if ah != 0 {
		I = l
		h = d
		i = e
		j = c
		J = ah
		n = K
		k = f
		goto j
	}
	if c != 0 {
		goto w
	}
	ai = 0
x:
	p = d
	q = e
	ak = c
	al = f
	am = ai
y:
	if 0 <= p {
		goto z
	}
	an = 2
A:
	ao = 0
	if ao <= q {
		goto B
	}
	ap = ao
C:
	Fn5440(m, b+24, am+an+ap, 9041169, 4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5480(m, b+24, aV, aW, l1, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5478(m, b+24, aY, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ak != 0 {
		goto D
	}
E:
	if 0 <= p {
		goto F
	}
G:
	aq = 0
	if aq <= q {
		goto H
	}
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a7
	ar = aq
	goto i
c:
	aj = -1
	p = aj
	q = aj
	ak = o
	al = o
	am = 0
	goto y
k:
	l = I
	K = n + 16
	goto l
m:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	g = az + 8
	goto n
o:
	O = l + 16
	P = 8456438
	if O == P {
		goto I
	}
	s = O
	t = P
	Q = 5
J:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[31]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[31]))))
	if R == S {
		goto K
	}
	v = R - S
f:
	if v == 0 {
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = aG
	goto p
I:
	v = 0
	goto f
M:
	v = 0
	goto f
K:
	u = 1
	T = Q - u
	if T != 0 {
		s = s + u
		t = t + u
		Q = T
		goto J
	}
	goto M
L:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aC == 4 {
		goto N
	}
	aE = Fn11633(m, g, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
	e = i
	c = j
	f = k
	goto b
N:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aD
	e = i
	c = j
	f = k
	goto b
v:
	aS = Fn11633(m, g, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = h
	e = i
	c = 1
	f = aS
	goto b
O:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aO == 4 {
		goto P
	}
	aQ = Fn11633(m, g, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = h
	e = aQ
	c = j
	f = k
	goto b
q:
	U = l + 16
	V = 8685440
	if U == V {
		goto Q
	}
	x = U
	y = V
	W = 6
R:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[31]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[31]))))
	if X == Y {
		goto S
	}
	A = X - Y
g:
	if A == 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = aJ
	goto r
Q:
	A = 0
	goto g
T:
	A = 0
	goto g
S:
	z = 1
	Z = W - z
	if Z != 0 {
		x = x + z
		y = y + z
		W = Z
		goto R
	}
	goto T
s:
	E = 0
	goto d
U:
	E = 0
	goto d
u:
	D = 1
	ag = ad - D
	if ag != 0 {
		B = B + D
		C = C + D
		ad = ag
		goto t
	}
	goto U
P:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	d = h
	e = aP
	c = j
	f = k
	goto b
w:
	ai = 2
	goto x
z:
	an = 4
	goto A
B:
	ap = 2
	goto C
D:
	Fn5441(m, b+24, 9085652, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn5476(m, b+24, al)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto E
F:
	Fn5441(m, b+24, 9022587, 5)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn5476(m, b+24, p)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto G
H:
	Fn5441(m, b+24, 9073878, 6)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn5476(m, b+24, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, X, b, i, Y, n, Z, aa, q, r, ab, s, o, ac, ad, t int32
	var u, ae, v, w, x, y, z, A, af, e, B, C, D, E, F, ag int32
	var f, p, ah, G, H, ai, aj, ak, g, d, h, I, J, al, am, an int32
	var ao, K, ap, aq, ar, L, N, as, at, au, O, av, aw, P, ax, ay int32
	var az, Q, R, j, k, l, S, T, U, V, aA, W int32
	c = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967291 {
		goto i
	}
	n = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	q = 1
	r = Fn9542(m, n, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r == 0 {
		Q = n
		R = q
		goto e
	}
	s = r
k:
	o = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto l
	}
	t = 2
	u = Fn9542(m, o, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if u == 0 {
		Q = o
		R = t
		goto e
	}
	v = u
m:
	if i == 2 {
		goto n
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if w == 3 {
		e = 1
		goto f
	}
	x = 2
	if w != x {
		goto o
	}
	e = 0
f:
	if uint32(i) < 4 {
		goto p
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if B == 3 {
		f = 1
		goto g
	}
	C = 2
	if B != C {
		goto q
	}
	f = 0
g:
	if i != 5 {
		goto r
	}
	p = l0 + 112
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ah == 4 {
		goto s
	}
	H = 5
	ai = Fn9548(m, p, b+12, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = ak
	d = e
	h = f
b:
	if 0 <= g {
		goto u
	}
	I = 4
v:
	if d != 0 {
		goto w
	}
	J = 4
x:
	Fn5440(m, b+16, J, 9076571, 5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn5481(m, b+16, s, l1, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if h != 0 {
		goto y
	}
	Fn5441(m, b+16, 9073878, 6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
z:
	if d != 0 {
		goto A
	}
	K = 9155399
B:
	Fn5441(m, b+16, K, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn5479(m, b+16, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = 0
	N = base.B2i32(ar < L)
	if N|(d^1) == L {
		goto C
	}
	if N == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw != 5 {
		goto c
	}
	P = 0
	Fn8924(m, P, 2, 9212121, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = az
	W = 0
E:
	m.G0 = b + 32
	return W
h:
	Fn9525(m, V, T, 0, U, S)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = -1
	goto E
i:
	Fn9524(m, 2, 5)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		S = c
		T = c
		U = c
		V = 1
		goto h
	}
a:
	return 0
d:
	S = j
	T = k
	U = l
	V = 9
	goto h
e:
	j = Q
	k = R
	l = 4
	goto d
j:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	s = aa
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	v = ad
	goto m
n:
	g = -1
	d = c
	h = c
	goto b
o:
	y = 3
	z = l0 + 80
	A = Fn9545(m, z, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A == 2 {
		j = z
		k = y
		l = x
		goto d
	}
	e = base.B2i32(A != 0)
	goto f
p:
	g = -1
	d = e
	h = c
	goto b
q:
	D = 4
	E = l0 + 96
	F = Fn9545(m, E, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if F == 2 {
		j = E
		k = D
		l = C
		goto d
	}
	f = base.B2i32(F != 0)
	goto g
r:
	g = -1
	d = e
	h = f
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	g = G
	d = e
	h = f
	goto b
t:
	j = p
	k = H
	l = 0
	goto d
u:
	I = 6
	goto v
w:
	J = I
	goto x
y:
	Fn5441(m, b+16, 9120680, 5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto z
A:
	K = 8388719
	goto B
C:
	Fn5441(m, b+16, 9026684, 5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
D:
	O = 0
	Fn8924(m, O, 2, 8758313, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, b, J, h, ax, ay, az, aA, aB, aC, aD, aE, K, aF, aG int32
	var aH, aI, s, aJ, g, d, t, k, aK, L, i, N, e, aL, O, P int32
	var l, Q, u, v, aM, aN, R, n, S, aO, w, T, U, V, W, x int32
	var aP, X, aQ, Y, o, Z, y, z, aR, aS, aa, p, ab, aT, A, ac int32
	var ad, ae, af, B, aU, ag, aV, ah, ai, C, aj, D, E, aW, ak, q int32
	var al, am, F, aX, aY, G, an, ao, H, aZ, ap, a0, f, aq, a1, a2 int32
	var a3, ar, a4, a5, as, a6, at, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var au, r, bL, I, av, aw, bM int64
	_, _, _ = aA, bk, bt
	j = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	h = J - 83312
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+120)))
	if ay == 1 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -12
	aD = Fn9560(m, aC, 8719069, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto j
	}
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(J-83304))) = uint16(K)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au = Fn5565(m, aF, c+-29)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if aH == 1 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	s = Fn5473(m, aI, c+-12, c+-16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = 0
	if d <= t {
		i = t
		goto e
	}
	k = t
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g+k))))
	if aK == 123 {
		i = k
		goto e
	}
	L = k + 1
	if d != L {
		k = L
		goto l
	}
m:
	if d <= 0 {
		goto n
	}
	P = 0
	if d != 1 {
		goto o
	}
	W = g
	x = P
p:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = 8
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32((aP^int32(uint32(x&65280)>>(uint(X)%32)))<<1)+uint32(_consts[29]))))
	f = aQ ^ x<<(uint(X)%32)
b:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+152)))
	if a1&2 != 0 {
		goto q
	}
	ar = K
r:
	r = au
s:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a4 == 7 {
		goto t
	}
	av = r
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	be = Fn5321(m, c+-4, l2, a9, ba, av, bb, bc, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = Fn5927(m, h, base.I32_extend16_s(f&16383), bg, be)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == -1 {
		goto v
	}
	bq = Fn5958(m, l1, h, l2, c+-40)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+152))
	if bE&1 == 0 {
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if aw == 0 {
		goto f
	}
	if bA == 0 {
		r = aw
		goto s
	}
f:
	if ar == 0 {
		goto x
	}
y:
	if s != 0 {
		goto z
	}
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Fn5564(m, bJ, bM)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
i:
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	aA = Fn9980(m, az, 9288515, 0)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto c
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
A:
	if e <= 0 {
		goto B
	}
	ah = g + i
	ai = 0
	if e != 1 {
		goto C
	}
	ao = ah
	H = ai
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	ap = 8
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32((aZ^int32(uint32(H&65280)>>(uint(ap)%32)))<<1)+uint32(_consts[29]))))
	f = a0 ^ H<<(uint(ap)%32)
	goto b
d:
	if d <= 0 {
		goto E
	}
	Y = 0
	if d != 1 {
		goto F
	}
	af = g
	B = Y
G:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = 8
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((aU^int32(uint32(B&65280)>>(uint(ag)%32)))<<1)+uint32(_consts[29]))))
	f = aV ^ B<<(uint(ag)%32)
	goto b
H:
	if i^-1+d == e {
		goto d
	}
	if e != 0 {
		goto A
	}
	goto d
e:
	if d == i {
		goto m
	}
	N = i + 1
	if d <= N {
		goto d
	}
	e = 0
I:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e+(g+N)))))
	if aL == 125 {
		goto H
	}
	O = e + 1
	if i^-1+d != O {
		e = O
		goto I
	}
	goto d
n:
	f = 0
	goto b
o:
	l = g
	Q = d & 2147483646
	u = P
J:
	v = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	R = 65280
	n = 8
	S = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32(u&R)>>(uint(n)%32)))<<(uint(v)%32))+uint32(_consts[29]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aM^int32(uint32((S^u<<(uint(n)%32))&R)>>(uint(n)%32)))<<(uint(v)%32))+uint32(_consts[29]))))
	w = aO ^ S<<(uint(n)%32)
	T = 2
	U = l + T
	V = Q - T
	if V != 0 {
		l = U
		Q = V
		u = w
		goto J
	}
	if d&1 == 0 {
		f = w
		goto b
	}
	W = U
	x = w
	goto p
E:
	f = 0
	goto b
F:
	o = g
	Z = d & 2147483646
	y = Y
K:
	z = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o+z))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aa = 65280
	p = 8
	ab = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32(y&aa)>>(uint(p)%32)))<<(uint(z)%32))+uint32(_consts[29]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((aR^int32(uint32((ab^y<<(uint(p)%32))&aa)>>(uint(p)%32)))<<(uint(z)%32))+uint32(_consts[29]))))
	A = aT ^ ab<<(uint(p)%32)
	ac = 2
	ad = o + ac
	ae = Z - ac
	if ae != 0 {
		o = ad
		Z = ae
		y = A
		goto K
	}
	if d&1 == 0 {
		f = A
		goto b
	}
	af = ad
	B = A
	goto G
B:
	f = 0
	goto b
C:
	C = ah
	aj = e & 2147483646
	D = ai
L:
	E = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(C+E))))
	ak = 65280
	q = 8
	al = int32(*(*uint16)(unsafe.Add(a, uint32((aW^int32(uint32(D&ak)>>(uint(q)%32)))<<(uint(E)%32))+uint32(_consts[29]))))
	am = 2
	F = C + am
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((al^D<<(uint(q)%32))&ak)>>(uint(q)%32))^aX)<<(uint(E)%32))+uint32(_consts[29]))))
	G = aY ^ al<<(uint(q)%32)
	an = aj - am
	if an != 0 {
		C = F
		aj = an
		D = G
		goto L
	}
	if e&1 == 0 {
		f = G
		goto b
	}
	ao = F
	H = G
	goto D
q:
	a2 = Fn5473(m, aq, c+-8, c+-20)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ar = base.B2i32(a2 == 0)
	goto r
t:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a5 == 0 {
		I = r
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		I = r
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	I = bL
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	av = I
	goto u
v:
	bj = *(*int32)(unsafe.Add(a, _consts[32]))
	bk = Fn9980(m, bj, 8884488, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s != 0 {
		goto M
	}
N:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
M:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9438(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto N
w:
	bs = *(*int32)(unsafe.Add(a, _consts[32]))
	bt = Fn9980(m, bs, 8799153, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if s != 0 {
		goto O
	}
P:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
O:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9438(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto P
x:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto y
z:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9438(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, az, b, p, aA, aB, aC, d, aD, z, aE, A, e, U, V, B int32
	var f, C, g, D, aF, aG, E, W, X, Y, q, r, aH, aI, aJ, Z int32
	var aa, F, h, G, i, H, aK, aL, I, ab, ac, ad, s, t, aM, aN int32
	var aO, j, ae, af, J, k, K, l, L, aP, aQ, N, ag, ah, ai, u int32
	var v, aR, aS, aT, aj, ak, O, n, P, o, Q, aU, aV, R, al, am int32
	var an, w, x, aW, aX, aY, ao, ap, aZ, a0, aq, ar, a1, as, S, T int32
	var at, a2, au, a3, a4, a5, a6, a7, av, a8, a9, aw, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, c, bl, bm, bn, ax, bo, ay, bp, bq int32
	var br int32
	_ = be
	y = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 56
	aB = Fn9560(m, aA, 8495944, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto m
	}
	d = p - 83312
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = Fn5837(m, d, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if z < 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch A - 4 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	}
g:
	ar = 0
	Fn8924(m, ar, 2, 8891846, ar)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
a:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch a2 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	Fn9517(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	S = as
	T = 4228
	at = 43
	goto h
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+120)))
	if a0 == 1 {
		goto s
	}
	aq = 36
t:
	S = ao
	T = ap
	at = aq
	goto h
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae = 8822601
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if af != 0 {
		goto u
	}
	ai = ae
v:
	u = ai
	v = 0
c:
	aR = Fn27806(m, v)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aT = Fn27806(m, aS)
	a = m.M
	if aR-aT == 0 {
		as = j
		goto i
	}
	aj = 8822609
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak != 0 {
		goto w
	}
	an = aj
x:
	w = an
	x = 0
d:
	aW = Fn27806(m, x)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aY = Fn27806(m, aX)
	a = m.M
	if aW-aY != 0 {
		goto g
	}
	ao = j
	ap = 4220
	goto j
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = 8443260
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if V != 0 {
		goto y
	}
	Y = U
z:
	q = Y
	r = 0
e:
	aH = Fn27806(m, r)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aJ = Fn27806(m, aI)
	a = m.M
	if aH-aJ == 0 {
		ao = e
		ap = 4255
		goto j
	}
	Z = 8710605
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 0 {
		goto A
	}
	ad = Z
B:
	s = ad
	t = 0
f:
	aM = Fn27806(m, t)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aO = Fn27806(m, aN)
	a = m.M
	if aM-aO != 0 {
		goto g
	}
	as = e
	goto i
y:
	B = e + 1
	f = U
	C = 3
	g = V
C:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D == 0 {
		q = f
		r = g
		goto e
	}
	if C == 0 {
		q = f
		r = g
		goto e
	}
	if g != D {
		goto D
	}
E:
	E = 1
	W = f + E
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if X != 0 {
		B = B + E
		f = W
		C = C - E
		g = X
		goto C
	}
	Y = W
	goto z
D:
	aF = Fn27806(m, g)
	a = m.M
	aG = Fn27806(m, D)
	a = m.M
	if aF != aG {
		q = f
		r = g
		goto e
	}
	goto E
A:
	F = e + 1
	h = Z
	G = 3
	i = aa
F:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		s = h
		t = i
		goto f
	}
	if G == 0 {
		s = h
		t = i
		goto f
	}
	if i != H {
		goto G
	}
H:
	I = 1
	ab = h + I
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ac != 0 {
		F = F + I
		h = ab
		G = G - I
		i = ac
		goto F
	}
	ad = ab
	goto B
G:
	aK = Fn27806(m, i)
	a = m.M
	aL = Fn27806(m, H)
	a = m.M
	if aK != aL {
		s = h
		t = i
		goto f
	}
	goto H
u:
	J = j + 1
	k = ae
	K = 6
	l = af
I:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		u = k
		v = l
		goto c
	}
	if K == 0 {
		u = k
		v = l
		goto c
	}
	if l != L {
		goto J
	}
K:
	N = 1
	ag = k + N
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ah != 0 {
		J = J + N
		k = ag
		K = K - N
		l = ah
		goto I
	}
	ai = ag
	goto v
J:
	aP = Fn27806(m, l)
	a = m.M
	aQ = Fn27806(m, L)
	a = m.M
	if aP != aQ {
		u = k
		v = l
		goto c
	}
	goto K
w:
	O = j + 1
	n = aj
	P = 6
	o = ak
L:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q == 0 {
		w = n
		x = o
		goto d
	}
	if P == 0 {
		w = n
		x = o
		goto d
	}
	if o != Q {
		goto M
	}
N:
	R = 1
	al = n + R
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am != 0 {
		O = O + R
		n = al
		P = P - R
		o = am
		goto L
	}
	an = al
	goto x
M:
	aU = Fn27806(m, o)
	a = m.M
	aV = Fn27806(m, Q)
	a = m.M
	if aU != aV {
		w = n
		x = o
		goto d
	}
	goto N
s:
	aq = 43
	goto t
k:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bb = Fn5909(m, d, z, ba, aw, at)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb < 0 {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+120)))
	if bj != 1 {
		goto P
	}
	c = Fn9459(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bn)
	ax = p - 17756
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bo == 0 {
		goto Q
	}
	ay = p - 17752
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
l:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9438(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	av = 0
	a8 = Fn5471(m, av, av, b+76, 9024425, 8514385, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aw = a8
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	au = 0
	a3 = Fn5471(m, au, au, b+76, 9024425, 8580241, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aw = a3
	goto k
O:
	bd = *(*int32)(unsafe.Add(a, _consts[32]))
	be = Fn9980(m, bd, 8851061, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9438(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
P:
	m.T0[T].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, d, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	*(*int32)(unsafe.Add(a, uint32(p-17752))) = c
	goto l
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, X, Y, w, Z, c, f, aa, ab, x, y, d, e, z, A, p int32
	var q, r, s, B, C, D, j, k, ac, ad, E, F, ae, i, t, G int32
	var g, af, ag, ah, H, I, J, h, K, ai, aj, ak, L, al, N, am int32
	var O, P, l, an, ao, Q, u, n, ap, R, S, b, aq, ar, T, as int32
	var at, au, av, aw, ax, ay, v, az, aA, aB, U, V, aC int32
	var aD, W int64
	_ = ac
	o = l0 + 16
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	Y = *(*int32)(unsafe.Add(a, uint32(o+X<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if w != 0 {
		goto g
	}
	c = 1
h:
	f = Fn9485(m, c<<2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if c <= 0 {
		goto i
	}
	x = c & 7
	y = 0
	if 8 <= uint32(c) {
		goto j
	}
	q = y
k:
	r = f + q<<2
	s = q
	B = x
l:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	C = 1
	D = B - C
	if D != 0 {
		r = r + 4
		s = s + C
		B = D
		goto l
	}
m:
	if c != 1 {
		goto n
	}
o:
	i = f
	t = 0
	G = c
p:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if l3 != 0 {
		goto q
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	H = *(*int32)(unsafe.Add(a, uint32(o+ah<<2)))
	if g == 0 {
		goto r
	}
	I = H
	J = f + t<<2
s:
	h = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if h == 0 {
		goto a
	}
	K = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ai&4 != 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(am|g)<<2)))
	if O == -1 {
		u = K
		goto c
	}
	P = O
u:
	l = P + N
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != g {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ao != 0 {
		goto d
	}
	n = l
e:
	if n == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	R = ap
	S = J
v:
	b = *(*int32)(unsafe.Add(a, uint32(R)))
	if b == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if aq == 0 {
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if ar != 0 {
		goto f
	}
	T = Fn5910(m, b, 9350167, 18)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(base.B2i32(T == 0))
	if T != 0 {
		goto a
	}
f:
	at = Fn5545(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == 0 {
		goto a
	}
	aw = Fn5443(m, b, 0, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	v = Fn9240(m, ay, l1, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if 0 < v {
		goto w
	}
x:
	if l2 != v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = b
	Fn9438(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	return 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+24))
	c = Z + 1
	goto h
b:
	return 0
i:
	Fn9438(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	return -1
j:
	d = f
	e = y
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d+28))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = e + 5
	z = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e + z
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e + 3
	A = 8
	*(*int32)(unsafe.Add(a, uint32(d+A))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(d+z))) = e + 1
	p = e + A
	if p != c&2147483640 {
		d = d + 32
		e = p
		goto y
	}
	if x == 0 {
		goto m
	}
	q = p
	goto k
n:
	j = c
	k = c<<2 + f - 4
z:
	ac = 25709960
	aD = *(*int64)(unsafe.Add(a, _consts[30]))
	W = aD*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[30])) = W
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	E = 2
	F = f + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(W)>>33))), float64(4.656612873077393e-10)), base.F64_convert_i32_u(j)))<<(uint(E)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	if uint32(E) < uint32(j) {
		j = j - 1
		k = k - 4
		goto z
	}
	goto o
A:
	Fn9438(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	return -1
a:
	U = 1
	V = G - U
	if V != 0 {
		i = i + 4
		t = t + U
		G = V
		goto p
	}
	goto A
q:
	if g == 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	ag = *(*int32)(unsafe.Add(a, uint32(o+af<<2)))
	I = ag
	J = i
	goto s
r:
	R = H
	S = i
	goto v
c:
	n = u
	goto e
t:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(g) < uint32(aj) {
		goto B
	}
C:
	n = 0
	goto e
B:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = ak + g<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if al != 0 {
		u = L
		goto c
	}
	goto C
D:
	u = K
	goto c
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Q != -1 {
		P = Q
		goto u
	}
	goto D
w:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA + v
	goto x
}
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, L, w, N, O, P, g, Q, R, x, S, T, U, V, i int32
	var f, W, y, X, l, n, z, A, B, j, C, k, D, E, Y, Z int32
	var c, o, aa, ab, p, ac, ad, F, G, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax, d, ay int32
	var e, az, q, r, I, aA, aB, aC, s, aD, J, t, u, aE, K, v int32
	var aF int32
	var aG, aH, aI int64
	_, _ = am, at
	h = m.G0
	b = h + -64
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if L != 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 7 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(V)+16))
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	if i != f {
		goto i
	}
j:
	E = 8585476
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn8924(m, 0, 8192, 8506605, h+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[36]))
	if Z != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o == 25550488 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if af == 2075 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	am = Fn10001(m, al, 0, 9034418, h+-48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
c:
	m.G0 = b - -64
	return
g:
	w = 0
	Fn11869(m, w, 8904310, w)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto c
	}
b:
	return
a:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ay&-50331649 | d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != -1 {
		goto o
	}
p:
	Fn11796(m, h+-16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == 1 {
		goto q
	}
	T = Fn11278(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	d = l3
	goto a
q:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if x&65280 == 0 {
		d = l3
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	d = l3
	goto a
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if W&1 != 0 {
		goto r
	}
	B = i
s:
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(j == f)
	if j == f {
		k = C
		goto d
	}
	if j != 0 {
		B = j
		goto s
	}
	k = C
d:
	D = k
t:
	if D == 0 {
		E = 8492239
		goto k
	}
	goto j
r:
	y = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if y == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+288))
	l = X
	n = y - 1
v:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(z == f)
	if z == f {
		k = A
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto v
	}
	k = A
	goto d
u:
	D = 0
	goto t
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	if l4 != 0 {
		goto w
	}
	p = l3
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == ac {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	G = p | 33554432
	if F&65280 == 0 {
		d = G
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	d = G
	goto a
w:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c-32))))
	p = ab
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	d = p | 16777216
	goto a
z:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	if ap&16 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	if H&65280 == 0 {
		d = l3
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
	d = l3
	goto a
m:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if ag == 0 {
		goto z
	}
	goto n
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, _consts[37]))
	at = Fn10001(m, as, 0, 9034475, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto c
o:
	az = *(*int32)(unsafe.Add(a, _consts[38]))
	q = az + e*12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 4294967293 < uint32(r-1) {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+10)))
	if I == 255 {
		goto e
	}
	aA = I - 1
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(aA)
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e != aB {
		goto B
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[39]))
	if aC-1 == e {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	goto p
B:
	Fn11276(m, e)
	a = m.M
	goto C
D:
	s = 0
	if e == s {
		v = s
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[38]))
	J = 12
	t = e
	u = aD + e*J - J
F:
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE != 0 {
		goto G
	}
	K = t - 1
	if K != 0 {
		t = K
		u = u - 12
		goto F
	}
	v = s
f:
	*(*int32)(unsafe.Add(a, _consts[39])) = v
	goto E
G:
	v = t
	goto f
}
func Fn6667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, e, L, N, O, P, t, Q, u, R, S, v, T, U, V int32
	var W, w, X, Y, j, Z, k, aa, l, ab, ac, ad, i, x, ae, y int32
	var n, af, o, z, p, ag, q, ah, ai, A, aj, B, C, D, ak, al int32
	var am, an, ao, E, ap, aq, r, ar, as, at, s, au, av, c, d, aw int32
	var ax, ay, f, az, aA, g, aB, F, G, H, I, aC, aD, aE, h, aF int32
	var J int32
	_, _, _ = R, ab, ah
	K = m.G0
	b = K - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto e
	}
	O = Fn8035(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	t = e - 32
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q & 16842751
	u = 2
	R = Fn11736(m, b, u, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+12))
	U = 14968
	*(*uint16)(unsafe.Add(a, uint32(v+T)+16)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 2
	Fn8030(m, b, b+16, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if X&w == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		q = u
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = af
	z = n
h:
	p = o + 2
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(p) < uint32(ag) {
		B = o
		C = p
		D = z
		goto i
	}
	q = p
g:
	ah = Fn11736(m, b, q, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = aj
	C = q
	D = A
i:
	ak = 14957
	*(*uint16)(unsafe.Add(a, uint32(B+D)+16)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = C
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(am) {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if E != 0 {
		r = E
		goto c
	}
	ap = Fn11534(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	Fn8030(m, b, b+32, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8037(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, _consts[40]))
	h = aE
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aF&64 != 0 {
		goto l
	}
	J = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
n:
	m.G0 = b + 48
	return
e:
	Fn9523(m)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto n
	}
a:
	return
f:
	Fn8030(m, b, e-56, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto o
	}
	l = w
p:
	ab = Fn11736(m, b, l, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	i = l
	x = ad
q:
	ae = 59
	*(*uint8)(unsafe.Add(a, uint32(i+x+15))) = uint8(ae)
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	o = i
	z = y
	goto h
o:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k) < uint32(aa) {
		i = k
		x = j
		goto q
	}
	l = k
	goto p
j:
	an = Fn11495(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = an
	goto c
k:
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(s+au)+16)) = uint8(av)
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aw) <= uint32(d) {
		goto r
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay != 1 {
		goto d
	}
	f = Fn9490(m, c, 1, d, 24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA & -513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = f
	goto b
r:
	h = c
	goto b
d:
	g = Fn9485(m, d&-8+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(F) {
		goto s
	}
	G = F
t:
	H = G + 1
	if H != 0 {
		goto u
	}
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = g
	goto b
s:
	G = d
	goto t
u:
	I = 16
	base.MemoryCopy(m, g+I, c+I, H)
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD - 1
	goto x
l:
	J = 6
	goto m
}
func Fn7380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, aa, v, f, g, w, ab, x, e, c, ac, h, ad, i, ae int32
	var af, y, ag, z, ah, ai, n, o, aj, A, p, B, j, k, ak, C int32
	var al, am, D, q, E, r, s, F, an, G, ao, H, ap, I, aq, J int32
	var ar, K, t, L, as, N, d, O, P, at, Q, R, au, av, aw, S int32
	var ax, ay, az, aA, aB, T, aC, aD, u, U, V, W, aE, X, aF, aG int32
	var aH, aI, Y, aJ, aK, aL, aM, aN, aO, aP, aQ, l int32
	_, _, _, _, _, _ = ag, ah, aA, aC, aF, aH
	Z = m.G0
	b = Z - 192
	m.G0 = b
	if l1 == 1 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[41]))
	N = 0
	d = as
j:
	O = 47
	P = Fn27947(m, l0, O)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at == O {
		goto k
	}
	Q = 0
l:
	if Q != 0 {
		goto m
	}
	S = -1
	if d == 0 {
		l = S
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax == 0 {
		l = S
		goto b
	}
	ay = Fn27955(m, d)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+d-1))))
	if az == 47 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	T = 0
	aC = Fn11843(m, b+188, T, 8559674, b+176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	u = T
e:
	U = 2
	if l1 == U {
		goto o
	}
	V = 32
p:
	W = Fn9494(m, 8935741)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	aH = Fn11843(m, b+188, 0, 8632653, b+144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	Y = Fn9494(m, 8935741)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	Fn8924(m, 0, V, 9249122, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn9438(m, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9438(m, W)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn9438(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn9438(m, Y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
r:
	l = -1
b:
	m.G0 = b + 192
	return l
i:
	aa = Fn27955(m, l0)
	a = m.M
	v = Fn27943(m, l0, 47, aa+1)
	a = m.M
	if v != 0 {
		goto s
	}
	f = l0
t:
	g = Fn27955(m, f)
	a = m.M
	if 4 <= uint32(g) {
		goto u
	}
	e = g
v:
	c = Fn9485(m, e&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if e != 0 {
		goto w
	}
x:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(ad)
	if e != 0 {
		goto y
	}
z:
	ag = 25635220
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto A
	}
	n = z
B:
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	aj = *(*int32)(unsafe.Add(a, _consts[43]))
	A = *(*int32)(unsafe.Add(a, uint32(o+(aj|n)<<2)))
	if A == -1 {
		goto C
	}
	p = A + o
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B == c {
		r = p
		goto g
	}
	j = p
	k = B
D:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ak != n {
		goto c
	}
	if k == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != al {
		goto c
	}
	am = Fn27942(m, k+16, c+16, C)
	a = m.M
	if am == 0 {
		r = j
		goto g
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D == -1 {
		goto E
	}
	q = D + o
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E != c {
		j = q
		k = E
		goto D
	}
	r = q
g:
	s = r
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	if F&128 != 0 {
		goto F
	}
	Fn9438(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	H = 0
	if s != 0 {
		l = H
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[44]))
	I = Fn11250(m, ap, 8594160, 13)
	a = m.M
	if I != 0 {
		goto G
	}
	t = 0
H:
	if t != 0 {
		goto I
	}
	L = 0
J:
	N = H
	d = L
	goto j
s:
	f = v + 1
	goto t
u:
	w = g - 3
	ab = Fn27948(m, w+f, 8632659)
	a = m.M
	if ab != 0 {
		goto K
	}
	x = w
L:
	e = x
	goto v
K:
	x = g
	goto L
a:
	return 0
w:
	base.MemoryCopy(m, h, f, e)
	goto x
y:
	i = h
M:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(af)
	y = i + 1
	if uint32(y) < uint32(h+e) {
		i = y
		goto M
	}
	goto z
A:
	ah = Fn11765(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ai
	goto B
C:
	s = 0
	goto h
E:
	s = 0
	goto h
F:
	Fn27978(m, c)
	a = m.M
	goto d
G:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	ar = *(*int32)(unsafe.Add(a, _consts[40]))
	if J != 0 {
		goto N
	}
	K = ar
O:
	t = K
	goto H
N:
	K = J
	goto O
I:
	L = t + 16
	goto J
k:
	Q = P
	goto l
m:
	if l1 == 2 {
		goto P
	}
	av = Fn9494(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = av
	u = N
	goto e
P:
	R = 0
	Fn8924(m, R, 2, 8823292, R)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	aA = Fn11843(m, b+188, 0, 8559507, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = 1
	goto e
o:
	V = U
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aF = Fn11843(m, b+188, 0, 8632645, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, u, aC, B, aD, aE, aF, X, aG, Y, Z, aH, aI, v, o int32
	var w, aJ, C, aK, aL, aM, aa, aN, ab, aO, aP, x, j, ac, p, h int32
	var e, c, aQ, aR, D, ad, ae, af, aS, ag, aT, E, q, aU, F, G int32
	var H, ah, ai, aj, I, ak, J, al, K, aV, d, am, f, L, g, an int32
	var ao, ap, k, N, y, aW, l, aq, aX, aY, ar, aZ, as, O, P, Q int32
	var R, at, a0, S, au, T, i, r, a1, a2, av, aw, a3, a4, ax, n int32
	var U, a5, z, V, s, t, a6, ay, a7, A, az, aA, a8, W, a9 int32
	aB = m.G0
	b = aB - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aC == 6 {
		v = l1
		o = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	if B&65280 != 0 {
		goto j
	}
	X = B
k:
	if X&255 == 6 {
		goto l
	}
	Y = b + 16
	Z = Fn9554(m, Y, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if Z != 0 {
		v = Y
		o = Z
		goto d
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	az = b + 16
	aA = l2
m:
	Fn11796(m, az)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	W = aA
n:
	if W == b {
		goto o
	}
f:
	m.G0 = b + 32
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aJ == 6 {
		x = l2
		j = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if C&65280 != 0 {
		goto p
	}
	aa = C
q:
	if aa&255 == 6 {
		goto r
	}
	ab = Fn9554(m, b, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		x = b
		j = ab
		goto e
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	A = b
g:
	if v != b+16 {
		W = A
		goto n
	}
	az = v
	aA = A
	goto m
j:
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	X = aF
	goto k
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = b + 16
	o = aG
	goto d
a:
	return
e:
	ac = 16
	p = j + ac
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = o + ac
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch c {
	case 0:
		z = e
		V = h
		goto h
	case 1:
		goto s
	default:
	}
	if uint32(h) < uint32(c) {
		goto b
	}
	D = h + e
	if base.B2i32(1023 < uint32(h))&base.B2i32(9 <= uint32(c)) == 0 {
		goto t
	}
	K = 0
	aV = m.G0
	d = aV - 1024
	m.G0 = d
	am = c - 1
	if uint32(D-e) <= uint32(am) {
		goto u
	}
	f = c + 1
	L = -1024
v:
	g = d + L
	*(*int32)(unsafe.Add(a, uint32(g+1052))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1048))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1044))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1036))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1032))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1028))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1024))) = f
	an = L + 32
	if an != 0 {
		L = an
		goto v
	}
	ao = 3
	ap = c & ao
	if uint32(ao) <= uint32(am) {
		goto w
	}
	P = K
x:
	Q = c - P
	R = p + P
	at = ap
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*int32)(unsafe.Add(a, uint32(d+a0<<2))) = Q
	S = 1
	au = at - S
	if au != 0 {
		Q = Q - S
		R = R + S
		at = au
		goto y
	}
z:
	T = D - c
	if uint32(T) < uint32(e) {
		goto A
	}
	i = e
B:
	r = 0
C:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+r))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+r))))
	if a1 != a2 {
		goto D
	}
	av = r + 1
	if c != av {
		r = av
		goto C
	}
	n = i
c:
	m.G0 = d + 1024
	U = n
E:
	if U == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	z = U
	V = a5
h:
	s = e - z + V
	t = Fn9485(m, s&-8+24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	ay = t + 16
	if s != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(s+ay))) = uint8(a7)
	A = x
	goto g
p:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aa = aM
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	x = b
	j = aN
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	A = x
	goto g
s:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	aR = Fn27941(m, e, aQ, h)
	a = m.M
	U = aR
	goto E
t:
	if h-c < 0 {
		goto b
	}
	ad = c - 2
	ae = D - c
	af = 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	ag = c - af
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p+ag))))
	E = e
H:
	q = Fn27941(m, E, aS, ae+af-E)
	a = m.M
	if q == 0 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q+ag))))
	if aU == aT {
		goto I
	}
J:
	al = q + 1
	if uint32(al) <= uint32(ae) {
		E = al
		goto H
	}
	goto b
I:
	F = 0
	if ad == F {
		J = F
		goto i
	}
	G = j + 17
	H = q + 1
	ah = ad
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ai == aj {
		goto L
	}
	J = ai - aj
i:
	if J == 0 {
		z = q
		V = h
		goto h
	}
	goto J
L:
	I = 1
	ak = ah - I
	if ak != 0 {
		G = G + I
		H = H + I
		ah = ak
		goto K
	}
	J = F
	goto i
u:
	n = K
	goto c
w:
	k = c
	N = K
M:
	y = p + N
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(d+aW<<(uint(l)%32)))) = k
	aq = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y+aq))))
	*(*int32)(unsafe.Add(a, uint32(d+aX<<(uint(l)%32)))) = k - aq
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(y+l))))
	*(*int32)(unsafe.Add(a, uint32(d+aY<<(uint(l)%32)))) = k - l
	ar = 3
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+ar))))
	*(*int32)(unsafe.Add(a, uint32(d+aZ<<(uint(l)%32)))) = k - ar
	as = 4
	O = N + as
	if c&-4 != O {
		k = k - as
		N = O
		goto M
	}
	if ap == 0 {
		goto z
	}
	P = O
	goto x
A:
	n = 0
	goto c
N:
	n = aw
	goto c
D:
	if c == r {
		goto O
	}
	aw = 0
	if i == T {
		n = aw
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+a3<<2)))
	ax = i + a4
	if uint32(ax) <= uint32(T) {
		i = ax
		goto B
	}
	goto N
O:
	n = i
	goto c
F:
	base.MemoryCopy(m, ay, z, s)
	goto G
o:
	Fn11796(m, W)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, w, b, n, x, y, z, o, g, A, p, B, C, D, E, F int32
	var G, H, I, q, h, J, K, L, N, i, O, r, P, Q, R, S int32
	var T, U, V, d, s, c, W, t, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, u, ak int32
	var al, am, e, v, j, k, f, an, ao int64
	_, _, _ = Z, ad, ag
	l = 0
	w = m.G0
	b = w - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	G = Fn9560(m, n, 8709037, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(I-32)))
	if q != 0 {
		goto f
	}
g:
	Fn11873(m, 8490889, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O <= 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 <= r {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = Fn27576(m, i, S+16, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
k:
	if d == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c = Fn9488(m, 1, s, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = c + 16
	e = 0
m:
	v = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	if uint64(e) < uint64(v) {
		goto n
	}
	f = e
o:
	if 0 <= f {
		goto p
	}
q:
	Z = Fn8538(m, d, b+44)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	Fn8924(m, 0, 2, 8569432, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn27566(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	x = Fn9560(m, n, 8709052, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(z-32)))
	if o != 0 {
		goto r
	}
s:
	Fn11873(m, 8490889, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if B == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E = Fn27663(m, g, p+16, D, b - -64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g != 0 {
		goto t
	}
	goto s
u:
	Fn9538(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
v:
	al = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = Fn27664(m, h, al, K, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h != 0 {
		goto v
	}
	goto g
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(am)
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = Fn27577(m, i, base.I64_extend_i32_u(r), P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	j = Fn27579(m, d, t+base.I32_wrap_i64(e), v-e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j < 0 {
		goto w
	}
	k = j + e
x:
	if 0 < j {
		e = k
		goto m
	}
	f = k
	goto o
w:
	k = -1
	goto x
d:
	ag = Fn27566(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if f == 0 {
		goto y
	}
	u = base.I32_wrap_i64(f)
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	goto b
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if f != an {
		goto d
	}
	ao = Fn27579(m, d, b+44, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= ao {
		goto d
	}
	goto q
y:
	Fn9438(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	goto b
}
func Fn9062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, as, P, Q, u, at, R, c, i, au, S, v, j, T, p int32
	var av, U, V, q, w, W, k, x, l, d, y, z, aw, A, ax, B int32
	var ay, X, Y, az, r, C, Z, aa, ab, aA, g, aB, aC, aD, D, n int32
	var e, E, F, aE, G, aF, H, aG, ac, ad, aH, s, I, ae, af, J int32
	var aI, ag, aJ, aK, aL, aM, aN, ah, f, o, aO, ai, aP, aQ, aR, aS int32
	var t, aT, aj, aU, aV, aW, aX, ak, al, aY, aZ, am, K, L, an, ao int32
	var N, a0, O, h int32
	var ap, a1, aq int64
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if as&1 != 0 {
		goto j
	}
	P = 25633796
k:
	ap = int64(*(*int32)(unsafe.Add(a, uint32(P))))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Q + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	at = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = u + at
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = R
	c = u
	i = R
l:
	if uint32(i) <= uint32(c) {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = c + au
	v = Fn27941(m, S, 38, i-S)
	a = m.M
	if l2 != 0 {
		goto f
	}
	if v != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i - c
e:
	am = *(*int32)(unsafe.Add(a, _consts[46]))
	if am != 0 {
		goto m
	}
	K = 0
n:
	if l2 != 0 {
		h = K
		goto b
	}
	if am != 0 {
		h = K
		goto b
	}
	L = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = an + 16
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == N {
		h = L
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = a0 - N
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = O
	if O == 0 {
		h = L
		goto b
	}
	base.MemoryCopy(m, ao, N, O)
	h = L
b:
	m.G0 = b + 32
	return h
j:
	P = 25634696
	goto k
o:
	h = -1
	goto b
f:
	if v != 0 {
		goto p
	}
	j = i
q:
	T = j - c
	p = Fn27941(m, c, 61, T)
	a = m.M
	if p == 0 {
		goto r
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(av)
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = p + 1
	q = U
	w = p - U
	W = V
	k = j - V
s:
	if w != 0 {
		goto t
	}
	ab = q
u:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aA)
	g = Fn9495(m, W, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	aC = *(*int32)(unsafe.Add(a, _consts[46]))
	if aC != 0 {
		goto v
	}
	if k != 0 {
		goto w
	}
	ag = 0
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, _consts[47]))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 0, aJ, b+12, ag, b+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto y
	}
z:
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aV != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = j + base.B2i32(j != ak)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aq = a1 + 1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aq
	if uint64(ap) < uint64(aq) {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aZ == 0 {
		c = al
		i = ak
		goto l
	}
B:
	goto o
p:
	j = v
	goto q
r:
	q = c
	w = T
	W = 9355702
	k = 0
	goto s
t:
	x = w
	l = q
	d = q
C:
	y = x - 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if z == 43 {
		goto D
	}
	if uint32(y) < 2 {
		goto c
	}
	if z != 37 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ax = Fn27805(m, A)
	a = m.M
	if ax == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ay = Fn27805(m, B)
	a = m.M
	if ay == 0 {
		goto c
	}
	X = 6
	Y = 9
	az = int32(uint32(B)>>(uint(X)%32))*Y + (B&15 | (int32(uint32(A)>>(uint(X)%32))*Y+A)<<4)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(az)
	r = x - 3
	C = d + 2
g:
	Z = 1
	aa = l + Z
	if r != 0 {
		x = r
		l = aa
		d = C + Z
		goto C
	}
	ab = aa
	goto u
D:
	aw = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aw)
	r = y
	C = d
	goto g
c:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(z)
	r = y
	C = d
	goto g
a:
	return 0
v:
	Fn9438(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
w:
	if k != 0 {
		goto E
	}
	J = g
F:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aI)
	ag = J - g
	goto x
E:
	D = k
	n = g
	e = g
G:
	E = D - 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F == 43 {
		goto H
	}
	if uint32(E) < 2 {
		goto d
	}
	if F != 37 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aF = Fn27805(m, G)
	a = m.M
	if aF == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aG = Fn27805(m, H)
	a = m.M
	if aG == 0 {
		goto d
	}
	ac = 6
	ad = 9
	aH = int32(uint32(H)>>(uint(ac)%32))*ad + (H&15 | (int32(uint32(G)>>(uint(ac)%32))*ad+G)<<4)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aH)
	s = D - 3
	I = e + 2
h:
	ae = 1
	af = n + ae
	if s != 0 {
		D = s
		n = af
		e = I + ae
		goto G
	}
	J = af
	goto F
H:
	aE = 32
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aE)
	s = E
	I = e
	goto h
d:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	s = E
	I = e
	goto h
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 2 <= uint32(f) {
		goto I
	}
	if f == 0 {
		goto J
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[48])))
	t = aS
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aT&64 != 0 {
		goto K
	}
	aj = 262
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn9058(m, aN, b+16, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
I:
	o = Fn9488(m, f, 1, 24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ai = o + 16
	if f != 0 {
		goto M
	}
N:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ai))) = uint8(aP)
	t = o
	goto i
M:
	base.MemoryCopy(m, ai, ah, f)
	goto N
J:
	aQ = *(*int32)(unsafe.Add(a, _consts[40]))
	t = aQ
	goto i
K:
	aj = 6
	goto L
A:
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn8924(m, 0, 2, 9219003, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto B
m:
	K = -1
	goto n
}
func Fn9065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, G, b, H, I, J, j, k, n, K, o, d, e, L, p, N int32
	var O, P, Q, R, S, q, r, T, f, s, t, u, U, g, V, c int32
	var h, W, v, X, Y, Z, aa, ab, ac, w, x, ad, l, y, z, A int32
	var B, ae, C, af, ag, ah, ai, aj, ak, al, am, an, D, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, E, aA, F, aB, aC int32
	_, _, _, _ = ah, al, as, ax
	i = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	if l1 == i {
		goto g
	}
h:
	I = Fn11253(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	if j != 0 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if T == 0 {
		goto k
	}
	f = l0
	s = i
l:
	t = 43
	u = Fn27947(m, f, t)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if U == t {
		goto m
	}
	g = 0
n:
	if g != 0 {
		goto o
	}
	V = Fn27955(m, f)
	a = m.M
	c = V
p:
	h = Fn9485(m, c&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = h + 16
	if c != 0 {
		goto q
	}
r:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Z = Fn11300(m, Y, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto s
	}
c:
	w = 1
	x = s + w
	if g != 0 {
		f = g + w
		s = x
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[49]))
	l = ad
	y = x
t:
	if l != 0 {
		A = l
		goto d
	}
	z = y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
e:
	if l1 == 0 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an != 7 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, _consts[50]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+200))
	as = Fn11285(m, ap, ar, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, _consts[50]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+204))
	ax = Fn11285(m, au, aw, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if az == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aA - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
g:
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	if H == 0 {
		goto b
	}
	goto h
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	C = 25636192
	af = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+200))
	ah = Fn11285(m, C, ag, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[50]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+204))
	al = Fn11285(m, C, ak, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto e
i:
	if j <= 0 {
		A = j
		goto d
	}
	k = 0
	n = i
v:
	K = *(*int32)(unsafe.Add(a, _consts[51]))
	o = *(*int32)(unsafe.Add(a, uint32(K+k)))
	d = Fn27955(m, o)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto w
	}
x:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = Fn11300(m, O, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto y
	}
z:
	q = n + 1
	r = *(*int32)(unsafe.Add(a, _consts[49]))
	if q < r {
		k = k + 4
		n = q
		goto v
	}
	l = r
	y = 0
	goto t
w:
	base.MemoryCopy(m, p, o, d)
	goto x
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto z
k:
	z = i
	goto u
m:
	g = u
	goto n
o:
	c = g - f
	goto p
q:
	base.MemoryCopy(m, v, f, c)
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aG, c, aH, g, aI, e, E, aJ, aK, aL, aM, aN, r, aO, aP, aQ int32
	var p, aR, F, aS, s, d, aT, aU, G, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, H, a9, I, J, ba, bb, K, L, bc int32
	var bd, be, bf, bg, bh, bi, bj, N, bk, t, O, P, bl, l, bm, bn int32
	var bo, bp, bq, n, u, br, f, h, bs, bt, v, Q, w, R, S, T int32
	var U, x, V, W, X, Y, Z, aa, ab, ac, ad, y, i, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, o, z, aq, ar, bu, as, bv int32
	var at, au, A, av, j, B, aw, bw, ax, C, ay, bx, az, D, aA, k int32
	var aB, aC, by, aD, aE, aF, bz, q, b int32
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = aG + l2*28
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = aH + l2*36
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l3 == aI {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bd != l3 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch be - 22 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	b = 0
b:
	return b
g:
	e = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch E - 22 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a
	case 9:
		goto k
	default:
	}
	switch E - 68 {
	case 0:
		goto l
	default:
		goto a
	case 3:
		b = e
		goto b
	}
j:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bb != 8 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if K == 0 {
		b = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L < 0 {
		b = e
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(K+L*24))))
	if bc&128 == 0 {
		goto a
	}
	b = e
	goto b
k:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	switch a4 - 1 {
	case 0:
		goto m
	default:
		goto a
	case 7:
		goto n
	}
l:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	switch aJ {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	s = 0
f:
	d = s
q:
	if d == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+252))
	if aU != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+240))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+64))
	if aV != 7274 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aW != 7275 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a3&4179 != 4096 {
		goto a
	}
	b = e
	goto b
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if aR&16 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if F&2 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aS&15 - 1 {
	case 0:
		s = p
		goto f
	default:
		goto c
	case 2:
		goto r
	}
p:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aK&2 != 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = aM + aN<<4
t:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aO != 6 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aQ = Fn9409(m, l4, l0, aP)
	a = m.M
	d = aQ
	goto q
s:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = aL
	goto t
r:
	if F&32 != 0 {
		s = p
		goto f
	}
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if I == 0 {
		b = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J < 0 {
		b = e
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I+J*24))))
	if ba&128 == 0 {
		goto a
	}
	b = e
	goto b
m:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if a5&2 != 0 {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = a7 + a8<<4
v:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a9 != 7 {
		goto a
	}
	b = e
	goto b
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = a6
	goto v
i:
	l = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bm == l {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aE == 0 {
		b = l
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF < 0 {
		b = l
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE+aF*24)))
	q = bz
e:
	if q&7 != 0 {
		b = l
		goto b
	}
	goto a
h:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	switch bf - 1 {
	case 0:
		goto x
	default:
		goto a
	case 7:
	}
	t = 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if O == 0 {
		b = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if P < 0 {
		b = t
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O+P*24))))
	if bl&128 == 0 {
		goto a
	}
	b = t
	goto b
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bg&2 != 0 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = bi + bj<<4
z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bk != 7 {
		goto a
	}
	b = 1
	goto b
y:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = bh
	goto z
w:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bn&2 != 0 {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = bp + bq<<4
B:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch u - 7 {
	case 0:
		goto C
	default:
	case 4:
		b = l
		goto b
	}
	aC = int32(1) << (uint(u) % 32)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if by != 0 {
		q = aC
		goto e
	}
	if u == 6 {
		goto D
	}
	aD = aC
E:
	q = aD
	goto e
C:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if br != 0 {
		goto F
	}
	f = -2147483520
G:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bs == 0 {
		goto H
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bt&4 != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ap == 0 {
		k = f
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	z = 24
	aq = ap * z
	ar = aq - z
	bu = base.I32_div_u_s(ar, z)
	if bu&1 != 0 {
		goto J
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if as != 0 {
		goto K
	}
	au = f
L:
	A = au
	av = o + 24
M:
	if uint32(ar) < 24 {
		k = A
		goto d
	}
	j = av
	B = A
N:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if aw != 0 {
		goto O
	}
	C = B
P:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+32))))
	if ay != 0 {
		goto Q
	}
	D = C
R:
	aA = j + 48
	if aA != o+aq {
		j = aA
		B = D
		goto N
	}
	k = D
d:
	aB = k
S:
	q = aB
	goto e
A:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = bo
	goto B
F:
	f = -1073741696
	goto G
H:
	aB = f | 536870912
	goto S
I:
	v = f | 2097152
	Q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Q == 0 {
		k = v
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	R = 4
	S = Q << (uint(R) % 32)
	T = S - 16
	U = (int32(uint32(T)>>(uint(R)%32)) + 1) & 3
	if U == 0 {
		goto T
	}
	x = w
	V = U << 4
	W = v
U:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if X != 0 {
		goto V
	}
	Y = 0
W:
	Z = Y | W
	aa = 16
	ab = x + aa
	ac = V - aa
	if ac != 0 {
		x = ab
		V = ac
		W = Z
		goto U
	}
	ad = ab
	y = Z
X:
	if uint32(T) < 48 {
		k = y
		goto d
	}
	i = ad
	ae = y
Y:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i+56))))
	if af != 0 {
		goto Z
	}
	ag = 0
aa:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+40))))
	if ah != 0 {
		goto ab
	}
	ai = 0
ac:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i+24))))
	if aj != 0 {
		goto ad
	}
	ak = 0
ae:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if al != 0 {
		goto af
	}
	am = 0
ag:
	an = ag | (ai | (ak | (am | ae)))
	ao = i - -64
	if ao != w+S {
		i = ao
		ae = an
		goto Y
	}
	k = an
	goto d
T:
	ad = w
	y = v
	goto X
V:
	Y = int32(1024) << (uint(X) % 32)
	goto W
Z:
	ag = int32(1024) << (uint(af) % 32)
	goto aa
ab:
	ai = int32(1024) << (uint(ah) % 32)
	goto ac
ad:
	ak = int32(1024) << (uint(aj) % 32)
	goto ae
af:
	am = int32(1024) << (uint(al) % 32)
	goto ag
J:
	A = f
	av = o
	goto M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bv != 0 {
		goto ah
	}
	at = 4194304
ai:
	au = int32(int64(int32(1024)<<(uint(as)%32))|int64(at)) | f
	goto L
ah:
	at = 8388608
	goto ai
O:
	bw = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if bw != 0 {
		goto aj
	}
	ax = 4194304
ak:
	C = int32(int64(int32(1024)<<(uint(aw)%32))|int64(ax)) | B
	goto P
aj:
	ax = 8388608
	goto ak
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if bx != 0 {
		goto al
	}
	az = 4194304
am:
	D = int32(int64(int32(1024)<<(uint(ay)%32))|int64(az)) | C
	goto R
al:
	az = 8388608
	goto am
D:
	aD = -2147483584
	goto E
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, o, p, c, q, r, P, Q, R, S, s, T, t, d, U, u int32
	var V, W, v, w, x, y, X, e, b, f, z, Y, g, A, Z, h int32
	var B, aa, ab, i, C, ac, j, D, ad, E, F, ae, af, k, G, ag int32
	var l, H, ah, I, n, J, ai, aj, ak, K, L, N int32
	O = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	o = O + l3<<5
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == 0 {
		goto b
	}
	c = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = l2 + int32(uint32(q)>>3)&536870908
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(P) | int64(int32(1)<<(uint(q)%32)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q < 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+56))
	v = W
e:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		c = w
		goto c
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 0 <= x {
		goto f
	}
g:
	return
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s = *(*int32)(unsafe.Add(a, uint32(R+S*56)+20))
	if s == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+64))
	t = s
	d = 0
h:
	U = *(*int32)(unsafe.Add(a, uint32(T+d)))
	if l3 == U {
		V = *(*int32)(unsafe.Add(a, uint32(c)+56))
		v = V + d
		goto e
	}
	u = t - 1
	if u != 0 {
		t = u
		d = d + 4
		goto h
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = x
i:
	b = X + e*36
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 <= f {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= g {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 <= h {
		goto n
	}
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y+e*28)+24)))
	if ab == 137 {
		goto p
	}
	F = e + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(ae) <= uint32(F) {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y+F*28)+24)))
	if af != 137 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 <= k {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= l {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto a
	}
	n = I
u:
	J = l2 + int32(uint32(n)>>3)&536870908
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = int32(int64(ai) | int64(int32(1)<<(uint(n)%32)))
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if l3 != aj {
		goto v
	}
	L = 24
w:
	N = *(*int32)(unsafe.Add(a, uint32(L+b)))
	if 0 <= N {
		e = N
		goto i
	}
	goto g
j:
	z = l2 + int32(uint32(f)>>3)&536870908
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(Y) | int64(int32(1)<<(uint(f)%32)))
	goto k
l:
	A = l2 + int32(uint32(g)>>3)&536870908
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = int32(int64(Z) | int64(int32(1)<<(uint(g)%32)))
	goto m
n:
	B = l2 + int32(uint32(h)>>3)&536870908
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(aa) | int64(int32(1)<<(uint(h)%32)))
	goto o
p:
	i = *(*int32)(unsafe.Add(a, uint32(b-16)))
	if 0 <= i {
		goto x
	}
y:
	j = *(*int32)(unsafe.Add(a, uint32(b-24)))
	if 0 <= j {
		goto z
	}
A:
	E = *(*int32)(unsafe.Add(a, uint32(b-20)))
	if 0 <= E {
		n = E
		goto u
	}
	goto a
x:
	C = l2 + int32(uint32(i)>>3)&536870908
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = int32(int64(ac) | int64(int32(1)<<(uint(i)%32)))
	goto y
z:
	D = l2 + int32(uint32(j)>>3)&536870908
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = int32(int64(ad) | int64(int32(1)<<(uint(j)%32)))
	goto A
q:
	G = l2 + int32(uint32(k)>>3)&536870908
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(ag) | int64(int32(1)<<(uint(k)%32)))
	goto r
s:
	H = l2 + int32(uint32(l)>>3)&536870908
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(ah) | int64(int32(1)<<(uint(l)%32)))
	goto t
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak == l3 {
		goto B
	}
	K = 32
C:
	L = K
	goto w
B:
	K = 28
	goto C
}
func Fn9449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, N, c, g, b, O, P, v, w, Q, R, h, x, S, i, T int32
	var U, V, y, j, k, l, z, A, B, C, W, X, Y, Z, aa, ab int32
	var ac, D, ad, ae, af, E, ag, f, ah, ai, aj, n, F, G, e, o int32
	var ak, al, p, H, am, an, d, q, ao, r, ap, s, I, J, K, L int32
	var t, aq, ar, as int32
	_, _ = Q, aa
	u = 0
	N = m.G0
	c = N - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	b = (l1 + g - 1) & (u - g)
	if uint32(b) < uint32(l1) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(uint32(w) <= uint32(v))&base.B2i32(uint32(b) <= uint32(v-w)) != 0 {
		goto b
	}
	Q = Fn9439(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(x&1 == 0)&base.B2i32(uint32(S-i) < uint32(b)) != 0 {
		goto g
	}
	if base.B2i32(uint32(b) <= uint32(h-i))&base.B2i32(uint32(i) <= uint32(h)) != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[46]))
	if T == 0 {
		goto h
	}
	y = x
i:
	if y&255 != 0 {
		t = 0
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, j, b, 2097152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if D != 0 {
		f = D
		goto d
	}
k:
	ae = Fn9439(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	E = Fn9479(m, l0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	f = E
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = aj + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(n) < uint32(F) {
		goto l
	}
	G = n
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto n
	}
	am = Fn9447(m, l0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if q != 0 {
		goto p
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	r = ao + b
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = r
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = ap + b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	I = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(r) < uint32(I) {
		goto r
	}
	J = r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(s) < uint32(K) {
		goto t
	}
	L = s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	t = f
c:
	m.G0 = c + 48
	return t
v:
	Fn9435(m, 8903246)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9445(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9444(m, l0, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn9433(m, O, 9228094, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		t = u
		goto c
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	Fn9442(m, c+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	y = V
	goto i
j:
	k = Fn27982(m, 2097152, b)
	a = m.M
	if k == 0 {
		goto w
	}
	if b != 0 {
		goto x
	}
y:
	f = k
	goto d
w:
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	if z == 0 {
		goto z
	}
	B = z
A:
	if uint32(l) <= 76 {
		goto B
	}
	C = 0
C:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[54]))))
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	Y = Fn27816(m, W+24457136, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = Fn27900(m, Z, 9311865, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto k
z:
	A = 25709480
	*(*int32)(unsafe.Add(a, _consts[53])) = A
	B = A
	goto A
B:
	C = l
	goto C
x:
	base.MemoryFill(m, k, int32(0), b)
	goto y
l:
	G = F
	goto m
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	d = e
	goto o
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = ak ^ (al ^ (e + 12))
	H = 8
	if o != int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(p, H) {
		goto v
	}
	goto E
p:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	goto q
r:
	J = I
	goto s
t:
	L = K
	goto u
}
func Fn9689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, d, B, e, C, f, W, g, X, Y, D, Z, E, F, G, aa int32
	var ab, h, ac, i, j, k, l, H, n, ad, o, ae, af, I, ag, J int32
	var K, L, ah, ai, aj, ak, al, p, am, q, an, r, ao, ap, aq, s int32
	var N, ar, as, at, au, t, av, u, aw, v, ax, ay, az, O, w, aA int32
	var aB, P, aC, x, aD, y, aE, z, aF, aG, aH, c, Q, aI, A, b int32
	var R, aJ, aK, aL, S, aM, aN, aO, aP, aQ, aR, T, aS, aT, U, aU int32
	_, _, _, _, _, _, _ = X, ae, ao, ax, aF, aJ, aP
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 0 {
		goto b
	}
c:
	return
b:
	d = l1 + 12
	B = 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
	g = 2
f:
	X = Fn11736(m, l0, g, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = g
	F = D
	G = Z
g:
	aa = 23331
	*(*uint16)(unsafe.Add(a, uint32(F+G)+16)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = E
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ac != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(aE) {
		c = y
		Q = x
		goto k
	}
	z = y
l:
	aF = Fn11736(m, l0, z, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = z
	Q = aH
k:
	aI = 93
	*(*uint8)(unsafe.Add(a, uint32(c+Q+15))) = uint8(aI)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	b = c + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 != 0 {
		goto m
	}
	if uint32(R) <= uint32(b) {
		goto n
	}
	T = A
o:
	aS = 32
	*(*uint8)(unsafe.Add(a, uint32(T+b+15))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = b
p:
	U = B + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(U) < uint32(aU) {
		d = d + 4
		B = U
		goto d
	}
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = C + 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(W) {
		E = f
		F = e
		G = C
		goto g
	}
	g = f
	goto f
a:
	return
h:
	i = 0
	j = h + 12
q:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if i != 0 {
		goto r
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn9699(m, l0, aj, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if al != 0 {
		goto t
	}
u:
	P = i + 1
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(P) < uint32(aC) {
		i = P
		j = j + 4
		goto q
	}
	goto i
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = H + 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(ad) {
		J = l
		K = n
		L = H
		goto w
	}
	o = n
x:
	ae = Fn11736(m, l0, o, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = I
	K = o
	L = ag
w:
	ah = 8236
	*(*uint16)(unsafe.Add(a, uint32(J+L)+16)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = K
	goto s
v:
	o = 2
	goto x
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(an) {
		s = q
		N = p
		goto z
	}
	r = q
A:
	ao = Fn11736(m, l0, r, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r
	N = aq
z:
	ar = 40
	*(*uint8)(unsafe.Add(a, uint32(s+N+15))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = s
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn9688(m, l0, at, 0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(aw) {
		O = t
		w = u
		goto C
	}
	v = u
D:
	ax = Fn11736(m, l0, v, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = az
	w = v
C:
	aA = 41
	*(*uint8)(unsafe.Add(a, uint32(O+w+15))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = w
	goto u
y:
	r = 1
	goto A
B:
	v = 1
	goto D
j:
	z = 1
	goto l
m:
	if uint32(R) <= uint32(b) {
		goto E
	}
	S = A
F:
	aM = 10
	*(*uint8)(unsafe.Add(a, uint32(S+b+15))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b
	Fn9693(m, l0, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto p
E:
	aJ = Fn11736(m, l0, b, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aL
	goto F
n:
	aP = Fn11736(m, l0, b, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aR
	goto o
}
func Fn9969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, D, E, F, c, G, H, d, I, J, K, L, k, N, O, P int32
	var l, n, Q, o, R, S, T, U, V, W, X, p, f, Y, g, h int32
	var Z, e, q, aa, r, ab, s, ac, ad, ae, i, t, u, b, af, j int32
	var ag, ah, v, w, ai, x, y, aj, ak, z, A, al, B, am, an int32
	var ao int64
	_, _ = T, W
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto g
	}
	E = Fn27955(m, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[55]))
	c = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l1, E, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = m.G0
	d = H - 16
	m.G0 = d
	if l2 == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 6 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if K&64 != 0 {
		goto d
	}
	Fn9838(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if k == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N != 2 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	P = *(*int32)(unsafe.Add(a, uint32(O+k)))
	l = P + 12
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q&64 != 0 {
		goto i
	}
	o = 262
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 4 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = Fn11284(m, n, V, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	p = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f == 0 {
		i = p
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	g = Y << 1 & 8
	h = 24
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	e = Z + ((h-g)*f + g) - h
	q = f
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aa != 0 {
		goto m
	}
n:
	s = q - 1
	if s != 0 {
		e = e + (g - h)
		q = s
		goto l
	}
	i = p
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 11
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 != 0 {
		goto o
	}
	u = 104
p:
	b = Fn9436(m, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	j = 64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1028
	*(*int64)(unsafe.Add(a, uint32(b))) = 940597837825
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah&j != 0 {
		goto q
	}
	v = 262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	if ag&64 != 0 {
		goto s
	}
	w = 262
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	if l2 != 0 {
		goto u
	}
	x = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	y = Fn9643(m, l0, c, d, 1, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = 64
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ak | z
	m.G0 = d + 16
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&z != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	B = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto b
	}
	if A&128 != 0 {
		goto w
	}
	Fn9438(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	an = m.G0
	m.G0 = an + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	l = l0 + 312
	goto h
i:
	o = 6
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = Fn11299(m, n, S, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
x:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	i = ae + 1
	goto f
m:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if ab&64 != 0 {
		goto x
	}
	goto n
o:
	u = 128
	goto p
q:
	v = 6
	goto r
s:
	w = 6
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	x = b + 104
	goto v
w:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn9972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, b, D, E, av, F, aw, ax, f, g, c, ay, G, az, q, r int32
	var H, I, J, h, K, i, L, N, aA, O, aB, aC, s, aD, P, Q int32
	var aE, R, S, t, u, aF, aG, T, aH, aI, j, d, aJ, U, aK, v int32
	var w, V, W, X, k, Y, l, Z, aa, aL, aM, ab, ac, aN, aO, x int32
	var aP, ad, ae, aQ, af, ag, ah, n, e, aR, ai, aS, y, z, aj, ak int32
	var al, o, am, p, an, ao, aT, aU, A, ap, aV, aW, B, aX, aq, ar int32
	var aY, C, as, aZ, a0, a1, a2, a3, a4, a5, at, a6, a7, a8 int32
	au = m.G0
	b = au - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 25638008 {
		goto c
	}
	if D == 25638340 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E == 25638008 {
		goto c
	}
	if E != 25638340 {
		goto h
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if F == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax&-1008 == 0 {
		goto d
	}
a:
	m.G0 = b + 48
	return
d:
	Fn11207(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = b + 24
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, _consts[57]))
	if g != c {
		goto k
	}
	O = c
l:
	aB = *(*int32)(unsafe.Add(a, _consts[50]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+104))
	s = Fn9653(m, O, l1, aC, 1, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if P == 10 {
		goto m
	}
	R = s
	S = P
n:
	if S&255 == 8 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	e = *(*int32)(unsafe.Add(a, _consts[57]))
	if n != e {
		goto q
	}
	A = e
	ap = ah
r:
	aV = *(*int32)(unsafe.Add(a, _consts[50]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+104))
	B = Fn9653(m, A, ap, aW, 1, b+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aq == 10 {
		goto s
	}
	C = B
	as = aq
t:
	if as&255 == 1 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a4 != l1 {
		f = C
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	if at == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a7&-1008 != 0 {
		goto a
	}
	goto d
i:
	Fn11591(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto a
	}
b:
	return
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ay&1 != 0 {
		goto w
	}
	J = g
x:
	h = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(h == c)
	if h == c {
		i = K
		goto e
	}
	if h != 0 {
		J = h
		goto x
	}
	i = K
e:
	L = i
y:
	if L&1 != 0 {
		goto z
	}
	N = 25637984
A:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA
	goto l
w:
	G = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if G == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+288))
	q = az
	r = G - 1
C:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == c)
	if H == c {
		i = I
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto C
	}
	i = I
	goto e
B:
	L = 0
	goto y
z:
	N = 25637860
	goto A
m:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aE
	goto n
o:
	t = R
D:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == aF {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = *(*int32)(unsafe.Add(a, _consts[57]))
	if j != d {
		goto F
	}
	ab = u
	ac = d
G:
	aN = *(*int32)(unsafe.Add(a, _consts[50]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+104))
	x = Fn9653(m, ac, ab, aO, 1, b+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ad == 10 {
		goto H
	}
	af = x
	ag = ad
I:
	if ag&255 == 8 {
		t = af
		goto D
	}
	goto p
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = aG - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	if T == 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aI&-1008 == 0 {
		goto d
	}
	goto a
J:
	Fn11591(m, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
F:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aJ&1 != 0 {
		goto K
	}
	X = j
L:
	k = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(k == d)
	if k == d {
		l = Y
		goto f
	}
	if k != 0 {
		X = k
		goto L
	}
	l = Y
f:
	Z = l
M:
	if Z&1 != 0 {
		goto N
	}
	aa = 25637984
O:
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = aM
	ac = aL
	goto G
K:
	U = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if U == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+288))
	v = aK
	w = U - 1
Q:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = base.B2i32(V == d)
	if V == d {
		l = W
		goto f
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto Q
	}
	l = W
	goto f
P:
	Z = 0
	goto M
N:
	aa = 25637860
	goto O
H:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	af = ae + 8
	ag = aQ
	goto I
q:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aR&1 != 0 {
		goto R
	}
	al = n
S:
	o = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(o == e)
	if o == e {
		p = am
		goto g
	}
	if o != 0 {
		al = o
		goto S
	}
	p = am
g:
	an = p
T:
	if an&1 != 0 {
		goto U
	}
	ao = 25637984
V:
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aT
	ap = aU
	goto r
R:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if ai == 0 {
		goto W
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+288))
	y = aS
	z = ai - 1
X:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = base.B2i32(aj == e)
	if aj == e {
		p = ak
		goto g
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto X
	}
	p = ak
	goto g
W:
	an = 0
	goto T
U:
	ao = 25637860
	goto V
s:
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	C = ar + 8
	as = aY
	goto t
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, _consts[50]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+104))
	Fn9644(m, A, aZ, a1, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3 - 1
	goto a
v:
	Fn11591(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, d, w, x, y, z, k, A, f, l, B, C, D, n, E, F int32
	var G, H, g, o, I, J, K, L, N, O, P, e, Q, R, S, h int32
	var p, T, U, q, V, W, X, r, Y, Z, aa, i, s, ab, ac, ad int32
	var ae, af, b int32
	var c, t, j, u float64
	v = m.G0
	d = v - 16
	m.G0 = d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch w {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	case 5:
		goto o
	case 9:
		goto p
	}
	Fn10540(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
c:
	b = 1
a:
	m.G0 = d + 16
	return b
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	b = 4
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = 4
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 == 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	Fn11863(m, 2, 9241943, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Z&64 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	s = aa - i
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	switch s {
	case 0:
		goto s
	case 1:
		goto e
	default:
		b = i
		goto a
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&64 == 0 {
		goto t
	}
u:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto v
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto w
	}
	e = base.I32_trunc_sat_f64_s(c)
f:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(c, base.F64_convert_i32_s(e)) != 0 {
		goto d
	}
	Fn11643(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&64 != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 1
	p = S - h
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	switch p {
	case 0:
		goto x
	case 1:
		goto g
	default:
		b = h
		goto a
	}
h:
	if n&64 == 0 {
		goto y
	}
z:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if G&64 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 1
	o = H - g
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	switch o {
	case 0:
		goto A
	case 1:
		goto i
	default:
		b = g
		goto a
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = D
	goto h
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x&64 == 0 {
		goto B
	}
C:
	Fn10093(m, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&64 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	l = A - f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	switch l {
	case 0:
		goto D
	case 1:
		goto j
	default:
		b = f
		goto a
	}
B:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	goto C
b:
	return 0
j:
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	if C == 0 {
		n = k
		goto h
	}
	goto c
D:
	Fn11314(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = f
	goto a
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
	goto z
i:
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	b = 6
	goto a
A:
	Fn11314(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = g
	goto a
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	goto u
v:
	Fn11644(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	e = 0
	goto f
w:
	Fn11644(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	t = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto E
	}
	u = j
F:
	e = base.I32_trunc_sat_f64_u(u)
	goto f
E:
	u = base.F64_add(base.F64_ceil(j), t)
	goto F
g:
	U = *(*int32)(unsafe.Add(a, _consts[36]))
	if U != 0 {
		goto G
	}
	q = 4
H:
	b = q
	goto a
x:
	Fn11314(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = h
	goto a
G:
	q = 1
	goto H
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + 1
	goto r
e:
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	if ac != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	b = 4
	goto a
s:
	Fn11314(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	b = i
	goto a
}
func Fn10362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, i, k, r, s, t, f, d, G, u, H, I, J, K int32
	var c, l, L, N, O, P, b, Q, R, S, T, U, v, V, W, g int32
	var e, X, Y, j, w, x, Z, aa, h, ab, ac, ad, ae, af, n, ag int32
	var ah, o, y, ai, aj, ak, p, al, z, am, A, an, ao, ap, aq, q int32
	var ar, B, as, C, at, au, av, aw, ax, ay int32
	_ = ad
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if k != 7 {
		goto j
	}
	f = i
k:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(G) < 2 {
		goto l
	}
	u = Fn11278(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		g = u
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J - 1
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
c:
	e = Fn11300(m, g, 25636024)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if w&6 != 0 {
		goto n
	}
	switch w - 1 {
	case 0:
		goto o
	default:
		h = 0
	case 7:
		goto p
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[58])))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, e, e, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ah
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if y&65280 == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
g:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if al == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = m.G0
	m.G0 = ay + 32
	return ax + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ap&6 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ar == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 1
	goto b
h:
	if l == 8 {
		goto q
	}
	if uint32(l) <= 2 {
		goto r
	}
	Fn10354(m, c, 0, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
j:
	if k != 10 {
		c = i
		l = k
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = r + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if t != 7 {
		c = s
		l = t
		goto h
	}
	f = s
	goto k
l:
	g = d
	goto c
a:
	return 0
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn10353(m, L, 0, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
r:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto s
	}
t:
	b = Fn11253(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if R != 2 {
		g = b
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	v = U - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		g = b
		goto c
	}
	Fn11314(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
s:
	Fn10091(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto t
m:
	Fn10086(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
n:
	h = l0 + j
	goto d
p:
	x = l0 + j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Z != 0 {
		h = x
		goto d
	}
	Fn10097(m, j, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = 25636024
	goto d
o:
	h = j
	goto d
}
func Fn10473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, y, e, ag, f, ah, g, ai, aj, z, ak, al, am, an, k, ao int32
	var l, A, n, h, ap, aq, B, ar, as, i, C, at, au, D, o, p int32
	var q, E, c, F, G, H, I, av, J, aw, K, L, ax, N, ay, r int32
	var az, aA, aB, aC, s, t, O, P, Q, u, R, S, T, U, aD, V int32
	var aE, W, X, v, Y, aF, d, aG, Z, aa, w, x, ab, b, ac, aH int32
	var aI, aJ, ad, aK, ae, af, aL, aM int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ah == 6 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 0 {
		goto f
	}
g:
	am = Fn11646(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+k<<2))) = am
	ao = *(*int32)(unsafe.Add(a, _consts[36]))
	if ao == 0 {
		D = k
		goto b
	}
	l = k
	A = j
	n = e
h:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		i = l
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	B = aq - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		i = l
		goto c
	}
	Fn9438(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = as
c:
	C = A + 1
	if uint32(C) <= uint32(i) {
		l = i
		A = C
		n = n + 4
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	return au
b:
	o = 1
	p = D + o
	if uint32(p) <= uint32(o) {
		goto i
	}
	q = p
j:
	E = q & 3
	if uint32(p) < 4 {
		goto k
	}
	c = e
	F = 0
	G = 512
	H = j
l:
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(c+K)))
	ax = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+12))
	r = av + (aw + (ax + (ay + F)))
	az = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = az & (aA & (aB & (G & aC)))
	t = H + K
	if q&-4 != t {
		c = c + 16
		F = r
		G = s
		H = t
		goto l
	}
	if E == 0 {
		v = r
		Y = s
		goto m
	}
	O = r
	P = s
	Q = t
n:
	u = l0 + (y + Q<<2)
	R = O
	S = P
	T = E
o:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = aD + R
	aE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = S & aE
	X = T - 1
	if X != 0 {
		u = u + 4
		R = V
		S = W
		T = X
		goto o
	}
	v = V
	Y = W
m:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = Fn9485(m, v&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	aa = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y | 22
	w = d + 16
	x = e
	ab = Z
p:
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 0 {
		goto q
	}
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aI&64 != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	ae = w + aH
	af = ab + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(af) <= uint32(aL) {
		w = ae
		x = x + 4
		ab = af
		goto p
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aM)
	return l1 + 28
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ai&64 == 0 {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+z<<2))) = g
	D = z
	goto b
s:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
	goto t
f:
	Fn10093(m, l0)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto g
	}
a:
	return 0
i:
	q = o
	goto j
k:
	O = 0
	P = 512
	Q = j
	goto n
q:
	base.MemoryCopy(m, w, b+16, ac)
	goto r
}
func Fn10484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, t, i, l, z, n, A, g, j, c, B, C, o, k, D int32
	var Q, E, u, v, R, S, p, e, h, q, r, T, F, U, V, w int32
	var x, W, X, G, H, Y, y, I, Z, s, aa, J, f, ab, ac, ad int32
	var K, ae, af, L, ag, d, ah, ai, aj, N, ak, O, al, am, an, ao int32
	var ap, aq, ar int64
	P = m.G0
	b = P - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto h
	}
	if i != 8 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto j
	}
	A = b
k:
	p = n
	e = l0 + t
	h = A
	q = base.B2i32(n == 0)
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r == 0 {
		goto m
	}
	if r&65280 == 0 {
		s = e
		goto d
	}
	if r&255 != 10 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = G + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if Y == 0 {
		s = H
		goto d
	}
	y = H
o:
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
	s = y
d:
	ap = *(*int64)(unsafe.Add(a, uint32(s)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if q != 0 {
		goto p
	}
	J = p
q:
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = ap
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, _consts[59]))
	if ah == l0 {
		goto r
	}
e:
	if b != d {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aj == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ak - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
c:
	an = Fn10483(m, l0, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.G0 = b + 16
	return an
s:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 10 {
		goto t
	}
	ar = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ar
	d = c
	goto a
f:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if D != 0 {
		goto u
	}
	v = C
v:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if R != 1 {
		d = k
		goto a
	}
	if E&65280 == 0 {
		d = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
	d = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto w
	}
	c = b
x:
	B = base.B2i32(j == 0)
	if i == 8 {
		p = j
		e = g
		h = c
		q = B
		goto l
	}
	if i&3 == 0 {
		goto s
	}
	C = j
	o = g
	k = c
	D = B
	goto f
h:
	g = l0 + t
	goto g
i:
	if i != 1 {
		g = 0
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto y
	}
	z = b
z:
	C = l
	o = t
	k = z
	D = base.B2i32(l == 0)
	goto f
y:
	z = l
	goto z
j:
	A = n
	goto k
w:
	c = j
	goto x
u:
	v = b
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if q != 0 {
		goto A
	}
	F = p
B:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	d = h
	goto a
b:
	return 0
A:
	F = b
	goto B
n:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if U&4097 != 0 {
		y = e
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if q != 0 {
		goto C
	}
	x = p
D:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if W&-1008 == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	d = h
	goto a
C:
	x = b
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11207(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto F
p:
	J = b
	goto q
t:
	aq = *(*int64)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aq
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	K = ad - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		goto G
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if af == 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
	d = c
	goto a
G:
	Fn9481(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	d = c
	goto a
r:
	Fn11604(m, l0, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn10555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, f, d, I, h, j, p, q, r, g, e, J, s, K, L, N int32
	var O, b, t, P, Q, R, S, T, U, V, i, W, X, Y, u, Z int32
	var aa, v, ab, ac, ad, ae, w, af, ag, ah, ai, aj, ak, x, k, al int32
	var am, y, l, z, A, an, B, C, ao, ap, D, aq, E, ar, as, at int32
	var n, au, av, aw int32
	var c, F, o, G float64
	_, _, _, _ = Q, ac, ai, au
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if j != 7 {
		goto i
	}
	g = h
j:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(J) < 2 {
		goto k
	}
	s = Fn11278(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 != 0 {
		b = s
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N - 1
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	b = O
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 6 {
		goto l
	}
	v = d
m:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = Fn11308(m, b, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aw + 28
c:
	au = Fn11311(m, b, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
f:
	if k == 0 {
		goto n
	}
	y = x
	l = k
o:
	z = l & 255
	if z != 8 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq == 1 {
		goto q
	}
	E = 0
r:
	ar = *(*int32)(unsafe.Add(a, uint32(D)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	m.T0[as].(func(*base.Module, int32, int32))(m, D, d+E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
i:
	if j != 10 {
		x = h
		k = j
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r != 7 {
		x = q
		k = r
		goto f
	}
	g = q
	goto j
k:
	b = e
	goto e
a:
	return 0
s:
	Fn10552(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	Fn11863(m, 2, 9241943, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ai = Fn11311(m, b, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	switch t - 1 {
	case 0:
	case 1:
		n = 0
		goto c
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
		goto s
	case 8:
		goto t
	}
	v = 25641172
	goto m
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S&64 == 0 {
		goto x
	}
y:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto z
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		goto d
	}
	Fn11643(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	u = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto h
	}
	Fn11314(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	n = 1
	goto c
v:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = Fn11311(m, b, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 1
	goto y
z:
	Fn11644(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	goto g
A:
	Fn11644(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(o, float64(0)) != 0 {
		goto B
	}
	G = o
C:
	i = base.I32_trunc_sat_f64_u(G)
	goto g
B:
	G = base.F64_add(base.F64_ceil(o), F)
	goto C
h:
	aa = *(*int32)(unsafe.Add(a, _consts[36]))
	if aa == 0 {
		n = i
		goto c
	}
	goto b
n:
	Fn10091(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	y = 25636024
	l = am
	goto o
p:
	if z == 6 {
		goto D
	}
	B = l & 255
	if 3 <= uint32(B) {
		goto E
	}
	if B != 2 {
		goto b
	}
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
D:
	A = 0
	Fn11869(m, A, 8508018, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
E:
	C = 0
	Fn11869(m, C, 8839765, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
q:
	E = 16
	goto r
}
func Fn10640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, T, U, V, b, p, W, j, A, B, X, C, c, Y, e int32
	var Z, q, f, aa, d, D, E, ab, r, ac, ad, ae, af, ag, s, ah int32
	var t, ai, F, aj, ak, al, am, an, ao, g, G, ap, H, aq, u, i int32
	var v, I, ar, J, w, K, k, l, as, L, at, au, N, x, O, y int32
	var n, P, av, aw, z, ax, ay, az, h, aA, aB, o, aC, aD, aE, aF int32
	var aG, Q, aH, aI int32
	var aJ int64
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + V
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + W
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 8 {
		goto k
	}
	C = j
l:
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = T + U
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y != Z {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q < 16 {
		goto n
	}
	f = q + c
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D&7296 == 0 {
		goto a
	}
	if D&128 == 0 {
		goto o
	}
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ah != 8 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if F&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = m.G0
	m.G0 = aI + 32
	return aH + 28
j:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+36))
	z = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, P, 2, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if z == 0 {
		goto r
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aG != 15 {
		Q = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto c
n:
	if 0 < q {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(G) {
		goto s
	}
	u = g
t:
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v+(I|ar)<<2)))
	if J == -1 {
		goto u
	}
	w = J + v
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if K == i {
		y = w
		goto g
	}
	k = w
	l = K
v:
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if as != I {
		goto d
	}
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != at {
		goto d
	}
	au = Fn27942(m, l+16, i+16, L)
	a = m.M
	if au == 0 {
		y = k
		goto g
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N == -1 {
		goto w
	}
	x = N + v
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O != i {
		k = x
		l = O
		goto v
	}
	y = x
g:
	n = y
h:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto a
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am&128 != 0 {
		goto x
	}
	Fn10064(m, d, 8405026)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
e:
	Fn10314(m, j, p, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
z:
	Fn10091(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto e
k:
	switch A {
	case 0:
		goto z
	default:
		goto e
	case 10:
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if X != 8 {
		goto e
	}
	C = B + 8
	goto l
o:
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	if E == 0 {
		goto A
	}
	r = E
B:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == ac {
		goto C
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ad&8 == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = Fn11543(m, af, r)
	a = m.M
	s = ag
i:
	if s != 0 {
		goto a
	}
	goto p
A:
	ab = Fn10026(m)
	a = m.M
	r = ab
	goto B
C:
	s = 1
	goto i
D:
	s = 0
	goto i
b:
	return 0
x:
	Fn10062(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto y
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ap&64 == 0 {
		goto E
	}
F:
	H = Fn11278(m, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	u = H
	goto t
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = G - 1
	goto F
u:
	n = 0
	goto h
w:
	n = 0
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	goto a
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	h = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, P, 2, e, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if b == h {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	if aF == 0 {
		Q = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
G:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aB != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if aC != 1 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(h))) = aJ
	Fn9481(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, e, K, l, L, b, h, N, O, u, P, Q, R, S, T, n int32
	var U, v, V, w, W, X, Y, o, Z, aa, ab, c, ac, ad, ae, af int32
	var ag, ah, x, ai, aj, p, ak, al, am, y, an, g, ao, z, ap, A int32
	var aq, ar, q, as, at, B, au, d, i, av, aw, C, ax, ay, az, D int32
	var r, j, aA, E, aB, aC, F, G, H, s, aD, t, aE, aF, f, I int32
	var aG, k int32
	J = m.G0
	e = J - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if L == 8 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10761(m, l, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if U == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	w = V - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Y
c:
	m.G0 = e + 16
	return k
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if av&16 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	C = aw - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto e
	}
	Fn11591(m, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[36]))
	if ay == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = az
	goto c
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	c = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, e+12, Z, o+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ak&12 != 0 {
		g = p
		goto f
	}
	if b != p {
		g = p
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = al + am
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = an
f:
	if b == g {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + z
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ap - z
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto g
	}
	Fn11591(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 2 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto m
	}
	B = q
n:
	if B != 0 {
		d = c
		goto b
	}
	Fn10109(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = c
	goto b
i:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = N + O
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if h != P {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d = Q
	goto b
a:
	return 0
l:
	ad = *(*int32)(unsafe.Add(a, _consts[36]))
	if ad == 0 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	x = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto q
	}
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = aj
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10083(m, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto p
q:
	Fn11591(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
m:
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	at = *(*int32)(unsafe.Add(a, uint32(as+q)))
	B = at
	goto n
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = j + aA + 3
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB != 1 {
		goto s
	}
	H = E
t:
	s = H << 4
	aD = *(*int32)(unsafe.Add(a, _consts[62]))
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(aD-t) < uint32(s) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = t + s
	f = t
	I = r
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aG
	k = l1 + 28
	goto c
j:
	D = i
	r = 2097928
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	D = h
	r = 0
	goto h
s:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(F) < uint32(j) {
		goto w
	}
	G = j
x:
	H = aC + E - G
	goto t
w:
	G = F
	goto x
u:
	aE = Fn10053(m, s)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = aE
	I = r | 262144
	goto v
}
func Fn10787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, k, S, T, v, U, e, d, V, W, X, Y, Z, l, w, aa int32
	var ab, n, o, ac, x, p, y, h, i, ad, z, ae, af, A, q, B int32
	var r, f, ag, ah, C, ai, aj, ak, al, j, am, D, an, ao, E, b int32
	var F, ap, aq, ar, G, H, s, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, c, g, aC, aD, I, aE, J, aF, aG, K, L, aH, aI, aJ, N int32
	var O, aK, P, aL, aM, t int32
	var u, aN, Q float64
	_, _, _, _ = X, aa, aF, aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S == 6 {
		goto k
	}
	v = Fn11646(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = v
	d = v
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if V&10 != 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if W&16 == 0 {
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = Z
p:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto q
	}
	n = w
r:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	x = *(*int32)(unsafe.Add(a, uint32(o+(ac|n)<<2)))
	if x == -1 {
		goto s
	}
	p = x + o
	y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if y == d {
		r = p
		goto f
	}
	h = p
	i = y
t:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad != n {
		goto d
	}
	if i == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != ae {
		goto d
	}
	af = Fn27942(m, i+16, d+16, z)
	a = m.M
	if af == 0 {
		r = h
		goto f
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A == -1 {
		goto u
	}
	q = A + o
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != d {
		h = q
		i = B
		goto t
	}
	r = q
f:
	f = r
g:
	if e == 0 {
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	Fn9438(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
e:
	if f == 0 {
		goto v
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 12 {
		goto w
	}
	j = f
x:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if am&1 == 0 {
		goto y
	}
	b = j
z:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if base.B2i32(F != 10) == 0 {
		goto A
	}
	switch F - 3 {
	case 0:
		goto c
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	default:
	}
H:
	c = 0
a:
	g = c ^ 1
h:
	aC = *(*int32)(unsafe.Add(a, _consts[36]))
	if aC != 0 {
		goto I
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I != 18 {
		goto J
	}
	if g&1 != 0 {
		goto K
	}
	aF = 25491588
	aG = *(*int32)(unsafe.Add(a, _consts[64]))
	K = aG - 1
	*(*int32)(unsafe.Add(a, _consts[64])) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if K == 0 {
		goto L
	}
M:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aH == 1 {
		P = L
		goto i
	}
	t = L
j:
	return t
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	e = 0
	d = T
	goto l
b:
	return 0
m:
	l = 25636192
	goto p
n:
	X = Fn10050(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto o
q:
	aa = Fn11765(m, d)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ab
	goto r
s:
	f = 0
	goto g
u:
	f = 0
	goto g
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = aj
	goto h
w:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	j = al
	goto x
y:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D == 10 {
		goto N
	}
	E = D
O:
	g = base.B2i32(1 < uint32(E&255))
	goto h
N:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	E = ao
	goto O
A:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ap + 8
	goto z
G:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	c = base.B2i32(aB != 0)
	goto a
F:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if ax == 3283 {
		goto P
	}
	ay = Fn11660(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	c = ay
	goto a
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+24))
	c = base.B2i32(au != 0)
	goto a
c:
	c = 1
	goto a
D:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if 1 < uint32(H) {
		goto c
	}
	s = 0
	if H == s {
		c = s
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if as == 48 {
		c = s
		goto a
	}
	goto c
C:
	u = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(u, u) != 0 {
		goto Q
	}
	Q = u
R:
	if base.F64_ne(Q, float64(0)) != 0 {
		goto c
	}
	goto H
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(aq != 0)
	goto a
Q:
	Fn11636(m, 18)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)))
	Q = aN
	goto R
P:
	c = 1
	goto a
I:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aD
i:
	aL = Fn10119(m, l0, P)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	t = aL
	goto j
S:
	if g&1 == 0 {
		goto T
	}
	aI = 25491588
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	N = aJ - 1
	*(*int32)(unsafe.Add(a, _consts[64])) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if N == 0 {
		goto U
	}
V:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aK != 1 {
		t = O
		goto j
	}
	P = O
	goto i
J:
	if I == 34 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&1 != 0 {
		goto W
	}
	J = 2
X:
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = J
	return l1 + 28
W:
	J = 3
	goto X
K:
	return l1 + 56
L:
	*(*int32)(unsafe.Add(a, _consts[64])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto M
T:
	return l1 + 56
U:
	*(*int32)(unsafe.Add(a, _consts[64])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto V
}
func Fn11301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, f, D, E, F, G, H, I, c, J, K, L, N, O int32
	var P, Q, i, R, S, n, T, U, V, d, W, X, Y, Z, o, p int32
	var q, j, r, aa, ab, ac, ad, s, t, u, g, ae, v, af, ag, ah int32
	var w, x, ai, aj, ak, al, y, z, am, an, ao, ap, A, aq, h, B int32
	var C int32
	var e int64
	_, _, _ = E, H, ac
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != -2147483648 {
		goto f
	}
	b = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto h
	}
	if l&8 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aa) < uint32(ab) {
		goto b
	}
	ac = Fn11287(m, l0, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = s * 24
	g = t + u
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = (ae | b) << 2
	af = *(*int32)(unsafe.Add(a, uint32(t+v)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ag+v))) = u
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ah <= b {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	h = g
	B = ak
	C = aj
l:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	return h
f:
	b = k
	goto g
c:
	y = 1
	z = b + y
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + y
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = ap + b<<4
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	h = A
	B = an
	C = ao
	goto l
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(f) {
		goto c
	}
	if uint32(f) <= uint32(int32(uint32(b)>>1)) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(D) <= uint32(int32(uint32(f)>>1)) {
		goto d
	}
	E = Fn11259(m, l0, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) <= uint32(G) {
		goto m
	}
n:
	H = Fn11266(m, l0, 0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f << 1
	goto n
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(c) {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&128 != 0 {
		goto p
	}
	if c == 8 {
		goto q
	}
	Y = Fn9485(m, c<<5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = Y
r:
	p = 0
	q = p - c<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	j = c << 3
	r = o + j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if j == p {
		goto b
	}
	base.MemoryFill(m, r+q<<2, int32(255), j)
	goto b
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&128 != 0 {
		goto s
	}
	if c == 8 {
		goto t
	}
	P = Fn9485(m, c<<4|8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = P
e:
	R = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = i - S<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
s:
	K = Fn9436(m, c<<4|8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
	goto e
t:
	N = Fn9469(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto e
p:
	U = Fn9436(m, c<<5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto r
q:
	d = Fn9472(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	X = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	e = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d - -64
	goto b
j:
	w = b + 1
	if w < b {
		goto u
	}
	x = w
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	goto k
u:
	x = 2147483647
	goto v
}
func Fn11392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, u, S, v, f, w, T, U, V, W, X, x, b, y, Y, z int32
	var Z, aa, l, ab, g, A, ac, ad, ae, af, ag, B, c, C, ah, ai int32
	var aj, h, n, D, q, ak, r, E, s, t, al, F, am, G, i, o int32
	var j, H, an, ao, ap, aq, ar, I, d, J, as, at, K, k, L, au int32
	var av, aw, ax, ay, N, e, O, az, aA, p, aB, aC, aD, P, Q int32
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn11857(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aa = *(*int32)(unsafe.Add(a, _consts[66]))
	l = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, z+16, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aj + 16
	n = 0
	Fn27733(m)
	a = m.M
	D = Fn27947(m, h, 61)
	a = m.M
	if h == D {
		goto e
	}
	q = D - h
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h+q))))
	if ak != 0 {
		i = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	if r == 0 {
		i = n
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		i = n
		goto b
	}
	s = E
	t = r + 4
f:
	al = Fn27958(m, h, s, q)
	a = m.M
	if al == 0 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 0 {
		s = G
		t = t + 4
		goto f
	}
	i = n
b:
	o = i
i:
	if o != 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if aA == 1 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, _consts[40]))
	P = aD
	Q = 6
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	return
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = f&-8 + 24
	T = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if T == 1 {
		goto n
	}
	W = Fn9485(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 22
	b = W
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	y = b + 16
	if f != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(y+f))) = uint8(Y)
	return
n:
	U = Fn9436(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 150
	b = U
	goto o
p:
	base.MemoryCopy(m, y, v+16, f)
	goto q
d:
	g = Fn27955(m, l)
	a = m.M
	A = g&-8 + 24
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if ac == 1 {
		goto r
	}
	af = Fn9485(m, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 22
	c = af
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	C = c + 16
	if g != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(C+g))) = uint8(ah)
	Fn9438(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
r:
	ad = Fn9436(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 150
	c = ad
	goto s
t:
	base.MemoryCopy(m, C, l, g)
	goto u
e:
	o = 0
	goto i
v:
	i = F + 1
	goto b
g:
	F = s + q
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if am == 61 {
		goto v
	}
	goto h
j:
	j = Fn27955(m, o)
	a = m.M
	H = j&-8 + 24
	an = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if an == 1 {
		goto w
	}
	aq = Fn9485(m, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = 22
	d = aq
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	J = d + 16
	if j != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(J+j))) = uint8(as)
	return
w:
	ao = Fn9436(m, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = 150
	d = ao
	goto x
y:
	base.MemoryCopy(m, J, o, j)
	goto z
k:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = at + 16
	k = Fn27955(m, K)
	a = m.M
	L = k&-8 + 24
	au = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if au == 1 {
		goto A
	}
	ax = Fn9485(m, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = 22
	e = ax
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	O = e + 16
	if k != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(O+k))) = uint8(az)
	return
A:
	av = Fn9436(m, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = 150
	e = av
	goto B
C:
	base.MemoryCopy(m, O, K, k)
	goto D
l:
	p = Fn9436(m, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aC)
	P = p
	Q = 262
	goto m
}
func Fn11632(m *base.Module, l0 int32) {
	a := m.M
	var e, b, k, u, v, w, x, y, g, z, f, A, B, C, D, l int32
	var E, F, G, H, n, I, J, K, L, N, O, P, Q, R, S, o int32
	var T, U, p, d, q, V, W, h, i, X, r, Y int32
	var c, s, j, t float64
	var Z int64
	e = m.G0
	b = e + -64
	m.G0 = b
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 10 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if r&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	goto c
b:
	m.G0 = b - -64
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	switch k - 3 {
	case 0:
		goto h
	case 1:
		goto b
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
	case 6:
		goto l
	default:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+72))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, n, e+-16, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto m
	}
n:
	Fn11796(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if U != o {
		goto o
	}
	p = T
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	Fn11796(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(G != 0)
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = Fn11633(m, l0, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		goto b
	}
	Fn9438(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto q
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_s(c)
d:
	Fn11796(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Fn11796(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	return
q:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn11863(m, 2, 8915941, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn11863(m, 2, 8915941, e+-48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto s
	}
	t = j
t:
	g = base.I32_trunc_sat_f64_u(t)
	goto d
s:
	t = base.F64_add(base.F64_ceil(j), s)
	goto t
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn11863(m, 2, 8565717, e+-32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	p = 1
	goto p
f:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	Fn9481(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, e, b, E, F, G, H, k, I, J, o, p, l, K, L int32
	var h, N, q, O, i, r, P, Q, R, s, t, S, T, u, v, U int32
	var V, W, X, w, Y, Z, x, y, aa, z, A, ab, ac, ad, B, c int32
	var ae, f int32
	var d, C, n, D float64
	g = 0
	j = m.G0
	e = j + -64
	m.G0 = e
	b = l1
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch E - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 4:
		goto k
	case 6:
		goto l
	}
e:
	if l0 != b {
		goto m
	}
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x == 10 {
		goto o
	}
	z = b
	A = x
p:
	switch A&255 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
		B = 8710061
	}
F:
	c = B
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	Fn11871(m, 8566106, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	f = -1
b:
	m.G0 = e - -64
	return f
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	w = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if w == 0 {
		goto e
	}
	Y = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13, l0, b, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == 0 {
		f = g
		goto b
	}
	goto e
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	b = V + 8
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if l == 1 {
		goto G
	}
	h = Fn9485(m, l&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if O != 0 {
		goto H
	}
	u = g
	v = h
I:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(v+u)+16)) = uint8(U)
	f = g
	goto b
i:
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(d)<<1) {
		goto J
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto K
	}
	k = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(d, base.F64_convert_i32_s(k)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	Fn11863(m, 8192, 8672412, j+-48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	if J != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = k ^ -1
	f = g
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = F ^ -1
	f = g
	goto b
J:
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	Fn11863(m, 2, 8915941, j+-32)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		k = 0
		goto f
	}
c:
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = -1
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = d
	Fn11863(m, 2, 8915941, j+-16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	C = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto M
	}
	D = n
N:
	k = base.I32_trunc_sat_f64_u(D)
	goto f
M:
	D = base.F64_add(base.F64_ceil(n), C)
	goto N
L:
	o = -1
	if l0 == b {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = o
	goto b
G:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	L = *(*int32)(unsafe.Add(a, uint32((K^255)<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	f = g
	goto b
H:
	i = 16
	r = q
O:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+r))))
	R = Q ^ -1
	*(*uint8)(unsafe.Add(a, uint32(P+i))) = uint8(R)
	s = i + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(i-15) < uint32(S) {
		i = s
		r = t
		goto O
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = s - 16
	v = T
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto n
D:
	B = 8704188
	goto F
r:
	c = 8779819
	goto a
q:
	c = 8799752
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = 8493834
	goto a
C:
	c = 8894789
	goto a
B:
	c = 8890053
	goto a
v:
	c = 8414624
	goto a
A:
	c = 8837936
	goto a
z:
	c = 8838188
	goto a
x:
	c = 8868385
	goto a
u:
	c = 8757634
	goto a
t:
	c = 8493975
	goto a
s:
	c = 8459706
	goto a
w:
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = ad + 16
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	A = aa
	goto p
}
func Fn11738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, q, x, j, y, z, k, A, l, B, C, n, r, o, D int32
	var p, E, F, g, s, G, t, T, H, U, V, I, J, K, u, L int32
	var v, N, b, d, e, W, X, f, Y, Z, aa, ab, ac, ad, ae, O int32
	var P, Q, w, af, ag, ah, c, R, S int32
	_ = U
	h = 0
	if l2 == h {
		goto f
	}
	if l2 != 1 {
		goto g
	}
	o = l2
	D = h
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	if int32(1)<<(uint(p)%32)&134233600 != 0 {
		goto i
	}
	E = 0
j:
	if E != 0 {
		goto c
	}
	if p == 92 {
		goto c
	}
	if uint32((p-127)&255) < 161 {
		goto k
	}
	F = o
l:
	g = F
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto m
	}
	H = g
n:
	U = Fn11736(m, l0, H, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = J + g
	u = I
	L = J
p:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	if l2 != 0 {
		goto q
	}
r:
	return
f:
	g = h
	goto b
g:
	i = l2
	q = h
s:
	x = l1 + q
	j = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if int32(1)<<(uint(j)%32)&134233600 != 0 {
		goto t
	}
	y = 0
u:
	if y != 0 {
		goto d
	}
	if j == 92 {
		goto d
	}
	if uint32((j-127)&255) < 161 {
		goto v
	}
	z = i
w:
	k = z
x:
	A = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(x+A))))
	if A<<(uint(l)%32)&134233600 != 0 {
		goto y
	}
	B = 0
z:
	if B != 0 {
		goto e
	}
	if l == 92 {
		goto e
	}
	if uint32((l-127)&255) < 161 {
		goto A
	}
	C = k
B:
	n = C
C:
	r = q + 2
	if l2&-2 != r {
		i = n
		q = r
		goto s
	}
	if l2&1 == 0 {
		g = n
		goto b
	}
	o = n
	D = r
	goto h
d:
	k = i + 1
	goto x
t:
	y = base.B2i32(uint32(j) <= 27)
	goto u
v:
	z = i + 3
	goto w
e:
	n = k + 1
	goto C
y:
	B = base.B2i32(uint32(l) <= 27)
	goto z
A:
	C = k + 3
	goto B
c:
	g = o + 1
	goto b
i:
	E = base.B2i32(uint32(p) <= 27)
	goto j
k:
	F = o + 3
	goto l
m:
	G = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = G + g
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(T) {
		K = t
		u = s
		L = G
		goto p
	}
	H = t
	goto n
o:
	return
q:
	v = l1
	N = l2
	b = u + L + 16
D:
	d = b + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = base.B2i32(e == 92)
	if W == 0 {
		goto E
	}
F:
	X = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(X)
	f = b + 2
	switch e - 9 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto L
	case 18:
		goto M
	default:
	}
	if e == 92 {
		goto N
	}
L:
	ae = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ae)
	O = int32(uint32(e) >> 4)
	if uint32(e) < 160 {
		goto O
	}
	P = O + 55
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(P)
	Q = b + 4
	w = e & 15
	if uint32(w) <= 9 {
		goto Q
	}
	ag = w + 55
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ag)
	c = Q
a:
	R = 1
	S = N - R
	if S != 0 {
		v = v + R
		N = S
		b = c
		goto D
	}
	goto r
N:
	ah = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	c = f
	goto a
R:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	c = d
	goto a
E:
	if 160 < uint32((e-127)&255) {
		goto R
	}
	goto F
M:
	ad = 101
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	c = f
	goto a
I:
	ac = 118
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ac)
	c = f
	goto a
J:
	ab = 102
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ab)
	c = f
	goto a
G:
	aa = 116
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aa)
	c = f
	goto a
K:
	Z = 114
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	c = f
	goto a
H:
	Y = 110
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Y)
	c = f
	goto a
O:
	P = O | 48
	goto P
Q:
	af = w | 48
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(af)
	c = Q
	goto a
}
func Fn11963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, g, P, Q, R, S, T, U, V, W, u, C, v, o, l, p int32
	var D, E, X, q, h, r, Y, Z, aa, ab, d, f, c, ac, ad, ae int32
	var af, ag, F, s, ah, ai, aj, ak, w, i, al, b, e, j, G, am int32
	var an, H, I, J, x, K, L, ao, y, z, A, B, ap, k, n, N int32
	var t, aq int32
	var ar, as, at, au int64
	O = m.G0
	g = O - 128
	m.G0 = g
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto j
	}
	R = Fn11253(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	T = Fn11950(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, _consts[67]))
	if u == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if C == 0 {
		goto l
	}
	v = C
	o = u
	l = g
	p = 128
m:
	D = 61
	E = Fn27947(m, v, D)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X == D {
		goto n
	}
	q = 0
o:
	if q == 0 {
		k = l
		n = p
		goto d
	}
	h = q - v
	if uint32(h) < uint32(p) {
		d = l
		f = p
		goto g
	}
	r = h - -64
	if l == g {
		goto p
	}
	aa = Fn9486(m, l, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
	f = r
g:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(h) < 6 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 72 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ad != 84 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ae != 84 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if af != 80 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag != 95 {
		goto c
	}
	F = h - 5
	if uint32(F) < uint32(f) {
		w = f
		i = d
		goto h
	}
	s = h + 59
	if d == g {
		goto q
	}
	aj = Fn9486(m, d, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = s
	i = aj
h:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(al)
	b = i + 1
	e = c + 6
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != 95 {
		goto r
	}
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(an)
	H = 1
	I = e + H
	J = b + H
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if x == 0 {
		b = J
		e = I
		goto e
	}
	if x == 61 {
		b = J
		e = I
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(x)
	K = 2
	b = b + K
	e = e + K
	goto e
b:
	m.G0 = g + 128
	return
j:
	Fn9523(m)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
k:
	V = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn11961(m, V, 8706, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	if t == g {
		goto b
	}
	if t == 0 {
		goto b
	}
	Fn9438(m, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
l:
	t = g
	goto i
s:
	t = k
	goto i
d:
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if N != 0 {
		v = N
		o = o + 4
		l = k
		p = n
		goto m
	}
	goto s
n:
	q = E
	goto o
p:
	Y = Fn9485(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
	f = r
	goto g
f:
	Fn9577(m, l1, A, B, q+1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = y
	n = z
	goto d
c:
	switch h - 12 {
	case 0:
		goto t
	default:
		k = d
		n = f
		goto d
	case 2:
		goto u
	}
q:
	ah = Fn9485(m, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = s
	i = ah
	goto h
v:
	L = e + 1
	if uint32((j-65)&255) <= 25 {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	b = b + 1
	e = L
	goto e
r:
	if j != 61 {
		goto x
	}
	G = 0
y:
	if G != 0 {
		goto v
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
	y = i
	z = w
	A = i
	B = F
	goto f
x:
	G = j
	goto y
w:
	ao = j | 32
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	b = b + 1
	e = L
	goto e
u:
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int64)(unsafe.Add(a, uint32(c+6)))
	if at^6869201391320977219|(au^5211869070270160724) != 0 {
		k = d
		n = f
		goto d
	}
	y = d
	z = f
	A = 8737307
	B = 14
	goto f
t:
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
	if ar^6869201391320977219|(as^1162893652) != 0 {
		k = d
		n = f
		goto d
	}
	y = d
	z = f
	A = 8815322
	B = 12
	goto f
}
func Fn11983(m *base.Module, l0 int32) int32 {
	a := m.M
	var ax, bN, b, bO, n, bP, c, bQ, ay, bR, bS, az, aA, bT, H, s int32
	var o, I, aB, aC, aD, bU, aE, aF, aG, aH, aI, J, aJ, aK, aL, aM int32
	var bV, aN, K, aO, aP, aQ, aR, aS, aT, bW, p, aU, aV, L, d, N int32
	var e, O, bX, bY, P, aW, aX, aY, t, u, bZ, b0, b1, b2, b3, v int32
	var q, Q, aZ, a0, a1, b4, a2, a3, a4, a5, a6, R, a7, a8, a9, ba int32
	var b5, bb, S, bc, bd, be, T, U, V, b6, bf, bg, bh, W, f, X int32
	var g, Y, b7, b8, Z, bi, bj, bk, w, x, b9, ca, cb, bl, aa, bm int32
	var ab, bn, ac, ad, ae, bo, bp, bq, cc, cd, ce, cf, y, z, cg, ch int32
	var br, bs, bt, bu, bv, bw, af, ag, A, h, B, r, bx, by, ah, i int32
	var ai, j, aj, ci, cj, ak, bz, bA, bB, C, D, ck, cl, cm, al, bC int32
	var bD, am, k, an, l, ao, cn, co, ap, bE, bF, bG, E, F, cp, cq int32
	var cr, bH, aq, bI, ar, bJ, as, G, cs, ct, at, bK, au, bL, av, bM int32
	var aw, cu int32
	ax = 0
	bN = m.G0
	b = bN - 1104
	m.G0 = b
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bO == ax {
		goto q
	}
r:
	m.G0 = b + 1104
	return 1
q:
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if bP == 0 {
		goto s
	}
t:
	c = *(*int32)(unsafe.Add(a, _consts[74]))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bQ != 1 {
		goto j
	}
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ay = Fn9109(m, b - -64, 1024, 8580213, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[74]))
	az = 32
	aA = Fn27947(m, bS, az)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bT == az {
		goto u
	}
	H = 0
v:
	if H != 0 {
		goto w
	}
	aP = n
x:
	aQ = 1024
	if aQ <= ay {
		goto y
	}
	aR = ay
z:
	y = aR
	z = aP
d:
	Fn8984(m, b - -64, y)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn8984(m, 9350794, 2)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	br = z
	bs = 1
A:
	bt = bs
	bu = base.B2i32(br == 304)
B:
	bv = b + 1100
	if bv != 0 {
		goto C
	}
	bw = l0 + 24
D:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = af
	if af != 0 {
		goto E
	}
	ag = 0
F:
	if ag == 0 {
		goto k
	}
	A = ag
	h = bt
l:
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		at = h
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) < 8 {
		G = h
		goto b
	}
	bx = 9156945
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if by != 0 {
		goto G
	}
	bB = bx
H:
	C = bB
	D = 0
f:
	ck = Fn27806(m, D)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cm = Fn27806(m, cl)
	a = m.M
	if ck-cm == 0 {
		goto I
	}
	if bu^1|base.B2i32(uint32(B) < 14) != 0 {
		G = h
		goto b
	}
	bC = 9157665
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bD != 0 {
		goto J
	}
	bG = bC
K:
	E = bG
	F = 0
g:
	cp = Fn27806(m, F)
	a = m.M
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cr = Fn27806(m, cq)
	a = m.M
	if cp-cr != 0 {
		G = h
		goto b
	}
	bH = b + 1100
	if bH != 0 {
		goto L
	}
	aq = l0 + 24
M:
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bI == 0 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto O
	}
	bJ = 0
P:
	as = bJ
Q:
	if as != 0 {
		A = as
		goto l
	}
k:
	Fn8984(m, 9350794, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto r
s:
	if n == 200 {
		bt = ax
		bu = 0
		goto B
	}
	goto t
j:
	if c == 0 {
		goto c
	}
	aS = 32
	aT = Fn27947(m, c, aS)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if bW == aS {
		goto R
	}
	p = 0
S:
	if p == 0 {
		goto c
	}
	if p-c < 5 {
		goto c
	}
	aU = 9212636
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aV != 0 {
		goto T
	}
	aY = aU
U:
	t = aY
	u = 0
h:
	bZ = Fn27806(m, u)
	a = m.M
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	b1 = Fn27806(m, b0)
	a = m.M
	if bZ-b1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	b2 = Fn9109(m, b - -64, 1024, 8560822, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	v = p + 1
m:
	q = v + 1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	aZ = Q & 255
	if aZ == 32 {
		v = q
		goto m
	}
	if 4294967290 < uint32(Q-14) {
		v = q
		goto m
	}
	a0 = 1
	switch aZ - 43 {
	case 0:
		a1 = a0
		goto n
	default:
	case 2:
		goto V
	}
	a2 = q - 1
	a3 = Q
	a4 = a0
W:
	a5 = 0
	a6 = a3 - 48
	if uint32(a6) <= 9 {
		goto X
	}
	S = a5
Y:
	if a4 != 0 {
		goto Z
	}
	bc = S
aa:
	y = b2
	z = bc
	goto d
a:
	return 0
u:
	H = aA
	goto v
w:
	s = H + 1
o:
	o = s + 1
	I = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	aB = I & 255
	if aB == 32 {
		s = o
		goto o
	}
	if 4294967290 < uint32(I-14) {
		s = o
		goto o
	}
	aC = 1
	switch aB - 43 {
	case 0:
		aD = aC
		goto p
	default:
	case 2:
		goto ab
	}
	aE = o - 1
	aF = I
	aG = aC
ac:
	aH = 0
	aI = aF - 48
	if uint32(aI) <= 9 {
		goto ad
	}
	K = aH
ae:
	if aG != 0 {
		goto af
	}
	aO = K
ag:
	aP = aO
	goto x
p:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	aE = o
	aF = bU
	aG = aD
	goto ac
ab:
	aD = 0
	goto p
ad:
	J = aE + 1
	aJ = aI
	aK = aH
ah:
	aL = 10
	aM = aK*aL - aJ
	bV = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aN = bV - 48
	if uint32(aN) < uint32(aL) {
		J = J + 1
		aJ = aN
		aK = aM
		goto ah
	}
	K = aM
	goto ae
af:
	aO = 0 - K
	goto ag
y:
	aR = aQ
	goto z
c:
	bd = b + 1100
	if bd != 0 {
		goto ai
	}
	be = l0 + 24
aj:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(be))) = T
	if T != 0 {
		goto ak
	}
	U = 0
al:
	if U != 0 {
		goto am
	}
an:
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	ae = 23239932
ao:
	bo = ae + 8
	bp = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bp == 0 {
		goto ap
	}
	if ad != bp {
		ae = bo
		goto ao
	}
ap:
	bq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bq != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ce = Fn9109(m, b - -64, 1024, 8960404, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	y = ce
	z = n
	goto d
R:
	p = aT
	goto S
T:
	L = c + 1
	d = aU
	N = 4
	e = aV
ar:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O == 0 {
		t = d
		u = e
		goto h
	}
	if N == 0 {
		t = d
		u = e
		goto h
	}
	if e != O {
		goto as
	}
at:
	P = 1
	aW = d + P
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aX != 0 {
		L = L + P
		d = aW
		N = N - P
		e = aX
		goto ar
	}
	aY = aW
	goto U
as:
	bX = Fn27806(m, e)
	a = m.M
	bY = Fn27806(m, O)
	a = m.M
	if bX != bY {
		t = d
		u = e
		goto h
	}
	goto at
n:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	a2 = q
	a3 = b4
	a4 = a1
	goto W
V:
	a1 = 0
	goto n
X:
	R = a2 + 1
	a7 = a6
	a8 = a5
au:
	a9 = 10
	ba = a8*a9 - a7
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	bb = b5 - 48
	if uint32(bb) < uint32(a9) {
		R = R + 1
		a7 = bb
		a8 = ba
		goto au
	}
	S = ba
	goto Y
Z:
	bc = 0 - S
	goto aa
ai:
	be = bd
	goto aj
ak:
	U = T + 8
	goto al
am:
	V = U
av:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(b6) < 8 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	bg = 9156945
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if bh != 0 {
		goto ax
	}
	bk = bg
ay:
	w = bk
	x = 0
i:
	b9 = Fn27806(m, x)
	a = m.M
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cb = Fn27806(m, ca)
	a = m.M
	if b9-cb == 0 {
		br = n
		bs = 0
		goto A
	}
aw:
	bl = b + 1100
	if bl != 0 {
		goto az
	}
	aa = l0 + 24
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bm == 0 {
		goto aB
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto aC
	}
	bn = 0
aD:
	ac = bn
aE:
	if ac != 0 {
		V = ac
		goto av
	}
	goto an
ax:
	W = bf + 1
	f = bg
	X = 6
	g = bh
aF:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Y == 0 {
		w = f
		x = g
		goto i
	}
	if X == 0 {
		w = f
		x = g
		goto i
	}
	if g != Y {
		goto aG
	}
aH:
	Z = 1
	bi = f + Z
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bj != 0 {
		W = W + Z
		f = bi
		X = X - Z
		g = bj
		goto aF
	}
	bk = bi
	goto ay
aG:
	b7 = Fn27806(m, g)
	a = m.M
	b8 = Fn27806(m, Y)
	a = m.M
	if b7 != b8 {
		w = f
		x = g
		goto i
	}
	goto aH
az:
	aa = bl
	goto aA
aB:
	ac = 0
	goto aE
aC:
	bn = ab + 8
	goto aD
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	cc = Fn9109(m, b - -64, 1024, 8568780, b+48)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	y = cc
	z = n
	goto d
C:
	bw = bv
	goto D
E:
	ag = af + 8
	goto F
e:
	bK = b + 1100
	if bK != 0 {
		goto aI
	}
	au = l0 + 24
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if bL == 0 {
		goto aK
	}
	av = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto aL
	}
	bM = 0
aM:
	aw = bM
aN:
	if aw != 0 {
		A = aw
		h = at
		goto l
	}
	goto k
b:
	Fn8984(m, r, B)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn8984(m, 9350794, 2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	at = G
	goto e
G:
	ah = r + 1
	i = bx
	ai = 6
	j = by
aO:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aj == 0 {
		C = i
		D = j
		goto f
	}
	if ai == 0 {
		C = i
		D = j
		goto f
	}
	if j != aj {
		goto aP
	}
aQ:
	ak = 1
	bz = i + ak
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bA != 0 {
		ah = ah + ak
		i = bz
		ai = ai - ak
		j = bA
		goto aO
	}
	bB = bz
	goto H
aP:
	ci = Fn27806(m, j)
	a = m.M
	cj = Fn27806(m, aj)
	a = m.M
	if ci != cj {
		C = i
		D = j
		goto f
	}
	goto aQ
I:
	al = 1
	if h&al != 0 {
		at = al
		goto e
	}
	G = al
	goto b
J:
	am = r + 1
	k = bC
	an = 12
	l = bD
aR:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ao == 0 {
		E = k
		F = l
		goto g
	}
	if an == 0 {
		E = k
		F = l
		goto g
	}
	if l != ao {
		goto aS
	}
aT:
	ap = 1
	bE = k + ap
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bF != 0 {
		am = am + ap
		k = bE
		an = an - ap
		l = bF
		goto aR
	}
	bG = bE
	goto K
aS:
	cn = Fn27806(m, l)
	a = m.M
	co = Fn27806(m, ao)
	a = m.M
	if cn != co {
		E = k
		F = l
		goto g
	}
	goto aT
L:
	aq = bH
	goto M
N:
	as = 0
	goto Q
O:
	bJ = ar + 8
	goto P
aI:
	au = bK
	goto aJ
aK:
	aw = 0
	goto aN
aL:
	bM = av + 8
	goto aM
}
func Fn12924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, l, R, S, n, T, U, V, o, W, X, p, Y, q, b, r int32
	var s, t, u, e, v, g, w, x, Z, aa, y, ab, z, h, A, c int32
	var ac, ad, B, i, C, D, ae, E, af, ag, ah, ai, aj, F, j, ak int32
	var f, G, al, am, an, ao, H, ap, I, J, d, K, L, aq, ar, k int32
	var N, as, at, au, av, aw, ax, O, ay, P, az, aA int32
	*(*int64)(unsafe.Add(a, uint32(l1)+76)) = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if Q&1 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if V&2 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if p != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if q != 0 {
		goto k
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if J != 0 {
		goto m
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if O != 0 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if P != 0 {
		goto q
	}
r:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[T].(func(*base.Module, int32))(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto b
s:
	R = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[R].(func(*base.Module, int32))(m, l)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
		goto t
	}
a:
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[W].(func(*base.Module, int32))(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
i:
	Fn13094(m, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto j
k:
	b = q
u:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t <= 0 {
		goto c
	}
	u = 0
	e = u
	v = u
	g = s
	w = t
v:
	x = *(*int32)(unsafe.Add(a, uint32(e+g)))
	if x != 0 {
		goto w
	}
	z = g
	h = w
x:
	A = v + 1
	if A < h {
		e = e + 4
		v = A
		g = z
		w = h
		goto v
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c != 0 {
		goto y
	}
z:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = b
	if r != 0 {
		b = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	goto l
w:
	Z = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[Z].(func(*base.Module, int32))(m, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(y+e))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = y
	h = ab
	goto x
y:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac != 24 {
		f = c
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad <= 0 {
		f = c
		goto d
	}
	B = 0
	i = B
	C = c
	D = B
E:
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(ae+i)))
	af = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[ag].(func(*base.Module, int32))(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[ai].(func(*base.Module, int32))(m, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = D + 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F < ak {
		i = i + 4
		C = j
		D = F
		goto E
	}
	f = j
d:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G != 0 {
		goto F
	}
G:
	an = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[an].(func(*base.Module, int32))(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto z
F:
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[al].(func(*base.Module, int32))(m, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto G
A:
	Fn12220(m, H, 8881)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	goto D
m:
	d = J
H:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L != 0 {
		goto I
	}
J:
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k != 0 {
		goto K
	}
L:
	aw = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if K != 0 {
		d = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	goto n
I:
	aq = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[aq].(func(*base.Module, int32))(m, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto J
K:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N != 0 {
		goto M
	}
N:
	au = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[au].(func(*base.Module, int32))(m, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto L
M:
	as = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[as].(func(*base.Module, int32))(m, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto N
o:
	Fn12775(m, O)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = 0
	goto p
q:
	az = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[az].(func(*base.Module, int32))(m, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto r
}
func Fn13217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, D, d, E, l, F, r, G, H, s, t, u, I, v, w, p int32
	var x, y, i, f, J, K, z, L, b, N, n, O, P, Q, R, A int32
	var j, g, S, T, B, U, c, V, o, W, X, Y, e, Z, aa, ab int32
	var h, k int64
	var C float64
	q = 0
	D = m.G0
	d = D - 48
	m.G0 = d
	if l0 == q {
		goto c
	}
	if l1 != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	switch G - 1 {
	case 0, 8:
		goto i
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, d+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, d+32)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8591548
	Fn13163(m, l0, 23, 9313814, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
i:
	s = 1
	t = l - s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != s {
		goto j
	}
	v = q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	w = u + t<<2
	p = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if p != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if i == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	J = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K - 1
	e = f
b:
	Fn13167(m, l0, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aa, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
j:
	I = *(*int32)(unsafe.Add(a, uint32(u+l<<2-8)))
	v = I
	goto k
n:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	C = base.F64_convert_i32_s(R)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)+200))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if g == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	S = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = T - 1
	e = g
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if x != 0 {
		goto n
	}
	goto m
d:
	z = 0
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	b = m.T0[L].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		e = z
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+132))
	P = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Fn12202(m, O, 0, P, 12, n+136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = z
	goto b
o:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	e = b
	goto b
e:
	B = 0
	U = *(*int32)(unsafe.Add(a, _consts[77]))
	c = m.T0[U].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		e = B
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+132))
	X = *(*int32)(unsafe.Add(a, uint32(o)+128))
	Fn12202(m, W, 0, X, 12, o+136)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = B
	goto b
p:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	e = c
	goto b
}
func Fn13789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, D, g, r, E, h, s int64
	var F, e, G, f, H, i, I, J, j, K, t, u, v, w, L, N int32
	var O, k, P, Q, R, S, T, U, x, V, W, X, Y, Z, y, aa int32
	var ab, ac, ad, ae, af, z, A, ag, c, ah, ai, aj, l, ak, al, d int32
	var am, an, ao, ap, aq, ar, n, as, at, au, o, av, aw, ax, p, ay int32
	var az, B, aA, aB, C, aC, aD, b int32
	q = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 112
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l0 == 0 {
		g = q
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 0 {
		g = q
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	g = D
e:
	if f != 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1263, 8823982)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 786691, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = j
b:
	m.G0 = e + 16
	return b
l:
	t = *(*int32)(unsafe.Add(a, uint32(f)+336))
	if t != 0 {
		v = f
		w = t
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+336))
	if u != 0 {
		v = i
		w = u
		goto f
	}
	k = 3
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if P == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if k != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if Q != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	S = *(*int32)(unsafe.Add(a, uint32(R)+736))
	Fn15841(m, S, 8977024, 1285)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	x = Fn15852(m, U, 8977024, 1286)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(W)+736)) = x
	if x != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	if X == 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1288, 8823982)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, 786691, y, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if ab != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	if f == ad {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ae != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+80))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = af + z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	ag = *(*int32)(unsafe.Add(a, uint32(A)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = ag - z
d:
	c = 1
	switch k {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
		b = c
		goto b
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	if i != 0 {
		goto l
	}
	goto k
a:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(v)+340))
	N = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, G, e+12, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
	goto m
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if ac != 0 {
		goto d
	}
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+2576)) = 0
	b = c
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+116))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+40)))
	if aB&8 != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 772 {
		goto g
	}
	if C != 65536 {
		goto t
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn13390(m, l0, 1, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+2576)) = 0
	b = c
	goto b
r:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1335, 8823982)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 0
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn13931(m, l0, ay, 234, p, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = p
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if ah == 0 {
		b = c
		goto b
	}
	if g&16384 != 0 {
		b = c
		goto b
	}
	r = 0
	if l0 == 0 {
		h = r
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		h = r
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	h = E
h:
	if h&16384 == 0 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aj != 0 {
		b = c
		goto b
	}
	l = 0
	if l0 == l {
		d = l
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak != 0 {
		d = l
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	d = al
i:
	if d != 0 {
		goto u
	}
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1327, 8823982)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 80, 786691, o, o)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = o
	goto b
u:
	am = *(*int32)(unsafe.Add(a, uint32(d)+740))
	Fn15841(m, am, 8977024, 1317)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+748)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+740)) = s
	ao = Fn13591(m, l0, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		b = c
		goto b
	}
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1323, 8823982)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 80, 786691, n, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = n
	goto b
}
func Fn14294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, h, r, f, k, g, l, n, o, c, s, t, D, p, u int32
	var v, E, F, G, H, I, w, J, x, K, i, L, y, z, A, B int32
	var q, C, N, O, j, P, d int32
	var Q, R, S, T, U, V int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = e & 512
	if h != 0 {
		goto d
	}
	r = 4
e:
	f = *(*int32)(unsafe.Add(a, uint32(b+r)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3, 4, 5, 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10, 11:
		goto m
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(e)>>7)&4)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if k != n {
		goto n
	}
	o = 0
o:
	switch l1 - 114 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 14:
		goto r
	case 16:
		goto s
	case 19:
		d = o
		goto a
	}
i:
	d = 0
a:
	return d
d:
	r = 0
	goto e
m:
	return 1
l:
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	return 1
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return P
q:
	if l3 == 0 {
		d = 1
		goto a
	}
	if h != 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if b == 0 {
		j = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		j = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == A {
		j = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if B != 0 {
		goto u
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	O = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	j = q
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	return 1
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto w
	}
x:
	Fn14433(m, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto y
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(x))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = V
	return 1
h:
	if l3 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e & -4097
	return 1
g:
	if e&4096 == 0 {
		goto A
	}
B:
	return base.B2i32(g == 0)
r:
	if l2 < 0 {
		goto C
	}
	if o+g < l2 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2 + n
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E - l2
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F - l2
	return l2
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		d = 1
		goto a
	}
	if h == 0 {
		goto D
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	return 1
n:
	o = k - n
	goto o
D:
	if e&1024 == 0 {
		goto E
	}
	p = c
F:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(u))) = R
	return 1
E:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	p = D
	goto F
G:
	base.MemoryFill(m, s, int32(0), t)
	goto H
C:
	return -1
A:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if G != 0 {
		d = 0
		goto a
	}
	goto B
z:
	return g
w:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	goto x
y:
	return 0
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	return 1
u:
	base.MemoryCopy(m, A, z, B)
	goto v
}
func Fn14389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, av, aw, C, c, D, E, F, g, o, p, G, q, H, I int32
	var ax, ay, J, r, az, aA, s, h, i, j, aB, K, aC, k, L, N int32
	var O, d, l, P, Q, aD, R, t, aE, S, T, U, aF, V, u, aG int32
	var W, v, X, w, Y, Z, aa, ab, aH, ac, x, aI, ad, ae, y, af int32
	var ag, e, ah, n, ai, aJ, aj, z, aK, ak, al, am, aL, an, A, aM int32
	var ao, ap, aq, B, ar, as, at, au, aN, aO int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	av = Fn14345(m, l0, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		goto c
	}
	if b == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto d
	}
	D = c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E != 0 {
		goto f
	}
	F = c
g:
	g = 0
	o = c
	p = f
	G = f
	q = f
	H = f
h:
	I = 2
	ax = *(*int32)(unsafe.Add(a, uint32(F+p<<(uint(I)%32))))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = 31
	r = ax & ((g - ay) >> (uint(J) % 32))
	az = *(*int32)(unsafe.Add(a, uint32(D+q<<(uint(I)%32))))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = az & ((g - aA) >> (uint(J) % 32))
	*(*int32)(unsafe.Add(a, uint32(o))) = r + G - s
	if s == r {
		goto i
	}
	h = base.B2i32(uint32(r) < uint32(s))
j:
	i = 0 - h
	j = g + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = 31
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != b {
		g = j
		o = o + 4
		p = int32(uint32(j-aC)>>(uint(K)%32)) + p
		G = i
		q = int32(uint32(j-aB)>>(uint(K)%32)) + q
		H = h
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = b - 1
	if L == 0 {
		goto k
	}
	O = 0
	d = c
	l = k
	P = O
	Q = O
l:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	R = aD & i
	t = R + P
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	S = t + aE
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	T = 4
	U = d + T
	aF = *(*int32)(unsafe.Add(a, uint32(l+T)))
	V = aF & i
	u = V + (base.B2i32(uint32(S) < uint32(t)) + base.B2i32(uint32(t) < uint32(R)))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	W = u + aG
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	v = base.B2i32(uint32(u) < uint32(V)) + base.B2i32(uint32(W) < uint32(u))
	X = 8
	w = Q + 2
	if b&-2 != w {
		d = d + X
		l = l + X
		P = v
		Q = w
		goto l
	}
	if b&1 == 0 {
		ae = v
		goto m
	}
	Y = v
	Z = w
n:
	aa = Z << 2
	ab = c + aa
	aH = *(*int32)(unsafe.Add(a, uint32(k+aa)))
	ac = aH & i
	x = ac + Y
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = x + aI
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	ae = base.B2i32(uint32(x) < uint32(ac)) + base.B2i32(uint32(ad) < uint32(x))
m:
	y = ae - h
	if L == 0 {
		goto o
	}
	ag = 0
	e = c
	ah = ag
	n = k
	ai = ag
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = aJ & y
	z = aj + ah
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = z + aK
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = 4
	am = e + al
	aL = *(*int32)(unsafe.Add(a, uint32(n+al)))
	an = aL & y
	A = an + (base.B2i32(uint32(ak) < uint32(z)) + base.B2i32(uint32(z) < uint32(aj)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = A + aM
	*(*int32)(unsafe.Add(a, uint32(am))) = ao
	ap = base.B2i32(uint32(A) < uint32(an)) + base.B2i32(uint32(ao) < uint32(A))
	aq = 8
	B = ai + 2
	if b&-2 != B {
		e = e + aq
		ah = ap
		n = n + aq
		ai = B
		goto p
	}
	if b&1 == 0 {
		goto a
	}
	ar = ap
	as = B
q:
	at = as << 2
	au = c + at
	aN = *(*int32)(unsafe.Add(a, uint32(au)))
	aO = *(*int32)(unsafe.Add(a, uint32(k+at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aN + (aO&y + ar)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	return 1
b:
	return 0
c:
	return 0
d:
	D = C
	goto e
f:
	F = E
	goto g
i:
	h = H
	goto j
k:
	N = 0
	Y = N
	Z = N
	goto n
o:
	af = 0
	ar = af
	as = af
	goto q
}
func Fn15426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, q, r, s, t, u, v, j, w, k, x, y, i, g, f int32
	var h, c, d, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, e, X, Y, l, Z, n int32
	var o, aa, ab, ac, ad, ae int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15839(m, 64, 8985245, 34)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8985245, 59, 8695611)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 524294, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	k = Fn15767(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n - o
	if n <= o {
		goto l
	}
e:
	return 0
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	r = Fn15978(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto i
	}
	Fn15841(m, b, 8985245, 42)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	i = 0
	g = i
	f = i
	h = i
	c = p
	d = 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z {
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
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	default:
		e = d
	}
b:
	c = c + 8
	d = e
	goto c
m:
	if f+d != 4 {
		goto d
	}
	if h&-3 != 0 {
		goto d
	}
	if g&-3 != 0 {
		goto d
	}
	return b
f:
	e = 1
	goto b
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		e = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
u:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T != 0 {
		e = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	g = g + 1
	c = c + 8
	goto c
t:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	g = g + 1
	c = c + 8
	goto c
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P != 0 {
		e = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	h = h + 1
	c = c + 8
	goto c
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N != 0 {
		e = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	h = h + 1
	c = c + 8
	goto c
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 0 {
		e = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	c = c + 8
	goto c
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if I != 0 {
		e = d
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	f = f + 1
	c = c + 8
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G != 0 {
		e = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	goto f
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E != 0 {
		e = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	c = c + 8
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	f = f + 1
	c = c + 8
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A != 0 {
		e = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	f = f + 1
	c = c + 8
	goto c
d:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8985245, 150, 8695611)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 193, l, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, aa, 8985245, 170)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15841(m, b, 8985245, 173)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, J, b, K, L, A, N, f, O, P, Q, R, S, c, i, d int32
	var B, C, T, o, U, D, V, j, r, s, t, u, v, E, F, W int32
	var w, G, X, H, Y, Z, k, aa, ab, ac, ad, ae, x, af, l, ag int32
	var h, p, ah, y, ai, aj, ak, al, z, I, n, am, q int32
	var e int64
	g = 0
	J = m.G0
	b = J - 112
	m.G0 = b
	if l0 == g {
		goto g
	}
	f = Fn15852(m, l1, 8978862, 325)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		q = g
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 1 {
		goto h
	}
	Fn15841(m, f, 8978862, 329)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = g
c:
	m.G0 = b + 112
	return q
g:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8978862, 321, 8546684)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 15, 786690, A, A)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		q = g
		goto c
	}
a:
	return 0
b:
	Fn15841(m, f, 8978862, 388)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = n
	goto c
i:
	c = b + 48
	i = g
	d = f
j:
	B = 58
	C = Fn27947(m, d, B)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T == B {
		goto k
	}
	o = 0
l:
	if o == 0 {
		goto m
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(D)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if V == D {
		goto n
	}
	j = o + 1
o:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	r = 64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	s = Fn27955(m, d)
	a = m.M
	if uint32(r) <= uint32(s) {
		goto p
	}
	t = s
q:
	if s == 0 {
		goto e
	}
	u = d
	v = c
	E = t
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if F == 0 {
		goto e
	}
	W = F & 223
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(W)
	w = 1
	G = E - w
	if G != 0 {
		u = u + w
		v = v + w
		E = G
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = Fn15783(m, X, b+36)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H != 0 {
		goto s
	}
	k = 0
t:
	if i == 0 {
		goto u
	}
	if k == 0 {
		l = i
		goto d
	}
	if k == i {
		l = i
		goto d
	}
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8978862, 359, 8546684)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn14961(m, 15, 118, 9257718, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
v:
	n = 0
	goto b
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R != 0 {
		goto i
	}
	n = g
	goto b
w:
	if uint32(j) <= uint32(f) {
		goto x
	}
	h = l
	p = f
y:
	ah = Fn27955(m, p)
	a = m.M
	y = Fn15790(m, l0, h, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h == 0 {
		goto z
	}
	if h == y {
		z = h
		goto f
	}
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8978862, 378, 8546684)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn14961(m, 15, 786691, 8956695, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto v
d:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag != 0 {
		i = l
		d = j
		goto j
	}
	goto w
n:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8978862, 349, 8546684)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 15, 117, x, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = x
	goto b
k:
	o = C
	goto l
m:
	U = Fn27955(m, d)
	a = m.M
	j = U + d
	goto o
p:
	t = r
	goto q
s:
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	k = Z
	goto t
u:
	l = k
	goto d
x:
	n = l
	goto b
A:
	n = z
	goto b
f:
	I = p + ah + 1
	if uint32(I) < uint32(j) {
		h = z
		p = I
		goto y
	}
	goto A
z:
	z = y
	goto f
}
func Fn16322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ax, c, d, g, n, o, p, ay, N, az, q, j, O, P, Q int32
	var r, R, S, s, t, T, U, u, v, V, w, x, W, y, z, X int32
	var Y, Z, aa, ab, ac, ad, ae, aA, A, af, ag, B, ah, C, D, ai int32
	var E, F, aj, G, H, ak, al, I, J, am, aB, K, aC, aD, aE, aF int32
	var an, aG, aH, aI, ao, ap, aJ, aK, aL, aM, aq, ar, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, as, bb, at, i, L, k, bc, bd, be, h, bf, bg int32
	var l, bh, bi, f, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, au, av, bA, aw, bB, bC, bD, bE, bF, b int32
	e = 0
	ax = m.G0
	c = ax - 96
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g != 0 {
		goto h
	}
	J = e
i:
	am = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if am == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(am)))
	K = aB
k:
	aC = Fn14249(m, l0, l2, 128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 912 {
		goto l
	}
	an = 9132780
m:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	aG = Fn14268(m, l0, 9291219, c+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG <= 0 {
		b = e
		goto b
	}
	if l3 == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aI == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	ao = 0
	if ao < K {
		goto n
	}
	ap = ao
o:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ap + 2
	aJ = Fn14268(m, l0, 9343615, c - -64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ <= 0 {
		b = e
		goto b
	}
	aq = 9156953
	ar = 9156821
p:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = Fn15192(m, l0, aq, aN, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = Fn15192(m, l0, ar, aQ, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		b = e
		goto b
	}
	if l3 == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = Fn15192(m, l0, 9156804, aT, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		b = e
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aX = Fn15192(m, l0, 9158132, aW, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		b = e
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = Fn15192(m, l0, 9158113, aZ, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		b = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a3 = Fn15192(m, l0, 9158121, a2, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		b = e
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a6 = Fn15192(m, l0, 9158102, a5, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		b = e
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a9 = Fn15192(m, l0, 9156837, a8, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		b = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if as == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bb
r:
	if at <= 0 {
		goto e
	}
	i = e
s:
	L = *(*int32)(unsafe.Add(a, uint32(d)+72))
	k = 0
	if L == k {
		h = k
		goto c
	}
	if i < 0 {
		h = k
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if bc <= i {
		h = k
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd+i<<2)))
	h = be
c:
	bf = Fn14249(m, l0, l2, 128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto t
	}
	l = i + 3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	bh = Fn14268(m, l0, 9157882, c+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh <= 0 {
		goto u
	}
	f = 0
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = Fn15192(m, l0, 9355702, bj, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		b = f
		goto b
	}
	bm = Fn14249(m, l0, l2, 128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	bo = Fn14268(m, l0, 9157855, c+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		b = f
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = Fn15192(m, l0, 9355702, bq, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		b = f
		goto b
	}
	bt = Fn14249(m, l0, l2, 128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	bv = Fn14268(m, l0, 9157867, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv <= 0 {
		b = f
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	by = Fn15192(m, l0, 9355702, bx, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		b = f
		goto b
	}
	au = l - 2
	av = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if av == 0 {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bA
w:
	if au < aw {
		i = au
		goto s
	}
e:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 912 {
		goto x
	}
f:
	b = 1
b:
	m.G0 = c + 96
	return b
h:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = o - 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ay&4 != 0 {
		goto y
	}
	if o == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(aA+p<<2)))
	af = 0
	ag = 16
	B = int32(uint32(A) >> (uint(ag) % 32))
	if B != 0 {
		goto A
	}
	ah = af
B:
	if B != 0 {
		goto C
	}
	C = A
D:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto E
	}
	ai = 0
F:
	if D != 0 {
		goto G
	}
	E = C
H:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto I
	}
	aj = 0
J:
	if F != 0 {
		goto K
	}
	G = E
L:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto M
	}
	ak = 0
N:
	if H != 0 {
		goto O
	}
	al = G
P:
	I = p<<5 | base.B2i32(A != af) | ah | ai | aj | ak + base.B2i32(1 < uint32(al))
g:
	J = I
	goto i
y:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < N {
		goto Q
	}
	ad = n
R:
	if o != 0 {
		goto S
	}
	ae = 0
T:
	I = ae
	goto g
Q:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	q = az
	j = p
	O = n
	P = N
	Q = n
U:
	if j != 0 {
		goto V
	}
	r = -1
W:
	R = 0
	S = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(S) % 32))
	if t != 0 {
		goto X
	}
	T = R
Y:
	U = 0
	if t != 0 {
		goto Z
	}
	u = s
aa:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto ab
	}
	V = U
ac:
	if v != 0 {
		goto ad
	}
	w = u
ae:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto af
	}
	W = 0
ag:
	if x != 0 {
		goto ah
	}
	y = w
ai:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto aj
	}
	X = 0
ak:
	if z != 0 {
		goto al
	}
	Y = y
am:
	if j != 0 {
		goto an
	}
	Z = T | base.B2i32(s != U) | V | W | X + base.B2i32(1 < uint32(Y))
ao:
	aa = (r^-1)&32 + O + Z
	ab = 1
	ac = P - ab
	if ac != 0 {
		q = q + 4
		j = j - ab
		O = aa
		P = ac
		Q = r
		goto U
	}
	ad = aa
	goto R
V:
	r = Q
	goto W
X:
	T = S
	goto Y
Z:
	u = t
	goto aa
ab:
	V = 8
	goto ac
ad:
	w = v
	goto ae
af:
	W = 4
	goto ag
ah:
	y = x
	goto ai
aj:
	X = 2
	goto ak
al:
	Y = z
	goto am
an:
	Z = R
	goto ao
S:
	ae = ad
	goto T
z:
	I = 0
	goto g
A:
	ah = ag
	goto B
C:
	C = B
	goto D
E:
	ai = 8
	goto F
G:
	E = D
	goto H
I:
	aj = 4
	goto J
K:
	G = F
	goto L
M:
	ak = 2
	goto N
O:
	al = H
	goto P
j:
	K = -1
	goto k
a:
	return 0
l:
	an = 9038709
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	aL = Fn14268(m, l0, 9343559, c+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL <= 0 {
		b = e
		goto b
	}
	aq = 9156962
	ar = 9156827
	goto p
n:
	ap = K
	goto o
q:
	at = -1
	goto r
t:
	b = 0
	goto b
u:
	b = 0
	goto b
v:
	aw = -1
	goto w
x:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bE = Fn16330(m, l0, 1, bD, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		b = 0
		goto b
	}
	goto f
	goto f
}
func Fn16360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, P, b, Q, j, k, R, l, n, S, o, p, T, q, r, U int32
	var s, t, V, u, v, W, w, x, X, y, z, Y, Z, aa, ab, A int32
	var ac, g, c, ad, e, f, ae, af, ag, ah, i, h, ai, aj, ak, d int32
	var B, C, al, D, E, am, F, G, an, H, ao, ap, aq, ar, as, I int32
	var J, at, au, K, av, L, aw, ax, N, ay, az, aA int32
	var aB, aC, aD, aE int64
	_ = ag
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 23545544 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn16377(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if l1&3 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto f
	}
	n = Fn14343(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n == 0 {
		goto b
	}
f:
	if l1&1 != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if I == 0 {
		goto d
	}
	J = Fn14168(m, 23544564, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	au = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if K == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if av != 0 {
		goto d
	}
	L = Fn14181(m, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = L
	if L == 0 {
		goto b
	}
d:
	N = 76
	ay = Fn15810(m, 9, b+N, l0+N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	Fn16378(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
i:
	k = Fn14343(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto b
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o != 0 {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s != 0 {
		goto p
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u != 0 {
		goto r
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w != 0 {
		goto t
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto v
	}
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if A == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	g = ac
y:
	if g <= 0 {
		goto g
	}
	c = Fn16445(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c != 0 {
		goto z
	}
A:
	if c != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if c == 0 {
		goto b
	}
	e = 0
D:
	f = Fn15839(m, 20, 8985666, 524)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = Fn16457(m, af, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = 0
	if i == h {
		d = h
		goto e
	}
	if e < 0 {
		d = h
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai <= e {
		d = h
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+e<<2)))
	d = ak
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto E
	}
F:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != 0 {
		goto G
	}
H:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != 0 {
		goto I
	}
h:
	H = e + 1
	if g != H {
		e = H
		goto D
	}
	ao = Fn16403(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto g
l:
	p = Fn14343(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if p == 0 {
		goto b
	}
	goto m
n:
	r = Fn14343(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		goto b
	}
	goto o
p:
	t = Fn14343(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if t == 0 {
		goto b
	}
	goto q
r:
	v = Fn14343(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	if v == 0 {
		goto b
	}
	goto s
t:
	x = Fn14343(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	if x == 0 {
		goto b
	}
	goto u
v:
	z = Fn14343(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z == 0 {
		goto b
	}
	goto w
x:
	g = -1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10361
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10362
	goto C
E:
	C = Fn14343(m, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C == 0 {
		goto b
	}
	goto F
G:
	E = Fn14343(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	if E == 0 {
		goto b
	}
	goto H
I:
	G = Fn14343(m, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if G == 0 {
		goto b
	}
	goto h
	goto h
}
func Fn16543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, K, b, L, u, h, e, N, O, i, P, Q, R, d, S, T int32
	var U, v, V, W, X, Y, Z, aa, n, c, w, ab, ac, ad, ae, x int32
	var af, y, z, A, ag, ah, B, ai, C, o, j, aj, ak, al, k, p int32
	var am, an, ao, ap, aq, ar, D, as, E, f, q, l, at, au, av, g int32
	var aw, ax, ay, az, r, aA, aB, aC, aD, F, G, aE, H, aF, aG, aH int32
	var s, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, I, aR, J int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, X, Z, ad, ag, an, aq, aw, ay, aB, aG, aK, aM, aP
	t = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	if l1 == t {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = L
i:
	if 0 < u {
		goto j
	}
k:
	m.G0 = b + 96
	return
h:
	u = -1
	goto i
j:
	h = l2 + 2
	e = t
l:
	if e != 0 {
		goto m
	}
n:
	i = 0
	if l1 == i {
		d = i
		goto c
	}
	if e < 0 {
		d = i
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P <= e {
		d = i
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+e<<2)))
	d = R
c:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = Fn16077(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	switch T - 164 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aM = Fn14268(m, l0, 9295943, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = Fn14043(m, l0, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	I = e + 1
	if l1 == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = aR
r:
	if I < J {
		e = I
		goto l
	}
	goto k
m:
	N = Fn14245(m, l0, 9355080)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto n
	}
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	Z = Fn14268(m, l0, 9337296, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ad = Fn14268(m, l0, 9308003, b - -64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af
t:
	z = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if 1 < y {
		goto u
	}
	A = z
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	ag = Fn14268(m, l0, 9295777, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai
x:
	if C <= 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = 0
	if o == j {
		k = j
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if aj <= j {
		k = j
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+0)))
	k = al
g:
	if k != 0 {
		goto y
	}
	aq = Fn14245(m, l0, 9235638)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
z:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D == 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as
B:
	if E < 2 {
		goto f
	}
	f = 1
C:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = 0
	if q == l {
		g = l
		goto d
	}
	if f < 0 {
		g = l
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if at <= f {
		g = l
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au+f<<2)))
	g = av
d:
	aw = Fn14245(m, l0, 9298037)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g == 0 {
		goto D
	}
	r = Fn16791(m, 0, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	aB = Fn14245(m, l0, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15841(m, r, 8977312, 490)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
E:
	F = f + 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aE
G:
	if F < H {
		f = F
		goto C
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aF == 0 {
		goto e
	}
	aG = Fn14245(m, l0, 9355080)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if s == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	aK = Fn14268(m, l0, 8557905, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	X = Fn14268(m, l0, 8558060, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	y = -1
	goto t
u:
	A = 8580241
	goto v
w:
	C = -1
	goto x
y:
	p = Fn16791(m, 0, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	an = Fn14245(m, l0, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15841(m, p, 8977312, 490)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto z
A:
	E = -1
	goto B
D:
	ay = Fn14245(m, l0, 9235638)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto E
F:
	H = -1
	goto G
q:
	J = -1
	goto r
}
func Fn16864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, e, k, l, c, n, E, o, p, q, r, F, G, H, I int32
	var J, K, L, N, O, s, t, P, Q, R, S, T, u, v, U, w int32
	var V, W, j, X, Y, Z, aa, x, ab, ac, y, ad, ae, z, d, af int32
	var ag, ah, ai, aj, ak, al, am, f, an, ao, ap, aq, A, ar, g, i int32
	var B, as, at, au, av, aw, ax, h int32
	var C, ay int64
	D = m.G0
	b = D - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 2 {
		goto j
	}
	l = 40
k:
	c = *(*int32)(unsafe.Add(a, uint32(e+l)))
	if c == 0 {
		goto l
	}
	switch k - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H == 1) == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = Fn16868(m, an, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn16457(m, aq, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = base.B2i32(A != 0)
	i = A
c:
	if i != 0 {
		h = g
		goto b
	}
	B = g
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch as - 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
d:
	Fn15841(m, l1, 8974803, 686)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = B
b:
	m.G0 = b + 48
	return h
j:
	l = 12
	goto k
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	Fn15841(m, l1, 8974803, 686)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		h = n
		goto b
	}
a:
	return 0
h:
	if q != 0 {
		goto o
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	Fn15841(m, l1, 8974803, 686)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = r
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = p + 1
	q = base.B2i32(0 < p)
	goto h
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = o + 1
	q = base.B2i32(0 < o)
	goto h
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch I - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
i:
	Fn15841(m, l1, 8974803, 686)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn16973(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn17028(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
g:
	B = 1
	goto r
q:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto w
	}
x:
	Q = Fn16986(m, c, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = S
	v = T
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	w = Fn15783(m, u, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if w == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	if j == 0 {
		goto e
	}
	X = Fn16868(m, j, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto g
	}
	Z = Fn16457(m, j, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = base.B2i32(Z != 0)
	g = x
	i = x
	goto c
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab != 0 {
		goto z
	}
A:
	y = 0
	ad = Fn16986(m, c, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		f = y
		goto f
	}
B:
	z = 0
	d = Fn16447(m, 10681)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d != 0 {
		goto C
	}
D:
	if d == 0 {
		f = z
		goto f
	}
	ag = Fn16457(m, d, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	ay = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = Fn15779(m, aj, b+28, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 1 {
		f = 1
		goto f
	}
	Fn16448(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 0
f:
	g = f
	i = f
	goto c
w:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P == 0 {
		u = s
		v = t
		goto y
	}
	goto x
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == 0 {
		goto B
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10682
	goto D
E:
	Fn16448(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = z
	i = 0
	goto c
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn16973(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn17028(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16906(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, ai, b, aj, s, G, H, I, ak, al, am, e, t, an, ao, ap int32
	var u, aq, ar, as, J, K, at, L, v, au, av, aw, f, w, N, ax int32
	var x, j, ay, O, P, g, k, h, y, l, az, aA, aB, c, aC, aD int32
	var n, Q, aE, aF, R, S, aG, aH, i, o, z, aI, aJ, A, B, C int32
	var T, U, V, D, W, E, X, p, q, Y, Z, aa, aK, ab, ac, ad int32
	var aL, ae, af, aM, aN, aO, aP, aQ, aR, aS, ag, aT, aU, aV, aW, aX int32
	var aY, d, aZ, ah, r int32
	F = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	if s <= F {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if G != 0 {
		goto k
	}
l:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == e {
		u = e
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if an <= e {
		u = e
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+0)))
	u = ap
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 66
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = u
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		r = e
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 95
	J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if J == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	L = at
n:
	if L <= 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	au = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Fn17028(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N == w {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	x = ax
p:
	j = Fn17009(m, aw, b+92)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 < j {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	ah = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 1
	r = ah
d:
	m.G0 = b + 96
	return r
k:
	H = 5
	if uint32(H) <= uint32(s) {
		goto t
	}
	I = s
u:
	ak = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[78])))
	al = Fn15586(m, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if ak <= al {
		goto f
	}
	goto l
t:
	I = H
	goto u
a:
	return 0
b:
	if 0 < d {
		r = d
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aZ != 0 {
		r = d
		goto d
	}
	ah = d
	goto s
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, base.B2i32(aV == 0), l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = base.B2i32(aX != 0)
	goto b
m:
	L = -1
	goto n
o:
	x = -1
	goto p
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, ab, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = base.B2i32(aR != 0)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	O = 65
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < x {
		goto x
	}
	ab = w
	ac = O
	ad = P
y:
	Fn15841(m, ad, 8972590, 3596)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ac
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af == ae {
		goto w
	}
	aM = m.T0[af].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15841(m, aO, 8972590, 3596)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
x:
	g = 0
	k = P
	h = F
A:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = 0
	if y == l {
		c = l
		goto e
	}
	if g < 0 {
		c = l
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if az <= g {
		c = l
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+g<<2)))
	c = aB
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aC != 3 {
		p = k
		q = h
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aD != 1 {
		p = k
		q = h
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if h == n {
		i = k
		o = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	R = *(*int32)(unsafe.Add(a, uint32(aF+n<<2)))
	if R == 0 {
		goto B
	}
	S = b + 16
	aG = Fn15032(m, Q, j, S, b+12, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto z
	}
	i = S
	o = n
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != aI {
		p = i
		q = o
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = 0
	if z == A {
		E = A
		goto j
	}
	B = i
	C = aJ
	T = z
C:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if U == V {
		goto D
	}
	E = U - V
j:
	if E != 0 {
		p = i
		q = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	X = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = X
	Z = X
	aa = 1
E:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = aa
	ac = Z
	ad = aK
	goto y
F:
	Z = O
	aa = 0
	goto E
c:
	Y = g + 1
	if x != Y {
		g = Y
		k = p
		h = q
		goto A
	}
	goto F
B:
	i = Q
	o = n
	goto i
D:
	D = 1
	W = T - D
	if W != 0 {
		B = B + D
		C = C + D
		T = W
		goto C
	}
	E = A
	goto j
v:
	aT = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
	goto b
}
func Fn16908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, az, c, b, K, aA, L, aB, N, aC, ah, aD, O, r, j, g int32
	var P, h, s, Q, k, t, R, u, aE, aF, aG, d, S, aH, aI, aJ int32
	var aK, v, l, n, T, aL, aM, aN, aO, aP, aQ, U, ai, aj, ak, V int32
	var W, aR, aS, al, aT, am, an, aU, aV, X, aW, aX, aY, Y, aZ, w int32
	var ao, Z, i, aa, o, a0, ap, aq, a1, a2, x, y, e, z, A, p int32
	var ab, a3, a4, ac, ad, ae, ar, as, at, af, au, ag, av, a5, aw, a6 int32
	var a7, B, C, q, D, E, F, G, ax, H, I, J, a8, ay int32
	f = 0
	az = m.G0
	c = az - 96
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if l2 != 0 {
		goto j
	}
	K = 10
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l2 < aA {
		goto l
	}
	L = K & 3
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB < 0 {
		goto n
	}
	N = L & 12
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N&aC == 0 {
		H = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	O = aD
q:
	if O <= 0 {
		H = f
		goto b
	}
	r = 256
	j = 0
	g = r
	P = r
	h = f
	s = r
	Q = r
	k = f
	t = f
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 0
	if R == u {
		d = u
		goto d
	}
	if j < 0 {
		d = u
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	if aE <= j {
		d = u
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+j<<2)))
	d = aG
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if int32(uint32(N)>>(uint(S)%32))&1 == 0 {
		B = g
		C = P
		q = h
		D = s
		E = Q
		F = k
		G = t
		goto c
	}
	if S != s {
		goto s
	}
	v = P
	l = s
	n = Q
t:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if T != g {
		goto u
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if X == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+X))))
	if uint32(aY) < uint32(n) {
		B = g
		C = v
		q = h
		D = l
		E = n
		F = k
		G = t
		goto c
	}
	Y = X
w:
	if Y == v {
		x = g
		y = v
		e = h
		z = n
		A = k
		p = t
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Y
	ao = aZ
	Z = g
	i = h
	aa = n
	o = k
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(a0+w<<2)))
	if ap == 0 {
		goto y
	}
	aq = c + 16
	a1 = Fn15032(m, i, o, aq, c+12, ap)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto z
	}
	x = Z
	y = w
	e = i
	z = aa
	A = o
	p = aq
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab != a3 {
		B = x
		C = y
		q = e
		D = l
		E = z
		F = A
		G = p
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = 0
	if ab == ac {
		ag = ac
		goto g
	}
	ad = p
	ae = a4
	ar = ab
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if as == at {
		goto B
	}
	ag = as - at
g:
	if ag != 0 {
		B = x
		C = y
		q = e
		D = l
		E = z
		F = A
		G = p
		goto c
	}
	av = int32(base.Ui32(int32(12))>>(uint(l)%32)) & 1
	if av == 0 {
		goto C
	}
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = aw + 1
	if base.B2i32(0 < aw) == 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn17028(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	I = av
	J = e
e:
	Fn15841(m, J, 8972590, 3480)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ay = I
F:
	m.G0 = c + 96
	return ay
z:
	I = -1
	J = i
	goto e
b:
	I = 0
	J = H
	goto e
j:
	K = 5
	goto k
l:
	L = K
	goto m
n:
	N = L
	goto o
p:
	O = -1
	goto q
G:
	H = q
	goto b
c:
	ax = j + 1
	if O != ax {
		j = ax
		g = B
		P = C
		h = q
		s = D
		Q = E
		k = F
		t = G
		goto r
	}
	goto G
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aJ))))
	v = 256
	l = S
	n = aK
	goto t
u:
	Fn15841(m, h, 8972590, 3415)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	switch T {
	case 0:
		goto H
	case 1:
		goto I
	default:
		V = 133
		W = 3323
	}
h:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8972590, W, 8949142)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	al = 0
	Fn14961(m, 11, V, al, al)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		ay = -1
		goto F
	}
a:
	return 0
J:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(am+aU))))
	w = am
	ao = an
	Z = T
	i = ak
	aa = aV
	o = U
	goto x
i:
	ai = 524301
	aj = 3328
	if U < 0 {
		V = ai
		W = aj
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ak != 0 {
		goto J
	}
	V = ai
	W = aj
	goto h
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aP = Fn17001(m, aO, c+92)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	U = aP
	goto i
H:
	aM = Fn17027(m, l1, c+92)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = aM
	goto i
v:
	Y = 0
	goto w
y:
	x = Z
	y = w
	e = i
	z = aa
	A = o
	p = i
	goto f
B:
	af = 1
	au = ar - af
	if au != 0 {
		ad = ad + af
		ae = ae + af
		ar = au
		goto A
	}
	ag = ac
	goto g
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= a5 {
		H = e
		goto b
	}
	goto D
E:
	I = -1
	J = e
	goto e
}
func Fn17179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, F int32
	var u, G, j, H, k, I, J, K, L, l, v, N, b, w, O, P int64
	var Q, R, S, T, U, c, h, p, d, e, x, q, f, g, y, i int64
	var z, n, A, B, r, C, o, D, s, E int64
	base.MemoryFill(m, l0, int32(0), int32(432))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = l2
	t = l0 + 80
	m.T0[l2].(func(*base.Module, int32, int32, int32))(m, t, t, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 10927
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 10928
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+95)))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	j = 16
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	k = 24
	I = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+90)))
	l = 8
	v = 32
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	b = u | (G<<(uint(j)%64) | H<<(uint(k)%64) | (I|(J<<(uint(j)%64)|K<<(uint(k)%64)|L<<(uint(l)%64)))<<(uint(v)%64) | N<<(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	c = w | (O<<(uint(j)%64) | P<<(uint(k)%64) | (Q|(R<<(uint(j)%64)|S<<(uint(k)%64)|T<<(uint(l)%64)))<<(uint(v)%64) | U<<(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = 10929
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = c
	p = 63
	d = 1
	e = w<<(uint(p)%64) | int64(uint64(b)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e
	x = int64(uint64(c) >> (uint(d) % 64))
	q = -2233785415175766016
	f = x ^ (h-u&d)&q
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = f
	g = x<<(uint(p)%64) | int64(uint64(e)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = g
	y = int64(uint64(f) >> (uint(d) % 64))
	i = y ^ (h-e&d)&q
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = i
	z = e ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = z ^ b
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = b ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+288)) = c ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = b ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = c ^ i
	n = y<<(uint(p)%64) | int64(uint64(g)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = n ^ b
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = z
	A = f ^ i
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = A
	B = e ^ n
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = B
	r = g ^ n
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = c ^ A
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = b ^ B
	*(*int64)(unsafe.Add(a, uint32(l0)+280)) = b ^ r
	C = e ^ r
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = C
	o = (h-g&d)&q ^ int64(uint64(i)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = b ^ C
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = o ^ c
	D = o ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = D
	s = o ^ i
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = c ^ D
	*(*int64)(unsafe.Add(a, uint32(l0)+272)) = s ^ c
	E = s ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+336)) = E ^ c
	return
}
func Fn17654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, ah, j, k, v, w, x, c, l, y, ai, d, i, z, A int32
	var e, n, f, B, g, h, C, D, o, E, F, G, H, p, I, J int32
	var K, L, q, N, O, P, Q, r, R, S, T, U, s, V, W, X int32
	var Y, t, Z, aa, ab, ac, u, ad, ae, af int32
	ag = m.G0
	b = ag - 16
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = ah
	k = 0
a:
	if uint32(j) < 4 {
		goto b
	}
	v = 4
	w = j - v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + v
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	l = c & -2004318072
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32((int32(uint32(l)>>1)|int32(uint32(l)>>2)|int32(uint32(l)>>3))&c != y)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai != 0 {
		af = y
		goto c
	}
	d = 4
	i = 15
	z = c & i
	A = d - z
	e = 31
	n = A >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = -1
	B = n ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	g = l0 + k
	h = 8380421
	*(*int32)(unsafe.Add(a, uint32(g))) = B&A | n&(h-z)
	C = int32(uint32(c)>>(uint(d)%32)) & i
	D = d - C
	o = D >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	E = o ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g+d))) = E&D | o&(h-C)
	F = 8
	G = int32(uint32(c)>>(uint(F)%32)) & i
	H = d - G
	p = H >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	I = p ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g+F))) = I&H | p&(h-G)
	J = 12
	K = int32(uint32(c)>>(uint(J)%32)) & i
	L = d - K
	q = L >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	N = q ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g+J))) = N&L | q&(h-K)
	O = 16
	P = int32(uint32(c)>>(uint(O)%32)) & i
	Q = d - P
	r = Q >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	R = r ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g+O))) = R&Q | r&(h-P)
	S = 20
	T = int32(uint32(c)>>(uint(S)%32)) & i
	U = d - T
	s = U >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	V = s ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g+S))) = V&U | s&(h-T)
	W = 24
	X = int32(uint32(c)>>(uint(W)%32)) & i
	Y = d - X
	t = Y >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Z = t ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g+W))) = Z&Y | t&(h-X)
	aa = 28
	ab = int32(uint32(c) >> (uint(aa) % 32))
	ac = d - ab
	u = ac >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	ad = u ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g+aa))) = ad&ac | u&(h-ab)
	ae = k + 32
	if ae != 1024 {
		j = w
		k = ae
		goto a
	}
	af = 1
c:
	return af
b:
	return 0
}
func Fn18478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, e, H, I, J, K, v, L, N, n, O, w, P, Q, R, o int32
	var S, x, T, U, j, k, V, W, X, Y, Z, aa, p, y, ab, ac int32
	var ad, ae, b, q, af, r, ag, s, ah, f, z, ai, A, g, aj, l int32
	var h, ak, c, i, B, al, C, am, t, an, ao, ap, D, aq, ar, E int32
	var as, u, at, au, d int32
	var av, aw, ax, ay, az, aA, F, aB, aC int64
	G = m.G0
	e = G - 16
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch H {
	case 0:
		goto d
	case 1:
		goto e
	default:
		d = 0
	}
b:
	m.G0 = e + 16
	return d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(v) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != 0 {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8982879, 197, 8777779)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 128, o, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = o
	goto b
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	J = Fn18479(m, l0, l1, l2, l3, I&1)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		d = J
		goto b
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	d = 1
	goto b
g:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8982879, 237, 8777961)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 106, n, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = n
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto k
	}
	T = Fn14336(m, x)
	a = m.M
	U = base.I32_div_s(T+7, int32(8))
	j = U
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	k = Fn15838(m, j, 8982879, 242)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	W = Fn18479(m, l0, k, e+12, j, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 1 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	u = 1
c:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15848(m, k, at, 8982879, 261)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = u
	goto b
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != 0 {
		goto j
	}
	goto i
k:
	j = -1
	goto l
m:
	d = 0
	goto b
n:
	u = 0
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = m.G0
	b = ae - 144
	m.G0 = b
	q = Fn15109(m, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = Fn15434(m, ad, 9201311, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if r == 0 {
		goto q
	}
	s = Fn15430(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if s != 0 {
		goto r
	}
	D = 0
s:
	Fn15431(m, s)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15436(m, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = D
t:
	m.G0 = b + 144
	if E == 0 {
		u = 0
		goto c
	}
	goto p
q:
	E = 0
	goto t
r:
	f = b + 32
	z = 0
	if q == z {
		A = z
		goto u
	}
	ai = Fn27955(m, q)
	a = m.M
	A = ai
u:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8445505
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8410788
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	av = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aw
	l = b + 72
	if y != 0 {
		goto v
	}
	c = l
w:
	i = b + 12
	B = 0
	if p == B {
		C = B
		goto x
	}
	al = Fn27955(m, p)
	a = m.M
	C = al
x:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = 8764703
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	az = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = aA
	t = b + 12
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	F = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(t))) = F
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	aB = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aC
	ao = Fn15432(m, s, l1, Z, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = base.B2i32(0 < ao)
	goto s
v:
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8695048
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	ax = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l))) = ay
	c = b + 92
	goto w
}
func Fn18484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, B, D, d, b, j, k, l, n, o, q, r, s, t, u int32
	var Q, R, S, T, U, V, W, X, Y, E, F, Z, C, A, aa, ab int32
	var ac, v, w, x, y, z, e, f, g, h, i, G, H, I, ad, J int32
	var ae, af, K, ag, ah, L, ai, aj, ak, al, am, an, ao, ap, aq, N int32
	var O, ar, as, p int32
	c = 0
	P = m.G0
	B = P - 16
	m.G0 = B
	if l0 == c {
		p = c
		goto b
	}
	if l1 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto f
	}
	d = l1
	b = D
	j = c
	k = c
	l = c
	n = c
	o = c
	q = c
	r = c
	s = c
	t = c
	u = c
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Q - 99 {
	case 0:
		goto k
	default:
		v = j
		w = k
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = t
		i = u
	case 8:
		goto l
	}
d:
	G = d + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		d = G
		b = H
		j = v
		k = w
		l = x
		n = y
		o = z
		q = e
		r = f
		s = g
		t = h
		u = i
		goto j
	}
	if h != 0 {
		goto m
	}
n:
	if f == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K != 0 {
		goto o
	}
	L = 9355702
p:
	ai = Fn15927(m, f, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto g
	}
	p = 0
b:
	m.G0 = B + 16
	return p
f:
	p = 1
	goto b
c:
	v = j
	w = k
	x = l
	y = n
	z = o
	e = q
	f = r
	g = s
	h = t
	i = u
	goto d
e:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8965895, A, 8613145)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	Fn14961(m, 57, 252, 8908320, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = 0
	goto b
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S != 100 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T != 102 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U != 45 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch V - 100 {
	case 0:
		goto q
	default:
		v = j
		w = k
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = t
		i = u
		goto d
	case 11:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	}
k:
	R = Fn27948(m, 8764704, b+1)
	a = m.M
	if R != 0 {
		goto c
	}
	if j == 0 {
		v = d
		w = k
		x = l
		y = n
		z = o
		e = d
		f = r
		g = s
		h = t
		i = u
		goto d
	}
	A = 262
	goto e
t:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if E != 107 {
		goto u
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if F != 109 {
		goto v
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	C = Z
h:
	if C != 0 {
		goto c
	}
	if o == 0 {
		v = j
		w = k
		x = l
		y = n
		z = d
		e = q
		f = r
		g = s
		h = t
		i = d
		goto d
	}
	A = 335
	goto e
s:
	Y = Fn27948(m, 8815412, b+5)
	a = m.M
	if Y != 0 {
		goto c
	}
	if k == 0 {
		v = j
		w = d
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = d
		i = u
		goto d
	}
	A = 324
	goto e
r:
	X = Fn27948(m, 8685522, b+5)
	a = m.M
	if X != 0 {
		goto c
	}
	if l == 0 {
		v = j
		w = k
		x = d
		y = n
		z = o
		e = q
		f = r
		g = d
		h = t
		i = u
		goto d
	}
	A = 313
	goto e
q:
	W = Fn27948(m, 8445567, b+5)
	a = m.M
	if W != 0 {
		goto c
	}
	if n == 0 {
		v = j
		w = k
		x = l
		y = d
		z = o
		e = q
		f = d
		g = s
		h = t
		i = u
		goto d
	}
	A = 302
	goto e
u:
	C = 107 - E
	goto h
v:
	C = 109 - F
	goto h
a:
	return 0
m:
	I = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch ad {
	case 0:
		J = 9355702
	case 1:
		goto w
	default:
		p = I
		goto b
	}
x:
	ae = Fn15927(m, h, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		p = I
		goto b
	}
	goto n
w:
	J = 9201311
	goto x
g:
	if g == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = Fn15914(m, g, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto i
	}
	p = 0
	goto b
o:
	ag = Fn15109(m, K)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	L = ag
	goto p
i:
	if i == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ap = Fn15936(m, i, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		p = 0
		goto b
	}
y:
	if e == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if N != 0 {
		goto z
	}
	O = 9355702
A:
	ar = Fn15927(m, e, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	p = 0
	goto b
z:
	O = N
	goto A
}
func Fn19135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, c, q, D, E, F, G, f, H, g, I, J, K, r, L, N int32
	var h, O, P, Q, i, R, S, T, U, j, V, W, X, Y, k, Z int32
	var s, aa, ab, ac, l, ad, n, o, t, u, v, w, ae, af, ag, ah int32
	var ai, p, aj, x, y, ak, al, am, e, an, ao, ap, aq, ar, z, as int32
	var at, au, av, aw, A, ax, d, ay, az, aA, aB, aC, aD, aE, aF, b int32
	var B, aG, aH int64
	_, _, _ = E, I, ay
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch q - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		f = q
	}
j:
	if f != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = 0
	I = Fn19133(m, l0, H, g, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	r = K
l:
	switch r {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
h:
	if l2 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(l3) < uint32(S) {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(l3) <= uint32(W) {
		goto d
	}
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8983602, 514, 8929131)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 36, 106, k, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	b = k
b:
	m.G0 = c + 16
	return b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		f = G
		goto j
	}
a:
	return 0
m:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8983602, 502, 8929131)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 193, i, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = i
	goto b
n:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8983602, 498, 8929131)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 192, h, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = h
	goto b
k:
	r = f
	goto l
d:
	s = 0
	if l4 == s {
		n = s
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(l5) <= uint32(aa) {
		n = l5
		goto e
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8983602, 523, 8929131)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 184, l, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = l
	goto b
o:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8983602, 509, 8929131)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 36, 124, j, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	b = j
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	o = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	u = t + o
	if uint32(u) <= uint32(o) {
		goto p
	}
	v = u
q:
	if t != 0 {
		goto r
	}
	w = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = w
	if l2 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, l4, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		x = 0
		y = 0
		goto f
	}
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8983602, 551, 8929131)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 204, p, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b = p
	goto b
p:
	v = o
	goto q
r:
	w = v
	goto s
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = Fn19137(m, l0, c+12, ak, al, am, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ao) <= uint32(e) {
		goto u
	}
g:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8983602, 566, 8929131)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 189, z, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn19138(m, l0, aD, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	b = base.B2i32(aF == 1)
	goto b
t:
	x = l4
	y = n
	goto f
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, at, e, x, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = A
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	B = 1000000000
	ay = Fn27713(m, 0, B, d+8)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aH = base.I64_div_u_s(aG, B)
	m.G0 = d + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aH
	az = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aA == 0 {
		goto c
	}
	aB = Fn19134(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aB
	goto c
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(e) <= uint32(ap) {
		goto v
	}
	goto g
	goto g
}
func Fn19936(m *base.Module, l0 int32) {
	a := m.M
	var b, d, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, f, c, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, g, e, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, h, aq, i int32
	var j, ar, k, as int32
	_, _, _, _, _, _ = x, z, T, V, ak, am
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(l) <= uint32(d) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(n) <= uint32(d) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(p) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(Z) <= uint32(e) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(aa) <= uint32(e) {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(e) < uint32(ac) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if h != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+304))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i - j
	if i == j {
		goto n
	}
	k = 0
o:
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(k)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = as
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if r != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	if t != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
p:
	Fn19856(m, b, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
q:
	u = *(*int32)(unsafe.Add(a, _consts[81]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = A - 1
	goto r
i:
	c = f
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[F].(func(*base.Module, int32, int32))(m, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(H) <= uint32(c) {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(I) <= uint32(c) {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(K) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if g != 0 {
		c = g
		goto s
	}
	goto j
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if N != 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, _consts[79]))
	if P != 0 {
		goto v
	}
w:
	X = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto d
u:
	Fn19856(m, b, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25702016
	U = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = U - R
	V = 25702052
	W = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = W - 1
	goto w
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if ae != 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, _consts[79]))
	if ag != 0 {
		goto y
	}
z:
	ao = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[ao].(func(*base.Module, int32))(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	goto c
x:
	Fn19856(m, b, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
y:
	ah = *(*int32)(unsafe.Add(a, _consts[81]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25702016
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = al - ai
	am = 25702052
	an = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = an - 1
	goto z
l:
	Fn20066(m, b, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
n:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	k = ar
	goto o
}
func Fn20555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, G, d, H, I, u, J, j, v, c, K, k, L, N, O, f int32
	var P, Q, b, w, R, S, g, T, U, V, x, h, W, X, y, Y int32
	var Z, aa, z, ab, ac, ad, A, ae, af, ag, ah, ai, aj, ak, B, l int32
	var al, am, an, ao, n, ap, aq, ar, o, as, p, q, e, at, i, r int32
	var s, au, C, av, aw, ax, D, ay, az, E, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, F, aL int32
	_, _ = L, aG
	t = 0
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	u = H + I
	if u == t {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if J != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = u + j - 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+112))
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if K <= k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k + 1
	O = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f = O + k*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = 77
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if P <= 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b = Q
	w = t
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R < 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if g != 0 {
		goto i
	}
j:
	Fn19917(m, l0, 8463987, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 <= aj {
		goto k
	}
l:
	F = w + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if F < aL {
		b = b + 24
		w = F
		goto h
	}
b:
	m.G0 = d + 32
	return
f:
	L = Fn20060(m, c, 77, 0, j, v)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto g
	}
a:
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 1
	h = Fn20567(m, V, x, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = 0
	ae = Fn20477(m, c, 120, ad, A, A, h, -9)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	Fn20536(m, l0, 0, 9243844, d+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
i:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == 1 {
		goto m
	}
	goto j
n:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = Fn20086(m, l0, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	z = aa
q:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
	goto o
p:
	z = y
	goto q
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	B = base.B2i32(ak == 0)
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if am != 0 {
		goto r
	}
	n = B
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if ap != 0 {
		goto t
	}
	o = n
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(al)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = Fn20567(m, as, q, o+1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if q <= 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	i = p + 8
	r = e + 20
	s = 0
v:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	C = Fn20086(m, l0, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if C != 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	D = ax
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	*(*uint8)(unsafe.Add(a, uint32(ay+s))) = uint8(az)
	E = s + 1
	if q != E {
		i = i + 16
		r = r + 4
		s = E
		goto v
	}
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if aA != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aB != 0 {
		goto e
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	aD = aC + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aD)
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = Fn20477(m, c, 120, aE, aF+o, 0, e, -9)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	Fn20536(m, l0, 0, 9243389, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto l
r:
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = ao + B
	goto s
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	o = ar + n
	goto u
w:
	D = C
	goto x
}
func Fn21190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, T, f, p, e, q, A, r, g, B, U, C, b, s, h, D int32
	var V, E, i, t, c, W, X, Y, Z, aa, ab, ac, ad, ae, af, F int32
	var ag, ah, G, ai, d, H, I, J, k, K, L, u, N, O, v, P int32
	var w, x, y, Q, z, aj, R, l, j, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, S, n int32
	_, _, _, _ = aa, ac, ao, aq
	o = 0
	T = m.G0
	f = T + -64
	m.G0 = f
	if l4 <= o {
		goto g
	}
	p = o
	e = f
	q = 64
h:
	A = p + 1
	if A < l4 {
		goto i
	}
	r = A
j:
	g = p
k:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l3+g))))
	if B < 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if U != 0 {
		goto m
	}
	C = g + 1
	if r != C {
		g = C
		goto k
	}
	b = r
c:
	if b == l4 {
		goto n
	}
	s = b + 1
	if l4 <= s {
		i = s
		t = b
		goto d
	}
	h = s
o:
	D = int32(*(*int8)(unsafe.Add(a, uint32(l3+h))))
	if 0 <= D {
		goto p
	}
q:
	E = h + 1
	if l4 != E {
		h = E
		goto o
	}
	i = l4
	t = l4 - 1
d:
	c = i - b
	if q < c {
		goto r
	}
	d = e
	H = q
s:
	if c <= 0 {
		goto e
	}
	I = b + l3
	J = 0
	if b+1 != i {
		goto t
	}
	x = J
u:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+I))))
	if uint32((y-65)&255) < 26 {
		goto v
	}
	Q = y
w:
	*(*uint8)(unsafe.Add(a, uint32(x+d))) = uint8(Q)
e:
	z = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, 0, d, c, b, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = t + 2
	if l4 <= R {
		l = z
		j = d
		goto f
	}
	if z == 0 {
		p = R
		e = d
		q = H
		goto h
	}
	l = z
	j = d
f:
	if j != f {
		goto x
	}
y:
	if l != 101 {
		goto z
	}
	S = 0
A:
	n = S
b:
	m.G0 = f - -64
	return n
g:
	n = o
	goto b
i:
	r = l4
	goto j
l:
	b = g
	goto c
m:
	b = g
	goto c
n:
	l = 0
	j = e
	goto f
B:
	i = h
	t = h - 1
	goto d
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D))))
	if V == 0 {
		goto B
	}
	goto q
r:
	if e != f {
		goto C
	}
D:
	F = 7
	ag = Fn19861(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		n = F
		goto b
	}
	G = Fn19863(m, base.I64_extend_i32_u(c)<<1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G == 0 {
		n = F
		goto b
	}
	d = G
	H = c << 1
	goto s
C:
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	if W != 0 {
		goto E
	}
F:
	ae = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[ae].(func(*base.Module, int32))(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto D
E:
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = 25702016
		ab = *(*int32)(unsafe.Add(a, _consts[82]))
		*(*int32)(unsafe.Add(a, _consts[82])) = ab - Y
		ac = 25702052
		ad = *(*int32)(unsafe.Add(a, _consts[83]))
		*(*int32)(unsafe.Add(a, _consts[83])) = ad - 1
		goto F
	}
a:
	return 0
t:
	k = J
G:
	K = k + d
	L = k + I
	u = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((u-65)&255) < 26 {
		goto H
	}
	N = u
I:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(N)
	O = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	if uint32((v-65)&255) < 26 {
		goto J
	}
	P = v
K:
	*(*uint8)(unsafe.Add(a, uint32(K+O))) = uint8(P)
	w = k + 2
	if c&2147483646 != w {
		k = w
		goto G
	}
	if c&1 == 0 {
		goto e
	}
	x = w
	goto u
H:
	N = u | 32
	goto I
J:
	P = v | 32
	goto K
v:
	Q = y | 32
	goto w
x:
	ak = *(*int32)(unsafe.Add(a, _consts[79]))
	if ak != 0 {
		goto L
	}
M:
	as = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[as].(func(*base.Module, int32))(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto y
L:
	al = *(*int32)(unsafe.Add(a, _consts[81]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25702016
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = ap - am
	aq = 25702052
	ar = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = ar - 1
	goto M
z:
	S = l
	goto A
}
func Fn21742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, b, x, y, h, z, i, j, k, l, A, n, B, C, D int32
	var E, g, F, G, o, H, I, J, d, K, L, N, O, p, P, q int32
	var Q, R, S, T, U, r, s, V, t, W, X, Y, Z, aa, ab, ac int32
	var ad, u, ae, af, ag, ah, v, w, ai, aj, ak, e int32
	f = m.G0
	c = f + -64
	m.G0 = c
	b = Fn21941(m, l1, 8673079)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	h = y | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(h)
	if l2 == 0 {
		goto i
	}
	j = h
j:
	k = j & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(k)
	l = k
k:
	if l&4 == 0 {
		goto l
	}
	if l0 == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if A&8 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, _consts[84]))
	if D <= 0 {
		goto e
	}
n:
	Fn21459(m, l0, 8665560, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 9025901
	g = Fn21717(m, l0, b, 8580213, f+-16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto o
	}
	if l0 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if s == 36 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if V&8 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, _consts[84]))
	if Y <= 0 {
		goto c
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9025901
	Z = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	Fn21459(m, l0, 9005384, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = 36
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(ab)
r:
	if l0 == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if ac&64 == 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if u != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	if ag <= 0 {
		goto b
	}
t:
	Fn21459(m, l0, 8798540, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	v = 0
	w = 1
	ai = Fn21716(m, l0, b, w, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		e = v
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ak != 0 {
		goto r
	}
	e = v
g:
	m.G0 = c - -64
	return e
a:
	return 0
h:
	e = 2
	goto g
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if base.B2i32(z != 0) == 0 {
		l = i
		goto k
	}
	j = i
	goto j
l:
	e = 0
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if B <= 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < C {
		goto n
	}
	goto e
o:
	if uint32(g) <= 101 {
		goto u
	}
	o = 8589576
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	Fn21447(m, l0, 8575089, f+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	J = I & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(J)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto f
	}
	switch int32(1) {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
f:
	if l0 == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if p == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if P&8 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if q != 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	if S <= 0 {
		goto d
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9063818
	T = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	Fn21459(m, l0, 9005384, f+-48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(r)
	e = r
	goto g
u:
	G = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[86])))
	o = G
	goto v
y:
	N = Fn21317(m, d)
	a = m.M
	if N != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+440))
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = O | 4
	goto f
x:
	L = *(*int32)(unsafe.Add(a, uint32(d)+440))
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = L | 4
	goto f
w:
	K = *(*int32)(unsafe.Add(a, uint32(d)+440))
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = K & -5
	goto f
z:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Q <= 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < R {
		goto A
	}
	goto d
p:
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if W <= 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < X {
		goto q
	}
	goto c
s:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ae <= 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < af {
		goto t
	}
	goto b
	goto b
}
func Fn22040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, K, b, f, h, L, N, s, t, g, O, d, P, u, v, i int32
	var Q, R, S, w, x, y, T, U, z, j, V, W, X, A, B, C int32
	var Y, Z, D, aa, ab, ac, n, c, ad, ae, E, af, ag, ah, ai, F int32
	var aj, o, ak, p, al, am, an, ao, ap, G, aq, ar, as, k, at, au int32
	var q, av, aw, ax, ay, az, H, I, aA, l, aB, aC, e, aD, J, aE int32
	var aF, aG, aH, aI, aJ int32
	_, _, _, _, _ = al, an, aq, av, ax
	r = 0
	K = m.G0
	b = K - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Fn14946(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = 2147483647
	if uint32(s) <= uint32(l3) {
		goto n
	}
	t = l3
o:
	g = Fn13492(m, N, l2, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < g {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d != 0 {
		goto q
	}
	c = base.B2i32(g <= 0)
b:
	switch c {
	case 0:
		goto c
	default:
	case 2:
		H = 1
		goto i
	case 3:
		goto r
	case 6:
		goto s
	}
	F = 81
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aj == F {
		l = F
		goto e
	}
	o = Fn14949(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if g|o != 0 {
		goto t
	}
	if c != 5 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k == 81 {
		l = k
		goto e
	}
	if k != 0 {
		e = k
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if at&1 != 0 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if q != 0 {
		goto v
	}
	ax = Fn21616(m, b - -64, 256, 8400935, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b - -64
	Fn21447(m, l1, 8955751, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = 56
d:
	if l1 == 0 {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aD&8 == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if J != 0 {
		goto x
	}
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aG <= 0 {
		goto f
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(aH)>>2) & 1
	Fn21452(m, l1, l0, 9239995, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	m.G0 = b + 320
	return e
a:
	return 0
n:
	t = s
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	e = r
	goto d
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	aC = aB & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(aC)
	e = l
	goto d
c:
	I = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aA != 0 {
		e = I
		goto d
	}
	l = I
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = H
	l = 81
	goto e
r:
	H = 2
	goto i
s:
	if l1 == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ad != 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ae&8 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if E != 0 {
		goto y
	}
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah <= 0 {
		goto c
	}
	Fn21452(m, l1, l0, 8404126, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
q:
	if 0 < g {
		n = 0
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+124))
	switch u - 1 {
	case 0:
		n = u
		goto g
	case 1:
		goto h
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if v == 3 {
		goto B
	}
	z = v
C:
	if z == 2 {
		goto D
	}
E:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+52))
	D = Z - 4
	if uint32(D) < 5 {
		goto F
	}
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if aa&2 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if ab != 0 {
		goto h
	}
	c = 6
	goto b
g:
	c = n
	goto b
A:
	c = 1
	goto b
F:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[87]))))
	n = ac
	goto g
h:
	c = 5
	goto b
B:
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Q = Fn14235(m, i, 1)
	a = m.M
	if Q != 0 {
		goto G
	}
	R = Fn14235(m, i, 2)
	a = m.M
	if R != 0 {
		goto H
	}
	S = Fn14235(m, i, 4)
	a = m.M
	if S != 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z = U
	goto C
G:
	c = 2
	goto b
H:
	c = 3
	goto b
I:
	w = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if w == 3 {
		goto J
	}
	x = 5
K:
	if w == 2 {
		goto L
	}
	y = x
M:
	c = y
	goto b
J:
	x = 8
	goto K
L:
	y = 7
	goto M
D:
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	V = Fn14235(m, j, 2)
	a = m.M
	if V != 0 {
		goto N
	}
	W = Fn14235(m, j, 1)
	a = m.M
	if W != 0 {
		goto O
	}
	X = Fn14235(m, j, 4)
	a = m.M
	if X != 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y != 0 {
		goto k
	}
	goto E
N:
	c = 3
	goto b
O:
	c = 2
	goto b
P:
	A = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if A == 3 {
		goto Q
	}
	B = 5
R:
	if A == 2 {
		goto S
	}
	C = B
T:
	c = C
	goto b
Q:
	B = 8
	goto R
S:
	C = 7
	goto T
y:
	af = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if af <= 0 {
		goto c
	}
	goto z
t:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if o != 0 {
		goto U
	}
	if c != 5 {
		goto l
	}
	if p == 0 {
		goto l
	}
	an = Fn22116(m, p, b - -64, 256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	Fn21447(m, l1, 8955751, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = 56
	goto d
U:
	al = Fn22016(m, o, b - -64, 256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
l:
	if uint32(c) <= 11 {
		goto V
	}
	G = 8640600
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	aq = Fn21616(m, b - -64, 256, 8580213, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto m
V:
	ap = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[88])))
	G = ap
	goto W
u:
	Fn21447(m, l1, 8400935, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = 56
	goto d
v:
	av = Fn22116(m, q, b - -64, 256)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aE <= 0 {
		goto f
	}
	goto j
	goto j
}
func Fn22463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, E, F, G, H, I, f, g, h, i, j, e, k, l, n, o int32
	var J, K, L, N, O, P, Q, R, S, T, p, q, r, s, t, c int32
	var u, U, V, v, w, x, W, X, Y, Z, aa, ab, ac, ad, y, z int32
	var A, B, C, ae, af, ag, ah, ai, b, aj, ak, al, D, am, an, ao int32
	d = l2 + l3
	if 14 <= uint32(l2) {
		goto e
	}
	if uint32(l2) < 6 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ae != 74 {
		goto a
	}
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if af != 70 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ag != 88 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ah != 88 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ai != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	switch aj - 16 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = d
b:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.T0[an].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
i:
	return
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 77
	goto b
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 74 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F != 70 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if G != 73 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if H != 70 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I != 0 {
		goto c
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+285)) = uint8(h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+286)) = uint8(i)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	e = 8
	k = j<<(uint(e)%32) | int32(uint32(j)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+288)) = uint16(k)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	n = l<<(uint(e)%32) | int32(uint32(l)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+290)) = uint16(n)
	if g != f {
		goto j
	}
	p = h
	q = k
	r = n
	s = i
	t = f
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	u = 65535
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r & u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q & u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p & 255
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 87
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[U].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if v|w != 0 {
		goto l
	}
	y = v
	z = w
m:
	A = d - 14
	B = 255
	if A == z&B*(y&B)*3 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 88
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 119
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+285)))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+284)))
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+286)))
		R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+290)))
		S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+288)))
		T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+285)))
		p = T
		q = S
		r = R
		s = Q
		t = P
		goto k
	}
d:
	return
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 90
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[aa].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	y = ad
	z = ac
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108
	goto b
}
func Fn22604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, ak, C, al, D, am, E, F, G, q, r, c, g, H, I, J int32
	var K, L, N, h, i, j, s, t, O, an, d, P, ao, ap, Q, aq int32
	var ar, e, as, k, u, at, b, l, au, n, av, R, v, aw, S, ax int32
	var T, ay, f, w, az, aA, aB, x, aC, aD, aE, U, V, y, W, X int32
	var Y, aF, Z, aa, o, p, ab, ac, ad, aG, ae, af, aH, aI, ag, aJ int32
	var aK, aL, ah, z, aM, ai, aN, aj, aO, A, aP, aQ, aR int32
	B = l2 << 2
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B+ak)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al+B)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = am + l2<<3
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	H = *(*int32)(unsafe.Add(a, uint32(g)+52))
	I = *(*int32)(unsafe.Add(a, uint32(g)+48))
	J = *(*int32)(unsafe.Add(a, uint32(g)+44))
	K = *(*int32)(unsafe.Add(a, uint32(g)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = int32(uint32(L) >> 1)
	if N != 0 {
		h = 0
		i = F
		j = G
		s = C
		t = D
		O = N
		for {
			an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			d = 2
			P = an << (uint(d) % 32)
			ao = *(*int32)(unsafe.Add(a, uint32(J+P)))
			ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
			Q = ap << (uint(d) % 32)
			aq = *(*int32)(unsafe.Add(a, uint32(I+Q)))
			ar = *(*int32)(unsafe.Add(a, uint32(P+H)))
			e = h + r
			as = *(*int32)(unsafe.Add(a, uint32(Q+K)))
			k = c + as
			u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			at = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
			*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(at)
			b = 1
			l = c + (aq+ar)>>16
			au = int32(*(*uint8)(unsafe.Add(a, uint32(u+l))))
			*(*uint8)(unsafe.Add(a, uint32(e+b))) = uint8(au)
			n = ao + c
			av = int32(*(*uint8)(unsafe.Add(a, uint32(u+n))))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(av)
			R = 5
			v = int32(*(*uint8)(unsafe.Add(a, uint32(j+b))))
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(k+v))))
			*(*uint8)(unsafe.Add(a, uint32(e+R))) = uint8(aw)
			S = 4
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
			*(*uint8)(unsafe.Add(a, uint32(e+S))) = uint8(ax)
			T = 3
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+n))))
			*(*uint8)(unsafe.Add(a, uint32(e+T))) = uint8(ay)
			f = h + q
			w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			az = int32(*(*uint8)(unsafe.Add(a, uint32(k+w))))
			*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(az)
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+l))))
			*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(aA)
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+n))))
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aB)
			x = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
			*(*uint8)(unsafe.Add(a, uint32(f+R))) = uint8(aC)
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(x+l))))
			*(*uint8)(unsafe.Add(a, uint32(f+S))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(x+n))))
			*(*uint8)(unsafe.Add(a, uint32(f+T))) = uint8(aE)
			U = i + d
			V = j + d
			y = h + 6
			W = s + b
			X = t + b
			Y = O - b
			if Y != 0 {
				h = y
				i = U
				j = V
				s = W
				t = X
				O = Y
				continue
			}
			break
			break
		}
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		Z = U
		aa = V
		o = y + q
		p = y + r
		ab = W
		ac = X
		ad = aF
	} else {
		Z = F
		aa = G
		o = q
		p = r
		ab = C
		ac = D
		ad = L
	}
	if ad&1 != 0 {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		ae = 2
		af = aG << (uint(ae) % 32)
		aH = *(*int32)(unsafe.Add(a, uint32(J+af)))
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		ag = aI << (uint(ae) % 32)
		aJ = *(*int32)(unsafe.Add(a, uint32(I+ag)))
		aK = *(*int32)(unsafe.Add(a, uint32(af+H)))
		aL = *(*int32)(unsafe.Add(a, uint32(ag+K)))
		ah = c + aL
		z = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(ah+z))))
		*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(aM)
		ai = c + (aK+aJ)>>16
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(z+ai))))
		*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(aN)
		aj = aH + c
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(z+aj))))
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aO)
		A = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(ah+A))))
		*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(aP)
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A+ai))))
		*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aQ)
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+aj))))
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aR)
	} else {
	}
	return
}
func Fn22767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, K, w, L, N, O, P, x, l, Q, e, j, c, R, n, S int32
	var T, y, o, f, U, p, V, W, z, A, g, k, B, q, C, h int32
	var X, D, Y, E, r, d, i, Z, s, aa, t, F, ab, G, ac, u int32
	var H, ad, ae, af, ag, ah, ai, aj, v, I, ak, J, al int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if K != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if e <= 0 {
		g = e
		k = e
		goto b
	}
	j = e<<2 + 23881648
	c = e
i:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l+R<<1))))
	if 0 <= n {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if int32(uint32(0-n)>>(uint(T)%32)) != 0 {
		goto d
	}
k:
	y = 1
	if y < c {
		j = j - 4
		c = c - y
		goto i
	}
	A = 0
l:
	g = A
	k = 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if q <= g {
		goto m
	}
	v = q
	I = e
n:
	if v <= I {
		goto o
	}
e:
	return 1
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn22769(m, l0, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = (O + 1) & 7
	P = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	x = P
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x - 1
	goto h
p:
	x = w
	goto q
a:
	return 0
d:
	o = j
	f = c
r:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l+U<<1))))
	if 0 <= p {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if int32(uint32(0-p)>>(uint(W)%32)) != 0 {
		g = c
		k = f
		goto b
	}
t:
	z = 1
	if z < f {
		o = o - 4
		f = f - z
		goto r
	}
	A = c
	goto l
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if int32(uint32(n)>>(uint(S)%32)) == 0 {
		goto k
	}
	goto d
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if int32(uint32(p)>>(uint(V)%32)) == 0 {
		goto t
	}
	g = c
	k = f
	goto b
m:
	C = b + 212
	h = q
u:
	X = *(*int32)(unsafe.Add(a, uint32(b+B<<2+148)))
	D = X + h*3
	if k < h {
		goto v
	}
w:
	E = 2
	r = h<<(uint(E)%32) + 23881648
	d = D - E
	i = h
x:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l+Z<<1))))
	if 0 <= s {
		goto y
	}
	G = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	u = int32(uint32(G-s) >> (uint(ac) % 32))
	if u == G {
		goto f
	}
	if u != 1 {
		goto z
	}
	Fn22770(m, l0, d, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn22770(m, l0, C, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	if i < g {
		h = i + 1
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	v = i + 1
	I = aj
	goto n
v:
	Fn22770(m, l0, D-3, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto w
A:
	Fn22770(m, l0, d, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn22770(m, l0, C, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
f:
	Fn22770(m, l0, d, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = r + 4
	d = d + 3
	i = i + 1
	goto x
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	t = int32(uint32(s) >> (uint(aa) % 32))
	if t == 0 {
		goto f
	}
	if t == 1 {
		goto A
	}
	F = 1
	Fn22770(m, l0, d+F, t&F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
z:
	H = 1
	Fn22770(m, l0, d+H, u&H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b+B<<2+148)))
	J = 3
	Fn22770(m, l0, ak+v*J-J, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, H, I, j, J, f, K, c, L, q, N, O, P, Q, R, S int32
	var T, U, r, s, t, u, V, W, X, Y, e, v, w, x, k, y int32
	var Z, l, g, aa, ab, ac, n, ad, ae, af, ag, ah, ai, b, aj, z int32
	var A, B, ak, al, am, an, ao, ap, aq, ar, as, at, C, D, E, au int32
	var av, aw, F, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, h, aM, aN, i, aO, d, aP, aQ, aR, aS, aT, o, G, aU int32
	var aV int64
	_, _, _, _, _, _, _ = ab, au, aE, aG, aI, aK, aM
	p = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < p {
		goto j
	}
	j = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < J {
		o = j
		goto e
	}
	f = l0 + 12
	K = m.G0
	c = K - 288
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L <= 0 {
		goto k
	}
	i = p
l:
	m.G0 = c + 288
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aO {
		o = j
		goto e
	}
	d = Fn25405(m, 20)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 23882724
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT + 1
	o = d
e:
	G = o
n:
	aU = m.G0
	m.G0 = aU + 32
	return G
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = Fn25525(m, c+252)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	if O != 0 {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch T {
	case 0:
		t = 9355702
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
	return 0
b:
	aM = Fn25523(m, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = h
	goto l
g:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= v {
		goto r
	}
	x = v
s:
	if x == 0 {
		goto t
	}
	y = Fn12103(m, e, 24307492, 24307452, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y == 0 {
		h = e
		goto b
	}
	l = 0
	g = Fn25527(m, c+216, 9355702, l, l, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn25588(m, y, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = Fn25525(m, c+180)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn22792(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = Fn25919(m, ah, g, -1, n, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A <= z {
		goto u
	}
	B = z
v:
	if B == 0 {
		goto w
	}
	ak = Fn12103(m, b, 23882972, 24307452, -2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn22795(m, b, f, ar, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = c + 16
	D = 0
	E = 157
	base.MemoryFill(m, C, D, E)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	au = Fn25546(m, g, 23883003, C, E, c+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aw {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aV != 13845283292017513 {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+141)))
	if F&120 != 16 {
		goto y
	}
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+143)))
	if aA == 4 {
		goto c
	}
	aB = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	aD = aC & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aD)
c:
	aE = Fn25523(m, n)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn25523(m, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	h = b
	goto b
o:
	P = Fn22792(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn25919(m, P, f, -1, q, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
	goto g
h:
	V = Fn22793(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn22794(m, V, f, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto g
f:
	u = t
	goto h
p:
	t = l0 + 31
	goto f
q:
	U = *(*int32)(unsafe.Add(a, uint32(f)+28))
	r = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if r != 0 {
		goto A
	}
	s = 9355702
B:
	u = s
	goto h
A:
	s = r
	goto B
r:
	x = e
	goto s
t:
	k = 0
	if k < w {
		h = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	h = k
	goto b
d:
	aI = Fn25523(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn25523(m, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 0
	goto b
u:
	B = b
	goto v
w:
	if 0 < A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.T0[an].(func(*base.Module, int32))(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
y:
	ax = F&65415 | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+141)) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	az = ay & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(az)
	goto z
m:
	if i != 0 {
		goto C
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	G = 0
	goto n
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.T0[aR].(func(*base.Module, int32))(m, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn22910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, h, H, I, p, J, K, L, q, N, O, P, i, j int32
	var Q, c, r, e, R, S, T, U, d, V, W, f, k, s, X, Y int32
	var t, Z, aa, ab, ac, u, ad, ae, v, g, af, w, l, x, ag, ah int32
	var ai, aj, ak, al, n int32
	var y int64
	var o, z, A, B, C, D, E float64
	F = m.G0
	b = F - 16
	m.G0 = b
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < G {
		goto a
	}
	h = Fn22913(m, l1, l2, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < I {
		goto a
	}
	if l3 < h {
		goto e
	}
	q = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	if 0^base.B2i32(q < l2) != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = Fn22913(m, l1, N, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	i = O
	j = h
g:
	if base.B2i32(l3 < i)&base.B2i32(j <= l3) == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Q {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 1
	e = Fn22908(m, c, base.F64_convert_i32_s(j+r), r, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn22908(m, c, base.F64_convert_i32_s(i+1), 0, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < U {
		goto a
	}
	d = Fn22908(m, c, base.F64_convert_i32_s(l3+1), 0, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < W {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, _consts[90]))
	z = base.F64_div(base.F64_convert_i32_s(d-e), o)
	if base.F64_ge(z, float64(0)) != 0 {
		goto i
	}
	A = float64(-0.5)
j:
	f = base.I32_trunc_sat_f64_s(base.F64_add(z, A))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	B = base.F64_div(base.F64_convert_i32_s(S-e), o)
	if base.F64_ge(B, float64(0)) != 0 {
		goto k
	}
	C = float64(-0.5)
l:
	k = base.I32_trunc_sat_f64_s(base.F64_add(B, C))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(base.B2i32(k == 12))
	s = Fn22909(m, l1, l2, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		goto a
	}
	if l3 < s {
		goto m
	}
	u = s
n:
	if k != 12 {
		g = f
		goto c
	}
	ad = Fn22915(m, c, e, d, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		g = f
		goto c
	}
	v = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	g = v
c:
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < af {
		goto a
	}
	if g <= 0 {
		goto o
	}
p:
	w = 0
	D = base.F64_div(base.F64_convert_i32_s(d-u), o)
	if base.F64_ge(D, float64(0)) != 0 {
		goto q
	}
	E = float64(-0.5)
r:
	l = base.I32_trunc_sat_f64_s(base.F64_add(D, E))
	if l < 0 {
		goto s
	}
	x = l
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	if k != 12 {
		n = w
		goto d
	}
	ag = Fn22914(m, c, d, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		n = w
		goto d
	}
	ai = Fn22908(m, c, base.F64_convert_i32_s(d-25), 0, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = Fn22915(m, c, e, ai, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	n = base.B2i32(ak == 0)
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
a:
	m.G0 = b + 16
	return
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
e:
	p = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	if 1^base.B2i32(p < l2) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 1
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = Fn22913(m, l1, J, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	i = h
	j = K
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
i:
	A = float64(0.5)
	goto j
k:
	C = float64(0.5)
	goto l
m:
	t = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = t
	if 1^base.B2i32(t < l2) != 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = Fn22909(m, l1, Z, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ac {
		goto a
	}
	u = aa
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 12
	goto p
q:
	E = float64(0.5)
	goto r
s:
	x = l + 12
	goto t
}
func Fn23478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, c, p, at, P, Q, au, d, R, S, e, q, av, r, aw, y int32
	var h, s, ax, z, i, t, ay, T, j, u, k, b, v, az, A, aA int32
	var aB, aC, aD, l, B, U, aE, C, V, aF, aG, aH, aI, W, X, f int32
	var D, E, F, Y, aJ, Z, G, aK, aa, w, ab, aL, H, x, I, ac int32
	var ad, ae, g, aM, af, ag, aN, n, aO, J, K, ah, ai, L, aj, N int32
	var ak, al, am, an, ao, o, ap, aq, O, aP, aQ, ar int32
	_, _ = aH, aP
	as = m.G0
	c = as - 128
	m.G0 = c
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if 32 <= uint32(p) {
		goto m
	}
	ar = 0
n:
	m.G0 = c + 128
	return ar
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = base.I32_extend16_s(p)
	if P < 0 {
		goto o
	}
	Q = P >> 5
p:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Q
	if p&17 != 0 {
		d = 0
		goto f
	}
	if p&2 != 0 {
		d = l0 + 6
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = au
f:
	R = 0
	S = c + 124
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	if e <= R {
		k = d
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 256 <= uint32(q) {
		goto q
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[91]))))
	if av&4 != 0 {
		goto e
	}
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d+e<<1-2))))
	if 256 <= uint32(r) {
		goto r
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))))
	if aw&4 == 0 {
		k = d
		goto a
	}
e:
	y = d
	h = R
s:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if 256 <= uint32(s) {
		goto t
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[91]))))
	if ax&4 != 0 {
		goto h
	}
i:
	z = e<<1 + d - 2
	i = e
u:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if 256 <= uint32(t) {
		goto v
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))))
	if ay&4 == 0 {
		j = h
		u = i
		goto b
	}
w:
	z = z - 2
	i = i - 1
	goto u
o:
	Q = at
	goto p
a:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	b = c + 60
	v = *(*int32)(unsafe.Add(a, uint32(c)+124))
	az = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	A = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if A == 0 {
		goto x
	}
	if v < -1 {
		goto j
	}
	if 1&base.B2i32(v == -1) != 0 {
		goto j
	}
	if v != -1 {
		l = v
		B = 8
		goto y
	}
	aC = Fn26892(m, A)
	a = m.M
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	l = aC
	B = aD
y:
	if l <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	U = B | -32
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 0
k:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	C = 0
	V = Fn25527(m, c+20, 9355702, C, C, C)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	Fn26704(m, b, V)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	aH = Fn25523(m, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	W = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 0 {
		O = W
		goto l
	}
	f = X
	D = l1 + 4
	E = 0
B:
	F = 0
C:
	Y = F + 2
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f+F))))
	if aJ != 0 {
		F = Y
		goto C
	}
	Z = (Y - 2) >> 1
	G = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aa < G {
		goto D
	}
	w = aa >> 5
E:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ab&1 != 0 {
		o = 255
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = base.I32_extend16_s(ab)
	if H < 0 {
		goto F
	}
	x = H >> 5
G:
	if G < x {
		goto H
	}
	I = x
I:
	ac = x - I
	if w < ac {
		goto J
	}
	ad = ac
K:
	ae = 0
	if ae <= w {
		goto L
	}
	g = ae
M:
	if f == 0 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = 0
	ag = f + af
	if Z < af {
		goto O
	}
	n = Z
P:
	aO = base.B2i32(g < n)
	J = base.B2i32(n < g) - aO
	if g < n {
		goto Q
	}
	K = n
R:
	if K <= 0 {
		o = J
		goto d
	}
	if H&2 != 0 {
		goto S
	}
	ah = aM
T:
	ai = I<<1 + ah
	if ai == ag {
		o = J
		goto d
	}
	L = ai
	aj = K + 1
	N = ag
U:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if ak == al {
		goto V
	}
	o = int32(uint32(ak-al)>>15) | 1
d:
	ap = base.I32_extend8_s(o)
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if ap == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if aq != 0 {
		f = aq
		D = D + 4
		E = E + 1
		goto B
	}
	O = W
l:
	aP = Fn26647(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	ar = O
	goto n
q:
	if uint32((q-8234)&65535) < 65508 {
		goto g
	}
	if uint32((q-8208)&65535) < 24 {
		goto g
	}
	goto e
r:
	if uint32((r-8234)&65535) < 65508 {
		k = d
		goto a
	}
	if 24 <= uint32((r-8208)&65535) {
		goto e
	}
	k = d
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(S))) = u - j
	k = d + j<<1
	goto a
Y:
	j = e
	u = e
	goto b
h:
	T = h + 1
	if e != T {
		y = y + 2
		h = T
		goto s
	}
	goto Y
t:
	if uint32((s-8234)&65535) < 65508 {
		goto i
	}
	if uint32((s-8208)&65535) < 24 {
		goto i
	}
	goto h
v:
	if uint32((t-8234)&65535) < 65508 {
		j = h
		u = i
		goto b
	}
	if uint32((t-8208)&65535) < 24 {
		j = h
		u = i
		goto b
	}
	goto w
x:
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aA)
	goto k
j:
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aB)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
z:
	U = B&31 | l<<5
	goto A
c:
	return 0
D:
	w = aK
	goto E
F:
	x = aL
	goto G
H:
	I = G
	goto I
J:
	ad = w
	goto K
L:
	g = ad
	goto M
N:
	ap = base.I32_extend8_s(base.B2i32(g != 0))
	goto W
O:
	aN = Fn26892(m, f+0)
	a = m.M
	n = aN
	goto P
Q:
	K = g
	goto R
S:
	ah = c + 66
	goto T
V:
	am = 2
	an = 1
	ao = aj - an
	if an < ao {
		L = L + am
		aj = ao
		N = N + am
		goto U
	}
	o = J
	goto d
X:
	O = E
	goto l
}
func Fn24346(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var p, j, U, V, W, D, q, E, X, d, Y, Z, aa, F, r, G int32
	var ab, e, ac, ad, ae, af, s, ag, f, t, H, u, I, b, k, v int32
	var w, x, g, J, ah, ai, h, y, K, z, L, c, l, A, B, C int32
	var i, N, aj int32
	var n, O, P, Q, o, R, S, T int64
	p = l0 + 7192
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if -1 <= j {
		goto f
	}
g:
	V = Fn27035(m, p, j+1, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if V == 0 {
		d = D
		goto h
	}
	q = D
i:
	E = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = E
	X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(X+q<<3))) = base.I64_extend_i32_s(l1)
	d = E
h:
	if -1 <= d {
		goto j
	}
k:
	Z = Fn27035(m, p, d+1, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if Z == 0 {
		e = F
		goto l
	}
	r = F
m:
	G = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(ab+r<<3))) = l2
	e = G
l:
	if -1 <= e {
		goto n
	}
o:
	ad = Fn27035(m, p, e+1, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	s = af
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = s + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(ag+s<<3))) = l3
p:
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2&-4294967296 == 4294967296 {
		h = f
		goto b
	}
	if l2 == 0 {
		h = f
		goto b
	}
	if 0 < f {
		h = f
		goto b
	}
	n = l2 & -49153
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if t != 0 {
		goto r
	}
	J = -1
s:
	Fn27034(m, l0+7212, n, J^-1, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = ai
b:
	if l3&-4294967296 == 4294967296 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	if 0 < h {
		goto c
	}
	o = l3 & -49153
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if y != 0 {
		goto t
	}
	N = -1
u:
	Fn27034(m, l0+7212, o, N^-1, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	return
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	if j < U {
		q = j
		goto i
	}
	goto g
a:
	return
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	if d < Y {
		r = d
		goto m
	}
	goto k
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	if e < ac {
		s = e
		goto q
	}
	goto o
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	u = base.I32_div_s(t, int32(2))
	O = *(*int64)(unsafe.Add(a, uint32(H+u<<3)))
	if n == O {
		g = u
		goto d
	}
	I = t
	b = u
	k = 0
	P = O
v:
	if uint64(n) < uint64(P) {
		goto w
	}
	if b == k {
		goto x
	}
	v = I
	w = b
y:
	x = base.I32_div_s(v+w, int32(2))
	Q = *(*int64)(unsafe.Add(a, uint32(H+x<<3)))
	if n != Q {
		I = v
		b = x
		k = w
		P = Q
		goto v
	}
	g = x
d:
	if 0 <= g {
		h = f
		goto b
	}
	J = g
	goto s
x:
	g = -2 - b
	goto d
w:
	if b == k {
		g = b ^ -1
		goto d
	}
	v = b
	w = k
	goto y
t:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	z = base.I32_div_s(y, int32(2))
	R = *(*int64)(unsafe.Add(a, uint32(K+z<<3)))
	if o == R {
		i = z
		goto e
	}
	L = y
	c = z
	l = 0
	S = R
z:
	if uint64(o) < uint64(S) {
		goto A
	}
	if c == l {
		goto B
	}
	A = L
	B = c
C:
	C = base.I32_div_s(A+B, int32(2))
	T = *(*int64)(unsafe.Add(a, uint32(K+C<<3)))
	if o != T {
		L = A
		c = C
		l = B
		S = T
		goto z
	}
	i = C
e:
	if 0 <= i {
		goto c
	}
	N = i
	goto u
B:
	i = -2 - c
	goto e
A:
	if c == l {
		i = c ^ -1
		goto e
	}
	A = c
	B = l
	goto C
}
func Fn24412(m *base.Module, l0 int32) {
	a := m.M
	var S, T, d, p, b, f, q, U, V, W, r, X, Y, Z, s, aa int32
	var ab, ac, t, u, g, v, w, ad, x, ae, af, ag, ah, h, y, ai int32
	var z, aj, A, B, C, i, D, E, ak, F, al, am, an, ao, j, G int32
	var ap, H, aq, ar, as, at, I, au, J, av, e, K, L, k, aw, ax int32
	var ay, N, az, aA, aB, l, aC, aD, aE, O, aF, aG, aH, P, aI, aJ int32
	var aK, n, aL, aM, aN, o, aO, aP, aQ, c, Q, R, aR, aS, aT, aU int32
	_ = ar
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if e != 0 {
		goto f
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if N != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if O != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if P != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if n != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if o != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if c != 0 {
		goto t
	}
u:
	aU = m.G0
	m.G0 = aU + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto v
	}
	J = d
w:
	Fn25407(m, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto e
v:
	b = p
	f = d + 4
x:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q != 0 {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r != 0 {
		goto A
	}
B:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s != 0 {
		goto C
	}
D:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t != 0 {
		goto E
	}
F:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A != 0 {
		goto G
	}
H:
	ar = Fn26647(m, b+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != 0 {
		b = I
		f = f + 4
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	J = au
	goto w
y:
	U = Fn24207(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn24872(m, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto z
	}
a:
	return
A:
	X = Fn24207(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn24872(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto B
C:
	aa = Fn24207(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn24872(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto D
E:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u != 0 {
		goto I
	}
	z = t
J:
	Fn25407(m, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto F
I:
	g = 0
	v = 0
	w = u
K:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	x = *(*int32)(unsafe.Add(a, uint32(ad+g)))
	if x != 0 {
		goto L
	}
	h = w
M:
	y = v + 1
	if uint32(y) < uint32(h) {
		g = g + 4
		v = y
		w = h
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	z = ai
	goto J
L:
	ae = Fn24207(m, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn24872(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = ah
	goto M
G:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B != 0 {
		goto N
	}
	H = A
O:
	Fn25407(m, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto H
N:
	C = 0
	i = C
	D = C
	E = B
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(ak+i)))
	if F != 0 {
		goto Q
	}
	j = E
R:
	G = D + 1
	if uint32(G) < uint32(j) {
		i = i + 4
		D = G
		E = j
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H = ap
	goto O
Q:
	al = Fn24207(m, F)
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
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = ao
	goto R
f:
	K = e - 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		goto S
	}
T:
	Fn24872(m, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto g
S:
	k = L<<6 + e + -64
U:
	aw = Fn26647(m, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != e {
		k = k + -64
		goto U
	}
	goto T
h:
	az = Fn24502(m, N)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn24872(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.T0[aD].(func(*base.Module, int32))(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto k
l:
	aF = Fn24207(m, O)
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
	goto m
n:
	aI = Fn24207(m, P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn24872(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto o
p:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.T0[aM].(func(*base.Module, int32))(m, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto q
r:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.T0[aP].(func(*base.Module, int32))(m, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q == 0 {
		goto b
	}
	R = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	if R != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	goto u
}
func Fn24646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bS, aG, aH, f, b, bT, W, X, bU, Y, aI, g, aJ, aK, aL, v int32
	var h, Z, bV, aa, aM, bW, aN, ab, H, bX, ac, ad, bY, ae, aO, i int32
	var aP, aQ, aR, w, aS, I, j, bZ, aT, aU, b0, af, ag, b1, ah, aV int32
	var k, aW, aX, aY, x, t, ai, b2, aj, aZ, b3, a0, a1, a2, a3, ak int32
	var al, y, b4, am, an, b5, ao, a4, l, a5, a6, a7, z, a8, J, n int32
	var b6, a9, ba, b7, ap, aq, b8, ar, bb, o, bc, bd, be, A, u, as int32
	var b9, at, bf, bg, bh, ca, bi, bj, E, F, K, L, O, bk, au, cb int32
	var P, av, cc, bl, aw, bm, G, bn, Q, cd, bo, bp, N, e, ce, bq int32
	var br, cf, ax, ay, cg, az, bs, p, bt, bu, bv, B, c, bw, ch, bx int32
	var ci, cj, ck, R, by, cl, cm, bz, q, cn, bA, bB, co, aA, aB, cp int32
	var aC, bC, r, bD, bE, bF, C, d, bG, cq, bH, cr, cs, ct, S, bI int32
	var cu, cv, bJ, cw, aD, aE, cx, aF, bK, s, bL, bM, bN, D, bO, T int32
	var U, cy, bP, bQ, bR, V int32
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aG < 0 {
		goto t
	}
	aH = aG >> 5
u:
	if 0 < aH {
		goto v
	}
	bR = l2
w:
	V = bR - l2
k:
	return V
t:
	aH = bS
	goto u
v:
	f = 0
	b = l2
x:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto y
	}
	X = W >> 5
z:
	if uint32(X) <= uint32(f) {
		v = 65535
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W&2 != 0 {
		goto A
	}
	Y = bU
B:
	aI = Y + f<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if g&63488 != 55296 {
		v = g
		goto a
	}
	if g&1024 == 0 {
		goto C
	}
	if f <= 0 {
		v = g
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aI-2))))
	if aL&64512 != 55296 {
		v = g
		goto a
	}
	v = g + aL<<10 - 56613888
a:
	h = v
D:
	Z = 0
	if h < Z {
		aa = Z
		goto o
	}
	if uint32(h) <= 255 {
		goto E
	}
	if 27 < uint32(h-8206) {
		aa = Z
		goto o
	}
	aa = base.B2i32(uint32(h-8232) < 4294967272)
o:
	aM = aa
F:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aN < 0 {
		goto G
	}
	ab = aN >> 5
H:
	if uint32(h) < 65536 {
		goto I
	}
	H = 2
J:
	if aM != 0 {
		goto K
	}
	bJ = -1
	if ab <= b {
		V = bJ
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aD < 0 {
		goto L
	}
	aE = aD >> 5
M:
	if uint32(aE) <= uint32(b) {
		D = 65535
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aD&2 != 0 {
		goto N
	}
	aF = cx
O:
	bK = aF + b<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	if s&63488 != 55296 {
		D = s
		goto b
	}
	if s&1024 == 0 {
		goto P
	}
	if b <= 0 {
		D = s
		goto b
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bK-2))))
	if bN&64512 != 55296 {
		D = s
		goto b
	}
	D = s + bN<<10 - 56613888
b:
	bO = D
Q:
	if bO != h {
		V = bJ
		goto k
	}
	T = f + H
	U = H + b
p:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bP < 0 {
		goto R
	}
	bQ = bP >> 5
S:
	if T < bQ {
		f = T
		b = U
		goto x
	}
	bR = U
	goto w
y:
	X = bT
	goto z
A:
	Y = l0 + 6
	goto B
C:
	aJ = f + 1
	if aJ == X {
		v = g
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(Y+aJ<<1))))
	if aK&64512 != 56320 {
		v = g
		goto a
	}
	h = g<<10 + aK - 56613888
	goto D
E:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))))
	aM = int32(uint32(bV)>>2) & 1
	goto F
G:
	ab = bW
	goto H
I:
	H = 1
	goto J
K:
	if ab <= b {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ac < 0 {
		goto U
	}
	ad = ac >> 5
V:
	if uint32(ad) <= uint32(b) {
		w = 65535
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ac&2 != 0 {
		goto W
	}
	ae = bY
X:
	aO = ae + b<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if i&63488 != 55296 {
		w = i
		goto c
	}
	if i&1024 == 0 {
		goto Y
	}
	if b <= 0 {
		w = i
		goto c
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aO-2))))
	if aR&64512 != 55296 {
		w = i
		goto c
	}
	w = i + aR<<10 - 56613888
c:
	aS = w
Z:
	if aS != h {
		goto aa
	}
	I = H + b
	j = f + H
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aT < 0 {
		goto ab
	}
	aU = aT >> 5
ac:
	if j == aU {
		E = j
		F = I
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if af < 0 {
		goto ad
	}
	ag = af >> 5
ae:
	if uint32(ag) <= uint32(j) {
		x = 65535
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af&2 != 0 {
		goto af
	}
	ah = b1
ag:
	aV = ah + j<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if k&63488 != 55296 {
		x = k
		goto e
	}
	if k&1024 == 0 {
		goto ah
	}
	if j <= 0 {
		x = k
		goto e
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aV-2))))
	if aY&64512 != 55296 {
		x = k
		goto e
	}
	x = k + aY<<10 - 56613888
e:
	t = x
ai:
	ai = 0
	if t < ai {
		aj = ai
		goto q
	}
	if uint32(t) <= 255 {
		goto aj
	}
	if 27 < uint32(t-8206) {
		aj = ai
		goto q
	}
	aj = base.B2i32(uint32(t-8232) < 4294967272)
q:
	aZ = aj
ak:
	if aZ == 0 {
		E = j
		F = I
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a0 < 0 {
		goto al
	}
	a1 = a0 >> 5
am:
	if a1 <= I {
		E = j
		F = I
		goto d
	}
	if uint32(t) < 65536 {
		goto an
	}
	a2 = 2
ao:
	a3 = t
	ak = j
	al = a2
	y = I
ap:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if am < 0 {
		goto aq
	}
	an = am >> 5
ar:
	if uint32(an) <= uint32(y) {
		z = 65535
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if am&2 != 0 {
		goto as
	}
	ao = b5
at:
	a4 = ao + y<<1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if l&63488 != 55296 {
		z = l
		goto f
	}
	if l&1024 == 0 {
		goto au
	}
	if y <= 0 {
		z = l
		goto f
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a4-2))))
	if a7&64512 != 55296 {
		z = l
		goto f
	}
	z = l + a7<<10 - 56613888
f:
	a8 = z
av:
	if a8 != a3 {
		E = ak
		F = y
		goto d
	}
	J = al + y
	n = ak + al
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if a9 < 0 {
		goto aw
	}
	ba = a9 >> 5
ax:
	if n == ba {
		E = n
		F = J
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ap < 0 {
		goto ay
	}
	aq = ap >> 5
az:
	if uint32(aq) <= uint32(n) {
		A = 65535
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap&2 != 0 {
		goto aA
	}
	ar = b8
aB:
	bb = ar + n<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if o&63488 != 55296 {
		A = o
		goto g
	}
	if o&1024 == 0 {
		goto aC
	}
	if n <= 0 {
		A = o
		goto g
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bb-2))))
	if be&64512 != 55296 {
		A = o
		goto g
	}
	A = o + be<<10 - 56613888
g:
	u = A
aD:
	as = 0
	if u < as {
		at = as
		goto r
	}
	if uint32(u) <= 255 {
		goto aE
	}
	if 27 < uint32(u-8206) {
		at = as
		goto r
	}
	at = base.B2i32(uint32(u-8232) < 4294967272)
r:
	bf = at
aF:
	if bf == 0 {
		E = n
		F = J
		goto d
	}
	bg = 1
	if uint32(u) < 65536 {
		goto aG
	}
	bh = 2
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bi < 0 {
		goto aI
	}
	bj = bi >> 5
aJ:
	if J < bj {
		a3 = u
		ak = n
		al = bh
		y = J
		goto ap
	}
	K = n
	L = J
	O = bg
l:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	au = base.I32_extend16_s(bk)
	if bk&17 != 0 {
		P = 0
		goto s
	}
	if au&2 != 0 {
		P = l0 + 6
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = cb
s:
	av = P + K<<1
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au < 0 {
		goto aK
	}
	bl = au >> 5
aL:
	aw = bl - K
	if aw <= 0 {
		N = av
		goto j
	}
	bm = 1
	G = av
	bn = aw + bm
aM:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if 256 <= uint32(Q) {
		goto aN
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[91]))))
	if cd&4 == 0 {
		N = G
		goto j
	}
aO:
	bo = 1
	bp = bn - bo
	if bo < bp {
		G = G + 2
		bn = bp
		goto aM
	}
	N = av + aw<<(uint(bm)%32)
j:
	e = L
aP:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bq < 0 {
		goto aQ
	}
	br = bq >> 5
aR:
	if e < br {
		goto aS
	}
aT:
	bz = -1
	if (O^bz)&base.B2i32(e == L) != 0 {
		V = bz
		goto k
	}
	q = (N - P) >> 1
aU:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bA < 0 {
		goto aV
	}
	bB = bA >> 5
aW:
	if bB <= q {
		T = q
		U = e
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aA < 0 {
		goto aX
	}
	aB = aA >> 5
aY:
	if uint32(aB) <= uint32(q) {
		C = 65535
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA&2 != 0 {
		goto aZ
	}
	aC = cp
a0:
	bC = aC + q<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if r&63488 != 55296 {
		C = r
		goto h
	}
	if r&1024 == 0 {
		goto a1
	}
	if q <= 0 {
		C = r
		goto h
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bC-2))))
	if bF&64512 != 55296 {
		C = r
		goto h
	}
	C = r + bF<<10 - 56613888
h:
	d = C
a2:
	if uint32(d) < 65536 {
		goto a3
	}
	bG = 2
a4:
	if uint32(d) <= 55295 {
		goto a5
	}
	if uint32(d) <= 65535 {
		goto a6
	}
	if 1114111 < uint32(d) {
		S = 6052
		goto m
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[97]))))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cs<<1)+uint32(_consts[98]))))
	S = d&31 + ct<<2
m:
	bI = 1
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(bI)%32))+uint32(_consts[98]))))
	cv = *(*int32)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[99])))
	if cv&bI != 0 {
		q = bG + q
		goto aU
	}
	T = q
	U = e
	goto p
T:
	K = f
	L = b
	O = 0
	goto l
U:
	ad = bX
	goto V
W:
	ae = l1 + 6
	goto X
Y:
	aP = b + 1
	if aP == ad {
		w = i
		goto c
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ae+aP<<1))))
	if aQ&64512 != 56320 {
		w = i
		goto c
	}
	aS = i<<10 + aQ - 56613888
	goto Z
aa:
	K = f
	L = b
	O = 0
	goto l
d:
	K = E
	L = F
	O = 1
	goto l
ab:
	aU = bZ
	goto ac
ad:
	ag = b0
	goto ae
af:
	ah = l0 + 6
	goto ag
ah:
	aW = j + 1
	if aW == ag {
		x = k
		goto e
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ah+aW<<1))))
	if aX&64512 != 56320 {
		x = k
		goto e
	}
	t = k<<10 + aX - 56613888
	goto ai
aj:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))))
	aZ = int32(uint32(b2)>>2) & 1
	goto ak
al:
	a1 = b3
	goto am
an:
	a2 = 1
	goto ao
aq:
	an = b4
	goto ar
as:
	ao = l1 + 6
	goto at
au:
	a5 = y + 1
	if a5 == an {
		z = l
		goto f
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+a5<<1))))
	if a6&64512 != 56320 {
		z = l
		goto f
	}
	a8 = l<<10 + a6 - 56613888
	goto av
aw:
	ba = b6
	goto ax
ay:
	aq = b7
	goto az
aA:
	ar = l0 + 6
	goto aB
aC:
	bc = n + 1
	if bc == aq {
		A = o
		goto g
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(ar+bc<<1))))
	if bd&64512 != 56320 {
		A = o
		goto g
	}
	u = o<<10 + bd - 56613888
	goto aD
aE:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[91]))))
	bf = int32(uint32(b9)>>2) & 1
	goto aF
aG:
	bh = bg
	goto aH
aI:
	bj = ca
	goto aJ
aK:
	bl = cc
	goto aL
aN:
	if uint32((Q-8234)&65535) < 65508 {
		N = G
		goto j
	}
	if 24 <= uint32((Q-8208)&65535) {
		goto aO
	}
	N = G
	goto j
aQ:
	br = ce
	goto aR
aS:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ax < 0 {
		goto a7
	}
	ay = ax >> 5
a8:
	if uint32(ay) <= uint32(e) {
		B = 65535
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ax&2 != 0 {
		goto a9
	}
	az = cg
ba:
	bs = az + e<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if p&63488 != 55296 {
		B = p
		goto i
	}
	if p&1024 == 0 {
		goto bb
	}
	if e <= 0 {
		B = p
		goto i
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bs-2))))
	if bv&64512 != 55296 {
		B = p
		goto i
	}
	B = p + bv<<10 - 56613888
i:
	c = B
bc:
	if uint32(c) < 65536 {
		goto bd
	}
	bw = 2
be:
	if uint32(c) <= 55295 {
		goto bf
	}
	if uint32(c) <= 65535 {
		goto bg
	}
	if 1114111 < uint32(c) {
		R = 6052
		goto n
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[97]))))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+cj<<1)+uint32(_consts[98]))))
	R = c&31 + ck<<2
n:
	by = 1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(by)%32))+uint32(_consts[98]))))
	cm = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[99])))
	if cm&by != 0 {
		e = bw + e
		goto aP
	}
	goto aT
a7:
	ay = cf
	goto a8
a9:
	az = l1 + 6
	goto ba
bb:
	bt = e + 1
	if bt == ay {
		B = p
		goto i
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(az+bt<<1))))
	if bu&64512 != 56320 {
		B = p
		goto i
	}
	c = p<<10 + bu - 56613888
	goto bc
bd:
	bw = 1
	goto be
bf:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[98]))))
	R = c&31 + ch<<2
	goto n
bg:
	if uint32(c) < 56320 {
		goto bh
	}
	bx = 0
bi:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bx)+uint32(_consts[98]))))
	R = c&31 + ci<<2
	goto n
bh:
	bx = 640
	goto bi
aV:
	bB = cn
	goto aW
aX:
	aB = co
	goto aY
aZ:
	aC = l0 + 6
	goto a0
a1:
	bD = q + 1
	if bD == aB {
		C = r
		goto h
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aC+bD<<1))))
	if bE&64512 != 56320 {
		C = r
		goto h
	}
	d = r<<10 + bE - 56613888
	goto a2
a3:
	bG = 1
	goto a4
a5:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[98]))))
	S = d&31 + cq<<2
	goto m
a6:
	if uint32(d) < 56320 {
		goto bj
	}
	bH = 0
bk:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bH)+uint32(_consts[98]))))
	S = d&31 + cr<<2
	goto m
bj:
	bH = 640
	goto bk
L:
	aE = cw
	goto M
N:
	aF = l1 + 6
	goto O
P:
	bL = b + 1
	if bL == aE {
		D = s
		goto b
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aF+bL<<1))))
	if bM&64512 != 56320 {
		D = s
		goto b
	}
	bO = s<<10 + bM - 56613888
	goto Q
R:
	bQ = cy
	goto S
}
func Fn24772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, Z, b, aa, A, B, o, C, D, p, ab, f, c, ac, d, ad int32
	var q, ae, g, af, E, F, ag, G, ah, ai, r, aj, H, I, J, ak int32
	var al, K, am, s, t, an, L, h, u, N, ao, i, ap, v, j, w int32
	var O, P, Q, k, aq, R, ar, S, T, as, at, U, au, av, aw, ax int32
	var ay, az, aA, aB, V, aC, aD, aE, aF, aG, aH, aI, W, aJ, aK, aL int32
	var aM, aN, aO, e, aP, x, aQ, X, aR, aS, aT, aU, Y, aV, l, aW int32
	var aX, n, aY, aZ, a0, a1, y int32
	_, _, _, _, _, _ = aw, az, aE, aH, aY, a0
	z = 0
	Z = m.G0
	b = Z - 480
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if A < z {
		goto f
	}
	B = A >> 5
g:
	if 128 < B {
		y = z
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 208
	C = b + 204
	D = 129
	p = b + 476
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f < o {
		goto h
	}
	c = f >> 5
i:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if ac <= 0 {
		goto j
	}
	E = c
k:
	F = E
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	G = b + 208
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(G+F<<1))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = Fn26376(m, ai, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if r != 0 {
		goto m
	}
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(I)
	J = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(ak)
	Fn25325(m, l1, b+76, b+75)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if 32 <= uint32(K) {
		goto n
	}
	e = o
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if 0 < aP {
		goto b
	}
	x = Fn24714(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	X = x
q:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn26378(m, aR, X, 23939436, b+476)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = 0
c:
	aY = Fn26647(m, b+76)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn26647(m, b+140)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = n
e:
	m.G0 = b + 480
	return y
f:
	B = aa
	goto g
h:
	c = ab
	goto i
j:
	if f&1 != 0 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	if d != 0 {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	F = c
	goto l
s:
	if c <= 0 {
		g = d
		goto d
	}
	if D < c {
		g = d
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto t
	}
	q = ad
u:
	if q == d {
		g = d
		goto d
	}
	Fn26902(m, d, q, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	g = ae
d:
	af = Fn26906(m, g, D, c, p)
	a = m.M
	E = af
	goto k
t:
	q = l1 + 6
	goto u
a:
	return 0
m:
	if r != 23939436 {
		goto v
	}
	H = 0
w:
	y = H
	goto e
v:
	H = r
	goto w
b:
	n = e
	goto c
p:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn26378(m, aT, x, e, b+476)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Y = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if Y < aV {
		n = Y
		goto c
	}
	l = Fn25405(m, 8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	Fn24817(m, l0+200, e, l, b+476)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	if am != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(aB)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, V, l1, b+4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn25955(m, l0+52, b+4, b+140, b+476)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn26647(m, b+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
y:
	W = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if W < aJ {
		n = W
		goto c
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	if uint32(aK) <= 31 {
		goto z
	}
	aN = Fn24818(m, l0+192, b+140, b+476)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = aN
	goto o
x:
	s = b + 76
	t = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = base.I32_extend16_s(K)
	if L < t {
		goto A
	}
	h = L >> 5
B:
	u = b + 71
	N = 4
	ao = m.G0
	i = ao - 16
	m.G0 = i
	if u == 0 {
		S = 0
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if v < 0 {
		goto D
	}
	j = v >> 5
E:
	if t < j {
		goto F
	}
	w = j
G:
	O = j - w
	if h < O {
		goto H
	}
	P = O
I:
	Q = 0
	if Q <= h {
		goto J
	}
	k = Q
K:
	if k <= N {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	ar = Fn26907(m, u, N, k, i+12)
	a = m.M
	S = ar
C:
	m.G0 = i + 16
	T = b + 71
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(S+T))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(at)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, U, T, b+4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn25955(m, l0+52, b+4, b+140, b+476)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26647(m, b+4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
A:
	h = an
	goto B
D:
	j = ap
	goto E
F:
	w = t
	goto G
H:
	P = h
	goto I
J:
	k = P
	goto K
L:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if v&2 != 0 {
		goto N
	}
	R = aq
O:
	Fn26399(m, w<<1+R, u, k)
	a = m.M
	goto M
N:
	R = b + 82
	goto O
z:
	aL = Fn24714(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	X = aL
	goto q
}
func Fn25327(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, as, n, H, at, I, o, au, p, J, av, K, q, L, N, aw int32
	var O, r, P, Q, ax, R, s, S, j, ay, t, az, T, u, U, v int32
	var aA, w, aB, V, x, W, X, Y, k, Z, aa, e, c, b, f, l int32
	var aC, y, ab, aD, ac, z, ad, A, aE, B, aF, ae, C, af, ag, ah int32
	var g, h, i, ai, aj, aG, aH, D, aI, ak, aJ, aK, aL, al, E int32
	var am, F float64
	var an, ao, G, ap, aq, ar, aM int64
	d = 0
	am = float64(0)
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < as {
		F = am
		goto d
	}
	n = 0
i:
	H = n + 2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0+n))))
	if at != 0 {
		n = H
		goto i
	}
	I = (H - 2) >> 1
	switch I - 10 {
	case 0, 6:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return float64(0)
d:
	return F
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < o {
		aa = o
		goto e
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	p = au - 48
	if 10 <= uint32(p&65535) {
		goto k
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	K = av - 48
	if 10 <= uint32(K&65535) {
		goto l
	}
	q = K
m:
	if q < 0 {
		k = p
		goto a
	}
	L = 10
	N = q + p*L
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	O = aw - 48
	if uint32(L) <= uint32(O&65535) {
		goto n
	}
	r = O
o:
	if r < 0 {
		k = N
		goto a
	}
	P = 10
	Q = r + N*P
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	R = ax - 48
	if uint32(P) <= uint32(R&65535) {
		goto p
	}
	s = R
q:
	if s < 0 {
		k = Q
		goto a
	}
	S = 10
	j = s + Q*S
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	t = ay - 48
	if uint32(S) <= uint32(t&65535) {
		k = j
		goto a
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	T = az - 48
	if 10 <= uint32(T&65535) {
		goto r
	}
	u = T
s:
	if u < 0 {
		X = t
		goto f
	}
	U = 10
	v = u + t*U
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	w = aA - 48
	if uint32(U) <= uint32(w&65535) {
		X = v
		goto f
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	V = aB - 48
	if 10 <= uint32(V&65535) {
		goto t
	}
	x = V
u:
	if x < 0 {
		goto v
	}
	e = v
	c = o
	b = j
	f = x + w*10
b:
	if I != 16 {
		goto w
	}
	l = 0
	if l < c {
		goto x
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	y = aC - 48
	if 10 <= uint32(y&65535) {
		goto y
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	ac = aD - 48
	if 10 <= uint32(ac&65535) {
		goto z
	}
	z = ac
A:
	if z < 0 {
		ag = y
		goto g
	}
	ad = 10
	A = z + y*ad
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	B = aE - 48
	if uint32(ad) <= uint32(B&65535) {
		ag = A
		goto g
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	ae = aF - 48
	if 10 <= uint32(ae&65535) {
		goto B
	}
	C = ae
C:
	if C < 0 {
		goto D
	}
	g = C + B*10
	h = c
	i = A
c:
	ai = h
	an = base.I64_extend_i32_u(i * 3600000)
	ao = base.I64_extend_i32_u(g * 60000)
E:
	if 0 < ai {
		F = am
		goto d
	}
	G = base.I64_extend_i32_s(b) - 1
	ap = G * 365
	if 0 < b {
		goto F
	}
	D = 0 - b
	aI = base.I32_div_u_s(D, int32(400))
	ak = -1
	aJ = base.I32_div_u_s(D, int32(100))
	aq = base.I64_extend_i32_s(1721422-int32(uint32(D)>>2)) + base.I64_extend_i32_s(aI^ak) + ap
	ar = base.I64_extend_i32_s(aJ ^ ak)
G:
	if b&3 != 0 {
		E = 0
		goto h
	}
	aK = base.I32_rem_s(b, int32(100))
	if aK != 0 {
		E = 12
		goto h
	}
	aL = base.I32_rem_s(b, int32(400))
	if aL != 0 {
		goto H
	}
	al = 12
I:
	E = al
h:
	aM = int64(*(*int16)(unsafe.Add(a, uint32((e-1)<<1+E<<1)+uint32(_consts[100]))))
	F = base.F64_convert_i64_s(an + ao + (aM+(base.I64_extend_i32_s(f)+aq-ar)-2440586)*86400000)
	goto d
e:
	e = d
	c = aa
	b = 0
	f = d
	goto b
k:
	J = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	aa = J
	goto e
a:
	Z = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	e = 0
	c = Z
	b = k
	f = d
	goto b
l:
	q = -1
	goto m
n:
	r = -1
	goto o
p:
	s = -1
	goto q
f:
	Y = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	e = X
	c = Y
	b = j
	f = d
	goto b
r:
	u = -1
	goto s
t:
	x = -1
	goto u
v:
	W = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	e = v
	c = W
	b = j
	f = w
	goto b
w:
	ai = c
	an = 0
	ao = 0
	goto E
x:
	g = l
	h = c
	i = 0
	goto c
y:
	ab = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	g = l
	h = ab
	i = 0
	goto c
g:
	ah = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	g = l
	h = ah
	i = ag
	goto c
z:
	z = -1
	goto A
B:
	C = -1
	goto C
D:
	af = 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	g = B
	h = af
	i = A
	goto c
F:
	aj = base.I32_wrap_i64(G)
	aG = base.I32_div_u_s(aj, int32(400))
	aH = base.I32_div_u_s(aj, int32(100))
	aq = base.I64_extend_i32_u(aG) + (ap + int64(uint64(G)>>2)&1073741823) + 1721423
	ar = base.I64_extend_i32_u(aH)
	goto G
H:
	al = 0
	goto I
}
func Fn25761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var E, bf, b, U, bg, av, bh, g, n, i, h, w, F, j, bi, V int32
	var W, aw, X, c, ax, bj, G, bk, bl, bm, Y, Z, aa, ay, p, x int32
	var az, aA, aB, d, bn, aC, H, aD, bo, bp, bq, ab, ac, aE, aF, aG int32
	var aH, br, aI, q, aJ, bs, aK, aL, aM, I, J, r, bt, ad, ae, aN int32
	var af, e, aO, bu, K, bv, bw, bx, ag, ah, ai, aP, s, y, aQ, aR int32
	var aS, f, by, aT, L, aU, bz, bA, bB, aj, ak, aV, aW, aX, aY, bC int32
	var aZ, t, a0, bD, a1, a2, a3, N, al, am, bE, a4, a5, a6, a7, an int32
	var O, k, z, A, l, ao, ap, a8, bF, aq, P, bG, ar, as, bH, a9 int32
	var ba, bb, bc, B, u, Q, bI, bd, o, R, at, S, bJ, bK, bL, bM int32
	var bN, bO, v, au, T, be, bP, C, D, bQ, bR int32
	var bS, bT int64
	_ = bQ
	E = 0
	bf = m.G0
	b = bf - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	bS = Fn26918(m, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	av = Fn26915(m, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	if av < 0 {
		C = E
		D = E
		goto e
	}
	g = av
	n = 1
	i = E
x:
	if n == 1 {
		goto y
	}
	k = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if z == 0 {
		goto z
	}
	A = z + 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 0 <= ao {
		goto A
	}
	if uint32(l) < 48 {
		goto B
	}
	if uint32(l) < 64 {
		goto C
	}
	if base.I32_extend16_s(l) < 0 {
		goto f
	}
	aq = l & 63
	if uint32(l) < 16448 {
		P = A
		goto m
	}
	if 32704 <= uint32(l) {
		goto D
	}
	P = z + 4
m:
	if 47 < uint32(aq) {
		ar = P
		as = aq
		goto n
	}
	bG = Fn26064(m, k, P, aq, g)
	a = m.M
	u = bG
a:
	Q = u
E:
	bT = Fn26918(m, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto d
	}
	bd = base.I32_wrap_i64(bT) - base.I32_wrap_i64(bS)
	if 2 <= Q {
		goto F
	}
	if Q == 0 {
		C = i
		D = n
		goto e
	}
	T = i
G:
	if l2 <= bd {
		C = T
		D = n
		goto e
	}
	be = Fn26915(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	if 0 <= be {
		g = be
		n = n + 1
		i = T
		goto x
	}
	C = T
	D = n
e:
	if l7 != 0 {
		goto H
	}
I:
	bQ = Fn23371(m, b+16)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		m.G0 = b + 32
		return C
	}
d:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	h = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = w + 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if uint32(j) < 48 {
		goto J
	}
	if uint32(j) < 64 {
		goto K
	}
	if base.I32_extend16_s(j) < 0 {
		goto o
	}
	J = j & 63
	if uint32(j) < 16448 {
		r = F
		goto p
	}
	if 32704 <= uint32(j) {
		goto L
	}
	r = w + 4
p:
	if 47 < uint32(J) {
		al = r
		am = J
		goto q
	}
	if J != 0 {
		goto M
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	ad = bt
	ae = r + 2
N:
	aN = ad + 1
	if 5 <= ad {
		goto O
	}
	aQ = aN
	aR = ae
P:
	aS = aQ + 1
	f = aR
Q:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if by == g {
		goto R
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	aZ = bC & 32767
	if uint32(aZ) < 16384 {
		t = f + 4
		goto r
	}
	if aZ != 32767 {
		t = f + 6
		goto r
	}
	t = f + 8
r:
	a0 = aS - 1
	if 2 < a0 {
		aS = a0
		f = t
		goto Q
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bD == g {
		goto S
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a2
	a3 = a2
T:
	N = a3
g:
	O = N
h:
	Q = O
	goto E
J:
	if j != 0 {
		goto U
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	V = bi
	W = w + 4
V:
	aw = V + 1
	if 5 <= V {
		goto W
	}
	az = aw
	aA = W
X:
	aB = az + 1
	d = aA
Y:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bn == g {
		goto Z
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	aI = br & 32767
	if uint32(aI) < 16384 {
		q = d + 4
		goto s
	}
	if aI != 32767 {
		q = d + 6
		goto s
	}
	q = d + 8
s:
	aJ = aB - 1
	if 2 < aJ {
		aB = aJ
		d = q
		goto Y
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bs == g {
		goto aa
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aL
	aM = aL
ab:
	I = aM
i:
	O = I
	goto h
U:
	V = j
	W = F
	goto V
W:
	X = aw
	c = W
ac:
	ax = int32(uint32(X) >> 1)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if g < bj {
		goto ad
	}
	aa = X - ax
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(ay) < 64512 {
		goto ae
	}
	if ay == 65535 {
		goto af
	}
	p = aa
	x = c + 6
j:
	if 5 < p {
		X = p
		c = x
		goto ac
	}
	az = p
	aA = x
	goto X
ad:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(G) < 64512 {
		Y = G
		Z = c + 4
		goto t
	}
	if G == 65535 {
		goto ag
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = bm | G<<16 + 67108864
	Z = c + 6
t:
	p = ax
	x = Z + Y<<1
	goto j
ag:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = bk | bl<<16
	Z = c + 8
	goto t
ae:
	p = aa
	x = c + 4
	goto j
af:
	p = aa
	x = c + 8
	goto j
Z:
	aC = d + 2
	H = int32(*(*int16)(unsafe.Add(a, uint32(aC))))
	if H < 0 {
		goto ah
	}
	aD = H & 65535
	if uint32(H) < 16384 {
		ab = aD
		ac = d + 4
		goto u
	}
	if H != 32767 {
		goto ai
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = bp | bq<<16
	ac = d + 8
u:
	aE = 1
	aF = ac + ab<<(uint(aE)%32)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if 64 <= uint32(aG) {
		goto aj
	}
	aH = aE
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	I = aH
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	I = 2
	goto i
ai:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = bo | aD<<16 - 1073741824
	ac = d + 6
	goto u
aj:
	aH = int32(uint32(aG)>>15) ^ 3
	goto ak
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q + 2
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if uint32(aK) < 64 {
		aM = 1
		goto ab
	}
	I = int32(uint32(aK)>>15) ^ 3
	goto i
k:
	O = an
	goto h
o:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a7
	an = a7
	goto k
q:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if g != bE {
		goto o
	}
	a4 = al + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am - 49
	a5 = 1
	if am != 48 {
		an = a5
		goto k
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if uint32(a6) < 64 {
		an = a5
		goto k
	}
	O = int32(uint32(a6)>>15) ^ 3
	goto h
K:
	al = F
	am = j
	goto q
L:
	r = w + 6
	goto p
M:
	ad = J
	ae = r
	goto N
O:
	af = aN
	e = ae
al:
	aO = int32(uint32(af) >> 1)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if g < bu {
		goto am
	}
	ai = af - aO
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(aP) < 64512 {
		goto an
	}
	if aP == 65535 {
		goto ao
	}
	s = ai
	y = e + 6
l:
	if 5 < s {
		af = s
		e = y
		goto al
	}
	aQ = s
	aR = y
	goto P
am:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(K) < 64512 {
		ag = K
		ah = e + 4
		goto v
	}
	if K == 65535 {
		goto ap
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = bx | K<<16 + 67108864
	ah = e + 6
v:
	s = aO
	y = ah + ag<<1
	goto l
ap:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = bv | bw<<16
	ah = e + 8
	goto v
an:
	s = ai
	y = e + 4
	goto l
ao:
	s = ai
	y = e + 8
	goto l
R:
	aT = f + 2
	L = int32(*(*int16)(unsafe.Add(a, uint32(aT))))
	if L < 0 {
		goto aq
	}
	aU = L & 65535
	if uint32(L) < 16384 {
		aj = aU
		ak = f + 4
		goto w
	}
	if L != 32767 {
		goto ar
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aj = bA | bB<<16
	ak = f + 8
w:
	aV = 1
	aW = ak + aj<<(uint(aV)%32)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if 64 <= uint32(aX) {
		goto as
	}
	aY = aV
at:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aW
	N = aY
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aT
	N = 2
	goto g
ar:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aj = bz | aU<<16 - 1073741824
	ak = f + 6
	goto w
as:
	aY = int32(uint32(aX)>>15) ^ 3
	goto at
S:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t + 2
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	if uint32(a1) < 64 {
		a3 = 1
		goto T
	}
	N = int32(uint32(a1)>>15) ^ 3
	goto g
z:
	u = 0
	goto a
b:
	u = B
	goto a
f:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bc
	B = bc
	goto b
A:
	if g != l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ao - ap
	if ao != 0 {
		B = ap
		goto b
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if uint32(a8) < 64 {
		B = ap
		goto b
	}
	u = int32(uint32(a8)>>15) ^ 3
	goto a
B:
	bF = Fn26064(m, k, A, l, g)
	a = m.M
	u = bF
	goto a
n:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if g != bH {
		goto f
	}
	a9 = ar + 2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = as - 49
	ba = 1
	if as != 48 {
		B = ba
		goto b
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if uint32(bb) < 64 {
		B = ba
		goto b
	}
	u = int32(uint32(bb)>>15) ^ 3
	goto a
C:
	ar = A
	as = l
	goto n
D:
	P = z + 6
	goto m
F:
	if i < l3 {
		goto au
	}
	au = i
av:
	if Q != 2 {
		T = au
		goto G
	}
	C = au
	D = n
	goto e
au:
	if l6 != 0 {
		goto aw
	}
ax:
	if l4 != 0 {
		goto ay
	}
az:
	if l5 != 0 {
		goto aA
	}
aB:
	au = i + 1
	goto av
aw:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = int32(*(*int16)(unsafe.Add(a, uint32(o))))
	at = R & 65535
	if R < 0 {
		goto aC
	}
	if uint32(R) <= 16447 {
		goto aD
	}
	if uint32(R) <= 32703 {
		goto aE
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	v = bN | bO<<16
c:
	*(*int32)(unsafe.Add(a, uint32(l6+i<<2))) = v
	goto ax
aC:
	S = at & 32767
	if uint32(S) < 16384 {
		v = S
		goto c
	}
	if S == 32767 {
		bK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
		bL = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
		v = bK | bL<<16
		goto c
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	v = bJ | S<<16 - 1073741824
	goto c
aD:
	v = int32(uint32(at)>>6) - 1
	goto c
aE:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	v = bM | at<<10&33488896 - 16842752
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(l4+i<<2))) = bd
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l5+i<<2))) = n
	goto aB
H:
	*(*int32)(unsafe.Add(a, uint32(l7))) = D
	goto I
}
func Fn26054(m *base.Module, l0 int32) float64 {
	f := m.M
	var i, j, k, l, n, o, p, q, r, c, g float64
	var w, s, x, y, z, h, d, b, a, e, t, A, u, v int32
	i = float64(-1.23456789e+08)
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		h = 4756
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(f, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[102]))))
	z = int32(*(*uint16)(unsafe.Add(f, uint32(int32(uint32(l0)>>4)&126+y<<1)+uint32(_consts[101]))))
	h = l0&31 + z<<2
b:
	d = int32(*(*uint16)(unsafe.Add(f, uint32(h<<1)+uint32(_consts[101]))))
	b = int32(uint32(d) >> 6)
	if b == 0 {
		g = i
		goto c
	}
	if uint32(d) <= 703 {
		goto f
	}
	if uint32(d) <= 1343 {
		goto g
	}
	if uint32(d) <= 11263 {
		goto h
	}
	if uint32(d) <= 30719 {
		goto i
	}
	if uint32(d) <= 49151 {
		goto j
	}
	if uint32(d) <= 51455 {
		goto k
	}
	if uint32(d) <= 52991 {
		goto l
	}
	if 54015 < uint32(d) {
		g = i
		goto c
	}
	v = 1
	g = base.F64_div(base.F64_convert_i32_u(b<<(uint(v)%32)&6|v), base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(b-828)>>2))%32)))
c:
	return g
d:
	w = int32(*(*uint16)(unsafe.Add(f, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[101]))))
	h = l0&31 + w<<2
	goto b
e:
	if uint32(l0) < 56320 {
		goto m
	}
	s = 0
n:
	x = int32(*(*uint16)(unsafe.Add(f, uint32(int32(uint32(l0)>>4)&268435454+s)+uint32(_consts[101]))))
	h = l0&31 + x<<2
	goto b
m:
	s = 640
	goto n
f:
	return base.F64_convert_i32_u(b - 1)
g:
	return base.F64_convert_i32_u(b - 11)
h:
	return base.F64_convert_i32_u(b - 21)
i:
	return base.F64_div(base.F64_convert_i32_s(int32(uint32(b)>>4)-12), base.F64_convert_i32_u(b&15+1))
j:
	j = base.F64_convert_i32_u(int32(uint32(b)>>5) - 14)
	a = b & 31
	if uint32(a) < 2 {
		goto o
	}
	k = base.F64_mul(j, float64(10000))
	if uint32(a) < 6 {
		c = k
		e = a - 2
		goto a
	}
	l = base.F64_mul(k, float64(10000))
	if uint32(a) < 10 {
		c = l
		e = a - 6
		goto a
	}
	n = base.F64_mul(l, float64(10000))
	if uint32(a) < 14 {
		c = n
		e = a - 10
		goto a
	}
	o = base.F64_mul(n, float64(10000))
	if uint32(a) < 18 {
		c = o
		e = a - 14
		goto a
	}
	p = base.F64_mul(o, float64(10000))
	if uint32(a) < 22 {
		c = p
		e = a - 18
		goto a
	}
	q = base.F64_mul(p, float64(10000))
	if uint32(a) < 26 {
		c = q
		e = a - 22
		goto a
	}
	r = base.F64_mul(q, float64(10000))
	if uint32(a) < 30 {
		c = r
		e = a - 26
		goto a
	}
	c = base.F64_mul(r, float64(10000))
	e = a - 30
a:
	switch e - 1 {
	case 0:
	case 1:
		goto p
	case 2:
		goto q
	default:
		g = c
		goto c
	}
	return base.F64_mul(c, float64(10))
p:
	return base.F64_mul(c, float64(100))
q:
	return base.F64_mul(c, float64(1000))
o:
	c = j
	e = a + 2
	goto a
k:
	t = 2
	A = *(*int32)(unsafe.Add(f, uint32(b&3<<(uint(t)%32))+uint32(_consts[103])))
	return base.F64_convert_i32_u(A * (int32(uint32(b)>>(uint(t)%32)) - 191))
l:
	u = 1
	return base.F64_div(base.F64_convert_i32_u(b<<(uint(u)%32)&6|u), base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(b-804)>>2))%32)))
}
func Fn26233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, k, p, q, g, G, aa, H, I, ab, J, K, w, l, b, c int32
	var d, L, N, O, x, y, P, r, Q, R, z, A, S, s, T, B int32
	var C, D, E, h, t, u, v, U, V, n, e, f, o, ac, W, X int32
	var Y, ad, ae, i, j, af, Z int32
	F = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = k + 37
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	if H <= F {
		goto e
	}
	if uint32(q) <= uint32(G) {
		goto e
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(I)
	ab = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = I
	J = ab - 1
	K = 1
i:
	w = K
	l = J
	b = aa
	c = H
	d = G
f:
	if w == 0 {
		goto j
	}
	if 3 < uint32(c) {
		goto k
	}
	if uint32(g) <= uint32(b) {
		t = l
		u = b
		v = c
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(N)
	O = 1
	x = b + O
	y = int32(int64(N<<(uint(c<<3)%32)) | int64(l))
	P = 4
	r = c + O
	if r == P {
		goto l
	}
	if uint32(g) <= uint32(x) {
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r+p))) = uint8(Q)
	R = 2
	z = b + R
	A = int32(int64(Q<<(uint(r<<3)%32)) | int64(y))
	S = 4
	s = c + R
	if s == S {
		goto n
	}
	if uint32(g) <= uint32(z) {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(s+p))) = uint8(T)
	B = 3
	C = b + B
	D = int32(int64(T<<(uint(s<<(uint(B)%32))%32)) | int64(A))
	E = 4
	h = c + B
	if h == E {
		goto p
	}
	if uint32(C) < uint32(g) {
		goto q
	}
	t = D
	u = C
	v = h
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(U)+36)) = uint8(v)
	i = u
	j = d
b:
	if uint32(g) <= uint32(i) {
		goto d
	}
	if uint32(j) < uint32(q) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < af {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	return
e:
	J = F
	K = 0
	goto i
g:
	w = 0
	l = e
	b = f
	c = o
	d = Z
	goto f
j:
	if uint32(g) <= uint32(b) {
		i = b
		j = d
		goto b
	}
	L = 0
	if uint32(q) <= uint32(d) {
		i = b
		j = d
		goto b
	}
	w = 1
	l = L
	c = L
	goto f
a:
	if 1114111 < uint32(e) {
		goto h
	}
	if e&2095104 == 55296 {
		goto h
	}
	if uint32(e) <= 65535 {
		goto r
	}
	ac = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ac)
	W = e&1023 | -9216
	X = d + 2
	if uint32(X) < uint32(q) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(Y)+116)) = uint16(W)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+65)) = uint8(ad)
	i = f
	j = X
	goto b
k:
	n = c
	e = l
	f = b
	o = c
	goto a
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(h+p))) = uint8(V)
	n = E
	e = int32(int64(V<<(uint(h<<3)%32)) | int64(D))
	f = b + 4
	o = h
	goto a
l:
	n = P
	e = y
	f = x
	o = c
	goto a
m:
	t = y
	u = x
	v = r
	goto c
n:
	n = S
	e = A
	f = z
	o = c
	goto a
o:
	t = A
	u = z
	v = s
	goto c
p:
	n = E
	e = D
	f = C
	o = h
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ae)+36)) = uint8(n)
	i = f
	j = d
	goto b
r:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(e)
	Z = d + 2
	goto g
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(W)
	Z = d + 4
	goto g
}
func Fn26325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, V, b, W, C, X, Y, q, Z, aa, ab, f, ac, D, g, h int32
	var E, i, ad, F, j, ae, G, r, H, af, I, k, s, t, ag, c int32
	var ah, J, u, K, ai, v, L, aj, w, N, ak, x, y, al, am, an int32
	var ao, l, O, ap, aq, ar, as, at, d, z, au, av, aw, ax, ay, az int32
	var P, aA, aB, Q, R, aC, aD, aE, S, aF, aG, aH, aI, aJ, aK, T int32
	var n, aL, A, U, aM, B, aN, o, aO, aP, aQ, p int32
	var aR int64
	_, _, _, _, _ = an, as, ax, aF, aH
	e = 0
	V = m.G0
	b = V - 176
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < W {
		p = e
		goto b
	}
	if 5 <= uint32(l2) {
		goto g
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	if l1 == C {
		goto h
	}
	q = l1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	Z = Fn27955(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aR = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn26441(m, b+116, b, b+172)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if 0 < ab {
		goto j
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(f) <= 127 {
		goto k
	}
l:
	D = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(b+104))) = uint8(D)
	g = l0 + 2
	h = b + 105
	E = 4
n:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(i) <= 127 {
		goto o
	}
p:
	F = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if uint32(j) <= 127 {
		goto r
	}
s:
	G = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(G)
	r = 2
	H = E - r
	if r < H {
		g = g + 4
		h = h + r
		E = H
		goto n
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(af)
	I = b + 104
	if I != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = Fn26784(m, 8581621, ag, b+172)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if base.B2i32(l2 != 4)&base.B2i32(l2&6 != 2) == 0 {
		goto w
	}
	S = l2
x:
	aF = Fn26792(m, c, 24297475, c, b+172)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn26786(m, c, b+104, c, b+172)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn26782(m, c, S, l3, b+172)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = aJ
y:
	n = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if 0 < n {
		goto c
	}
	switch n + 128 {
	case 0:
		goto z
	case 1:
		goto d
	default:
	}
c:
	if 0 < n {
		goto A
	}
	B = T
B:
	if c == 0 {
		o = B
		goto e
	}
	Fn26767(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = B
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if aO == 0 {
		p = o
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn25407(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	p = o
b:
	m.G0 = b + 176
	return p
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	p = e
	goto b
h:
	X = Fn25518(m)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		q = X
		goto i
	}
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	o = e
	goto e
k:
	ac = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[104])))
	if int32(uint32(ac)>>(uint(f)%32))&1 != 0 {
		D = f
		goto m
	}
	goto l
o:
	ad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[104])))
	if int32(uint32(ad)>>(uint(i)%32))&1 != 0 {
		F = i
		goto q
	}
	goto p
r:
	ae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[104])))
	if int32(uint32(ae)>>(uint(j)%32))&1 != 0 {
		G = j
		goto t
	}
	goto s
u:
	k = I
C:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((s-97)&255) < 26 {
		goto D
	}
	t = s
E:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(t)
	if t&255 != 0 {
		k = k + 1
		goto C
	}
	goto v
D:
	t = s - 32
	goto E
w:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 57
	switch l2 - 3 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	u = b + 40
	K = 24297392
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	ai = Fn27955(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ai
	x = b + 44
	y = u
f:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = Fn25397(m, b+48, al, am, b+172)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = b + 16
	O = 9215187
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	ap = Fn27955(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = Fn25397(m, b+48, aq, ar, b+172)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = b + 8
	z = b + 104
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto H
	}
	au = Fn27955(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
I:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = Fn25397(m, b+48, av, aw, b+172)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = Fn26785(m, c, az, l3, b+172)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aB == 2 {
		goto J
	}
	R = l2
K:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aC != 0 {
		goto L
	}
M:
	if P != 0 {
		T = P
		goto y
	}
	S = R
	goto x
G:
	w = b + 24
	N = 24297456
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	ak = Fn27955(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	x = b + 28
	y = w
	goto f
F:
	v = b + 32
	L = 24297424
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	aj = Fn27955(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aj
	x = b + 36
	y = v
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -128
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	R = Q
	goto K
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn25407(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto M
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
z:
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aL == -127 {
		goto c
	}
	goto d
A:
	A = 0
N:
	U = A + 2
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+A))))
	if aM != 0 {
		A = U
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -127
	*(*int32)(unsafe.Add(a, uint32(l3))) = (U - 2) >> 1
	B = l0
	goto B
}
func Fn26368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, a, ae, af int32
	if l3 < 8 {
		goto b
	}
	if uint32(l3) < 14 {
		goto c
	}
	if uint32(l3) < 32 {
		goto d
	}
	if uint32(l3) < 62 {
		goto e
	}
	if uint32(l3) < 128 {
		goto f
	}
	if uint32(l3) < 252 {
		goto g
	}
	if uint32(l3) < 510 {
		goto h
	}
	if uint32(l3) < 1022 {
		goto i
	}
	if uint32(l3) < 2040 {
		goto j
	}
	if uint32(l3) < 4094 {
		goto k
	}
	if uint32(l3) < 8192 {
		goto l
	}
	if uint32(l3) < 16382 {
		goto m
	}
	if uint32(l3) < 32750 {
		goto n
	}
	if uint32(l3) < 65522 {
		goto o
	}
	if uint32(l3) < 131072 {
		goto p
	}
	if uint32(l3) < 262140 {
		goto q
	}
	if uint32(l3) < 524288 {
		goto r
	}
	if uint32(l3) < 1048574 {
		goto s
	}
	if uint32(l3) < 2097144 {
		goto t
	}
	if uint32(l3) < 4194302 {
		goto u
	}
	if uint32(l3) < 8388594 {
		goto v
	}
	if uint32(l3) < 16777214 {
		goto w
	}
	if uint32(l3) < 33554394 {
		goto x
	}
	if uint32(l3) < 67108860 {
		goto y
	}
	if uint32(l3) < 134217690 {
		goto z
	}
	if uint32(l3) < 268435400 {
		goto A
	}
	if uint32(l3) < 536870910 {
		goto B
	}
	if 1073741789 < uint32(l3) {
		goto C
	}
	a = 27
D:
	ae = Fn26367(m, l0, l1, l2, a, l4)
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
b:
	b = Fn26367(m, l0, l1, l2, 0, l4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
a:
	return 0
c:
	d = Fn26367(m, l0, l1, l2, 1, l4)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return d
d:
	f = Fn26367(m, l0, l1, l2, 2, l4)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
e:
	h = Fn26367(m, l0, l1, l2, 3, l4)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
f:
	j = Fn26367(m, l0, l1, l2, 4, l4)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
g:
	l = Fn26367(m, l0, l1, l2, 5, l4)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
h:
	o = Fn26367(m, l0, l1, l2, 6, l4)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
i:
	q = Fn26367(m, l0, l1, l2, 7, l4)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
j:
	s = Fn26367(m, l0, l1, l2, 8, l4)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
k:
	u = Fn26367(m, l0, l1, l2, 9, l4)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
l:
	w = Fn26367(m, l0, l1, l2, 10, l4)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
m:
	y = Fn26367(m, l0, l1, l2, 11, l4)
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
n:
	A = Fn26367(m, l0, l1, l2, 12, l4)
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return A
o:
	C = Fn26367(m, l0, l1, l2, 13, l4)
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
p:
	E = Fn26367(m, l0, l1, l2, 14, l4)
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
q:
	G = Fn26367(m, l0, l1, l2, 15, l4)
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
r:
	I = Fn26367(m, l0, l1, l2, 16, l4)
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return I
s:
	K = Fn26367(m, l0, l1, l2, 17, l4)
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K
t:
	M = Fn26367(m, l0, l1, l2, 18, l4)
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return M
u:
	O = Fn26367(m, l0, l1, l2, 19, l4)
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return O
v:
	Q = Fn26367(m, l0, l1, l2, 20, l4)
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return Q
w:
	S = Fn26367(m, l0, l1, l2, 21, l4)
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return S
x:
	U = Fn26367(m, l0, l1, l2, 22, l4)
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return U
y:
	W = Fn26367(m, l0, l1, l2, 23, l4)
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return W
z:
	Y = Fn26367(m, l0, l1, l2, 24, l4)
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
A:
	aa = Fn26367(m, l0, l1, l2, 25, l4)
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return aa
B:
	ac = Fn26367(m, l0, l1, l2, 26, l4)
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
C:
	a = 28
	goto D
}
func Fn26836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, d, G, H, g, I, J, K, i, j, L, k, ac, l, h int32
	var N, n, o, p, ad, ae, O, q, P, Q, r, s, R, S, t, af int32
	var ag, u, v, T, w, x, y, U, ah, V, W, X, z, Y, A, B int32
	var e, C, ai, D, Z, E, F, aa, aj, b, ab int32
	c = -1
	if l3 == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f == 0 {
		b = c
		goto b
	}
	d = l1 & 268435455
	switch int32(uint32(l1)>>28) - 2 {
	case 0:
		goto c
	default:
		b = c
	case 2:
		goto d
	case 3:
		goto e
	}
b:
	return b
a:
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	return ab
d:
	if d == 0 {
		b = c
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = W + d<<2
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	if z <= 0 {
		goto a
	}
	Y = X + 4
	A = z
	B = 0
f:
	e = int32(uint32(A+B) >> 1)
	C = *(*int32)(unsafe.Add(a, uint32(Y+e<<2)))
	if 0 <= C {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = ai + C&2147483647
h:
	Z = Fn27948(m, f, D)
	a = m.M
	if Z < 0 {
		goto i
	}
	if Z == 0 {
		goto j
	}
	E = A
	F = e + 1
k:
	if F < E {
		A = E
		B = F
		goto f
	}
	goto a
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = ae + d<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if q == 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = q
	s = P
l:
	R = r + s
	S = O + 2 + R&-2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if t < Q {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = ag + t + (P - Q)
n:
	v = int32(uint32(R) >> 1)
	T = Fn27948(m, f, u)
	a = m.M
	if T < 0 {
		goto o
	}
	if T == 0 {
		goto p
	}
	w = r
	x = v + 1
q:
	if w <= x {
		goto a
	}
	r = w
	s = x
	goto l
c:
	if d == 0 {
		b = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = G + d<<2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if g == 0 {
		goto a
	}
	I = H + 2
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = g
	j = J
r:
	L = i + j
	k = int32(*(*uint16)(unsafe.Add(a, uint32(I+L&-2))))
	if k < K {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = ac + k + (J - K)
t:
	h = int32(uint32(L) >> 1)
	N = Fn27948(m, f, l)
	a = m.M
	if N < 0 {
		goto u
	}
	if N == 0 {
		goto v
	}
	n = i
	o = h + 1
w:
	if o < n {
		i = n
		j = o
		goto r
	}
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	p = 1
	ad = *(*int32)(unsafe.Add(a, uint32(I+g<<(uint(p)%32)+(g^-1)&p<<(uint(p)%32)+h<<2)))
	return ad
s:
	l = k + G
	goto t
u:
	n = h
	o = j
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	y = int32(*(*uint16)(unsafe.Add(a, uint32(S+q<<1))))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if U <= y {
		goto x
	}
	V = y
y:
	return V | 1610612736
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = af + t
	goto n
o:
	w = v
	x = s
	goto q
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = ah + (y - U)
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	aa = 2
	aj = *(*int32)(unsafe.Add(a, uint32(Y+z<<(uint(aa)%32)+e<<(uint(aa)%32))))
	b = aj
	goto b
g:
	D = C + W
	goto h
i:
	E = e
	F = B
	goto k
}
func Fn27339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, aK, t, aL, u, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, v int32
	var f, w, x, y, z, A, g, h, i, B, C, D, E, F, G, H int32
	var I, b, J, K, c, L, N, d, O, P, e, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, j, k, an, ao, ap, aq, ar, as, at, au, l, n, av, aw int32
	var ax, ay, az, aA, aB, o, p, aC, aD, aE, aF, aG, aH, q, r, aI int32
	var aJ int32
	s = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	t = 8
	aL = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	u = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	aS = *(*int32)(unsafe.Add(a, uint32(l2+t)))
	aT = *(*int32)(unsafe.Add(a, uint32(l2+u)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = aU
	f = aV
	w = 857760878
	x = 1634760805
	y = 2036477234
	z = aK
	A = aM
	g = aR
	h = aS
	i = aT
	B = aN
	C = aO
	D = aQ
	E = 1797285236
	F = aL
	G = aP
	H = 10
	for {
		I = f + x
		b = 16
		J = base.I32_rotl(v^I, b)
		K = J + D
		c = 12
		L = base.I32_rotl(K^f, c)
		N = L + I
		d = 8
		O = base.I32_rotl(N^J, d)
		P = O + K
		e = 7
		Q = base.I32_rotl(P^L, e)
		R = g + E
		S = base.I32_rotl(z^R, b)
		T = S + B
		U = base.I32_rotl(T^g, c)
		V = U + R
		W = Q + V
		X = y + h
		Y = base.I32_rotl(F^X, b)
		Z = Y + C
		aa = base.I32_rotl(Z^h, c)
		ab = aa + X
		ac = base.I32_rotl(ab^Y, d)
		ad = base.I32_rotl(W^ac, b)
		ae = w + i
		af = base.I32_rotl(A^ae, b)
		ag = af + G
		ah = base.I32_rotl(ag^i, c)
		ai = ah + ae
		aj = base.I32_rotl(ai^af, d)
		ak = aj + ag
		al = ad + ak
		am = base.I32_rotl(al^Q, c)
		j = am + W
		k = base.I32_rotl(j^ad, d)
		an = k + al
		ao = base.I32_rotl(S^V, d)
		ap = ao + T
		aq = base.I32_rotl(ap^U, e)
		ar = aq + ab
		as = base.I32_rotl(ar^aj, b)
		at = as + P
		au = base.I32_rotl(at^aq, c)
		l = au + ar
		n = base.I32_rotl(l^as, d)
		av = n + at
		aw = Z + ac
		ax = base.I32_rotl(aw^aa, e)
		ay = ax + ai
		az = base.I32_rotl(ay^O, b)
		aA = az + ap
		aB = base.I32_rotl(aA^ax, c)
		o = aB + ay
		p = base.I32_rotl(o^az, d)
		aC = p + aA
		aD = base.I32_rotl(ah^ak, e)
		aE = aD + N
		aF = base.I32_rotl(aE^ao, b)
		aG = aF + aw
		aH = base.I32_rotl(aG^aD, c)
		q = aH + aE
		r = base.I32_rotl(q^aF, d)
		aI = r + aG
		aJ = H - 1
		if aJ != 0 {
			v = p
			f = base.I32_rotl(an^am, e)
			w = o
			x = q
			y = l
			z = r
			A = n
			g = base.I32_rotl(av^au, e)
			h = base.I32_rotl(aC^aB, e)
			i = base.I32_rotl(aI^aH, e)
			B = aC
			C = aI
			D = av
			E = j
			F = k
			G = an
			H = aJ
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = r
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = o
	return
}
func Fn27362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dk, b, aw, dl, c, dm, ax, ay, P, aj, Q, dn, ak, R, az, al int32
	var do, dp, aA, dq, dr, aB, ds, aC, aD, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, am, an, ao, ap, S, T, q int32
	var aE, K, l, aF, d, aG, aH, h, aI, aJ, aK, x, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, y, aV, aW, aX, aY, aZ, a0, aq, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, r, bh int32
	var L, n, bi, e, bj, bk, i, bl, bm, bn, z, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, A, by, bz, bA, bB, bC, bD, ar, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, s, bU, N int32
	var o, bV, f, bW, bX, j, bY, bZ, b0, B, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, C, cb, cc, cd, ce, cf, cg, as, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, t, cx, O, p int32
	var cy, g, cz, cA, k, cB, cC, cD, D, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, E, cO, cP, cQ, cR, cS, cT, at, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, au, U, db, dc int32
	var dd, dJ, dK, de, dL, dM, df, dN, dO, dP, dQ, dg, dR, dS, dT, dU int32
	var dV, dW, dX, dY, av, dZ, V, d0, d1, d2, d3, d4, d5, d6, W, X int32
	var Y, d7, Z, F, u, d8, aa, d9, ab, G, ea, ac, H, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, dh, ev, ew, ex, ey, ad, w, ae, ez, af, I, v, eA, ag, eB int32
	var ah, eC, ai, J, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, di, dj int64
	dk = m.G0
	b = dk - 528
	m.G0 = b
	aw = b + 80
	dl = m.G0
	c = dl - 176
	m.G0 = c
	dm = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	ax = 4
	eT = *(*int64)(unsafe.Add(a, uint32(l2+ax)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = eT
	ay = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	P = c
	aj = ay
	Q = ax
	for {
		if Q&3 != 0 {
			aB = aj
		} else {
			dn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>2))+uint32(_consts[105]))))
			ak = 24
			R = base.I32_rotl(aj, ak)
			az = 8
			al = 255
			do = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(az)%32))&al)+uint32(_consts[106]))))
			dp = int32(*(*uint8)(unsafe.Add(a, uint32(R&al)+uint32(_consts[106]))))
			aA = 16
			dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(aA)%32))&al)+uint32(_consts[106]))))
			dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(ak)%32)))+uint32(_consts[106]))))
			aB = dn ^ (do<<(uint(az)%32) | dp | dq<<(uint(aA)%32) | dr<<(uint(ak)%32))
		}
		ds = *(*int32)(unsafe.Add(a, uint32(P)))
		aC = aB ^ ds
		*(*int32)(unsafe.Add(a, uint32(P+16))) = aC
		aD = Q + 1
		if aD != 44 {
			P = P + 4
			aj = aC
			Q = aD
			continue
		}
		break
		break
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	eU = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+84))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+92))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+100))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+108))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+116))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+124))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+132))) = e0
	du = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+140))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(aw - -64))) = dv
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+148))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+156))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+164))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+172))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+180))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+188))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+196))) = e7
	dw = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+204))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+208))) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+212))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+216))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+220))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+224))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+228))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+232))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+236))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+240))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+244))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+248))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+252))) = dI
	m.G0 = c + 176
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1+6))))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = am
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = an
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1+2))))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ap
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e9
	S = b + 320
	T = b - -64
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = 24
	K = int32(uint32(q) >> (uint(aE) % 32))
	l = 1
	aF = K << (uint(l) % 32)
	d = 27
	aG = aF ^ q>>31&d
	aH = aG ^ K
	h = 7
	aI = aH << (uint(l) % 32)
	aJ = int32(uint32(base.I32_extend8_s(aH))>>(uint(h)%32))&d ^ aI
	aK = 16
	x = int32(uint32(q) >> (uint(aK) % 32))
	aL = x << (uint(l) % 32)
	aM = int32(uint32(base.I32_extend8_s(x))>>(uint(h)%32))&d ^ aL
	aN = aM << (uint(l) % 32)
	aO = aN ^ int32(uint32(base.I32_extend8_s(aL))>>(uint(h)%32))&d
	aP = aO ^ x
	aQ = q << (uint(l) % 32)
	aR = aQ ^ int32(uint32(base.I32_extend8_s(q))>>(uint(h)%32))&d
	aS = aR << (uint(l) % 32)
	aT = aS ^ int32(uint32(base.I32_extend8_s(aQ))>>(uint(h)%32))&d
	aU = 8
	y = int32(uint32(q) >> (uint(aU) % 32))
	aV = y << (uint(l) % 32)
	aW = int32(uint32(base.I32_extend8_s(y))>>(uint(h)%32))&d ^ aV
	aX = aW ^ y
	aY = aX << (uint(l) % 32)
	aZ = int32(uint32(base.I32_extend8_s(aX))>>(uint(h)%32))&d ^ aY
	a0 = aZ ^ y
	aq = 255
	a1 = q ^ aR
	a2 = a1 << (uint(l) % 32)
	a3 = int32(uint32(base.I32_extend8_s(a1))>>(uint(h)%32))&d ^ a2
	a4 = a3 ^ q
	a5 = aW << (uint(l) % 32)
	a6 = a5 ^ int32(uint32(base.I32_extend8_s(aV))>>(uint(h)%32))&d
	a7 = a6 ^ y
	a8 = x ^ aM
	a9 = a8 << (uint(l) % 32)
	ba = int32(uint32(base.I32_extend8_s(a8))>>(uint(h)%32))&d ^ a9
	bb = aG << (uint(l) % 32)
	bc = bb ^ int32(uint32(base.I32_extend8_s(aF))>>(uint(h)%32))&d
	bd = K ^ bc
	be = x ^ ba
	bf = q ^ aT
	bg = K ^ aJ
	*(*int32)(unsafe.Add(a, uint32(S))) = ((aJ^aP)<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(aI))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(aS))>>(uint(h)%32))&d^aT<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(aP))>>(uint(h)%32))&d^a0<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(a0))>>(uint(h)%32))&d^q^K^x)&aq<<(uint(aU)%32) | ((a4^(a7^ba))<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(a9))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(bb))>>(uint(h)%32))&d^bc<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(a7))>>(uint(h)%32))&d^int32(uint32(base.I32_extend8_s(a4))>>(uint(h)%32))&d^K^x^y)&aq | (int32(uint32(base.I32_extend8_s(a5))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(a2))>>(uint(h)%32))&d^bd<<(uint(l)%32))^a6<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bd))>>(uint(h)%32))&d^(a3^be)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(be))>>(uint(h)%32))&d^q^K^y)&aq<<(uint(aK)%32) | (int32(uint32(base.I32_extend8_s(aY))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(aN))>>(uint(h)%32))&d^(aO^bf)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bf))>>(uint(h)%32))&d)^(bg^aZ)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bg))>>(uint(h)%32))&d^q^x^y)<<(uint(aE)%32)
	r = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bh = 24
	L = int32(uint32(r) >> (uint(bh) % 32))
	n = 1
	bi = L << (uint(n) % 32)
	e = 27
	bj = bi ^ r>>31&e
	bk = bj ^ L
	i = 7
	bl = bk << (uint(n) % 32)
	bm = int32(uint32(base.I32_extend8_s(bk))>>(uint(i)%32))&e ^ bl
	bn = 16
	z = int32(uint32(r) >> (uint(bn) % 32))
	bo = z << (uint(n) % 32)
	bp = int32(uint32(base.I32_extend8_s(z))>>(uint(i)%32))&e ^ bo
	bq = bp << (uint(n) % 32)
	br = bq ^ int32(uint32(base.I32_extend8_s(bo))>>(uint(i)%32))&e
	bs = br ^ z
	bt = r << (uint(n) % 32)
	bu = bt ^ int32(uint32(base.I32_extend8_s(r))>>(uint(i)%32))&e
	bv = bu << (uint(n) % 32)
	bw = bv ^ int32(uint32(base.I32_extend8_s(bt))>>(uint(i)%32))&e
	bx = 8
	A = int32(uint32(r) >> (uint(bx) % 32))
	by = A << (uint(n) % 32)
	bz = int32(uint32(base.I32_extend8_s(A))>>(uint(i)%32))&e ^ by
	bA = bz ^ A
	bB = bA << (uint(n) % 32)
	bC = int32(uint32(base.I32_extend8_s(bA))>>(uint(i)%32))&e ^ bB
	bD = bC ^ A
	ar = 255
	bE = r ^ bu
	bF = bE << (uint(n) % 32)
	bG = int32(uint32(base.I32_extend8_s(bE))>>(uint(i)%32))&e ^ bF
	bH = bG ^ r
	bI = bz << (uint(n) % 32)
	bJ = bI ^ int32(uint32(base.I32_extend8_s(by))>>(uint(i)%32))&e
	bK = bJ ^ A
	bL = z ^ bp
	bM = bL << (uint(n) % 32)
	bN = int32(uint32(base.I32_extend8_s(bL))>>(uint(i)%32))&e ^ bM
	bO = bj << (uint(n) % 32)
	bP = bO ^ int32(uint32(base.I32_extend8_s(bi))>>(uint(i)%32))&e
	bQ = L ^ bP
	bR = z ^ bN
	bS = r ^ bw
	bT = L ^ bm
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ((bm^bs)<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bl))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bv))>>(uint(i)%32))&e^bw<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(bs))>>(uint(i)%32))&e^bD<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bD))>>(uint(i)%32))&e^r^L^z)&ar<<(uint(bx)%32) | ((bH^(bK^bN))<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bM))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bO))>>(uint(i)%32))&e^bP<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(bK))>>(uint(i)%32))&e^int32(uint32(base.I32_extend8_s(bH))>>(uint(i)%32))&e^L^z^A)&ar | (int32(uint32(base.I32_extend8_s(bI))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bF))>>(uint(i)%32))&e^bQ<<(uint(n)%32))^bJ<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bQ))>>(uint(i)%32))&e^(bG^bR)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bR))>>(uint(i)%32))&e^r^L^A)&ar<<(uint(bn)%32) | (int32(uint32(base.I32_extend8_s(bB))>>(uint(i)%32))&e^(int32(uint32(base.I32_extend8_s(bq))>>(uint(i)%32))&e^(br^bS)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bS))>>(uint(i)%32))&e)^(bT^bC)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(bT))>>(uint(i)%32))&e^r^z^A)<<(uint(bh)%32)
	s = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bU = 24
	N = int32(uint32(s) >> (uint(bU) % 32))
	o = 1
	bV = N << (uint(o) % 32)
	f = 27
	bW = bV ^ s>>31&f
	bX = bW ^ N
	j = 7
	bY = bX << (uint(o) % 32)
	bZ = int32(uint32(base.I32_extend8_s(bX))>>(uint(j)%32))&f ^ bY
	b0 = 16
	B = int32(uint32(s) >> (uint(b0) % 32))
	b1 = B << (uint(o) % 32)
	b2 = int32(uint32(base.I32_extend8_s(B))>>(uint(j)%32))&f ^ b1
	b3 = b2 << (uint(o) % 32)
	b4 = b3 ^ int32(uint32(base.I32_extend8_s(b1))>>(uint(j)%32))&f
	b5 = b4 ^ B
	b6 = s << (uint(o) % 32)
	b7 = b6 ^ int32(uint32(base.I32_extend8_s(s))>>(uint(j)%32))&f
	b8 = b7 << (uint(o) % 32)
	b9 = b8 ^ int32(uint32(base.I32_extend8_s(b6))>>(uint(j)%32))&f
	ca = 8
	C = int32(uint32(s) >> (uint(ca) % 32))
	cb = C << (uint(o) % 32)
	cc = int32(uint32(base.I32_extend8_s(C))>>(uint(j)%32))&f ^ cb
	cd = cc ^ C
	ce = cd << (uint(o) % 32)
	cf = int32(uint32(base.I32_extend8_s(cd))>>(uint(j)%32))&f ^ ce
	cg = cf ^ C
	as = 255
	ch = s ^ b7
	ci = ch << (uint(o) % 32)
	cj = int32(uint32(base.I32_extend8_s(ch))>>(uint(j)%32))&f ^ ci
	ck = cj ^ s
	cl = cc << (uint(o) % 32)
	cm = cl ^ int32(uint32(base.I32_extend8_s(cb))>>(uint(j)%32))&f
	cn = cm ^ C
	co = B ^ b2
	cp = co << (uint(o) % 32)
	cq = int32(uint32(base.I32_extend8_s(co))>>(uint(j)%32))&f ^ cp
	cr = bW << (uint(o) % 32)
	cs = cr ^ int32(uint32(base.I32_extend8_s(bV))>>(uint(j)%32))&f
	ct = N ^ cs
	cu = B ^ cq
	cv = s ^ b9
	cw = N ^ bZ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ((bZ^b5)<<(uint(o)%32)^(int32(uint32(base.I32_extend8_s(bY))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(b8))>>(uint(j)%32))&f^b9<<(uint(o)%32)))^int32(uint32(base.I32_extend8_s(b5))>>(uint(j)%32))&f^cg<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cg))>>(uint(j)%32))&f^s^N^B)&as<<(uint(ca)%32) | ((ck^(cn^cq))<<(uint(o)%32)^(int32(uint32(base.I32_extend8_s(cp))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(cr))>>(uint(j)%32))&f^cs<<(uint(o)%32)))^int32(uint32(base.I32_extend8_s(cn))>>(uint(j)%32))&f^int32(uint32(base.I32_extend8_s(ck))>>(uint(j)%32))&f^N^B^C)&as | (int32(uint32(base.I32_extend8_s(cl))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(ci))>>(uint(j)%32))&f^ct<<(uint(o)%32))^cm<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(ct))>>(uint(j)%32))&f^(cj^cu)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cu))>>(uint(j)%32))&f^s^N^C)&as<<(uint(b0)%32) | (int32(uint32(base.I32_extend8_s(ce))>>(uint(j)%32))&f^(int32(uint32(base.I32_extend8_s(b3))>>(uint(j)%32))&f^(b4^cv)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cv))>>(uint(j)%32))&f)^(cw^cf)<<(uint(o)%32)^int32(uint32(base.I32_extend8_s(cw))>>(uint(j)%32))&f^s^B^C)<<(uint(bU)%32)
	t = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cx = 24
	O = int32(uint32(t) >> (uint(cx) % 32))
	p = 1
	cy = O << (uint(p) % 32)
	g = 27
	cz = cy ^ t>>31&g
	cA = cz ^ O
	k = 7
	cB = cA << (uint(p) % 32)
	cC = int32(uint32(base.I32_extend8_s(cA))>>(uint(k)%32))&g ^ cB
	cD = 16
	D = int32(uint32(t) >> (uint(cD) % 32))
	cE = D << (uint(p) % 32)
	cF = int32(uint32(base.I32_extend8_s(D))>>(uint(k)%32))&g ^ cE
	cG = cF << (uint(p) % 32)
	cH = cG ^ int32(uint32(base.I32_extend8_s(cE))>>(uint(k)%32))&g
	cI = cH ^ D
	cJ = t << (uint(p) % 32)
	cK = cJ ^ int32(uint32(base.I32_extend8_s(t))>>(uint(k)%32))&g
	cL = cK << (uint(p) % 32)
	cM = cL ^ int32(uint32(base.I32_extend8_s(cJ))>>(uint(k)%32))&g
	cN = 8
	E = int32(uint32(t) >> (uint(cN) % 32))
	cO = E << (uint(p) % 32)
	cP = int32(uint32(base.I32_extend8_s(E))>>(uint(k)%32))&g ^ cO
	cQ = cP ^ E
	cR = cQ << (uint(p) % 32)
	cS = int32(uint32(base.I32_extend8_s(cQ))>>(uint(k)%32))&g ^ cR
	cT = cS ^ E
	at = 255
	cU = t ^ cK
	cV = cU << (uint(p) % 32)
	cW = int32(uint32(base.I32_extend8_s(cU))>>(uint(k)%32))&g ^ cV
	cX = cW ^ t
	cY = cP << (uint(p) % 32)
	cZ = cY ^ int32(uint32(base.I32_extend8_s(cO))>>(uint(k)%32))&g
	c0 = cZ ^ E
	c1 = D ^ cF
	c2 = c1 << (uint(p) % 32)
	c3 = int32(uint32(base.I32_extend8_s(c1))>>(uint(k)%32))&g ^ c2
	c4 = cz << (uint(p) % 32)
	c5 = c4 ^ int32(uint32(base.I32_extend8_s(cy))>>(uint(k)%32))&g
	c6 = O ^ c5
	c7 = D ^ c3
	c8 = t ^ cM
	c9 = O ^ cC
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ((cC^cI)<<(uint(p)%32)^(int32(uint32(base.I32_extend8_s(cB))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cL))>>(uint(k)%32))&g^cM<<(uint(p)%32)))^int32(uint32(base.I32_extend8_s(cI))>>(uint(k)%32))&g^cT<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(cT))>>(uint(k)%32))&g^t^O^D)&at<<(uint(cN)%32) | ((cX^(c0^c3))<<(uint(p)%32)^(int32(uint32(base.I32_extend8_s(c2))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(c4))>>(uint(k)%32))&g^c5<<(uint(p)%32)))^int32(uint32(base.I32_extend8_s(c0))>>(uint(k)%32))&g^int32(uint32(base.I32_extend8_s(cX))>>(uint(k)%32))&g^O^D^E)&at | (int32(uint32(base.I32_extend8_s(cY))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cV))>>(uint(k)%32))&g^c6<<(uint(p)%32))^cZ<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c6))>>(uint(k)%32))&g^(cW^c7)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c7))>>(uint(k)%32))&g^t^O^E)&at<<(uint(cD)%32) | (int32(uint32(base.I32_extend8_s(cR))>>(uint(k)%32))&g^(int32(uint32(base.I32_extend8_s(cG))>>(uint(k)%32))&g^(cH^c8)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c8))>>(uint(k)%32))&g)^(c9^cS)<<(uint(p)%32)^int32(uint32(base.I32_extend8_s(c9))>>(uint(k)%32))&g^t^D^E)<<(uint(cx)%32)
	da = b + 352
	base.MemoryCopy(m, da, b+80, int32(176))
	au = 0
	for {
		U = da + au
		db = U + 28
		dc = 16
		dd = U + dc
		dJ = *(*int32)(unsafe.Add(a, uint32(dd)))
		dK = Fn27342(m, dJ)
		a = m.M
		de = U + 20
		dL = *(*int32)(unsafe.Add(a, uint32(de)))
		dM = Fn27342(m, dL)
		a = m.M
		df = U + 24
		dN = *(*int32)(unsafe.Add(a, uint32(df)))
		dO = Fn27342(m, dN)
		a = m.M
		dP = *(*int32)(unsafe.Add(a, uint32(db)))
		dQ = Fn27342(m, dP)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(db))) = dQ
		*(*int32)(unsafe.Add(a, uint32(df))) = dO
		*(*int32)(unsafe.Add(a, uint32(de))) = dM
		*(*int32)(unsafe.Add(a, uint32(dd))) = dK
		dg = au + dc
		if dg != 144 {
			au = dg
			continue
		}
		break
		break
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = am ^ (dR ^ dS)
	dT = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = an ^ (dT ^ dU)
	dV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ap ^ (dV ^ dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ao ^ (dX ^ dY)
	av = 0
	for {
		dZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
		V = b + 352 + av
		d0 = *(*int32)(unsafe.Add(a, uint32(V+148)))
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = dZ ^ d0
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+320))
		d2 = *(*int32)(unsafe.Add(a, uint32(V+144)))
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = d1 ^ d2
		d3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
		d4 = *(*int32)(unsafe.Add(a, uint32(V+156)))
		*(*int32)(unsafe.Add(a, uint32(b)+284)) = d3 ^ d4
		d5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
		d6 = *(*int32)(unsafe.Add(a, uint32(V+152)))
		*(*int32)(unsafe.Add(a, uint32(b)+280)) = d5 ^ d6
		fa = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = fb
		fc = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = fd
		W = b + 288
		X = b + 48
		Y = b + 32
		d7 = *(*int32)(unsafe.Add(a, uint32(Y)))
		Z = *(*int32)(unsafe.Add(a, uint32(X)+12))
		F = 8
		u = 255
		d8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&u)+uint32(_consts[107]))))
		aa = *(*int32)(unsafe.Add(a, uint32(X)))
		d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa&u)+uint32(_consts[107]))))
		ab = *(*int32)(unsafe.Add(a, uint32(X)+8))
		G = 16
		ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(G)%32))&u)+uint32(_consts[107]))))
		ac = *(*int32)(unsafe.Add(a, uint32(X)+4))
		H = 24
		eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(H)%32)))+uint32(_consts[107]))))
		ec = Fn27342(m, d8<<(uint(F)%32)|d9|ea<<(uint(G)%32)|eb<<(uint(H)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(W))) = d7 ^ ec
		ed = *(*int32)(unsafe.Add(a, uint32(Y)+4))
		ee = int32(*(*uint8)(unsafe.Add(a, uint32(ac&u)+uint32(_consts[107]))))
		ef = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&u)+uint32(_consts[107]))))
		eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(G)%32))&u)+uint32(_consts[107]))))
		eh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(H)%32)))+uint32(_consts[107]))))
		ei = Fn27342(m, ee|ef<<(uint(F)%32)|eg<<(uint(G)%32)|eh<<(uint(H)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(W)+4)) = ed ^ ei
		ej = *(*int32)(unsafe.Add(a, uint32(Y)+8))
		ek = int32(*(*uint8)(unsafe.Add(a, uint32(ab&u)+uint32(_consts[107]))))
		el = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(F)%32))&u)+uint32(_consts[107]))))
		em = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(G)%32))&u)+uint32(_consts[107]))))
		en = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(H)%32)))+uint32(_consts[107]))))
		eo = Fn27342(m, ek|el<<(uint(F)%32)|em<<(uint(G)%32)|en<<(uint(H)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(W)+8)) = ej ^ eo
		ep = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		eq = int32(*(*uint8)(unsafe.Add(a, uint32(Z&u)+uint32(_consts[107]))))
		er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(F)%32))&u)+uint32(_consts[107]))))
		es = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(G)%32))&u)+uint32(_consts[107]))))
		et = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(H)%32)))+uint32(_consts[107]))))
		eu = Fn27342(m, eq|er<<(uint(F)%32)|es<<(uint(G)%32)|et<<(uint(H)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(W)+12)) = ep ^ eu
		fe = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = ff
		dh = av - 16
		if dh != -144 {
			av = dh
			continue
		}
		break
		break
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ev ^ ap
	ew = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew ^ ao
	ex = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ex ^ am
	ey = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ey ^ an
	fg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	ad = b + 288
	w = 16
	ae = b + w
	ez = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	I = 8
	v = 255
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(I)%32))&v)+uint32(_consts[107]))))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ag&v)+uint32(_consts[107]))))
	ah = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(w)%32))&v)+uint32(_consts[107]))))
	ai = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	J = 24
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(J)%32)))+uint32(_consts[107]))))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez ^ (eA<<(uint(I)%32) | eB | eC<<(uint(w)%32) | eD<<(uint(J)%32))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ai&v)+uint32(_consts[107]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(I)%32))&v)+uint32(_consts[107]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(w)%32))&v)+uint32(_consts[107]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(J)%32)))+uint32(_consts[107]))))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = eE ^ (eF | eG<<(uint(I)%32) | eH<<(uint(w)%32) | eI<<(uint(J)%32))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ah&v)+uint32(_consts[107]))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(I)%32))&v)+uint32(_consts[107]))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(w)%32))&v)+uint32(_consts[107]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(J)%32)))+uint32(_consts[107]))))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eJ ^ (eK | eL<<(uint(I)%32) | eM<<(uint(w)%32) | eN<<(uint(J)%32))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(af&v)+uint32(_consts[107]))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(I)%32))&v)+uint32(_consts[107]))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(w)%32))&v)+uint32(_consts[107]))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(J)%32)))+uint32(_consts[107]))))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eO ^ (eP | eQ<<(uint(I)%32) | eR<<(uint(w)%32) | eS<<(uint(J)%32))
	di = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dj
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = di
	*(*int64)(unsafe.Add(a, uint32(l0))) = dj
	m.G0 = b + 528
	return
}
func Fn27650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var f, ag, ah, ai, aj, ak, al, G, a3, a4, am, r, s, an, ao, t int64
	var H, I, a5, J, k, ap, a6, a7, u, v, n, aq, ar, as, a8, a9 int64
	var K, at, au, ba, c int64
	var bb, g, bc, b, av, bd, be, o, L, bf, bg, w, aw, N, bh, ax int32
	var bi, ay, bj, bk, bl, O, j, bm, az, x, P, p, bn, bo, Q, y int32
	var bp, bq, br, bs, h, R, S, T, aA, bt, z, aB, U, bu, aC, bv int32
	var aD, bw, bx, by, bz, bA, A, aE, V, bB, aF, bC, aG, bD, bE, bF int32
	var aH, e, bG, aI, bH, aJ, aK, aL, W, aM, X, bI, aN, B, bJ, bK int32
	var l, bL, bM, q, aO, bN, bO, aP, d, bP, i, Y, Z, aa, aQ, bQ int32
	var C, aR, ab, bR, aS, bS, aT, bT, bU, bV, bW, bX, D, aU, ac, bY int32
	var aV, bZ, aW, b0, b1, b2, aX, b3, E, b4, b5, b6, ad, b7, ae, b8 int32
	var aY, b9, aZ, af, a0, a1, ca, cb, cc, F, cd, ce, a2, cf, cg int32
	f = 0
	bb = m.G0
	g = bb - 32
	m.G0 = g
	switch l4 {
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
	case 14:
		goto o
	case 19:
		goto p
	case 21:
		goto q
	}
	ba = Fn27643(m, l0, l2, l3, l4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	c = ba
a:
	m.G0 = g + 32
	return c
n:
	if l1 == 0 {
		c = f
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn27978(m, cc)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F != 0 {
		goto r
	}
s:
	a2 = l1 + 28
	cf = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	Fn27978(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	Fn27978(m, l1)
	a = m.M
	c = f
	goto a
m:
	a1 = l1 + 28
	if 8 <= uint64(l3) {
		goto t
	}
	au = -1
u:
	c = au
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(g+24))) = -4294967275
	aY = 16
	*(*int64)(unsafe.Add(a, uint32(g+aY))) = 81604378629
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(g))) = 8589934593
	b9 = m.G0
	aZ = b9 - aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = g
	af = g
	K = int64(1) << (uint(base.I64_extend_i32_u(int32(0))) % 64)
v:
	a0 = af + 4
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = a0
	at = int64(*(*int32)(unsafe.Add(a, uint32(af))))
	if 0 <= at {
		af = a0
		K = K | int64(1)<<(uint(at)%64)
		goto v
	}
	c = K
	goto a
q:
	if uint64(l3) <= 3 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+22))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8
	c = 4
	goto a
p:
	if uint64(l3) <= 23 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 524296
	b7 = 20
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(b7)
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a9 | 20
	c = f
	goto a
l:
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(b6)
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = as | 128
	if as&8 == 0 {
		c = f
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = a8 + 12
	c = f
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	c = f
	goto a
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		l = l2
		u = l3
		v = f
		goto c
	}
	G = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bG != 1 {
		k = G
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	am = a3 - a4
	if uint64(am) < uint64(l3) {
		goto A
	}
	r = l3
B:
	if r == 0 {
		k = G
		goto d
	}
	s = G
C:
	an = 4294967295
	ao = r - s
	if uint64(an) <= uint64(ao) {
		goto D
	}
	t = ao
E:
	aI = base.I32_wrap_i64(t)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bH != 1 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)+16))
	I = H + t
	if uint64(I) < uint64(H) {
		goto e
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(I) <= uint64(a5) {
		goto F
	}
e:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aJ)
	W = aJ
f:
	if aI != 0 {
		goto G
	}
H:
	J = t + s
	if uint64(J) < uint64(r) {
		s = J
		goto C
	}
	k = J
d:
	ap = l3 - k
	aM = l2 + base.I32_wrap_i64(k)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bI == 1 {
		goto I
	}
	aN = 0
J:
	if aN == 0 {
		l = aM
		u = ap
		v = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	l = aM
	u = ap
	v = k
c:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if bL != 0 {
		goto M
	}
	n = Fn27651(m, l0, l, u)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if n < 0 {
		goto N
	}
	d = l1 + 4
	bP = m.G0
	i = bP - 16
	m.G0 = i
	if n != 0 {
		goto O
	}
P:
	m.G0 = i + 16
	if uint64(n) < uint64(u) {
		goto Q
	}
R:
	c = v + n
	goto a
i:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bc)
	b = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 878082192
	*(*int64)(unsafe.Add(a, uint32(b))) = 2541551403134113400
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = Fn27955(m, av)
	a = m.M
	ag = base.I64_extend_i32_u(bd)
	be = m.G0
	o = be - 16
	m.G0 = o
	if ag != 0 {
		goto S
	}
T:
	m.G0 = o + 16
	aj = 12
	O = Fn27977(m, base.I32_wrap_i64(aj))
	a = m.M
	if O == 0 {
		az = 0
		goto g
	}
	j = Fn27977(m, 24)
	a = m.M
	if j != 0 {
		goto U
	}
	Fn27978(m, O)
	a = m.M
	x = 0
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = x
	if x == 0 {
		goto W
	}
	p = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bn = Fn27689(m, p, 11)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn == 0 {
		goto X
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(p)+11)) = uint8(br)
	bs = m.G0
	h = bs - 16
	m.G0 = h
	R = p
	ak = 12
	S = p
Y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if p != 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(T)
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	A = -1
	aE = h + 15
	V = 1
	bB = Fn13275(m, bA^A, aE, V)
	a = m.M
	aF = bB ^ A
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = (bC+aF&255)*134775813 + V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	bD = int32(uint32(aG) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = Fn13275(m, bE^A, aE, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF ^ A
aa:
	aH = 1
	al = ak - 1
	if al != 0 {
		R = R + aH
		ak = al
		S = S + aH
		goto Y
	}
	m.G0 = h + 16
	c = f
	goto a
S:
	L = av
	ah = ag
ab:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	w = -1
	aw = o + 15
	N = 1
	bh = Fn13275(m, bg^w, aw, N)
	a = m.M
	ax = bh ^ w
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = (bi+ax&255)*134775813 + N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	bj = int32(uint32(ay) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = Fn13275(m, bk^w, aw, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl ^ w
	ai = ah - 1
	if ai != 0 {
		L = L + 1
		ah = ai
		goto ab
	}
	goto T
g:
	x = az
	goto V
U:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(int32(1))
	az = j
	goto g
W:
	P = l1 + 28
	if P != 0 {
		goto ac
	}
ad:
	c = -1
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = 14
	goto ad
b:
	return 0
X:
	Q = l1 + 28
	if Q != 0 {
		goto ae
	}
af:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	c = -1
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = 20
	goto af
ag:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if bp == 1 {
		goto ai
	}
aj:
	Fn27978(m, y)
	a = m.M
	goto ah
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn27978(m, bq)
	a = m.M
	goto aj
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(T)
	z = -1
	aB = h + 14
	U = 1
	bu = Fn13275(m, bt^z, aB, U)
	a = m.M
	aC = bu ^ z
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = (bv+aC&255)*134775813 + U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	bw = int32(uint32(aD) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = Fn13275(m, bx^z, aB, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by ^ z
	bz = T ^ int32(uint32((aA|2)*(aA&65533^3))>>8)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bz)
	goto aa
A:
	r = am
	goto B
D:
	t = an
	goto E
F:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL == aK {
		W = aK
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
	W = aL + base.I32_wrap_i64(H)
	goto f
G:
	base.MemoryCopy(m, l2+base.I32_wrap_i64(s), W, aI)
	goto H
I:
	a6 = *(*int64)(unsafe.Add(a, uint32(X)+16))
	a7 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	aN = base.B2i32(a6 == a7)
	goto J
K:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bJ == 1 {
		goto ak
	}
al:
	Fn27978(m, B)
	a = m.M
	goto L
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn27978(m, bK)
	a = m.M
	goto al
M:
	c = v
	goto a
N:
	q = l1 + 28
	if l0 == 0 {
		goto am
	}
	aO = Fn27625(m, l0)
	a = m.M
	if q == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = bO
an:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aP
h:
	c = -1
	goto a
am:
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 18
	aP = 0
	goto an
O:
	Y = l
	aq = n
	Z = l
ao:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if l != 0 {
		goto ap
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aa)
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	D = -1
	aU = i + 15
	ac = 1
	bY = Fn13275(m, bX^D, aU, ac)
	a = m.M
	aV = bY ^ D
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = (bZ+aV&255)*134775813 + ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	b0 = int32(uint32(aW) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = Fn13275(m, b1^D, aU, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b2 ^ D
aq:
	aX = 1
	ar = aq - 1
	if ar != 0 {
		Y = Y + aX
		aq = ar
		Z = Z + aX
		goto ao
	}
	goto P
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(aa)
	C = -1
	aR = i + 14
	ab = 1
	bR = Fn13275(m, bQ^C, aR, ab)
	a = m.M
	aS = bR ^ C
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = (bS+aS&255)*134775813 + ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT
	bT = int32(uint32(aT) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = Fn13275(m, bU^C, aR, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bV ^ C
	bW = aa ^ int32(uint32((aQ|2)*(aQ&65533^3))>>8)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bW)
	goto aq
Q:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(b3)
	goto R
y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if b4 == 1 {
		goto ar
	}
as:
	Fn27978(m, E)
	a = m.M
	goto z
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn27978(m, b5)
	a = m.M
	goto as
x:
	ad = l1 + 28
	if ad != 0 {
		goto at
	}
au:
	c = -1
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = 18
	goto au
w:
	ae = l1 + 28
	if ae != 0 {
		goto av
	}
aw:
	c = -1
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = 18
	goto aw
t:
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cb
	au = 8
	goto u
r:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if cd == 1 {
		goto ax
	}
ay:
	Fn27978(m, F)
	a = m.M
	goto s
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn27978(m, ce)
	a = m.M
	goto ay
}
func Fn27839(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1078159482 <= uint32(e) {
		goto d
	}
	if uint32(e) < 1071001155 {
		goto e
	}
	if 1072734897 < uint32(e) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	i = -1
	f = float64(-1.9082149292705877e-10)
	g = base.F64_add(l0, float64(0.6931471803691238))
b:
	p = base.F64_sub(g, f)
	a = p
	b = i
	j = base.F64_sub(base.F64_sub(g, p), f)
g:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b == 0 {
		goto h
	}
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if 57 <= uint32(b) {
		goto k
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(b^1023) << 52)
	if uint32(b) <= 19 {
		goto l
	}
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
m:
	l = base.F64_mul(y, v)
c:
	return l
e:
	if uint32(e) < 1016070144 {
		l = l0
		goto c
	}
	a = l0
	b = 0
	j = float64(0)
	goto g
a:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	i = n
	f = base.F64_mul(o, float64(1.9082149292705877e-10))
	g = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	goto b
d:
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto a
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
n:
	return float64(-1)
f:
	i = 1
	f = float64(1.9082149292705877e-10)
	g = base.F64_add(l0, float64(-0.6931471803691238))
	goto b
h:
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
j:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto o
	}
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
i:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
k:
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto p
	}
	w = base.F64_mul(k, v)
q:
	return base.F64_add(w, float64(-1))
p:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto q
l:
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
	goto m
}
