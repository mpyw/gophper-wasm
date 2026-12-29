//go:build !arm64 && !amd64

package p119

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p118"
	"math"
	"unsafe"
)

func Fn467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ad, f, z, ae, k, af, c, A, w, b, l, ag, B, ah, x int32
	var y, C, D, E, n, F, o, G, ai, aj, H, ak, I, al, J, am int32
	var an, ao, K, p, g, L, N, O, ap, aq, q, r, ar, P, as, s int32
	var at, au, av, Q, aw, R, S, ax, d, T, ay, t, az, aA, U, aB int32
	var aC, aD, aE, aF, h, aG, V, aH, aI, aJ, aK, W, aL, i, j, aM int32
	var X, aN, Y, aO, Z, aa, aP, e, ab, aQ, u, aR, aS, ac, aT, aU int32
	var aV, aW int32
	_ = aV
	v = 0
	ad = m.G0
	f = ad - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto k
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto l
	}
	H = A
m:
	if H&255 == 6 {
		goto n
	}
	I = Fn9547(m, c, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if I != 0 {
		K = I
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if J == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn9530(m, 5, 1, an+16, 0, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
k:
	Fn9529(m, 2, 3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return
c:
	if z == 2 {
		q = 1
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 3 {
		q = 1
		goto e
	}
	if L != 2 {
		goto p
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	r = Fn530(m, p, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if r == 0 {
		goto q
	}
	s = Fn14296(m, 23331388)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	au = Fn16594(m, s, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto h
	}
	Q = Fn15016(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == 0 {
		goto r
	}
	d = R
s:
	T = Q
t:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+64))
	t = base.I32_rem_s(ay+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = t
	az = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if az == t {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d+t<<2))) = T
	U = Fn15016(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if U != 0 {
		T = U
		goto t
	}
d:
	if g != 0 {
		goto w
	}
i:
	aV = Fn14297(m, s)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
g:
	p = 0
	g = K
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == 0 {
		p = w
		g = v
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if l == b {
		p = w
		g = v
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ag&1 != 0 {
		goto x
	}
	E = l
y:
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == b)
	if n == b {
		o = F
		goto f
	}
	if n != 0 {
		E = n
		goto y
	}
	o = F
f:
	G = o
z:
	if G != 0 {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	H = aj
	goto m
x:
	B = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if B == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+288))
	x = ah
	y = B - 1
C:
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	D = base.B2i32(C == b)
	if C == b {
		o = D
		goto f
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto C
	}
	o = D
	goto f
B:
	G = 0
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ai
	g = v
	goto c
n:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ak
	goto g
o:
	Fn9530(m, 9, 1, 0, 34, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
p:
	N = l0 + 80
	O = Fn9550(m, N, 3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if O != 2 {
		q = base.B2i32(O != 0)
		goto e
	}
	Fn9530(m, 9, 3, 0, 2, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	P = 0
	Fn8929(m, P, 2, 8898715, P)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	aC = Fn16187(m, s, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto j
	}
	aE = Fn14304(m, s, 115, 0, f+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aG != 0 {
		goto D
	}
	Fn11806(m, h+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	j = Fn9490(m, i&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	X = j + 16
	if i != 0 {
		goto E
	}
F:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(i+X))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
r:
	S = Fn9519(m, 1, 72)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = S
	d = S
	goto s
u:
	aA = base.I32_rem_s(base.I32_extend8_s(t+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aA
	goto v
j:
	Y = Fn15016(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Y == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if Z == 0 {
		goto H
	}
	e = Z
I:
	ab = Y
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	u = base.I32_rem_s(aQ+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = u
	aR = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aR == u {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e+u<<2))) = ab
	ac = Fn15016(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ac != 0 {
		ab = ac
		goto J
	}
	goto d
D:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn9645(m, h, aH, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto G
E:
	base.MemoryCopy(m, X, aL, i)
	goto F
H:
	aa = Fn9519(m, 1, 72)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aa
	e = aa
	goto I
K:
	aS = base.I32_rem_s(base.I32_extend8_s(u+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aS
	goto L
w:
	Fn17088(m, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, O, P, Q, R, u, S, T, l, v, U, w, x, n, c int32
	var V, o, W, p, X, q, Y, y, Z, z, A, d, B, C, r, aa int32
	var ab, g, ac, ad, h, ae, af, D, E, ag, ah, f, ai, s, aj, F int32
	var G, i, H, ak, al, I, j, t, am, an, J, ao, K, ap, aq, k int32
	var L, ar, as, at, N int32
	_ = as
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+-32))) = e + -16
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + -12
	Q = Fn9565(m, O, 8702514, e+-48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 6 <= uint32(u) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 4 {
		goto c
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
b:
	m.G0 = b - -64
	return
a:
	return
g:
	Fn9538(m, 3, 9092363, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
c:
	w = 64
	x = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(v), float64(1.015))) + 23
	if uint32(x) <= uint32(w) {
		goto h
	}
	n = x
i:
	c = Fn9502(m, n&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = l - 72
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l-84))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = l - 88
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	q = l - 76
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 16
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	y = Fn13348(m, p, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	switch y {
	case 0:
		goto j
	case 1:
		k = c
		goto d
	default:
		j = c
		t = y
	}
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if am&64 != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	J = an - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto e
	}
	Fn9443(m, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	if uint32(t-3) < 4294967287 {
		goto l
	}
	K = 2 - t
m:
	ap = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	Fn8929(m, 0, 2, 9234192, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	n = w
	goto i
d:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L - k - 16
	as = Fn13346(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at&64 != 0 {
		goto n
	}
	N = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z == 0 {
		goto p
	}
	i = c
q:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H - i - 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if al&64 != 0 {
		goto r
	}
	I = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto b
p:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = c
	B = A
	C = A - z
t:
	r = B - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab != 1 {
		goto f
	}
	g = Fn9495(m, d, 1, r, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad & -513
	f = g
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = 64
	*(*int32)(unsafe.Add(a, uint32(q))) = f + C + 16
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = Fn13348(m, p, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if s != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G == 0 {
		d = f
		B = F
		C = F - G
		goto t
	}
	i = f
	goto q
f:
	h = Fn9490(m, r&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = af + 1
	if D != 0 {
		goto w
	}
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 == 0 {
		goto y
	}
z:
	f = h
	goto u
w:
	E = 16
	base.MemoryCopy(m, h+E, d+E, D)
	goto x
y:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah - 1
	goto z
v:
	if s != 1 {
		j = f
		t = s
		goto k
	}
	k = f
	goto d
r:
	I = 6
	goto s
l:
	K = 9
	goto m
n:
	N = 6
	goto o
}
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, c, ae, B, af, ag, ah, h, o, C, ai, aj, ak, al, D, E int32
	var am, an, ao, d, b, F, ap, G, H, aq, ar, I, as, J, K, L int32
	var at, au, p, av, aw, ax, ay, N, az, aA, aB, aC, e, q, O, aD int32
	var r, P, aE, k, aF, aG, aH, s, t, aI, aJ, aK, aL, g, u, Q int32
	var aM, i, aN, aO, R, l, v, S, aP, j, aQ, aR, T, aS, aT, f int32
	var U, V, aU, w, W, aV, X, Y, aW, x, Z, aX, aY, aZ, a0, y int32
	var aa, z, A, ab, a1, ac, n, a2 int32
	_, _ = aq, aS
	ad = m.G0
	c = ad - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3&1 != 0 {
		goto q
	}
	B = 25536240
r:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	ag = Fn9565(m, ae, 9069318, c+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = h - 16
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = *(*int32)(unsafe.Add(a, uint32(al)))
	E = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if E == 0 {
		goto t
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	if l3&1 != 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if I == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if I == as {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if J != 0 {
		goto v
	}
w:
	L = 9909848
x:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	Fn1206(m, 4, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 48
	return
q:
	B = 25536288
	goto r
a:
	return
s:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	Fn11878(m, 0, 9036108, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	am = *(*int32)(unsafe.Add(a, uint32(D)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	Fn11878(m, 0, 9036108, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l2 == 0 {
		goto h
	}
	if p == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = Fn12550(m, d, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = ax
i:
	q = 0
	O = 1
	if e == q {
		s = O
		t = q
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD == 16 {
		s = O
		t = q
		goto f
	}
	r = 0
	if e == r {
		k = r
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == 0 {
		k = r
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	k = aE
j:
	if k == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != b {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		goto l
	}
	if d == F {
		goto l
	}
	Fn1206(m, 10, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if G == H {
		goto c
	}
	aq = Fn1152(m, b, o, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
v:
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 0 {
		L = K
		goto x
	}
	goto w
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto y
	}
	aB = Fn12549(m, d, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = aB
	goto i
y:
	az = Fn12550(m, d, N, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = az
	goto i
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aI != 0 {
		goto z
	}
A:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aK != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aL == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if g == 0 {
		goto e
	}
	u = 0
	if b == u {
		i = u
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q == 0 {
		i = u
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	i = aM
m:
	if i == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aN != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	aO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aO + 1
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		goto B
	}
e:
	aS = Fn12514(m, d, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if l3&1 == 0 {
		goto C
	}
	if f != 0 {
		goto D
	}
E:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aX == 2 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ != 13 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a0 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = 8894451
	if y == aa {
		goto F
	}
	if y == 0 {
		goto G
	}
	z = y
	A = aa
H:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ab != a1 {
		goto I
	}
	ac = 1
	if ab != 0 {
		z = z + ac
		A = A + ac
		goto H
	}
	n = 1
g:
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
d:
	if s == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
k:
	Fn12516(m, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = 0
	t = e
	goto f
z:
	Fn12516(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
B:
	l = R
K:
	v = 0
	if l == v {
		j = v
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S == 0 {
		j = v
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	j = aP
o:
	if j == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aQ != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	aR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aR + 1
p:
	T = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if T != 0 {
		l = T
		goto K
	}
	goto e
C:
	if f != 0 {
		goto L
	}
M:
	Fn1359(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
L:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aU == V {
		goto N
	}
	w = 3
O:
	if uint32(w) < uint32(U) {
		goto P
	}
	W = w
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	goto M
N:
	w = V
	goto O
P:
	W = U
	goto Q
D:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aW == Y {
		goto R
	}
	x = 3
S:
	if uint32(x) < uint32(X) {
		goto T
	}
	Z = x
U:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	goto E
R:
	x = Y
	goto S
T:
	Z = X
	goto U
F:
	n = 1
	goto g
G:
	n = 0
	goto g
I:
	n = 0
	goto g
J:
	Fn1511(m, t, l1, o)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, b, aD, T, aE, j, aF, k, e, aG, aH, l, aI, U, aJ, x int32
	var y, V, W, X, n, Y, o, Z, aK, z, aL, A, aM, aN, aO, aP int32
	var aa, aQ, aR, aS, B, aT, aU, aV, aW, ab, aX, C, aY, aZ, a0, a1 int32
	var ac, a2, D, a3, a4, a5, a6, ad, a7, E, a8, ae, a9, ba, af, bb int32
	var bc, f, bd, g, ag, p, be, ah, c, bf, d, q, ai, bg, h, aj int32
	var r, ak, bh, i, al, am, an, F, G, H, I, J, ao, ap, aq, ar int32
	var as, K, s, t, L, u, v int32
	var at, au, N, O, av, w, P, Q, R, S, aw, ax, ay, az, aA, aB int64
	aC = m.G0
	b = aC - 32
	m.G0 = b
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aD != 6 {
		goto l
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG == 8 {
		goto m
	}
	z = e
n:
	if z != 0 {
		goto o
	}
	Fn9530(m, 9, 1, 0, 18, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
l:
	T = 6
	Fn9529(m, T, T)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto b
	}
a:
	return
h:
	B = l0 + 80
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aT == 4 {
		goto p
	}
	aV = Fn9553(m, B, b+24, 3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto i
	}
	ab = 0
	Fn9530(m, 9, 3, ab, ab, B)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
o:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9530(m, 3, 1, aR+16, 0, k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
e:
	A = l0 - -64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aM == 4 {
		goto q
	}
	aO = Fn9553(m, A, b+28, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto h
	}
	aa = 0
	Fn9530(m, 9, 2, aa, aa, A)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
m:
	if e == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if l == e {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aI&1 != 0 {
		goto r
	}
	X = l
s:
	n = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(n == e)
	if n == e {
		o = Y
		goto f
	}
	if n != 0 {
		X = n
		goto s
	}
	o = Y
f:
	Z = o
t:
	if Z != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	z = aK
	goto n
r:
	U = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if U == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+288))
	x = aJ
	y = U - 1
v:
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = base.B2i32(V == e)
	if V == e {
		o = W
		goto f
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto v
	}
	o = W
	goto f
u:
	Z = 0
	goto t
q:
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	goto h
i:
	C = l0 + 96
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aY == 4 {
		goto w
	}
	a0 = Fn9553(m, C, b+20, 4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto j
	}
	ac = 0
	Fn9530(m, 9, 4, ac, ac, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
p:
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	goto i
j:
	D = l0 + 112
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a3 == 4 {
		goto x
	}
	a5 = Fn9553(m, D, b+16, 5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto k
	}
	ad = 0
	Fn9530(m, 9, 5, ad, ad, D)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	goto j
k:
	E = l0 + 128
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if a8 == 4 {
		goto y
	}
	a9 = Fn9553(m, E, b+12, 6)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = bc
A:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(bd-8)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = 1
	c = be >> (uint(ah) % 32)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = bf >> (uint(ah) % 32)
	q = 0
	if c|d|d < q {
		goto B
	}
	if c == 0 {
		h = q
		goto c
	}
	if d == 0 {
		h = q
		goto c
	}
	if d == 0 {
		h = q
		goto c
	}
	ai = base.I32_div_u_s(int32(2147483647), d)
	if ai < c {
		h = 1
		goto c
	}
	bg = base.I32_div_u_s(ai, d)
	h = base.B2i32(bg < c)
c:
	aj = h
C:
	if aj != 0 {
		goto g
	}
	r = 0
	if d|c|c < r {
		goto D
	}
	if d == 0 {
		i = r
		goto d
	}
	if c == 0 {
		i = r
		goto d
	}
	if c == 0 {
		i = r
		goto d
	}
	ak = base.I32_div_u_s(int32(2147483647), c)
	if ak < d {
		i = 1
		goto d
	}
	bh = base.I32_div_u_s(ak, c)
	i = base.B2i32(bh < d)
d:
	al = i
E:
	if al != 0 {
		goto g
	}
	am = c + ag
	Fn2120(m, g, am, p, f)
	a = m.M
	an = ag - c
	Fn2120(m, g, an, p, f)
	a = m.M
	if c <= 0 {
		goto g
	}
	at = base.I64_extend_i32_s(d)
	au = at * at
	N = 1
	O = base.I64_extend_i32_s(c)
	av = O * au
	F = p
	G = p
	H = c
	w = av
	I = an
	J = am
	P = 0
	Q = av << (uint(N) % 64)
F:
	if 0 < w {
		goto G
	}
	ar = F
	as = G
	aw = w
	ax = P
H:
	K = 1
	ay = Q - au<<(uint(N)%64)
	s = ar
	t = as
	L = H - K
	az = aw + ay
	u = I + K
	v = J - K
	aA = ax
	aB = ay
I:
	Fn2120(m, g, u, t, f)
	a = m.M
	Fn2120(m, g, u, s, f)
	a = m.M
	Fn2120(m, g, v, t, f)
	a = m.M
	Fn2120(m, g, v, s, f)
	a = m.M
	if 0 < L {
		F = s
		G = t
		H = L
		w = az
		I = u
		J = v
		P = aA
		Q = aB
		goto F
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	goto k
y:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	f = ae
	goto A
z:
	af = 0
	Fn9530(m, 9, 6, af, af, E)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
B:
	aj = 1
	goto C
D:
	al = 1
	goto E
G:
	ao = 1
	ap = F - ao
	aq = G + ao
	R = P + O*O<<(uint(N)%64)
	S = w - R
	if 0 < S {
		s = ap
		t = aq
		L = H
		az = S
		u = I
		v = J
		aA = R
		aB = Q
		goto I
	}
	ar = ap
	as = aq
	aw = S
	ax = R
	goto H
}
func Fn2009(m *base.Module, l0 float64, l1 float64) float64 {
	c := m.M
	var q, f, a, y, i, j, z, A, B, C, d, D, k, l, E, F float64
	var G, H, e, r, b, s, t, u, v, n, w float64
	var x, I, g, o, J, K, h, p, L int32
	q = float64(0)
	if base.F64_ne(l0, q) != 0 {
		f = base.F64_mul(l0, float64(3.141592653589793))
		if base.F64_eq(f, float64(0)) != 0 {
			n = q
		} else {
			x = base.F64_lt(f, float64(0))
			if x != 0 {
				a = base.F64_neg(f)
			} else {
				a = f
			}
			if base.F64_lt(a, float64(8)) != 0 {
				n = base.F64_mul(f, base.F64_div(base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, float64(2701.1227108923235))), float64(-4.695753530642996e+06)))), float64(3.4132341823017006e+09)))), float64(-1.3229834803321265e+12)))), float64(2.9087952638347756e+14)))), float64(-3.588817569910106e+16)))), float64(2.3164335806340024e+18)))), float64(-6.672106568924916e+19)))), float64(5.811993540016061e+20)), base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_mul(a, a), float64(1606.9315734814877)))), float64(1.5017935949985855e+06)))), float64(1.013863514358674e+09)))), float64(5.2437102621676495e+11)))), float64(2.0816612213076075e+14)))), float64(6.092061398917522e+16)))), float64(1.185770712190321e+19)))), float64(1.1623987080032122e+21))))
			} else {
				I = m.G0
				g = I - 16
				m.G0 = g
				o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
				if uint32(o) <= 1072243195 {
					if uint32(o) < 1045430272 {
						d = a
					} else {
						y = Fn27896(m, a, float64(0), 0)
						c = m.M
						d = y
					}
				} else {
					if 2146435072 <= uint32(o) {
						d = base.F64_sub(a, a)
					} else {
						J = Fn27895(m, a, g)
						c = m.M
						i = *(*float64)(unsafe.Add(c, uint32(g)+8))
						j = *(*float64)(unsafe.Add(c, uint32(g)))
						switch J&3 - 1 {
						case 0:
							A = Fn27894(m, j, i)
							c = m.M
							d = A
						case 1:
							B = Fn27896(m, j, i, 1)
							c = m.M
							d = base.F64_neg(B)
						case 2:
							C = Fn27894(m, j, i)
							c = m.M
							d = base.F64_neg(C)
						default:
							z = Fn27896(m, j, i, 1)
							c = m.M
							d = z
						}
					}
				}
				m.G0 = g + 16
				K = m.G0
				h = K - 16
				m.G0 = h
				p = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
				if uint32(p) <= 1072243195 {
					if uint32(p) < 1044816030 {
						e = float64(1)
					} else {
						D = Fn27894(m, a, float64(0))
						c = m.M
						e = D
					}
				} else {
					if 2146435072 <= uint32(p) {
						e = base.F64_sub(a, a)
					} else {
						L = Fn27895(m, a, h)
						c = m.M
						k = *(*float64)(unsafe.Add(c, uint32(h)+8))
						l = *(*float64)(unsafe.Add(c, uint32(h)))
						switch L&3 - 1 {
						case 0:
							F = Fn27896(m, l, k, 1)
							c = m.M
							e = base.F64_neg(F)
						case 1:
							G = Fn27894(m, l, k)
							c = m.M
							e = base.F64_neg(G)
						case 2:
							H = Fn27896(m, l, k, 1)
							c = m.M
							e = H
						default:
							E = Fn27894(m, l, k)
							c = m.M
							e = E
						}
					}
				}
				m.G0 = h + 16
				r = float64(0.7071067811865475)
				b = base.F64_div(float64(8), a)
				s = float64(35224.66491336798)
				t = base.F64_mul(b, b)
				u = base.F64_mul(base.F64_sqrt(base.F64_div(float64(2), base.F64_mul(a, float64(3.141592653589793)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(d, e), r), base.F64_div(base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, float64(1.2571716929145342))), float64(211.15291828539623)))), float64(4985.4832060594335)))), float64(31353.963110915956)))), float64(62758.84524716128)))), s), base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(t, float64(203.07751891347593)))), float64(4930.396490181089)))), float64(31240.406381904104)))), float64(62694.34695935605)))), s))), base.F64_mul(base.F64_mul(base.F64_add(d, e), r), base.F64_mul(b, base.F64_div(base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, float64(0.03532840052740124))), float64(4.568171629551227)))), float64(83.18989576738508)))), float64(425.98730116544425)))), float64(721.0391804904475)))), float64(351.17519143035526)), base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_mul(b, base.F64_add(t, float64(103.81875854621337)))), float64(1811.1867005523513)))), float64(9152.231701516992)))), float64(15414.177339265098)))), float64(7491.737417180912)))))))
				if x != 0 {
					v = base.F64_neg(u)
				} else {
					v = u
				}
				n = v
			}
		}
		w = base.F64_div(n, base.F64_add(l0, l0))
	} else {
		w = float64(0.7853981633974483)
	}
	return w
}
func Fn2267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dl, dm, am int64
	var t, v, y, z, k, l, c, an, A, ao, B, ap, C, aq, D, ar int32
	var E, as, F, at, G, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, H, aR, aS, aT int32
	var n, o, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var I, J, a8, d, e, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var K, bz, bA, L, bB, bC, N, bD, bE, O, bF, bG, P, bH, bI, bJ int32
	var Q, R, bK, S, bL, bM, bN, bO, w, u, x, p, T, j, q, b int32
	var bP, U, bQ, V, bR, W, bS, X, bT, Y, bU, Z, bV, aa, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, ab, cj, ck, cl, r, s, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, ac, ad, cA, g, h, cB, cC int32
	var cD, cE, cF, i, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, ae, c1, c2, af, c3, c4, ag int32
	var c5, c6, ah, c7, c8, ai, c9, da, db, aj, ak, dc, al, dd, de, df int32
	var dg, dh, di, dj, dk int32
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+68)))
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+64)))
	am = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = base.I64_rotr(dl|dm<<(uint(am)%64)+base.I64_extend_i32_u(l2)<<3, am)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	v = l2 + t
	if uint32(v) <= 31 {
		goto a
	}
	if t == 0 {
		goto b
	}
	y = 32 - t
	if y != 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+73))
	k = 16
	l = -16711936
	c = 8
	an = int32(uint32((z^base.I32_rotr(z, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(z, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = an
	A = *(*int32)(unsafe.Add(a, uint32(l0)+77))
	ao = int32(uint32((A^base.I32_rotr(A, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(A, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	B = *(*int32)(unsafe.Add(a, uint32(l0)+81))
	ap = int32(uint32((B^base.I32_rotr(B, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(B, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
	C = *(*int32)(unsafe.Add(a, uint32(l0)+85))
	aq = int32(uint32((C^base.I32_rotr(C, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(C, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aq
	D = *(*int32)(unsafe.Add(a, uint32(l0)+89))
	ar = int32(uint32((D^base.I32_rotr(D, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(D, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ar
	E = *(*int32)(unsafe.Add(a, uint32(l0)+93))
	as = int32(uint32((E^base.I32_rotr(E, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(E, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = as
	F = *(*int32)(unsafe.Add(a, uint32(l0)+97))
	at = int32(uint32((F^base.I32_rotr(F, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(F, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at
	G = *(*int32)(unsafe.Add(a, uint32(l0)+101))
	au = int32(uint32((G^base.I32_rotr(G, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(G, c)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = at
	aE = as
	aF = ar
	aG = aq
	aH = ap
	aI = ao
	aJ = an
	aK = av
	aL = aw
	aM = ax
	aN = ay
	aO = az
	aP = aA
	aQ = au
	H = 0
	aR = aC
	aS = aB
e:
	aT = H << 11
	n = aT + 20770736
	o = aT + 20769712
	aU = aD
	aV = aE
	aW = aF
	aX = aG
	aY = aH
	aZ = aI
	a0 = aJ
	a1 = aK
	a2 = aL
	a3 = aM
	a4 = aN
	a5 = aO
	a6 = aP
	a7 = aQ
	I = aR
	J = -16
	a8 = aS
f:
	d = 255
	e = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(o+I&d<<(uint(e)%32))))
	ba = a9 ^ a8
	bb = *(*int32)(unsafe.Add(a, uint32(o+ba&d<<(uint(e)%32))))
	bc = bb ^ a6
	bd = *(*int32)(unsafe.Add(a, uint32(n+bc&d<<(uint(e)%32))))
	f = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	be = base.I32_rotr(bd^ba, f)
	bf = bd ^ a5
	bg = *(*int32)(unsafe.Add(a, uint32(n+bf&d<<(uint(e)%32))))
	bh = base.I32_rotr(bg^bc, f)
	bi = bg ^ a4
	bj = *(*int32)(unsafe.Add(a, uint32(o+bi&d<<(uint(e)%32))))
	bk = base.I32_rotr(bj^bf, f)
	bl = bj ^ a3
	bm = *(*int32)(unsafe.Add(a, uint32(o+bl&d<<(uint(e)%32))))
	bn = base.I32_rotr(bm^bi, f)
	bo = bm ^ a2
	bp = *(*int32)(unsafe.Add(a, uint32(n+bo&d<<(uint(e)%32))))
	bq = base.I32_rotr(bp^bl, f)
	br = bp ^ a1
	bs = *(*int32)(unsafe.Add(a, uint32(n+br&d<<(uint(e)%32))))
	bt = base.I32_rotr(bs^bo, f)
	bu = bs ^ a0
	bv = *(*int32)(unsafe.Add(a, uint32(o+bu&d<<(uint(e)%32))))
	bw = base.I32_rotr(bv^br, f)
	bx = bv ^ aZ
	by = *(*int32)(unsafe.Add(a, uint32(o+bx&d<<(uint(e)%32))))
	K = base.I32_rotr(by^bu, f)
	bz = by ^ aY
	bA = *(*int32)(unsafe.Add(a, uint32(n+bz&d<<(uint(e)%32))))
	L = base.I32_rotr(bA^bx, f)
	bB = bA ^ aX
	bC = *(*int32)(unsafe.Add(a, uint32(n+bB&d<<(uint(e)%32))))
	N = base.I32_rotr(bC^bz, f)
	bD = bC ^ aW
	bE = *(*int32)(unsafe.Add(a, uint32(o+bD&d<<(uint(e)%32))))
	O = base.I32_rotr(bE^bB, f)
	bF = bE ^ aV
	bG = *(*int32)(unsafe.Add(a, uint32(o+bF&d<<(uint(e)%32))))
	P = base.I32_rotr(bG^bD, f)
	bH = bG ^ aU
	bI = *(*int32)(unsafe.Add(a, uint32(n+bH&d<<(uint(e)%32))))
	bJ = a9 ^ a7 ^ bI
	Q = base.I32_rotr(bJ, f)
	R = base.I32_rotr(bF^bI, f)
	bK = *(*int32)(unsafe.Add(a, uint32(n+bJ&d<<(uint(e)%32))))
	S = base.I32_rotr(bK^bH, f)
	bL = base.I32_rotr(I^bb^bK, f)
	bM = J + 4
	if bM != 0 {
		aU = S
		aV = R
		aW = P
		aX = O
		aY = N
		aZ = L
		a0 = K
		a1 = bw
		a2 = bt
		a3 = bq
		a4 = bn
		a5 = bk
		a6 = bh
		a7 = Q
		I = bL
		J = bM
		a8 = be
		goto f
	}
	bN = H + 1
	if bN != 8 {
		aD = S
		aE = R
		aF = P
		aG = O
		aH = N
		aI = L
		aJ = K
		aK = bw
		aL = bt
		aM = bq
		aN = bn
		aO = bk
		aP = bh
		aQ = Q
		H = bN
		aR = bL
		aS = be
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K ^ av
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L ^ aw
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N ^ ax
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O ^ ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P ^ az
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R ^ aA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S ^ aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q ^ aC
	bO = 32
	base.MemoryFill(m, l0+bO, int32(0), bO)
	w = y
g:
	u = v & 31
	if uint32(w+32) <= uint32(l2) {
		goto h
	}
	dh = w
i:
	di = l0 + 73
	if u != 0 {
		goto j
	}
k:
	dj = 32 - u
	if dj != 0 {
		goto l
	}
m:
	dk = u
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(dk)
	return
a:
	if l2 == 0 {
		dk = v
		goto n
	}
	base.MemoryCopy(m, l0+t+73, l1, l2)
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(v)
	return
b:
	w = 0
	goto g
c:
	base.MemoryCopy(m, l0+73+t, l1, y)
	goto d
h:
	x = w
o:
	p = l1 + x
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	j = 16
	q = -16711936
	b = 8
	bP = int32(uint32((T^base.I32_rotr(T, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(T, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bP
	U = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bQ = int32(uint32((U^base.I32_rotr(U, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(U, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ
	V = *(*int32)(unsafe.Add(a, uint32(p+b)))
	bR = int32(uint32((V^base.I32_rotr(V, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(V, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bR
	W = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bS = int32(uint32((W^base.I32_rotr(W, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(W, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bS
	X = *(*int32)(unsafe.Add(a, uint32(p+j)))
	bT = int32(uint32((X^base.I32_rotr(X, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(X, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bT
	Y = *(*int32)(unsafe.Add(a, uint32(p+20)))
	bU = int32(uint32((Y^base.I32_rotr(Y, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(Y, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bU
	Z = *(*int32)(unsafe.Add(a, uint32(p+24)))
	bV = int32(uint32((Z^base.I32_rotr(Z, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(Z, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bV
	aa = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bW = int32(uint32((aa^base.I32_rotr(aa, j))&q)>>(uint(b)%32)) ^ base.I32_rotr(aa, b)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = bV
	b6 = bU
	b7 = bT
	b8 = bS
	b9 = bR
	ca = bQ
	cb = bP
	cc = bX
	cd = bY
	ce = bZ
	cf = b0
	cg = b1
	ch = b2
	ci = bW
	ab = 0
	cj = b4
	ck = b3
p:
	cl = ab << 11
	r = cl + 20770736
	s = cl + 20769712
	cm = b5
	cn = b6
	co = b7
	cp = b8
	cq = b9
	cr = ca
	cs = cb
	ct = cc
	cu = cd
	cv = ce
	cw = cf
	cx = cg
	cy = ch
	cz = ci
	ac = cj
	ad = -16
	cA = ck
q:
	g = 255
	h = 2
	cB = *(*int32)(unsafe.Add(a, uint32(s+ac&g<<(uint(h)%32))))
	cC = cB ^ cA
	cD = *(*int32)(unsafe.Add(a, uint32(s+cC&g<<(uint(h)%32))))
	cE = cD ^ cy
	cF = *(*int32)(unsafe.Add(a, uint32(r+cE&g<<(uint(h)%32))))
	i = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[6])))
	cG = base.I32_rotr(cF^cC, i)
	cH = cF ^ cx
	cI = *(*int32)(unsafe.Add(a, uint32(r+cH&g<<(uint(h)%32))))
	cJ = base.I32_rotr(cI^cE, i)
	cK = cI ^ cw
	cL = *(*int32)(unsafe.Add(a, uint32(s+cK&g<<(uint(h)%32))))
	cM = base.I32_rotr(cL^cH, i)
	cN = cL ^ cv
	cO = *(*int32)(unsafe.Add(a, uint32(s+cN&g<<(uint(h)%32))))
	cP = base.I32_rotr(cO^cK, i)
	cQ = cO ^ cu
	cR = *(*int32)(unsafe.Add(a, uint32(r+cQ&g<<(uint(h)%32))))
	cS = base.I32_rotr(cR^cN, i)
	cT = cR ^ ct
	cU = *(*int32)(unsafe.Add(a, uint32(r+cT&g<<(uint(h)%32))))
	cV = base.I32_rotr(cU^cQ, i)
	cW = cU ^ cs
	cX = *(*int32)(unsafe.Add(a, uint32(s+cW&g<<(uint(h)%32))))
	cY = base.I32_rotr(cX^cT, i)
	cZ = cX ^ cr
	c0 = *(*int32)(unsafe.Add(a, uint32(s+cZ&g<<(uint(h)%32))))
	ae = base.I32_rotr(c0^cW, i)
	c1 = c0 ^ cq
	c2 = *(*int32)(unsafe.Add(a, uint32(r+c1&g<<(uint(h)%32))))
	af = base.I32_rotr(c2^cZ, i)
	c3 = c2 ^ cp
	c4 = *(*int32)(unsafe.Add(a, uint32(r+c3&g<<(uint(h)%32))))
	ag = base.I32_rotr(c4^c1, i)
	c5 = c4 ^ co
	c6 = *(*int32)(unsafe.Add(a, uint32(s+c5&g<<(uint(h)%32))))
	ah = base.I32_rotr(c6^c3, i)
	c7 = c6 ^ cn
	c8 = *(*int32)(unsafe.Add(a, uint32(s+c7&g<<(uint(h)%32))))
	ai = base.I32_rotr(c8^c5, i)
	c9 = c8 ^ cm
	da = *(*int32)(unsafe.Add(a, uint32(r+c9&g<<(uint(h)%32))))
	db = cB ^ cz ^ da
	aj = base.I32_rotr(db, i)
	ak = base.I32_rotr(c7^da, i)
	dc = *(*int32)(unsafe.Add(a, uint32(r+db&g<<(uint(h)%32))))
	al = base.I32_rotr(dc^c9, i)
	dd = base.I32_rotr(ac^cD^dc, i)
	de = ad + 4
	if de != 0 {
		cm = al
		cn = ak
		co = ai
		cp = ah
		cq = ag
		cr = af
		cs = ae
		ct = cY
		cu = cV
		cv = cS
		cw = cP
		cx = cM
		cy = cJ
		cz = aj
		ac = dd
		ad = de
		cA = cG
		goto q
	}
	df = ab + 1
	if df != 8 {
		b5 = al
		b6 = ak
		b7 = ai
		b8 = ah
		b9 = ag
		ca = af
		cb = ae
		cc = cY
		cd = cV
		ce = cS
		cf = cP
		cg = cM
		ch = cJ
		ci = aj
		ab = df
		cj = dd
		ck = cG
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae ^ bX
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af ^ bY
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag ^ bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah ^ b0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai ^ b1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak ^ b2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al ^ b3
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj ^ b4
	base.MemoryFill(m, l0+32, int32(0), int32(32))
	dg = x + 32
	if uint32(x - -64) <= uint32(l2) {
		x = dg
		goto o
	}
	dh = dg
	goto i
j:
	base.MemoryCopy(m, di, l1+dh, u)
	goto k
l:
	base.MemoryFill(m, di+u, int32(0), dj)
	goto m
}
func Fn2294(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, e, c int64
	var f, d int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	if l1 == 0 {
		goto d
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if e == l1 {
		goto e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 9097354517224871855 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = l1 + 2883454493032893253
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = -3588858202114426737 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = l1 - 242834301215959509
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = -7032137544937171245 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = l1 + 5321830579834785047
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = -1485321483350670907 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = l1 - 4329134394285701654
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 7238261902898274248 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1 + 3556072174620004746
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 2111919702937427193 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = l1 + 4554437623014685352
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = -2833645246901970632 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = l1 + 5690594596133299313
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = -6688317018830679928 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = l1 - 3818837453329782724
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 5487137525590930912 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = l1 - 8204357891075471176
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 2410270004345854594 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = l1 + 8711581037947681227
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 2262974939099578482 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = l1 - 2623469361688619810
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 2066345149520216444 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = l1 - 4734510112055689544
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 1
	d = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto c
d:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	d = 20811392
	goto g
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if f == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn2512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, ap, b, c, aq, ar, as, at, au, u, N, O, p, av, P, aw int32
	var v, Q, ax, ay, az, aA, w, R, aB, aC, aD, aE, aF, S, T, f int32
	var U, aG, j, x, V, aH, aI, q, W, X, Y, Z, C, aa, aJ, aK int32
	var aL, aM, aN, aO, i, aP, d, aQ, e, D, aR, y, aS, aT, aU, aV int32
	var aW, l, z, ab, aX, aY, ac, ad, r, aZ, s, E, a0, a1, h, a2 int32
	var F, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, ae, bf, bg int32
	var bh, af, ag, g, ah, bi, k, A, ai, bj, bk, t, aj, ak, al, am int32
	var G, an, bl, bm, bn, bo, n int32
	var B, bp, bq, H, I, J, K, o, ao float64
	_ = bg
	L = 0
	B = float64(0)
	ap = m.G0
	b = ap - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	c = l0 + 4
	Fn2368(m, b+12, b+8, l1, l2, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < as {
		goto q
	}
	if l3 == 0 {
		goto c
	}
	au = m.G0
	u = au - 16
	m.G0 = u
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	if O < 0 {
		v = N
		goto d
	}
	if uint32(l2) < uint32(O) {
		v = N
		goto d
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn26978(m, p, p, u+12, l1, av, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(P != 15)&base.B2i32(p < P) != 0 {
		v = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	v = 1
d:
	m.G0 = u + 16
	if v != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != 0 {
		goto r
	}
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[7])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 0 {
		goto c
	}
	Fn2384(m, l0, 8480842)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = 2
b:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = n
	m.G0 = b + 16
	return
a:
	return
q:
	Fn2384(m, l0, 9174781)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = 2
	goto b
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l4 != 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = m.G0
	d = aP - 96
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ <= 0 {
		goto u
	}
	J = B
v:
	m.G0 = d + 96
	if l3 != 0 {
		goto w
	}
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an == 0 {
		K = J
		goto h
	}
	Fn9443(m, an)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	K = J
h:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[7])) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bn {
		goto y
	}
	o = base.F64_div(K, float64(1000))
	if base.F64_gt(o, float64(2.147483647e+09))|base.F64_lt(o, float64(-2.147483648e+09)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(o)
	n = 4
	goto b
r:
	Fn9443(m, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto s
t:
	R = Fn25013(m, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25011(m, aC, R, aD, aE, l3, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l3 != 0 {
		goto A
	}
B:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa != 0 {
		goto C
	}
D:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[7])) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 0 {
		goto E
	}
	Fn2384(m, l0, 8926938)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = 2
	goto b
A:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = 0
	aG = m.G0
	j = aG - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	if f < U {
		C = f
		goto i
	}
	if T < f {
		C = f
		goto i
	}
	x = 0
	if f == x {
		q = x
		goto e
	}
	if T <= f {
		q = f
		goto e
	}
	V = S + f<<1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	if aH&64512 != 55296 {
		q = f
		goto e
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	q = f - base.B2i32(aI&64512 == 56320)
e:
	Fn26980(m, x, x, j+12, S, q, j+8)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < X {
		goto F
	}
	Y = W
G:
	if X != 15 {
		goto H
	}
	Z = W
I:
	C = Z
i:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	goto B
F:
	Y = q
	goto G
H:
	Z = Y
	goto I
C:
	Fn9443(m, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto D
E:
	bp = Fn24989(m, R, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	K = bp
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	e = d + 32
	D = base.B2i32(i == -1)
	aR = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	y = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if y == 0 {
		goto J
	}
	if i < -1 {
		goto f
	}
	if base.B2i32(D == 0)&base.B2i32(i == -1) != 0 {
		goto f
	}
	if D == 0 {
		goto j
	}
	if i == -1 {
		goto j
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(y+i<<1))))
	if aT != 0 {
		goto f
	}
	l = i
	z = 8
k:
	if l <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	ab = z | -32
L:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l + base.B2i32(D != 0)
l:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 23990908
	if l3 != 0 {
		goto M
	}
	ac = 0
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	ad = 16
	r = d + ad
	aZ = m.G0
	s = aZ - ad
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, uint32(w)+76))
	if E == 0 {
		I = B
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	h = m.T0[a1].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if h == 0 {
		I = B
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	base.MemoryFill(m, h+4, int32(0), int32(120))
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+124)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+140)))
	a5 = a4 & 240
	*(*uint8)(unsafe.Add(a, uint32(h)+140)) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32))(m, w, e, h, r)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if F == a9 {
		H = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	bq = Fn22885(m, h, s+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bb <= 0 {
		H = bq
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	H = float64(0)
n:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.T0[bd].(func(*base.Module, int32))(m, h)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	I = H
m:
	m.G0 = s + 16
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ae == -1 {
		goto O
	}
	if l3 != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
o:
	bg = Fn26714(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	J = I
	goto v
J:
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aS)
	goto l
j:
	if i != -1 {
		l = i
		z = 8
		goto k
	}
	aV = Fn26959(m, y)
	a = m.M
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	l = aV
	z = aW
	goto k
f:
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aU)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto l
K:
	ab = z&31 | l<<5
	goto L
M:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	ac = aY
	goto N
O:
	if l3 == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bf
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	goto Q
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = 0
	bi = m.G0
	k = bi - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	if g < ah {
		G = g
		goto p
	}
	if ag < g {
		G = g
		goto p
	}
	A = 0
	if g == A {
		t = A
		goto g
	}
	if ag <= g {
		t = g
		goto g
	}
	ai = af + g<<1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ai-2))))
	if bj&64512 != 55296 {
		t = g
		goto g
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	t = g - base.B2i32(bk&64512 == 56320)
g:
	Fn26980(m, A, A, k+12, af, t, k+8)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < ak {
		goto R
	}
	al = aj
S:
	if ak != 15 {
		goto T
	}
	am = aj
U:
	G = am
p:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	goto x
R:
	al = t
	goto S
T:
	am = al
	goto U
y:
	Fn2384(m, l0, 8926962)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	n = 2
	goto b
z:
	if base.F64_lt(o, float64(0)) != 0 {
		goto V
	}
	ao = base.F64_floor(o)
W:
	*(*float64)(unsafe.Add(a, uint32(l5))) = ao
	n = 5
	goto b
V:
	ao = base.F64_ceil(o)
	goto W
}
func Fn2937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, O, b, n, t, P, o, Q, R, u, S, T, p, U, V, v int32
	var W, X, w, x, y, z, A, B, Y, Z, aa, ab, ac, C, D, f int32
	var ad, ae, E, af, j, g, ag, ah, F, ai, aj, q, k, ak, al, G int32
	var am, an, r, s, ao, c, d, ap, aq, ar, h, as, at, i, au, H int32
	var I, J, K, av, aw, ax, e, ay, L int32
	var N int64
	_, _ = ab, am
	l = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 512
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto i
	}
	if n == 1 {
		goto b
	}
	o = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto j
	}
	u = 2
	S = Fn9553(m, o, b+4, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		w = o
		x = u
		goto k
	}
l:
	if n != 3 {
		goto b
	}
	p = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U == 4 {
		goto m
	}
	v = 3
	W = Fn9553(m, p, b, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	w = p
	x = v
k:
	y = 9
	z = w
	A = x
n:
	B = 0
	Fn9530(m, y, A, B, B, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = Fn2915(m, b+8, l0+48, aa, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C&4194816 != 4194304 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto p
	}
	k = j
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(k) <= 11 {
		goto r
	}
	G = 8590163
s:
	am = Fn9987(m, ak, G, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
i:
	t = 1
	Fn9529(m, t, 3)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		y = t
		z = l
		A = l
		goto n
	}
a:
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	e = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay&64 != 0 {
		goto u
	}
	L = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto d
o:
	N = 0
	*(*int64)(unsafe.Add(a, _consts[9])) = N
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[10])) = D
	*(*int64)(unsafe.Add(a, _consts[11])) = N
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	if C&512 != 0 {
		goto e
	}
	if D == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&64 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto f
	}
	Fn9443(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		q = j
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		q = j
		goto g
	}
	Fn9443(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = aj
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = q
	goto q
r:
	al = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[13])))
	G = al
	goto s
t:
	s = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+ao)+16)) = uint8(s)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == s {
		e = s
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ap) <= uint32(d) {
		goto w
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 1 {
		goto h
	}
	h = Fn9495(m, c, 1, d, 24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = at & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = h
	goto c
w:
	e = c
	goto c
h:
	i = Fn9490(m, d&-8+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(H) {
		goto x
	}
	I = H
y:
	J = I + 1
	if J != 0 {
		goto z
	}
A:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = i
	goto c
x:
	I = d
	goto y
z:
	K = 16
	base.MemoryCopy(m, i+K, c+K, J)
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw - 1
	goto C
u:
	L = 6
	goto v
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, q, b, y, c, z, A, B, C, r, g, s, D, j, Z, E int32
	var t, k, F, aa, ab, ac, ad, G, H, I, d, J, K, u, v, L int32
	var l, ae, N, w, af, O, ag, ah, ai, P, Q, R, aj, ak, al, am int32
	var e, h, an, n, ao, f, S, T, U, i, ap, V, aq, W, o, ar int32
	var as, p, X, Y, at, au int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	q = x
	b = l1
g:
	if q != 21045232 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = b - l1
	if uint32(C) < uint32(r+g) {
		goto j
	}
	t = r
k:
	if g != 0 {
		goto l
	}
m:
	k = g + t
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	F = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if F != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2591
	return b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	O = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if ag == 1 {
		goto p
	}
	if O&255 == 59 {
		e = k
		goto b
	}
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, ak, b, 28)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = am
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = h + an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = h + ao ^ -1 + e
	if f == 0 {
		p = n
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	T = e - n
	if uint32(S) < uint32(n+T+f) {
		goto r
	}
	W = e
	o = n
s:
	if f == 0 {
		p = o
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+7)))
	base.MemoryCopy(m, o+as, W-f, f)
	p = o
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+7)))
	if Y != 0 {
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+7)))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = au + (p + f)
d:
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(K) < uint32(u+d) {
		goto v
	}
	w = u
w:
	if d != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w + d
	return J
f:
	I = x
	d = l2 - l1
	J = l1
	goto e
z:
	I = G
	d = l2 - l1
	J = l2
	goto e
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aa != 0 {
		goto B
	}
C:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	G = ad*14 + 21045232
	H = b + 1
	if H != l2 {
		q = G
		b = H
		goto g
	}
	goto z
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = q
D:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if z == y {
		goto A
	}
	if uint32(z) < uint32(y) {
		goto E
	}
	A = 8
F:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+A))))
	if B != 0 {
		c = B*14 + 21045232
		goto D
	}
	goto i
E:
	A = 10
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = g + C - s + 4096
	j = Fn3535(m, s, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	if j == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = j + D
	E = j + (r - s)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E
	t = E
	goto k
a:
	return 0
l:
	base.MemoryCopy(m, t, l1, g)
	goto m
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ab + (b - l1) - ac
	goto C
v:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = K + d - v + 4096
	l = Fn3535(m, v, L)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	if l == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l + L
	N = l + (u - v)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = N
	w = N
	goto w
x:
	base.MemoryCopy(m, w, l1, d)
	goto y
p:
	if O&255 == 59 {
		e = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	P = ah + ai + 1
	if uint32(P) < uint32(k) {
		goto H
	}
	Q = b
I:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R == 61 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[14])))
	if aj == 255 {
		goto q
	}
	goto d
H:
	Q = P
	goto I
r:
	U = T - h + S + 4096
	i = Fn3535(m, h, U)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + U
		V = i + (e - h)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = V
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		W = V
		o = i + aq
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
t:
	base.MemoryCopy(m, p, X+1, Y)
	goto u
}
func Fn4346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, B, c, k, C, l, D, E, b, h, F, G, n, H, I, o int32
	var p, q, r, J, K, L, N, s, d, O, t, P, Q, R, i, S int32
	var T, U, V, u, W, v, X, Y, Z, aa, e, f, ab, w, ac, ad int32
	var ae, af, g, ag, ah, ai, aj, x, ak, y, al, am, an, ao, ap, aq int32
	var z, ar, A, as, at, au, av, aw, ax int32
	_ = an
	j = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	k = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != k {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(E-8)))
	h = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 4 {
		goto g
	}
	n = 1
	H = Fn9553(m, h, c+12, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto c
	}
	o = 9
	p = h
	q = n
h:
	r = 0
	Fn9530(m, o, q, r, r, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	K = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(K)
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch u - 3 {
	case 0:
		goto l
	default:
	case 5:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 16:
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if A == 0 {
		goto t
	}
	at = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, b, u, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	switch at + 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto a
	}
f:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		o = k
		p = j
		q = j
		goto h
	}
b:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto c
i:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == s {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&-1008 != 0 {
		goto d
	}
	Fn11215(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto j
w:
	Fn11600(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto d
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 16
	Fn11878(m, 0, 8895041, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aq&32 != 0 {
		goto x
	}
	z = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto a
s:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	goto a
p:
	ad = Fn11261(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 == 0 {
		goto z
	}
A:
	Fn9596(m, l1, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aj == 0 {
		goto a
	}
	x = b + 72
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if ak != 0 {
		goto B
	}
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = Fn11308(m, am, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = Fn9490(m, e&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	w = f + 16
	if e != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(ac)
	goto a
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto a
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto a
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto F
	}
	v = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto a
F:
	v = 3
	goto G
D:
	base.MemoryCopy(m, w, aa, e)
	goto E
z:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	goto A
B:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
	goto C
x:
	z = 3
	goto y
t:
	Fn4331(m, b, 0, 9205610, 8542533)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
v:
	Fn4331(m, b, 0, 9205610, 8786275)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
u:
	av = Fn28015(m, b+32, 9211274)
	a = m.M
	if av != 0 {
		goto H
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
H:
	Fn4332(m, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, J, l, b, d, e, K, p, L, N, q, O, P, r, Q, f int32
	var g, R, s, S, T, t, U, V, u, W, h, i, X, v, Y, Z int32
	var w, aa, ab, ac, ad, x, ae, y, af, z, ag, A, ah, B, C, ai int32
	var D, aj, E, ak, F, al, am, an, n, j, k, ao, G, ap, H, aq int32
	var I, c int32
	o = 0
	J = m.G0
	l = J - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19:
		c = o
		goto c
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 14:
		goto i
	case 20:
		goto j
	case 21:
		goto k
	default:
	}
	switch l1 - 1000 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = o
	case 14:
		goto n
	}
c:
	m.G0 = l + 16
	return c
a:
	c = 1
	goto c
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aq&16 != 0 {
		goto o
	}
	I = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = I
	goto a
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+716))
	n = *(*int32)(unsafe.Add(a, uint32(an)+56))
	if n != 0 {
		goto q
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H
	c = H
	goto c
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&32 != 0 {
		goto r
	}
	F = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F
	goto a
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&8 != 0 {
		goto t
	}
	E = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E
	goto a
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai&4 != 0 {
		goto v
	}
	D = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D
	goto a
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	B = 1
	if ah&B != 0 {
		goto x
	}
	C = 536870912
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	c = B
	goto c
d:
	z = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ag&z != 0 {
		goto z
	}
	A = z
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A
	goto a
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+856))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+96))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, w, l+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto B
	}
	Fn4428(m, l0, 0, 8979563, 536)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = -1
	goto c
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+856))
	V = *(*int32)(unsafe.Add(a, uint32(U)+100))
	u = m.T0[V].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	h = Fn28022(m, u)
	a = m.M
	i = Fn9490(m, h&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	v = i + 16
	if h != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(v+h))) = uint8(Y)
	goto a
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+92))
	r = m.T0[P].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = Fn28022(m, r)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = g + 16
	if f != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(s+f))) = uint8(S)
	goto a
f:
	d = Fn28022(m, 9211873)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(p+d))) = uint8(L)
	goto a
b:
	return 0
G:
	base.MemoryCopy(m, p, int32(9211873), d)
	goto H
E:
	base.MemoryCopy(m, s, r, f)
	goto F
C:
	base.MemoryCopy(m, v, u, h)
	goto D
B:
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ae&64 != 0 {
		goto I
	}
	y = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	goto a
I:
	y = 6
	goto J
z:
	A = 3
	goto A
x:
	C = 1073741824
	goto y
v:
	D = 3
	goto w
t:
	E = 3
	goto u
r:
	F = 3
	goto s
q:
	j = Fn28022(m, n)
	a = m.M
	k = Fn9490(m, j&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	G = k + 16
	if j != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(j+G))) = uint8(ap)
	goto a
K:
	base.MemoryCopy(m, G, n, j)
	goto L
o:
	I = 3
	goto p
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, x, b, e, j, y, z, A, B, C, D, E, F, k, G, H int32
	var I, J, l, K, L, N, c, O, P, n, Q, R, S, T, U, o int32
	var V, W, p, q, X, Y, g, Z, aa, ab, ac, ad, d, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, f, at, au, av int32
	var aw, r, ax, s, t, ay, az, aA, aB, aC, u, aD, aE, v, aF, w int32
	var aG, h int32
	_, _ = K, ao
	i = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	j = -1
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == i {
		h = j
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z <= l1 {
		h = j
		goto e
	}
	A = Fn11261(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+l1<<2)))
	Fn9577(m, l2, 8891370, 9, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = Fn27183(m, F, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9577(m, l2, 8891354, 15, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	K = Fn11852(m, b+28, l, 8953391, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn27164(m, J, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ad+l1<<2)))
	if d <= 699 {
		goto i
	}
	if d <= 1081 {
		goto j
	}
	if d == 1082 {
		goto k
	}
	if d != 1114 {
		goto d
	}
	Fn9582(m, l2, 8809326, 11, 8628037)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	u = 2
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+l1<<(uint(u)%32))))
	v = aE - 16
	if uint32(v) <= 10 {
		goto l
	}
	w = u
m:
	Fn9577(m, l2, 8809039, 8, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = 1
e:
	m.G0 = b + 32
	return h
a:
	return 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	V = Fn27190(m, c, o, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 1 {
		goto o
	}
p:
	Fn27143(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
g:
	if c == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = P
r:
	if n == 2 {
		goto n
	}
	Fn27143(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
q:
	n = 7
	goto r
s:
	g = Fn9499(m, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn27143(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	Fn9582(m, l2, 8838654, 5, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
o:
	p = 0
	q = Fn27188(m, c, p, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if q != 0 {
		goto s
	}
	goto p
t:
	Fn9582(m, l2, 8809326, 11, 8621527)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ao = Fn11852(m, b+24, 0, 8430630, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn27164(m, ar, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9443(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if f == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	r = aw
v:
	if r != 2 {
		goto f
	}
	if f == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	s = ax
x:
	if s != 1 {
		goto f
	}
	t = 0
	ay = Fn27188(m, f, t, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn9582(m, l2, 8809326, 11, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	Fn27143(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
y:
	if d == 1043 {
		goto t
	}
	goto d
k:
	Fn9582(m, l2, 8809326, 11, 8794020)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
z:
	Fn9582(m, l2, 8809326, 11, 8436128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
A:
	Fn9582(m, l2, 8809326, 11, 9161962)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
B:
	Fn9582(m, l2, 8809326, 11, 9178727)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
C:
	Fn9582(m, l2, 8809326, 11, 9178678)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
D:
	Fn9582(m, l2, 8809326, 11, 9190109)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
E:
	Fn9582(m, l2, 8809326, 11, 9161926)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
F:
	Fn9582(m, l2, 8809326, 11, 9005149)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
G:
	Fn9582(m, l2, 8809326, 11, 8705109)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
i:
	switch d - 16 {
	case 0:
		goto G
	case 1:
		goto F
	default:
		goto d
	case 4:
		goto E
	case 5:
		goto D
	case 7:
		goto C
	case 9:
		goto z
	}
j:
	switch d - 700 {
	case 0:
		goto B
	case 1:
		goto A
	default:
		goto y
	}
u:
	r = 7
	goto v
w:
	s = 0
	goto x
l:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))))
	w = aF
	goto m
}
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, v, b, n, O, P, j, Q, R, S, w, x, T, y, z, U int32
	var V, W, X, Y, Z, A, k, B, o, aa, c, ab, C, ac, p, ad int32
	var ae, d, e, q, D, E, af, r, ag, F, s, ah, ai, aj, ak, al int32
	var am, an, ao, ap, G, H, aq, ar, as, at, I, l, t, au, f, av int32
	var J, aw, u, ax, ay, g, K, az, aA, aB, aC, aD, aE, L, aF, aG int32
	var h, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, i int64
	_, _, _ = ar, aC, aD
	N = m.G0
	v = 16
	b = N - v
	m.G0 = b
	n = l1 + v
	*(*int32)(unsafe.Add(a, _consts[18])) = n
	if l5 != 1 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O == 0 {
		goto b
	}
	P = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(P)
	j = Fn9499(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(R)
	Fn11515(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 1
	*(*int32)(unsafe.Add(a, _consts[20])) = w
	x = 25637252
	T = Fn11258(m, x, 9189791, 3)
	a = m.M
	y = 0
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(base.B2i32(T != y))
	z = 4
	U = Fn11258(m, x, 8993153, z)
	a = m.M
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(base.B2i32(U != y))
	Fn11260(m, 25547688, z, 3680, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn11260(m, 25547644, 4, 0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11260(m, 25547364, 4, 3680, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn11260(m, 25547412, 4, 0, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 257
	*(*uint16)(unsafe.Add(a, _consts[23])) = uint16(Z)
	A = b + 10
	k = b + 12
	if j != 0 {
		o = j
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B != 0 {
		o = B
		goto e
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
g:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(K)
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(K)
	Fn11320(m, 25547688)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn11320(m, 25547644)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[26])) = aB
	aH = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, _consts[28])) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, _consts[30])) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, _consts[32])) = aJ
	aC = 25547372
	aK = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, _consts[34])) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[36])) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, _consts[38])) = aM
	aD = 25547420
	aN = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[40])) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[42])) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[44])) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, _consts[46])) = aQ
	aE = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[48])) = aE
	L = 8
	*(*int32)(unsafe.Add(a, _consts[39])) = L
	*(*int32)(unsafe.Add(a, _consts[33])) = L
	Fn11324(m, 25638472)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	i = 0
	*(*int64)(unsafe.Add(a, _consts[50])) = i
	*(*int64)(unsafe.Add(a, _consts[51])) = i
	*(*int64)(unsafe.Add(a, _consts[52])) = i
	*(*int64)(unsafe.Add(a, _consts[53])) = i
	*(*int64)(unsafe.Add(a, _consts[54])) = i
	Fn9443(m, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return 0
a:
	return 0
e:
	aa = Fn28029(m, o, A)
	a = m.M
	c = aa + o
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto h
	}
	ac = Fn28017(m, c, A)
	a = m.M
	p = ac + c
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ad != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	d = c
	goto c
h:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	d = C
	goto c
i:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
	d = c
	goto c
f:
	e = d
	q = 0
j:
	D = 58
	E = Fn28014(m, e, D)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if af == D {
		goto k
	}
	r = 0
l:
	if r != 0 {
		goto m
	}
	ag = Fn28022(m, e)
	a = m.M
	F = ag
n:
	s = 0
	ah = Fn4815(m, e, F, s, s, b+4, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+224)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(H)+180))
	ar = Fn9235(m, aq, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+180)) = 0
	I = b + 10
	l = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		goto p
	}
	g = 0
d:
	if g != 0 {
		e = g
		q = q + 1
		goto j
	}
	goto g
k:
	r = E
	goto l
m:
	F = r - e
	goto n
o:
	aj = 0
	*(*uint16)(unsafe.Add(a, _consts[23])) = uint16(aj)
	Fn9443(m, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11320(m, 25547364)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	Fn11320(m, 25547412)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 8
	Fn11320(m, 25547688)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn11320(m, 25547644)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn11324(m, 25638472)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = G
	h = 0
	*(*int64)(unsafe.Add(a, _consts[50])) = h
	*(*int64)(unsafe.Add(a, _consts[51])) = h
	*(*int64)(unsafe.Add(a, _consts[52])) = h
	*(*int64)(unsafe.Add(a, _consts[53])) = h
	*(*int64)(unsafe.Add(a, _consts[54])) = h
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(G)
	goto b
p:
	au = Fn28029(m, t, I)
	a = m.M
	f = au + t
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if av == 0 {
		goto q
	}
	aw = Fn28017(m, f, I)
	a = m.M
	u = aw + f
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ax != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	g = f
	goto d
q:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	g = J
	goto d
r:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	g = f
	goto d
}
func Fn5391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, c, b, ad, x, ae, l, af, ag, y, z, ah, A, n, ai, B int32
	var aj, o, ak, C, al, p, am, D, an, q, ao, ap, E, F, aq, G int32
	var H, I, J, K, L, ar, as, N, O, at, au, av, aw, P, ax, ay int32
	var Q, az, r, R, S, T, d, aA, aB, aC, aD, aE, aF, aG, U, aH int32
	var V, aI, W, aJ, aK, aL, X, aM, aN, aO, aP, aQ, s, t, Y, Z int32
	var f, g, h, i, aR, j int32
	var e int64
	var aS, u, aa, aT, v, ab, aU, w, ac float64
	k = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	ad = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ad)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-7) <= 4294967293 {
		goto i
	}
	l = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto j
	}
	y = 1
	z = Fn9547(m, l, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z == 0 {
		Y = l
		Z = y
		goto g
	}
	A = z
k:
	n = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 5 {
		goto l
	}
	B = 2
	u = Fn9556(m, n, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if base.F64_ne(u, u) != 0 {
		s = n
		t = B
		goto d
	}
	aa = u
m:
	o = l0 + 80
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak == 5 {
		goto n
	}
	C = 3
	v = Fn9556(m, o, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if base.F64_ne(v, v) != 0 {
		s = o
		t = C
		goto d
	}
	ab = v
o:
	p = l0 + 96
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if am == 5 {
		goto p
	}
	D = 4
	w = Fn9556(m, p, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if base.F64_ne(w, w) != 0 {
		s = p
		t = D
		goto d
	}
	ac = w
q:
	q = l0 + 112
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ao == 6 {
		goto r
	}
	E = 5
	F = Fn9547(m, q, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if F == 0 {
		Y = q
		Z = E
		goto g
	}
	G = F
s:
	H = 5
	if x == H {
		goto e
	}
	I = l0 + 128
	J = 7
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if K != J {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if L == 0 {
		goto e
	}
	ar = Fn5392(m, L, c+-48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		j = -1
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != 0 {
		goto u
	}
	O = 0
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	P = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ay != 0 {
		goto w
	}
	Q = P
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = base.B2i32(N != 0)
	S = O
	T = at + (au + av) + base.B2i32(aw != P) + Q + 5
	d = az
y:
	aA = Fn28022(m, l2)
	a = m.M
	Fn5445(m, c+-16, S+T, l2, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn5486(m, c+-16, A, l1, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn5480(m, c+-16, aa)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn5480(m, c+-16, ab)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn5480(m, c+-16, ac)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn5484(m, c+-16, G)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l5 != 0 {
		goto z
	}
	U = 0
A:
	Fn5390(m, l1, c+-16, U, c+-48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V&64 != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
	if V&128 != 0 {
		goto B
	}
	Fn9443(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	if base.B2i32(l5 == 0)|(R^1) != 0 {
		goto h
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if aK == aL {
		goto h
	}
	X = 0
	Fn8929(m, X, 2, 8454653, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9443(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = -1
f:
	m.G0 = b - -64
	return j
c:
	Fn9530(m, i, h, 0, g, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = -1
	goto f
i:
	Fn9529(m, 5, 6)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		f = k
		g = 0
		h = k
		i = 1
		goto c
	}
a:
	return 0
g:
	f = Y
	g = 4
	h = Z
	i = 9
	goto c
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	A = ag
	goto k
d:
	f = s
	g = 20
	h = t
	i = 9
	goto c
l:
	aS = *(*float64)(unsafe.Add(a, uint32(n)))
	aa = aS
	goto m
n:
	aT = *(*float64)(unsafe.Add(a, uint32(o)))
	ab = aT
	goto o
p:
	aU = *(*float64)(unsafe.Add(a, uint32(p)))
	ac = aU
	goto q
r:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	G = ap
	goto s
e:
	r = 0
	R = r
	S = r
	T = H
	d = r
	goto y
t:
	if K == 1 {
		goto e
	}
	f = I
	g = J
	h = 6
	i = 9
	goto c
u:
	O = 2
	goto v
w:
	Q = ax | 2
	goto x
z:
	U = c + -50
	goto A
B:
	Fn28045(m, d)
	a = m.M
	goto b
h:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aQ
	j = 0
	goto f
}
func Fn6267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, al, e, A, am, an, B, ao, ap, aq, k, ar, as int32
	var at, au, r, C, D, av, l, E, aw, s, ax, F, ay, az, G, H int32
	var g, aA, aB, aC, aD, c, aE, n, aF, o, I, J, aG, aH, aI, p int32
	var aJ, aK, aL, K, t, L, N, aM, O, P, aN, aO, aP, Q, d, R int32
	var aQ, aR, S, u, aS, aT, f, aU, T, h, aV, i, aW, aX, aY, aZ int32
	var U, a0, V, a1, W, a2, X, a3, j, Y, a4, a5, a6, a7, Z, aa int32
	var a8, q, ab, a9, v, ba, bb, ac, w, x, ad, bc, ae, bd, af, ag int32
	var y, ah, be, bf, z, bg, bh, bi, bj, bk int32
	var bl int64
	_ = a5
	ai = m.G0
	b = ai - 80
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(al-16)))
	if e == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = Fn10044(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+304))
	C = 9
	if r == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+16))
	l = av
	E = D << 4
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if aw == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ax != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ay != C {
		goto f
	}
	az = Fn28009(m, F+16, 8786714, C)
	a = m.M
	if az == 0 {
		g = s
		goto q
	}
f:
	G = 16
	H = E - G
	if H != 0 {
		l = l + G
		E = H
		goto p
	}
i:
	g = 0
q:
	if g == 0 {
		goto r
	}
	aD = m.G0
	c = aD - 32
	m.G0 = c
	aE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aE == 0 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	aF = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	o = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	if n&65280 == 0 {
		p = n
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if I&15 != 8 {
		goto t
	}
	J = 0
u:
	if J == 0 {
		goto v
	}
	Fn11809(m, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	p = aI
j:
	if p&255 == 11 {
		goto w
	}
	K = p
x:
	if K&255 != 4 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(S) < 256 {
		f = S
		goto d
	}
	u = 0
	Fn11878(m, u, 8931920, u)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = u
d:
	m.G0 = c + 32
	aU = *(*int32)(unsafe.Add(a, _consts[55]))
	if aU != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T&f == 0 {
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Y != 0 {
		goto A
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a7 != 2 {
		z = j
		goto g
	}
	if f&128 != 0 {
		z = j
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aa != 0 {
		goto B
	}
k:
	y = 0
l:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		z = ah
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	Fn11878(m, 0, 8909678, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
m:
	Fn9528(m)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	return
n:
	A = *(*int32)(unsafe.Add(a, _consts[55]))
	if A != 0 {
		goto C
	}
D:
	B = 0
	Fn11878(m, B, 8491231, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
C:
	am = *(*int32)(unsafe.Add(a, uint32(A)+16))
	an = *(*int32)(unsafe.Add(a, _consts[56]))
	if am == an {
		goto b
	}
	goto D
o:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	Fn11878(m, 0, 8881791, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	Fn11878(m, 0, 8786360, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	f = 127
	goto d
t:
	J = I & 128
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG + 1
	p = n
	goto j
E:
	Fn11805(m, c+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = 0
	goto d
w:
	aJ = Fn10035(m, c+16, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto E
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	K = aL
	goto x
y:
	t = c + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if L == 10 {
		goto F
	}
	O = t
	P = L
G:
	switch P&255 - 2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	case 8, 9, 13, 15:
		goto P
	case 10:
		goto Q
	case 11:
		goto R
	case 12:
		goto S
	case 14:
		goto T
	case 16:
		goto U
	case 17:
		goto V
	default:
		Q = 8710982
	}
W:
	d = Q
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	R = 0
	Fn11878(m, R, 8679204, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn11805(m, c+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = R
	goto d
U:
	Q = 8705109
	goto W
I:
	d = 8780740
	goto c
H:
	d = 8800673
	goto c
P:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	d = 8493992
	goto c
T:
	d = 8896023
	goto c
S:
	d = 8891287
	goto c
M:
	d = 8414685
	goto c
R:
	d = 8839066
	goto c
Q:
	d = 8839331
	goto c
O:
	d = 8869551
	goto c
L:
	d = 8758555
	goto c
K:
	d = 8494133
	goto c
J:
	d = 8459864
	goto c
N:
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	d = aP + 16
	goto c
F:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	P = aM
	goto G
z:
	h = Fn9726(m, T)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	i = Fn9726(m, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	Fn11878(m, 0, 9245773, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	V = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto h
	}
	if U&128 != 0 {
		goto X
	}
	Fn9443(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if W&64 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	X = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto b
	}
	if W&128 != 0 {
		goto Y
	}
	Fn9443(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
X:
	Fn28045(m, h)
	a = m.M
	goto h
Y:
	Fn28045(m, i)
	a = m.M
	goto b
A:
	a4 = *(*int32)(unsafe.Add(a, _consts[57]))
	a5 = Fn9987(m, a4, Y+16, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
g:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = Fn9725(m, b - -64, k, z, bg, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bl
	goto b
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	q = a8
	ab = aa << 4
Z:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if a9 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v == j {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ba != bb {
		goto e
	}
	ac = 1
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w == x {
		y = ac
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ad != bc {
		goto e
	}
	ae = 16
	bd = Fn28009(m, w+ae, x+ae, ad)
	a = m.M
	if bd == 0 {
		y = ac
		goto l
	}
e:
	af = 16
	ag = ab - af
	if ag != 0 {
		q = q + af
		ab = ag
		goto Z
	}
	goto k
	goto k
}
func Fn6532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, ab, i, ac, ad int32
	var ae, e, af, o, u, ag, y, z, ah, c, ai, aj, ak, j, f, al int32
	var p, am, an, ao, A, ap, aq, ar, as, at, au, av, aw, k, g, ax int32
	var q, ay, az, aA, B, C, aB, d, r, aC, aD, D, aE, aF, E, aG int32
	var aH, aI, F, aJ, aK, aL, G, aM, aN, H, aO, aP, aQ, aR, aS, I int32
	var aT, l, h, aU, s, aV, aW, aX, J, K, aY, v, w, L, aZ, a0 int32
	var a1, a2, a3, N, a4 int32
	var x, t, n, O, P int64
	_, _ = ad, a2
	Q = m.G0
	b = Q - 80
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	S = Fn9565(m, R, 8509700, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 12 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 32 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 4294967271 <= uint32(i) {
		goto g
	}
	if uint32(i) <= 15 {
		goto h
	}
	e = Fn9490(m, i&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if 16 <= uint64(t) {
		goto i
	}
	w = -1
j:
	L = b + 56
	if L != 0 {
		goto k
	}
l:
	if w != 0 {
		goto m
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if uint64(base.I64_extend_i32_u(i)) < uint64(P) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	N = base.I32_wrap_i64(P)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(N+o))) = uint8(a4)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn6481(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
e:
	X = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9541(m, X, 3, 8750259, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	aa = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9541(m, aa, 4, 8747823, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	ac = *(*int32)(unsafe.Add(a, _consts[58]))
	ad = Fn9987(m, ac, 8424513, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	n = t - 16
	ah = m.G0
	c = ah - 352
	m.G0 = c
	Fn27517(m, c+32, y, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn27454(m, c+96, c+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = m.G0
	j = ak - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c + 32
	f = 0
o:
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(al+f))) = uint8(p)
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(am+f+1))) = uint8(p)
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(an+f+2))) = uint8(p)
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+f+3))) = uint8(p)
	A = f + 4
	if 64 != A {
		f = A
		goto o
	}
	Fn27455(m, c+96, ag, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn27455(m, c+96, 24419104, (0-x)&15)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn27455(m, c+96, u, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn27455(m, c+96, 24419104, (0-n)&15)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	Fn27455(m, c+96, c+24, 8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	Fn27455(m, c+96, c+24, 8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn27456(m, c+96, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = m.G0
	k = aw - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c + 96
	g = 0
p:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+g))) = uint8(q)
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ay+g+1))) = uint8(q)
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(az+g+2))) = uint8(q)
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aA+g+3))) = uint8(q)
	B = g + 4
	if 256 != B {
		g = B
		goto p
	}
	C = 0
	aB = m.G0
	d = aB - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + base.I32_wrap_i64(t) - 16
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	r = C
q:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = aD + r
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = aF + r
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aH = aC | (aE ^ aG)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	F = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+F))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	aL = aI | (aJ ^ aK)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aL)
	G = r + 2
	if G != 16 {
		r = G
		goto q
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	H = 1
	aO = aN - H
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aR = int32(uint32(aP)>>2) ^ int32(uint32(aQ)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aR)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	I = aS - H
	aT = m.G0
	l = aT - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	h = 0
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+h))) = uint8(s)
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aV+h+1))) = uint8(s)
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aW+h+2))) = uint8(s)
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aX+h+3))) = uint8(s)
	J = h + 4
	if 16 != J {
		h = J
		goto r
	}
	if o == 0 {
		v = I
		goto c
	}
	if I != 0 {
		goto s
	}
	Fn27519(m, o, u, n, y, 1, z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
c:
	m.G0 = c + 352
	w = v
	goto j
s:
	K = base.I32_wrap_i64(n)
	if K != 0 {
		goto t
	}
u:
	v = -1
	goto c
t:
	base.MemoryFill(m, o, int32(0), K)
	goto u
k:
	if w != 0 {
		goto v
	}
	O = t - 16
w:
	*(*int64)(unsafe.Add(a, uint32(L))) = O
	goto l
v:
	O = 0
	goto w
m:
	Fn9443(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9443(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[58]))
	a2 = Fn9987(m, a1, 8424513, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, c, v, w, x, y, z, n, A, d, B, C, D, E, i int32
	var F, G, H, I, J, j, o, K, f, k, p, L, N, O, q, e int32
	var P, Q, R, S, T, r, U, V, W, X, g, Y, Z, aa, ab, ac int32
	var ad, s, ae, t, h, af, ag, l, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax int32
	var ay int64
	_ = aw
	u = m.G0
	b = u - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	w = Fn9565(m, v, 8580701, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c-28))))
	if z != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	B = Fn8017(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if E != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 2
	i = Fn8022(m, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = Fn8023(m, i, b+36, d+G, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if J != 4 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = j - 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 59 {
		goto b
	}
	f = c - 56
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if k&16777216 != 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch q - 67 {
	case 0, 12:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto b
	default:
	}
	switch q - 97 {
	case 0, 17:
		goto e
	default:
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8018(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = at - au
	av = *(*int32)(unsafe.Add(a, _consts[60]))
	aw = Fn10008(m, av, 0, 8541133, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
g:
	n = 0
	Fn11878(m, n, 8905544, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
f:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ag != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2
	l = Fn8022(m, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = Fn8023(m, l, b+36, d+ai, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if al != 7 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9573(m, c, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8018(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
h:
	p = c - 32
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L&-16842752 | k&16842751
	Fn11805(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-48))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = O
	goto f
e:
	e = Fn8022(m, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = Fn8023(m, e, b+36, d+Q, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 1 < uint32((T-7)&255) {
		goto b
	}
	r = c - 32
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = U&-16842752 | k&65535
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if V == 7 {
		goto i
	}
	Fn6655(m, l0+16, f, e, 0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae != 59 {
		goto b
	}
	t = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	h = t
	goto f
i:
	Fn11805(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c-52))) = ay
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Y) < 2 {
		goto d
	}
	Z = Fn11286(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-48))) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ab&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac - 1
	goto d
}
func Fn7383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ae, b, r, x, af, l, ag, y, z, ah, A, ai, n, B, C int32
	var aj, D, E, o, s, ak, al, F, am, an, G, H, I, J, f, g int32
	var h, i, ao, j, ap, aq, ar, as, K, L, at, au, d, av, t, N int32
	var O, P, Q, aw, ax, ay, az, R, aA, aB, c, p, S, aC, T, U int32
	var e, V, q, aD, W, aE, X, aF, Y, aG, Z, aa, u, v, ab, aH int32
	var ac, aI, ad, w, aJ, aK, aL, aM int32
	k = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-4) <= 4294967292 {
		goto g
	}
	l = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 6 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != 0 {
		n = A
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, 12))
	D = ai
	E = 0
i:
	o = 0
	if r == 1 {
		j = o
		goto c
	}
	s = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 4 {
		goto j
	}
	F = 2
	am = Fn9553(m, s, b+12, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto f
	}
	f = 9
	g = s
	h = o
	i = F
d:
	Fn9530(m, f, i, 0, h, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if D == 0 {
		goto k
	}
	if j != 0 {
		goto l
	}
	K = 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 3 <= uint32(L) {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[61])))
	d = Fn9278(m, E+16, b+8, K, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if d < 0 {
		goto o
	}
	R = Fn11264(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	Fn11270(m, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto b
g:
	x = 1
	Fn9529(m, x, 3)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		f = x
		g = k
		h = k
		i = k
		goto d
	}
a:
	return
e:
	B = 16
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aj = Fn28022(m, n+B)
	a = m.M
	if C == aj {
		D = C
		E = n
		goto i
	}
	f = 9
	g = l
	h = B
	i = 1
	goto d
h:
	y = 1
	z = Fn9547(m, l, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z != 0 {
		n = z
		goto e
	}
	f = 9
	g = l
	h = 16
	i = y
	goto d
f:
	G = 3
	if r != G {
		j = o
		goto c
	}
	H = l0 + 80
	I = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == I {
		goto q
	}
	if J == 1 {
		j = o
		goto c
	}
	f = I
	g = H
	h = 15
	i = G
	goto d
j:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	goto f
q:
	j = H
	goto c
k:
	Fn9543(m, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	aq = *(*int32)(unsafe.Add(a, _consts[62]))
	ar = Fn11511(m, j, 8435396, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = ar
	goto m
n:
	Fn9538(m, 2, 8505863, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
o:
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	N = *(*int32)(unsafe.Add(a, _consts[64]))
	if N == 0 {
		goto r
	}
	P = N
s:
	if uint32(t) <= 76 {
		goto t
	}
	Q = 0
u:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[65]))))
	ax = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ay = Fn27883(m, aw+24459168, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn8929(m, 0, 2, 8578226, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	O = 25711880
	*(*int32)(unsafe.Add(a, _consts[64])) = O
	P = O
	goto s
t:
	Q = t
	goto u
p:
	S = 4
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aC + p<<(uint(S)%32)
	U = 0
	if d != 1 {
		goto v
	}
	v = T
	ab = U
w:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(aH+ab<<2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aI&64 != 0 {
		goto x
	}
	ad = 262
y:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ad
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	w = p + d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK + (w - aJ)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
v:
	e = T
	V = U
	q = S
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aD+q-4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	aE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aE&64 != 0 {
		goto B
	}
	X = 262
C:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = X
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(aF+q)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = Y
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aG&64 != 0 {
		goto D
	}
	Z = 262
E:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = Z
	aa = e + 32
	u = V + 2
	if d&2147483646 != u {
		e = aa
		V = u
		q = q + 8
		goto A
	}
	if d&1 == 0 {
		goto z
	}
	v = aa
	ab = u
	goto w
B:
	X = 6
	goto C
D:
	Z = 6
	goto E
x:
	ad = 6
	goto y
}
func Fn7409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, ac, b, j, x, ad, p, ae, y, z, af, A, q, B, ag, ah int32
	var C, D, E, F, G, H, ai, c, I, r, J, k, s, K, aj, ak int32
	var al, am, t, L, N, O, an, ao, ap, P, Q, aq, l, n, u, R int32
	var ar, as, at, au, S, T, av, e, d, aw, ax, ay, U, az, aA, v int32
	var V, W, aB, aC, aD, aE, aF, aG, aH, aI, w, aJ, aK, X, aL, Y int32
	var aM, aN, aO, Z, aa, ab, f, g, h, i, aP int32
	_, _, _ = az, aD, aM
	o = 0
	ac = m.G0
	b = ac - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-6) <= 4294967290 {
		goto k
	}
	p = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A != 0 {
		q = A
		goto e
	}
	C = 0
m:
	D = 1
	if j == D {
		goto n
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 3 {
		c = D
		goto f
	}
	F = 2
	if E != F {
		goto o
	}
	c = 0
f:
	if uint32(j) < 3 {
		goto p
	}
	I = l0 + 80
	r = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == r {
		goto q
	}
	if J != 1 {
		goto r
	}
	k = 0
s:
	if j == 3 {
		l = k
		n = c
		goto c
	}
	s = l0 + 96
	K = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aj == K {
		goto t
	}
	al = Fn9553(m, s, b+12, 4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		Z = s
		aa = K
		ab = r
		goto g
	}
u:
	if j != 5 {
		l = k
		n = c
		goto c
	}
	t = l0 + 112
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if L != 4 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	Q = P
w:
	if 0 <= Q {
		u = k
		R = c
		goto h
	}
	Fn9538(m, 5, 9212670, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
b:
	Fn9530(m, i, g, 0, h, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
g:
	f = Z
	g = aa
	h = 0
	i = ab
	goto b
k:
	x = 1
	Fn9529(m, x, 5)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		Z = o
		aa = o
		ab = x
		goto g
	}
a:
	return
e:
	B = 16
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ah = Fn28022(m, q+B)
	a = m.M
	if ag == ah {
		C = q
		goto m
	}
	f = p
	g = 1
	h = B
	i = 9
	goto b
l:
	y = 1
	z = Fn9547(m, p, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if z != 0 {
		q = z
		goto e
	}
	f = p
	g = y
	h = 16
	i = 9
	goto b
h:
	Fn9213(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if u != 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, _consts[66]))
	if S != 0 {
		e = S
		goto i
	}
	T = Fn9271(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = T
	e = T
i:
	d = Fn9269(m, C+16, 8992232, R|8, 0, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 25493472 {
		goto z
	}
A:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto j
	}
	V = 0
	if v <= V {
		goto B
	}
	W = V
C:
	aB = Fn9253(m, d, v, W)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto j
	}
	aD = Fn9235(m, d, 3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn9214(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Fn8929(m, 0, 2, 8701618, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	u = l
	R = n
	goto h
n:
	l = o
	n = 0
	goto c
o:
	G = l0 - -64
	H = Fn9550(m, G, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H != 2 {
		c = base.B2i32(H != 0)
		goto f
	}
	f = G
	g = F
	h = 2
	i = 9
	goto b
p:
	l = 0
	n = c
	goto c
q:
	k = I
	goto s
r:
	f = I
	g = 3
	h = 15
	i = r
	goto b
t:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	goto u
v:
	N = 1
	if L == N {
		l = k
		n = c
		goto c
	}
	O = 5
	an = Fn9553(m, t, b+8, O)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		f = t
		g = O
		h = N
		i = r
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = ap
	goto w
x:
	as = *(*int32)(unsafe.Add(a, _consts[62]))
	at = Fn11511(m, u, 8435396, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
	goto i
y:
	Fn9214(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
z:
	U = 0
	az = Fn9243(m, d, 2, U, U)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto A
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = Fn9257(m, d, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if w != 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	Y = 6
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	aM = Fn9235(m, d, 3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn9214(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
B:
	W = 2
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if aK&64 != 0 {
		goto F
	}
	X = 262
G:
	Y = X
	goto E
F:
	X = 6
	goto G
}
func Fn7526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, S, b, T, U, r, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, s, ah, ai, aj, ak, al, am, an, ao, ap, aq, f, t, l int32
	var g, u, v, w, x, d, y, ar, z, A, B, C, h, D, as, E int32
	var F, G, H, i, I, at, n, J, K, j, o, L, au, av, aw, p int32
	var ax, ay, az, k, q, N, O, P, aA, aB, Q, R, aC, c int32
	_, _ = T, af
	e = 0
	S = m.G0
	b = S - 528
	m.G0 = b
	T = Fn9245(m, l0, 9351804, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(r)
	V = Fn9249(m, l0, b+16, 511, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto f
	}
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if 9 < uint32((X-48)&255) {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if 9 < uint32((Y-48)&255) {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if 9 < uint32((Z-48)&255) {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if aa == 32 {
		goto i
	}
c:
	ab = Fn9249(m, l0, b+16, 511, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		goto h
	}
f:
	af = Fn9245(m, l0, 9351811, 6)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(s)
	ah = Fn9249(m, l0, b+16, 511, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		c = e
		goto a
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if 9 < uint32((aj-48)&255) {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if 9 < uint32((ak-48)&255) {
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if 9 < uint32((al-48)&255) {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if am == 32 {
		goto k
	}
d:
	an = Fn9249(m, l0, b+16, 511, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		goto j
	}
	c = e
a:
	m.G0 = b + 528
	return c & 65535
b:
	return 0
e:
	c = 0
	goto a
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	c = R
	goto a
l:
	k = b + 16 | 5
	q = e
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	if N != 124 {
		goto n
	}
	O = q + 1
	if O == 3 {
		goto o
	}
	P = O
p:
	k = k + 1
	q = P
	goto m
i:
	ad = Fn28007(m, b+16, 0, 10)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 229 {
		goto l
	}
	goto f
k:
	ap = Fn28007(m, b+16, 0, 10)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 227 {
		c = e
		goto a
	}
	f = b + 16
q:
	t = f + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if l == 0 {
		goto r
	}
	if uint32((l-58)&255) < 246 {
		f = t
		goto q
	}
r:
	if l == 0 {
		c = e
		goto a
	}
	g = t
	u = 0
s:
	v = 1
	w = u + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if uint32((x-48)&255) < 10 {
		g = g + v
		u = w
		goto s
	}
	d = 0
	if x != 44 {
		c = d
		goto a
	}
	y = g + 3
	ar = 46
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ar)
	z = y
	A = w
t:
	B = 1
	C = A + B
	h = z + B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((D-48)&255) < 10 {
		z = h
		A = C
		goto t
	}
	if D != 44 {
		c = d
		goto a
	}
	as = 46
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	E = h
	F = C
u:
	G = 1
	H = F + G
	i = E + G
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((I-48)&255) < 10 {
		E = i
		F = H
		goto u
	}
	if I != 44 {
		c = d
		goto a
	}
	at = 46
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(at)
	n = i
	J = H
v:
	K = 1
	j = J + K
	o = n + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((L-48)&255) < 10 {
		n = o
		J = j
		goto v
	}
	if L != 44 {
		c = d
		goto a
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(au)
	if 16 < uint32(j) {
		c = d
		goto a
	}
	if j != 0 {
		goto w
	}
x:
	av = Fn28006(m, n+2, b+12, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		c = d
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax != 44 {
		c = d
		goto a
	}
	ay = Fn28006(m, p+1, b+12, 10)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	Q = l1
	R = ay + av<<8
	goto g
w:
	base.MemoryCopy(m, l1, f+4, j)
	goto x
o:
	aA = Fn28006(m, k, b+12, 10)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	Q = 0
	R = aA
	goto g
n:
	if N != 0 {
		P = q
		goto p
	}
	goto e
	goto e
}
func Fn7530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, A, b, c, B, C, D, q, E, F, G, H, I, J, K, L int32
	var i, N, O, r, P, s, Q, R, t, S, d, T, U, V, h, g int32
	var W, X, Y, u, v, w, Z, j, aa, ab, ac, ad, ae, af, ag, ah int32
	var k, ai, aj, ak, al, am, an, ao, ap, l, aq, ar, f, x, as, at int32
	var y, au, av, aw, o, ax, ay, az, n, aA, z, aB, p int32
	_, _, _ = C, aq, av
	e = 0
	A = m.G0
	b = A - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(e)
	c = Fn7525(m, l0, l1, l3, l5, b+588, b+584, b+580, b+576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto b
	}
	C = Fn9245(m, c, 9352173, 8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(q)
	E = Fn9249(m, c, b+48, 511, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = e
		goto b
	}
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if 9 < uint32((G-48)&255) {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if 9 < uint32((H-48)&255) {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if 9 < uint32((I-48)&255) {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if J == 32 {
		goto k
	}
c:
	K = Fn9249(m, c, b+48, 511, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	f = e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if x != 0 {
		goto l
	}
m:
	if c != 0 {
		goto n
	}
f:
	o = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ax == o {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	Fn9222(m, l0, l5, l3, 60, 8563819, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = o
g:
	m.G0 = b + 592
	return p
h:
	Fn8081(m, u)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = Fn9463(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	z = Fn9233(m, 22923452, n, 0, l2)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
		p = z
		goto g
	}
a:
	return 0
k:
	i = Fn28007(m, b+48, 0, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if uint32(i-300) < 4294967196 {
		f = i
		goto b
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(O)
	r = Fn7526(m, c, b+32, b+572)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r == 0 {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if s == 0 {
		goto o
	}
	t = s
p:
	S = m.G0
	d = S - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	T = Fn11852(m, d+12, 0, 8953569, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = 0
	g = Fn9281(m, V, T, 8, 2, h, h, h, h, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9443(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = d + 16
	if g == 0 {
		f = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+584))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if v != 0 {
		goto q
	}
	w = 9216739
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn9252(m, c, 9351330, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(j)
	aa = Fn9249(m, c, b+48, 511, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		l = j
		goto d
	}
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if 9 < uint32((ac-48)&255) {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if 9 < uint32((ad-48)&255) {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if 9 < uint32((ae-48)&255) {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if af == 32 {
		goto t
	}
e:
	ag = Fn9249(m, c, b+48, 511, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto s
	}
	l = j
d:
	aq = Fn9235(m, g, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = l
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+584))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = R + 16
	goto p
q:
	w = v + 16
	goto r
t:
	k = Fn28007(m, b+48, 0, 10)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if base.B2i32(k != 150)&base.B2i32(k != 125) != 0 {
		l = k
		goto d
	}
	Fn9270(m, g, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if ak == 0 {
		goto h
	}
	al = Fn9282(m, g, 57, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 <= al {
		goto u
	}
v:
	Fn9222(m, l0, l5, l3, 56, 8855105, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = k
	goto d
u:
	an = Fn9283(m, g, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 <= an {
		goto h
	}
	goto v
l:
	Fn8081(m, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
n:
	if l5 == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	if at == 0 {
		goto i
	}
	y = 0
	Fn9239(m, l5, 9, 2, b+48, f, y, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	av = Fn9235(m, c, 3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, D, E, i, F, h, j, k, G, H, I, l, J, s, n, t int32
	var o, u, v, p, e, f, K, L, N, O, P, Q, R, S, q, w int32
	var x, y, z, A, r, B, T, U, C, V, W, g, X, b, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, c int32
	var ak, al, am int64
	d = 4
	if uint32(l2) < 8 {
		c = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = m.T0[E].(func(*base.Module, int32, int32) int32)(m, D, 8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if i == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ak + 8
	h = 8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(h)%32)) ^ base.I32_rotr(j, h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = G
	switch k {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = k
		f = h
	}
k:
	if uint32(e) < uint32(f) {
		c = d
		goto b
	}
	if uint32(l2) < uint32(e) {
		c = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if K == 1635018093 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if L == 1836345712 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if N == 1634562153 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if O == 1701868393 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if P == 1769498992 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if Q == 1717924457 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if R == 1131967841 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if S != 1718511977 {
		goto l
	}
c:
	r = f | 4
	B = 1
m:
	if uint32(e) < uint32(r) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = e - r
	if l0 == 0 {
		goto n
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = U + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	if uint32(C) <= 4095 {
		goto f
	}
	return 3
b:
	return c
d:
	return 0
h:
	return 2
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	e = p
	f = v
	goto k
i:
	if l0 != 0 {
		c = d
		goto b
	}
	v = h
	p = l2
	goto g
j:
	if uint32(l2) < 16 {
		c = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.T0[I].(func(*base.Module, int32, int32) int32)(m, H, 8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if l == 0 {
		goto o
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = al + 8
	s = 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	t = 8
	if int32(uint32((n^base.I32_rotr(n, s))&-16711936)>>(uint(t)%32))^base.I32_rotr(n, t) != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = 8
	v = s
	p = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(u)%32)) ^ base.I32_rotr(o, u)
	goto g
o:
	return 2
p:
	return 3
l:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	w = 8
	x = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(w)%32)) ^ base.I32_rotr(q, w)
	y = 1768842853
	z = base.B2i32(uint32(y) < uint32(x)) - base.B2i32(uint32(x) < uint32(y))
	if z != 0 {
		goto q
	}
	A = f | 4
r:
	r = A
	B = base.B2i32(z == 0)
	goto m
q:
	A = f
	goto r
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 0
	if B == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = m.T0[W].(func(*base.Module, int32, int32) int32)(m, V, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	if g == 0 {
		c = 2
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = am + 4
	b = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = b
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = Y | (Z<<16 | aa<<8)
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(b == 0)&base.B2i32(ab == 1635018093) != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(ac == 1836345712)&base.B2i32(uint32(b) < 2) != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(ad == 1634562153)&base.B2i32(uint32(b) < 2) != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(b == 0)&base.B2i32(ae == 1701868393) != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(b == 0)&base.B2i32(af == 1769498992) != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(ag == 1717924457)&base.B2i32(uint32(b) < 2) != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(b == 0)&base.B2i32(ah == 1131967841) != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(ai == 1718511977)&base.B2i32(uint32(b) < 2) != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(aj == 1701211753)&base.B2i32(b&254 == 2) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1885956979
a:
	c = 0
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if T == 1887007846 {
		goto f
	}
	goto e
	goto e
}
func Fn7721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, aR, b, aS, Q, aT, v, aU, aV, R, S, aW, T, w, aX, aY int32
	var U, aZ, a0, x, a1, a2, V, a3, a4, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, a5, af, a6, a7, a8, a9, e, ba, c, y, ag, bb, bc, ah int32
	var o, ai, aj, z, ak, al, am, an, A, p, ao, ap, aq, B, q, ar int32
	var as, C, at, au, r, bd, av, f, aw, g, be, bf, bg, bh, s, ax int32
	var ay, az, D, aA, bi, E, t, h, bj, bk, i, bl, aB int32
	var bm, aC, k, d, aD, aE, l, aF float64
	var n, F, j, aG, aH, aI, aJ, G, aK, aL, aM, H, I, J, aN, aO int64
	var K, L, u, N, aP, O, aQ int64
	P = 0
	aR = m.G0
	b = aR - 32
	m.G0 = b
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aS != 3 {
		goto k
	}
	v = l0 + 48
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU == 6 {
		goto l
	}
	R = 1
	S = Fn9547(m, v, R)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if S != 0 {
		T = S
		goto e
	}
	Y = v
	Z = R
	aa = 4
m:
	ab = aa
	ac = Y
	ad = Z
	ae = 9
n:
	Fn9530(m, ae, ad, 0, ab, ac)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(af-37) <= 4294967260 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(a7-37) <= 4294967260 {
		goto p
	}
	Fn7713(m, T, af, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = m.G0
	c = ba - 1104
	m.G0 = c
	y = b + 16
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ag != 4 {
		goto q
	}
	if 4294967260 < uint32(e-37) {
		goto r
	}
g:
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	i = bc
d:
	m.G0 = c + 1104
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bl&64 != 0 {
		goto s
	}
	aB = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	goto b
k:
	Q = 3
	Fn9529(m, Q, Q)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		ab = 0
		ac = P
		ad = P
		ae = 1
		goto n
	}
a:
	return
e:
	w = l0 - -64
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aX == 4 {
		goto u
	}
	U = 2
	aZ = Fn9553(m, w, b+12, U)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		W = w
		X = U
		goto v
	}
w:
	x = l0 + 80
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a1 == 4 {
		goto x
	}
	V = 3
	a3 = Fn9553(m, x, b+8, V)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto f
	}
	W = x
	X = V
v:
	Y = W
	Z = X
	aa = 0
	goto m
l:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	T = aV
	goto e
u:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	goto w
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	goto f
o:
	Fn9538(m, 2, 9238342, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
p:
	Fn9538(m, 3, 9238342, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
r:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bh)
	s = bg
	ax = 16
	ay = c + 48
y:
	az = 1
	D = ay - az
	aA = base.I32_div_u_s(s, e)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s-aA*e)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bi)
	E = ax + az
	if uint32(e) <= uint32(s) {
		s = aA
		ax = E
		ay = D
		goto y
	}
	t = E - 16
	h = Fn9490(m, t&-8+24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	if t != 0 {
		goto z
	}
A:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(bk)
	i = h
	goto d
B:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1092)) = uint8(ah)
	k = base.F64_convert_i32_u(e)
	o = c + 1091
	ai = ah
	d = aC
C:
	n = base.I64_reinterpret_f64(k)
	F = n << 1
	if F == 0 {
		goto h
	}
	if base.F64_ne(k, k) != 0 {
		goto h
	}
	j = base.I64_reinterpret_f64(d)
	aj = 2047
	z = base.I32_wrap_i64(int64(uint64(j)>>52)) & aj
	if z != aj {
		goto D
	}
h:
	aD = base.F64_mul(d, k)
	l = base.F64_div(aD, aD)
c:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(l))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bd)
	av = 1
	f = ai + av
	aw = o - av
	if uint32(o) <= uint32(c+16) {
		goto E
	}
	aF = base.F64_div(d, k)
	if base.F64_ge(base.F64_abs(aF), float64(1)) != 0 {
		o = aw
		ai = f
		d = aF
		goto C
	}
E:
	g = Fn9490(m, f&-8+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	if f != 0 {
		goto F
	}
G:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+16))) = uint8(bf)
	i = g
	goto d
q:
	if uint32(e-37) < 4294967261 {
		goto g
	}
	if ag != 5 {
		goto g
	}
	bm = *(*float64)(unsafe.Add(a, uint32(y)))
	aC = base.F64_floor(bm)
	if base.F64_ne(base.F64_abs(aC), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn11882(m, 8958557, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = 0
	goto d
D:
	aG = j << 1
	if uint64(aG) <= uint64(F) {
		goto H
	}
	ak = base.I32_wrap_i64(int64(uint64(n)>>52)) & 2047
	if z == 0 {
		goto I
	}
	p = z
	G = j&4503599627370495 | 4503599627370496
J:
	if ak == 0 {
		goto K
	}
	q = ak
	H = n&4503599627370495 | 4503599627370496
L:
	if q < p {
		goto M
	}
	K = G
	C = p
N:
	L = K - H
	if L < 0 {
		u = K
		goto i
	}
	if L != 0 {
		u = L
		goto i
	}
	l = base.F64_mul(d, float64(0))
	goto c
H:
	if F == aG {
		goto O
	}
	aE = d
P:
	l = aE
	goto c
O:
	aE = base.F64_mul(d, float64(0))
	goto P
I:
	al = 0
	aH = j << 12
	if 0 <= aH {
		goto Q
	}
	A = al
R:
	p = A
	G = j << (uint(base.I64_extend_i32_u(1-A)) % 64)
	goto J
Q:
	aI = aH
	am = al
S:
	an = am - 1
	aJ = aI << 1
	if 0 <= aJ {
		aI = aJ
		am = an
		goto S
	}
	A = an
	goto R
K:
	ao = 0
	aK = n << 12
	if 0 <= aK {
		goto T
	}
	B = ao
U:
	q = B
	H = n << (uint(base.I64_extend_i32_u(1-B)) % 64)
	goto L
T:
	aL = aK
	ap = ao
V:
	aq = ap - 1
	aM = aL << 1
	if 0 <= aM {
		aL = aM
		ap = aq
		goto V
	}
	B = aq
	goto U
M:
	I = G
	ar = p
W:
	J = I - H
	if J < 0 {
		aN = I
		goto j
	}
	if J != 0 {
		aN = J
		goto j
	}
	l = base.F64_mul(d, float64(0))
	goto c
X:
	K = aO
	C = q
	goto N
j:
	aO = aN << 1
	as = ar - 1
	if q < as {
		I = aO
		ar = as
		goto W
	}
	goto X
i:
	if uint64(u) <= 4503599627370495 {
		goto Y
	}
	O = u
	r = C
Z:
	if 0 < r {
		goto aa
	}
	aQ = int64(uint64(O) >> (uint(base.I64_extend_i32_u(1-r)) % 64))
ab:
	l = base.F64_reinterpret_i64(aQ | j&int64(-9223372036854775807-1))
	goto c
Y:
	N = u
	at = C
ac:
	au = at - 1
	aP = N << 1
	if uint64(N) < 2251799813685248 {
		N = aP
		at = au
		goto ac
	}
	O = aP
	r = au
	goto Z
aa:
	aQ = O - 4503599627370496 | base.I64_extend_i32_u(r)<<52
	goto ab
F:
	base.MemoryCopy(m, g+16, aw+1, f)
	goto G
z:
	base.MemoryCopy(m, h+16, D, t)
	goto A
s:
	aB = 6
	goto t
}
func Fn7773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, B, X, C, Y, p, Z, aa, D, E, ab, F, G, H, I, ac int32
	var q, h, ad, J, ae, K, c, af, n, r, b, i, e, L, s, N int32
	var f, ag, ah, ai, t, d, aj, u, ak, al, O, g, v, am, an, ao int32
	var P, ap, aq, w, Q, R, S, x, y, T, U, z, ar, j, as, at int32
	var k, au, av, l, aw, V, ax, ay, A, az, W int32
	o = 0
	B = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != B {
		goto i
	}
	p = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	D = 1
	E = Fn9547(m, p, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if E != 0 {
		q = E
		goto e
	}
	F = 9
	G = D
	H = p
	I = 4
k:
	Fn9530(m, F, G, 0, I, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h == 0 {
		goto l
	}
	J = 3
	ae = base.I32_div_u_s(h*J, int32(66))
	K = ae + h + 1
	c = Fn9493(m, J, K, 24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K * 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if h != 0 {
		goto m
	}
	z = n
n:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ar)
	j = z - n
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as&64 != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at != 1 {
		goto f
	}
	k = Fn9495(m, c, 1, j, 24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = av & -513
	A = k
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	az = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if az&64 != 0 {
		goto p
	}
	W = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	return
i:
	C = 1
	Fn9529(m, C, C)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		F = B
		G = o
		H = o
		I = 0
		goto k
	}
a:
	return
j:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aa
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	return
m:
	r = h
	b = n
	i = q + 16
	e = o
r:
	L = 1
	s = i + L
	N = r - L
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f != 13 {
		goto d
	}
	if N == 0 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 10 {
		goto d
	}
	ah = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ai)
	t = 2
	x = r - t
	y = b + t
	T = 0
	U = i + t
s:
	if x != 0 {
		r = x
		b = y
		i = U
		e = T
		goto r
	}
	z = y
	goto n
d:
	d = base.I32_extend8_s(f)
	if d == 127 {
		goto b
	}
	if base.B2i32(f == 127)|base.B2i32(uint32(f) < 32) != 0 {
		goto b
	}
	if d < 0 {
		goto b
	}
	if d == 61 {
		goto b
	}
	if d != 32 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aj != 13 {
		goto g
	}
b:
	u = e + 3
	if base.B2i32(0 <= d)&base.B2i32(76 <= uint32(u)) != 0 {
		goto c
	}
	if base.B2i32(d < -32)&base.B2i32(uint32(e-70) <= 4294967219) != 0 {
		goto c
	}
	if base.B2i32(d&240 == 224)&base.B2i32(uint32(e-67) <= 4294967219) != 0 {
		goto c
	}
	if 4294967219 < uint32(e+-64) {
		g = b
		v = u
		goto h
	}
	if uint32((d+16)&255) <= 4 {
		goto c
	}
	g = b
	v = u
h:
	am = 61
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[68]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>4))+uint32(_consts[68]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ao)
	R = v
	S = g + 3
t:
	x = N
	y = S
	T = R
	U = s
	goto s
g:
	P = e + 1
	if 76 <= uint32(P) {
		goto u
	}
	w = b
	Q = P
v:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(d)
	R = Q
	S = w + 1
	goto t
c:
	ak = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ak)
	al = 3389
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(al)
	O = 3
	g = b + O
	v = O
	goto h
u:
	ap = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ap)
	aq = 3389
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aq)
	w = b + 3
	Q = 1
	goto v
f:
	l = Fn9490(m, j&-8+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	V = j + 1
	if V != 0 {
		goto w
	}
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 == 0 {
		goto y
	}
z:
	A = l
	goto o
w:
	base.MemoryCopy(m, l+16, n, V)
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay - 1
	goto z
p:
	W = 6
	goto q
}
func Fn7779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, T, b, x, y, U, n, V, z, A, W, B, h, C, X, Y int32
	var D, E, F, G, H, I, J, Z, o, p, q, r, aa, i, K, e int32
	var ab, s, ac, t, c, ad, u, L, N, j, f, k, O, P, Q, v int32
	var R, w, ae, S, af, ag, ah, ai, d, aj, ak, al, am, an, g, ao int32
	var ap int32
	var aq, ar int64
	_, _ = ah, am
	l = 0
	T = m.G0
	b = T - 1152
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto g
	}
	n = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 6 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B != 0 {
		h = B
		goto d
	}
	F = 0
i:
	if x == 1 {
		i = 0
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 3 {
		i = 1
		goto b
	}
	H = 2
	if G == H {
		goto j
	}
	I = l0 - -64
	J = Fn9550(m, I, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if J != 2 {
		goto k
	}
	o = 9
	p = I
	q = H
	r = 2
e:
	Fn9530(m, o, r, 0, q, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	m.G0 = b + 1152
	return
b:
	K = 0
	e = Fn9269(m, F+16, 8992232, 8, K, K)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1167088121787636991
	s = Fn9240(m, e, b+128, 1024)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < s {
		goto m
	}
	S = s
n:
	if 0 <= S {
		goto o
	}
	Fn7777(m, b+96, b+4)
	a = m.M
	am = Fn9235(m, e, 3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	i = base.B2i32(J != 0)
	goto b
j:
	i = 0
	goto b
g:
	y = 1
	Fn9529(m, y, 2)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		o = y
		p = l
		q = l
		r = l
		goto e
	}
a:
	return
f:
	o = 9
	p = n
	q = D
	r = E
	goto e
d:
	C = 16
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = Fn28022(m, h+C)
	a = m.M
	if X == Y {
		F = h
		goto i
	}
	D = C
	E = 1
	goto f
h:
	z = 1
	A = Fn9547(m, n, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if A != 0 {
		h = A
		goto d
	}
	D = 16
	E = z
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	t = b + 32
	c = s
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = 3
	N = u + c<<(uint(L)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + int32(uint32(c)>>29) + base.B2i32(uint32(N) < uint32(u))
	j = int32(uint32(u)>>(uint(L)%32)) & 63
	f = 64 - j
	if uint32(f) <= uint32(c) {
		goto r
	}
	Q = j
	v = 0
s:
	R = c - v
	if R != 0 {
		goto t
	}
u:
	w = Fn9240(m, e, b+128, 1024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < w {
		c = w
		goto q
	}
	S = w
	goto n
r:
	if f != 0 {
		goto v
	}
w:
	Fn7776(m, b+4, t)
	a = m.M
	if uint32(j^127) < uint32(c) {
		goto x
	}
	P = f
y:
	Q = 0
	v = P
	goto s
v:
	base.MemoryCopy(m, j+t, b+128, f)
	goto w
x:
	k = f
z:
	Fn7776(m, b+4, k+(b+128))
	a = m.M
	O = k - -64
	if uint32(k+127) < uint32(c) {
		k = O
		goto z
	}
	P = O
	goto y
t:
	base.MemoryCopy(m, Q+t, b+128+v, R)
	goto u
A:
	g = Fn9469(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Fn11776(m, g+16, b+96, 20)
	a = m.M
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(g+56))) = uint8(ap)
	goto c
o:
	af = Fn9242(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn7777(m, b+96, b+4)
	a = m.M
	ah = Fn9235(m, e, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if af == 0 {
		goto p
	}
	if i == 0 {
		goto A
	}
	d = Fn9466(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = al
	goto c
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, T, b, c, f, u, j, v, U, V, W, w, X, Y, Z, x int32
	var aa, ab, ac, ad, ae, af, k, ag, ah, y, ai, aj, ak, al, g, l int32
	var z, A, B, e, C, am, h, an, ao, ap, n, o, D, E, F, p int32
	var G, aq, H, I, i, q, J, ar, as, K, at, au, av, aw, L, ax int32
	var ay, az, N, aA, aB, aC, aD, aE, aF, aG, O, aH, aI, aJ, P, aK int32
	var aL, aM, aN, r, Q, s, R, aO, aP, aQ, aR, aS, S, aT, aU, aV int32
	var d int32
	var aW int64
	_, _ = ae, ar
	t = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	if l0 != 0 {
		goto e
	}
f:
	d = 1
b:
	m.G0 = b + 48
	return d
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	j = 1
	if f == u {
		d = j
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = *(*int32)(unsafe.Add(a, uint32(v)+24))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+84))
	X = *(*int32)(unsafe.Add(a, uint32(w)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32))(m, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aa != 0 {
		goto h
	}
	if x != 0 {
		goto c
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ai = *(*int32)(unsafe.Add(a, _consts[69]))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+556))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32))(m, y, 2014, 9210829, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = j
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto g
	}
	goto f
a:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l == 0 {
		goto j
	}
	z = g & 3
	A = 0
	if 4 <= uint32(g) {
		goto k
	}
	D = A
	E = t
l:
	F = D
	p = E*24 + l + 8
	G = z
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = F + base.B2i32(aq == 0)
	I = G - 1
	if I != 0 {
		F = H
		p = p + 24
		G = I
		goto m
	}
	i = H
n:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	q = 1
	if i == q {
		goto o
	}
	J = 8580701
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	ar = Fn11852(m, b+28, 0, 8467761, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+80))
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = *(*int32)(unsafe.Add(a, uint32(K)+556))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32, int32, int32, int32))(m, K, 2031, 9210829, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L == 0 {
		d = q
		goto b
	}
	Fn9443(m, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = q
	goto b
h:
	if x == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ab == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+104))
	m.T0[ag].(func(*base.Module, int32))(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+556))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.T0[aU].(func(*base.Module, int32, int32, int32, int32))(m, S, 2031, 9210829, 8467629)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = j
	goto b
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+148))
	N = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+44, b+40, b+39)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if N == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(O)+556))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32))(m, O, 2000, 9210829, 9225697)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	P = N
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if aK == 1 {
		goto u
	}
v:
	if P == 1 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = aS + 1
	d = 0
	goto b
k:
	B = A
	e = l + 80
	C = t
x:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e-48))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	n = base.B2i32(am == h) + (base.B2i32(an == h) + (base.B2i32(ao == h) + (B + base.B2i32(ap == h))))
	o = C + 4
	if g&-4 != o {
		B = n
		e = e + 96
		C = o
		goto x
	}
	if z == 0 {
		i = n
		goto n
	}
	D = n
	E = o
	goto l
o:
	J = 9357320
	goto p
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+852))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, f, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = aF
	goto t
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[aM].(func(*base.Module, int32))(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto v
w:
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+556))
	s = *(*int32)(unsafe.Add(a, uint32(f)+128))
	R = *(*int32)(unsafe.Add(a, uint32(s)+520))
	if R != 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.T0[aQ].(func(*base.Module, int32))(m, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = 1
	goto b
y:
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[aO].(func(*base.Module, int32, int32, int32, int32))(m, r, R, s+513, s)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn8973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, aF, b, V, aG, W, aH, aI, aJ, aK, o, x, y, X, aL, Y int32
	var Z, z, c, d, aM, aa, aN, A, aO, e, aP, aQ, B, C, f, p int32
	var q, ab, ac, ad, g, r, ae, af, ag, aR, ah, aS, D, E, ai, aT int32
	var aj, ak, aU, s, aV, F, aW, G, aX, h, aY, aZ, a0, a1, al, i int32
	var a2, a3, H, I, J, am, a4, an, ao, K, j, k, a5, ap, a6, aq int32
	var L int32
	var t, N, O, ar, as, at, a7, au, a8, P, Q, R, l, u, S, av int64
	var aw, a9, ax, ay, az, aA, T, aB, ba, aC, v, U, n, aD, aE int64
	_, _, _, _, _ = aH, aP, aY, a0, a2
	w = 0
	t = 0
	aF = m.G0
	b = aF - 1104
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	V = Fn12031(m, l0, 3, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V | W
	aH = Fn12031(m, l0, W, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn12013(m, l0, l1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		i = w
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if l6 != 0 {
		goto l
	}
m:
	if o != 26 {
		goto n
	}
	if l3 != 0 {
		goto o
	}
	if l4 == 0 {
		Q = t
		R = t
		l = t
		u = t
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	A = b + 56
	aO = m.G0
	e = aO - 16
	m.G0 = e
	if A != 0 {
		goto p
	}
q:
	m.G0 = e + 16
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	au = O + a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	P = N + a8
	if P < 1000000 {
		Q = O
		R = N
		l = au
		u = P
		goto e
	}
	Q = O
	R = N
	l = au + 1
	u = P - 1000000
e:
	S = Q
	av = R
r:
	aw = 1000
	a9 = base.I64_div_s(av, aw)
	if base.B2i32(l4 != 0)&base.B2i32(uint64(S) < 2147483) != 0 {
		goto s
	}
	B = -1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 12291
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	C = b + 80
	f = 1
	p = C
	q = 1
t:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 <= ab {
		goto u
	}
	if uint32(q) < uint32(f) {
		goto g
	}
v:
	aU = Fn12033(m, C, f, B)
	a = m.M
	s = aU
h:
	aV = int32(*(*int16)(unsafe.Add(a, uint32(b)+86)))
	if 0 < s {
		goto w
	}
	F = s
x:
	if 0 <= F {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, _consts[63]))
	if aW != 27 {
		goto z
	}
	if l4 == 0 {
		goto f
	}
	G = b + 40
	aX = m.G0
	h = aX - 16
	m.G0 = h
	if G != 0 {
		goto A
	}
B:
	m.G0 = h + 16
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if T == l {
		goto C
	}
	if l <= T {
		goto i
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aC = ba
D:
	v = u - aC
	if v < 0 {
		goto E
	}
	U = v
F:
	n = l - T + v>>63
	a0 = base.B2i32(n < 0)
	if n < 0 {
		goto G
	}
	aD = U
H:
	if n < 0 {
		goto I
	}
	aE = n
J:
	S = aE
	av = aD
	goto r
a:
	return 0
c:
	m.G0 = b + 1104
	return L
d:
	L = -1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aq
	goto d
b:
	if l3 == 0 {
		goto K
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l6 != 0 {
		goto M
	}
N:
	if H == 0 {
		L = i
		goto c
	}
	if l5 == 0 {
		goto d
	}
	I = b + 80
	J = Fn27826(m, H)
	a = m.M
	am = Fn28022(m, J)
	a = m.M
	if 1024 <= uint32(am) {
		goto O
	}
	an = am + 1
	if an != 0 {
		goto P
	}
Q:
	ao = 0
R:
	if ao != 0 {
		goto S
	}
	K = I
T:
	j = Fn28022(m, K)
	a = m.M
	k = Fn9490(m, j&-8+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ap = k + 16
	if j != 0 {
		goto U
	}
V:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+j))) = uint8(a6)
	aq = k
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = o
	goto m
n:
	if l5 == 0 {
		goto d
	}
	x = b + 80
	y = Fn27826(m, o)
	a = m.M
	X = Fn28022(m, y)
	a = m.M
	if 1024 <= uint32(X) {
		goto W
	}
	Y = X + 1
	if Y != 0 {
		goto X
	}
Y:
	Z = 0
Z:
	if Z != 0 {
		goto aa
	}
	z = x
ab:
	c = Fn28022(m, z)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aa = d + 16
	if c != 0 {
		goto ac
	}
ad:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+c))) = uint8(aN)
	aq = d
	goto j
W:
	base.MemoryCopy(m, x, y, int32(1023))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1103))) = uint8(aL)
	Z = 68
	goto Z
X:
	base.MemoryCopy(m, x, y, Y)
	goto Y
aa:
	z = 8590163
	goto ab
ac:
	base.MemoryCopy(m, aa, z, c)
	goto ad
o:
	L = 0
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	aP = Fn27780(m, 0, 1000, e+8)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(e)+8))
	as = 1000000000
	at = base.I64_div_u_s(ar, as)
	*(*int64)(unsafe.Add(a, uint32(A))) = at
	aQ = base.I32_div_u_s(base.I32_wrap_i64(ar-at*as), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(aQ)
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 73
	i = 0
	goto b
y:
	if F == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	a1 = Fn12022(m, l0, b+76, b+72)
	a = m.M
	if a1 != 0 {
		goto af
	}
	al = 0
ag:
	i = al
	goto b
s:
	B = base.I32_wrap_i64(S*aw + a9)
	goto f
g:
	p = p + 8
	q = q + 1
	goto t
k:
	if ac == ad {
		goto v
	}
	g = Fn28044(m, 8)
	a = m.M
	if g != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 48
	s = -1
	goto h
u:
	ac = Fn12040(m, ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(f) <= uint32(q) {
		goto k
	}
	if ac != ad {
		goto k
	}
	goto g
ah:
	r = 0
	ae = f
ai:
	af = r + g
	ax = *(*int64)(unsafe.Add(a, uint32(C+r)))
	*(*int64)(unsafe.Add(a, uint32(af))) = ax
	ag = base.I32_wrap_i64(ax)
	if 0 <= ag {
		goto aj
	}
ak:
	ah = ae - 1
	if ah != 0 {
		r = r + 8
		ae = ah
		goto ai
	}
	aS = Fn12033(m, g, f, B)
	a = m.M
	D = g + 6
	E = b + 86
	ai = 1
al:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(aT)
	aj = 8
	ak = ai - 1
	if ak != 0 {
		D = D + aj
		E = E + aj
		ai = ak
		goto al
	}
	Fn28045(m, g)
	a = m.M
	s = aS
	goto h
aj:
	aR = Fn12040(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af))) = aR
	goto ak
w:
	F = aV
	goto x
z:
	i = -1
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	aY = Fn27780(m, 0, 1000, h+8)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(h)+8))
	az = 1000000000
	aA = base.I64_div_u_s(ay, az)
	*(*int64)(unsafe.Add(a, uint32(G))) = aA
	aZ = base.I32_div_u_s(base.I32_wrap_i64(ay-aA*az), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(aZ)
	goto B
C:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if aB < u {
		aC = aB
		goto D
	}
	goto i
E:
	U = v + 1000000
	goto F
G:
	aD = U - 1000000
	goto H
I:
	aE = n + 1
	goto J
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 73
	i = 0
	goto b
af:
	al = -1
	goto ag
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	a2 = Fn12031(m, l0, 4, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l6))) = H
	goto N
O:
	base.MemoryCopy(m, I, J, int32(1023))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1103))) = uint8(a4)
	ao = 68
	goto R
P:
	base.MemoryCopy(m, I, J, an)
	goto Q
S:
	K = 8590163
	goto T
U:
	base.MemoryCopy(m, ap, K, j)
	goto V
}
func Fn9264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, d, Q, l, b, p, q, R, g, ay, az, aA, aB, S, aC, n int32
	var aD, r, aE, aF, T, U, V, s, W, X, aG, aH, aI, aJ, f, Y int32
	var Z, aa, B, h, C, i, D, aK, aL, E, ab, ac, ad, t, u, aM int32
	var aN, aO, ae, af, ag, F, j, G, k, H, aP, aQ, I, ah, ai, aj int32
	var v, w, aR, aS, aT, ak, al, am, aU, an, x, aV, ao, e, aW, aX int32
	var o, J, ap, aY, aq, K, ar, y, z, aZ, as, a0, a1, at, L, au int32
	var N, A, a2, av, a3, a4, a5, a6, a7, O, a8, P, a9, aw, c int32
	ax = m.G0
	d = ax - 96
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, _consts[71]))
	if l1 != 0 {
		goto l
	}
m:
	if l2&2 == 0 {
		goto n
	}
	if l2&64 != 0 {
		goto o
	}
	aw = 25493460
p:
	c = aw
a:
	m.G0 = d + 96
	return c
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto m
n:
	if Q != 0 {
		goto q
	}
	l = 25636976
r:
	b = 0
s:
	p = l0 + b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(uint32(q-48) < 10)|base.B2i32(uint32(q|32-97) < 26) == 0 {
		goto t
	}
u:
	b = b + 1
	goto s
q:
	l = Q
	goto r
v:
	g = 0
	if q != 58 {
		e = g
		goto c
	}
	if uint32(b) < 2 {
		e = g
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if ay == 47 {
		goto w
	}
x:
	if b != 4 {
		e = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if aA^1635017060|(aB^58) == 0 {
		goto h
	}
	e = g
c:
	if l2&64 != 0 {
		c = 0
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[71]))
	if aW == 0 {
		goto y
	}
	if e != 0 {
		c = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[72]))
	o = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(J+(ap|aY)<<2)))
	if aq == -1 {
		goto z
	}
	K = aq + J
	ar = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ar == o {
		N = K
		goto i
	}
	y = K
	z = ar
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aZ != ap {
		goto d
	}
	if z == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if as != a0 {
		goto d
	}
	a1 = Fn28009(m, z+16, o+16, as)
	a = m.M
	if a1 == 0 {
		N = y
		goto i
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if at == -1 {
		goto B
	}
	L = at + J
	au = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if au != o {
		y = L
		z = au
		goto A
	}
	N = L
i:
	A = N
j:
	if A != 0 {
		goto C
	}
	av = 0
	Fn9220(m, 25493460, av, l2, 2, 1, 15, 8660117, av)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	c = 0
	goto a
k:
	goto v
t:
	R = q - 43
	if 3 < uint32(R) {
		goto k
	}
	if R == 1 {
		goto k
	}
	goto u
D:
	if l2&8192 != 0 {
		c = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a4 == 0 {
		c = f
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if a5 == 1 {
		goto E
	}
	P = 0
	if l2&8 == P {
		c = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	Fn8929(m, 0, 2, 9208486, d+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	c = P
	goto a
h:
	S = Fn11258(m, l, l0, b)
	a = m.M
	if S != 0 {
		goto F
	}
	n = Fn9500(m, l0, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if b != 0 {
		goto G
	}
H:
	U = Fn11258(m, l, n, b)
	a = m.M
	if U == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn9443(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	f = aI
J:
	Y = 8834400
	if b == 0 {
		goto K
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != 0 {
		goto L
	}
	ad = Y
M:
	t = ad
	u = 0
e:
	aM = Fn27873(m, u)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aO = Fn27873(m, aN)
	a = m.M
	ae = aM - aO
N:
	if ae != 0 {
		goto D
	}
	af = 9213817
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ag != 0 {
		goto O
	}
	aj = af
P:
	v = aj
	w = 0
f:
	aR = Fn27873(m, w)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aT = Fn27873(m, aS)
	a = m.M
	ak = aR - aT
	if ak == 0 {
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if al == 0 {
		goto g
	}
	if al == 47 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	am = 0
	Fn9220(m, 25493460, am, l2, 2, 1, 44, 8579757, d+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	c = am
	goto a
Q:
	if l0 == 0 {
		e = g
		goto c
	}
	goto h
w:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if az == 47 {
		goto Q
	}
	goto x
F:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	f = aC
	goto J
b:
	return 0
G:
	r = n
R:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	T = r + 1
	if uint32(T) < uint32(n+b) {
		r = T
		goto R
	}
	goto H
I:
	V = 31
	if uint32(V) <= uint32(b) {
		goto S
	}
	s = b
T:
	if s != 0 {
		goto U
	}
V:
	W = d - -64
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(W+s))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	Fn8929(m, X, 2, 9139070, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Fn9443(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	e = g
	goto c
S:
	s = V
	goto T
U:
	base.MemoryCopy(m, d - -64, l0, s)
	goto V
K:
	ae = 0
	goto N
L:
	aa = 1
	B = l0 + aa
	h = Y
	C = b - aa
	i = Z
W:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 0 {
		t = h
		u = i
		goto e
	}
	if C == 0 {
		t = h
		u = i
		goto e
	}
	if i != D {
		goto X
	}
Y:
	E = 1
	ab = h + E
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ac != 0 {
		B = B + E
		h = ab
		C = C - E
		i = ac
		goto W
	}
	ad = ab
	goto M
X:
	aK = Fn27873(m, i)
	a = m.M
	aL = Fn27873(m, D)
	a = m.M
	if aK != aL {
		t = h
		u = i
		goto e
	}
	goto Y
g:
	if l1 != 0 {
		goto Z
	}
aa:
	e = f
	goto c
O:
	F = l0 + 1
	j = af
	G = 16
	k = ag
ab:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if H == 0 {
		v = j
		w = k
		goto f
	}
	if G == 0 {
		v = j
		w = k
		goto f
	}
	if k != H {
		goto ac
	}
ad:
	I = 1
	ah = j + I
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ai != 0 {
		F = F + I
		j = ah
		G = G - I
		k = ai
		goto ab
	}
	aj = ah
	goto P
ac:
	aP = Fn27873(m, k)
	a = m.M
	aQ = Fn27873(m, H)
	a = m.M
	if aP != aQ {
		v = j
		w = k
		goto f
	}
	goto ad
Z:
	if ak != 0 {
		goto ae
	}
	an = 12
af:
	x = l0 + an + b + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ao = x + 1
	if aV == 47 {
		x = ao
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao - 2
	goto aa
ae:
	an = 1
	goto af
y:
	c = 25493460
	goto a
z:
	A = 0
	goto j
B:
	A = 0
	goto j
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	c = a2
	goto a
E:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if (a6|int32(uint32(l2)>>7))&1 == 0 {
		c = f
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if a7&1 != 0 {
		c = f
		goto a
	}
	O = 0
	if l2&8 == O {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	Fn8929(m, 0, 2, 9208677, d+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	c = O
	goto a
o:
	aw = 0
	goto p
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, B, C, i, V, W, D, X, E, r, F, e, j, s int32
	var k, G, H, I, J, t, Y, d, K, l, L, Z, u, n, h, aa int32
	var b, ab, f, ac, N, v, o, O, P, g, Q, ad, c, w, p, R int32
	var S, T, q, U, x, ae int32
	y = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = (A<<2 + 4) & -8
	C = int32(uint32(A+31)>>3) & 536870908
	i = B + C
	if 32769 <= uint32(i) {
		goto g
	}
	E = y - (i+15)&-16
	m.G0 = E
	r = C
	F = B
	e = E
	j = z
h:
	s = F + e
	if r != 0 {
		goto i
	}
j:
	k = base.I32_div_s(l2-j, int32(56))
	G = s + int32(uint32(k)>>3)&536870908
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if int32(uint32(H)>>(uint(k)%32))&1 == 0 {
		goto k
	}
l:
	if 32769 <= uint32(i) {
		goto m
	}
c:
	m.G0 = y
	return
g:
	V = Fn9490(m, i)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l1)))
		X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		r = int32(uint32(D+31)>>3) & 536870908
		F = (D<<2 + 4) & -8
		e = V
		j = X
		goto h
	}
n:
	return
i:
	base.MemoryFill(m, s, int32(0), r)
	goto j
k:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(I<<(uint(k)%32)) | int64(H))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	J = I
o:
	t = J - 1
	Y = *(*int32)(unsafe.Add(a, uint32(e+t<<2)))
	d = j + Y*56
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K | -2147483648
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K | -2147483640
	x = t
q:
	if x != 0 {
		J = x
		goto o
	}
	goto l
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	u = Z
	n = 0
	h = t
r:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	b = z + aa*56
	if L != 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = ad | 2
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	w = c
d:
	if w < 0 {
		q = h
		goto e
	}
	p = base.I32_div_s(b-j, int32(56))
	R = s + int32(uint32(p)>>3)&536870908
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if int32(uint32(S)>>(uint(p)%32))&1 != 0 {
		q = h
		goto e
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(int64(S) | int64(T<<(uint(p)%32)))
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = p
	q = h + T
e:
	U = n + 1
	if uint32(U) < uint32(l) {
		u = u + 4
		n = U
		h = q
		goto r
	}
	x = q
	goto q
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L*28+ab*28-4))))
	if f == 195 {
		goto t
	}
	if uint32((f+69)&255) <= 1 {
		goto u
	}
	if l == 1 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		c = Q | 4
		goto a
	}
	c = Q | 2
	goto a
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = ac | 4
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == l-1 {
		c = N | 6
		goto a
	}
	c = N | 4
	goto a
v:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 42 {
		c = v | 4
		goto a
	}
	o = v | 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if O&1073741824 == 0 {
		g = o
		goto b
	}
	switch f - 130 {
	case 0, 1, 9, 30, 36:
		goto f
	case 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 31, 32, 33, 34, 35:
		g = o
		goto b
	default:
	}
	switch f - 60 {
	case 0, 13:
		goto f
	default:
		g = o
	}
b:
	if 1 < uint32((f-63)&255) {
		w = g
		goto d
	}
	if O&16777216 == 0 {
		w = g
		goto d
	}
	c = g | 4096
	goto a
f:
	P = v | 18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	g = P
	goto b
m:
	Fn9443(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto n
	}
	goto c
	goto c
}
func Fn9689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, U, V, c, b, d, W, X, s, Y, x, Z, aa, y, ab, ac int32
	var ad, h, ae, af, z, ag, A, ah, ai, i, aj, B, C, j, k, D int32
	var E, F, G, ak, al, am, an, t, u, H, ao, ap, aq, e, ar, v int32
	var as, I, l, at, au, av, aw, ax, f, ay, az, J, g, aA, aB, K int32
	var L, aC, aD, aE, aF, N, O, P, Q, n, o, R, S, aG, aH, aI int32
	var w, T, p, q, aJ int32
	r = 0
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < r {
		goto d
	}
	c = l0
	b = l1
e:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch d + -64 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if d&128 != 0 {
		goto h
	}
	if d != 3 {
		goto i
	}
	av = 3
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto j
	}
	J = r
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto l
	}
	K = 0
m:
	L = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c = aD
	b = L
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aJ = m.G0
	m.G0 = aJ + 32
	return q
b:
	q = p
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	N = 8
	O = int32(uint32(d) >> (uint(N) % 32))
	P = O << 2
	Q = b + P + N
	if O == 0 {
		p = Q
		goto b
	}
	n = 0
	o = Q
o:
	R = n + b
	S = n + (c + 8)
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if aG != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 0
	w = o
q:
	T = n + 4
	if P != T {
		n = T
		o = w
		goto o
	}
	p = w
	goto b
g:
	ac = 65
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ac)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ad)
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	z = 262
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag&65534 == 64 {
		goto t
	}
	A = 4
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c+A)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	q = b + 24
	goto a
f:
	W = 64
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(X)
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if x&65280 != 0 {
		goto v
	}
w:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aa&65534 == 64 {
		goto x
	}
	y = 4
y:
	ab = *(*int32)(unsafe.Add(a, uint32(c+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	q = b + 24
	goto a
v:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
	goto w
x:
	y = 20
	goto y
r:
	z = 6
	goto s
t:
	A = 20
	goto u
h:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ai)
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	B = 12
	C = b + i<<2 + B
	if i == 0 {
		p = C
		goto b
	}
	j = B
	k = C
	D = r
	E = i
z:
	F = b + j
	G = c + j
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if ak != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	t = k
	u = E
B:
	H = D + 1
	if uint32(H) < uint32(u) {
		j = j + 4
		k = t
		D = H
		E = u
		goto z
	}
	p = t
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	am = Fn9689(m, al, k)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = am
	u = an
	goto B
i:
	if d != 66 {
		goto n
	}
	ao = 66
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar == 2 {
		goto C
	}
D:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if at&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
c:
	q = b + 12
	goto a
C:
	v = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if v != 0 {
		goto E
	}
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
	goto F
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ay&64 == 0 {
		goto G
	}
H:
	J = f
	goto k
G:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
	goto H
l:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&64 == 0 {
		goto I
	}
J:
	K = g
	goto m
I:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
	goto J
p:
	*(*int32)(unsafe.Add(a, uint32(R+8))) = o
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = Fn9689(m, aH, o)
	a = m.M
	w = aI
	goto q
}
func Fn9801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, ab, f, ac, ad, ae, g, af, ag, y, ah, ai, j, b, z, A int32
	var k, aj, ak, r, B, C, D, al, E, am, an, ao, ap, aq, s, F int32
	var ar, as, at, au, av, G, aw, ax, H, c, I, l, h, ay, az, t int32
	var J, K, L, aA, u, aB, aC, aD, aE, aF, aG, n, N, O, aH, o int32
	var P, aI, Q, R, aJ, aK, S, T, v, aL, aM, aN, U, aO, aP, i int32
	var d, V, p, W, aQ, aR, X, Y, w, Z, aS, x, aT, aU, aV, aW int32
	var aX, aY, q, aa int32
	_, _, _ = ao, aE, aW
	e = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	ad = Fn9565(m, ac, 9291181, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ar != 7 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g+19)))
	if as^1852534357|(at^1853321070) != 0 {
		goto e
	}
	au = Fn11261(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	if G == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[53]))
	ax = *(*int32)(unsafe.Add(a, _consts[52]))
	H = e
	c = ax
	I = G
	l = e
	h = aw
i:
	if h&4 != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = ay
	J = az
	K = l
	L = c + 24
k:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aA == 0 {
		n = h
		goto c
	}
	if t != 0 {
		n = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 0 < aB {
		n = h
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = Fn11307(m, aD, J, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[53]))
	n = aG
c:
	N = I - 1
	if N != 0 {
		H = t
		c = L
		I = N
		l = K
		h = n
		goto i
	}
b:
	m.G0 = f + 16
	return
a:
	return
h:
	af = Fn11261(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	if y == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[53]))
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	j = ah
	b = ai
	z = y
	A = e
	k = e
l:
	if j&4 != 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = aj
	B = k
	C = ak
	D = b + 24
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if al == 0 {
		s = j
		goto f
	}
	if r != 0 {
		s = j
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = Fn11307(m, an, C, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[53]))
	s = aq
f:
	F = z - 1
	if F != 0 {
		j = s
		b = D
		z = F
		A = r
		k = B
		goto l
	}
	goto b
m:
	r = A
	B = k + 1
	C = k
	D = b + 16
	goto n
e:
	O = *(*int32)(unsafe.Add(a, _consts[78]))
	if O != 0 {
		goto o
	}
p:
	v = 0
q:
	if v <= 0 {
		goto r
	}
	aM = Fn11261(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	U = *(*int32)(unsafe.Add(a, _consts[77]))
	if U == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, _consts[53]))
	aP = *(*int32)(unsafe.Add(a, _consts[52]))
	i = aO
	d = aP
	V = U
	p = e
	W = e
s:
	if i&4 != 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = aR
	Y = p
	w = aQ
	Z = d + 24
u:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS == 0 {
		q = i
		goto d
	}
	if w != 0 {
		q = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aT != v {
		q = i
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = Fn11307(m, aV, X, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[53]))
	q = aY
d:
	aa = V - 1
	if aa != 0 {
		i = q
		d = Z
		V = aa
		p = Y
		W = w
		goto s
	}
	goto b
j:
	t = H
	J = l
	K = l + 1
	L = c + 16
	goto k
o:
	aH = *(*int32)(unsafe.Add(a, _consts[79]))
	o = aH
	P = O << 4
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aI == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R == 0 {
		goto g
	}
	aJ = Fn28015(m, g+16, R)
	a = m.M
	if aJ == 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(Q)+16))
		v = aK
		goto q
	}
g:
	S = 16
	T = P - S
	if T != 0 {
		o = o + S
		P = T
		goto v
	}
	goto p
r:
	Fn9538(m, 1, 8814496, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
t:
	X = p
	Y = p + 1
	w = W
	Z = d + 16
	goto u
}
func Fn10309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, L, k, n, w, x, y, b, o, N, O, P, g, Q, z int32
	var A, R, B, S, T, U, C, V, D, W, X, Y, Z, aa, h, ab int32
	var ac, ad, ae, af, E, ag, ah, c, i, ai, F, aj, ak, al, am, q int32
	var an, d, ao, p, ap, aq, r, ar, as, at, au, av, G, aw, s, ax int32
	var e, t, ay, H, az, l, aA, u, aB, aC, v, I, aD, j, aE, J int32
	var aF, aG, aH, aI, aJ, aK int32
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto j
	}
	if n == 10 {
		goto k
	}
	b = k
	o = n
l:
	if o != 8 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if R == z {
		goto n
	}
	B = 0
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, g, A+B, S, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	C = U - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aK + 56
d:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ai) < 2 {
		goto p
	}
	F = Fn11286(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ak&64 != 0 {
		q = F
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	q = am
f:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10295(m, q, an, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ap == 0 {
		e = d
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq == 10 {
		goto q
	}
	s = d
r:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	e = s
g:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if H&65280 == 0 {
		l = e
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
	l = e
h:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + aC
	I = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	if I&65280 == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	J = aE - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J == 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aG&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
j:
	c = k
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		c = x
		goto c
	}
	b = x
	o = y
	goto l
t:
	if uint32(o) <= 2 {
		goto u
	}
	Fn10294(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
m:
	if o != 6 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, N, O, l1, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return 0
n:
	B = 16
	goto o
u:
	if n != 10 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if W == 0 {
		goto e
	}
	X = Fn10102(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ac != 2 {
		c = b
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	E = af - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		c = b
		goto c
	}
	Fn11322(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
p:
	q = i
	goto f
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ar != 0 {
		goto v
	}
	G = r + 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aw == 0 {
		e = G
		goto g
	}
	s = G
	goto r
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = Fn10107(m, d, p, 1, int32(uint32(at)>>31), f+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = au
	goto h
s:
	Fn11804(m, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, N, h, n, v, w, x, f, d, O, y, P, Q, R, S int32
	var c, o, T, U, V, W, X, b, Y, Z, aa, ab, ac, z, ad, ae int32
	var af, g, ag, i, ah, j, A, B, ai, aj, e, ak, p, C, al, am int32
	var k, an, ao, ap, aq, l, ar, q, as, at, r, D, au, av, aw, s int32
	var ax, E, ay, F, az, aA, aB, aC, t, aD, G, aE, H, aF, aG, aH int32
	var aI, aJ, u, aK, I, aL, J, aM, aN, aO, aP int32
	_ = ap
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + N
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 7 {
		goto l
	}
	f = h
m:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(O) < 2 {
		goto n
	}
	y = Fn11286(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		g = y
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R - 1
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10365(m, g, l0+ag, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if A&6 != 0 {
		goto o
	}
	switch A - 1 {
	case 0:
		goto p
	default:
		e = 0
	case 7:
		goto q
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ak != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	C = p + 8
	al = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if al == 0 {
		k = C
		goto g
	}
	Fn10354(m, p, e, l1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = C
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + at
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if D&65280 == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ax == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ay - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aK == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aL - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = m.G0
	m.G0 = aP + 32
	return aO + 56
k:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aB&6 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aD == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aE - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 1
	goto b
j:
	if o == 8 {
		goto s
	}
	if uint32(o) <= 2 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10362(m, c, l0+ae, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
l:
	if n != 10 {
		c = h
		o = n
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = v + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if x != 7 {
		c = w
		o = x
		goto j
	}
	f = w
	goto m
n:
	g = d
	goto c
a:
	return 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10361(m, T, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
t:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto u
	}
v:
	b = Fn11261(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if Z != 2 {
		g = b
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		g = b
		goto c
	}
	Fn11322(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
u:
	Fn10099(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto v
o:
	e = l0 + j
	goto d
q:
	B = l0 + j
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ai != 0 {
		e = B
		goto d
	}
	Fn10105(m, j, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = 25638056
	goto d
p:
	e = j
	goto d
g:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[80])))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = k
	goto r
}
func Fn10383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, u, K, L, N, v, O, w, i, f, P, Q, R, S, T int32
	var U, V, W, X, x, Y, Z, g, c, aa, y, ab, k, ac, ad, ae int32
	var af, ag, l, ah, ai, aj, ak, al, n, am, z, an, A, ao, ap, aq int32
	var j, B, C, ar, as, d, at, o, D, au, av, e, aw, ax, ay, az int32
	var aA, aB, h, aC, p, aD, aE, q, E, aF, aG, aH, r, aI, F, aJ int32
	var G, aK, aL, aM, aN, aO, aP, aQ, s, aR, H, aS, I, aT, aU, aV int32
	var t int32
	_, _ = U, aA
	J = m.G0
	b = J - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if K != 1 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch L {
	case 0:
		goto p
	case 1:
		goto g
	default:
	}
c:
	x = Fn10103(m, b+20, u, 2, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = x
	c = Z
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aa&28 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, _consts[81]))
	if y == 0 {
		goto q
	}
	k = y
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k == ac {
		goto s
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ad&8 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = Fn11551(m, af, k)
	a = m.M
	l = ag
k:
	if l != 0 {
		goto j
	}
	Fn10071(m, c, 8405036)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 != 0 {
		goto u
	}
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	A = an - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = aq
l:
	m.G0 = b + 32
	return t
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 != 0 {
		goto w
	}
x:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aP&6 == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aR == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = aV
	goto l
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = O + u
	i = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if i == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(w+8)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P != 0 {
		g = i
		c = f
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if Q&33554431 == 0 {
		g = i
		c = f
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = Fn9858(m, T, b+28, b+24, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Fn11878(m, 0, 8656905, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = 1
	if uint32(v) < uint32(N&15-v) {
		goto c
	}
	goto g
a:
	return 0
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if B&6 != 0 {
		goto y
	}
	switch B - 1 {
	case 0:
		goto z
	default:
		d = 0
	case 7:
		goto A
	}
b:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if at != 10 {
		e = g
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	D = o + 8
	au = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if au == 0 {
		e = D
		goto m
	}
	Fn10354(m, o, d, l1, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = D
n:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aE
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if E&65280 == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
o:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aI == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = aM + 56
	goto l
q:
	ab = Fn10033(m)
	a = m.M
	k = ab
	goto r
s:
	l = 1
	goto k
t:
	l = 0
	goto k
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto v
y:
	d = l0 + j
	goto b
A:
	C = l0 + j
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ar != 0 {
		d = C
		goto b
	}
	Fn10105(m, j, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = 25638056
	goto b
z:
	d = j
	goto b
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw&33554431 != 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[80])))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, e, e, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	h = e
	goto n
B:
	Fn10373(m, c, e, d, l1, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = e
	goto n
w:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto x
}
func Fn10764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, w, b, r, J, K, x, L, n, i, y, N, O, P, e int32
	var s, Q, R, o, z, j, S, T, f, k, U, V, W, X, A, Y int32
	var B, t, u, Z, aa, g, p, ab, ac, ad, l, ae, af, c, q, ag int32
	var C, ah, ai, h, aj, ak, D, al, am, v, an, E, ao, F, ap, aq int32
	var ar, as, at, G, au, H, av, aw, ax, ay, az int32
	var aA, aB, aC, aD int64
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto j
	}
	b = d
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r&3 != 0 {
		goto f
	}
	if r != 4 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J == 2 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = K
	t = l1 + 4
m:
	u = l0 + B
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if Z != 12 {
		g = u
		p = t
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	g = aa
	p = t
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab != 1 {
		c = g
		q = p
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac == 10 {
		c = g
		q = p
		goto c
	}
	Fn11872(m, 8, 8871748, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = Fn9465(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 111669149697
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
b:
	ar = *(*int32)(unsafe.Add(a, _consts[82]))
	if ar == l0 {
		goto n
	}
h:
	if b != d {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if at == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	H = au - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	Fn10763(m, l0, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn10491(m, l0, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.G0 = d + 16
	return ay
j:
	b = w
	goto k
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag == 10 {
		goto o
	}
	h = Fn9465(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	D = h
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if al&6 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	v = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if an == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
d:
	k = Fn9465(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149697
	aB = *(*int64)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if W != 1 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if X == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
	goto b
l:
	o = l1 + 4
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != 8 {
		B = z
		t = o
		goto m
	}
	j = l0 + z
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if S != 0 {
		c = j
		q = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if T != 4 {
		c = j
		q = o
		goto c
	}
	g = j
	p = o
	goto g
f:
	x = 0
	Fn11872(m, 8, 8871748, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto q
	}
	if i != 8 {
		goto r
	}
	y = l0 + n
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if N != 0 {
		f = y
		goto d
	}
	Fn10105(m, n, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	e = 25638056
	s = P
i:
	if s&255 != 4 {
		f = e
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q != 10 {
		f = e
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aA
	goto b
a:
	return 0
q:
	e = l0 + n
	s = i
	goto i
r:
	if i != 1 {
		e = x
		s = i
		goto i
	}
	f = n
	goto d
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ai
	goto p
n:
	Fn11613(m, l0, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn10774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, d, R, S, j, u, v, T, g, k, U, b, w, V, W, X int32
	var c, Y, Z, aa, ab, ac, ad, x, ae, af, ag, ah, ai, l, aj, y int32
	var ak, z, al, am, an, A, ao, ap, n, aq, B, ar, C, as, at, au int32
	var av, aw, o, ax, D, ay, E, az, aA, aB, p, aC, F, aD, G, aE int32
	var aF, q, aG, aH, H, aI, h, aJ, aK, I, aL, aM, aN, r, J, i int32
	var aO, K, aP, aQ, L, N, O, s, aR, t, aS, aT, e, P, aU, f int32
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + S
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if u != 6 {
		goto k
	}
	g = j
l:
	k = l0 + R
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if U != 8 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+60))
	c = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, d+12, V, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[55]))
	if Z == 0 {
		goto o
	}
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	x = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto q
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = af
b:
	m.G0 = d + 16
	return f
n:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == b {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + F
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	G = aD - F
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto d
	}
	Fn11600(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF != 2 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto s
	}
	H = q
t:
	if H != 0 {
		goto e
	}
	Fn10117(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&16 == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	I = aK - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto f
	}
	Fn11600(m, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[55]))
	if aM == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aN
	goto b
m:
	Fn10769(m, k, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ax == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ay - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aB
	goto b
c:
	A = 0
	Fn11878(m, A, 8758102, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aq == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ar - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = au
	goto b
v:
	Fn10101(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[55]))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aj == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = an
	goto b
k:
	switch u {
	case 0:
		goto v
	default:
		goto c
	case 10:
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if T != 6 {
		goto c
	}
	g = v + 8
	goto l
a:
	return 0
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn10091(m, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
q:
	Fn11600(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, _consts[83]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+q)))
	H = aH
	goto t
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = i + aO + 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 1 {
		goto w
	}
	O = K
x:
	s = O << 4
	aR = *(*int32)(unsafe.Add(a, _consts[84]))
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(aR-t) < uint32(s) {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = t + s
	e = t
	P = r
z:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	f = l1 + 28
	goto b
u:
	r = 2097928
	J = h
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	r = 0
	J = w
	goto j
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(i) {
		goto A
	}
	N = i
B:
	O = aQ + K - N
	goto x
A:
	N = L
	goto B
y:
	aS = Fn10060(m, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = aS
	P = r | 262144
	goto z
}
func Fn10852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, h, b, I, J, K, L, e, i, N, g, O, P, n, Q, o int32
	var R, p, S, T, U, V, W, X, q, Y, Z, aa, r, ab, ac, s int32
	var f, t, ad, u, ae, v, af, ag, w, j, ah, ai, aj, c, x, ak int32
	var y, z, al, am, A, an, ao, ap, aq, ar, as, d, at, B, au, C int32
	var av, D, aw, E, F, ax, ay, k, az, G, l int32
	var aA int64
	_, _, _, _ = Z, aj, al, ao
	H = m.G0
	h = H - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 0 {
		goto h
	}
	e = h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if N&260 != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if g == 0 {
		goto d
	}
	if g&1 != 0 {
		goto j
	}
	n = g
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 1 {
		goto l
	}
	o = 25643192
m:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	p = n + R<<2
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S == 3 {
		goto d
	}
	Fn11611(m, b, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(I)+56))
	m.T0[U].(func(*base.Module, int32, int32))(m, b, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[82]))
	if W == b {
		goto n
	}
o:
	Z = 25493620
	aa = *(*int32)(unsafe.Add(a, _consts[87]))
	r = aa - 1
	*(*int32)(unsafe.Add(a, _consts[87])) = r
	if r == 0 {
		goto p
	}
q:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ab == 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[86])) = l0
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s != 0 {
		goto t
	}
u:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j&134479872 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = b
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if as == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	B = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 26 {
		goto x
	}
	E = d
	F = C
y:
	if F&-1008 != 0 {
		goto b
	}
	Fn11215(m, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	ay = *(*int32)(unsafe.Add(a, _consts[55]))
	if ay != 0 {
		goto z
	}
	l = l1 + 28
e:
	m.G0 = h + 16
	return l
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + L
	goto i
j:
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	P = *(*int32)(unsafe.Add(a, uint32(O+g)))
	n = P
	goto k
l:
	o = 25643196
	goto m
a:
	return 0
n:
	X = *(*int32)(unsafe.Add(a, _consts[55]))
	if X != 0 {
		goto A
	}
	q = e
B:
	Fn11613(m, b, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
A:
	q = 0
	goto B
p:
	*(*int32)(unsafe.Add(a, _consts[87])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
r:
	Fn10114(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto s
t:
	f = b + 48
	t = s
C:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if ad == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ae - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	w = t - 1
	if w != 0 {
		f = f + 16
		t = w
		goto C
	}
	goto u
v:
	if j&134217728 != 0 {
		goto D
	}
E:
	if j&262144 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	goto c
D:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10122(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto E
F:
	aj = 25638368
	c = *(*int32)(unsafe.Add(a, _consts[89]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[89])) = x
	aA = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, _consts[85])) = aA
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = ak - c
	if y == 16384 {
		goto G
	}
	A = *(*int32)(unsafe.Add(a, _consts[90]))
	if 31 < uint32(A) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[91]))
	if y == an {
		ao = 25639492
		ap = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
		*(*int32)(unsafe.Add(a, _consts[90])) = A + 1
		*(*int32)(unsafe.Add(a, _consts[92])) = c
		goto c
	}
g:
	Fn9443(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
G:
	z = *(*int32)(unsafe.Add(a, _consts[93]))
	if 31 < uint32(z) {
		goto g
	}
	al = 25639500
	am = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int32)(unsafe.Add(a, _consts[93])) = z + 1
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	goto c
w:
	Fn11804(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
x:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if av&2 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	F = aw
	goto y
z:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if az == 149 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = k
	G = 25638744
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	l = G
	goto e
}
func Fn11312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, P, p, Q, R, S, e, T, U, V, W, X, b, Y, Z int32
	var aa, ab, ac, ad, ae, h, af, ag, q, ah, ai, aj, c, ak, al, am int32
	var an, r, s, t, i, u, ao, v, ap, w, x, f, aq, ar, y, as int32
	var at, au, z, A, B, g, av, C, aw, ax, ay, D, E, az, F, G int32
	var H, I, j, J, K, L, N, O, aA, k, l int32
	var d int64
	_, _, _, _ = R, U, W, at
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&4 != 0 {
		goto h
	}
	if n&8 != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+(ap|l1)<<2)))
	if w != -1 {
		goto j
	}
k:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(as) < uint32(ao) {
		goto b
	}
	at = Fn11295(m, l0, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = z * 24
	g = A + B
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = (av | l1) << 2
	aw = *(*int32)(unsafe.Add(a, uint32(A+C)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ax+C))) = B
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ay <= l1 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az + 1
	k = g
n:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	l = k
d:
	return l
c:
	F = l1 << 4
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(H) < uint32(l1) {
		goto o
	}
e:
	N = 1
	O = l1 + N
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA + N
	k = F + G
	goto n
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(o) {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto c
	}
	if uint32(e) <= uint32(int32(uint32(l1)>>1)) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(T) <= uint32(int32(uint32(e)>>1)) {
		goto f
	}
	U = Fn11267(m, l0, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = P + l1<<4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Q != 0 {
		l = p
		goto d
	}
	R = Fn11274(m, l0, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return 0
f:
	if uint32(e) <= uint32(o) {
		goto q
	}
r:
	W = Fn11274(m, l0, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e << 1
	goto r
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(b) {
		goto s
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ah&128 != 0 {
		goto t
	}
	if b == 8 {
		goto u
	}
	am = Fn9490(m, b<<5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = am
v:
	s = 0
	t = s - b<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = b << 3
	u = r + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if i == s {
		goto b
	}
	base.MemoryFill(m, u+t<<2, int32(255), i)
	goto b
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Y&128 != 0 {
		goto w
	}
	if b == 8 {
		goto x
	}
	ad = Fn9490(m, b<<4|8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ad
g:
	af = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = h - ag<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(q-8))) = -1
	goto c
w:
	Z = Fn9441(m, b<<4|8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto g
x:
	ab = Fn9474(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = ab
	goto g
t:
	ai = Fn9441(m, b<<5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = ai
	goto v
u:
	c = Fn9477(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	al = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(al)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
	goto b
j:
	x = w
y:
	f = x + v
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == aq {
		goto z
	}
A:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != -1 {
		x = y
		goto y
	}
	goto k
z:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ar == 0 {
		l = f
		goto d
	}
	goto A
l:
	D = l1 + 1
	if D < l1 {
		goto B
	}
	E = D
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	goto m
B:
	E = 2147483647
	goto C
o:
	I = H << 4
	j = I + G + 8
	J = F - I
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	K = 16
	L = J - K
	if L != 0 {
		j = j + K
		J = L
		goto D
	}
	goto e
	goto e
}
func Fn11317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, ao, c, L, ap, N, r, s, aq, l, t, u, j, v, O, w int32
	var f, x, P, y, ar, z, as, A, B, C, Q, R, S, D, T, E int32
	var n, F, G, e, H, b, o, at, g, au, av, aw, ax, ay, az, aA int32
	var aB, U, aC, V, aD, W, aE, aF, aG, aH, X, Y, k, aI, aJ, I int32
	var J, aK, p, d, Z, aa, aL, ab, h, K, ac, ad, aM, aN, ae, af int32
	var ag, i, aO, ah, ai, aj, aP, ak, al, am, an, aQ, aR, aS, aT, aU int32
	var aV int32
	q = 0
	ao = m.G0
	c = ao - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == q {
		goto i
	}
	r = L
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(s+(aq|r)<<2)))
	if l == -1 {
		goto a
	}
	t = l + s
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if l1 == u {
		e = u
		H = l
		b = t
		o = q
		goto e
	}
	v = u
	w = l
	x = t
	y = q
	j = v
	O = w
	f = x
	P = y
k:
	if j == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ar != r {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != as {
		goto b
	}
	A = 0
	if z == A {
		E = A
		goto f
	}
	B = j + 16
	C = l1 + 16
	Q = z
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if R == S {
		goto m
	}
	E = R - S
f:
	if E != 0 {
		goto b
	}
	e = j
	H = O
	b = f
	o = P
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if at == 12 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto d
	}
	if U&128 != 0 {
		goto o
	}
	Fn9443(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aE+(aF|aG)<<2))) = W
q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aH - X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = Y - X
	aI = base.I32_div_u_s(H, int32(24))
	if k != aI {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if k == 0 {
		d = k
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = k
	J = aJ + Y*24 - 40
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aK != 0 {
		d = I
		goto h
	}
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	if p != 0 {
		I = p
		J = J - 24
		goto r
	}
	d = p
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(Z) < uint32(d) {
		goto s
	}
	aa = d
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aL == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[96]))
	if ab == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	K = 12
	ac = ab * K
	ad = ac - K
	aM = base.I32_div_u_s(ad, K)
	if aM&1 == 0 {
		goto u
	}
	ag = h
v:
	if uint32(ad) < 12 {
		goto c
	}
	i = ag
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == aO {
		goto x
	}
y:
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if l0 == aP {
		goto z
	}
A:
	an = i + 24
	if an != h+ac {
		i = an
		goto w
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aQ != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
a:
	m.G0 = c + 16
	return
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn11775(m, l1+16, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	r = N
	goto j
C:
	e = G
	H = n
	b = F
	o = f
	goto e
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == -1 {
		goto a
	}
	F = n + s
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G != l1 {
		v = G
		w = n
		x = F
		y = f
		j = v
		O = w
		f = x
		P = y
		goto k
	}
	goto C
m:
	D = 1
	T = Q - D
	if T != 0 {
		B = B + D
		C = C + D
		Q = T
		goto l
	}
	E = A
	goto f
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if au == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if av != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB | 32
	goto a
D:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[az].(func(*base.Module, int32))(m, c)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto E
	}
g:
	return
o:
	Fn28045(m, e)
	a = m.M
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	goto q
s:
	aa = Z
	goto t
u:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aN {
		goto F
	}
G:
	ag = h + 12
	goto v
F:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ae) < uint32(d) {
		goto H
	}
	af = d
I:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = af
	goto G
H:
	af = ae
	goto I
x:
	ah = i + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ai) < uint32(d) {
		goto J
	}
	aj = d
K:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
	goto y
J:
	aj = ai
	goto K
z:
	ak = i + 16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(al) < uint32(d) {
		goto L
	}
	am = d
M:
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	goto A
L:
	am = al
	goto M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aU].(func(*base.Module, int32))(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn11571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, i, j, r, s, t, I, k, u, J, g, K, L, N, O int32
	var v, P, w, Q, d, x, R, S, y, z, l, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, c, ad, ae, af, ag, A, ah, ai, e, B, aj int32
	var ak, al, C, D, n, am, an, ao, ap, aq, ar, as, at, au, av, f int32
	var aw, h, ax, E, ay, az, aA, aB, aC, aD, o int32
	var p, aE, F, q, aF, G float64
	H = m.G0
	b = H - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+248))
	if j != 0 {
		goto j
	}
	Fn11569(m, i)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = 0
g:
	m.G0 = b + 32
	return o
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r&65280 == 0 {
		g = l1
		goto h
	}
	if r&255 == 10 {
		goto k
	}
	k = l1
l:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	g = k
h:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = 0
	Fn10039(m, P, l0, i, b+16, v, b, w, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = b + 16
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 10 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ai + 8
	goto m
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = s + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if I == 0 {
		g = t
		goto h
	}
	k = t
	goto l
a:
	return 0
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = ax - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if E == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA&-1008 == 0 {
		goto p
	}
i:
	Fn11805(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = h
	goto g
q:
	e = b + 16
r:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if base.B2i32(B != 10) == 0 {
		goto s
	}
	switch B - 3 {
	case 0:
		goto e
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
	default:
	}
z:
	f = 0
b:
	Fn11805(m, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = f
	goto d
n:
	switch x - 3 {
	case 0:
		goto f
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	default:
	}
G:
	c = 0
c:
	Fn11805(m, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l2 == 0 {
		h = c
		goto d
	}
	if c == 0 {
		h = c
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[55]))
	if ae != 0 {
		h = c
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = 0
	Fn10039(m, af, l0, ag, b+16, 1, b, A, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
F:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c = base.B2i32(ac != 0)
	goto c
E:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if Y == 3283 {
		goto H
	}
	Z = Fn11669(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto c
D:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	c = base.B2i32(V != 0)
	goto c
f:
	c = 1
	goto c
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if 1 < uint32(z) {
		goto f
	}
	l = 0
	if z == l {
		c = l
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if T == 48 {
		c = l
		goto c
	}
	goto f
B:
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(p, p) != 0 {
		goto I
	}
	F = p
J:
	if base.F64_ne(F, float64(0)) != 0 {
		goto f
	}
	goto G
A:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	c = base.B2i32(R != 0)
	goto c
I:
	Fn11645(m, 18)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(d)))
	F = aE
	goto J
H:
	c = 1
	goto c
s:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	e = aj + 8
	goto r
y:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	f = base.B2i32(av != 0)
	goto b
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if ar == 3283 {
		goto K
	}
	as = Fn11669(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	f = base.B2i32(ao != 0)
	goto b
e:
	f = 1
	goto b
v:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 1 < uint32(D) {
		goto e
	}
	n = 0
	if D == n {
		f = n
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if am == 48 {
		f = n
		goto b
	}
	goto e
u:
	q = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(q, q) != 0 {
		goto L
	}
	G = q
M:
	if base.F64_ne(G, float64(0)) != 0 {
		goto e
	}
	goto z
t:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	f = base.B2i32(ak != 0)
	goto b
L:
	Fn11645(m, 18)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(e)))
	G = aF
	goto M
K:
	f = 1
	goto b
o:
	Fn11600(m, l0)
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
	o = h
	goto g
p:
	Fn11215(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn11673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, e, n, J, K, L, N, b, O, P, c, o, Q, p, k, q int32
	var h, R, S, T, r, U, s, V, W, X, Y, Z, t, aa, ab, ac int32
	var ad, ae, af, u, ag, v, w, ah, ai, x, aj, ak, al, am, an, ao int32
	var y, ap, z, aq, l, i, j, f, ar, A, B, as, g, C, at, au int32
	var av, aw, D, E, ax, F, ay, az, G, aA, H, aB, aC, d int32
	I = m.G0
	e = I - 16
	m.G0 = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 4 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if K != 4 {
		b = l1
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = N & L
d:
	d = 0
b:
	m.G0 = e + 16
	return d
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 10 {
		goto l
	}
	c = l2
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch o - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if o != 8 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	if t == 0 {
		goto e
	}
	aa = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, b, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = 0
		goto b
	}
e:
	ac = Fn11640(m, b, e+15)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if ae != 1 {
		v = ac
		goto i
	}
	Fn11659(m, 9273732, b, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = -1
	if l0 == b {
		d = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = u
	goto b
k:
	if n != 10 {
		b = l1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = J + 8
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = P + 8
	goto m
f:
	f = Fn9490(m, i&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if as != 0 {
		goto p
	}
	F = A
q:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(F+f)+16)) = uint8(ay)
	if l0 != b {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9443(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto d
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 4 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ap
s:
	if l0 == b {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = z & v
	goto d
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	v = ag
	goto i
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q != 6 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(k) < uint32(h) {
		goto v
	}
	if k != 1 {
		goto w
	}
	if h != 1 {
		l = b
		i = h
		j = c
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if l0 != b {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9443(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(R&S&255<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	goto d
v:
	l = c
	i = k
	j = b
	goto f
w:
	l = b
	i = h
	j = c
	goto f
a:
	return 0
r:
	if w != 8 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	x = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	if x == 0 {
		goto j
	}
	aj = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, b, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = 0
		goto b
	}
j:
	al = Fn11640(m, c, e+14)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if an != 1 {
		z = al
		goto s
	}
	Fn11659(m, 9273732, b, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = -1
	if l0 == b {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = y
	goto b
t:
	Fn11805(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
p:
	g = 16
	C = B
x:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+g))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+C))))
	aw = au & av
	*(*uint8)(unsafe.Add(a, uint32(g+f))) = uint8(aw)
	D = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(g-15) < uint32(ax) {
		g = D
		C = E
		goto x
	}
	F = D - 16
	goto q
}
func Fn11674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, e, n, J, K, L, N, b, O, P, c, o, Q, p, k, q int32
	var h, R, S, T, r, U, s, V, W, X, Y, Z, t, aa, ab, ac int32
	var ad, ae, af, u, ag, v, w, ah, ai, x, aj, ak, al, am, an, ao int32
	var y, ap, z, aq, l, i, j, f, ar, A, B, as, g, C, at, au int32
	var av, aw, D, E, ax, F, ay, az, G, aA, H, aB, aC, d int32
	I = m.G0
	e = I - 16
	m.G0 = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 4 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if K != 4 {
		b = l1
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = N ^ L
d:
	d = 0
b:
	m.G0 = e + 16
	return d
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 10 {
		goto l
	}
	c = l2
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch o - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if o != 8 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	if t == 0 {
		goto e
	}
	aa = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, b, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = 0
		goto b
	}
e:
	ac = Fn11640(m, b, e+15)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if ae != 1 {
		v = ac
		goto i
	}
	Fn11659(m, 9006629, b, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = -1
	if l0 == b {
		d = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = u
	goto b
k:
	if n != 10 {
		b = l1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = J + 8
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = P + 8
	goto m
f:
	f = Fn9490(m, i&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if as != 0 {
		goto p
	}
	F = A
q:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(F+f)+16)) = uint8(ay)
	if l0 != b {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9443(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto d
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 4 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ap
s:
	if l0 == b {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = z ^ v
	goto d
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	v = ag
	goto i
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q != 6 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(k) < uint32(h) {
		goto v
	}
	if k != 1 {
		goto w
	}
	if h != 1 {
		l = b
		i = h
		j = c
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if l0 != b {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9443(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32((R^S)&255<<2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	goto d
v:
	l = c
	i = k
	j = b
	goto f
w:
	l = b
	i = h
	j = c
	goto f
a:
	return 0
r:
	if w != 8 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	x = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	if x == 0 {
		goto j
	}
	aj = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, b, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = 0
		goto b
	}
j:
	al = Fn11640(m, c, e+14)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if an != 1 {
		z = al
		goto s
	}
	Fn11659(m, 9006629, b, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = -1
	if l0 == b {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = y
	goto b
t:
	Fn11805(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
p:
	g = 16
	C = B
x:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+g))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+C))))
	aw = au ^ av
	*(*uint8)(unsafe.Add(a, uint32(g+f))) = uint8(aw)
	D = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(g-15) < uint32(ax) {
		g = D
		C = E
		goto x
	}
	F = D - 16
	goto q
}
func Fn11931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, N, p, O, c, P, q, r, k, Q, s, t, u, v, w int32
	var R, S, T, x, U, V, W, y, X, Y, Z, aa, ab, l, z, A int32
	var B, ac, ad, C, D, b, e, ae, af, ag, E, h, F, ah, G, ai int32
	var aj, H, i, I, ak, J, al, n, am, an, ao, ap, aq, ar, K, j int32
	var as, o, at, au, av, aw, ax, ay, L, f int32
	_, _, _, _ = aa, ad, ap, ax
	g = m.G0
	d = g + -64
	m.G0 = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+360)))
	if N != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	if p < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if O != 0 {
		goto e
	}
	c = Fn9441(m, 131092)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 131072
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	r = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	k = Fn12026(m, p, r, q)
	a = m.M
	if k < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = c
m:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		l = z
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if A != 0 {
		goto n
	}
	B = l1 + 364
o:
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = l
	if k != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	ad = Fn12030(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+372)) = -1
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if C != 0 {
		goto p
	}
	o = 0
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	if 0 <= at {
		L = o
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 16
	Fn11928(m, 3, 8754750, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = Fn11319(m, l0+16444, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	f = -1
c:
	m.G0 = d - -64
	return f
d:
	f = 0
	goto c
a:
	return 0
l:
	Q = *(*int32)(unsafe.Add(a, _consts[99]))
	if 2 <= Q {
		goto r
	}
s:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == c {
		goto g
	}
	Fn28045(m, y)
	a = m.M
g:
	Fn28045(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X + 16
	Fn11928(m, 3, 8754750, g+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = Fn11319(m, l0+16444, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = -1
	goto c
r:
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	if t == 0 {
		goto t
	}
	v = t
u:
	if uint32(s) <= 76 {
		goto v
	}
	w = 0
w:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[65]))))
	S = *(*int32)(unsafe.Add(a, uint32(v)+20))
	T = Fn27883(m, R+24459168, S)
	a = m.M
	x = Fn9520(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = x
	Fn11928(m, 2, 8580673, g+-16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn28045(m, x)
	a = m.M
	goto s
t:
	u = 25711880
	*(*int32)(unsafe.Add(a, _consts[64])) = u
	v = u
	goto u
v:
	w = s
	goto w
n:
	B = A
	goto o
f:
	if L != 0 {
		f = -1
		goto c
	}
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = C
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch ae {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if e != 0 {
		b = e
		goto h
	}
i:
	j = 0
j:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if as != 0 {
		L = j
		goto f
	}
	o = j
	goto q
z:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = K
	j = K
	goto j
b:
	Fn28045(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = e
	if e != 0 {
		b = e
		goto h
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F - h
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + h
	goto i
k:
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	switch n {
	case 0, 6:
		j = base.B2i32(n != 0) & base.B2i32(n != 6)
		goto j
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am + 16
	Fn11928(m, 3, 8754750, g+-48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = Fn11319(m, l0+16444, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = -1
	goto c
y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = 0
	i = Fn12025(m, D, ai, aj, H)
	a = m.M
	if i < H {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I - i
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al + i
	goto i
x:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = 0
	h = Fn12025(m, D, af, ag, E)
	a = m.M
	if h < E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != h {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == b {
		goto b
	}
	Fn28045(m, G)
	a = m.M
	goto b
B:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == b {
		goto b
	}
	Fn28045(m, J)
	a = m.M
	goto b
}
func Fn12086(m *base.Module) {
	a := m.M
	var Y, b, x, c, d, y, H, k, I, J, z, Z, K, aa, ab, p int32
	var L, N, ac, q, O, P, ad, ae int32
	var af, l, r, s, A, B, n, Q, R, S, T, U, C, V, e, t int64
	var u, g, h, D, E, W, f, v, w, i, j, F, G, ag, o, X int64
	Y = m.G0
	b = Y - 48
	m.G0 = b
	af = *(*int64)(unsafe.Add(a, _consts[100]))
	x = b + 28
	l = af
	r = 1
g:
	s = int64(1) << (uint(r) % 64)
	if l&s == 0 {
		o = l
		goto a
	}
	A = *(*int64)(unsafe.Add(a, _consts[101]))
	if A&s != 0 {
		o = l
		goto a
	}
	B = l & (s ^ -1)
	*(*int64)(unsafe.Add(a, _consts[100])) = B
	c = base.I32_wrap_i64(r)
	d = c * 136
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	if y == 3205 {
		o = B
		goto a
	}
	if y == 0 {
		goto h
	}
	n = 1
	k = 9
	Q = 0
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+25688084+int32(uint32(k-8)>>3)))))
	J = 1
	if int32(uint32(I)>>(uint((k-J)&7)%32))&J != 0 {
		goto j
	}
	R = 0
k:
	S = R | Q
	if n != 63 {
		goto l
	}
	U = S | A
	*(*int64)(unsafe.Add(a, _consts[101])) = U
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	if z&1073741824 == 0 {
		goto m
	}
n:
	if z&4 != 0 {
		goto o
	}
	if z < 0 {
		goto p
	}
q:
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
r:
	*(*int64)(unsafe.Add(a, _consts[101])) = A
	Fn12086(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, _consts[100]))
	o = ag
a:
	X = r + 1
	if X != 64 {
		l = o
		r = X
		goto g
	}
	m.G0 = b + 48
	return
h:
	if int32(1)<<(uint(c)%32)&277217280 != 0 {
		goto s
	}
	H = 0
t:
	if H != 0 {
		o = B
		goto a
	}
	Fn27787(m, c|128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = base.B2i32(uint32(c) <= 28)
	goto t
j:
	R = int64(1) << (uint(n) % 64)
	goto k
l:
	if int32(uint32(I)>>(uint(k&7)%32))&1 != 0 {
		goto u
	}
	T = 0
v:
	n = n + 2
	k = k + 2
	Q = T | S
	goto i
u:
	T = int64(2) << (uint(n) % 64)
	goto v
m:
	*(*int64)(unsafe.Add(a, _consts[101])) = U | s
	goto n
o:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 42
	Z = Fn12060(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x))) = C
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = C
	K = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	if ab < K {
		goto w
	}
x:
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, c, b+8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = 0
	V = 0
	e = 1
	p = 25688352
	t = V
	u = V
y:
	L = *(*int32)(unsafe.Add(a, uint32(p-136)))
	if L == 3205 {
		goto z
	}
	if L == 0 {
		g = t
		h = u
		goto c
	}
	g = int64(1)<<(uint(e)%64) | t
	h = u
c:
	if e != 63 {
		goto A
	}
	m.Gophper.Sig_watch(m, g, h)
	a = m.M
	goto x
z:
	g = t
	h = u | int64(1)<<(uint(e)%64)
	goto c
A:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 3205 {
		goto B
	}
	D = g
	E = h | int64(2)<<(uint(e)%64)
d:
	e = e + 2
	p = p + 272
	t = D
	u = E
	goto y
B:
	if N == 0 {
		D = g
		E = h
		goto d
	}
	D = int64(2)<<(uint(e)%64) | g
	E = h
	goto d
b:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = 0
	W = 0
	f = 1
	q = 25688352
	v = W
	w = W
C:
	O = *(*int32)(unsafe.Add(a, uint32(q-136)))
	if O == 3205 {
		goto D
	}
	if O == 0 {
		i = v
		j = w
		goto e
	}
	i = int64(1)<<(uint(f)%64) | v
	j = w
e:
	if f != 63 {
		goto E
	}
	m.Gophper.Sig_watch(m, i, j)
	a = m.M
	goto q
D:
	i = v
	j = w | int64(1)<<(uint(f)%64)
	goto e
E:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P != 3205 {
		goto F
	}
	F = i
	G = j | int64(2)<<(uint(f)%64)
f:
	f = f + 2
	q = q + 272
	v = F
	w = G
	goto C
F:
	if P == 0 {
		F = i
		G = j
		goto f
	}
	F = int64(2)<<(uint(f)%64) | i
	G = j
	goto f
}
func Fn12759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, bf, ak, g, al, y, z, am, bg, an, h, A, ao, B, C, ap int32
	var bh, aq, i, c, D, ar, j, as, bi, at, au, av, bj, bk, aw, E int32
	var bl, bm, F, ax, G, H, ay, bn, az, k, bo, bp, bq, l, d, br int32
	var I, aA, J, aB, aC, aD, bs, bt, aE, n, aF, K, L, aG, bu, aH int32
	var o, N, aI, O, P, aJ, bv, aK, p, Q, aL, R, S, aM, bw, aN int32
	var q, r, aO, s, bx, aP, by, aQ, t, u, aR, T, U, bz, bA, aS int32
	var bB, aT, aU, aV, aW, V, aX, W, X, bC, bD, aY, bE, aZ, a0, a1 int32
	var a2, v, Y, bF, bG, w, b, bH, a3, a4, bI, bJ, Z, aa, ab, ac int32
	var ad, a5, bK, a6, e, a7, bL, a8, ae, af, ag, ah, ai, a9, bM, ba int32
	var f, bb, x, bc, bN, bd, bO, bP, bQ, be, bR, bS, bT, bU int32
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bf != 0 {
		goto a
	}
	if 2 <= uint32(l3) {
		goto u
	}
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if g == 0 {
		goto p
	}
	al = 8709582
	if g == al {
		goto w
	}
	if g == 0 {
		goto x
	}
	y = g
	z = al
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if am != bg {
		goto z
	}
	an = 1
	if am != 0 {
		y = y + an
		z = z + an
		goto y
	}
	h = 1
h:
	if h != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ao = 8949749
	if A == ao {
		goto A
	}
	if A == 0 {
		goto B
	}
	B = A
	C = ao
C:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ap != bh {
		goto D
	}
	aq = 1
	if ap != 0 {
		B = B + aq
		C = C + aq
		goto C
	}
	i = 1
i:
	if i == 0 {
		l = l1
		d = l2
		goto E
	}
p:
	if l2 <= 0 {
		goto a
	}
	c = 0
F:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if D != 32 {
		goto G
	}
H:
	ar = c + 1
	if l2 != ar {
		c = ar
		goto F
	}
	j = l2
I:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if bi == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)+68))
	if au == 0 {
		goto q
	}
	av = au
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[av].(func(*base.Module, int32, int32, int32))(m, bj, l1, j)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
q:
	aw = l1 + j
	E = l2 - j
L:
	if E <= 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if bl&67117056 != 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, _consts[104]))
	if bm == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ax = 8949749
	if F == ax {
		goto M
	}
	if F == 0 {
		goto N
	}
	G = F
	H = ax
O:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ay != bn {
		goto P
	}
	az = 1
	if ay != 0 {
		G = G + az
		H = H + az
		goto O
	}
	k = 1
j:
	if k != 0 {
		goto Q
	}
R:
	Fn12745(m, l0, 8632053)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
r:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < bq {
		goto a
	}
	l = aw
	d = E
E:
	if l3 != 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if br != 0 {
		goto k
	}
	if 0 < d {
		goto S
	}
T:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if aE == 0 {
		goto b
	}
	if aE != 60 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if n == 0 {
		goto b
	}
	aF = 8709582
	if n == aF {
		goto U
	}
	if n == 0 {
		goto V
	}
	K = n
	L = aF
W:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aG != bu {
		goto X
	}
	aH = 1
	if aG != 0 {
		K = K + aH
		L = L + aH
		goto W
	}
	o = 1
l:
	if o != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aI = 8949749
	if N == aI {
		goto Y
	}
	if N == 0 {
		goto Z
	}
	O = N
	P = aI
aa:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aJ != bv {
		goto ab
	}
	aK = 1
	if aJ != 0 {
		O = O + aK
		P = P + aK
		goto aa
	}
	p = 1
m:
	if p != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aL = 8411944
	if Q == aL {
		goto ac
	}
	if Q == 0 {
		goto ad
	}
	R = Q
	S = aL
ae:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aM != bw {
		goto af
	}
	aN = 1
	if aM != 0 {
		R = R + aN
		S = S + aN
		goto ae
	}
	q = 1
n:
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto e
	}
	if r == 0 {
		goto ag
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aO != 0 {
		goto ah
	}
ai:
	by = *(*int32)(unsafe.Add(a, uint32(r)+44))
	aQ = by
aj:
	t = aQ
ak:
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if u == 0 {
		goto e
	}
	aR = 9075922
	if u != aR {
		goto al
	}
am:
	aV = 0
an:
	aW = aV
ao:
	if aW == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)+52))
	aX = 9075899
	if V != aX {
		goto ap
	}
aq:
	a1 = 0
ar:
	a2 = a1
as:
	if a2 == 0 {
		goto b
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if v == 0 {
		goto d
	}
	Y = 0
	if v == Y {
		w = Y
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bF == 18 {
		w = Y
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = bG
s:
	if w != 0 {
		goto at
	}
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if bI != 1 {
		goto av
	}
aw:
	Z = -212
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[105])))
	if aa == ab {
		goto ay
	}
	if aa == 0 {
		goto az
	}
	if ab == 0 {
		goto aA
	}
	ac = aa
	ad = ab
aB:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a5 != bK {
		goto aC
	}
	a6 = 1
	if a5 != 0 {
		ac = ac + a6
		ad = ad + a6
		goto aB
	}
	e = 1
f:
	if e != 0 {
		goto d
	}
	a7 = Z + 4
	if a7 != 0 {
		Z = a7
		goto ax
	}
	x = 1
o:
	bc = x
aD:
	if bc <= 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if bd == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bd].(func(*base.Module, int32, int32, int32))(m, bO, l, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	return
a:
	return
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, bT, l1, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	goto a
u:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+100))
	if ak != 0 {
		goto aE
	}
	goto v
w:
	h = 1
	goto h
x:
	h = 0
	goto h
z:
	h = 0
	goto h
A:
	i = 1
	goto i
B:
	i = 0
	goto i
D:
	i = 0
	goto i
t:
	if c == 0 {
		aw = l1
		E = l2
		goto L
	}
	j = c
	goto I
G:
	if D == 11 {
		goto t
	}
	if uint32((D-14)&255) < 251 {
		goto t
	}
	goto H
J:
	at = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if at != 0 {
		av = at
		goto K
	}
	goto q
c:
	return
M:
	k = 1
	goto j
N:
	k = 0
	goto j
P:
	k = 0
	goto j
Q:
	Fn12744(m, l0, 8632053)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	goto R
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bQ)+68))
	if be == 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, bR, l, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	return
d:
	bc = 0
	goto aD
S:
	I = l
	aA = d
aF:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J != 32 {
		goto aG
	}
aH:
	aC = 1
	aD = aA - aC
	if aD != 0 {
		I = I + aC
		aA = aD
		goto aF
	}
	goto T
aG:
	aB = -1
	if J == 11 {
		x = aB
		goto o
	}
	if uint32((J-14)&255) < 251 {
		x = aB
		goto o
	}
	goto aH
b:
	x = 1
	goto o
U:
	o = 1
	goto l
V:
	o = 0
	goto l
X:
	o = 0
	goto l
Y:
	p = 1
	goto m
Z:
	p = 0
	goto m
ab:
	p = 0
	goto m
ac:
	q = 1
	goto n
ad:
	q = 0
	goto n
af:
	q = 0
	goto n
ag:
	t = 0
	goto ak
ah:
	s = aO
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bx == 14 {
		aQ = s
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aP != 0 {
		s = aP
		goto aI
	}
	goto ai
al:
	if u == 0 {
		goto aJ
	}
	T = u
	U = aR
aK:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[106]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[106]))))
	aT = bA - bB
	if aT != 0 {
		aV = aT
		goto an
	}
	aU = 1
	if aS != 0 {
		T = T + aU
		U = U + aU
		goto aK
	}
	goto am
aJ:
	aW = -1
	goto ao
ap:
	if V == 0 {
		goto aL
	}
	W = V
	X = aX
aM:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[106]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[106]))))
	aZ = bD - bE
	if aZ != 0 {
		a1 = aZ
		goto ar
	}
	a0 = 1
	if aY != 0 {
		W = W + a0
		X = X + a0
		goto aM
	}
	goto aq
aL:
	a2 = -1
	goto as
aN:
	if b == 0 {
		goto aO
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = base.B2i32(bL == 3)
aP:
	if a8 != 0 {
		goto d
	}
	ae = -212
aQ:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[105])))
	if af == ag {
		goto aR
	}
	if af == 0 {
		goto aS
	}
	if ag == 0 {
		goto aT
	}
	ah = af
	ai = ag
aU:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a9 != bM {
		goto aV
	}
	ba = 1
	if a9 != 0 {
		ah = ah + ba
		ai = ai + ba
		goto aU
	}
	f = 1
g:
	if f != 0 {
		goto d
	}
	bb = ae + 4
	if bb != 0 {
		ae = bb
		goto aQ
	}
	goto b
at:
	b = w
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bH != 8 {
		goto aN
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a3 != 0 {
		b = a3
		goto aW
	}
	goto au
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	if bJ != 0 {
		goto d
	}
	goto aw
ay:
	e = 1
	goto f
az:
	e = 0
	goto f
aA:
	e = 0
	goto f
aC:
	e = 0
	goto f
aO:
	a8 = 0
	goto aP
aR:
	f = 1
	goto g
aS:
	f = 0
	goto g
aT:
	f = 0
	goto g
aV:
	f = 0
	goto g
}
func Fn13729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, g, ap, H, e, n, I, J, K, L, aq, j, w, k, ar int32
	var N, o, x, as, y, at, O, P, au, Q, p, z, av, A, aw, R int32
	var S, ax, T, U, ay, V, q, W, az, X, aA, Y, r, B, aB, C int32
	var aC, Z, aa, aD, ab, s, D, aE, E, aF, ac, ad, aG, ae, aH, aI int32
	var af, aJ, ag, ah, aK, ai, aL, aM, aN, t, u, F, f, aO, aP, aQ int32
	var aR, aj, aS, h, ak, aT, aU, aV, al, l, v, i, aW, am, aX, G int32
	var an, aY, ao, b int32
	d = 0
	c = m.G0
	g = c + -64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	if l0 == d {
		b = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 62 {
		b = d
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = base.B2i32(H == 63)
	n = l1 - e
	if 39 < n {
		b = d
		goto a
	}
	if n != 0 {
		goto g
	}
h:
	I = c + -48
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(I+n))) = uint8(J)
	K = 43
	L = Fn28014(m, I, K)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aq == K {
		goto i
	}
	j = J
j:
	if j == 0 {
		goto k
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ai)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aL == ai {
		b = d
		goto a
	}
	Fn13730(m, c+-52, c+-56, c+-48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	Fn13730(m, c+-52, c+-56, j+1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if u == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if F != 0 {
		goto n
	}
	f = d
o:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	if u == aO {
		goto p
	}
q:
	if f == 1800 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	if u == aQ {
		goto s
	}
t:
	f = f + 120
	goto o
a:
	m.G0 = g - -64
	return b
g:
	base.MemoryCopy(m, c+-48, l0+base.B2i32(H == 63), n)
	goto h
c:
	b = 1
	goto a
b:
	v = 1
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + v
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l2+i<<(uint(v)%32))+4)) = uint16(aW)
	if i == 0 {
		b = v
		goto a
	}
	am = l2 + 4
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(am+i<<1))))
	G = am
	an = i
u:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if aX != aY {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto c
n:
	aj = *(*int32)(unsafe.Add(a, uint32(F)+960))
	if aj == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)+968))
	h = aS
	ak = aj
x:
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT != u {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if aU != t {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if aV != 0 {
		l = h
		goto b
	}
	goto c
y:
	l = f + 23324160
	goto b
f:
	l = k + 23324160
	goto b
i:
	j = L
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if w == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)+960))
	if ay == 0 {
		goto A
	}
	V = w
	q = d
	W = 0
B:
	az = *(*int32)(unsafe.Add(a, uint32(V)+968))
	X = az + q
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if Y != 0 {
		goto C
	}
D:
	s = c + -48
	D = aA
E:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	E = Fn15868(m, aE)
	a = m.M
	aF = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ac = Fn15868(m, aF)
	a = m.M
	if E != ac {
		ae = ac
		goto F
	}
	ad = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aG != 0 {
		s = s + ad
		D = D + ad
		goto E
	}
	ae = E
F:
	if E-ae != 0 {
		goto G
	}
H:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+968))
	af = aI + q
	aJ = *(*int32)(unsafe.Add(a, uint32(af+36)))
	if aJ != 0 {
		l = af
		goto b
	}
	goto c
z:
	k = d
I:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	if N != 0 {
		goto J
	}
K:
	p = c + -48
	z = ar
L:
	av = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = Fn15868(m, av)
	a = m.M
	aw = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	R = Fn15868(m, aw)
	a = m.M
	if A != R {
		T = R
		goto M
	}
	S = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax != 0 {
		p = p + S
		z = z + S
		goto L
	}
	T = A
M:
	if A-T == 0 {
		goto f
	}
	U = k + 60
	if U != 1860 {
		k = U
		goto I
	}
	b = e
	goto a
J:
	o = c + -48
	x = N
N:
	as = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = Fn15868(m, as)
	a = m.M
	at = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	O = Fn15868(m, at)
	a = m.M
	if y != O {
		Q = O
		goto O
	}
	P = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au != 0 {
		o = o + P
		x = x + P
		goto N
	}
	Q = y
O:
	if y-Q == 0 {
		goto f
	}
	goto K
A:
	b = e
	goto a
P:
	b = e
	goto a
G:
	ag = W + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)+960))
	if uint32(ag) < uint32(aK) {
		V = ah
		q = q + 60
		W = ag
		goto B
	}
	goto P
C:
	r = c + -48
	B = Y
Q:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = Fn15868(m, aB)
	a = m.M
	aC = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	Z = Fn15868(m, aC)
	a = m.M
	if C != Z {
		ab = Z
		goto R
	}
	aa = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD != 0 {
		r = r + aa
		B = B + aa
		goto Q
	}
	ab = C
R:
	if C-ab == 0 {
		goto H
	}
	goto D
d:
	return 0
l:
	b = e
	goto a
m:
	b = e
	goto a
S:
	l = f + 23324220
	goto b
p:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	if aP == t {
		goto y
	}
	goto q
r:
	b = e
	goto a
s:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	if aR == t {
		goto S
	}
	goto t
w:
	b = e
	goto a
T:
	b = e
	goto a
e:
	al = ak - 1
	if al != 0 {
		h = h + 60
		ak = al
		goto x
	}
	goto T
v:
	ao = an - 1
	if ao != 0 {
		G = G + 2
		an = ao
		goto u
	}
	b = v
	goto a
}
func Fn13989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, N, b, O, P, Q, R, S, T, U, V, W, s, X, E, Y int32
	var Z, aa, ab, ac, ad, F, ae, af, ag, ah, t, ai, aj, u, ak, n int32
	var al, am, an, G, H, g, v, w, x, ao, y, h, f, i, z, o int32
	var ap, aq, ar, e, as, I, A, at, J, au, av, p, q, K, L, aw int32
	var B, j, k, l, r, ax, ay, C, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, D, aP, aQ, aR, aS, aT, c int32
	var aU int64
	d = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l2 == 2048 {
		goto j
	}
	n = 2
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if al != 1 {
		c = n
		goto b
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if am != 65037 {
		c = n
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if an == 0 {
		c = n
		goto b
	}
	G = b + 12
	H = b + 8
	g = 0
	if l0 == g {
		r = d
		goto d
	}
	if G == 0 {
		r = d
		goto d
	}
	if H == 0 {
		r = d
		goto d
	}
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if w == 0 {
		j = g
		k = v
		l = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		j = g
		k = v
		l = d
		goto c
	}
	if x == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ao
l:
	if y == 0 {
		j = g
		k = v
		l = d
		goto c
	}
	h = g
	f = d
	i = 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	o = 0
	if z == o {
		e = o
		goto e
	}
	if i < 0 {
		e = o
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap <= i {
		e = o
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+i<<2)))
	e = ar
e:
	if e == 0 {
		p = h
		q = f
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if as != 1 {
		p = h
		q = f
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if uint32(f^-1) < uint32(I) {
		goto h
	}
	A = Fn15907(m, h, f+I, 8982989, 259)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if J != 0 {
		goto n
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(e)+48))
	p = A
	q = av + f
g:
	K = 1
	L = i + K
	if y != L {
		h = p
		f = q
		i = L
		goto m
	}
	j = p
	k = K
	l = q
c:
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	r = k
d:
	if r != 1 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA == 0 {
		goto q
	}
	aD = Fn15949(m, l1, 65037, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto f
	}
	aF = Fn15938(m, l1, 2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = Fn15952(m, l1, aH, aI, 2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto f
	}
	aL = Fn15939(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto r
	}
f:
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2607, 8745281)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, 786691, D, D)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, aQ, 8979220, 2608)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = D
b:
	m.G0 = b + 16
	return c
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if O != 1 {
		goto s
	}
t:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if Q != 65037 {
		c = 2
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	R = Fn15949(m, l1, 65037, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto u
	}
v:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2532, 8745281)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	Fn13998(m, l0, 80, 786691, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = s
	goto b
w:
	E = 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if Y != 65037 {
		c = E
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if Z != 1 {
		c = E
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = Fn16360(m, ab, b, 8, 256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto x
	}
	F = 2556
	aU = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	ae = Fn15949(m, l1, aU, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		t = F
		goto i
	}
	ag = Fn15952(m, l1, b, 8, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		c = 1
		goto b
	}
	t = F
i:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8979220, t, 8745281)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 80, 786691, u, u)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = u
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2416))
	if P != 1 {
		goto w
	}
	goto t
a:
	return 0
u:
	T = Fn15952(m, l1, b, 8, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		c = 1
		goto b
	}
	goto v
x:
	t = 2551
	goto i
k:
	y = -1
	goto l
y:
	Fn15908(m, h, 8982989, 271)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	B = 0
	j = B
	k = B
	l = B
	goto c
h:
	goto y
n:
	au = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, f+A, au, J)
	goto o
p:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2589, 8745281)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = 0
	Fn13998(m, l0, 80, 786691, C, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = C
	goto b
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, aB, 8979220, 2600)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = n
	goto b
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, aS, 8979220, 2611)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn15097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, D, j, E, e, F, G, H, I, J, c, K, k, l int32
	var L, N, O, P, Q, R, S, T, U, n, V, W, o, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, p, q, r, ag, ah, b, d, ai, aj, ak int32
	var al, s, t, am, an, ao, ap, aq, g, u, ar, as, v, at, au, av int32
	var h, aw, ax, w, x, y, ay, az, aA, z, aB, aC, aD, aE, aF, aG int32
	var i, f, aH int32
	var aI, aJ, aK, aL, aM, aN int64
	_ = ai
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if R != 0 {
		goto m
	}
n:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8976636, 491, 8419016)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 190, n, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 0
d:
	aH = m.G0
	m.G0 = aH + 32
	return f
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8976636, 477, 8419016)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 786690, j, j)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = 0
		goto d
	}
a:
	return 0
e:
	f = i
	goto d
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax & -1025
	w = 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == 0 {
		i = w
		goto e
	}
	y = Fn15716(m, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	if y != 0 {
		i = w
		goto e
	}
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8976636, 533, 8419016)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 6, 190, z, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC&1024 == 0 {
		goto o
	}
p:
	Fn15078(m, l0, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15911(m, l0, 24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = 0
	goto d
l:
	if l0 != 0 {
		goto q
	}
r:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k - l
	if l < k {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15908(m, L, 8976636, 1011)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn16042(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15908(m, c, 8976636, 1014)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F&1024 == 0 {
		goto s
	}
t:
	Fn15078(m, l0, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15911(m, l0, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto r
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15712(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto t
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != e {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if o == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[o].(func(*base.Module, int32, int32))(m, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15712(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	goto b
m:
	S = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if S != 0 {
		goto u
	}
	goto n
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad&1024 == 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto x
	}
y:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = base.B2i32(b == d)
	if b == d {
		goto g
	}
	if d == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak + 1
g:
	if b == 0 {
		goto c
	}
	if b == d {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s - t
	if t < s {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15908(m, am, 8976636, 1011)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn16042(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15908(m, b, 8976636, 1014)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u == g {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	v = m.T0[as].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	if v != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8976636, 520, 8419016)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 190, h, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = h
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15712(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto w
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if r == 0 {
		goto i
	}
	m.T0[r].(func(*base.Module, int32))(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah | 2
	goto y
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15712(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto p
}
func Fn15210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, d, v, w, x, e, y, z, A, f, b, B, g, C, h, i int32
	var D, E, F, G, H, I, J, j, K, k, l, L, N, O, P, Q int32
	var R, S, c, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, n, ap, aq, o, ar, as, p int32
	var q, at, au, av, aw, ax, ay, az, aA, aB, r, aC, aD, aE, s, t int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d = u
g:
	v = Fn15854(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn15862(m, v, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	f = A
i:
	b = Fn15906(m, 64, 8983933, 43)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = Fn15834(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn16314(m, f, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if j == 0 {
		goto k
	}
	c = z
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	switch T {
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
	default:
	case 10:
		goto t
	case 11:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	}
b:
	c = c + 8
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	return b
c:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	aN = aM | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(aN)
	return 0
f:
	d = 0
	goto g
a:
	return 0
h:
	f = 0
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h - i
	if i < h {
		goto c
	}
	Fn15908(m, 0, 8983933, 71)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16323(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15908(m, b, 8983933, 75)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k - l
	if l < k {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, L, 8983933, 71)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16323(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15908(m, b, 8983933, 75)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(ao == n) != base.B2i32(ap == n) {
		goto x
	}
y:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as != 0 {
		goto z
	}
A:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p - q
	if p <= q {
		goto B
	}
e:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8983933, 287, 8696373)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 59, 786696, r, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto b
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	goto b
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	goto b
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	goto b
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	goto b
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	goto b
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	goto b
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	goto b
z:
	if l1 == 0 {
		goto d
	}
	aD = Fn16045(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s - t
	if t < s {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, aF, 8983933, 71)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16323(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15908(m, b, 8983933, 75)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
x:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if base.B2i32(aq == o)^base.B2i32(ar == o) != 0 {
		goto A
	}
	goto y
B:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, at, 8983933, 71)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16323(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15908(m, b, 8983933, 75)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var l, at, bI, bJ, bK, bL, au, bM, q, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, av, b0, b1, b2, b3, aw, b4, c, b5, d int32
	var b6, ax, b7, b, n, B, C, D, b8, ay, b9, E, r, az, aA, aB int32
	var F, aC, aD, G, H, aE, aF, I, J, aG, K, L, aH, N, O, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, ca, P, aQ, aR, Q, aS, R, S, aT int32
	var T, U, aU, V, W, aV, aW, g, cb, cc, h, cd, ce, cf, cg, X int32
	var aX, ch, ci, cj, ck, cl, cm, Y, cn, f, co, s, Z, cp, t, aY int32
	var aa, aZ, a0, u, ab, a1, cq, v, a2, cr, w, ac, a3, a4, a5, cs int32
	var x, o, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, ad int32
	var a6, cG, cH, cI, ae, af, cJ, a7, cK, i, e, a8, cL, a9, cM, ba int32
	var cN, bb, cO, bc, cP, bd, be, p, j, bf, cQ, bg, bh, cR, bi, ag int32
	var cS, bj, bk, bl, cT, bm, ah, bn, bo, ai, cU, bp, bq, br, cV, bs int32
	var bt, bu, cW, bv, cX, cY, cZ, c0, c1, c2, c3, bw, k, c4, c5, aj int32
	var c6, c7, c8, c9, da, db, dc, dd, bx, by, de, bz, ak, df, y, bA int32
	var z, al, am, bB, bC, dg, dh, an, ao, ap, bD, di, dj, aq, dk, dl int32
	var bE, bF, ar, A, dm, dn, bG, do, dp, dq, as, bH, dr, ds, dt int32
	l = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at == l {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bI == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ != 0 {
		goto p
	}
g:
	Fn15026(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn15027(m, 8982390, 230, 8624508)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	au = 0
	Fn15028(m, 10, 101, au, au)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 0
p:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	bN = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bN == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if bP == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if bT != 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if bV != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if base.B2i32(bX != 0) == 0 {
		goto q
	}
c:
	Fn15026(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn15027(m, 8982390, 241, 8624508)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	av = 0
	Fn15028(m, 10, 112, av, av)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		return 0
	}
a:
	return 0
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b1 == 0 {
		goto r
	}
	c = Fn14407(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = Fn14407(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if c == 0 {
		A = l
		goto e
	}
	if d == 0 {
		A = l
		goto e
	}
	if l1 == 0 {
		goto s
	}
	b = l1
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = C - 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if b8&4 != 0 {
		goto u
	}
	if C == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(ca+D<<2)))
	aQ = 0
	aR = 16
	Q = int32(uint32(P) >> (uint(aR) % 32))
	if Q != 0 {
		goto w
	}
	aS = aQ
x:
	if Q != 0 {
		goto y
	}
	R = P
z:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto A
	}
	aT = 0
B:
	if S != 0 {
		goto C
	}
	T = R
D:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto E
	}
	aU = 0
F:
	if U != 0 {
		goto G
	}
	V = T
H:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto I
	}
	aV = 0
J:
	if W != 0 {
		goto K
	}
	aW = V
L:
	g = D<<5 | base.B2i32(P != aQ) | aS | aT | aU | aV + base.B2i32(1 < uint32(aW))
h:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if g < 128 {
		goto b
	}
	h = cc + 2
	cd = Fn14412(m, c, h)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto b
	}
	cf = Fn14412(m, d, h)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto b
	}
M:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l4 != 0 {
		goto N
	}
	cl = Fn14749(m, c, X, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto b
	}
i:
	Y = 0
	cn = m.G0
	f = cn - 16
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if co != 0 {
		o = Y
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		o = Y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cp == Y {
		goto O
	}
	t = 0
P:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t ^ -1
	aY = 1
	aa = t & aY
	if s < 2 {
		o = aa
		goto d
	}
	if s != 2 {
		goto Q
	}
	a4 = aa
	a5 = aY
R:
	cs = *(*int32)(unsafe.Add(a, uint32(Z+a5<<2)))
	if cs != 0 {
		goto S
	}
	x = -1
T:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x ^ -1
	o = x & a4
d:
	if o != 0 {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ct | 4
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cu | 4
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cv&1 != 0 {
		goto U
	}
V:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cB = Fn14447(m, d, c, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cE = Fn14447(m, c, d, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto b
	}
	ad = 0
	if g < ad {
		ae = ad
		goto j
	}
	a6 = int32(uint32(g) >> 5)
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cG <= a6 {
		ae = ad
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+a6<<2)))
	ae = int32(uint32(cI)>>(uint(g)%32)) & 1
j:
	af = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = m.G0
	i = cK - 16
	if ae != 0 {
		goto W
	}
	e = af
X:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	a8 = e & (a7 ^ cJ)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7 ^ a8
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cL ^ a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ba = e & (a9 ^ cM)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 ^ ba
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cN ^ ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bc = e & (bb ^ cO) & 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb ^ bc
	cP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cP ^ bc
	if h <= 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 1 {
		goto Y
	}
	bn = af
Z:
	bo = bn << 2
	ai = bd + bo
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	bp = bo + be
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	br = e & (bq ^ cU)
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq ^ br
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV ^ br
k:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	if bv != 0 {
		goto aa
	}
	cZ = Fn14398(m, q, bu, c, bt, b, bs)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto b
	}
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c2 = Fn14396(m, 0, q, q, c1, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn14407(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if k == 0 {
		ar = 0
		goto ac
	}
	Fn14384(m, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aj = Fn14386(m, b)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if aj == 0 {
		goto f
	}
	c7 = Fn14415(m, k, 2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 0 {
		goto f
	}
	c9 = Fn14450(m, aj, bw, k)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		goto f
	}
	db = Fn14398(m, k, c, aj, bw, b, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		bx = k
		goto ad
	}
f:
	Fn14406(m, k)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bx = 0
ad:
	if b != 0 {
		goto ae
	}
l:
	ar = bx
ac:
	if ar != 0 {
		goto af
	}
b:
	A = b
e:
	Fn15026(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn15027(m, 8982390, 347, 8624508)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bG = 0
	Fn15028(m, 10, 524291, bG, bG)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	as = A
	bH = l
ag:
	if l1 != as {
		goto ah
	}
m:
	Fn14404(m, c)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn14404(m, d)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	return bH
r:
	Fn15026(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15027(m, 8982390, 245, 8624508)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aw = 0
	Fn15028(m, 10, 111, aw, aw)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	return 0
af:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn14404(m, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	as = b
	bH = 1
	goto ag
s:
	ax = Fn14379(m, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if ax == 0 {
		A = l
		goto e
	}
	b = ax
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < ay {
		goto ai
	}
	aO = B
aj:
	if C != 0 {
		goto ak
	}
	aP = 0
al:
	g = aP
	goto h
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	E = b9
	r = D
	az = B
	aA = ay
	aB = B
am:
	if r != 0 {
		goto an
	}
	F = -1
ao:
	aC = 0
	aD = 16
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = int32(uint32(G) >> (uint(aD) % 32))
	if H != 0 {
		goto ap
	}
	aE = aC
aq:
	aF = 0
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto at
	}
	aG = aF
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto ax
	}
	aH = 0
ay:
	if L != 0 {
		goto az
	}
	N = K
aA:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto aB
	}
	aI = 0
aC:
	if O != 0 {
		goto aD
	}
	aJ = N
aE:
	if r != 0 {
		goto aF
	}
	aK = aE | base.B2i32(G != aF) | aG | aH | aI + base.B2i32(1 < uint32(aJ))
aG:
	aL = (F^-1)&32 + az + aK
	aM = 1
	aN = aA - aM
	if aN != 0 {
		E = E + 4
		r = r - aM
		az = aL
		aA = aN
		aB = F
		goto am
	}
	aO = aL
	goto aj
an:
	F = aB
	goto ao
ap:
	aE = aD
	goto aq
ar:
	I = H
	goto as
at:
	aG = 8
	goto au
av:
	K = J
	goto aw
ax:
	aH = 4
	goto ay
az:
	N = L
	goto aA
aB:
	aI = 2
	goto aC
aD:
	aJ = O
	goto aE
aF:
	aK = aC
	goto aG
ak:
	aP = aO
	goto al
v:
	g = 0
	goto h
w:
	aS = aR
	goto x
y:
	R = Q
	goto z
A:
	aT = 8
	goto B
C:
	T = S
	goto D
E:
	aU = 4
	goto F
G:
	V = U
	goto H
I:
	aV = 2
	goto J
K:
	aW = W
	goto L
N:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(l6 != 1) == 0 {
		goto aH
	}
	cj = Fn14750(m, c, X, aX, l4, l5, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		goto i
	}
	goto b
aH:
	ch = Fn15870(m, c, X, aX, l4, l5, l7, l8, l9)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto i
	}
	goto b
O:
	t = -1
	goto P
Q:
	aZ = 1
	a0 = s - aZ
	u = Z + 8
	ab = 0
	a1 = aa
aI:
	cq = *(*int32)(unsafe.Add(a, uint32(u-4)))
	if cq != 0 {
		goto aJ
	}
	v = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	a2 = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v ^ a2
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if cr != 0 {
		goto aL
	}
	w = a2
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w ^ -1
	ac = w & (a1 & v)
	a3 = ab + 2
	if a0&-2 != a3 {
		u = u + 8
		ab = a3
		a1 = ac
		goto aI
	}
	if a0&aZ == 0 {
		o = ac
		goto d
	}
	a4 = ac
	a5 = ab + 3
	goto R
aJ:
	v = 0
	goto aK
aL:
	w = 0
	goto aM
S:
	x = 0
	goto T
U:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cy = Fn14475(m, l0+76, cw, cx, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto b
	}
	goto V
W:
	e = -1
	goto X
Y:
	p = be
	j = bd
	bf = af
aN:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bh = e & (bg ^ cQ)
	*(*int32)(unsafe.Add(a, uint32(p))) = bg ^ bh
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cR ^ bh
	bi = 4
	ag = j + bi
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	bj = p + bi
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bl = e & (bk ^ cS)
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk ^ bl
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT ^ bl
	bm = 8
	ah = bf + 2
	if h&2147483646 != ah {
		p = p + bm
		j = j + bm
		bf = ah
		goto aN
	}
	if h&1 == 0 {
		goto k
	}
	bn = ah
	goto Z
aa:
	cX = m.T0[bv].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, q, bu, c, bt, b, bs)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != 0 {
		goto ab
	}
	goto b
ae:
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if by != 0 {
		goto aO
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bz = de - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(df+bz<<2)))
	if uint32(ak) <= uint32(y) {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = ak - y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA - z
	al = 1
	am = (bA - al) & 15
	if z&al == 0 {
		an = z
		ao = am
		goto o
	}
	bB = 1
	bC = z - bB
	if am != 0 {
		an = bC
		ao = am - bB
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	an = bC
	ao = 15
o:
	if ak == y+al {
		goto n
	}
	ap = ao
	bD = an
aP:
	if ap == 0 {
		goto aQ
	}
	aq = ap - 1
aR:
	if aq != 0 {
		goto aS
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dl
	bE = 15
aT:
	bF = bD - 2
	if bF != 0 {
		ap = bE
		bD = bF
		goto aP
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	goto l
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by - 1
	goto l
aQ:
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	aq = 15
	goto aR
aS:
	bE = aq - 1
	goto aT
ah:
	Fn14383(m, as)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn15804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, Q, R, q, r, S, T, U, V, e, W, s, X, Y, Z, t int32
	var aa, u, v, b, h, i, j, ab, w, ac, ad, ae, af, ag, ah, ai int32
	var aj, x, f, ak, g, al, am, y, k, an, ao, l, n, z, A, B int32
	var C, o, ap, aq, ar, D, as, E, at, F, au, G, H, I, J, K int32
	var L, N, p, O, c, P, av int32
	d = 0
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto f
	}
	U = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = base.I32_rem_u_s(e, W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(s) < uint32(X) {
		goto h
	}
	t = s
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = aa + t<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		c = d
		goto b
	}
	h = v
	j = u
	b = h
	i = j
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, ag, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto d
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != 0 {
		h = x
		j = b + 4
		b = h
		i = j
		goto j
	}
	c = d
b:
	P = c
l:
	av = m.G0
	m.G0 = av + 32
	return P
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, q)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		e = S
		goto g
	}
a:
	return 0
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = base.I32_rem_u_s(e, Y)
	t = Z
	goto i
m:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		c = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn15908(m, f, 8984212, 162)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = am - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k) < 17 {
		c = g
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ao = base.I32_div_u_s(y<<8, k)
	if uint32(an) < uint32(ao) {
		c = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = l + n<<(uint(z)%32) + A<<(uint(z)%32) - 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	if n != 0 {
		goto n
	}
	o = Fn15813(m, l, A, 4, 8984212, 293)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	D = o
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = int32(uint32(as) >> (uint(E) % 32))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = int32(uint32(at) >> (uint(E) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = F
	H = D
	I = au
q:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I - J
	K = G - J
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	L = H + K<<2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto r
	}
	p = N
s:
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if O != 0 {
		p = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	c = g
	goto b
d:
	goto m
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, ac, l1, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
	goto d
n:
	G = n
	H = l
	I = k
	goto q
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = ar
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(L))) = C
	P = g
	goto l
}
func Fn16477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, fN, fO, y, ar, as, at, fP, cs, fQ, au, J, ct, cu, cv, av int32
	var cw, cx, aw, ax, cy, cz, ay, az, cA, aA, aB, cB, aC, aD, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, fR, aE, cK, cL, aF, cM, aG, aH, cN, aI int32
	var aJ, cO, aK, aL, cP, cQ, aM, fS, fT, cR, fU, q, r, aN, fV, d int32
	var cS, cT, K, L, fW, fX, s, t, g, aO, cU, aP, cV, z, A, cW int32
	var cX, aQ, cY, cZ, aR, c0, c1, c2, c3, c4, N, fY, c5, aS, c6, aT int32
	var c7, aU, c8, c9, da, db, dc, O, dd, fZ, P, de, df, aV, aW, Q int32
	var dg, dh, f0, R, di, dj, f1, S, dk, dl, dm, dn, B, do, f2, T int32
	var dp, aX, aY, U, dq, dr, f3, V, ds, dt, f4, W, du, dv, dw, o int32
	var dx, f5, f6, dy, f7, C, aZ, a0, a1, f8, dz, f9, a2, X, dA, dB int32
	var dC, a3, dD, dE, a4, a5, dF, dG, a6, a7, dH, a8, a9, dI, ba, bb int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, ga, bc, dR, dS, bd, dT, be, bf int32
	var dU, bg, bh, dV, bi, bj, dW, dX, bk, D, bl, bm, bn, gb, dY, gc int32
	var bo, Y, dZ, d0, d1, bp, d2, d3, bq, br, d4, d5, bs, bt, d6, bu int32
	var bv, d7, bw, bx, d8, d9, ea, eb, ec, ed, ee, ef, gd, by, eg, eh int32
	var bz, ei, bA, bB, ej, bC, bD, ek, bE, bF, el, em, bG, ge, gf, en int32
	var gg, l, gh, b, gi, gj, n, gk, bH, gl, E, bI, bJ, bK, gm, eo int32
	var gn, bL, Z, ep, eq, er, bM, es, et, bN, bO, eu, ev, bP, bQ, ew int32
	var bR, bS, ex, bT, bU, ey, ez, eA, eB, eC, eD, eE, eF, gp, bV, eG int32
	var eH, bW, eI, bX, bY, eJ, bZ, b0, eK, b1, b2, eL, eM, b3, c, f int32
	var gq, gr, aa, gs, gt, gu, gv, gw, gx, eN, gy, eO, gz, gA, eP, gB int32
	var gC, gD, eQ, gE, gF, b4, b5, gG, gH, eR, F, gI, gJ, gK, gL, eS int32
	var eT, eU, b6, eV, eW, ab, b7, b8, gM, gN, u, b9, gO, e, eX, eY int32
	var ac, ad, gP, gQ, v, w, h, ca, eZ, cb, e0, G, H, e1, e2, cc int32
	var e3, e4, cd, e5, e6, e7, e8, e9, ae, gR, fa, ce, fb, cf, fc, cg int32
	var fd, fe, ff, fg, fh, af, fi, gS, ag, fj, fk, ch, ci, ah, fl, fm int32
	var gT, ai, fn, fo, gU, aj, fp, fq, fr, fs, I, ft, gV, ak, fu, cj int32
	var ck, al, fv, fw, gW, am, fx, fy, gX, an, fz, fA, fB, p, fC, gY int32
	var gZ, fD, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var fE, i, j, k, fF, he, fG, cl, hf, ao, fH, ap, cm, cn, fI, fJ int32
	var hg, hh, co, cp, cq, fK, hi, hj, cr, hk, hl, fL, fM, hm, hn, aq int32
	var ho int32
	x = 0
	fN = m.G0
	m.G0 = fN - 32
	fO = m.G0
	if fO < x {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(y)+4))
	at = as - 1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if fP&4 != 0 {
		goto u
	}
	if as == 0 {
		goto v
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	aE = *(*int32)(unsafe.Add(a, uint32(fR+at<<2)))
	cK = 0
	cL = 16
	aF = int32(uint32(aE) >> (uint(cL) % 32))
	if aF != 0 {
		goto w
	}
	cM = cK
x:
	if aF != 0 {
		goto y
	}
	aG = aE
z:
	aH = int32(uint32(aG) >> 8)
	if aH != 0 {
		goto A
	}
	cN = 0
B:
	if aH != 0 {
		goto C
	}
	aI = aG
D:
	aJ = int32(uint32(aI) >> 4)
	if aJ != 0 {
		goto E
	}
	cO = 0
F:
	if aJ != 0 {
		goto G
	}
	aK = aI
H:
	aL = int32(uint32(aK) >> 2)
	if aL != 0 {
		goto I
	}
	cP = 0
J:
	if aL != 0 {
		goto K
	}
	cQ = aK
L:
	aM = at<<5 | base.B2i32(aE != cK) | cM | cN | cO | cP + base.B2i32(1 < uint32(cQ))
h:
	if 16385 <= aM {
		goto M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aN = 0
	fV = m.G0
	d = fV - 16
	if r != 0 {
		goto N
	}
	cS = aN
O:
	if cS == 0 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fW&4 == 0 {
		goto Q
	}
R:
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s < t {
		goto S
	}
	g = t
T:
	if g <= 0 {
		O = aN
		goto U
	}
	aO = L
	cU = aN
	aP = K
	cV = g
V:
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	A = *(*int32)(unsafe.Add(a, uint32(aP)))
	cW = z ^ A
	cX = 31
	aQ = (z - A ^ A | cW ^ z) >> (uint(cX) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	cY = -1
	cZ = aQ ^ cY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	aR = (A ^ (z ^ (A - z) | cW)) >> (uint(cX) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	c0 = aR ^ cY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c0
	c1 = 1
	c2 = c0&(aQ|cU&cZ) | aR&c1
	c3 = 4
	c4 = cV - c1
	if c4 != 0 {
		aO = aO + c3
		cU = c2
		aP = aP + c3
		cV = c4
		goto V
	}
	O = c2
U:
	if s <= t {
		B = O
		goto i
	}
	dd = s - g
	if dd&1 != 0 {
		goto W
	}
	aV = O
	aW = g
X:
	if dd == 1 {
		B = aV
		goto i
	}
	Q = L + aW<<2
	dg = s - aW
	dh = aV
Y:
	f0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if f0 != 0 {
		goto Z
	}
	R = -1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	di = -1
	dj = R ^ di
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dj
	f1 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if f1 != 0 {
		goto ab
	}
	S = di
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	dk = S ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dk
	dl = 1
	dm = dk&dl | S&(dj&dl|dh&R)
	dn = dg - 2
	if dn != 0 {
		Q = Q + 8
		dg = dn
		dh = dm
		goto Y
	}
	B = dm
i:
	if t <= s {
		o = B
		goto c
	}
	do = t - g
	if do&1 != 0 {
		goto ad
	}
	aX = B
	aY = g
ae:
	if do == 1 {
		o = aX
		goto c
	}
	U = K + aY<<2
	dq = t - aY
	dr = aX
af:
	f3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if f3 != 0 {
		goto ag
	}
	V = -1
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	ds = -1
	dt = V ^ ds
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	f4 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if f4 != 0 {
		goto ai
	}
	W = ds
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	du = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = du
	dv = du | W&(dt|dr&V)
	dw = dq - 2
	if dw != 0 {
		U = U + 8
		dq = dw
		dr = dv
		goto af
	}
	o = dv
c:
	dx = o
ak:
	if dx <= 0 {
		goto al
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a1 = a0 - 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if f8&4 != 0 {
		goto am
	}
	if a0 == 0 {
		goto an
	}
	ga = *(*int32)(unsafe.Add(a, uint32(C)))
	bc = *(*int32)(unsafe.Add(a, uint32(ga+a1<<2)))
	dR = 0
	dS = 16
	bd = int32(uint32(bc) >> (uint(dS) % 32))
	if bd != 0 {
		goto ao
	}
	dT = dR
ap:
	if bd != 0 {
		goto aq
	}
	be = bc
ar:
	bf = int32(uint32(be) >> 8)
	if bf != 0 {
		goto as
	}
	dU = 0
at:
	if bf != 0 {
		goto au
	}
	bg = be
av:
	bh = int32(uint32(bg) >> 4)
	if bh != 0 {
		goto aw
	}
	dV = 0
ax:
	if bh != 0 {
		goto ay
	}
	bi = bg
az:
	bj = int32(uint32(bi) >> 2)
	if bj != 0 {
		goto aA
	}
	dW = 0
aB:
	if bj != 0 {
		goto aC
	}
	dX = bi
aD:
	bk = a1<<5 | base.B2i32(bc != dR) | dT | dU | dV | dW + base.B2i32(1 < uint32(dX))
j:
	if bk < 3073 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bn = bm - 1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if gb&4 != 0 {
		goto aE
	}
	if bm == 0 {
		goto aF
	}
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	by = *(*int32)(unsafe.Add(a, uint32(gd+bn<<2)))
	eg = 0
	eh = 16
	bz = int32(uint32(by) >> (uint(eh) % 32))
	if bz != 0 {
		goto aG
	}
	ei = eg
aH:
	if bz != 0 {
		goto aI
	}
	bA = by
aJ:
	bB = int32(uint32(bA) >> 8)
	if bB != 0 {
		goto aK
	}
	ej = 0
aL:
	if bB != 0 {
		goto aM
	}
	bC = bA
aN:
	bD = int32(uint32(bC) >> 4)
	if bD != 0 {
		goto aO
	}
	ek = 0
aP:
	if bD != 0 {
		goto aQ
	}
	bE = bC
aR:
	bF = int32(uint32(bE) >> 2)
	if bF != 0 {
		goto aS
	}
	el = 0
aT:
	if bF != 0 {
		goto aU
	}
	em = bE
aV:
	bG = bn<<5 | base.B2i32(by != eg) | ei | ej | ek | el + base.B2i32(1 < uint32(em))
l:
	if bG < 65 {
		goto k
	}
	Fn15026(m)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	Fn15027(m, 8982345, 127, 8451775)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	en = 0
	Fn15028(m, 4, 101, en, en)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aq = -1
e:
	ho = m.G0
	m.G0 = ho + 32
	return aq
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < cs {
		goto aW
	}
	cI = ar
aX:
	if as != 0 {
		goto aY
	}
	cJ = 0
aZ:
	aM = cJ
	goto h
aW:
	fQ = *(*int32)(unsafe.Add(a, uint32(y)))
	au = fQ
	J = at
	ct = ar
	cu = cs
	cv = ar
a0:
	if J != 0 {
		goto a1
	}
	av = -1
a2:
	cw = 0
	cx = 16
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = int32(uint32(aw) >> (uint(cx) % 32))
	if ax != 0 {
		goto a3
	}
	cy = cw
a4:
	cz = 0
	if ax != 0 {
		goto a5
	}
	ay = aw
a6:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto a7
	}
	cA = cz
a8:
	if az != 0 {
		goto a9
	}
	aA = ay
ba:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto bb
	}
	cB = 0
bc:
	if aB != 0 {
		goto bd
	}
	aC = aA
be:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto bf
	}
	cC = 0
bg:
	if aD != 0 {
		goto bh
	}
	cD = aC
bi:
	if J != 0 {
		goto bj
	}
	cE = cy | base.B2i32(aw != cz) | cA | cB | cC + base.B2i32(1 < uint32(cD))
bk:
	cF = (av^-1)&32 + ct + cE
	cG = 1
	cH = cu - cG
	if cH != 0 {
		au = au + 4
		J = J - cG
		ct = cF
		cu = cH
		cv = av
		goto a0
	}
	cI = cF
	goto aX
a1:
	av = cv
	goto a2
a3:
	cy = cx
	goto a4
a5:
	ay = ax
	goto a6
a7:
	cA = 8
	goto a8
a9:
	aA = az
	goto ba
bb:
	cB = 4
	goto bc
bd:
	aC = aB
	goto be
bf:
	cC = 2
	goto bg
bh:
	cD = aD
	goto bi
bj:
	cE = cw
	goto bk
aY:
	cJ = cI
	goto aZ
v:
	aM = 0
	goto h
w:
	cM = cL
	goto x
y:
	aG = aF
	goto z
A:
	cN = 8
	goto B
C:
	aI = aH
	goto D
E:
	cO = 4
	goto F
G:
	aK = aJ
	goto H
I:
	cP = 2
	goto J
K:
	cQ = aL
	goto L
M:
	Fn15026(m)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	Fn15027(m, 8982345, 115, 8451775)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cR = 0
	Fn15028(m, 4, 105, cR, cR)
	a = m.M
	fU = m.ExcPending
	if fU == 0 {
		aq = -1
		goto e
	}
a:
	return 0
N:
	cS = q
	goto O
P:
	cT = 0
	dx = base.B2i32(r == cT) - base.B2i32(q == cT)
	goto ak
bl:
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = N - fY
	if c5 != 0 {
		o = c5
		goto c
	}
	aS = 0
	if N <= aS {
		o = aS
		goto c
	}
	c6 = N<<2 - 4
	aT = c6 + K
	c7 = N + 1
	aU = L + c6
bm:
	c8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if c8 == c9 {
		goto bn
	}
	if uint32(c9) < uint32(c8) {
		goto bo
	}
	dc = -1
bp:
	o = dc
	goto c
Q:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if fX&4 == 0 {
		goto bl
	}
	goto R
S:
	g = s
	goto T
bn:
	da = 4
	db = c7 - 1
	if 2 <= db {
		aT = aT - da
		c7 = db
		aU = aU - da
		goto bm
	}
	o = aS
	goto c
bo:
	dc = 1
	goto bp
W:
	fZ = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	if fZ != 0 {
		goto bq
	}
	P = -1
br:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	de = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de
	df = 1
	aV = de&df | P&O
	aW = g + df
	goto X
bq:
	P = 0
	goto br
Z:
	R = 0
	goto aa
ab:
	S = 0
	goto ac
ad:
	f2 = *(*int32)(unsafe.Add(a, uint32(K+g<<2)))
	if f2 != 0 {
		goto bs
	}
	T = -1
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	dp = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dp
	aX = dp | T&B
	aY = g + 1
	goto ae
bs:
	T = 0
	goto bt
ag:
	V = 0
	goto ah
ai:
	W = 0
	goto aj
al:
	Fn15026(m)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	Fn15027(m, 8982345, 120, 8451775)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	dy = 0
	Fn15028(m, 4, 101, dy, dy)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aq = -1
	goto e
k:
	l = -1
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b = Fn14379(m, gh)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if b == 0 {
		i = x
		j = x
		k = l
		goto b
	}
	Fn14384(m, b)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	n = Fn14386(m, b)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	bH = Fn14386(m, b)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bK = bJ - 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if gm&4 != 0 {
		goto bu
	}
	if bJ == 0 {
		goto bv
	}
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	bV = *(*int32)(unsafe.Add(a, uint32(gp+bK<<2)))
	eG = 0
	eH = 16
	bW = int32(uint32(bV) >> (uint(eH) % 32))
	if bW != 0 {
		goto bw
	}
	eI = eG
bx:
	if bW != 0 {
		goto by
	}
	bX = bV
bz:
	bY = int32(uint32(bX) >> 8)
	if bY != 0 {
		goto bA
	}
	eJ = 0
bB:
	if bY != 0 {
		goto bC
	}
	bZ = bX
bD:
	b0 = int32(uint32(bZ) >> 4)
	if b0 != 0 {
		goto bE
	}
	eK = 0
bF:
	if b0 != 0 {
		goto bG
	}
	b1 = bZ
bH:
	b2 = int32(uint32(b1) >> 2)
	if b2 != 0 {
		goto bI
	}
	eL = 0
bJ:
	if b2 != 0 {
		goto bK
	}
	eM = b1
bL:
	b3 = bK<<5 | base.B2i32(bV != eG) | eI | eJ | eK | eL + base.B2i32(1 < uint32(eM))
m:
	c = base.I32_div_s(b3+7, int32(8))
	f = Fn15905(m, c, 8982345, 138)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if bH == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	if f == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	switch l4 - 1 {
	case 0:
		goto bM
	default:
	case 2:
		goto bN
	case 3:
		goto bO
	}
	Fn15026(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn15027(m, 8982345, 156, 8451775)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	eN = 0
	Fn15028(m, 4, 118, eN, eN)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	i = c
	j = f
	k = l
b:
	if b != 0 {
		goto bP
	}
n:
	Fn14383(m, b)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	Fn15910(m, j, i, 8982345, 221)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	aq = k
	goto e
am:
	dz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 0 < dz {
		goto bQ
	}
	dP = aZ
bR:
	if a0 != 0 {
		goto bS
	}
	dQ = 0
bT:
	bk = dQ
	goto j
bQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = f9
	X = a1
	dA = aZ
	dB = dz
	dC = aZ
bU:
	if X != 0 {
		goto bV
	}
	a3 = -1
bW:
	dD = 0
	dE = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = int32(uint32(a4) >> (uint(dE) % 32))
	if a5 != 0 {
		goto bX
	}
	dF = dD
bY:
	dG = 0
	if a5 != 0 {
		goto bZ
	}
	a6 = a4
b0:
	a7 = int32(uint32(a6) >> 8)
	if a7 != 0 {
		goto b1
	}
	dH = dG
b2:
	if a7 != 0 {
		goto b3
	}
	a8 = a6
b4:
	a9 = int32(uint32(a8) >> 4)
	if a9 != 0 {
		goto b5
	}
	dI = 0
b6:
	if a9 != 0 {
		goto b7
	}
	ba = a8
b8:
	bb = int32(uint32(ba) >> 2)
	if bb != 0 {
		goto b9
	}
	dJ = 0
ca:
	if bb != 0 {
		goto cb
	}
	dK = ba
cc:
	if X != 0 {
		goto cd
	}
	dL = dF | base.B2i32(a4 != dG) | dH | dI | dJ + base.B2i32(1 < uint32(dK))
ce:
	dM = (a3^-1)&32 + dA + dL
	dN = 1
	dO = dB - dN
	if dO != 0 {
		a2 = a2 + 4
		X = X - dN
		dA = dM
		dB = dO
		dC = a3
		goto bU
	}
	dP = dM
	goto bR
bV:
	a3 = dC
	goto bW
bX:
	dF = dE
	goto bY
bZ:
	a6 = a5
	goto b0
b1:
	dH = 8
	goto b2
b3:
	a8 = a7
	goto b4
b5:
	dI = 4
	goto b6
b7:
	ba = a9
	goto b8
b9:
	dJ = 2
	goto ca
cb:
	dK = bb
	goto cc
cd:
	dL = dD
	goto ce
bS:
	dQ = dP
	goto bT
an:
	bk = 0
	goto j
ao:
	dT = dS
	goto ap
aq:
	be = bd
	goto ar
as:
	dU = 8
	goto at
au:
	bg = bf
	goto av
aw:
	dV = 4
	goto ax
ay:
	bi = bh
	goto az
aA:
	dW = 2
	goto aB
aC:
	dX = bj
	goto aD
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 0 < dY {
		goto cf
	}
	ee = bl
cg:
	if bm != 0 {
		goto ch
	}
	ef = 0
ci:
	bG = ef
	goto l
cf:
	gc = *(*int32)(unsafe.Add(a, uint32(D)))
	bo = gc
	Y = bn
	dZ = bl
	d0 = dY
	d1 = bl
cj:
	if Y != 0 {
		goto ck
	}
	bp = -1
cl:
	d2 = 0
	d3 = 16
	bq = *(*int32)(unsafe.Add(a, uint32(bo)))
	br = int32(uint32(bq) >> (uint(d3) % 32))
	if br != 0 {
		goto cm
	}
	d4 = d2
cn:
	d5 = 0
	if br != 0 {
		goto co
	}
	bs = bq
cp:
	bt = int32(uint32(bs) >> 8)
	if bt != 0 {
		goto cq
	}
	d6 = d5
cr:
	if bt != 0 {
		goto cs
	}
	bu = bs
ct:
	bv = int32(uint32(bu) >> 4)
	if bv != 0 {
		goto cu
	}
	d7 = 0
cv:
	if bv != 0 {
		goto cw
	}
	bw = bu
cx:
	bx = int32(uint32(bw) >> 2)
	if bx != 0 {
		goto cy
	}
	d8 = 0
cz:
	if bx != 0 {
		goto cA
	}
	d9 = bw
cB:
	if Y != 0 {
		goto cC
	}
	ea = d4 | base.B2i32(bq != d5) | d6 | d7 | d8 + base.B2i32(1 < uint32(d9))
cD:
	eb = (bp^-1)&32 + dZ + ea
	ec = 1
	ed = d0 - ec
	if ed != 0 {
		bo = bo + 4
		Y = Y - ec
		dZ = eb
		d0 = ed
		d1 = bp
		goto cj
	}
	ee = eb
	goto cg
ck:
	bp = d1
	goto cl
cm:
	d4 = d3
	goto cn
co:
	bs = br
	goto cp
cq:
	d6 = 8
	goto cr
cs:
	bu = bt
	goto ct
cu:
	d7 = 4
	goto cv
cw:
	bw = bv
	goto cx
cy:
	d8 = 2
	goto cz
cA:
	d9 = bx
	goto cB
cC:
	ea = d2
	goto cD
ch:
	ef = ee
	goto ci
aF:
	bG = 0
	goto l
aG:
	ei = eh
	goto aH
aI:
	bA = bz
	goto aJ
aK:
	ej = 8
	goto aL
aM:
	bC = bB
	goto aN
aO:
	ek = 4
	goto aP
aQ:
	bE = bD
	goto aR
aS:
	el = 2
	goto aT
aU:
	em = bF
	goto aV
bu:
	eo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 0 < eo {
		goto cE
	}
	eE = bI
cF:
	if bJ != 0 {
		goto cG
	}
	eF = 0
cH:
	b3 = eF
	goto m
cE:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	bL = gn
	Z = bK
	ep = bI
	eq = eo
	er = bI
cI:
	if Z != 0 {
		goto cJ
	}
	bM = -1
cK:
	es = 0
	et = 16
	bN = *(*int32)(unsafe.Add(a, uint32(bL)))
	bO = int32(uint32(bN) >> (uint(et) % 32))
	if bO != 0 {
		goto cL
	}
	eu = es
cM:
	ev = 0
	if bO != 0 {
		goto cN
	}
	bP = bN
cO:
	bQ = int32(uint32(bP) >> 8)
	if bQ != 0 {
		goto cP
	}
	ew = ev
cQ:
	if bQ != 0 {
		goto cR
	}
	bR = bP
cS:
	bS = int32(uint32(bR) >> 4)
	if bS != 0 {
		goto cT
	}
	ex = 0
cU:
	if bS != 0 {
		goto cV
	}
	bT = bR
cW:
	bU = int32(uint32(bT) >> 2)
	if bU != 0 {
		goto cX
	}
	ey = 0
cY:
	if bU != 0 {
		goto cZ
	}
	ez = bT
c0:
	if Z != 0 {
		goto c1
	}
	eA = eu | base.B2i32(bN != ev) | ew | ex | ey + base.B2i32(1 < uint32(ez))
c2:
	eB = (bM^-1)&32 + ep + eA
	eC = 1
	eD = eq - eC
	if eD != 0 {
		bL = bL + 4
		Z = Z - eC
		ep = eB
		eq = eD
		er = bM
		goto cI
	}
	eE = eB
	goto cF
cJ:
	bM = er
	goto cK
cL:
	eu = et
	goto cM
cN:
	bP = bO
	goto cO
cP:
	ew = 8
	goto cQ
cR:
	bR = bQ
	goto cS
cT:
	ex = 4
	goto cU
cV:
	bT = bS
	goto cW
cX:
	ey = 2
	goto cY
cZ:
	ez = bU
	goto c0
c1:
	eA = es
	goto c2
cG:
	eF = eE
	goto cH
bv:
	b3 = 0
	goto m
bw:
	eI = eH
	goto bx
by:
	bX = bW
	goto bz
bA:
	eJ = 8
	goto bB
bC:
	bZ = bY
	goto bD
bE:
	eK = 4
	goto bF
bG:
	b1 = b0
	goto bH
bI:
	eL = 2
	goto bJ
bK:
	eM = b2
	goto bL
f:
	if b8 <= 0 {
		i = c
		j = f
		k = l
		goto b
	}
	gM = Fn14416(m, f, c, n)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	b9 = 0
	gO = m.G0
	e = gO - 16
	if u != 0 {
		goto c3
	}
	eX = b9
c4:
	if eX == 0 {
		goto c5
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if gP&4 == 0 {
		goto c6
	}
c7:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v < w {
		goto c8
	}
	h = w
c9:
	if h <= 0 {
		af = b9
		goto da
	}
	ca = ad
	eZ = b9
	cb = ac
	e0 = h
db:
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	H = *(*int32)(unsafe.Add(a, uint32(cb)))
	e1 = G ^ H
	e2 = 31
	cc = (G - H ^ H | e1 ^ G) >> (uint(e2) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cc
	e3 = -1
	e4 = cc ^ e3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e4
	cd = (H ^ (G ^ (H - G) | e1)) >> (uint(e2) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cd
	e5 = cd ^ e3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e5
	e6 = 1
	e7 = e5&(cc|eZ&e4) | cd&e6
	e8 = 4
	e9 = e0 - e6
	if e9 != 0 {
		ca = ca + e8
		eZ = e7
		cb = cb + e8
		e0 = e9
		goto db
	}
	af = e7
da:
	if v <= w {
		I = af
		goto o
	}
	fi = v - h
	if fi&1 != 0 {
		goto dc
	}
	ch = af
	ci = h
dd:
	if fi == 1 {
		I = ch
		goto o
	}
	ah = ad + ci<<2
	fl = v - ci
	fm = ch
de:
	gT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gT != 0 {
		goto df
	}
	ai = -1
dg:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	fn = -1
	fo = ai ^ fn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fo
	gU = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if gU != 0 {
		goto dh
	}
	aj = fn
di:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	fp = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fp
	fq = 1
	fr = fp&fq | aj&(fo&fq|fm&ai)
	fs = fl - 2
	if fs != 0 {
		ah = ah + 8
		fl = fs
		fm = fr
		goto de
	}
	I = fr
o:
	if w <= v {
		p = I
		goto d
	}
	ft = w - h
	if ft&1 != 0 {
		goto dj
	}
	cj = I
	ck = h
dk:
	if ft == 1 {
		p = cj
		goto d
	}
	al = ac + ck<<2
	fv = w - ck
	fw = cj
dl:
	gW = *(*int32)(unsafe.Add(a, uint32(al)))
	if gW != 0 {
		goto dm
	}
	am = -1
dn:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	fx = -1
	fy = am ^ fx
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fy
	gX = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gX != 0 {
		goto do
	}
	an = fx
dp:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	fz = an ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fz
	fA = fz | an&(fy|fw&am)
	fB = fv - 2
	if fB != 0 {
		al = al + 8
		fv = fB
		fw = fA
		goto dl
	}
	p = fA
d:
	fC = p
dq:
	if 0 <= fC {
		goto dr
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+88)))
	if g1&2 != 0 {
		goto ds
	}
dt:
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	g9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+24))
	hb = m.T0[ha].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bH, n, g6, g7, b, g8)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if hb == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	if c < 0 {
		goto du
	}
	hd = Fn14419(m, bH, l2, c, 0, 1)
	a = m.M
	fE = hd
dv:
	i = c
	j = f
	k = fE
	goto b
bM:
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c-11 < l0 {
		goto dw
	}
	if l0 < 0 {
		goto dx
	}
	gF = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(gF)
	b4 = f + 2
	b5 = c - l0 - 3
	gG = Fn16360(m, eO, b4, b5, 0)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG <= 0 {
		ab = x
		goto g
	}
	if 0 < b5 {
		goto dy
	}
	b6 = b4
dz:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(eV)
	eW = 1
	if l0 == eV {
		ab = eW
		goto g
	}
	base.MemoryCopy(m, b6+1, l1, l0)
	ab = eW
g:
	b7 = ab
p:
	b8 = b7
	goto f
bN:
	gu = Fn16475(m, f, c, l1, l0)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	b8 = gu
	goto f
bO:
	gr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aa = 0
	gs = Fn16472(m, gr, f, c, l1, l0, aa, aa, aa, aa)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	b8 = gs
	goto f
dw:
	Fn15026(m)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn15027(m, 8990324, 132, 8420574)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	eP = 0
	Fn15028(m, 4, 110, eP, eP)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	b7 = 0
	goto p
dx:
	Fn15026(m)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	Fn15027(m, 8990324, 135, 8420574)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	eQ = 0
	Fn15028(m, 4, 181, eQ, eQ)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	b7 = 0
	goto p
dy:
	eR = 0
	F = b4
dA:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if gI == 0 {
		goto q
	}
dB:
	eS = 1
	eT = F + eS
	eU = eR + eS
	if eU != b5 {
		eR = eU
		F = eT
		goto dA
	}
	b6 = eT
	goto dz
q:
	gJ = Fn16360(m, eO, F, 1, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ <= 0 {
		ab = x
		goto g
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if gL == 0 {
		goto q
	}
	goto dB
c3:
	eX = n
	goto c4
c5:
	eY = 0
	fC = base.B2i32(u == eY) - base.B2i32(n == eY)
	goto dq
dC:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fa = ae - gR
	if fa != 0 {
		p = fa
		goto d
	}
	ce = 0
	if ae <= ce {
		p = ce
		goto d
	}
	fb = ae<<2 - 4
	cf = fb + ac
	fc = ae + 1
	cg = ad + fb
dD:
	fd = *(*int32)(unsafe.Add(a, uint32(cg)))
	fe = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fd == fe {
		goto dE
	}
	if uint32(fe) < uint32(fd) {
		goto dF
	}
	fh = -1
dG:
	p = fh
	goto d
c6:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if gQ&4 == 0 {
		goto dC
	}
	goto c7
c8:
	h = v
	goto c9
dE:
	ff = 4
	fg = fc - 1
	if 2 <= fg {
		cf = cf - ff
		fc = fg
		cg = cg - ff
		goto dD
	}
	p = ce
	goto d
dF:
	fh = 1
	goto dG
dc:
	gS = *(*int32)(unsafe.Add(a, uint32(ad+h<<2)))
	if gS != 0 {
		goto dH
	}
	ag = -1
dI:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	fj = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fj
	fk = 1
	ch = fj&fk | ag&af
	ci = h + fk
	goto dd
dH:
	ag = 0
	goto dI
df:
	ai = 0
	goto dg
dh:
	aj = 0
	goto di
dj:
	gV = *(*int32)(unsafe.Add(a, uint32(ac+h<<2)))
	if gV != 0 {
		goto dJ
	}
	ak = -1
dK:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	fu = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fu
	cj = fu | ak&I
	ck = h + 1
	goto dk
dJ:
	ak = 0
	goto dK
dm:
	am = 0
	goto dn
do:
	an = 0
	goto dp
dr:
	Fn15026(m)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	Fn15027(m, 8982345, 199, 8451775)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	fD = 0
	Fn15028(m, 4, 132, fD, fD)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	i = c
	j = f
	k = l
	goto b
ds:
	g2 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	g3 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g4 = Fn14475(m, l3+92, g2, g3, b)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if g4 == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	goto dt
du:
	fE = -1
	goto dv
bP:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fF != 0 {
		goto dL
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fG = he - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fG
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(hf+fG<<2)))
	if uint32(cl) <= uint32(ao) {
		goto r
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = cl - ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fH - ap
	cm = 1
	cn = (fH - cm) & 15
	if ap&cm == 0 {
		co = ap
		cp = cn
		goto s
	}
	fI = 1
	fJ = ap - fI
	if cn != 0 {
		co = fJ
		cp = cn - fI
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hh
	co = fJ
	cp = 15
s:
	if cl == ao+cm {
		goto r
	}
	cq = cp
	fK = co
dM:
	if cq == 0 {
		goto dN
	}
	cr = cq - 1
dO:
	if cr != 0 {
		goto dP
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hl
	fL = 15
dQ:
	fM = fK - 2
	if fM != 0 {
		cq = fL
		fK = fM
		goto dM
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	goto n
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF - 1
	goto n
dN:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hj
	cr = 15
	goto dO
dP:
	fL = cr - 1
	goto dQ
}
func Fn16592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, I, h, o, J, K, L, d, N, O, P, Q, g, R, S, T int32
	var p, U, V, W, q, X, r, s, Y, f, Z, aa, ab, t, ac, ad int32
	var ae, af, ag, u, ah, ai, i, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, j, v, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, w, aK, aL, x, aM, aN, aO, aP, c, aQ, aR, aS int32
	var aT, y, z, aU, aV, A, aW, aX, aY, B, aZ, e, C, a0, a1, a2 int32
	var D, a3, a4, a5, a6, E, a7, a8, a9, ba, F, bb, bc, k, bd, be int32
	var l, G, bf, n, bg, H int32
	var bh int64
	_, _, _, _ = O, aG, aO, aX
	b = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn16533(m, J, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	H = b
i:
	m.G0 = h + 16
	return H
a:
	return 0
h:
	if l2 != 0 {
		goto j
	}
k:
	B = Fn16536(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	e = B
	C = 1
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch a0 - 1 {
	case 0:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
q:
	Fn16535(m, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = C
r:
	G = Fn16536(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if G != 0 {
		e = G
		C = l
		goto m
	}
	n = l
f:
	Fn16538(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	H = n
	goto i
j:
	O = Fn15030(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if R != 0 {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r != 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if w == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = m.T0[w].(func(*base.Module, int32, int32) int32)(m, aN, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
c:
	m.G0 = g + 16
	aX = Fn15031(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto k
s:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8988820, 329, 8884311)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 44, 117, p, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
t:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8988820, 333, 8884311)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 44, 786690, q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
g:
	Fn15026(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15027(m, 8988820, y, 8884311)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 44, z, A, A)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
b:
	Fn15957(m, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn15908(m, aR, 8988820, 404)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14406(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
u:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	Y = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if Y == s {
		goto w
	}
	f = Fn15956(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch aa - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		c = b
		goto b
	}
w:
	y = 347
	z = 118
	goto g
x:
	y = 352
	z = 524303
	goto g
d:
	v = Fn15966(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aD, v)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn16014(m, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = j
	goto b
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aA = Fn15965(m, f, 8457115, ay, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		c = b
		goto b
	}
	j = b
	goto d
B:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aw = Fn15964(m, f, 8556435, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		j = b
		goto d
	}
	c = b
	goto b
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = Fn15176(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn15964(m, f, 8445663, aq, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto C
	}
	c = b
	goto b
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = Fn17053(m, ag, g+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u <= 0 {
		c = b
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = Fn14102(m, ai, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if i == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = Fn15965(m, f, 8827883, ak, u)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = i
		goto b
	}
	an = Fn15961(m, f, 8719089, i)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		j = i
		goto d
	}
	c = i
	goto b
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = Fn17053(m, ab, g+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if t <= 0 {
		c = b
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = Fn15965(m, f, 8489827, ad, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		j = b
		goto d
	}
	c = b
	goto b
D:
	c = 0
	goto b
v:
	Fn15026(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15027(m, 8988820, 410, 8884311)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 44, 118, x, x)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
l:
	n = 1
	goto f
e:
	Fn16535(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto r
	}
	n = 0
	goto f
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9 == 5 {
		goto E
	}
	F = 0
F:
	bb = Fn16930(m, o, F)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	k = bb
	goto e
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 6 {
		goto G
	}
	E = 0
H:
	a7 = Fn16932(m, o, E)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = a7
	goto e
n:
	if l3 == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 == 1 {
		goto I
	}
	D = 0
J:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bh
	a3 = Fn16592(m, l0, h+4, l2, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	k = a3
	goto e
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = a2
	goto J
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = a6
	goto H
E:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = ba
	goto F
}
func Fn18845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aN, o, aO, b, aP, S, aQ, aR, aS, aT, aU, c, aV, d, T int32
	var aW, aX, U, aY, aZ, a0, V, W, X, Y, a1, a2, a3, Z, aa, a4 int32
	var p, ab, ac, a5, a6, a7, a8, t, a9, ba, bb, bc, bd, be, bf, bg int32
	var j, bh, ad, bi, bj, bk, q, bl, ae, af, bm, e, bn, ag, ah, bo int32
	var bp, n, u, v, w, bq, ai, br, x, r, aj, ak, al, y, am, an int32
	var z, A, ao, ap, B, C, aq, D, E, ar, F, G, as, at, au, av int32
	var aw, ax, ay, az, bs, H, aA, aB, I, aC, J, K, aD, L, N, aE int32
	var O, P, aF, aG, Q, bt, bu, aH, aI, bv, k, g, bw, bx, by, bz int32
	var bA, bB, bC, bD, aJ, bE, h, i, l, bF, bG, bH, bI, bJ, aK, f int32
	var bK, aL, aM, bL, R int32
	var bM, bN int64
	s = 0
	aN = m.G0
	o = aN - 16
	m.G0 = o
	if l0 == s {
		R = s
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15321(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if b == 0 {
		R = s
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if S == 2 {
		goto k
	}
	if uint32(S) < 3 {
		goto f
	}
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15027(m, 8977656, 648, 8688238)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	Fn15028(m, 57, 786691, 8958279, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = 0
b:
	Fn15322(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aL = f
	aM = 0
l:
	Fn14444(m, aL)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	R = aM
e:
	m.G0 = o + 16
	return R
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	c = Fn14443(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
n:
	d = b + 8
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		goto o
	}
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U != 0 {
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != -1 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if X == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = X
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Y != 0 {
		goto t
	}
u:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a2&4 != 0 {
		goto v
	}
w:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ba == 1 {
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bc & -5
y:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bd&3 != 0 {
		goto z
	}
A:
	aL = c
	aM = b
	goto l
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.B2i32(uint32(aQ) < 2048)
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13076
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	goto n
o:
	aW = Fn15766(m, d, T)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		f = c
		goto b
	}
	goto p
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aZ = Fn15761(m, d, U, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		f = c
		goto b
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if W == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	goto d
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Y
	goto u
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = m.G0
	p = a4 - 16
	m.G0 = p
	ab = b + 8
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 1 {
		goto B
	}
	a7 = Fn15774(m, ac, ab, 0, Z, aa, p+12, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	t = a7
C:
	if 0 < t {
		goto D
	}
E:
	m.G0 = p + 16
	if t <= 0 {
		f = c
		goto b
	}
	goto w
B:
	a5 = Fn15775(m, ac, ab, Z, aa, p+12, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = a5
	goto C
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9 + 1
	goto E
x:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bb | 4
	goto y
z:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be == 0 {
		f = c
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf == 0 {
		f = c
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg == 0 {
		f = c
		goto b
	}
	j = 0
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	if ad != 0 {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = Fn14379(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto G
	}
	e = ae
H:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = b + 8
	ah = 0
	bo = Fn15777(m, bn, ag, ah, ah)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = v - 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bq&4 != 0 {
		goto J
	}
	if v == 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(bs+w<<2)))
	aA = 0
	aB = 16
	I = int32(uint32(H) >> (uint(aB) % 32))
	if I != 0 {
		goto L
	}
	aC = aA
M:
	if I != 0 {
		goto N
	}
	J = H
O:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto P
	}
	aD = 0
Q:
	if K != 0 {
		goto R
	}
	L = J
S:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto T
	}
	aE = 0
U:
	if N != 0 {
		goto V
	}
	O = L
W:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto X
	}
	aF = 0
Y:
	if P != 0 {
		goto Z
	}
	aG = O
aa:
	Q = w<<5 | base.B2i32(H != aA) | aC | aD | aE | aF + base.B2i32(1 < uint32(aG))
h:
	bt = Fn15752(m, q, ag, Q, 80, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH == 0 {
		goto ab
	}
	k = aH
ac:
	g = Fn14407(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if g == 0 {
		h = k
		i = e
		l = j
		goto c
	}
	bM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bN
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bx&-4 | (by&1 | 4) | 2
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = Fn14397(m, k, bz, g, bA, q)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14404(m, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bB == 0 {
		h = k
		i = e
		l = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aJ = 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE + aJ
	h = k
	i = e
	l = aJ
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF != h {
		goto ad
	}
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bH != i {
		goto af
	}
j:
	Fn14383(m, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aK = l
ag:
	if aK <= 0 {
		f = c
		goto b
	}
	goto A
F:
	bi = m.T0[ad].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aK = bi
	goto ag
g:
	h = j
	i = 0
	l = j
	goto c
G:
	af = Fn14408(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	e = af
	goto H
I:
	h = 0
	i = e
	l = j
	goto c
i:
	h = 0
	i = e
	l = j
	goto c
J:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < ai {
		goto ah
	}
	ay = u
ai:
	if v != 0 {
		goto aj
	}
	az = 0
ak:
	Q = az
	goto h
ah:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	x = br
	r = w
	aj = u
	ak = ai
	al = u
al:
	if r != 0 {
		goto am
	}
	y = -1
an:
	am = 0
	an = 16
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	A = int32(uint32(z) >> (uint(an) % 32))
	if A != 0 {
		goto ao
	}
	ao = am
ap:
	ap = 0
	if A != 0 {
		goto aq
	}
	B = z
ar:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto as
	}
	aq = ap
at:
	if C != 0 {
		goto au
	}
	D = B
av:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto aw
	}
	ar = 0
ax:
	if E != 0 {
		goto ay
	}
	F = D
az:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto aA
	}
	as = 0
aB:
	if G != 0 {
		goto aC
	}
	at = F
aD:
	if r != 0 {
		goto aE
	}
	au = ao | base.B2i32(z != ap) | aq | ar | as + base.B2i32(1 < uint32(at))
aF:
	av = (y^-1)&32 + aj + au
	aw = 1
	ax = ak - aw
	if ax != 0 {
		x = x + 4
		r = r - aw
		aj = av
		ak = ax
		al = y
		goto al
	}
	ay = av
	goto ai
am:
	y = al
	goto an
ao:
	ao = an
	goto ap
aq:
	B = A
	goto ar
as:
	aq = 8
	goto at
au:
	D = C
	goto av
aw:
	ar = 4
	goto ax
ay:
	F = E
	goto az
aA:
	as = 2
	goto aB
aC:
	at = G
	goto aD
aE:
	au = am
	goto aF
aj:
	az = ay
	goto ak
K:
	Q = 0
	goto h
L:
	aC = aB
	goto M
N:
	J = I
	goto O
P:
	aD = 8
	goto Q
R:
	L = K
	goto S
T:
	aE = 4
	goto U
V:
	O = N
	goto W
X:
	aF = 2
	goto Y
Z:
	aG = P
	goto aa
ab:
	aI = Fn14407(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aI == 0 {
		goto i
	}
	k = aI
	goto ac
ad:
	Fn14406(m, h)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ae
af:
	Fn14406(m, i)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn20180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, r, g, s, t, u, h, v, w, T, U, x, y, z, A int32
	var B, C, D, f, V, W, i, j, k, E, X, Y, F, G, l, n int32
	var Z, H, o, aa, ab, ac, ad, b, ae, d, af, I, J, c, ag, ah int32
	var ai, aj, ak, K, al, L, am, N, O, e, an, P, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, Q, R, aF int32
	var S int64
	_, _ = az, aB
	p = 0
	if l2 == 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		return aF
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if q == 0 {
		goto h
	}
	r = q
	g = l2 + 1
	s = p
i:
	t = (s + r&223) * -1640531535
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		r = u
		g = g + 1
		s = t
		goto i
	}
	h = t
j:
	v = l0 + 432
	w = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if w != 0 {
		goto k
	}
	y = l0 + 436
	z = l0 + 440
l:
	A = 25704900
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if B == 0 {
		l = A
		goto c
	}
	C = z
	D = B
m:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h != V {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = W
	j = l2
n:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == E {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[113]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[113]))))
	if X != Y {
		goto d
	}
p:
	F = 1
	i = i + F
	j = j + F
	goto n
h:
	h = p
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = base.I32_rem_u_s(h, T)
	x = w + U<<3
	y = x
	z = x + 4
	goto l
c:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if l3 == 0 {
		goto e
	}
	if n != 0 {
		goto e
	}
	Z = Fn28022(m, l2)
	a = m.M
	H = Z & 1073741823
	o = H + 61
	S = base.I64_extend_i32_u(o)
	if l0 != 0 {
		goto q
	}
	ac = Fn19930(m, S)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = ac
r:
	if b == 0 {
		goto s
	}
	if o != 0 {
		goto t
	}
u:
	ae = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ae)
	d = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	J = H + I
	if J != 0 {
		goto v
	}
w:
	c = Fn20167(m, v, d, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if c == 0 {
		Q = b
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if ah != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 0 {
		goto b
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < ak {
		goto x
	}
y:
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(K)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = al + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if L == K {
		goto b
	}
	Fn19984(m, L, 8397351, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 7
	O = *(*int32)(unsafe.Add(a, uint32(N)+168))
	if O == 0 {
		goto b
	}
	e = O
z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	an = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = an + 1
	P = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if P != 0 {
		e = P
		goto z
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ao) <= uint32(c) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ap) <= uint32(c) {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(ar) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	return 0
B:
	l = A
	goto c
d:
	G = D - 1
	if G != 0 {
		C = f
		D = G
		goto m
	}
	goto B
o:
	if k != 0 {
		goto p
	}
	l = f
	goto c
f:
	R = 20
	return Q + l1*R - R
e:
	if n != 0 {
		Q = n
		goto f
	}
	return 0
q:
	aa = Fn19943(m, l0, S)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		b = aa
		goto r
	}
a:
	return 0
s:
	return 0
t:
	base.MemoryFill(m, b, int32(0), o)
	goto u
v:
	base.MemoryCopy(m, d, l2, J)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto y
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if at != 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, _consts[114]))
	if av != 0 {
		goto D
	}
E:
	aD = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[aD].(func(*base.Module, int32))(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return 0
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	return 0
C:
	Fn19923(m, l0, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return 0
D:
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 25704416
	aA = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aA - ax
	aB = 25704452
	aC = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aC - 1
	goto E
}
func Fn20187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, ac, u, ad, b, e, g, v, w, x, k, ae, h, y, af, z int32
	var l, A, ag, ah, n, f, o, B, C, D, E, i, F, G, H, I int32
	var J, ai, aj, K, ak, al, am, j, an, ao, ap, aq, ar, p, as, at int32
	var au, q, av, aw, L, ax, d, N, O, P, Q, R, S, T, U, ay int32
	var az, r, s, V, aA, aB, t, W, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, c, aM int32
	var X, Y, Z, aa int64
	_, _, _ = at, aG, aI
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < 0 {
		goto g
	}
	if l0 != 0 {
		goto h
	}
i:
	c = 0
b:
	aM = m.G0
	m.G0 = aM + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = *(*int32)(unsafe.Add(a, _consts[114]))
	if ai != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[119]))
	L = m.T0[aw].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if L != 0 {
		d = L
		goto c
	}
	c = 7
	goto b
h:
	u = l1 - 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4001 <= uint32(ad) {
		goto k
	}
	z = l0
	l = u
l:
	A = z + int32(uint32(l)>>3)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	ah = int32(int64(ag) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(ah)
	c = 0
	goto b
m:
	n = e + 1
	f = b + 12
	o = base.I32_rem_u_s(e, int32(125))
	B = *(*int32)(unsafe.Add(a, uint32(f+o<<2)))
	if B != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 124 <= uint32(H) {
		goto e
	}
	I = o
	J = H
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 1
	*(*int32)(unsafe.Add(a, uint32(f+I<<2))) = n
	goto i
k:
	b = l0
	e = u
p:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto m
	}
	v = base.I32_div_u_s(e, g)
	w = b + v<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		h = x
		goto f
	}
	k = Fn20186(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w+12))) = k
	if k != 0 {
		h = k
		goto f
	}
	c = 7
	goto b
q:
	z = h
	l = y
	goto l
f:
	y = e - g*v
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4000 < uint32(af) {
		b = h
		e = y
		goto p
	}
	goto q
a:
	return 0
n:
	C = o
	D = B
r:
	if D == n {
		goto s
	}
	E = C + 1
	if uint32(E) <= 124 {
		goto t
	}
	i = 0
u:
	F = *(*int32)(unsafe.Add(a, uint32(f+i<<2)))
	if F != 0 {
		C = i
		D = F
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(G) < 62 {
		I = i
		J = G
		goto o
	}
	goto e
s:
	c = 0
	goto b
t:
	i = E
	goto u
c:
	N = 500
	base.MemoryCopy(m, d, f, N)
	O = 0
	base.MemoryFill(m, f, O, N)
	P = 4000
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = 125
	S = base.I32_div_u_s(Q, R)
	T = S + base.B2i32(Q != S*R)
	if uint32(T) <= uint32(P) {
		goto v
	}
	U = T
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	ay = Fn20187(m, b, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = O
	s = ay
x:
	V = *(*int32)(unsafe.Add(a, uint32(r+d)))
	if V != 0 {
		goto y
	}
	t = s
z:
	W = r + 4
	if W != 500 {
		r = W
		s = t
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, _consts[114]))
	if aC != 0 {
		goto A
	}
B:
	aK = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[aK].(func(*base.Module, int32))(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = t
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, _consts[120]))
	K = m.T0[aj].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(al) <= 499 {
		goto C
	}
D:
	X = *(*int64)(unsafe.Add(a, _consts[122]))
	if X <= 0 {
		goto d
	}
	Y = base.I64_extend_i32_s(K)
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if X-Y <= Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
d:
	am = *(*int32)(unsafe.Add(a, _consts[119]))
	j = m.T0[am].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, _consts[116]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[117]))
	p = ap + ar
	*(*int32)(unsafe.Add(a, _consts[117])) = p
	as = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(as) < uint32(p) {
		goto G
	}
H:
	at = 25704452
	au = *(*int32)(unsafe.Add(a, _consts[118]))
	q = au + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = q
	av = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(q) <= uint32(av) {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = q
	d = j
	goto c
C:
	*(*int32)(unsafe.Add(a, _consts[121])) = 500
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[123])) = 1
	aa = *(*int64)(unsafe.Add(a, _consts[126]))
	if aa == 0 {
		goto d
	}
	if Z < aa-Y {
		goto d
	}
	c = 7
	goto b
F:
	c = 7
	goto b
G:
	*(*int32)(unsafe.Add(a, _consts[124])) = p
	goto H
v:
	U = P
	goto w
y:
	aA = Fn20187(m, b, V)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = aA | s
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, _consts[116]))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 25704416
	aH = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aH - aE
	aI = 25704452
	aJ = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aJ - 1
	goto B
}
func Fn20204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, c, K, L, N, O, P, Q, R, S, s, T, U, V, W, d int32
	var h, X, Y, t, u, v, Z, e, aa, ab, i, ac, w, ad, x, y int32
	var ae, z, af, ag, A, ah, B, ai, aj, ak, al, am, an, ao, j, ap int32
	var aq, k, ar, as, at, au, av, l, aw, ax, ay, az, aA, aB, n, C int32
	var b int32
	var aC, D, E, aD, F, o, f, aE, G, p, H, q, r, aF, g, I int64
	var aG, aH, aI int64
	_, _ = N, au
	J = m.G0
	c = J - 160
	m.G0 = c
	switch l1 - 1 {
	case 0:
		goto i
	default:
		b = 12
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 9:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 15:
		goto p
	case 19:
		goto q
	case 39:
		goto r
	case 42:
		goto s
	}
a:
	m.G0 = c + 160
	return b
r:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	b = C
	goto a
q:
	l = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == l {
		n = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, _consts[127]))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, ax, c+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		n = 1
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	n = base.B2i32(aH != aI)
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	b = l
	goto a
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = int64(*(*int32)(unsafe.Add(a, uint32(ao)+8)))
	j = 0
	ap = Fn19928(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		b = j
		goto a
	}
	k = Fn19930(m, aG)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if k == 0 {
		b = j
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	au = Fn19954(m, at, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	b = j
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = Fn19948(m, 8580673, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	b = 0
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < 0 {
		goto t
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if A == 0 {
		goto u
	}
	aj = B | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(aj)
	b = 0
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < 0 {
		goto v
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if y == 0 {
		goto w
	}
	ag = z | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(ag)
	b = 0
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S <= 0 {
		goto x
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	s = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, _consts[128]))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, T, c+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto y
	}
	D = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	E = aC + D - 1
	aD = base.I64_rem_s(E, D)
	F = E - aD
	o = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if F <= o {
		b = s
		goto a
	}
	f = int64(*(*int32)(unsafe.Add(a, uint32(c)+72)))
	aE = base.I64_rem_s(o, f)
	G = o + (aE ^ -1) + f
	p = F - 1
	H = p + f
	if H <= G {
		b = s
		goto a
	}
	q = G
z:
	if q < p {
		goto A
	}
	r = p
B:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
C:
	h = 0
	X = base.B2i32(d < h)
	if d < h {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[129]))
	if Y <= d {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	if t == 0 {
		goto D
	}
	u = t + d*20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 <= v {
		e = v
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if Z != 1 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 8
	g = -1
d:
	if g < 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, _consts[131]))
	i = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, 9357320, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	if base.B2i32(i < 0)&base.B2i32(w == 27) != 0 {
		goto C
	}
	if i < 0 {
		x = w
		goto g
	}
	if i != 1 {
		goto h
	}
	I = r + f
	if H <= I {
		b = 0
		goto a
	}
	q = I
	goto z
l:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	b = 0
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	b = 0
	goto a
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	b = 0
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, _consts[132]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
		b = 0
		goto a
	}
b:
	return 0
x:
	b = 0
	goto a
y:
	b = 1802
	goto a
h:
	b = 778
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	goto h
E:
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
	x = ad
	goto g
A:
	r = q
	goto B
c:
	aa = Fn12009(m, e)
	a = m.M
	if aa != 0 {
		goto F
	}
	aF = Fn27777(m, e, r, h)
	a = m.M
	g = aF
	goto d
f:
	if X == 0 {
		e = d
		goto c
	}
	g = -1
	goto d
D:
	e = d
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[63])) = 70
	g = -1
	goto d
v:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(ae)>>2) & 1
	b = 0
	goto a
w:
	af = z & 65531
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(af)
	b = 0
	goto a
t:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(ah)>>4) & 1
	b = 0
	goto a
u:
	ai = B & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(ai)
	b = 0
	goto a
}
func Fn20241(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, N, c, O, d, P, r, Q, R, s, S, T, t, u, U, h int32
	var v, i, e, V, j, b, W, w, x, X, Y, Z, aa, ab, ac, y int32
	var ad, ae, z, af, A, ag, ah, ai, B, aj, C, ak, al, am, D, an int32
	var E, ao, F, f, k, G, H, l, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, n, o, I, aB, J, K, aC, aD, aE, aF, p, L int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, g int32
	var aT int64
	_, _, _, _, _, _, _ = Z, at, av, aE, aH, aN, aP
	q = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O == q {
		h = q
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if 4 <= uint32(d) {
		goto f
	}
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if P == 0 {
		goto h
	}
	u = 2
i:
	U = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(U)
	h = u
c:
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = V + 120
	b = Fn19930(m, base.I64_extend_i32_u(j))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	g = 7
b:
	m.G0 = c + 16
	return g
j:
	if j != 0 {
		goto k
	}
l:
	y = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	ad = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	ae = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(ae)
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(h)
	z = 524294
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	A = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, v, y, z, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A == 0 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if D != 2 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < E {
		goto p
	}
	J = D
q:
	if J&255 == 2 {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, K, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 0 {
		goto t
	}
u:
	aJ = *(*int32)(unsafe.Add(a, _consts[114]))
	if aJ != 0 {
		goto v
	}
w:
	aR = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[aR].(func(*base.Module, int32))(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = A
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if X == 0 {
		goto y
	}
z:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ab == 5 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(d)
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ac)
	g = s
	goto b
f:
	if d != 5 {
		h = 2
		goto c
	}
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	s = m.T0[R].(func(*base.Module, int32, int32) int32)(m, r, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s != 0 {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T != 0 {
		goto A
	}
	t = 0
B:
	u = t
	goto i
a:
	return 0
A:
	t = 2
	goto B
y:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, w, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto z
k:
	base.MemoryFill(m, b, int32(0), j)
	goto l
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ah&1 != 0 {
		goto C
	}
D:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+48))
	C = m.T0[aj].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C&1024 != 0 {
		goto E
	}
F:
	if C&4096 == 0 {
		goto e
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(am)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = b
	g = 0
	goto b
C:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(ai)
	goto D
E:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(al)
	goto F
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if an == 0 {
		goto s
	}
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = 0
	f = F
	k = ao
	G = F
	H = E
G:
	l = *(*int32)(unsafe.Add(a, uint32(f+k)))
	if l != 0 {
		goto H
	}
	n = k
	o = H
I:
	*(*int32)(unsafe.Add(a, uint32(f+n))) = 0
	I = G + 1
	if I < o {
		f = f + 4
		k = n
		G = I
		H = o
		goto G
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	J = aB
	goto q
H:
	ap = *(*int32)(unsafe.Add(a, _consts[114]))
	if ap != 0 {
		goto J
	}
K:
	ax = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[ax].(func(*base.Module, int32))(m, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = aA
	o = az
	goto I
J:
	aq = *(*int32)(unsafe.Add(a, _consts[116]))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 25704416
	au = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = au - ar
	av = 25704452
	aw = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aw - 1
	goto K
t:
	aG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	aK = *(*int32)(unsafe.Add(a, _consts[116]))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 25704416
	aO = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aO - aL
	aP = 25704452
	aQ = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aQ - 1
	goto w
}
func Fn21135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, R, b, d, B, C, S, f, D, T, U, c, V, p, i int32
	var E, j, q, r, k, F, W, G, s, H, I, t, X, J, Y, K int32
	var Z, u, L, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l, al int32
	var am, an, ao, ap, aq, ar, as, at, au, N, n, av, aw, v, ax, ay int32
	var az, O, aA, aB, P, g, w, aC, aD, aE, e, aF, x, Q, o, aG int32
	var aH, aI, aJ, aK, y int32
	var h int64
	_, _ = ap, ar
	z = l3
	A = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C < A {
		goto k
	}
	f = C
l:
	D = 7
	T = Fn19928(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		n = D
		goto b
	}
	c = Fn19930(m, base.I64_extend_i32_s(f)+1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		n = D
		goto b
	}
	if f != 0 {
		goto m
	}
n:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(p)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch i - 34 {
	case 0, 5:
		goto d
	case 1, 2, 3, 4:
		goto e
	default:
	}
	switch i - 91 {
	case 0, 5:
		goto d
	default:
	}
e:
	J = Fn28022(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if Y == 0 {
		goto o
	}
p:
	if z != 0 {
		goto q
	}
	u = 1
r:
	L = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if L != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+76))
	af = *(*int32)(unsafe.Add(a, uint32(d)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ae, b+4, u, c, J, af, ag, 14191)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = aj
f:
	al = *(*int32)(unsafe.Add(a, _consts[114]))
	if al != 0 {
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[at].(func(*base.Module, int32))(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N == 0 {
		goto v
	}
	n = N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn21125(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
g:
	m.G0 = b + 16
	return y
k:
	S = Fn28022(m, B)
	a = m.M
	f = S
	goto l
v:
	if l1 == 0 {
		goto w
	}
x:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q == 0 {
		o = g
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(g+Q*24-4))) = uint8(z)
	o = g
c:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(aG+aH<<2-4))) = o
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = aI
	goto g
a:
	return 0
m:
	base.MemoryCopy(m, c, B, f)
	goto n
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if E == 0 {
		t = p
		goto h
	}
	if i == 91 {
		goto z
	}
	j = i
A:
	q = E
	r = 1
	k = p
B:
	F = r + 1
	if j != q&255 {
		goto C
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	if W != j {
		t = k
		goto h
	}
	G = j
	s = r + 2
D:
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(G)
	H = k + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s+c))))
	if I != 0 {
		q = I
		r = s
		k = H
		goto B
	}
	t = H
h:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(X)
	goto e
z:
	j = 93
	goto A
C:
	G = q
	s = F
	goto D
o:
	K = Fn21089(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if K != 0 {
		l = K
		goto f
	}
	goto p
q:
	u = 3
	goto r
s:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aa, b+4, u, c, J, 14191)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = ac
	goto f
t:
	am = *(*int32)(unsafe.Add(a, _consts[116]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 25704416
	aq = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aq - an
	ar = 25704452
	as = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = as - 1
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn21125(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	y = 0
	goto g
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v&7 != 0 {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = Fn19928(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto i
	}
	O = Fn19932(m, ax, base.I64_extend_i32_u(v<<2+32))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = aB
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P + 1
	goto x
E:
	P = v
	goto F
y:
	w = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == w {
		goto G
	}
	x = w
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	o = x
	goto c
G:
	aD = Fn19928(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto I
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	o = w
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	x = e
	goto H
I:
	e = Fn19930(m, 44)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e != 0 {
		goto J
	}
	goto j
	goto j
}
func Fn21171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, s, w, x, aq, ar, d, as, i, y, at, au, av, N, O, z int32
	var c, P, aw, f, A, j, Q, ax, k, R, ay, S, l, T, B, U int32
	var V, W, X, az, aA, n, aB, aC, Y, aD, aE, Z, aF, C, b, aG int32
	var g, D, o, aa, aH, p, ab, aI, ac, q, ad, E, ae, af, ag, ah int32
	var aJ, aK, r, aL, aM, ai, aN, aO, aP, h, F, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, G, e, aj, ak, H, al, I int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, J, am, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, an int32
	var K, L, t, bp, bq, u, ao, br, bs, v, bt, bu int64
	_, _, _, _, _, _ = aU, aW, a8, ba, bj, bl
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ap != 0 {
		goto g
	}
	s = 0
	w = 8
	x = 1
	K = base.I64_extend_i32_s(l3) + base.I64_extend_i32_u(l2)<<37 + 68719476736
	L = 32
k:
	aq = Fn19928(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto h
	}
	d = Fn19932(m, s, L&4294967264|8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	i = d + w
	t = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	y = Fn21160(m, l0, K)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto l
	}
	N = 0
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if O|N == 0 {
		s = d
		w = w + 32
		x = x + 1
		K = K + 2147483648
		L = L + 32
		goto k
	}
	if O != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if C != 0 {
		G = C
		goto c
	}
	if z <= 0 {
		G = C
		goto c
	}
	u = base.I64_extend_i32_u(z)
o:
	ao = u - 1
	b = d + 8 + base.I32_wrap_i64(ao)<<5
p:
	aG = m.G0
	g = aG - 16
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(q)+1)))
	E = ad & 255
	if 0 <= ad {
		goto r
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(q)+2)))
	af = ae & 255
	if 0 <= ae {
		goto s
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(q)+3)))
	if 0 <= ag {
		goto t
	}
	ah = 1
	aJ = Fn21152(m, q+ah, g+8)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK & 2147483647
	r = aJ + ah
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	aL = Fn21152(m, r+q, b+24)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = aL + aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = g + 16
	if aP == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if uint64(u) < 2 {
		goto e
	}
	h = b - 32
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != 0 {
		goto u
	}
v:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(h))) = v
	bt = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	a0 = Fn21160(m, l0, bt+(u<<31+bu<<37)+64424509440)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a2 == 0 {
		u = ao
		goto o
	}
	e = d
b:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < aj {
		goto w
	}
x:
	bf = *(*int32)(unsafe.Add(a, _consts[114]))
	if bf != 0 {
		goto y
	}
z:
	bn = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[bn].(func(*base.Module, int32))(m, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
g:
	an = 0
A:
	return an
c:
	if G == 0 {
		an = d
		goto A
	}
	e = d
	goto b
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = a3
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	if s == 0 {
		goto g
	}
	e = s
	goto b
a:
	return 0
l:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	N = (av ^ -1) & 1
	goto m
n:
	if z <= 0 {
		goto e
	}
	c = d + 8
	P = 0
B:
	aw = m.G0
	f = aw - 16
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	T = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	B = T & 255
	if 0 <= T {
		goto D
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	V = U & 255
	if 0 <= U {
		goto E
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	if 0 <= W {
		goto F
	}
	X = 1
	az = Fn21152(m, l+X, f+8)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA & 2147483647
	n = az + X
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	aB = Fn21152(m, n+l, c+24)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = aB + aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
j:
	m.G0 = f + 16
	Z = P + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z < aF {
		c = c + 32
		P = Z
		goto B
	}
	goto e
G:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD + k + 1
	aE = Fn21152(m, R, f+8)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bq = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bp + bq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE + j + k
	goto j
C:
	Q = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if j < Q {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto j
H:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	k = 0
J:
	R = k + (ax + j)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ay != 0 {
		goto G
	}
	S = k + 1
	if j-Q+S != 0 {
		k = S
		goto J
	}
	goto I
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	n = 2
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B<<7&16256 | V
	n = 3
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V<<7&16256 | B<<14&2080768 | W
	n = 4
	goto f
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + p + 1
	aO = Fn21152(m, ab, g+8)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br + bs
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + o + p
	goto i
q:
	aa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if o < aa {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto i
L:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	p = 0
N:
	ab = p + (aH + o)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aI != 0 {
		goto K
	}
	ac = p + 1
	if o-aa+ac != 0 {
		p = ac
		goto N
	}
	goto M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	r = 2
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E<<7&16256 | af
	r = 3
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af<<7&16256 | E<<14&2080768 | ag
	r = 4
	goto d
u:
	aQ = *(*int32)(unsafe.Add(a, _consts[114]))
	if aQ != 0 {
		goto O
	}
P:
	aY = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[aY].(func(*base.Module, int32))(m, F)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto v
O:
	aR = *(*int32)(unsafe.Add(a, _consts[116]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25704416
	aV = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aV - aS
	aW = 25704452
	aX = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aX - 1
	goto P
w:
	ak = aj
	H = e + 8
	al = 0
Q:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto R
	}
	J = ak
S:
	am = al + 1
	if am < J {
		ak = J
		H = H + 32
		al = am
		goto Q
	}
	goto x
R:
	a4 = *(*int32)(unsafe.Add(a, _consts[114]))
	if a4 != 0 {
		goto T
	}
U:
	bc = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[bc].(func(*base.Module, int32))(m, I)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	J = be
	goto S
T:
	a5 = *(*int32)(unsafe.Add(a, _consts[116]))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 25704416
	a9 = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = a9 - a6
	ba = 25704452
	bb = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = bb - 1
	goto U
y:
	bg = *(*int32)(unsafe.Add(a, _consts[116]))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 25704416
	bk = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = bk - bh
	bl = 25704452
	bm = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = bm - 1
	goto z
}
func Fn21198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, ad, r, D, E, ae, F, af, ag, k, l, s, j, G, n, H int32
	var f, t, I, ah, ai, J, u, aj, ak, K, o, v, w, L, N, al int32
	var am, O, P, g, an, Q, R, h, x, ao, y, c, ap, S, T, U int32
	var V, z, i, aq, A, W, p, X, ar, Y, as, at, au, av, aw, ax int32
	var ay, Z, b, az, aA, aa, aB, aC, d, aD, q, aE, ab, aF, B, ac int32
	var e, aG, aH, aI, aJ, aK, aL, aM int64
	_, _ = an, ao
	C = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ad != 0 {
		goto a
	}
	r = l2 + 32
	D = r + l1*12
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)+8))
	F = ae + E*56
	af = *(*int32)(unsafe.Add(a, uint32(F-48)))
	ag = *(*int32)(unsafe.Add(a, uint32(F-52)))
	k = af - ag + 1
	if l1 <= 0 {
		goto e
	}
	l = l1*12 + l2 + 28
	s = l1 + 1
f:
	j = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if j != 0 {
		goto g
	}
	G = s - 1
	if 2 <= G {
		l = l - 12
		s = G
		goto f
	}
	h = -1
	x = 0
b:
	ao = base.B2i32(h < 0)
	if h < 0 {
		goto h
	}
	y = h
i:
	c = r + y*12
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 0 {
		goto a
	}
	S = y + 1
	T = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if T <= S {
		goto a
	}
	if h < 0 {
		goto j
	}
	U = x
k:
	V = T
	z = S
l:
	i = r + z*12
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < A {
		goto m
	}
	B = V
n:
	ac = z + 1
	if ac < B {
		V = B
		z = ac
		goto l
	}
a:
	return
e:
	h = -1
	x = 0
	goto b
g:
	n = 0
	if j <= n {
		g = n
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if j != 1 {
		goto o
	}
	w = n
	L = C
p:
	N = H + L*56
	al = *(*int32)(unsafe.Add(a, uint32(N)+8))
	am = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = al - am + 1
	if O < w {
		goto q
	}
	P = O
r:
	g = P
c:
	an = base.B2i32(g < k)
	if g < k {
		goto s
	}
	Q = s - 2
t:
	if g < k {
		goto u
	}
	R = g
v:
	h = Q
	x = R
	goto b
o:
	f = H + 60
	t = n
	I = C
w:
	ah = *(*int32)(unsafe.Add(a, uint32(f-52)))
	ai = *(*int32)(unsafe.Add(a, uint32(f-56)))
	J = ah - ai + 1
	if J < t {
		goto x
	}
	u = J
y:
	aj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aj - ak + 1
	if K < u {
		goto z
	}
	o = K
A:
	v = I + 2
	if j&2147483646 != v {
		f = f + 112
		t = o
		I = v
		goto w
	}
	if j&1 == 0 {
		g = o
		goto c
	}
	w = o
	L = v
	goto p
x:
	u = t
	goto y
z:
	o = u
	goto A
q:
	P = w
	goto r
s:
	Q = -1
	goto t
u:
	R = 0
	goto v
h:
	y = l1
	goto i
j:
	U = k
	goto k
m:
	W = 56
	p = A*W - W
	X = A + 1
B:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = ar + p
	as = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	at = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if U < as-at+1 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = Fn19928(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	if ax == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto a
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	B = aF
	goto n
F:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = aA * 56
	if aa != 0 {
		goto G
	}
H:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = aC + p
	aG = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD + q
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aE - q
	ab = X - q
	if uint32(q) < uint32(ab) {
		p = p - 56
		X = ab
		goto B
	}
	goto E
d:
	return
C:
	Z = 56
	b = Fn19932(m, av, base.I64_extend_i32_u(aw*Z+Z))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	if b != 0 {
		goto F
	}
	goto D
G:
	base.MemoryCopy(m, b+56, b, aa)
	goto H
}
func Fn21208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, aY, h, aZ, V, B, W, X, Y, d, C, Z, aa, ab, D, ac int32
	var i, ad, p, ae, E, af, ag, F, q, ah, ai, aj, ak, al, am, a0 int32
	var an, e, a1, r, j, ao, ap, aq, G, a2, ar, H, as, a3, a4, at int32
	var a5, I, s, t, k, au, av, u, v, a6, c, J, a7, K, aw, a8 int32
	var a9, ax, ba, w, b, ay, L, az, aA, aB, f, N, aC, aD, aE, O int32
	var aF, l, aG, x, aH, P, aI, aJ, Q, y, aK, aL, aM, aN, aO, aP int32
	var bb, aQ, g, bc, R, S, aR, n, aS, aT, T, aU, bd, aV, U, aW int32
	var be, bf, aX, bg, o, z int32
	A = 0
	aY = m.G0
	h = aY - 16
	m.G0 = h
	if A < l3 {
		goto j
	}
k:
	m.G0 = h + 16
	return
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 2 {
		I = A
		goto e
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	B = V & 255
	if 0 <= V {
		goto l
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	X = W & 255
	if 0 <= W {
		goto m
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l2)+2)))
	if 0 <= Y {
		goto n
	}
	d = h + 8
	C = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 0 <= C {
		goto o
	}
	Z = 255
	aa = C & Z
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	D = ab & Z
	if 0 <= ab {
		goto p
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l2)+2)))
	i = (ac&127 | aa<<14) & 2080895
	if 0 <= ac {
		goto q
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l2)+3)))
	p = (D<<14 | ad&127) & 2080895
	if 0 <= ad {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	E = ae | i<<14
	af = base.I32_extend8_s(ae)
	if 0 <= af {
		goto s
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l2)+5)))
	F = ag&255 | p<<14
	q = p | i<<7
	if 0 <= ag {
		goto t
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l2)+6)))
	ai = ah&255 | E<<14
	if 0 <= ah {
		goto u
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l2)+7)))
	al = ak&255 | F<<14
	am = ai & 2080895
	if 0 <= ak {
		goto v
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	an = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(al<<8&532709120|(a0|am<<(uint(an)%32))) | base.I64_extend_i32_u(int32(uint32(af)>>3)&an|q<<4)<<32
	e = 9
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = a1 & 2147483647
	j = e
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap <= 0 {
		goto f
	}
	aq = ap
	G = ao + 4
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if r != a2 {
		goto x
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*uint8)(unsafe.Add(a, uint32(a3+a4))) = uint8(H)
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a5 + H
	I = j
e:
	s = I
	t = A
y:
	if l3 <= s {
		goto z
	}
	k = s
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k+l2))))
	av = base.B2i32(au == 1)
	if au == 1 {
		c = k
		J = av
		goto g
	}
	u = k
B:
	v = u + 1
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(l2+u))))
	if 0 <= a6 {
		goto C
	}
	if u < k+8 {
		u = v
		goto B
	}
C:
	if v < l3 {
		k = v
		goto A
	}
	c = v
	J = av
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a7 != 0 {
		goto D
	}
E:
	if J == 0 {
		goto F
	}
	w = c + 1
	if l3 <= w {
		goto G
	}
	b = l2 + w
	ay = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	L = ay & 255
	if 0 <= ay {
		goto H
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	aA = az & 255
	if 0 <= az {
		goto I
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= aB {
		goto J
	}
	f = h + 8
	N = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= N {
		goto K
	}
	aC = 255
	aD = N & aC
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	O = aE & aC
	if 0 <= aE {
		goto L
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	l = (aF&127 | aD<<14) & 2080895
	if 0 <= aF {
		goto M
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	x = (O<<14 | aG&127) & 2080895
	if 0 <= aG {
		goto N
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	P = aH | l<<14
	aI = base.I32_extend8_s(aH)
	if 0 <= aI {
		goto O
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	Q = aJ&255 | x<<14
	y = x | l<<7
	if 0 <= aJ {
		goto P
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	aL = aK&255 | P<<14
	if 0 <= aK {
		goto Q
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	aO = aN&255 | Q<<14
	aP = aL & 2080895
	if 0 <= aN {
		goto R
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aQ = 15
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aO<<8&532709120|(bb|aP<<(uint(aQ)%32))) | base.I64_extend_i32_u(int32(uint32(aI)>>3)&aQ|y<<4)<<32
	g = 9
b:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = g
	S = bc & 2147483647
h:
	aR = S
	n = R + w
S:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT <= 0 {
		goto i
	}
	T = aS + 4
	aU = aT
T:
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if aR != bd {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	U = n - c
	if U != 0 {
		goto V
	}
W:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bg + U
	o = n
	z = n
d:
	if o < l3 {
		s = o
		t = z
		goto y
	}
	goto k
l:
	r = B
	j = 1
	goto c
m:
	r = B<<7&16256 | X
	j = 2
	goto c
n:
	r = X<<7&16256 | B<<14&2080768 | Y
	j = 3
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C) & 255
	e = 1
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aa<<7&16256 | D)
	e = 2
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(i | D<<7&16256)
	e = 3
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(p | i<<7)
	e = 4
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(E|p<<7) | base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
	e = 5
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
	e = 6
	goto a
u:
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ai&-266354561|F<<(uint(aj)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
	e = aj
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(al&-266354561|am<<7) | base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
	e = 8
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	I = j
	goto e
x:
	ar = aq - 1
	if ar != 0 {
		aq = ar
		G = G + 4
		goto w
	}
	goto f
z:
	c = s
	J = 0
	goto g
D:
	K = c - t
	if K != 0 {
		goto X
	}
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ba + K
	goto E
X:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	base.MemoryCopy(m, a8+a9, l2+t, K)
	goto Y
F:
	o = c
	z = t
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = w
	z = c
	goto d
H:
	aR = L
	n = c + 2
	goto S
I:
	R = 2
	S = L<<7&16256 | aA
	goto h
J:
	R = 3
	S = aA<<7&16256 | L<<14&2080768 | aB
	goto h
K:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(N) & 255
	g = 1
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aD<<7&16256 | O)
	g = 2
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l | O<<7&16256)
	g = 3
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(x | l<<7)
	g = 4
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(P|x<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	g = 5
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(Q|P<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
	g = 6
	goto b
Q:
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aL&-266354561|Q<<(uint(aM)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
	g = aM
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aO&-266354561|aP<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
	g = 8
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	o = n
	z = c
	goto d
U:
	aV = aU - 1
	if aV != 0 {
		T = T + 4
		aU = aV
		goto T
	}
	goto i
V:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aW)))
	bf = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	base.MemoryCopy(m, be+bf, c+l2, U)
	goto W
}
func Fn21256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, L, N, w, k, O, P, Q, R, x, S, T, U, f, V, W int32
	var X, Y, Z, l, aa, ab, ac, n, ad, ae, y, af, b, o, z, p int32
	var g, h, q, A, ag, ah, i, r, B, C, s, t, ai, D, aj, ak int32
	var E, u, v, al, F, G, am, an, ao, ap, aq, ar, as, at, au, av int32
	var d, e, j, aw int32
	var H, I, J, K int64
	_, _, _ = ab, aq, as
	c = 0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < c {
		goto i
	}
	w = 1
	if l2&w != 0 {
		d = w
		e = c
		goto b
	}
	k = 7
	O = Fn19928(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = k
		e = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[114]))
	if Q != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[119]))
	y = m.T0[ae].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y == 0 {
		d = k
		e = c
		goto b
	}
	b = y
f:
	base.MemoryCopy(m, b, int32(23797744), int32(128))
	if l2 <= 0 {
		goto k
	}
	o = c
l:
	z = l1 + o<<2
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	if p == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = 0
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+p))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))))
	if q == A {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[113]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[113]))))
	if ag == ah {
		goto h
	}
	i = 0
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i+p))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[134]))))
	if r == B {
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[113]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[113]))))
	if aj != ak {
		goto g
	}
q:
	i = i + 1
	goto o
i:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G0
	m.G0 = aw + 32
	return j
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	j = d
	goto c
a:
	return 0
j:
	R = *(*int32)(unsafe.Add(a, _consts[120]))
	x = m.T0[R].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(T) <= 127 {
		goto r
	}
s:
	H = *(*int64)(unsafe.Add(a, _consts[122]))
	if H <= 0 {
		goto e
	}
	I = base.I64_extend_i32_s(x)
	J = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if H-I <= J {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
e:
	U = *(*int32)(unsafe.Add(a, _consts[119]))
	f = m.T0[U].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if f == 0 {
		d = k
		e = c
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[116]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	l = X + Z
	*(*int32)(unsafe.Add(a, _consts[117])) = l
	aa = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(aa) < uint32(l) {
		goto u
	}
v:
	ab = 25704452
	ac = *(*int32)(unsafe.Add(a, _consts[118]))
	n = ac + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = n
	ad = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(n) <= uint32(ad) {
		b = f
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = n
	b = f
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[121])) = 128
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[123])) = 1
	K = *(*int64)(unsafe.Add(a, _consts[126]))
	if K == 0 {
		goto e
	}
	if J < K-I {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	j = 7
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[124])) = l
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	j = 0
	goto c
w:
	am = *(*int32)(unsafe.Add(a, _consts[114]))
	if am != 0 {
		goto x
	}
y:
	au = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[au].(func(*base.Module, int32))(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 1
	e = 0
	goto b
g:
	goto w
h:
	h = h + 1
	goto m
d:
	G = o + 2
	if G < l2 {
		o = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	j = 0
	goto c
z:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E == 0 {
		goto d
	}
	u = E
	v = g + 1
A:
	if 0 <= base.I32_extend8_s(u) {
		goto B
	}
C:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if F != 0 {
		u = F
		v = v + 1
		goto A
	}
	goto d
n:
	if q == 0 {
		goto z
	}
	goto h
p:
	if r != 0 {
		goto q
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if C == 0 {
		goto d
	}
	s = C
	t = g + 1
D:
	if 0 <= base.I32_extend8_s(s) {
		goto E
	}
F:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if D != 0 {
		s = D
		t = t + 1
		goto D
	}
	goto d
E:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b+s&255))) = uint8(ai)
	goto F
B:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(b+u&255))) = uint8(al)
	goto C
x:
	an = *(*int32)(unsafe.Add(a, _consts[116]))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 25704416
	ar = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ar - ao
	as = 25704452
	at = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = at - 1
	goto y
}
func Fn22626(m *base.Module, l0 int32) {
	a := m.M
	var w, ab, ac, c, ad, x, H, ae, j, af, I, ag, ah, ai, aj, J int32
	var ak, y, K, e, f, q, L, al, g, k, h, d, r, s, z, t int32
	var N, A, u, O, am, an, B, P, ao, Q, C, D, R, S, T, ap int32
	var E, U, b, i, v, V, W, F, l, G, X, Y, Z, n, o, p int32
	var aa, aq int32
	w = 0
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < w {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < ad {
		goto d
	}
e:
	y = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if y < K {
		goto f
	}
	aa = y
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aq = m.G0
	m.G0 = aq + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = l0 + 332
	H = w
h:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	j = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if uint32(j) <= 3 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 50
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.T0[ah].(func(*base.Module, int32))(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
k:
	Fn22619(m, l0, 1, j, c+28+j<<2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	J = H + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if J < ak {
		x = x + 4
		H = J
		goto h
	}
	goto e
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0+180+j<<2)))
	if af != 0 {
		goto k
	}
	goto j
b:
	return
f:
	e = y
	f = w
	q = K
l:
	L = 2
	al = *(*int32)(unsafe.Add(a, uint32(l0+360+f<<(uint(L)%32))))
	g = *(*int32)(unsafe.Add(a, uint32(l0+332+al<<(uint(L)%32))))
	k = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if k <= 0 {
		n = e
		o = f
		p = q
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if 0 < d {
		goto m
	}
	E = k & 3
	U = 0
	if 4 <= uint32(k) {
		goto n
	}
	W = U
	F = e
o:
	l = c + 136 + F*12
	G = W
	X = E
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l-4))) = G
	*(*int32)(unsafe.Add(a, uint32(l-8))) = h
	Y = 1
	Z = X - Y
	if Z != 0 {
		l = l + 12
		G = G + Y
		X = Z
		goto p
	}
	n = F + E
	o = f
	p = q
a:
	if o < p {
		e = n
		f = o
		q = p
		goto l
	}
	aa = n
	goto g
m:
	r = e
	s = d
	z = 0
	t = f
	N = k
q:
	A = c + 128 + r*12
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	if 0 < s {
		goto r
	}
	Q = s
	C = t
	D = N
s:
	R = 1
	S = r + R
	T = z + R
	if T < D {
		r = S
		s = Q
		z = T
		t = C
		N = D
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	n = S
	o = C
	p = ap
	goto a
r:
	u = c + 248 + t<<2
	O = 0
t:
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	am = *(*int32)(unsafe.Add(a, uint32(g)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c+28+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(u-204))) = an
	B = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if B < P {
		u = u + 4
		O = B
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+56))
	Q = P
	C = B + t
	D = ao
	goto s
n:
	b = c + e*12
	i = U
u:
	*(*int32)(unsafe.Add(a, uint32(b+172))) = d
	*(*int32)(unsafe.Add(a, uint32(b+168))) = i + 3
	*(*int32)(unsafe.Add(a, uint32(b+164))) = h
	*(*int32)(unsafe.Add(a, uint32(b+160))) = d
	*(*int32)(unsafe.Add(a, uint32(b+156))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b+152))) = h
	*(*int32)(unsafe.Add(a, uint32(b+148))) = d
	*(*int32)(unsafe.Add(a, uint32(b+144))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b+140))) = h
	*(*int32)(unsafe.Add(a, uint32(b+136))) = d
	*(*int32)(unsafe.Add(a, uint32(b+132))) = i
	*(*int32)(unsafe.Add(a, uint32(b+128))) = h
	v = i + 4
	if v != k&2147483644 {
		b = b + 48
		i = v
		goto u
	}
	V = v + e
	if E == 0 {
		n = V
		o = f
		p = q
		goto a
	}
	W = v
	F = V
	goto o
}
func Fn22700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, ao, b, ap, G, c, H, aq, ar, n, as, at, au, av, aw, ax int32
	var o, I, J, ay, p, az, i, aA, K, aB, L, N, O, aC, P, j int32
	var q, r, Q, aD, aE, R, s, k, l, t, S, u, T, U, V, W int32
	var aF, aG, aH, v, f, d, e, h, aI, aJ, aK, aL, X, w, Y, aM int32
	var x, Z, aa, ab, ac, ad, aN, aO, aP, aQ, aR, ae, y, af, ag, ah int32
	var z, A, B, ai, aj, C, D, E, aS, aT, ak, al, am, an, aU, g int32
	var aV, aW int64
	F = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if H == F {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aq != 0 {
		i = H
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	as = *(*int32)(unsafe.Add(a, uint32(n)+24))
	at = base.I32_div_s(ar, int32(8))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = as + at
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		g = F
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < ax {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	az = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if az != 0 {
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = p
c:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aA == 0 {
		goto i
	}
	am = i
j:
	an = 1
	if am == 0 {
		g = an
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU - 1
	g = an
a:
	m.G0 = b + 32
	return g
f:
	i = 0
	goto c
b:
	return 0
g:
	o = c + 32
	I = 0
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	J = I + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if J < ay {
		o = o + 4
		I = J
		goto k
	}
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aV = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aV
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if O <= G {
		goto m
	}
	ai = L
	aj = N
n:
	C = ai
	D = aj
	E = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(aS))) = aW
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	ak = aT
	al = E
o:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	am = ak
	goto j
l:
	ak = i
	al = K - 1
	goto o
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	j = L
	q = N
	r = O
p:
	if j <= 7 {
		goto q
	}
	k = j
	l = q
r:
	t = 8
	S = *(*int32)(unsafe.Add(a, uint32(P+148+int32(uint32(l)>>(uint(k-t)%32))&255<<2)))
	u = S >> (uint(t) % 32)
	if t < u {
		T = k
		U = l
		V = u
		goto e
	}
	v = S & 255
	f = l
	d = k - u
s:
	e = int32(uint32(v) >> 4)
	h = v & 15
	if h != 0 {
		goto t
	}
	if e != 15 {
		goto u
	}
	z = r + 15
	A = d
	B = f
v:
	if z < G {
		j = A
		q = B
		r = z + 1
		goto p
	}
	ai = A
	aj = B
	goto n
e:
	W = Fn22621(m, b+12, U, T, P, V)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if W < 0 {
		g = 0
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = W
	f = aG
	d = aH
	goto s
q:
	Q = 0
	aD = Fn22620(m, b+12, q, j, Q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		g = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s < 8 {
		T = s
		U = R
		V = 1
		goto e
	}
	k = s
	l = R
	goto r
t:
	if d < h {
		goto w
	}
	X = d
	w = f
x:
	Y = e + r
	aM = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[135])))
	x = 1
	Z = -1
	aa = Z << (uint(h) % 32)
	ab = X - h
	ac = int32(int64(aa)^int64(Z)) & int32(uint32(w)>>(uint(ab)%32))
	if int32(uint32(ac)>>(uint(h-x)%32)) != 0 {
		goto y
	}
	ad = int32(int64(aa) | int64(x))
z:
	aN = (ad + ac) << (uint(ap) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aC+aM<<(uint(x)%32)))) = uint16(aN)
	z = Y
	A = ab
	B = w
	goto v
w:
	aI = Fn22620(m, b+12, f, d, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
		X = aL
		w = aK
		goto x
	}
	g = 0
	goto a
y:
	ad = 0
	goto z
u:
	if e == 0 {
		C = d
		D = f
		E = e
		goto d
	}
	if d < e {
		goto A
	}
	ae = d
	y = f
B:
	af = -1
	ag = int32(int64(af<<(uint(e)%32)) ^ int64(af))
	ah = ae - e
	C = ah
	D = y
	E = ag&int32(uint32(y)>>(uint(ah)%32)) + ag
	goto d
A:
	aO = Fn22620(m, b+12, f, d, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
		aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
		ae = aR
		y = aQ
		goto B
	}
	g = 0
	goto a
}
func Fn22740(m *base.Module, l0 int32) {
	a := m.M
	var g, b, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, h, i, j, Q, k, R, l, S int32
	var T, U, d, V, W, X, Y, Z, aa, n, c, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, f, o, p, q, ax, r, ay, s, az, aA, aB, e, aC, aD, aE int32
	var aF, aG, aH int32
	g = 0
	for {
		b = l0 + g
		t = b + 16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		v = b + 12
		w = *(*int32)(unsafe.Add(a, uint32(v)))
		x = u + w
		y = b + 28
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		B = z + A
		C = x + B
		D = b + 20
		E = *(*int32)(unsafe.Add(a, uint32(D)))
		F = b + 8
		G = *(*int32)(unsafe.Add(a, uint32(F)))
		H = E + G
		I = b + 24
		J = *(*int32)(unsafe.Add(a, uint32(I)))
		K = b + 4
		L = *(*int32)(unsafe.Add(a, uint32(K)))
		N = J + L
		O = H + N
		P = 2
		*(*int32)(unsafe.Add(a, uint32(t))) = (C - O) << (uint(P) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (C + O) << (uint(P) % 32)
		h = w - u
		i = A - z
		j = 1024
		Q = (h+i)*-7373 + j
		k = L - J
		R = h + k
		l = G - E
		S = l + i
		T = (R + S) * 9633
		U = T + R*-16069
		d = 11
		*(*int32)(unsafe.Add(a, uint32(y))) = (Q + h*2446 + U) >> (uint(d) % 32)
		V = B - x
		W = N - H
		X = (V+W)*4433 + j
		*(*int32)(unsafe.Add(a, uint32(I))) = (X + W*-15137) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(F))) = (X + V*6270) >> (uint(d) % 32)
		Y = (l+k)*-20995 + j
		Z = T + S*-3196
		*(*int32)(unsafe.Add(a, uint32(D))) = (Y + l*16819 + Z) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(v))) = (Y + k*25172 + U) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(K))) = (Q + i*12299 + Z) >> (uint(d) % 32)
		aa = g + 32
		if aa != 256 {
			g = aa
			continue
		}
		break
		break
	}
	n = 0
	for {
		c = l0 + n
		ab = c + 128
		ac = *(*int32)(unsafe.Add(a, uint32(ab)))
		ad = c + 96
		ae = *(*int32)(unsafe.Add(a, uint32(ad)))
		af = ac + ae
		ag = c + 224
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		ai = *(*int32)(unsafe.Add(a, uint32(c)))
		aj = ah + ai
		ak = af + aj
		al = c + 160
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = c - -64
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		ap = am + ao
		aq = c + 192
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = 32
		at = c + as
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = ar + au
		aw = ap + av
		f = 2
		*(*int32)(unsafe.Add(a, uint32(ab))) = (ak - aw + f) >> (uint(f) % 32)
		*(*int32)(unsafe.Add(a, uint32(c))) = (ak + aw + f) >> (uint(f) % 32)
		o = ae - ac
		p = ai - ah
		q = 16384
		ax = (o+p)*-7373 + q
		r = au - ar
		ay = o + r
		s = ao - am
		az = s + p
		aA = (ay + az) * 9633
		aB = aA + ay*-16069
		e = 15
		*(*int32)(unsafe.Add(a, uint32(ag))) = (ax + o*2446 + aB) >> (uint(e) % 32)
		aC = aj - af
		aD = av - ap
		aE = (aC+aD)*4433 + q
		*(*int32)(unsafe.Add(a, uint32(aq))) = (aE + aD*-15137) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(an))) = (aE + aC*6270) >> (uint(e) % 32)
		aF = (s+r)*-20995 + q
		aG = aA + az*-3196
		*(*int32)(unsafe.Add(a, uint32(al))) = (aF + s*16819 + aG) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(ad))) = (aF + r*25172 + aB) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(at))) = (ax + p*12299 + aG) >> (uint(e) % 32)
		aH = n + 4
		if aH != as {
			n = aH
			continue
		}
		break
		break
	}
	return
}
func Fn22741(m *base.Module, l0 int32) {
	a := m.M
	var g, b, t, u, d, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, h, i, j, Q, k, R, l int32
	var S, T, U, V, W, X, Y, Z, aa, n, c, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, f, o, p, q, ax, r, ay, s, az, aA, aB, e, aC, aD, aE int32
	var aF, aG, aH int32
	g = 0
	for {
		b = l0 + g
		t = b + 16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		d = 12
		v = b + d
		w = *(*int32)(unsafe.Add(a, uint32(v)))
		x = u + w
		y = b + 28
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		B = z + A
		C = x + B
		D = b + 20
		E = *(*int32)(unsafe.Add(a, uint32(D)))
		F = b + 8
		G = *(*int32)(unsafe.Add(a, uint32(F)))
		H = E + G
		I = b + 24
		J = *(*int32)(unsafe.Add(a, uint32(I)))
		K = b + 4
		L = *(*int32)(unsafe.Add(a, uint32(K)))
		N = J + L
		O = H + N
		P = 1
		*(*int32)(unsafe.Add(a, uint32(t))) = (C - O) << (uint(P) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (C + O) << (uint(P) % 32)
		h = w - u
		i = A - z
		j = 2048
		Q = (h+i)*-7373 + j
		k = L - J
		R = h + k
		l = G - E
		S = l + i
		T = (R + S) * 9633
		U = T + R*-16069
		*(*int32)(unsafe.Add(a, uint32(y))) = (Q + h*2446 + U) >> (uint(d) % 32)
		V = B - x
		W = N - H
		X = (V+W)*4433 + j
		*(*int32)(unsafe.Add(a, uint32(I))) = (X + W*-15137) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(F))) = (X + V*6270) >> (uint(d) % 32)
		Y = (l+k)*-20995 + j
		Z = T + S*-3196
		*(*int32)(unsafe.Add(a, uint32(D))) = (Y + l*16819 + Z) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(v))) = (Y + k*25172 + U) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(K))) = (Q + i*12299 + Z) >> (uint(d) % 32)
		aa = g + 32
		if aa != 256 {
			g = aa
			continue
		}
		break
		break
	}
	n = 0
	for {
		c = l0 + n
		ab = c + 128
		ac = *(*int32)(unsafe.Add(a, uint32(ab)))
		ad = c + 96
		ae = *(*int32)(unsafe.Add(a, uint32(ad)))
		af = ac + ae
		ag = c + 224
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		ai = *(*int32)(unsafe.Add(a, uint32(c)))
		aj = ah + ai
		ak = af + aj
		al = c + 160
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = c - -64
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		ap = am + ao
		aq = c + 192
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = 32
		at = c + as
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = ar + au
		aw = ap + av
		f = 1
		*(*int32)(unsafe.Add(a, uint32(ab))) = (ak - aw + f) >> (uint(f) % 32)
		*(*int32)(unsafe.Add(a, uint32(c))) = (ak + aw + f) >> (uint(f) % 32)
		o = ae - ac
		p = ai - ah
		q = -8192
		ax = (o+p)*-7373 - q
		r = au - ar
		ay = o + r
		s = ao - am
		az = s + p
		aA = (ay + az) * 9633
		aB = aA + ay*-16069
		e = 14
		*(*int32)(unsafe.Add(a, uint32(ag))) = (ax + o*2446 + aB) >> (uint(e) % 32)
		aC = aj - af
		aD = av - ap
		aE = (aC+aD)*4433 - q
		*(*int32)(unsafe.Add(a, uint32(aq))) = (aE + aD*-15137) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(an))) = (aE + aC*6270) >> (uint(e) % 32)
		aF = (s+r)*-20995 - q
		aG = aA + az*-3196
		*(*int32)(unsafe.Add(a, uint32(al))) = (aF + s*16819 + aG) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(ad))) = (aF + r*25172 + aB) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(at))) = (ax + p*12299 + aG) >> (uint(e) % 32)
		aH = n + 4
		if aH != as {
			n = aH
			continue
		}
		break
		break
	}
	return
}
func Fn22790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, aK, aL, L, N, O, c, aM, d, e, P, Q, f, k, l, R int32
	var n, aN, aO, S, T, o, aP, U, p, aQ, aR, V, aS, aT, W, X int32
	var Y, Z, g, q, r, aa, s, aU, aV, ab, ac, t, aW, ad, u, aX int32
	var aY, ae, aZ, a0, af, ag, ah, v, ai, aj, w, h, x, ak, y, a1 int32
	var a2, al, am, z, a3, an, A, a4, a5, ao, a6, a7, ap, aq, ar, as int32
	var B, i, C, at, D, a8, a9, au, av, E, ba, aw, F, bb, bc, ax int32
	var bd, be, ay, az, aA, aB, G, j, H, aC, I, bf, bg, aD, aE, J int32
	var bh, aF, K, bi, bj, aG, bk, bl, aH, aI, aJ int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b <= 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL != 0 {
		goto c
	}
	L = 56
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	O = base.B2i32(8 < N)
	c = aK << (uint(O) % 32)
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = c * aM
	e = l1 + 48
	if O == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(N) <= 12 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	aB = b
	G = v
	j = 0
	H = d
h:
	aC = aB - j
	if G < aC {
		goto i
	}
	I = aC
j:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = bg + j
	aE = bf - aD
	if I < aE {
		goto k
	}
	J = aE
l:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = bh - aD
	if J < aF {
		goto m
	}
	K = aF
n:
	if K <= 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+j<<2)))
	aG = K * c
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, bj, H, aG)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aI = aH + j
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aI < aJ {
		aB = aJ
		G = aH
		j = aI
		H = aG + H
		goto h
	}
a:
	return
c:
	L = 212
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != 0 {
		goto o
	}
	Z = b
	g = 0
	q = P
	r = d
p:
	aa = Z - g
	if q < aa {
		goto q
	}
	s = aa
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = aV + g
	ac = aU - ab
	if s < ac {
		goto s
	}
	t = ac
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = aW - ab
	if t < ad {
		goto u
	}
	u = ad
v:
	if u <= 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	ae = u * c
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, aY, r, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = af + g
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag < ah {
		Z = ah
		g = ag
		q = af
		r = ae + r
		goto p
	}
	goto a
o:
	Q = b
	f = 0
	k = P
	l = d
w:
	R = Q - f
	if k < R {
		goto x
	}
	n = R
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = aO + f
	T = aN - S
	if n < T {
		goto z
	}
	o = T
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = aP - S
	if o < U {
		goto B
	}
	p = U
C:
	if p <= 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+f<<2)))
	V = p * c
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, aR, l, V)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = W + f
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if X < Y {
		Q = Y
		f = X
		k = W
		l = V + l
		goto w
	}
	goto a
x:
	n = k
	goto y
z:
	o = n
	goto A
B:
	p = o
	goto C
b:
	return
q:
	s = q
	goto r
s:
	t = s
	goto t
u:
	u = t
	goto v
f:
	if l2 != 0 {
		goto D
	}
	ai = 48
E:
	aj = b
	w = v
	h = 0
	x = d
F:
	ak = aj - h
	if w < ak {
		goto G
	}
	y = ak
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = a2 + h
	am = a1 - al
	if y < am {
		goto I
	}
	z = am
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = a3 - al
	if z < an {
		goto K
	}
	A = an
L:
	if A <= 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+h<<2)))
	ao = A * c
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+ai)))
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, a5, x, ao)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = ap + h
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aq < ar {
		aj = ar
		w = ap
		h = aq
		x = ao + x
		goto F
	}
	goto a
D:
	ai = 52
	goto E
G:
	y = w
	goto H
I:
	z = y
	goto J
K:
	A = z
	goto L
g:
	as = b
	B = v
	i = 0
	C = d
M:
	at = as - i
	if B < at {
		goto N
	}
	D = at
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = a9 + i
	av = a8 - au
	if D < av {
		goto P
	}
	E = av
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = ba - au
	if E < aw {
		goto R
	}
	F = aw
S:
	if F <= 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+i<<2)))
	ax = F * c
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, bc, C, ax)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = ay + i
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az < aA {
		as = aA
		B = ay
		i = az
		C = ax + C
		goto M
	}
	goto a
N:
	D = B
	goto O
P:
	E = D
	goto Q
R:
	F = E
	goto S
i:
	I = G
	goto j
k:
	J = I
	goto l
m:
	K = J
	goto n
}
func Fn22809(m *base.Module, l0 int32) {
	a := m.M
	var B, C, D, b, E, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, e, f, c, d, y, g, z int32
	var A int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	b = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 2044)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1020)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+1028)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(b)+1012)) = -2
	*(*int64)(unsafe.Add(a, uint32(b)+1036)) = 21474836484
	*(*int64)(unsafe.Add(a, uint32(b)+1004)) = -8589934596
	*(*int64)(unsafe.Add(a, uint32(b)+1044)) = 30064771078
	*(*int64)(unsafe.Add(a, uint32(b)+996)) = -17179869190
	*(*int64)(unsafe.Add(a, uint32(b)+1052)) = 38654705672
	*(*int64)(unsafe.Add(a, uint32(b)+988)) = -25769803784
	*(*int64)(unsafe.Add(a, uint32(b)+1060)) = 47244640266
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = -9
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = -38654705675
	*(*int64)(unsafe.Add(a, uint32(b)+1068)) = 55834574860
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = -47244640269
	*(*int64)(unsafe.Add(a, uint32(b)+1076)) = 64424509454
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = -55834574863
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 16
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = b + 1020
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 73014444048
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = -64424509456
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = 17
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = -68719476753
	*(*int64)(unsafe.Add(a, uint32(b)+1100)) = 77309411346
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = -73014444050
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = -77309411347
	*(*int64)(unsafe.Add(a, uint32(b)+1108)) = 81604378643
	*(*int64)(unsafe.Add(a, uint32(b)+1116)) = 85899345940
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = -81604378644
	*(*int64)(unsafe.Add(a, uint32(b)+1124)) = 90194313237
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = -85899345941
	*(*int64)(unsafe.Add(a, uint32(b)+1132)) = 94489280534
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = -90194313238
	*(*int64)(unsafe.Add(a, uint32(b)+1140)) = 98784247831
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = -94489280535
	h = 24
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = h
	i = -24
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = i
	j = 25
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1160)) = j
	k = -25
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = k
	l = 26
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = l
	n = -26
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = n
	o = 27
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = o
	p = -27
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = p
	q = 28
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = q
	r = -28
	*(*int32)(unsafe.Add(a, uint32(b)+860)) = r
	s = 29
	*(*int32)(unsafe.Add(a, uint32(b)+1188)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = s
	t = -29
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = t
	u = 30
	*(*int32)(unsafe.Add(a, uint32(b)+1196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = u
	v = -30
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = v
	w = 31
	*(*int32)(unsafe.Add(a, uint32(b)+1204)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = w
	x = -31
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = x
	e = 0
	f = 832
	for {
		c = b + f
		d = -32
		*(*int32)(unsafe.Add(a, uint32(c-8))) = d
		y = b + e
		A = 137438953504
		*(*int64)(unsafe.Add(a, uint32(y+1212))) = A
		*(*int64)(unsafe.Add(a, uint32(y+1220))) = A
		*(*int32)(unsafe.Add(a, uint32(c-4))) = d
		g = 16
		*(*int32)(unsafe.Add(a, uint32(c-g))) = d
		*(*int32)(unsafe.Add(a, uint32(c-12))) = d
		z = f - g
		if z != 0 {
			e = e + g
			f = z
			continue
		}
		break
		break
	}
	return
}
func Fn22842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, K, L, b, N, v, O, P, Q, R, w, S, T, U, k, h int32
	var x, y, V, W, X, Y, c, l, Z, aa, ab, ac, z, A, ad, ae int32
	var B, af, C, e, n, i, ag, ah, D, o, E, p, F, ai, aj, f int32
	var ak, G, al, am, g, j, q, an, r, ao, ap, aq, s, ar, as, at int32
	var au, H, av, I, aw, ax, t, ay, J, az int32
	var d int64
	u = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < u {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if N != 0 {
		goto i
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if af == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if e <= 0 {
		o = e
		goto d
	}
	n = e<<2 + 23883680
	i = e
k:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(C+ag<<1))))
	if ah != 0 {
		o = i
		goto d
	}
	D = 1
	if D < i {
		n = n - 4
		i = i - D
		goto k
	}
	o = 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if e < E {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	F = int32(1) << (uint(p) % 32)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	f = E
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b+aj<<2+132)))
	G = ak + f*3
	if o < f {
		goto m
	}
n:
	g = f
	j = G - 1
	q = f<<2 + 23883680
o:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	r = C + an<<1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if ao != 0 {
		goto p
	}
	ar = Fn22844(m, l0, j-1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if g < av {
		g = g + 1
		j = j + 3
		q = q + 4
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 126
	aw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[aw].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	J = 1
r:
	az = m.G0
	m.G0 = az + 32
	return J
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v != 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < U {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -16
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	B = ae
x:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B - 1
	goto j
s:
	B = v
	goto x
a:
	return 0
t:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 24
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[S].(func(*base.Module, int32))(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto u
v:
	k = l0 + 332
	h = b + 48
	x = u
y:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if V != 0 {
		goto z
	}
A:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b+68+Y<<2)))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h-16))) = l
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if Z == l {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if aa == 0 {
		goto f
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b+132+ab<<2)))
	base.MemoryFill(m, ac, int32(0), int32(256))
f:
	z = 4
	A = x + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if A < ad {
		k = k + z
		h = h + z
		x = A
		goto y
	}
	goto w
z:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if X != 0 {
		goto f
	}
	goto A
b:
	J = 1
	goto r
m:
	al = Fn22844(m, l0, G-3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto b
	}
	goto n
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if g < ay {
		f = g + 1
		goto l
	}
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(t)
	goto g
B:
	t = int32(int64(F) + int64(s))
	goto c
p:
	ap = Fn22844(m, l0, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto g
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(r))))
	if 0 <= s {
		goto B
	}
	t = int32(int64(s) + int64(int32(65535)<<(uint(p)%32)))
	goto c
q:
	at = Fn22844(m, l0, b+196)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto C
	}
	H = F
D:
	t = H
	goto c
C:
	H = int32(-1) << (uint(p) % 32)
	goto D
}
func Fn22958(m *base.Module, l0 int32) {
	a := m.M
	var b8, b9, O, aU, ca, cb, P, aV, cc, cd, Q, aW, ce, cf, R, aX int32
	var cg, ch, S, aY, ci, cj, T, aZ, ck, cl, U, a0, cm, cn, V, a1 int32
	var co, a2, bm, bn, am, W, an, X, cp, cq, Y, a3, cr, cs, Z, a4 int32
	var ct, cu, aa, a5, cv, cw, ab, a6, cx, cy, ac, a7, cz, a8, bo, bp int32
	var ao, ad, ap, cA, ae, a9, cB, cC, af, ba, cD, ag int32
	var cE, cF, cG, cH, bq, br, bs, bt, bu, bv, bb, ah, cI, cJ, bw, bx float64
	var by, cK, bz, bA, cL, cM, cN, bB, bC, bc, bD, bE, bF, bd, bG, bH float64
	var bI, bJ, F, cO, aq, ar, cP, cQ, cR, cS, y, bK, G, cT, as, at float64
	var cU, cV, cW, cX, s, bL, t, H, cY, au, av, cZ, c0, c1, c2, z float64
	var c3, aw, ax, c4, c5, c6, c7, A, bM, bN, I, c8, ay, az, c9, da float64
	var db, dc, B, bO, J, dd, aA, aB, de, df, dg, dh, C, bP, f, di float64
	var aC, aD, dj, dk, dl, dm, u, q, dn, aE, aF, do, dp, dq, dr, g float64
	var ds, dt, du, ai, dv, be, h, c, dw, l, n, bQ, d, bR, K, bS float64
	var bT, aj, bU, bf, bV, bW, b, dx, dy, bX, bY, L, i, dz, aG, aH float64
	var dA, dB, dC, dD, v, dE, dF, dG, dH, aI, dI, aJ, aK, dJ, dK, dL float64
	var dM, w, dN, aL, aM, dO, dP, dQ, dR, x, r, dS, aN, aO, dT, dU float64
	var dV, dW, j, dX, dY, dZ, ak, d0, bg, k, d1, aP, aQ, d2, d3, d4 float64
	var d5, D, d6, aR, aS, d7, d8, d9, ea, E, o, p, bZ, e, b0, N float64
	var b1, b2, al, b3, bh, b4, b5, aT float64
	var b6, bi, bj, b7, bk, bl int64
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b8 == 0 {
		goto v
	}
w:
	return
v:
	cE = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(cE)&9223372036854775807) {
		goto x
	}
y:
	cL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(cL)&9223372036854775807)) == 0 {
		goto z
	}
	cN = *(*float64)(unsafe.Add(a, uint32(l0)))
	bB = base.F64_div(base.F64_add(cN, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = bB
A:
	bc = base.F64_add(bC, float64(-2.4478915e+06))
	bD = base.F64_add(base.F64_mul(bc, float64(0.22997150421858628)), float64(5.556284436750021))
	bE = float64(6.283185307179586)
	bF = float64(-6.283185307179586)
	bd = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bD, bE)), bF), bD)
	bG = base.F64_add(base.F64_add(base.F64_mul(bc, float64(-0.001944368345221015)), bd), float64(-0.6342598060246725))
	bH = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bG, bE)), bF), bG)
	bI = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	bJ = base.F64_sub(bd, bI)
	F = base.F64_sub(base.F64_add(bJ, bJ), bH)
	b9 = m.G0
	O = b9 - 16
	m.G0 = O
	aU = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(F))>>32)) & 2147483647
	if uint32(aU) <= 1072243195 {
		goto B
	}
	if 2146435072 <= uint32(aU) {
		goto C
	}
	ca = Fn27895(m, F, O)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(O)+8))
	ar = *(*float64)(unsafe.Add(a, uint32(O)))
	switch ca&3 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	cP = Fn27896(m, ar, aq, 1)
	a = m.M
	y = cP
c:
	m.G0 = O + 16
	bK = base.F64_mul(y, float64(0.022233749341155764))
	G = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	cb = m.G0
	P = cb - 16
	m.G0 = P
	aV = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if uint32(aV) <= 1072243195 {
		goto G
	}
	if 2146435072 <= uint32(aV) {
		goto H
	}
	cc = Fn27895(m, G, P)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(P)+8))
	at = *(*float64)(unsafe.Add(a, uint32(P)))
	switch cc&3 - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	cU = Fn27896(m, at, as, 1)
	a = m.M
	s = cU
d:
	m.G0 = P + 16
	bL = base.F64_mul(s, float64(0.003242821750205464))
	t = base.F64_add(bH, base.F64_add(base.F64_sub(bK, bL), base.F64_mul(s, float64(-0.00645771823237902))))
	H = base.F64_add(t, t)
	cd = m.G0
	Q = cd - 16
	m.G0 = Q
	aW = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(H))>>32)) & 2147483647
	if uint32(aW) <= 1072243195 {
		goto L
	}
	if 2146435072 <= uint32(aW) {
		goto M
	}
	ce = Fn27895(m, H, Q)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	av = *(*float64)(unsafe.Add(a, uint32(Q)))
	switch ce&3 - 1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	cZ = Fn27896(m, av, au, 1)
	a = m.M
	z = cZ
e:
	m.G0 = Q + 16
	cf = m.G0
	R = cf - 16
	m.G0 = R
	aX = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if uint32(aX) <= 1072243195 {
		goto Q
	}
	if 2146435072 <= uint32(aX) {
		goto R
	}
	cg = Fn27895(m, t, R)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(R)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(R)))
	switch cg&3 - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	c4 = Fn27896(m, ax, aw, 1)
	a = m.M
	A = c4
f:
	m.G0 = R + 16
	bM = base.F64_add(base.F64_mul(z, float64(0.0037350045992678655)), base.F64_sub(base.F64_add(base.F64_add(bd, bK), base.F64_mul(A, float64(0.10975677534091541))), bL))
	bN = base.F64_sub(bM, bI)
	I = base.F64_add(bN, bN)
	ch = m.G0
	S = ch - 16
	m.G0 = S
	aY = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(I))>>32)) & 2147483647
	if uint32(aY) <= 1072243195 {
		goto V
	}
	if 2146435072 <= uint32(aY) {
		goto W
	}
	ci = Fn27895(m, I, S)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(S)+8))
	az = *(*float64)(unsafe.Add(a, uint32(S)))
	switch ci&3 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	c9 = Fn27896(m, az, ay, 1)
	a = m.M
	B = c9
g:
	m.G0 = S + 16
	bO = base.F64_add(base.F64_mul(bc, float64(-0.0009242199067718253)), float64(5.559050068029439))
	J = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	cj = m.G0
	T = cj - 16
	m.G0 = T
	aZ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(J))>>32)) & 2147483647
	if uint32(aZ) <= 1072243195 {
		goto aa
	}
	if 2146435072 <= uint32(aZ) {
		goto ab
	}
	ck = Fn27895(m, J, T)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(T)+8))
	aB = *(*float64)(unsafe.Add(a, uint32(T)))
	switch ck&3 - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	de = Fn27896(m, aB, aA, 1)
	a = m.M
	C = de
h:
	m.G0 = T + 16
	bP = base.F64_add(base.F64_mul(C, float64(-0.0027925268031909274)), base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bO, float64(6.283185307179586))), float64(-6.283185307179586)), bO))
	f = base.F64_sub(base.F64_add(bM, base.F64_mul(B, float64(0.011489502465878671))), bP)
	cl = m.G0
	U = cl - 16
	m.G0 = U
	a0 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(a0) <= 1072243195 {
		goto af
	}
	if 2146435072 <= uint32(a0) {
		goto ag
	}
	cm = Fn27895(m, f, U)
	a = m.M
	aC = *(*float64)(unsafe.Add(a, uint32(U)+8))
	aD = *(*float64)(unsafe.Add(a, uint32(U)))
	switch cm&3 - 1 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	dj = Fn27896(m, aD, aC, 1)
	a = m.M
	u = dj
i:
	m.G0 = U + 16
	q = base.F64_mul(u, float64(0.9959703679307047))
	cn = m.G0
	V = cn - 16
	m.G0 = V
	a1 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(a1) <= 1072243195 {
		goto ak
	}
	if 2146435072 <= uint32(a1) {
		g = base.F64_sub(f, f)
		goto j
	}
	co = Fn27895(m, f, V)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(V)+8))
	aF = *(*float64)(unsafe.Add(a, uint32(V)))
	switch co&3 - 1 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
	}
	do = Fn27894(m, aF, aE)
	a = m.M
	g = do
j:
	m.G0 = V + 16
	if base.F64_eq(g, g)&base.F64_eq(q, q) == 0 {
		goto ao
	}
	b6 = base.I64_reinterpret_f64(g)
	a2 = base.I32_wrap_i64(int64(uint64(b6) >> 32))
	bm = base.I32_wrap_i64(b6)
	if a2-1072693248|bm == 0 {
		goto ap
	}
	bn = int32(uint32(a2)>>30) & 2
	bi = base.I64_reinterpret_f64(q)
	am = bn | base.I32_wrap_i64(int64(uint64(bi)>>63))
	W = base.I32_wrap_i64(int64(uint64(bi)>>32)) & 2147483647
	if W|base.I32_wrap_i64(bi) == 0 {
		goto aq
	}
	an = a2 & 2147483647
	if an|bm == 0 {
		goto ar
	}
	if an != 2146435072 {
		goto as
	}
	if W != 2146435072 {
		goto at
	}
	dt = *(*float64)(unsafe.Add(a, uint32(am<<3)+uint32(_consts[136])))
	h = dt
a:
	c = base.F64_add(bP, h)
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = c
	dw = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = base.F64_mul(u, float64(0.08968292035820834))
	bj = base.I64_reinterpret_f64(l)
	X = base.I32_wrap_i64(int64(uint64(bj)>>32)) & 2147483647
	if 1072693248 <= uint32(X) {
		goto au
	}
	if uint32(X) <= 1071644671 {
		goto av
	}
	bQ = float64(1)
	d = base.F64_mul(base.F64_sub(bQ, base.F64_abs(l)), float64(0.5))
	bR = base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bQ))
	K = base.F64_sqrt(d)
	if 1072640819 <= uint32(X) {
		goto aw
	}
	bT = float64(0.7853981633974483)
	aj = base.F64_reinterpret_i64(base.I64_reinterpret_f64(K) & -4294967296)
	bU = base.F64_div(base.F64_sub(d, base.F64_mul(aj, aj)), base.F64_add(K, aj))
	bf = base.F64_add(base.F64_sub(base.F64_sub(bT, base.F64_add(aj, aj)), base.F64_sub(base.F64_mul(base.F64_add(K, K), bR), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(bU, bU)))), bT)
ax:
	if bj < 0 {
		goto ay
	}
	bV = bf
az:
	bW = bV
aA:
	b = bW
q:
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(dw)&9223372036854775807)) == 0 {
		goto aB
	}
	dy = *(*float64)(unsafe.Add(a, uint32(l0)))
	bX = base.F64_div(base.F64_add(dy, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = bX
aC:
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(cp)
	L = base.F64_div(base.F64_add(bY, float64(-2.451545e+06)), float64(36525))
	i = base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(L, base.F64_mul(L, float64(5.027777777777778e-07))), L), base.F64_add(base.F64_mul(base.F64_mul(L, float64(-1.6666666666666665e-07)), L), base.F64_add(base.F64_mul(L, float64(-0.013004166666666666)), float64(23.439292)))), float64(0.017453292519943295))
	cq = m.G0
	Y = cq - 16
	m.G0 = Y
	a3 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a3) <= 1072243195 {
		goto aD
	}
	if 2146435072 <= uint32(a3) {
		goto aE
	}
	cr = Fn27895(m, i, Y)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(Y)))
	switch cr&3 - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	dA = Fn27896(m, aH, aG, 1)
	a = m.M
	v = dA
k:
	m.G0 = Y + 16
	cs = m.G0
	Z = cs - 16
	m.G0 = Z
	a4 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(a4) <= 1072243195 {
		goto aI
	}
	if 2146435072 <= uint32(a4) {
		goto aJ
	}
	ct = Fn27895(m, b, Z)
	a = m.M
	dF = *(*float64)(unsafe.Add(a, uint32(Z)))
	dG = *(*float64)(unsafe.Add(a, uint32(Z)+8))
	dH = Fn27921(m, dF, dG, ct&1)
	a = m.M
	aI = dH
r:
	m.G0 = Z + 16
	cu = m.G0
	aa = cu - 16
	m.G0 = aa
	a5 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a5) <= 1072243195 {
		goto aK
	}
	if 2146435072 <= uint32(a5) {
		w = base.F64_sub(i, i)
		goto l
	}
	cv = Fn27895(m, i, aa)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(aa)))
	switch cv&3 - 1 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	dJ = Fn27894(m, aK, aJ)
	a = m.M
	w = dJ
l:
	m.G0 = aa + 16
	cw = m.G0
	ab = cw - 16
	m.G0 = ab
	a6 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(a6) <= 1072243195 {
		goto aO
	}
	if 2146435072 <= uint32(a6) {
		goto aP
	}
	cx = Fn27895(m, c, ab)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(ab)))
	switch cx&3 - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
	}
	dO = Fn27896(m, aM, aL, 1)
	a = m.M
	x = dO
m:
	m.G0 = ab + 16
	r = base.F64_sub(base.F64_mul(w, x), base.F64_mul(aI, v))
	cy = m.G0
	ac = cy - 16
	m.G0 = ac
	a7 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(a7) <= 1072243195 {
		goto aT
	}
	if 2146435072 <= uint32(a7) {
		j = base.F64_sub(c, c)
		goto n
	}
	cz = Fn27895(m, c, ac)
	a = m.M
	aN = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	aO = *(*float64)(unsafe.Add(a, uint32(ac)))
	switch cz&3 - 1 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	dT = Fn27894(m, aO, aN)
	a = m.M
	j = dT
n:
	m.G0 = ac + 16
	if base.F64_eq(j, j)&base.F64_eq(r, r) == 0 {
		goto aX
	}
	b7 = base.I64_reinterpret_f64(j)
	a8 = base.I32_wrap_i64(int64(uint64(b7) >> 32))
	bo = base.I32_wrap_i64(b7)
	if a8-1072693248|bo == 0 {
		goto aY
	}
	bp = int32(uint32(a8)>>30) & 2
	bk = base.I64_reinterpret_f64(r)
	ao = bp | base.I32_wrap_i64(int64(uint64(bk)>>63))
	ad = base.I32_wrap_i64(int64(uint64(bk)>>32)) & 2147483647
	if ad|base.I32_wrap_i64(bk) == 0 {
		goto aZ
	}
	ap = a8 & 2147483647
	if ap|bo == 0 {
		goto a0
	}
	if ap != 2146435072 {
		goto a1
	}
	if ad != 2146435072 {
		goto a2
	}
	dY = *(*float64)(unsafe.Add(a, uint32(ao<<3)+uint32(_consts[136])))
	k = dY
b:
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = k
	cA = m.G0
	ae = cA - 16
	m.G0 = ae
	a9 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(a9) <= 1072243195 {
		goto a3
	}
	if 2146435072 <= uint32(a9) {
		goto a4
	}
	cB = Fn27895(m, b, ae)
	a = m.M
	aP = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(ae)))
	switch cB&3 - 1 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	default:
	}
	d2 = Fn27896(m, aQ, aP, 1)
	a = m.M
	D = d2
o:
	m.G0 = ae + 16
	cC = m.G0
	af = cC - 16
	m.G0 = af
	ba = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(ba) <= 1072243195 {
		goto a8
	}
	if 2146435072 <= uint32(ba) {
		E = base.F64_sub(b, b)
		goto p
	}
	cD = Fn27895(m, b, af)
	a = m.M
	aR = *(*float64)(unsafe.Add(a, uint32(af)+8))
	aS = *(*float64)(unsafe.Add(a, uint32(af)))
	switch cD&3 - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
	d7 = Fn27894(m, aS, aR)
	a = m.M
	E = d7
p:
	m.G0 = af + 16
	o = base.F64_add(base.F64_mul(w, D), base.F64_mul(x, base.F64_mul(v, E)))
	bl = base.I64_reinterpret_f64(o)
	ag = base.I32_wrap_i64(int64(uint64(bl)>>32)) & 2147483647
	if 1072693248 <= uint32(ag) {
		goto bc
	}
	if uint32(ag) <= 1071644671 {
		goto bd
	}
	bZ = float64(1)
	e = base.F64_mul(base.F64_sub(bZ, base.F64_abs(o)), float64(0.5))
	b0 = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bZ))
	N = base.F64_sqrt(e)
	if 1072640819 <= uint32(ag) {
		goto be
	}
	b2 = float64(0.7853981633974483)
	al = base.F64_reinterpret_i64(base.I64_reinterpret_f64(N) & -4294967296)
	b3 = base.F64_div(base.F64_sub(e, base.F64_mul(al, al)), base.F64_add(N, al))
	bh = base.F64_add(base.F64_sub(base.F64_sub(b2, base.F64_add(al, al)), base.F64_sub(base.F64_mul(base.F64_add(N, N), b0), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(b3, b3)))), b2)
bf:
	if bl < 0 {
		goto bg
	}
	b4 = bh
bh:
	b5 = b4
bi:
	aT = b5
s:
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = aT
	goto w
x:
	cF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(cF)&9223372036854775807)) == 0 {
		goto bj
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l0)))
	bq = base.F64_div(base.F64_add(cH, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = bq
bk:
	bs = base.F64_mul(base.F64_add(br, float64(-2.4478915e+06)), float64(0.017202791632524146))
	bt = float64(6.283185307179586)
	bu = float64(-6.283185307179586)
	bv = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bs, bt)), bu), bs), float64(4.87650757829735)), float64(-4.935239984568769))
	bb = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bv, bt)), bu), bv)
	*(*float64)(unsafe.Add(a, uint32(l0+24))) = bb
	ah = bb
bl:
	cI = Fn27897(m, ah)
	a = m.M
	cJ = Fn27919(m, ah)
	a = m.M
	bw = float64(-0.016713)
	bx = base.F64_sub(base.F64_add(base.F64_mul(cJ, bw), ah), bb)
	by = base.F64_sub(ah, base.F64_div(bx, base.F64_add(base.F64_mul(cI, bw), float64(1))))
	if base.F64_gt(base.F64_abs(bx), float64(1e-05)) != 0 {
		ah = by
		goto bl
	}
	cK = Fn27922(m, base.F64_mul(by, float64(0.5)))
	a = m.M
	bz = Fn27891(m, base.F64_mul(cK, float64(1.016855026112798)))
	a = m.M
	bA = base.F64_add(base.F64_add(bz, bz), float64(4.935239984568769))
	*(*float64)(unsafe.Add(a, uint32(l0+16))) = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(bA, float64(6.283185307179586))), float64(-6.283185307179586)), bA)
	goto y
bj:
	cG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	br = cG
	goto bk
z:
	cM = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	bC = cM
	goto A
B:
	if uint32(aU) < 1045430272 {
		y = F
		goto c
	}
	cO = Fn27896(m, F, float64(0), 0)
	a = m.M
	y = cO
	goto c
C:
	y = base.F64_sub(F, F)
	goto c
F:
	cS = Fn27894(m, ar, aq)
	a = m.M
	y = base.F64_neg(cS)
	goto c
E:
	cR = Fn27896(m, ar, aq, 1)
	a = m.M
	y = base.F64_neg(cR)
	goto c
D:
	cQ = Fn27894(m, ar, aq)
	a = m.M
	y = cQ
	goto c
G:
	if uint32(aV) < 1045430272 {
		s = G
		goto d
	}
	cT = Fn27896(m, G, float64(0), 0)
	a = m.M
	s = cT
	goto d
H:
	s = base.F64_sub(G, G)
	goto d
K:
	cX = Fn27894(m, at, as)
	a = m.M
	s = base.F64_neg(cX)
	goto d
J:
	cW = Fn27896(m, at, as, 1)
	a = m.M
	s = base.F64_neg(cW)
	goto d
I:
	cV = Fn27894(m, at, as)
	a = m.M
	s = cV
	goto d
L:
	if uint32(aW) < 1045430272 {
		z = H
		goto e
	}
	cY = Fn27896(m, H, float64(0), 0)
	a = m.M
	z = cY
	goto e
M:
	z = base.F64_sub(H, H)
	goto e
P:
	c2 = Fn27894(m, av, au)
	a = m.M
	z = base.F64_neg(c2)
	goto e
O:
	c1 = Fn27896(m, av, au, 1)
	a = m.M
	z = base.F64_neg(c1)
	goto e
N:
	c0 = Fn27894(m, av, au)
	a = m.M
	z = c0
	goto e
Q:
	if uint32(aX) < 1045430272 {
		A = t
		goto f
	}
	c3 = Fn27896(m, t, float64(0), 0)
	a = m.M
	A = c3
	goto f
R:
	A = base.F64_sub(t, t)
	goto f
U:
	c7 = Fn27894(m, ax, aw)
	a = m.M
	A = base.F64_neg(c7)
	goto f
T:
	c6 = Fn27896(m, ax, aw, 1)
	a = m.M
	A = base.F64_neg(c6)
	goto f
S:
	c5 = Fn27894(m, ax, aw)
	a = m.M
	A = c5
	goto f
V:
	if uint32(aY) < 1045430272 {
		B = I
		goto g
	}
	c8 = Fn27896(m, I, float64(0), 0)
	a = m.M
	B = c8
	goto g
W:
	B = base.F64_sub(I, I)
	goto g
Z:
	dc = Fn27894(m, az, ay)
	a = m.M
	B = base.F64_neg(dc)
	goto g
Y:
	db = Fn27896(m, az, ay, 1)
	a = m.M
	B = base.F64_neg(db)
	goto g
X:
	da = Fn27894(m, az, ay)
	a = m.M
	B = da
	goto g
aa:
	if uint32(aZ) < 1045430272 {
		C = J
		goto h
	}
	dd = Fn27896(m, J, float64(0), 0)
	a = m.M
	C = dd
	goto h
ab:
	C = base.F64_sub(J, J)
	goto h
ae:
	dh = Fn27894(m, aB, aA)
	a = m.M
	C = base.F64_neg(dh)
	goto h
ad:
	dg = Fn27896(m, aB, aA, 1)
	a = m.M
	C = base.F64_neg(dg)
	goto h
ac:
	df = Fn27894(m, aB, aA)
	a = m.M
	C = df
	goto h
af:
	if uint32(a0) < 1045430272 {
		u = f
		goto i
	}
	di = Fn27896(m, f, float64(0), 0)
	a = m.M
	u = di
	goto i
ag:
	u = base.F64_sub(f, f)
	goto i
aj:
	dm = Fn27894(m, aD, aC)
	a = m.M
	u = base.F64_neg(dm)
	goto i
ai:
	dl = Fn27896(m, aD, aC, 1)
	a = m.M
	u = base.F64_neg(dl)
	goto i
ah:
	dk = Fn27894(m, aD, aC)
	a = m.M
	u = dk
	goto i
ak:
	if uint32(a1) < 1044816030 {
		g = float64(1)
		goto j
	}
	dn = Fn27894(m, f, float64(0))
	a = m.M
	g = dn
	goto j
an:
	dr = Fn27896(m, aF, aE, 1)
	a = m.M
	g = dr
	goto j
am:
	dq = Fn27894(m, aF, aE)
	a = m.M
	g = base.F64_neg(dq)
	goto j
al:
	dp = Fn27896(m, aF, aE, 1)
	a = m.M
	g = base.F64_neg(dp)
	goto j
ao:
	h = base.F64_add(q, g)
	goto a
ap:
	ds = Fn27891(m, q)
	a = m.M
	h = ds
	goto a
t:
	h = be
	goto a
at:
	dv = *(*float64)(unsafe.Add(a, uint32(am<<3)+uint32(_consts[137])))
	be = dv
	goto t
as:
	if base.B2i32(W != 2146435072)&base.B2i32(uint32(W) <= uint32(an+67108864)) == 0 {
		goto bm
	}
	if bn != 0 {
		goto bn
	}
bo:
	du = Fn27891(m, base.F64_abs(base.F64_div(q, g)))
	a = m.M
	ai = du
bp:
	switch am - 1 {
	case 0:
		goto bq
	case 1:
		goto br
	case 2:
		goto bs
	default:
		be = ai
		goto t
	}
bt:
	h = float64(-3.141592653589793)
	goto a
bu:
	h = float64(3.141592653589793)
	goto a
aq:
	switch am - 2 {
	case 0:
		goto bu
	case 1:
		goto bt
	default:
		be = q
		goto t
	}
ar:
	h = base.F64_copysign(float64(1.5707963267948966), q)
	goto a
bm:
	h = base.F64_copysign(float64(1.5707963267948966), q)
	goto a
bn:
	if uint32(W+67108864) < uint32(an) {
		ai = float64(0)
		goto bp
	}
	goto bo
bs:
	h = base.F64_add(base.F64_add(ai, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
br:
	h = base.F64_sub(float64(3.141592653589793), base.F64_add(ai, float64(-1.2246467991473532e-16)))
	goto a
bq:
	h = base.F64_neg(ai)
	goto a
au:
	if base.I32_wrap_i64(bj)|(X-1072693248) != 0 {
		b = base.F64_div(float64(0), base.F64_sub(l, l))
		goto q
	}
	b = base.F64_add(base.F64_mul(l, float64(1.5707963267948966)), float64(7.52316384526264e-37))
	goto q
av:
	if uint32(X+-1048576) < 1044381696 {
		bW = l
		goto aA
	}
	n = base.F64_mul(l, l)
	b = base.F64_add(base.F64_mul(l, base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), l)
	goto q
aw:
	bS = base.F64_add(base.F64_mul(K, bR), K)
	bf = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(bS, bS), float64(-6.123233995736766e-17)))
	goto ax
ay:
	bV = base.F64_neg(bf)
	goto az
aB:
	dx = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	bY = dx
	goto aC
aD:
	if uint32(a3) < 1045430272 {
		v = i
		goto k
	}
	dz = Fn27896(m, i, float64(0), 0)
	a = m.M
	v = dz
	goto k
aE:
	v = base.F64_sub(i, i)
	goto k
aH:
	dD = Fn27894(m, aH, aG)
	a = m.M
	v = base.F64_neg(dD)
	goto k
aG:
	dC = Fn27896(m, aH, aG, 1)
	a = m.M
	v = base.F64_neg(dC)
	goto k
aF:
	dB = Fn27894(m, aH, aG)
	a = m.M
	v = dB
	goto k
aI:
	if uint32(a4) < 1044381696 {
		aI = b
		goto r
	}
	dE = Fn27921(m, b, float64(0), 0)
	a = m.M
	aI = dE
	goto r
aJ:
	aI = base.F64_sub(b, b)
	goto r
aK:
	if uint32(a5) < 1044816030 {
		w = float64(1)
		goto l
	}
	dI = Fn27894(m, i, float64(0))
	a = m.M
	w = dI
	goto l
aN:
	dM = Fn27896(m, aK, aJ, 1)
	a = m.M
	w = dM
	goto l
aM:
	dL = Fn27894(m, aK, aJ)
	a = m.M
	w = base.F64_neg(dL)
	goto l
aL:
	dK = Fn27896(m, aK, aJ, 1)
	a = m.M
	w = base.F64_neg(dK)
	goto l
aO:
	if uint32(a6) < 1045430272 {
		x = c
		goto m
	}
	dN = Fn27896(m, c, float64(0), 0)
	a = m.M
	x = dN
	goto m
aP:
	x = base.F64_sub(c, c)
	goto m
aS:
	dR = Fn27894(m, aM, aL)
	a = m.M
	x = base.F64_neg(dR)
	goto m
aR:
	dQ = Fn27896(m, aM, aL, 1)
	a = m.M
	x = base.F64_neg(dQ)
	goto m
aQ:
	dP = Fn27894(m, aM, aL)
	a = m.M
	x = dP
	goto m
aT:
	if uint32(a7) < 1044816030 {
		j = float64(1)
		goto n
	}
	dS = Fn27894(m, c, float64(0))
	a = m.M
	j = dS
	goto n
aW:
	dW = Fn27896(m, aO, aN, 1)
	a = m.M
	j = dW
	goto n
aV:
	dV = Fn27894(m, aO, aN)
	a = m.M
	j = base.F64_neg(dV)
	goto n
aU:
	dU = Fn27896(m, aO, aN, 1)
	a = m.M
	j = base.F64_neg(dU)
	goto n
aX:
	k = base.F64_add(r, j)
	goto b
aY:
	dX = Fn27891(m, r)
	a = m.M
	k = dX
	goto b
u:
	k = bg
	goto b
a2:
	d0 = *(*float64)(unsafe.Add(a, uint32(ao<<3)+uint32(_consts[137])))
	bg = d0
	goto u
a1:
	if base.B2i32(ad != 2146435072)&base.B2i32(uint32(ad) <= uint32(ap+67108864)) == 0 {
		goto bv
	}
	if bp != 0 {
		goto bw
	}
bx:
	dZ = Fn27891(m, base.F64_abs(base.F64_div(r, j)))
	a = m.M
	ak = dZ
by:
	switch ao - 1 {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	default:
		bg = ak
		goto u
	}
bC:
	k = float64(-3.141592653589793)
	goto b
bD:
	k = float64(3.141592653589793)
	goto b
aZ:
	switch ao - 2 {
	case 0:
		goto bD
	case 1:
		goto bC
	default:
		bg = r
		goto u
	}
a0:
	k = base.F64_copysign(float64(1.5707963267948966), r)
	goto b
bv:
	k = base.F64_copysign(float64(1.5707963267948966), r)
	goto b
bw:
	if uint32(ad+67108864) < uint32(ap) {
		ak = float64(0)
		goto by
	}
	goto bx
bB:
	k = base.F64_add(base.F64_add(ak, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
bA:
	k = base.F64_sub(float64(3.141592653589793), base.F64_add(ak, float64(-1.2246467991473532e-16)))
	goto b
bz:
	k = base.F64_neg(ak)
	goto b
a3:
	if uint32(a9) < 1045430272 {
		D = b
		goto o
	}
	d1 = Fn27896(m, b, float64(0), 0)
	a = m.M
	D = d1
	goto o
a4:
	D = base.F64_sub(b, b)
	goto o
a7:
	d5 = Fn27894(m, aQ, aP)
	a = m.M
	D = base.F64_neg(d5)
	goto o
a6:
	d4 = Fn27896(m, aQ, aP, 1)
	a = m.M
	D = base.F64_neg(d4)
	goto o
a5:
	d3 = Fn27894(m, aQ, aP)
	a = m.M
	D = d3
	goto o
a8:
	if uint32(ba) < 1044816030 {
		E = float64(1)
		goto p
	}
	d6 = Fn27894(m, b, float64(0))
	a = m.M
	E = d6
	goto p
bb:
	ea = Fn27896(m, aS, aR, 1)
	a = m.M
	E = ea
	goto p
ba:
	d9 = Fn27894(m, aS, aR)
	a = m.M
	E = base.F64_neg(d9)
	goto p
a9:
	d8 = Fn27896(m, aS, aR, 1)
	a = m.M
	E = base.F64_neg(d8)
	goto p
bc:
	if base.I32_wrap_i64(bl)|(ag-1072693248) != 0 {
		aT = base.F64_div(float64(0), base.F64_sub(o, o))
		goto s
	}
	aT = base.F64_add(base.F64_mul(o, float64(1.5707963267948966)), float64(7.52316384526264e-37))
	goto s
bd:
	if uint32(ag+-1048576) < 1044381696 {
		b5 = o
		goto bi
	}
	p = base.F64_mul(o, o)
	aT = base.F64_add(base.F64_mul(o, base.F64_div(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), o)
	goto s
be:
	b1 = base.F64_add(base.F64_mul(N, b0), N)
	bh = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(b1, b1), float64(-6.123233995736766e-17)))
	goto bf
bg:
	b4 = base.F64_neg(bh)
	goto bh
}
func Fn23507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, t, aj, bk, u, v, e, ak, h, w, bl, al, i, am, x int32
	var bm, bn, y, z, A, an, ao, ap, aq, ar, as, at, B, j, au, av int32
	var aw, ax, C, D, E, F, ay, az, aA, G, H, f, aB, aC, k, I int32
	var bo, aD, l, aE, J, bp, bq, K, L, N, aF, aG, aH, aI, aJ, aK int32
	var aL, O, n, aM, aN, aO, aP, P, Q, R, b, br, aQ, bs, bt, o int32
	var S, bu, bv, aR, bw, aS, bx, aT, aU, T, aV, by, aW, bz, bA, U int32
	var aX, bB, bC, bD, bE, bF, aY, aZ, a0, V, a1, bG, W, X, g, a2 int32
	var p, Y, bH, a3, q, a4, Z, bI, bJ, aa, ab, ac, a5, a6, a7, a8 int32
	var a9, ba, bb, ad, r, bc, bd, be, bf, ae, af, ag, ah, bK, bL, bg int32
	var bh, s, ai, bi, bj int64
	c = m.G0
	d = c + -64
	m.G0 = d
	t = c + -24
	aj = 8412208
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	bk = Fn28022(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bk
	bh = *(*int64)(unsafe.Add(a, uint32(t)))
	u = 24
	v = 0
e:
	e = c + -8
	ak = 2
	h = base.I32_div_s(u+v, ak)
	w = *(*int32)(unsafe.Add(a, uint32(h<<(uint(ak)%32))+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		goto f
	}
	bl = Fn28022(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bl
g:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bh
	al = c + -40
	i = 0
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i < x {
		goto h
	}
	av = i
i:
	if av < am {
		goto j
	}
	aw = i
k:
	ax = aw
l:
	C = ax
m:
	if C < 0 {
		goto n
	}
	if C == 0 {
		F = h
		goto o
	}
	D = h
	E = v
p:
	if E < D {
		u = D
		v = E
		goto e
	}
	F = -1
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(F)
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = F << 24 >> 22
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[139])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
	if aA <= az {
		goto b
	}
	G = az
	H = aA
q:
	f = c + -8
	aB = G + H
	aC = 2
	k = base.I32_div_s(aB, aC)
	I = *(*int32)(unsafe.Add(a, uint32(k<<(uint(aC)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I == 0 {
		goto r
	}
	bo = Fn28022(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bo
s:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = s
	aD = c + -48
	l = 0
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l < J {
		goto t
	}
	aN = l
u:
	if aN < aE {
		goto v
	}
	aO = l
w:
	aP = aO
x:
	P = aP
y:
	if P < 0 {
		goto z
	}
	if P == 0 {
		goto A
	}
	Q = G
	R = k
B:
	if Q < R {
		G = Q
		H = R
		goto q
	}
b:
	b = Fn25472(m, 64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if b != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
D:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	aY = bF << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[140])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[139])))
	V = c + -32
	a1 = 23907575
	*(*int32)(unsafe.Add(a, uint32(V))) = a1
	bG = Fn28022(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bG
	if a0 < aZ {
		goto E
	}
F:
	ah = -1
c:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK<<2)+uint32(_consts[139])))
	bg = ah - bL
G:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bg)
	m.G0 = d - -64
	return
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto g
h:
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	y = am
	z = bm
	A = bn
	an = i
	ao = x
H:
	if y == 0 {
		goto I
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aq = base.I32_extend8_s(ap)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	as = base.I32_extend8_s(ar)
	if as < aq {
		goto J
	}
	at = an
K:
	if aq < as {
		goto L
	}
	B = at
M:
	if ap != ar {
		ax = B
		goto l
	}
	j = 1
	au = ao - j
	if au != 0 {
		y = y - j
		z = z + j
		A = A + j
		an = B
		ao = au
		goto H
	}
	av = x
	goto i
I:
	C = 1
	goto m
J:
	at = 1
	goto K
L:
	B = -1
	goto M
j:
	aw = -1
	goto k
n:
	D = u
	E = h + 1
	goto p
A:
	if 1 < uint32(aB+3) {
		ah = k
		goto c
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto s
t:
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aE
	L = bp
	N = bq
	aF = l
	aG = J
N:
	if K == 0 {
		goto O
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aI = base.I32_extend8_s(aH)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aK = base.I32_extend8_s(aJ)
	if aK < aI {
		goto P
	}
	aL = aF
Q:
	if aI < aK {
		goto R
	}
	O = aL
S:
	if aH != aJ {
		aP = O
		goto x
	}
	n = 1
	aM = aG - n
	if aM != 0 {
		K = K - n
		L = L + n
		N = N + n
		aF = O
		aG = aM
		goto N
	}
	aN = J
	goto u
O:
	P = 1
	goto y
P:
	aL = 1
	goto Q
R:
	O = -1
	goto S
v:
	aO = -1
	goto w
z:
	Q = k + 1
	R = H
	goto B
a:
	return
C:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	bi = int64(uint64(s) >> 32)
	if bi == ai {
		goto T
	}
	Fn24939(m, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	o = base.I32_wrap_i64(bi)
	S = Fn25472(m, o+1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	if S == 0 {
		goto d
	}
	if o != 0 {
		goto U
	}
V:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+o))) = uint8(aR)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bw == aR {
		goto d
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	bg = 65535
	goto G
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	aS = 0
	Fn24939(m, aS)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < aT {
		goto X
	}
Y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bB != 0 {
		goto Z
	}
aa:
	Fn24939(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto D
T:
	Fn24939(m, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto W
U:
	base.MemoryCopy(m, S, base.I32_wrap_i64(s), o)
	goto V
X:
	aU = 0
	T = aS
	aV = aT
ab:
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(by+T)))
	if aW != 0 {
		goto ac
	}
	U = aV
ad:
	aX = aU + 1
	if aX < U {
		aU = aX
		T = T + 4
		aV = U
		goto ab
	}
	goto Y
ac:
	Fn24939(m, aW)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = bA
	goto ad
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto aa
E:
	bj = *(*int64)(unsafe.Add(a, uint32(V)))
	W = a0
	X = aZ
ae:
	g = c + -8
	a2 = 2
	p = base.I32_div_s(W+X, a2)
	Y = *(*int32)(unsafe.Add(a, uint32(p<<(uint(a2)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y == 0 {
		goto af
	}
	bH = Fn28022(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bH
ag:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bj
	a3 = c + -56
	q = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q < Z {
		goto ah
	}
	bd = q
ai:
	if bd < a4 {
		goto aj
	}
	be = q
ak:
	bf = be
al:
	ae = bf
am:
	if ae < 0 {
		goto an
	}
	if ae == 0 {
		ah = p
		goto c
	}
	af = W
	ag = p
ao:
	if af < ag {
		W = af
		X = ag
		goto ae
	}
	goto F
af:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto ag
ah:
	bI = *(*int32)(unsafe.Add(a, uint32(a3)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = a4
	ab = bI
	ac = bJ
	a5 = q
	a6 = Z
ap:
	if aa == 0 {
		goto aq
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a8 = base.I32_extend8_s(a7)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ba = base.I32_extend8_s(a9)
	if ba < a8 {
		goto ar
	}
	bb = a5
as:
	if a8 < ba {
		goto at
	}
	ad = bb
au:
	if a7 != a9 {
		bf = ad
		goto al
	}
	r = 1
	bc = a6 - r
	if bc != 0 {
		aa = aa - r
		ab = ab + r
		ac = ac + r
		a5 = ad
		a6 = bc
		goto ap
	}
	bd = Z
	goto ai
aq:
	ae = 1
	goto am
ar:
	bb = 1
	goto as
at:
	ad = -1
	goto au
aj:
	be = -1
	goto ak
an:
	af = p + 1
	ag = X
	goto ao
}
func Fn24901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, W, b, X, Y, A, B, C, D, Z, j, g, aa, e, ab, p int32
	var ac, k, ad, ae, af, ag, E, F, ah, ai, G, aj, H, c, ak, al int32
	var am, I, an, ao, ap, aq, J, h, ar, q, r, K, as, l, at, s int32
	var n, t, L, N, O, o, au, P, av, Q, aw, R, ax, S, T, ay int32
	var u, az, aA, aB, aC, aD, aE, v, aF, aG, aH, d, aI, U, aJ, w int32
	var aK, aL, x, V, f int32
	var y, z, aM, aN, aO, aP, aQ, aR, aS int64
	_ = ad
	i = 0
	W = m.G0
	b = W - 464
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < X {
		f = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if A < 0 {
		goto h
	}
	B = A >> 5
i:
	if 124 <= B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 48
	C = b + 44
	D = 128
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto k
	}
	g = j >> 5
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa <= 0 {
		goto m
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < af {
		f = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < 0 {
		goto n
	}
	F = E >> 5
o:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(b+48+F<<1))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = Fn26443(m, ai, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if G == 0 {
		goto p
	}
	x = G
q:
	if x != 23942036 {
		goto r
	}
	V = 0
s:
	f = V
a:
	m.G0 = b + 464
	return f
h:
	B = Y
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = i
	goto a
k:
	g = Z
	goto l
m:
	if j&1 != 0 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e != 0 {
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
u:
	if g <= 0 {
		k = e
		goto c
	}
	if D < g {
		k = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j&2 != 0 {
		goto v
	}
	p = ab
w:
	if p == e {
		k = e
		goto c
	}
	Fn26969(m, e, p, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	k = ac
c:
	ad = Fn26973(m, k, D, g, l2)
	a = m.M
	goto d
v:
	p = l1 + 6
	goto w
n:
	F = ag
	goto o
e:
	f = v
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
b:
	return 0
p:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23942320
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	c = b + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < ak {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(I) <= 31 {
		goto z
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = base.I32_extend16_s(I)
	if J < 0 {
		goto A
	}
	h = J >> 5
B:
	if uint32(h-124) <= 4294967165 {
		goto C
	}
	q = 0
	r = b + 320 | 5
	K = 124
	as = m.G0
	l = as - 16
	m.G0 = l
	if r == 0 {
		Q = q
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if s < 0 {
		goto E
	}
	n = s >> 5
F:
	if q < n {
		goto G
	}
	t = n
H:
	L = n - t
	if h < L {
		goto I
	}
	N = L
J:
	O = 0
	if O <= h {
		goto K
	}
	o = O
L:
	if o <= K {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	av = Fn26974(m, r, K, o, l+12)
	a = m.M
	Q = av
D:
	m.G0 = l + 16
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+b+325))) = uint8(aw)
f:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = R
	Fn26857(m, am, b+320, b+12, b+460)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if S <= 0 {
		goto O
	}
P:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay != 23942698 {
		u = T
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	u = T
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az == 23942698 {
		goto Q
	}
R:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aA == 23942698 {
		goto S
	}
T:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aB == 23942698 {
		goto U
	}
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aC == 23942698 {
		goto W
	}
X:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aD == 23942698 {
		goto Y
	}
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE == 23942698 {
		goto aa
	}
ab:
	v = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < aF {
		goto e
	}
	aG = Fn25397(m, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aO = *(*int64)(unsafe.Add(a, uint32(b+32)))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(b+40))))
	if aM|aN|(aO|aP) == 0 {
		goto ac
	}
	d = Fn25472(m, 32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if d == 0 {
		goto x
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(U)
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aS
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(U)
	w = d
ad:
	Fn26445(m, u, aG, w, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aL {
		f = v
		goto a
	}
	x = w
	goto q
y:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u = al
	goto g
z:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(an)
	goto f
A:
	h = aq
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(ar)
	goto f
E:
	n = at
	goto F
G:
	t = q
	goto H
I:
	N = h
	goto J
K:
	o = N
	goto L
M:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s&2 != 0 {
		goto ae
	}
	P = au
af:
	Fn26466(m, t<<1+P, r, o)
	a = m.M
	goto N
ae:
	P = l1 + 6
	goto af
O:
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto ab
ac:
	w = 23942036
	goto ad
r:
	V = x
	goto s
}
func Fn25107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, e, d, aU, Q, R, i, aV, u, v, aW, w, S, f, T, U int32
	var V, h, c, aX, b, aY, p, W, q, aZ, a0, X, a1, a2, a3, r int32
	var a4, Y, Z, aa, ab, ac, a5, ad, x, y, k, z, A, l, ae, g int32
	var af, n, a6, a7, a8, a9, ba, B, bb, bc, ag, bd, be, bf, s, bg int32
	var ah, ai, aj, ak, al, bh, am, C, D, o, E, F, j, an, G, H int32
	var bi, bj, ao, I, J, ap, bk, aq, ar, t, bl, bm, bn, bo, as, bp int32
	var bq, at, br, au, bs, bt, av, bu, bv, aw, bw, ax, bx, by, ay, bz int32
	var az, bA, aA, bB, bC, aB, bD, aC, bE, aD, bF, bG, aE, bH, aF, bI int32
	var aG, bJ, bK, aH, bL, aI, bM, K, bN, bO, aJ, aK, bP, bQ, aL, bR int32
	var aM, bS, bT, aN, aO, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, aP, aQ, b8, aR, aS int32
	var L, N, O, P int64
	aT = m.G0
	e = aT - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = -1
	L = -1
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l2))) = L
	d = e + 4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	N = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q < 0 {
		goto q
	}
	R = Q >> 5
r:
	if R <= 0 {
		goto k
	}
	i = 0
s:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if u < 0 {
		goto t
	}
	v = u >> 5
u:
	if uint32(v) <= uint32(i) {
		h = 65535
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u&2 != 0 {
		goto v
	}
	w = aW
w:
	S = w + i<<1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if f&63488 != 55296 {
		h = f
		goto a
	}
	if f&1024 == 0 {
		goto x
	}
	if i <= 0 {
		h = f
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(S-2))))
	if V&64512 != 55296 {
		h = f
		goto a
	}
	h = f + V<<10 - 56613888
a:
	c = h
y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	aX = m.G0
	b = aX - 96
	m.G0 = b
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aY {
		goto l
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	W = 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	q = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if b == p {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < aZ {
		A = p
		goto c
	}
	if q != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	l = 0
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae == 15 {
		goto B
	}
	G = l
	H = ae
C:
	if 0 < H {
		t = H
		goto e
	}
	if G <= 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = G
	I = bi
D:
	if 0 < bj {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(J) < 224 {
		goto E
	}
	t = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
f:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bl == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto g
	}
l:
	m.G0 = b + 96
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bo {
		goto m
	}
	as = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp <= as {
		goto F
	}
	at = as
G:
	if at != 0 {
		goto H
	}
I:
	ax = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bx <= ax {
		goto J
	}
	ay = ax
K:
	if ay != 0 {
		goto L
	}
M:
	aA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bB <= aA {
		goto N
	}
	aB = aA
O:
	if aB != 0 {
		goto P
	}
Q:
	aD = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bF <= aD {
		goto R
	}
	aE = aD
S:
	if aE != 0 {
		goto T
	}
U:
	aG = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bJ <= aG {
		goto V
	}
	aH = aG
W:
	if aH != 0 {
		goto X
	}
Y:
	K = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bN <= K {
		goto Z
	}
	aJ = K
aa:
	if aJ == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	P = -1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = P
m:
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bR {
		goto k
	}
	if base.B2i32(l1 == 213) == 0 {
		goto ad
	}
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU & bV
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bW & bX
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bY & bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b0 & b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = b2 & b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = b4 & b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = b6 & b7
af:
	if uint32(c) < 65536 {
		goto ag
	}
	aP = 2
ah:
	aQ = aP + i
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aR < 0 {
		goto ai
	}
	aS = aR >> 5
aj:
	if aQ < aS {
		i = aQ
		goto s
	}
k:
	m.G0 = e + 32
	return
q:
	R = aU
	goto r
t:
	v = aV
	goto u
v:
	w = l0 + 6
	goto w
x:
	T = i + 1
	if T == v {
		h = f
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w+T<<1))))
	if U&64512 != 56320 {
		h = f
		goto a
	}
	c = f<<10 + U - 56613888
	goto y
z:
	l = 0
	goto d
c:
	l = A
	goto d
A:
	if uint32(c) <= 55295 {
		goto ak
	}
	if uint32(c) <= 65535 {
		goto al
	}
	if 1114111 < uint32(c) {
		r = 6052
		goto h
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[144]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+a2<<1)+uint32(_consts[145]))))
	r = c&31 + a3<<2
h:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[145]))))
	Y = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[146])))
	Z = 1023
	aa = Y & Z
	ab = Y & 4095
	if uint32(ab) <= uint32(Z) {
		goto am
	}
	ac = aa << 1
	if 3072 <= uint32(ab) {
		goto an
	}
	ad = ac + 24135808
ao:
	x = ad
	y = q
	k = 1
ap:
	z = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	if k-1 < W {
		goto aq
	}
	if 0 <= z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	A = k
	goto c
ak:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[145]))))
	r = c&31 + a0<<2
	goto h
al:
	if uint32(c) < 56320 {
		goto ar
	}
	X = 0
as:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+X)+uint32(_consts[145]))))
	r = c&31 + a1<<2
	goto h
ar:
	X = 640
	goto as
am:
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	l = 1
	goto d
an:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+uint32(_consts[147]))))
	ad = a5<<1 + 24135808
	goto ao
n:
	x = x + 2
	y = y + 4
	k = k + 1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(y))) = z & 32767
	if z < 0 {
		A = k
		goto c
	}
	goto n
B:
	g = l
at:
	af = 7
	if g <= 0 {
		t = af
		goto e
	}
	n = Fn25472(m, g<<2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
	if n == 0 {
		t = af
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if a7 != 0 {
		goto au
	}
av:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if b == B {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < bb {
		F = B
		goto i
	}
	if 0 <= g {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	j = 0
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 15 {
		g = j
		goto at
	}
	G = j
	H = an
	goto C
g:
	return
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto g
	}
	goto av
aw:
	j = 0
	goto b
i:
	j = F
	goto b
o:
	if uint32(c) <= 55295 {
		goto az
	}
	if uint32(c) <= 65535 {
		goto aA
	}
	if 1114111 < uint32(c) {
		s = 6052
		goto j
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[144]))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+be<<1)+uint32(_consts[145]))))
	s = c&31 + bf<<2
j:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[145]))))
	ah = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[146])))
	ai = 1023
	aj = ah & ai
	ak = ah & 4095
	if uint32(ak) <= uint32(ai) {
		goto aB
	}
	al = aj << 1
	if 3072 <= uint32(ak) {
		goto aC
	}
	am = al + 24135808
aD:
	C = am
	D = n
	o = 1
aE:
	E = int32(*(*int16)(unsafe.Add(a, uint32(C))))
	if o-1 < g {
		goto aF
	}
	if 0 <= E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	F = o
	goto i
ax:
	if n != 0 {
		goto o
	}
	if g == 0 {
		goto o
	}
	goto ay
az:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[145]))))
	s = c&31 + bc<<2
	goto j
aA:
	if uint32(c) < 56320 {
		goto aG
	}
	ag = 0
aH:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ag)+uint32(_consts[145]))))
	s = c&31 + bd<<2
	goto j
aG:
	ag = 640
	goto aH
aB:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(n))) = aj
		j = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	j = 1
	goto b
aC:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(al)+uint32(_consts[147]))))
	am = bh<<1 + 24135808
	goto aD
p:
	C = C + 2
	D = D + 4
	o = o + 1
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(D))) = E & 32767
	if E < 0 {
		F = o
		goto i
	}
	goto p
E:
	ap = d + int32(uint32(J)>>3)&536870908
	bk = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = int32(int64(bk) | int64(aq<<(uint(J)%32)))
	ar = ao - aq
	if ar == 0 {
		goto f
	}
	ao = ar
	I = I + 4
	goto D
F:
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	at = int32(uint32(bq)>>17) & 1
	goto G
H:
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	if br <= 0 {
		goto aI
	}
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bt <= 0 {
		goto aK
	}
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bv <= 0 {
		goto aM
	}
aN:
	goto I
aI:
	au = e + 24
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bs | 4096
	goto aJ
aK:
	av = e + 16
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bu | 512
	goto aL
aM:
	aw = e + 16
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw | 8388608
	goto aN
J:
	by = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ay = int32(uint32(by)>>20) & 1
	goto K
L:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bz <= 0 {
		goto aO
	}
aP:
	goto M
aO:
	az = e + 16
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bA | 512
	goto aP
N:
	bC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aB = int32(uint32(bC)>>22) & 1
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bD <= 0 {
		goto aQ
	}
aR:
	goto Q
aQ:
	aC = e + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bE | 512
	goto aR
R:
	bG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aE = int32(uint32(bG)>>18) & 1
	goto S
T:
	bH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bH <= 0 {
		goto aS
	}
aT:
	goto U
aS:
	aF = e + 16
	bI = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bI | 8388608
	goto aT
V:
	bK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aH = int32(uint32(bK)>>5) & 1
	goto W
X:
	bL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bL <= 0 {
		goto aU
	}
aV:
	goto Y
aU:
	aI = e + 24
	bM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bM | 4096
	goto aV
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aJ = int32(uint32(bO)>>(uint(K)%32)) & 1
	goto aa
ab:
	aK = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bP <= aK {
		goto aW
	}
	aL = aK
aX:
	if aL == 0 {
		goto m
	}
	goto ac
aW:
	bQ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aL = int32(uint32(bQ)>>1) & 1
	goto aX
ad:
	aM = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bS <= aM {
		goto aY
	}
	aN = aM
aZ:
	aO = aN
a0:
	if aO != 0 {
		goto af
	}
	goto ae
aY:
	if !(224 <= uint32(l1)) {
		bT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>3)&536870908)))
		aN = int32(uint32(bT)>>(uint(l1)%32)) & 1
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aO = 0
	goto a0
ag:
	aP = 1
	goto ah
ai:
	aS = b8
	goto aj
}
func Fn25371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, G, aj, ak, al, am, H, I, c, j, J, K, an, ao, L int32
	var ap, aq, ar, as, at, N, O, k, f, P, Q, au, av, R, aw, ax int32
	var ay, az, aA, aB, S, o, aC, d, e, l, aD, aE, p, aF, aG, aH int32
	var aI, T, U, aJ, aK, aL, aM, q, V, g, i, W, r, s, X, t int32
	var aN, aO, aP, u, h, n, Y, aQ, aR, aS, aT, aU, aV, aW, Z, aX int32
	var aY, aZ, a0, v, w, x, y, aa, ab, a1, a2, a3, a4, z, ac, ad int32
	var A, a5, ae, a6, a7, a8, a9, ba, bb, bc, bd, B, C, be, af, ag int32
	var D, E, bf, ah, F int32
	_, _ = aV, a9
	ai = m.G0
	b = ai + -64
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l4 != 0 {
		goto b
	}
	if G != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	m.G0 = b - -64
	return
b:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	H = 24309316
	I = base.B2i32(G == 0)
	c = am
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I&1 != 0 {
		d = j
		goto c
	}
	if c <= j {
		f = j
		goto d
	}
	J = j
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+40))
	L = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l1, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 0 {
		f = N
		goto d
	}
	if uint32(L) < 65536 {
		goto k
	}
	O = 2
l:
	k = N + O
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = k
	if k < c {
		J = k
		goto j
	}
	f = k
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = f
	if c <= f {
		d = f
		goto c
	}
	P = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+40))
	R = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l1, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, Q, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto n
	}
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = aC
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if e == d {
		F = c
		goto e
	}
	if c <= e {
		goto p
	}
	l = 0
q:
	if l4 == 0 {
		goto f
	}
	if l == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	p = m.T0[aE].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, e, p)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l1, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if uint32(aL) < 65536 {
		goto r
	}
	q = 2
s:
	V = q + U
	if V <= e {
		goto t
	}
	ad = d
	A = T
u:
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ae = A + p
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32))(m, l1, ae, ae+(e-d), b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn26714(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = ad
	ag = A
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = af
	D = ag
g:
	E = c + D
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if bf == 0 {
		F = E
		goto e
	}
	ah = 0
	if l == ah {
		I = ah
		c = E
		goto i
	}
	F = E
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = F
	goto h
a:
	return
k:
	O = 1
	goto l
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(R) < 65536 {
		goto w
	}
	S = 2
x:
	o = aB + S
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = o
	if o < c {
		P = o
		goto m
	}
	goto o
w:
	S = 1
	goto x
p:
	l = l3
	goto q
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	m.T0[bc].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	C = B - e
	if l3 != 0 {
		D = C
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be == B {
		D = C
		goto g
	}
	af = B
	ag = C
	goto v
r:
	q = 1
	goto s
t:
	g = d
	i = V
	W = q
	r = e
	s = T
	X = 0
	t = p
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	m.T0[aO].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = W + X
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = h - i
	Y = n + t
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != aQ {
		goto z
	}
	v = h
	w = h
	x = r + n
	y = s + n
	aa = 0
	ab = u + Y
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+40))
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l1, w)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if uint32(a3) < 65536 {
		goto B
	}
	z = 2
C:
	ac = z + w
	if ac <= x {
		g = v
		i = ac
		W = z
		r = x
		s = y
		X = aa
		t = ab
		goto y
	}
	ad = v
	A = y
	goto u
z:
	aR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	m.T0[aT].(func(*base.Module, int32, int32, int32, int32))(m, l1, g, h, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn26714(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = Y + (g - h)
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	m.T0[aY].(func(*base.Module, int32, int32, int32, int32))(m, l1, Z, Z+u, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a0 - n
	v = g
	w = i
	x = r
	y = s
	aa = u
	ab = t
	goto A
B:
	z = 1
	goto C
}
func Fn26162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, h, b, i, w, x, s, P, d, j, Q, R, S, T, y, U int32
	var z, V, A, W, t, e, k, X, Y, Z, aa, B, ab, C, ac, l int32
	var ad, ae, af, u, v, D, c, E, F, n, ag, ah, ai, o, p, aj int32
	var ak, f, q, al, am, an, ao, G, ap, H, aq, I, ar, g, r, as int32
	var at, au, av, J, aw, K, ax, L, ay, az, N int32
	_ = ay
	O = m.G0
	h = O - 16
	m.G0 = h
	if 6 <= l2 {
		goto e
	}
	c = l1
	E = l2
f:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	n = F & 32767
	if uint32(n) < 16384 {
		o = n
		p = c + 4
		goto b
	}
	if n != 32767 {
		goto g
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ah | ai<<16
	p = c + 8
b:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if -1 <= q {
		goto h
	}
i:
	am = Fn27095(m, f, q+1, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = ao
k:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(ap+G<<2))) = (p - ak) >> (uint(H) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq + H
j:
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if -1 <= r {
		goto l
	}
m:
	at = Fn27095(m, g, r+1, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = av
o:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if I < 0 {
		goto p
	}
	K = I >> 5
q:
	*(*int32)(unsafe.Add(a, uint32(aw+J<<2))) = E<<16 - 65536 | K
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ax + 1
n:
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(aj)
	L = 0
	ay = Fn26695(m, l0+24, h+14, L, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if base.I32_extend16_s(F) < 0 {
		goto r
	}
	N = p + o<<1
s:
	m.G0 = h + 16
	return N
e:
	b = l1
	i = l2
t:
	w = b + 4
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(x) < 64512 {
		s = w
		goto c
	}
	if x == 65535 {
		s = b + 8
		goto c
	}
	s = b + 6
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= j {
		goto u
	}
v:
	R = Fn27095(m, d, j+1, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = T
x:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(U+y<<2))) = (s - P) >> (uint(z) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V + z
w:
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(uint32(i) >> 1)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= k {
		goto y
	}
z:
	Y = Fn27095(m, e, k+1, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aa
B:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A < 0 {
		goto C
	}
	C = A >> 5
D:
	*(*int32)(unsafe.Add(a, uint32(ab+B<<2))) = (i-t)<<16 | C
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac + 1
A:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(l) < 64512 {
		u = l
		v = w
		goto d
	}
	if l == 65535 {
		goto E
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	u = af | l<<16 + 67108864
	v = b + 6
d:
	D = v + u<<1
	if 11 < uint32(i) {
		b = D
		i = t
		goto t
	}
	c = D
	E = t
	goto f
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j < Q {
		y = j
		goto x
	}
	goto v
a:
	return 0
y:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k < X {
		B = k
		goto B
	}
	goto z
C:
	C = W
	goto D
E:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	u = ad | ae<<16
	v = b + 8
	goto d
g:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ag | n<<16 - 1073741824
	p = c + 6
	goto b
h:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q < al {
		G = q
		goto k
	}
	goto i
l:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r < as {
		J = r
		goto o
	}
	goto m
p:
	K = ar
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	N = L
	goto s
}
func Fn27488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, V, d, e, W, f, g, X, h, i, Y, j, k, Z, l int32
	var n, aa, o, p, ab, q, r, ac, s, t, ad, u, v, ae, w, x int32
	var af, y, z, ag, A, B, ah, C, D, ai, E, F, aj, G, H, ak int32
	var I, J, al, am, K, L, an, N, O, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, P, Q int32
	var R, S, T, U int32
	var aJ, aK, aL, aM, aN int64
	b = 40
	c = l1 + b
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 4
	e = l1 + d
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 44
	g = l1 + f
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	h = 8
	i = l1 + h
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 48
	k = l1 + j
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 12
	n = l1 + l
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 52
	p = l1 + o
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 16
	r = l1 + q
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 56
	t = l1 + s
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 20
	v = l1 + u
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 60
	x = l1 + w
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 24
	z = l1 + y
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	A = -64
	B = l1 - A
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 28
	D = l1 + C
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 68
	F = l1 + E
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 32
	H = l1 + G
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 72
	J = l1 + I
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = 36
	L = l1 + K
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 76
	O = l1 + N
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l0+K))) = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0+G))) = ak + al
	*(*int32)(unsafe.Add(a, uint32(l0+C))) = ai + aj
	*(*int32)(unsafe.Add(a, uint32(l0+y))) = ag + ah
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = ae + af
	*(*int32)(unsafe.Add(a, uint32(l0+q))) = ac + ad
	*(*int32)(unsafe.Add(a, uint32(l0+l))) = aa + ab
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = Y + Z
	*(*int32)(unsafe.Add(a, uint32(l0+d))) = W + X
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + am
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(l0+N))) = aH - aI
	*(*int32)(unsafe.Add(a, uint32(l0+I))) = aF - aE
	*(*int32)(unsafe.Add(a, uint32(l0+E))) = aD - aC
	*(*int32)(unsafe.Add(a, uint32(l0-A))) = aB - aA
	*(*int32)(unsafe.Add(a, uint32(l0+w))) = az - ay
	*(*int32)(unsafe.Add(a, uint32(l0+s))) = ax - aw
	*(*int32)(unsafe.Add(a, uint32(l0+o))) = av - au
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = at - as
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = ar - aq
	*(*int32)(unsafe.Add(a, uint32(l0+b))) = ap - aG
	P = 80
	aJ = *(*int64)(unsafe.Add(a, uint32(l1+P)))
	*(*int64)(unsafe.Add(a, uint32(l0+P))) = aJ
	Q = 88
	aK = *(*int64)(unsafe.Add(a, uint32(l1+Q)))
	*(*int64)(unsafe.Add(a, uint32(l0+Q))) = aK
	R = 96
	aL = *(*int64)(unsafe.Add(a, uint32(l1+R)))
	*(*int64)(unsafe.Add(a, uint32(l0+R))) = aL
	S = 104
	aM = *(*int64)(unsafe.Add(a, uint32(l1+S)))
	*(*int64)(unsafe.Add(a, uint32(l0+S))) = aM
	T = 112
	aN = *(*int64)(unsafe.Add(a, uint32(l1+T)))
	*(*int64)(unsafe.Add(a, uint32(l0+T))) = aN
	U = 120
	Fn27483(m, l0+U, l1+U, 24424976)
	a = m.M
	return
}
func Fn27691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var y, r, as, bV, at, bW, bX, au, av, aw, I, ax, ay, J, bY, az int64
	var bZ, aA, b0, aB, b1, aC, aD, T, aE, U, aF, b2, aG, b3, b4, V int64
	var e int64
	var b5, g, b6, z, aH, b7, b8, aI, b9, ca, cb, A, aJ, cc, cd, aK int32
	var ce, cf, W, X, cg, ch, aL, h, s, k, K, ci, cj, Y, aM, aN int32
	var aO, ck, Z, cl, aa, aP, aQ, cm, cn, ab, aR, aS, aT, co, cp, aU int32
	var t, w, x, ac, aV, aW, u, aX, aY, aZ, a0, a1, cq, L, B, f int32
	var cr, C, cs, D, ct, E, F, cu, a2, cv, N, cw, cx, cy, cz, a3 int32
	var cA, O, cB, cC, cD, cE, a4, cF, P, cG, cH, cI, cJ, a5, cK, Q int32
	var cL, cM, cN, cO, a6, a7, a8, v, a9, ba, bb, bc, bd, cP, cQ, cR int32
	var cS, cT, be, b, c, d, cU, bf, cV, bg, cW, bh, cX, bi, cY, bj int32
	var cZ, bk, c0, bl, c1, bm, c2, bn, c3, bo, c4, bp, c5, bq, c6, br int32
	var c7, bs, c8, bt, c9, bu, da, bv, db, bw, dc, bx, dd, ad, R, ae int32
	var i, by, af, de, n, l, df, j, bz, dg, dh, bA, di, dj, bB, dk int32
	var dl, bC, dm, dn, bD, do, dp, bE, dq, dr, bF, bG, ds, dt, bH, bI int32
	var ag, o, p, S, du, dv, ah, dw, bJ, dx, ai, dy, dz, aj, dA, dB int32
	var ak, dC, dD, al, dE, dF, am, dG, dH, q, an, dI, ao, bK, dJ, dK int32
	var G, bL, dL, dM, bM, bN, bO, dN, bP, ap, bQ, dO, bR, aq, bS, ar int32
	var dP, dQ, dR, dS, H, bT, dT, dU, bU, dV, dW int32
	y = 0
	b5 = m.G0
	g = b5 - 112
	m.G0 = g
	switch l4 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		e = y
		goto a
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	default:
	case 14:
		goto w
	}
	b4 = Fn27710(m, l0, l2, l3, l4)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto d
	}
	e = b4
a:
	m.G0 = g + 112
	return e
f:
	e = -1
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = V
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = dW
	*(*int64)(unsafe.Add(a, uint32(l2))) = aA | 236
	e = 0
	goto a
v:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	e = b3
	goto a
u:
	if uint64(l3) <= 15 {
		goto x
	}
	if l2 == 0 {
		goto f
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dQ = Fn27720(m, l0, b2, dP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto d
	}
	if 0 <= dQ {
		goto y
	}
z:
	H = l1 + 8
	if l0 == 0 {
		goto A
	}
	bT = Fn27692(m, l0)
	a = m.M
	if H == 0 {
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = dU
B:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bU
h:
	e = -1
	goto a
w:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aD < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g+40))) = -1
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 81604378639
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 55834574860
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 42949672969
	bN = 16
	bO = g + bN
	dN = m.G0
	bP = dN - bN
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bO
	ap = bO
	T = int64(1) << (uint(base.I64_extend_i32_u(int32(8))) % 64)
D:
	bQ = ap + 4
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bQ
	aE = int64(*(*int32)(unsafe.Add(a, uint32(ap))))
	if 0 <= aE {
		ap = bQ
		T = T | int64(1)<<(uint(aE)%64)
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	dO = m.G0
	bR = dO - 16
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = g
	aq = g
	U = int64(1) << (uint(base.I64_extend_i32_u(int32(5))) % 64)
E:
	bS = aq + 4
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = bS
	aF = int64(*(*int32)(unsafe.Add(a, uint32(aq))))
	if 0 <= aF {
		aq = bS
		U = U | int64(1)<<(uint(aF)%64)
		goto E
	}
	e = U | aD&(T^-1)
	goto a
t:
	Fn28045(m, l1)
	a = m.M
	e = y
	goto a
s:
	bK = l1 + 8
	if 8 <= uint64(l3) {
		goto F
	}
	aC = -1
G:
	e = aC
	goto a
r:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dI == 0 {
		e = y
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aA&4 == 0 {
		goto H
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aB == b1 {
		V = aB
		goto g
	}
	ao = l1 + 8
	if ao != 0 {
		goto I
	}
J:
	e = -1
	goto a
q:
	r = Fn27718(m, l0, l2, l3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	if r < 0 {
		goto K
	}
	if r == 0 {
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cg != 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if uint64(au) < uint64(av) {
		goto b
	}
	aw = au - av
	if uint64(r) <= uint64(aw) {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	I = aw
	aL = ch
M:
	h = l2 + base.I32_wrap_i64(I)
	ax = 4294967295
	ay = r - I
	if uint64(ax) <= uint64(ay) {
		goto N
	}
	J = ay
O:
	s = base.I32_wrap_i64(J)
	k = 0
	if h == k {
		goto P
	}
	K = aL ^ -1
	if 23 <= uint32(s) {
		goto Q
	}
	ad = h
	R = s
	ae = K
R:
	if 8 <= uint32(R) {
		goto S
	}
	o = ad
	p = R
	S = ae
T:
	if p == 0 {
		q = S
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dv = *(*int32)(unsafe.Add(a, uint32((du^S)&255<<2)+uint32(_consts[148])))
	ah = dv ^ int32(uint32(S)>>8)
	if p == 1 {
		q = ah
		goto c
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bJ = 2
	dx = *(*int32)(unsafe.Add(a, uint32((dw^ah)&255<<(uint(bJ)%32))+uint32(_consts[148])))
	ai = dx ^ int32(uint32(ah)>>8)
	if p == bJ {
		q = ai
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	dz = *(*int32)(unsafe.Add(a, uint32((dy^ai)&255<<2)+uint32(_consts[148])))
	aj = dz ^ int32(uint32(ai)>>8)
	if p == 3 {
		q = aj
		goto c
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	dB = *(*int32)(unsafe.Add(a, uint32((dA^aj)&255<<2)+uint32(_consts[148])))
	ak = dB ^ int32(uint32(aj)>>8)
	if p == 4 {
		q = ak
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	dD = *(*int32)(unsafe.Add(a, uint32((dC^ak)&255<<2)+uint32(_consts[148])))
	al = dD ^ int32(uint32(ak)>>8)
	if p == 5 {
		q = al
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	dF = *(*int32)(unsafe.Add(a, uint32((dE^al)&255<<2)+uint32(_consts[148])))
	am = dF ^ int32(uint32(al)>>8)
	if p == 6 {
		q = am
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	dH = *(*int32)(unsafe.Add(a, uint32((dG^am)&255<<2)+uint32(_consts[148])))
	q = dH ^ int32(uint32(am)>>8)
c:
	an = q ^ -1
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = an
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = bY + J
	az = I + J
	if uint64(az) < uint64(r) {
		I = az
		aL = an
		goto M
	}
b:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = bZ + r
	e = r
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
	e = y
	goto a
d:
	return 0
K:
	z = l1 + 8
	if l0 == 0 {
		goto V
	}
	aH = Fn27692(m, l0)
	a = m.M
	if z == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = b8
W:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aI
i:
	e = -1
	goto a
V:
	if z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 18
	aI = 0
	goto W
L:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if as != bV {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b9 == 0 {
		goto b
	}
	ca = Fn27723(m, l0, g+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto d
	}
	if ca < 0 {
		goto X
	}
	at = *(*int64)(unsafe.Add(a, uint32(g)+48))
	if at&32 == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+96))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ce == cf {
		goto j
	}
	W = l1 + 8
	if W != 0 {
		goto Y
	}
Z:
	goto f
X:
	A = l1 + 8
	if l0 == 0 {
		goto aa
	}
	aJ = Fn27692(m, l0)
	a = m.M
	if A == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = cd
ab:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aK
k:
	e = -1
	goto a
aa:
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 18
	aK = 0
	goto ab
j:
	if at&4 == 0 {
		goto b
	}
	bW = *(*int64)(unsafe.Add(a, uint32(g)+72))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if bW == bX {
		goto b
	}
	X = l1 + 8
	if X != 0 {
		goto ac
	}
ad:
	e = -1
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 7
	goto Z
ac:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 2147483411
	*(*int32)(unsafe.Add(a, uint32(X))) = 21
	goto ad
N:
	J = ax
	goto O
P:
	an = 0
	goto U
Q:
	if h&3 == 0 {
		t = h
		w = s
		x = K
		goto e
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cj = *(*int32)(unsafe.Add(a, uint32((ci^K)&255<<2)+uint32(_consts[148])))
	Y = cj ^ int32(uint32(K)>>8)
	aM = 1
	aN = h + aM
	aO = s - aM
	if aO == 0 {
		goto l
	}
	if aN&3 == 0 {
		goto l
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	Z = 2
	cl = *(*int32)(unsafe.Add(a, uint32((ck^Y)&255<<(uint(Z)%32))+uint32(_consts[148])))
	aa = cl ^ int32(uint32(Y)>>8)
	aP = h + Z
	aQ = s - Z
	if aQ == 0 {
		goto m
	}
	if aP&3 == 0 {
		goto m
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^aa)&255<<2)+uint32(_consts[148])))
	ab = cn ^ int32(uint32(aa)>>8)
	aR = 3
	aS = h + aR
	aT = s - aR
	if aT == 0 {
		goto n
	}
	if aS&3 == 0 {
		goto n
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	cp = *(*int32)(unsafe.Add(a, uint32((co^ab)&255<<2)+uint32(_consts[148])))
	aU = 4
	t = h + aU
	w = s - aU
	x = cp ^ int32(uint32(ab)>>8)
e:
	ac = base.I32_div_u_s(w, int32(20))
	aV = ac - 1
	if aV == 0 {
		goto ae
	}
	aW = x
	u = t
	aX = k
	aY = k
	aZ = k
	a0 = k
	a1 = aV
af:
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	L = cq ^ aW
	B = 22
	f = 1020
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(B)%32))&f)+uint32(_consts[149])))
	C = 14
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(C)%32))&f)+uint32(_consts[150])))
	D = 6
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(D)%32))&f)+uint32(_consts[151])))
	E = 255
	F = 2
	cu = *(*int32)(unsafe.Add(a, uint32(L&E<<(uint(F)%32))+uint32(_consts[152])))
	a2 = cr ^ (cs ^ (ct ^ cu))
	cv = *(*int32)(unsafe.Add(a, uint32(u+16)))
	N = cv ^ a0
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(B)%32))&f)+uint32(_consts[149])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(C)%32))&f)+uint32(_consts[150])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(D)%32))&f)+uint32(_consts[151])))
	cz = *(*int32)(unsafe.Add(a, uint32(N&E<<(uint(F)%32))+uint32(_consts[152])))
	a3 = cw ^ (cx ^ (cy ^ cz))
	cA = *(*int32)(unsafe.Add(a, uint32(u+12)))
	O = cA ^ aZ
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(B)%32))&f)+uint32(_consts[149])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(C)%32))&f)+uint32(_consts[150])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(D)%32))&f)+uint32(_consts[151])))
	cE = *(*int32)(unsafe.Add(a, uint32(O&E<<(uint(F)%32))+uint32(_consts[152])))
	a4 = cB ^ (cC ^ (cD ^ cE))
	cF = *(*int32)(unsafe.Add(a, uint32(u+8)))
	P = cF ^ aX
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(B)%32))&f)+uint32(_consts[149])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(C)%32))&f)+uint32(_consts[150])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(D)%32))&f)+uint32(_consts[151])))
	cJ = *(*int32)(unsafe.Add(a, uint32(P&E<<(uint(F)%32))+uint32(_consts[152])))
	a5 = cG ^ (cH ^ (cI ^ cJ))
	cK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Q = cK ^ aY
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(B)%32))&f)+uint32(_consts[149])))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(C)%32))&f)+uint32(_consts[150])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(D)%32))&f)+uint32(_consts[151])))
	cO = *(*int32)(unsafe.Add(a, uint32(Q&E<<(uint(F)%32))+uint32(_consts[152])))
	a6 = cL ^ (cM ^ (cN ^ cO))
	a7 = a1 - 1
	if a7 != 0 {
		aW = a2
		u = u + 20
		aX = a5
		aY = a6
		aZ = a4
		a0 = a3
		a1 = a7
		goto af
	}
	a8 = 20
	v = t + ac*a8 - a8
	a9 = a2
	ba = a5
	bb = a6
	bc = a4
	bd = a3
ag:
	cP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	be = cT ^ a9
	b = 8
	c = 255
	d = 2
	cU = *(*int32)(unsafe.Add(a, uint32(be&c<<(uint(d)%32))+uint32(_consts[148])))
	bf = int32(uint32(be)>>(uint(b)%32)) ^ cU
	cV = *(*int32)(unsafe.Add(a, uint32(bf&c<<(uint(d)%32))+uint32(_consts[148])))
	bg = int32(uint32(bf)>>(uint(b)%32)) ^ cV
	cW = *(*int32)(unsafe.Add(a, uint32(bg&c<<(uint(d)%32))+uint32(_consts[148])))
	bh = int32(uint32(bg)>>(uint(b)%32)) ^ cW
	cX = *(*int32)(unsafe.Add(a, uint32(bh&c<<(uint(d)%32))+uint32(_consts[148])))
	bi = cS ^ (cX ^ bb) ^ int32(uint32(bh)>>(uint(b)%32))
	cY = *(*int32)(unsafe.Add(a, uint32(bi&c<<(uint(d)%32))+uint32(_consts[148])))
	bj = int32(uint32(bi)>>(uint(b)%32)) ^ cY
	cZ = *(*int32)(unsafe.Add(a, uint32(bj&c<<(uint(d)%32))+uint32(_consts[148])))
	bk = int32(uint32(bj)>>(uint(b)%32)) ^ cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bk&c<<(uint(d)%32))+uint32(_consts[148])))
	bl = int32(uint32(bk)>>(uint(b)%32)) ^ c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bl&c<<(uint(d)%32))+uint32(_consts[148])))
	bm = cR ^ (c1 ^ ba) ^ int32(uint32(bl)>>(uint(b)%32))
	c2 = *(*int32)(unsafe.Add(a, uint32(bm&c<<(uint(d)%32))+uint32(_consts[148])))
	bn = int32(uint32(bm)>>(uint(b)%32)) ^ c2
	c3 = *(*int32)(unsafe.Add(a, uint32(bn&c<<(uint(d)%32))+uint32(_consts[148])))
	bo = int32(uint32(bn)>>(uint(b)%32)) ^ c3
	c4 = *(*int32)(unsafe.Add(a, uint32(bo&c<<(uint(d)%32))+uint32(_consts[148])))
	bp = int32(uint32(bo)>>(uint(b)%32)) ^ c4
	c5 = *(*int32)(unsafe.Add(a, uint32(bp&c<<(uint(d)%32))+uint32(_consts[148])))
	bq = cQ ^ (c5 ^ bc) ^ int32(uint32(bp)>>(uint(b)%32))
	c6 = *(*int32)(unsafe.Add(a, uint32(bq&c<<(uint(d)%32))+uint32(_consts[148])))
	br = int32(uint32(bq)>>(uint(b)%32)) ^ c6
	c7 = *(*int32)(unsafe.Add(a, uint32(br&c<<(uint(d)%32))+uint32(_consts[148])))
	bs = int32(uint32(br)>>(uint(b)%32)) ^ c7
	c8 = *(*int32)(unsafe.Add(a, uint32(bs&c<<(uint(d)%32))+uint32(_consts[148])))
	bt = int32(uint32(bs)>>(uint(b)%32)) ^ c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bt&c<<(uint(d)%32))+uint32(_consts[148])))
	bu = cP ^ (c9 ^ bd) ^ int32(uint32(bt)>>(uint(b)%32))
	da = *(*int32)(unsafe.Add(a, uint32(bu&c<<(uint(d)%32))+uint32(_consts[148])))
	bv = int32(uint32(bu)>>(uint(b)%32)) ^ da
	db = *(*int32)(unsafe.Add(a, uint32(bv&c<<(uint(d)%32))+uint32(_consts[148])))
	bw = int32(uint32(bv)>>(uint(b)%32)) ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(bw&c<<(uint(d)%32))+uint32(_consts[148])))
	bx = int32(uint32(bw)>>(uint(b)%32)) ^ dc
	dd = *(*int32)(unsafe.Add(a, uint32(bx&c<<(uint(d)%32))+uint32(_consts[148])))
	ad = v + 20
	R = w + ac*-20
	ae = int32(uint32(bx)>>(uint(b)%32)) ^ dd
	goto R
l:
	t = aN
	w = aO
	x = Y
	goto e
m:
	t = aP
	w = aQ
	x = aa
	goto e
n:
	t = aS
	w = aT
	x = ab
	goto e
ae:
	v = t
	a9 = x
	ba = k
	bb = k
	bc = k
	bd = k
	goto ag
S:
	i = ad
	by = R
	af = ae
ah:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = 255
	l = 2
	df = *(*int32)(unsafe.Add(a, uint32((de^af)&n<<(uint(l)%32))+uint32(_consts[148])))
	j = 8
	bz = df ^ int32(uint32(af)>>(uint(j)%32))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	dh = *(*int32)(unsafe.Add(a, uint32((dg^bz)&n<<(uint(l)%32))+uint32(_consts[148])))
	bA = int32(uint32(bz)>>(uint(j)%32)) ^ dh
	di = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	dj = *(*int32)(unsafe.Add(a, uint32((di^bA)&n<<(uint(l)%32))+uint32(_consts[148])))
	bB = int32(uint32(bA)>>(uint(j)%32)) ^ dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	dl = *(*int32)(unsafe.Add(a, uint32((dk^bB)&n<<(uint(l)%32))+uint32(_consts[148])))
	bC = int32(uint32(bB)>>(uint(j)%32)) ^ dl
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	dn = *(*int32)(unsafe.Add(a, uint32((dm^bC)&n<<(uint(l)%32))+uint32(_consts[148])))
	bD = int32(uint32(bC)>>(uint(j)%32)) ^ dn
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	dp = *(*int32)(unsafe.Add(a, uint32((do^bD)&n<<(uint(l)%32))+uint32(_consts[148])))
	bE = int32(uint32(bD)>>(uint(j)%32)) ^ dp
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	dr = *(*int32)(unsafe.Add(a, uint32((dq^bE)&n<<(uint(l)%32))+uint32(_consts[148])))
	bF = int32(uint32(bE)>>(uint(j)%32)) ^ dr
	bG = 7
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(i+bG))))
	dt = *(*int32)(unsafe.Add(a, uint32((ds^bF)&n<<(uint(l)%32))+uint32(_consts[148])))
	bH = int32(uint32(bF)>>(uint(j)%32)) ^ dt
	bI = i + j
	ag = by - j
	if uint32(bG) < uint32(ag) {
		i = bI
		by = ag
		af = bH
		goto ah
	}
	o = bI
	p = ag
	S = bH
	goto T
H:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	V = b0
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = 33
	goto J
F:
	dJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dK
	aC = 8
	goto G
C:
	G = l1 + 8
	if l0 == 0 {
		goto ai
	}
	bL = Fn27692(m, l0)
	a = m.M
	if G == 0 {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = dM
aj:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bM
o:
	e = -1
	goto a
ai:
	if G == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 18
	bM = 0
	goto aj
x:
	ar = l1 + 8
	if ar != 0 {
		goto ak
	}
al:
	e = -1
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = 18
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = aG
	e = y
	goto a
y:
	aG = Fn27725(m, l0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto d
	}
	if 0 <= aG {
		goto am
	}
	goto z
A:
	if H == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 18
	bU = 0
	goto B
}
func Fn27833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, aY, aZ, c, ab, a0, a1, ac, a2, a3, ad, a4, a5, ae, a6 int32
	var a7, af, a8, ag, a9, ah, ai, ba, bb, bc, aj, bd, be, bf, bg, bh int32
	var bi, bj, bk, ak, l, bl, bm, e, y, bn, z, A, al, bo, am, an int32
	var ao, B, C, bp, D, ap, E, F, aq, bq, p, G, ar, as, n, f int32
	var g, o, br, bs, h, H, bt, I, J, at, bu, au, av, aw, K, L int32
	var bv, N, ax, O, P, ay, bw, i, bx, az, aA, Q, R, aB, aC, q int32
	var S, aD, T, by, aE, bz, j, bA, aF, aG, U, aH, aI, V, aJ, aK int32
	var aL, W, aM, d, k, r, aN, aO, aP, X, aQ, aR, Y, s, aS, Z int32
	var t, u, aa, aT, aU, aV, aW, bB, bC, bD, bE, bF, bG, v int32
	var bH, bI, w, x int64
	_, _, _, _, _ = bd, bi, bl, br, bx
	aX = m.G0
	b = aX - 208
	m.G0 = b
	switch l0 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 5
	v = 0
c:
	m.G0 = b + 208
	return v
e:
	*(*int32)(unsafe.Add(a, _consts[63])) = 51
	v = 0
	goto c
l:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	bF = Fn27984(m, l2, l3, 8953836, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto f
	}
	if uint32(bF) < uint32(l3) {
		v = l2
		goto c
	}
	goto e
m:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	c = 8
	ab = aY | aZ<<(uint(c)%32)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ac = a0 | a1<<(uint(c)%32)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ad = a2 | a3<<(uint(c)%32)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ae = a4 | a5<<(uint(c)%32)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	af = a6 | a7<<(uint(c)%32)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ag = l1 + c
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = a8 | a9<<(uint(c)%32)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	if bH|(bI^4294901760) != 0 {
		goto n
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = bh
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bf
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	bi = Fn27984(m, b+96, 100, 8953818, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
o:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bk == 0 {
		goto d
	}
	ak = 2
	l = b + 96
	bl = 9208868
	bm = m.G0
	e = bm - 32
	w = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	y = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if y == 0 {
		goto p
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if bn != 0 {
		goto q
	}
	F = 0
r:
	aq = F + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l+F))))
	if bq == y {
		F = aq
		goto r
	}
	p = aq - 1
g:
	if p <= 3 {
		goto s
	}
	G = p
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if ar == 0 {
		goto u
	}
	as = ar
	n = 2
	f = G
	g = 0
v:
	if as&255 == 58 {
		goto w
	}
	Q = f
	R = g
x:
	aB = n + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+96+n))))
	if aC != 0 {
		as = aC
		n = aB
		f = Q
		g = R
		goto v
	}
	q = Q
	S = R
	aD = aB
y:
	if q < 4 {
		goto d
	}
	T = b + 96 + S
	by = 14906
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(by)
	aE = aD - (q + S)
	if aE == 0 {
		goto d
	}
	base.MemoryCopy(m, T+2, T+q, aE)
d:
	bz = Fn28022(m, b+96)
	a = m.M
	if uint32(l3) <= uint32(bz) {
		goto e
	}
	j = b + 96
	if (j^l2)&3 != 0 {
		goto z
	}
	if j&3 == 0 {
		d = j
		k = l2
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aF)
	if aF == 0 {
		goto a
	}
	aG = l2 + 1
	U = b + 97
	if U&3 == 0 {
		goto A
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	if aH == 0 {
		goto a
	}
	aI = l2 + 2
	V = b + 98
	if V&3 == 0 {
		goto B
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	if aJ == 0 {
		goto a
	}
	aK = 3
	aL = l2 + aK
	W = b + 99
	if W&aK == 0 {
		goto C
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aM)
	if aM == 0 {
		goto a
	}
	d = b + 100
	k = l2 + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = -2139062144
	if (16843008-r|r)&aN != aN {
		Z = d
		t = r
		u = k
		goto h
	}
	aO = d
	aP = r
	X = k
D:
	*(*int32)(unsafe.Add(a, uint32(X))) = aP
	aQ = 4
	aR = X + aQ
	Y = aO + aQ
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	aS = -2139062144
	if (16843008-s|s)&aS == aS {
		aO = Y
		aP = s
		X = aR
		goto D
	}
	Z = Y
	t = s
	u = aR
h:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto a
	}
	aa = Z + 1
	aT = u
E:
	aU = 1
	aV = aT + aU
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(aW)
	if aW != 0 {
		aa = aa + aU
		aT = aV
		goto E
	}
a:
	v = l2
	goto c
n:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ah
	aj = 8
	*(*int32)(unsafe.Add(a, uint32(b+88))) = bc | ai<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(b+92))) = ba | bb<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	bd = Fn27984(m, b+96, 100, 8422228, b - -64)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto o
	}
f:
	return 0
p:
	p = 0
	goto g
q:
	z = 9208869
	A = y
F:
	al = e + int32(uint32(A)>>3)&28
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(bo) | int64(am<<(uint(A)%32)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if an != 0 {
		z = z + am
		A = an
		goto F
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ao == 0 {
		E = l
		goto i
	}
	B = l
	C = ao
G:
	bp = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(C)>>3)&28)))
	if int32(uint32(bp)>>(uint(C)%32))&1 == 0 {
		E = B
		goto i
	}
	D = B + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ap != 0 {
		B = D
		C = ap
		goto G
	}
	E = D
i:
	p = E - l
	goto g
s:
	G = ak
	goto t
u:
	q = G
	S = 0
	aD = ak
	goto y
w:
	o = n + b + 95
	br = 9208868
	bs = m.G0
	h = bs - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	H = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if H == 0 {
		goto H
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if bt != 0 {
		goto I
	}
	P = 0
J:
	ay = P + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o+P))))
	if bw == H {
		P = ay
		goto J
	}
	i = ay - 1
j:
	bx = base.B2i32(f+base.B2i32(g == 0) < i)
	if f+base.B2i32(g == 0) < i {
		goto K
	}
	az = g
L:
	if f+base.B2i32(g == 0) < i {
		goto M
	}
	aA = f
N:
	Q = aA
	R = az
	goto x
H:
	i = 0
	goto j
I:
	I = 9208869
	J = H
O:
	at = h + int32(uint32(J)>>3)&28
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = int32(int64(bu) | int64(au<<(uint(J)%32)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if av != 0 {
		I = I + au
		J = av
		goto O
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 0 {
		O = o
		goto k
	}
	K = o
	L = aw
P:
	bv = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(L)>>3)&28)))
	if int32(uint32(bv)>>(uint(L)%32))&1 == 0 {
		O = K
		goto k
	}
	N = K + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ax != 0 {
		K = N
		L = ax
		goto P
	}
	O = N
k:
	i = O - o
	goto j
K:
	az = n - 1
	goto L
M:
	aA = i
	goto N
z:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Z = j
	t = bA
	u = l2
	goto h
A:
	d = U
	k = aG
	goto b
B:
	d = V
	k = aI
	goto b
C:
	d = W
	k = aL
	goto b
}
func Fn27998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var S, ap, a, z, q, aq, T, ar, U, A, V, as, at, W, j, c int32
	var X, Y, r, g, B, Z, au, C, aa, h, av, aw, ax, ab, ac, ay int32
	var ad, s, D, ae, E, k, t, u, F, G, v, H, I, az, af, f int32
	var d, e, i, w, ag, ah, ai, aj, J, K, x, ak, al, L, aA, aB int32
	var N, am, aC, O, l, P, Q, y, an, ao, n, o, p, R int32
	_ = ay
	S = 0
	ap = m.G0
	a = ap - 208
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1
	z = l1 * l2
	if z == S {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	q = a + 16
h:
	aq = *(*int32)(unsafe.Add(b, uint32(q)))
	T = q + 4
	ar = *(*int32)(unsafe.Add(b, uint32(T)))
	U = aq + l2 + ar
	*(*int32)(unsafe.Add(b, uint32(q+8))) = U
	if uint32(U) < uint32(z) {
		q = T
		goto h
	}
	A = z - l2
	if A <= 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(b, uint32(a)+12))
	at = *(*int32)(unsafe.Add(b, uint32(a)+8))
	W = 1
	j = l0
	c = W
	X = at
	Y = as
	r = S
	g = W
	B = A
j:
	Z = 3
	if g&Z == Z {
		goto k
	}
	h = c - 1
	av = *(*int32)(unsafe.Add(b, uint32(a+16+h<<2)))
	if uint32(B) <= uint32(av) {
		goto l
	}
	Fn27999(m, j, l2, l3, c, a+16)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	if c == 1 {
		goto n
	}
	ay = base.B2i32(31 < uint32(h))
	if 31 < uint32(h) {
		goto o
	}
	ad = Y
p:
	if 31 < uint32(h) {
		goto q
	}
	s = h
r:
	if 31 < uint32(h) {
		goto s
	}
	D = g
t:
	ae = int32(int64(ad<<(uint(s)%32)) | int64(int32(uint32(D)>>(uint(32-s)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ae
	E = D << (uint(s) % 32)
	k = ae
	t = 1
e:
	u = E | 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = u
	F = j + l2
	if uint32(F) < uint32(l0+A) {
		j = F
		c = t
		X = u
		Y = k
		r = k
		g = u
		B = B - l2
		goto j
	}
	G = F
	v = t
	H = u
	I = k
u:
	Fn28000(m, G, l2, l3, a+8, v, 0, a+16)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if v != 1 {
		goto f
	}
	if H != 1 {
		goto f
	}
	if I == 0 {
		goto d
	}
f:
	af = 0 - l2
	f = v
	d = H
	e = I
	i = G + af
b:
	if f <= 1 {
		goto v
	}
	aj = int32(uint32(d) >> 30)
	J = 2
	K = aj | e<<(uint(J)%32)
	x = 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32(K) >> (uint(x) % 32))
	ak = d<<(uint(x)%32)&2147483646 | aj<<31 ^ 3
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ak
	al = a + 16
	L = f - J
	aA = *(*int32)(unsafe.Add(b, uint32(al+L<<(uint(J)%32))))
	Fn28000(m, i-aA, l2, l3, a+8, f-x, x, al)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = K
	N = 1
	am = ak<<(uint(N)%32) | N
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = am
	Fn28000(m, i, l2, l3, a+8, L, N, a+16)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = L
	o = am
	p = K
w:
	R = i + af
	if n != 1 {
		f = n
		d = o
		e = p
		i = R
		goto b
	}
	if o != 1 {
		f = n
		d = o
		e = p
		i = R
		goto b
	}
	if p != 0 {
		f = n
		d = o
		e = p
		i = R
		goto b
	}
d:
	m.G0 = a + 208
	return
i:
	V = 1
	G = l0
	v = V
	H = V
	I = 0
	goto u
k:
	Fn27999(m, j, l2, l3, c, a+16)
	b = m.M
	au = m.ExcPending
	if au == 0 {
		C = 2
		aa = int32(uint32(r) >> (uint(C) % 32))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = aa
		E = r<<30 | int32(uint32(g)>>(uint(C)%32))
		k = aa
		t = c + C
		goto e
	}
a:
	return
l:
	Fn28000(m, j, l2, l3, a+8, c, 0, a+16)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
n:
	ab = 1
	ac = r<<(uint(ab)%32) | int32(uint32(g)>>31)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = ac
	E = g << (uint(ab) % 32)
	k = ac
	t = 0
	goto e
o:
	ad = X
	goto p
q:
	s = c - 33
	goto r
s:
	D = 0
	goto t
c:
	an = int32(uint32(y) >> (uint(l) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = an
	ao = int32(int64(y<<(uint(32-l)%32)) | int64(int32(uint32(P)>>(uint(l)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ao
	n = f + Q
	o = ao
	p = an
	goto w
g:
	l = O - 32
	P = e
	Q = O
	y = 0
	goto c
v:
	w = base.I32_ctz(d - 1)
	if w == 0 {
		goto x
	}
	ai = 32
	if uint32(ai) <= uint32(w) {
		O = ai
		goto g
	}
	l = w
	P = d
	Q = w
	y = e
	goto c
x:
	ag = base.I32_ctz(e)
	if ag == 0 {
		ah = 0
		l = ah
		P = d
		Q = ah
		y = e
		goto c
	}
	O = ag + 32
	goto g
}
