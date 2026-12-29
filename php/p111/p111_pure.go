//go:build !arm64 && !amd64

package p111

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p110"
	"unsafe"
)

func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, aR, b, h, P, aS, y, aT, aU, Q, aV, aW, d, z, R, S int32
	var aX, T, aY, aZ, f, A, U, V, a0, W, a1, a2, e, B, X, Y int32
	var a3, Z, a4, a5, g, C, D, E, aa, ab, a6, ac, a7, a8, i, F int32
	var ad, ae, a9, af, ba, bb, j, k, l, ag, ah, ai, aj, bc, n, o int32
	var p, q, r, c, bd, G, be, s, bf, bg, H, ak, al, bh, bi, bj int32
	var I, bk, J, bl, t, bm, bn, bo, am, w, an, ao, ap, bp, x, aq int32
	var ar, as, bq, br, at, bs int32
	var au, av, aw, K, L, ax, ay, az, aA, aB, N, aC, aD, aE, u, bt int64
	var bu, aF, bv, O, bw, bx, aG, aH, aI, aJ, aK, aL, aM, by, aN, aO int64
	var aP, bz, bA, bB, bC, bD, bE, aQ int64
	_, _ = bf, bm
	v = 0
	aR = m.G0
	b = aR - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-7) <= 4294967289 {
		goto k
	}
	y = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 4 {
		goto l
	}
	Q = 1
	aV = Fn9553(m, y, b+28, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto e
	}
	j = y
	k = v
	l = Q
c:
	ag = 9
	ah = j
	ai = k
	aj = l
m:
	Fn9530(m, ag, aj, 0, ai, ah)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
b:
	c = Fn324(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if l2 != 0 {
		goto n
	}
	I = Fn122(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	J = b + 32
	bl = m.G0
	t = bl - 16
	m.G0 = t
	if J != 0 {
		goto o
	}
p:
	m.G0 = t + 16
	bz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Fn347(m, c, bz)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	am = I
q:
	bA = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bA
	if o == 0 {
		goto r
	}
s:
	if p == 0 {
		goto t
	}
u:
	if n == 0 {
		goto v
	}
w:
	if q == 0 {
		goto x
	}
y:
	if r == 0 {
		goto z
	}
A:
	Fn343(m, c, am)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = b + 32
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if uint64(aQ-2147483648) <= 18446744069414584319 {
		goto B
	}
	if x != 0 {
		goto C
	}
D:
	ar = base.I32_wrap_i64(aQ)
E:
	as = ar
F:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn325(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto d
H:
	n = g
	o = f
	p = e
	q = i
	r = 0
	goto b
k:
	P = 1
	Fn9529(m, P, 6)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		ag = P
		ah = v
		ai = v
		aj = v
		goto m
	}
a:
	return
e:
	d = 1
	if h == d {
		n = d
		o = d
		p = d
		q = d
		r = d
		goto b
	}
	z = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R != 4 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	f = 0
f:
	if uint32(h) < 3 {
		goto J
	}
	A = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U != 4 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	e = 0
g:
	if h == 3 {
		goto L
	}
	B = l0 + 96
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if X != 4 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	g = 0
h:
	if 5 <= uint32(h) {
		goto N
	}
	C = g
	D = e
i:
	n = C
	o = f
	p = D
	q = d
	r = 1
	goto b
l:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	goto e
O:
	T = 2
	aY = Fn9553(m, z, b+24, T)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		j = z
		k = S
		l = T
		goto c
	}
	f = 0
	goto f
I:
	S = 1
	if R != S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = 1
	goto f
N:
	E = l0 + 112
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aa != 4 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	i = 0
j:
	if h != 6 {
		n = g
		o = f
		p = e
		q = i
		r = 1
		goto b
	}
	F = l0 + 128
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ad != 4 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	n = g
	o = f
	p = e
	q = i
	r = 0
	goto b
J:
	C = d
	D = d
	goto i
R:
	W = 3
	a1 = Fn9553(m, A, b+20, W)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		j = A
		k = V
		l = W
		goto c
	}
	e = 0
	goto g
K:
	V = 1
	if U != V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = 1
	goto g
L:
	C = d
	D = e
	goto i
S:
	Z = 4
	a4 = Fn9553(m, B, b+16, Z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		j = B
		k = Y
		l = Z
		goto c
	}
	g = 0
	goto h
M:
	Y = 1
	if X != Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = 1
	goto h
T:
	ac = 5
	a7 = Fn9553(m, E, b+12, ac)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		j = E
		k = ab
		l = ac
		goto c
	}
	i = 0
	goto j
P:
	ab = 1
	if aa != ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = 1
	goto j
U:
	af = 6
	ba = Fn9553(m, F, b+8, af)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto H
	}
	j = F
	k = ae
	l = af
	goto c
Q:
	ae = 1
	if ad != ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = g
	o = f
	p = e
	q = i
	r = 1
	goto b
n:
	G = b + 32
	be = m.G0
	s = be - 16
	m.G0 = s
	if G != 0 {
		goto V
	}
W:
	m.G0 = s + 16
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	L = 86400
	ax = base.I64_div_s(K, L)
	ay = K - ax*L
	az = ay >> 63
	aA = az&L + ay
	ak = base.I32_wrap_i64(aA)
	al = 60
	bh = base.I32_rem_u_s(ak, al)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(bh)
	bi = base.I32_div_u_s(ak, int32(3600))
	aB = base.I64_extend_i32_u(bi)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	bj = base.I32_div_s(base.I32_wrap_i64(aB*4294963696+aA), al)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(bj)
	N = ax + az
	aC = N + 719468
	if N < -719468 {
		goto X
	}
	aD = aC
Y:
	aE = base.I64_div_s(aD, int64(146097))
	u = aE*-146097 + aC
	bt = base.I64_div_u_s(u, int64(36524))
	bu = base.I64_div_u_s(u, int64(146096))
	aF = 1460
	bv = base.I64_div_u_s(u, aF)
	O = u + bt - (bu + bv)
	bw = base.I64_div_u_s(O, aF)
	bx = base.I64_div_u_s(O, int64(36500))
	aG = base.I64_div_u_s(O, int64(365))
	aH = u - bw + bx + aG*-365
	aI = aH*5 + 2
	if uint64(aI) < 1530 {
		goto Z
	}
	aJ = -9
aa:
	aK = 153
	aL = base.I64_div_u_s(aI, aK)
	aM = aJ + aL
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	by = base.I64_div_u_s(aL*aK+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH - by + 1
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(base.B2i32(aM < 3)) + (aG + aE*400)
	am = 0
	goto q
V:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	bf = Fn27780(m, 0, 1000, s+8)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(s)+8))
	av = 1000000000
	aw = base.I64_div_u_s(au, av)
	*(*int64)(unsafe.Add(a, uint32(G))) = aw
	bg = base.I32_div_u_s(base.I32_wrap_i64(au-aw*av), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(bg)
	goto W
X:
	aD = N + 573372
	goto Y
Z:
	aJ = 3
	goto aa
o:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	bm = Fn27780(m, 0, 1000, t+8)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(t)+8))
	aO = 1000000000
	aP = base.I64_div_u_s(aN, aO)
	*(*int64)(unsafe.Add(a, uint32(J))) = aP
	bn = base.I32_div_u_s(base.I32_wrap_i64(aN-aP*aO), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(bn)
	goto p
r:
	bB = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bB
	goto s
t:
	bC = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bC
	goto u
v:
	bD = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bD
	goto w
x:
	bE = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE
	goto y
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(w) < 70 {
		goto ab
	}
	if 100 < uint32(w) {
		ap = w
		goto ac
	}
	an = 1900
ad:
	ao = w + an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = ao
ac:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(ap)
	goto A
ab:
	an = 2000
	goto ad
B:
	aq = 0
	if x == aq {
		ar = aq
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	as = 0
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto D
G:
	at = 0
	Fn8929(m, at, 2, 8609047, at)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn190(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, w, b, g, x, h, y, z, n, A, B, i, C, D, o, E int32
	var F, j, G, H, p, I, J, k, K, L, q, N, O, e, f, r int32
	var s, t, u, P, Q, l, R, v, c, S, T, U, V int32
	var W, X, Y, Z int64
	d = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-5) <= 4294967292 {
		goto e
	}
	h = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto f
	}
	n = 1
	A = Fn9553(m, h, b+12, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = h
		f = n
		goto c
	}
g:
	i = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto h
	}
	o = 2
	E = Fn9553(m, i, b+8, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = i
		f = o
		goto c
	}
i:
	if g == 2 {
		goto b
	}
	j = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G == 4 {
		goto j
	}
	p = 3
	I = Fn9553(m, j, b+4, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = j
		f = p
		goto c
	}
k:
	if g != 4 {
		goto b
	}
	k = l0 + 96
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if K == 4 {
		goto l
	}
	q = 4
	N = Fn9553(m, k, b, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	e = k
	f = q
c:
	r = e
	s = f
	t = 9
m:
	u = 0
	Fn9530(m, t, s, u, u, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
n:
	m.G0 = b + 16
	return
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = Fn88(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = l - 8
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == 0 {
		goto o
	}
	W = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = W
	X = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	Y = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Y
	Z = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	Fn343(m, c, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn346(m, V)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto n
e:
	Fn9529(m, 2, 4)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		r = d
		s = d
		t = 1
		goto m
	}
a:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn151(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, g, ak, B, j, al, am, k, an, ao, l, ap, C, aq, ar, as int32
	var D, at, n, o, E, F, G, h, p, au, H, I, av, aw, ax, ay int32
	var az, q, aA, r, e, J, aB, aC, aD, s, aE, aF, aG, aH, K, aI int32
	var aJ, L, N, O, aK, aL, aM, aN, c, t, P, f, aO, Q, aP, aQ int32
	var aR, R, u, S, v, T, aS, U, V, W, aT, X, aU, aV, Y, w int32
	var aW, aX, aY, aZ, a0, a1, x, a2, a3, Z, a4, aa, a5, a6, a7, a8 int32
	var y, a9, b, ab, ac, ba, bb, bc, ad, bd, z, A, ae, af, ag, i int32
	var ah, ai, d int32
	aj = m.G0
	g = aj - 16
	m.G0 = g
	Fn895(m, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l1 < 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) <= uint32(l1) {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = aA
n:
	e = l1 + r
	if e != 0 {
		goto o
	}
	J = Fn893(m, 1, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	c = J
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = P + e
	switch l2 - 1 {
	case 0:
		goto q
	case 1, 2, 3:
		goto r
	case 4:
		b = c
		goto c
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	default:
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R+(u+(e^-1)) != 0 {
		goto v
	}
w:
	switch l2 - 3 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		b = c
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 1
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == ba {
		i = ac
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = bb + bc
	if ad == 0 {
		i = ac
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = bd
	A = ad - 1
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	af = base.B2i32(ae == 0)
	if ae != 0 {
		i = af
		goto g
	}
	ag = 1
	if A != 0 {
		z = z + ag
		A = A - ag
		goto A
	}
	i = af
g:
	if i == 0 {
		d = ab
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ai
	d = ab
b:
	m.G0 = g + 16
	return d
a:
	return 0
o:
	L = 0
	if L < l1 {
		goto B
	}
	N = L
C:
	O = Fn893(m, r, N)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	if e != 0 {
		goto D
	}
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = aN
	goto p
m:
	if l1 == q {
		goto F
	}
	if uint32(l1) <= uint32(q) {
		d = l1
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn893(m, aD, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = aG + aH
	if K == 0 {
		d = l1
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, aI, aJ, K)
	d = l1
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(0-l1) <= uint32(B) {
		r = B
		goto n
	}
	switch l2 - 1 {
	case 0, 1, 2, 3, 4:
		goto G
	default:
	case 6:
		goto H
	case 7:
		goto I
	}
i:
	C = 1
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == aq {
		h = C
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = ar + as
	if D == 0 {
		h = C
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = at
	o = D - 1
J:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = base.B2i32(E == 0)
	if E != 0 {
		h = F
		goto h
	}
	G = 1
	if o != 0 {
		n = n + G
		o = o - G
		goto J
	}
	h = F
h:
	if h != 0 {
		goto K
	}
	H = 0
	I = Fn893(m, 1-l1, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	aw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = az
	d = H
	goto b
H:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap + 1
	d = 0
	goto b
I:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am != 1 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an + 1
	d = 0
	goto b
G:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = al + 1
	d = 0
	goto b
K:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = au + 1
	d = 0
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC + 1
	d = l1
	goto b
B:
	N = l1
	goto C
D:
	aL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, aL, aM, e)
	goto E
j:
	Fn895(m, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	b = y
	goto c
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = Fn893(m, a0, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+e-Z))) = uint8(Z)
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = Fn889(m, a4, x)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = a7
	Fn895(m, g+12)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	y = aa
	goto j
k:
	w = Fn893(m, Y+1, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aZ
	y = w
	goto j
d:
	if e != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = aV
	goto k
s:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 < aR {
		goto d
	}
	goto e
t:
	if t != 1 {
		b = c
		goto c
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if aQ <= 0 {
		goto e
	}
	goto d
u:
	if t != 0 {
		b = c
		goto c
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 < aP {
		goto d
	}
	goto e
r:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 5 < Q {
		goto d
	}
	if Q != 5 {
		b = c
		goto c
	}
	goto e
q:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 4 < aO {
		goto d
	}
	b = c
	goto c
v:
	S = e + 1
	v = P + S
	T = S - R - u
L:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS != 0 {
		goto d
	}
	U = 1
	V = T + U
	if V != 0 {
		v = v + U
		T = V
		goto L
	}
	goto w
z:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if e == 0 {
		Y = u
		goto k
	}
	X = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f-X))))
	if aU&129 == X {
		b = c
		goto c
	}
	goto f
x:
	if e == 0 {
		b = c
		goto c
	}
	W = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f-W))))
	if aT&W == 0 {
		b = c
		goto c
	}
	goto f
	goto f
}
func Fn1404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, g, aR, ae, aS, l, aT, n, e, aU, aV, o, aW, af, aX, x int32
	var y, ag, ah, ai, p, aj, q, ak, aY, z, aZ, a0, a1, A, al, am int32
	var a2, a3, a4, an, ao, a5, a6, a7, b, d, ap, B, aq, ar, as, C int32
	var a8, a9, ba, at, bb, bc, c, D, bd, be, E, bf, au, r, F, bg int32
	var bh, av, G, H, bi, bj, aw, ax, I, ay, i, J, bk, bl, K, bm int32
	var az, s, L, bn, bo, aA, N, O, bp, bq, aB, aC, P, aD, t, br int32
	var aE, Q, aF, R, aG, bs, j, S, bt, bu, T, bv, aH, u, U, bw int32
	var bx, aI, V, W, by, bz, aJ, aK, X, aL, bA, bB, bC, v, bD, bE int32
	var bF, aM, bG, aN, k, bH, bI, bJ, bK, Y, bL, bM, Z, f, aa, w int32
	var aO, bN, bO, bP, bQ, bR, ab, bS, bT, ac, bU, bV, bW, h, ad, bX int32
	var aP, bY, bZ int32
	_ = bb
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aR != 1 {
		goto u
	}
	n = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU == 8 {
		goto v
	}
	z = e
w:
	if z == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9530(m, 3, 1, a0+16, 0, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = g + 32
	return
u:
	ae = 1
	Fn9529(m, ae, ae)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = 0
	Fn9530(m, 1, l, l, l, l)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		goto b
	}
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = A - 16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(an-16)))
	if ao == 0 {
		goto z
	}
	b = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(14 < uint32(ap))|int32(base.Ui32(int32(10855))>>(uint(ap)%32)))&1 == 0 {
		goto A
	}
	B = A - 12
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if aq != 0 {
		goto B
	}
C:
	as = 9909848
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	a8 = Fn1396(m, d, b, C, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ba != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if at == 0 {
		goto c
	}
	bb = Fn12505(m, b, at)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if c == 0 {
		goto c
	}
	D = Fn1505(m, b)
	a = m.M
	if D != 0 {
		goto F
	}
G:
	E = 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bf != E {
		I = E
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if au == 0 {
		I = E
		goto i
	}
	r = au
H:
	F = Fn1505(m, r)
	a = m.M
	if F == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bg != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bh + 1
j:
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if av != 0 {
		goto I
	}
J:
	ax = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ax != 0 {
		r = ax
		goto H
	}
	I = 1
i:
	ay = I
K:
	if ay == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto c
	}
	J = Fn1505(m, i)
	a = m.M
	if J != 0 {
		goto L
	}
M:
	K = 1
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bm != K {
		P = K
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if az == 0 {
		P = K
		goto k
	}
	s = az
N:
	L = Fn1505(m, s)
	a = m.M
	if L == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bn != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo + 1
l:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aA != 0 {
		goto O
	}
P:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aC != 0 {
		s = aC
		goto N
	}
	P = 1
k:
	aD = P
Q:
	if aD == 0 {
		goto c
	}
	t = i
R:
	br = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if br == 1 {
		goto S
	}
T:
	Q = t
U:
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aF != 0 {
		j = aF
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if R == b {
		goto c
	}
	if R != 0 {
		Q = R
		goto U
	}
	aG = 0
	Fn11878(m, aG, 9225340, aG)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bA != 0 {
		goto V
	}
W:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bC - 2 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	case 9:
		goto Z
	case 12:
		goto aa
	}
n:
	ac = Fn12514(m, d, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if ac == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1551(m, bV, ac)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	h = ac
d:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aP = bX + 1
	if aP == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aP
o:
	Fn1511(m, h, l1, al)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
v:
	if e == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if o == e {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aW&1 != 0 {
		goto ab
	}
	ai = o
ac:
	p = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(p == e)
	if p == e {
		q = aj
		goto g
	}
	if p != 0 {
		ai = p
		goto ac
	}
	q = aj
g:
	ak = q
ad:
	if ak != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aY
	goto w
ab:
	af = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if af == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+288))
	x = aX
	y = af - 1
af:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	ah = base.B2i32(ag == e)
	if ag == e {
		q = ah
		goto g
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto af
	}
	q = ah
	goto g
ae:
	ak = 0
	goto ad
x:
	Fn9530(m, 9, 1, 0, 18, n)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	Fn11878(m, 0, 9036108, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a6
	Fn11878(m, 0, 9036108, g+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar != 0 {
		as = ar
		goto D
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bd == 0 {
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
		be = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = be + 1
		goto G
	}
	ay = 0
	goto K
I:
	G = av
ag:
	H = Fn1505(m, G)
	a = m.M
	if H == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bi != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj + 1
p:
	aw = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aw != 0 {
		G = aw
		goto ag
	}
	goto J
L:
	bk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bk == 0 {
		*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
		bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl + 1
		goto M
	}
	aD = 0
	goto Q
O:
	N = aA
ah:
	O = Fn1505(m, N)
	a = m.M
	if O == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bp != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq + 1
q:
	aB = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aB != 0 {
		N = aB
		goto ah
	}
	goto P
m:
	S = Fn1505(m, j)
	a = m.M
	if S != 0 {
		goto ai
	}
aj:
	T = 1
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bv != T {
		X = T
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if aH == 0 {
		X = T
		goto r
	}
	u = aH
ak:
	U = Fn1505(m, u)
	a = m.M
	if U == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bw != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aI != 0 {
		goto al
	}
am:
	aK = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aK != 0 {
		u = aK
		goto ak
	}
	X = 1
r:
	aL = X
an:
	if aL != 0 {
		t = j
		goto R
	}
	goto c
S:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aE != 0 {
		j = aE
		goto m
	}
	goto T
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bt == 0 {
		*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
		bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu + 1
		goto aj
	}
	aL = 0
	goto an
al:
	V = aI
ao:
	W = Fn1505(m, V)
	a = m.M
	if W == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if by != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bz + 1
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aJ != 0 {
		V = aJ
		goto ao
	}
	goto am
V:
	Fn12516(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto W
f:
	Fn1206(m, 11, C)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	if bQ != 0 {
		goto ap
	}
	ab = Fn12514(m, d, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if ab == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bT)+44)) = ab
	h = ab
	goto d
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto aq
	}
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1552(m, bN, f, Z)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	h = f
	goto d
X:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aM != 0 {
		goto as
	}
	aN = 0
at:
	k = Fn12550(m, d, bF, aN)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	if b == k {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bI == 16 {
		goto h
	}
	Fn12516(m, k)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn401(m, k)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
h:
	Y = Fn12514(m, d, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if Y == 0 {
		goto f
	}
	Fn1359(m, Y)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	h = Y
	goto d
Y:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bD != 3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bE != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(v)+24)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
		h = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	h = b
	goto d
as:
	bG = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = bG
	goto at
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = f
av:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aa
	w = f
aw:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = d
	if w == Z {
		goto ax
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aO != 0 {
		w = aO
		goto aw
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto ar
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	goto av
ap:
	Fn1205(m, 3, 8811155, C)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, H, I, w, j, n, h, as, at, o, J, x, au, y, av int32
	var aw, K, ax, L, p, N, O, z, ay, az, aA, P, aB, Q, R, aC int32
	var A, aD, S, B, T, q, U, V, aE, W, X, r, Y, s, aF, aG int32
	var aH, Z, aI, aa, ab, ac, t, aJ, aK, aL, aM, ad, aN, ae, d, u int32
	var af, C, aO, aP, ag, aQ, aR, aS, v, ah, D, aT, E, aU, aV, ai int32
	var aW, aj, ak, al, aX, aY, F, G, aZ, k, c, e, a0, a1, a2, l int32
	var a3, a4, i, a5, am, an, ao, ap, a6, a7, a8, f, g, aq int32
	_, _, _, _, _ = av, az, aG, aK, aU
	ar = m.G0
	b = ar - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != 0 {
		goto e
	}
	aq = 1
f:
	m.G0 = b + 48
	return aq
e:
	w = H + 16
	j = 0
	n = w
	h = w
g:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1+as))))
	if at != 0 {
		goto h
	}
	d = j
	u = n
i:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if af == 0 {
		goto j
	}
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn11805(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	f = aS
	g = 6
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	aq = base.B2i32(af == 0)
	goto f
m:
	v = C - u
	if d != 0 {
		goto n
	}
	E = v
o:
	aU = Fn11745(m, b+8, E, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	ak = E
	al = aW
p:
	if v != 0 {
		goto q
	}
r:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = ak
	Fn11805(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	f = a8
	g = 262
	goto b
h:
	o = h - n
	if j != 0 {
		goto t
	}
	y = o
u:
	av = Fn11745(m, b+8, y, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = K
	p = y
	N = ax
v:
	if o != 0 {
		goto w
	}
x:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = p
	z = p + 2
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ay) <= uint32(z) {
		goto y
	}
	Q = O
	R = p
z:
	aC = 8998
	*(*uint16)(unsafe.Add(a, uint32(R+Q)+16)) = uint16(aC)
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(S)
	B = b + 16
	T = S
	q = aD
A:
	U = 10
	V = base.I32_div_u_s(q, U)
	aE = q - V*U | 48
	*(*uint8)(unsafe.Add(a, uint32(B+30))) = uint8(aE)
	W = 1
	X = B - W
	r = T + W
	if 9 < uint32(q) {
		B = X
		T = r
		q = V
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = Y + r
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aF) <= uint32(s) {
		goto B
	}
	aa = Y
	ab = A
C:
	if r != 0 {
		goto D
	}
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = s
	t = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aJ) <= uint32(t) {
		goto F
	}
	ad = ac
G:
	aN = 59
	*(*uint8)(unsafe.Add(a, uint32(ad+t+15))) = uint8(aN)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = t
	d = ae
	u = h + 1
	goto i
t:
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = J + o
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(x) < uint32(au) {
		L = j
		p = x
		N = J
		goto v
	}
	y = x
	goto u
a:
	return 0
w:
	base.MemoryCopy(m, L+N+16, n, o)
	goto x
y:
	az = Fn11745(m, b+8, z, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = aB
	goto z
B:
	aG = Fn11745(m, b+8, s, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aI
	ab = Z
	goto C
D:
	base.MemoryCopy(m, aa+ab+16, X+31, r)
	goto E
F:
	aK = Fn11745(m, b+8, t, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = aM
	goto G
j:
	C = h + 1
	if uint32(w+I) <= uint32(C) {
		goto m
	}
	j = d
	n = u
	h = C
	goto g
k:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto l
n:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = ah + v
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(D) < uint32(aT) {
		aj = d
		ak = D
		al = ah
		goto p
	}
	E = D
	goto o
q:
	base.MemoryCopy(m, aj+al+16, u, v)
	goto r
s:
	G = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*uint8)(unsafe.Add(a, uint32(F+aZ)+16)) = uint8(G)
	k = 262
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == G {
		f = G
		g = k
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a0) <= uint32(e) {
		goto H
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a1&64 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2 != 1 {
		goto d
	}
	l = Fn9495(m, c, 1, e, 24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a4 & -513
	f = l
	g = k
	goto b
H:
	f = c
	g = k
	goto b
d:
	i = Fn9490(m, e&-8+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(am) {
		goto I
	}
	an = am
J:
	ao = an + 1
	if ao != 0 {
		goto K
	}
L:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a6&64 != 0 {
		f = i
		g = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 - 1
	f = i
	g = k
	goto b
I:
	an = e
	goto J
K:
	ap = 16
	base.MemoryCopy(m, i+ap, c+ap, ao)
	goto L
}
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, s, O, P, Q, R, S, T, U, V, W, t, e, X, Y int32
	var u, Z, aa, v, c, ab, w, ac, x, ad, ae, y, af, ag, o, ah int32
	var ai, g, aj, ak, al, z, am, A, an, ao, ap, aq, ar, as, at, au int32
	var av, j, aw, ax, ay, az, B, aA, h, aB, aC, aD, aE, f, p, aF int32
	var aG, aH, aI, k, aJ, aK, aL, aM, aN, C, aO, D, aP, E, aQ, F int32
	var d, G, H, aR, aS, q, I, aT, aU, J, K, aV, aW, i, aX, l int32
	var aY, aZ, a0, a1, a2, L, a3, a4, r, a5, a6, a7, n, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh int32
	_, _, _, _ = a6, a8, bb, bg
	N = m.G0
	b = N - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == 10 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 108
	U = Fn9565(m, s, 8632053, b - -64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t = 0
	e = Fn9269(m, W, 8992232, 8, t, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 25493472 {
		goto n
	}
	v = 0
	if base.B2i32(l5 == v)&base.B2i32(l2 != 10) == v {
		goto o
	}
	h = 0
	aB = Fn9143(m, e, h, h, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		f = h
		goto c
	}
	aD = Fn9143(m, e, -2147483648, b+84, 8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto d
	}
	f = h
c:
	if f != 0 {
		n = f
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		n = f
		goto f
	}
	switch l2 - 3 {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
	a3 = m.T0[l4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	r = a3
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a6 = Fn27955(m, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = r
f:
	if n != 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	Fn8929(m, 0, 2, 8832542, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
d:
	bg = Fn9235(m, e, 3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	O = Fn9565(m, s, 8711451, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q <= 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < S {
		goto l
	}
	Fn9538(m, 5, 9207156, 0)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	return
s:
	Fn9538(m, 4, 9207156, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	u = 0
	Z = Fn9143(m, e, u, b+84, 8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != -1 {
		f = u
		goto c
	}
	goto d
o:
	c = Fn9257(m, e, -1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x < 0 {
		goto u
	}
	o = Fn9501(m, c+16, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn2032(m, ai, o, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if g == 0 {
		goto v
	}
	if l2 == 10 {
		goto w
	}
	au = m.T0[l5].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = au
x:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.T0[aw].(func(*base.Module, int32))(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn28045(m, o)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		f = j
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	B = az - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		f = j
		goto c
	}
	Fn9443(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = j
	goto c
t:
	w = 0
	Fn8929(m, w, 2, 8999023, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto h
	}
	Fn9443(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn8929(m, 0, 2, 8541664, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
v:
	Fn28045(m, o)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	z = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	A = 0
	Fn8929(m, A, 2, 8435136, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = Fn1994(m, g, ao, ap, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = as
	goto x
p:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	D = Fn11258(m, aO, 8759694, 22)
	a = m.M
	if D == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	if E != 0 {
		goto z
	}
	F = aQ
A:
	d = F
B:
	if d == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G == 4 {
		goto D
	}
	q = G
E:
	if q == 3 {
		goto F
	}
	J = q
G:
	if J != 2 {
		goto j
	}
	K = 2
	aV = Fn11678(m, d+16, K, 8673838, K)
	a = m.M
	if aV != 0 {
		goto j
	}
	i = 1
e:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = Fn2041(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l == 0 {
		L = 0
		goto H
	}
	aZ = Fn2068(m, l, i)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.T0[a1].(func(*base.Module, int32))(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	L = aZ
H:
	r = L
	goto g
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = Fn2041(m, p)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if k == 0 {
		C = 0
		goto I
	}
	aK = Fn1994(m, k, aF, aG, aH, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.T0[aM].(func(*base.Module, int32))(m, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	C = aK
I:
	r = C
	goto g
y:
	d = 0
	goto B
z:
	F = E
	goto A
C:
	i = 0
	goto e
D:
	H = 4
	aR = Fn11678(m, d+16, H, 8780740, H)
	a = m.M
	if aR != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
		q = aS
		goto E
	}
	i = 1
	goto e
j:
	aW = Fn27994(m, d+16)
	a = m.M
	i = base.B2i32(aW != 0)
	goto e
F:
	I = 3
	aT = Fn11678(m, d+16, I, 8537989, I)
	a = m.M
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
		J = aU
		goto G
	}
	i = 1
	goto e
r:
	a8 = Fn9235(m, e, 3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = Fn9574(m, l1, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bd-8))) = n
	goto b
}
func Fn1933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, b, J, aE, q, aF, r, d, aG, aH, s, aI, K, aJ, A, B int32
	var L, N, O, t, P, u, Q, aK, C, aL, aM, aN, j, aO, aP, D int32
	var aQ, aR, R, aS, aT, E, S, T, U, aU, aV, V, W, X, aW, Y int32
	var aX, v, aY, Z, aZ, aa, a0, a1, a2, a3, a4, F, c, G, a5, ab int32
	var a6, a7, a8, ac, e, f, a9, g, w, ad, k, x, ae, ba, bb, bc int32
	var af, bd, ag, be, ah, ai, y, bf, bg, aj, H, h, bh, bi, bj, bk int32
	var ak, l, al, bl, bm, bn, am, bo, an, bp, ao, ap, z, bq, br, aq int32
	var I, i, ar, bs, bt, bu, bv, as, at, bw, n, au, o, av, bx, by int32
	var bz, aw, bA, ax, bB, bC, ay, bD, bE, p, az, aA, bF, bG, bH, aB int32
	var bI, aC, bJ, bK int32
	aD = m.G0
	b = aD - 16
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-5) <= 4294967293 {
		goto q
	}
	r = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG == 8 {
		goto r
	}
	C = d
s:
	if C == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9530(m, 3, 1, aM+16, 0, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
q:
	Fn9529(m, 3, 4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	q = 0
	Fn9530(m, 1, q, q, q, q)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto b
	}
a:
	return
d:
	j = l0 - -64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO != 7 {
		goto u
	}
	D = l0 + 80
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aQ == 4 {
		goto v
	}
	R = 3
	aS = Fn9553(m, D, b+12, R)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto h
	}
	V = D
	W = R
	X = 0
w:
	Fn9530(m, 9, W, 0, X, V)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
r:
	if d == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if s == d {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aI&1 != 0 {
		goto x
	}
	O = s
y:
	t = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(t == d)
	if t == d {
		u = P
		goto e
	}
	if t != 0 {
		O = t
		goto y
	}
	u = P
e:
	Q = u
z:
	if Q != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	C = aK
	goto s
x:
	K = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if K == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+288))
	A = aJ
	B = K - 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	N = base.B2i32(L == d)
	if L == d {
		u = N
		goto e
	}
	if B != 0 {
		A = A + 4
		B = B - 1
		goto B
	}
	u = N
	goto e
A:
	Q = 0
	goto z
t:
	Fn9530(m, 9, 1, 0, 18, r)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
u:
	Fn9530(m, 9, 2, 0, 6, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
i:
	if c <= 2 {
		goto C
	}
	ab = 1
	if F < c<<(uint(ab)%32) {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = 8
	e = *(*int32)(unsafe.Add(a, uint32(a8-ac)))
	f = Fn9493(m, c, ac, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = ab
	w = f
	ad = c
E:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	x = g - 1
	ae = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ba&4 != 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+(be|x)<<2)))
	if ah == -1 {
		H = ae
		goto f
	}
	ai = ah
G:
	y = ai + ag
	bf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bf != x {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bg != 0 {
		goto j
	}
	h = y
k:
	if h != 0 {
		goto H
	}
I:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	al = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bl&4 != 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an+(bp|g)<<2)))
	if ao == -1 {
		I = al
		goto g
	}
	ap = ao
K:
	z = ap + an
	bq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bq != g {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if br != 0 {
		goto l
	}
	i = z
m:
	if i != 0 {
		goto L
	}
M:
	at = ad - 1
	if at != 0 {
		g = g + 2
		w = w + 8
		ad = at
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if bw != 0 {
		goto N
	}
	n = G
O:
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if 2 <= c {
		goto R
	}
c:
	Fn9443(m, f)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	aa = 0
	Fn8929(m, aa, 8192, 8911597, aa)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = a2
	c = a4
	G = a3
	goto i
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if v&1 != 0 {
		goto T
	}
	Z = v >> 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	F = v
	c = Z
	G = Y
	goto i
h:
	if J == 3 {
		goto o
	}
	E = l0 + 96
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if S == 4 {
		goto S
	}
	T = 1
	if S == T {
		goto o
	}
	U = 4
	aU = Fn9553(m, E, b+8, U)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto n
	}
	V = E
	W = U
	X = T
	goto w
v:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	goto h
T:
	Fn9538(m, 2, 8504984, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
C:
	Fn9538(m, 3, 9189649, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	a6 = base.I32_div_s(F, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	Fn11882(m, 8502207, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
f:
	h = H
	goto k
F:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(x) < uint32(bb) {
		goto U
	}
V:
	h = 0
	goto k
U:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	af = bc + x<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if bd != 0 {
		H = af
		goto f
	}
	goto V
W:
	H = ae
	goto f
j:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aj != -1 {
		ai = aj
		goto G
	}
	goto W
H:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bh == 4 {
		goto X
	}
	bj = Fn11642(m, h, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ak = bj
Y:
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	goto I
X:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bi
	goto Y
g:
	i = I
	goto m
J:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(g) < uint32(bm) {
		goto Z
	}
aa:
	i = 0
	goto m
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	am = bn + g<<4
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bo != 0 {
		I = am
		goto g
	}
	goto aa
ab:
	I = al
	goto g
l:
	aq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aq != -1 {
		ap = aq
		goto K
	}
	goto ab
L:
	ar = 4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bs == ar {
		goto ac
	}
	bu = Fn11642(m, i, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	as = bu
ad:
	*(*int32)(unsafe.Add(a, uint32(w+ar))) = as
	goto M
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	as = bt
	goto ad
N:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = 1
	n = -7
	goto O
Q:
	Fn2132(m, e, f, c, n)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
P:
	if c <= 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = f + c<<3
	bD = *(*int32)(unsafe.Add(a, uint32(ay-8)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	Fn2124(m, e, bB, bC, bD, bE, n)
	a = m.M
	if c == 1 {
		goto p
	}
	p = f + 4
	az = c - 1
ae:
	aA = 4
	bF = *(*int32)(unsafe.Add(a, uint32(p-aA)))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(p+aA)))
	aB = p + 8
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn2124(m, e, bF, bG, bH, bI, n)
	a = m.M
	aC = az - 1
	if aC != 0 {
		p = aB
		az = aC
		goto ae
	}
p:
	goto c
R:
	au = c - 1
	o = f + 4
af:
	av = 4
	bx = *(*int32)(unsafe.Add(a, uint32(o-av)))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	bz = *(*int32)(unsafe.Add(a, uint32(o+av)))
	aw = o + 8
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn2124(m, e, bx, by, bz, bA, n)
	a = m.M
	ax = au - 1
	if ax != 0 {
		au = ax
		o = aw
		goto af
	}
	goto c
	goto c
}
func Fn1956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, d, aV, V, aW, j, aX, k, c, aY, aZ, l, a0, W, a1, w int32
	var x, X, Y, Z, n, aa, o, ab, a2, y, a3, z, a4, a5, a6, a7 int32
	var ac, a8, a9, ba, A, bb, ad, bc, bd, ae, be, bf, af, ag, bg, b int32
	var ah, bh, ai, bi, B, aj, p, q, f, bj, bk, C, r, bl, bm, bn int32
	var bo, g, ak, al, am, s, t, u, an, bp, h, D, E, bq, ao, F int32
	var i, ap, G, H, br, aq, e, I, J, v, K, bs, bt, ar, bu, as int32
	var bv, at, bw, au, av, aw, ax, ay, az, L, aA, aB, N, aC, aD, aE int32
	var bx, aF, O, aG, aH, aI int32
	var aJ, aK, P, aL, Q, aM, aN, R, aO, S, aP, aQ, T, aR, U, aS float64
	var aT float64
	aU = m.G0
	d = aU - 16
	m.G0 = d
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aV != 3 {
		goto g
	}
	k = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aY == 8 {
		goto h
	}
	y = c
i:
	if y != 0 {
		goto j
	}
	Fn9530(m, 9, 1, 0, 18, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
g:
	V = 3
	Fn9529(m, V, V)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		goto b
	}
a:
	return
e:
	A = l0 + 80
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bb == 4 {
		goto k
	}
	bc = Fn9553(m, A, d+12, 3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = bf
m:
	ag = 0
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	b = *(*int32)(unsafe.Add(a, uint32(bg-8)))
	if b == ag {
		aH = ag
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < ah {
		goto o
	}
p:
	aH = 1
n:
	if aH == 1 {
		goto q
	}
	aI = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	goto b
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9530(m, 3, 1, a9+16, 0, k)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
c:
	z = l0 - -64
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a4 == 4 {
		goto s
	}
	a6 = Fn9553(m, z, d+8, 2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto e
	}
	ac = 0
	Fn9530(m, 9, 2, ac, ac, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
h:
	if c == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if l == c {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a0&1 != 0 {
		goto t
	}
	Z = l
u:
	n = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = base.B2i32(n == c)
	if n == c {
		o = aa
		goto d
	}
	if n != 0 {
		Z = n
		goto u
	}
	o = aa
d:
	ab = o
v:
	if ab != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	y = a2
	goto i
t:
	W = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if W == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+288))
	w = a1
	x = W - 1
x:
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = base.B2i32(X == c)
	if X == c {
		o = Y
		goto d
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto x
	}
	o = Y
	goto d
w:
	ab = 0
	goto v
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5
	goto e
k:
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	af = ad
	goto m
l:
	ae = 0
	Fn9530(m, 9, 3, ae, ae, A)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
o:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if bh != 0 {
		goto y
	}
	ai = 1343
z:
	aJ = float64(100)
	aK = base.F64_div(base.F64_sub(aJ, base.F64_convert_i32_s(af)), aJ)
	P = base.F64_mul(aK, aK)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = bi
	aj = ah
	p = 0
A:
	if 0 < B {
		goto B
	}
	aF = B
	O = aj
C:
	aG = p + 1
	if aG < O {
		B = aF
		aj = O
		p = aG
		goto A
	}
	goto p
y:
	ai = 1342
	goto z
B:
	q = 0
D:
	f = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, b, q, p)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if bk != 0 {
		goto E
	}
	r = f << 2
	bl = *(*int32)(unsafe.Add(a, uint32(b+6200+r)))
	bm = *(*int32)(unsafe.Add(a, uint32(r+(b+2064))))
	bn = *(*int32)(unsafe.Add(a, uint32(r+(b+1040))))
	bo = *(*int32)(unsafe.Add(a, uint32(r+(b+16))))
	g = bl
	ak = bm
	al = bn
	am = bo
F:
	aL = float64(255)
	Q = base.F64_mul(base.F64_add(base.F64_mul(P, base.F64_add(base.F64_div(base.F64_convert_i32_s(am), aL), float64(-0.5))), float64(0.5)), aL)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto G
	}
	aM = Q
H:
	if base.F64_gt(Q, float64(255)) != 0 {
		goto I
	}
	aN = aM
J:
	s = base.I32_trunc_sat_f64_s(aN)
	R = float64(255)
	aO = float64(0)
	S = base.F64_mul(base.F64_add(base.F64_mul(P, base.F64_add(base.F64_div(base.F64_convert_i32_s(al), R), float64(-0.5))), float64(0.5)), R)
	if base.F64_lt(S, aO) != 0 {
		goto K
	}
	aP = S
L:
	if base.F64_gt(S, float64(255)) != 0 {
		goto M
	}
	aQ = aP
N:
	t = base.I32_trunc_sat_f64_s(aQ)
	T = float64(255)
	aR = float64(0)
	U = base.F64_mul(base.F64_add(base.F64_mul(P, base.F64_add(base.F64_div(base.F64_convert_i32_s(ak), T), float64(-0.5))), float64(0.5)), T)
	if base.F64_lt(U, aR) != 0 {
		goto O
	}
	aS = U
P:
	if base.F64_gt(U, float64(255)) != 0 {
		goto Q
	}
	aT = aS
R:
	u = base.I32_trunc_sat_f64_s(aT)
	an = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if bp == an {
		goto S
	}
	G = t<<8 + s<<16 + u + g<<24
T:
	if G == -1 {
		goto U
	}
	aC = G
V:
	Fn2120(m, b, q, p, aC)
	a = m.M
	aD = q + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD < aE {
		q = aD
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = aE
	O = bx
	goto C
E:
	C = 255
	g = int32(uint32(f)>>24) & 127
	ak = f & C
	al = int32(uint32(f)>>8) & C
	am = int32(uint32(f)>>16) & C
	goto F
G:
	aM = float64(0)
	goto H
I:
	aN = float64(255)
	goto J
K:
	aP = aO
	goto L
M:
	aQ = R
	goto N
O:
	aS = aR
	goto P
Q:
	aT = T
	goto R
S:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < h {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 1
	F = h
Y:
	i = b + F<<2
	*(*int32)(unsafe.Add(a, uint32(i+1040))) = t
	*(*int32)(unsafe.Add(a, uint32(i+16))) = s
	*(*int32)(unsafe.Add(a, uint32(i+2064))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = g
	*(*int32)(unsafe.Add(a, uint32(i+3088))) = 0
	ap = F
Z:
	G = ap
	goto T
W:
	D = b + 3088
	E = an
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if bq != 0 {
		goto ab
	}
	ao = E + 1
	if h != ao {
		D = D + 4
		E = ao
		goto aa
	}
	if h == 256 {
		ap = -1
		goto Z
	}
	goto X
ab:
	F = E
	goto Y
U:
	H = 0
	br = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if br == H {
		goto ac
	}
	N = t<<8 + s<<16 + u + g<<24
f:
	aC = N
	goto V
ad:
	e = b + 6200
	I = 1
	J = -1
	v = H
	K = H
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if bs == 0 {
		goto af
	}
	az = I
	L = J
	aA = v
ag:
	aB = K + 1
	if aq != aB {
		e = e + 4
		I = az
		J = L
		v = aA
		K = aB
		goto ae
	}
	N = L
	goto f
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aq {
		goto ad
	}
	N = -1
	goto f
af:
	bt = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ar = bt - t
	bu = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	as = bu - s
	bv = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	at = bv - u
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	au = bw - g
	av = ar*ar + as*as + at*at + au*au
	aw = I | base.B2i32(av < v)
	if aw != 0 {
		goto ah
	}
	ax = v
ai:
	if aw != 0 {
		goto aj
	}
	ay = J
ak:
	az = 0
	L = ay
	aA = ax
	goto ag
ah:
	ax = av
	goto ai
aj:
	ay = K
	goto ak
q:
	aI = 3
	goto r
}
func Fn2175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, d, f, v, U, V, W, ax, g, X, w, ay, Y, x, h int32
	var y, Z, z, i, az, A, aa, B, j, aA, C, k, ab, D, aB, E int32
	var l, ac, F, aC, G, ad, aD, ae, af, n, e, o, ag, c, ah, ai int32
	var aE, p, aj, H, aF, ak, I, q, J, al, K, r, aG, L, am, N int32
	var s, aH, O, t, an, P, aI, Q, u, ao, R, aJ, S, ap, aK, aq int32
	var ar, as, at, au, av, T int32
	var aL int64
	aw = m.G0
	b = aw - 32
	m.G0 = b
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aL + base.I64_extend_i32_u(l2)<<3
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	f = l2 + d
	if uint32(f) <= 31 {
		if l2 == 0 {
			T = f
		} else {
			base.MemoryCopy(m, l0+d+73, l1, l2)
			T = f
		}
	} else {
		if d == 0 {
			n = 0
		} else {
			v = 32 - d
			if v != 0 {
				base.MemoryCopy(m, l0+73+d, l1, v)
			} else {
			}
			U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			V = *(*int32)(unsafe.Add(a, uint32(l0)+73))
			W = U + V
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
			ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			g = *(*int32)(unsafe.Add(a, uint32(l0)+77))
			X = base.B2i32(uint32(W) < uint32(U))
			w = ax + (g + X)
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
			ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			if g == w {
				Y = X
			} else {
				Y = 0
			}
			if uint32(w) < uint32(g) {
				x = 1
			} else {
				x = Y
			}
			h = *(*int32)(unsafe.Add(a, uint32(l0)+81))
			y = ay + (x + h)
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
			if h == y {
				Z = x
			} else {
				Z = 0
			}
			if uint32(y) < uint32(h) {
				z = 1
			} else {
				z = Z
			}
			i = *(*int32)(unsafe.Add(a, uint32(l0)+85))
			az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			A = z + (i + az)
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
			if i == A {
				aa = z
			} else {
				aa = 0
			}
			if uint32(A) < uint32(i) {
				B = 1
			} else {
				B = aa
			}
			j = *(*int32)(unsafe.Add(a, uint32(l0)+89))
			aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			C = B + (j + aA)
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
			*(*int32)(unsafe.Add(a, uint32(b))) = V
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
			k = *(*int32)(unsafe.Add(a, uint32(l0)+93))
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
			if j == C {
				ab = B
			} else {
				ab = 0
			}
			if uint32(C) < uint32(j) {
				D = 1
			} else {
				D = ab
			}
			aB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			E = D + (k + aB)
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E
			l = *(*int32)(unsafe.Add(a, uint32(l0)+97))
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
			if k == E {
				ac = D
			} else {
				ac = 0
			}
			if uint32(E) < uint32(k) {
				F = 1
			} else {
				F = ac
			}
			aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			G = F + (l + aC)
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+101))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
			aD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			if G == l {
				ae = F
			} else {
				ae = 0
			}
			if uint32(G) < uint32(l) {
				af = 1
			} else {
				af = ae
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ad + aD + af
			Fn2176(m, l0, b)
			a = m.M
			n = v
		}
		e = f & 31
		if uint32(n+32) <= uint32(l2) {
			o = n
			for {
				ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				c = l1 + o
				ah = *(*int32)(unsafe.Add(a, uint32(c)))
				ai = ag + ah
				*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
				aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
				p = *(*int32)(unsafe.Add(a, uint32(c+4)))
				aj = base.B2i32(uint32(ai) < uint32(ag))
				H = aE + (p + aj)
				*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
				aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
				if p == H {
					ak = aj
				} else {
					ak = 0
				}
				if uint32(H) < uint32(p) {
					I = 1
				} else {
					I = ak
				}
				q = *(*int32)(unsafe.Add(a, uint32(c+8)))
				J = aF + (I + q)
				*(*int32)(unsafe.Add(a, uint32(l0)+40)) = J
				if q == J {
					al = I
				} else {
					al = 0
				}
				if uint32(J) < uint32(q) {
					K = 1
				} else {
					K = al
				}
				r = *(*int32)(unsafe.Add(a, uint32(c+12)))
				aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
				L = K + (r + aG)
				*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
				if r == L {
					am = K
				} else {
					am = 0
				}
				if uint32(L) < uint32(r) {
					N = 1
				} else {
					N = am
				}
				s = *(*int32)(unsafe.Add(a, uint32(c+16)))
				aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
				O = N + (s + aH)
				*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O
				*(*int32)(unsafe.Add(a, uint32(b))) = ah
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
				t = *(*int32)(unsafe.Add(a, uint32(c+20)))
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
				if s == O {
					an = N
				} else {
					an = 0
				}
				if uint32(O) < uint32(s) {
					P = 1
				} else {
					P = an
				}
				aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				Q = P + (t + aI)
				*(*int32)(unsafe.Add(a, uint32(l0)+52)) = Q
				u = *(*int32)(unsafe.Add(a, uint32(c+24)))
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
				if t == Q {
					ao = P
				} else {
					ao = 0
				}
				if uint32(Q) < uint32(t) {
					R = 1
				} else {
					R = ao
				}
				aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				S = R + (u + aJ)
				*(*int32)(unsafe.Add(a, uint32(l0)+56)) = S
				ap = *(*int32)(unsafe.Add(a, uint32(c+28)))
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
				aK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
				if S == u {
					aq = R
				} else {
					aq = 0
				}
				if uint32(S) < uint32(u) {
					ar = 1
				} else {
					ar = aq
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ap + aK + ar
				Fn2176(m, l0, b)
				a = m.M
				as = o + 32
				if uint32(o - -64) <= uint32(l2) {
					o = as
					continue
				}
				break
				break
			}
			at = as
		} else {
			at = n
		}
		au = l0 + 73
		if e != 0 {
			base.MemoryCopy(m, au, l1+at, e)
		} else {
		}
		av = 32 - e
		if av != 0 {
			base.MemoryFill(m, au+e, int32(0), av)
		} else {
		}
		T = e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(T)
	m.G0 = b + 32
	return
}
func Fn2290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, A, B, C, D, e, f, b, g, aq, E, u, ar, F, v, G int64
	var as, H, I, h, J, K, at, L, N, w, au, i, av, x, O, aw int64
	var P, ax, Q, R, S, j, T, c, k, U, V, W, X, Y, Z, aa int64
	var ab, l, ac, n, y, ad, o, ae, af, ag, z, ah, ai, p, q, aj int32
	var d, r, ak, al, am, s, an, ao, ap int32
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 32 <= uint64(t) {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	E = aq + 2870177450012600261
c:
	ab = l1 + 40
	u = E + t
	l = base.I32_wrap_i64(t) & 31
	if 8 <= uint32(l) {
		goto d
	}
	N = u
	ah = ab
	ai = l
e:
	w = N
	p = ah
	q = ai
f:
	if uint32(q) < 4 {
		goto g
	}
	aj = 4
	au = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	i = base.I64_rotl(au*-7046029288634856825^w, int64(23))*-4417276706812531889 + 1609587929392839161
	d = q - aj
	r = p + aj
h:
	if d == 0 {
		j = i
		goto a
	}
	if d&1 == 0 {
		goto i
	}
	ak = 1
	av = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	x = base.I64_rotl(av*2870177450012600261^i, int64(11)) * -7046029288634856825
	al = r + ak
	am = d - ak
j:
	if d == 1 {
		j = x
		goto a
	}
	O = x
	s = al
	an = am
k:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	P = 2870177450012600261
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	Q = 11
	R = -7046029288634856825
	S = base.I64_rotl(aw*P^base.I64_rotl(ax*P^O, Q)*R, Q) * R
	ao = 2
	ap = an - ao
	if ap != 0 {
		O = S
		s = s + ao
		an = ap
		goto k
	}
	j = S
a:
	T = (int64(uint64(j)>>33) ^ j) * -4417276706812531889
	c = (int64(uint64(T)>>29) ^ T) * 1609587929392839161
	k = int64(uint64(c)>>32) ^ c
	U = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = k<<(uint(U)%64) | k&V<<(uint(W)%64) | (k&X<<(uint(Y)%64) | k&Z<<(uint(aa)%64)) | (int64(uint64(c)>>(uint(aa)%64))&Z | int64(uint64(c)>>(uint(Y)%64))&X | (int64(uint64(c)>>(uint(W)%64))&V | int64(uint64(c)>>(uint(U)%64))))
	return
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	e = -4417276706812531889
	f = 31
	b = -7046029288634856825
	g = 8796714831421723037
	E = ((((base.I64_rotl(A, int64(7))+base.I64_rotl(B, int64(1))+base.I64_rotl(C, int64(12))+base.I64_rotl(D, int64(18))^base.I64_rotl(B*e, f)*b)*b-g^base.I64_rotl(A*e, f)*b)*b-g^base.I64_rotl(C*e, f)*b)*b-g^base.I64_rotl(D*e, f)*b)*b - g
	goto c
d:
	ac = 8
	n = l - ac
	if n&ac == 0 {
		goto l
	}
	v = u
	y = ab
	ad = l
m:
	if uint32(n) < 8 {
		w = v
		p = y
		q = n
		goto f
	}
	G = v
	o = y
	ae = ad
n:
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	H = -4417276706812531889
	I = 31
	h = -7046029288634856825
	J = 27
	K = 8796714831421723037
	at = *(*int64)(unsafe.Add(a, uint32(o+8)))
	L = base.I64_rotl(base.I64_rotl(base.I64_rotl(as*H, I)*h^G, J)*h-K^base.I64_rotl(at*H, I)*h, J)*h - K
	af = 16
	ag = o + af
	z = ae - af
	if 7 < uint32(z) {
		G = L
		o = ag
		ae = z
		goto n
	}
	N = L
	ah = ag
	ai = z
	goto e
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	F = -7046029288634856825
	v = base.I64_rotl(base.I64_rotl(ar*-4417276706812531889, int64(31))*F^u, int64(27))*F - 8796714831421723037
	y = l1 + 48
	ad = n
	goto m
g:
	i = w
	d = q
	r = p
	goto h
i:
	x = i
	al = r
	am = d
	goto j
}
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, Q, b, r, f, R, S, T, U, s, i, e, V, W, X, c int32
	var t, Y, Z, aa, g, ab, ac, ad, ae, af, ag, d, j, ah, h, ai int32
	var aj, u, ak, v, al, w, x, am, k, an, ao, ap, aq, l, y, z int32
	var ar, A, B, as, C, at, au, D, av, aw, ax, E, F, ay, az, G int32
	var aA, aB, H, aC, I, J, o, aD, aE, aF, aG, aH, K, aI, aJ, aK int32
	var aL, aM, L, aN, aO, aP, N, p, O, aQ, aR, aS, aT, P, aU, aV int32
	var aW int32
	var aX, aY float64
	var aZ, q int64
	_, _, _, _, _ = ao, av, aA, aG, aS
	n = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	r = 4
	f = l0 + r
	Fn2368(m, b+r, b, l1, l2, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[11])) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < T {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = b + 8
	e = b + 12
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = m.G0
	c = X - 128
	m.G0 = c
	t = Fn26701(m, c - -64, V, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	g = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, i, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ac {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = Fn9493(m, ad, 16, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < ag {
		goto g
	}
	if g == 0 {
		goto c
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if I != 0 {
		goto i
	}
j:
	Fn24939(m, g-8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	aG = Fn26714(m, t)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.G0 = c + 128
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != 0 {
		goto k
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[11])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aK {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = Fn11264(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	Fn11270(m, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aP {
		goto n
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
a:
	return
f:
	Fn2384(m, l0, 8927020)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto e
g:
	d = 0
	j = 1
o:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	h = g + d*96
	ai = *(*int32)(unsafe.Add(a, uint32(h)+24))
	switch ai {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4, 6:
		goto t
	case 5:
		goto u
	default:
	}
b:
	aA = Fn26714(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	H = d + 1
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if H < aC {
		d = H
		j = j + 1
		goto o
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	F = j
v:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11805(m, ay+d<<4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = F - 1
	if 0 < G {
		F = G
		goto v
	}
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = Fn26720(m, c, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if l&2 != 0 {
		goto w
	}
	y = aq
x:
	if l&17 != 0 {
		goto y
	}
	z = y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < 0 {
		goto A
	}
	A = l >> 5
B:
	B = Fn2370(m, z, A, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if B == 0 {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ax + d<<4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	goto b
u:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	k = am + d<<4
	q = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(q-2147483648) <= 18446744069414584319 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(q)
	goto b
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 4
	x = al + d<<(uint(w)%32)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(aZ)
	goto b
q:
	aY = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	v = ak + d<<4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(v))) = aY
	goto b
p:
	aX = *(*float64)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	u = aj + d<<4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_div(aX, float64(1000))
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i64_s(q)
	goto b
w:
	y = c + 6
	goto x
y:
	z = 0
	goto z
A:
	A = ar
	goto B
C:
	C = j
E:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11805(m, at+d<<4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = C - 1
	if 0 < D {
		C = D
		goto E
	}
	av = Fn26714(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
i:
	J = 96
	o = I*J + g - J
F:
	aD = Fn23248(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != g {
		o = o - 96
		goto F
	}
	goto j
k:
	Fn9443(m, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto l
m:
	Fn2384(m, l0, 8926982)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto e
n:
	N = 0
	p = N
	O = N
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = Fn11308(m, aQ, aR+p)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = O + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P < aU {
		p = p + 16
		O = P
		goto G
	}
	goto d
	goto d
}
func Fn2766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, Z, c, x, aa, y, ab, z, ac, A, B, C, D, ad, k, E int32
	var l, ae, g, af, F, G, q, ag, i, H, n, I, ah, J, K, L int32
	var b, d, e, N, f, O, ai, aj, j, o, P, Q, ak, r, al, s int32
	var h, am, an, ao, ap, aq, R, ar, S, as, T, U, t, at, au, V int32
	var av, u, aw, ax, ay, az, W, v, aA, aB, X, Y, w, aC, aD, aE int32
	_, _ = an, aA
	p = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	x = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != x {
		goto h
	}
	z = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 7 {
		goto i
	}
	A = z
	B = 9
	C = 6
	D = 1
j:
	Fn9530(m, B, D, 0, C, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	return
i:
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = E - 16
	Fn2385(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if g == 0 {
		goto k
	}
	F = g << 6
	if 67108863 < uint32(g) {
		goto l
	}
	G = F | 4
m:
	q = Fn25472(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if q == 0 {
		f = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	i = q + 4
	H = g & 7
	if H != 0 {
		goto n
	}
	L = i
o:
	if uint32((g-1)&67108863) < 7 {
		f = i
		goto d
	}
	b = L
p:
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(b+452))) = uint16(d)
	e = 24309316
	*(*int32)(unsafe.Add(a, uint32(b+448))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+388))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+384))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+324))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+320))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+256))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+196))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+192))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+132))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+128))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+68))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	N = b + 512
	if N != i+F {
		b = N
		goto p
	}
	f = i
d:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if O != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24309316
	at = *(*int32)(unsafe.Add(a, uint32(E-8)))
	Fn23471(m, at, f, g, c+12, c+76)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < V {
		goto s
	}
	u = Fn2396(m, c+12, c+76)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if az&64 != 0 {
		goto u
	}
	W = 262
v:
	v = W
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	aA = Fn26714(m, c+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	if f == 0 {
		goto b
	}
	X = f - 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto w
	}
g:
	Fn24939(m, X)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
h:
	y = 1
	Fn9529(m, y, y)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		A = p
		B = x
		C = p
		D = 0
		goto j
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	goto b
l:
	G = -1
	goto m
n:
	n = i
	I = H
x:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(n+4))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24309316
	J = n - -64
	K = I - 1
	if K != 0 {
		n = J
		I = K
		goto x
	}
	L = J
	goto o
q:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	j = aj
	o = 0
	P = O
y:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if Q != 0 {
		goto z
	}
	T = o
A:
	U = P - 1
	if U != 0 {
		j = j + (ai<<1&8 ^ 24)
		o = T
		P = U
		goto y
	}
	goto r
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if Q == 6 {
		goto B
	}
	r = Fn11650(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	s = r
	h = r
C:
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	an = Fn2395(m, f+o<<6, s+16, am, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	R = aq - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto c
	}
	Fn9443(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < S {
		goto D
	}
	T = o + 1
	goto A
B:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	s = ak
	h = 0
	goto C
D:
	Fn2382(m, l, S, 9174622)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
s:
	Fn2382(m, l, V, 8442690)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	v = t
	goto e
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Fn2382(m, l, ax, 9165347)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	v = t
	goto e
u:
	W = 6
	goto v
w:
	w = Y<<6 + f + -64
E:
	aC = Fn26714(m, w)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != f {
		w = w + -64
		goto E
	}
	goto g
	goto g
}
func Fn2911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, Q, b, R, s, S, t, T, j, u, v, w, x, U, V, y int32
	var z, A, B, W, C, X, Y, n, o, Z, aa, c, ab, D, ac, ad int32
	var ae, g, h, E, F, k, e, G, af, H, ag, I, ah, ai, J, aj int32
	var ak, p, K, q, d, al, am, an, L, N, O, ao, r, ap, f, aq int32
	var i, ar, P, as int32
	l = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	Fn2376(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	s = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != s {
		goto h
	}
	j = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto i
	}
	if u == 4 {
		goto j
	}
	x = 1
	U = Fn9560(m, j, b+24, b+20, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	y = j
	z = x
	A = 9
	B = 28
l:
	Fn9530(m, A, z, 0, B, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
d:
	Z = Fn2855(m, b+28, n, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) <= 55295 {
		goto n
	}
	if uint32(c) <= 65535 {
		goto o
	}
	if 1114111 < uint32(c) {
		g = 3596
		goto b
	}
	if 919551 < uint32(c) {
		g = 13540
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[12]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ad<<1)+uint32(_consts[13]))))
	g = c&31 + ae<<2
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[13]))))
	if h&8 == 0 {
		goto p
	}
	E = 3
	F = int32(uint32(h)>>(uint(E)%32)) & 8190
	k = F + 24077218
	e = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[14]))))
	if h&E != 1 {
		goto f
	}
	if e&16 == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[15]))))
	if e&256 != 0 {
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k+G<<1))))
	p = af
r:
	if e&1024 != 0 {
		goto s
	}
	K = p
t:
	q = K + c
g:
	d = q
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = Y
	o = X
	goto d
i:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	n = C
	o = -1
	goto d
h:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = l
	z = l
	A = s
	B = 0
	goto l
j:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	n = v
	o = w
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
n:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[13]))))
	g = c&31 + ab<<2
	goto b
o:
	if uint32(c) < 56320 {
		goto v
	}
	D = 0
w:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+D)+uint32(_consts[13]))))
	g = c&31 + ac<<2
	goto b
v:
	D = 640
	goto w
p:
	if h&3 != 1 {
		q = c
		goto g
	}
	d = c + base.I32_extend16_s(h)>>7
	goto e
q:
	J = k + G<<2
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	p = aj<<16 | ak
	goto r
f:
	if e&4 == 0 {
		q = c
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e&3)+uint32(_consts[15]))))
	if e&256 != 0 {
		I = k + H<<2
		ah = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
		ai = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
		d = ah<<16 | ai
		goto e
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(k+H<<1))))
	d = ag
	goto e
s:
	K = 0 - p
	goto t
u:
	if uint32(d) <= 127 {
		goto x
	}
	if uint32(d) <= 2047 {
		goto y
	}
	if uint32(d) <= 65535 {
		goto z
	}
	an = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(an)
	L = b + 17
	N = int32(uint32(d)>>18) | -16
	O = 3
A:
	ao = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
	r = O
B:
	ap = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+15+r))) = uint8(ap)
	f = r + 1
C:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(f+(b+15)))) = uint8(aq)
	i = Fn9464(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	P = i + 16
	if f != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(f+P))) = uint8(as)
	goto c
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	f = 1
	goto C
y:
	am = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(am)
	r = 1
	goto B
z:
	L = b + 16
	N = int32(uint32(d)>>12) | -32
	O = 2
	goto A
D:
	base.MemoryCopy(m, P, b+15, f)
	goto E
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, c, s, t, W, X, Y, Z, h, aa, ab, ac, ad, ae int32
	var e, af, ag, ah, ai, aj, ak, al, j, am, an, u, ao, v, ap, d int32
	var aq, ar, w, as, x, y, z, l, A, at, B, au, C, D, n, av int32
	var aw, E, ax, ay, az, F, G, H, i, aA, I, aB, aC, aD, J, K int32
	var aE, aF, k, L, N, o, O, P, p, Q, R, S, T, U, aG, aH int32
	var f, V int32
	var g, aI, aJ int64
	q = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r != -2147483648 {
		goto i
	}
	c = q
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&4 != 0 {
		goto k
	}
	if s&8 != 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B+(au|c)<<2)))
	if C != -1 {
		goto m
	}
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ax) < uint32(at) {
		goto c
	}
	ay = Fn11295(m, b, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		k = -1
		goto d
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = F * 24
	i = G + H
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = (aA | c) << 2
	aB = *(*int32)(unsafe.Add(a, uint32(G+I)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aC+I))) = H
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aD <= c {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE + 1
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	k = i
d:
	f = k
b:
	if f == -1 {
		goto q
	}
	V = q
r:
	return V
i:
	c = r
	goto j
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = c << 4
	o = L + N
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(O) < uint32(c) {
		goto s
	}
t:
	T = 1
	U = c + T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG + T
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(o))) = aJ
	f = o
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(t) {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) < uint32(h) {
		goto e
	}
	if uint32(h) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(aa) <= uint32(int32(uint32(h)>>1)) {
		goto f
	}
	ab = Fn11267(m, b, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto e
	}
	k = -1
	goto d
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+c<<4)+8)))
	if X != 0 {
		f = 0
		goto b
	}
	Y = Fn11274(m, b, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto c
	}
	k = -1
	goto d
a:
	return 0
f:
	if uint32(h) <= uint32(t) {
		goto v
	}
w:
	ad = Fn11274(m, b, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	f = -1
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h << 1
	goto w
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) < uint32(e) {
		goto x
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao&128 != 0 {
		goto y
	}
	if e == 8 {
		goto z
	}
	w = Fn9502(m, e<<5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if w != 0 {
		x = w
		goto g
	}
	f = -1
	goto b
x:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if af&128 != 0 {
		goto A
	}
	if e == 8 {
		goto B
	}
	ak = Fn9502(m, e<<4|8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = ak
h:
	if j == 0 {
		f = -1
		goto b
	}
	am = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = j - an<<2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(u-8))) = -1
	goto e
A:
	ag = Fn9441(m, e<<4|8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = ag
	goto h
B:
	ai = Fn9502(m, 136)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = ai
	goto h
g:
	y = 0
	z = y - e<<1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16
	l = e << 3
	A = x + l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l == y {
		goto c
	}
	base.MemoryFill(m, A+z<<2, int32(255), l)
	goto c
y:
	v = Fn9441(m, e<<5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v != 0 {
		x = v
		goto g
	}
	f = -1
	goto b
z:
	d = Fn9502(m, 256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -16
	ar = 16
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ar)
	g = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d - -64
	goto c
m:
	D = C
C:
	n = D + B
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != c {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aw == 0 {
		f = 0
		goto b
	}
D:
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if E != -1 {
		D = E
		goto C
	}
	goto n
o:
	J = c + 1
	if J < c {
		goto E
	}
	K = J
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	goto p
E:
	K = 2147483647
	goto F
s:
	P = O << 4
	p = L + P + 8
	Q = N - P
G:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	R = 16
	S = Q - R
	if S != 0 {
		p = p + R
		Q = S
		goto G
	}
	goto t
q:
	V = -1
	goto r
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, l, n, D, E, F, G, H, I, w, af, ag, J, K, x, y int32
	var z, L, c, j, A, b, ah, N, ai, o, O, P, p, q, aj, ak int32
	var Q, f, g, al, am, an, ao, R, k, S, T, U, V, e, ap, B int32
	var r, s, W, X, Y, Z, aa, ab, C, aq, ar, ac, ad, as, d, ae int32
	var at, au, h, i, t, u int32
	v = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l-n) < uint32(v) {
		goto k
	}
	x = n
	y = l
l:
	if l1 == 0 {
		t = x
		u = y
		goto d
	}
	z = l0
	L = l1
	c = x
	j = y
m:
	A = L - 1
	b = *(*int32)(unsafe.Add(a, uint32(z)))
	if b == 0 {
		goto n
	}
	if uint32(b) <= 1119 {
		o = b<<1 + 22086816
		goto e
	}
	if uint32(b+-8192) <= 4351 {
		o = b<<1 + 22072672
		goto e
	}
	if uint32(b-19968) <= 20991 {
		o = b<<1 + 22057824
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(b) < uint32(N) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(ai) <= uint32(b) {
		goto h
	}
	o = (b-N)<<1 + 22139744
e:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	P = 32640
	if uint32(P) < uint32((O+P)&65535) {
		e = O
		goto f
	}
h:
	if b <= 65339 {
		goto o
	}
	switch b - 65504 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	if b == 65340 {
		goto s
	}
t:
	p = 22140208
	q = 1
u:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if aj == b {
		goto v
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if b == ak {
		V = q
		goto i
	}
	Q = q + 2
	if Q != 95 {
		p = p + 4
		q = Q
		goto u
	}
	f = 22140736
	g = 3
w:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if al == b {
		goto x
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if b == am {
		goto y
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if b == an {
		goto z
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	if b == ao {
		k = g
		goto b
	}
	R = g + 4
	if R != 379 {
		f = f + 8
		g = R
		goto w
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2758, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto g
	}
	B = A << 1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(B) <= uint32(r-s) {
		h = s
		i = r
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	X = 1
	Y = r - W - 16
	Z = int32(uint32(Y) >> (uint(X) % 32))
	if uint32(B) < uint32(Z) {
		goto B
	}
	aa = B
C:
	ab = aa + Y
	C = Fn9507(m, W, X, ab, 17)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto g
	}
	if C == 0 {
		t = s
		u = r
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = C
	ac = 16
	ad = C + ac
	h = ad + (s - ar) - ac
	i = ab + ad
c:
	if A != 0 {
		z = z + 4
		L = A
		c = h
		j = i
		goto m
	}
	t = h
	u = i
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	return
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = l - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(v) < uint32(G) {
		goto D
	}
	H = v
E:
	I = H + F
	w = Fn9507(m, D, E, I, 17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	if w == 0 {
		t = n
		u = l
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	J = 16
	K = w + J
	x = K + (n - ag) - J
	y = I + K
	goto l
D:
	H = G
	goto E
g:
	return
n:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	h = c + 1
	i = j
	goto c
j:
	h = c + 2
	i = j
	goto c
a:
	ae = 128
	at = d | ae
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(at)
	au = int32(uint32(d)>>8) | ae
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(au)
	goto j
F:
	if 255 < uint32(e) {
		d = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	as = 142
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(as)
	goto j
f:
	if uint32(e-32896) <= 4294934400 {
		goto A
	}
	if 127 < uint32(e) {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	h = c + 1
	i = j
	goto c
i:
	e = V + 11553
	goto f
G:
	d = 8514
	goto a
p:
	d = 8561
	goto a
q:
	d = 8562
	goto a
r:
	d = 8780
	goto a
b:
	S = 65535
	T = 94
	U = base.I32_div_u_s(k&S, T)
	e = (k - U*T + U<<8 + 31009) & S
	goto f
y:
	k = g - 2
	goto b
z:
	k = g - 1
	goto b
s:
	d = 8512
	goto a
o:
	if b == 165 {
		goto H
	}
	if b == 8741 {
		goto G
	}
	if b != 65293 {
		goto t
	}
	d = 8541
	goto a
H:
	d = 8559
	goto a
v:
	V = q - 1
	goto i
x:
	k = g - 3
	goto b
B:
	aa = Z
	goto C
}
func Fn3798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, i, y, z, A, B, l, n, j, h, f, k, o, p int32
	var C, D, E, F, q, G, H, I, J, r, K, L, N, O, s, P int32
	var Q, R, S, t, T, U, V, W, d, c, X, Y, Z, aa, ab, ac int32
	var ad, ae, u, af, ag, ah, v, ai, aj, ak, e, g, al int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch b & 15 {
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
	default:
	}
a:
	e = 0
e:
	g = e
f:
	al = m.G0
	m.G0 = al + 32
	return g
k:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if uint32(l0) <= 127 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto s
	}
	v = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = m.T0[u].(func(*base.Module, int32, int32) int32)(m, v, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj < 0 {
		e = v
		goto e
	}
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if 0 <= Z {
		goto a
	}
	g = -1
	goto f
t:
	c = 65506
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto a
u:
	d = b + 1
	goto d
q:
	if l0&-9 == 66 {
		d = 0
		goto d
	}
	if l0 == 73 {
		d = 32
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	t = -1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, t, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if 0 <= V {
		goto a
	}
	e = t
	goto e
p:
	if l0&-3 == 64 {
		d = 128
		goto d
	}
	if l0 == 63 {
		d = 160
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	s = -1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, s, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if 0 <= R {
		goto a
	}
	e = s
	goto e
o:
	if l0&-3 == 64 {
		d = 128
		goto d
	}
	if l0 == 40 {
		d = b + 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	r = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, r, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if 0 <= N {
		goto a
	}
	e = r
	goto e
n:
	switch l0 - 36 {
	case 0:
		goto u
	default:
	case 4:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	q = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, q, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if 0 <= I {
		goto a
	}
	e = q
	goto e
m:
	l = b & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	if uint32(l0-33) <= 93 {
		goto w
	}
	p = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, p, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if 0 <= E {
		goto a
	}
	e = p
	goto e
l:
	if l0 == 27 {
		d = b + 2
		goto d
	}
	i = l0 - 33
	if 62 < uint32(i) {
		goto i
	}
	if b != 32 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0+65344, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if 0 <= A {
		goto a
	}
	g = -1
	goto f
i:
	if b != 128 {
		goto x
	}
	if 94 < uint32(i) {
		goto g
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = b + 1
	goto d
c:
	return 0
x:
	if 94 < uint32(i) {
		goto g
	}
	if b == 160 {
		goto y
	}
	goto g
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + n*94
	if l == 128 {
		goto z
	}
	if 19 < uint32(n-33) {
		goto A
	}
	c = j + 54209
	goto b
z:
	h = j - 3135
	f = j - 3102
	if f <= 170 {
		goto B
	}
	if 93 < uint32(f-1161) {
		goto h
	}
	k = f<<1 + 22137886
j:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if o != 0 {
		c = o
		goto b
	}
C:
	c = -1
	goto b
h:
	if uint32(h) <= 7807 {
		k = h<<1 + 22056768
		goto j
	}
	if 375 < uint32(f-8305) {
		goto C
	}
	k = f<<1 + 22124126
	goto j
D:
	if h == 137 {
		goto t
	}
	goto h
B:
	switch h - 31 {
	case 0:
		c = 65340
		goto b
	case 1:
		goto E
	case 2:
		goto F
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto h
	case 29:
		goto G
	case 49:
		goto H
	case 50:
	default:
		goto D
	}
	c = 65505
	goto b
H:
	c = 65504
	goto b
G:
	c = 65293
	goto b
F:
	c = 8741
	goto b
E:
	c = 65374
	goto b
A:
	c = -1
	goto b
v:
	d = b + 3
	goto d
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if 0 <= ad {
		goto a
	}
	g = -1
	goto f
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0+65216, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if 0 <= ag {
		goto a
	}
	g = -1
	goto f
}
func Fn3900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, r, k, s, t, u, v, w, x, y, z, d, c, A, o int32
	var p, B, C, D, E, h, l, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, f, i int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, j, n, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, b, g, a2 int32
	e = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < e {
		goto g
	}
	if uint32(l0) <= 127 {
		goto h
	}
	if uint32(l0) < 65536 {
		goto i
	}
	if uint32(l0) <= 1114111 {
		goto j
	}
	y = Fn3932(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y >> 31
e:
	a2 = m.G0
	m.G0 = a2 + 32
	return g
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch A - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto n
	}
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 43, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
c:
	b = 0
b:
	g = b
	goto e
h:
	k = 1
	if uint32(l0&95-65) < 26 {
		d = k
		c = e
		goto d
	}
	if uint32(l0-47) < 11 {
		d = k
		c = e
		goto d
	}
	if l0 == 0 {
		d = k
		c = e
		goto d
	}
	if l0 == 45 {
		d = k
		c = e
		goto d
	}
	d = 0
	c = base.B2i32(l0 != 32) & base.B2i32(l0&123 != 9) & base.B2i32(l0 != 10) & base.B2i32(uint32(l0-42) < 4294967293) & base.B2i32(l0&125 != 44) & base.B2i32(l0 != 58) & base.B2i32(l0 != 63)
	goto d
i:
	d = e
	c = 1
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, int32(uint32(l0)>>10)+-64|55296, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0&1023|56320, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		g = w >> 31
		goto e
	}
a:
	return 0
p:
	g = -1
	goto e
m:
	j = -1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>12)&63)+uint32(_consts[18]))))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, aF, aG)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		b = j
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&63)+uint32(_consts[18]))))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, aK, aL)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		b = j
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n&63)+uint32(_consts[18]))))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, aP, aQ)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		b = j
		goto b
	}
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto c
l:
	f = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&63)+uint32(_consts[18]))))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ad, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		b = f
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>8)&63)+uint32(_consts[18]))))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, ai, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al < 0 {
		b = f
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>2)&63)+uint32(_consts[18]))))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, an, ao)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		b = f
		goto b
	}
	if c == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i<<16&196608 | l0
	goto c
k:
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>10)&63)+uint32(_consts[18]))))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		b = h
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&63)+uint32(_consts[18]))))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		b = h
		goto b
	}
	if c == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l<<16&983040 | l0
	goto c
n:
	B = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		goto c
	}
	g = -1
	goto e
o:
	g = -1
	goto e
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l<<2&60)+uint32(_consts[18]))))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, Q, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		b = h
		goto b
	}
	if d != 0 {
		goto t
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l0, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		b = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, 45, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		b = h
		goto b
	}
	goto u
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i<<4&48)+uint32(_consts[18]))))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, as, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		b = f
		goto b
	}
	if d != 0 {
		goto v
	}
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, 45, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 0 {
		b = f
		goto b
	}
	goto w
q:
	if d != 0 {
		goto x
	}
f:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l0, aY)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		b = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
x:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 45, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		b = j
		goto b
	}
	goto f
	goto f
}
func Fn3908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, q, r, s, t, u, v, w, x, y, c, z, l, n, o int32
	var A, B, C, D, E, F, G, H, e, j, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, d, g, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, f, k, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, b, h, bh int32
	i = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < i {
		goto g
	}
	if l0 == 38 {
		c = i
		goto d
	}
	if l0 == 0 {
		c = i
		goto d
	}
	if uint32(l0-32) < 95 {
		c = i
		goto d
	}
	if uint32(l0) < 65536 {
		c = 1
		goto d
	}
	if uint32(l0) <= 2097151 {
		goto h
	}
	x = Fn3932(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x >> 31
e:
	bh = m.G0
	m.G0 = bh + 32
	return h
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch z - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto l
	}
	G = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 38, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
c:
	b = 0
b:
	h = b
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, int32(uint32(l0)>>10)+-64|55296, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0&1023|56320, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = v >> 31
		goto e
	}
a:
	return 0
n:
	h = -1
	goto e
k:
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12)&63)+uint32(_consts[19]))))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, aQ, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		b = f
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&63)+uint32(_consts[19]))))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 0 {
		b = f
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k&63)+uint32(_consts[19]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, a0, a1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 < 0 {
		b = f
		goto b
	}
	if c == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto c
j:
	d = -1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>14)&63)+uint32(_consts[19]))))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		b = d
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>8)&63)+uint32(_consts[19]))))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, ap, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 0 {
		b = d
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>2)&63)+uint32(_consts[19]))))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, au, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		b = d
		goto b
	}
	if c == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g<<16&196608 | l0
	goto c
i:
	e = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>10)&63)+uint32(_consts[19]))))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, I, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		b = e
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&63)+uint32(_consts[19]))))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, O, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		b = e
		goto b
	}
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j<<16&983040 | l0
	goto c
l:
	o = -1
	A = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		b = o
		goto b
	}
	if l0 != 38 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 45, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= E {
		goto c
	}
	b = o
	goto b
m:
	h = -1
	goto e
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j<<2&60)+uint32(_consts[19]))))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, T, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		b = e
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, 45, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 0 {
		b = e
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l0, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae < 0 {
		b = e
		goto b
	}
	if l0 == 38 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, 45, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		b = e
		goto b
	}
	goto s
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g<<4&48)+uint32(_consts[19]))))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		b = d
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 45, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		b = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, l0, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		b = d
		goto b
	}
	if l0 == 38 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
t:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, 45, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		b = d
		goto b
	}
	goto u
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, 45, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 < 0 {
		b = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, a9)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb < 0 {
		b = f
		goto b
	}
	if l0 == 38 {
		goto v
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
v:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, 45, bd)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf < 0 {
		b = f
		goto b
	}
	goto f
	goto f
}
func Fn4179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dg, b, dh, di, r, F, dj, g, dk, at, n, dl, au, G, av, dm int32
	var dn, do, q, aw, k, dp, H, ax, ay, az, aA, dq, dr, ds, dt, aB int32
	var du, dv, I, aC, aD, aE, aF, dw, dx, dy, dz, dA, dB, dC, l, dD int32
	var J, dE, dF, dG, dH, dI, dJ, dK, j, aG, K, aH, L, aI, aJ, aK int32
	var aL, aM, N, e, dL, aN, dM, aO, dN, aP, dO, aQ, dP, aR, dQ, aS int32
	var dR, aT, dS, aU, dT, aV, dU, aW, dV, aX, dW, aY, dX, aZ, dY, a0 int32
	var dZ, a1, d0, O, a2, a3, a4, a5, a6, a7, a8, P, s, o, t, u int32
	var a9, c, ba, bb, d1, bc, d2, bd, d3, be, d4, bf, d5, bg, d6, bh int32
	var d7, bi, d8, bj, d9, bk, ea, bl, eb, bm, ec, bn, ed, bo, ee, bp int32
	var ef, bq, eg, v, Q, br, bs, w, R, S, x, bt, T, bu, bv, bw int32
	var bx, by, eh, U, bz, bA, bB, V, W, h, bC, bD, ei, bE, ej, bF int32
	var ek, bG, el, bH, em, bI, en, bJ, eo, bK, ep, X, bL, bM, Y, Z int32
	var bN, eq, er, bO, bP, aa, bQ, ab, ac, bR, bS, ad, bT, bU, bV, bW int32
	var bX, ae, f, es, bY, et, bZ, eu, b0, ev, b1, ew, b2, ex, b3, ey int32
	var b4, ez, b5, eA, b6, eB, b7, eC, b8, eD, b9, eE, ca, eF, cb, eG int32
	var cc, eH, af, cd, ce, cf, cg, ch, ci, cj, ag, y, p, z, A, ck int32
	var d, cl, cm, eI, cn, eJ, co, eK, cp, eL, cq, eM, cr, eN, cs, eO int32
	var ct, eP, cu, eQ, cv, eR, cw, eS, cx, eT, cy, eU, cz, eV, cA, eW int32
	var cB, eX, B, ah, cC, cD, C, ai, aj, D, cE, ak, cF, cG, cH, cI int32
	var cJ, eY, al, cK, cL, cM, am, an, i, cN, cO, eZ, cP, e0, cQ, e1 int32
	var cR, e2, cS, e3, cT, e4, cU, e5, cV, e6, ao, cW, cX, ap, aq, cY int32
	var e7, e8, cZ, c0, c1, c2, ar, c3, e9, fa, E, c4, c5, c6, c7, fb int32
	var fc, fd, fe, ff, fg, c8, fh, fi, fj, fk, as, c9, fl, fm, fn, fo int32
	var fp, da, fq, fr, fs, db, dc, dd, de, df, ft, fu, fv, fw, fx, fy int32
	var fz int32
	var fA, fB, fC, fD int64
	_, _, _, _, _ = dB, e9, fi, fm, fx
	dg = m.G0
	b = dg - 176
	m.G0 = b
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if dh != 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[21]))
	r = Fn28022(m, di)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g = Fn9490(m, r+dj+38)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[21]))
	if r != 0 {
		goto i
	}
j:
	n = r + g
	dl = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dl)
	fA = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(n)+1)) = fA
	fB = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(n)+9)) = fB
	fC = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(n)+17)) = fC
	fD = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(n)+25)) = fD
	au = n + 33
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G != 0 {
		goto k
	}
l:
	av = au + G
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(av)+4)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	do = Fn28022(m, at)
	a = m.M
	q = do + g
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw != 47 {
		goto n
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aB)
	du = Fn27813(m, g, 448)
	a = m.M
	dv = 47
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	if aB <= du {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[28]))
	if I != 20 {
		goto o
	}
d:
	q = q + 1
	goto m
b:
	m.G0 = b + 176
	return
a:
	return
i:
	base.MemoryCopy(m, g, at, r)
	goto j
k:
	base.MemoryCopy(m, au, F+16, G)
	goto l
c:
	Fn9443(m, g)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto b
p:
	dA = Fn12069(m, k, 2)
	a = m.M
	if dA != 0 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	l = Fn9490(m, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	J = Fn9482(m, 4096)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 17519171600384
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	*(*int32)(unsafe.Add(a, _consts[29])) = J
	Fn4235(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if l1 == 0 {
		goto r
	}
	Fn4180(m, l0, b+72, l)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
s:
	Fn11320(m, 25545976)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	aG = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	aH = 0
	if 5552 <= uint32(K) {
		goto t
	}
	s = l
	o = K
	t = aH
	u = aG
u:
	if o != 0 {
		goto v
	}
	bO = t
	bP = u
w:
	aa = bO<<16 | bP
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	bQ = 16
	ab = j + bQ
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bR = int32(uint32(aa) >> (uint(bQ) % 32))
	bS = aa & 65535
	if 5552 <= uint32(ac) {
		goto x
	}
	y = ab
	p = ac
	z = bR
	A = bS
y:
	if p != 0 {
		goto z
	}
	cZ = z
	c0 = A
A:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cZ<<16 | c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	ar = 72
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + ar
	c3 = Fn12028(m, k, b+144, 3)
	a = m.M
	if c3 != c2+c1+ar {
		goto B
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if fo&64 != 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	da = fp - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto e
	}
	Fn9443(m, j)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
e:
	Fn9443(m, l)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = Fn12069(m, k, 8)
	a = m.M
	if fs != 0 {
		goto C
	}
D:
	fx = Fn12030(m, k)
	a = m.M
	Fn9443(m, g)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto b
o:
	aC = *(*int32)(unsafe.Add(a, _consts[30]))
	if aC == 0 {
		goto E
	}
	aE = aC
F:
	if uint32(I) <= 76 {
		goto G
	}
	aF = 0
H:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[31]))))
	dx = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	dy = Fn27883(m, dw+24459168, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Fn4144(m, 2, 9315135, b - -64)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
n:
	if aw != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 384
	k = Fn12042(m, g, 335564800, b+48)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if 0 <= k {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, _consts[28]))
	if H == 20 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	if ax == 0 {
		goto I
	}
	az = ax
J:
	if uint32(H) <= 76 {
		goto K
	}
	aA = 0
L:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[31]))))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+20))
	ds = Fn27883(m, dq+24459168, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn4144(m, 2, 9315186, b)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto c
I:
	ay = 25711880
	*(*int32)(unsafe.Add(a, _consts[30])) = ay
	az = ay
	goto J
K:
	aA = H
	goto L
E:
	aD = 25711880
	*(*int32)(unsafe.Add(a, _consts[30])) = aD
	aE = aD
	goto F
G:
	aF = I
	goto H
q:
	dB = Fn12030(m, k)
	a = m.M
	goto c
r:
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(dG)
	Fn4180(m, l0, b+72, l)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(dI)
	goto s
t:
	L = l
	aI = K
	aJ = aH
	aK = aG
M:
	aL = aJ
	aM = aK
	N = -5552
N:
	e = L + N
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	aN = aM + dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	aO = aN + dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	aP = aO + dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	aQ = aP + dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	aR = aQ + dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	aS = aR + dQ
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	aT = aS + dR
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	aU = aT + dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	aV = aU + dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	aW = aV + dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	aX = aW + dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))))
	aY = aX + dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	aZ = aY + dX
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))))
	a0 = aZ + dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	a1 = a0 + dZ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
	O = a1 + d0
	a2 = aN + aL + aO + aP + aQ + aR + aS + aT + aU + aV + aW + aX + aY + aZ + a0 + a1 + O
	a3 = N + 16
	if a3 != 0 {
		aL = a2
		aM = O
		N = a3
		goto N
	}
	a4 = 65521
	a5 = base.I32_rem_u_s(a2, a4)
	a6 = base.I32_rem_u_s(O, a4)
	a7 = 5552
	a8 = L + a7
	P = aI - a7
	if 5551 < uint32(P) {
		L = a8
		aI = P
		aJ = a5
		aK = a6
		goto M
	}
	s = a8
	o = P
	t = a5
	u = a6
	goto u
v:
	if uint32(o) < 16 {
		goto O
	}
	a9 = s + o&8176
	c = s
	ba = t
	bb = u
P:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bc = bb + d1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	bd = bc + d2
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	be = bd + d3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	bf = be + d4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	bg = bf + d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	bh = bg + d6
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	bi = bh + d7
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	bj = bi + d8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	bk = bj + d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	bl = bk + ea
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	bm = bl + eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	bn = bm + ec
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	bo = bn + ed
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	bp = bo + ee
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	bq = bp + ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	v = bq + eg
	Q = bc + ba + bd + be + bf + bg + bh + bi + bj + bk + bl + bm + bn + bo + bp + bq + v
	br = c + 16
	if br != a9 {
		c = br
		ba = Q
		bb = v
		goto P
	}
	bs = o & 15
	if bs == 0 {
		Y = Q
		Z = v
		goto f
	}
	w = bs
	R = Q
	S = v
	x = a9
Q:
	bt = w & 7
	if bt == 0 {
		goto R
	}
	T = x
	bu = R
	bv = S
	bw = bt
S:
	bx = 1
	by = T + bx
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = bv + eh
	bz = U + bu
	bA = bw - bx
	if bA != 0 {
		T = by
		bu = bz
		bv = U
		bw = bA
		goto S
	}
	bB = by
	V = bz
	W = U
T:
	if uint32(w) < 8 {
		Y = V
		Z = W
		goto f
	}
	h = bB
	bC = V
	bD = W
U:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bE = bD + ei
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	bF = bE + ej
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	bG = bF + ek
	el = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	bH = bG + el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	bI = bH + em
	en = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	bJ = bI + en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	bK = bJ + eo
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	X = bK + ep
	bL = X + (bK + (bJ + (bI + (bH + (bG + (bF + (bC + bE)))))))
	bM = h + 8
	if bM != w+x {
		h = bM
		bC = bL
		bD = X
		goto U
	}
	Y = bL
	Z = X
f:
	bN = 65521
	eq = base.I32_rem_u_s(Z, bN)
	er = base.I32_rem_u_s(Y, bN)
	bO = er
	bP = eq
	goto w
O:
	w = o
	R = t
	S = u
	x = s
	goto Q
R:
	bB = x
	V = R
	W = S
	goto T
x:
	ad = ab
	bT = ac
	bU = bR
	bV = bS
V:
	bW = bU
	bX = bV
	ae = -5552
W:
	f = ad + ae
	es = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))))
	bY = bX + es
	et = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	bZ = bY + et
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	b0 = bZ + eu
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))))
	b1 = b0 + ev
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
	b2 = b1 + ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	b3 = b2 + ex
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))))
	b4 = b3 + ey
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	b5 = b4 + ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	b6 = b5 + eA
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	b7 = b6 + eB
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	b8 = b7 + eC
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	b9 = b8 + eD
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	ca = b9 + eE
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))))
	cb = ca + eF
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	cc = cb + eG
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	af = cc + eH
	cd = bY + bW + bZ + b0 + b1 + b2 + b3 + b4 + b5 + b6 + b7 + b8 + b9 + ca + cb + cc + af
	ce = ae + 16
	if ce != 0 {
		bW = cd
		bX = af
		ae = ce
		goto W
	}
	cf = 65521
	cg = base.I32_rem_u_s(cd, cf)
	ch = base.I32_rem_u_s(af, cf)
	ci = 5552
	cj = ad + ci
	ag = bT - ci
	if 5551 < uint32(ag) {
		ad = cj
		bT = ag
		bU = cg
		bV = ch
		goto V
	}
	y = cj
	p = ag
	z = cg
	A = ch
	goto y
z:
	if uint32(p) < 16 {
		goto X
	}
	ck = y + p&8176
	d = y
	cl = z
	cm = A
Y:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cn = cm + eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	co = cn + eJ
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	cp = co + eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	cq = cp + eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	cr = cq + eM
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	cs = cr + eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ct = cs + eO
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	cu = ct + eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	cv = cu + eQ
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	cw = cv + eR
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	cx = cw + eS
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	cy = cx + eT
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	cz = cy + eU
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	cA = cz + eV
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	cB = cA + eW
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	B = cB + eX
	ah = cn + cl + co + cp + cq + cr + cs + ct + cu + cv + cw + cx + cy + cz + cA + cB + B
	cC = d + 16
	if cC != ck {
		d = cC
		cl = ah
		cm = B
		goto Y
	}
	cD = p & 15
	if cD == 0 {
		ap = ah
		aq = B
		goto g
	}
	C = cD
	ai = ah
	aj = B
	D = ck
Z:
	cE = C & 7
	if cE == 0 {
		goto aa
	}
	ak = D
	cF = ai
	cG = aj
	cH = cE
ab:
	cI = 1
	cJ = ak + cI
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = cG + eY
	cK = al + cF
	cL = cH - cI
	if cL != 0 {
		ak = cJ
		cF = cK
		cG = al
		cH = cL
		goto ab
	}
	cM = cJ
	am = cK
	an = al
ac:
	if uint32(C) < 8 {
		ap = am
		aq = an
		goto g
	}
	i = cM
	cN = am
	cO = an
ad:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cP = cO + eZ
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cQ = cP + e0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	cR = cQ + e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cS = cR + e2
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	cT = cS + e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cU = cT + e4
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	cV = cU + e5
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	ao = cV + e6
	cW = ao + (cV + (cU + (cT + (cS + (cR + (cQ + (cN + cP)))))))
	cX = i + 8
	if cX != C+D {
		i = cX
		cN = cW
		cO = ao
		goto ad
	}
	ap = cW
	aq = ao
g:
	cY = 65521
	e7 = base.I32_rem_u_s(aq, cY)
	e8 = base.I32_rem_u_s(ap, cY)
	cZ = e8
	c0 = e7
	goto A
X:
	C = p
	ai = z
	aj = A
	D = y
	goto Z
aa:
	cM = D
	am = ai
	an = aj
	goto ac
B:
	e9 = 25711524
	fa = *(*int32)(unsafe.Add(a, _consts[28]))
	if c3 != -1 {
		goto ae
	}
	E = fa
af:
	*(*int32)(unsafe.Add(a, _consts[28])) = E
	c4 = *(*int32)(unsafe.Add(a, _consts[30]))
	if c4 == 0 {
		goto ag
	}
	c6 = c4
ah:
	if uint32(E) <= 76 {
		goto ai
	}
	c7 = 0
aj:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[31]))))
	fc = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	fd = Fn27883(m, fb+24459168, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn4144(m, 2, 9314564, b+32)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ff&64 != 0 {
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	c8 = fg - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto h
	}
	Fn9443(m, j)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
h:
	fi = Fn12030(m, k)
	a = m.M
	Fn9443(m, l)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = m.G0
	as = fk - 16
	m.G0 = as
	c9 = Fn27799(m, g, as+12, 25711556, 25711560, 1)
	a = m.M
	if c9 == -1 {
		goto ak
	}
	fl = *(*int32)(unsafe.Add(a, _consts[48]))
	fm = Fn27795(m, c9, fl)
	a = m.M
al:
	m.G0 = as + 16
	Fn9443(m, g)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto b
ae:
	E = 6
	goto af
ag:
	c5 = 25711880
	*(*int32)(unsafe.Add(a, _consts[30])) = c5
	c6 = c5
	goto ah
ai:
	c7 = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[28])) = 44
	goto al
C:
	db = *(*int32)(unsafe.Add(a, _consts[28]))
	dc = *(*int32)(unsafe.Add(a, _consts[30]))
	if dc == 0 {
		goto am
	}
	de = dc
an:
	if uint32(db) <= 76 {
		goto ao
	}
	df = 0
ap:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(df<<1)+uint32(_consts[31]))))
	fu = *(*int32)(unsafe.Add(a, uint32(de)+20))
	fv = Fn27883(m, ft+24459168, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn4144(m, 2, 9314603, b+16)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto D
am:
	dd = 25711880
	*(*int32)(unsafe.Add(a, _consts[30])) = dd
	de = dd
	goto an
ao:
	df = db
	goto ap
}
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, i, j, v, w, x, y, z, A, B, d, k, C, l, D int32
	var E, e, F, G, f, H, I, g, J, K, n, L, o, b, N, O int32
	var p, q, P, r, Q, R, s, t, S, h int32
	u = m.G0
	c = u - 16
	m.G0 = c
	i = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v == 0 {
		h = i
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w <= l1 {
		h = i
		goto c
	}
	x = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	z = Fn11261(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = B + l1*96
	k = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if l&1 != 0 {
		goto f
	}
	e = l
g:
	if e&2 != 0 {
		goto h
	}
	f = e
i:
	if f&8 != 0 {
		goto j
	}
	g = f
k:
	if g&4 != 0 {
		goto l
	}
	n = g
m:
	if n&16 != 0 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(d)+84))
	switch o {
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
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	default:
		p = o
	case 16:
		goto E
	case 242:
		goto F
	case 245:
		goto G
	case 246:
		goto H
	case 247:
		goto I
	case 248:
		goto J
	case 249:
		goto K
	case 250:
		goto L
	case 251:
		goto M
	case 252:
		goto N
	case 253:
		goto O
	case 254:
		b = 9097505
		goto a
	case 255:
		goto P
	}
Q:
	q = p - 1
	if uint32(q) <= 15 {
		goto R
	}
	r = 2
S:
	Fn9577(m, l2, 8809039, 8, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn9584(m, l2, 8537559, 5, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s != 0 {
		goto T
	}
	t = 9357320
U:
	Fn9582(m, l2, 8838654, 5, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	h = 0
c:
	m.G0 = c + 16
	return h
b:
	return 0
d:
	Fn9582(m, l2, 8771833, 9, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
f:
	Fn9597(m, c, 8710402)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+72))
	e = E
	goto g
h:
	Fn9597(m, c, 8406777)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	f = G
	goto i
j:
	Fn9597(m, c, 8407447)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+72))
	g = I
	goto k
l:
	Fn9597(m, c, 8407088)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+72))
	n = K
	goto m
n:
	Fn9597(m, c, 8992729)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto o
a:
	Fn9582(m, l2, 8809326, 11, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+84))
	p = O
	goto Q
v:
	b = 9082591
	goto a
N:
	b = 9131526
	goto a
M:
	b = 9131361
	goto a
L:
	b = 9131337
	goto a
K:
	b = 9131121
	goto a
B:
	b = 9110994
	goto a
A:
	b = 9111120
	goto a
G:
	b = 9070356
	goto a
F:
	b = 9055248
	goto a
D:
	b = 9106672
	goto a
z:
	b = 9106698
	goto a
I:
	b = 9077210
	goto a
J:
	b = 9029249
	goto a
C:
	b = 9063811
	goto a
w:
	b = 9065964
	goto a
P:
	b = 9009117
	goto a
H:
	b = 9085535
	goto a
p:
	b = 9085538
	goto a
u:
	b = 9114152
	goto a
t:
	b = 9031042
	goto a
y:
	b = 9182872
	goto a
x:
	b = 9095857
	goto a
s:
	b = 9095861
	goto a
r:
	b = 9022154
	goto a
E:
	b = 9028390
	goto a
q:
	b = 9009946
	goto a
O:
	b = 9096342
	goto a
R:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))))
	r = P
	goto S
T:
	t = s
	goto U
}
func Fn5577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, n, af, i, z, ag, c, A, B, o, C, t, j, ah, ai int32
	var aj, ak, al, p, am, D, e, E, an, u, ao, F, k, G, d, ap int32
	var H, I, J, aq, K, ar, L, as, N, at, au, av, aw, O, ax, P int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, q, aM int32
	var aN, aO, aP, v, Q, aQ, R, S, T, w, f, x, l, U, y, V int32
	var W, r, s, X, Y, aR, Z, aa, aS, aT, ab, aU, aV, ac, aW, aX int32
	var aY, aZ, a0, a1, g, a2, ad, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, h int32
	ae = m.G0
	b = ae - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	i = -1
	if n == 0 {
		h = i
		goto b
	}
	z = l1 + 16
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = base.I32_rem_u_s(ag, A)
	o = 0
	C = c
	t = A
i:
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(B) < uint32(o) {
		p = t
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ah+o) <= uint32(B) {
		p = t
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = Fn5550(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	p = al
e:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = am + o
	if uint32(D) < uint32(p) {
		o = D
		C = j
		t = p
		goto i
	}
k:
	E = 0
	Fn8929(m, E, 2, 8839801, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = i
b:
	m.G0 = b + 80
	return h
l:
	u = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if u == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = u + 16
	k = ao
n:
	G = k + n
	d = Fn9490(m, G&-8+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = d + 16
	if k != 0 {
		goto o
	}
p:
	if n != 0 {
		goto q
	}
r:
	I = l2 + 16
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aq != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	K = Fn11418(m, 8820396, 22)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if K <= 0 {
		goto u
	}
	N = K
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	av = Fn5476(m, e, 0, b+68, 9014816, 8554360, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O&64 != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	if O&128 != 0 {
		goto w
	}
	Fn9443(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	az = Fn11418(m, 8929654, 29)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aB == 1 {
		goto x
	}
y:
	ac = 0
	Fn8929(m, ac, 2, 8890175, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9443(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = i
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto l
	}
	goto k
a:
	return 0
m:
	F = 22814576
	k = 17
	goto n
o:
	base.MemoryCopy(m, H, F, k)
	goto p
q:
	base.MemoryCopy(m, k+H, z, n)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = J
	*(*int32)(unsafe.Add(a, uint32(b+60))) = I
	goto t
u:
	L = 0
	Fn8929(m, L, 8, 8553912, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 1440
	goto v
w:
	Fn28045(m, d)
	a = m.M
	goto c
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = Fn5451(m, e, aZ, av)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 <= a0 {
		goto z
	}
A:
	ad = 0
	Fn8929(m, ad, 2, 8596610, ad)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9443(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = i
	goto b
x:
	aC = Fn11418(m, 8807245, 25)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = Fn5476(m, e, 0, b+76, 9029883, 9053415, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = Fn5451(m, e, aH, aF)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		goto B
	}
	q = Fn5463(m, e, b+72)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9443(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if q != 0 {
		goto C
	}
D:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aP)
E:
	ab = 0
	Fn8929(m, ab, 2, 8918965, ab)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aV != 0 {
		goto f
	}
	goto y
C:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if v == aQ {
		goto F
	}
	aa = 1
G:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(aa == 0))
	Fn9443(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aT != 0 {
		goto g
	}
	goto E
B:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9443(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto D
F:
	R = Q + 16
	if v == 0 {
		goto H
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if S == 0 {
		goto I
	}
	T = 1
	w = q + T
	f = R
	x = v - T
	l = S
J:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != U {
		r = f
		s = l
		goto d
	}
	if U == 0 {
		r = f
		s = l
		goto d
	}
	if x == 0 {
		r = f
		s = l
		goto d
	}
	y = 1
	V = f + y
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if W != 0 {
		w = w + y
		f = V
		x = x - y
		l = W
		goto J
	}
	r = V
	s = 0
d:
	X = r
	Y = s
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = Y - aR
L:
	aa = Z
	goto G
H:
	Z = 0
	goto L
I:
	X = R
	Y = 0
	goto K
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9443(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 != 3 {
		goto h
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if a9^20267|(ba^75) != 0 {
		goto h
	}
	Fn9443(m, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = 0
	goto b
z:
	g = Fn5463(m, e, b+76)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if g != 0 {
		goto M
	}
	goto A
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn8929(m, 0, 2, 8571189, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	h = i
	goto b
}
func Fn5841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b7, d, B, c, b8, g, b9, aJ, ca, F, aK, aL, G, H, aM int32
	var aN, cb, aO, aP, aQ, aR, aS, aT, aU, e, f, aV, aW, cc, aX, aY int32
	var cd, aZ, a0, ce, a1, a2, cf, a3, a4, I, l, a5, cg, ch, ci, a6 int32
	var cj, C, ck, cl, cm, cn, b, co, a7, a8, Z, n, aa, o, ab, cp int32
	var cq, ac, a9, ba, bb, J, K, cr, cs, ct, bc, bd, ad, p, ae, q int32
	var af, cu, cv, ag, be, bf, bg, L, N, cw, cx, cy, bh, bi, bj, ah int32
	var r, ai, s, aj, cz, cA, ak, bk, bl, bm, O, P, cB, cC, cD, bn int32
	var bo, al, t, am, u, an, cE, cF, ao, bp, bq, br, Q, R, cG, cH int32
	var cI, bs, bt, bu, ap, v, aq, w, ar, cJ, cK, as, bv, bw, bx, S int32
	var T, cL, cM, cN, by, bz, at, x, au, y, av, cO, cP, aw, bA, bB int32
	var bC, U, V, cQ, cR, cS, bD, bE, ax, z, ay, A, az, cT, cU, aA int32
	var bF, bG, bH, W, X, cV, cW, cX, i, cY, bI, bJ, bK, aB, aC, bL int32
	var cZ, bM, c0, bN, aD, bO, aE, c1, bP, bQ, bR, aF, aG, bS, c2, bT int32
	var c3, bU, aH, bV, aI, bW, Y, bX, c4, bY, c5, D, bZ, c6, E, c7 int32
	var c8, c9, da, j, db, b0, dc, b1, dd, b2, b3, de, df, b4, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, k, dr, ds, dt, b5, du, b6 int32
	var dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD int64
	_ = dl
	h = 0
	b7 = m.G0
	d = b7 - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c <= 1 {
		goto u
	}
	g = Fn9490(m, c<<4)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[50]))
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if uint32(ca) < uint32(c) {
		I = -1
		goto d
	}
	F = 0
	if c == F {
		I = F
		goto d
	}
	aK = aJ + 48
	aL = c & 3
	if aL == 0 {
		goto v
	}
	G = g
	H = aK
	aM = aL
w:
	dz = *(*int64)(unsafe.Add(a, uint32(H)))
	aN = 8
	cb = *(*int32)(unsafe.Add(a, uint32(H+aN)))
	*(*int32)(unsafe.Add(a, uint32(G+aN))) = cb
	*(*int64)(unsafe.Add(a, uint32(G))) = dz
	aO = 16
	aP = H + aO
	aQ = G + aO
	aR = aM - 1
	if aR != 0 {
		G = aQ
		H = aP
		aM = aR
		goto w
	}
	aS = aQ
	aT = aP
	aU = c & -4
x:
	if uint32(c) < 4 {
		I = F
		goto d
	}
	e = aS
	f = aT
	aV = aU
y:
	dA = *(*int64)(unsafe.Add(a, uint32(f)))
	aW = 8
	cc = *(*int32)(unsafe.Add(a, uint32(f+aW)))
	*(*int32)(unsafe.Add(a, uint32(e+aW))) = cc
	*(*int64)(unsafe.Add(a, uint32(e))) = dA
	aX = 16
	dB = *(*int64)(unsafe.Add(a, uint32(f+aX)))
	aY = 24
	cd = *(*int32)(unsafe.Add(a, uint32(f+aY)))
	*(*int32)(unsafe.Add(a, uint32(e+aY))) = cd
	*(*int64)(unsafe.Add(a, uint32(e+aX))) = dB
	aZ = 32
	dC = *(*int64)(unsafe.Add(a, uint32(f+aZ)))
	a0 = 40
	ce = *(*int32)(unsafe.Add(a, uint32(f+a0)))
	*(*int32)(unsafe.Add(a, uint32(e+a0))) = ce
	*(*int64)(unsafe.Add(a, uint32(e+aZ))) = dC
	a1 = 48
	dD = *(*int64)(unsafe.Add(a, uint32(f+a1)))
	a2 = 56
	cf = *(*int32)(unsafe.Add(a, uint32(f+a2)))
	*(*int32)(unsafe.Add(a, uint32(e+a2))) = cf
	*(*int64)(unsafe.Add(a, uint32(e+a1))) = dD
	a3 = -64
	a4 = aV - 4
	if a4 != 0 {
		e = e - a3
		f = f - a3
		aV = a4
		goto y
	}
	I = F
d:
	if I != -1 {
		goto z
	}
A:
	Fn9443(m, g)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
e:
	m.G0 = d + 16
	return
u:
	Fn9522(m)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		goto e
	}
a:
	return
B:
	Fn5445(m, d, c-1, 9084242, 3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a6 = g + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cj == 6 {
		goto C
	}
	cm = Fn11655(m, a6)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	b = cm
o:
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch co - 3 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	default:
	}
c:
	i = 1
b:
	Fn5484(m, d, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bI == 7 {
		goto I
	}
	bP = bI
J:
	if bP != 3 {
		Y = 4235
		goto p
	}
	bQ = b + 16
	bR = 9095341
	if bQ == bR {
		goto K
	}
	aF = bQ
	aG = bR
	bS = 3
L:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[51]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[51]))))
	if bT == bU {
		goto M
	}
	aI = bT - bU
q:
	if aI != 0 {
		goto N
	}
	bW = 4253
O:
	Y = bW
p:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bX&64 != 0 {
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	if bY != 0 {
		goto f
	}
	if bX&128 != 0 {
		goto P
	}
	Fn9443(m, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
f:
	if c != 2 {
		goto Q
	}
R:
	b3 = int32(uint32(a5&32768) >> 15)
	if i != 0 {
		goto S
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de)+120)))
	b4 = base.B2i32(df != 1)
T:
	*(*uint16)(unsafe.Add(a, uint32(B-83304))) = uint16(b4)
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = Fn5914(m, l, b3, dg, dh, -1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di < 0 {
		goto U
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(do)+120)))
	if dp != 1 {
		goto V
	}
	k = Fn9464(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+172)))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dt)
	b5 = B - 17756
	du = *(*int32)(unsafe.Add(a, uint32(b5)))
	if du == 0 {
		goto W
	}
	b6 = B - 17752
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b6))) = k
r:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9443(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto e
v:
	aS = g
	aT = aK
	aU = c
	goto x
z:
	l = B - 83312
	a5 = Fn5842(m, l, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if 0 <= a5 {
		goto B
	}
	goto A
C:
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ck&64 != 0 {
		b = C
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cl + 1
	b = C
	goto o
G:
	bD = 9089868
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if bE != 0 {
		goto X
	}
	bH = bD
Y:
	W = bH
	X = 0
g:
	cV = Fn27873(m, X)
	a = m.M
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cX = Fn27873(m, cW)
	a = m.M
	if cV-cX != 0 {
		goto c
	}
	i = h
	goto b
D:
	bs = b + 16
	bt = 9031340
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bu != 0 {
		goto Z
	}
	bx = bt
aa:
	S = bx
	T = 0
h:
	cL = Fn27873(m, T)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cN = Fn27873(m, cM)
	a = m.M
	if cL-cN == 0 {
		i = h
		goto b
	}
	by = 9095341
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bz != 0 {
		goto ab
	}
	bC = by
ac:
	U = bC
	V = 0
i:
	cQ = Fn27873(m, V)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cS = Fn27873(m, cR)
	a = m.M
	if cQ-cS == 0 {
		i = h
		goto b
	}
	goto c
H:
	bh = b + 16
	bi = 9060529
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bj != 0 {
		goto ad
	}
	bm = bi
ae:
	O = bm
	P = 0
j:
	cB = Fn27873(m, P)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cD = Fn27873(m, cC)
	a = m.M
	if cB-cD == 0 {
		i = h
		goto b
	}
	bn = 9040683
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bo != 0 {
		goto af
	}
	br = bn
ag:
	Q = br
	R = 0
k:
	cG = Fn27873(m, R)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cI = Fn27873(m, cH)
	a = m.M
	if cG-cI != 0 {
		goto c
	}
	i = h
	goto b
F:
	bc = 9041822
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if bd != 0 {
		goto ah
	}
	bg = bc
ai:
	L = bg
	N = 0
l:
	cw = Fn27873(m, N)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cy = Fn27873(m, cx)
	a = m.M
	if cw-cy != 0 {
		goto c
	}
	i = h
	goto b
E:
	a7 = 9021096
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if a8 != 0 {
		goto aj
	}
	bb = a7
ak:
	J = bb
	K = 0
m:
	cr = Fn27873(m, K)
	a = m.M
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ct = Fn27873(m, cs)
	a = m.M
	if cr-ct != 0 {
		goto c
	}
	i = h
	goto b
aj:
	Z = b + 17
	n = a7
	aa = 3
	o = a8
al:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ab == 0 {
		J = n
		K = o
		goto m
	}
	if aa == 0 {
		J = n
		K = o
		goto m
	}
	if o != ab {
		goto am
	}
an:
	ac = 1
	a9 = n + ac
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ba != 0 {
		Z = Z + ac
		n = a9
		aa = aa - ac
		o = ba
		goto al
	}
	bb = a9
	goto ak
am:
	cp = Fn27873(m, o)
	a = m.M
	cq = Fn27873(m, ab)
	a = m.M
	if cp != cq {
		J = n
		K = o
		goto m
	}
	goto an
ah:
	ad = b + 17
	p = bc
	ae = 4
	q = bd
ao:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af == 0 {
		L = p
		N = q
		goto l
	}
	if ae == 0 {
		L = p
		N = q
		goto l
	}
	if q != af {
		goto ap
	}
aq:
	ag = 1
	be = p + ag
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bf != 0 {
		ad = ad + ag
		p = be
		ae = ae - ag
		q = bf
		goto ao
	}
	bg = be
	goto ai
ap:
	cu = Fn27873(m, q)
	a = m.M
	cv = Fn27873(m, af)
	a = m.M
	if cu != cv {
		L = p
		N = q
		goto l
	}
	goto aq
ad:
	ah = b + 17
	r = bi
	ai = 6
	s = bj
ar:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aj == 0 {
		O = r
		P = s
		goto j
	}
	if ai == 0 {
		O = r
		P = s
		goto j
	}
	if s != aj {
		goto as
	}
at:
	ak = 1
	bk = r + ak
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bl != 0 {
		ah = ah + ak
		r = bk
		ai = ai - ak
		s = bl
		goto ar
	}
	bm = bk
	goto ae
as:
	cz = Fn27873(m, s)
	a = m.M
	cA = Fn27873(m, aj)
	a = m.M
	if cz != cA {
		O = r
		P = s
		goto j
	}
	goto at
af:
	al = b + 17
	t = bn
	am = 6
	u = bo
au:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if an == 0 {
		Q = t
		R = u
		goto k
	}
	if am == 0 {
		Q = t
		R = u
		goto k
	}
	if u != an {
		goto av
	}
aw:
	ao = 1
	bp = t + ao
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bq != 0 {
		al = al + ao
		t = bp
		am = am - ao
		u = bq
		goto au
	}
	br = bp
	goto ag
av:
	cE = Fn27873(m, u)
	a = m.M
	cF = Fn27873(m, an)
	a = m.M
	if cE != cF {
		Q = t
		R = u
		goto k
	}
	goto aw
Z:
	ap = b + 17
	v = bt
	aq = 2
	w = bu
ax:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ar == 0 {
		S = v
		T = w
		goto h
	}
	if aq == 0 {
		S = v
		T = w
		goto h
	}
	if w != ar {
		goto ay
	}
az:
	as = 1
	bv = v + as
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bw != 0 {
		ap = ap + as
		v = bv
		aq = aq - as
		w = bw
		goto ax
	}
	bx = bv
	goto aa
ay:
	cJ = Fn27873(m, w)
	a = m.M
	cK = Fn27873(m, ar)
	a = m.M
	if cJ != cK {
		S = v
		T = w
		goto h
	}
	goto az
ab:
	at = b + 17
	x = by
	au = 2
	y = bz
aA:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if av == 0 {
		U = x
		V = y
		goto i
	}
	if au == 0 {
		U = x
		V = y
		goto i
	}
	if y != av {
		goto aB
	}
aC:
	aw = 1
	bA = x + aw
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bB != 0 {
		at = at + aw
		x = bA
		au = au - aw
		y = bB
		goto aA
	}
	bC = bA
	goto ac
aB:
	cO = Fn27873(m, y)
	a = m.M
	cP = Fn27873(m, av)
	a = m.M
	if cO != cP {
		U = x
		V = y
		goto i
	}
	goto aC
X:
	ax = b + 17
	z = bD
	ay = 5
	A = bE
aD:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if az == 0 {
		W = z
		X = A
		goto g
	}
	if ay == 0 {
		W = z
		X = A
		goto g
	}
	if A != az {
		goto aE
	}
aF:
	aA = 1
	bF = z + aA
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bG != 0 {
		ax = ax + aA
		z = bF
		ay = ay - aA
		A = bG
		goto aD
	}
	bH = bF
	goto Y
aE:
	cT = Fn27873(m, A)
	a = m.M
	cU = Fn27873(m, az)
	a = m.M
	if cT != cU {
		W = z
		X = A
		goto g
	}
	goto aF
I:
	bJ = b + 16
	bK = 9060529
	if bJ == bK {
		goto aG
	}
	aB = bJ
	aC = bK
	bL = 7
aH:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[51]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[51]))))
	if bM == bN {
		goto aI
	}
	aE = bM - bN
s:
	if aE == 0 {
		Y = 4252
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bP = c1
	goto J
aG:
	aE = 0
	goto s
aJ:
	aE = 0
	goto s
aI:
	aD = 1
	bO = bL - aD
	if bO != 0 {
		aB = aB + aD
		aC = aC + aD
		bL = bO
		goto aH
	}
	goto aJ
K:
	aI = 0
	goto q
aK:
	aI = 0
	goto q
M:
	aH = 1
	bV = bS - aH
	if bV != 0 {
		aF = aF + aH
		aG = aG + aH
		bS = bV
		goto L
	}
	goto aK
N:
	bW = 4235
	goto O
P:
	Fn28045(m, b)
	a = m.M
	goto f
Q:
	D = g + 32
	bZ = c - 2
aL:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if c6 == 6 {
		goto aM
	}
	c9 = Fn11655(m, D)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	j = c9
t:
	Fn5484(m, d, j)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b0&64 != 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = dc - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto n
	}
	if b0&128 != 0 {
		goto aN
	}
	Fn9443(m, j)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
n:
	b2 = bZ - 1
	if b2 != 0 {
		D = D + 16
		bZ = b2
		goto aL
	}
	goto R
aM:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if c7&64 != 0 {
		j = E
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c8 + 1
	j = E
	goto t
aN:
	Fn28045(m, j)
	a = m.M
	goto n
S:
	b4 = 0
	goto T
U:
	dk = *(*int32)(unsafe.Add(a, _consts[52]))
	dl = Fn9987(m, dk, 8885787, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
V:
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto r
W:
	*(*int32)(unsafe.Add(a, uint32(b5))) = k
	*(*int32)(unsafe.Add(a, uint32(B-17752))) = k
	goto r
}
func Fn6522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, p, d, am, g, q, an, r, n, s, h, ao, c, ap, aq, t int32
	var u, i, ar, as, at, au, av, aw int32
	var v, w, o, x, j, y, e, z, A, f, B, k, C, D, E, l int64
	_ = at
	F = m.G0
	b = F - 96
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 84
	H = Fn9565(m, G, 8711170, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L <= 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q <= 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U <= 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 32 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(ae) <= 524287 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(ai) <= 16777215 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = Fn9490(m, p&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w = int64(*(*int32)(unsafe.Add(a, uint32(b)+76)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	n = base.I32_wrap_i64(o)
	if n != 0 {
		goto o
	}
p:
	if 4294967296 <= uint64(o|v) {
		goto q
	}
	if 16 <= uint64(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
	i = -1
c:
	if i != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(g+av))) = uint8(aw)
b:
	m.G0 = b + 96
	return
a:
	return
f:
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6481(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	Fn9538(m, 1, 9213396, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6481(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	Fn9538(m, 4, 9213396, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6481(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	Fn9538(m, 5, 9213396, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6481(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	Fn11872(m, 2, 8878012, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	Fn9538(m, 3, 8749015, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6481(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 524288
	Fn9538(m, 4, 8956932, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6481(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16777216
	Fn9538(m, 5, 8956932, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn6481(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
o:
	base.MemoryFill(m, g, int32(0), n)
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[28])) = 22
	i = -1
	goto c
r:
	x = 32768
	if uint64(w) <= uint64(x) {
		goto t
	}
	j = w
u:
	if uint64(base.I64_extend_i32_u(int32(uint32(r)>>5))) <= uint64(j) {
		goto v
	}
	A = int64(uint64(j) >> 6)
	f = 2
w:
	if int64(uint64(A)>>(uint(f-1)%64)) == 0 {
		goto x
	}
	s = 1
	if int64(uint64(A)>>(uint(f)%64)) == 0 {
		l = f
		h = s
		goto d
	}
	B = f + 2
	if B != 64 {
		f = B
		goto w
	}
	l = 63
	h = s
d:
	if g == q {
		goto y
	}
	ao = m.G0
	c = ao - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	ap = Fn27568(m, c+4, q, base.I32_wrap_i64(v), an, 32, int64(1)<<(uint(l)%64), 8, h, g, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	t = c + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	m.G0 = c + 16
	i = ap
	goto c
x:
	l = f - 1
	h = 1
	goto d
e:
	C = 1073741823
	D = int64(uint64(int64(uint64(j)>>2)) >> (uint(k) % 64))
	if uint64(C) <= uint64(D) {
		goto B
	}
	E = D
C:
	l = k
	h = int32(uint32(base.I32_wrap_i64(E)) >> 3)
	goto d
D:
	k = e - 1
	goto e
t:
	j = x
	goto u
v:
	y = base.I64_extend_i32_u(int32(uint32(r) >> 11))
	e = 2
E:
	if int64(uint64(y)>>(uint(e-1)%64)) == 0 {
		goto D
	}
	if int64(uint64(y)>>(uint(e)%64)) == 0 {
		k = e
		goto e
	}
	z = e + 2
	if z != 64 {
		e = z
		goto E
	}
	k = 63
	goto e
B:
	E = C
	goto C
y:
	*(*int32)(unsafe.Add(a, _consts[28])) = 28
	i = -1
	goto c
z:
	Fn28045(m, u)
	a = m.M
	goto A
s:
	Fn9443(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[54]))
	at = Fn9987(m, as, 8591181, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, d, l, n, u, o, v, i, e, j, aa, ab, w, x int32
	var y, z, ac, ad, ae, af, f, A, p, B, q, ag, r, ah, ai, C int32
	var aj, D, k, E, F, G, g, ak, al, am, H, an, I, J, ao, K int32
	var s, h, ap, aq, ar, L, as, N, O, P, t, at, au, av, Q, aw int32
	var R, S, ax, ay, az, T, U, aA, V, W, aB, aC, aD, X, c, aE int32
	var aF int32
	_, _, _, _ = ah, al, aq, au
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch Z - 6 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T == 10 {
		goto i
	}
	V = l2
	W = T
j:
	switch W&255 - 2 {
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
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8, 9, 13, 15:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 14:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	default:
		X = 8710982
	}
z:
	c = X
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn11880(m, 8681203, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
c:
	m.G0 = b + 96
	return
h:
	Fn7675(m, l0, l1, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto A
	}
B:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = o + 16
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if i != 0 {
		goto C
	}
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto E
	}
	r = d
F:
	ah = Fn11745(m, l0, r, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aj
	k = r
	E = C
G:
	if d != 0 {
		goto H
	}
I:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	g = k + 2
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) <= uint32(g) {
		goto J
	}
	I = G
	J = k
K:
	ao = 8250
	*(*uint16)(unsafe.Add(a, uint32(I+J)+16)) = uint16(ao)
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	s = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = s + g
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) <= uint32(h) {
		goto L
	}
	N = g
	O = K
M:
	if s != 0 {
		goto N
	}
O:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = h
	t = h + 2
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) <= uint32(t) {
		goto P
	}
	R = P
	S = h
Q:
	ax = 2573
	*(*uint16)(unsafe.Add(a, uint32(R+S)+16)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	Fn11882(m, 8517872, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto c
A:
	l = 0
R:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1+l+16))))
	if n < 33 {
		goto e
	}
	if n == 58 {
		goto e
	}
	if n&255 == 127 {
		goto e
	}
	u = l + 1
	if d != u {
		l = u
		goto R
	}
	goto B
C:
	e = 0
S:
	j = e + v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch aa {
	case 0:
		goto T
	default:
		f = 1
	case 10:
		goto U
	case 13:
		goto V
	}
d:
	A = e + f
	if uint32(A) < uint32(i) {
		e = A
		goto S
	}
	goto D
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	Fn11882(m, 8617063, b - -64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn11882(m, 8617203, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn11882(m, 8616994, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto c
U:
	if 2 <= uint32(i-e) {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn11882(m, 8617134, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
V:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ab != 10 {
		goto W
	}
	if uint32(i-e) < 3 {
		goto f
	}
	w = 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if x == 32 {
		f = w
		goto d
	}
	if x != 9 {
		goto f
	}
	f = w
	goto d
X:
	y = 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if z == 9 {
		f = y
		goto d
	}
	if z == 32 {
		f = y
		goto d
	}
	goto Y
b:
	return
E:
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = B + d
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(ag) {
		D = B
		k = q
		E = p
		goto G
	}
	r = q
	goto F
H:
	F = 16
	base.MemoryCopy(m, D+E+F, l1+F, d)
	goto I
J:
	al = Fn11745(m, l0, g, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = H
	J = an
	goto K
L:
	aq = Fn11745(m, l0, h, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = as
	O = L
	goto M
N:
	base.MemoryCopy(m, N+O+16, v, s)
	goto O
P:
	au = Fn11745(m, l0, t, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = Q
	S = aw
	goto Q
x:
	X = 8705109
	goto z
l:
	c = 8780740
	goto a
k:
	c = 8800673
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c = 8493992
	goto a
w:
	c = 8896023
	goto a
v:
	c = 8891287
	goto a
p:
	c = 8414685
	goto a
u:
	c = 8839066
	goto a
t:
	c = 8839331
	goto a
r:
	c = 8869551
	goto a
o:
	c = 8758555
	goto a
n:
	c = 8494133
	goto a
m:
	c = 8459864
	goto a
q:
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	c = aD + 16
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = U + 8
	W = aA
	goto j
}
func Fn7675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, w, c, g, j, x, d, k, l, y, z, f, n, h, A, o int32
	var B, e, p, q, r, C, s, t, D, E, F, u, b, G, H, v int32
	i = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = x
	k = i
	l = j
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y&4 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = z
	n = d + 24
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h != 0 {
		goto g
	}
h:
	v = l - 1
	if v != 0 {
		d = n
		k = f
		l = v
		goto d
	}
b:
	m.G0 = c + 32
	return
e:
	f = k
	n = d + 16
	goto f
g:
	if f != 0 {
		goto i
	}
	if h == 10 {
		goto j
	}
	e = d
	p = h
k:
	if p&255 != 6 {
		goto l
	}
	Fn7674(m, l0, l1, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	Fn11880(m, 8883837, c+16)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
c:
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	e = o + 8
	p = B
	goto k
l:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 10 {
		goto m
	}
	s = e
	t = q
n:
	switch t&255 - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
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
	case 8, 9, 13, 15:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 14:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	default:
		u = 8710982
	}
D:
	b = u
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn11880(m, 8881970, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto b
B:
	u = 8705109
	goto D
p:
	b = 8780740
	goto a
o:
	b = 8800673
	goto a
w:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b = 8493992
	goto a
A:
	b = 8896023
	goto a
z:
	b = 8891287
	goto a
t:
	b = 8414685
	goto a
y:
	b = 8839066
	goto a
x:
	b = 8839331
	goto a
v:
	b = 8869551
	goto a
s:
	b = 8758555
	goto a
r:
	b = 8494133
	goto a
q:
	b = 8459864
	goto a
u:
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b = F + 16
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = C
	goto n
}
func Fn7934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ar, b, K, w, as, x, at, au, L, N, av, g, y, aw, ax int32
	var O, ay, az, z, aA, aB, P, Q, aC, A, B, C, D, aD, aE, R int32
	var aF, aG, S, T, c, h, E, F, aH, aI, aJ, aK, aL, l, d, aM int32
	var G, U, V, f, W, i, aN, n, X, o, Y, Z, r, aa, aO, H int32
	var ab, s, e, I, J, j, k, aP, p, ac, q, ad, ae, t, af, aQ int32
	var u, ag, ah, aR, ai, aj, ak, al, am, an, ao, ap, aq, aS int32
	v = 0
	ar = m.G0
	b = ar - 16
	m.G0 = b
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-5) <= 4294967292 {
		goto i
	}
	x = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 6 {
		goto j
	}
	L = 1
	N = Fn9547(m, x, L)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N == 0 {
		ai = x
		aj = L
		goto e
	}
	g = N
k:
	y = l0 - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw == 4 {
		goto l
	}
	O = 2
	ay = Fn9553(m, y, b+12, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		S = y
		T = O
		goto m
	}
n:
	if w == 2 {
		goto o
	}
	z = l0 + 80
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aA == 6 {
		goto p
	}
	P = 3
	Q = Fn9547(m, z, P)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if Q == 0 {
		ai = z
		aj = P
		goto e
	}
	A = Q
q:
	B = A + 16
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if w != 4 {
		c = C
		h = B
		goto c
	}
	D = l0 + 96
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aD == 4 {
		goto r
	}
	R = 4
	aF = Fn9553(m, D, b+8, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		c = C
		h = B
		goto c
	}
	S = D
	T = R
m:
	ak = S
	al = T
	am = 0
s:
	an = am
	ao = ak
	ap = al
	aq = 9
t:
	Fn9530(m, aq, ap, 0, an, ao)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	Fn9529(m, 2, 4)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		an = 0
		ao = v
		ap = v
		aq = K
		goto t
	}
a:
	return
e:
	ak = ai
	al = aj
	am = 4
	goto s
j:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	g = au
	goto k
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= E {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aH&64 != 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	goto n
o:
	c = 1
	h = 9300121
	goto c
p:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aB
	goto q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	c = C
	h = B
	goto c
x:
	if c == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 3 <= uint32(aK) {
		goto z
	}
	l = E - F
	d = Fn9504(m, 1, F, l&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch U {
	case 0:
		f = l
		W = U
		goto f
	case 1:
		goto A
	case 2:
		goto B
	default:
		s = G
		e = v
	}
g:
	I = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != 0 {
		goto C
	}
D:
	j = s + J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	if e != 0 {
		goto E
	}
	ah = j
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+I))) = uint8(aR)
	goto b
u:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(F) < uint32(E) {
		goto x
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
y:
	Fn9543(m, 3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	Fn9538(m, 4, 9091189, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
f:
	if f != 0 {
		goto G
	}
	ab = G
H:
	s = ab
	e = W
	goto g
B:
	V = int32(uint32(l) >> 1)
	f = V
	W = l - V
	goto f
A:
	s = G
	e = l
	goto g
G:
	i = d + 16
	if c == 1 {
		goto I
	}
	if uint32(c) < uint32(f) {
		goto J
	}
	n = f
K:
	if n != 0 {
		goto L
	}
M:
	if f <= n {
		H = 0
		goto h
	}
	X = i + f
	o = n + i
N:
	Y = o - i
	Z = X - o
	if Y < Z {
		goto O
	}
	r = Z
P:
	if r != 0 {
		goto Q
	}
R:
	aa = o + r
	if uint32(aa) < uint32(X) {
		o = aa
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = aO
h:
	ab = H + f
	goto H
I:
	if f != 0 {
		goto S
	}
T:
	H = 0
	goto h
S:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, i, aN, f)
	goto T
J:
	n = c
	goto K
L:
	base.MemoryCopy(m, i, h, n)
	goto M
O:
	r = Y
	goto P
Q:
	base.MemoryCopy(m, o, i, r)
	goto R
C:
	base.MemoryCopy(m, s+I, g+16, J)
	goto D
E:
	k = j + I
	if c == 1 {
		goto U
	}
	if uint32(c) < uint32(e) {
		goto V
	}
	p = e
W:
	if p != 0 {
		goto X
	}
Y:
	if e <= p {
		u = j
		goto d
	}
	ac = e + k
	q = p + k
Z:
	ad = q - k
	ae = ac - q
	if ad < ae {
		goto aa
	}
	t = ae
ab:
	if t != 0 {
		goto ac
	}
ad:
	af = q + t
	if uint32(af) < uint32(ac) {
		q = af
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = aQ
d:
	ag = u + e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ah = ag
	goto F
U:
	if e == 0 {
		u = j
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, k, aP, e)
	u = j
	goto d
V:
	p = c
	goto W
X:
	base.MemoryCopy(m, k, h, p)
	goto Y
aa:
	t = ad
	goto ab
ac:
	base.MemoryCopy(m, q, k, t)
	goto ad
}
func Fn8283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, L, k, N, O, P, Q, R, g, x, S, T, U, n, V int32
	var W, X, Y, Z, aa, y, ab, ac, ad, o, z, p, ae, af, ag, ah int32
	var ai, aj, c, ak, al, A, am, an, ao, ap, aq, ar, B, as, at, au int32
	var q, C, av, aw, ax, ay, e, az, D, r, aA, aB, aC, aD, E, aE int32
	var aF, aG, aH, h, aI, aJ, s, t, F, l, u, aK, aL, f, aM, G int32
	var H, v, aN, aO, d, aP, aQ, aR, w, aS, aT, aU, aV, aW, aX, i int32
	var aY, aZ, I, a0, b, a1, j, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	_ = L
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto o
	}
	L = 23096680
	k = 0
	N = *(*int32)(unsafe.Add(a, _consts[55]))
	if N == 0 {
		g = k
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	if O == 0 {
		g = k
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	if P == 0 {
		g = k
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[58]))
	if Q == 0 {
		g = k
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[59]))
	g = base.B2i32(R != 0)
d:
	if g != 1 {
		goto p
	}
	if l0 == 0 {
		goto q
	}
	if l0 != 0 {
		goto r
	}
s:
	x = 2
	if l1 == 0 {
		b = x
		goto b
	}
	if l2 == 0 {
		b = x
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U != 0 {
		goto u
	}
	if l1 == 0 {
		goto v
	}
	y = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab != 0 {
		o = y
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ac != 0 {
		o = y
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = base.B2i32(ad != 0)
g:
	z = o
w:
	if z != 0 {
		goto x
	}
	c = 3
	ak = Fn8240(m, l0, l2, 23096680)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		b = c
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 0 {
		goto y
	}
	if A == 0 {
		goto z
	}
A:
	aq = Fn8239(m, l0, l1, 23096680)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		b = c
		goto b
	}
	if l0 == 0 {
		goto B
	}
	B = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as != 0 {
		q = B
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if at != 0 {
		q = B
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(au != 0)
h:
	C = q
C:
	if C == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if av == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aw == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
i:
	r = 0
F:
	if r != 0 {
		b = r
		goto b
	}
	aA = Fn8236(m, l0, 23096680)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto j
	}
	b = 3
b:
	Fn8272(m, l0, 23096680)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = b
e:
	a2 = m.G0
	m.G0 = a2 + 32
	return j
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j = 10
	goto e
q:
	j = 2
	goto e
r:
	base.MemoryFill(m, l0, int32(0), int32(84))
	goto s
t:
	Fn8272(m, l0, 23096680)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		j = 5
		goto e
	}
a:
	return 0
k:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bc
	j = 0
	goto e
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	n = 3
	V = Fn8240(m, l0, l1, 23096680)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = n
		goto b
	}
	X = Fn8239(m, l0, l1, 23096680)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		b = n
		goto b
	}
	Z = Fn8236(m, l0, 23096680)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		b = n
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a4
	goto k
l:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto k
v:
	z = 0
	goto w
x:
	p = 3
	ae = Fn8240(m, l0, l1, 23096680)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		b = p
		goto b
	}
	ag = Fn8239(m, l0, l1, 23096680)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		b = p
		goto b
	}
	ai = Fn8236(m, l0, 23096680)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		b = p
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a5
	goto l
f:
	Fn8243(m, l0, 23096680)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto l
j:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ba
	goto f
z:
	aC = Fn8239(m, l0, l2, 23096680)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if E == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aE != 0 {
		goto G
	}
	aG = 23096680
	aH = *(*int32)(unsafe.Add(a, _consts[55]))
	h = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, aG, 16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if h == 0 {
		v = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	s = h
	t = aJ
H:
	a8 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = a8
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if F == 0 {
		goto m
	}
	l = s
	u = F
I:
	aK = 23096680
	aL = *(*int32)(unsafe.Add(a, _consts[55]))
	f = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, aK, 16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if f == 0 {
		goto J
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a9
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	H = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if H != 0 {
		l = f
		u = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
m:
	v = 1
n:
	if v == 0 {
		b = c
		goto b
	}
	aN = Fn8236(m, l0, 23096680)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		b = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aP != 0 {
		goto K
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS != aT {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if aU != aV {
		goto c
	}
L:
	aW = 23096680
	aX = *(*int32)(unsafe.Add(a, _consts[55]))
	i = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, aW, 16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if i == 0 {
		I = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 9226931
	*(*int32)(unsafe.Add(a, uint32(i))) = 9226930
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
c:
	I = 1
M:
	if I == 0 {
		b = c
		goto b
	}
	goto j
y:
	if A != 0 {
		goto A
	}
	an = Fn8239(m, l0, l2, 23096680)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ap == 0 {
		a7 = *(*int64)(unsafe.Add(a, uint32(l2)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a7
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a6
	goto f
B:
	C = 0
	goto C
D:
	ax = 23096680
	ay = *(*int32)(unsafe.Add(a, _consts[55]))
	e = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, ax, 16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if e == 0 {
		r = 3
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	goto E
G:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = aF
	t = E
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	v = G
	goto n
K:
	if d == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ == aR {
		goto L
	}
	goto c
	goto c
}
func Fn8400(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, c, J, K, L, N, O, P, Q, p, R, S, T, l, U, V int32
	var W, X, Y, Z, aa, q, j, b, ab, ac, r, ad, s, ae, af, t int32
	var ag, e, ah, ai, aj, f, g, u, v, ak, al, am, an, w, n, ao int32
	var ap, aq, x, y, ar, as, at, au, av, z, A, B, aw, o, ax, ay int32
	var h, C, k, i, D, E, F, d, G, az, H, aA int32
	_, _, _, _, _ = S, U, W, Y, aa
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	K = Fn9565(m, J, 9289132, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O != 0 {
		goto f
	}
	Fn9543(m, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
a:
	return
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = Q - 16
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R != 0 {
		goto h
	}
	H = 0
	Fn11878(m, H, 8765324, H)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
h:
	S = 25697564
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	l = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = l
	U = 25697552
	V = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = l
	W = 25697568
	X = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = l
	Y = 25697572
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	aa = 25697560
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == 0 {
		d = -1
		goto b
	}
	if j == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != 0 {
		d = -1
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac != 0 {
		goto g
	}
	d = -1
b:
	*(*int32)(unsafe.Add(a, _consts[61])) = T
	*(*int32)(unsafe.Add(a, _consts[62])) = V
	*(*int32)(unsafe.Add(a, _consts[63])) = X
	*(*int32)(unsafe.Add(a, _consts[64])) = Z
	*(*int32)(unsafe.Add(a, _consts[65])) = q
	if q == 0 {
		goto i
	}
j:
	if d == 0 {
		goto k
	}
	G = 0
	Fn8929(m, G, 2, 8515429, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r != 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if s != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t != 0 {
		goto p
	}
q:
	if j != 0 {
		goto r
	}
	F = 0
s:
	d = F
	goto b
l:
	Fn13095(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto o
t:
	Fn12989(m, s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
p:
	Fn12983(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto q
r:
	if j != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = Fn13065(m, z, A, A+4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
		d = -1
		goto b
	}
w:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o != 0 {
		goto x
	}
y:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 0 {
		goto z
	}
A:
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8879
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	C = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if C == 0 {
		goto d
	}
	k = C
B:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 8879
	i = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if i == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8879
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	D = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if D != 0 {
		k = D
		goto B
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	F = E
	goto s
v:
	e = Fn12987(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto C
	}
D:
	f = e
E:
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8879
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if g == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8879
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	u = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if u != 0 {
		f = u
		goto E
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if v != 0 {
		goto F
	}
G:
	al = Fn13007(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	Fn12988(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w == 0 {
		d = -1
		goto b
	}
	n = Fn13055(m, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n == 0 {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = Fn13065(m, n, x, x+4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	if y != 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12983(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn12989(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d = -1
	goto b
C:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aj == 0 {
		goto e
	}
	goto D
F:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if e != 0 {
		goto I
	}
J:
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = v
	goto J
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12983(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = -1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(o)+200)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 8886
	goto y
z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ay == 0 {
		goto d
	}
	goto A
i:
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, a3, a4, g, n, b, F, a5, a6, v, G, a7, ab, ac, ad, w int32
	var a8, a9, ba, bb, ae, af, H, ag, ah, bc, bd, ai, I, be, aj, ak int32
	var J, bf, K, al, x, bg, am, bh, an, y, z, bi, bj, bk, bl, bm int32
	var o, bn, ao, bo, ap, L, bp, bq, aq, N, ar, br, bs, as, at, au int32
	var O, av, aw, ax, bt, ay, P, bu, bv, d, j, bw, bx, by, bz, bA int32
	var t, q, az, Q, bB, h, c, l, e, bC, bD, A, R, bE, aA, aB int32
	var aC, B, bF, bG, bH, bI, aD, aE, S, aF, aG, bJ, bK, aH, T, bL int32
	var aI, aJ, U, bM, V, aK, C, bN, aL, bO, aM, D, E, bP, bQ, bR int32
	var bS, bT, p, bU, aN, bV, aO, W, bW, bX, aP, X, aQ, bY, bZ, aR int32
	var aS, aT, Y, aU, aV, aW, b0, aX, Z, b1, b2, f, k, b3, b4, b5 int32
	var b6, b7, aY, aZ, a0, a1, i, b8, u, r, a2, aa, b9 int32
	_, _ = bi, bP
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+5)))
	if a4&2 != 0 {
		goto v
	}
	if l3 != 0 {
		goto w
	}
	aa = l1
x:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b9)
	return aa - l1
v:
	if l3 != 0 {
		goto y
	}
	Q = l1
z:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bB)
	return Q - l1
y:
	g = l2 + l3
	n = l1
	b = l2
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(F) < uint32(a5) {
		goto k
	}
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(s)+22)))
	v = 2
	switch a6 - v {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		d = v
		goto c
	case 7:
		goto H
	case 8:
		goto I
	case 9:
		goto J
	case 10:
		goto l
	case 11:
		goto K
	case 12:
		goto L
	default:
	}
	G = 0
	if g-b < 2 {
		d = G
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 88 < uint32((a7+95)&255) {
		d = G
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((ab+-64)&255) < 63 {
		goto M
	}
	ac = ab & 255
	if uint32(ac) < 161 {
		d = G
		goto c
	}
	if ac != 255 {
		goto N
	}
	ad = 0
O:
	j = ad
f:
	if j == 0 {
		goto k
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bw)
	if j == 1 {
		goto m
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(bx)
	if j == 2 {
		goto P
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(by)
	if j == 3 {
		goto Q
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(bz)
	t = b + 3
	q = n + 4
i:
	az = t + 1
	if uint32(az) < uint32(g) {
		n = q
		b = az
		goto A
	}
	Q = q
	goto z
m:
	t = b
	q = n + 1
	goto i
k:
	if F == 39 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	goto m
a:
	j = 0
	goto f
c:
	j = d
	goto f
l:
	d = 4
	goto c
L:
	aw = 0
	ax = g - b
	if ax < 2 {
		d = aw
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((bt+1)&255) < 130 {
		d = aw
		goto c
	}
	ay = 2
	P = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if P < -1 {
		d = ay
		goto c
	}
	if 192 < uint32((P-127)&255) {
		d = ay
		goto c
	}
	if uint32(ax) < 4 {
		goto a
	}
	if 9 < uint32((P-48)&255) {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((bu+1)&255) < 130 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 10 <= uint32((bv-48)&255) {
		goto a
	}
	goto l
K:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 31 <= uint32((at+127)&255) {
		goto S
	}
	if g-b < 2 {
		goto a
	}
T:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((O+-64)&255) < 63 {
		d = 2
		goto c
	}
	if 0 <= base.I32_extend8_s(O) {
		goto a
	}
	if uint32(O&255) < 253 {
		goto U
	}
	av = 0
V:
	j = av
	goto f
J:
	N = 0
	ar = b + 2
	if uint32(g) < uint32(ar) {
		d = N
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch br&252 - 216 {
	case 0:
		goto W
	default:
	case 4:
		d = N
		goto c
	}
	j = 2
	goto f
I:
	if uint32(g) <= uint32(b) {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(o) < 194 {
		goto a
	}
	if uint32(o) <= 223 {
		goto X
	}
	if uint32(o) <= 239 {
		goto Y
	}
	if 244 < uint32(o) {
		goto a
	}
	if uint32(g) < uint32(b+4) {
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < L {
		goto a
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < bp {
		goto a
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < bq {
		goto a
	}
	if base.B2i32(o == 240)&base.B2i32(uint32(L) < 4294967184) != 0 {
		goto a
	}
	aq = 4
	if o != 244 {
		d = aq
		goto c
	}
	if uint32(L) < 4294967184 {
		d = aq
		goto c
	}
	goto a
H:
	y = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= y {
		goto a
	}
	z = g - b
	bi = base.B2i32(z < 2)
	if z < 2 {
		goto n
	}
	if 93 < uint32((y+95)&255) {
		goto n
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((bj+1)&255) < 162 {
		goto a
	}
	j = 2
	goto f
G:
	if uint32(g) <= uint32(b) {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(x) < 194 {
		goto a
	}
	if uint32(x) <= 223 {
		goto Z
	}
	if 239 < uint32(x) {
		goto a
	}
	if uint32(g) < uint32(b+3) {
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < am {
		goto a
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < bh {
		goto a
	}
	an = 3
	if x != 224 {
		d = an
		goto c
	}
	if uint32(am) <= 4294967199 {
		goto a
	}
	d = an
	goto c
F:
	J = 0
	if g-b < 2 {
		d = J
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 125 < uint32((bf+127)&255) {
		d = J
		goto c
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((K+-64)&255) < 63 {
		goto aa
	}
	if 0 <= K {
		d = J
		goto c
	}
	if K != -1 {
		goto ab
	}
	al = 0
ac:
	j = al
	goto f
E:
	I = 0
	if g-b < 2 {
		d = I
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 86 < uint32((be+95)&255) {
		d = I
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(aj) < 161 {
		d = I
		goto c
	}
	if aj != 255 {
		goto ad
	}
	ak = 0
ae:
	j = ak
	goto f
D:
	ah = 0
	if g-b < 2 {
		d = ah
		goto c
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= bc {
		d = ah
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 162 <= uint32((bd+1)&255) {
		goto af
	}
	ai = 0
ag:
	j = ai
	goto f
C:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 31 <= uint32((ae+127)&255) {
		goto ah
	}
	if g-b < 2 {
		goto a
	}
ai:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((H+-64)&255) < 63 {
		d = 2
		goto c
	}
	if 0 <= base.I32_extend8_s(H) {
		goto a
	}
	if uint32(H&255) < 253 {
		goto aj
	}
	ag = 0
ak:
	j = ag
	goto f
B:
	w = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= w {
		goto a
	}
	if 162 <= uint32((w+1)&255) {
		goto al
	}
	if w == -114 {
		goto am
	}
	if g-b < 3 {
		goto a
	}
	if w != -113 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((ba+1)&255) < 162 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((bb+1)&255) < 162 {
		goto a
	}
	j = 3
	goto f
M:
	j = 2
	goto f
N:
	ad = 2
	goto O
al:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((a8+1)&255) < 162 {
		goto a
	}
	d = 2
	goto c
am:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 63 <= uint32((a9+95)&255) {
		goto a
	}
	d = 2
	goto c
ah:
	af = 0
	if g-b < 2 {
		d = af
		goto c
	}
	if uint32((ae+32)&255) < 29 {
		goto ai
	}
	d = af
	goto c
aj:
	ag = 2
	goto ak
af:
	ai = 2
	goto ag
ad:
	ak = 2
	goto ae
aa:
	j = 2
	goto f
ab:
	al = 2
	goto ac
Z:
	if uint32(g) < uint32(b+2) {
		goto a
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= bg {
		goto a
	}
	d = v
	goto c
n:
	if z < 2 {
		goto o
	}
	if y != -114 {
		goto o
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 63 <= uint32((bk+95)&255) {
		goto a
	}
	j = 2
	goto f
o:
	if z < 3 {
		goto a
	}
	if y != -113 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((bl+1)&255) < 162 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((bm+1)&255) < 162 {
		goto a
	}
	j = 3
	goto f
X:
	if uint32(g) < uint32(b+2) {
		goto a
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= bn {
		goto a
	}
	d = v
	goto c
Y:
	if uint32(g) < uint32(b+3) {
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < ao {
		goto a
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < bo {
		goto a
	}
	ap = 3
	if o != 224 {
		d = ap
		goto c
	}
	if uint32(ao) <= 4294967199 {
		goto a
	}
	d = ap
	goto c
W:
	if uint32(g) < uint32(b+4) {
		d = N
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bs&252 == 220 {
		goto an
	}
	as = 0
ao:
	j = as
	goto f
an:
	as = 4
	goto ao
S:
	au = 0
	if g-b < 2 {
		d = au
		goto c
	}
	if uint32((at+32)&255) < 29 {
		goto T
	}
	d = au
	goto c
U:
	av = 2
	goto V
P:
	t = b + 1
	q = n + 2
	goto i
Q:
	t = b + 2
	q = n + 3
	goto i
R:
	bA = 10023
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bA)
	t = b
	q = n + 2
	goto i
w:
	h = l2 + l3
	c = l2
	l = l1
ap:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(e) < uint32(bC) {
		goto h
	}
	bD = int32(*(*int16)(unsafe.Add(a, uint32(s)+22)))
	A = 2
	switch bD - A {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		f = A
		goto d
	case 7:
		goto aw
	case 8:
		goto ax
	case 9:
		goto ay
	case 10:
		goto p
	case 11:
		goto az
	case 12:
		goto aA
	default:
	}
	R = 0
	if h-c < 2 {
		f = R
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 88 < uint32((bE+95)&255) {
		f = R
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((aA+-64)&255) < 63 {
		goto aB
	}
	aB = aA & 255
	if uint32(aB) < 161 {
		f = R
		goto d
	}
	if aB != 255 {
		goto aC
	}
	aC = 0
aD:
	k = aC
g:
	if k != 0 {
		goto aE
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+20)))
	switch b7 - 2 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	case 4:
		goto aJ
	case 5, 8, 12:
		goto h
	case 6, 9, 10:
		goto aK
	case 7:
		goto aL
	case 11:
		goto aM
	default:
	}
	if uint32((e+6)&255) < 167 {
		goto h
	}
	i = e
e:
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(i)
	b8 = 92
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b8)
	u = c
	r = l + 2
j:
	a2 = u + 1
	if uint32(a2) < uint32(h) {
		c = a2
		l = r
		goto ap
	}
	aa = r
	goto x
q:
	u = c
	r = l + 1
	goto j
r:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(e)
	goto q
h:
	switch e {
	case 0:
		i = 48
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto r
	case 10:
		goto aN
	case 13:
		goto aO
	case 26:
		goto aP
	case 34, 39:
		goto aQ
	default:
	}
	if e != 92 {
		goto r
	}
	i = e
	goto e
b:
	k = 0
	goto g
d:
	k = f
	goto g
p:
	f = 4
	goto d
aA:
	aV = 0
	aW = h - c
	if aW < 2 {
		f = aV
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((b0+1)&255) < 130 {
		f = aV
		goto d
	}
	aX = 2
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if Z < -1 {
		f = aX
		goto d
	}
	if 192 < uint32((Z-127)&255) {
		f = aX
		goto d
	}
	if uint32(aW) < 4 {
		goto b
	}
	if 9 < uint32((Z-48)&255) {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((b1+1)&255) < 130 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 10 <= uint32((b2-48)&255) {
		goto b
	}
	goto p
az:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 31 <= uint32((aS+127)&255) {
		goto aR
	}
	if h-c < 2 {
		goto b
	}
aS:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((Y+-64)&255) < 63 {
		f = 2
		goto d
	}
	if 0 <= base.I32_extend8_s(Y) {
		goto b
	}
	if uint32(Y&255) < 253 {
		goto aT
	}
	aU = 0
aU:
	k = aU
	goto g
ay:
	X = 0
	aQ = c + 2
	if uint32(h) < uint32(aQ) {
		f = X
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bY&252 - 216 {
	case 0:
		goto aV
	default:
	case 4:
		f = X
		goto d
	}
	k = 2
	goto g
ax:
	if uint32(h) <= uint32(c) {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(p) < 194 {
		goto b
	}
	if uint32(p) <= 223 {
		goto aW
	}
	if uint32(p) <= 239 {
		goto aX
	}
	if 244 < uint32(p) {
		goto b
	}
	if uint32(h) < uint32(c+4) {
		goto b
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < W {
		goto b
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < bW {
		goto b
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < bX {
		goto b
	}
	if base.B2i32(p == 240)&base.B2i32(uint32(W) < 4294967184) != 0 {
		goto b
	}
	aP = 4
	if p != 244 {
		f = aP
		goto d
	}
	if uint32(W) < 4294967184 {
		f = aP
		goto d
	}
	goto b
aw:
	D = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= D {
		goto b
	}
	E = h - c
	bP = base.B2i32(E < 2)
	if E < 2 {
		goto s
	}
	if 93 < uint32((D+95)&255) {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((bQ+1)&255) < 162 {
		goto b
	}
	k = 2
	goto g
av:
	if uint32(h) <= uint32(c) {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(C) < 194 {
		goto b
	}
	if uint32(C) <= 223 {
		goto aY
	}
	if 239 < uint32(C) {
		goto b
	}
	if uint32(h) < uint32(c+3) {
		goto b
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < aL {
		goto b
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < bO {
		goto b
	}
	aM = 3
	if C != 224 {
		f = aM
		goto d
	}
	if uint32(aL) <= 4294967199 {
		goto b
	}
	f = aM
	goto d
au:
	U = 0
	if h-c < 2 {
		f = U
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 125 < uint32((bM+127)&255) {
		f = U
		goto d
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((V+-64)&255) < 63 {
		goto aZ
	}
	if 0 <= V {
		f = U
		goto d
	}
	if V != -1 {
		goto a0
	}
	aK = 0
a1:
	k = aK
	goto g
at:
	T = 0
	if h-c < 2 {
		f = T
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 86 < uint32((bL+95)&255) {
		f = T
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(aI) < 161 {
		f = T
		goto d
	}
	if aI != 255 {
		goto a2
	}
	aJ = 0
a3:
	k = aJ
	goto g
as:
	aG = 0
	if h-c < 2 {
		f = aG
		goto d
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= bJ {
		f = aG
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 162 <= uint32((bK+1)&255) {
		goto a4
	}
	aH = 0
a5:
	k = aH
	goto g
ar:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 31 <= uint32((aD+127)&255) {
		goto a6
	}
	if h-c < 2 {
		goto b
	}
a7:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((S+-64)&255) < 63 {
		f = 2
		goto d
	}
	if 0 <= base.I32_extend8_s(S) {
		goto b
	}
	if uint32(S&255) < 253 {
		goto a8
	}
	aF = 0
a9:
	k = aF
	goto g
aq:
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= B {
		goto b
	}
	if 162 <= uint32((B+1)&255) {
		goto ba
	}
	if B == -114 {
		goto bb
	}
	if h-c < 3 {
		goto b
	}
	if B != -113 {
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((bH+1)&255) < 162 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((bI+1)&255) < 162 {
		goto b
	}
	k = 3
	goto g
aB:
	k = 2
	goto g
aC:
	aC = 2
	goto aD
ba:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((bF+1)&255) < 162 {
		goto b
	}
	f = 2
	goto d
bb:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 63 <= uint32((bG+95)&255) {
		goto b
	}
	f = 2
	goto d
a6:
	aE = 0
	if h-c < 2 {
		f = aE
		goto d
	}
	if uint32((aD+32)&255) < 29 {
		goto a7
	}
	f = aE
	goto d
a8:
	aF = 2
	goto a9
a4:
	aH = 2
	goto a5
a2:
	aJ = 2
	goto a3
aZ:
	k = 2
	goto g
a0:
	aK = 2
	goto a1
aY:
	if uint32(h) < uint32(c+2) {
		goto b
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= bN {
		goto b
	}
	f = A
	goto d
s:
	if E < 2 {
		goto t
	}
	if D != -114 {
		goto t
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 63 <= uint32((bR+95)&255) {
		goto b
	}
	k = 2
	goto g
t:
	if E < 3 {
		goto b
	}
	if D != -113 {
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((bS+1)&255) < 162 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((bT+1)&255) < 162 {
		goto b
	}
	k = 3
	goto g
aW:
	if uint32(h) < uint32(c+2) {
		goto b
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= bU {
		goto b
	}
	f = A
	goto d
aX:
	if uint32(h) < uint32(c+3) {
		goto b
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < aN {
		goto b
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < bV {
		goto b
	}
	aO = 3
	if p != 224 {
		f = aO
		goto d
	}
	if uint32(aN) <= 4294967199 {
		goto b
	}
	f = aO
	goto d
aV:
	if uint32(h) < uint32(c+4) {
		f = X
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bZ&252 == 220 {
		goto bc
	}
	aR = 0
bd:
	k = aR
	goto g
bc:
	aR = 4
	goto bd
aR:
	aT = 0
	if h-c < 2 {
		f = aT
		goto d
	}
	if uint32((aS+32)&255) < 29 {
		goto aS
	}
	f = aT
	goto d
aT:
	aU = 2
	goto aU
aE:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b3)
	if k == 1 {
		goto q
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(b4)
	if k == 2 {
		goto be
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(b5)
	if k == 3 {
		goto bf
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(b6)
	u = c + 3
	r = l + 4
	goto j
be:
	u = c + 1
	r = l + 2
	goto j
bf:
	u = c + 2
	r = l + 3
	goto j
aK:
	if e != 0 {
		goto bg
	}
	a1 = 48
bh:
	i = a1
	goto e
u:
	if e == 0 {
		goto h
	}
	if a0 == 1 {
		goto h
	}
	i = e
	goto e
bi:
	if e == 143 {
		goto bj
	}
	aZ = 1
bk:
	a0 = aZ
	goto u
aM:
	if 224 < uint32((e+96)&255) {
		goto bl
	}
	if uint32((e+3)&255) < 227 {
		goto h
	}
	i = e
	goto e
aL:
	if e == 142 {
		goto bm
	}
	if uint32((e+95)&255) < 94 {
		goto bn
	}
	if e == 143 {
		goto bo
	}
	aY = 1
bp:
	a0 = aY
	goto u
aJ:
	if uint32((e+1)&255) < 130 {
		goto h
	}
	i = e
	goto e
aI:
	if uint32((e+8)&255) < 169 {
		goto h
	}
	i = e
	goto e
aH:
	if uint32((e+1)&255) < 162 {
		goto h
	}
	i = e
	goto e
aG:
	if 224 < uint32((e+96)&255) {
		goto bq
	}
	if uint32((e+3)&255) < 227 {
		goto h
	}
	i = e
	goto e
aF:
	if e == 142 {
		goto br
	}
	if 94 <= uint32((e+95)&255) {
		goto bi
	}
	i = e
	goto e
br:
	i = e
	goto e
bq:
	i = e
	goto e
bm:
	i = e
	goto e
bn:
	i = e
	goto e
bo:
	aY = 3
	goto bp
bl:
	i = e
	goto e
bj:
	aZ = 3
	goto bk
bg:
	a1 = e
	goto bh
aP:
	i = 90
	goto e
aQ:
	i = e
	goto e
aO:
	i = 114
	goto e
aN:
	i = 110
	goto e
}
func Fn8822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, W, X, t, c, Y, Z, b, d, f, aa, ab, ac, ad, u, ae int32
	var af, ag, ah, n, v, ai, aj, ak, al, w, am, an, ao, g, x, o int32
	var ap, y, i, aq, z, A, h, ar, as, at, au, av, aw, ax, ay, az int32
	var p, B, C, j, e, D, E, aA, aB, aC, F, aD, aE, aF, G, q int32
	var r, H, aG, aH, aI, I, aJ, J, K, L, N, aK, aL, aM, O, s int32
	var P, Q, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var R, a1, a2, a3, S, a4, T, a5, U, a6, a7, a8, a9, ba, V, k int32
	var bb int32
	var bc, bd, be, bf int64
	l = 0
	W = m.G0
	m.G0 = W - 32
	X = m.G0
	if X < l {
		goto h
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(t)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if Y == t {
		goto i
	}
	V = l
j:
	k = V
d:
	bb = m.G0
	m.G0 = bb + 32
	return k
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = d + 692
	aa = *(*int32)(unsafe.Add(a, uint32(d)+696))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 4 {
		goto k
	}
	if b == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	switch w {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aZ != 1 {
		goto b
	}
o:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(a0)
	R = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.T0[a2].(func(*base.Module, int32))(m, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+696))
	U = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if T&8 != 0 {
		goto p
	}
	m.T0[U].(func(*base.Module, int32, int32))(m, f, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8580(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(ba)+4)) = v
		V = w
		goto j
	}
a:
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ae = *(*int32)(unsafe.Add(a, _consts[67]))
	af = *(*int32)(unsafe.Add(a, uint32(u)+556))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.T0[ag].(func(*base.Module, int32, int32, int32, int32))(m, u, 2014, 9210829, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = 1
	goto d
l:
	k = 1
	goto d
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if J == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+128))
	L = b + 557
	N = b + 44
	aK = *(*int32)(unsafe.Add(a, uint32(K)+556))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.T0[aL].(func(*base.Module, int32, int32, int32, int32))(m, K, J, L, N)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if O == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(O)+80))
	P = *(*int32)(unsafe.Add(a, uint32(s)+556))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if Q != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	m.T0[aP].(func(*base.Module, int32))(m, s)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 6 {
		goto r
	}
s:
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aY)
	goto b
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if an != 0 {
		goto o
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ao != 0 {
		goto t
	}
	g = 39
u:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if x != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	if o == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == ap {
		goto f
	}
	y = o + g<<3
	bd = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bd + 1
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+780))
	if x == 0 {
		goto g
	}
	if i == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == aq {
		goto g
	}
	z = i + g<<3
	be = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = be + 1
g:
	if l1 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	h = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	as = *(*int32)(unsafe.Add(a, uint32(d)+716))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+52)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c+32, A, h, ar, at, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if p == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 0
	if h != 1 {
		goto w
	}
	r = C
x:
	H = B + r<<4
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aG == 6 {
		goto y
	}
	I = l
z:
	*(*int32)(unsafe.Add(a, uint32(p+r<<2))) = I
c:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aJ)
	bf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf + 1
	goto b
t:
	g = 41
	goto u
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8580(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = v
	k = 1
	goto d
w:
	j = p
	e = B
	D = C
A:
	E = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aA == 6 {
		goto B
	}
	F = E
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if aD == 6 {
		goto D
	}
	G = E
E:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = G
	q = D + 2
	if h&-2 != q {
		j = j + 8
		e = e + 32
		D = q
		goto A
	}
	if h&1 == 0 {
		goto c
	}
	r = q
	goto x
B:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	F = aC
	goto C
D:
	aE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = aF
	goto E
y:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	I = aI
	goto z
q:
	aN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[aN].(func(*base.Module, int32, int32, int32, int32))(m, s, Q, L, N)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
r:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.T0[aW].(func(*base.Module, int32, int32))(m, f, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto s
p:
	m.T0[U].(func(*base.Module, int32, int32))(m, f, 5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9161(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, e, B, i, b, g, ah, ai, aj, ak, C, j, q, k, r, l int32
	var s, D, al, am, an, ao, E, h, t, u, F, ap, n, G, v, aq int32
	var ar, H, I, as, at, J, w, au, av, K, L, aw, ax, ay, az, aA int32
	var N, O, c, P, aB, aC, aD, aE, aF, x, Q, y, R, o, S, T int32
	var aG, U, aH, V, aI, aJ, aK, aL, W, d, aM, aN, aO, aP, X, aQ int32
	var aR, z, Y, A, Z, p, aa, ab, aS, ac, aT, ad, aU, aV, aW, aX int32
	var ae, f int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	af = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	B = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		f = B
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if b == 0 {
		f = B
		goto a
	}
	g = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, l0, e+8, e, g, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch aj {
	case 0:
		goto c
	case 1:
		f = g
		goto a
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == 0 {
		goto k
	}
	q = C
	r = e
	s = e + 8
	j = q
	k = r
	l = s
l:
	D = 0
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, j, k, l, D, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	switch an {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if E != 0 {
		q = E
		r = l
		s = k
		j = q
		k = r
		l = s
		goto l
	}
	h = l
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		f = g
		goto a
	}
	u = t
	F = 0
n:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+16))
	n = ap + F
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if G != 0 {
		u = G
		F = n
		goto n
	}
	if n == 0 {
		f = g
		goto a
	}
	if b+8 == i {
		goto o
	}
	if i != b+24 {
		f = g
		goto a
	}
	d = t
p:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	X = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, b, aM, aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if 0 < X {
		goto q
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z == 0 {
		p = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	p = A
e:
	if p == 0 {
		goto t
	}
	ab = p
u:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = z
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	if ac != 0 {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aT != 1 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if aU == 1 {
		goto w
	}
	Fn9443(m, ad)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
g:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if aW == 1 {
		goto x
	}
	Fn9443(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae != 0 {
		d = ae
		goto p
	}
	f = 0
a:
	m.G0 = e + 16
	return f
d:
	f = 0
	goto a
c:
	f = -1
	goto a
b:
	return 0
k:
	h = e
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v <= 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	H = ar - v
	if H != 0 {
		goto z
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	J = at - as
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	w = J
B:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(au-w) < uint32(n) {
		goto C
	}
D:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O == 0 {
		goto d
	}
	c = O
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P != 0 {
		goto F
	}
G:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE + aF
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		o = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	o = y
h:
	if o == 0 {
		goto I
	}
	T = o
J:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	if U != 0 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aH != 1 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aI == 1 {
		goto L
	}
	Fn9443(m, V)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aK == 1 {
		goto M
	}
	Fn9443(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W != 0 {
		c = W
		goto E
	}
	f = 0
	goto a
y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = aq
	goto B
z:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	base.MemoryCopy(m, I, v+I, H)
	goto A
C:
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	K = av + (w + n)
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aw&1 != 0 {
		goto N
	}
	az = Fn9491(m, L, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	N = az
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto D
N:
	ax = Fn9497(m, L, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	N = ax
	goto O
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, aB+aC, aD, P)
	goto G
H:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	o = Q
	goto h
I:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto K
	}
	T = S
	goto J
L:
	Fn28045(m, V)
	a = m.M
	goto j
M:
	Fn28045(m, c)
	a = m.M
	goto i
q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR + X
	goto r
s:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	p = Y
	goto e
t:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa == 0 {
		goto v
	}
	ab = aa
	goto u
w:
	Fn28045(m, ad)
	a = m.M
	goto g
x:
	Fn28045(m, d)
	a = m.M
	goto f
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, l, g, Z, t, aa, u, ab, ac, n, ad, v, ae, o, af int32
	var w, x, ag, ah, h, p, ai, aj, y, z, A, B, ak, C, al, c int32
	var am, an, ao, D, ap, aq, ar, E, i, as, F, at, au, e, G, H int32
	var av, aw, ax, ay, az, aA, I, aB, J, aC, aD, q, aE, K, aF, r int32
	var aG, L, N, aH, aI, j, s, aJ, aK, O, P, Q, R, aL, S, aM int32
	var d, aN, aO, aP, T, aQ, aR, aS, U, k, aT, V, aU, aV, f, W int32
	var X, aW int32
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b = Y + l2<<4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l == 254 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if g == 255 {
		goto a
	}
	if base.B2i32(l != 255)&base.B2i32(g != 254) == 0 {
		goto g
	}
	if uint32(g) < 252 {
		goto a
	}
	if l == g {
		goto h
	}
i:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aA == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aB - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if K&65280 != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+40))
	L = aG + l2<<5
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 <= N {
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if S == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = S
n:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aN < 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
b:
	W = *(*int32)(unsafe.Add(a, uint32(d)+44))
	X = aM + int32(uint32(W)>>3)&536870908
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(int64(aW) | int64(int32(1)<<(uint(W)%32)))
	if f != 0 {
		d = f
		goto n
	}
a:
	return
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Z == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if v&65280 != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)+40))
	w = af + l2<<5
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 0 <= x {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if C == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = C
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am < 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = al + int32(uint32(G)>>3)&536870908
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(av) | int64(int32(1)<<(uint(G)%32)))
	if e != 0 {
		c = e
		goto t
	}
	goto a
e:
	return
p:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+36))
	h = x
v:
	p = ah + h*36
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if l2 != ai {
		goto w
	}
	z = 24
x:
	A = *(*int32)(unsafe.Add(a, uint32(z+p)))
	B = ag + int32(uint32(h)>>3)&536870908
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(int32(1)<<(uint(h)%32)) | int64(ak))
	if 0 <= A {
		h = A
		goto v
	}
	goto s
w:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aj == l2 {
		goto y
	}
	y = 32
z:
	z = y
	goto x
y:
	y = 28
	goto z
A:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	E = D
	i = 0
B:
	as = *(*int32)(unsafe.Add(a, uint32(i+ar)))
	if as == l2 {
		goto C
	}
	F = E - 1
	if F != 0 {
		E = F
		i = i + 4
		goto B
	}
	e = 0
	goto c
u:
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	D = *(*int32)(unsafe.Add(a, uint32(an+ao*56)+20))
	if D != 0 {
		goto A
	}
	e = 0
	goto c
C:
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at+i)))
	e = au
	goto c
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if ax == az {
		goto a
	}
	goto i
j:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aF + 1
	goto k
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+36))
	j = N
D:
	s = aI + j*36
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if l2 != aJ {
		goto E
	}
	P = 24
F:
	Q = *(*int32)(unsafe.Add(a, uint32(P+s)))
	R = aH + int32(uint32(j)>>3)&536870908
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(int64(int32(1)<<(uint(j)%32)) | int64(aL))
	if 0 <= Q {
		j = Q
		goto D
	}
	goto m
E:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aK == l2 {
		goto G
	}
	O = 32
H:
	P = O
	goto F
G:
	O = 28
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+64))
	U = T
	k = 0
J:
	aT = *(*int32)(unsafe.Add(a, uint32(k+aS)))
	if aT == l2 {
		goto K
	}
	V = U - 1
	if V != 0 {
		U = V
		k = k + 4
		goto J
	}
	f = 0
	goto b
o:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	T = *(*int32)(unsafe.Add(a, uint32(aO+aP*56)+20))
	if T != 0 {
		goto I
	}
	f = 0
	goto b
K:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+k)))
	f = aV
	goto b
}
func Fn10298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, f, U, p, z, A, V, k, n, B, C, D, E, b, q, F int32
	var W, X, Y, g, Z, aa, ab, ac, ad, G, ae, H, af, ag, ah, ai int32
	var aj, h, ak, al, am, an, ao, I, ap, aq, c, i, ar, J, as, at int32
	var au, av, r, aw, d, ax, o, ay, az, s, aA, aB, aC, aD, aE, K int32
	var aF, t, aG, e, u, aH, L, aI, l, aJ, v, aK, aL, w, N, aM int32
	var j, aN, O, aO, aP, aQ, aR, aS, aT, x, aU, P, aV, Q, aW, aX int32
	var aY, y, aZ, R, a0, S, a1, a2, a3 int32
	T = m.G0
	f = T - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + U
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if z == 12 {
		goto l
	}
	k = p
	n = z
m:
	B = n & 255
	if B == 7 {
		goto n
	}
	if B == 10 {
		goto o
	}
	b = k
	q = n
p:
	F = q & 255
	if F != 8 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, g, l0+aa, ab, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ad - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aU == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aV - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11804(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if aZ == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11804(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return a3 + 56
l:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	k = A
	n = V
	goto m
d:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aS)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ar) < 2 {
		goto r
	}
	J = Fn11286(m, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if at&64 != 0 {
		r = J
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	r = av
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, r, l0+aw, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ay == 0 {
		e = d
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if az == 10 {
		goto s
	}
	t = d
t:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	e = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if L&65280 == 0 {
		l = e
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aI + 1
	l = e
j:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aL
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if N&65280 == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	O = aN - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aP&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
n:
	c = k
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = C + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if E == 7 {
		c = D
		goto c
	}
	b = D
	q = E
	goto p
v:
	if uint32(q&255) <= 2 {
		goto w
	}
	Fn10294(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
q:
	if F != 6 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+W, X, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return 0
w:
	if n&255 != 10 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if af == 0 {
		goto e
	}
	ag = Fn10102(m, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if al != 2 {
		c = b
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		c = b
		goto c
	}
	Fn11322(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
r:
	r = i
	goto h
s:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aA != 0 {
		goto x
	}
	K = s + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aF == 0 {
		e = K
		goto i
	}
	t = K
	goto t
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = Fn10107(m, d, o, 1, int32(uint32(aC)>>31), f+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = aD
	goto j
u:
	Fn11804(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, e, am, b, c, O, an, ao, n, ap, o, aq, ar, g, as, u int32
	var at, au, d, v, av, aw, ax, ay, h, P, az, Q, aA, w, x, R int32
	var aB, S, y, T, p, q, aC, U, aD, aE, V, z, W, A, r, X int32
	var aF, aG, aH, aI, aJ, aK, B, aL, aM, C, Y, aN, D, aO, Z, aP int32
	var aQ, E, aa, F, aR, aS, aT, f, aU, aV, G, aW, aX, aY, aZ, a0 int32
	var ab, a1, H, a2, k, a3, s, a4, I, a5, a6, J, ac, a7, i, a8 int32
	var a9, ba, bb, bc, bd, be, bf, K, bg, l, ad, ae, af, bh, L, ag int32
	var bi, t, bj, ah, bk, bl, N, bm, ai, bn, aj, bo, bp, j, bq, ak int32
	var br, bs, bt, bu int32
	var bv, bw int64
	_, _ = ax, aI
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + am
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = an + ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != ap {
		i = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 16 <= o {
		goto m
	}
	if o < 0 {
		goto n
	}
	if o&4 == 0 {
		i = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aO&33554431 != 0 {
		goto o
	}
	Z = 0
p:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	E = Z
	aa = aP
q:
	F = c + aa
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aR == 0 {
		i = c
		goto c
	}
	if E == 0 {
		f = F
		goto g
	}
	aS = Fn10323(m, E, F, b, e+12, 0, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = aS
r:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto e
	}
	if K == 0 {
		goto e
	}
	l = K
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ad&65280 == 0 {
		t = l
		goto h
	}
	if ad&255 == 10 {
		goto t
	}
	L = l
u:
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi + 1
	t = L
h:
	bw = *(*int64)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(ah))) = bw
e:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	N = l0 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bm == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11804(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = bq - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs&-1008 != 0 {
		goto d
	}
	Fn11215(m, j)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bu + 56
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	be = m.T0[bd].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, a9, b, ba+bb)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	K = be
	goto r
g:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aU == 0 {
		k = f
		goto i
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aV == 10 {
		goto w
	}
	H = f
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a2
	k = H
i:
	bv = *(*int64)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(k))) = bv
	s = k
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + a6
	ac = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if ac&65280 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a7 + 1
	goto b
m:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = aq
	aa = o
	goto q
z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto e
	}
	l = 25638056
	goto s
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(as) {
		goto A
	}
	d = c
	v = O
B:
	av = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if av != 0 {
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aw&128 == 0 {
		goto j
	}
	ax = Fn11542(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto C
	}
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(X)+204))
	if aF != 0 {
		i = d
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if aG&128 == 0 {
		i = d
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = Fn11292(m, aH, g, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + aM
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if Y&65280 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + 1
	goto b
A:
	u = Fn11500(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if u == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = au
	goto B
a:
	return 0
C:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto E
	}
	w = h
F:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x+(R|aB)<<2)))
	if S == -1 {
		goto G
	}
	y = S + x
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T == g {
		A = y
		goto k
	}
	p = y
	q = T
H:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aC != R {
		goto f
	}
	if q == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U != aD {
		goto f
	}
	aE = Fn28009(m, q+16, g+16, U)
	a = m.M
	if aE == 0 {
		A = p
		goto k
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if V == -1 {
		goto I
	}
	z = V + x
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W != g {
		p = z
		q = W
		goto H
	}
	A = z
k:
	r = A
l:
	if r != 0 {
		f = r
		goto g
	}
	goto D
E:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if az&64 == 0 {
		goto J
	}
K:
	Q = Fn11286(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	w = Q
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	goto K
G:
	r = 0
	goto l
I:
	r = 0
	goto l
o:
	Z = D
	goto p
w:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aW != 0 {
		goto L
	}
	ab = G + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if a1 == 0 {
		k = ab
		goto i
	}
	H = ab
	goto x
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aZ = Fn10107(m, f, b, 2, int32(uint32(aY)>>31), e+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	s = aZ
	goto y
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = ae + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if bh == 0 {
		t = af
		goto h
	}
	L = af
	goto u
v:
	Fn11804(m, j)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ao, k, C, D, E, ap, F, d, G, l, H, aq, ar, as, I int32
	var at, J, au, K, L, n, av, aw, N, r, s, ax, ay, az, t, aA int32
	var O, P, aB, aC, aD, aE, aF, i, u, Q, aG, R, v, S, o, p int32
	var aH, T, aI, aJ, U, w, V, x, y, e, W, aK, z, X, aL, aM int32
	var g, Y, aN, Z, aO, aP, aa, ab, aQ, aR, aS, ac, ad, aT, b, ae int32
	var aU, aV, af, ag, A, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, c int32
	var a6, h, a7, a8, ah, a9, ai, ba, bb, aj, ak, bc, bd, be, al, am int32
	var bf, q, bg, bh, j int32
	var B, bi, an float64
	_, _, _, _ = aO, aR, ba, bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ao
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 7 {
		goto q
	}
	F = k
r:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G == 6 {
		goto s
	}
	if G == 4 {
		goto t
	}
	ax = Fn10797(m, d, f, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[53]))
	if az != 0 {
		goto j
	}
	e = ax
k:
	W = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aK&W == 0 {
		goto u
	}
	if e == 0 {
		h = W
		goto d
	}
	b = e
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae != 10 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	b = a6 + 8
	goto v
c:
	return j
e:
	bg = Fn10127(m, l0, q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	j = bg
	goto c
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah != 18 {
		goto y
	}
	if h != 0 {
		goto z
	}
	ba = 25493620
	bb = *(*int32)(unsafe.Add(a, _consts[70]))
	aj = bb - 1
	*(*int32)(unsafe.Add(a, _consts[70])) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aj == 0 {
		goto A
	}
B:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bc == 1 {
		q = ak
		goto e
	}
	j = ak
	goto c
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	return a8
d:
	a7 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a7 == 0 {
		goto x
	}
	goto j
s:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u+(Q|aG)<<2)))
	if R == -1 {
		goto C
	}
	v = R + u
	S = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if S == i {
		x = v
		goto l
	}
	o = v
	p = S
D:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != Q {
		goto g
	}
	if p == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if T != aI {
		goto g
	}
	aJ = Fn28009(m, p+16, i+16, T)
	a = m.M
	if aJ == 0 {
		x = o
		goto l
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if U == -1 {
		goto E
	}
	w = U + u
	V = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if V != i {
		o = w
		p = V
		goto D
	}
	x = w
l:
	y = x
m:
	e = y
	goto k
n:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aA == 1 {
		goto F
	}
	O = 0
G:
	P = f + O
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aB&1 == 0 {
		goto H
	}
	aE = Fn10799(m, t, P, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	h = aE
	goto d
q:
	if C != 10 {
		t = k
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = D + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if ap != 7 {
		t = E
		goto n
	}
	F = E
	goto r
t:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq&4 != 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+(au|l)<<2)))
	if K == -1 {
		r = H
		goto h
	}
	L = K
J:
	n = L + J
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != l {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aw != 0 {
		goto o
	}
	s = n
p:
	e = s
	goto k
h:
	s = r
	goto p
I:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l) < uint32(ar) {
		goto K
	}
L:
	s = 0
	goto p
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = as + l<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if at != 0 {
		r = I
		goto h
	}
	goto L
M:
	r = H
	goto h
o:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if N != -1 {
		L = N
		goto J
	}
	goto M
b:
	return 0
F:
	O = 16
	goto G
H:
	aC = Fn10798(m, t, P, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	h = aC
	goto d
C:
	y = 0
	goto m
E:
	y = 0
	goto m
u:
	z = 0
	if e == z {
		g = z
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if uint32(X) < 2 {
		g = z
		goto i
	}
	if X != 10 {
		g = 1
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	g = base.B2i32(aM != 1)
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y != 18 {
		goto N
	}
	if g != 0 {
		goto O
	}
	aO = 25493620
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	aa = aP - 1
	*(*int32)(unsafe.Add(a, _consts[70])) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aa == 0 {
		goto P
	}
Q:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aQ == 1 {
		q = ab
		goto e
	}
	j = ab
	goto c
R:
	if g == 0 {
		goto S
	}
	aR = 25493620
	aS = *(*int32)(unsafe.Add(a, _consts[70]))
	ac = aS - 1
	*(*int32)(unsafe.Add(a, _consts[70])) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ac == 0 {
		goto T
	}
U:
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aT == 1 {
		q = ad
		goto e
	}
	j = ad
	goto c
N:
	if Y == 34 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto V
	}
	Z = 2
W:
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = Z
	return l1 + 28
V:
	Z = 3
	goto W
O:
	return l1 + 56
P:
	*(*int32)(unsafe.Add(a, _consts[70])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
S:
	return l1 + 56
T:
	*(*int32)(unsafe.Add(a, _consts[70])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto U
X:
	h = c ^ 1
	goto d
w:
	switch ae - 3 {
	case 0:
		goto f
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	default:
	}
ae:
	c = 0
a:
	goto X
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	c = base.B2i32(a5 != 0)
	goto a
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if a1 == 3283 {
		goto af
	}
	a2 = Fn11669(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	c = a2
	goto a
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	c = base.B2i32(aY != 0)
	goto a
f:
	c = 1
	goto a
aa:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if 1 < uint32(ag) {
		goto f
	}
	A = 0
	if ag == A {
		c = A
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if aW == 48 {
		c = A
		goto a
	}
	goto f
Z:
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(B, B) != 0 {
		goto ag
	}
	an = B
ah:
	if base.F64_ne(an, float64(0)) != 0 {
		goto f
	}
	goto ae
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(aU != 0)
	goto a
ag:
	Fn11645(m, 18)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)))
	an = bi
	goto ah
af:
	c = 1
	goto a
ai:
	if h == 0 {
		goto aj
	}
	bd = 25493620
	be = *(*int32)(unsafe.Add(a, _consts[70]))
	al = be - 1
	*(*int32)(unsafe.Add(a, _consts[70])) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if al == 0 {
		goto ak
	}
al:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bf != 1 {
		j = am
		goto c
	}
	q = am
	goto e
y:
	if ah == 34 {
		goto ai
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto am
	}
	ai = 2
an:
	*(*int32)(unsafe.Add(a, uint32(l0+a9)+8)) = ai
	return l1 + 28
am:
	ai = 3
	goto an
z:
	return l1 + 56
A:
	*(*int32)(unsafe.Add(a, _consts[70])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto B
aj:
	return l1 + 56
ak:
	*(*int32)(unsafe.Add(a, _consts[70])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto al
}
func Fn10839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, j, P, d, s, t, u, Q, v, w, R, S, T, x, b, U int32
	var V, y, W, X, n, Y, z, Z, A, aa, ab, ac, ad, ae, e, af int32
	var f, B, ag, o, ah, ai, aj, p, ak, al, am, k, an, ao, ap, aq int32
	var ar, as, at, g, au, h, i, C, av, aw, ax, D, ay, az, aA, aB int32
	var l, aC, aD, E, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, F, G int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, q, aW, H, aX, I, aY, aZ, a0 int32
	var a1, a2, a3, J, K, a4, a5, a6, L, N, a7, r, a8, a9, c int32
	var ba, bb int64
	_, _, _, _ = aq, aM, a2, a5
	O = m.G0
	j = O - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + P
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 7 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn9465(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int64)(unsafe.Add(a, uint32(d)+4))
	B = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 778
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ag) < 2 {
		goto j
	}
	o = Fn11286(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		p = o
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj - 1
	p = o
e:
	ak = Fn11282(m, p, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+am)+12)) = ak
	c = l1 + 28
c:
	m.G0 = j + 16
	return c
d:
	a8 = Fn10127(m, l0, r)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	c = a8
	goto c
k:
	a5 = 25493620
	a6 = *(*int32)(unsafe.Add(a, _consts[70]))
	L = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[70])) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto l
	}
m:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if a7 != 1 {
		c = N
		goto c
	}
	r = N
	goto d
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+256))
	if ao == 0 {
		goto o
	}
	aT = Fn10577(m, d, 1, l1, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aW == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aX - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
f:
	a0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a0 != 0 {
		goto p
	}
	if aT != 0 {
		goto q
	}
	c = l1 + 28
	goto c
i:
	if s == 8 {
		goto n
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t == 10 {
		goto r
	}
	v = d
	w = t
s:
	switch w&255 - 2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8, 9, 13, 15:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 14:
		goto F
	case 16:
		goto G
	case 17:
		goto H
	default:
		x = 8710982
	}
I:
	b = x
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	Fn11872(m, 2, 8679651, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = y
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+12)) = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Y == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
g:
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	if ac == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ad
	goto c
G:
	x = 8705109
	goto I
u:
	b = 8780740
	goto a
t:
	b = 8800673
	goto a
B:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b = 8493992
	goto a
F:
	b = 8896023
	goto a
E:
	b = 8891287
	goto a
y:
	b = 8414685
	goto a
D:
	b = 8839066
	goto a
C:
	b = 8839331
	goto a
A:
	b = 8869551
	goto a
x:
	b = 8758555
	goto a
w:
	b = 8494133
	goto a
v:
	b = 8459864
	goto a
z:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b = T + 16
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	w = Q
	goto s
b:
	return 0
j:
	p = f
	goto e
o:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1073741824 <= uint32(ap) {
		goto J
	}
	g = k
K:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + au
	bb = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if i == 0 {
		l = g
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(C) < 2 {
		l = g
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if av&64 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C - 1
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	D = ax
M:
	ay = Fn11286(m, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = ay
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	l = aB
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	E = m.T0[aD].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if aF != 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aG)+12)) = -1
	aH = *(*int32)(unsafe.Add(a, _consts[53]))
	if aH == 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aI
	goto c
N:
	aP = Fn11282(m, E, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aR)+12)) = aP
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aS + 28
	goto c
O:
	aM = 25493620
	aN = *(*int32)(unsafe.Add(a, _consts[70]))
	F = aN - 1
	*(*int32)(unsafe.Add(a, _consts[70])) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto P
	}
Q:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aO == 1 {
		r = G
		goto d
	}
	c = G
	goto c
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ&6 != 0 {
		goto S
	}
T:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aL
	goto c
J:
	aq = Fn11500(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[53]))
	if as != 0 {
		goto R
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	g = at
	goto K
L:
	D = i
	goto M
S:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 0
	goto T
P:
	*(*int32)(unsafe.Add(a, _consts[70])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = a1
	goto c
q:
	a2 = 25493620
	a3 = *(*int32)(unsafe.Add(a, _consts[70]))
	J = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[70])) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto U
	}
V:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if a4 == 1 {
		r = K
		goto d
	}
	c = K
	goto c
U:
	*(*int32)(unsafe.Add(a, _consts[70])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto V
l:
	*(*int32)(unsafe.Add(a, _consts[70])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, v, l, Y, Z, n, aa, j, ab, w, x, ac, o, b, ad, y int32
	var c, ae, d, af, k, ag, i, p, ah, ai, q, aj, ak, al, e, r int32
	var am, z, an, ao, ap, s, aq, A, ar, B, as, at, C, au, f, av int32
	var D, aw, E, ax, F, ay, G, H, az, I, aA, aB, g, aC, J, aD int32
	var K, aE, L, aF, N, O, aG, aH, aI, aJ, t, aK, P, aL, Q, aM int32
	var aN, aO, h, aP, R, aQ, S, aR, T, aS, U, V, aT, u, aU, W int32
	var aV, aW int32
	var aX int64
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if l&1 != 0 {
		goto i
	}
	n = l
j:
	if n != 0 {
		o = n
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)+76))
	j = Fn11286(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = j
	o = j
h:
	b = l0 + X
	ad = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = ad + y&-8
	if y&1 != 0 {
		goto l
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aO == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	R = aP - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S == 26 {
		goto n
	}
	U = h
	V = S
o:
	if V&-1008 != 0 {
		goto d
	}
	Fn11215(m, U)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if W&65280 == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aV + 1
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aW + 28
i:
	Y = *(*int32)(unsafe.Add(a, _consts[72]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+l)))
	n = Z
	goto j
a:
	return 0
k:
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ac+x))) = j
	o = j
	goto h
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ae != 10 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aB == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == 26 {
		goto r
	}
	N = g
	O = K
s:
	if O&-1008 != 0 {
		goto e
	}
	Fn11215(m, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aK == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aL - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
p:
	d = Fn9465(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if k == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&6 != 0 {
		goto u
	}
	if k == 1 {
		goto v
	}
	q = l0 + i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aj {
	case 0:
		goto w
	default:
		e = q
	case 10:
		goto x
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	if z&65280 != 0 {
		goto y
	}
z:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ao&6 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aq == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if au == C {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	D = av - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if E == 26 {
		goto B
	}
	G = f
	H = E
C:
	if H&-1008 != 0 {
		goto g
	}
	Fn11215(m, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	goto b
t:
	aX = *(*int64)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aX
	goto f
u:
	if k == 2 {
		goto D
	}
	p = l0 + i
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ah != 10 {
		e = p
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	e = ai + 8
	goto c
D:
	e = l0 + i
	goto c
v:
	e = i
	goto c
x:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	e = al + 8
	goto c
w:
	Fn10105(m, i, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = 25638056
	goto c
y:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto z
A:
	Fn11804(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if ax&2 == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = F
	H = ay
	goto C
q:
	Fn11804(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
r:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if aE&2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = L
	O = aF
	goto s
m:
	Fn11804(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
n:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aR&2 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = T
	V = aS
	goto o
}
func Fn11360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, q, aQ, Q, k, R, S, T, aR, U, V, l, aS, aT int32
	var W, d, i, aU, X, Y, Z, r, s, aa, aV, ab, aW, ac, t, ad int32
	var u, v, aX, aY, ae, e, aZ, af, ag, ah, w, x, ai, a0, aj, a1 int32
	var ak, y, al, z, am, a2, n, an, a3, a4, a5, ao, o, a6, A, a7 int32
	var ap, B, a8, aq, ar, a9, as, C, f, at, au, ba, bb, bc, av, g int32
	var j, bd, aw, ax, ay, D, E, az, be, aA, bf, aB, F, aC, G, H int32
	var bg, bh, aD, h, bi, aE, aF, aG, I, J, aH, bj, aI, bk, aJ, K int32
	var aK, L, aL, aM, bl, bm, N, bn, bo, p, aN, aO, bp, bq, c int32
	var O, br, bs, bt, bu, bv, bw, bx, by int64
	aP = m.G0
	b = aP - 80
	m.G0 = b
	P = 2
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = aQ & 262143
	if base.B2i32(q&16384 == 0)&base.B2i32(Q == 1022) != 0 {
		c = P
		goto b
	}
	k = q & (Q ^ -1) & 262143
	if k != 0 {
		goto x
	}
	A = q
y:
	if A&524288 != 0 {
		goto z
	}
	if A&4194304 != 0 {
		goto A
	}
	as = l1
	C = l1 + 8
B:
	f = as
	at = 0
h:
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au&524288 != 0 {
		goto C
	}
	if au&16777216 == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, _consts[73]))
	av = *(*int32)(unsafe.Add(a, uint32(bc)+264))
	g = *(*int32)(unsafe.Add(a, uint32(av)+12))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g != bd {
		goto c
	}
	aw = 16
	ax = j + aw
	ay = av + aw
	if ax == ay {
		goto D
	}
	if g == 0 {
		goto j
	}
	D = ax
	E = ay
	az = g
E:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[51]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[51]))))
	if aA == aB {
		goto F
	}
	G = aA - aB
k:
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if bg&2 != 0 {
		aL = H
		goto l
	}
	N = H
m:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bn = Fn11364(m, l0, N, l2, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = bn
n:
	switch p + 1 {
	case 0:
		goto G
	case 1:
		c = p
		goto b
	default:
	}
i:
	aN = f + 8
	if uint32(aN) < uint32(C) {
		f = aN
		goto h
	}
	if at&1 != 0 {
		goto d
	}
H:
	c = 2
b:
	m.G0 = b + 80
	return c
I:
	c = 0
	goto b
x:
	if k&32768 == 0 {
		o = k
		goto o
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	R = base.I32_wrap_i64(int64(uint64(O) >> 32))
	if R&256 != 0 {
		goto p
	}
	if R&4194304 != 0 {
		goto J
	}
	U = b + 72
	V = b + 80
K:
	l = U
L:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	if aS&1 == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, _consts[73]))
	W = *(*int32)(unsafe.Add(a, uint32(aT)+264))
	d = *(*int32)(unsafe.Add(a, uint32(W)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d != aU {
		goto e
	}
	X = 16
	Y = i + X
	Z = W + X
	if Y == Z {
		goto M
	}
	if d == 0 {
		goto r
	}
	r = Y
	s = Z
	aa = d
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[51]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[51]))))
	if ab == ac {
		goto O
	}
	u = ab - ac
s:
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if aX&2 != 0 {
		am = v
		goto t
	}
	n = v
f:
	an = Fn11361(m, l0, n, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if an == 0 {
		goto q
	}
	a4 = Fn11362(m, l0, an)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto p
	}
q:
	ao = l + 8
	if uint32(ao) < uint32(V) {
		l = ao
		goto L
	}
	o = k
o:
	if o == 131072 {
		c = P
		goto b
	}
	if o != 0 {
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = a6
	goto y
p:
	o = k & 229375
	goto o
J:
	S = base.I32_wrap_i64(O)
	T = S + 4
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	U = T
	V = T + aR<<3
	goto K
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	n = a2
	goto f
e:
	aY = *(*int32)(unsafe.Add(a, _consts[73]))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+260))
	e = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e != aZ {
		n = i
		goto f
	}
	af = 16
	ag = i + af
	ah = ae + af
	if ag == ah {
		goto P
	}
	if e == 0 {
		goto u
	}
	w = ag
	x = ah
	ai = e
Q:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[51]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[51]))))
	if aj == ak {
		goto R
	}
	z = aj - ak
v:
	if z != 0 {
		n = i
		goto f
	}
	am = l2
	goto t
M:
	u = 0
	goto s
r:
	u = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto s
O:
	t = 1
	ad = aa - t
	if ad != 0 {
		r = r + t
		s = s + t
		aa = ad
		goto N
	}
	goto r
P:
	z = 0
	goto v
u:
	z = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto v
R:
	y = 1
	al = ai - y
	if al != 0 {
		w = w + y
		x = x + y
		ai = al
		goto Q
	}
	goto u
a:
	return 0
d:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	Fn11365(m, l0, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn11365(m, l2, b+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = -1
	goto b
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	ap = int32(uint32(a7)>>18) & 2
	B = Fn11363(m, l0, b - -64, l2, b+56)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ap^B == 2 {
		c = B
		goto b
	}
	if B == -1 {
		goto d
	}
	if ap != 0 {
		goto H
	}
	c = 0
	goto b
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = aq + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = ar
	C = ar + a9<<3
	goto B
G:
	aO = f + 8
	if uint32(aO) < uint32(C) {
		f = aO
		at = 1
		goto h
	}
	goto d
C:
	bt = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	ba = Fn11363(m, l0, b+48, l2, b+40)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	p = ba
	goto n
l:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto i
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bl = Fn11364(m, l0, aM, l2, b+24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = bl
	goto n
c:
	bh = *(*int32)(unsafe.Add(a, _consts[73]))
	aD = *(*int32)(unsafe.Add(a, uint32(bh)+260))
	h = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if h != bi {
		N = j
		goto m
	}
	aE = 16
	aF = j + aE
	aG = aD + aE
	if aF == aG {
		goto S
	}
	if h == 0 {
		goto g
	}
	I = aF
	J = aG
	aH = h
T:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[51]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[51]))))
	if aI == aJ {
		goto U
	}
	L = aI - aJ
w:
	if L != 0 {
		N = j
		goto m
	}
	aL = l0
	goto l
D:
	G = 0
	goto k
j:
	G = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto k
F:
	F = 1
	aC = az - F
	if aC != 0 {
		D = D + F
		E = E + F
		az = aC
		goto E
	}
	goto j
S:
	L = 0
	goto w
g:
	L = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto w
U:
	K = 1
	aK = aH - K
	if aK != 0 {
		I = I + K
		J = J + K
		aH = aK
		goto T
	}
	goto g
	goto g
}
func Fn11647(m *base.Module, l0 int32) {
	a := m.M
	var L, b, t, N, O, P, Q, R, S, e, T, u, v, i, k, w int32
	var x, U, l, V, W, j, y, n, z, A, X, o, f, d, Y, B int32
	var Z, p, aa, C, D, E, F, ab, ac, g, c, ad, G, ae, af, ag int32
	var H, ah, ai, aj, ak, al, I, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, h, J, az, aA, q, r, aB, K, aC, aD int32
	var s float64
	var aE, aF int64
	_ = ab
	L = m.G0
	b = L - 1120
	m.G0 = b
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 10 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J - 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if K&65280 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
	goto c
b:
	m.G0 = b + 1120
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	goto b
d:
	switch t - 3 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto b
	case 4:
		goto j
	case 5:
	case 6:
		goto k
	default:
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(I)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+72))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, I, b+32, 6)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, _consts[53]))
	if as == 0 {
		goto m
	}
n:
	Fn11805(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto b
j:
	Fn11872(m, 2, 8668768, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn11805(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[73]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	goto b
i:
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	D = 1
	E = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(E) <= uint32(D) {
		goto o
	}
	F = E
p:
	ab = Fn11802(m, s, F, 46, 69, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = Fn28022(m, b+32)
	a = m.M
	c = Fn9490(m, g&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = c + 16
	if g != 0 {
		goto q
	}
r:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(g+G))) = uint8(ae)
	if base.F64_ne(s, s) != 0 {
		goto s
	}
	H = 534
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	Fn11805(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= 9 {
		goto u
	}
	u = b + 43
	if e < 0 {
		goto v
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(W)
	j = e
	y = u
w:
	n = y - 1
	z = 10
	A = base.I32_div_u_s(j, z)
	X = j - A*z | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(X)
	if 9 < uint32(j) {
		j = A
		y = n
		goto w
	}
	o = n
x:
	f = u - o
	d = Fn9490(m, f&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	B = d + 16
	if f != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 534
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(Z)
	p = d
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aa&64 != 0 {
		goto B
	}
	C = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = Fn11854(m, 0, 8954472, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11805(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	goto b
g:
	N = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	goto b
a:
	return
u:
	T = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[76])))
	p = T
	goto A
v:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(v)
	i = v - e
	k = b + 42
D:
	w = 10
	x = base.I32_div_u_s(i, w)
	U = i - x*w | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(U)
	l = k - 1
	if 9 < uint32(i) {
		i = x
		k = l
		goto D
	}
	V = 45
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(V)
	o = l
	goto x
y:
	base.MemoryCopy(m, B, o, f)
	goto z
B:
	C = 6
	goto C
o:
	F = D
	goto p
q:
	base.MemoryCopy(m, G, b+32, g)
	goto r
s:
	Fn11645(m, 6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = ag | 512
	goto t
l:
	Fn11805(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	Fn11878(m, 0, 8756435, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto n
e:
	aF = *(*int64)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	Fn9486(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, aD, b, u, v, k, O, P, Q, w, aE, x, y, z, aF, A int32
	var B, C, R, S, D, aG, E, e, aH, h, aI, T, U, aJ, V, c int32
	var W, i, aK, d, F, X, Y, aL, aM, Z, g, l, aa, n, ab, o int32
	var aN, ac, aO, ad, ae, af, ag, G, aP, p, aQ, ah, ai, aj, ak, aR int32
	var j, al, am, an, ao, ap, aS, q, aT, aq, aU, aV, aW, H, aX, aY int32
	var I, r, ar, s, as, t, J, aZ, K, a0, L, at, au, av, aw, N int32
	var a1, ax, ay, az, a2, aA, aB, aC, a3, a4, a5 int64
	f = 0
	aD = m.G0
	b = aD - 32
	m.G0 = b
	if l1 != 0 {
		goto i
	}
j:
	aH = m.G0
	h = aH - 16
	m.G0 = h
	if l2 < 0 {
		goto k
	}
	T = 1000
	U = base.I32_div_u_s(l2, T)
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(U)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = (l2 - U*T) * 1000000
	aJ = Fn27816(m, l0, l1, h)
	a = m.M
	V = aJ
l:
	m.G0 = h + 16
	N = V
d:
	m.G0 = b + 32
	return N
m:
	c = Fn28044(m, e*12)
	a = m.M
	W = 0
	i = l1 - e
	if W < i {
		goto n
	}
	d = W
o:
	if c != 0 {
		goto p
	}
q:
	Fn28045(m, c)
	a = m.M
	Fn28045(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = 48
r:
	N = -1
	goto d
i:
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	v = *(*int32)(unsafe.Add(a, _consts[78]))
	if l1 != 1 {
		goto s
	}
	R = f
	S = f
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0+S<<3)))
	if D < 0 {
		E = f
		goto e
	}
	if v <= D {
		E = f
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+D*12))))
	E = aG
e:
	e = R + E
u:
	if e != 0 {
		goto m
	}
	goto j
s:
	k = l0
	O = f
	P = f
v:
	Q = 0
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w < Q {
		x = Q
		goto f
	}
	if v <= w {
		x = 0
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+w*12))))
	x = aE
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z < y {
		A = y
		goto g
	}
	if v <= z {
		A = y
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u+z*12))))
	A = aF
g:
	B = A + (x + O)
	C = P + 2
	if l1&-2 != C {
		k = k + 16
		O = B
		P = C
		goto v
	}
	if l1&1 == 0 {
		e = B
		goto u
	}
	R = B
	S = C
	goto t
k:
	aI = Fn27816(m, l0, l1, 0)
	a = m.M
	V = aI
	goto l
n:
	aK = Fn28044(m, i<<3)
	a = m.M
	d = aK
	goto o
w:
	X = c + e<<3
	Y = c + e<<2
	aL = *(*int32)(unsafe.Add(a, _consts[77]))
	aM = *(*int32)(unsafe.Add(a, _consts[78]))
	Z = 0
	g = l0
	l = Z
	aa = l1
	n = Z
x:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(ab)
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o < ab {
		goto a
	}
	if aM <= o {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL+o*12))))
	if aN != 1 {
		goto a
	}
	ac = n << 2
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = o
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	*(*int32)(unsafe.Add(a, uint32(Y+ac))) = aO & 3
	ad = l
	ae = n + 1
y:
	af = aa - 1
	if af != 0 {
		g = g + 8
		l = ad
		aa = af
		n = ae
		goto x
	}
	ag = 16
	G = b + ag
	aP = m.G0
	p = aP - ag
	m.G0 = p
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	ah = Fn27780(m, aQ, 1, p+8)
	a = m.M
	if ah != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	ax = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ay = 1000000000
	az = base.I64_div_u_s(ax, ay)
	*(*int64)(unsafe.Add(a, uint32(G))) = az
	a2 = ax - az*ay
	*(*uint32)(unsafe.Add(a, uint32(G)+8)) = uint32(a2)
A:
	m.G0 = p + 16
	ai = 10
	if uint32(ai) <= uint32(l2) {
		goto B
	}
	aj = l2
b:
	if base.B2i32(i <= 0) == 0 {
		goto C
	}
	ao = l2
D:
	ap = m.Gophper.Sock_poll(m, c, Y, X, e, ao)
	a = m.M
	if ap != 0 {
		H = ap
		goto h
	}
	if l2 < 0 {
		goto b
	}
	aS = m.G0
	q = aS - 16
	m.G0 = q
	aT = *(*int32)(unsafe.Add(a, _consts[79]))
	aq = Fn27780(m, aT, 1, q+8)
	a = m.M
	if aq != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aB = 1000000000
	aC = base.I64_div_u_s(aA, aB)
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	a3 = aA - aC*aB
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(a3)
F:
	m.G0 = q + 16
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = base.I32_div_s(aU-aV, int32(1000000))
	if base.I32_wrap_i64(a4-a5)*1000+aW < l2 {
		goto b
	}
G:
	aX = *(*int32)(unsafe.Add(a, _consts[77]))
	aY = *(*int32)(unsafe.Add(a, _consts[78]))
	I = 0
	r = l0
	ar = l1
	s = I
	as = I
	t = I
H:
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J < 0 {
		goto c
	}
	if aY <= J {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+J*12))))
	if aZ != 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(X+t<<2)))
	L = K<<11&8192 | K&3 | K<<9&4096
	at = s
	au = t + 1
I:
	*(*uint16)(unsafe.Add(a, uint32(r+6))) = uint16(L)
	av = as + base.B2i32(L&65535 != 0)
	aw = ar - 1
	if aw != 0 {
		r = r + 8
		ar = aw
		s = at
		as = av
		t = au
		goto H
	}
	Fn28045(m, c)
	a = m.M
	Fn28045(m, d)
	a = m.M
	N = av
	goto d
p:
	F = 0
	if base.B2i32(d == F)&base.B2i32(F < i) == F {
		goto w
	}
	goto q
a:
	a1 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d+l<<3))) = a1
	ad = l + 1
	ae = n
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[28])) = ah
	goto A
B:
	aj = ai
	goto b
J:
	Fn28045(m, c)
	a = m.M
	Fn28045(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = 0 - H
	goto r
K:
	if H < 0 {
		goto J
	}
	goto G
h:
	goto K
C:
	ak = 0
	aR = m.G0
	j = aR - 16
	m.G0 = j
	al = 1000
	am = base.I32_div_u_s(ak, al)
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(am)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = (ak - am*al) * 1000000
	an = Fn27816(m, d, i, j)
	a = m.M
	m.G0 = j + 16
	if an != 0 {
		H = an
		goto h
	}
	ao = aj
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[28])) = aq
	goto F
c:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+s<<3)+6)))
	L = a0
	at = s + 1
	au = t
	goto I
}
func Fn12598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, c, i, F, G, H, j, I, J, K, L, N, d, O, P int32
	var Q, R, q, S, T, U, V, W, X, Y, Z, aa, ab, y, ac, ad int32
	var ae, af, ag, ah, r, ai, aj, ak, al, am, an, s, ao, ap, aq, ar int32
	var as, at, au, z, A, av, B, aw, g, t, ax, ay, az, k, aA, aB int32
	var aC, aD, aE, u, v, aF, l, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, C, aS, aT, aU, D, aV, f, aW, h, aX, w, aY, aZ int32
	var a0, a1, a2, a3, a4, n, a5, a6, a7, a8, a9, ba, bb, bc, bd, x int32
	var be, o, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, p, br int32
	var bs, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = F, I, ae, ak, aq, aH, aK, aN, aQ, a3, bb, bg, bj, bm, bp, br
	e = 0
	E = m.G0
	c = E - 112
	m.G0 = c
	if l0 == e {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch H - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	p = 0
	br = Fn12600(m, l1, p, 1, 2, l2, p, p, p, 9311033, c+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 112
	return b
e:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	i = 0
	F = Fn12600(m, l1, i, 1, 2, l2, i, i, i, 9312381, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = e
		goto b
	}
a:
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 2 <= uint32(C-3) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	D = Fn12878(m, aT, aU, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = D
	f = D
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	h = Fn12877(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	w = l0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = f
	aY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aZ = Fn12598(m, aY, l1, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		b = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	a3 = Fn12878(m, a1, a2, h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(w)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a5 == 4 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = f
	a7 = Fn12598(m, n, l1, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		b = e
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bb = Fn12878(m, a9, ba, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	x = Fn12878(m, bd, h, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = x
	o = 1
	switch C - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		b = o
		goto b
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A != 1 {
		goto r
	}
	g = z
s:
	t = l0
t:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = Fn12598(m, ax, l1, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA == 3 {
		goto u
	}
v:
	aC = Fn12598(m, k, l1, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	v = Fn12878(m, aE, u, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = v
	l = 1
	switch A - 2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		b = l
		goto b
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = Fn12464(m, L, N, c+48, 50)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch V - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
c:
	if d == c+48 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == as {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	b = 1
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	j = 0
	I = Fn12600(m, l1, j, 1, 2, l2, j, j, j, 9312424, c+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = e
	goto b
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if P&2 != 0 {
		goto E
	}
	q = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12269(m, q, S, T, 23, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = q
	goto b
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12391(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = 0
	goto b
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	s = Fn12878(m, am, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = s
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aq = Fn12872(m, ap, s, s, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	r = Fn12872(m, ag, ah, 0, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = r
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ak = Fn12872(m, aj, r, r, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
B:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	y = Fn12872(m, aa, ab, 0, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ae = Fn12878(m, ad, K, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
A:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Y = Fn12872(m, W, X, 0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = Y
	goto c
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	B = Fn12878(m, av, z, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = B
	g = B
	goto s
u:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aB == 1 {
		t = k
		goto t
	}
	goto v
y:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aQ = Fn12878(m, aP, u, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = l
	goto b
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aK = Fn12878(m, aJ, g, v)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aN = Fn12878(m, aM, u, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b = l
	goto b
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aH = Fn12878(m, aG, g, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = l
	goto b
j:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	f = aS
	goto k
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a6 == 1 {
		w = n
		goto l
	}
	goto n
q:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bp = Fn12878(m, bo, h, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b = o
	goto b
p:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bj = Fn12878(m, bi, f, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bm = Fn12878(m, bl, h, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	b = o
	goto b
o:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bg = Fn12878(m, bf, f, x)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b = o
	goto b
}
func Fn12647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bT, c, d, b, q, bU, w, bV, aq, ar, e, x, u, as, at, bW int32
	var au, av, r, j, aw, ax, ay, az, aA, aB, C, aC, aD, D, aE, aF int32
	var E, aG, aH, aI, aJ, F, G, H, I, aK, aL, J, aM, aN, aO, g int32
	var aP, K, aQ, bX, bY, bZ, b0, b1, b2, aR, L, N, aS, b3, k, aT int32
	var aU, aV, b4, b5, O, P, aW, b6, b7, b8, b9, aX, s, l, aY, aZ int32
	var a0, a1, a2, a3, Q, a4, a5, R, a6, a7, S, a8, a9, ba, bb, T int32
	var U, V, W, bc, bd, X, be, bf, bg, h, bh, Y, bi, ca, cb, cc int32
	var cd, ce, cf, bj, Z, aa, bk, cg, n, ch, bl, ab, ci, cj, y, ck int32
	var bm, bn, f, v, z, bo, bp, cl, bq, br, t, o, bs, bt, bu, bv int32
	var bw, bx, ac, by, bz, ad, bA, bB, ae, bC, bD, bE, bF, af, ag, ah int32
	var ai, bG, bH, aj, bI, bJ, bK, i, bL, ak, bM, cm, cn, co, cp, cq int32
	var cr, bN, al, am, bO, cs, p, ct, bP, an, cu, cv, ao, ap, bQ, cw int32
	var cx, cy, cz, cA, cB, bR, cC, cD, cE, A, cF, cG, cH, cI, bS, cJ int32
	var cK, cL, B, cM int32
	_, _, _ = b4, ci, cu
	bT = m.G0
	c = bT - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	switch b9 - 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
b:
	m.G0 = c + 48
	return 1
x:
	if b != 0 {
		goto y
	}
	B = 0
	Fn12269(m, B, B, B, 23, B)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
u:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bU == 0 {
		goto b
	}
	w = Fn12689(m, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if w == 0 {
		goto x
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aq == 0 {
		goto f
	}
	ar = aq
	e = w
z:
	x = ar
	u = e
A:
	as = x & 255
	switch as {
	case 0, 9, 10, 13, 32:
		goto B
	default:
	}
	at = u + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	x = bW
	u = at
	goto A
a:
	return 0
f:
	b7 = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[b7].(func(*base.Module, int32))(m, w)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
C:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == au {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if r == 0 {
		goto o
	}
	j = 0
	if r == j {
		k = j
		goto c
	}
	if e == 0 {
		k = j
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aw == 0 {
		k = j
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ay = base.I32_rotl(ax, int32(15))
	az = ax ^ 15104
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aA != 0 {
		goto D
	}
	E = az
	aG = ay
E:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	aI = E * 81
	aJ = 7
	F = 5
	G = base.I32_rotl(aI+base.I32_rotl(aG+E*9, aJ)*F, aJ) * F
	H = G ^ aI + base.I32_rotl(G, int32(14))
	I = H ^ G + base.I32_rotl(H, int32(26))
	aK = I ^ H + base.I32_rotl(I, F)
	aL = aK ^ I + base.I32_rotl(aK, int32(24))
	J = aw - 1
	aM = aL & J
	aN = aH + aM*20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		k = j
		goto c
	}
	g = aN
	aP = aO
	K = 0
F:
	if aP != aL|-2147483648 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bX == 0 {
		goto h
	}
	if e != aQ {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bY != 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bZ == 0 {
		goto p
	}
h:
	b0 = Fn28015(m, aQ, e)
	a = m.M
	if b0 != 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b1 != 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b2 == 0 {
		goto p
	}
g:
	aR = K + (aM + 1)
	if aR&J != 0 {
		goto G
	}
	L = aH
H:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		k = j
		goto c
	}
	aS = K + 1
	if uint32(aS) <= uint32((aR-N)&J) {
		g = L
		aP = N
		K = aS
		goto F
	}
	k = j
c:
	if k != 0 {
		goto I
	}
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	aV = 0
	b4 = Fn12600(m, b, aV, 536, 2, aT, e, aV, aU, 9349154, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
I:
	if as == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(x)
	O = x
	P = u
J:
	switch O & 255 {
	case 0:
		goto f
	default:
		ar = O
		e = P
		goto z
	case 9, 10, 13, 32:
		goto K
	}
B:
	goto C
D:
	aB = aA
	C = e + 1
	aC = az
	aD = ay
L:
	D = (aC + aB&255) * 9
	aE = base.I32_rotl(D+aD, int32(7)) * 5
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aF != 0 {
		aB = aF
		C = C + 1
		aC = D
		aD = aE
		goto L
	}
	E = D
	aG = aE
	goto E
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = b3
	goto c
p:
	goto M
G:
	L = g + 20
	goto H
K:
	aW = P + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	O = b6
	P = aW
	goto J
w:
	y = Fn12689(m, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if y != 0 {
		goto N
	}
	if b != 0 {
		goto O
	}
	A = 0
	Fn12269(m, A, A, A, 23, A)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto b
v:
	if d == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(aX)+64))
	if s == 0 {
		goto i
	}
	l = 0
	if s == l {
		n = l
		goto d
	}
	if d == 0 {
		n = l
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aY == 0 {
		n = l
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a0 = base.I32_rotl(aZ, int32(15))
	a1 = aZ ^ 15104
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a2 != 0 {
		goto P
	}
	S = a1
	a8 = a0
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = S * 81
	bb = 7
	T = 5
	U = base.I32_rotl(ba+base.I32_rotl(a8+S*9, bb)*T, bb) * T
	V = U ^ ba + base.I32_rotl(U, int32(14))
	W = V ^ U + base.I32_rotl(V, int32(26))
	bc = W ^ V + base.I32_rotl(W, T)
	bd = bc ^ W + base.I32_rotl(bc, int32(24))
	X = aY - 1
	be = bd & X
	bf = a9 + be*20
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == 0 {
		n = l
		goto d
	}
	h = bf
	bh = bg
	Y = 0
R:
	if bh != bd|-2147483648 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ca == 0 {
		goto k
	}
	if d != bi {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cb != 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cc == 0 {
		goto r
	}
k:
	cd = Fn28015(m, bi, d)
	a = m.M
	if cd != 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ce != 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cf == 0 {
		goto r
	}
j:
	bj = Y + (be + 1)
	if bj&X != 0 {
		goto S
	}
	Z = a9
T:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		n = l
		goto d
	}
	bk = Y + 1
	if uint32(bk) <= uint32((bj-aa)&X) {
		h = Z
		bh = aa
		Y = bk
		goto R
	}
	n = l
d:
	if n != 0 {
		goto b
	}
i:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bl
	ci = Fn12600(m, b, ch, 536, 2, bl, d, ab, ab, 9349104, c+16)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto b
P:
	a3 = a2
	Q = d + 1
	a4 = a1
	a5 = a0
U:
	R = (a4 + a3&255) * 9
	a6 = base.I32_rotl(R+a5, int32(7)) * 5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a7 != 0 {
		a3 = a7
		Q = Q + 1
		a4 = R
		a5 = a6
		goto U
	}
	S = R
	a8 = a6
	goto Q
V:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = cg
	goto d
r:
	goto V
S:
	Z = h + 20
	goto T
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bm == 0 {
		goto l
	}
	bn = bm
	f = y
W:
	v = f
	z = bn
X:
	bo = z & 255
	switch bo {
	case 0, 9, 10, 13, 32:
		goto Y
	default:
	}
	bp = v + 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	v = bp
	z = cl
	goto X
l:
	cx = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[cx].(func(*base.Module, int32))(m, y)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
Z:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bq)
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if br == bq {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(br)+64))
	if t == 0 {
		goto s
	}
	o = 0
	if t == o {
		p = o
		goto e
	}
	if f == 0 {
		p = o
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bs == 0 {
		p = o
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bu = base.I32_rotl(bt, int32(15))
	bv = bt ^ 15104
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bw != 0 {
		goto aa
	}
	ae = bv
	bC = bu
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	bE = ae * 81
	bF = 7
	af = 5
	ag = base.I32_rotl(bE+base.I32_rotl(bC+ae*9, bF)*af, bF) * af
	ah = ag ^ bE + base.I32_rotl(ag, int32(14))
	ai = ah ^ ag + base.I32_rotl(ah, int32(26))
	bG = ai ^ ah + base.I32_rotl(ai, af)
	bH = bG ^ ai + base.I32_rotl(bG, int32(24))
	aj = bs - 1
	bI = bH & aj
	bJ = bD + bI*20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK == 0 {
		p = o
		goto e
	}
	i = bJ
	bL = bK
	ak = 0
ac:
	if bL != bH|-2147483648 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cm == 0 {
		goto n
	}
	if f != bM {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cn != 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if co == 0 {
		goto t
	}
n:
	cp = Fn28015(m, bM, f)
	a = m.M
	if cp != 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cq != 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cr == 0 {
		goto t
	}
m:
	bN = ak + (bI + 1)
	if bN&aj != 0 {
		goto ad
	}
	al = bD
ae:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		p = o
		goto e
	}
	bO = ak + 1
	if uint32(bO) <= uint32((bN-am)&aj) {
		i = al
		bL = am
		ak = bO
		goto ac
	}
	p = o
e:
	if p != 0 {
		goto af
	}
s:
	ct = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bP
	cu = Fn12600(m, b, ct, 536, 2, bP, f, an, an, 9349053, c+32)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
af:
	if bo == 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(z)
	ao = z
	ap = v
ag:
	switch ao & 255 {
	case 0:
		goto l
	default:
		bn = ao
		f = ap
		goto W
	case 9, 10, 13, 32:
		goto ah
	}
Y:
	goto Z
aa:
	bx = bw
	ac = f + 1
	by = bv
	bz = bu
ai:
	ad = (by + bx&255) * 9
	bA = base.I32_rotl(ad+bz, int32(7)) * 5
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bB != 0 {
		bx = bB
		ac = ac + 1
		by = ad
		bz = bA
		goto ai
	}
	ae = ad
	bC = bA
	goto ab
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = cs
	goto e
t:
	goto aj
ad:
	al = i + 20
	goto ae
ah:
	bQ = ap + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	ao = cw
	ap = bQ
	goto ag
O:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cz&2 != 0 {
		goto ak
	}
	bR = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12269(m, bR, cC, cD, 23, bR)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto q
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12391(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto q
y:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cG&2 != 0 {
		goto al
	}
	bS = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12269(m, bS, cJ, cK, 23, bS)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
al:
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12391(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, an, b, ao, ap, aq, H, ar, as, at, au, av, aw, ax, ay, az int32
	var r, aA, aB, I, J, K, aC, aD, L, N, O, aE, aF, d, e, aG int32
	var aH, P, Q, aI, aJ, aK, aL, R, aM, aN, s, aO, S, T, aP, t int32
	var aQ, aR, aS, i, f, g, U, aT, aU, aV, aW, aX, aY, V, u, W int32
	var X, aZ, j, Y, a0, Z, k, v, a1, a2, a3, aa, w, x, a4, y int32
	var ab, a5, ac, z, a6, a7, a8, h, a9, ad, ba, bb, A, bc, bd, be int32
	var ae, l, af, bf, ag, bg, bh, B, bi, bj, n, bk, o, ah, bl, bm int32
	var ai, bn, bo, p, q, aj, C, ak, bp, D, bq, al, am, br, bs, E int32
	var bt, bu, bv, bw, bx, by, bz, F, bA, c int32
	G = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if l2 != 128 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ao != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if ap == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if aq != 0 {
		goto c
	}
	H = Fn13848(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if uint32(H) < 2 {
		c = H
		goto b
	}
c:
	as = Fn15949(m, l1, 51, 2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto f
	}
	au = Fn15938(m, l1, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	aw = Fn15938(m, l1, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto m
	}
f:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8976935, 872, 8807888)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = 0
	Fn13998(m, l0, 80, 786691, r, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = r
b:
	m.G0 = b + 16
	return c
a:
	return 0
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if aB == 0 {
		goto n
	}
	J = l0 + 2172
	K = l0 + 2176
o:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aD
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.B2i32(N != L)
	if O == 0 {
		goto p
	}
	R = N
q:
	if R != 0 {
		S = O
		goto g
	}
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8976935, 884, 8807888)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = 0
	Fn13998(m, l0, 80, 101, s, s)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = s
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = I + 396
	K = I + 400
	goto o
g:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if T == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if aP != 0 {
		goto h
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = t
	aQ = Fn13909(m, l0, l1, T, t)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		c = t
		goto b
	}
r:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if bj != 1 {
		goto i
	}
	n = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+2536))
	if bk != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+2536)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if bo != 0 {
		goto u
	}
	al = n
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+2536)) = al
	am = 1
w:
	if am != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15027(m, 8976935, 935, 8807888)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 786691, E, E)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c = E
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if aF != 0 {
		S = L
		goto g
	}
	d = b + 8
	e = b + 12
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+18)))
	switch aH&3 - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if P == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aL
	goto q
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23323626
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto d
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+400))
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+396))
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	goto d
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	i = 0
	f = i
	g = i
	U = i
B:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT+f))))
	aV = Fn13695(m, l0, aU, 131076)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		l = g
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+f))))
	V = 772
	u = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+980))
	if X == u {
		k = u
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+976))
	j = aZ
	Y = X
C:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if aY != a0 {
		goto D
	}
	k = j
k:
	if k == 0 {
		goto E
	}
	v = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+116))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	aa = k + a3&8
	w = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if w < v {
		h = v
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if x < 0 {
		h = v
		goto e
	}
	if x != 0 {
		goto F
	}
	y = 1
G:
	if w != 0 {
		goto H
	}
	z = y
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+116))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+40)))
	if a8&8 != 0 {
		h = z
		goto e
	}
	h = z
e:
	if h == 0 {
		l = g
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(a9+f))))
	if ad == 0 {
		goto J
	}
	bd = Fn13909(m, l0, l1, ad, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto K
	}
	ae = g + 1
	if S&base.B2i32(aS != i) == 0 {
		ag = ae
		goto L
	}
	l = ae
j:
	af = U + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(af) < uint32(bf) {
		f = f + 2
		g = l
		U = af
		goto B
	}
	ag = l
L:
	if ag != 0 {
		goto r
	}
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8976935, 928, 8807888)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 80, 101, B, B)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = B
	goto b
D:
	Z = Y - 1
	if Z != 0 {
		j = j + 40
		Y = Z
		goto C
	}
	k = u
	goto k
E:
	h = 0
	goto e
F:
	a4 = Fn14040(m, l0, V, x)
	a = m.M
	y = base.B2i32(a4 <= 0)
	goto G
H:
	ab = 0
	a5 = Fn14040(m, l0, V, w)
	a = m.M
	if ab <= a5 {
		goto M
	}
	ac = ab
N:
	z = ac
	goto I
M:
	ac = y
	goto N
J:
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8976935, 913, 8807888)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	A = 0
	Fn13998(m, l0, 80, 101, A, A)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = A
	goto b
K:
	c = 0
	goto b
i:
	bu = Fn15939(m, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto l
	}
	bw = Fn15939(m, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto l
	}
	c = 1
	goto b
s:
	o = l0 + 2512
	ah = n
O:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn15665(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	ai = ah + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+2536))
	if ai != bn {
		o = o + 4
		ah = ai
		goto O
	}
	goto t
u:
	p = l0 + 2512
	q = l0 + 2528
	aj = n
P:
	C = *(*int32)(unsafe.Add(a, uint32(p-1896)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	ak = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ak + 1
	if base.B2i32(0 < ak) != 1 {
		am = n
		goto w
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(q-1896))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bp)
	D = aj + 1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if D != bq {
		p = p + 4
		q = q + 2
		aj = D
		goto P
	}
	al = D
	goto v
l:
	Fn15026(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15027(m, 8976935, 941, 8807888)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	F = 0
	Fn13998(m, l0, 80, 786691, F, F)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = F
	goto b
}
func Fn14030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, e, W, f, aP, X, Y, Z, r, aa, ab, aQ, aR, aS, ac, ad int32
	var k, ae, af, ag, ah, n, L, l, aT, ai, aU, aV, N, aj, aW, aX int32
	var aY, d, aZ, ak, a0, a1, b, a2, s, al, am, a3, a4, a5, a6, a7 int32
	var an, ao, a8, a9, ba, bb, bc, bd, be, o, t, bf, ap, bg, aq, bh int32
	var ar, bi, bj, O, as, bk, bl, bm, at, au, av, aw, ax, P, bn, bo int32
	var ay, az, bp, aA, aB, aC, aD, bq, aE, br, bs, bt, Q, R, S, bu int32
	var bv, T, bw, aF, bx, c, by, bz, U, u, aG, v, aH, w, aI, V int32
	var aJ, p, bA, bB, bC, bD, bE, q int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, g, x, y, z, A, B, C, D int64
	var aK, h, aL, i, E, F, G, H, I, J, K, aM, j, aN int64
	aO = m.G0
	e = aO - 272
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(W) < uint32(f+aP) {
		goto b
	}
	X = 17740
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	if uint32(Y) <= uint32(X) {
		goto l
	}
	Z = Y
m:
	if uint32(Z) < uint32(W) {
		goto b
	}
	r = -3
	if f == 0 {
		q = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = 0
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	ab = 8
	aQ = aa<<(uint(ab)%32) | int32(uint32(aa)>>(uint(ab)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+270)) = uint16(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+272))
	ac = e + 264
	ad = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ad == 0 {
		goto n
	}
	k = ad
o:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if af == ae {
		ag = ae
		goto p
	}
	bF = *(*int64)(unsafe.Add(a, uint32(k)))
	bG = *(*int64)(unsafe.Add(a, uint32(ac)))
	if bF != bG {
		k = af
		goto o
	}
	ag = k
p:
	bH = *(*int64)(unsafe.Add(a, uint32(k)))
	bI = *(*int64)(unsafe.Add(a, uint32(ac)))
	if bH == bI {
		goto q
	}
	ah = ag
r:
	n = ah
s:
	if n == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a0 != a1 {
		goto b
	}
	b = ak
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a2 == 0 {
		goto v
	}
	ao = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 22, ao, a8+a9, f, ao, e+260)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if be != f {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f <= 8 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = 3
	as = bj + o>>(uint(O)%32)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(o&7)+uint32(_consts[81]))))
	bm = bk | bl
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bm)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = 1
	av = at>>(uint(O)%32) + au
	aw = f + at
	ax = (aw - au) >> (uint(O) % 32)
	if av < ax {
		goto x
	}
	aC = aw
	aD = ax
y:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = bq + aD
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aC&7)+uint32(_consts[82]))))
	bt = br | bs
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bt)
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = (Q - 1) >> 3
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(R+S))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q&7)+uint32(_consts[82]))))
	if bu != bv {
		goto h
	}
	if 0 < S {
		goto z
	}
A:
	Fn15908(m, R, 8978793, 690)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
h:
	if n != 0 {
		q = r
		goto c
	}
	c = Fn13413(m, e+264, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if c != 0 {
		goto B
	}
C:
	if b != 0 {
		goto i
	}
b:
	q = -1
c:
	m.G0 = e + 272
	return q
l:
	Z = X
	goto m
n:
	n = 0
	goto s
q:
	ah = k
	goto r
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = Fn15906(m, 40, 8978793, 76)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if l == 0 {
		d = 0
		goto f
	}
	if L == 0 {
		N = 0
		goto j
	}
	ai = Fn15905(m, L, 8978793, 80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ai != 0 {
		N = ai
		goto j
	}
	Fn15908(m, l, 8978793, 81)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = 0
f:
	if d == 0 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	b = d
	goto u
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = N
	aj = Fn15906(m, int32(uint32(L+7)>>3), 8978793, 91)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aj != 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+36)) = aj
		d = l
		goto f
	}
	Fn15908(m, N, 8978793, 93)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15908(m, l, 8978793, 94)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = 0
	goto f
i:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15908(m, bA, 8978793, 109)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15908(m, bC, 8978793, 110)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn15908(m, b, 8978793, 111)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
d:
	if n != 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	goto i
v:
	s = f
D:
	al = 256
	if uint32(al) <= uint32(s) {
		goto E
	}
	am = s
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 22, 0, e, am, 0, e+260)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 <= 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+260))
	an = s - a7
	if an != 0 {
		s = an
		goto D
	}
	q = r
	goto c
E:
	am = al
	goto F
w:
	if o+f <= o {
		goto g
	}
	t = o
G:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ap = bf + t>>3
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = 1
	bh = int32(int64(bg) | int64(aq<<(uint(t&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bh)
	ar = t + aq
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ar < bi+f {
		t = ar
		goto G
	}
	goto g
x:
	P = av
H:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bo = 255
	*(*uint8)(unsafe.Add(a, uint32(bn+P))) = uint8(bo)
	ay = 1
	az = P + ay
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = bp + f
	aB = (aA - ay) >> 3
	if az < aB {
		P = az
		goto H
	}
	aC = aA
	aD = aB
	goto y
z:
	T = S + 1
I:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(T+R-2))))
	if bw != 255 {
		goto h
	}
	aF = T - 1
	if 2 <= aF {
		T = aF
		goto I
	}
	goto A
B:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	U = *(*int32)(unsafe.Add(a, uint32(bz)+272))
	u = *(*int32)(unsafe.Add(a, uint32(U)))
	if u != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	p = c
e:
	if p != 0 {
		q = r
		goto c
	}
	goto C
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	p = c
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	if V == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	p = c
	goto e
M:
	v = u
	aH = aG
N:
	if aH == 0 {
		goto O
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 0 {
		goto K
	}
	i = *(*int64)(unsafe.Add(a, uint32(w)))
	E = 56
	F = 65280
	G = 40
	H = 16711680
	I = 24
	J = 4278190080
	K = 8
	aM = i<<(uint(E)%64) | i&F<<(uint(G)%64) | (i&H<<(uint(I)%64) | i&J<<(uint(K)%64)) | (int64(uint64(i)>>(uint(K)%64))&J | int64(uint64(i)>>(uint(I)%64))&H | (int64(uint64(i)>>(uint(G)%64))&F | int64(uint64(i)>>(uint(E)%64))))
	j = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = j<<(uint(E)%64) | j&F<<(uint(G)%64) | (j&H<<(uint(I)%64) | j&J<<(uint(K)%64)) | (int64(uint64(j)>>(uint(K)%64))&J | int64(uint64(j)>>(uint(I)%64))&H | (int64(uint64(j)>>(uint(G)%64))&F | int64(uint64(j)>>(uint(E)%64))))
	aI = base.B2i32(uint64(aN) < uint64(aM)) - base.B2i32(uint64(aM) < uint64(aN))
	if aI <= 0 {
		v = w
		aH = aI
		goto N
	}
	V = v
	aJ = w
	goto k
J:
	g = *(*int64)(unsafe.Add(a, uint32(u)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	aK = g<<(uint(x)%64) | g&y<<(uint(z)%64) | (g&A<<(uint(B)%64) | g&C<<(uint(D)%64)) | (int64(uint64(g)>>(uint(D)%64))&C | int64(uint64(g)>>(uint(B)%64))&A | (int64(uint64(g)>>(uint(z)%64))&y | int64(uint64(g)>>(uint(x)%64))))
	h = *(*int64)(unsafe.Add(a, uint32(c)))
	aL = h<<(uint(x)%64) | h&y<<(uint(z)%64) | (h&A<<(uint(B)%64) | h&C<<(uint(D)%64)) | (int64(uint64(h)>>(uint(D)%64))&C | int64(uint64(h)>>(uint(B)%64))&A | (int64(uint64(h)>>(uint(z)%64))&y | int64(uint64(h)>>(uint(x)%64))))
	aG = base.B2i32(uint64(aL) < uint64(aK)) - base.B2i32(uint64(aK) < uint64(aL))
	if aG <= 0 {
		goto M
	}
	V = 0
	aJ = u
	goto k
O:
	p = 0
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	p = c
	goto e
}
func Fn14815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var az, aA, aB, h, u, aC, aD, aE, aF, aG, v, aH, aI, aJ, aK, aL int32
	var aM, aN, e, w, aO, aP, x, y, i, z, aQ, A, B, C, D, j int32
	var E, aR, F, G, H, I, k, J, aS, K, L, N, O, aT, P, aU int32
	var l, aV, aW, aX, n, o, aY, aZ, a0, a1, a2, a3, Q, p, R, a4 int32
	var S, T, U, V, a5, a6, W, q, X, a7, Y, Z, aa, a8, a9, ab int32
	var r, ac, ba, ad, ae, af, ag, bb, ah, ai, bc, bd, be, bf, aj, s int32
	var ak, bg, al, am, an, ao, bh, bi, ap, t, aq, bj, ar, as, at, au int32
	var av, bk, bl, b, c, bm, bn, aw, d, bo, bp, ax, bq, br, f, bs int32
	var bt, bu, bv, g, ay, bw int32
	if l0 == 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch aB - 2 {
	case 0:
		goto y
	default:
	case 2:
		h = 23372144
		goto e
	case 4:
		goto z
	}
i:
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8987195, 309, 8995812)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = 104
c:
	ay = 0
	Fn15028(m, 16, g, ay, ay)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	return 0
x:
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8987195, 299, 8995812)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		g = 134
		goto c
	}
a:
	return 0
A:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aG&1 != 0 {
		goto B
	}
	v = 8476394
C:
	aH = Fn15968(m, l1, l2, 8763725, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = Fn15967(m, l1, l2, 8476381, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto E
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto F
	}
	w = 0
G:
	if w != 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	switch aP - 406 {
	case 0:
		x = 8887901
		goto k
	case 1:
		goto H
	default:
		b = 103
		c = 181
	}
b:
	Fn15026(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn15027(m, 8987195, c, 8995787)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = b
	goto c
e:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u == 0 {
		goto i
	}
	aC = Fn15968(m, l1, l2, 8494429, u)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto A
	}
	goto i
z:
	h = 23372160
	goto e
y:
	h = 23372152
	goto e
B:
	v = 8775802
	goto C
D:
	Fn15026(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15027(m, 8987195, 318, 8995812)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = 102
	goto c
E:
	return 0
j:
	aw = 0
	if e <= aw {
		goto I
	}
	d = aw
J:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	if bo == e {
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	if bp == e {
		goto L
	}
	ax = d + 16
	if ax != 656 {
		d = ax
		goto J
	}
	f = 0
f:
	if f == 0 {
		goto l
	}
	bs = Fn15968(m, l1, l2, 8624902, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto l
	}
	return 1
F:
	w = l1
	goto G
d:
	if e != 0 {
		goto j
	}
	return 1
k:
	if l2 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y == 0 {
		goto m
	}
	i = l2
	z = y
M:
	aQ = Fn28015(m, 8632053, z)
	a = m.M
	if aQ == 0 {
		goto N
	}
	A = i + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		i = A
		z = B
		goto M
	}
m:
	C = 0
O:
	if l2 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D == 0 {
		goto n
	}
	j = l2
	E = D
P:
	aR = Fn28015(m, 9005980, E)
	a = m.M
	if aR == 0 {
		goto Q
	}
	F = j + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		j = F
		E = G
		goto P
	}
n:
	H = 0
R:
	if l2 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto o
	}
	k = l2
	J = I
S:
	aS = Fn28015(m, 8994907, J)
	a = m.M
	if aS == 0 {
		goto T
	}
	K = k + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		k = K
		J = L
		goto S
	}
o:
	N = 0
U:
	if l1 != 0 {
		goto g
	}
	if C != 0 {
		goto g
	}
	if H != 0 {
		goto g
	}
	if N == 0 {
		goto V
	}
g:
	O = Fn14386(m, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = Fn14386(m, l3)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	l = Fn14386(m, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l == 0 {
		goto W
	}
	aW = Fn14867(m, l0, O, P, l, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto X
	}
	n = 524303
	o = 205
	aY = Fn15970(m, l1, l2, 8632053, O)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		b = n
		c = o
		goto b
	}
	a0 = Fn15970(m, l1, l2, 9005980, P)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		b = n
		c = o
		goto b
	}
	a2 = Fn15970(m, l1, l2, 8994907, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		b = n
		c = o
		goto b
	}
V:
	if l2 == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto p
	}
	p = l2
	R = Q
Y:
	a4 = Fn28015(m, 8610918, R)
	a = m.M
	if a4 == 0 {
		goto Z
	}
	S = p + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		p = S
		R = T
		goto Y
	}
p:
	U = 0
aa:
	if U|l1 == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto ab
	}
	a5 = Fn15970(m, l1, l2, 8610918, V)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto q
	}
	b = 524303
	c = 220
	goto b
H:
	x = 8887876
	goto k
N:
	C = i
	goto O
Q:
	H = j
	goto R
T:
	N = k
	goto U
W:
	b = 524291
	c = 194
	goto b
X:
	b = 141
	c = 199
	goto b
q:
	if l2 == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W == 0 {
		goto r
	}
	q = l2
	X = W
ac:
	a7 = Fn28015(m, 8809681, X)
	a = m.M
	if a7 == 0 {
		goto ad
	}
	Y = q + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		q = Y
		X = Z
		goto ac
	}
r:
	aa = 0
ae:
	if aa|l1 == 0 {
		goto s
	}
	a8 = Fn15968(m, l1, l2, 8809681, x)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto s
	}
	b = 524303
	c = 230
	goto b
Z:
	U = p
	goto aa
ab:
	b = 122
	c = 215
	goto b
s:
	if l2 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab == 0 {
		goto t
	}
	r = l2
	ac = ab
af:
	ba = Fn28015(m, 8587616, ac)
	a = m.M
	if ba == 0 {
		goto ag
	}
	ad = r + 20
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		r = ad
		ac = ae
		goto af
	}
t:
	af = 0
ah:
	if af|l1 == 0 {
		goto u
	}
	ag = 173
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah == 0 {
		goto ai
	}
	ai = Fn14893(m, l0, ah, bb, l4, l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ai == 0 {
		goto aj
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l4)))
	be = Fn15969(m, l1, l2, 8587616, bd, ai)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto u
	}
	b = 524303
	c = 253
	goto b
ad:
	aa = q
	goto ae
u:
	if l2 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj == 0 {
		goto v
	}
	s = l2
	ak = aj
ak:
	bg = Fn28015(m, 8585337, ak)
	a = m.M
	if bg == 0 {
		goto al
	}
	al = s + 20
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		s = al
		ak = am
		goto ak
	}
v:
	an = 0
am:
	if an|l1 == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao == 0 {
		goto h
	}
	bh = Fn15970(m, l1, l2, 8585337, ao)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto h
	}
	b = 524303
	c = 265
	goto b
ag:
	af = r
	goto ah
ai:
	b = ag
	c = 242
	goto b
aj:
	b = ag
	c = 247
	goto b
h:
	if l2 == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 0 {
		goto w
	}
	t = l2
	aq = ap
an:
	bj = Fn28015(m, 8934631, aq)
	a = m.M
	if bj == 0 {
		goto ao
	}
	ar = t + 20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		t = ar
		aq = as
		goto an
	}
w:
	at = 0
ap:
	if at|l1 == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if au == 0 {
		goto d
	}
	if av == 0 {
		goto d
	}
	bk = Fn15969(m, l1, l2, 8934631, au, av)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto d
	}
	b = 524303
	c = 280
	goto b
al:
	an = s
	goto am
ao:
	at = t
	goto ap
l:
	Fn15026(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn15027(m, 8987195, 346, 8995812)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = 141
	goto c
I:
	f = 0
	goto f
L:
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	f = br
	goto f
K:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	f = bq
	goto f
}
func Fn16240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, af, h, ag, D, i, j, ah, ai, aj, c, p, ak, al, am, q int32
	var r, an, ao, ap, k, aq, ar, as, at, au, av, aw, ax, E, F, ay int32
	var az, G, H, aA, g, I, J, aB, aC, aD, aE, s, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, K, l, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, t, a0, a1, a2, a3, b, a4, n, L, u, N, O, a5 int32
	var a6, P, v, a7, w, Q, x, a8, R, a9, ba, e, S, bb, T, bc int32
	var o, U, y, V, W, bd, be, X, z, bf, A, Y, B, bg, Z, bh int32
	var bi, f, aa, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ab, bt, bu int32
	var ac, ad, bv, ae, d int32
	C = 0
	af = m.G0
	h = af - 16
	m.G0 = h
	if l0 == C {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = ag
l:
	if D <= 0 {
		d = 1
		goto c
	}
	i = C
m:
	j = 0
	if l0 == j {
		c = j
		goto g
	}
	if i < 0 {
		c = j
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah <= i {
		c = j
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+i<<2)))
	c = aj
g:
	p = Fn16246(m, c, 156)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if p != 0 {
		goto n
	}
	q = j
o:
	r = Fn16246(m, c, 157)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r != 0 {
		goto p
	}
	k = 0
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = Fn16144(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	switch ar - 150 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	case 5:
		goto u
	}
b:
	ac = 1
	ad = i + ac
	if l0 == 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = bv
w:
	if ad < ae {
		i = ad
		goto m
	}
	d = ac
c:
	m.G0 = h + 16
	return d
k:
	D = -1
	goto l
f:
	d = 0
	goto c
a:
	return 0
n:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al != 30 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = am
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if ao != 4 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = ap
	goto q
u:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = Fn16144(m, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 155 {
		goto x
	}
	ab = 0
y:
	bt = Fn16240(m, ab, l1, l2, l3, l4, l5)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto b
	}
	goto f
t:
	if l3 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = Fn16144(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 4294967293 <= uint32(aL-155) {
		goto z
	}
	K = -1
A:
	if K != 158 {
		goto b
	}
	l = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = Fn16144(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 152 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn16144(m, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 158 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	t = Fn14161(m, aZ, 23567732, l4, l5)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn17097(m, t, l4, l5)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto B
	}
	Fn17095(m, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	b = 0
C:
	if b == 0 {
		d = l
		goto c
	}
	if k == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	n = 0
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if L == n {
		goto D
	}
	if b == 0 {
		e = n
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if P == 0 {
		goto E
	}
	w = P
F:
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if Q == 0 {
		goto G
	}
	R = Q
H:
	a9 = Fn14148(m, R, L, a4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = a9
d:
	S = e
I:
	if S != 0 {
		goto j
	}
	Fn17095(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = l
	goto c
s:
	if l2 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az != 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G0
	g = aA - 16
	m.G0 = g
	I = g + 12
	J = g + 8
	if I != 0 {
		goto J
	}
K:
	if J != 0 {
		goto L
	}
M:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = Fn16236(m, aD, 23329804, l1, -1, aE, l4, l5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.G0 = g + 16
	if s == 0 {
		d = G
		goto c
	}
	aG = Fn15483(m, s, l4, l5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	Fn14170(m, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aJ == 0 {
		d = G
		goto c
	}
	goto b
r:
	if l2 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = Fn16144(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 150 {
		goto N
	}
	E = 0
O:
	F = Fn15483(m, E, l4, l5)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	if F != 0 {
		goto b
	}
	goto f
N:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = ax
	goto O
J:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aB
	goto K
L:
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	goto M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn16144(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = aP
	goto A
B:
	b = t
	goto C
j:
	if q == 0 {
		goto h
	}
	T = Fn14128(m, h+12, q)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if T < 0 {
		goto h
	}
	o = 0
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U == o {
		goto P
	}
	if b == 0 {
		f = o
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if X == 0 {
		goto Q
	}
	A = X
R:
	Y = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Y == 0 {
		goto S
	}
	Z = Y
T:
	bh = Fn14148(m, Z, U, T)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
e:
	aa = f
U:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn15908(m, bj, 8978316, 251)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	Fn17095(m, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = l
	goto c
D:
	u = 1
	if b == 0 {
		e = u
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if N == 0 {
		e = u
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = u
		goto d
	}
	Fn14151(m, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 0
	S = 1
	goto I
E:
	v = Fn14198(m, 23567848)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	if v == 0 {
		e = n
		goto d
	}
	w = v
	goto F
G:
	x = Fn14153(m, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	if x == 0 {
		e = n
		goto d
	}
	R = x
	goto H
h:
	bm = Fn16524(m, l3, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto b
	}
	Fn17095(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = l
	goto c
P:
	y = 1
	if b == 0 {
		f = y
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if V == 0 {
		f = y
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W == 0 {
		f = y
		goto e
	}
	Fn14151(m, W)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	aa = 1
	goto U
Q:
	z = Fn14198(m, 23567848)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	if z == 0 {
		f = o
		goto e
	}
	A = z
	goto R
S:
	B = Fn14153(m, 12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	if B == 0 {
		f = o
		goto e
	}
	Z = B
	goto T
x:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = bs
	goto y
v:
	ae = -1
	goto w
}
func Fn19077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, Y, N, Q, d, b, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, Z, aa, ab, ac, ad, ae, af, R, S, ag, O, T int32
	var ah, U, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, I, at, au int32
	var av, A, B, C, D, E, F, G, e, f, g, h, i, j, k, V int32
	var W, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, J, K, L, aM, P, aN, aO, aP, aQ, X, aR, aS, aT, aU, aV int32
	var aW, H int32
	c = 0
	Y = m.G0
	N = Y - 16
	m.G0 = N
	if l0 == c {
		H = c
		goto d
	}
	if l1 == 0 {
		J = c
		K = c
		L = c
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 0 {
		J = c
		K = c
		L = c
		goto f
	}
	d = l1
	b = Q
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
	s = c
	t = c
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Z - 98 {
	case 0:
		goto l
	default:
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
	case 11:
		goto m
	case 14:
		goto n
	case 17:
		goto o
	}
b:
	V = d + 20
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		d = V
		b = W
		l = A
		n = B
		o = C
		p = D
		q = E
		r = F
		s = G
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		goto k
	}
	if e == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = Fn15981(m, e, ax<<1<<3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != 0 {
		goto i
	}
	H = 0
d:
	m.G0 = N + 16
	return H
f:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aM != 0 {
		goto p
	}
	P = 0
q:
	if P == 0 {
		goto g
	}
	if K == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = Fn15996(m, K, P, aO<<2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	if aP != 0 {
		goto g
	}
	H = 0
	goto d
a:
	A = l
	B = n
	C = o
	D = p
	E = q
	F = r
	G = s
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	k = z
	goto b
e:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	Fn15027(m, 8966121, I, 8615322)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	Fn15028(m, 57, 252, 8909657, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	H = 0
	goto d
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ai != 101 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aj != 99 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ak != 117 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al != 114 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if am != 105 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if an != 116 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ao != 121 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ap != 45 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	switch aq - 98 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	}
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch af - 114 {
	case 0:
		goto t
	default:
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	case 3:
		goto u
	}
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ab != 97 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch ac - 110 {
	case 0:
		goto v
	default:
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	case 10:
		goto w
	}
l:
	aa = Fn28015(m, 8508034, b+1)
	a = m.M
	if aa != 0 {
		goto a
	}
	if l == 0 {
		A = d
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = d
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	}
	I = 114
	goto e
w:
	ae = Fn28015(m, 8773953, b+3)
	a = m.M
	if ae != 0 {
		goto a
	}
	if q == 0 {
		A = l
		B = n
		C = o
		D = p
		E = d
		F = r
		G = s
		e = t
		f = u
		g = d
		h = w
		i = x
		j = y
		k = z
		goto b
	}
	I = 144
	goto e
v:
	ad = Fn28015(m, 8445320, b+3)
	a = m.M
	if ad != 0 {
		goto a
	}
	if r == 0 {
		A = l
		B = n
		C = o
		D = p
		E = q
		F = d
		G = s
		e = t
		f = d
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	}
	I = 133
	goto e
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T != 98 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	U = ah
y:
	if U != 0 {
		goto a
	}
	if p == 0 {
		A = l
		B = n
		C = o
		D = d
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = d
		j = y
		k = z
		goto b
	}
	I = 172
	goto e
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R != 105 {
		goto z
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if S != 118 {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	O = ag
j:
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = d
		e = t
		f = u
		g = v
		h = d
		i = x
		j = y
		k = z
		goto b
	}
	I = 161
	goto e
z:
	O = 105 - R
	goto j
A:
	O = 118 - S
	goto j
x:
	U = 98 - T
	goto y
s:
	as = Fn28015(m, 8398971, b+10)
	a = m.M
	if as != 0 {
		goto a
	}
	if n == 0 {
		A = l
		B = d
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = d
		goto b
	}
	I = 231
	goto e
r:
	ar = Fn28015(m, 8508034, b+10)
	a = m.M
	if ar != 0 {
		goto a
	}
	if o == 0 {
		A = l
		B = n
		C = d
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = d
		k = z
		goto b
	}
	I = 220
	goto e
c:
	return 0
i:
	if j == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = Fn15981(m, j, aB<<3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC == 0 {
		H = 0
		goto d
	}
B:
	if g == 0 {
		goto C
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	aG = Fn15981(m, g, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG == 0 {
		H = 0
		goto d
	}
C:
	if k == 0 {
		J = f
		K = h
		L = i
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	aK = Fn15976(m, k, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if aK != 0 {
		J = f
		K = h
		L = i
		goto f
	}
	H = 0
	goto d
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if X == 0 {
		goto h
	}
	if L == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = Fn15996(m, L, X, aS<<1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto h
	}
	H = 0
	goto d
p:
	P = l0
	goto q
h:
	if J == 0 {
		goto D
	}
	aV = Fn15994(m, J, 9357320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	if aV == 0 {
		H = 0
		goto d
	}
D:
	H = 1
	goto d
}
func Fn19241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, e, aA, k, aB, aC, aD, b, f, I, aE, aF, aG, aH, l, g int32
	var aI, aJ, aK, aL, J, aM, n, aN, aO, w, aP, aQ, K, L, aR, N int32
	var O, P, aS, x, aT, Q, R, o, aU, y, S, T, aV, aW, aX, aY int32
	var p, U, aZ, a0, V, W, d, z, A, B, X, q, Y, a1, a2, Z int32
	var aa, a3, a4, ab, ac, C, D, ad, ae, af, r, ag, ah, a5, a6, ai int32
	var aj, ak, s, al, t, a7, E, am, an, a8, u, h, i, ao, a9, F int32
	var ap, aq, ba, G, ar, as, bb, at, au, bc, av, bd, aw, v, ax, be int32
	var H, ay, az, c int32
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA == j {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if l3 == 0 {
		b = e
		goto f
	}
	if l4 == 0 {
		b = e
		goto f
	}
	aB = Fn19252(m, l0, 2, l3, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		c = j
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b = aD
f:
	if l2 == 0 {
		p = j
		goto c
	}
	f = b + 238
	I = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if I != 0 {
		goto g
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = Fn15089(m, aE, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		goto i
	}
	l = l1
	g = l2
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aK = Fn15090(m, aI, f, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(g) < uint32(aM) {
		goto l
	}
	w = 0
	aP = Fn15091(m, J, l, w)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		c = w
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = g - K
	if L == 0 {
		p = w
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	N = f + aR
	O = 1
	P = N - O
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	x = aS + O
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(x)
	if x&255 == x {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Q = aT - 1
	if Q == 0 {
		goto d
	}
	R = Q
	o = N - 2
m:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = aU + 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(y)
	if y&255 == y {
		goto d
	}
	S = 1
	T = R - S
	if T != 0 {
		R = T
		o = o - S
		goto m
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = Fn15089(m, aV, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX != 0 {
		l = l + K
		g = L
		goto j
	}
	c = 0
a:
	return c
b:
	return 0
c:
	U = 0
	aZ = Fn19252(m, l0, 3, U, U)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		c = p
		goto a
	}
	V = 16
	W = e + V
	d = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if d == 0 {
		goto n
	}
	z = d + e
	if d == 1 {
		goto o
	}
	A = 0
	B = A
	X = A
p:
	q = z + B
	Y = q + 15
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+126))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = a1 + (X + a2)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	aa = q + 14
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+125))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = 8
	ac = a3 + (a4 + int32(uint32(Z)>>(uint(ab)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ac)
	C = int32(uint32(ac) >> (uint(ab) % 32))
	D = B - 2
	if A-d&-2 != D {
		B = D
		X = C
		goto p
	}
	ad = z + D
	ae = ad + 15
	if d&1 == 0 {
		aj = C
		ak = ae
		goto q
	}
	af = C
	r = ae
	ag = ad + 127
r:
	ah = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag-ah))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ai = a5 + (af + a6)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	aj = int32(uint32(ai) >> 8)
	ak = r - ah
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aj == 0 {
		u = s
		goto e
	}
	if s == d {
		u = s
		goto e
	}
	al = d - s
	t = ak
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	E = a7 + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(E)
	if E&255 == E {
		goto t
	}
	am = 1
	an = al + am
	if an != 0 {
		al = an
		t = t - am
		goto s
	}
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	u = a8
e:
	h = u + W
	i = 1
	ao = h - i
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	F = 255
	ap = a9 + k&F
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = h - 2
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	G = 8
	ar = ba + int32(uint32(ap)>>(uint(G)%32)) + int32(uint32(k)>>8)&F
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	as = h - 3
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = bb + int32(uint32(ar)>>(uint(G)%32)) + int32(uint32(k)>>(uint(V)%32))&F
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	au = h - 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = bc + int32(uint32(at)>>(uint(G)%32)) + int32(uint32(k)>>24)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(av)
	if uint32(av) < 256 {
		c = i
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aw = bd - 4
	if aw == 0 {
		c = i
		goto a
	}
	v = h - 5
	ax = aw
u:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	H = be + 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(H)
	if H&255 == H {
		c = i
		goto a
	}
	ay = 1
	az = ax - ay
	if az != 0 {
		v = v - ay
		ax = az
		goto u
	}
	c = i
	goto a
g:
	base.MemoryCopy(m, f, b+16, I)
	goto h
i:
	return 0
k:
	return 0
l:
	n = 0
	aN = Fn15091(m, J, f, n)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN == 0 {
		c = n
		goto a
	}
	if g == 0 {
		p = n
		goto c
	}
	base.MemoryCopy(m, l, f, g)
	p = n
	goto c
n:
	u = 0
	goto e
o:
	af = 0
	r = d + W - 1
	ag = z + 127
	goto r
}
func Fn19901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, J, b, K, j, t, c, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, u, v, k, d, l, w, x int32
	var e, f, y, aK, g, aL, aM, z, aN, aO, aP, A, aQ, aR, aS, B int32
	var aT, aU, aV, n, o, p, h, C, aW, aX, aY, q, D, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, r, E, i, bd, be int32
	var bf, F, bg int32
	var s, bh, G, bi, bj, H int64
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto b
	}
	b = l0 + 208
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	if l2 == 12 {
		goto c
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	j = b - -64
	if uint32(l2) < 16 {
		goto d
	}
	t = l2
	c = l1
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = L ^ N
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	R = P ^ Q
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	U = S ^ T
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	as = aq ^ ar
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	av = at ^ au
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	ay = aw ^ ax
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aB = az ^ aA
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+78)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aE = aC ^ aD
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	aH = aF ^ aG
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[aI].(func(*base.Module, int32, int32))(m, j, l0+304)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = 16
	v = c + u
	k = t - u
	if 15 < uint32(k) {
		t = k
		c = v
		goto e
	}
	d = k
	l = v
f:
	if d != 0 {
		goto g
	}
h:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	a2 = a1 ^ int32(uint32(l2)>>29)
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	a4 = a3 ^ int32(uint32(l2)>>21)
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	a6 = a5 ^ int32(uint32(l2)>>13)
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+78)))
	a8 = a7 ^ int32(uint32(l2)>>5)
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	ba = a9 ^ l2<<3
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[bb].(func(*base.Module, int32, int32))(m, j, l0+304)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = 8
	i = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(r, E) + 1
i:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	bd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	be = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, b, l0+240, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	F = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(F)%32)) ^ base.I32_rotr(i, F)
	bg = m.G0
	m.G0 = bg + 32
	return 1
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16777216
	i = 2
	goto i
d:
	d = l2
	l = l1
	goto f
a:
	return 0
g:
	w = d & 3
	x = 0
	if 4 <= uint32(d) {
		goto j
	}
	o = x
k:
	p = l + o
	h = b + o - -64
	C = w
l:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aY)
	q = 1
	D = C - q
	if D != 0 {
		p = p + q
		h = h + q
		C = D
		goto l
	}
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[aZ].(func(*base.Module, int32, int32))(m, j, l0+304)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto h
j:
	e = x
n:
	f = b + e
	y = f - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	g = l + e
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aM)
	z = f + 65
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aP)
	A = f + 66
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aS)
	B = f + 67
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aV)
	n = e + 4
	if d&12 != n {
		e = n
		goto n
	}
	if w == 0 {
		goto m
	}
	o = n
	goto k
}
func Fn20494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, h, e, G, H, I, J, s, l, n, K, L, c, N, O, P int32
	var Q, R, S, T, f, g, U, V, W, X, d, Y, Z, aa, ab, ac int32
	var ad, i, j, ae, af, o, ag, t, u, v, ah, w, x, ai, b, aj int32
	var y, z, ak, al, am, A, B, C, an, D, ao, ap, p, E, q, aq int32
	var r, ar, as, at, au, av, aw, ax, ay int32
	var k int64
	F = m.G0
	h = F - 32
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if e == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if G == 1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	s = 12
	l = I + J*s
	n = l - s
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l-4))))
	if K != 0 {
		goto c
	}
	if l2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch L - 6 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
c:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	Fn19984(m, l0, 9279964, h+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	if l1 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, au, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	m.G0 = h + 32
	return
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, aw, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn20557(m, l0, e, n, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
k:
	Fn19984(m, l0, 8527514, 0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto g
	}
a:
	return
h:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o | ag
	t = l - 2
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	v = u | o
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(v)
	if u&1 == 0 {
		goto i
	}
	if v&96 == 0 {
		goto i
	}
	Fn19984(m, l0, 9011578, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	w = 0
	if l1 == w {
		r = w
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 60 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, ai, 52)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	ak = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(ak)
	al = 173
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am & 4194824
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y < A {
		goto p
	}
	C = z
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(an)+132))
	if C <= D {
		q = b
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	Fn19984(m, l0, 9244169, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = b
	E = ap
s:
	if E&255 == 72 {
		r = p
		goto j
	}
	q = p
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l-7))))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(aq)
	r = q
j:
	Fn20557(m, l0, e, n, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
l:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y&223 != 83 {
		i = d
		j = 115
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Z&223 != 84 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aa&223 != 79 {
		goto u
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ab&223 != 82 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&223 != 69 {
		goto w
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ad&223 == 68 {
		goto x
	}
	i = d + 5
	j = 100
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[87]))))
	if j != af {
		goto c
	}
x:
	o = 64
	goto h
e:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+36)))
	X = W - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(X)
	o = 32
	goto h
m:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N&223 != 86 {
		f = c
		g = 118
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if O&223 != 73 {
		goto y
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if P&223 != 82 {
		goto z
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if Q&223 != 84 {
		goto A
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&223 != 85 {
		goto B
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if S&223 != 65 {
		goto C
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if T&223 == 76 {
		goto e
	}
	f = c + 6
	g = 108
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[87]))))
	if g != V {
		goto c
	}
	goto e
y:
	f = c + 1
	g = 105
	goto b
z:
	f = c + 2
	g = 114
	goto b
A:
	f = c + 3
	g = 116
	goto b
B:
	f = c + 4
	g = 117
	goto b
C:
	f = c + 5
	g = 97
	goto b
t:
	i = d + 1
	j = 116
	goto d
u:
	i = d + 2
	j = 111
	goto d
v:
	i = d + 3
	j = 114
	goto d
w:
	i = d + 4
	j = 101
	goto d
o:
	p = l1
	E = x
	goto s
p:
	B = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = B
	goto q
}
func Fn20861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, aG, aH, o, z, Y, aI, aJ, aK, aL, c, e, p, aM, aN, Z int32
	var aO, aP, aQ, b, k, aa, ab, aR, aS, aT, aU, f, ac, A, ad, ae int32
	var af, aV, ag, B, ah, ai, C, D, aj, aW, aX, aY, q, aZ, a0, a1 int32
	var ak, g, E, al, a2, am, F, a3, r, an, a4, l, G, H, a5, ao int32
	var s, t, I, J, ap, n, a6, K, L, N, aq, ar, as, O, at, P int32
	var au, av, aw, ax, h, d, u, Q, R, ay, v, S, a7, T, U, V int32
	var az, aA, aB, W, aC, X, aD, aE, i, j, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, w, x, bi, bj int32
	var aF, bk int64
	_, _, _ = aX, bc, be
	y = 0
	aG = m.G0
	m.G0 = aG - 32
	aH = m.G0
	if aH < y {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(z))%64)&-6148914691236517206 != 0 {
		goto a
	}
	Y = 514
	if z&Y != Y {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if aI != 1 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = aJ
m:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if p&2 == 0 {
		goto g
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aM != 1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = aN
c:
	if l1 == 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k == 0 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ab = 514
	if aa&ab != ab {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aR != 1 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = aS
o:
	if f == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ac == 0 {
		goto p
	}
	A = f
	ad = ac
	ae = 0
q:
	if uint32(ad&255) < 192 {
		goto r
	}
	ag = A
s:
	B = ag + 1
	ah = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if ah < -64 {
		ag = B
		goto s
	}
	ai = B
	C = ah
t:
	D = ae + 1
	if C&255 != 0 {
		A = ai
		ad = C
		ae = D
		goto q
	}
	aF = base.I64_extend_i32_u(D) << 3
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bk = int64(*(*int32)(unsafe.Add(a, uint32(aW)+120)))
	if bk < aF {
		goto u
	}
	q = Fn19930(m, aF)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if q == 0 {
		goto v
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a1 == 0 {
		goto w
	}
	ak = q + D<<2
	g = f
	E = y
x:
	al = E << 2
	*(*int32)(unsafe.Add(a, uint32(q+al))) = g
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(a2) < 192 {
		goto y
	}
	am = g
z:
	F = am + 1
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if a3 < -64 {
		am = F
		goto z
	}
	r = F
A:
	*(*int32)(unsafe.Add(a, uint32(al+ak))) = r - g
	an = E + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a4 != 0 {
		g = r
		E = an
		goto x
	}
	l = q
	G = an
	H = ak
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if ao&1 == 0 {
		h = b
		d = c
		goto i
	}
	if b == 0 {
		h = b
		d = c
		goto i
	}
	s = b
	t = c
C:
	I = H
	J = l
	ap = G
D:
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(n) <= uint32(s) {
		goto E
	}
F:
	au = 4
	av = ap - 1
	if av != 0 {
		I = I + au
		J = J + au
		ap = av
		goto D
	}
	h = s
	d = t
i:
	if ao&2 == 0 {
		goto G
	}
	if h == 0 {
		goto H
	}
	u = h
I:
	Q = H
	R = l
	ay = G
J:
	v = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(v) <= uint32(u) {
		goto K
	}
L:
	aD = 4
	aE = ay - 1
	if aE != 0 {
		Q = Q + aD
		R = R + aD
		ay = aE
		goto J
	}
	i = u
	j = d
d:
	if l1 == 1 {
		w = i
		x = j
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a8 != 0 {
		goto M
	}
N:
	bg = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[bg].(func(*base.Module, int32))(m, l)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	w = i
	x = j
e:
	Fn20062(m, l0, x, w, 1, -1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
a:
	bj = m.G0
	m.G0 = bj + 32
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if z&1 != 0 {
		goto a
	}
	aK = Fn19937(m, o, 1)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		c = aK
		goto m
	}
b:
	return
g:
	if p&16 != 0 {
		goto O
	}
	if p&1 != 0 {
		b = 0
		goto c
	}
	aP = Fn20054(m, e, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	b = aP
	goto c
O:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p&1024 == 0 {
		b = Z
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	b = aO + Z
	goto c
n:
	l = 23788068
	G = 1
	H = 23788064
	goto B
h:
	if aa&1 != 0 {
		goto a
	}
	aT = Fn19937(m, k, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	f = aT
	goto o
p:
	w = b
	x = c
	goto e
r:
	af = A + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ai = af
	C = aV
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	aX = Fn19988(m, aj, 8766842, -1, 1, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto a
v:
	Fn20064(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto a
w:
	w = b
	x = c
	goto e
y:
	r = g + 1
	goto A
P:
	i = y
	j = aw
	goto d
Q:
	aw = n + t
	ax = s - n
	if ax != 0 {
		s = ax
		t = aw
		goto C
	}
	goto P
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 0
	if n == K {
		P = K
		goto j
	}
	L = t
	N = a6
	aq = n
R:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ar == as {
		goto S
	}
	P = ar - as
j:
	if P == 0 {
		goto Q
	}
	goto F
S:
	O = 1
	at = aq - O
	if at != 0 {
		L = L + O
		N = N + O
		aq = at
		goto R
	}
	P = K
	goto j
G:
	i = h
	j = d
	goto d
H:
	i = h
	j = d
	goto d
T:
	i = 0
	j = d
	goto d
U:
	if S != 0 {
		u = S
		goto I
	}
	goto T
K:
	S = u - v
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	T = 0
	if v == T {
		X = T
		goto k
	}
	U = d + S
	V = a7
	az = v
V:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aA == aB {
		goto W
	}
	X = aA - aB
k:
	if X == 0 {
		goto U
	}
	goto L
W:
	W = 1
	aC = az - W
	if aC != 0 {
		U = U + W
		V = V + W
		az = aC
		goto V
	}
	X = T
	goto k
M:
	a9 = *(*int32)(unsafe.Add(a, _consts[90]))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = 25704416
	bd = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = bd - ba
	be = 25704452
	bf = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = bf - 1
	goto N
}
func Fn21066(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, j, n, U, V, W, x, y, X, o, Y, p, k, z, Z, aa int32
	var ab, ac, A, B, q, ad, d, ae, af, ag, b, C, ah, r, ai, aj int32
	var ak, al, am, g, an, ao, s, ap, aq, f, ar, as, D, E, F, at int32
	var G, au, H, t, u, h, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, i, aI, aJ, aK, aL, aM, I, c, v, aN, J, K, aO int32
	var w, aP, aQ, aR, L, aS, aT, aU, aV, aW, aX, aY, e int32
	var N, l, O, P, aZ, Q, R, a0, S int64
	T = m.G0
	j = T - 16
	m.G0 = j
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 1 {
		goto l
	}
m:
	if 2 < n {
		goto n
	}
f:
	q = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if ad&32 == q {
		H = q
		t = q
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	N = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	C = Fn21068(m, d, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if C != 0 {
		f = C
		goto c
	}
	r = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ai != 0 {
		g = r
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj == 0 {
		goto o
	}
	if O <= l {
		g = r
		goto d
	}
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, b, 1, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = al
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an == 0 {
		f = g
		goto c
	}
	if g != 0 {
		f = g
		goto c
	}
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = m.T0[ao].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, b, 0, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq == 0 {
		f = s
		goto c
	}
	if s == 0 {
		goto q
	}
	f = s
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar == 0 {
		goto r
	}
	if N <= P {
		goto h
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
h:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(as)+8))
	E = 0
	if f == E {
		goto t
	}
	F = E
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	G = at & -111
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = G | 78
	au = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if au == 0 {
		H = F
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = G | 79
	e = f
b:
	m.G0 = j + 16
	return e
n:
	switch n - 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = aI + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = Fn19972(m, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = aM - 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aK != 100 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I | 4
i:
	e = 0
	goto b
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+60))
	if W == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if y <= 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+20))
	o = 0
y:
	Y = *(*int32)(unsafe.Add(a, uint32(X+o<<2)))
	p = Y + 20
z:
	k = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if k == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if z == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if Z != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != 0 {
		p = A
		goto z
	}
	B = o + 1
	if B != y {
		o = B
		goto y
	}
	goto m
A:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	if ac == 0 {
		goto e
	}
	goto B
g:
	if H|t != 0 {
		e = t
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(u)+8))
C:
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int64) int32)(m, u, h, 0, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ay != 0 {
		goto C
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+24))
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if az == 0 {
		goto D
	}
	if Q <= R {
		goto j
	}
E:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aC | aD | 78
	e = aw
	goto b
a:
	return 0
o:
	if O < l {
		goto p
	}
	g = r
	goto d
r:
	if N < P {
		goto s
	}
	goto h
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(D)+24))
	F = base.B2i32(l != aZ)
	goto u
D:
	if Q < R {
		goto E
	}
	goto j
w:
	aF = Fn21069(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aE | 1
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I | 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < a0 {
		goto F
	}
G:
	J = 0
	K = Fn19982(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(aP)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	aQ = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	if K == w {
		goto H
	}
k:
	L = Fn19983(m, v, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if L == 0 {
		e = J
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = Fn19995(m, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	aW = Fn19948(m, 8580673, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aW
	e = L
	goto b
F:
	Fn19981(m, v, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto G
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if aR == 0 {
		e = J
		goto b
	}
	goto k
	goto k
}
func Fn21325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aE, d, i, j, aF, aG, k, E, l, n, F, G, u, H, I int32
	var e, v, J, K, L, w, aH, x, o, p, N, O, y, P, Q, f int32
	var z, R, g, q, S, T, U, V, W, X, Y, Z, aa, ab, ac, h int32
	var r, ad, ae, af, ag, ah, ai, aj, A, aI, aJ, ak, b, al, am, aK int32
	var B, an, C, D, ao, ap, aq, aL, aM, s int32
	var ar, as, at, au, av, aw float32
	var c, aN, aO, aP, aQ, aR, aS, aT, aU, ax, ay, az, aA, aB, aC, aD int64
	t = 0
	aE = m.G0
	d = aE - 96
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == t {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	l = j + 12
	n = d + 60
	F = t
d:
	G = 4
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	H = 16
	I = -16711936
	e = 8
	*(*int32)(unsafe.Add(a, uint32(n-G))) = int32(uint32((u^base.I32_rotr(u, H))&I)>>(uint(e)%32)) ^ base.I32_rotr(u, e)
	v = *(*int32)(unsafe.Add(a, uint32(l+G)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(uint32((v^base.I32_rotr(v, H))&I)>>(uint(e)%32)) ^ base.I32_rotr(v, e)
	J = F + 2
	if uint32(J) < uint32(k) {
		l = l + e
		n = n + e
		F = J
		goto d
	}
	K = aG<<8 | aF
	if 2 <= uint32(K) {
		goto e
	}
f:
	aj = 267
	A = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	ak = aI<<8 | aJ
	if ak == 0 {
		s = aj
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = A
	al = ak
g:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c != aN+(aO<<48|aP<<56|aQ<<40|aR<<32|aS<<24|aT<<16|aU<<8) {
		goto h
	}
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	*(*int64)(unsafe.Add(a, uint32(b+4))) = c<<(uint(ax)%64) | c&ay<<(uint(az)%64) | (c&aA<<(uint(aB)%64) | c&aC<<(uint(aD)%64)) | (int64(uint64(c)>>(uint(aD)%64))&aC | int64(uint64(c)>>(uint(aB)%64))&aA | (int64(uint64(c)>>(uint(az)%64))&ay | int64(uint64(c)>>(uint(ax)%64))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aK != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1
	aM = Fn21325(m, l0, i)
	a = m.M
	s = aM
a:
	m.G0 = d + 96
	return s
c:
	s = t
	goto a
e:
	L = d + 60
	w = d + 12
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	x = 1
j:
	o = j + x*E + 12
	p = w
	N = 0
k:
	O = 4
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	P = 16
	Q = -16711936
	f = 8
	*(*int32)(unsafe.Add(a, uint32(p-O))) = int32(uint32((y^base.I32_rotr(y, P))&Q)>>(uint(f)%32)) ^ base.I32_rotr(y, f)
	z = *(*int32)(unsafe.Add(a, uint32(o+O)))
	*(*int32)(unsafe.Add(a, uint32(p))) = int32(uint32((z^base.I32_rotr(z, P))&Q)>>(uint(f)%32)) ^ base.I32_rotr(z, f)
	R = N + 2
	if uint32(R) < uint32(k) {
		o = o + f
		p = p + f
		N = R
		goto k
	}
	if aH != 0 {
		goto l
	}
	h = L
	r = w
	ad = 0
m:
	ar = *(*float32)(unsafe.Add(a, uint32(h)))
	as = *(*float32)(unsafe.Add(a, uint32(r)))
	if base.F32_gt(ar, as) != 0 {
		goto n
	}
	at = as
o:
	*(*float32)(unsafe.Add(a, uint32(h))) = at
	ae = 4
	af = h - ae
	au = *(*float32)(unsafe.Add(a, uint32(af)))
	av = *(*float32)(unsafe.Add(a, uint32(r-ae)))
	if base.F32_lt(au, av) != 0 {
		goto p
	}
	aw = av
q:
	*(*float32)(unsafe.Add(a, uint32(af))) = aw
	ag = 8
	ah = ad + 2
	if uint32(ah) < uint32(k) {
		h = h + ag
		r = r + ag
		ad = ah
		goto m
	}
r:
	ai = x + 1
	if ai != K {
		x = ai
		goto j
	}
	goto f
l:
	g = L
	q = w
	S = 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if U < T {
		goto t
	}
	V = U
u:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	W = 4
	X = g - W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(q-W)))
	if Y < Z {
		goto v
	}
	aa = Z
w:
	*(*int32)(unsafe.Add(a, uint32(X))) = aa
	ab = 8
	ac = S + 2
	if uint32(ac) < uint32(k) {
		g = g + ab
		q = q + ab
		S = ac
		goto s
	}
	goto r
t:
	V = T
	goto u
v:
	aa = Y
	goto w
n:
	at = ar
	goto o
p:
	aw = au
	goto q
h:
	am = al - 1
	if am != 0 {
		b = b + E
		al = am
		goto g
	}
	s = aj
	goto a
i:
	B = b + 12
	an = 0
	C = d + 56
x:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = 8
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(ao)%32)) ^ base.I32_rotr(D, ao)
	ap = 4
	aq = an + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(aq) < uint32(aL) {
		B = B + ap
		an = aq
		C = C + ap
		goto x
	}
	goto b
	goto b
}
func Fn22467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, o, b, p, W, X, Y, Z, c, q, r, aa, ab, s, ac, ad int32
	var ae, t, af, ag, d, u, v, ah, ai, w, aj, ak, al, x, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var e, y, z, k, A, aE, aF, B, aG, aH, aI, C, aJ, aK, f, D int32
	var E, aL, F, aM, aN, aO, G, aP, aQ, g, H, I, aR, J, aS, aT int32
	var aU, K, aV, aW, l, aX, h, L, N, aY, O, aZ, a0, a1, P, a2 int32
	var a3, Q, n, a4, i, R, S, a5, T, a6, a7, a8, U, a9, ba, V int32
	if l2 != 0 {
		goto j
	}
	j = l1
k:
	if l2 != 0 {
		goto l
	}
	o = 88
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0+o+l1<<2)))
	if b == 0 {
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if Z == 0 {
		goto p
	}
q:
	return
j:
	j = l1 + 16
	goto k
l:
	o = 104
	goto m
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 50
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.T0[X].(func(*base.Module, int32))(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto o
	}
a:
	return
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q + r
	aa = 255
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = ab - r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	if s != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 24
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u + v
	ah = 196
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = ai - v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	if w != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 24
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y + z
	k = ao + (ap + (aq + (ar + (as + (at + (au + (av + (aw + (ax + (ay + (az + (aA + (aB + (aC + aD))))))))))))))
	A = k + 19
	aE = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aF - z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	if B != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 24
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	m.T0[aJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D + E
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(A)
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = aL - E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	if F != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 24
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H + I
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(j)
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = aR - I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	if J != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 24
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[aV].(func(*base.Module, int32))(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
f:
	l = 0
r:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l+(b+1)))))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L + N
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = aY - N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	if O != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 24
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	Q = l + 1
	if Q != 16 {
		l = Q
		goto r
	}
	if k != 0 {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 1
	goto q
s:
	n = 0
t:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+(b+17)))))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = R + S
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = a5 - S
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	if T != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = 24
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	V = n + 1
	if uint32(V) < uint32(k) {
		n = V
		goto t
	}
	goto h
	goto h
}
func Fn22519(m *base.Module, l0 int32) {
	a := m.M
	var ag, ah, s, l, ai, aj, t, ak, al, am, an, u, ao, ap, n, v int32
	var aq, ar, as, w, at, x, y, f, d, b, g, h, e, au, av, z int32
	var A, aw, B, C, ax, D, ay, az, E, F, G, H, I, J, K, L int32
	var i, j, N, O, P, Q, R, S, T, o, aA, aB, c, U, aC, V int32
	var W, X, Y, aD, aE, aF, Z, aa, ab, p, ac, q, aG, k, aH, ad int32
	var aI, aJ, aK, aL, aM, ae, aN, aO, aP, r, af, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ int32
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < 0 {
		goto e
	}
	s = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if l != s {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aC
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = base.I32_rem_u_s(V, W)
	if X != 0 {
		goto g
	}
	Y = W
h:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Y
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = V
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF != 0 {
		goto b
	}
	Z = s
i:
	aa = l0 + 164
	ab = Z
	p = l0 + 332
	ac = 0
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if aG == 0 {
		goto k
	}
	r = ab
l:
	af = ac + 1
	if af < r {
		ab = r
		p = p + 4
		ac = af
		goto j
	}
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.T0[aR].(func(*base.Module, int32))(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.T0[aU].(func(*base.Module, int32))(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY
	aZ = m.G0
	m.G0 = aZ + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if uint32(l-5) <= 4294967291 {
		goto m
	}
n:
	u = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if aj != 0 {
		goto o
	}
	n = 3
p:
	v = ap << (uint(n) % 32)
	aq = base.I32_div_s(int32(int64(ao)+int64(v))-1, v)
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	w = as << (uint(n) % 32)
	at = base.I32_div_s(int32(int64(ar)+int64(w))-1, w)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = at
	y = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if x < y {
		goto q
	}
	o = y
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if aB != 0 {
		goto b
	}
	if 0 < o {
		Z = o
		goto i
	}
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 26
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = 4
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto n
	}
a:
	return
o:
	n = u
	goto p
q:
	f = l0 + 360
	d = u
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0+332+d<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = g * h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g * au
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = base.I32_rem_u_s(av, g)
	if z != 0 {
		goto t
	}
	A = g
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = base.I32_rem_u_s(aw, h)
	if B != 0 {
		goto v
	}
	C = h
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 11 <= ax+e {
		goto x
	}
y:
	if e <= 0 {
		goto c
	}
	E = e & 3
	if E != 0 {
		goto z
	}
	J = e
A:
	if uint32(e) < 4 {
		goto c
	}
	K = J + 4
B:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = L + i
	j = 2
	*(*int32)(unsafe.Add(a, uint32(f+L<<(uint(j)%32)))) = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = N + i
	*(*int32)(unsafe.Add(a, uint32(f+N<<(uint(j)%32)))) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = O + i
	*(*int32)(unsafe.Add(a, uint32(f+O<<(uint(j)%32)))) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = P + i
	*(*int32)(unsafe.Add(a, uint32(f+P<<(uint(j)%32)))) = d
	Q = 4
	R = K - Q
	if Q < R {
		K = R
		goto B
	}
c:
	S = d + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if S < T {
		d = S
		goto s
	}
	o = T
	goto r
t:
	A = z
	goto u
v:
	C = B
	goto w
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 13
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[ay].(func(*base.Module, int32))(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto y
z:
	F = E
C:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = G + H
	*(*int32)(unsafe.Add(a, uint32(f+G<<2))) = d
	I = F - H
	if I != 0 {
		F = I
		goto C
	}
	J = e & -4
	goto A
g:
	Y = X
	goto h
k:
	k = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if uint32(k) <= 3 {
		goto D
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = 52
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.T0[aJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	ae = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 132)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa+k<<2)))
	base.MemoryCopy(m, ae, aO, int32(132))
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = ae
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	r = aP
	goto l
D:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+k<<2)))
	if aH != 0 {
		goto E
	}
	goto d
	goto d
}
func Fn22682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, K, aQ, L, aR, N, aS, z, O, P, Q, R, S, T, U, V int32
	var W, h, k, X, Y, Z, aa, ab, ac, i, j, l, n, o, p, A int32
	var B, ad, ae, q, af, aT, c, ag, aU, b, r, aV, C, aW, aX, ah int32
	var aY, aZ, f, s, d, t, a0, a1, u, a2, a3, D, a4, e, v, ai int32
	var a5, w, a6, aj, a7, a8, ak, a9, E, ba, bb, bc, bd, F, be, al int32
	var bf, bg, am, bh, bi, an, ao, ap, aq, ar, as, at, au, av, aw, G int32
	var H, ax, ay, az, aA, aB, aC, bj, aD, aE, bk, bl, aF, bm, g, aG int32
	var bn, I, aH, bo, x, aI, aJ, aK, bp, aL, bq, aM, aN, br, aO, bs int32
	var bt, bu, J, bv, aP, bw, bx, by int32
	y = 2
	K = l2 << (uint(y) % 32)
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K+aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR+K)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 3
	O = aS + l2<<(uint(z)%32)
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	S = *(*int32)(unsafe.Add(a, uint32(R&z<<(uint(y)%32))+uint32(_consts[93])))
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32((R+T)&z<<(uint(y)%32))+uint32(_consts[93])))
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	X = *(*int32)(unsafe.Add(a, uint32(k)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = int32(uint32(ab) >> (uint(T) % 32))
	if ac != 0 {
		i = S
		j = U
		l = W
		n = Q
		o = P
		p = V
		A = L
		B = N
		ad = ac
		for {
			ae = 7
			q = 510
			af = int32(uint32(i)>>(uint(ae)%32)) & q
			aT = int32(*(*int16)(unsafe.Add(a, uint32(B))))
			c = 2
			ag = aT << (uint(c) % 32)
			aU = *(*int32)(unsafe.Add(a, uint32(Z+ag)))
			b = 1
			r = h + aU<<(uint(b)%32)
			aV = int32(*(*int16)(unsafe.Add(a, uint32(n+c))))
			C = aV << (uint(b) % 32)
			aW = int32(*(*int16)(unsafe.Add(a, uint32(af+(r+C)))))
			aX = int32(*(*int16)(unsafe.Add(a, uint32(A))))
			ah = aX << (uint(c) % 32)
			aY = *(*int32)(unsafe.Add(a, uint32(Y+ah)))
			aZ = *(*int32)(unsafe.Add(a, uint32(ag+X)))
			f = 16
			s = h + (aY+aZ)>>(uint(f)%32)<<(uint(b)%32)
			d = 8
			t = 254
			a0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+C+int32(uint32(i)>>(uint(d)%32))&t))))
			a1 = *(*int32)(unsafe.Add(a, uint32(ah+aa)))
			u = h + a1<<(uint(b)%32)
			a2 = int32(*(*uint16)(unsafe.Add(a, uint32(u+C+af))))
			a3 = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			D = a3 << (uint(b) % 32)
			a4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+D+i&t))))
			e = 3
			v = 2016
			ai = i << (uint(b) % 32) & q
			a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+(D+u)))))
			w = 63488
			a6 = int32(*(*int16)(unsafe.Add(a, uint32(r+D+ai))))
			aj = int32(uint32(a6) >> (uint(e) % 32))
			a7 = a4<<(uint(e)%32)&v | a5<<(uint(d)%32)&w | aj
			*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(a7)
			a8 = int32(uint32((a0<<(uint(e)%32)&v|a2<<(uint(d)%32)&w|int32(uint32(aW)>>(uint(e)%32)))<<(uint(f)%32)|aj) >> (uint(f) % 32))
			*(*uint16)(unsafe.Add(a, uint32(l+c))) = uint16(a8)
			ak = int32(uint32(j)>>(uint(ae)%32)) & q
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(o+c))))
			E = a9 << (uint(b) % 32)
			ba = int32(*(*int16)(unsafe.Add(a, uint32(ak+(r+E)))))
			bb = int32(*(*uint16)(unsafe.Add(a, uint32(s+E+int32(uint32(j)>>(uint(d)%32))&t))))
			bc = int32(*(*uint16)(unsafe.Add(a, uint32(E+u+ak))))
			bd = int32(*(*int16)(unsafe.Add(a, uint32(o))))
			F = bd << (uint(b) % 32)
			be = int32(*(*uint16)(unsafe.Add(a, uint32(s+F+j&t))))
			al = j << (uint(b) % 32) & q
			bf = int32(*(*uint16)(unsafe.Add(a, uint32(al+(F+u)))))
			bg = int32(*(*int16)(unsafe.Add(a, uint32(r+F+al))))
			am = int32(uint32(bg) >> (uint(e) % 32))
			bh = be<<(uint(e)%32)&v | bf<<(uint(d)%32)&w | am
			*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bh)
			bi = int32(uint32((bb<<(uint(e)%32)&v|bc<<(uint(d)%32)&w|int32(uint32(ba)>>(uint(e)%32)))<<(uint(f)%32)|am) >> (uint(f) % 32))
			*(*uint16)(unsafe.Add(a, uint32(p+c))) = uint16(bi)
			an = 4
			ao = o + an
			ap = l + d
			aq = n + an
			ar = p + d
			as = base.I32_rotl(j, f)
			at = base.I32_rotl(i, f)
			au = A + c
			av = B + c
			aw = ad - b
			if aw != 0 {
				i = at
				j = as
				l = ap
				n = aq
				o = ao
				p = ar
				A = au
				B = av
				ad = aw
				continue
			}
			break
			break
		}
		G = at
		H = as
		ax = ap
		ay = aq
		az = ao
		aA = ar
		aB = au
		aC = av
	} else {
		G = S
		H = U
		ax = W
		ay = Q
		az = P
		aA = V
		aB = L
		aC = N
	}
	if ab&1 != 0 {
		bj = int32(*(*int16)(unsafe.Add(a, uint32(aB))))
		aD = 2
		aE = bj << (uint(aD) % 32)
		bk = *(*int32)(unsafe.Add(a, uint32(Y+aE)))
		bl = int32(*(*int16)(unsafe.Add(a, uint32(aC))))
		aF = bl << (uint(aD) % 32)
		bm = *(*int32)(unsafe.Add(a, uint32(X+aF)))
		g = 1
		aG = h + (bk+bm)>>16<<(uint(g)%32)
		bn = int32(*(*int16)(unsafe.Add(a, uint32(ay))))
		I = bn << (uint(g) % 32)
		aH = 254
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(aG+I+G&aH))))
		x = 3
		aI = 2016
		aJ = 510
		aK = G << (uint(g) % 32) & aJ
		bp = *(*int32)(unsafe.Add(a, uint32(aE+aa)))
		aL = h + bp<<(uint(g)%32)
		bq = int32(*(*uint16)(unsafe.Add(a, uint32(aK+(aL+I)))))
		aM = 8
		aN = 63488
		br = *(*int32)(unsafe.Add(a, uint32(aF+Z)))
		aO = h + br<<(uint(g)%32)
		bs = int32(*(*int16)(unsafe.Add(a, uint32(aO+I+aK))))
		bt = bo<<(uint(x)%32)&aI | bq<<(uint(aM)%32)&aN | int32(uint32(bs)>>(uint(x)%32))
		*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(bt)
		bu = int32(*(*int16)(unsafe.Add(a, uint32(az))))
		J = bu << (uint(g) % 32)
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(aG+J+H&aH))))
		aP = H << (uint(g) % 32) & aJ
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(aP+(aL+J)))))
		bx = int32(*(*int16)(unsafe.Add(a, uint32(J+aO+aP))))
		by = bv<<(uint(x)%32)&aI | bw<<(uint(aM)%32)&aN | int32(uint32(bx)>>(uint(x)%32))
		*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(by)
	} else {
	}
	return
}
func Fn23751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, a4, b, a5, a6, a7, a8, g, a9, ba, bb, y, bc, bd, be, bf int32
	var bg, aa, bh, ab, ac, bi, h, bj, bk, bl, z, bm, bn, bo, bp, bq int32
	var ad, br, ae, af, bs, i, bt, bu, bv, bw, bx, by, bz, ag, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, j, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, A, t, b0, c, b1, ah, ai int32
	var k, J, aj, K, ak, b2, L, N, b3, al, b4, b5, am, an, b6, ao int32
	var ap, B, b7, b8, b9, aq, C, ar, as, l, u, ca, d, cb, at, au int32
	var n, O, av, P, aw, cc, Q, R, cd, ax, ce, cf, ay, az, cg, aA int32
	var aB, D, ch, ci, cj, aC, E, aD, aE, o, v, ck, e, cl, aF, aG int32
	var p, S, aH, T, aI, cm, U, V, cn, aJ, co, cp, aK, aL, cq, aM int32
	var aN, F, cr, cs, ct, aO, G, aP, aQ, q, w, cu, f, cv, aR, aS int32
	var r, W, aT, X, aU, cw, Y, Z, cx, aV, cy, cz, aW, aX, cA, aY int32
	var aZ, H, cB, cC, cD, a0, I, a1, a2, s, cE, x, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bd, bk, bn, bu, bx, bF, bH, bJ, bM, bP, bU, bW, bY, cH, cJ
	_, _ = cL, cN
	a3 = 0
	a4 = m.G0
	b = a4 - 432
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+262)) = uint8(a3)
	Fn23559(m, b+360, l1+456)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn23559(m, b+296, l1+584)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn23559(m, b+232, l1+108)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn23559(m, b+168, l1+236)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = l1 + 520
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+460)))
	if a9&1 == 0 {
		goto w
	}
	y = l0 + 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+524)))
	if bc&1 == 0 {
		goto x
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bf&1 != 0 {
		goto y
	}
z:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 23912386
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	if ab < aa {
		goto A
	}
	ac = ab >> 5
B:
	Fn26752(m, y, ac, b+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
l:
	h = l1 + 648
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+588)))
	if bj&1 == 0 {
		goto C
	}
	z = l0 + 68
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+652)))
	if bm&1 == 0 {
		goto D
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bp&1 != 0 {
		goto E
	}
F:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 23912386
	br = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	if ae < ad {
		goto G
	}
	af = ae >> 5
H:
	Fn26752(m, z, af, b+24)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
m:
	i = l1 + 172
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	if bt&1 == 0 {
		goto I
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	if bw&1 == 0 {
		goto J
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+524)))
	ag = bz & 1
	if ag != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 23912388
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24309316
	cS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	Fn26754(m, b+40, b+8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn26694(m, b+104, b+40, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
L:
	bF = Fn26722(m, l0+132, b+104)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn26714(m, b+104)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ag != 0 {
		goto k
	}
	bJ = Fn26714(m, b+40)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
k:
	j = l1 + 300
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	if bL&1 == 0 {
		goto M
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+304)))
	if bO&1 == 0 {
		goto N
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+652)))
	if bR&1 != 0 {
		goto O
	}
	bU = Fn26707(m, b+104, h)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
P:
	bW = Fn26720(m, l0+196, b+104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn26714(m, b+104)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
n:
	A = 1
	t = 0
	b0 = m.G0
	c = b0 - 48
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ah < t {
		goto Q
	}
	ai = ah >> 5
R:
	if ai == 0 {
		l = t
		goto b
	}
	k = 0
	J = t
	aj = t
	K = t
	ak = t
S:
	if k != 0 {
		goto T
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ao < 0 {
		goto U
	}
	ap = ao >> 5
V:
	if ap <= 0 {
		l = J
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	cU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cV
	Fn23561(m, c+32, c, g, l2)
	a = m.M
	B = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B < b7 {
		l = B
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= C {
		goto o
	}
	ar = 5
	if uint32(C+ar) < uint32(ar) {
		goto o
	}
	as = C + 15
	if 9 < uint32(as) {
		goto p
	}
	if int32(1)<<(uint(as)%32)&993 == 0 {
		goto p
	}
	l = 1
b:
	m.G0 = c + 48
	if l != 0 {
		x = A
		goto j
	}
	u = 0
	ca = m.G0
	d = ca - 48
	m.G0 = d
	cb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if at < u {
		goto W
	}
	au = at >> 5
X:
	if au == 0 {
		o = u
		goto c
	}
	n = 0
	O = u
	av = u
	P = u
	aw = u
Y:
	if n != 0 {
		goto Z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if aA < 0 {
		goto aa
	}
	aB = aA >> 5
ab:
	if aB <= 0 {
		o = O
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	cW = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cX
	Fn23561(m, d+32, d, h, l2)
	a = m.M
	D = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < ch {
		o = D
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	E = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if 0 <= E {
		goto q
	}
	aD = 5
	if uint32(E+aD) < uint32(aD) {
		goto q
	}
	aE = E + 15
	if 9 < uint32(aE) {
		goto r
	}
	if int32(1)<<(uint(aE)%32)&993 == 0 {
		goto r
	}
	o = 1
c:
	m.G0 = d + 48
	if o != 0 {
		x = A
		goto j
	}
	v = 0
	ck = m.G0
	e = ck - 48
	m.G0 = e
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aF < v {
		goto ac
	}
	aG = aF >> 5
ad:
	if aG == 0 {
		q = v
		goto d
	}
	p = 0
	S = v
	aH = v
	T = v
	aI = v
ae:
	if p != 0 {
		goto af
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aM < 0 {
		goto ag
	}
	aN = aM >> 5
ah:
	if aN <= 0 {
		q = S
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	cY = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cZ
	Fn23561(m, e+32, e, i, l2)
	a = m.M
	F = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < cr {
		q = F
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	G = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if 0 <= G {
		goto s
	}
	aP = 5
	if uint32(G+aP) < uint32(aP) {
		goto s
	}
	aQ = G + 15
	if 9 < uint32(aQ) {
		goto t
	}
	if int32(1)<<(uint(aQ)%32)&993 == 0 {
		goto t
	}
	q = 1
d:
	m.G0 = e + 48
	if q != 0 {
		x = A
		goto j
	}
	w = 0
	cu = m.G0
	f = cu - 48
	m.G0 = f
	cv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aR < w {
		goto ai
	}
	aS = aR >> 5
aj:
	if aS == 0 {
		s = w
		goto e
	}
	r = 0
	W = w
	aT = w
	X = w
	aU = w
ak:
	if r != 0 {
		goto al
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aY < 0 {
		goto am
	}
	aZ = aY >> 5
an:
	if aZ <= 0 {
		s = W
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = X
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c1
	Fn23561(m, f+32, f, j, l2)
	a = m.M
	H = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < cB {
		s = H
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	I = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if 0 <= I {
		goto u
	}
	a1 = 5
	if uint32(I+a1) < uint32(a1) {
		goto u
	}
	a2 = I + 15
	if 9 < uint32(a2) {
		goto v
	}
	if int32(1)<<(uint(a2)%32)&993 == 0 {
		goto v
	}
	s = 1
e:
	m.G0 = f + 48
	if s != 0 {
		x = A
		goto j
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	x = cE
j:
	cF = x & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(cG)
	cH = Fn26714(m, b+168)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn26714(m, b+232)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn26714(m, b+296)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn26714(m, b+360)
	a = m.M
	cO = m.ExcPending
	if cO == 0 {
		m.G0 = b + 432
		return
	}
a:
	return
w:
	ba = Fn26720(m, l0+4, b+360)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto l
x:
	bd = Fn26720(m, y, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto l
y:
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(bg)
	goto z
A:
	ac = bh
	goto B
C:
	bk = Fn26720(m, l0+68, b+296)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto m
D:
	bn = Fn26720(m, z, h)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto m
E:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(bq)
	goto F
G:
	af = br
	goto H
I:
	bu = Fn26720(m, l0+132, b+232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto k
J:
	bx = Fn26720(m, l0+132, i)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23912388
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 24309316
	cR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	Fn26754(m, b+104, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto L
M:
	bM = Fn26720(m, l0+196, b+168)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto n
N:
	bP = Fn26720(m, l0+196, j)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 23912386
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 24309316
	cT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	Fn26754(m, b+104, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto P
Q:
	ai = b1
	goto R
ao:
	l = B
	goto b
T:
	switch K {
	case 0:
	default:
		goto f
	case 2:
		goto ap
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if am < 0 {
		goto aq
	}
	an = am >> 5
ar:
	if k < an {
		goto f
	}
	l = J
	goto b
ap:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if L < 0 {
		goto as
	}
	N = L >> 5
at:
	if uint32(N) <= uint32(k) {
		goto f
	}
	if k != N-1 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L&2 != 0 {
		goto au
	}
	al = b3
av:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+al))))
	if b4 != 39 {
		goto f
	}
	l = 0
	goto b
as:
	N = b2
	goto at
au:
	al = l1 + 526
	goto av
aq:
	an = b5
	goto ar
U:
	ap = b6
	goto V
o:
	if 0 <= aq {
		k = aq
		J = B
		aj = C
		K = b8
		ak = b9
		goto S
	}
	goto ao
p:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	au = cb
	goto X
aw:
	o = D
	goto c
Z:
	switch P {
	case 0:
	default:
		goto g
	case 2:
		goto ax
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ay < 0 {
		goto ay
	}
	az = ay >> 5
az:
	if n < az {
		goto g
	}
	o = O
	goto c
ax:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if Q < 0 {
		goto aA
	}
	R = Q >> 5
aB:
	if uint32(R) <= uint32(n) {
		goto g
	}
	if n != R-1 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Q&2 != 0 {
		goto aC
	}
	ax = cd
aD:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+ax))))
	if ce != 39 {
		goto g
	}
	o = 0
	goto c
aA:
	R = cc
	goto aB
aC:
	ax = l1 + 654
	goto aD
ay:
	az = cf
	goto az
aa:
	aB = cg
	goto ab
q:
	if 0 <= aC {
		n = aC
		O = D
		av = E
		P = ci
		aw = cj
		goto Y
	}
	goto aw
r:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aG = cl
	goto ad
aE:
	q = F
	goto d
af:
	switch T {
	case 0:
	default:
		goto h
	case 2:
		goto aF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aK < 0 {
		goto aG
	}
	aL = aK >> 5
aH:
	if p < aL {
		goto h
	}
	q = S
	goto d
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if U < 0 {
		goto aI
	}
	V = U >> 5
aJ:
	if uint32(V) <= uint32(p) {
		goto h
	}
	if p != V-1 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if U&2 != 0 {
		goto aK
	}
	aJ = cn
aL:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1+aJ))))
	if co != 39 {
		goto h
	}
	q = 0
	goto d
aI:
	V = cm
	goto aJ
aK:
	aJ = l1 + 178
	goto aL
aG:
	aL = cp
	goto aH
ag:
	aN = cq
	goto ah
s:
	if 0 <= aO {
		p = aO
		S = F
		aH = G
		T = cs
		aI = ct
		goto ae
	}
	goto aE
t:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aS = cv
	goto aj
aM:
	s = H
	goto e
al:
	switch X {
	case 0:
	default:
		goto i
	case 2:
		goto aN
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aW < 0 {
		goto aO
	}
	aX = aW >> 5
aP:
	if r < aX {
		goto i
	}
	s = W
	goto e
aN:
	cw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if Y < 0 {
		goto aQ
	}
	Z = Y >> 5
aR:
	if uint32(Z) <= uint32(r) {
		goto i
	}
	if r != Z-1 {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Y&2 != 0 {
		goto aS
	}
	aV = cx
aT:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+aV))))
	if cy != 39 {
		goto i
	}
	s = 0
	goto e
aQ:
	Z = cw
	goto aR
aS:
	aV = l1 + 306
	goto aT
aO:
	aX = cz
	goto aP
am:
	aZ = cA
	goto an
u:
	if 0 <= a0 {
		r = a0
		W = H
		aT = I
		X = cC
		aU = cD
		goto ak
	}
	goto aM
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24146(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var e, T, b, U, r, V, W, X, s, Y, Z, aa, t, ab, ac, ad int32
	var ae, af, u, ag, ah, ai, aj, v, ak, al, am, an, ao, ap, j, aq int32
	var f, i, w, x, c, y, ar, z, k, as, at, A, B, au, av, aw int32
	var C, ax, D, g, ay, h, az, E, l, aA, aB, F, G, H, aC, aD int32
	var I, aE, J, aF, K, n, aG, o, L, N, aH, O, aI, aJ, P, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, Q, a3, a4, a5, a6, d int32
	var a7, a8, R, S float64
	var a9, ba, bb, bc, bd, p, be, bf, bg, bh, bi, q int64
	_, _ = a3, a5
	e = 0
	T = m.G0
	b = T - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if U == 2 {
		goto d
	}
	r = l0 + 148
	V = Fn26563(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	Fn24144(m, l0, b+140)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = s
	Fn26564(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = s
i:
	if 0 < t {
		d = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ab == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	a7 = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	if base.F64_ne(l1, a7) != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn24984(m, l3, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 144
	return d
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if 0 < Z {
		d = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = aa
	goto i
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j == 0 {
		d = e
		goto b
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	x = aq + (f + i)
j:
	c = base.I32_extend16_s(x - 1)
	if c < w {
		d = e
		goto b
	}
	y = base.B2i32(i <= c)
	if y == 0 {
		goto k
	}
	k = base.I32_extend16_s(c - i)
	if k < f {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = at + base.I32_extend16_s(k-f)<<3
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(A+4))))
	p = bc<<32 | bd
g:
	R = base.F64_mul(base.F64_convert_i64_s(p), float64(1000))
	B = 0
	if base.B2i32(base.F64_gt(l1, R) == B)&(base.B2i32(l2 == B)|base.F64_ne(l1, R)) != 0 {
		x = c
		goto j
	}
	if c == w {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	C = aw + c
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = 2
	g = *(*int32)(unsafe.Add(a, uint32(j+ax<<(uint(D)%32))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(C-1))))
	h = *(*int32)(unsafe.Add(a, uint32(j+ay<<(uint(D)%32))))
	if y == 0 {
		goto n
	}
	l = base.I32_extend16_s(c - i)
	if l < f {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	F = aB + base.I32_extend16_s(l-f)<<3
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(F+4))))
	q = bh<<32 | bi
h:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(G)
	H = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	Fn24945(m, h, b+76)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn24945(m, g, b+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = base.F64_mul(base.F64_convert_i64_s(q), float64(1000))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if I&1 != 0 {
		goto p
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = base.I32_extend16_s(I)
	if K < 0 {
		goto q
	}
	n = K >> 5
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = base.I32_extend16_s(J)
	if o < 0 {
		goto s
	}
	L = o >> 5
t:
	if n != L {
		goto c
	}
	N = b + 76
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o&2 != 0 {
		goto u
	}
	O = aH
v:
	aI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if aJ&2 != 0 {
		goto w
	}
	P = aI
x:
	aK = Fn28009(m, P, O, n<<1)
	a = m.M
	if base.B2i32(aK == 0) == 0 {
		goto c
	}
y:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+68))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aL != aM {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aN != aO {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+60))
	aR = m.T0[aQ].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, S, 0, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Q = aR
z:
	a3 = Fn26714(m, b+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn26714(m, b+76)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = Q
	goto b
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	a8 = *(*float64)(unsafe.Add(a, uint32(af)+8))
	if base.F64_gt(l1, a8) == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn24984(m, l3, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = 1
	goto b
A:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	am = m.T0[al].(func(*base.Module, int32, float64, int32, int32) int32)(m, v, l1, l2, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
	goto b
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	z = ar + c<<3
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(z+4))))
	p = a9<<32 | ba
	goto g
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(as+k<<2))))
	p = bb
	goto g
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn24984(m, l3, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 1
	goto b
n:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = az + c<<3
	be = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	q = be<<32 | bf
	goto h
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(aA+l<<2))))
	q = bg
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = S
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn24987(m, l3, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn24988(m, l3, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = 1
	goto z
p:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if aE&1 != 0 {
		goto y
	}
	goto c
q:
	n = aF
	goto r
s:
	L = aG
	goto t
u:
	O = b + 18
	goto v
w:
	P = b + 82
	goto x
}
func Fn24266(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var X, g, o, p, Y, w, c, i, x, y, q, Z, j, z, e, r int32
	var aa, A, s, B, C, ab, ac, ad, ae, D, t, E, af, F, ag, ah int32
	var k, ai, l, G, aj, b, H, ak, al, I, f, am, an, ao, ap, J int32
	var aq, ar, as, K, at, au, h, n, u, L, av, aw, v, N, O, P int32
	var ax, ay, az, Q, aA, aB, R, aC int32
	var aD, S, T, U, V, aE, W, d int64
	X = m.G0
	g = X - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o < p {
		goto g
	}
	if 40 <= p {
		goto h
	}
	F = p
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	k = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, g+12, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	l = k & 255
	if uint32(l) <= 191 {
		goto j
	}
	if l == 192 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = k
	N = l
	O = aw
l:
	if N == 193 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az - Q
	Fn24242(m, l0, O, ay, v, Q, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB <= 0 {
		goto n
	}
	W = 1
o:
	d = W
a:
	m.G0 = g + 16
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = o + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = *(*int64)(unsafe.Add(a, uint32(Y+o<<3)))
	d = aD
	goto a
h:
	w = 1
	c = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	x = i + w
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x <= y {
		t = w
		goto d
	}
	q = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < Z {
		t = q
		goto d
	}
	j = y
p:
	if j < 1000 {
		goto q
	}
	z = 1
r:
	e = j << (uint(z) % 32)
	if e < x {
		j = e
		goto p
	}
	if j <= 0 {
		goto e
	}
	r = Fn25472(m, e<<3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if r == 0 {
		goto e
	}
	if i <= 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i < A {
		goto s
	}
	s = A
t:
	if s < e {
		goto u
	}
	B = e
v:
	C = B << 3
	if C == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, r, ab, C)
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac != 0 {
		goto w
	}
x:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	E = D
y:
	if E == 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	F = af
	goto i
d:
	E = t
	goto y
q:
	z = 2
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	t = q
	goto d
b:
	return 0
s:
	s = i
	goto t
u:
	B = s
	goto v
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25474(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto x
z:
	d = 4311744768
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = G + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = base.I64_extend_i32_u(l<<8) | (base.I64_extend_i32_u(k<<16&-16777216) | base.I64_extend_i32_u(k&-65536)<<32)
	*(*int64)(unsafe.Add(a, uint32(aj+G<<3))) = S
	d = S
	goto a
k:
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b < 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(al)+16))
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(b) <= 55295 {
		goto B
	}
	if uint32(b) <= 65535 {
		goto C
	}
	if 1114111 < uint32(b) {
		h = 128
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ar <= b {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(K+int32(uint32(b)>>10)&4194302)+uint32(_consts[94]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K+int32(uint32(b)>>4)&126+at<<1))))
	h = b&31 + au<<2
c:
	n = *(*int32)(unsafe.Add(a, uint32(am+h<<2)))
	u = n & 255
	if 191 < uint32(u) {
		v = n
		N = u
		O = I
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = L + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = base.I64_extend_i32_u(u<<8) | (base.I64_extend_i32_u(n<<16&-16777216) | base.I64_extend_i32_u(n&-65536)<<32)
	*(*int64)(unsafe.Add(a, uint32(av+L<<3))) = U
	d = U
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = H + 1
	T = 4311744768
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(ak+H<<3))) = T
	d = T
	goto a
B:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an+int32(uint32(b)>>4)&268435454))))
	h = b&31 + ao<<2
	goto c
C:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(b) < 56320 {
		goto E
	}
	J = 0
F:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap+J+int32(uint32(b)>>4)&268435454))))
	h = b&31 + aq<<2
	goto c
E:
	J = 640
	goto F
D:
	as = *(*int32)(unsafe.Add(a, uint32(f)+36))
	h = as
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = P + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = base.I64_extend_i32_u(v-193)<<32 | 83887360
	*(*int64)(unsafe.Add(a, uint32(ax+P<<3))) = V
	d = V
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = R + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int64)(unsafe.Add(a, uint32(aC+R<<3)))
	W = aE
	goto o
}
func Fn24402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, a0, g, aq, ar, w, a1, x, y, n, z, as, A, at, a2, au int32
	var a3, h, B, a4, C, av, D, E, a5, F, G, o, H, a6, I, J int32
	var b, aw, ax, ay, az, aA, aB, K, aC, aD, p, L, a7, aE, c, aF int32
	var e, aG, a8, aH, aI, k, N, aJ, a9, O, q, aK, aL, P, aM, r int32
	var ba, aN, aO, aP, aQ, bb, Q, R, bc, l, s, S, bd, be, bf, bg int32
	var T, bh, U, V, d, i, t, W, bi, X, aR, bj, bk, bl, Y, bm int32
	var Z, aa, u, ab, aS, ac, aT, bn, aU, bo, j, ad, bp, ae, aV, af int32
	var ag, bq, ah, ai, aj, aW, aX, ak, br, bs, al, aY, am, an, bt, ao int32
	var ap, f int32
	var aZ int64
	_, _ = bk, br
	v = 0
	a0 = m.G0
	g = a0 - 16
	m.G0 = g
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aq&1 != 0 {
		goto r
	}
	ar = aq & 30
s:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ar)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if x < 0 {
		goto t
	}
	y = x >> 5
u:
	if y <= l1 {
		o = l1
		goto e
	}
	n = l1
	z = w
	as = x
	A = l1 << 1
	at = y
v:
	if uint32(n) < uint32(at) {
		goto w
	}
	h = 65535
x:
	B = 0
	if h < B {
		C = B
		goto f
	}
	if uint32(h) <= 255 {
		goto y
	}
	if 27 < uint32(h-8206) {
		C = B
		goto f
	}
	C = base.B2i32(uint32(h-8232) < 4294967272)
f:
	av = C
z:
	if av == 0 {
		o = n
		goto e
	}
	D = n + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if F < 0 {
		goto A
	}
	G = F >> 5
B:
	if D < G {
		n = D
		z = E
		as = F
		A = A + 2
		at = G
		goto v
	}
	o = D
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if I < 0 {
		goto C
	}
	J = I >> 5
D:
	if J <= o {
		f = v
		goto a
	}
	b = o
	aw = H
	ax = I
	ay = J
	az = v
	aA = v
E:
	aB = b << 1
	K = aw
	aC = ax
	aD = ay
	p = aA
F:
	L = 0
	if uint32(aD) <= uint32(b) {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if aC&2 != 0 {
		goto H
	}
	aE = a7
I:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aB))))
	if 93 < uint32((c-33)&65535) {
		d = c
		i = L
		goto b
	}
	if 48 <= uint32(c) {
		goto J
	}
	e = base.B2i32(c != 45)
g:
	if c == 45 {
		goto K
	}
	if c == 95 {
		goto L
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if uint32(aG) < 32 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = base.I32_extend16_s(aG)
	if aH < 0 {
		goto M
	}
	aI = aH >> 5
N:
	k = 1
	N = aI - k
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aJ&k != 0 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	O = base.I32_extend16_s(aJ)
	if O < 0 {
		goto P
	}
	q = O >> 5
Q:
	if N < q {
		goto R
	}
	aK = q
S:
	aL = 0
	if aL <= N {
		goto T
	}
	P = aL
U:
	aM = q - P
	if k < aM {
		goto V
	}
	r = aM
W:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aN = 23934316
	if k != r {
		goto X
	}
	aO = 1
	if r == 0 {
		Q = aO
		goto h
	}
	if O&2 != 0 {
		goto Y
	}
	aP = ba
Z:
	aQ = P<<1 + aP
	if aQ == aN {
		Q = aO
		goto h
	}
	bb = Fn26970(m, aQ, aN, r)
	a = m.M
	Q = base.B2i32(bb == 0)
h:
	R = Q
i:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23934316
	if R == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if l < 0 {
		goto aa
	}
	s = l >> 5
ab:
	S = s - 1
	if S != 0 {
		goto j
	}
	if l&1 == 0 {
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bd&1 != 0 {
		goto ac
	}
ad:
	if e&1 == 0 {
		goto d
	}
	f = b
a:
	m.G0 = g + 16
	return f
r:
	ar = 2
	goto s
t:
	y = a1
	goto u
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if as&2 != 0 {
		goto ae
	}
	au = a2
af:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(au+A))))
	h = a3
	goto x
ae:
	au = z + 6
	goto af
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))))
	av = int32(uint32(a4)>>2) & 1
	goto z
A:
	G = a5
	goto B
C:
	J = a6
	goto D
ag:
	f = am
	goto a
k:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	if ao < am {
		goto ah
	}
	ap = ao >> 5
ai:
	if al < ap {
		b = al
		aw = an
		ax = ao
		ay = ap
		az = am
		aA = aY
		goto E
	}
	goto ag
aj:
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(d)
	br = Fn26695(m, l2, g+14, 0, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto l
	}
	if i&1 != 0 {
		f = p
		goto a
	}
	al = t
	aY = p
	goto k
m:
	if aX&1 != 0 {
		f = ak
		goto a
	}
	al = aW
	aY = ak
	goto k
b:
	t = b + 1
	W = 0
	if d < W {
		X = W
		goto n
	}
	if uint32(d) <= 255 {
		goto ak
	}
	if 27 < uint32(d-8206) {
		X = W
		goto n
	}
	X = base.B2i32(uint32(d-8232) < 4294967272)
n:
	aR = X
al:
	if aR == 0 {
		goto aj
	}
	bj = 32
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(bj)
	bk = Fn26695(m, l2, g+12, 0, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(Y)+4)))
	if Z < 0 {
		goto am
	}
	aa = Z >> 5
an:
	if aa <= t {
		aj = t
		goto o
	}
	u = t
	ab = Y
	aS = Z
	ac = aB + 2
	aT = aa
ao:
	if uint32(u) < uint32(aT) {
		goto ap
	}
	j = 65535
aq:
	ad = 0
	if j < ad {
		ae = ad
		goto p
	}
	if uint32(j) <= 255 {
		goto ar
	}
	if 27 < uint32(j-8206) {
		ae = ad
		goto p
	}
	ae = base.B2i32(uint32(j-8232) < 4294967272)
p:
	aV = ae
as:
	if aV == 0 {
		aj = u
		goto o
	}
	af = u + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(ag)+4)))
	if ah < 0 {
		goto at
	}
	ai = ah >> 5
au:
	if af < ai {
		u = af
		ab = ag
		aS = ah
		ac = ac + 2
		aT = ai
		goto ao
	}
	aj = af
o:
	aW = aj
	aX = i
	ak = p
	goto m
av:
	aW = b
	aX = e
	ak = b
	goto m
G:
	d = 65535
	i = L
	goto b
H:
	aE = K + 6
	goto I
q:
	if uint32(c) <= 122 {
		d = c
		i = L
		goto b
	}
	e = 1
	goto g
J:
	aF = c - 58
	if 39 <= uint32(aF&65535) {
		goto q
	}
	aZ = base.I64_extend_i32_u(aF) & 65535
	if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(aZ)%64)))&1 == 0 {
		goto q
	}
	e = base.I32_wrap_i64(int64(base.Ui64(int64(403726925951)) >> (uint(aZ) % 64)))
	goto g
K:
	d = c
	i = e
	goto b
L:
	d = c
	i = e
	goto b
c:
	goto av
M:
	aI = a8
	goto N
O:
	R = 0
	goto i
P:
	q = a9
	goto Q
R:
	aK = N
	goto S
T:
	P = aK
	goto U
V:
	r = k
	goto W
X:
	R = 0
	goto i
Y:
	aP = l2 + 6
	goto Z
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	if U < 0 {
		goto aw
	}
	V = U >> 5
ax:
	if b < V {
		K = T
		aC = U
		aD = V
		p = b
		goto F
	}
	f = az
	goto a
j:
	if s == 0 {
		goto c
	}
	if s <= 1024 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = S
	bg = l | 65504
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bg)
	if e&1 == 0 {
		goto d
	}
	f = b
	goto a
aa:
	s = bc
	goto ab
ac:
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(be)
	goto ad
ay:
	bf = l&31 | S<<5
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bf)
	if e&1 == 0 {
		goto d
	}
	f = b
	goto a
aw:
	V = bh
	goto ax
ak:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))))
	aR = int32(uint32(bi)>>2) & 1
	goto al
l:
	return 0
am:
	aa = bm
	goto an
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if aS&2 != 0 {
		goto az
	}
	aU = bn
aA:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aU+ac))))
	j = bo
	goto aq
az:
	aU = ab + 6
	goto aA
ar:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))))
	aV = int32(uint32(bp)>>2) & 1
	goto as
at:
	ai = bq
	goto au
ah:
	ap = bt
	goto ai
}
func Fn24406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, h, aX, al, I, J, am, K, L, d, i, j, s, an, b, aY int32
	var N, l, aZ, a0, a1, a2, O, t, P, y, ao, n, a3, Q, ap, a4 int32
	var R, u, a5, a6, S, a7, T, U, a8, a9, V, W, ba, X, aq, e int32
	var ar, as, at, o, Y, bb, bc, au, k, Z, bd, aa, av, be, bf, p int32
	var ab, aw, ac, ad, z, bg, f, ax, bh, ay, az, r, bi, ae, af, bj int32
	var ag, aA, g, aB, aC, aD, q, A, bk, bl, bm, bn, aE, aF, bo, aG int32
	var aH, bp, B, bq, br, C, bs, D, E, v, w, F, bt, ah, aI, bu int32
	var aJ, bv, aK, G, aL, aM, aN, aO, aP, x, bw, ai, aj, ak, aQ, aR int32
	var bx, aS, by, aT, H, aU, aV, bz, bA, c int32
	_, _, _, _ = a1, a5, bb, be
	aW = m.G0
	h = aW - 16
	m.G0 = h
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aX {
		goto o
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if al&1 != 0 {
		goto p
	}
	I = al & 30
q:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if K < 0 {
		goto r
	}
	L = K >> 5
s:
	if l1 < L {
		goto t
	}
	f = l1
	ax = I
u:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ay = base.I32_extend16_s(ax)
	if ay < 0 {
		goto v
	}
	az = ay >> 5
w:
	if az <= 0 {
		goto x
	}
	r = 0
y:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ae < 0 {
		goto z
	}
	af = ae >> 5
A:
	if uint32(af) <= uint32(r) {
		q = 65535
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ae&2 != 0 {
		goto B
	}
	ag = bj
C:
	aA = ag + r<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if g&63488 != 55296 {
		q = g
		goto b
	}
	if g&1024 == 0 {
		goto D
	}
	if r <= 0 {
		q = g
		goto b
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aA-2))))
	if aD&64512 != 55296 {
		q = g
		goto b
	}
	q = g + aD<<10 - 56613888
b:
	A = q
E:
	if A&-2048 == 55296 {
		goto F
	}
	if uint32(A-65533) <= 2 {
		goto G
	}
	if uint32(A) < 65536 {
		goto H
	}
	aE = 2
I:
	aF = aE + r
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aG < 0 {
		goto J
	}
	aH = aG >> 5
K:
	if aF < aH {
		r = aF
		goto y
	}
	c = f
a:
	m.G0 = h + 16
	return c
o:
	c = l1
	goto a
p:
	I = 2
	goto q
d:
	bs = m.G0
	D = bs - 16
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		goto L
	}
M:
	m.G0 = D + 16
	c = C
	goto a
i:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bq {
		c = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8843380
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if br == 0 {
		c = B
		goto a
	}
	C = B
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8757209
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bp == 0 {
		c = j
		goto a
	}
	C = j
	goto d
r:
	L = am
	goto s
t:
	d = l1
	i = J
	j = L
	s = K
	an = am
O:
	b = d + 1
	if uint32(j) <= uint32(d) {
		k = 65535
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if s&2 != 0 {
		goto P
	}
	N = aY
Q:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(N+d<<1))))
	if 93 < uint32((l-33)&65535) {
		k = l
		goto g
	}
	if 48 <= uint32(l) {
		goto R
	}
S:
	if l != 39 {
		z = d
		goto h
	}
	if base.B2i32(j <= b)|base.B2i32(uint32(j) <= uint32(b)) != 0 {
		goto j
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(N+b<<1))))
	if aZ != 39 {
		goto j
	}
	a0 = 39
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(a0)
	a1 = Fn26695(m, l2, h+10, 0, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	p = d + 2
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if ac < 0 {
		goto T
	}
	ad = ac >> 5
U:
	if p < ad {
		d = p
		i = ab
		j = ad
		s = ac
		an = aw
		goto O
	}
	z = p
h:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	f = z
	ax = bg
	goto u
g:
	Z = 0
	if k < Z {
		aa = Z
		goto k
	}
	if uint32(k) <= 255 {
		goto V
	}
	if 27 < uint32(k-8206) {
		aa = Z
		goto k
	}
	aa = base.B2i32(uint32(k-8232) < 4294967272)
k:
	av = aa
W:
	if av != 0 {
		z = d
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(k)
	be = Fn26695(m, l2, h+14, 0, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto e
	}
	p = b
	goto f
P:
	N = i + 6
	goto Q
X:
	if b == j {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if V < 0 {
		goto Z
	}
	W = V >> 5
aa:
	if uint32(W) <= uint32(b) {
		o = 65535
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if V&2 != 0 {
		goto ab
	}
	X = ba
ac:
	aq = X + b<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if e&63488 != 55296 {
		o = e
		goto c
	}
	if e&1024 == 0 {
		goto ad
	}
	if b <= 0 {
		o = e
		goto c
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(aq-2))))
	if at&64512 != 55296 {
		o = e
		goto c
	}
	o = e + at<<10 - 56613888
c:
	Y = o
ae:
	bb = Fn26725(m, l2, Y)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	if uint32(Y) < 65536 {
		goto af
	}
	au = 2
ag:
	p = au + b
	goto f
R:
	switch l - 58 {
	case 0, 1, 2, 3, 4, 5, 6, 33, 35, 36, 37, 38:
		z = d
		goto h
	default:
	case 34:
		goto X
	}
	if uint32(l) < 123 {
		k = l
		goto g
	}
	goto S
j:
	if s < 0 {
		goto ah
	}
	O = s >> 5
ai:
	if b == O {
		B = b
		goto i
	}
	t = b
	P = i
	y = O
	ao = s
aj:
	n = t + 1
	if uint32(y) <= uint32(t) {
		R = 65535
		u = n
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if ao&2 != 0 {
		goto ak
	}
	Q = a3
al:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(Q+t<<1))))
	if ap != 39 {
		R = ap
		u = n
		goto l
	}
	if base.B2i32(y <= n)|base.B2i32(uint32(y) <= uint32(n)) != 0 {
		p = n
		goto f
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+n<<1))))
	if a4 != 39 {
		p = n
		goto f
	}
	R = 39
	u = t + 2
l:
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(R)
	a5 = Fn26695(m, l2, h+12, 0, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(S)+4)))
	if T < 0 {
		goto am
	}
	U = T >> 5
an:
	if U != u {
		t = u
		P = S
		y = U
		ao = T
		goto aj
	}
	B = u
	goto i
e:
	return 0
ah:
	O = an
	goto ai
ak:
	Q = P + 6
	goto al
am:
	U = a7
	goto an
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a8 <= 0 {
		goto N
	}
	c = j
	goto a
Z:
	W = a9
	goto aa
ab:
	X = i + 6
	goto ac
ad:
	ar = d + 2
	if ar == W {
		o = e
		goto c
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(X+ar<<1))))
	if as&64512 != 56320 {
		o = e
		goto c
	}
	Y = e<<10 + as - 56613888
	goto ae
af:
	au = 1
	goto ag
V:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))))
	av = int32(uint32(bd)>>2) & 1
	goto W
T:
	ad = aw
	goto U
v:
	az = bh
	goto w
x:
	c = f
	goto a
z:
	af = bi
	goto A
B:
	ag = l2 + 6
	goto C
D:
	aB = r + 1
	if aB == af {
		q = g
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ag+aB<<1))))
	if aC&64512 != 56320 {
		q = g
		goto b
	}
	A = g<<10 + aC - 56613888
	goto E
F:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8791999
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bl != 0 {
		C = f
		goto d
	}
	c = f
	goto a
ao:
	c = f
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bm {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9101125
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bn != 0 {
		C = f
		goto d
	}
	c = f
	goto a
ap:
	c = f
	goto a
H:
	aE = 1
	goto I
J:
	aH = bo
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v < 16 {
		G = 0
		goto m
	}
	F = v - 15
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if ah < 0 {
		goto aq
	}
	aI = ah >> 5
ar:
	if uint32(aI) <= uint32(F) {
		G = F
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ah&2 != 0 {
		goto as
	}
	aJ = bu
at:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+aJ))))
	if bv&64512 == 56320 {
		goto au
	}
	aK = F
av:
	G = aK
m:
	aL = v - G
	aM = 8
	aN = E + aM
	Fn26735(m, w, G, aL, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(aO+aL<<1+aM))) = uint16(aP)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if ai < aP {
		goto aw
	}
	aj = ai >> 5
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aQ = aj - ak
	if aQ < 16 {
		H = aQ
		goto n
	}
	aR = ak + 14
	if uint32(aj) <= uint32(aR) {
		H = 15
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ai&2 != 0 {
		goto ay
	}
	aS = bx
az:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1+aS))))
	if by&64512 == 55296 {
		goto aA
	}
	aT = 15
aB:
	H = aT
n:
	aU = 40
	aV = aO + aU
	Fn26735(m, x, ak, H, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aV
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(bz+H<<1+aU))) = uint16(bA)
	goto M
aq:
	aI = bt
	goto ar
as:
	aJ = w + 6
	goto at
au:
	aK = v - 14
	goto av
aw:
	aj = bw
	goto ax
ay:
	aS = x + 6
	goto az
aA:
	aT = 14
	goto aB
}
func Fn24506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, aa, d, e, ab, ac, ad, t, ae, af, ag, ah, u, ai, aj, ak int32
	var al, am, an, f, v, ao, b, w, x, c, ap, g, y, aq, ar, as int32
	var z, at, h, au, av, A, i, B, aw, ax, j, ay, az, aA, aB, aC int32
	var k, C, aD, D, aE, E, aF, aG, aH, F, aI, aJ, aK, G, l, H int32
	var aL, aM, n, aN, aO, aP, aQ, aR, o, I, aS, J, aT, K, aU, aV int32
	var aW, L, aX, aY, aZ, N, p, O, a0, a1, q, a2, a3, a4, a5, a6 int32
	var r, P, a7, Q, a8, R, a9, ba, bb, S, bc, T, bd, U, be, V int32
	var bf, W, bg, X, bh, Y, bi, Z, bj int32
	var bk, bl, bm, bn, bo, bp int64
	_, _, _ = aG, aV, ba
	s = 0
	aa = m.G0
	d = aa - 16
	m.G0 = d
	if l1 == s {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if t != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	Fn24475(m, l0, d+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if u != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	Fn24476(m, l0, d+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if an <= 0 {
		goto b
	}
	f = 0
	v = s
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = *(*int32)(unsafe.Add(a, uint32(ao+f)))
	w = 0
	x = m.G0
	c = x + -64
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		goto q
	}
r:
	h = x + -58
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av == 0 {
		goto c
	}
	A = 0
	i = A
	B = A
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bk = *(*int64)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = *(*int32)(unsafe.Add(a, uint32(ax+i)))
	bl = *(*int64)(unsafe.Add(a, uint32(j)))
	if bk != bl {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+168))
	aA = Fn26707(m, c, az+4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if k < 0 {
		goto t
	}
	C = k >> 5
u:
	if C != 0 {
		goto v
	}
	E = 65535
w:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(j)+14)))
	aG = Fn26714(m, aA)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aF != E&65535 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
d:
	F = B + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(F) < uint32(aI) {
		i = i + 4
		B = F
		goto s
	}
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		goto e
	}
	G = 0
	l = G
	H = G
x:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = *(*int64)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = *(*int32)(unsafe.Add(a, uint32(aM+l)))
	bn = *(*int64)(unsafe.Add(a, uint32(n)))
	if bm != bn {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+168))
	aP = Fn26707(m, c, aO+4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < 0 {
		goto y
	}
	I = o >> 5
z:
	if I != 0 {
		goto A
	}
	K = 65535
B:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(n)+14)))
	aV = Fn26714(m, aP)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aU != K&65535 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
f:
	L = H + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(L) < uint32(aX) {
		l = l + 4
		H = L
		goto x
	}
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aY == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto g
	}
	N = 0
	p = N
	O = N
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bo = *(*int64)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(a1+p)))
	bp = *(*int64)(unsafe.Add(a, uint32(q)))
	if bo != bp {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+168))
	a4 = Fn26707(m, c, a3+4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if r < 0 {
		goto D
	}
	P = r >> 5
E:
	if P != 0 {
		goto F
	}
	R = 65535
G:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+14)))
	ba = Fn26714(m, a4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if a9 != R&65535 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
h:
	S = O + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(S) < uint32(bc) {
		p = p + 4
		O = S
		goto C
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T != 0 {
		goto H
	}
I:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U != 0 {
		goto J
	}
K:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V != 0 {
		goto L
	}
M:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if W != 0 {
		goto N
	}
O:
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X != 0 {
		goto P
	}
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y != 0 {
		goto R
	}
i:
	m.G0 = c - -64
	Z = v + 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if Z < bj {
		f = f + 4
		v = Z
		goto p
	}
b:
	m.G0 = d + 16
	return
j:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[ac].(func(*base.Module, int32))(m, e)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto k
	}
a:
	return
l:
	ae = Fn24274(m, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn24939(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto m
n:
	ai = Fn24274(m, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn24939(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto o
q:
	g = w
	y = w
S:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+g)))
	Fn24290(m, ar, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = y + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(z) < uint32(at) {
		g = g + 4
		y = z
		goto S
	}
	goto r
t:
	C = aC
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k&2 != 0 {
		goto T
	}
	D = aD
U:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	E = aE
	goto w
T:
	D = h
	goto U
y:
	I = aR
	goto z
A:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o&2 != 0 {
		goto V
	}
	J = aS
W:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	K = aT
	goto B
V:
	J = h
	goto W
D:
	P = a6
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&2 != 0 {
		goto X
	}
	Q = a7
Y:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	R = a8
	goto G
X:
	Q = h
	goto Y
H:
	Fn24290(m, T, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto I
J:
	Fn24290(m, U, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto K
L:
	Fn24290(m, V, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto M
N:
	Fn24290(m, W, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto O
P:
	Fn24290(m, X, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto Q
R:
	Fn24290(m, Y, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn24822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, k, aP, l, d, aQ, aR, n, aS, o, W, aT, E, p, X, Y int32
	var F, Z, aa, ab, q, r, aU, ac, ad, G, H, s, ae, aV, I, t int32
	var af, f, aW, b, ag, J, c, aX, ah, aY, ai, aj, aZ, ak, al, a0 int32
	var am, an, a1, ao, ap, a2, aq, ar, e, g, a3, u, K, a4, as, a5 int32
	var at, a6, au, a7, av, aw, a8, ax, ay, a9, az, aA, h, j, ba, bb int32
	var bc, L, N, bd, be, bf, aB, v, O, bg, w, i, bh, P, bi, x int32
	var bj, y, aC, bk, Q, z, aD, aE, R, aF, aG, aH, A, B, bl, aI int32
	var aJ, S, T, C, aK, bm, U, D, aL, V, aM, aN int32
	aO = m.G0
	k = aO - 16
	m.G0 = k
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+684)))
	if l < 0 {
		goto i
	}
	d = l >> 5
j:
	if 0 < d {
		goto k
	}
l:
	f = 0
	aW = m.G0
	b = aW - 32
	m.G0 = b
	ag = k + 12
	*(*int32)(unsafe.Add(a, uint32(ag))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	J = 1
	c = l2 + d
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	ah = Fn24826(m, l0, l1, c, aX, f, b+28, b+24, b+20)
	a = m.M
	if f < ah {
		e = ah
		g = J
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	ai = 0
	aj = Fn24826(m, l0, l1, c, aY, ai, b+28, b+24, b+20)
	a = m.M
	if ai < aj {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	ak = 0
	al = Fn24826(m, l0, l1, c, aZ, ak, b+28, b+24, b+20)
	a = m.M
	if ak < al {
		e = al
		g = J
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	am = 0
	an = Fn24826(m, l0, l1, c, a0, am, b+28, b+24, b+20)
	a = m.M
	if am < an {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	ao = 0
	ap = Fn24826(m, l0, l1, c, a1, ao, b+28, b+24, b+20)
	a = m.M
	if ao < ap {
		e = ap
		g = J
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	aq = 0
	ar = Fn24826(m, l0, l1, c, a2, aq, b+28, b+24, b+20)
	a = m.M
	if ar <= aq {
		v = f
		goto o
	}
	e = ar
	g = -1
a:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	if a3 == 0 {
		L = e
		N = g
		goto f
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	K = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	as = Fn24826(m, l0, l1, c, a4, K, b+16, b+12, b+8)
	a = m.M
	if u < as {
		h = as
		j = K
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	at = Fn24826(m, l0, l1, c, a5, 1, b+16, b+12, b+8)
	a = m.M
	if 0 < at {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	au = Fn24826(m, l0, l1, c, a6, 1, b+16, b+12, b+8)
	a = m.M
	if 0 < au {
		h = au
		j = K
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	av = Fn24826(m, l0, l1, c, a7, 1, b+16, b+12, b+8)
	a = m.M
	if 0 < av {
		h = av
		j = -1
		goto b
	}
	aw = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	ax = Fn24826(m, l0, l1, c, a8, aw, b+16, b+12, b+8)
	a = m.M
	if 0 < ax {
		h = ax
		j = aw
		goto b
	}
	ay = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	az = Fn24826(m, l0, l1, c, a9, ay, b+16, b+12, b+8)
	a = m.M
	if az <= 0 {
		goto q
	}
	aA = -1
r:
	h = az
	j = aA
b:
	if h <= e {
		L = e
		N = g
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	L = h
	N = j
f:
	*(*int32)(unsafe.Add(a, uint32(ag))) = L
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = 60
	v = N * (bd + (be+bf*aB)*aB) * 1000
o:
	m.G0 = b + 32
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O == 0 {
		V = v
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+748)))
	if w < 0 {
		goto s
	}
	i = w >> 5
t:
	if 0 < i {
		goto u
	}
v:
	aM = v
	aN = d + O + i
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN
	m.G0 = k + 16
	return aM
c:
	aM = V
	aN = 0
	goto w
i:
	d = aP
	goto j
k:
	if l&1 != 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	if l&2 != 0 {
		goto y
	}
	n = aR
z:
	aS = m.G0
	o = aS - 16
	m.G0 = o
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if W&1 != 0 {
		t = 255
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = base.I32_extend16_s(W)
	if E < 0 {
		goto A
	}
	p = E >> 5
B:
	if l2 < p {
		goto C
	}
	X = p
D:
	Y = 0
	if Y <= l2 {
		goto E
	}
	F = Y
F:
	Z = p - F
	if d < Z {
		goto G
	}
	aa = Z
H:
	ab = 0
	if ab <= d {
		goto I
	}
	q = ab
J:
	if n != 0 {
		goto K
	}
	r = 0
L:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E&2 != 0 {
		goto M
	}
	ac = aU
N:
	ad = F<<1 + ac
	if n != 0 {
		goto O
	}
	G = 0
P:
	H = n + G<<1
	if ad != H {
		goto Q
	}
	if r < 0 {
		goto R
	}
	I = r
S:
	if q == I {
		goto g
	}
	t = int32(uint32(q-I)>>24) | 1
d:
	m.G0 = o + 16
	af = base.I32_extend8_s(t)
T:
	if af != 0 {
		V = 0
		goto c
	}
	goto l
x:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	af = (aQ ^ -1) & 1
	goto T
y:
	n = l0 + 686
	goto z
A:
	p = aT
	goto B
C:
	X = l2
	goto D
E:
	F = X
	goto F
G:
	aa = d
	goto H
I:
	q = aa
	goto J
K:
	r = d
	goto L
g:
	t = 0
	goto d
M:
	ac = l1 + 6
	goto N
O:
	G = 0
	goto P
Q:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s
	ae = Fn26940(m, ad, q, H, r, 65536, s, s, o+12)
	a = m.M
	if ae == s {
		goto g
	}
	t = int32(uint32(ae)>>24) | 1
	goto d
R:
	aV = Fn26959(m, H+G<<1)
	a = m.M
	I = aV
	goto S
m:
	e = aj
	g = -1
	goto a
n:
	e = an
	g = -1
	goto a
p:
	h = at
	j = -1
	goto b
q:
	aA = ay
	goto r
s:
	i = bg
	goto t
u:
	if w&1 != 0 {
		goto U
	}
	P = c + O
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if w&2 != 0 {
		goto V
	}
	x = bi
W:
	bj = m.G0
	y = bj - 16
	m.G0 = y
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aC&1 != 0 {
		D = 255
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = base.I32_extend16_s(aC)
	if Q < 0 {
		goto X
	}
	z = Q >> 5
Y:
	if P < z {
		goto Z
	}
	aD = z
aa:
	aE = 0
	if aE <= P {
		goto ab
	}
	R = aE
ac:
	aF = z - R
	if i < aF {
		goto ad
	}
	aG = aF
ae:
	aH = 0
	if aH <= i {
		goto af
	}
	A = aH
ag:
	if x != 0 {
		goto ah
	}
	B = 0
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q&2 != 0 {
		goto aj
	}
	aI = bl
ak:
	aJ = R<<1 + aI
	if x != 0 {
		goto al
	}
	S = 0
am:
	T = x + S<<1
	if aJ != T {
		goto an
	}
	if B < 0 {
		goto ao
	}
	U = B
ap:
	if A == U {
		goto h
	}
	D = int32(uint32(A-U)>>24) | 1
e:
	m.G0 = y + 16
	aL = base.I32_extend8_s(D)
aq:
	if aL != 0 {
		V = v
		goto c
	}
	goto v
U:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aL = (bh ^ -1) & 1
	goto aq
V:
	x = l0 + 750
	goto W
X:
	z = bk
	goto Y
Z:
	aD = P
	goto aa
ab:
	R = aD
	goto ac
ad:
	aG = i
	goto ae
af:
	A = aG
	goto ag
ah:
	B = i
	goto ai
h:
	D = 0
	goto e
aj:
	aI = l1 + 6
	goto ak
al:
	S = 0
	goto am
an:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	aK = Fn26940(m, aJ, A, T, B, 65536, C, C, y+12)
	a = m.M
	if aK == C {
		goto h
	}
	D = int32(uint32(aK)>>24) | 1
	goto e
ao:
	bm = Fn26959(m, T+S<<1)
	a = m.M
	U = bm
	goto ap
}
func Fn25400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, aw, b, ax, ay, az, L, N, O, P, i, aA, aB, j, aC, d int32
	var aD, aE, aF, aG, Q, R, e, S, aH, T, U, aI, aJ, aK, V, B int32
	var aL, aM, W, X, Y, Z, C, aa, ab, r, s, t, ac, u, aN, ad int32
	var v, aO, ae, D, af, ag, k, w, aP, ah, ai, aj, ak, x, y, al int32
	var z, aQ, am, A, aR, an, E, ao, ap, aS, l, n, aT, aU, F, aV int32
	var aW, aX, g, aY, aZ, h, a0, c, a1, a2, G, a3, a4, f, aq, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, ar, as, bf, at, bg, bh, bi int32
	var H, au, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, q, I, av, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, J, bF, o, bG, bH int32
	var bI int32
	var K int64
	_, _, _, _, _ = aL, bk, bm, bu, bw
	p = 0
	aw = m.G0
	b = aw - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 285
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(p)
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p < ax {
		o = p
		goto c
	}
	base.MemoryFill(m, b+160, int32(0), int32(112))
	base.MemoryFill(m, b+48, int32(0), int32(112))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch ay {
	case 0:
		O = 9357320
		goto g
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if bG != 0 {
		goto r
	}
h:
	m.G0 = b + 592
	return o
i:
	i = Fn26871(m, 8581710, P, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aB {
		goto s
	}
	j = Fn26853(m, i, 8550698, b+160, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = Fn26853(m, j, l1, b+48, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l2 != 0 {
		goto t
	}
u:
	e = 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if 256 <= uint32(aH) {
		goto v
	}
	if 0 < S {
		l = d
		n = j
		goto d
	}
	if e == 0 {
		l = d
		n = j
		goto d
	}
	U = 0
	if l2 == U {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aI <= 0 {
		goto x
	}
	V = U
y:
	B = V
k:
	aL = Fn25464(m, b+276, B, -1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	W = 46
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if X == W {
		ab = e
		goto z
	}
	Y = e
	Z = X
A:
	if Z == 0 {
		goto B
	}
	C = Y + 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aa != W {
		Y = C
		Z = aa
		goto A
	}
	ab = C
z:
	r = ab
C:
	if r != 0 {
		goto D
	}
	ap = 0
E:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(b+336+ap))) = uint8(aS)
	l = d
	n = j
d:
	Fn26834(m, n)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn26834(m, l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	F = Fn26413(m, b+332, b+336, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aW {
		goto F
	}
	g = Fn25472(m, 304)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	aZ = Fn28030(m, l1, 8801085)
	a = m.M
	h = Fn25849(m, g, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = Fn25472(m, 104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c != 0 {
		goto G
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = at
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at < bg {
		goto e
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
e:
	*(*uint8)(unsafe.Add(a, uint32(h)+296)) = uint8(base.B2i32(aZ != 0))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bh {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+276))
	H = 0
	au = Fn25594(m, b+12, bi, H, H, H)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn25598(m, h+4, au)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn25590(m, au)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if l2 == 0 {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bo <= 0 {
		goto J
	}
K:
	q = 0
f:
	I = 0
	av = Fn25594(m, b+12, q, I, I, I)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn25598(m, h+40, av)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn25590(m, av)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn25597(m, h+76, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
l:
	Fn26834(m, i)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bA <= 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	m.T0[bC].(func(*base.Module, int32))(m, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	o = 0
	goto c
g:
	P = O
	goto i
p:
	O = l0 + 19
	goto g
q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if L != 0 {
		goto L
	}
	N = 9357320
M:
	P = N
	goto i
L:
	N = L
	goto M
a:
	return 0
s:
	l = b + 48
	n = b + 160
	goto d
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aE {
		e = 0
		goto j
	}
	if d != 0 {
		goto N
	}
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	goto u
N:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Q = Fn26887(m, aF+20, aG, b+272)
	a = m.M
	if Q != 0 {
		e = Q
		goto j
	}
	R = 17
	goto O
v:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = T
	if T < S {
		l = d
		n = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	l = d
	n = j
	goto d
w:
	B = 0
	goto k
x:
	if d != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
		V = aK
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	B = 0
	goto k
B:
	r = 0
	goto C
D:
	s = r + 2
	t = b + 332
	ac = 6
P:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(u) <= 127 {
		goto Q
	}
R:
	ad = 0
S:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ad)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if uint32(v) <= 127 {
		goto T
	}
U:
	ae = 0
V:
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(ae)
	D = 2
	af = ac - D
	if D < af {
		s = s + 4
		t = t + D
		ac = af
		goto P
	}
	ag = b + 336
	k = (r - e) >> 1
	if k <= 0 {
		goto n
	}
	if k&1 != 0 {
		goto W
	}
	ai = e
	aj = ag
	ak = k
X:
	if k == 1 {
		goto n
	}
	x = ai
	y = aj
	al = ak + 2
Y:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32(z) <= 127 {
		goto Z
	}
aa:
	am = 0
ab:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(am)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	if uint32(A) <= 127 {
		goto ac
	}
ad:
	an = 0
ae:
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(an)
	E = 2
	ao = al - E
	if E < ao {
		x = x + 4
		y = y + E
		al = ao
		goto Y
	}
n:
	ap = k
	goto E
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[96])))
	if int32(uint32(aN)>>(uint(u)%32))&1 != 0 {
		ad = u
		goto S
	}
	goto R
T:
	aO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[96])))
	if int32(uint32(aO)>>(uint(v)%32))&1 != 0 {
		ae = v
		goto V
	}
	goto U
W:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(w) <= 127 {
		goto af
	}
ag:
	ah = 0
ah:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	ai = e + 2
	aj = b + 337
	ak = k - 1
	goto X
af:
	aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>3)&8188)+uint32(_consts[96])))
	if int32(uint32(aP)>>(uint(w)%32))&1 != 0 {
		ah = w
		goto ah
	}
	goto ag
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[96])))
	if int32(uint32(aQ)>>(uint(z)%32))&1 != 0 {
		am = z
		goto ab
	}
	goto aa
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8188)+uint32(_consts[96])))
	if int32(uint32(aR)>>(uint(A)%32))&1 != 0 {
		an = A
		goto ae
	}
	goto ad
F:
	Fn26834(m, i)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	o = 0
	goto c
G:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 24309316
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a4 <= G {
		goto ai
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = c
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bd {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if ar == 0 {
		goto e
	}
	as = Fn25472(m, ar<<2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+292)) = as
	if as != 0 {
		goto e
	}
	goto H
ai:
	f = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(aq) < 20 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a5 != 0 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a6 != 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if a7 != 66 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if a8 != 114 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if a9 != 107 {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if ba != 32 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bb == 6 {
		goto aj
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto o
aj:
	Fn25890(m, c, f+aq, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	goto o
I:
	q = 0
	goto f
J:
	if i == 0 {
		goto ak
	}
	switch int32(1) {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto K
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	q = 0
	goto f
am:
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	q = bs
	goto f
al:
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	q = bq
	goto f
m:
	if g != 0 {
		o = g
		goto c
	}
	Fn26423(m, F)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	J = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < bF {
		o = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	o = J
	goto c
r:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn25474(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn25729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, as, n, at, au, s, o, t, d, p, g, G, av, aw, H, ax int32
	var k, I, J, l, ay, az, q, aA, K, aB, L, N, u, O, P, aC int32
	var v, Q, R, aD, S, aE, T, aF, U, V, w, aG, x, e, y, z int32
	var aH, aI, c, aJ, aK, W, X, aL, aM, Y, A, aN, Z, aa, B, aO int32
	var aP, aQ, ab, aR, aS, f, h, aT, ac, C, i, aU, ad, D, ae, aV int32
	var af, aW, aX, ag, ah, aY, aZ, a0, a1, a2, ai, E, a3, r, a4, aj int32
	var a5, a6, a7, a8, a9, j, ba, bb, ak, al, am, an, F, ao, ap, aq int32
	var ar, bc, bd int32
	_, _, _, _, _, _ = aZ, a1, a5, a8, ba, bc
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = m.G0
	n = as - 80
	m.G0 = n
	at = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if at == au {
		goto l
	}
	s = Fn25768(m, b, l1, l2)
	a = m.M
	if s == l1 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if uint32(t) <= uint32(o) {
		f = t
		goto a
	}
	d = t
e:
	p = d - 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if g&63488 != 55296 {
		goto n
	}
	if g&1024 != 0 {
		goto o
	}
	H = 0
p:
	if H == 0 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = d - 4
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if J&64512 != 55296 {
		w = k
		goto f
	}
	l = g + J<<10 - 56613888
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ay <= l {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if aA != 0 {
		goto s
	}
	K = 2040
t:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q+l>>14<<1+K))))
	L = int32(*(*int16)(unsafe.Add(a, uint32(q+int32(uint32(l)>>8)&62+aB<<1))))
	N = L & 65535
	u = int32(uint32(l) >> 4)
	O = u & 31
	if 0 <= L {
		goto u
	}
	v = 1
	Q = 2
	R = q + N&32767<<(uint(v)%32) + u&24<<(uint(v)%32) + int32(uint32(O)>>(uint(Q)%32))&6
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	S = u & 7 << (uint(v) % 32)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R+S)+2)))
	T = aD<<(uint(S+Q)%32)&196608 | aE
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = aF
	V = T + l&15
w:
	x = l
	e = I
	y = U
	z = V
g:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(x) < uint32(aH) {
		f = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(aI+z<<1))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(c) <= uint32(aJ) {
		f = d
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if c == aK|1 {
		f = d
		goto a
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	X = base.B2i32(uint32(W) <= uint32(c))
	if X == 0 {
		goto x
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(c) < uint32(aM) {
		goto y
	}
	if uint32(c) < 64513 {
		f = d
		goto a
	}
	if c == 65024 {
		f = d
		goto a
	}
d:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if uint32(c) < uint32(aP) {
		h = e
		goto c
	}
	if X == 0 {
		goto z
	}
	if uint32(c) < 64513 {
		h = e
		goto c
	}
	if c == 65024 {
		h = e
		goto c
	}
	if uint32(o) < uint32(e) {
		d = e
		goto e
	}
	f = e
a:
	h = f
c:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ac = aT - h
	C = ac >> 1
	i = Fn26701(m, n+16, h, C)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ac < ad-D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = D
	af = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	if aX&2 != 0 {
		goto B
	}
	ag = aW
C:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = ag
	ah = D
D:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = ah
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+24)) = uint8(aY)
	aZ = Fn26720(m, l4, i)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = Fn26695(m, i, l1, 0, (s-l1)>>1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	E = base.I32_extend16_s(ai)
	if ai&17 != 0 {
		r = 0
		goto h
	}
	if E&2 != 0 {
		r = i + 6
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	r = a3
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if E < 0 {
		goto E
	}
	aj = E >> 5
F:
	a5 = Fn25767(m, b, r, r+aj<<1, l5, l6)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a8 = Fn26714(m, i)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if 0 < a7 {
		goto i
	}
	j = s
j:
	if l3 != 0 {
		goto G
	}
	if l2 != 0 {
		goto H
	}
	ak = 0
	al = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if al == ak {
		ap = j
		goto I
	}
	am = j
	an = al
J:
	if an == 0 {
		goto K
	}
	F = am + 2
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if ao != ak {
		am = F
		an = ao
		goto J
	}
	ap = F
I:
	aq = ap
L:
	ar = aq
M:
	bc = Fn25743(m, l5, j, ar, l6)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
i:
	m.G0 = n + 80
	return
l:
	j = l1
	goto j
m:
	j = l1
	goto j
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av+int32(uint32(g)>>5)&2046))))
	x = g
	e = p
	y = G
	z = aw + g&63
	goto g
f:
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = g
	e = p
	y = w
	z = aG - 1
	goto g
o:
	H = base.B2i32(p != o)
	goto p
q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = ax
	goto f
r:
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	U = k
	V = az - 2
	goto w
s:
	K = 128
	goto t
u:
	P = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(q+O<<(uint(P)%32)+N<<(uint(P)%32)))))
	T = aC
	goto v
k:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(c) < uint32(A&65535) {
		goto N
	}
	Z = c + W - A
O:
	aa = aN + Z&65534
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if 511 < uint32(B) {
		goto d
	}
	if uint32(B) < 256 {
		f = d
		goto a
	}
	if B&128 == 0 {
		f = d
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aa-2))))
	if uint32(aO) < 256 {
		f = d
		goto a
	}
	goto d
x:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	A = aL
	goto k
y:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(Y) <= uint32(c) {
		A = Y
		goto k
	}
	if 3 <= uint32(c&6) {
		goto d
	}
	f = d
	goto a
N:
	Z = c
	goto O
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = aQ + c&65534
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aR&128 == 0 {
		h = e
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ab-2))))
	if uint32(aS) < 256 {
		h = e
		goto c
	}
	if uint32(o) < uint32(e) {
		d = e
		goto e
	}
	f = e
	goto a
b:
	return
A:
	ae = ad - C<<1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = ae
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aV + C
	ah = ae
	goto D
B:
	ag = 29
	goto C
E:
	aj = a4
	goto F
G:
	ba = Fn25767(m, b, j, l2, l5, l6)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto i
H:
	ar = l2
	goto M
K:
	aq = 0
	goto L
}
func Fn26161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, U, f, V, B, l, g, W, X, C, D, Y, E, F, Z, h int32
	var s, t, u, aa, v, j, n, ab, ac, ad, G, ae, af, w, H, ag int32
	var ah, ai, aj, x, ak, I, b, o, c, al, y, am, e, d, p, an int32
	var J, q, r, ao, ap, aq, ar, K, as, at, z, L, au, N, O, av int32
	var aw, P, Q, R, S, ax, T, A, ay, az, aA, aB, k int32
	_, _, _ = ai, ay, aA
	i = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < V {
		k = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		x = B
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if g == 0 {
		k = i
		goto b
	}
	if g <= 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = *(*int32)(unsafe.Add(a, uint32(X+g<<2-4)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 1 {
		h = C
		s = i
		t = -1
		u = D
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = 2
	F = g - E
	Z = *(*int32)(unsafe.Add(a, uint32(Y+F<<(uint(E)%32))))
	h = C
	s = Z
	t = F
	u = D
f:
	Fn27091(m, l, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = l0 + 24
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	n = h & 65535
	if n != 0 {
		goto g
	}
	if j&1 == 0 {
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ab&1 != 0 {
		goto q
	}
c:
	w = s<<1 + u
	if 131072 <= uint32(h) {
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(ah)
	ai = Fn26695(m, v, f+14, 0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = w + 2
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak < 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
d:
	k = 1
b:
	m.G0 = f + 16
	return k
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	s = i
	t = g - 2
	u = W
	goto f
a:
	return 0
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j < 0 {
		goto t
	}
	G = j >> 5
u:
	if uint32(G) <= uint32(n) {
		goto c
	}
	if uint32(n) <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	af = j | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(af)
	goto c
q:
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(ac)
	goto c
t:
	G = ad
	goto u
v:
	ae = j&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(ae)
	goto c
r:
	H = Fn26162(m, l0, w, int32(uint32(h)>>16), l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if H != 0 {
		x = H
		goto e
	}
	goto d
s:
	I = l0 + 24
	b = x
h:
	o = b + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 64 <= uint32(c) {
		goto w
	}
	e = c
	d = o
x:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p <= 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if J < 0 {
		goto z
	}
	q = J >> 5
A:
	if p != q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto d
C:
	aA = Fn26695(m, I, d, 0, p-q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto d
i:
	ay = Fn26695(m, I, d, 0, A)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	b = d + A<<1
	goto h
D:
	T = e - 47
	if p < q+T {
		goto C
	}
	A = T
	goto i
j:
	if e != 0 {
		goto E
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	P = aw
	Q = d + 2
F:
	R = 1
	S = Fn26162(m, l0, Q, P+R, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if S != 0 {
		b = S
		goto h
	}
	k = R
	goto b
B:
	if 48 <= uint32(e) {
		goto D
	}
	goto j
y:
	if uint32(e) < 48 {
		goto j
	}
	A = e - 47
	goto i
G:
	if base.I32_extend16_s(c) < 0 {
		goto H
	}
	if uint32(c) <= 16447 {
		z = int32(uint32(c)>>6) - 1
		goto k
	}
	if 32703 < uint32(c) {
		goto I
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	z = ap | c<<10&33488896 - 16842752
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = z
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if L <= 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if N < 0 {
		goto J
	}
	O = N >> 5
K:
	if O != L {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto d
w:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if al == 0 {
		goto G
	}
	if uint32(c) < 16448 {
		y = o
		goto n
	}
	if uint32(c) <= 32703 {
		goto L
	}
	y = b + 6
n:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(am)
	e = c & 63
	d = y
	goto x
L:
	y = b + 4
	goto n
z:
	q = an
	goto A
l:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	k = 1
	goto b
I:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	z = as | at<<16
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = K
	goto m
M:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	K = aq | ar<<16
	goto o
H:
	r = c & 32767
	if uint32(r) < 16384 {
		K = r
		goto o
	}
	if r == 32767 {
		goto M
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ao | r<<16 - 1073741824
	goto m
J:
	O = au
	goto K
E:
	P = e
	Q = d
	goto F
}
func Fn26702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, e, j, ad, y, b, ae, af, ag, z, ah, A, ai, B, aj, C int32
	var ak, D, E, F, al, am, an, p, q, k, f, r, ao, G, l, H int32
	var I, ap, J, K, L, aq, ar, as, at, n, c, N, s, au, O, t int32
	var av, P, u, aw, Q, v, g, d, ax, R, w, h, S, ay, T, az int32
	var x, U, aA, aB, o, V, W, aC, X, Y, Z, aa, ab, aD, aE, aF int32
	var i int32
	ac = m.G0
	e = ac + -64
	m.G0 = e
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if j&17 != 0 {
		i = 0
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j&2 != 0 {
		goto o
	}
	y = ad
p:
	if l1 == -1 {
		goto q
	}
	b = l1
r:
	if l5 != 0 {
		goto c
	}
	if j&8 != 0 {
		goto c
	}
	if j&4 != 0 {
		goto s
	}
	z = j
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z&2 != 0 {
		goto u
	}
	A = ah
v:
	if b <= A {
		i = 1
		goto b
	}
c:
	if l2 < 0 {
		goto w
	}
	if uint32(l2) < 30 {
		goto h
	}
	B = 29
	if B < b {
		goto h
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	k = B
	f = aj
x:
	r = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = base.I32_extend16_s(f)
	if G < r {
		goto y
	}
	l = G >> 5
z:
	H = f & 2
	if H == 0 {
		goto A
	}
	if l3 == 0 {
		n = r
		goto d
	}
	if k < 30 {
		n = r
		goto d
	}
	if l <= 0 {
		c = e
		goto e
	}
	I = l << 1
	if I == 0 {
		c = e
		goto e
	}
	base.MemoryCopy(m, e, l0+6, I)
	c = e
e:
	N = (k<<1 + 20) & -16
	s = Fn25472(m, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if s != 0 {
		goto B
	}
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	if k <= b {
		goto i
	}
	if b < 30 {
		g = c
		d = 2
		goto f
	}
	P = (b<<1 + 20) & -16
	u = Fn25472(m, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if u == 0 {
		goto C
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	v = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(P-v) >> (uint(Q) % 32))
	g = c
	d = v
f:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
	if l3 != 0 {
		goto D
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
j:
	if f&4 == 0 {
		goto g
	}
	o = g - 4
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = V - W
	if V != W {
		goto g
	}
	if l4 != 0 {
		goto E
	}
	Fn25474(m, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	i = 1
b:
	m.G0 = e - -64
	return i
o:
	y = 29
	goto p
q:
	b = y
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	if 1 < af {
		goto c
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	z = ag
	goto t
u:
	A = 29
	goto v
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	goto g
i:
	X = 0
	if H == X {
		goto F
	}
	Y = X
G:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	if f&4 == 0 {
		goto k
	}
	Z = Y - 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa - ab
	if aa != ab {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, aD-4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	i = 0
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
d:
	if 30 <= k {
		c = n
		goto e
	}
	g = n
	d = 2
	goto f
A:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = at
	goto d
H:
	if q&4 == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = ap - 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K - L
	if K != L {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, aq-4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
l:
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	i = 0
	goto b
m:
	if 2147483638 <= p {
		goto H
	}
	k = p
	f = q
	goto x
w:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	p = b
	q = ai
	goto m
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b <= l2 {
		p = l2
		q = C
		goto m
	}
	if C&4 == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = ak - 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E - F
	if E != F {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, al-4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
n:
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	i = 0
	goto b
a:
	return 0
y:
	l = ao
	goto z
B:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	t = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(N-t) >> (uint(O) % 32))
	g = c
	d = t
	goto f
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = d & 2
	if R != 0 {
		goto I
	}
	w = ax
J:
	if w < l {
		goto K
	}
	h = l
L:
	if g != 0 {
		goto M
	}
	x = d
N:
	if 1023 < h {
		goto O
	}
	U = x
P:
	aA = U&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aA)
	goto j
I:
	w = 29
	goto J
K:
	h = w
	goto L
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	aB = x | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aB)
	goto j
M:
	if h <= 0 {
		U = d
		goto P
	}
	S = h << 1
	if S != 0 {
		goto Q
	}
R:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	x = az
	goto N
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R != 0 {
		goto S
	}
	T = ay
T:
	base.MemoryCopy(m, T, g, S)
	goto R
S:
	T = l0 + 6
	goto T
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	Y = c
	goto G
}
func Fn27294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, e, f, x, g, y, z, h, A, i, j, B, c, k, C int32
	var l, n, o, D, p, E, q, F, r, s, t, G, H, I, u, J int32
	var b, d, K int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z + 1
	h = Fn27293(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if h != 0 {
		b = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch i - 1 {
	case 0:
		goto i
	default:
	case 3:
		goto c
	}
	q = 11
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto j
	}
	r = q
k:
	if i == 12 {
		goto l
	}
	s = r
m:
	d = s
d:
	K = m.G0
	m.G0 = K + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = b
	goto d
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if g != 0 {
		b = g
		goto a
	}
	goto h
b:
	return 0
c:
	t = Fn27293(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if t != 0 {
		b = t
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H - 1
	if e != 0 {
		goto n
	}
e:
	b = 0
	goto a
i:
	j = Fn27297(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if j != 0 {
		b = j
		goto a
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 7 {
		goto p
	}
	o = Fn27293(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if o != 0 {
		b = o
		goto a
	}
	p = Fn27297(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if p == 0 {
		goto o
	}
	b = p
	goto a
p:
	if c == 4 {
		goto c
	}
	k = 11
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C != 0 {
		goto q
	}
	l = k
r:
	if c == 12 {
		goto s
	}
	n = l
t:
	d = n
	goto d
q:
	l = 13
	goto r
s:
	n = k
	goto t
j:
	r = 12
	goto k
l:
	s = q
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.T0[e].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if u != 0 {
		b = u
		goto a
	}
	goto e
	goto e
}
func Fn27295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, e, f, x, g, y, z, h, i, A, j, k, l, B, C int32
	var n, D, c, o, E, p, q, r, F, s, G, t, H, I, J, u int32
	var K, b, d, L int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 5 {
		goto i
	}
	l = Fn27293(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		b = l
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 6 {
		goto c
	}
	n = Fn27298(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		b = n
		goto b
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 7 {
		goto k
	}
	r = Fn27293(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r != 0 {
		b = r
		goto b
	}
	s = Fn27298(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == 0 {
		goto j
	}
	b = s
b:
	d = b
d:
	L = m.G0
	m.G0 = L + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		b = g
		goto b
	}
	goto h
a:
	return 0
i:
	i = 11
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto l
	}
	j = i
m:
	if h == 12 {
		goto n
	}
	k = j
o:
	d = k
	goto d
l:
	j = 6
	goto m
n:
	k = i
	goto o
c:
	t = Fn27293(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		b = t
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I - 1
	if e != 0 {
		goto p
	}
e:
	b = 0
	goto b
k:
	if c == 6 {
		goto c
	}
	o = 11
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto q
	}
	p = o
r:
	if c == 12 {
		goto s
	}
	q = p
t:
	d = q
	goto d
q:
	p = 7
	goto r
s:
	q = o
	goto t
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.T0[e].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		b = u
		goto b
	}
	goto e
	goto e
}
func Fn27297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, z, o, p, g, h, A, B, q, C, i, e, b, r int32
	var D, s, t, E, u, v, w, F, j, G, x, H, I, J, K, L int32
	var N, O, c, P, Q, R, d, S, f, y int32
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g|h == 0 {
		b = k
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 1 {
		b = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	C = Fn28022(m, q)
	a = m.M
	i = C + 1
	e = Fn28044(m, i)
	a = m.M
	if e == 0 {
		goto e
	}
	if i == 0 {
		goto e
	}
	base.MemoryCopy(m, e, q, i)
e:
	if e != 0 {
		b = e
		goto b
	}
	return 16
g:
	n = 11
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		goto h
	}
	o = n
i:
	if l == 12 {
		goto j
	}
	p = o
k:
	return p
h:
	o = 14
	goto i
j:
	p = n
	goto k
b:
	r = Fn27293(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 8 {
		goto l
	}
	w = Fn27293(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto m
	}
n:
	switch j - 3 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	N = Fn27296(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
f:
	if c != 0 {
		d = c
		goto d
	}
	if h == 0 {
		d = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, P, b, base.B2i32(j == 11))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if S&4 == 0 {
		y = d
		goto q
	}
	f = d
c:
	Fn28045(m, b)
	a = m.M
	y = f
q:
	return y
a:
	return 0
l:
	t = 11
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto r
	}
	u = t
s:
	if s == 12 {
		goto t
	}
	v = u
u:
	f = v
	goto c
r:
	u = 8
	goto s
t:
	v = t
	goto u
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, G, b, base.B2i32(j == 11))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto d
	}
	goto n
p:
	K = Fn27295(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto f
o:
	I = Fn27294(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto f
}
func Fn27298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, i, g, j, k, l, n, o, p, q, b, r, h, s int32
	var c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		goto e
	}
f:
	switch d - 3 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	p = Fn27296(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
c:
	if b != 0 {
		c = b
		goto b
	}
	if e != 0 {
		goto i
	}
d:
	c = 0
b:
	return c
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, i, base.B2i32(d == 11))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	goto f
a:
	return 0
h:
	n = Fn27295(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = n
	goto c
g:
	k = Fn27294(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = m.T0[e].(func(*base.Module, int32, int32) int32)(m, r, base.B2i32(d == 11))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	goto d
	goto d
}
func Fn27482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, H, e, I, J, K, L, N, w, O, P, x, Q, R, S int32
	var T, U, V, y, W, z int32
	var f, A, g, l, n, b, h, c, i, u, d, B, v, o, p, C int64
	var X, j, Y, k, Z, q, aa, r, ab, ac, s, az, ad, D, E, ae int64
	var af, ag, ah, ai, aj, ak, aA, al, am, t, aB, an, ao, aC, ap, aq int64
	var ar, aD, as, at, au, aE, aF, av, aw, aG, ax, ay, aH, aI int64
	F = 24
	G = 12
	H = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	e = 1
	f = base.I64_extend_i32_s(H << (uint(e) % 32))
	A = base.I64_extend_i32_s(H)
	I = 16
	J = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	g = base.I64_extend_i32_s(J)
	K = 8
	L = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	l = base.I64_extend_i32_s(L << (uint(e) % 32))
	N = 20
	w = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	n = base.I64_extend_i32_s(w << (uint(e) % 32))
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	b = base.I64_extend_i32_s(P << (uint(e) % 32))
	x = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	h = base.I64_extend_i32_s(x)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.I64_extend_i32_s(Q << (uint(e) % 32))
	R = 32
	S = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	T = 19
	i = base.I64_extend_i32_s(S * T)
	u = base.I64_extend_i32_s(S)
	U = 36
	V = *(*int32)(unsafe.Add(a, uint32(l1+U)))
	y = 38
	d = base.I64_extend_i32_s(V * y)
	W = 28
	z = *(*int32)(unsafe.Add(a, uint32(l1+W)))
	B = base.I64_extend_i32_s(z << (uint(e) % 32))
	v = base.I64_extend_i32_s(w)
	o = base.I64_extend_i32_s(L)
	p = base.I64_extend_i32_s(z * y)
	C = base.I64_extend_i32_s(z)
	X = b*f + o*o + c*g + p*C + i*base.I64_extend_i32_s(x<<(uint(e)%32)) + d*n
	j = 33554432
	Y = X + j
	k = 26
	Z = b*g + l*A + v*c + i*B + d*h + Y>>(uint(k)%64)
	q = 16777216
	aa = Z + q
	r = 25
	ab = f*A + g*l + n*b + h*c + i*u + d*B + aa>>(uint(r)%64)
	ac = ab + j
	s = 4227858432
	az = ab - ac&s
	*(*uint32)(unsafe.Add(a, uint32(l0+F))) = uint32(az)
	ad = base.I64_extend_i32_s(P)
	D = base.I64_extend_i32_s(x * T)
	E = base.I64_extend_i32_s(J << (uint(e) % 32))
	ae = base.I64_extend_i32_s(Q)
	af = base.I64_extend_i32_s(w*y)*v + ae*ae + D*E + f*p + i*l + b*d
	ag = af + j
	ah = n*D + c*ad + g*p + i*f + d*o + ag>>(uint(k)%64)
	ai = ah + q
	aj = c*o + b*ad + D*h + n*p + i*E + d*f + ai>>(uint(r)%64)
	ak = aj + j
	aA = aj - ak&s
	*(*uint32)(unsafe.Add(a, uint32(l0+K))) = uint32(aA)
	al = l*v + g*f + b*h + c*C + d*u + ac>>(uint(k)%64)
	am = al + q
	t = 4261412864
	aB = al - am&t
	*(*uint32)(unsafe.Add(a, uint32(l0+W))) = uint32(aB)
	an = c*A + b*o + h*p + i*n + d*g + ak>>(uint(k)%64)
	ao = an + q
	aC = an - ao&t
	*(*uint32)(unsafe.Add(a, uint32(l0+G))) = uint32(aC)
	ap = base.I64_extend_i32_s(V)
	aq = h*l + g*g + f*n + b*B + c*u + d*ap + am>>(uint(r)%64)
	ar = aq + j
	aD = aq - ar&s
	*(*uint32)(unsafe.Add(a, uint32(l0+R))) = uint32(aD)
	as = -67108864
	at = X - Y&as + ao>>(uint(r)%64)
	au = at + j
	aE = Z - aa&t + int64(uint64(au)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+N))) = uint32(aE)
	aF = at - au&s
	*(*uint32)(unsafe.Add(a, uint32(l0+I))) = uint32(aF)
	av = f*h + v*E + l*C + b*u + c*ap + ar>>(uint(k)%64)
	aw = av + q
	aG = av - aw&t
	*(*uint32)(unsafe.Add(a, uint32(l0+U))) = uint32(aG)
	ax = af - ag&as + aw>>(uint(r)%64)*19
	ay = ax + j
	aH = ah - ai&t + int64(uint64(ay)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+O))) = uint32(aH)
	aI = ax - ay&s
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aI)
	return
}
func Fn27694(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var g, t, u, h, i, v, w, x, j, k, l, y, n, o, p, e int64
	var z, A, B, q, C, D, E, c, d, r, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, b int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, s, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, f, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6 int32
	g = 0
	switch l3 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	default:
	case 17:
		goto v
	case 18:
		b = g
		goto c
	case 19:
		goto w
	}
	if l0 != 0 {
		goto x
	}
b:
	b = -1
c:
	return b
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	S = m.T0[a5].(func(*base.Module, int32, int32, int64) int64)(m, l0, l1, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return S
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
	R = m.T0[a2].(func(*base.Module, int32, int32) int64)(m, l0, a0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	return R
m:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	return Q
t:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	return P
i:
	if uint64(l2) < 64 {
		b = -1
		goto c
	}
	f = l0 + 120
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX != 0 {
		goto y
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
	return 64
r:
	if uint64(l2) <= 15 {
		goto z
	}
	if l1 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, aR, F, aS)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return base.I64_extend_i32_u(aV) - 1
l:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if uint64(l2) < 16 {
		goto d
	}
	if l1 == 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aL {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
d:
	Fn27619(m, l0, 18, 0)
	a = m.M
A:
	d = -1
E:
	if d < 0 {
		b = -1
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if uint64(r^9223372036854775807) < uint64(d) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = d
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, aM, d+r, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return base.I64_extend_i32_u(aP) - 1
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	m.T0[aI].(func(*base.Module, int32))(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = s
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn28045(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = s
	return 0
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	A = m.T0[aF].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return A
g:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if l != 0 {
		goto G
	}
	p = l2
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	e = m.T0[aB].(func(*base.Module, int32, int32, int64) int64)(m, l0, l1, p)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if e < 0 {
		goto I
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = z + e
	return e
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aq != 0 {
		goto J
	}
K:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto L
	}
M:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = k
	return k
w:
	if uint64(l2) <= 23 {
		goto N
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	return 24
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn28045(m, ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn28045(m, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if am != 0 {
		goto O
	}
P:
	Fn28045(m, l0)
	a = m.M
	return 0
j:
	if 8 <= uint64(l2) {
		goto Q
	}
	i = -1
R:
	return i
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	h = m.T0[af].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	if h != 0 {
		b = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn28045(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	return 0
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa == 0 {
		b = g
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	return 0
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == 0 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	u = m.T0[Z].(func(*base.Module, int32, int64) int64)(m, l0, l2)
	a = m.M
	return u
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T == 0 {
		goto T
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	t = m.T0[V].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return t
T:
	if l0 != 0 {
		goto U
	}
V:
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto V
a:
	return 0
S:
	if l0 != 0 {
		goto W
	}
X:
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto X
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	i = 8
	goto R
O:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	m.T0[ao].(func(*base.Module, int32))(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto P
N:
	if l0 != 0 {
		goto Y
	}
Z:
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto Z
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto K
L:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, av, j, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto M
G:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	n = l - y
	if uint64(n) < uint64(l2) {
		goto aa
	}
	o = l2
ab:
	p = o
	goto H
aa:
	o = n
	goto ab
I:
	aD = *(*int32)(unsafe.Add(a, _consts[28]))
	if l0 != 0 {
		goto ac
	}
ad:
	return -1
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto ad
e:
	if c < 0 {
		goto d
	}
	if uint64(c) <= uint64(q) {
		d = c
		goto E
	}
	goto d
B:
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = E
	goto e
D:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = D + q
	goto e
C:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = C + B
	goto e
F:
	if l0 != 0 {
		goto ae
	}
af:
	return -1
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	goto af
z:
	if l0 != 0 {
		goto ag
	}
ah:
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto ah
y:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l0 != 0 {
		goto ai
	}
aj:
	return -1
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	goto aj
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
	goto b
}
