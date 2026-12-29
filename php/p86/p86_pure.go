//go:build !arm64 && !amd64

package p86

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p85"
	"math"
	"unsafe"
)

func Fn244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, C, D, j, e, aC, E, aD, t, u, F, G, H, k, I, l int32
	var J, aE, K, L, N, O, aF, aG, P, aH, aI, aJ, aK, aL, Q, h int32
	var R, S, T, n, f, aM, U, aN, v, w, V, W, X, o, Y, p int32
	var Z, aO, aa, ab, ac, aP, ad, aQ, aR, ae, aS, aT, aU, af, i, ag int32
	var ah, ai, q, g, aV, aj, aW, x, y, ak, al, am, r, an, s, ao int32
	var aX, ap, aq, ar, aY, as, aZ, a0, at, a1, a2, a3, au, z, c, a4 int32
	var A, a5, a6, a7, av, a8, a9, ba, bb, B, bc, aw, ax, ay, az, aA int32
	var aB, b int32
	d = Fn11258(m, l1, 8450529, 5)
	a = m.M
	if d == 0 {
		goto j
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 8 {
		goto k
	}
	Q = C
l:
	if Q&255 == 1 {
		goto f
	}
	return 0
j:
	return 0
a:
	return b
f:
	h = Fn11258(m, l1, 8885283, 3)
	a = m.M
	if h == 0 {
		goto m
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if R == 8 {
		goto n
	}
	af = R
o:
	if af&255 == 1 {
		goto g
	}
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != e {
		goto p
	}
	K = D
q:
	L = K - 8
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		b = 0
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto r
	}
	P = N
s:
	aH = Fn327(m, P)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	goto f
t:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	Q = aL
	goto l
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aC&1 != 0 {
		goto u
	}
	H = j
v:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(k == e)
	if k == e {
		l = I
		goto c
	}
	if k != 0 {
		H = k
		goto v
	}
	l = I
c:
	J = l
w:
	if J == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	K = aE
	goto q
u:
	E = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if E == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+288))
	t = aD
	u = E - 1
y:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = base.B2i32(F == e)
	if F == e {
		l = G
		goto c
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto y
	}
	l = G
	goto c
x:
	J = 0
	goto w
r:
	Fn325(m, O)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(L)))
		P = aG
		goto s
	}
b:
	return 0
m:
	return 0
g:
	i = Fn11258(m, l1, 8462621, 7)
	a = m.M
	if i == 0 {
		goto z
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ag == 8 {
		goto A
	}
	au = ag
B:
	if au&255 == 1 {
		goto h
	}
	return 0
n:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(T)+16))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != f {
		goto C
	}
	aa = T
D:
	ab = aa - 8
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		b = S
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aP == 0 {
		b = S
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad != 0 {
		goto E
	}
	ae = ac
F:
	aS = Fn327(m, ae)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
	goto g
G:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	af = aU
	goto o
C:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aM&1 != 0 {
		goto H
	}
	X = n
I:
	o = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(o == f)
	if o == f {
		p = Y
		goto d
	}
	if o != 0 {
		X = o
		goto I
	}
	p = Y
d:
	Z = p
J:
	if Z == 0 {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = aO
	goto D
H:
	U = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if U == 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+288))
	v = aN
	w = U - 1
L:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = base.B2i32(V == f)
	if V == f {
		p = W
		goto d
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto L
	}
	p = W
	goto d
K:
	Z = 0
	goto J
E:
	Fn325(m, ad)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = aR
	goto F
z:
	return 0
h:
	z = Fn11258(m, l1, 8716105, 8)
	a = m.M
	if z == 0 {
		goto M
	}
	c = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if a4 != 8 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a5 != a6 {
		b = c
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A-8))))
	if a7 != 1 {
		b = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av != 0 {
		goto N
	}
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(A-16)))
	ba = Fn330(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ba
	B = Fn11258(m, l1, 8552234, 11)
	a = m.M
	if B == 0 {
		b = c
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bc != 4 {
		b = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aw < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw
	ax = Fn11258(m, l1, 8793717, 18)
	a = m.M
	if ax == 0 {
		b = c
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if ay&254 != 2 {
		b = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(base.B2i32(ay == 3))
	az = Fn11258(m, l1, 8793761, 16)
	a = m.M
	if az == 0 {
		b = c
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if aA&254 != 2 {
		b = c
		goto a
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(base.B2i32(aA == 3))
	b = aB
	goto a
A:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != g {
		goto O
	}
	ap = ai
P:
	aq = ap - 8
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		b = ah
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY == 0 {
		b = ah
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as != 0 {
		goto Q
	}
	at = ar
R:
	a1 = Fn327(m, at)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	goto h
S:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	au = a3
	goto B
O:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aV&1 != 0 {
		goto T
	}
	am = q
U:
	r = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(r == g)
	if r == g {
		s = an
		goto e
	}
	if r != 0 {
		am = r
		goto U
	}
	s = an
e:
	ao = s
V:
	if ao == 0 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = aX
	goto P
T:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if aj == 0 {
		goto W
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+288))
	x = aW
	y = aj - 1
X:
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	al = base.B2i32(ak == g)
	if ak == g {
		s = al
		goto e
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto X
	}
	s = al
	goto e
W:
	ao = 0
	goto V
Q:
	Fn325(m, as)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = a0
	goto R
M:
	return 0
N:
	Fn329(m, av)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto i
	goto i
}
func Fn341(m *base.Module, l0 int32) {
	a := m.M
	var j, bM, am, O, an, ao, B, ap, aq, bN, k, bO, ar, P, as, at int64
	var l, au, av, bP, aw, bQ, n, ax, ay, Q, az, aA, aB, C, R, aC int64
	var aD, aE, o, bR, aF, S, aG, aH, D, aI, aJ, bS, E, bT, T, aK int64
	var aL, p, aM, aN, bU, aO, aP, bV, F, U, aQ, q, r, aR, V, aS int64
	var aT, aU, aV, G, W, X, aW, aX, Y, s, aY, Z, aZ, a0, a1, aa int64
	var b, ab, c, bW, bX, ac, bY, bZ, a2, b0, t, a3, d, ad, b1, b2 int64
	var b3, e, a4, a5, a6, ae, f, H, a7, a8, a9, u, I, J, ba, bb int64
	var v, bc, bd, af, K, be, bf, w, x, g, y, ag, bg, bh, bi, L int64
	var bj, bk, bl, bm, ah, bn, bo, z, b4, b5, bp, b6, ai, bq, b7, b8 int64
	var br, bs, bt, bu, bv, bw, b9, bx, by, ca int64
	var h, i, bz, N, bA, cb, bB, bC, bD, bE, bF, bG, aj, cc, bH, bI int32
	var ak, bJ, bK, bL, al, A int32
	j = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if j == -9999999 {
		goto d
	}
	if j < 0 {
		goto g
	}
	B = j
h:
	if B < 1000000 {
		goto d
	}
	ap = 1000000
	aq = base.I64_div_u_s(B, ap)
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aq + bN
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = B - aq*ap
d:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if k == -9999999 {
		goto b
	}
	if k < 0 {
		goto i
	}
	l = k
j:
	if 60 <= l {
		goto k
	}
	if l == -9999999 {
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	n = bQ
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if n < 0 {
		goto m
	}
	C = n
	R = ax
n:
	if 60 <= C {
		goto o
	}
	o = R
p:
	if o < 0 {
		goto q
	}
	D = o
r:
	if D < 24 {
		goto b
	}
	aI = 24
	aJ = base.I64_div_u_s(D, aI)
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ + bS
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D - aJ*aI
b:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if E <= 0 {
		goto s
	}
	p = E
t:
	if 13 <= p {
		goto u
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = p
	U = bV
v:
	h = l0 + 8
	i = l0 + 16
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(U == 1970)&base.B2i32(F == 1) == 0 {
		goto w
	}
	bm = aQ - 1
	ah = bm + 719468
	if ah < 0 {
		goto x
	}
	bn = ah
y:
	bo = base.I64_div_s(bn, int64(146097))
	z = bo*-146097 + ah
	b4 = base.I64_div_u_s(z, int64(36524))
	b5 = base.I64_div_u_s(z, int64(146096))
	bp = 1460
	b6 = base.I64_div_u_s(z, bp)
	ai = b4 + z - (b5 + b6)
	bq = base.I64_div_u_s(ai, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq + bo*400
	b7 = base.I64_div_u_s(ai, bp)
	b8 = base.I64_div_u_s(ai, int64(36500))
	br = z - b7 + b8 + bq*-365
	bs = 5
	bt = 2
	bu = br*bs + bt
	bv = 153
	bw = base.I64_div_u_s(bu, bv)
	b9 = base.I64_div_u_s(bw*bv+bt, bs)
	*(*int64)(unsafe.Add(a, uint32(i))) = br - b9 + 1
	if uint64(bu) < 1530 {
		goto z
	}
	bx = -9
A:
	by = bx + bw
	*(*int64)(unsafe.Add(a, uint32(h))) = by
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca + base.I64_extend_i32_u(base.B2i32(by < 3))
	return
g:
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	am = -1
	O = 1000000
	an = base.I64_div_u_s(j^am, O)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bM + (an ^ am)
	ao = j + an*O + O
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ao
	B = ao
	goto h
i:
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ar = -1
	P = 60
	as = base.I64_div_u_s(k^ar, P)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bO + (as ^ ar)
	at = k + as*P + P
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = at
	l = at
	goto j
k:
	au = 60
	av = base.I64_div_u_s(l, au)
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aw = av + bP
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l - av*au
	n = aw
	goto l
m:
	ay = -1
	Q = 60
	az = base.I64_div_u_s(n^ay, Q)
	aA = ax + (az ^ ay)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = n + az*Q + Q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	C = aB
	R = aA
	goto n
o:
	aC = 60
	aD = base.I64_div_u_s(C, aC)
	aE = R + aD
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C - aD*aC
	o = aE
	goto p
q:
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aF = -1
	S = 24
	aG = base.I64_div_u_s(o^aF, S)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bR + (aG ^ aF)
	aH = o + aG*S + S
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	D = aH
	goto r
s:
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	T = 12
	aK = base.I64_div_s(0-E, T)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT + (aK ^ -1)
	aL = E + aK*T + T
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	p = aL
	goto t
u:
	aM = 12
	aN = base.I64_div_u_s(p, aM)
	bU = *(*int64)(unsafe.Add(a, uint32(l0)))
	aO = aN + bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	aP = p - aN*aM
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	F = aP
	U = aO
	goto v
w:
	q = F
	r = aQ
	aR = F
	V = U
B:
	if uint64(r-146097) <= 18446744073709259422 {
		goto C
	}
	G = r
	W = V
D:
	if q <= 0 {
		goto E
	}
	s = q
	aY = aR
	Z = W
F:
	if 13 <= s {
		goto G
	}
	b = s
	ab = aY
	c = Z
H:
	if c&3 != 0 {
		N = 9750304
		goto e
	}
	bW = base.I64_rem_s(c, int64(100))
	if bW != 0 {
		N = 9750240
		goto e
	}
	bX = base.I64_rem_s(c, int64(400))
	if bX == 0 {
		goto I
	}
	bz = 9750304
J:
	N = bz
e:
	if 0 < G {
		goto K
	}
	if b <= 0 {
		y = ab
		goto L
	}
	bA = base.I32_wrap_i64(b)
	cb = base.B2i32(b == 1)
	if b == 1 {
		goto M
	}
	bB = bA - 1
N:
	ac = c - base.I64_extend_i32_u(cb)
	if ac&3 == 0 {
		goto O
	}
	bF = 9750304
P:
	a2 = b - 1
	*(*int64)(unsafe.Add(a, uint32(h))) = a2
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(bF+bB<<2))))
	t = G + b0
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	if t <= 0 {
		goto Q
	}
	a6 = t
	ae = a2
R:
	f = ae
	H = a6
	a7 = ae
	bJ = 1
S:
	bK = base.I32_wrap_i64(f)
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(N+bK<<2))))
	if H <= a8 {
		w = f
		x = H
		g = a7
		A = bJ
		goto a
	}
	a9 = f + 1
	*(*int64)(unsafe.Add(a, uint32(h))) = a9
	u = H - a8
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	bL = 1
	if u <= 0 {
		af = u
		K = a9
		goto c
	}
	if 11 < f {
		be = u
		goto T
	}
	I = f
	J = u
	al = N + bK<<2 + 4
U:
	ba = int64(*(*int32)(unsafe.Add(a, uint32(al))))
	if J <= ba {
		goto V
	}
	bb = I + 2
	*(*int64)(unsafe.Add(a, uint32(h))) = bb
	v = J - ba
	*(*int64)(unsafe.Add(a, uint32(i))) = v
	if v <= 0 {
		af = v
		K = bb
		goto c
	}
	bc = I + 1
	if bc <= 11 {
		I = bc
		J = v
		al = al + 4
		goto U
	}
	be = v
T:
	bf = 13
	w = bf
	x = be
	g = bf
	A = bL
a:
	if A != 0 {
		q = w
		r = x
		aR = g
		V = c
		goto B
	}
	y = g
L:
	if y <= 0 {
		goto W
	}
	L = y
	bj = c
X:
	if 13 <= L {
		goto Y
	}
Z:
	return
C:
	aS = 146097
	aT = base.I64_div_s(r, aS)
	aU = r - aT*aS
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = V + aT*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	G = aU
	W = aV
	goto D
E:
	X = 12
	aW = base.I64_div_s(0-q, X)
	aX = W + (aW ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	Y = q + aW*X + X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	s = Y
	aY = Y
	Z = aX
	goto F
G:
	aZ = 12
	a0 = base.I64_div_u_s(s, aZ)
	a1 = Z + a0
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	aa = s - a0*aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	b = aa
	ab = aa
	c = a1
	goto H
I:
	bz = 9750240
	goto J
c:
	w = K
	x = af
	g = K
	A = bL
	goto a
V:
	af = J
	K = I + 1
	goto c
aa:
	*(*int64)(unsafe.Add(a, uint32(i))) = e
	*(*int64)(unsafe.Add(a, uint32(h))) = a5 + 1
	bd = 0
	w = bd
	x = e
	g = bd
	A = bG
	goto a
K:
	f = b
	H = G
	a7 = ab
	bJ = 0
	goto S
M:
	bB = 12
	goto N
O:
	bC = 9750240
	bY = base.I64_rem_s(ac, int64(400))
	if bY == 0 {
		goto ab
	}
	bD = 9750304
ac:
	bZ = base.I64_rem_s(ac, int64(100))
	if bZ != 0 {
		goto ad
	}
	bE = bD
ae:
	bF = bE
	goto P
ab:
	bD = bC
	goto ac
ad:
	bE = bC
	goto ae
Q:
	bG = 1
	if b == 1 {
		goto af
	}
	a3 = t
	d = b - 2
	aj = bA - 2
ag:
	cc = base.B2i32(d == 0)
	if d == 0 {
		goto ah
	}
	bH = aj
ai:
	ad = c - base.I64_extend_i32_u(cc)
	if ad&3 == 0 {
		goto aj
	}
ak:
	ak = 9750304
f:
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(ak+bH<<2))))
	e = a3 + b3
	if e <= 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = d
	*(*int64)(unsafe.Add(a, uint32(i))) = e
	a6 = e
	ae = d
	goto R
af:
	w = 0
	x = t
	g = 0
	A = bG
	goto a
ah:
	bH = 12
	goto ai
aj:
	b1 = base.I64_rem_s(ad, int64(400))
	bI = 9750240
	b2 = base.I64_rem_s(ad, int64(100))
	if b2 != 0 {
		ak = bI
		goto f
	}
	if b1 == 0 {
		ak = bI
		goto f
	}
	goto ak
al:
	a4 = 1
	a5 = d - a4
	if d+a4 < 2 {
		goto aa
	}
	a3 = e
	d = a5
	aj = aj - 1
	goto ag
W:
	ag = 12
	bg = base.I64_div_s(0-y, ag)
	bh = c + (bg ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	bi = y + bg*ag + ag
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	L = bi
	bj = bh
	goto X
Y:
	bk = 12
	bl = base.I64_div_u_s(L, bk)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj + bl
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L - bl*bk
	goto Z
x:
	bn = bm + 573372
	goto y
z:
	bx = 3
	goto A
}
func Fn343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var kr, b, ks, kt, ku, x, y, d1, bc, d2, kv, d3, d4, d5, d6, d7 int32
	var d8, b8, kw, d9, ea, b9, eb, ec, ed, ca, S, kx, ee, cb, ky, ef int32
	var bd, cc, cd, ce, z, A, eg, be, eh, kz, ei, ej, ek, el, em, en int32
	var cf, kA, eo, ep, cg, eq, er, es, ch, T, kB, kC, B, C, et, bf int32
	var eu, kD, ev, ew, ex, ey, ez, eA, ci, kE, eB, eC, cj, eD, eE, eF int32
	var ck, U, kF, kG, eG, cl, kH, D, E, eH, bg, eI, kI, eJ, eK, eL int32
	var eM, eN, eO, cm, kJ, eP, eQ, cn, eR, eS, eT, co, V, kK, kL, kM int32
	var kN, kO, g, bh, eU, eV, eW, kP, bi, cp, kQ, kR, eX, eY, eZ, kS int32
	var bj, e0, kT, c, kU, kV, e1, kW, e2, kX, bk, e3, kY, W, kZ, k0 int32
	var e4, k1, e5, k2, bl, e6, k3, X, k4, k5, e7, e, e8, e9, fa, fb int32
	var k6, fc int32
	var k7, k8, fd, k9, la, lb, Y, lc, fe, cq, ff, fg, bm, fh, fi, ld int64
	var Z, le, fj, cr, fk, fl, aa, fm, fn, lf, fo, lg, ab, fp, fq, cs int64
	var fr, fs, ft, bn, ct, fu, fv, fw, ac, lh, fx, cu, fy, fz, bo, fA int64
	var fB, li, bp, lj, cv, fC, fD, ad, fE, fF, lk, fG, fH, ll, bq, cw int64
	var fI, ae, af, fJ, cx, fK, fL, fM, fN, br, cy, cz, fO, fP, cA, ag int64
	var fQ, cB, fR, fS, fT, cC, i, cD, j, lm, ln, cE, lo, lp, fU, lq int64
	var ah, fV, t, cF, lr, ls, lt, F, fW, fX, fY, cG, G, bs, fZ, f0 int64
	var f1, ai, bt, bu, f2, f3, aj, f4, f5, cH, bv, f6, f7, ak, al, H int64
	var am, cI, f8, f9, ga, bw, gb, gc, gd, ge, cJ, gf, gg, an, lu, lv int64
	var gh, lw, cK, gi, lx, ly, gj, gk, gl, gm, gn, gp, lz, gq, gr, lA int64
	var cL, lB, lC, cM, cN, lD, cO, gs, gt, gu, bx, lE, gv, ao, cP, lF int64
	var lG, gw, ap, lH, gx, cQ, gy, gz, by, gA, gB, lI, aq, lJ, gC, cR int64
	var gD, gE, ar, gF, gG, lK, gH, lL, as, gI, gJ, cS, gK, gL, gM, bz int64
	var cT, gN, gO, gP, at, lM, gQ, cU, gR, gS, bA, gT, gU, lN, bB, lO int64
	var cV, gV, gW, au, gX, gY, lP, gZ, g0, lQ, bC, cW, g1, av, aw, g2 int64
	var cX, g3, g4, g5, g6, bD, cY, cZ, g7, g8, c0, ax, g9, c1, ha, hb int64
	var hc, c2, k, c3, l, lR, lS, c4, lT, lU, hd, lV, ay, he, u, c5 int64
	var lW, lX, lY, I, hf, hg, hh, c6, J, bE, hi, hj, hk, az, bF, bG int64
	var hl, hm, aA, hn, ho, c7, bH, hp, hq, aB, aC, K, aD, c8, hr, hs int64
	var ht, bI, hu, hv, hw, hx, c9, hy, hz, aE, lZ, l2, hA, l3, da, hB int64
	var l4, l5, hC, hD, hE, hF, hG, hH, l6, hI, hJ, l7, l8, l9, ma, mb int64
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, aF, mn, hK, db, hL int64
	var hM, bJ, hN, hO, mo, aG, mp, hP, dc, hQ, hR, aH, hS, hT, mq, hU int64
	var mr, aI, hV, hW, dd, hX, hY, hZ, bK, de, h0, h1, h2, aJ, ms, h3 int64
	var df, h4, h5, bL, h6, h7, mt, bM, mu, dg, h8, h9, aK, ia, ib, mv int64
	var ic, id, mw, bN, dh, ie, aL, aM, ig, di, ih, ii, ij, ik, bO, dj int64
	var dk, il, im, dl, aN, in, dm, io, ip, iq, dn, n, do, o, mx, my int64
	var dp, mz, mA, ir, mB, aO, is, v, dq, mC, mD, mE, L, it, iu, iv int64
	var dr, N, bP, iw, ix, iy, aP, bQ, bR, iz, iA, aQ, iB, iC, ds, bS int64
	var iD, iE, aR, aS, O, aT, dt, iF, iG, iH, bT, iI, iJ, iK, iL, du int64
	var iM, iN, aU, mF, mG, iO, mH, dv, iP, mI, mJ, iQ, iR, iS, iT, iU int64
	var iV, mK, iW, iX, mL, dw, iY, iZ, aV, dx, mM, mN, dy, dz, mO, dA int64
	var i0, i1, i2, s, mP, d, i3, i4, f, aW, mQ, i5, dB, i6, i7, bU int64
	var i8, i9, mR, aX, mS, ja, dC, jb, jc, aY, jd, je, mT, jf, mU, aZ int64
	var jg, jh, dD, ji, jj, jk, bV, dE, jl, jm, jn, a0, mV, jo, dF, jp int64
	var jq, bW, jr, js, mW, bX, mX, dG, jt, ju, a1, jv, jw, mY, jx, jy int64
	var mZ, bY, dH, jz, a2, a3, jA, dI, jB, jC, jD, jE, bZ, dJ, dK, jF int64
	var jG, dL, a4, jH, dM, jI, jJ, jK, dN, p, dO, q, m0, m1, dP, m2 int64
	var m3, jL, m4, a5, jM, w, dQ, m5, m6, m7, P, jN, jO, jP, dR, Q int64
	var b0, jQ, jR, jS, a6, b1, b2, jT, jU, a7, jV, jW, dS, b3, jX, jY int64
	var a8, a9, R, ba, dT, jZ, j0, j1, b4, j2, j3, j4, j5, dU, j6, j7 int64
	var bb, m8, m9, j8, na, dV, j9, nb, nc, ka, kb, kc, kd, ke, kf, nd int64
	var kg, kh, ne, ki, nf, ng, nh, ni, dW, kj, nj, nk, b5, kk, kl, dX int64
	var nl, nm, b6, km, nn, no, np, nq, r, nr, ns, nt, dY, dZ, kn, nu int64
	var nv, b7, d0, ko, h, kp, kq int64
	_, _ = k0, k5
	kr = m.G0
	b = kr - 48
	m.G0 = b
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if ks == 0 {
		goto g
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	switch kt - 2 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
g:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch ku - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
v:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if Y == -9999999 {
		goto w
	}
	if Y < 0 {
		goto T
	}
	bm = Y
U:
	if bm < 1000000 {
		goto w
	}
	fh = 1000000
	fi = base.I64_div_u_s(bm, fh)
	ld = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fi + ld
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bm - fi*fh
w:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if Z == -9999999 {
		goto h
	}
	if Z < 0 {
		goto V
	}
	aa = Z
W:
	if 60 <= aa {
		goto X
	}
	if aa == -9999999 {
		goto h
	}
	lg = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ab = lg
Y:
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if ab < 0 {
		goto Z
	}
	bn = ab
	ct = fp
aa:
	if 60 <= bn {
		goto ab
	}
	ac = ct
ac:
	if ac < 0 {
		goto ad
	}
	bo = ac
ae:
	if bo < 24 {
		goto h
	}
	fA = 24
	fB = base.I64_div_u_s(bo, fA)
	li = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fB + li
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo - fB*fA
h:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bp <= 0 {
		goto af
	}
	ad = bp
ag:
	if 13 <= ad {
		goto ah
	}
	ll = *(*int64)(unsafe.Add(a, uint32(l0)))
	bq = ad
	cw = ll
ai:
	x = l0 + 8
	y = l0 + 16
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(cw == 1970)&base.B2i32(bq == 1) == 0 {
		goto aj
	}
	ge = fI - 1
	cJ = ge + 719468
	if cJ < 0 {
		goto ak
	}
	gf = cJ
al:
	gg = base.I64_div_s(gf, int64(146097))
	an = gg*-146097 + cJ
	lu = base.I64_div_u_s(an, int64(36524))
	lv = base.I64_div_u_s(an, int64(146096))
	gh = 1460
	lw = base.I64_div_u_s(an, gh)
	cK = lu + an - (lv + lw)
	gi = base.I64_div_u_s(cK, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gi + gg*400
	lx = base.I64_div_u_s(cK, gh)
	ly = base.I64_div_u_s(cK, int64(36500))
	gj = an - lx + ly + gi*-365
	gk = 5
	gl = 2
	gm = gj*gk + gl
	gn = 153
	gp = base.I64_div_u_s(gm, gn)
	lz = base.I64_div_u_s(gp*gn+gl, gk)
	*(*int64)(unsafe.Add(a, uint32(y))) = gj - lz + 1
	if uint64(gm) < 1530 {
		goto am
	}
	gq = -9
an:
	gr = gq + gp
	*(*int64)(unsafe.Add(a, uint32(x))) = gr
	lA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lA + base.I64_extend_i32_u(base.B2i32(gr < 3))
ao:
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if kx == 0 {
		goto x
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l0)))
	lB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	lC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	cM = base.I64_rem_s(cL, int64(100))
	cN = base.I64_rem_s(cL, int64(400))
	if cL&3 == 0 {
		goto ap
	}
aq:
	cb = 9367408
y:
	lD = int64(*(*int32)(unsafe.Add(a, uint32(cb+base.I32_wrap_i64(lB)<<2))))
	cO = 63
	gs = cM>>(uint(cO)%64)&100 + cM
	ky = base.I32_div_u_s(base.I32_wrap_i64(cN>>(uint(cO)%64)&400+cN)&65535, int32(100))
	gt = 7
	gu = base.I64_rem_s(lD+(lC+gs+int64(uint64(gs)>>2)-base.I64_extend_i32_u(ky<<1))+6, gt)
	bx = gu>>(uint(cO)%64)&gt + gu
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ef == 2 {
		goto ar
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ao = base.I64_extend_i32_s(ce) - bx
	if 0 <= gv&ao {
		goto as
	}
at:
	cP = ao + 7
z:
	if 0 <= ce {
		goto au
	}
	lG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gw = lG + (base.I64_extend_i32_s(0-ce) - bx) - 7
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gw
x:
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if ap == -9999999 {
		goto A
	}
	if ap < 0 {
		goto aw
	}
	by = ap
ax:
	if by < 1000000 {
		goto A
	}
	gA = 1000000
	gB = base.I64_div_u_s(by, gA)
	lI = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gB + lI
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = by - gB*gA
A:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aq == -9999999 {
		goto i
	}
	if aq < 0 {
		goto ay
	}
	ar = aq
az:
	if 60 <= ar {
		goto aA
	}
	if ar == -9999999 {
		goto i
	}
	lL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	as = lL
aB:
	gI = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if as < 0 {
		goto aC
	}
	bz = as
	cT = gI
aD:
	if 60 <= bz {
		goto aE
	}
	at = cT
aF:
	if at < 0 {
		goto aG
	}
	bA = at
aH:
	if bA < 24 {
		goto i
	}
	gT = 24
	gU = base.I64_div_u_s(bA, gT)
	lN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gU + lN
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA - gU*gT
i:
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bB <= 0 {
		goto aI
	}
	au = bB
aJ:
	if 13 <= au {
		goto aK
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	bC = au
	cW = lQ
aL:
	z = l0 + 8
	A = l0 + 16
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(cW == 1970)&base.B2i32(bC == 1) == 0 {
		goto aM
	}
	hx = g1 - 1
	c9 = hx + 719468
	if c9 < 0 {
		goto aN
	}
	hy = c9
aO:
	hz = base.I64_div_s(hy, int64(146097))
	aE = hz*-146097 + c9
	lZ = base.I64_div_u_s(aE, int64(36524))
	l2 = base.I64_div_u_s(aE, int64(146096))
	hA = 1460
	l3 = base.I64_div_u_s(aE, hA)
	da = lZ + aE - (l2 + l3)
	hB = base.I64_div_u_s(da, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hB + hz*400
	l4 = base.I64_div_u_s(da, hA)
	l5 = base.I64_div_u_s(da, int64(36500))
	hC = aE - l4 + l5 + hB*-365
	hD = 5
	hE = 2
	hF = hC*hD + hE
	hG = 153
	hH = base.I64_div_u_s(hF, hG)
	l6 = base.I64_div_u_s(hH*hG+hE, hD)
	*(*int64)(unsafe.Add(a, uint32(A))) = hC - l6 + 1
	if uint64(hF) < 1530 {
		goto aP
	}
	hI = -9
aQ:
	hJ = hI + hH
	*(*int64)(unsafe.Add(a, uint32(z))) = hJ
	l7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l7 + base.I64_extend_i32_u(base.B2i32(hJ < 3))
aR:
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if kB != 0 {
		goto aS
	}
aT:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch kC - 1 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
B:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aF == -9999999 {
		goto C
	}
	if aF < 0 {
		goto aW
	}
	bJ = aF
aX:
	if bJ < 1000000 {
		goto C
	}
	hN = 1000000
	hO = base.I64_div_u_s(bJ, hN)
	mo = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hO + mo
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bJ - hO*hN
C:
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aG == -9999999 {
		goto j
	}
	if aG < 0 {
		goto aY
	}
	aH = aG
aZ:
	if 60 <= aH {
		goto a0
	}
	if aH == -9999999 {
		goto j
	}
	mr = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aI = mr
a1:
	hV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aI < 0 {
		goto a2
	}
	bK = aI
	de = hV
a3:
	if 60 <= bK {
		goto a4
	}
	aJ = de
a5:
	if aJ < 0 {
		goto a6
	}
	bL = aJ
a7:
	if bL < 24 {
		goto j
	}
	h6 = 24
	h7 = base.I64_div_u_s(bL, h6)
	mt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h7 + mt
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bL - h7*h6
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bM <= 0 {
		goto a8
	}
	aK = bM
a9:
	if 13 <= aK {
		goto ba
	}
	mw = *(*int64)(unsafe.Add(a, uint32(l0)))
	bN = aK
	dh = mw
bb:
	B = l0 + 8
	C = l0 + 16
	ie = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(dh == 1970)&base.B2i32(bN == 1) == 0 {
		goto bc
	}
	iL = ie - 1
	du = iL + 719468
	if du < 0 {
		goto bd
	}
	iM = du
be:
	iN = base.I64_div_s(iM, int64(146097))
	aU = iN*-146097 + du
	mF = base.I64_div_u_s(aU, int64(36524))
	mG = base.I64_div_u_s(aU, int64(146096))
	iO = 1460
	mH = base.I64_div_u_s(aU, iO)
	dv = mF + aU - (mG + mH)
	iP = base.I64_div_u_s(dv, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iP + iN*400
	mI = base.I64_div_u_s(dv, iO)
	mJ = base.I64_div_u_s(dv, int64(36500))
	iQ = aU - mI + mJ + iP*-365
	iR = 5
	iS = 2
	iT = iQ*iR + iS
	iU = 153
	iV = base.I64_div_u_s(iT, iU)
	mK = base.I64_div_u_s(iV*iU+iS, iR)
	*(*int64)(unsafe.Add(a, uint32(C))) = iQ - mK + 1
	if uint64(iT) < 1530 {
		goto bf
	}
	iW = -9
bg:
	iX = iW + iV
	*(*int64)(unsafe.Add(a, uint32(B))) = iX
	mL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mL + base.I64_extend_i32_u(base.B2i32(iX < 3))
bh:
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if kF == 0 {
		goto D
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if kG != 1 {
		goto D
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	iY = 5
	iZ = base.I64_div_s(dw, iY)
	aV = dw - iZ*iY
	dx = *(*int64)(unsafe.Add(a, uint32(l0)))
	mM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	mN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	dy = base.I64_rem_s(dx, int64(100))
	dz = base.I64_rem_s(dx, int64(400))
	if dx&3 == 0 {
		goto bi
	}
bj:
	cl = 9367408
E:
	mO = int64(*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(mM)<<2))))
	dA = 63
	i0 = dy>>(uint(dA)%64)&100 + dy
	kH = base.I32_div_u_s(base.I32_wrap_i64(dz>>(uint(dA)%64)&400+dz)&65535, int32(100))
	i1 = 7
	i2 = base.I64_rem_s(mO+(mN+i0+int64(uint64(i0)>>2)-base.I64_extend_i32_u(kH<<1))+6, i1)
	s = i2>>(uint(dA)%64)&i1 + i2
	mP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = mP + iZ*7
	if 0 < dw {
		goto bk
	}
	if aV == 0 {
		goto bl
	}
	if s == 0 {
		goto bm
	}
	if aV+s <= 0 {
		goto bn
	}
	i4 = d
bo:
	f = i4
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f + aV
D:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aW == -9999999 {
		goto F
	}
	if aW < 0 {
		goto bp
	}
	bU = aW
bq:
	if bU < 1000000 {
		goto F
	}
	i8 = 1000000
	i9 = base.I64_div_u_s(bU, i8)
	mR = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = i9 + mR
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bU - i9*i8
F:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aX == -9999999 {
		goto k
	}
	if aX < 0 {
		goto br
	}
	aY = aX
bs:
	if 60 <= aY {
		goto bt
	}
	if aY == -9999999 {
		goto k
	}
	mU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aZ = mU
bu:
	jg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aZ < 0 {
		goto bv
	}
	bV = aZ
	dE = jg
bw:
	if 60 <= bV {
		goto bx
	}
	a0 = dE
by:
	if a0 < 0 {
		goto bz
	}
	bW = a0
bA:
	if bW < 24 {
		goto k
	}
	jr = 24
	js = base.I64_div_u_s(bW, jr)
	mW = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = js + mW
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW - js*jr
k:
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bX <= 0 {
		goto bB
	}
	a1 = bX
bC:
	if 13 <= a1 {
		goto bD
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	bY = a1
	dH = mZ
bE:
	D = l0 + 8
	E = l0 + 16
	jz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(dH == 1970)&base.B2i32(bY == 1) == 0 {
		goto bF
	}
	j5 = jz - 1
	dU = j5 + 719468
	if dU < 0 {
		goto bG
	}
	j6 = dU
bH:
	j7 = base.I64_div_s(j6, int64(146097))
	bb = j7*-146097 + dU
	m8 = base.I64_div_u_s(bb, int64(36524))
	m9 = base.I64_div_u_s(bb, int64(146096))
	j8 = 1460
	na = base.I64_div_u_s(bb, j8)
	dV = m8 + bb - (m9 + na)
	j9 = base.I64_div_u_s(dV, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j9 + j7*400
	nb = base.I64_div_u_s(dV, j8)
	nc = base.I64_div_u_s(dV, int64(36500))
	ka = bb - nb + nc + j9*-365
	kb = 5
	kc = 2
	kd = ka*kb + kc
	ke = 153
	kf = base.I64_div_u_s(kd, ke)
	nd = base.I64_div_u_s(kf*ke+kc, kb)
	*(*int64)(unsafe.Add(a, uint32(E))) = ka - nd + 1
	if uint64(kd) < 1530 {
		goto bI
	}
	kg = -9
bJ:
	kh = kg + kf
	*(*int64)(unsafe.Add(a, uint32(D))) = kh
	ne = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ne + base.I64_extend_i32_u(base.B2i32(kh < 3))
bK:
	ki = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = ki
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = ki
	nf = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ng = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	nh = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ni = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	dW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < dW {
		goto bL
	}
	kj = 9
bM:
	nj = base.I64_div_s((kj+dW)*153+2, int64(5))
	nk = *(*int64)(unsafe.Add(a, uint32(l0)))
	b5 = nk - base.I64_extend_i32_u(base.B2i32(dW < 3))
	if b5 < 0 {
		goto bN
	}
	kk = b5
bO:
	kl = base.I64_div_s(kk, int64(400))
	dX = kl*-400 + b5
	nl = base.I64_div_s(dX, int64(4))
	nm = base.I64_div_s(dX, int64(-100))
	b6 = ng*60 + nf*3600 + nh + (ni+nj+kl*146097+nl+dX*365+nm)*86400 - 62162121600
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b6
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch kK - 1 {
	case 0:
		goto bP
	case 1:
		goto bQ
	case 2:
		goto bR
	default:
		g = l1
	}
bS:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	km = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = km
	if g == bh {
		goto l
	}
	eU = b + 44
	eV = b + 32
	eW = b + 28
	kP = m.G0
	bi = kP - 16
	m.G0 = bi
	if g == 0 {
		goto m
	}
	cp = Fn314(m, g, b6, bi+8)
	a = m.M
	if cp == 0 {
		goto m
	}
	if eU != 0 {
		goto bT
	}
bU:
	if eW != 0 {
		goto bV
	}
bW:
	if eV == 0 {
		goto m
	}
	nn = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(eV))) = nn
m:
	m.G0 = bi + 16
	no = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	np = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	eX = b + 24
	eY = 16
	eZ = b + eY
	kS = m.G0
	bj = kS - eY
	m.G0 = bj
	if g == 0 {
		goto n
	}
	e0 = Fn314(m, g, no-np, bj+8)
	a = m.M
	if e0 == 0 {
		goto n
	}
	if eX != 0 {
		goto bX
	}
bY:
	if eZ == 0 {
		goto n
	}
	nq = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = nq
n:
	m.G0 = bj + 16
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != kU {
		h = r
		e = c
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if kV == 0 {
		h = r
		e = c
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c < 0 {
		goto o
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if kW == 0 {
		goto o
	}
	if e1 != 0 {
		goto o
	}
	nr = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	e2 = b + 12
	kX = m.G0
	bk = kX - 16
	m.G0 = bk
	if g == 0 {
		goto p
	}
	e3 = Fn314(m, g, nr-base.I64_extend_i32_u(c)-7200, bk+8)
	a = m.M
	if e3 == 0 {
		goto p
	}
	if e2 != 0 {
		goto bZ
	}
b0:
	if b == 0 {
		goto p
	}
	ns = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ns
p:
	m.G0 = bk + 16
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W == kZ {
		h = r
		e = c
		goto b
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k0 = base.B2i32(dZ-base.I64_extend_i32_s(W) < dY)
	if dZ-base.I64_extend_i32_s(W) < dY {
		goto b1
	}
	kn = r
b2:
	if dZ-base.I64_extend_i32_s(W) < dY {
		goto b3
	}
	e4 = c
b4:
	h = kn
	e = e4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	kp = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if h != int64(-9223372036854775807-1) {
		goto b5
	}
	fb = e
b6:
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = kp + base.I64_extend_i32_s(0-fb)
	Fn349(m, l0, g)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto b7
	}
l:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fc
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = fc
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	m.G0 = b + 48
	return
Q:
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fd
	k9 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	la = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k9 + la + fd
	goto g
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	k7 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	k8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k7 + k8
	goto g
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	lb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lb + 1
	goto v
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto v
T:
	lc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	fe = -1
	cq = 1000000
	ff = base.I64_div_u_s(Y^fe, cq)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = lc + (ff ^ fe)
	fg = Y + ff*cq + cq
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fg
	bm = fg
	goto U
V:
	le = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fj = -1
	cr = 60
	fk = base.I64_div_u_s(Z^fj, cr)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = le + (fk ^ fj)
	fl = Z + fk*cr + cr
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fl
	aa = fl
	goto W
X:
	fm = 60
	fn = base.I64_div_u_s(aa, fm)
	lf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fo = fn + lf
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fo
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aa - fn*fm
	ab = fo
	goto Y
Z:
	fq = -1
	cs = 60
	fr = base.I64_div_u_s(ab^fq, cs)
	fs = fp + (fr ^ fq)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fs
	ft = ab + fr*cs + cs
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ft
	bn = ft
	ct = fs
	goto aa
ab:
	fu = 60
	fv = base.I64_div_u_s(bn, fu)
	fw = ct + fv
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fw
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bn - fv*fu
	ac = fw
	goto ac
ad:
	lh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fx = -1
	cu = 24
	fy = base.I64_div_u_s(ac^fx, cu)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lh + (fy ^ fx)
	fz = ac + fy*cu + cu
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fz
	bo = fz
	goto ae
af:
	lj = *(*int64)(unsafe.Add(a, uint32(l0)))
	cv = 12
	fC = base.I64_div_s(0-bp, cv)
	*(*int64)(unsafe.Add(a, uint32(l0))) = lj + (fC ^ -1)
	fD = bp + fC*cv + cv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fD
	ad = fD
	goto ag
ah:
	fE = 12
	fF = base.I64_div_u_s(ad, fE)
	lk = *(*int64)(unsafe.Add(a, uint32(l0)))
	fG = fF + lk
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	fH = ad - fF*fE
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	bq = fH
	cw = fG
	goto ai
aj:
	ae = bq
	af = fI
	fJ = bq
	cx = cw
b8:
	if uint64(af-146097) <= 18446744073709259422 {
		goto b9
	}
	br = af
	cy = cx
ca:
	if ae <= 0 {
		goto cb
	}
	ag = ae
	fQ = fJ
	cB = cy
cc:
	if 13 <= ag {
		goto cd
	}
	i = ag
	cD = fQ
	j = cB
ce:
	if j&3 != 0 {
		bc = 9750304
		goto G
	}
	lm = base.I64_rem_s(j, int64(100))
	if lm != 0 {
		bc = 9750240
		goto G
	}
	ln = base.I64_rem_s(j, int64(400))
	if ln == 0 {
		goto cf
	}
	d1 = 9750304
cg:
	bc = d1
G:
	if 0 < br {
		goto ch
	}
	if i <= 0 {
		am = cD
		goto ci
	}
	d2 = base.I32_wrap_i64(i)
	kv = base.B2i32(i == 1)
	if i == 1 {
		goto cj
	}
	d3 = d2 - 1
ck:
	cE = j - base.I64_extend_i32_u(kv)
	if cE&3 == 0 {
		goto cl
	}
	d7 = 9750304
cm:
	fU = i - 1
	*(*int64)(unsafe.Add(a, uint32(x))) = fU
	lq = int64(*(*int32)(unsafe.Add(a, uint32(d7+d3<<2))))
	ah = br + lq
	*(*int64)(unsafe.Add(a, uint32(y))) = ah
	if ah <= 0 {
		goto cn
	}
	fY = ah
	cG = fU
co:
	G = cG
	bs = fY
	fZ = cG
	eb = 1
cp:
	ec = base.I32_wrap_i64(G)
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(bc+ec<<2))))
	if bs <= f0 {
		ak = G
		al = bs
		H = fZ
		S = eb
		goto c
	}
	f1 = G + 1
	*(*int64)(unsafe.Add(a, uint32(x))) = f1
	ai = bs - f0
	*(*int64)(unsafe.Add(a, uint32(y))) = ai
	ed = 1
	if ai <= 0 {
		cH = ai
		bv = f1
		goto q
	}
	if 11 < G {
		f6 = ai
		goto cq
	}
	bt = G
	bu = ai
	ca = bc + ec<<2 + 4
cr:
	f2 = int64(*(*int32)(unsafe.Add(a, uint32(ca))))
	if bu <= f2 {
		goto cs
	}
	f3 = bt + 2
	*(*int64)(unsafe.Add(a, uint32(x))) = f3
	aj = bu - f2
	*(*int64)(unsafe.Add(a, uint32(y))) = aj
	if aj <= 0 {
		cH = aj
		bv = f3
		goto q
	}
	f4 = bt + 1
	if f4 <= 11 {
		bt = f4
		bu = aj
		ca = ca + 4
		goto cr
	}
	f6 = aj
cq:
	f7 = 13
	ak = f7
	al = f6
	H = f7
	S = ed
c:
	if S != 0 {
		ae = ak
		af = al
		fJ = H
		cx = j
		goto b8
	}
	am = H
ci:
	if am <= 0 {
		goto ct
	}
	bw = am
	gb = j
cu:
	if 13 <= bw {
		goto cv
	}
cw:
	goto ao
b9:
	fK = 146097
	fL = base.I64_div_s(af, fK)
	fM = af - fL*fK
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fM
	fN = cx + fL*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = fN
	br = fM
	cy = fN
	goto ca
cb:
	cz = 12
	fO = base.I64_div_s(0-ae, cz)
	fP = cy + (fO ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP
	cA = ae + fO*cz + cz
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	ag = cA
	fQ = cA
	cB = fP
	goto cc
cd:
	fR = 12
	fS = base.I64_div_u_s(ag, fR)
	fT = cB + fS
	*(*int64)(unsafe.Add(a, uint32(l0))) = fT
	cC = ag - fS*fR
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	i = cC
	cD = cC
	j = fT
	goto ce
cf:
	d1 = 9750240
	goto cg
q:
	ak = bv
	al = cH
	H = bv
	S = ed
	goto c
cs:
	cH = bu
	bv = bt + 1
	goto q
cx:
	*(*int64)(unsafe.Add(a, uint32(y))) = F
	*(*int64)(unsafe.Add(a, uint32(x))) = fX + 1
	f5 = 0
	ak = f5
	al = F
	H = f5
	S = d8
	goto c
ch:
	G = i
	bs = br
	fZ = cD
	eb = 0
	goto cp
cj:
	d3 = 12
	goto ck
cl:
	d4 = 9750240
	lo = base.I64_rem_s(cE, int64(400))
	if lo == 0 {
		goto cy
	}
	d5 = 9750304
cz:
	lp = base.I64_rem_s(cE, int64(100))
	if lp != 0 {
		goto cA
	}
	d6 = d5
cB:
	d7 = d6
	goto cm
cy:
	d5 = d4
	goto cz
cA:
	d6 = d4
	goto cB
cn:
	d8 = 1
	if i == 1 {
		goto cC
	}
	fV = ah
	t = i - 2
	b8 = d2 - 2
cD:
	kw = base.B2i32(t == 0)
	if t == 0 {
		goto cE
	}
	d9 = b8
cF:
	cF = j - base.I64_extend_i32_u(kw)
	if cF&3 == 0 {
		goto cG
	}
cH:
	b9 = 9750304
H:
	lt = int64(*(*int32)(unsafe.Add(a, uint32(b9+d9<<2))))
	F = fV + lt
	if F <= 0 {
		goto cI
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = t
	*(*int64)(unsafe.Add(a, uint32(y))) = F
	fY = F
	cG = t
	goto co
cC:
	ak = 0
	al = ah
	H = 0
	S = d8
	goto c
cE:
	d9 = 12
	goto cF
cG:
	lr = base.I64_rem_s(cF, int64(400))
	ea = 9750240
	ls = base.I64_rem_s(cF, int64(100))
	if ls != 0 {
		b9 = ea
		goto H
	}
	if lr == 0 {
		b9 = ea
		goto H
	}
	goto cH
cI:
	fW = 1
	fX = t - fW
	if t+fW < 2 {
		goto cx
	}
	fV = F
	t = fX
	b8 = b8 - 1
	goto cD
ct:
	cI = 12
	f8 = base.I64_div_s(0-am, cI)
	f9 = j + (f8 ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	ga = am + f8*cI + cI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	bw = ga
	gb = f9
	goto cu
cv:
	gc = 12
	gd = base.I64_div_u_s(bw, gc)
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb + gd
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw - gd*gc
	goto cw
ak:
	gf = ge + 573372
	goto al
am:
	gq = 3
	goto an
ap:
	ee = 9367344
	if cM != 0 {
		cb = ee
		goto y
	}
	if cN == 0 {
		cb = ee
		goto y
	}
	goto aq
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if bx == 0 {
		goto cJ
	}
	if bd != 0 {
		cd = bd
		goto I
	}
	cc = 7
cK:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cc
	cd = cc
I:
	lE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(cd) + (lE - bx)
	goto x
cJ:
	if bd != 0 {
		cc = bd - 7
		goto cK
	}
	cd = 0
	goto I
as:
	if gv < 0 {
		cP = ao
		goto z
	}
	if base.I64_extend_i32_s(0-ef) < ao {
		cP = ao
		goto z
	}
	goto at
au:
	lF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gw = lF + cP
	goto av
aw:
	lH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	gx = -1
	cQ = 1000000
	gy = base.I64_div_u_s(ap^gx, cQ)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = lH + (gy ^ gx)
	gz = ap + gy*cQ + cQ
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gz
	by = gz
	goto ax
ay:
	lJ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	gC = -1
	cR = 60
	gD = base.I64_div_u_s(aq^gC, cR)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lJ + (gD ^ gC)
	gE = aq + gD*cR + cR
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gE
	ar = gE
	goto az
aA:
	gF = 60
	gG = base.I64_div_u_s(ar, gF)
	lK = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	gH = gG + lK
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gH
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ar - gG*gF
	as = gH
	goto aB
aC:
	gJ = -1
	cS = 60
	gK = base.I64_div_u_s(as^gJ, cS)
	gL = gI + (gK ^ gJ)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gL
	gM = as + gK*cS + cS
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gM
	bz = gM
	cT = gL
	goto aD
aE:
	gN = 60
	gO = base.I64_div_u_s(bz, gN)
	gP = cT + gO
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gP
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz - gO*gN
	at = gP
	goto aF
aG:
	lM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gQ = -1
	cU = 24
	gR = base.I64_div_u_s(at^gQ, cU)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lM + (gR ^ gQ)
	gS = at + gR*cU + cU
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gS
	bA = gS
	goto aH
aI:
	lO = *(*int64)(unsafe.Add(a, uint32(l0)))
	cV = 12
	gV = base.I64_div_s(0-bB, cV)
	*(*int64)(unsafe.Add(a, uint32(l0))) = lO + (gV ^ -1)
	gW = bB + gV*cV + cV
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	au = gW
	goto aJ
aK:
	gX = 12
	gY = base.I64_div_u_s(au, gX)
	lP = *(*int64)(unsafe.Add(a, uint32(l0)))
	gZ = gY + lP
	*(*int64)(unsafe.Add(a, uint32(l0))) = gZ
	g0 = au - gY*gX
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	bC = g0
	cW = gZ
	goto aL
aM:
	av = bC
	aw = g1
	g2 = bC
	cX = cW
cL:
	if uint64(aw-146097) <= 18446744073709259422 {
		goto cM
	}
	bD = aw
	cY = cX
cN:
	if av <= 0 {
		goto cO
	}
	ax = av
	g9 = g2
	c1 = cY
cP:
	if 13 <= ax {
		goto cQ
	}
	k = ax
	c3 = g9
	l = c1
cR:
	if l&3 != 0 {
		be = 9750304
		goto J
	}
	lR = base.I64_rem_s(l, int64(100))
	if lR != 0 {
		be = 9750240
		goto J
	}
	lS = base.I64_rem_s(l, int64(400))
	if lS == 0 {
		goto cS
	}
	eg = 9750304
cT:
	be = eg
J:
	if 0 < bD {
		goto cU
	}
	if k <= 0 {
		aD = c3
		goto cV
	}
	eh = base.I32_wrap_i64(k)
	kz = base.B2i32(k == 1)
	if k == 1 {
		goto cW
	}
	ei = eh - 1
cX:
	c4 = l - base.I64_extend_i32_u(kz)
	if c4&3 == 0 {
		goto cY
	}
	em = 9750304
cZ:
	hd = k - 1
	*(*int64)(unsafe.Add(a, uint32(z))) = hd
	lV = int64(*(*int32)(unsafe.Add(a, uint32(em+ei<<2))))
	ay = bD + lV
	*(*int64)(unsafe.Add(a, uint32(A))) = ay
	if ay <= 0 {
		goto c0
	}
	hh = ay
	c6 = hd
c1:
	J = c6
	bE = hh
	hi = c6
	eq = 1
c2:
	er = base.I32_wrap_i64(J)
	hj = int64(*(*int32)(unsafe.Add(a, uint32(be+er<<2))))
	if bE <= hj {
		aB = J
		aC = bE
		K = hi
		T = eq
		goto d
	}
	hk = J + 1
	*(*int64)(unsafe.Add(a, uint32(z))) = hk
	az = bE - hj
	*(*int64)(unsafe.Add(a, uint32(A))) = az
	es = 1
	if az <= 0 {
		c7 = az
		bH = hk
		goto r
	}
	if 11 < J {
		hp = az
		goto c3
	}
	bF = J
	bG = az
	ch = be + er<<2 + 4
c4:
	hl = int64(*(*int32)(unsafe.Add(a, uint32(ch))))
	if bG <= hl {
		goto c5
	}
	hm = bF + 2
	*(*int64)(unsafe.Add(a, uint32(z))) = hm
	aA = bG - hl
	*(*int64)(unsafe.Add(a, uint32(A))) = aA
	if aA <= 0 {
		c7 = aA
		bH = hm
		goto r
	}
	hn = bF + 1
	if hn <= 11 {
		bF = hn
		bG = aA
		ch = ch + 4
		goto c4
	}
	hp = aA
c3:
	hq = 13
	aB = hq
	aC = hp
	K = hq
	T = es
d:
	if T != 0 {
		av = aB
		aw = aC
		g2 = K
		cX = l
		goto cL
	}
	aD = K
cV:
	if aD <= 0 {
		goto c6
	}
	bI = aD
	hu = l
c7:
	if 13 <= bI {
		goto c8
	}
c9:
	goto aR
cM:
	g3 = 146097
	g4 = base.I64_div_s(aw, g3)
	g5 = aw - g4*g3
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g5
	g6 = cX + g4*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = g6
	bD = g5
	cY = g6
	goto cN
cO:
	cZ = 12
	g7 = base.I64_div_s(0-av, cZ)
	g8 = cY + (g7 ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	c0 = av + g7*cZ + cZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	ax = c0
	g9 = c0
	c1 = g8
	goto cP
cQ:
	ha = 12
	hb = base.I64_div_u_s(ax, ha)
	hc = c1 + hb
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	c2 = ax - hb*ha
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	k = c2
	c3 = c2
	l = hc
	goto cR
cS:
	eg = 9750240
	goto cT
r:
	aB = bH
	aC = c7
	K = bH
	T = es
	goto d
c5:
	c7 = bG
	bH = bF + 1
	goto r
da:
	*(*int64)(unsafe.Add(a, uint32(A))) = I
	*(*int64)(unsafe.Add(a, uint32(z))) = hg + 1
	ho = 0
	aB = ho
	aC = I
	K = ho
	T = en
	goto d
cU:
	J = k
	bE = bD
	hi = c3
	eq = 0
	goto c2
cW:
	ei = 12
	goto cX
cY:
	ej = 9750240
	lT = base.I64_rem_s(c4, int64(400))
	if lT == 0 {
		goto db
	}
	ek = 9750304
dc:
	lU = base.I64_rem_s(c4, int64(100))
	if lU != 0 {
		goto dd
	}
	el = ek
de:
	em = el
	goto cZ
db:
	ek = ej
	goto dc
dd:
	el = ej
	goto de
c0:
	en = 1
	if k == 1 {
		goto df
	}
	he = ay
	u = k - 2
	cf = eh - 2
dg:
	kA = base.B2i32(u == 0)
	if u == 0 {
		goto dh
	}
	eo = cf
di:
	c5 = l - base.I64_extend_i32_u(kA)
	if c5&3 == 0 {
		goto dj
	}
dk:
	cg = 9750304
K:
	lY = int64(*(*int32)(unsafe.Add(a, uint32(cg+eo<<2))))
	I = he + lY
	if I <= 0 {
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = u
	*(*int64)(unsafe.Add(a, uint32(A))) = I
	hh = I
	c6 = u
	goto c1
df:
	aB = 0
	aC = ay
	K = 0
	T = en
	goto d
dh:
	eo = 12
	goto di
dj:
	lW = base.I64_rem_s(c5, int64(400))
	ep = 9750240
	lX = base.I64_rem_s(c5, int64(100))
	if lX != 0 {
		cg = ep
		goto K
	}
	if lW == 0 {
		cg = ep
		goto K
	}
	goto dk
dl:
	hf = 1
	hg = u - hf
	if u+hf < 2 {
		goto da
	}
	he = I
	u = hg
	cf = cf - 1
	goto dg
c6:
	c8 = 12
	hr = base.I64_div_s(0-aD, c8)
	hs = l + (hr ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = hs
	ht = aD + hr*c8 + c8
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	bI = ht
	hu = hs
	goto c7
c8:
	hv = 12
	hw = base.I64_div_u_s(bI, hv)
	*(*int64)(unsafe.Add(a, uint32(l0))) = hu + hw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI - hw*hv
	goto c9
aN:
	hy = hx + 573372
	goto aO
aP:
	hI = 3
	goto aQ
aS:
	l8 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	l9 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l8 + l9
	ma = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	mb = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ma + mb
	mc = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	md = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mc + md
	me = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	mf = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = me + mf
	mg = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	mh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mg + mh
	mi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	mj = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mi + mj
	mk = *(*int64)(unsafe.Add(a, uint32(l0)))
	ml = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mk + ml
	goto aT
aV:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	mm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mm + 1
	goto B
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto B
aW:
	mn = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	hK = -1
	db = 1000000
	hL = base.I64_div_u_s(aF^hK, db)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = mn + (hL ^ hK)
	hM = aF + hL*db + db
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hM
	bJ = hM
	goto aX
aY:
	mp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	hP = -1
	dc = 60
	hQ = base.I64_div_u_s(aG^hP, dc)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mp + (hQ ^ hP)
	hR = aG + hQ*dc + dc
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hR
	aH = hR
	goto aZ
a0:
	hS = 60
	hT = base.I64_div_u_s(aH, hS)
	mq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	hU = hT + mq
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hU
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aH - hT*hS
	aI = hU
	goto a1
a2:
	hW = -1
	dd = 60
	hX = base.I64_div_u_s(aI^hW, dd)
	hY = hV + (hX ^ hW)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hY
	hZ = aI + hX*dd + dd
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hZ
	bK = hZ
	de = hY
	goto a3
a4:
	h0 = 60
	h1 = base.I64_div_u_s(bK, h0)
	h2 = de + h1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK - h1*h0
	aJ = h2
	goto a5
a6:
	ms = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	h3 = -1
	df = 24
	h4 = base.I64_div_u_s(aJ^h3, df)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ms + (h4 ^ h3)
	h5 = aJ + h4*df + df
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h5
	bL = h5
	goto a7
a8:
	mu = *(*int64)(unsafe.Add(a, uint32(l0)))
	dg = 12
	h8 = base.I64_div_s(0-bM, dg)
	*(*int64)(unsafe.Add(a, uint32(l0))) = mu + (h8 ^ -1)
	h9 = bM + h8*dg + dg
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h9
	aK = h9
	goto a9
ba:
	ia = 12
	ib = base.I64_div_u_s(aK, ia)
	mv = *(*int64)(unsafe.Add(a, uint32(l0)))
	ic = ib + mv
	*(*int64)(unsafe.Add(a, uint32(l0))) = ic
	id = aK - ib*ia
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = id
	bN = id
	dh = ic
	goto bb
bc:
	aL = bN
	aM = ie
	ig = bN
	di = dh
dm:
	if uint64(aM-146097) <= 18446744073709259422 {
		goto dn
	}
	bO = aM
	dj = di
do:
	if aL <= 0 {
		goto dp
	}
	aN = aL
	in = ig
	dm = dj
dq:
	if 13 <= aN {
		goto dr
	}
	n = aN
	do = in
	o = dm
ds:
	if o&3 != 0 {
		bf = 9750304
		goto L
	}
	mx = base.I64_rem_s(o, int64(100))
	if mx != 0 {
		bf = 9750240
		goto L
	}
	my = base.I64_rem_s(o, int64(400))
	if my == 0 {
		goto dt
	}
	et = 9750304
du:
	bf = et
L:
	if 0 < bO {
		goto dv
	}
	if n <= 0 {
		aT = do
		goto dw
	}
	eu = base.I32_wrap_i64(n)
	kD = base.B2i32(n == 1)
	if n == 1 {
		goto dx
	}
	ev = eu - 1
dy:
	dp = o - base.I64_extend_i32_u(kD)
	if dp&3 == 0 {
		goto dz
	}
	ez = 9750304
dA:
	ir = n - 1
	*(*int64)(unsafe.Add(a, uint32(B))) = ir
	mB = int64(*(*int32)(unsafe.Add(a, uint32(ez+ev<<2))))
	aO = bO + mB
	*(*int64)(unsafe.Add(a, uint32(C))) = aO
	if aO <= 0 {
		goto dB
	}
	iv = aO
	dr = ir
dC:
	N = dr
	bP = iv
	iw = dr
	eD = 1
dD:
	eE = base.I32_wrap_i64(N)
	ix = int64(*(*int32)(unsafe.Add(a, uint32(bf+eE<<2))))
	if bP <= ix {
		aR = N
		aS = bP
		O = iw
		U = eD
		goto e
	}
	iy = N + 1
	*(*int64)(unsafe.Add(a, uint32(B))) = iy
	aP = bP - ix
	*(*int64)(unsafe.Add(a, uint32(C))) = aP
	eF = 1
	if aP <= 0 {
		ds = aP
		bS = iy
		goto s
	}
	if 11 < N {
		iD = aP
		goto dE
	}
	bQ = N
	bR = aP
	ck = bf + eE<<2 + 4
dF:
	iz = int64(*(*int32)(unsafe.Add(a, uint32(ck))))
	if bR <= iz {
		goto dG
	}
	iA = bQ + 2
	*(*int64)(unsafe.Add(a, uint32(B))) = iA
	aQ = bR - iz
	*(*int64)(unsafe.Add(a, uint32(C))) = aQ
	if aQ <= 0 {
		ds = aQ
		bS = iA
		goto s
	}
	iB = bQ + 1
	if iB <= 11 {
		bQ = iB
		bR = aQ
		ck = ck + 4
		goto dF
	}
	iD = aQ
dE:
	iE = 13
	aR = iE
	aS = iD
	O = iE
	U = eF
e:
	if U != 0 {
		aL = aR
		aM = aS
		ig = O
		di = o
		goto dm
	}
	aT = O
dw:
	if aT <= 0 {
		goto dH
	}
	bT = aT
	iI = o
dI:
	if 13 <= bT {
		goto dJ
	}
dK:
	goto bh
dn:
	ih = 146097
	ii = base.I64_div_s(aM, ih)
	ij = aM - ii*ih
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ij
	ik = di + ii*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = ik
	bO = ij
	dj = ik
	goto do
dp:
	dk = 12
	il = base.I64_div_s(0-aL, dk)
	im = dj + (il ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = im
	dl = aL + il*dk + dk
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	aN = dl
	in = dl
	dm = im
	goto dq
dr:
	io = 12
	ip = base.I64_div_u_s(aN, io)
	iq = dm + ip
	*(*int64)(unsafe.Add(a, uint32(l0))) = iq
	dn = aN - ip*io
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	n = dn
	do = dn
	o = iq
	goto ds
dt:
	et = 9750240
	goto du
s:
	aR = bS
	aS = ds
	O = bS
	U = eF
	goto e
dG:
	ds = bR
	bS = bQ + 1
	goto s
dL:
	*(*int64)(unsafe.Add(a, uint32(C))) = L
	*(*int64)(unsafe.Add(a, uint32(B))) = iu + 1
	iC = 0
	aR = iC
	aS = L
	O = iC
	U = eA
	goto e
dv:
	N = n
	bP = bO
	iw = do
	eD = 0
	goto dD
dx:
	ev = 12
	goto dy
dz:
	ew = 9750240
	mz = base.I64_rem_s(dp, int64(400))
	if mz == 0 {
		goto dM
	}
	ex = 9750304
dN:
	mA = base.I64_rem_s(dp, int64(100))
	if mA != 0 {
		goto dO
	}
	ey = ex
dP:
	ez = ey
	goto dA
dM:
	ex = ew
	goto dN
dO:
	ey = ew
	goto dP
dB:
	eA = 1
	if n == 1 {
		goto dQ
	}
	is = aO
	v = n - 2
	ci = eu - 2
dR:
	kE = base.B2i32(v == 0)
	if v == 0 {
		goto dS
	}
	eB = ci
dT:
	dq = o - base.I64_extend_i32_u(kE)
	if dq&3 == 0 {
		goto dU
	}
dV:
	cj = 9750304
M:
	mE = int64(*(*int32)(unsafe.Add(a, uint32(cj+eB<<2))))
	L = is + mE
	if L <= 0 {
		goto dW
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = v
	*(*int64)(unsafe.Add(a, uint32(C))) = L
	iv = L
	dr = v
	goto dC
dQ:
	aR = 0
	aS = aO
	O = 0
	U = eA
	goto e
dS:
	eB = 12
	goto dT
dU:
	mC = base.I64_rem_s(dq, int64(400))
	eC = 9750240
	mD = base.I64_rem_s(dq, int64(100))
	if mD != 0 {
		cj = eC
		goto M
	}
	if mC == 0 {
		cj = eC
		goto M
	}
	goto dV
dW:
	it = 1
	iu = v - it
	if v+it < 2 {
		goto dL
	}
	is = L
	v = iu
	ci = ci - 1
	goto dR
dH:
	dt = 12
	iF = base.I64_div_s(0-aT, dt)
	iG = o + (iF ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	iH = aT + iF*dt + dt
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iH
	bT = iH
	iI = iG
	goto dI
dJ:
	iJ = 12
	iK = base.I64_div_u_s(bT, iJ)
	*(*int64)(unsafe.Add(a, uint32(l0))) = iI + iK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT - iK*iJ
	goto dK
bd:
	iM = iL + 573372
	goto be
bf:
	iW = 3
	goto bg
bi:
	eG = 9367344
	if dy != 0 {
		cl = eG
		goto E
	}
	if dz == 0 {
		cl = eG
		goto E
	}
	goto bj
bk:
	if aV == 0 {
		goto dX
	}
	if s == 6 {
		goto dY
	}
	if 5 < aV+s {
		goto dZ
	}
	i3 = d
d0:
	f = i3
	goto a
dX:
	if 6 < uint64(s) {
		f = d
		goto a
	}
	switch base.I32_wrap_i64(s) - 1 {
	case 0, 1, 2, 3, 4:
		f = d
		goto a
	case 5:
		goto d1
	default:
	}
	f = d - 2
	goto a
d1:
	f = d - 1
	goto a
dY:
	f = d + 1
	goto a
dZ:
	i3 = d + 2
	goto d0
bl:
	if 6 < uint64(s) {
		f = d
		goto a
	}
	switch base.I32_wrap_i64(s) - 1 {
	case 0, 1, 2, 3, 4:
		f = d
		goto a
	case 5:
		goto d2
	default:
	}
	f = d + 1
	goto a
d2:
	f = d + 2
	goto a
bm:
	f = d - 1
	goto a
bn:
	i4 = d - 2
	goto bo
bp:
	mQ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	i5 = -1
	dB = 1000000
	i6 = base.I64_div_u_s(aW^i5, dB)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = mQ + (i6 ^ i5)
	i7 = aW + i6*dB + dB
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i7
	bU = i7
	goto bq
br:
	mS = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ja = -1
	dC = 60
	jb = base.I64_div_u_s(aX^ja, dC)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mS + (jb ^ ja)
	jc = aX + jb*dC + dC
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jc
	aY = jc
	goto bs
bt:
	jd = 60
	je = base.I64_div_u_s(aY, jd)
	mT = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	jf = je + mT
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jf
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aY - je*jd
	aZ = jf
	goto bu
bv:
	jh = -1
	dD = 60
	ji = base.I64_div_u_s(aZ^jh, dD)
	jj = jg + (ji ^ jh)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jj
	jk = aZ + ji*dD + dD
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jk
	bV = jk
	dE = jj
	goto bw
bx:
	jl = 60
	jm = base.I64_div_u_s(bV, jl)
	jn = dE + jm
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jn
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV - jm*jl
	a0 = jn
	goto by
bz:
	mV = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	jo = -1
	dF = 24
	jp = base.I64_div_u_s(a0^jo, dF)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mV + (jp ^ jo)
	jq = a0 + jp*dF + dF
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jq
	bW = jq
	goto bA
bB:
	mX = *(*int64)(unsafe.Add(a, uint32(l0)))
	dG = 12
	jt = base.I64_div_s(0-bX, dG)
	*(*int64)(unsafe.Add(a, uint32(l0))) = mX + (jt ^ -1)
	ju = bX + jt*dG + dG
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ju
	a1 = ju
	goto bC
bD:
	jv = 12
	jw = base.I64_div_u_s(a1, jv)
	mY = *(*int64)(unsafe.Add(a, uint32(l0)))
	jx = jw + mY
	*(*int64)(unsafe.Add(a, uint32(l0))) = jx
	jy = a1 - jw*jv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jy
	bY = jy
	dH = jx
	goto bE
bF:
	a2 = bY
	a3 = jz
	jA = bY
	dI = dH
d3:
	if uint64(a3-146097) <= 18446744073709259422 {
		goto d4
	}
	bZ = a3
	dJ = dI
d5:
	if a2 <= 0 {
		goto d6
	}
	a4 = a2
	jH = jA
	dM = dJ
d7:
	if 13 <= a4 {
		goto d8
	}
	p = a4
	dO = jH
	q = dM
d9:
	if q&3 != 0 {
		bg = 9750304
		goto N
	}
	m0 = base.I64_rem_s(q, int64(100))
	if m0 != 0 {
		bg = 9750240
		goto N
	}
	m1 = base.I64_rem_s(q, int64(400))
	if m1 == 0 {
		goto ea
	}
	eH = 9750304
eb:
	bg = eH
N:
	if 0 < bZ {
		goto ec
	}
	if p <= 0 {
		ba = dO
		goto ed
	}
	eI = base.I32_wrap_i64(p)
	kI = base.B2i32(p == 1)
	if p == 1 {
		goto ee
	}
	eJ = eI - 1
ef:
	dP = q - base.I64_extend_i32_u(kI)
	if dP&3 == 0 {
		goto eg
	}
	eN = 9750304
eh:
	jL = p - 1
	*(*int64)(unsafe.Add(a, uint32(D))) = jL
	m4 = int64(*(*int32)(unsafe.Add(a, uint32(eN+eJ<<2))))
	a5 = bZ + m4
	*(*int64)(unsafe.Add(a, uint32(E))) = a5
	if a5 <= 0 {
		goto ei
	}
	jP = a5
	dR = jL
ej:
	Q = dR
	b0 = jP
	jQ = dR
	eR = 1
ek:
	eS = base.I32_wrap_i64(Q)
	jR = int64(*(*int32)(unsafe.Add(a, uint32(bg+eS<<2))))
	if b0 <= jR {
		a8 = Q
		a9 = b0
		R = jQ
		V = eR
		goto f
	}
	jS = Q + 1
	*(*int64)(unsafe.Add(a, uint32(D))) = jS
	a6 = b0 - jR
	*(*int64)(unsafe.Add(a, uint32(E))) = a6
	eT = 1
	if a6 <= 0 {
		dS = a6
		b3 = jS
		goto t
	}
	if 11 < Q {
		jX = a6
		goto el
	}
	b1 = Q
	b2 = a6
	co = bg + eS<<2 + 4
em:
	jT = int64(*(*int32)(unsafe.Add(a, uint32(co))))
	if b2 <= jT {
		goto en
	}
	jU = b1 + 2
	*(*int64)(unsafe.Add(a, uint32(D))) = jU
	a7 = b2 - jT
	*(*int64)(unsafe.Add(a, uint32(E))) = a7
	if a7 <= 0 {
		dS = a7
		b3 = jU
		goto t
	}
	jV = b1 + 1
	if jV <= 11 {
		b1 = jV
		b2 = a7
		co = co + 4
		goto em
	}
	jX = a7
el:
	jY = 13
	a8 = jY
	a9 = jX
	R = jY
	V = eT
f:
	if V != 0 {
		a2 = a8
		a3 = a9
		jA = R
		dI = q
		goto d3
	}
	ba = R
ed:
	if ba <= 0 {
		goto eo
	}
	b4 = ba
	j2 = q
ep:
	if 13 <= b4 {
		goto eq
	}
er:
	goto bK
d4:
	jB = 146097
	jC = base.I64_div_s(a3, jB)
	jD = a3 - jC*jB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jD
	jE = dI + jC*400
	*(*int64)(unsafe.Add(a, uint32(l0))) = jE
	bZ = jD
	dJ = jE
	goto d5
d6:
	dK = 12
	jF = base.I64_div_s(0-a2, dK)
	jG = dJ + (jF ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	dL = a2 + jF*dK + dK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	a4 = dL
	jH = dL
	dM = jG
	goto d7
d8:
	jI = 12
	jJ = base.I64_div_u_s(a4, jI)
	jK = dM + jJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = jK
	dN = a4 - jJ*jI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	p = dN
	dO = dN
	q = jK
	goto d9
ea:
	eH = 9750240
	goto eb
t:
	a8 = b3
	a9 = dS
	R = b3
	V = eT
	goto f
en:
	dS = b2
	b3 = b1 + 1
	goto t
es:
	*(*int64)(unsafe.Add(a, uint32(E))) = P
	*(*int64)(unsafe.Add(a, uint32(D))) = jO + 1
	jW = 0
	a8 = jW
	a9 = P
	R = jW
	V = eO
	goto f
ec:
	Q = p
	b0 = bZ
	jQ = dO
	eR = 0
	goto ek
ee:
	eJ = 12
	goto ef
eg:
	eK = 9750240
	m2 = base.I64_rem_s(dP, int64(400))
	if m2 == 0 {
		goto et
	}
	eL = 9750304
eu:
	m3 = base.I64_rem_s(dP, int64(100))
	if m3 != 0 {
		goto ev
	}
	eM = eL
ew:
	eN = eM
	goto eh
et:
	eL = eK
	goto eu
ev:
	eM = eK
	goto ew
ei:
	eO = 1
	if p == 1 {
		goto ex
	}
	jM = a5
	w = p - 2
	cm = eI - 2
ey:
	kJ = base.B2i32(w == 0)
	if w == 0 {
		goto ez
	}
	eP = cm
eA:
	dQ = q - base.I64_extend_i32_u(kJ)
	if dQ&3 == 0 {
		goto eB
	}
eC:
	cn = 9750304
O:
	m7 = int64(*(*int32)(unsafe.Add(a, uint32(cn+eP<<2))))
	P = jM + m7
	if P <= 0 {
		goto eD
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = w
	*(*int64)(unsafe.Add(a, uint32(E))) = P
	jP = P
	dR = w
	goto ej
ex:
	a8 = 0
	a9 = a5
	R = 0
	V = eO
	goto f
ez:
	eP = 12
	goto eA
eB:
	m5 = base.I64_rem_s(dQ, int64(400))
	eQ = 9750240
	m6 = base.I64_rem_s(dQ, int64(100))
	if m6 != 0 {
		cn = eQ
		goto O
	}
	if m5 == 0 {
		cn = eQ
		goto O
	}
	goto eC
eD:
	jN = 1
	jO = w - jN
	if w+jN < 2 {
		goto es
	}
	jM = P
	w = jO
	cm = cm - 1
	goto ey
eo:
	dT = 12
	jZ = base.I64_div_s(0-ba, dT)
	j0 = q + (jZ ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = j0
	j1 = ba + jZ*dT + dT
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j1
	b4 = j1
	j2 = j0
	goto ep
eq:
	j3 = 12
	j4 = base.I64_div_u_s(b4, j3)
	*(*int64)(unsafe.Add(a, uint32(l0))) = j2 + j4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4 - j4*j3
	goto er
bG:
	j6 = j5 + 573372
	goto bH
bI:
	kg = 3
	goto bJ
bL:
	kj = -3
	goto bM
bN:
	kk = b5 - 399
	goto bO
bR:
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = kO
	goto bS
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b6 + base.I64_extend_i32_s(kM*-3600-kN)
	goto l
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b6 + base.I64_extend_i32_s(0-kL)
	goto l
bT:
	kQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = kQ
	goto bU
bV:
	kR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	*(*int32)(unsafe.Add(a, uint32(eW))) = kR
	goto bW
bX:
	kT = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = kT
	goto bY
o:
	if 0 < c {
		h = r
		e = c
		goto b
	}
	if e1 == 0 {
		h = r
		e = c
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k1 != 0 {
		h = r
		e = c
		goto b
	}
	nu = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	e5 = b + 12
	k2 = m.G0
	bl = k2 - 16
	m.G0 = bl
	if g == 0 {
		goto u
	}
	e6 = Fn314(m, g, nu-base.I64_extend_i32_s(c)+7200, bl+8)
	a = m.M
	if e6 == 0 {
		goto u
	}
	if e5 != 0 {
		goto eE
	}
eF:
	if b == 0 {
		goto u
	}
	nv = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = nv
u:
	m.G0 = bl + 16
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X == k4 {
		h = r
		e = c
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k5 = base.B2i32(d0-base.I64_extend_i32_s(X) < b7)
	if d0-base.I64_extend_i32_s(X) < b7 {
		goto eG
	}
	ko = b7
eH:
	if d0-base.I64_extend_i32_s(X) < b7 {
		goto eI
	}
	e7 = X
eJ:
	h = ko
	e = e7
	goto b
bZ:
	kY = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = kY
	goto b0
b1:
	kn = nt
	goto b2
b3:
	e4 = W
	goto b4
eE:
	k3 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = k3
	goto eF
eG:
	ko = r
	goto eH
eI:
	e7 = c
	goto eJ
b5:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kq = kp - base.I64_extend_i32_s(e)
	if h+base.I64_extend_i32_s(e8-e) <= kq {
		goto eK
	}
	e9 = e
eL:
	if kq < h {
		goto eM
	}
	fa = e
eN:
	fb = fa
	goto b6
eK:
	e9 = e8
	goto eL
eM:
	fa = e9
	goto eN
b7:
	return
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a0, b, a1, n, C, V, a2, a3, a4, W, a5, X, a6, Y, Z, t int32
	var a7, a8, aa, D, g, ab, a9, ba, E, bb, F, ac, bc, bd, ad, be int32
	var bf, bg, G, ae, bh, f, o, bi, bj, bk, af, bl, ag, bm, ah, ai int32
	var u, bn, bo, aj, H, v, e, I, ak, bp, bq, br, bs, al, am, an int32
	var J, j, bt, bu, bv, ao, bw, ap, bx, by, bz, bA, bB, aq, bC, ar int32
	var bD, bE, k, bF, bG, bH, as, bI, at, bJ, bK, bL, bM, au, bN, av int32
	var bO, bP, bQ, bR, bS, bT, bU, aw, bV, bW, bX, w, bY, bZ, ax, b0 int32
	var ay, b1, b2, p, b3, b4, az, b5, x, b6, b7, aA, b8, aB, b9, ca int32
	var d, K, cb, cc, cd, ce, aC, L, cf, cg, ch, ci, aD, cj, y, ck int32
	var cl, aE, cm, aF, cn, co, aG, aH, aI, aJ, cp, cq, aK, aL, N, aM int32
	var cr, O, aN, cs, ct, cu, cv, cw, z, cx, cy, cz, aO, cA, A, cB int32
	var cC, aP, cD, aQ, cE, cF, cG, cH, cI, cJ, l, cK, cL, aR, cM, B int32
	var cN, cO, aS, cP, aT, cQ, cR, aU, cS, cT, cU, cV, P, Q, cW, cX int32
	var aV, R, S, T, cY, cZ, aW, c0, i, q, c1, U, aX, c2, c3, h int32
	var r, s, c4, c5, c6, aY, c7, aZ, c8, c9, c int32
	_ = cW
	a0 = m.G0
	b = a0 - 4128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a1 == 7 {
		goto w
	}
	e = l0
	I = l2
	ak = l3
x:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bp == 8 {
		goto y
	}
	al = 0
z:
	if al == 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am-4))))
	J = *(*int32)(unsafe.Add(a, uint32(am-8)))
	if l1 != 0 {
		goto i
	}
	if an&1 != 0 {
		goto i
	}
	j = 0
	Fn8929(m, j, 2, 8410343, j)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bu != 6 {
		c = j
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bv == 0 {
		c = j
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bw - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		c = j
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	c = j
a:
	m.G0 = b + 4128
	return c
A:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bR == 8 {
		goto B
	}
	aw = 0
C:
	if aw != 0 {
		goto D
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bX - 6 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
	w = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bY != 6 {
		c = w
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bZ == 0 {
		c = w
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		c = w
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	c = w
	goto a
i:
	if l1 == 0 {
		goto j
	}
	if an&1 == 0 {
		goto j
	}
	k = 0
	Fn8929(m, k, 2, 8408390, k)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bG != 6 {
		c = k
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bH == 0 {
		c = k
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bI - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		c = k
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	c = k
	goto a
G:
	Fn11882(m, 9238515, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bA != 6 {
		c = f
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bB == 0 {
		c = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bC - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		c = f
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	c = f
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 1
	V = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a2&4 != 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(a6|C)<<2)))
	if Y == -1 {
		D = V
		goto d
	}
	Z = Y
I:
	t = Z + X
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if a7 != C {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if a8 != 0 {
		goto k
	}
	g = t
l:
	if g == 0 {
		goto J
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ba == 6 {
		G = g
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	ac = b + 16
	if F&65280 != 0 {
		goto K
	}
	ad = F
L:
	if ad&255 == 6 {
		G = ac
		goto e
	}
	be = Fn11649(m, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be != 0 {
		G = ac
		goto e
	}
	Fn11805(m, b+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	c = 0
	goto a
d:
	g = D
	goto l
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(C) < uint32(a3) {
		goto M
	}
N:
	g = 0
	goto l
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = a4 + 16
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if a5 != 0 {
		D = W
		goto d
	}
	goto N
O:
	D = V
	goto d
k:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aa != -1 {
		Z = aa
		goto I
	}
	goto O
J:
	ab = 0
	Fn11882(m, 9238515, ab)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		c = ab
		goto a
	}
b:
	return 0
e:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bi&4 != 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+(bm|f)<<2)))
	if ah == -1 {
		H = f
		goto f
	}
	ai = ah
Q:
	u = ai + ag
	bn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bn != f {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bo != 0 {
		goto m
	}
	v = u
n:
	if v == 0 {
		goto G
	}
	e = v
	I = ae + 16
	ak = bh
	goto x
K:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	ad = bd
	goto L
f:
	v = H
	goto n
P:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(f) < uint32(bj) {
		goto R
	}
S:
	v = 0
	goto n
R:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	af = bk + 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if bl != 0 {
		H = af
		goto f
	}
	goto S
T:
	H = f
	goto f
m:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aj != -1 {
		ai = aj
		goto Q
	}
	goto T
y:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	al = base.B2i32(br == bs)
	goto z
j:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bL != 6 {
		goto g
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bM == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bN - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bQ + 1
	c = J
	goto a
c:
	if s != 0 {
		goto U
	}
o:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c5 != 6 {
		c = h
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if c6 == 0 {
		c = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		c = h
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	c = h
	goto a
p:
	Fn446(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	U = 0
	if l1 == U {
		h = U
		r = i
		s = q
		goto c
	}
	if i == 0 {
		h = U
		r = i
		s = q
		goto c
	}
	aX = Fn16902(m, i)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	if aX != 0 {
		h = aX
		r = i
		s = q
		goto c
	}
	Fn446(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	h = 0
	r = i
	s = q
	goto c
B:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = base.B2i32(bT == bU)
	goto C
D:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV-8)))
	i = bW
	q = 0
	goto p
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 8 <= uint32(K) {
		goto V
	}
W:
	if l1 != 0 {
		aG = 0
		goto q
	}
	cd = Fn14356(m, d+16, K)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	l = cd
X:
	if l == 0 {
		goto Y
	}
	if I == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	cU = Fn557(m, l, 304, b+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	P = l
	Q = cU
r:
	cW = Fn14297(m, P)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	aV = 0
	R = Q
	S = aV
	T = aV
aa:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cY&64 != 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto s
	}
	Fn9443(m, d)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
s:
	if R != 0 {
		h = R
		r = S
		s = T
		goto c
	}
	i = S
	q = T
	goto p
F:
	az = Fn11650(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if az != 0 {
		d = az
		goto h
	}
	x = 0
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if b6 != 6 {
		c = x
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if b7 == 0 {
		c = x
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		c = x
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	c = x
	goto a
E:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if b3&64 != 0 {
		d = p
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b4 + 1
	d = p
	goto h
ab:
	cI = Fn14348(m, b+32, 8623239)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	l = cI
	goto X
q:
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	if aH != 0 {
		goto ac
	}
ad:
	N = 0
	aM = Fn520(m, d, l4, N, N)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	if aM != 0 {
		R = N
		S = aM
		T = 1
		goto aa
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	if O != 0 {
		goto ae
	}
af:
	if aG != 0 {
		goto ag
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = Fn14356(m, d+16, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	z = cv
ah:
	if z == 0 {
		goto ai
	}
	cG = Fn556(m, z)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	P = z
	Q = cG
	goto r
aj:
	aC = 1
	L = 0
	cf = Fn447(m, d+16, K, b+32, l4, aC, L, L, L)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	if cf == 0 {
		goto ak
	}
	if l1 == 0 {
		goto ab
	}
	aG = aC
	goto q
V:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(d+19)))
	if cb^1701603686|(cc^791624293) == 0 {
		goto aj
	}
	goto W
ak:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ch&64 != 0 {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = ci - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto t
	}
	Fn9443(m, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
t:
	y = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ck != 6 {
		c = y
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cl == 0 {
		c = y
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cm - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		c = y
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	c = y
	goto a
ac:
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if aI == 0 {
		goto al
	}
	aK = aI
	aL = aH
am:
	base.MemoryCopy(m, aK, aL, int32(72))
	goto ad
al:
	aJ = Fn9519(m, 1, 72)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = aJ
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	aK = aJ
	aL = cq
	goto am
ae:
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	if aN == 0 {
		goto an
	}
	base.MemoryCopy(m, O, aN, int32(72))
ao:
	goto af
an:
	*(*int64)(unsafe.Add(a, uint32(O)+64)) = 0
	goto ao
ag:
	cs = Fn14348(m, b+32, 8623239)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	z = cs
	goto ah
ai:
	Fn446(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cy&64 != 0 {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = cz - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto u
	}
	Fn9443(m, d)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
u:
	A = 0
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cB != 6 {
		c = A
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cC == 0 {
		c = A
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cD - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		c = A
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	c = A
	goto a
Y:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cK&64 != 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto v
	}
	Fn9443(m, d)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
v:
	B = 0
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cN != 6 {
		c = B
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cO == 0 {
		c = B
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cP - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		c = B
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	c = B
	goto a
Z:
	aU = 0
	cS = Fn557(m, l, aU, aU)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	P = l
	Q = cS
	goto r
U:
	Fn17095(m, r)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	goto o
	goto o
}
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, z, bh, bi, bj, bk, ak, bl, bm, al, bn, bo, A, bp, bq, br int32
	var B, bs, L, bt, bu, am, bv, bw, an, bx, by, ao, bz, C, e, bA int32
	var bB, ap, aq, ar, D, as, h, i, bC, E, F, bD, bE, at, au, N int32
	var av, bF, bG, j, aw, ax, O, k, bH, bI, bJ, d, bK, l, bL, ay int32
	var b, P, bM, p, G, az, aA, n, aB, aC, bN, H, I, bO, bP, bQ int32
	var Q, R, aD, aE, S, aF, aG, bR, aH, aI, aJ, q, bS, bT, T, bU int32
	var aK, aL, aM, c, U, aN, J, aO, bV, r, bW, s, bX, bY, aP, bZ int32
	var b0, b1, b2, aQ, b3, b4, aR, V, b5, aS, W, X, aT, b6, Y, aU int32
	var t, aV, aW, b7, b8, b9, ca, cb, cc, Z, aX, cd, aY, ce, aa, aZ int32
	var a0, ab, ac, a1, cf, a2, a3, a4, cg, ch, u, a5, ci, a6, a7, v int32
	var cj, a8, a9, ck, ba, cl, cm, bb, g, cn, w, co, K, bc, o, cp int32
	var cq, ad, ae, cr, x, af, ag, ah, bd, be, bf, ai, bg, aj, cs, ct int32
	var cu, cv, cw, cx, cy, cz, y int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	f = 0
	z = 3
	if l0 == f {
		C = f
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh != 0 {
		C = f
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bi != 0 {
		goto s
	}
t:
	A = 0
	if l0 == A {
		B = A
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bp != 0 {
		B = A
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bq != 0 {
		B = A
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	B = base.B2i32(br == 0)
h:
	if B != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+116))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+40)))
	if bw&8 != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an < 772 {
		goto k
	}
	if an != 65536 {
		goto b
	}
k:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if bx == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	ao = *(*int32)(unsafe.Add(a, uint32(by)+736))
	if ao != 0 {
		C = ao
		goto g
	}
b:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	C = bz
g:
	e = C
l:
	if e == 0 {
		y = z
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = Fn15875(m, l0+24, bA)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if aq == 0 {
		y = z
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	if ar == 0 {
		y = z
		goto e
	}
	D = ar
	as = aq
v:
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	i = 0
	bC = Fn28011(m, e, h)
	a = m.M
	if bC == i {
		goto w
	}
	E = Fn28013(m, h, 42)
	a = m.M
	if E == 0 {
		j = i
		goto c
	}
	F = E - h
	bD = Fn28008(m, h, 46, F)
	a = m.M
	if bD != 0 {
		j = i
		goto c
	}
	if h != E {
		goto x
	}
y:
	at = E + 1
	au = Fn28022(m, at)
	a = m.M
	N = Fn28022(m, e)
	a = m.M
	av = au + F
	if uint32(N) < uint32(av) {
		j = i
		goto c
	}
	bF = Fn28011(m, at, e+N-au)
	a = m.M
	if bF != 0 {
		j = i
		goto c
	}
	bG = Fn28008(m, e+F, 46, N-av)
	a = m.M
	j = base.B2i32(bG == 0)
c:
	aw = j
z:
	if aw == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(D+4)))
	k = 0
	if l0 == k {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bH != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bI == O {
		goto f
	}
	if O == 0 {
		goto B
	}
	d = O
C:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+216))
	l = Fn13466(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if l == 0 {
		o = k
		goto d
	}
	ay = 68
	b = l + ay
	P = 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	p = bM + ay
	G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if G == 0 {
		ab = P
		goto m
	}
	az = G & 3
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 4 <= uint32(G) {
		goto D
	}
	aD = f
	aE = f
E:
	S = aE*36 + aA + 12
	aF = az
	aG = aD
F:
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	aH = 1
	aI = int32(uint32(bR)>>2)&aH + aG
	aJ = aF - aH
	if aJ != 0 {
		S = S + 36
		aF = aJ
		aG = aI
		goto F
	}
	q = aI
G:
	if q == 0 {
		ab = P
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn15907(m, bS, (bT+q)*36, 8976519, 409)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if T == 0 {
		ac = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aL != 0 {
		goto H
	}
	aZ = P
	a0 = aK + q
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	ab = aZ
m:
	ac = ab
n:
	if ac == 0 {
		o = k
		goto d
	}
	a1 = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	a2 = cf + 68
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == a1 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a4 == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	u = cg
	a5 = a1
J:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a7 = a4
	v = ch
K:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if cj == ci {
		goto L
	}
M:
	a9 = a7 - 1
	if a9 != 0 {
		a7 = a9
		v = v + 36
		goto K
	}
N:
	ba = a5 + 1
	if ba != a3 {
		u = u + 36
		a5 = ba
		goto J
	}
o:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+1860))
	if 32 < uint32(cl) {
		o = k
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if cm == 0 {
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bb) < 9 {
		o = k
		goto d
	}
	g = Fn15811(m, bb, 4, 8988676, 5757)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if g == 0 {
		o = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	cE = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cH
	co = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = co
	K = g
P:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bc + 1
	if 0 < bc {
		goto Q
	}
	o = K
d:
	Fn15908(m, o, 8988676, 5791)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn13467(m, l)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
f:
	y = 0
e:
	return y
s:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bj == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if bk == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+40)))
	if bm&8 != 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al < 772 {
		goto p
	}
	if al != 65536 {
		goto b
	}
p:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+736))
	e = bo
	goto l
u:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	if bs != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if L == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if bt == 772 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)+736))
	e = bu
	goto l
w:
	aw = 1
	goto z
x:
	bE = Fn28023(m, e, h, F)
	a = m.M
	if bE != 0 {
		j = i
		goto c
	}
	goto y
A:
	ax = as - 1
	if ax != 0 {
		D = D + 8
		as = ax
		goto v
	}
	y = z
	goto e
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	d = bJ
	goto C
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ad == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1860))
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+240))
	if ae != cr {
		goto i
	}
	x = l0 + 1864
	af = 0
	if ae == af {
		aj = af
		goto q
	}
	ag = x
	ah = ad + 244
	bd = ae
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if be == bf {
		goto S
	}
	aj = be - bf
q:
	if aj != 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = cs
	cI = *(*int64)(unsafe.Add(a, uint32(d)+244))
	*(*int64)(unsafe.Add(a, uint32(x))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+252))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(d)+260))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+268))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cL
i:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	Fn13467(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1784)) = l
	cv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = cv
	if K != 0 {
		goto T
	}
U:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn13530(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		goto f
	}
a:
	return 0
D:
	n = aA + 120
	aB = f
	aC = f
V:
	bN = *(*int32)(unsafe.Add(a, uint32(n-108)))
	H = 2
	I = 1
	bO = *(*int32)(unsafe.Add(a, uint32(n-72)))
	bP = *(*int32)(unsafe.Add(a, uint32(n-36)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = int32(uint32(bN)>>(uint(H)%32))&I + aB + int32(uint32(bO)>>(uint(H)%32))&I + int32(uint32(bP)>>(uint(H)%32))&I + int32(uint32(bQ)>>(uint(H)%32))&I
	R = aC + 4
	if G&-4 != R {
		n = n + 144
		aB = Q
		aC = R
		goto V
	}
	if az == 0 {
		q = Q
		goto G
	}
	aD = Q
	aE = R
	goto E
H:
	aM = 0
	c = T + aK*36
	U = 32
	aN = aL
	J = aM
	aO = aM
W:
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	r = bV + U
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r-20))))
	if bW&4 != 0 {
		goto X
	}
	aS = c
	W = aN
	X = J
Y:
	aT = aO + 1
	if uint32(aT) < uint32(W) {
		c = aS
		U = U + 36
		aN = W
		J = X
		aO = aT
		goto W
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = b6 + q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if X == 0 {
		ac = 1
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != 0 {
		goto Z
	}
	aY = aU
aa:
	Fn15908(m, aY, 8976519, 453)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aZ = aa
	a0 = aa
	goto I
X:
	s = r - 32
	bX = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bX
	cA = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cD
	bY = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if bY != 9349 {
		V = J
		goto r
	}
	if J != 0 {
		goto ab
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r-8)))
	b0 = Fn15922(m, bZ, 12, 8976519, 358)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b0
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = Fn15922(m, b2, 8, 8976519, 360)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = 0
	V = base.B2i32(b4 == aR) | base.B2i32(aQ == aR)
r:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = c + 36
	W = b5
	X = V
	goto Y
ab:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP
	V = 1
	goto r
Z:
	t = aU + 32
	aV = Y
	aW = 0
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if b7 == 9349 {
		goto ad
	}
	Z = aV
ae:
	aX = aW + 1
	if uint32(aX) < uint32(Z) {
		t = t + 36
		aV = Z
		aW = aX
		goto ac
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = cd
	goto aa
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(t-8)))
	Fn15908(m, b8, 8976519, 450)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn15908(m, ca, 8976519, 451)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = cc
	goto ae
af:
	ck = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = ck
	goto N
j:
	goto af
L:
	if a6 == 2 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if a6 == a8 {
		goto j
	}
	if a8 == 2 {
		goto j
	}
	goto M
O:
	K = 0
	goto P
S:
	ai = 1
	bg = bd - ai
	if bg != 0 {
		ag = ag + ai
		ah = ah + ai
		bd = bg
		goto R
	}
	aj = af
	goto q
T:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	Fn15908(m, cw, 8988676, 5782)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = K
	goto U
}
func Fn592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, v, B, C, o, D, E, F, i, G, H, I, J, q, b, K int32
	var d, w, f, ak, al, s, am, an, L, ao, ap, x, N, aq, O, ar int32
	var P, as, Q, l, n, t, c, y, g, at, au, u, av, aw, R, ax int32
	var ay, z, S, az, T, aA, U, aB, V, e, j, aC, aD, aE, aF, A int32
	var W, aG, aH, X, p, Y, Z, aa, ab, ac, ad, ae, af, aI, aJ, k int32
	var aK, ag, ah, aL, aM, ai, aj, r, aN, aO int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	v = l0 + 1
	if 64 < uint32((h-33)&255) {
		q = h
		b = v
		goto d
	}
	if 84 < uint32(h) {
		o = 85
		goto g
	}
	if 71 < uint32(h) {
		o = 72
		goto g
	}
	if 58 < uint32(h) {
		o = 59
		goto g
	}
	B = 46
	if uint32(h) < uint32(B) {
		goto l
	}
	C = B
m:
	o = C
g:
	D = h - o + 33
	E = D & 255
	F = E - 39
	if 6 < uint32(F) {
		i = v
		goto h
	}
	if int32(1)<<(uint(F)%32)&71 == 0 {
		i = v
		goto h
	}
	i = l0 + 3
h:
	G = E - 35
	if uint32(G) <= 6 {
		goto n
	}
o:
	H = base.B2i32(D&255 != 43)
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = H
	I = 29
	switch o - 46 {
	case 0:
		t = I
		c = i
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		q = h
		b = i
		goto d
	case 13:
		goto q
	case 26:
		goto r
	case 39:
		goto s
	default:
	}
	if o != 33 {
		q = h
		b = i
		goto d
	}
	K = I
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = K
	d = i
u:
	w = d + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l1 == 0 {
		l = f
		n = w
		goto a
	}
	if uint32(f) < 192 {
		l = f
		n = w
		goto a
	}
	if f&32 == 0 {
		goto v
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	s = al & 63
	if f&16 == 0 {
		goto w
	}
	if f&8 == 0 {
		goto x
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	x = 63
	N = ap & x
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	O = aq & x
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	P = ar & x
	if f&4 == 0 {
		goto y
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Q = 6
	l = as&63 | (f<<30&1073741824 | s<<24 | P<<18 | O<<12 | N<<(uint(Q)%32))
	n = d + Q
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = l
	return n
z:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aO
	return Z
f:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = r - b
	return r
A:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aj
	r = k + aj
	goto f
i:
	return ai
B:
	ai = 0
	goto i
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ag = aK - 98
	if 11 < uint32(ag) {
		r = k
		goto f
	}
	ah = int32(1) << (uint(ag) % 32)
	if ah&1331 != 0 {
		goto A
	}
	if ah&524 != 0 {
		goto C
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = base.B2i32(aL|aM == 0)
	r = k + 5
	goto f
D:
	k = b + 32
	goto j
E:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = aI + (b + aJ<<8) - 1
	goto j
F:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W != 10 {
		goto G
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	X = 2
	p = aH << (uint(X) % 32)
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = Y
	Z = b + X
	if Y == -1 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aa
	if aa == -1 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = ab
	if ab == -1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = ac
	if ac == -1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = ad
	if ad == -1 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = ae
	if ae != -1 {
		goto z
	}
c:
	if q == 16 {
		goto H
	}
	af = 31
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af
	return Z
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	y = c + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l1 == 0 {
		e = g
		j = y
		goto b
	}
	if uint32(g) < 192 {
		e = g
		j = y
		goto b
	}
	if g&32 == 0 {
		goto J
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	u = au & 63
	if g&16 == 0 {
		goto K
	}
	if g&8 == 0 {
		goto L
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = 63
	S = ay & z
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	T = az & z
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	U = aA & z
	if g&4 == 0 {
		goto M
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	V = 6
	e = aB&63 | (g<<30&1073741824 | u<<24 | U<<18 | T<<12 | S<<(uint(V)%32))
	j = c + V
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	if 128 <= uint32(e) {
		goto N
	}
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	A = aC
P:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = A
	if A == e {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = -1
	return j
R:
	t = 29
	c = b
	goto e
q:
	K = 31
	goto t
d:
	switch q - 6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		ai = b
		goto i
	default:
		goto B
	case 9, 10:
		goto F
	case 23, 25:
		d = b
		goto u
	case 24:
		goto R
	case 26:
		t = 31
		c = b
		goto e
	case 104, 105:
		goto D
	case 106:
		goto E
	}
l:
	C = 33
	goto m
n:
	if int32(1)<<(uint(G)%32)&67 != 0 {
		H = 0
		goto p
	}
	goto o
s:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	q = J
	b = i + 1
	goto d
r:
	t = 31
	c = i
	goto e
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	l = f<<6&1984 | ak&63
	n = d + 2
	goto a
w:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	l = am&63 | (f<<12&61440 | s<<6)
	n = d + 3
	goto a
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	L = 63
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	l = an&L | (f<<18&1835008 | s<<12 | ao&L<<6)
	n = d + 4
	goto a
y:
	l = f<<24&50331648 | s<<18 | P<<12 | O<<6 | N
	n = d + 5
	goto a
J:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = g<<6&1984 | at&63
	j = c + 2
	goto b
K:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = av&63 | (g<<12&61440 | u<<6)
	j = c + 3
	goto b
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	R = 63
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = aw&R | (g<<18&1835008 | u<<12 | ax&R<<6)
	j = c + 4
	goto b
M:
	e = g<<24&50331648 | u<<18 | U<<12 | T<<6 | S
	j = c + 5
	goto b
k:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&33554430)+uint32(_consts[13]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<8+9813936+e&127<<1))))
	aF = *(*int32)(unsafe.Add(a, uint32(aE*12)+uint32(_consts[14])))
	A = aF + e
	goto P
N:
	if l1|l2 != 0 {
		goto k
	}
	if 255 < uint32(e) {
		goto k
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = -1
	return j
G:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = W
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aG
	return b + 2
H:
	af = 29
	goto I
C:
	r = k + 1
	goto f
}
func Fn672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, F, au, o, av, aw, G, H, ax, b, p, I, J, K, ay int32
	var L, N, O, P, Q, R, S, az, aA, q, i, T, U, r, V, W int32
	var aB, s, t, e, j, g, d, X, Y, Z, f, aa, ab, ac, ad, u int32
	var ae, v, af, ag, w, ah, x, ai, aj, y, ak, al, am, z, an, ao int32
	var ap, A, aq, ar, as, k, aC, aD, h, aE, c, B, l, aF, aG, C int32
	var n, at, aH, aI int32
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto m
	}
	o = l0 + 48
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if av == 6 {
		goto n
	}
	G = 1
	H = Fn9547(m, o, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if H != 0 {
		b = H
		goto d
	}
	L = o
	N = G
	O = 4
o:
	P = 9
	Q = L
	R = N
	S = O
p:
	Fn9530(m, P, R, 0, S, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aI = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	return
c:
	X = g - e
	Y = X & 3
	Z = 0
	if uint32(e-g) <= 4294967292 {
		goto q
	}
	al = e
	am = Z
r:
	z = al
	an = am
	ao = Y
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch ap {
	case 0:
		goto t
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		A = 1
		goto e
	}
	A = base.B2i32(d == base.I32_extend8_s(ap))
e:
	aq = 1
	ar = an + A
	as = ao - aq
	if as != 0 {
		z = z + aq
		an = ar
		ao = as
		goto s
	}
	k = ar
u:
	if k == 0 {
		goto v
	}
	h = Fn9493(m, 1, j, k&-8+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k + j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	c = h + 16
	B = e
w:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch l {
	case 0:
		goto x
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		goto y
	}
	if base.I32_extend8_s(l) == d {
		goto z
	}
	C = c
A:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(l)
	n = C + 1
f:
	at = B + 1
	if at != g {
		c = n
		B = at
		goto w
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
g:
	e = s
	j = t
	g = s + t
	d = 0
	goto c
B:
	r = b + 16
	V = r + i
	W = 0
	if q == W {
		e = r
		j = i
		g = V
		d = W
		goto c
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	e = r
	j = i
	g = V
	d = aB
	goto c
C:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U == 0 {
		goto b
	}
	s = b + 16
	t = U
	goto g
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 0 {
		goto b
	}
	s = b + 16
	t = T
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto B
	}
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aA
	goto h
m:
	F = 1
	Fn9529(m, F, 2)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		P = F
		Q = D
		R = D
		S = 0
		goto p
	}
a:
	return
d:
	if E == 1 {
		goto C
	}
	p = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto E
	}
	if I == 1 {
		goto D
	}
	J = 2
	K = Fn9547(m, p, J)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if K != 0 {
		q = K
		goto h
	}
	L = p
	N = J
	O = 5
	goto o
n:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	b = aw
	goto d
q:
	f = e
	aa = Z
	ab = X & -4
F:
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ad {
	case 0:
		goto G
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		u = ac
		goto i
	}
	u = base.B2i32(d == base.I32_extend8_s(ad))
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	switch ae {
	case 0:
		goto H
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		v = ac
		goto j
	}
	v = base.B2i32(d == base.I32_extend8_s(ae))
j:
	af = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	switch ag {
	case 0:
		goto I
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		w = af
		goto k
	}
	w = base.B2i32(d == base.I32_extend8_s(ag))
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	switch ah {
	case 0:
		goto J
	default:
	case 33, 35, 36, 40, 41, 42, 43, 45, 46, 58, 60, 61, 62, 63, 91, 92, 93, 94, 123, 124, 125:
		x = af
		goto l
	}
	x = base.B2i32(d == base.I32_extend8_s(ah))
l:
	ai = 4
	aj = f + ai
	y = x + (w + (aa + u + v))
	ak = ab - ai
	if ak != 0 {
		f = aj
		aa = y
		ab = ak
		goto F
	}
	if Y == 0 {
		k = y
		goto u
	}
	al = aj
	am = y
	goto r
G:
	u = 3
	goto i
H:
	v = 3
	goto j
I:
	w = 3
	goto k
J:
	x = 3
	goto l
t:
	A = 3
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aC&64 == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = aD + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 808464476
	n = c + 4
	goto f
y:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(l)
	aF = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aF)
	n = c + 2
	goto f
z:
	aG = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aG)
	C = c + 1
	goto A
}
func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, a8, O, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, D, bn, P, E, l, Q, ak, bo, bp, al, bq, n, am, j, br int32
	var bs, bt, an, bu, bv, bw, bx, by, bz, bA, bB, o, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, ao, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, R, bX, bY, bZ, b0, ap, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var c, b9, ca, cb, cc, cd, ce, aq, i, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, S, F, p, T, ar, cp, cq, as, cr, q, at, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, U, G, r, V, au, cB, cC, av, cD int32
	var s, aw, ax, ay, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, W int32
	var H, t, X, az, cP, cQ, aA, cR, u, aB, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, aC, aD, c1, aE, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, aF, v, dk, aG, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, aH, dy, dz, dA, dB, aI int32
	var aJ, Y, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, aK, Z, I, w, aa, aL, dT, dU, aM, dV, x, aN, ab int32
	var aO, ac, ad, aP, dW, aQ, J, dX, ae, aR, aS, dY, af, K, dZ, d0 int32
	var d, y, L, aT, d1, d2, d3, d4, aU, d5, d6, d7, d8, aV, aW, d9 int32
	var ea, eb, ec, ag, ed, ee, ef, z, eg, aX, eh, ei, ej, ek, el, em int32
	var aY, en, eo, ep, g, ah, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, aZ, A, a0, k, eF, eG, eH, e, B, N, a1 int32
	var eI, eJ, eK, eL, a2, eM, eN, eO, eP, a3, a4, eQ, eR, eS, eT, ai int32
	var eU, eV, eW, C, eX, a5, eY, eZ, e0, e1, e2, e3, a6, e4, e5, e6 int32
	var h, a7, aj, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, b int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	if l1 == 0 {
		goto z
	}
	f = l1
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch a8 - 1 {
	case 0:
		goto A
	default:
	case 2, 3:
		goto B
	case 4:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 10:
		goto F
	case 13:
		goto G
	}
e:
	A = f
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if a0 != 0 {
		f = a0
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if l2 == k {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eF != 1 {
		A = k
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, _consts[16]))
	eH = Fn1357(m, k, eG)
	a = m.M
	if eH == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	B = Fn28022(m, e)
	a = m.M
	switch B - 2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	default:
	}
g:
	a7 = 0
P:
	if a7 != 0 {
		A = k
		goto q
	}
	aj = -1
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e9 = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, e7, 9214209, 2)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		b = aj
		goto b
	}
	fb = Fn1332(m, l0, k)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		b = aj
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ff = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, fd, 9156401, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		A = k
		goto q
	}
	b = aj
b:
	return b
z:
	return 0
t:
	if aZ == 0 {
		goto e
	}
	return -1
i:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(f)+40))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, eA, eB)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	aZ = eD
	goto t
u:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, dP, 9156401, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		b = c
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	I = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if w == I {
		x = I
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if Z == aa {
		goto Q
	}
	if aa&1 != 0 {
		goto R
	}
	aL = aa
S:
	if aL != 0 {
		x = I
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dU = Fn12692(m, dT, Z)
	a = m.M
	if dU == 0 {
		x = I
		goto k
	}
	aM = 1
	dV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if dV != 0 {
		x = aM
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = Z
	x = aM
k:
	aN = x
T:
	if aN == 0 {
		K = aK
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = 8791648
	if ab == aO {
		goto U
	}
	if ab == 0 {
		goto V
	}
	ac = ab
	ad = aO
W:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aP != dW {
		goto X
	}
	aQ = 1
	if aP != 0 {
		ac = ac + aQ
		ad = ad + aQ
		goto W
	}
	J = 1
r:
	if J == 0 {
		K = aK
		goto v
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = 0
	aR = *(*int32)(unsafe.Add(a, uint32(dX)+60))
	if aR == ae {
		af = ae
		goto w
	}
	aS = Fn11333(m, aR, base.I32_rotl(f, int32(29)))
	a = m.M
	if aS == 0 {
		af = ae
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	af = dY
w:
	K = af
v:
	dZ = *(*int32)(unsafe.Add(a, _consts[16]))
	d0 = Fn1357(m, f, dZ)
	a = m.M
	if d0 == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = Fn28022(m, d)
	a = m.M
	switch y - 2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	default:
	}
h:
	ah = 0
af:
	if K != 0 {
		goto ag
	}
	if ah != 0 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, eq, 9214209, 2)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != 0 {
		b = c
		goto b
	}
	eu = Fn1332(m, l0, f)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu != 0 {
		b = c
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, ew, 9156401, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto e
	}
	b = c
	goto b
C:
	Y = -1
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, dC, 9273732, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 0 {
		b = Y
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	dJ = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, dG, dH)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != 0 {
		b = Y
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dN = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, dL, 9158226, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		b = Y
		goto b
	}
	goto e
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aJ != 0 {
		f = aJ
		goto p
	}
	goto e
A:
	c = -1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b9, 9156972, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		b = c
		goto b
	}
	cd = Fn1332(m, l0, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		b = c
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aq == 0 {
		goto u
	}
	i = aq
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, cf, 9300121, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		b = c
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if cj == 0 {
		goto ai
	}
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	F = 0
	p = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if p == F {
		q = F
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if S == T {
		goto aj
	}
	if T&1 != 0 {
		goto ak
	}
	ar = T
al:
	if ar != 0 {
		q = F
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cq = Fn12692(m, cp, S)
	a = m.M
	if cq == 0 {
		q = F
		goto l
	}
	as = 1
	cr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cr != 0 {
		q = as
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	q = as
l:
	at = q
am:
	if at != 0 {
		goto an
	}
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	G = 0
	r = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if r == G {
		s = G
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if U == V {
		goto ao
	}
	if V&1 != 0 {
		goto ap
	}
	au = V
aq:
	if au != 0 {
		s = G
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cC = Fn12692(m, cB, U)
	a = m.M
	if cC == 0 {
		s = G
		goto m
	}
	av = 1
	cD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if cD != 0 {
		s = av
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = U
	s = av
m:
	aw = s
ar:
	if aw != 0 {
		goto as
	}
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	H = 0
	t = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if t == H {
		u = H
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if W == X {
		goto at
	}
	if X&1 != 0 {
		goto au
	}
	az = X
av:
	if az != 0 {
		u = H
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cQ = Fn12692(m, cP, W)
	a = m.M
	if cQ == 0 {
		u = H
		goto n
	}
	aA = 1
	cR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cR != 0 {
		u = aA
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = W
	u = aA
n:
	aB = u
aw:
	if aB != 0 {
		goto ax
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	if aE == 0 {
		goto ay
	}
	c5 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aC, aE)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		b = c
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c7, 9159778, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		b = c
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, db, dc)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		b = c
		goto b
	}
j:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	di = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, dg, 9285711, 2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		b = c
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aF != 0 {
		goto az
	}
aA:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, dy, 9287909, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		b = c
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aI != 0 {
		i = aI
		goto ah
	}
	goto u
E:
	R = -1
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, bX, 9227306, 4)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		b = R
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if ap != 0 {
		goto aB
	}
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, b5, 9156203, 3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		b = R
		goto b
	}
	goto e
D:
	o = -1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, bC, 9139490, 2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		b = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, bG, bH)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		b = o
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bL, 9300121, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		b = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if ao != 0 {
		goto aD
	}
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bT, 9156401, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		b = o
		goto b
	}
	goto e
B:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bm == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bn != 1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	E = 0
	l = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if l == E {
		n = E
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if P == Q {
		goto aF
	}
	if Q&1 != 0 {
		goto aG
	}
	ak = Q
aH:
	if ak != 0 {
		n = E
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = Fn12692(m, bo, P)
	a = m.M
	if bp == 0 {
		n = E
		goto o
	}
	al = 1
	bq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bq != 0 {
		n = al
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	n = al
o:
	am = n
aI:
	if am == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	br = Fn28022(m, j)
	a = m.M
	switch br - 3 {
	case 0:
		goto aJ
	default:
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	}
f:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bA = Fn1331(m, l0, bz, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aZ = bA
	goto t
G:
	O = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a9, 9296343, 10)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		b = O
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, bd, be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		b = O
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, bi, 9156401, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		b = O
		goto b
	}
	goto e
a:
	return 0
aF:
	am = 1
	goto aI
aG:
	ak = 0
	goto aH
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if bx^1819898995|(by^101) == 0 {
		goto i
	}
	goto f
aO:
	fk = *(*int64)(unsafe.Add(a, uint32(j)))
	fl = int64(*(*uint16)(unsafe.Add(a, uint32(j+8))))
	if fk^8675468274762345584|(fl^116) != 0 {
		goto f
	}
	goto i
aN:
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	fj = *(*int64)(unsafe.Add(a, uint32(j)))
	if fi|(fj^8315172552308060014) == 0 {
		goto i
	}
	goto f
aM:
	fh = *(*int64)(unsafe.Add(a, uint32(j)))
	if fh == 28258971087630190 {
		goto i
	}
	goto f
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	an = j + 3
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	if bt^1769104243|(bu^7630953) == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if bv^1634887273|(bw^6647137) == 0 {
		goto i
	}
	goto f
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs == 7368056 {
		goto i
	}
	goto f
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, bP, ao)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		b = o
		goto b
	}
	goto aE
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, b1, ap)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		b = R
		goto b
	}
	goto aC
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ck, cl)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto j
	}
	b = c
	goto b
aj:
	at = 1
	goto am
ak:
	ar = 0
	goto al
an:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, cs, 9158910, 4)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		b = c
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, cw, cx)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto j
	}
	b = c
	goto b
ao:
	aw = 1
	goto ar
ap:
	au = 0
	goto aq
as:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = Fn28015(m, cE, 8527647)
	a = m.M
	if cF == 0 {
		goto aP
	}
	cI = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, ax, 9158602, 6)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		b = c
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, cK, cL)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto j
	}
	b = c
	goto b
aP:
	cG = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, ax, 8527647, 5)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto j
	}
	b = c
	goto b
at:
	aB = 1
	goto aw
au:
	az = 0
	goto av
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, cS, 9159002, 6)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		b = c
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, cW, cX)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto j
	}
	b = c
	goto b
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c3 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aC, c2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto j
	}
	b = c
	goto b
az:
	v = aF
aQ:
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	switch dk - 3 {
	case 0:
		goto aR
	default:
	case 2:
		goto aS
	}
s:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aH != 0 {
		v = aH
		goto aQ
	}
	goto aA
aS:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	do = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, dn, 9273732, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		b = c
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ds = Fn1331(m, l0, dr, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds != 0 {
		b = c
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, du, 9158226, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		b = c
		goto b
	}
	goto s
aR:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if aG == 0 {
		goto s
	}
	dl = Fn1331(m, l0, aG, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		goto s
	}
	b = c
	goto b
Q:
	aN = 1
	goto T
R:
	aL = 0
	goto S
U:
	J = 1
	goto r
V:
	J = 0
	goto r
X:
	J = 0
	goto r
c:
	ah = g
	goto af
x:
	g = 1
	goto c
ad:
	fo = *(*int64)(unsafe.Add(a, uint32(d)))
	if fo != 28268948331128674 {
		goto h
	}
	goto x
ae:
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	fn = *(*int64)(unsafe.Add(a, uint32(d)))
	if fm|(fn^8389765641417220450) != 0 {
		goto h
	}
	goto x
ac:
	aY = 1
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	eo = *(*int32)(unsafe.Add(a, uint32(d+3)))
	if en^1920298867|(eo^6644594) == 0 {
		g = aY
		goto c
	}
	ep = Fn28009(m, d, 8688116, y+1)
	a = m.M
	if ep == 0 {
		g = aY
		goto c
	}
	goto h
ab:
	z = 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = d + 4
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if eg^1700949349|(eh^100) == 0 {
		g = z
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if ei^1970302569|(ej^116) == 0 {
		g = z
		goto c
	}
	ek = Fn28009(m, d, 8724938, y+1)
	a = m.M
	if ek == 0 {
		g = z
		goto c
	}
	el = Fn28009(m, d, 8823176, y+1)
	a = m.M
	if el == 0 {
		g = z
		goto c
	}
	em = Fn28009(m, d, 8700619, y+1)
	a = m.M
	if em != 0 {
		goto h
	}
	g = z
	goto c
Z:
	ag = 1
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if ed == 7106403 {
		g = ag
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if ee == 6778217 {
		g = ag
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if ef != 7496311 {
		goto h
	}
	g = ag
	goto c
Y:
	aV = 1
	aW = d + 2
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if d9|(ea^29282) == 0 {
		g = aV
		goto c
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if eb|(ec^29288) != 0 {
		goto h
	}
	g = aV
	goto c
aa:
	L = 1
	aT = d + 4
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d1|(d2^1634038369) == 0 {
		g = L
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d3|(d4^1702060386) == 0 {
		g = L
		goto c
	}
	aU = d + 4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5|(d6^1802398060) == 0 {
		g = L
		goto c
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d7|(d8^1635018093) != 0 {
		goto h
	}
	g = L
	goto c
ag:
	if ah == 0 {
		f = K
		goto p
	}
	goto e
H:
	return 0
d:
	a7 = h
	goto P
y:
	h = 1
	goto d
N:
	fr = *(*int64)(unsafe.Add(a, uint32(e)))
	if fr != 28268948331128674 {
		goto g
	}
	goto y
O:
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	fq = *(*int64)(unsafe.Add(a, uint32(e)))
	if fp|(fq^8389765641417220450) != 0 {
		goto g
	}
	goto y
M:
	a6 = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if e4^1920298867|(e5^6644594) == 0 {
		h = a6
		goto d
	}
	e6 = Fn28009(m, e, 8688116, B+1)
	a = m.M
	if e6 == 0 {
		h = a6
		goto d
	}
	goto g
L:
	C = 1
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = e + 4
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if eX^1700949349|(eY^100) == 0 {
		h = C
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(e)))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if eZ^1970302569|(e0^116) == 0 {
		h = C
		goto d
	}
	e1 = Fn28009(m, e, 8724938, B+1)
	a = m.M
	if e1 == 0 {
		h = C
		goto d
	}
	e2 = Fn28009(m, e, 8823176, B+1)
	a = m.M
	if e2 == 0 {
		h = C
		goto d
	}
	e3 = Fn28009(m, e, 8700619, B+1)
	a = m.M
	if e3 != 0 {
		goto g
	}
	h = C
	goto d
J:
	ai = 1
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if eU == 7106403 {
		h = ai
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if eV == 6778217 {
		h = ai
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if eW != 7496311 {
		goto g
	}
	h = ai
	goto d
I:
	a3 = 1
	a4 = e + 2
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eQ|(eR^29282) == 0 {
		h = a3
		goto d
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eS|(eT^29288) != 0 {
		goto g
	}
	h = a3
	goto d
K:
	N = 1
	a1 = e + 4
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if eI|(eJ^1634038369) == 0 {
		h = N
		goto d
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	if eK|(eL^1702060386) == 0 {
		h = N
		goto d
	}
	a2 = e + 4
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if eM|(eN^1802398060) == 0 {
		h = N
		goto d
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if eO|(eP^1635018093) != 0 {
		goto g
	}
	h = N
	goto d
}
func Fn2808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, a0, d, a1, T, a2, z, a3, U, V, a4, W, a5, A, X, Y int32
	var a6, J, K, B, a7, Z, aa, a8, ab, a9, C, ac, ba, ad, ae, af int32
	var ag, L, ah, ai, aj, ak, bb, n, o, p, q, bc, D, al, bd, be int32
	var l, E, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var am, b, bt, bu, bv, c, bw, bx, by, bz, an, bA, bB, ao, bC, e int32
	var bD, ap, F, aq, ar, as, r, at, au, bE, bF, bG, av, bH, aw, ax int32
	var bI, f, bJ, ay, G, az, aA, s, aB, aC, bK, bL, bM, aD, bN, bO int32
	var bP, aE, bQ, bR, aF, bS, N, bT, bU, aG, bV, O, bW, bX, aH, bY int32
	var bZ, b0, aI, b1, P, b2, b3, aJ, b4, aK, j, b5, aL, H, aM, aN int32
	var aO, t, aP, aQ, b6, aR, Q, k, b7, aS, I, aT, aU, u, aV, aW int32
	var b8, b9, aX, R, S, g, h, i, v, w, aY, aZ, ca, x, cb int32
	_, _ = bh, bn
	y = 0
	a0 = m.G0
	d = a0 - 32
	m.G0 = d
	Fn2376(m, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T&-2 != 2 {
		goto u
	}
	z = l0 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 != 6 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W != 0 {
		A = W
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, 12))
	J = 0
	K = a5
w:
	B = l0 - -64
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a7 != 6 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != 0 {
		C = ab
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, 12))
	ag = 0
	L = a9
y:
	if T == 2 {
		D = 0
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah == 3 {
		D = 1
		goto d
	}
	if ah == 2 {
		goto z
	}
	ai = 3
	aj = l0 + 80
	ak = Fn9550(m, aj, ai)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ak != 2 {
		goto A
	}
	n = 9
	o = 2
	p = aj
	q = ai
e:
	Fn9530(m, n, q, 0, o, p)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	return
a:
	return
d:
	if L != 0 {
		goto B
	}
	al = Fn2387(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn28022(m, al)
	a = m.M
	l = al
	E = be
C:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bf != 42 {
		goto k
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bg != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
A:
	D = base.B2i32(ak != 0)
	goto d
z:
	D = 0
	goto d
u:
	Fn9529(m, 2, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	n = 1
	o = y
	p = y
	q = y
	goto e
l:
	n = af
	o = 16
	p = ad
	q = ae
	goto e
i:
	X = 16
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a6 = Fn28022(m, A+X)
	a = m.M
	if Y == a6 {
		J = A
		K = Y
		goto w
	}
	n = 9
	o = X
	p = z
	q = 1
	goto e
v:
	U = 1
	V = Fn9547(m, z, U)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if V != 0 {
		A = V
		goto i
	}
	ad = z
	ae = U
	af = 9
	goto l
j:
	ac = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ba = Fn28022(m, C+16)
	a = m.M
	if ac == ba {
		ag = C
		L = ac
		goto y
	}
	ad = B
	ae = 2
	af = 9
	goto l
x:
	Z = 2
	aa = Fn9547(m, B, Z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aa != 0 {
		C = aa
		goto j
	}
	n = 9
	o = 16
	p = B
	q = Z
	goto e
B:
	l = ag + 16
	E = L
	goto C
k:
	if 157 <= uint32(E) {
		goto D
	}
	if 157 <= uint32(K) {
		goto E
	}
	am = J + 16
	if D != 0 {
		goto F
	}
	aK = 1
	j = Fn9498(m, aK, K+aK)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aL != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = j
g:
	if x == 0 {
		goto c
	}
	Fn9443(m, x)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = 156
	bh = Fn11852(m, d+24, 0, 8518154, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn2381(m, 1, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn9443(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 156
	bn = Fn11852(m, d+24, 0, 8518154, d+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn2381(m, 1, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn9443(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
m:
	Fn9443(m, aY)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	x = aZ
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	if v == 0 {
		x = w
		goto g
	}
	aY = v
	aZ = w
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	aY = h
	aZ = i
	goto m
F:
	b = Fn2788(m, l, 8775066, d+28, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bu <= 0 {
		goto H
	}
	c = Fn2788(m, am, 8775066, d+28, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bx <= 0 {
		goto I
	}
	ao = 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn9498(m, ao, bC+ao)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ap != 0 {
		goto J
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bF&64 != 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto n
	}
	Fn9443(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = e
	goto g
H:
	Fn2381(m, 0, 8845307)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
I:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if by&64 != 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bz - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto o
	}
	Fn9443(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
o:
	Fn2381(m, 0, 8767456)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
K:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(aw)
	ax = 1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn9498(m, ax, bI+ax)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ay != 0 {
		goto L
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bL&64 != 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = bM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto p
	}
	Fn9443(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
p:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bO&64 != 0 {
		v = f
		w = e
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = bP - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		v = f
		w = e
		goto f
	}
	Fn9443(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	v = f
	w = e
	goto f
J:
	F = 0
	aq = ap
M:
	ar = 95
	as = F + e
	r = aq & 255
	if r != 45 {
		goto N
	}
	au = ar
O:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(au)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(F+c+17))))
	F = F + 1
	aq = bE
	goto M
N:
	if r == 0 {
		goto K
	}
	if uint32(r-65) < 26 {
		goto P
	}
	at = r
Q:
	au = at
	goto O
P:
	at = r | 32
	goto Q
R:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bR)
	aF = Fn28030(m, e, f)
	a = m.M
	if aF != e {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aF+bS))))
	switch N - 45 {
	case 0, 19:
		goto q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto h
	default:
	}
	if N == 95 {
		goto q
	}
	if N != 0 {
		goto h
	}
q:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bT&64 != 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = bU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto r
	}
	Fn9443(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
r:
	O = 3
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bW&64 != 0 {
		g = O
		h = f
		i = e
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = bX - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		g = O
		h = f
		i = e
		goto b
	}
	Fn9443(m, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = O
	h = f
	i = e
	goto b
L:
	G = aw
	az = ay
S:
	aA = G + f
	s = az & 255
	if s != 45 {
		goto T
	}
	aC = ar
U:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aC)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G+b+17))))
	G = G + 1
	az = bK
	goto S
T:
	if s == 0 {
		goto R
	}
	if uint32(s-65) < 26 {
		goto V
	}
	aB = s
W:
	aC = aB
	goto U
V:
	aB = s | 32
	goto W
h:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bZ&64 != 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto s
	}
	Fn9443(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
s:
	P = 2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if b2&64 != 0 {
		g = P
		h = f
		i = e
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		g = P
		h = f
		i = e
		goto b
	}
	Fn9443(m, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	g = P
	h = f
	i = e
	goto b
X:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aR)
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	k = Fn9498(m, Q, E+Q)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aS == 0 {
		v = k
		w = j
		goto f
	}
	I = aR
	aT = aS
Y:
	aU = I + k
	u = aT & 255
	if u != 45 {
		goto Z
	}
	aW = aN
aa:
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aW)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+(l+1)))))
	I = I + 1
	aT = b8
	goto Y
G:
	H = 0
	aM = aL
ab:
	aN = 95
	aO = H + j
	t = aM & 255
	if t != 45 {
		goto ac
	}
	aQ = aN
ad:
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aQ)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(J+17)))))
	H = H + 1
	aM = b6
	goto ab
ac:
	if t == 0 {
		goto X
	}
	if uint32(t-65) < 26 {
		goto ae
	}
	aP = t
af:
	aQ = aP
	goto ad
ae:
	aP = t | 32
	goto af
ag:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(b9)
	aX = Fn28030(m, j, k)
	a = m.M
	if j == aX {
		goto ah
	}
t:
	g = 2
	h = k
	i = j
	goto b
Z:
	if u == 0 {
		goto ag
	}
	if uint32(u-65) < 26 {
		goto ai
	}
	aV = u
aj:
	aW = aV
	goto aa
ai:
	aV = u | 32
	goto aj
ah:
	R = 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aX+E))))
	if S == 0 {
		g = R
		h = k
		i = j
		goto b
	}
	if S == 45 {
		g = R
		h = k
		i = j
		goto b
	}
	if S == 95 {
		g = R
		h = k
		i = j
		goto b
	}
	goto t
	goto t
}
func Fn3384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, aA, aB, d, x, c, aC, y, z, h, o, p, aD, Q, aE, A int32
	var R, S, T, aF, U, V, aG, aH, W, B, C, i, q, r, aI, X int32
	var aJ, D, Y, Z, aa, aK, ab, ac, aL, ad, ae, aM, aN, aO, E, aP int32
	var aQ, aR, af, aS, aT, e, aU, aV, aW, F, G, f, s, t, aX, ag int32
	var aY, l, ah, ai, aj, aZ, a0, a1, ak, a2, a3, al, a4, a5, am, a6 int32
	var an, a7, ao, a8, a9, ba, bb, H, bc, bd, be, ap, bf, bg, g, bh int32
	var bi, bj, aq, I, ar, u, bk, v, bl, bm, bn, bo, bp, as, bq, at int32
	var au, av, br, J, K, aw, L, n, N, ax, w, bs, ay, bt, az, O int32
	var b, bu int32
	var j, k int64
	P = 0
	aA = m.G0
	m.G0 = aA - 32
	aB = m.G0
	if aB < P {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto d
	}
	d = P
	x = l1
e:
	c = l1 + d
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aC {
	case 0:
		goto f
	default:
	case 9, 10, 12, 13, 32:
		goto g
	case 62:
		goto h
	}
i:
	at = 1
	au = d + at
	av = l1 + au
	if av != l2 {
		d = au
		x = x + at
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = br
	K = av
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = K - J
	if uint32(aw) < uint32(L+n) {
		goto k
	}
	az = J
	O = L
l:
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = O + n
	b = K
b:
	bu = m.G0
	m.G0 = bu + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
d:
	J = l1
	K = l1
	goto j
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(c+(G-f)) <= uint32(F) {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = Fn3535(m, s, c+(F-f-s)+4096)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	ag = t + (G - s)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + (F - s - f) + l1 + d + 4096
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = ag
	ah = aY
u:
	ai = c - f
	if ai != 0 {
		goto v
	}
w:
	aj = l - f
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj + l1 + d
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aZ == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aj+c+3) <= uint32(aq) {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - I + 4099
	u = Fn3535(m, I, ar)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + ar
	v = u + (l - I - f) + l1 + d
z:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bl)
	bm = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v + 3
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bn, c, 45)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(as)+36))
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = bq | 1
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(c+(C-i)) <= uint32(B) {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = Fn3535(m, q, l1+(B-i-q)+d+4096)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto r
	}
	X = r + (C - q)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + (B - q - i) + l1 + d + 4096
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = X
	Y = aJ
B:
	Z = c - i
	if Z != 0 {
		goto C
	}
D:
	aa = D - i
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa + l1 + d
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = Fn3128(m, aK, ab, l1+(aa-ab)+d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ac == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aM&16 == 0 {
		goto F
	}
	E = ad
G:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+44)))
	if aP&1 != 0 {
		goto H
	}
	af = E
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l0, af, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto J
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aW
	b = c + 1
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(c+(z-h)) <= uint32(y) {
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = Fn3535(m, o, l1+(y-h-o)+d+4096)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto s
	}
	Q = p + (z - o)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + (y - o - h) + l1 + d + 4096
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = Q
	R = aE
L:
	S = c - h
	if S != 0 {
		goto M
	}
N:
	T = A - h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T + l1 + d
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = Fn3128(m, aF, U, l1+(T-U)+d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if V == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2528
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	b = c + 1
	goto b
K:
	A = z
	R = h
	goto L
a:
	return 0
M:
	base.MemoryCopy(m, A, R, S)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
A:
	D = C
	Y = i
	goto B
C:
	base.MemoryCopy(m, D, Y, Z)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
F:
	Fn3370(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = aO
	goto G
H:
	Fn3371(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = aR
	goto I
J:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aV == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
t:
	l = G
	ah = f
	goto u
v:
	base.MemoryCopy(m, l, ah, ai)
	goto w
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ak
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, a2, ak, 14)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+44))
	*(*int32)(unsafe.Add(a, uint32(al)+44)) = a4 | 4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = Fn3128(m, a5, am, a6-am)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if an == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = an
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a9&16 == 0 {
		goto Q
	}
	H = ao
R:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+44)))
	if bc&1 != 0 {
		goto S
	}
	ap = H
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, l0, ap, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g == 0 {
		goto U
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bj
	b = l2
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
Q:
	Fn3370(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = bb
	goto R
S:
	Fn3371(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = be
	goto T
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bi == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
y:
	v = l + (x - f)
	goto z
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = aw + n - N + 4096
	w = Fn3535(m, N, ax)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + ax
	ay = w + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ay
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	az = bt
	O = ay
	goto l
m:
	base.MemoryCopy(m, O, az, n)
	goto n
}
func Fn3447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, aD, aE, c, y, b, aF, z, A, g, n, o, aG, U, aH, B int32
	var V, W, X, aI, Y, Z, aJ, aa, aK, C, D, h, p, q, aL, ab int32
	var aM, E, ac, ad, ae, aN, af, ag, aO, ah, aP, F, G, i, r, s int32
	var aQ, ai, aR, H, aj, ak, al, aS, am, an, aT, I, aU, aV, aW, aX int32
	var J, aY, aZ, a0, ao, a1, a2, e, a3, a4, a5, a6, a7, ap, a8, a9 int32
	var K, L, f, t, u, ba, aq, bb, k, ar, as, at, au, N, av, v int32
	var bc, w, bd, be, bf, bg, aw, ax, ay, bh, O, P, az, Q, l, R int32
	var aA, x, bi, aB, bj, aC, S, d, bk int32
	var j int64
	T = 0
	aD = m.G0
	m.G0 = aD - 32
	aE = m.G0
	if aE < T {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto d
	}
	c = T
	y = l1
e:
	b = l1 + c
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aF {
	case 0:
		goto f
	default:
	case 9, 10, 12, 13, 32:
		goto g
	case 47:
		goto h
	case 62:
		goto i
	}
j:
	aw = 1
	ax = c + aw
	ay = l1 + ax
	if ay != l2 {
		c = ax
		y = y + aw
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = bh
	P = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = P - O
	if uint32(az) < uint32(Q+l) {
		goto l
	}
	aC = O
	S = Q
m:
	if l != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = S + l
	d = P
a:
	bk = m.G0
	m.G0 = bk + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
d:
	O = l1
	P = l1
	goto k
f:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if a6 == 1 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(L-f)) <= uint32(K) {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = Fn3535(m, t, b+(K-f-t)+4096)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto r
	}
	aq = u + (L - t)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + (K - t - f) + l1 + c + 4096
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = aq
	ar = bb
x:
	as = b - f
	if as != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	at = b + (k - f)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(at+3) <= uint32(au) {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = au - N + 4099
	v = Fn3535(m, N, av)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + av
	w = v + (k - N - f) + l1 + c
B:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w + 3
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bf, b, 45)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(G-i)) <= uint32(F) {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = Fn3535(m, r, l1+(F-i-r)+c+4096)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto s
	}
	ai = s + (G - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + (F - r - i) + l1 + c + 4096
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = ai
	aj = aR
D:
	ak = b - i
	if ak != 0 {
		goto E
	}
F:
	al = H - i
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = al + l1 + c
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = Fn3540(m, aS, am, l1+(al-am)+c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if an == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+28))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aV&16 == 0 {
		goto H
	}
	J = I
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if aY&1 != 0 {
		goto J
	}
	ao = J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, l0, ao, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto L
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a5
	d = b + 1
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(D-h)) <= uint32(C) {
		goto M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = Fn3535(m, p, l1+(C-h-p)+c+4096)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto t
	}
	ab = q + (D - p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + (C - p - h) + l1 + c + 4096
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = ab
	ac = aM
N:
	ad = b - h
	if ad != 0 {
		goto O
	}
P:
	ae = E - h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae + l1 + c
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ag = Fn3540(m, aN, af, l1+(ae-af)+c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if ag == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2548
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = b
	d = b + 1
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(A-g)) <= uint32(z) {
		goto R
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = Fn3535(m, n, l1+(z-g-n)+c+4096)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	if o == 0 {
		goto u
	}
	U = o + (A - n)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o + (z - n - g) + l1 + c + 4096
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = U
	V = aH
S:
	W = b - g
	if W != 0 {
		goto T
	}
U:
	X = B - g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X + l1 + c
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = Fn3540(m, aI, Y, l1+(X-Y)+c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if Z == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = b
	d = b + 1
	goto a
R:
	B = A
	V = g
	goto S
b:
	return 0
T:
	base.MemoryCopy(m, B, V, W)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
M:
	E = D
	ac = h
	goto N
O:
	base.MemoryCopy(m, E, ac, ad)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
C:
	H = G
	aj = i
	goto D
E:
	base.MemoryCopy(m, H, aj, ak)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
H:
	Fn3370(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = aX
	goto I
J:
	Fn3371(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = a0
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto a
	}
	d = l2
	goto a
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ap
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, a8, ap, 16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	d = l2
	goto a
w:
	k = L
	ar = f
	goto x
y:
	base.MemoryCopy(m, k, ar, as)
	goto z
A:
	w = k + (y - f)
	goto B
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az + l - R + 4096
	x = Fn3535(m, R, aA)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aA
	aB = x + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aC = bj
	S = aB
	goto m
n:
	base.MemoryCopy(m, S, aC, l)
	goto o
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, q, U, V, W, X, Y, Z, B, bt, bu, aa, ab, C, D int32
	var E, ac, b, c, e, d, ad, bv, r, h, ae, bw, af, ag, ah, ai int32
	var aj, ak, F, bx, by, al, am, s, an, bz, bA, G, ao, bB, H, t int32
	var u, ap, aq, ar, as, at, au, I, bC, bD, av, aw, ax, bE, ay, az int32
	var aA, aB, aC, aD, J, bF, bG, aE, aF, v, aG, bH, bI, K, aH, bJ int32
	var aI, aJ, aK, aL, aM, aN, L, bK, bL, aO, aP, w, aQ, bM, bN, N int32
	var aR, bO, bP, O, aS, aT, aU, aV, aW, aX, P, bQ, bR, aY, aZ, Q int32
	var a0, a1, x, a2, a3, bS, bT, i, bU, R, a4, a5, a6, a7, a8, a9 int32
	var S, bV, bW, ba, bb, y, bc, bX, bY, bd, z, be, bf, bZ, b0, bg int32
	var bh, j, k, bi, l, n, b1, bj, bk, bl, bm, bn, bo, bp, T, b2 int32
	var b3, bq, br, A, bs, b4, b5, f, g int32
	o = l1 << 1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(o) {
		goto j
	}
	C = q
	D = p
k:
	if l1 != 0 {
		goto l
	}
	l = C
	n = D
m:
	if l3 == 0 {
		f = l
		g = n
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 0 {
		f = l
		g = n
		goto a
	}
	if uint32(n-l) <= 2 {
		goto n
	}
	A = l
	bs = n
o:
	b4 = 66
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(b4)
	b5 = 10267
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(b5)
	f = A + 3
	g = bs
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return
j:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	V = 1
	W = p - U - 16
	X = int32(uint32(W) >> (uint(V) % 32))
	if uint32(o) < uint32(X) {
		goto p
	}
	Y = o
q:
	Z = Y + W
	B = Fn9507(m, U, V, Z, 17)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if B == 0 {
		f = q
		g = p
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	aa = 16
	ab = B + aa
	C = ab + (q - bu) - aa
	D = Z + ab
	goto k
p:
	Y = X
	goto q
b:
	return
l:
	E = l0
	ac = l1
	b = C
	c = D
	e = o + 2
r:
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(d) <= 1119 {
		goto s
	}
	if d == 8254 {
		ae = 126
		goto t
	}
	if uint32(d+-8192) <= 4351 {
		r = d<<1 + 22072672
		goto e
	}
	if uint32(d-19968) <= 20991 {
		r = d<<1 + 22057824
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(d) < uint32(ad) {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(bv) <= uint32(d) {
		goto f
	}
	r = (d-ad)<<1 + 22139744
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if h != 0 {
		goto u
	}
f:
	if 65292 < d {
		goto v
	}
	if d == 0 {
		goto w
	}
	if d != 165 {
		goto x
	}
	ae = 92
t:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw != 1 {
		goto y
	}
	G = b
	ao = c
z:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ae)
	j = G + 1
	k = ao
d:
	bi = ac - 1
	if bi != 0 {
		E = E + 4
		ac = bi
		b = j
		c = k
		e = e - 2
		goto r
	}
	l = j
	n = k
	goto m
g:
	j = bg + 2
	k = bh
	goto d
c:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bU != 3 {
		goto A
	}
	z = b
	be = c
B:
	bf = 127
	bZ = i & bf
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(bZ)
	b0 = int32(uint32(i)>>8) & bf
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b0)
	bg = z
	bh = be
	goto g
C:
	i = 8514
	goto c
D:
	if uint32((h-161)&65535) <= 62 {
		goto E
	}
	if uint32(h) <= 32895 {
		i = h
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP != 4 {
		goto F
	}
	x = b
	a2 = c
G:
	a3 = 127
	bS = h & a3
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(bS)
	bT = int32(uint32(h)>>8) & a3
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bT)
	bg = x
	bh = a2
	goto g
h:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE != 0 {
		goto H
	}
	K = b
	aH = c
I:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ax)
	j = K + 1
	k = aH
	goto d
u:
	if 127 < uint32(h) {
		goto D
	}
	ax = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, d, 2741, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	H = e - 4
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(H) <= uint32(t-u) {
		j = u
		k = t
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aq = 1
	ar = t - ap - 16
	as = int32(uint32(ar) >> (uint(aq) % 32))
	if uint32(H) < uint32(as) {
		goto J
	}
	at = H
K:
	au = at + ar
	I = Fn9507(m, ap, aq, au, 17)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if I == 0 {
		f = u
		g = t
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	av = 16
	aw = I + av
	j = aw + (u - bD) - av
	k = aw + au
	goto d
x:
	if d == 8741 {
		goto C
	}
	goto i
v:
	switch d - 65504 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	if d != 65293 {
		goto O
	}
	i = 8541
	goto c
s:
	r = d<<1 + 22086816
	goto e
w:
	ax = 0
	goto h
y:
	if uint32(c-b) < uint32(e) {
		goto P
	}
	s = b
	an = c
Q:
	bz = 74
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bz)
	bA = 10267
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	G = s + 3
	ao = an
	goto z
P:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ag = 1
	ah = c - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(e) < uint32(ai) {
		goto R
	}
	aj = e
S:
	ak = aj + ah
	F = Fn9507(m, af, ag, ak, 17)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if F == 0 {
		f = b
		g = c
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = F
	al = 16
	am = F + al
	s = am + (b - by) - al
	an = am + ak
	goto Q
R:
	aj = ai
	goto S
N:
	i = 8780
	goto c
M:
	i = 8562
	goto c
L:
	i = 8561
	goto c
O:
	if d != 65340 {
		goto i
	}
	i = 8512
	goto c
J:
	at = as
	goto K
H:
	if uint32(c-b) < uint32(e) {
		goto T
	}
	v = b
	aG = c
U:
	bH = 66
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bH)
	bI = 10267
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	K = v + 3
	aH = aG
	goto I
T:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	az = 1
	aA = c - ay - 16
	aB = int32(uint32(aA) >> (uint(az) % 32))
	if uint32(e) < uint32(aB) {
		goto V
	}
	aC = e
W:
	aD = aC + aA
	J = Fn9507(m, ay, az, aD, 17)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if J == 0 {
		f = b
		g = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	aE = 16
	aF = J + aE
	v = aF + (b - bG) - aE
	aG = aF + aD
	goto U
V:
	aC = aB
	goto W
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ != 2 {
		goto X
	}
	N = b
	aR = c
Y:
	bO = h & 127
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bO)
	j = N + 1
	k = aR
	goto d
X:
	if uint32(c-b) < uint32(e) {
		goto Z
	}
	w = b
	aQ = c
aa:
	bM = 73
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(bM)
	bN = 10267
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	N = w + 3
	aR = aQ
	goto Y
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aJ = 1
	aK = c - aI - 16
	aL = int32(uint32(aK) >> (uint(aJ) % 32))
	if uint32(e) < uint32(aL) {
		goto ab
	}
	aM = e
ac:
	aN = aM + aK
	L = Fn9507(m, aI, aJ, aN, 17)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if L == 0 {
		f = b
		g = c
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	aO = 16
	aP = L + aO
	w = aP + (b - bL) - aO
	aQ = aP + aN
	goto aa
ab:
	aM = aL
	goto ac
F:
	O = e + 2
	if uint32(c-b) < uint32(O) {
		goto ad
	}
	Q = b
	a0 = c
ae:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1143481371
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a1
	x = Q + a1
	a2 = a0
	goto G
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aT = 1
	aU = c - aS - 16
	aV = int32(uint32(aU) >> (uint(aT) % 32))
	if uint32(O) < uint32(aV) {
		goto af
	}
	aW = O
ag:
	aX = aW + aU
	P = Fn9507(m, aS, aT, aX, 17)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if P == 0 {
		f = b
		g = c
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aY = 16
	aZ = P + aY
	Q = aZ + (b - bR) - aY
	a0 = aZ + aX
	goto ae
af:
	aW = aV
	goto ag
A:
	R = e + 1
	if uint32(c-b) < uint32(R) {
		goto ah
	}
	y = b
	bc = c
ai:
	bX = 66
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(bX)
	bY = 9243
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bY)
	bd = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bd
	z = y + bd
	be = bc
	goto B
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a5 = 1
	a6 = c - a4 - 16
	a7 = int32(uint32(a6) >> (uint(a5) % 32))
	if uint32(R) < uint32(a7) {
		goto aj
	}
	a8 = R
ak:
	a9 = a8 + a6
	S = Fn9507(m, a4, a5, a9, 17)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if S == 0 {
		f = b
		g = c
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	ba = 16
	bb = S + ba
	y = bb + (b - bW) - ba
	bc = bb + a9
	goto ai
aj:
	a8 = a7
	goto ak
n:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bk = 1
	bl = 3
	bm = n - bj - 16
	bn = int32(uint32(bm) >> (uint(bk) % 32))
	if uint32(bn) <= uint32(bl) {
		goto al
	}
	bo = bn
am:
	bp = bo + bm
	T = Fn9507(m, bj, bk, bp, 17)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if T == 0 {
		f = l
		g = n
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = T
	bq = 16
	br = T + bq
	A = br + (l - b3) - bq
	bs = bp + br
	goto o
al:
	bo = bl
	goto am
}
func Fn4505(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, ab, ac, ad, z, k, ae, A, af, aJ, i, B, l, C, ag int32
	var n, D, h, aK, o, aL, E, F, G, aM, ah, ai, aN, aj, H, ak int32
	var I, p, aO, al, q, aP, J, aQ, r, K, s, aR, L, j, am, N int32
	var an, ao, O, aS, ap, P, t, aT, Q, R, aq, S, T, U, ar, as int32
	var f, aU, at, au, av, u, aV, aw, ax, V, v, ay, W, az, X, aA int32
	var Y, Z, aa, aB, aC, g, aD, aW, aE, aF, aG, w, aX, x, y, aH int32
	var a, b, aI int32
	_ = aM
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	ab = e - d
	if ab <= 1 {
		goto j
	}
k:
	ac = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	switch ac - 34 {
	case 0:
		goto l
	case 1, 3, 4, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto m
	case 2:
		goto n
	case 5:
		goto o
	case 11:
		goto p
	case 13:
		goto q
	case 24:
		goto r
	case 29:
		goto s
	case 35, 67:
		goto t
	default:
	}
	if ac == 0 {
		goto b
	}
m:
	ad = 6
	z = d + 1
	if uint32(e) <= uint32(z) {
		a = z
		b = ad
		goto a
	}
	k = z
u:
	ae = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	switch ae - 34 {
	case 0, 2, 5, 11, 13, 24, 29, 35, 67:
		goto d
	case 1, 3, 4, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto v
	default:
	}
	if ae == 0 {
		goto d
	}
v:
	A = k + 1
	if uint32(A) < uint32(e) {
		k = A
		goto u
	}
	a = A
	b = ad
a:
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = a
	aI = b
w:
	return aI
j:
	if uint32(e-1) <= uint32(d) {
		aI = 6
		goto w
	}
	goto k
b:
	aH = 1
	a = d + aH
	b = aH
	goto a
c:
	if y == 0 {
		goto b
	}
	a = x
	b = 1
	goto a
l:
	X = d + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = X
	aA = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aA == 0 {
		goto b
	}
	Y = X
	Z = 0
	aa = X
	aB = aA
x:
	aC = aB & 255
	if aC != 34 {
		goto y
	}
	g = aa + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = g
	if uint32(e) <= uint32(g) {
		goto z
	}
	aD = 1
	aW = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if aW != 34 {
		a = g
		b = aD
		goto a
	}
	aE = g
	aF = aD
	aG = g
A:
	w = aG + 1
	if uint32(e) <= uint32(w) {
		goto B
	}
	aX = int32(*(*uint8)(unsafe.Add(c, uint32(w))))
	Y = aE
	Z = aF
	aa = w
	aB = aX
	goto x
n:
	*(*int32)(unsafe.Add(c, uint32(l0))) = d + 1
	aw = int32(*(*int8)(unsafe.Add(c, uint32(d)+1)))
	if aw < 0 {
		goto e
	}
	switch aw&255 - 36 {
	case 0:
		az = d
		goto f
	default:
		goto b
	case 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto e
	}
o:
	R = d + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = R
	aq = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aq == 0 {
		goto b
	}
	S = R
	T = 0
	U = R
	ar = aq
C:
	as = ar & 255
	if as != 39 {
		goto D
	}
	f = U + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = f
	if uint32(e) <= uint32(f) {
		goto E
	}
	aU = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if aU != 39 {
		goto F
	}
	at = f
	au = 2
	av = f
G:
	u = av + 1
	if uint32(e) <= uint32(u) {
		goto H
	}
	aV = int32(*(*uint8)(unsafe.Add(c, uint32(u))))
	S = at
	T = au
	U = u
	ar = aV
	goto C
p:
	aS = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aS != 45 {
		goto b
	}
	ap = 6
	P = d + 2
	if uint32(e) <= uint32(P) {
		a = P
		b = ap
		goto a
	}
	t = P
I:
	aT = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	if aT != 10 {
		goto J
	}
	a = t
	b = 1
	goto a
q:
	aQ = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aQ != 42 {
		goto b
	}
	r = 6
	K = d + 2
	if uint32(e) <= uint32(K) {
		a = K
		b = r
		goto a
	}
	s = K
K:
	aR = int32(*(*uint8)(unsafe.Add(c, uint32(s))))
	if aR != 42 {
		ao = s
		goto g
	}
	L = s + 1
	if uint32(e) <= uint32(L) {
		a = L
		b = r
		goto a
	}
	j = L
L:
	am = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if am == 42 {
		goto M
	}
	if am != 47 {
		ao = j
		goto g
	}
	an = 1
	a = j + an
	b = an
	goto a
r:
	aN = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	switch aN - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto N
	case 10:
		goto O
	default:
		goto b
	}
s:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	aM = base.B2i32(G == 63)
	if G == 63 {
		goto P
	}
	ah = d + 1
Q:
	if G == 63 {
		goto R
	}
	ai = 3
S:
	a = ah
	b = ai
	goto a
t:
	af = d + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = af
	aJ = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aJ != 39 {
		goto b
	}
	i = af
	B = 0
T:
	l = 6
	C = i + 1
	if uint32(e) <= uint32(C) {
		goto U
	}
	ag = C
	n = i
V:
	D = int32(*(*uint8)(unsafe.Add(c, uint32(n)+1)))
	if D != 92 {
		goto W
	}
	o = n + 2
	if uint32(e) <= uint32(o) {
		goto X
	}
	aL = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if aL != 0 {
		E = o
		goto h
	}
	x = i
	y = B
	goto c
Y:
	a = k
	b = 1
	goto a
d:
	goto Y
U:
	a = C
	b = l
	goto a
Z:
	a = F
	b = l
	goto a
h:
	F = E + 1
	if uint32(F) < uint32(e) {
		ag = F
		n = E
		goto V
	}
	goto Z
W:
	if D == 0 {
		goto aa
	}
	if D != 39 {
		E = ag
		goto h
	}
	h = n + 2
	*(*int32)(unsafe.Add(c, uint32(l0))) = h
	if uint32(e) <= uint32(h) {
		a = h
		b = l
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if aK != 39 {
		a = h
		b = 1
		goto a
	}
	i = h
	B = 3
	goto T
aa:
	x = i
	y = B
	goto c
X:
	a = o
	b = l
	goto a
P:
	ah = d + 2
	goto Q
R:
	ai = 4
	goto S
ab:
	a = p
	b = 2
	goto a
ac:
	q = H
ad:
	aP = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	if aP == 58 {
		goto ae
	}
	a = q
	b = 1
	goto a
N:
	ak = 6
	I = d + 2
	if uint32(e) <= uint32(I) {
		a = I
		b = ak
		goto a
	}
	p = I
af:
	aO = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	switch aO - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto ag
	default:
		goto ab
	}
O:
	aj = 6
	H = d + 2
	if uint32(e) <= uint32(H) {
		a = H
		b = aj
		goto a
	}
	goto ac
ah:
	a = d + ab
	b = ak
	goto a
ag:
	al = p + 1
	if al != e {
		p = al
		goto af
	}
	goto ah
ae:
	J = q + 1
	if uint32(J) < uint32(e) {
		q = J
		goto ad
	}
	a = J
	b = aj
	goto a
ai:
	a = O
	b = r
	goto a
g:
	O = ao + 1
	if uint32(O) < uint32(e) {
		s = O
		goto K
	}
	goto ai
M:
	N = j + 1
	if uint32(N) < uint32(e) {
		j = N
		goto L
	}
	a = N
	b = r
	goto a
J:
	Q = t + 1
	if uint32(Q) < uint32(e) {
		t = Q
		goto I
	}
	a = Q
	b = ap
	goto a
F:
	a = f
	b = 1
	goto a
D:
	if as == 0 {
		x = S
		y = T
		goto c
	}
	at = S
	au = T
	av = U
	goto G
E:
	a = f
	b = 6
	goto a
H:
	a = u
	b = 6
	goto a
f:
	a = az + 2
	b = 5
	goto a
e:
	ax = 6
	V = d + 2
	if uint32(e) <= uint32(V) {
		a = V
		b = ax
		goto a
	}
	v = V
aj:
	ay = int32(*(*int8)(unsafe.Add(c, uint32(v))))
	if ay < 0 {
		goto i
	}
	switch ay&255 - 36 {
	case 0:
	default:
		goto b
	case 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto i
	}
	az = v - 1
	goto f
i:
	W = v + 1
	if uint32(W) < uint32(e) {
		v = W
		goto aj
	}
	a = W
	b = ax
	goto a
z:
	a = g
	b = 6
	goto a
y:
	if aC == 0 {
		x = Y
		y = Z
		goto c
	}
	aE = Y
	aF = Z
	aG = aa
	goto A
B:
	a = w
	b = 6
	goto a
}
func Fn7567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var bX, d, bY, aI, aJ, aK, v, aL, C, S, aM, bZ, T, U, aN, aO int32
	var aP, D, aQ, V, w, b0, E, aR, W, i, aS, aT, aU, b1, X, b2 int32
	var Y, b3, Z, b4, b5, b6, aV, x, aW, b7, aX, aa, b8, b9, ca, aY int32
	var cb, aZ, a0, cc, ab, cd, a1, c, f, ce, cf, cg, y, ch, ci, j int32
	var cj, a2, a3, a4, a5, ck, cl, ac, a6, cm, b, g, h, z, a7, ad int32
	var a8, cn, a9, co, ba, bb, ae, bc, bd, F, be, bf, bg, e, bh, bi int32
	var af, k, ag, l, ah, cp, cq, ai, bj, bk, bl, G, H, cr, cs, ct int32
	var bm, bn, cu, cv, bo, cw, cx, cy, aj, cz, cA, cB, A, ak, bp, cC int32
	var cD, al, cE, cF, cG, bq, am, an, br, cH, cI, cJ, bs, bt, ao, n int32
	var ap, o, aq, cK, cL, ar, bu, bv, bw, I, J, cM, cN, cO, cP, K int32
	var cQ, bx, by, as, p, at, q, au, cR, cS, av, bz, bA, bB, L, N int32
	var cT, cU, cV, cW, bC, cX, bD, cY, bE, aw, cZ, ax, c0, bF, bG, ay int32
	var r, az, s, aA, c1, c2, aB, bH, bI, bJ, O, P, c3, c4, c5, bK int32
	var bL, aC, t, aD, u, aE, c6, c7, aF, bM, bN, bO, Q, R, c8, c9 int32
	var da, bP, bQ, db, dc, bR, dd, de, df, aG, dg, dh, bS, di, bT, dj int32
	var bU, dk, dl, dm, dn, do, bV, dp, aH, dq, B, bW int32
	_, _, _ = b4, b9, dm
	bX = m.G0
	d = bX - 32
	m.G0 = d
	if l5 == 0 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	switch bY - 10 {
	case 0, 3:
		goto d
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l6)))
	aJ = l5 + aI
	aK = aJ - 1
	if 0 < aI {
		goto u
	}
	S = aK
	aM = aJ
v:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = S
	U = bZ
	aN = aM
w:
	aO = U & 255
	if base.B2i32(aO != 32)&base.B2i32(aO != 9) != 0 {
		w = aN
		goto e
	}
	aP = T - 1
	if uint32(aP) < uint32(l5) {
		w = T
		goto e
	}
	D = aP
x:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(aQ != 32)&base.B2i32(aQ != 9) != 0 {
		goto y
	}
	V = D - 1
	if uint32(l5) <= uint32(V) {
		D = V
		goto x
	}
	w = V + 1
e:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(b0)
	E = w - l5
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	aR = U & 255
	if base.B2i32(aR != 32)&base.B2i32(aR != 9) != 0 {
		goto l
	}
	if E != 0 {
		goto l
	}
	B = 1
c:
	m.G0 = d + 32
	return B
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab != 0 {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, _consts[15]))
	b = cm
m:
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = Fn28008(m, g, 58, h)
	a = m.M
	if z != 0 {
		goto A
	}
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(do)
	bV = 0
	Fn9222(m, l0, l2, l3, 62, 9291483, bV)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aH = bV
n:
	Fn9443(m, b)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	B = aH
	goto c
B:
	T = v
	U = aL
	aN = v + 1
	goto w
u:
	v = aK
C:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aL - 10 {
	case 0, 3:
		goto D
	default:
		goto B
	}
E:
	S = C
	aM = C + 1
	goto v
D:
	C = v - 1
	if uint32(l5) <= uint32(C) {
		v = C
		goto C
	}
	goto E
y:
	w = D + 1
	goto e
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if base.B2i32(W != 32)&base.B2i32(W != 9) != 0 {
		goto d
	}
	i = 0
	aS = W
F:
	aT = aS & 255
	if base.B2i32(aT != 32)&base.B2i32(aT != 9) == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	if X == 0 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = b2 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(Y) < uint32(b3) {
		aV = X
		x = Y
		goto I
	}
	Z = Y
J:
	b4 = Fn11745(m, l4, Z, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aV = b6
	x = Z
I:
	aW = E - i
	b7 = 32
	*(*uint8)(unsafe.Add(a, uint32(aV+x+15))) = uint8(b7)
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = x
	aa = x + E - i
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(b8) <= uint32(aa) {
		goto K
	}
	aZ = aX
	a0 = x
L:
	if aW != 0 {
		goto M
	}
N:
	cc = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = aa
	B = 1
	goto c
G:
	aU = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+i+aU))))
	i = i + aU
	aS = b1
	goto F
H:
	Z = 1
	goto J
a:
	return 0
K:
	b9 = Fn11745(m, l4, aa, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	cb = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = aY
	a0 = cb
	goto L
M:
	base.MemoryCopy(m, aZ+a0+16, l5+i, aW)
	goto N
z:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+cd)+16)) = uint8(a1)
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != 0 {
		goto O
	}
	a6 = a1
P:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = a6
	goto m
O:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(ce) <= uint32(f) {
		goto Q
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cf&64 != 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg != 1 {
		goto o
	}
	y = Fn9495(m, c, 1, f, 24)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	ci = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ci & -513
	ac = y
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = f
	a6 = ac
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = c
	goto m
o:
	j = Fn9490(m, f&-8+24)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) < uint32(a2) {
		goto R
	}
	a3 = a2
S:
	a4 = a3 + 1
	if a4 != 0 {
		goto T
	}
U:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ck&64 != 0 {
		ac = j
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cl - 1
	ac = j
	goto p
R:
	a3 = f
	goto S
T:
	a5 = 16
	base.MemoryCopy(m, j+a5, c+a5, a4)
	goto U
A:
	a7 = b + 17
	if uint32(a7) < uint32(z) {
		goto V
	}
W:
	bb = 1
	ae = z + bb
	if uint32(h+g-bb) <= uint32(ae) {
		e = ae
		goto q
	}
	bc = h + b
	bd = bc - z + 14
	F = ae
X:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(be != 32)&base.B2i32(be != 9) != 0 {
		e = F
		goto q
	}
	bf = 1
	bg = bd - bf
	if bg != 0 {
		bd = bg
		F = F + bf
		goto X
	}
	e = bc + 15
q:
	if uint32(h) < 9 {
		goto b
	}
	bh = 9158876
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bi != 0 {
		goto Y
	}
	bl = bh
Z:
	G = bl
	H = 0
f:
	cr = Fn27873(m, H)
	a = m.M
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ct = Fn27873(m, cs)
	a = m.M
	if cr-ct == 0 {
		goto aa
	}
	if uint32(h) < 13 {
		goto b
	}
	bs = 9159217
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bt != 0 {
		goto ab
	}
	bw = bs
ac:
	I = bw
	J = 0
g:
	cM = Fn27873(m, J)
	a = m.M
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cO = Fn27873(m, cN)
	a = m.M
	if cM-cO == 0 {
		goto ad
	}
	if uint32(h) < 15 {
		goto b
	}
	bx = 9159038
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if by != 0 {
		goto ae
	}
	bB = bx
af:
	L = bB
	N = 0
h:
	cT = Fn27873(m, N)
	a = m.M
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cV = Fn27873(m, cU)
	a = m.M
	if cT-cV == 0 {
		goto ag
	}
	if uint32(h) < 18 {
		goto b
	}
	bF = 9159072
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bG != 0 {
		goto ah
	}
	bJ = bF
ai:
	O = bJ
	P = 0
i:
	c3 = Fn27873(m, P)
	a = m.M
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	c5 = Fn27873(m, c4)
	a = m.M
	if c3-c5 != 0 {
		goto b
	}
	bK = 8930525
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bL != 0 {
		goto aj
	}
	bO = bK
ak:
	Q = bO
	R = 0
j:
	c8 = Fn27873(m, R)
	a = m.M
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	da = Fn27873(m, c9)
	a = m.M
	if c8-da|l3&512 != 0 {
		goto b
	}
	if l2 == 0 {
		goto r
	}
	bP = 8625734
	bQ = 8866025
	db = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dc = Fn28022(m, bP)
	a = m.M
	bR = Fn11258(m, db, bP, dc)
	a = m.M
	if bR == 0 {
		goto al
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bR)))
	de = Fn28022(m, bQ)
	a = m.M
	df = Fn11258(m, dd, bQ, de)
	a = m.M
	aG = df
am:
	if aG == 0 {
		goto r
	}
	dg = Fn11668(m, aG)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto b
	}
r:
	bS = *(*int32)(unsafe.Add(a, uint32(l9)))
	if bS != 0 {
		goto an
	}
s:
	bT = 0
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	bU = Fn9154(m, 8721589, bT, dj&1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = bU
	if bU != 0 {
		aH = bT
		goto n
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	dl = *(*int32)(unsafe.Add(a, uint32(l8)))
	dm = Fn11308(m, dl, d+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	B = 0
	goto c
V:
	ad = a7
ao:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(a8 != 32)&base.B2i32(a8 != 9) == 0 {
		goto ap
	}
	ba = ad + 1
	if ba != z {
		ad = ba
		goto ao
	}
	goto W
ap:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(cn)
	a9 = 0
	Fn9222(m, l0, l2, l3, 62, 9291539, a9)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aH = a9
	goto n
Y:
	af = b + 17
	k = bh
	ag = 8
	l = bi
aq:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		G = k
		H = l
		goto f
	}
	if ag == 0 {
		G = k
		H = l
		goto f
	}
	if l != ah {
		goto ar
	}
as:
	ai = 1
	bj = k + ai
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bk != 0 {
		af = af + ai
		k = bj
		ag = ag - ai
		l = bk
		goto aq
	}
	bl = bj
	goto Z
ar:
	cp = Fn27873(m, l)
	a = m.M
	cq = Fn27873(m, ah)
	a = m.M
	if cp != cq {
		G = k
		H = l
		goto f
	}
	goto as
aa:
	if l2 == 0 {
		goto t
	}
	bm = 8625734
	bn = 8663884
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cv = Fn28022(m, bm)
	a = m.M
	bo = Fn11258(m, cu, bm, cv)
	a = m.M
	if bo == 0 {
		goto at
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bo)))
	cx = Fn28022(m, bn)
	a = m.M
	cy = Fn11258(m, cw, bn, cx)
	a = m.M
	aj = cy
au:
	if aj == 0 {
		goto t
	}
	cz = Fn11668(m, aj)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(cz)
k:
	A = Fn28022(m, e)
	a = m.M
	if uint32(A) <= 8182 {
		goto av
	}
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+8)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(d))) = 8182
	Fn9222(m, l0, l2, l3, 62, 8541769, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	B = 0
	goto c
t:
	if l7&-4 == 300 {
		goto k
	}
	if uint32(l7-307) < 2 {
		goto k
	}
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l9)+9)) = uint8(cB)
	goto k
at:
	aj = 0
	goto au
av:
	ak = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	if ak == 0 {
		goto aw
	}
	al = A + 1
	cE = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	if uint32(A) < uint32(cE) {
		an = al
		br = ak
		goto ax
	}
	cF = Fn9491(m, ak, al)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bq = al
	am = cF
ay:
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = am
	an = bq
	br = am
ax:
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = A
	if an == 0 {
		goto b
	}
	base.MemoryCopy(m, br, e, an)
	goto b
aw:
	bp = A + 1
	cC = Fn9490(m, bp)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bq = bp
	am = cC
	goto ay
ab:
	ao = b + 17
	n = bs
	ap = 12
	o = bt
az:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aq == 0 {
		I = n
		J = o
		goto g
	}
	if ap == 0 {
		I = n
		J = o
		goto g
	}
	if o != aq {
		goto aA
	}
aB:
	ar = 1
	bu = n + ar
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bv != 0 {
		ao = ao + ar
		n = bu
		ap = ap - ar
		o = bv
		goto az
	}
	bw = bu
	goto ac
aA:
	cK = Fn27873(m, o)
	a = m.M
	cL = Fn27873(m, aq)
	a = m.M
	if cK != cL {
		I = n
		J = o
		goto g
	}
	goto aB
ad:
	if l2 == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cP == 0 {
		goto b
	}
	K = 0
	Fn9239(m, l2, 4, K, e, K, K, K)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
ae:
	as = b + 17
	p = bx
	at = 14
	q = by
aC:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		L = p
		N = q
		goto h
	}
	if at == 0 {
		L = p
		N = q
		goto h
	}
	if q != au {
		goto aD
	}
aE:
	av = 1
	bz = p + av
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bA != 0 {
		as = as + av
		p = bz
		at = at - av
		q = bA
		goto aC
	}
	bB = bz
	goto af
aD:
	cR = Fn27873(m, q)
	a = m.M
	cS = Fn27873(m, au)
	a = m.M
	if cR != cS {
		L = p
		N = q
		goto h
	}
	goto aE
ag:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 9 < uint32((cW-48)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bC = Fn28006(m, e, d+16, 10)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bD == 0 {
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if cY != 0 {
		goto b
	}
	bE = 2147483647
	if uint32(bE) <= uint32(bC) {
		goto aF
	}
	aw = bC
aG:
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = aw
	if l2 == 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cZ == 0 {
		goto b
	}
	ax = 0
	Fn9239(m, l2, 5, ax, g, ax, ax, aw)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
aF:
	aw = bE
	goto aG
ah:
	bW = 17
	ay = b + bW
	r = bF
	az = bW
	s = bG
aH:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aA == 0 {
		O = r
		P = s
		goto i
	}
	if az == 0 {
		O = r
		P = s
		goto i
	}
	if s != aA {
		goto aI
	}
aJ:
	aB = 1
	bH = r + aB
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bI != 0 {
		ay = ay + aB
		r = bH
		az = az - aB
		s = bI
		goto aH
	}
	bJ = bH
	goto ai
aI:
	c1 = Fn27873(m, s)
	a = m.M
	c2 = Fn27873(m, aA)
	a = m.M
	if c1 != c2 {
		O = r
		P = s
		goto i
	}
	goto aJ
aj:
	aC = e + 1
	t = bK
	aD = 6
	u = bL
aK:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 0 {
		Q = t
		R = u
		goto j
	}
	if aD == 0 {
		Q = t
		R = u
		goto j
	}
	if u != aE {
		goto aL
	}
aM:
	aF = 1
	bM = t + aF
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bN != 0 {
		aC = aC + aF
		t = bM
		aD = aD - aF
		u = bN
		goto aK
	}
	bO = bM
	goto ak
aL:
	c6 = Fn27873(m, u)
	a = m.M
	c7 = Fn27873(m, aE)
	a = m.M
	if c6 != c7 {
		Q = t
		R = u
		goto j
	}
	goto aM
al:
	aG = 0
	goto am
an:
	Fn9157(m, bS)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, aD, f, aE, aF, aG, aH, aI, R, S, T, aJ, aK, x, k, b int32
	var e, H, I, U, V, W, aL, aM, j, y, u, aN, aO, J, D, aP int32
	var X, aQ, K, E, aR, Y, z, A, Z, aS, aT, aa, aU, ab, L, aV int32
	var ac, l, g, h, i, ad, F, aW, aX, B, aY, aZ, a0, a1, ae, a2 int32
	var a3, a4, a5, a6, q, G, a7, a8, N, a9, ba, af, bb, bc, ag, bd int32
	var be, bf, ah, bg, ai, aj, ak, bh, c, d, bi, bj, al, bk, bl, bm int32
	var am, bn, bo, bp, an, bq, br, bs, bt, ao, bu, bv, ap, bw, bx, aq int32
	var by, bz, bA, bB, ar, bC, bD, bE, bF, as, bG, r, n, o, s, t int32
	var at, O, v, bH, au, bI, bJ, av, bK, aw, bL, bM, P, bN, bO, bP int32
	var ax, ay, bQ, bR, bS, C, bT, az, bU, Q, bV, bW, bX, aA, bY, w int32
	var bZ, b0, aB, b1, b2, b3, aC int32
	p = 0
	aD = m.G0
	f = aD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aE == p {
		goto p
	}
	if l1 != 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch aw {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if l6 != 0 {
		goto t
	}
	C = Fn11712(m, l4, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	az = 16
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Q = Fn7944(m, l4, C+az, l0, l2+az, bU, f+12)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bW&64 != 0 {
		w = Q
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	aA = bX - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	if aA != 0 {
		w = Q
		goto e
	}
	Fn9443(m, C)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	w = Q
e:
	if w == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if b0&64 != 0 {
		goto v
	}
	aB = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aB
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = b3
x:
	m.G0 = f + 16
	return aC
p:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	aF = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aF
	aC = p
	goto x
q:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aG&64 == 0 {
		goto y
	}
z:
	if l3 == 0 {
		goto A
	}
	R = p
	S = p
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T != 0 {
		goto C
	}
	O = l4
	v = p
D:
	*(*int32)(unsafe.Add(a, uint32(l5))) = O
	bH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bH&64 != 0 {
		goto E
	}
	au = 262
F:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = au
	if v == 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bI&64 != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	av = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto b
	}
	Fn9443(m, v)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH + 1
	goto z
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	R = aI
	S = l2 + 16
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = aK
	k = 0
	b = l4
	e = p
	H = R
	I = S
	U = T
G:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if V != 6 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	j = 0
	y = aM
I:
	if l3 == 0 {
		goto J
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aN&4 != 0 {
		goto K
	}
	if uint32(k) < uint32(u) {
		goto L
	}
M:
	z = k
	A = 0
j:
	if uint32(u) <= uint32(z) {
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aS == 6 {
		goto O
	}
	aa = Fn11655(m, A)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ab = aa
	L = aa
P:
	aV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = z + 1
	g = ab
	h = aV
	i = L + 16
f:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+12))
	switch ad {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if l6 != 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e == 0 {
		goto T
	}
	q = e
U:
	G = Fn7944(m, b, q+16, y, i, h, f+12)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a4 == a8 {
		goto V
	}
	N = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a9&64 != 0 {
		c = N
		d = G
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	af = ba - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af == 0 {
		ai = N
		aj = G
		ak = q
		goto k
	}
	c = N
	d = G
c:
	if j == 0 {
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bi&64 != 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	al = bj - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto g
	}
	Fn9443(m, j)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
g:
	if g == 0 {
		goto h
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bl&64 != 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	am = bm - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto h
	}
	Fn9443(m, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
h:
	if d == 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = bv & 64
	if b == d {
		goto X
	}
	if ap != 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto l
	}
	Fn9443(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
l:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz != 0 {
		goto Y
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto m
	}
	Fn9443(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bD = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bD
	if c == 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bE&64 != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
Z:
	O = n
	v = o
	goto D
d:
	at = U - 1
	if at != 0 {
		x = x + (aJ<<1&8 ^ 24)
		k = r
		b = n
		e = o
		H = s
		I = t
		U = at
		goto G
	}
	goto Z
H:
	if V == 0 {
		r = k
		n = b
		o = e
		s = H
		t = I
		goto d
	}
	W = Fn11655(m, x)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		j = W
		y = W
		goto I
	}
a:
	return 0
J:
	l = k
	g = 0
	h = H
	i = I
	goto f
n:
	ac = 0
	l = u
	g = ac
	h = ac
	i = 9357320
	goto f
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	K = k
	E = aQ + k*24
aa:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if aR != 0 {
		z = K
		A = E
		goto j
	}
	Y = K + 1
	if Y != u {
		K = Y
		E = E + 24
		goto aa
	}
	goto n
K:
	if uint32(u) <= uint32(k) {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	J = k
	D = aO + k<<4
ab:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if aP != 0 {
		z = J
		A = D
		goto j
	}
	X = J + 1
	if u != X {
		J = X
		D = D + 16
		goto ab
	}
	goto n
N:
	Z = 0
	l = z
	g = Z
	h = Z
	i = 9357320
	goto f
O:
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = 0
	L = aT
	goto P
k:
	Fn9443(m, ak)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = ai
	d = aj
	goto c
Q:
	if j == 0 {
		goto i
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bb&64 != 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = bc - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto i
	}
	Fn9443(m, j)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
i:
	if g == 0 {
		r = l
		n = b
		o = e
		s = h
		t = i
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if be&64 != 0 {
		r = l
		n = b
		o = e
		s = h
		t = i
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = bf - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		r = l
		n = b
		o = e
		s = h
		t = i
		goto d
	}
	Fn9443(m, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	r = l
	n = b
	o = e
	s = h
	t = i
	goto d
R:
	F = 0
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	B = Fn7899(m, b, aX, i, h, l6, f+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if e == 0 {
		c = F
		d = B
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aW == aZ {
		goto ac
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&64 != 0 {
		c = F
		d = B
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		c = F
		d = B
		goto c
	}
	ai = F
	aj = B
	ak = e
	goto k
ac:
	c = e
	d = B
	goto c
S:
	a2 = Fn7900(m, b, y+16, ad, i, h, f+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = e
	d = a2
	goto c
T:
	a5 = Fn11712(m, b, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = a5
	goto U
V:
	c = q
	d = G
	goto c
W:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bo&64 != 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bp - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto o
	}
	Fn9443(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	br = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = br
	if c == 0 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bs&64 != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = bt - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
X:
	if ap == 0 {
		goto ad
	}
ae:
	r = l
	n = b
	o = c
	s = h
	t = i
	goto d
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw - 1
	goto ae
Y:
	r = l
	n = d
	o = c
	s = h
	t = i
	goto d
E:
	au = 6
	goto F
r:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if b1&64 != 0 {
		goto af
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	goto b
s:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	P = Fn7899(m, l4, bL, l2+16, bM, l6, f+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if P == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = P
	bP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bP&64 != 0 {
		goto ah
	}
	ax = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ax
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bO = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bO
	goto b
ah:
	ax = 6
	goto ai
t:
	ay = 16
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bR = Fn7900(m, l4, l0+ay, aw, l2+ay, bQ, f+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	w = bR
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bZ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bZ
	goto b
v:
	aB = 6
	goto w
af:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	goto b
}
func Fn10994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, e, aW, c, aX, aY, P, aZ, a0, r, a1, Q, a2, R, a3, a4 int32
	var a5, h, S, s, a6, a7, t, a8, a9, ba, g, T, bb, bc, U, bd int32
	var be, u, bf, V, bg, W, bh, bi, bj, d, bk, X, Y, v, w, Z int32
	var bl, aa, bm, ab, x, ac, y, bn, ad, i, bo, bp, ae, bq, br, z int32
	var bs, af, bt, ag, bu, bv, bw, ah, bx, ai, aj, by, bz, j, ak, bA int32
	var bB, A, B, bC, al, C, am, k, l, bD, an, bE, bF, ao, D, ap int32
	var E, n, b, bG, aq, ar, as, bH, bI, bJ, at, au, av, aw, ax, bK int32
	var bL, bM, ay, bN, bO, F, bP, az, bQ, aA, bR, bS, bT, G, bU, bV int32
	var bW, aB, bX, bY, H, bZ, aC, b0, aD, b1, b2, b3, I, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, o, cc, cd, ce, cf, cg, aE, ch, ci, J, cj int32
	var aF, ck, aG, cl, cm, cn, co, aH, cp, cq, K, cr, aI, cs, aJ, ct int32
	var cu, cv, cw, cx, cy, cz, cA, aK, cB, cC, L, cD, aL, cE, aM, cF int32
	var cG, cH, cI, cJ, cK, aN, cL, cM, N, cN, aO, cO, aP, cP, cQ, cR int32
	var p, cS, cT, q, aQ, aR, aS, cU, cV, cW, cX, O, cY, aT, cZ, aU int32
	var c0, c1, f int32
	_ = bA
	aV = m.G0
	e = aV - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn10051(m, 0, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if S&6 != 0 {
		goto z
	}
	t = l0 + h
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	switch a8 {
	case 0:
		goto A
	default:
		g = t
	case 10:
		goto B
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T != 6 {
		goto C
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bk != 5 {
		goto p
	}
	X = d + 16
	Y = 8514011
	if X == Y {
		goto D
	}
	v = X
	w = Y
	Z = 5
E:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[24]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[24]))))
	if aa == ab {
		goto F
	}
	y = aa - ab
q:
	if y != 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + bn
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bo&64 != 0 {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bp + 1
	ae = 262
H:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ae
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bq&6 == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bs == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bt - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11804(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
e:
	f = l1 + 28
b:
	m.G0 = e + 48
	return f
a:
	return 0
y:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = P
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aZ&6 == P {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a5
	goto b
z:
	if S == 2 {
		goto I
	}
	s = l0 + h
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if a6 != 10 {
		g = s
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	g = a7 + 8
	goto c
I:
	g = l0 + h
	goto c
B:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	g = ba + 8
	goto c
A:
	Fn10105(m, h, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = 25638056
	goto c
C:
	Fn10070(m, T)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = U
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bd&6 == U {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if bf == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bg - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bj
	goto b
p:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bw&1 == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ah == 0 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = *(*int32)(unsafe.Add(a, uint32(bx+ah)))
	if ai != 0 {
		goto J
	}
K:
	by = Fn9568(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	j = by
s:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak == 0 {
		goto L
	}
	A = ak
M:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	al = *(*int32)(unsafe.Add(a, uint32(B+(bC|A)<<2)))
	if al == -1 {
		goto N
	}
	C = al + B
	am = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if am == d {
		E = C
		goto t
	}
	k = C
	l = am
O:
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bD != A {
		goto h
	}
	if l == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an != bE {
		goto h
	}
	bF = Fn28009(m, l+16, d+16, an)
	a = m.M
	if bF == 0 {
		E = k
		goto t
	}
h:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == -1 {
		goto P
	}
	D = ao + B
	ap = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ap != d {
		k = D
		l = ap
		goto O
	}
	E = D
t:
	n = E
u:
	if n != 0 {
		goto Q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	Fn11878(m, 0, 9032113, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cK)+8)) = aN
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cL&6 == aN {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cO = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cO - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11804(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
i:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cR
	goto b
D:
	y = 0
	goto q
R:
	y = 0
	goto q
F:
	x = 1
	ac = Z - x
	if ac != 0 {
		v = v + x
		w = w + x
		Z = ac
		goto E
	}
	goto R
G:
	ae = 6
	goto H
r:
	j = c + 132
	goto s
J:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 0 {
		j = aj
		goto s
	}
	goto K
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + cT
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if aQ&65280 == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aR&15 != 8 {
		goto S
	}
	aS = 0
T:
	if aS == 0 {
		goto U
	}
	Fn11809(m, q)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
w:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cW&6 == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cX
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cY == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn11804(m, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
j:
	f = l1 + 28
	goto b
L:
	bA = Fn11774(m, d)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = bB
	goto M
N:
	n = 0
	goto u
P:
	n = 0
	goto u
Q:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ar = 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if as&ar != 0 {
		goto V
	}
	if as&4 != 0 {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = Fn11575(m, bI, aq)
	a = m.M
	at = bJ
X:
	au = at
Y:
	if au == 0 {
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G&2 != 0 {
		goto aa
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I&2048 == 0 {
		o = G
		goto x
	}
	if I&16 != 0 {
		o = G
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if b5 == 2 {
		goto ab
	}
ac:
	Fn10085(m, b, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b8 == 2 {
		goto ad
	}
ae:
	ca = *(*int32)(unsafe.Add(a, _consts[26]))
	if ca != 0 {
		goto af
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = cb
x:
	if o&268435456 == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if cc == 0 {
		goto d
	}
	if o&4096 != 0 {
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cd != 2 {
		goto d
	}
	ce = Fn9570(m, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != -1 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cg)+8)) = aE
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ch&6 == aE {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if cj == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = ck - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11804(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
k:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cn
	goto b
V:
	at = ar
	goto X
W:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = base.B2i32(bH == aq)
	goto Y
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av&4 != 0 {
		goto ag
	}
	aw = 8907126
ah:
	if av&1 != 0 {
		goto ai
	}
	ax = aw
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	Fn11878(m, 0, 9031979, e+32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bM)+8)) = ay
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bN&6 == ay {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bP == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn11804(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
l:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bT
	goto b
ag:
	aw = 8789122
	goto ah
ai:
	ax = 8970458
	goto aj
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bU
	Fn11878(m, 0, 8401122, e+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bW)+8)) = aB
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bX&6 == aB {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if bZ == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn11804(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = b3
	goto b
d:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cw != 11 {
		goto v
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cy = Fn9569(m, b, d, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cA)+8)) = aK
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cB&6 == aK {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cD == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cE - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn11804(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
n:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cH
	goto b
af:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+co)+8)) = aH
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cp&6 == aH {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cr == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cs - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11804(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
o:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cv
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I | 16
	goto ac
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9 & -17
	goto ae
S:
	aS = aR & 128
	goto T
U:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cU + 1
	goto w
}
func Fn12339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, ay, i, l, d, az, aA, aB, aC, aD, aE, T, aF, aG, aH, aI int32
	var aJ, aK, x, aL, aM, aN, aO, aP, aQ, U, aR, aS, aT, aU, aV, aW int32
	var y, aX, aY, aZ, a0, V, a1, u, a2, a3, z, a4, a5, a6, A, W int32
	var a7, a8, B, n, j, X, C, a9, ba, D, Y, Z, aa, O, bb, ab int32
	var bc, bd, be, bf, bg, bh, bi, v, ac, bj, bk, bl, E, ad, bm, r int32
	var F, G, ae, o, af, bn, ag, bo, bp, ah, bq, p, br, ai, bs, H int32
	var bt, bu, bv, bw, aj, bx, I, by, bz, bA, ak, bB, al, bC, am, bD int32
	var an, bE, J, g, k, h, ao, bF, b, bG, ap, aq, ar, P, bH, as int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, K, at, f, s, bR, Q, R int32
	var S, w, bS, bT, bU, bV, L, N, au, q, av, bW, aw, bX, bY, bZ int32
	var b0, b1, t, ax, b2, e int32
	_, _, _ = aH, aT, bR
	c = 0
	ay = m.G0
	i = ay - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch az - 80 {
	case 0:
		goto s
	default:
		e = c
	case 3:
		goto t
	}
b:
	m.G0 = i + 48
	return e
c:
	aj = 0
	bx = m.G0
	I = bx - 16
	m.G0 = I
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	switch ak - 34 {
	case 0:
		al = ak
		goto k
	default:
	case 5:
		goto u
	}
	Fn12396(m, l0, 43, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	t = aj
e:
	m.G0 = I + 16
	if t != 0 {
		e = t
		goto b
	}
	ax = 0
	Fn12396(m, l0, 70, ax)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = ax
	goto b
s:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aM != 85 {
		e = c
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aN != 66 {
		e = c
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aO != 76 {
		e = c
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aP != 73 {
		e = c
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aQ != 67 {
		e = c
		goto b
	}
	U = 6
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d + U
	aR = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aR + U
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aS == 0 {
		goto v
	}
w:
	aV = Fn12316(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto x
	}
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	switch V - 34 {
	case 0:
		u = V
		goto l
	default:
	case 5:
		goto z
	}
	Fn12396(m, l0, 43, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if p == 0 {
		goto A
	}
B:
	ai = Fn12316(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if l2 != 0 {
		goto C
	}
	if ai == 0 {
		e = c
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	switch bw - 34 {
	case 0, 5:
		goto c
	default:
		e = c
		goto b
	}
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aA != 89 {
		e = c
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aB != 83 {
		e = c
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aC != 84 {
		e = c
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD != 69 {
		e = c
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aE != 77 {
		e = c
		goto b
	}
	T = 6
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d + T
	aF = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aF + T
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aG == 0 {
		goto D
	}
E:
	aJ = Fn12316(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 9347892
	x = 0
	Fn12393(m, l0, 1, 65, 3, x, x, x, x, 8580673, i)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
D:
	aH = Fn12398(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto E
	}
a:
	return 0
v:
	aT = Fn12398(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 9347986
	y = 0
	Fn12393(m, l0, 1, 65, 3, y, y, y, y, 8580673, i+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto y
l:
	Fn12401(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[27]))
	z = m.T0[a3].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if z != 0 {
		goto F
	}
	Fn12391(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	p = 0
	goto d
z:
	u = 39
	goto l
m:
	Fn12396(m, l0, 44, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	p = ah
	goto d
f:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(ae)
	if G == ae {
		ah = r
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bn == 10 {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bp + 1
H:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = af + 1
	p = r
	goto d
I:
	if aY&8 != 0 {
		goto J
	}
	B = 50000
K:
	n = z
	j = 100
	X = A
	C = c
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 2 <= a9 {
		goto M
	}
	D = C + 1
	if D < j {
		goto N
	}
	if 0 < j {
		goto O
	}
	O = 1
P:
	bb = *(*int32)(unsafe.Add(a, _consts[28]))
	ab = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, n, O)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ab != 0 {
		v = ab
		ac = O
		goto n
	}
	Fn12391(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[29]))
	m.T0[be].(func(*base.Module, int32))(m, n)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	p = 0
	goto d
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	W = base.B2i32(u == A)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[30]))))
	if a7 == 0 {
		goto Q
	}
	if A != u {
		goto I
	}
	r = z
	F = c
	G = W
	goto f
Q:
	r = z
	F = c
	G = W
	goto f
J:
	B = 10000000
	goto K
R:
	r = v
	F = D
	G = ad
	goto f
M:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(n+C))) = uint8(ba)
	ah = n
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(v+C))) = uint8(X)
	Fn12401(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ad = base.B2i32(u == E)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[30]))))
	if bm == 0 {
		r = v
		F = D
		G = ad
		goto f
	}
	if E != u {
		n = v
		j = ac
		X = E
		C = D
		goto L
	}
	goto R
N:
	v = n
	ac = j
	goto n
S:
	Fn12396(m, l0, 110, 9122795)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[29]))
	m.T0[bh].(func(*base.Module, int32))(m, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	p = 0
	goto d
O:
	if uint32(B) <= uint32(j) {
		goto S
	}
	Y = 1
	Z = int32(uint32(j+Y) >> (uint(Y) % 32))
	if B-Z < j {
		goto T
	}
	aa = Z + j
U:
	O = aa
	goto P
T:
	aa = B
	goto U
G:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bo + ag
	goto H
A:
	Fn12396(m, l0, 71, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto B
C:
	if ai != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 9315786
	H = 0
	Fn12393(m, l0, 1, 65, 3, H, H, H, H, 8580673, i+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
k:
	Fn12401(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	am = 100
	bD = *(*int32)(unsafe.Add(a, _consts[27]))
	an = m.T0[bD].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if an == 0 {
		goto V
	}
	if by&8 != 0 {
		goto W
	}
	J = 50000
X:
	g = an
	k = am
	h = aj
Y:
	ao = Fn12402(m, l0, I+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if ao == 2097152 {
		goto Z
	}
	b = ao
aa:
	if b <= 255 {
		goto ab
	}
	if uint32(b) < 55296 {
		goto g
	}
	if 4294959105 < uint32(b-65534) {
		goto g
	}
	if uint32(b-1114112) < 4293918720 {
		goto ac
	}
g:
	if h+5 < k {
		goto ad
	}
	if 0 < k {
		goto ae
	}
	P = 1
af:
	bH = *(*int32)(unsafe.Add(a, _consts[28]))
	as = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if as != 0 {
		K = as
		at = P
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[29]))
	m.T0[bJ].(func(*base.Module, int32))(m, g)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
V:
	Fn12391(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	t = 0
	goto e
u:
	al = 39
	goto k
h:
	Fn12401(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	t = g
	goto e
W:
	J = 10000000
	goto X
o:
	if uint32(b) <= 127 {
		goto ag
	}
	f = K + h
	s = 0
	if f == s {
		L = s
		goto i
	}
	if b < 0 {
		L = s
		goto i
	}
	if 128 <= uint32(b) {
		goto ah
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b)
	L = 1
i:
	N = L
j:
	au = N + h
ai:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bW == 10 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bY + 1
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = av + bZ
	g = K
	k = at
	h = au
	goto Y
al:
	Fn12396(m, l0, 110, 8717025)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, _consts[29]))
	m.T0[bP].(func(*base.Module, int32))(m, g)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	t = 0
	goto e
p:
	Fn12396(m, l0, 44, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	t = g
	goto e
ac:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(g+h))) = uint8(bM)
	if uint32(b-57344) < 8190 {
		goto h
	}
	if uint32(b-65536) < 1048576 {
		goto h
	}
	goto p
q:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(g+h))) = uint8(bL)
	goto p
Z:
	b = 65533
	goto aa
ab:
	if b <= 31 {
		goto am
	}
an:
	if b != al {
		goto g
	}
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(g+h))) = uint8(bG)
	goto h
am:
	if 13 < uint32(b) {
		goto q
	}
	if int32(1)<<(uint(b)%32)&9728 == 0 {
		goto q
	}
	goto an
ad:
	K = g
	at = k
	goto o
ae:
	if uint32(J) <= uint32(k) {
		goto al
	}
	ap = 1
	aq = int32(uint32(k+ap) >> (uint(ap) % 32))
	if J-aq < k {
		goto ao
	}
	ar = aq + k
ap:
	P = ar
	goto af
ao:
	ar = J
	goto ap
ag:
	*(*uint8)(unsafe.Add(a, uint32(K+h))) = uint8(b)
	au = h + 1
	goto ai
ah:
	bR = base.B2i32(uint32(b) < 2048)
	if uint32(b) < 2048 {
		goto aq
	}
	if uint32(b) < 65536 {
		goto ar
	}
	if 1114111 < uint32(b) {
		L = s
		goto i
	}
	Q = 1
	R = 240
	S = 18
	w = 12
r:
	bS = R | int32(uint32(b)>>(uint(S)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bS)
	bT = int32(uint32(b)>>(uint(w)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bT)
	if uint32(b) < 2048 {
		goto as
	}
	bU = int32(uint32(b)>>(uint(w-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bU)
	if Q == 0 {
		goto at
	}
	bV = int32(uint32(b)>>(uint(w-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bV)
	N = f + 4 - f
	goto j
aq:
	Q = s
	R = 192
	S = 6
	w = 0
	goto r
ar:
	Q = s
	R = 224
	S = 12
	w = 6
	goto r
as:
	N = f + 2 - f
	goto j
at:
	N = f + 3 - f
	goto j
aj:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aw
	bX = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bX + aw
	goto ak
}
func Fn13000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var v, bI, w, bJ, aA, j, aB, aC, bK, aD, x, aE, bL, aF, aG, aa int32
	var ab, ac, bM, aH, f, bN, aI, bO, l, ad, ae, L, y, g, bP, af int32
	var bQ, z, k, bR, A, aJ, bS, bT, bU, bV, bW, bX, B, aK, aL, aM int32
	var n, C, aN, aO, N, bY, aP, aQ, bZ, aR, b0, D, ag, aS, aT, aU int32
	var E, ah, aV, aW, o, F, aX, aY, O, b1, aZ, a0, b2, a1, b3, G int32
	var ai, a2, a3, a4, H, aj, ak, P, a5, i, Q, al, R, S, b4, a6 int32
	var a7, b5, a8, b6, a9, am, ba, bb, b7, p, bc, bd, q, an, d, b8 int32
	var be, b9, ca, cb, bf, bg, cc, cd, ce, bh, cf, cg, ch, bi, c, ci int32
	var cj, r, ck, cl, cm, cn, bj, T, bk, I, co, bl, U, J, s, cp int32
	var cq, K, bm, cr, bn, cs, ct, cu, bo, bp, cv, cw, cx, bq, cy, cz int32
	var cA, br, b, cB, cC, cD, bs, V, bt, h, ao, bu, bv, t, cE, cF int32
	var bw, cG, cH, bx, by, bz, bA, cI, bB, ap, aq, cJ, W, u, ar, as int32
	var at, bC, bD, bE, X, au, bF, cK, cL, av, cM, cN, cO, Y, aw, Z int32
	var bG, cP, bH, ax, ay, az, cQ, e int32
	v = 0
	bI = m.G0
	w = bI - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bJ == 1 {
		e = v
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if aA == 0 {
		h = v
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if j&256 != 0 {
		goto F
	}
	if j&64 != 0 {
		I = v
		goto m
	}
	h = v
h:
	ao = l2
G:
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	if bu == 0 {
		goto H
	}
	bv = 1
	t = bu
s:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if cE == 1007 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bx != 0 {
		t = bx
		goto s
	}
	if bv&1 == 0 {
		goto t
	}
H:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	if aq == ap {
		W = ap
		u = h
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cJ != 1 {
		ao = aq
		goto G
	}
	W = ap
	u = h
n:
	ar = W
	as = l2
	at = 0
J:
	bC = *(*int32)(unsafe.Add(a, uint32(as)+96))
	if bC == 0 {
		ax = ar
		ay = at
		goto o
	}
	bD = ar
	bE = 0
	X = bC
	au = at
K:
	bF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cK == 1006 {
		goto L
	}
	Y = bD
	aw = bE
	Z = au
M:
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if bG != 0 {
		bD = Y
		bE = aw
		X = bG
		au = Z
		goto K
	}
	if aw == 0 {
		goto u
	}
	if Y == 1 {
		goto u
	}
	if l7 == 0 {
		goto N
	}
	Fn13138(m, l0, 1839, l1, l4, 0, l2, Z)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if u != 0 {
		goto O
	}
	bH = 1839
P:
	e = bH
c:
	m.G0 = w + 16
	return e
m:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if co&64 == 0 {
		h = I
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if bl == 0 {
		h = I
		goto h
	}
	U = bl
	J = I
Q:
	s = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 2 < uint32(cp-1009) {
		V = J
		goto v
	}
	cq = m.G0
	K = cq - 16
	m.G0 = K
	bm = -1
	if s == 0 {
		b = bm
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	switch cr - 1009 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		b = bm
	}
d:
	m.G0 = K + 16
	if b < 0 {
		goto U
	}
	if b == 0 {
		V = J
		goto v
	}
	if l7 == 0 {
		e = b
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Fn13138(m, l0, b, l1, l4, l6, l2, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if J != 0 {
		goto V
	}
	bs = b
W:
	V = bs
v:
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if bt != 0 {
		U = bt
		J = V
		goto Q
	}
	h = V
	goto h
e:
	if l5 != 0 {
		goto X
	}
	l = l3
	ad = aA
Y:
	ae = 0
	if ad == ae {
		I = ae
		goto m
	}
	L = ad
	y = ae
Z:
	g = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bP - 1006 {
	case 0, 1, 2:
		T = y
		goto w
	case 3, 4, 5:
		goto aa
	default:
	}
	ci = Fn13182(m, g, f, l, l4, l5, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	r = ci
ab:
	if r < 0 {
		goto ac
	}
	if r == 0 {
		T = y
		goto w
	}
	if l7 == 0 {
		e = r
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn13138(m, l0, r, l1, l4, cl, l2, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if y != 0 {
		goto ad
	}
	bj = r
ae:
	T = bj
w:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk != 0 {
		L = bk
		y = T
		goto Z
	}
	I = T
	goto m
x:
	if j&128 != 0 {
		goto af
	}
	if j&16777216 != 0 {
		goto ag
	}
	if j&33554432 != 0 {
		goto ah
	}
	aH = 3
ai:
	f = aH
	goto e
aj:
	if j&64 == 0 {
		goto x
	}
	f = 3
	goto e
p:
	ac = 3
	if j&64 != 0 {
		f = ac
		goto e
	}
	if ab == 0 {
		f = ac
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bM != 1 {
		f = ac
		goto e
	}
	goto x
y:
	if aG == 1 {
		goto aj
	}
	aa = aF
	ab = 0
	goto p
ak:
	aD = l2
al:
	x = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if aE == 46 {
		aa = x
		ab = aB
		goto p
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+49)))
	if bL&64 == 0 {
		aD = x
		goto al
	}
	aF = x
	aG = aE
	goto y
F:
	aB = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if aC == 46 {
		goto am
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+49)))
	if bK&64 != 0 {
		aF = l2
		aG = aC
		goto y
	}
	goto ak
am:
	aa = l2
	ab = aB
	goto p
af:
	f = 0
	goto e
ag:
	f = 1
	goto e
ah:
	aH = 2
	goto ai
X:
	if l5 == 0 {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l5)))
	aI = bN
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	l = aI
	ad = bO
	goto Y
an:
	aI = 0
	goto ao
aa:
	af = w + 12
	bQ = m.G0
	z = bQ - 16
	m.G0 = z
	k = -1
	if g == 0 {
		c = k
		goto b
	}
	if af == 0 {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 < uint32(bR-1009) {
		c = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if A == 0 {
		c = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.B2i32(aJ != 33)&base.B2i32(aJ != 3) != 0 {
		c = k
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bS != 1 {
		c = k
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT+bU)+2)))
	if bV != 48 {
		c = k
		goto b
	}
	if l5 == 0 {
		goto ap
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch bW - 43 {
	case 0, 1:
		goto aq
	default:
	}
ap:
	B = 0
	if 29 < uint32(l) {
		d = B
		goto f
	}
	aK = int32(1) << (uint(l) % 32)
	if aK&567738368 == 0 {
		goto ar
	}
	if l4 == 0 {
		d = B
		goto f
	}
z:
	ak = 0
	if l4 == ak {
		goto as
	}
	P = l4
at:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch a5 {
	case 0:
		goto au
	default:
	case 9, 10, 13, 32:
		goto av
	}
	i = P
	Q = a5
	al = ak
aw:
	R = Q & 255
	if base.I32_extend8_s(Q) < 0 {
		goto ax
	}
	a9 = R - 9
	if 23 < uint32(a9) {
		goto A
	}
	if int32(1)<<(uint(a9)%32)&8388627 == 0 {
		goto A
	}
	am = i
	ba = Q
ay:
	switch ba & 255 {
	case 0:
		goto az
	default:
		p = am
	case 9, 10, 13, 32:
		goto aA
	}
i:
	bc = al + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bd != 0 {
		i = p
		Q = bd
		al = bc
		goto aw
	}
	q = bc
g:
	an = q
B:
	d = an
f:
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch b8 - 1009 {
	case 0:
		goto aB
	default:
	case 2:
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bh != 0 {
		goto aD
	}
	bi = 0
aE:
	if uint32(d) <= uint32(bi) {
		goto j
	}
	c = 1832
b:
	m.G0 = z + 16
	r = c
	goto ab
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	d = bX
	goto f
ar:
	if aK&6 == 0 {
		goto aF
	}
	if f == 0 {
		goto aG
	}
	if l4 == 0 {
		d = B
		goto f
	}
	if f == 3 {
		goto z
	}
	aV = 0
	if l4 == aV {
		goto aH
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aW == 0 {
		goto aI
	}
	o = l4
	F = aW
	aX = aV
aJ:
	aY = o + 1
	if 0 <= base.I32_extend8_s(F) {
		G = aY
		goto q
	}
	O = -1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if -65 < b1 {
		H = O
		goto k
	}
	aZ = o + 2
	a0 = 224
	if F&a0 != a0 {
		G = aZ
		goto q
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if -65 < b2 {
		H = O
		goto k
	}
	a1 = 240
	if F&a1 == a1 {
		goto aK
	}
	G = o + 3
q:
	ai = aX + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a2 != 0 {
		o = G
		F = a2
		aX = ai
		goto aJ
	}
	a3 = 0
	if a3 < ai {
		goto aL
	}
	a4 = a3
aM:
	H = a4
k:
	aj = H
C:
	d = aj
	goto f
aF:
	if int32(1)<<(uint(l)%32)&270532608 == 0 {
		d = B
		goto f
	}
	c = B
	goto b
aG:
	if l != 1 {
		goto z
	}
	aL = 0
	if l4 == aL {
		goto aN
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aM == 0 {
		goto aO
	}
	n = l4
	C = aM
	aN = aL
aP:
	aO = n + 1
	if 0 <= base.I32_extend8_s(C) {
		D = aO
		goto r
	}
	N = -1
	bY = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if -65 < bY {
		E = N
		goto l
	}
	aP = n + 2
	aQ = 224
	if C&aQ != aQ {
		D = aP
		goto r
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if -65 < bZ {
		E = N
		goto l
	}
	aR = 240
	if C&aR == aR {
		goto aQ
	}
	D = n + 3
r:
	ag = aN + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aS != 0 {
		n = D
		C = aS
		aN = ag
		goto aP
	}
	aT = 0
	if aT < ag {
		goto aR
	}
	aU = aT
aS:
	E = aU
l:
	ah = E
D:
	d = ah
	goto f
aN:
	ah = -1
	goto D
aO:
	ah = 0
	goto D
aQ:
	if C&248 != 240 {
		E = N
		goto l
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	if -65 < b0 {
		E = N
		goto l
	}
	D = n + 4
	goto r
aR:
	aU = ag
	goto aS
aH:
	aj = -1
	goto C
aI:
	aj = 0
	goto C
aK:
	if F&248 != 240 {
		H = O
		goto k
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	if -65 < b3 {
		H = O
		goto k
	}
	G = o + 4
	goto q
aL:
	a4 = ai
	goto aM
as:
	an = -1
	goto B
au:
	q = ak
	goto g
av:
	P = P + 1
	goto at
az:
	an = al
	goto B
ax:
	S = -1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if -65 < b4 {
		q = S
		goto g
	}
	a6 = i + 2
	a7 = 224
	if R&a7 != a7 {
		goto aT
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	if -65 < b5 {
		q = S
		goto g
	}
	a8 = 240
	if R&a8 == a8 {
		goto aU
	}
	p = i + 3
	goto i
aT:
	p = a6
	goto i
aU:
	if R&248 != 240 {
		q = S
		goto g
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	if -65 < b6 {
		q = S
		goto g
	}
	p = i + 4
	goto i
A:
	p = i + 1
	goto i
aA:
	bb = am + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	am = bb
	ba = b7
	goto ay
j:
	c = 0
	goto b
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bg == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	cd = Fn28006(m, cc+1, z+8, 10)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if uint32(cd) <= uint32(d) {
		goto j
	}
	c = 1831
	goto b
aB:
	be = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if be != 0 {
		goto aV
	}
	bf = 0
aW:
	if bf == d {
		goto j
	}
	c = 1830
	goto b
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ca = Fn28006(m, b9+1, z+4, 10)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		bf = ca
		goto aW
	}
a:
	return 0
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	cg = Fn28006(m, cf+1, z+12, 10)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bi = cg
	goto aE
ac:
	Fn12994(m, l0, 8508641, 8486634)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	e = -1
	goto c
ad:
	bj = y
	goto ae
S:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if bq != 0 {
		goto aX
	}
	br = 0
aY:
	if uint32(l6) <= uint32(br) {
		b = 0
		goto d
	}
	b = 1832
	goto d
T:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if bp == 0 {
		goto aZ
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	cw = Fn28006(m, cv+1, K+12, 10)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if uint32(cw) <= uint32(l6) {
		b = 0
		goto d
	}
	b = 1831
	goto d
R:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if bn != 0 {
		goto a0
	}
	bo = 0
a1:
	if l6 == bo {
		b = 0
		goto d
	}
	b = 1830
	goto d
a0:
	cs = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ct = Fn28006(m, cs+1, K+12, 10)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bo = ct
	goto a1
aZ:
	b = 0
	goto d
aX:
	cy = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	cz = Fn28006(m, cy+1, K+12, 10)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	br = cz
	goto aY
U:
	Fn12994(m, l0, 8508641, 8486597)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e = -1
	goto c
V:
	bs = J
	goto W
a2:
	if l7 == 0 {
		goto a3
	}
	bz = 1840
	bA = 0
	Fn13138(m, l0, bz, l1, l4, bA, l2, bA)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if h != 0 {
		goto a4
	}
	bB = 1840
a5:
	W = bz
	u = bB
	goto n
t:
	goto a2
a6:
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if by != 0 {
		bv = 0
		t = by
		goto s
	}
	goto t
I:
	cF = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bw = Fn13126(m, cF, l5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bw == 1 {
		W = 1
		u = h
		goto n
	}
	if 0 <= bw {
		goto a6
	}
	Fn12994(m, l0, 8508641, 8486557)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = -1
	goto c
a3:
	e = 1840
	goto c
a4:
	bB = h
	goto a5
a7:
	e = u
	goto c
o:
	az = *(*int32)(unsafe.Add(a, uint32(as)+64))
	if az != 0 {
		goto a8
	}
E:
	goto a7
L:
	cL = *(*int32)(unsafe.Add(a, uint32(bF)+36))
	av = Fn12860(m, cL, l4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if av == 1 {
		ax = 1
		ay = au
		goto o
	}
	if !(av < 0) {
		cO = *(*int32)(unsafe.Add(a, uint32(X)+4))
		Y = av
		aw = 1
		Z = cO
		goto M
	}
	Fn12994(m, l0, 8508641, 8486522)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e = -1
	goto c
u:
	ax = Y
	ay = Z
	goto o
N:
	e = 1839
	goto c
O:
	bH = u
	goto P
a8:
	cQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if cQ != 1 {
		ar = ax
		as = az
		at = ay
		goto J
	}
	goto E
	goto E
}
func Fn13625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, i, a2, b, r, X, a3, a4, Y, a5, c, a6, a7, a8, Z, a9 int32
	var ba, bb, l, bc, bd, E, aa, j, s, ab, be, bf, ac, bg, ad, ae int32
	var F, o, G, t, af, H, ag, ah, x, y, ai, aj, bh, ak, bi, bj int32
	var al, bk, am, an, I, p, J, u, ao, K, ap, aq, z, A, ar, as int32
	var bl, bm, bn, at, bo, L, au, bp, bq, br, bs, av, bt, N, aw, ax int32
	var bu, bv, ay, az, d, h, bw, aA, aB, bx, aC, by, bz, bA, bB, bC int32
	var bD, aD, bE, bF, bG, bH, aE, bI, aF, bJ, bK, aG, bL, bM, bN, aH int32
	var bO, B, C, aI, aJ, bP, bQ, O, aK, bR, aL, bS, bT, aM, bU, bV int32
	var P, bW, bX, bY, bZ, b0, n, D, aN, aO, aP, b1, b2, Q, b3, b4 int32
	var R, aQ, S, aR, aS, aT, q, b5, v, b6, T, aU, b7, b8, U, V int32
	var b9, ca, aV, W, cb, cc, aW, cd, ce, aX, cf, cg, ch, aY, ci, aZ int32
	var w, cj, ck, a0, cl, a1, e, f, g, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu int32
	_ = ct
	k = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == k {
		goto m
	}
	a2 = m.G0
	b = a2 - 16
	m.G0 = b
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l1 != 0 {
		goto n
	}
	X = r
o:
	if X == 0 {
		goto p
	}
	c = Fn14296(m, 23331332)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	ba = Fn14304(m, c, 108, 3, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if 0 < ba {
		goto r
	}
	Fn15026(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn15027(m, 8989168, 891, 8831455)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a0 = 0
	Fn15028(m, 20, 524290, a0, a0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e = 0
	f = c
	g = k
b:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, cm, 8989168, 971)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, co, 8989168, 972)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, cq, 8989168, 973)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15908(m, g, 8989168, 974)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn14297(m, f)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.G0 = b + 16
	return base.B2i32(0 < e)
m:
	return 1
h:
	a1 = 0
	e = a1
	f = a1
	g = k
	goto b
n:
	X = i
	goto o
p:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8989168, 881, 8831455)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 20, 786690, Y, Y)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		goto h
	}
a:
	return 0
q:
	Fn15026(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15027(m, 8989168, 887, 8831455)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 20, 524295, Z, Z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto h
r:
	l = 0
	bc = Fn16202(m, c, b+4, b, b+12, b+8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto s
	}
	aF = k
t:
	Fn15026(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15027(m, 8989168, 905, 8831455)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aG = 0
	Fn15028(m, 20, 389, aG, aG)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	e = l
	f = c
	g = aF
	goto b
u:
	if i == 0 {
		goto i
	}
	if h == 0 {
		goto i
	}
	if d != 0 {
		goto v
	}
i:
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8989168, 805, 8419779)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 20, 786690, aH, aH)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	w = 0
d:
	e = w
	f = c
	g = h
	goto b
s:
	E = k
	aa = k
	j = k
w:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = Fn28022(m, s)
	a = m.M
	if uint32(ab) <= 14 {
		goto x
	}
	ad = 9295394
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae == 0 {
		goto y
	}
	F = s + 1
	o = ad
	G = 14
	t = ae
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if t != af {
		x = o
		y = t
		goto f
	}
	if af == 0 {
		x = o
		y = t
		goto f
	}
	if G == 0 {
		x = o
		y = t
		goto f
	}
	H = 1
	ag = o + H
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah != 0 {
		F = F + H
		o = ag
		G = G - H
		t = ah
		goto z
	}
	x = ag
	y = 0
f:
	ai = x
	aj = y
A:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ak = aj - bh
	if ak != 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L < 4 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	if L-4 != bp<<8|bq {
		goto j
	}
	ay = L
	az = 4
C:
	d = az + E + ay
	h = Fn15907(m, j, d, 8989168, 951)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if h == 0 {
		e = l
		f = c
		g = j
		goto b
	}
	aA = E + h
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = -805240832
	aC = 4
E:
	if aB != 0 {
		goto F
	}
G:
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, by, 8989168, 959)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, bA, 8989168, 961)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, bC, 8989168, 963)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aD = aa - 1
	bE = Fn16202(m, c, b+4, b, b+12, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		E = d
		aa = aD
		j = h
		goto w
	}
	if aD != 0 {
		goto u
	}
	aF = h
	goto t
H:
	Fn15026(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15027(m, 8989168, 945, 8831455)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aE = 0
	Fn15028(m, 20, 390, aE, aE)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
x:
	Fn15026(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn15027(m, 8989168, 913, 8831455)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 20, 392, ac, ac)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
k:
	goto H
I:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N < 8 {
		goto k
	}
	aw = 8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+6)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+7)))
	if N-aw != bu<<(uint(aw)%32)|bv {
		goto k
	}
	ay = N
	az = 0
	goto C
y:
	ai = ad
	aj = 0
	goto A
B:
	if uint32(ab) <= 16 {
		goto J
	}
	am = 9295410
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if an == 0 {
		goto K
	}
	I = s + 1
	p = am
	J = 16
	u = an
L:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if u != ao {
		z = p
		A = u
		goto g
	}
	if ao == 0 {
		z = p
		A = u
		goto g
	}
	if J == 0 {
		z = p
		A = u
		goto g
	}
	K = 1
	ap = p + K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aq != 0 {
		I = I + K
		p = ap
		J = J - K
		u = aq
		goto L
	}
	z = ap
	A = 0
g:
	ar = z
	as = A
M:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-bl == 0 {
		goto I
	}
	Fn15026(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn15027(m, 8989168, 924, 8831455)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	at = 0
	Fn15028(m, 20, 391, at, at)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
J:
	Fn15026(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15027(m, 8989168, 920, 8831455)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	al = 0
	Fn15028(m, 20, 392, al, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
K:
	ar = am
	as = 0
	goto M
j:
	Fn15026(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15027(m, 8989168, 937, 8831455)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = 0
	Fn15028(m, 20, 390, av, av)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = l
	f = c
	g = j
	goto b
D:
	aC = 0
	goto E
F:
	base.MemoryCopy(m, aA+aC, bx, aB)
	goto G
v:
	if d < 0 {
		goto e
	}
	B = d
	C = h
N:
	if uint32(B) < 4 {
		goto e
	}
	switch B&-2 - 4 {
	case 0, 2:
		goto e
	default:
	}
	aI = 8
	aJ = B - aI
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	O = bP | bQ<<(uint(aI)%32)
	if uint32(aJ) < uint32(O) {
		goto e
	}
	aK = aJ - O
	if aK != 0 {
		B = aK
		C = O + C + 8
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+216))
	aL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if aL == 0 {
		goto O
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	P = Fn15907(m, bV, d, 8989168, 840)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if P == 0 {
		goto P
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+216))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = P
	if d != 0 {
		goto Q
	}
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+216))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = d
	n = h
	D = d
S:
	if uint32(D) < 4 {
		goto c
	}
	aN = D & -2
	if aN == 4 {
		goto c
	}
	if aN == 6 {
		goto c
	}
	aO = 8
	aP = D - aO
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	Q = b1 | b2<<(uint(aO)%32)
	if uint32(aP) < uint32(Q) {
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	R = 8
	aQ = b3 | b4<<(uint(R)%32)
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = int32(uint32((S^base.I32_rotr(S, int32(16)))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(S, R)
	if aR == 464 {
		goto T
	}
	W = 0
	cb = Fn13942(m, i, 2, aQ, aR, 9131, W, W, 9132, W)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto c
	}
U:
	aW = aP - Q
	if aW != 0 {
		n = n + Q + 8
		D = aW
		goto S
	}
	aZ = 1
V:
	w = aZ
	goto d
P:
	aZ = 0
	goto V
c:
	Fn15026(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15027(m, 8989168, 853, 8419779)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aY = 0
	Fn15028(m, 20, 388, aY, aY)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	w = 0
	goto d
e:
	Fn15026(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15027(m, 8989168, 832, 8419779)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aX = 0
	Fn15028(m, 20, 388, aX, aX)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	w = 0
	goto d
O:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8989168, 836, 8419779)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aM = 0
	Fn15028(m, 20, 786691, aM, aM)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	w = 0
	goto d
Q:
	base.MemoryCopy(m, P, h, d)
	goto R
T:
	aS = 551
	aT = 550
	q = Fn15905(m, 12, 8976519, 544)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	v = Fn15905(m, 8, 8976519, 546)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if q == 0 {
		U = aS
		V = aT
		goto l
	}
	if v == 0 {
		U = aS
		V = aT
		goto l
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 9129
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 9130
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	aU = 1
	b7 = Fn13942(m, i, aU, aQ, 464, 9349, 9350, q, 9351, v)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		aV = aU
		goto W
	}
	U = 571
	V = 570
l:
	Fn15908(m, q, 8976519, V)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15908(m, v, 8976519, U)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aV = 0
W:
	if aV != 0 {
		goto U
	}
	goto c
	goto c
}
func Fn15738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, al, b, am, an, C, ao, ap, aq, ar, as, at, au, o, av, aw int32
	var ax, ay, D, az, aA, E, aB, p, F, G, H, aC, I, q, J, aD int32
	var aE, K, L, aF, aG, aH, N, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, O, aY, aZ, a0, a1, r, P, a2, a3 int32
	var a4, a5, s, a6, Q, a7, a8, a9, ba, t, bb, u, bc, e, k, R int32
	var S, bd, be, bf, bg, bh, bi, bj, bk, bl, v, bm, T, bn, bo, U int32
	var bp, V, bq, w, W, br, bs, bt, x, bu, bv, bw, bx, X, by, bz int32
	var Y, bA, g, h, bB, bC, bD, bE, bF, bG, bH, Z, bI, bJ, bK, c int32
	var aa, ab, bL, ac, bM, ad, bN, y, bO, bP, bQ, z, bR, f, ae, bS int32
	var bT, bU, bV, af, bW, bX, bY, bZ, ag, b0, b1, b2, b3, ah, b4, b5 int32
	var b6, b7, ai, b8, b9, ca, cb, cc, cd, A, ce, i, aj, cf, cg, ch int32
	var ci, cj, ck, l, cl, cm, cn, co, ak, cp, cq, cr, cs, ct, B, cu int32
	var d, cv, cw, cx, n int32
	_, _, _, _, _, _ = a0, a2, a7, bC, bJ, cq
	j = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if l0 == j {
		goto m
	}
	Fn15714(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	if l1 != 0 {
		goto n
	}
	a0 = Fn15030(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if P == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if Q == 0 {
		goto h
	}
	if r == Q {
		goto h
	}
	a7 = Fn15033(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15027(m, 8986183, 697, 8474660)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 6, 786691, t, t)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = t
b:
	Fn15714(m, l0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn15528(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	n = d
f:
	m.G0 = b + 80
	return n
m:
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8986183, 586, 8474660)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 6, 786690, C, C)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		n = -1
		goto f
	}
a:
	return 0
p:
	cq = Fn15033(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn15027(m, 8986183, 705, 8474660)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 6, 134, B, B)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d = B
	goto b
q:
	Fn15026(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15027(m, 8986183, 602, 8474660)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 6, 154, ak, ak)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = j
	goto b
d:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn15528(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	n = l
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+108))
	ad = bM
s:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, ad, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	if y == 0 {
		goto t
	}
	if l2&(l2-1) != 0 {
		goto u
	}
	if ab != 0 {
		goto v
	}
	f = 9357320
w:
	switch base.I32_ctz(l2) - 4 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	case 10:
		goto A
	case 11:
		goto B
	}
u:
	Fn15026(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn15027(m, 8986183, 843, 8474660)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 6, 134, A, A)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = A
	goto b
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aq == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn15525(m, ar, at, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o != 0 {
		goto C
	}
	E = j
D:
	Fn15528(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = E
E:
	F = 0
	if p == F {
		l = F
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if G != 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = Fn15154(m, aJ, aK, 0, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = Fn15524(m, aP, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = Fn15154(m, aS, aT, 0, aQ)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15027(m, 8986183, 670, 8474660)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 6, 228, O, O)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	l = -2
	goto d
C:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn15659(m, aw, ax, b+76, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA != 0 {
		p = D
		goto E
	}
	E = D
	goto D
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aZ + 1
	c = l1
	aa = p
	goto i
F:
	H = m.T0[G].(func(*base.Module) int32)(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto j
	}
	q = H
	J = I
G:
	aD = Fn15717(m, l0, J)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if aF != 0 {
		goto g
	}
j:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8986183, 643, 8474660)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 6, 228, N, N)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = -2
	goto d
H:
	K = q + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		q = K
		J = L
		goto G
	}
	goto j
I:
	bJ = Fn15031(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = g
	aa = h
	goto i
e:
	bC = Fn15031(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn15528(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn15026(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15027(m, 8986183, 863, 8474660)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 6, 150, Z, Z)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = -2
	goto f
o:
	a2 = Fn15033(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15027(m, 8986183, 687, 8474660)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 154, s, s)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = s
	goto b
h:
	u = Fn15524(m, r, 12)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if u == 0 {
		goto p
	}
	e = 0
	k = 1
J:
	if e == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R - S
	if S < R {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15908(m, bd, 8986183, 464)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn16042(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15908(m, e, 8986183, 467)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn15528(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if k == 1 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = Fn15149(m, U, 12, u, bp, 10078, 10079, 10080)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
	w = V
	W = U
L:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn15525(m, W, bs, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x == 0 {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = Fn15659(m, bv, bw, b+76, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bz != 0 {
		g = w
		h = X
		goto l
	}
	Y = X
N:
	Fn15528(m, x)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	g = w
	h = Y
l:
	if uint32(k) <= 1 {
		goto O
	}
P:
	if h != 0 {
		goto I
	}
	Fn15733(m, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
K:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = Fn15147(m, bk, 12, u, bl, 10078, 10079, 10080)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if v != 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(v)+12))
		w = v
		W = bn
		goto L
	}
	T = 0
	g = T
	h = T
	goto l
M:
	Y = 0
	goto N
O:
	if h == 0 {
		e = g
		k = k + 1
		goto J
	}
	goto P
r:
	ad = 0
	goto s
t:
	Fn15026(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn15027(m, 8986183, 792, 8474660)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 6, 134, z, z)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d = z
	goto b
c:
	aj = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, y, aa, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aj <= 0 {
		goto Q
	}
	cj = Fn15730(m, l0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	l = cj
	goto d
v:
	f = ab
	goto w
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ai != 0 {
		i = ai
		goto c
	}
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8986183, 835, 8474660)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	Fn15028(m, 6, 237, 8560782, b - -64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = -2
	goto b
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ah != 0 {
		i = ah
		goto c
	}
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8986183, 826, 8474660)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	Fn15028(m, 6, 237, 8560855, b+48)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = -2
	goto b
y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ag != 0 {
		i = ag
		goto c
	}
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8986183, 817, 8474660)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	Fn15028(m, 6, 237, 8560726, b+32)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = -2
	goto b
A:
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if af != 0 {
		i = af
		goto c
	}
	Fn15026(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15027(m, 8986183, 808, 8474660)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	Fn15028(m, 6, 237, 8560930, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = -2
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ae != 0 {
		i = ae
		goto c
	}
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8986183, 799, 8474660)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	Fn15028(m, 6, 237, 8560839, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = -2
	goto b
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.T0[ch].(func(*base.Module, int32))(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	d = aj
	goto b
}
func Fn15773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var v, bg, c, bh, i, bi, w, ak, al, j, o, x, bj, k, bk, y int32
	var am, bl, J, d, an, b, bm, p, ao, bn, ap, bo, z, bp, A, bq int32
	var l, br, aq, bs, q, bt, K, ar, bu, bv, L, bw, bx, N, by, bz int32
	var O, as, at, bA, au, av, aw, ax, ay, az, bB, aA, aB, P, bC, bD int32
	var bE, bF, aC, aD, B, aE, bG, Q, bH, bI, bJ, bK, C, r, bL, D int32
	var bM, bN, aF, aG, bO, bP, bQ, aH, aI, bR, bS, bT, aJ, aK, bU, bV int32
	var bW, aL, bX, bY, bZ, b0, b1, b2, aM, aN, b3, aO, R, b4, b5, b6 int32
	var b7, aP, S, aQ, b8, T, b9, ca, cb, s, aR, aS, U, E, cc, t int32
	var aT, aU, aV, cd, ce, V, W, aW, aX, aY, aZ, a0, F, G, cf, n int32
	var u, e, cg, h, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, a1, cr int32
	var cs, ct, a2, cu, cv, cw, a3, cx, a4, cy, a5, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, X, a6, a7, Y, f, g, a8, cK, a9, Z int32
	var cL, H, ba, I, aa, ab, bb, bc, cM, cN, ac, ad, ae, bd, cO, cP int32
	var af, cQ, cR, be, bf, ag, ah, ai, aj, cS, cT, cU int32
	v = 0
	bg = m.G0
	c = bg - 208
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	if l2 == v {
		goto v
	}
	i = v
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ak != 0 {
		o = l4
		x = ak
		goto f
	}
	if 2047 < uint32(l3) {
		goto x
	}
	al = 160
y:
	if l4 != 0 {
		goto z
	}
	j = al
A:
	if j == 160 {
		goto B
	}
	if j != 256 {
		goto C
	}
	o = j
	x = 9173081
f:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	k = Fn15101(m, l0, x, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if k != 0 {
		goto D
	}
E:
	y = 0
	ag = y
	ah = y
	ai = y
	aj = y
i:
	Fn14383(m, ah)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn14472(m, ag)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn15079(m, aj)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.G0 = c + 208
	return ai
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	i = bh
	goto w
D:
	am = Fn15178(m, k)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if am <= 0 {
		goto F
	}
	if uint32(l3) <= 511 {
		goto G
	}
	if o != 0 {
		goto H
	}
	J = am << 3
I:
	d = int32(uint32(J) >> 3)
	if J&-72 == 160 {
		goto j
	}
	if d == 32 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 32
	p = 0
d:
	ao = 0
	ag = ao
	ah = ao
	ai = p
	aj = k
	goto i
x:
	al = 256
	goto y
z:
	j = l4
	goto A
B:
	o = j
	x = 9203405
	goto f
C:
	if j != 224 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 32
		goto E
	}
	o = j
	x = 9183080
	goto f
a:
	return 0
J:
	Fn14384(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ap = Fn14386(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	z = Fn14386(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	A = Fn14386(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	l = Fn14386(m, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aq = Fn14386(m, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	q = Fn14386(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	K = (l3 + 63) & -64
	ar = K - 1
	bu = Fn14486(m, q, 23346280, ar)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto b
	}
	if l2 != 0 {
		goto K
	}
	N = i & 1
	if N == 0 {
		goto k
	}
	if w != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 512
b:
	Y = 0
l:
	f = 0
	g = Y
c:
	if b != 0 {
		goto N
	}
m:
	ag = f
	ah = b
	ai = g
	aj = k
	goto i
F:
	p = 0
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 131072
	p = 0
	goto d
H:
	J = o
	goto I
j:
	if w == 0 {
		goto n
	}
	if uint32(bi) < uint32(d) {
		goto O
	}
	if d == 0 {
		goto n
	}
	base.MemoryCopy(m, c+48, w, d)
n:
	an = 0
	b = Fn14379(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if b != 0 {
		goto J
	}
	p = an
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 262144
	p = 0
	goto d
g:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != 0 {
		goto P
	}
	at = as
Q:
	if at == 0 {
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = as
	u = cf
S:
	e = Fn14471(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	h = 0
	ch = Fn14473(m, e, n, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		f = e
		g = h
		goto c
	}
	if l2 != 0 {
		goto T
	}
	if i&2 != 0 {
		goto U
	}
V:
	cI = Fn15223(m, l6, 3, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		f = e
		g = h
		goto c
	}
	X = e
o:
	a6 = 2
	if i&a6 != 0 {
		goto W
	}
	a7 = 1
X:
	f = X
	g = a7
	goto c
K:
	L = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(bw == L) == base.B2i32(bx != L) {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 2048
		f = L
		g = an
		goto c
	}
	O = i & 1
	goto g
k:
	if i&2 == 0 {
		O = N
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bz != 0 {
		O = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1024
	goto b
L:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 0 <= by {
		goto k
	}
	goto M
P:
	at = 0
	goto Q
R:
	bA = base.I32_div_u_s(ar, int32(160))
	au = 1
	av = K<<2 - au
	aw = d - au
	ax = aw + (c + 80)
	ay = base.B2i32(w != 0)
	az = v
Y:
	if b == 0 {
		goto Z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aA = bB
aa:
	aB = ay
	P = az
ab:
	bC = Fn15223(m, l6, 0, P)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto b
	}
	if aB&1 == 0 {
		goto ac
	}
ad:
	aC = 0
	aD = base.B2i32(d == aC)
	if aD == aC {
		goto ae
	}
af:
	if aD == 0 {
		goto ag
	}
ah:
	if d == 0 {
		goto p
	}
	B = aw
ai:
	aE = c + 16 + B
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	Q = bG + 1
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(Q)
	if B <= 0 {
		goto p
	}
	if Q&255 != Q {
		B = B - 1
		goto ai
	}
p:
	bH = Fn15099(m, c+48, d, c+80, 0, k)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto b
	}
	bJ = Fn15099(m, c+16, d, c+144, 0, k)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto b
	}
	if d != 0 {
		goto aj
	}
ak:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	bY = bX | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	b0 = bZ | 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(b0)
	b1 = Fn14416(m, c+80, d, A)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto b
	}
	aM = P + 1
	aN = Fn15228(m, A, b, l6)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if aN <= 0 {
		goto al
	}
	R = 0
	b4 = Fn15223(m, l6, 2, R)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		Y = R
		goto l
	}
	b6 = Fn15223(m, l6, 3, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		Y = R
		goto l
	}
	if l2 != 0 {
		S = av
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aP <= av {
		S = aP
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 4096
	goto b
am:
	b9 = Fn15223(m, l6, 2, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto b
	}
	if l2 != 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != cb {
		goto an
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto ao
	}
	aR = 0
ap:
	if aR == 0 {
		goto aq
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U != 0 {
		goto ar
	}
	E = 1
as:
	cc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if U != cc {
		F = E
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aT < t {
		F = E
		goto e
	}
	if U != 0 {
		goto at
	}
	aU = -1
au:
	if t < aT {
		goto s
	}
	if t <= 0 {
		goto av
	}
	aV = t<<2 - 4
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	V = aV + cd
	W = ce + aV
	aW = t + 1
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(aY) < uint32(aX) {
		F = E
		goto e
	}
	if uint32(aX) < uint32(aY) {
		goto s
	}
	aZ = 4
	a0 = aW - 1
	if 2 <= a0 {
		V = V - aZ
		W = W - aZ
		aW = a0
		goto aw
	}
	G = 0
h:
	if G == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8192
	goto b
Z:
	aA = 0
	goto aa
ac:
	bE = Fn16360(m, aA, c+48, d, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE <= 0 {
		goto b
	}
	goto ad
ae:
	base.MemoryCopy(m, c+16, c+48, d)
	goto af
ag:
	base.MemoryCopy(m, c+144, c+48, d)
	goto ah
aj:
	C = 0
ax:
	r = c + 80 + C
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = c + 144 + C
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bN = bL ^ bM
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bN)
	aF = 1
	aG = r + aF
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(D+aF))))
	bQ = bO ^ bP
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bQ)
	aH = 2
	aI = r + aH
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(D+aH))))
	bT = bR ^ bS
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bT)
	aJ = 3
	aK = r + aJ
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(D+aJ))))
	bW = bU ^ bV
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bW)
	aL = C + 4
	if d != aL {
		C = aL
		goto ax
	}
	goto ak
al:
	aO = 0
	if aN == aO {
		aB = aO
		P = aM
		goto ab
	}
	goto b
q:
	aQ = Fn15771(m, b, k, S, bA, c+16, d, A, l, K, l6, c+12, l5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if !(aQ <= 0) {
		goto am
	}
	T = 0
	if aQ != -1 {
		ay = T
		az = aM
		goto Y
	}
	f = T
	g = T
	goto c
r:
	if i&3 == 1 {
		X = 0
		goto o
	}
	n = l
	u = A
	goto S
an:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65536
	goto b
ao:
	aR = l
	goto ap
aq:
	if l != 0 {
		goto ay
	}
	aS = base.B2i32(s != 0)
az:
	G = aS
	goto h
ay:
	aS = -1
	goto az
ar:
	E = -1
	goto as
e:
	G = F
	goto h
at:
	aU = 1
	goto au
s:
	F = aU
	goto e
av:
	G = 0
	goto h
T:
	cj = Fn14450(m, q, n, 23346280)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		f = e
		g = h
		goto c
	}
	cl = Fn14396(m, ap, 0, q, u, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		f = e
		g = h
		goto c
	}
	cn = Fn15772(m, b, e, z, aq, n, ap, q, c+8)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		f = e
		g = h
		goto c
	}
	cp = Fn15223(m, l6, 3, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		f = e
		g = h
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a1 != n {
		goto aA
	}
aB:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 != u {
		goto aC
	}
aD:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 != z {
		goto aE
	}
	a5 = z
aF:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cz == 0 {
		f = e
		g = h
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cA == 0 {
		f = e
		g = h
		goto c
	}
	if a5 == 0 {
		f = e
		g = h
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = Fn15764(m, l1, c+48, d, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		f = e
		g = h
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cE
	X = e
	goto o
aA:
	Fn14406(m, a1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn14410(m, n)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	goto aB
aC:
	Fn14406(m, a2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn14410(m, u)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cv
	goto aD
aE:
	Fn14406(m, a3)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a4 = Fn14410(m, z)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	a5 = a4
	goto aF
U:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = Fn15776(m, b, e, n, u, cF, aq, l5)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		f = e
		g = h
		goto c
	}
	goto V
W:
	a7 = a6
	goto X
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a8 != 0 {
		goto aG
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = cK - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(cL+a9<<2)))
	if uint32(Z) <= uint32(H) {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Z - H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba - I
	aa = 1
	ab = (ba - aa) & 15
	if I&aa == 0 {
		ac = I
		ad = ab
		goto u
	}
	bb = 1
	bc = I - bb
	if ab != 0 {
		ac = bc
		ad = ab - bb
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	ac = bc
	ad = 15
u:
	if Z == H+aa {
		goto t
	}
	ae = ad
	bd = ac
aH:
	if ae == 0 {
		goto aI
	}
	af = ae - 1
aJ:
	if af != 0 {
		goto aK
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	be = 15
aL:
	bf = bd - 2
	if bf != 0 {
		ae = be
		bd = bf
		goto aH
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	goto m
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 - 1
	goto m
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	af = 15
	goto aJ
aK:
	be = af - 1
	goto aL
}
func Fn16269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aN, c, aO, aP, ab, aQ, p, aR, O, aS, ac, aT, aU, aV, ad int32
	var aW, aX, aY, aZ, P, ae, af, a0, a1, a2, a3, a4, ag, a5, ah, ai int32
	var aj, a6, a7, a8, a9, ak, ba, al, bb, bc, bd, am, be, an, bf, ao int32
	var ap, aq, q, bg, f, bh, bi, bj, bk, bl, bm, Q, bn, ar, R, C int32
	var bo, bp, as, bq, t, br, bs, bt, S, bu, T, bv, bw, D, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, g, h, d, i, o, x int32
	var j, bJ, at, y, E, bK, bL, bM, F, bN, bO, au, bP, av, bQ, bR int32
	var e, bS, bT, bU, aw, bV, bW, bX, U, bY, G, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, H, b9, ca, cb, cc, ax, ay, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, az, V, cm, aA, cn, co, cp, cq, cr, cs, aB int32
	var z, I, ct, cu, cv, u, J, cw, aC, cx, cy, aD, cz, aE, v, cA int32
	var aF, cB, cC, W, cD, cE, cF, K, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var aG, cO, aH, X, cP, aI, cQ, cR, w, cS, cT, cU, cV, cW, cX, A int32
	var cY, aJ, cZ, c0, c1, c2, c3, c4, c5, c6, Y, c7, aK, c8, c9, aL int32
	var da, B, Z, db, dc, aM, dd, L, de, df, aa, r, s, k, l, n int32
	var dg, dh, di, dj, dk, N int32
	_, _, _, _, _, _, _ = bW, b5, ca, cQ, cZ, c8, db
	b = 0
	aN = m.G0
	c = aN - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b
	if l0 == b {
		goto t
	}
	if l0 != 0 {
		goto u
	}
	p = 0
v:
	if p == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	O = aR
x:
	if p == 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ac = aS
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aT == 0 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = Fn16144(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	switch aY - 21 {
	case 0:
		h = b
		d = b
		i = b
		o = b
		x = b
		j = b
		goto e
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	default:
	}
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8977770, 293, 8475437)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 33, 112, am, am)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	r = b
	s = b
d:
	k = 0
	l = r
	n = s
b:
	Fn14151(m, l)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15124(m, n)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn14323(m, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn14323(m, k)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	N = 0
i:
	m.G0 = c + 112
	return N
t:
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15027(m, 8977770, 237, 8475437)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 33, 143, ab, ab)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		N = b
		goto i
	}
a:
	return 0
u:
	p = l0 + 24
	goto v
w:
	O = 0
	goto x
y:
	ac = 0
	goto z
A:
	Fn15026(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15027(m, 8977770, 255, 8475437)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 33, 122, ad, ad)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	N = b
	goto i
e:
	if h == 0 {
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	at = bJ
G:
	if 0 < at {
		goto H
	}
I:
	if x != 0 {
		goto J
	}
K:
	if i == 0 {
		w = b
		goto j
	}
	e = Fn14296(m, 23373956)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if e == 0 {
		goto L
	}
	bW = Fn14304(m, e, 129, 0, c+12)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if i == 0 {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = bY
N:
	bZ = Fn15169(m, i)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn16134(m, bZ)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if 0 < G {
		goto O
	}
P:
	b5 = Fn15030(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn15175(m, i)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	H = Fn15145(m, O, b7, ac)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn15031(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H != 0 {
		goto Q
	}
	ax = i
R:
	ay = 0
	cd = Fn15127(m, cc, ax, ay, ay, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd <= 0 {
		goto S
	}
	Fn15124(m, H)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = Fn15143(m, cg, c+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch <= 0 {
		k = e
		l = d
		n = b
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = Fn15127(m, cj, 0, c+32, c+16, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck <= 0 {
		k = e
		l = d
		n = b
		goto b
	}
	if G <= 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if az == 0 {
		goto T
	}
	aA = az
U:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = Fn15162(m, cn, aA)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if 0 < co {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn14223(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	k = e
	l = d
	n = b
	goto b
p:
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	bg = m.G0
	f = bg - 16
	m.G0 = f
	bh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bi = Fn16144(m, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 21 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bl = Fn16144(m, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if uint32(bl-21) < 6 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if Q == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bn != 4 {
		goto f
	}
	ar = Q + 4
W:
	R = *(*int32)(unsafe.Add(a, uint32(ar)))
	if R == 0 {
		goto f
	}
	C = Fn14149(m, R)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if C == 0 {
		goto q
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	if bp&16 == 0 {
		g = C
		goto c
	}
	as = 0
	Fn14152(m, C, as, as)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = C
c:
	m.G0 = f + 16
	h = aq
	d = g
	i = b
	o = b
	x = ap
	j = b
	goto e
B:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = an + 20
	ap = b
	aq = bf
	goto p
E:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ao = al + 8
	ap = bb
	aq = 0
	goto p
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj != 0 {
		goto X
	}
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8977770, 282, 8475437)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 33, 116, ak, ak)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	r = b
	s = b
	goto d
D:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(P)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if af != 0 {
		goto Y
	}
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8977770, 273, 8475437)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 33, 116, ag, ag)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	r = b
	s = b
	goto d
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	h = a0
	d = b
	i = af
	o = a2
	x = 0
	j = a1
	goto e
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	h = 0
	d = b
	i = aj
	o = a7
	x = b
	j = a6
	goto e
q:
	g = 0
	goto c
f:
	t = 0
	br = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bs = Fn16144(m, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if uint32(bs-21) < 6 {
		g = t
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if S == 0 {
		g = t
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if bu != 16 {
		g = t
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		g = t
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if bv <= 0 {
		g = t
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bw
	D = Fn14153(m, 4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if D == 0 {
		g = t
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn14142(m, f+12, f+8, f+4, f, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 32 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bD != 16 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = Fn14148(m, D, bE, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto k
	}
	g = D
	goto c
V:
	ar = q + 20
	goto W
k:
	Fn14151(m, D)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto q
F:
	at = -1
	goto G
H:
	y = 0
Z:
	E = 0
	if h == E {
		F = E
		goto l
	}
	if y < 0 {
		F = E
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if bK <= y {
		F = E
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+y<<2)))
	F = bM
l:
	bN = Fn16270(m, c+104, F, p)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		r = d
		s = b
		goto d
	}
	au = y + 1
	if h == 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	av = bP
ab:
	if au < av {
		y = au
		goto Z
	}
	goto I
aa:
	av = -1
	goto ab
m:
	r = d
	s = aa
	goto d
J:
	bQ = Fn16270(m, c+104, x, p)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		aa = b
		goto m
	}
	goto K
g:
	Fn15712(m, v)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15908(m, L, 8977770, 178)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	k = e
	l = d
	n = aF
	goto b
j:
	if l1 != 0 {
		B = l1
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = Fn16144(m, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 22 {
		goto ac
	}
ad:
	if d == 0 {
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if cX <= 0 {
		goto r
	}
	A = Fn14296(m, 23331388)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if A == 0 {
		aa = w
		goto m
	}
	aJ = 0
	cZ = Fn14304(m, A, 130, aJ, aJ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = Fn14309(m, A, c1, c2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c3 == c5 {
		B = A
		goto h
	}
	Fn14323(m, A)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	r = d
	s = w
	goto d
L:
	Fn15026(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn15027(m, 8977770, 311, 8475437)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aw = 0
	Fn15028(m, 33, 524320, aw, aw)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	k = e
	l = d
	n = b
	goto b
M:
	G = 0
	goto N
O:
	b3 = Fn16360(m, O, c+16, G, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 <= 0 {
		k = e
		l = d
		n = b
		goto b
	}
	goto P
Q:
	ax = H
	goto R
S:
	k = e
	l = d
	n = H
	goto b
o:
	if j == 0 {
		goto ae
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = cs
af:
	if 0 < aB {
		goto ag
	}
	X = b
ah:
	Fn15911(m, c+32, U)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aI == 0 {
		goto ai
	}
	cQ = Fn14319(m, aI, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	w = X
	goto j
T:
	V = Fn14198(m, 23330376)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	if V == 0 {
		k = e
		l = d
		n = b
		goto b
	}
	aA = V
	goto U
ae:
	aB = -1
	goto af
ag:
	z = 0
aj:
	I = 0
	if j == I {
		u = I
		goto n
	}
	if z < 0 {
		u = I
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if ct <= z {
		u = I
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+z<<2)))
	u = cv
n:
	J = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aC = Fn16901(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aC == 0 {
		goto s
	}
	if J == 0 {
		goto ak
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	aD = cy
al:
	if J == 0 {
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aE = cz
an:
	v = Fn15713(m, aD, aC, aE)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if v == 0 {
		goto s
	}
	aF = 0
	cB = Fn15046(m, v)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB <= 0 {
		goto ao
	}
	W = 0
	cD = Fn15051(m, v, W, c+108, c+32, U)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD <= 0 {
		L = W
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	K = Fn15905(m, cF, 8977770, 164)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if K == 0 {
		L = W
		goto g
	}
	cH = Fn15051(m, v, K, c+108, c+32, U)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if 0 < cH {
		goto ap
	}
	L = K
	goto g
aq:
	X = aF
	goto ah
ap:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn14152(m, cJ, K, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15712(m, v)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn15908(m, 0, 8977770, 178)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aG = z + 1
	if j == 0 {
		goto ar
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = cO
as:
	if aG < aH {
		z = aG
		goto aj
	}
	goto aq
s:
	k = e
	l = d
	n = 0
	goto b
ak:
	aD = 0
	goto al
am:
	aE = 0
	goto an
ao:
	L = 0
	goto g
ar:
	aH = -1
	goto as
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	w = X
	goto j
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if Z == 0 {
		goto at
	}
	db = Fn14319(m, Z, B)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aM = Z
au:
	Fn14151(m, d)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	N = aM
	goto i
av:
	aL = Fn14296(m, 23331500)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aL == 0 {
		r = d
		s = w
		goto d
	}
	B = aL
	goto h
ac:
	cV = Fn16276(m, l0, 2, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto av
	}
	goto ad
r:
	Y = Fn14296(m, 23331388)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if Y == 0 {
		aa = w
		goto m
	}
	aK = 0
	c8 = Fn14304(m, Y, 130, aK, aK)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	B = Y
	goto h
at:
	aM = B
	goto au
}
func Fn16474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var bE, c, p, q, b, bF, bG, bH, ak, bI, al, d, f, bJ, e, bK int32
	var N, am, an, r, ao, s, ap, aq, ar, bL, as, O, at, au, P, bM int32
	var av, aw, ax, ay, az, Q, aA, aB, aC, bN, aD, aE, R, aF, t, aG int32
	var bO, bP, aH, aI, u, i, bQ, v, aJ, bR, bS, aK, bT, aL, bU, bV int32
	var aM, bW, aN, bX, bY, aO, bZ, aP, b0, b1, S, T, aQ, w, U, b2 int32
	var b3, b4, V, aR, aS, b5, b6, aT, aU, aV, x, j, b7, y, aW, b8 int32
	var b9, aX, ca, aY, cb, cc, aZ, cd, a0, ce, cf, a1, cg, a2, ch, ci int32
	var W, X, a3, z, Y, cj, ck, cl, Z, a4, aa, cm, cn, h, A, a5 int32
	var a6, co, a7, cp, a8, cq, cr, ab, ac, ad, a9, cs, ct, ba, bb, bc int32
	var B, ae, bd, be, bf, C, cu, D, bg, E, bh, bi, cv, bj, bk, bl int32
	var bm, bn, F, G, af, bo, bp, H, bq, cw, br, bs, bt, k, bu, I int32
	var bv, J, bw, cx, cy, cz, bx, by, ag, K, ah, ai, bz, cA, cB, aj int32
	var bA, cC, L, bB, cD, cE, bC, cF, cG, g, l, n, cH, cI, cJ, bD int32
	var o int32
	_ = cu
	bE = m.G0
	c = bE - 144
	m.G0 = c
	p = -1
	if l7 != 0 {
		goto g
	}
	q = 23440220
h:
	b = Fn15178(m, q)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l1 <= 0 {
		o = p
		goto b
	}
	if l3 <= 0 {
		o = p
		goto b
	}
	if b <= 0 {
		o = p
		goto b
	}
	if l3 <= l4 {
		goto i
	}
j:
	Fn15026(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15027(m, 8980293, 222, 9202033)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 4, 121, ak, ak)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	o = p
b:
	m.G0 = c + 144
	return o
g:
	q = l7
	goto h
a:
	return 0
k:
	al = b ^ -1
	d = l4 + al
	f = Fn15905(m, d, 8980293, 227)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	e = Fn15905(m, l4, 8980293, 231)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if l8 != 0 {
		goto l
	}
	N = q
m:
	am = l2 + l3
	if l4 == 1 {
		goto n
	}
	an = l4 & -2
	r = l3
	ao = am
	s = l4 + e - 2
o:
	ap = 0
	aq = base.B2i32(r != ap)
	ar = ao - aq
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if r != 0 {
		goto p
	}
	as = ap
q:
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(as)
	O = r - aq
	at = 0
	au = base.B2i32(O != at)
	P = ar - au
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if O != 0 {
		goto r
	}
	av = at
s:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(av)
	aw = O - au
	ax = 2
	ay = s - ax
	az = an - ax
	if az != 0 {
		an = az
		r = aw
		ao = P
		s = ay
		goto o
	}
	if l4&1 == 0 {
		goto t
	}
	Q = aw
	aA = P
	aB = ay + 2
u:
	aC = 0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aA-base.B2i32(Q != aC)))))
	if Q != 0 {
		goto v
	}
	aD = aC
w:
	*(*uint8)(unsafe.Add(a, uint32(aB-1))) = uint8(aD)
t:
	aE = -1
	R = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aF != 0 {
		goto x
	}
	t = aE
y:
	aG = b + e
	bO = Fn16473(m, c - -64, b, aG+1, d, N)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		g = t
		l = e
		n = aE
		goto c
	}
	aH = 3
	aI = b & aH
	if uint32(aH) <= uint32(b-1) {
		goto z
	}
	T = R
A:
	aQ = aI
	w = c - -64 + T
	U = T + e + 1
B:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b4 = b2 ^ b3
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(b4)
	V = 1
	aR = aQ - V
	if aR != 0 {
		aQ = aR
		w = w + V
		U = U + V
		goto B
	}
C:
	aS = -1
	b5 = Fn16473(m, f, d, c - -64, b, N)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		g = t
		l = e
		n = aS
		goto c
	}
	if d <= 0 {
		goto e
	}
	aT = 3
	aU = d & aT
	aV = 0
	if uint32(aT) <= uint32(l4-b-2) {
		goto D
	}
	X = aV
E:
	a3 = aU
	z = X + f
	Y = X + b + e + 1
F:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cl = cj ^ ck
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cl)
	Z = 1
	a4 = a3 - Z
	if a4 != 0 {
		a3 = a4
		z = z + Z
		Y = Y + Z
		goto F
	}
e:
	aa = 0
	cm = Fn15099(m, l5, l6, c, aa, q)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		g = t
		l = e
		n = aS
		goto c
	}
	h = 0
	if b == h {
		goto G
	}
	if b != 1 {
		goto H
	}
	ad = h
	a9 = h
I:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f+ad))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	ba = a9 | (cs ^ ct)
J:
	bb = ba
K:
	bc = h - base.B2i32(bb|aF == 0)
	if d <= b {
		goto L
	}
	B = b
	ae = 0
	bd = b<<1 ^ -1 + l4
	be = bc
	bf = aa
M:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+f))))
	cu = base.B2i32(C == 1)
	if C == 1 {
		goto N
	}
	D = 0
O:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = D
	bg = -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = D ^ bg
	if C == 1 {
		goto P
	}
	E = ae
Q:
	if C != 0 {
		goto R
	}
	bh = -1
S:
	bi = bh & be
	cv = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bj = cv&bf | B&D
	bk = 1
	bl = bd - bk
	if bl != 0 {
		B = B + bk
		ae = E
		bd = bl
		be = bi
		bf = bj
		goto M
	}
	bm = E
	bn = bi
	F = bj
T:
	G = d + al
	af = (G - l1) & (b - d) >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = af
	bo = -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = af ^ bo
	bp = 0
	H = d + (F ^ bo)
	if bp <= l1-H|H {
		goto U
	}
	bq = bp
V:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	br = cw&l1 | af&G
	if 2 <= G {
		goto W
	}
X:
	ag = bn & bq
	if 0 < br {
		goto Y
	}
f:
	Fn15026(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn15027(m, 8980293, 332, 9202033)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bC = 0
	Fn15028(m, 4, 121, bC, bC)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn15025(m, ag&1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	g = ag
	l = e
	n = H
c:
	Fn15911(m, c - -64, 64)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15910(m, f, d, 8980293, 337)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn15910(m, l, l4, 8980293, 338)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	bD = g ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bD
	o = bD | g&n
	goto b
i:
	if uint32(b<<1+2) <= uint32(l4) {
		goto k
	}
	goto j
d:
	g = 0
	l = 0
	n = -1
	goto c
l:
	N = l8
	goto m
n:
	Q = l3
	aA = am
	aB = l4 + e
	goto u
p:
	as = bL
	goto q
r:
	av = bM
	goto s
v:
	aD = bN
	goto w
x:
	t = R
	goto y
z:
	u = R
Z:
	i = c - -64 + u
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = u + e
	aJ = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(v+aJ))))
	bS = bQ ^ bR
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bS)
	aK = i + aJ
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = 2
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(v+aL))))
	bV = bT ^ bU
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bV)
	aM = i + aL
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = 3
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(v+aN))))
	bY = bW ^ bX
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bY)
	aO = i + aN
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = 4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aP))))
	b1 = bZ ^ b0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(b1)
	S = u + aP
	if b&2147483644 != S {
		u = S
		goto Z
	}
	if aI == 0 {
		goto C
	}
	T = S
	goto A
D:
	x = aV
aa:
	j = x + f
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = x + aG
	aW = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+aW))))
	b9 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b9)
	aX = j + aW
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = 2
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(y+aY))))
	cc = ca ^ cb
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cc)
	aZ = j + aY
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = 3
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(y+a0))))
	cf = cd ^ ce
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cf)
	a1 = j + a0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = 4
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(y+a2))))
	ci = cg ^ ch
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(ci)
	W = x + a2
	if d&2147483644 != W {
		x = W
		goto aa
	}
	if aU == 0 {
		goto e
	}
	X = W
	goto E
G:
	bb = 0
	goto K
H:
	A = h
	a5 = h
ab:
	a6 = f + A
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = c + A
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	a8 = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a8))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a7+a8))))
	ab = a5 | (co ^ cp) | (cq ^ cr)
	ac = A + 2
	if b&-2 != ac {
		A = ac
		a5 = ab
		goto ab
	}
	if b&1 == 0 {
		ba = ab
		goto J
	}
	ad = ac
	a9 = ab
	goto I
L:
	bm = 0
	bn = bc
	F = aa
	goto T
N:
	D = ae ^ -1
	goto O
P:
	E = bg
	goto Q
R:
	bh = E
	goto S
U:
	bq = bm
	goto V
W:
	bs = 1
	bt = b + bs
	k = bs
ac:
	bu = d - k
	if bt < bu {
		goto ad
	}
ae:
	by = k << 1
	if by < G {
		k = by
		goto ac
	}
	goto X
ad:
	if k&(F-b) != 0 {
		goto af
	}
	I = 0
ag:
	bv = I ^ -1
	J = bt
ah:
	bw = J + f
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(J+(k+f)))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bv
	cz = cx&bv | cy&I
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cz)
	bx = J + 1
	if bx < bu {
		J = bx
		goto ah
	}
	goto ae
af:
	I = 255
	goto ag
Y:
	K = l0
	ah = b + f + 1
	ai = b + F - l4 + 2
	bz = br
ai:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aj = (ai | H) >> 31 & (ag & 255)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aj
	bA = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bA
	cC = cA&bA | aj&cB
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cC)
	L = 1
	bB = bz - L
	if bB != 0 {
		K = K + L
		ah = ah + L
		ai = ai + L
		bz = bB
		goto ai
	}
	goto f
	goto f
}
func Fn17005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, Z, b3, I, b4, b5, b6, b7, b8, b9, ca, aa, cb, aM, cc, aN int32
	var aO, cd, ce, i, aP, aQ, aR, cf, aS, ab, J, K, cg, ch, ci, r int32
	var cj, ck, cl, aT, aU, cm, aV, s, ac, L, cn, co, cp, n, cq, cr int32
	var cs, ct, cu, cv, aW, aX, cw, aY, cx, cy, aZ, cz, a0, t, ad, N int32
	var cA, cB, cC, o, cD, cE, cF, cG, cH, cI, a1, a2, cJ, a3, f, ae int32
	var af, cK, ag, a4, cL, a5, u, ah, O, cM, cN, cO, c, cP, ai, cQ int32
	var a6, v, aj, P, cR, cS, cT, w, cU, cV, cW, cX, a7, a8, cY, a9 int32
	var ba, ak, cZ, bb, c0, bc, x, al, Q, c1, c2, c3, y, c4, bd, be int32
	var c5, bf, bg, c6, bh, c7, bi, c8, c9, da, bj, k, g, h, db, dc int32
	var dd, bk, bl, bm, l, de, bn, z, R, df, dg, dh, A, di, dj, dk int32
	var dl, bo, dm, bp, bq, dn, br, B, am, S, do, dp, dq, d, bs, dr int32
	var bt, C, an, T, ds, dt, du, e, bu, dv, bv, ao, ap, aq, dw, bw int32
	var dx, dy, bx, dz, dA, ar, as, at, D, U, au, dB, by, dC, dD, bz int32
	var dE, dF, V, W, X, av, dG, bA, dH, dI, bB, dJ, dK, aw, ax, ay int32
	var bC, bD, az, dL, bE, dM, dN, dO, bF, aA, E, F, aB, bG, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, G, aC, aD, aE, aF, dY, bH, dZ, d0 int32
	var bI, d1, d2, aG, d3, d4, d5, d6, aH, aI, aJ, d7, bJ, d8, d9, bK int32
	var ea, eb, aK, bL, bM, aL, ec, bN, ed, ee, ef, bO, bP, p, b, bQ int32
	var bR, eg, bS, bT, bU, eh, bV, bW, ei, ej, ek, el, H, em, en, bX int32
	var bY, eo, bZ, b0, ep, Y, b1, b2, j int32
	q = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if Z&2 != 0 {
		j = q
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	if b3 != 0 {
		j = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+21)))
	if b5&16 == 0 {
		goto F
	}
	if Z&64 == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if b6&(I^-1) == 0 {
		j = q
		goto c
	}
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b9 = Fn16890(m, b7, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto G
	}
	aM = 32
H:
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	aN = 256
	aO = int32(uint32(cc)>>1)&aN | aM ^ aN
	cd = Fn16983(m, l0, l3, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto I
	}
	i = aO
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aR == 0 {
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cf
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	J = aQ + base.B2i32(aQ != aS-1)
	K = 0
	if ab == K {
		r = K
		goto k
	}
	if J < 0 {
		r = K
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cg <= J {
		r = K
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+J<<2)))
	r = ci
k:
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	ck = Fn16789(m, r, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto w
	}
	if i&32 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	f = i | 28
f:
	ae = 0
	if f&4 == ae {
		j = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if af&16 != 0 {
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+132)))
	if cK&16 != 0 {
		goto M
	}
	if af&8 != 0 {
		goto d
	}
N:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if a4 == 0 {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cL
P:
	if 0 < a5 {
		goto Q
	}
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	if b0 != 0 {
		goto S
	}
	if f&32 != 0 {
		Y = ag
		goto l
	}
d:
	b1 = I
	b2 = f
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b1
	j = b2
c:
	return j
F:
	if Z&96 == 0 {
		goto v
	}
	j = q
	goto c
a:
	return 0
G:
	aa = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+84)))
	if cb&32 == aa {
		j = aa
		goto c
	}
	aM = aa
	goto H
I:
	i = aO | 64
	goto J
K:
	aS = -1
	goto L
w:
	aT = J + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aU == 0 {
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cm
V:
	if aT < aV {
		goto W
	}
X:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+21)))
	if cy&16 == 0 {
		f = i
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aZ == 0 {
		goto Y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cz
Z:
	if a0 <= 0 {
		f = i
		goto f
	}
	t = 0
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = 0
	if ad == N {
		o = N
		goto m
	}
	if t < 0 {
		o = N
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cA <= t {
		o = N
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+t<<2)))
	o = cC
m:
	cD = *(*int32)(unsafe.Add(a, uint32(o)+40))
	cE = Fn16890(m, cD, aP)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	cH = Fn16789(m, o, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	f = i | 4
	goto f
U:
	aV = -1
	goto V
W:
	s = aT
ab:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = 0
	if ac == L {
		n = L
		goto n
	}
	if s < 0 {
		n = L
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cn <= s {
		n = L
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co+s<<2)))
	n = cp
n:
	cq = *(*int32)(unsafe.Add(a, uint32(n)+40))
	cr = Fn16890(m, cq, aP)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto ac
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	cu = Fn16789(m, n, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		f = i | 12
		goto f
	}
ac:
	aW = s + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aX == 0 {
		goto ad
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cw
ae:
	if aW < aY {
		s = aW
		goto ab
	}
	goto X
ad:
	aY = -1
	goto ae
Y:
	a0 = -1
	goto Z
af:
	f = i
	goto f
x:
	a1 = t + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2 == 0 {
		goto ag
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cJ
ah:
	if a1 < a3 {
		t = a1
		goto aa
	}
	goto af
ag:
	a3 = -1
	goto ah
l:
	if Y&(I^-1) == 0 {
		j = ae
		goto c
	}
	b1 = I | Y
	b2 = f | 128
	goto T
M:
	if af&4 == 0 {
		goto N
	}
	goto d
O:
	a5 = -1
	goto P
Q:
	u = q
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	O = 0
	if ah == O {
		c = O
		goto o
	}
	if u < 0 {
		c = O
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cM <= u {
		c = O
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+u<<2)))
	c = cO
o:
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != 0 {
		goto aj
	}
	if f&32 == 0 {
		goto g
	}
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	if ba == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cZ == 1 {
		goto am
	}
	bj = ba
	k = ak
	g = 0
an:
	if k == 0 {
		H = g
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	if h == 0 {
		H = g
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if db == 1 {
		goto ao
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if dd != 1 {
		goto ap
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bk == 0 {
		goto e
	}
	bl = k
	bm = bk
aq:
	l = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if l == 0 {
		goto ar
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = de
as:
	if bn <= 0 {
		goto e
	}
	z = 0
at:
	R = 0
	if l == R {
		A = R
		goto q
	}
	if z < 0 {
		A = R
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if df <= z {
		A = R
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+z<<2)))
	A = dh
q:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if di == 4 {
		goto au
	}
av:
	bo = z + 1
	if l == 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = dm
ax:
	if bo < bp {
		z = bo
		goto at
	}
e:
	Fn17054(m, g)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
g:
	bX = u + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bY == 0 {
		goto ay
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = eo
az:
	if bX < bZ {
		u = bX
		goto ai
	}
	goto R
aj:
	if ai == 0 {
		goto aA
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	a6 = cQ
aB:
	if a6 <= 0 {
		goto g
	}
	v = 0
aC:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = 0
	if aj == P {
		w = P
		goto r
	}
	if v < 0 {
		w = P
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cR <= v {
		w = P
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+v<<2)))
	w = cT
r:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if cU == 4 {
		goto aD
	}
aE:
	a7 = v + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == 0 {
		goto aF
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cY
aG:
	if a7 < a9 {
		v = a7
		goto aC
	}
	goto g
aA:
	a6 = -1
	goto aB
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cW = Fn16890(m, cV, cP)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto ak
	}
	goto aE
aF:
	a9 = -1
	goto aG
p:
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = en & ag
	goto l
h:
	Fn17054(m, H)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto p
al:
	H = 0
	goto h
am:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb == 0 {
		goto aH
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = c0
aI:
	if bc <= 0 {
		goto y
	}
	x = 0
aJ:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = 0
	if al == Q {
		y = Q
		goto s
	}
	if x < 0 {
		y = Q
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c1 <= x {
		y = Q
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+x<<2)))
	y = c3
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c4 != 4 {
		goto aK
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bg != 0 {
		bh = bg
		goto aL
	}
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	bh = c6
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = Fn16660(m, c7, bh)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if bi == 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	bj = da
	k = c9
	g = bi
	goto an
aH:
	bc = -1
	goto aI
aK:
	bd = x + 1
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if be == 0 {
		goto aM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = c5
aN:
	if bd < bf {
		x = bd
		goto aJ
	}
	goto y
aM:
	bf = -1
	goto aN
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bW == 0 {
		goto e
	}
	ei = Fn16890(m, g, bW)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn17054(m, g)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ei != 0 {
		goto g
	}
	goto p
ap:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bq == 0 {
		goto aP
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dn
aQ:
	if br <= 0 {
		goto e
	}
	B = 0
aR:
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = 0
	if am == S {
		d = S
		goto t
	}
	if B < 0 {
		d = S
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if do <= B {
		d = S
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+B<<2)))
	d = dq
t:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bs == 0 {
		goto aS
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dr
aT:
	if 0 < bt {
		goto aU
	}
aV:
	bT = B + 1
	bU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bU == 0 {
		goto aW
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = eh
aX:
	if bT < bV {
		B = bT
		goto aR
	}
	goto e
ao:
	if g == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if dc == 1 {
		goto aO
	}
	bl = h
	bm = g
	goto aq
ar:
	bn = -1
	goto as
au:
	dj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dk = Fn16890(m, bm, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 0 {
		H = g
		goto h
	}
	goto av
aw:
	bp = -1
	goto ax
aP:
	br = -1
	goto aQ
aS:
	bt = -1
	goto aT
aU:
	C = 0
aY:
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = 0
	if an == T {
		e = T
		goto u
	}
	if C < 0 {
		e = T
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if ds <= C {
		e = T
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt+C<<2)))
	e = du
u:
	if d == 0 {
		b = -1
		goto b
	}
	if e == 0 {
		b = -1
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu != dv {
		b = -1
		goto b
	}
	bv = -1
	switch bu {
	case 0:
		goto aZ
	case 1, 2, 6:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 7:
		goto a4
	case 8:
		goto a5
	default:
		p = bv
	}
i:
	b = p
b:
	if b == 0 {
		H = g
		goto h
	}
	bQ = C + 1
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bR == 0 {
		goto a6
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = eg
a7:
	if bQ < bS {
		C = bQ
		goto aY
	}
	goto aV
a5:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = aL - ec
	if bN != 0 {
		goto a8
	}
	if aL == 0 {
		goto a9
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	ef = Fn28009(m, ed, ee, aL)
	a = m.M
	bO = ef
ba:
	bP = bO
bb:
	p = bP
	goto i
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	bJ = aJ - d7
	if bJ != 0 {
		aK = bJ
		goto z
	}
	if aJ != 0 {
		goto bc
	}
bd:
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = ea - eb
z:
	b = aK
	goto b
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = Fn16890(m, d3, d4)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b = d5
	goto b
a0:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	dY = *(*int32)(unsafe.Add(a, uint32(aE)))
	bH = aF - dY
	if bH != 0 {
		aG = bH
		goto A
	}
	if aF != 0 {
		goto be
	}
bf:
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = d1 - d2
A:
	b = aG
	goto b
aZ:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax == 0 {
		b = -1
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay == 0 {
		p = bv
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = az - dL
	if bE != 0 {
		goto bg
	}
	if az == 0 {
		goto bh
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	dO = Fn28009(m, dM, dN, az)
	a = m.M
	bF = dO
bi:
	aA = bF
bj:
	if aA != 0 {
		p = aA
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aB = -1
	if E == 0 {
		G = aB
		goto j
	}
	if F == 0 {
		G = aB
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if bG != dP {
		G = aB
		goto j
	}
	switch bG - 1 {
	case 0:
		goto bk
	default:
	case 4:
		G = 0
		goto j
	case 5:
		goto bl
	}
	dV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dX = Fn14155(m, dV, dW)
	a = m.M
	G = dX
j:
	aC = G
B:
	b = aC
	goto b
a3:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as == 0 {
		b = -1
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at == 0 {
		b = -1
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	U = *(*int32)(unsafe.Add(a, uint32(as)))
	if U == 0 {
		goto bm
	}
	if D == 0 {
		b = 1
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	by = au - dB
	if by != 0 {
		V = by
		goto C
	}
	if au != 0 {
		goto bn
	}
bo:
	dE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	V = dE - dF
C:
	if V != 0 {
		p = V
		goto i
	}
bp:
	W = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if W == 0 {
		b = -1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if X == 0 {
		p = -1
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	bA = av - dG
	if bA != 0 {
		aw = bA
		goto D
	}
	if av != 0 {
		goto bq
	}
br:
	dJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aw = dJ - dK
D:
	b = aw
	goto b
a1:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	bw = aq - dw
	if bw != 0 {
		ar = bw
		goto E
	}
	if aq != 0 {
		goto bs
	}
bt:
	dz = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ar = dz - dA
E:
	b = ar
	goto b
bs:
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bx = Fn28009(m, dx, dy, aq)
	a = m.M
	if bx != 0 {
		ar = bx
		goto E
	}
	goto bt
bm:
	if D == 0 {
		goto bp
	}
	b = -1
	goto b
bn:
	dC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bz = Fn28009(m, dC, dD, au)
	a = m.M
	if bz != 0 {
		V = bz
		goto C
	}
	goto bo
bq:
	dH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bB = Fn28009(m, dH, dI, av)
	a = m.M
	if bB != 0 {
		aw = bB
		goto D
	}
	goto br
bg:
	bF = bE
	goto bi
bh:
	aA = 0
	goto bj
bk:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aC = dT - dU
	goto B
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dS = Fn16152(m, dQ, dR)
	a = m.M
	aC = dS
	goto B
be:
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bI = Fn28009(m, dZ, d0, aF)
	a = m.M
	if bI != 0 {
		aG = bI
		goto A
	}
	goto bf
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bK = Fn28009(m, d8, d9, aJ)
	a = m.M
	if bK != 0 {
		aK = bK
		goto z
	}
	goto bd
a8:
	bO = bN
	goto ba
a9:
	bP = 0
	goto bb
a6:
	bS = -1
	goto a7
aW:
	bV = -1
	goto aX
ay:
	bZ = -1
	goto az
S:
	if f&32 == 0 {
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ep == 0 {
		Y = ag
		goto l
	}
	goto d
	goto d
}
func Fn19975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ao, aV, b, ap, aq, I, ar, aW, aX, aY, aZ, as, R, a0, at, a1 int32
	var au, J, K, c, u, S, T, C, a2, a3, a4, v, L, a5, U, V int32
	var a6, a7, av, j, w, W, aw, N, X, Y, ax, a8, ay, a9, az, aA int32
	var ba, aB, bb, aC, aD, aE, bc, bd, be, aF, D, bf, bg, bh, bi, aG int32
	var bj, aH, bk, aI, aJ, E, bl, aK, aL, aM, O, Z, aa, bm, bn, P int32
	var bo, bp, bq, br, ab, bs, aN, ac, ad, aO, aP, x, d, bt, bu, bv int32
	var y, bw, bx, aQ, aR, l, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, z, n, ae, bS, af, ag int32
	var ah, ai, aj, aS, o, p, k, q, r, s, bT, bU, bV, bW, e, F int32
	var f, G, H, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, h, g, i, t, ce, aT, Q, cf, ak, cg, ch, al int32
	var am, ci, an, cj, aU, A, B int32
	_, _, _, _, _, _ = bp, bL, bN, bU, b8, ca
	ao = 0
	aV = m.G0
	b = aV - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	if l0 == ao {
		goto s
	}
	ap = 8892582
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch aq - 109 {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8:
		I = ap
		goto g
	case 9:
		goto u
	default:
	}
	if aq != 186 {
		I = ap
		goto g
	}
t:
	I = 8923010
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ar = 21
	Fn19918(m, ar, 8599197, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 142342
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796958
	Fn19918(m, 21, 9006668, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	A = ar
	B = b
b:
	m.G0 = B + 32
	return A
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if aY != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
w:
	if l1 != 0 {
		goto x
	}
	as = 9357320
y:
	R = as
z:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a0 == 0 {
		goto A
	}
	at = Fn19971(m, l0, R, -1, 128, 0, b+24, b+28)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if at != 0 {
		ae = at
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if au != 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = bR
	n = 0
c:
	if n == 0 {
		R = z
		goto z
	}
	ae = n
i:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = l0
	ag = l4
	ah = bS
	ai = b
	aj = ae
C:
	aS = 0
	if ah == aS {
		h = af
		g = ag
		i = ai
		t = aj
		goto d
	}
	o = af
	p = ag
	k = ah
	q = aS
	r = ai
	s = aj
e:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+151)))
	if bT != 0 {
		goto D
	}
E:
	Fn19921(m, k)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if q == 0 {
		h = o
		g = p
		i = r
		t = s
		goto d
	}
	e = o
	F = p
	f = q
	G = r
	H = s
F:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(bX) <= uint32(f) {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(bY) <= uint32(f) {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(f) < uint32(b0) {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = f
	h = e
	g = F
	i = G
	t = H
d:
	if t != 0 {
		goto k
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ce != 0 {
		goto k
	}
	aT = 0
	if g != 0 {
		aU = aT
		goto l
	}
	A = aT
	B = i
	goto b
s:
	I = 9082591
	goto g
a:
	return 0
v:
	Fn19992(m, l0, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto w
x:
	as = l1
	goto y
A:
	ae = 0
	goto i
B:
	J = 0
	K = J
	c = au
	u = J
	S = J
	T = J
H:
	C = Fn19972(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l2 == 0 {
		aN = K
		ac = c
		ad = u
		aO = S
		aP = T
		goto m
	}
	if C != 100 {
		goto I
	}
	if K != 0 {
		j = u
		w = S
		goto J
	}
K:
	if c != 0 {
		goto L
	}
	v = 0
M:
	L = Fn19943(m, l0, base.I64_extend_i32_u(v<<3|4))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if L == 0 {
		af = l0
		ag = l4
		ah = c
		ai = b
		aj = C
		goto C
	}
	if v != 0 {
		goto N
	}
O:
	if C != 100 {
		O = L
		Z = v
		aa = T
		goto n
	}
	j = L
	w = v
J:
	W = j + w<<2
	if w <= 0 {
		goto P
	}
	aw = 0
	N = aw
	X = W
	Y = aw
Q:
	ax = Fn19994(m, c, N)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	if c == 0 {
		goto h
	}
	if ax != 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ay == 0 {
		goto o
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if uint32(a9) <= uint32(N) {
		goto o
	}
	aB = ay + Y
R:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aD == 0 {
		goto S
	}
T:
	bd = Fn19983(m, aC, aD)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aF = bd
U:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF
	if int64(1)<<(uint(base.I64_extend_i32_u(bb&63))%64)&-6148914691236517206 != 0 {
		goto h
	}
	D = 100
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if bf != 0 {
		o = l0
		p = l4
		k = c
		q = j
		r = b
		s = D
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bg != 0 {
		o = l0
		p = l4
		k = c
		q = j
		r = b
		s = D
		goto e
	}
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < bi {
		goto V
	}
W:
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(aG)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = bj + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aH == aG {
		o = l0
		p = l4
		k = c
		q = j
		r = b
		s = D
		goto e
	}
	Fn19984(m, aH, 8397351, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+168))
	if aJ == 0 {
		o = l0
		p = l4
		k = c
		q = j
		r = b
		s = D
		goto e
	}
	E = aJ
X:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 7
	bl = *(*int32)(unsafe.Add(a, uint32(E)+40))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = bl + 1
	aK = *(*int32)(unsafe.Add(a, uint32(E)+168))
	if aK != 0 {
		E = aK
		goto X
	}
	o = l0
	p = l4
	k = c
	q = j
	r = b
	s = D
	goto e
Y:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(x)+151)))
	if bt != 0 {
		goto Z
	}
	y = 0
aa:
	Fn19921(m, x)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = bx - 1
ab:
	aR = 1
	l = aQ + aR
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[31]))))
	if bz&aR != 0 {
		aQ = l
		goto ab
	}
	if d == 0 {
		z = l
		n = y
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bA) <= uint32(d) {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bB) <= uint32(d) {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(bD) {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
	z = l
	n = y
	goto c
f:
	goto Y
m:
	if C == 100 {
		K = aN
		c = ac
		u = ad
		S = aO
		T = aP
		goto H
	}
	x = ac
	d = ad
	goto f
n:
	bm = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, Z, aa, O)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bm == 0 {
		aN = 1
		ac = P
		ad = O
		aO = Z
		aP = aa
		goto m
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(P)+151)))
	if bo != 0 {
		goto ad
	}
ae:
	Fn19921(m, P)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn19992(m, l0, ab)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	e = l0
	F = l4
	f = O
	G = b
	H = ab
	goto F
I:
	if C != 101 {
		x = c
		d = u
		goto f
	}
	if K != 0 {
		x = c
		d = u
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if a3&1 != 0 {
		goto K
	}
	x = c
	d = u
	goto f
L:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	v = a4
	goto M
N:
	U = 0
	V = L
af:
	a6 = Fn19993(m, c, U)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	av = U + 1
	if v != av {
		U = av
		V = V + 4
		goto af
	}
	goto O
P:
	aM = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(W+aM<<2))) = 0
	O = j
	Z = w
	aa = W
	goto n
ah:
	aM = w
	goto ag
h:
	aL = N + 1
	if w != aL {
		N = aL
		X = X + 4
		Y = Y + 40
		goto Q
	}
	goto ah
o:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = 25
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = aA
	Fn19992(m, az, aA)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aB = 23768744
	goto R
S:
	aE = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if bc == aE {
		aF = aE
		goto U
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto W
ad:
	bp = Fn19982(m, P)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ae
Z:
	bu = Fn19982(m, x)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	y = bu
	goto aa
p:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bF != 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, _consts[32]))
	if bH != 0 {
		goto aj
	}
ak:
	bP = *(*int32)(unsafe.Add(a, _consts[33]))
	m.T0[bP].(func(*base.Module, int32))(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	z = l
	n = y
	goto c
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	z = l
	n = y
	goto c
ai:
	Fn19923(m, l0, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	z = l
	n = y
	goto c
aj:
	bI = *(*int32)(unsafe.Add(a, _consts[34]))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = 25704416
	bM = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bM - bJ
	bN = 25704452
	bO = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bO - 1
	goto ak
D:
	bU = Fn19982(m, k)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto E
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if b2 != 0 {
		goto al
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if b4 != 0 {
		goto am
	}
an:
	cc = *(*int32)(unsafe.Add(a, _consts[33]))
	m.T0[cc].(func(*base.Module, int32))(m, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	h = e
	g = F
	i = G
	t = H
	goto d
G:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = f
	h = e
	g = F
	i = G
	t = H
	goto d
al:
	Fn19923(m, e, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	h = e
	g = F
	i = G
	t = H
	goto d
am:
	b5 = *(*int32)(unsafe.Add(a, _consts[34]))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 25704416
	b9 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = b9 - b6
	ca = 25704452
	cb = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = cb - 1
	goto an
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	A = aU
	B = i
	goto b
k:
	Q = Fn19983(m, h, t)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	if Q == 0 {
		goto q
	}
	ak = Fn19995(m, h)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if ak == 0 {
		goto r
	}
	ch = Fn28022(m, ak)
	a = m.M
	al = ch + 1
	am = Fn19930(m, base.I64_extend_i32_u(al))
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if am == 0 {
		goto r
	}
	if al != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	A = Q
	B = i
	goto b
q:
	if g == 0 {
		A = Q
		B = i
		goto b
	}
	aU = Q
	goto l
r:
	an = 7
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	Fn19992(m, h, an)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	A = an
	B = i
	goto b
ao:
	base.MemoryCopy(m, am, ak, al)
	goto ap
}
func Fn20631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, C, D, b, d, E, e, n, F, G, H, o, I, f, J, g int32
	var p, K, L, N, q, O, h, P, i, r, Q, R, S, s, T, U int32
	var V, W, X, Y, Z, t, u, l, c, v, aa, ab, ac, ad, w, j int32
	var ae, k, x, af, ag, ah, y, ai, z, A, aj, ak int32
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	ak = m.G0
	m.G0 = ak + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D + 1
	b = l1
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E <= 0 {
		goto c
	}
	e = d + 8
	n = 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = Fn20769(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	o = n + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if o < I {
		e = e + 16
		n = o
		goto k
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J <= 0 {
		goto d
	}
	g = f + 8
	p = 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = Fn20769(m, l0, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	q = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if q < O {
		g = g + 16
		p = q
		goto l
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P <= 0 {
		goto e
	}
	i = h + 8
	r = 0
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = Fn20769(m, l0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	s = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if s < T {
		i = i + 16
		r = s
		goto m
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = Fn20769(m, l0, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = Fn20769(m, l0, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < u {
		goto n
	}
o:
	if l2 != 0 {
		goto p
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj - 1
	goto i
a:
	return
n:
	l = u
	c = t + 8
q:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	if v&4 != 0 {
		goto r
	}
	w = v
s:
	if w&8 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if ae <= 0 {
		goto b
	}
	k = j + 8
	x = 0
t:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = Fn20769(m, l0, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	y = x + 1
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if y < ai {
		k = k + 16
		x = y
		goto t
	}
b:
	z = 1
	if z < l {
		l = l - z
		c = c + 48
		goto q
	}
	goto o
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn20631(m, l0, ab, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	w = ad
	goto s
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A != 0 {
		b = A
		goto j
	}
	goto f
	goto f
}
func Fn20769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, D, b, E, ag, ah, ai, aj, ak, al, am, F, d, t, an, G int32
	var H, ao, I, ap, aq, u, ar, as, at, au, av, aw, ax, ay, j, az int32
	var aA, J, aB, K, aC, aD, v, L, c, aE, aF, aG, aH, aI, aJ, N int32
	var h, O, aK, aL, P, w, Q, x, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, y, aW, R, aX, aY, S, aZ, a0, f, a1, a2, k, z, a3 int32
	var a4, e, T, A, a5, B, U, V, a6, W, X, a7, a8, Y, a9, ba int32
	var bb, bc, bd, Z, be, bf, bg, bh, bi, bj, bk, bl, i, bm, bn, bo int32
	var l, aa, bp, bq, br, ab, bs, bt, n, bu, bv, bw, o, bx, p, ac int32
	var by, bz, bA, ad, bB, q, bC, r, ae, bD, bE, bF, af, bG, C int32
	var g int64
	s = 0
	D = m.G0
	b = D + -64
	m.G0 = b
	if l1 == s {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E&3 == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag != ah {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ai
f:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aj - 168 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 11:
		goto p
	}
c:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = Fn20769(m, l0, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bh
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = Fn20769(m, l0, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bk
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bm&16 != 0 {
		goto q
	}
	if i == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if bo <= 0 {
		goto d
	}
	l = i + 8
	aa = s
r:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = Fn20769(m, l0, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	ab = aa + 1
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if ab < bs {
		l = l + 16
		aa = ab
		goto r
	}
d:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bt&1 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+40))
	bv = Fn20769(m, l0, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bv
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if bx <= 0 {
		goto g
	}
	p = o + 8
	ac = 0
s:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	bz = Fn20769(m, l0, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	ad = ac + 1
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad < bB {
		p = p + 16
		ac = ad
		goto s
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if q == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if bC <= 0 {
		goto b
	}
	r = q + 8
	ae = 0
t:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = Fn20769(m, l0, bD)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	af = ae + 1
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if af < bG {
		r = r + 16
		ae = af
		goto t
	}
b:
	C = l1
h:
	m.G0 = b - -64
	return C
m:
	C = s
	goto h
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z < be {
		goto c
	}
	bf = Z - 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(bf)
	goto c
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bb != bc {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bd
	goto c
n:
	if E&32 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak != al {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	d = *(*int32)(unsafe.Add(a, uint32(am+F<<4+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 176 {
		goto u
	}
	G = t
v:
	H = G & 255
	if H != 177 {
		goto w
	}
	I = d
x:
	ap = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq < 2 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ar&16 != 0 {
		goto y
	}
	Fn19984(m, u, 8914362, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if az == 0 {
		v = d
		goto j
	}
	if t != 168 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if J == aB {
		v = d
		goto j
	}
	K = J
A:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	aC = 65437
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aD = 179
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 262144
	v = D + -56
j:
	L = 0
	c = Fn20565(m, j, v, L, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if aF != 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aH != 0 {
		goto C
	}
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aJ == 171 {
		goto E
	}
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = Fn20153(m, aQ, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+F<<4+8)))
	y = Fn20153(m, aT, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aR == y {
		goto G
	}
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto I
	}
	S = 23767616
J:
	aZ = Fn20757(m, aX, c, S)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = aZ
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1 & -513
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = a2 & 3
	if k != 0 {
		goto K
	}
L:
	Fn19924(m, j, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	C = f
	goto h
u:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	G = an
	goto v
w:
	if H != 139 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = ao
	goto x
y:
	as = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn19984(m, u, 8959926, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto b
	}
a:
	return 0
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = aA
	goto A
B:
	if c == 0 {
		goto b
	}
	Fn19924(m, j, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI | 2097152
	goto D
E:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N&532480 == 0 {
		x = c
		goto l
	}
	h = c
	O = N
M:
	if O&524288 != 0 {
		goto N
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aL != 114 {
		x = h
		goto l
	}
	P = h + 12
O:
	w = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Q&532480 != 0 {
		h = w
		O = Q
		goto M
	}
	x = w
l:
	aM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	aO = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(aN == 0)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP | 2048
	goto F
N:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	P = aK + 8
	goto O
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R == 114 {
		f = c
		goto k
	}
	if R == 168 {
		f = c
		goto k
	}
	goto H
I:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	S = aY
	goto J
K:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a3 = m.G0
	m.G0 = a3 - 32
	a4 = m.G0
	if a4 < 0 {
		goto P
	}
	if f != 0 {
		goto Q
	}
R:
	a9 = m.G0
	m.G0 = a9 + 32
	goto L
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	e = f
S:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = z
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T | k
	if T&4096 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a5 <= 0 {
		goto e
	}
	B = 8
	U = A
	V = 0
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(B+U)))
	Fn20630(m, a6, z, k)
	a = m.M
	W = V + 1
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if W < a7 {
		B = B + 16
		U = X
		V = W
		goto T
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn20630(m, a8, z, k)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Y != 0 {
		e = Y
		goto S
	}
	goto R
q:
	Fn20631(m, l0, i, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20935(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d9, uR, n, a6, k3, k4, uS, uT, uU, uV, F, ea, o, c, a7, uW int32
	var k5, eb, uX, k6, uY, uZ, ec, u0, u1, u2, k7, ca, k8, u3, k9, u4 int32
	var u5, u6, u7, u8, la, u9, lb, va, lc, ld, vb, vc, vd, ed, ee, ve int32
	var ef, le, eg, vf, lf, lg, eh, vg, ei, cb, lh, vh, vi, li, vj, vk int32
	var ej, lj, vl, vm, vn, lk, ll, lm, cc, ek, vo, vp, vq, el, em, vr int32
	var vs, ln, lo, vt, vu, lp, en, lq, vv, eo, ep, vw, vx, eq, vy, vz int32
	var cd, ce, a8, lr, ls, lt, vA, lu, er, a9, es, et, lv, eu, ev, lw int32
	var ew, lx, ba, ly, lz, lA, vB, ex, ey, bb, vC, ez, vD, vE, lB, lC int32
	var vF, vG, vH, vI, G, az, vJ, vK, lD, bc, vL, vM, vN, vO, lE, vP int32
	var vQ, lF, vR, vS, aA, H, lG, cf, I, lH, eA, eB, p, d, bd, vT int32
	var lI, eC, vU, lJ, vV, vW, eD, vX, vY, vZ, lK, cg, lL, v0, lM, v1 int32
	var v2, v3, v4, v5, lN, v6, lO, v7, lP, lQ, v8, v9, wa, eE, eF, wb int32
	var eG, lR, eH, wc, lS, lT, eI, wd, eJ, ch, lU, we, wf, lV, wg, wh int32
	var eK, lW, wi, wj, wk, lX, lY, lZ, ci, eL, wl, wm, wn, eM, eN, wo int32
	var wp, l3, l4, wq, wr, l5, eO, l6, ws, eP, eQ, wt, wu, eR, wv, ww int32
	var cj, ck, be, l7, l8, l9, wx, ma, eS, bf, eT, eU, mb, eV, eW, mc int32
	var eX, md, bg, me, mf, mg, wy, eY, eZ, bh, wz, e0, wA, wB, e1, e2 int32
	var e3, cl, q, e, bi, wC, mh, e4, wD, mi, wE, wF, e5, wG, wH, wI int32
	var mj, cm, mk, wJ, ml, wK, wL, wM, wN, wO, mm, wP, mn, wQ, mo, mp int32
	var wR, wS, wT, e6, e7, wU, e8, mq, e9, wV, mr, ms, fa, wW, fb, cn int32
	var mt, wX, wY, mu, wZ, w0, fc, mv, w1, w2, w3, mw, mx, my, co, fd int32
	var w4, w5, w6, fe, ff, w7, w8, mz, mA, w9, xa, mB, fg, mC, xb, fh int32
	var fi, xc, xd, fj, xe, xf, cp, cq, bj, mD, mE, mF, xg, mG, fk, bk int32
	var fl, fm, mH, fn, fo, mI, fp, mJ, bl, mK, mL, mM, xh, fq, fr, bm int32
	var xi, fs, xj, xk, ft, mN, fu, cr, mO, mP, aB, J, cs, r, f, bn int32
	var xl, mQ, fv, xm, mR, xn, xo, fw, xp, xq, xr, mS, ct, mT, xs, mU int32
	var xt, xu, xv, xw, xx, mV, xy, mW, xz, mX, mY, xA, xB, xC, fx, fy int32
	var xD, fz, mZ, fA, xE, m0, m1, fB, xF, fC, cu, m2, xG, xH, m3, xI int32
	var xJ, fD, m4, xK, xL, xM, m5, m6, m7, cv, fE, xN, xO, xP, fF, fG int32
	var xQ, xR, m8, m9, xS, xT, na, fH, nb, xU, fI, fJ, xV, xW, fK, xX int32
	var xY, cw, cx, bo, nc, nd, ne, xZ, nf, fL, bp, fM, fN, ng, fO, fP int32
	var nh, fQ, ni, bq, nj, nk, nl, x0, fR, fS, br, x1, fT, x2, x3, x4 int32
	var nm, nn, fU, fV, s, g, bs, x5, no, fW, x6, np, x7, x8, fX, x9 int32
	var ya, yb, nq, cy, nr, yc, ns, yd, ye, yf, yg, yh, nt, yi, nu, yj int32
	var nv, nw, yk, yl, ym, fY, fZ, yn, f0, nx, f1, yo, ny, nz, f2, yp int32
	var f3, cz, nA, yq, yr, nB, ys, yt, f4, nC, yu, yv, yw, nD, nE, nF int32
	var cA, f5, yx, yy, yz, f6, f7, yA, yB, nG, nH, yC, yD, nI, f8, nJ int32
	var yE, f9, ga, yF, yG, gb, yH, yI, cB, cC, bt, nK, nL, nM, yJ, nN int32
	var gc, bu, gd, ge, nO, gf, gg, nP, gh, nQ, bv, nR, nS, nT, yK, gi int32
	var gj, bw, yL, gk, yM, yN, gl, gm, gn, cD, t, h, bx, yO, nU, gp int32
	var yP, nV, yQ, yR, gq, yS, yT, yU, nW, cE, nX, yV, nY, yW, yX, yY int32
	var yZ, y0, nZ, y1, n0, y2, n1, n2, y3, y4, y5, gr, gs, y6, gt, n3 int32
	var gu, y7, n4, n5, gv, y8, gw, cF, n6, y9, za, n7, zb, zc, gx, n8 int32
	var zd, ze, zf, n9, oa, ob, cG, gy, zg, zh, zi, gz, gA, zj, zk, oc int32
	var od, zl, zm, oe, gB, of, zn, gC, gD, zo, zp, gE, zq, zr, cH, cI int32
	var by, og, oh, oi, zs, oj, gF, bz, gG, gH, ok, gI, gJ, ol, gK, om int32
	var bA, on, oo, op, zt, gL, gM, bB, zu, gN, zv, zw, gO, cJ, oq, gP int32
	var cK, cL, gQ, zx, zy, or, gR, os, gS, u, i, bC, zz, ot, gT, zA int32
	var ou, zB, zC, gU, zD, zE, zF, ov, cM, ow, zG, ox, zH, zI, zJ, zK int32
	var zL, oy, zM, oz, zN, oA, oB, zO, zP, zQ, gV, gW, zR, gX, oC, gY int32
	var zS, oD, oE, gZ, zT, g0, cN, oF, zU, zV, oG, zW, zX, g1, oH, zY int32
	var zZ, z0, oI, oJ, oK, cO, g2, z1, z2, z3, g3, g4, z4, z5, oL, oM int32
	var z6, z7, oN, g5, oO, z8, g6, g7, z9, Aa, g8, Ab, Ac, cP, cQ, bD int32
	var oP, oQ, oR, Ad, oS, g9, bE, ha, hb, oT, hc, hd, oU, he, oV, bF int32
	var oW, oX, oY, Ae, hf, hg, bG, Af, hh, Ag, Ah, hi, hj, hk, cR, v int32
	var j, bH, Ai, oZ, hl, Aj, o0, Ak, Al, hm, Am, An, Ao, o1, cS, o2 int32
	var Ap, o3, Aq, Ar, As, At, Au, o4, Av, o5, Aw, o6, o7, Ax, Ay, Az int32
	var hn, ho, AA, hp, o8, hq, AB, o9, pa, hr, AC, hs, cT, pb, AD, AE int32
	var pc, AF, AG, ht, pd, AH, AI, AJ, pe, pf, pg, cU, hu, AK, AL, AM int32
	var hv, hw, AN, AO, ph, pi, AP, AQ, pj, hx, pk, AR, hy, hz, AS, AT int32
	var hA, AU, AV, cV, cW, bI, pl, pm, pn, AW, po, hB, bJ, hC, hD, pp int32
	var hE, hF, pq, hG, pr, bK, ps, pt, pu, AX, hH, hI, bL, AY, hJ, AZ int32
	var A0, hK, hL, pv, hM, cX, cY, pw, px, A1, K, cZ, py, pz, hN, hO int32
	var hP, hQ, c0, hR, pA, hS, c1, pB, pC, hT, pD, pE, pF, A2, L, c2 int32
	var pG, pH, hU, hV, hW, hX, c3, hY, pI, hZ, c4, pJ, pK, h0, bM, bN int32
	var A3, A4, bO, h1, h2, A5, pL, A6, h3, b, k, bP, A7, pM, h4, A8 int32
	var pN, A9, Ba, h5, Bb, Bc, Bd, pO, c5, pP, Be, pQ, Bf, Bg, Bh, Bi int32
	var Bj, pR, Bk, pS, Bl, pT, pU, Bm, Bn, Bo, h6, h7, Bp, h8, pV, h9 int32
	var Bq, pW, pX, ia, Br, ib, c6, pY, Bs, Bt, pZ, Bu, Bv, ic, p0, Bw int32
	var Bx, By, p1, p2, p3, c7, id, Bz, BA, BB, ie, ig, BC, BD, p4, p5 int32
	var BE, BF, p6, ih, p7, BG, ii, ij, BH, BI, ik, BJ, BK, c8, c9, bQ int32
	var p8, p9, qa, BL, qb, il, bR, im, in, qc, io, ip, qd, iq, qe, bS int32
	var qf, qg, qh, BM, ir, is, bT, BN, it, BO, BP, BQ, l, bU, BR, qi int32
	var iu, BS, qj, BT, BU, iv, BV, BW, qk, da, ql, BX, qm, BY, BZ, B0 int32
	var B1, qn, B2, qo, B3, qp, qq, B4, B5, B6, iw, ix, B7, iy, qr, iz int32
	var B8, qs, qt, iA, B9, iB, db, qu, Ca, Cb, qv, Cc, Cd, iC, qw, Ce int32
	var Cf, Cg, qx, qy, qz, dc, iD, Ch, Ci, Cj, iE, iF, Ck, Cl, qA, qB int32
	var Cm, Cn, qC, iG, qD, Co, iH, qE, Cp, Cq, iI, Cr, Cs, dd, de, bV int32
	var qF, qG, qH, Ct, qI, iJ, bW, iK, iL, qJ, iM, iN, qK, iO, qL, bX int32
	var qM, qN, qO, Cu, iP, iQ, bY, Cv, iR, Cw, Cx, Cy, Cz, qP, qQ, CA int32
	var CB, CC, CD, CE int32
	var qR, df, bZ, qS, qT, iS, qU, dg, qV, qW, iT, dh, qX, iU, qY, iV int64
	var iW, qZ, q0, q1, W, aC, iX, q2, q3, q4, iY, iZ, di, i0, q5, q6 int64
	var N, CF, CG, CH, CI, q7, q8, q9, dj, ra, i1, rb, rc, X, rd, re int64
	var dk, i2, i3, rf, i4, aD, i5, Y, rg, rh, aE, w, CJ, CK, Z, dl int64
	var b0, ri, rj, i6, rk, dm, rl, rm, i7, dn, rn, i8, ro, i9, ja, rp int64
	var rq, rr, aa, aF, jb, rs, rt, ru, jc, jd, do, je, rv, rw, O, CL int64
	var CM, CN, CO, rx, ry, rz, dp, rA, jf, rB, rC, ab, rD, rE, dq, jg int64
	var jh, rF, ji, aG, jj, ac, rG, rH, aH, x, dr, b1, rI, rJ, jk, rK int64
	var ds, rL, rM, jl, dt, rN, jm, rO, jn, jo, rP, rQ, rR, ad, aI, jp int64
	var rS, rT, rU, jq, jr, du, js, rV, rW, P, CP, CQ, CR, CS, rX, rY int64
	var rZ, dv, r0, jt, r1, r2, ae, r3, r4, dw, ju, jv, r5, jw, aJ, jx int64
	var af, r6, r7, aK, y, dx, b2, r8, r9, jy, sa, dy, sb, sc, jz, dz int64
	var sd, jA, se, jB, jC, sf, sg, sh, ag, aL, jD, si, sj, sk, jE, jF int64
	var dA, jG, sl, sm, Q, CT, CU, CV, CW, sn, so, sp, dB, sq, jH, sr int64
	var ss, ah, st, su, dC, jI, jJ, sv, jK, aM, jL, ai, sw, sx, aN, z int64
	var dD, b3, sy, sz, jM, sA, dE, sB, sC, jN, dF, sD, jO, sE, jP, jQ int64
	var sF, sG, sH, aj, aO, jR, sI, sJ, sK, jS, jT, dG, jU, sL, sM, R int64
	var CX, CY, CZ, C0, sN, sO, sP, dH, sQ, jV, sR, sS, ak, sT, sU, dI int64
	var jW, jX, sV, jY, aP, jZ, al, sW, sX, aQ, A, dJ, b4, sY, sZ, j0 int64
	var s0, dK, s1, s2, j1, dL, s3, j2, s4, j3, j4, s5, s6, s7, am, aR int64
	var j5, s8, s9, ta, j6, j7, dM, j8, tb, tc, S, C1, C2, C3, C4, td int64
	var te, tf, dN, tg, j9, th, ti, an, tj, tk, dO, ka, kb, tl, kc, aS int64
	var kd, ao, tm, tn, aT, B, dP, b5, to, tp, ke, tq, dQ, tr, ts, kf int64
	var dR, tt, kg, tu, kh, ki, tv, tw, tx, ap, aU, kj, ty, tz, tA, kk int64
	var kl, dS, km, tB, tC, T, C5, C6, C7, C8, tD, tE, tF, dT, tG, kn int64
	var tH, tI, aq, tJ, tK, dU, ko, kp, tL, kq, aV, kr, ar, tM, tN, aW int64
	var C, dV, b6, tO, tP, ks, tQ, dW, tR, tS, kt, dX, tT, ku, tU, kv int64
	var kw, tV, tW, tX, as, aX, kx, tY, tZ, t0, ky, kz, dY, kA, t1, t2 int64
	var U, C9, Da, Db, Dc, t3, t4, t5, dZ, t6, kB, t7, t8, at, t9, ua int64
	var d0, kC, kD, ub, kE, aY, kF, au, uc, ud, aZ, D, Dd, De, Df, Dg int64
	var d1, b7, ue, uf, kG, ug, d2, uh, ui, kH, d3, uj, kI, uk, kJ, kK int64
	var ul, um, un, av, a0, kL, uo, up, uq, kM, kN, d4, kO, ur, us, V int64
	var Dh, Di, Dj, Dk, ut, uu, uv, d5, uw, kP, ux, uy, aw, uz, uA, d6 int64
	var kQ, kR, uB, kS, a1, kT, ax, uC, uD, a2, E, uE, b8, kU, uF, uG int64
	var uH, kV, d7, a3, uI, uJ, kW, uK, kX, uL, ay, Dl, Dm, Dn, Do, uM int64
	var uN, uO, uP, a4, d8, kY, kZ, uQ, k0, a5, k1, b9 int64
	var k2 float64
	_ = vO
	d9 = 0
	qR = 0
	uR = m.G0
	n = uR - 80
	m.G0 = n
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a6 == d9 {
		goto t
	}
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+16)))
	k4 = 514
	if k3&k4 != k4 {
		goto aP
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+18)))
	if uS != 1 {
		goto aP
	}
	uT = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	F = uT
dd:
	if F == 0 {
		goto t
	}
	ea = d9
de:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	o = ea + F
	c = n + 76
	df = 0
	bZ = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[37]))))
	switch uW {
	case 0:
		goto df
	case 1:
		goto dg
	case 2, 27:
		X = bZ
		goto v
	case 3:
		goto aQ
	case 4, 5:
		goto dh
	case 6:
		goto di
	case 7:
		goto dj
	case 8:
		goto dk
	case 9:
		goto dl
	case 10:
		goto dm
	case 11:
		goto dn
	case 12:
		goto do
	case 13:
		goto dp
	case 14:
		goto dq
	case 15:
		goto dr
	case 16:
		goto ds
	case 17:
		goto dt
	case 18:
		goto du
	case 19:
		goto dv
	case 20:
		goto dw
	case 21:
		goto dx
	case 22:
		goto dy
	case 23:
		goto dz
	case 24:
		goto dA
	case 25:
		goto dB
	case 26:
		goto dC
	default:
	case 29:
		goto dD
	case 30:
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
k:
	aE = 1
G:
	w = aE
b:
	lB = ea + base.I32_wrap_i64(w)
	lC = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if lC == 22 {
		goto dF
	}
	if lC != 186 {
		ea = lB
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = 123056
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 8646157
	Fn19918(m, 11, 9006668, n+48)
	a = m.M
	vF = m.ExcPending
	if vF != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 11
	vG = *(*int32)(unsafe.Add(a, uint32(l0)))
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(vG)+16)))
	if vH&1 == 0 {
		goto t
	}
	Fn20062(m, l0, 8923353, -1, 1, 0)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto u
	}
t:
	m.G0 = n + 80
	return
aP:
	if k3&1 != 0 {
		goto t
	}
	uU = Fn19937(m, a6, 1)
	a = m.M
	uV = m.ExcPending
	if uV == 0 {
		F = uU
		goto dd
	}
u:
	return
dF:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(az))%64)&1347440720 != 0 {
		goto dG
	}
	lE = 514
	if az&lE != lE {
		goto aR
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	if vP != 1 {
		goto aR
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aA = -1
	H = vQ
al:
	lG = lB
	cf = d9
dH:
	I = lG
H:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = lH
	eA = F + I
	eB = lH
dI:
	p = eB + eA
	d = n + 76
	dl = 0
	b0 = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[37]))))
	switch vT {
	case 0:
		goto dJ
	case 1:
		goto dK
	case 2, 27:
		ab = b0
		goto w
	case 3:
		goto aS
	case 4, 5:
		goto dL
	case 6:
		goto dM
	case 7:
		goto dN
	case 8:
		goto dO
	case 9:
		goto dP
	case 10:
		goto dQ
	case 11:
		goto dR
	case 12:
		goto dS
	case 13:
		goto dT
	case 14:
		goto dU
	case 15:
		goto dV
	case 16:
		goto dW
	case 17:
		goto dX
	case 18:
		goto dY
	case 19:
		goto dZ
	case 20:
		goto d0
	case 21:
		goto d1
	case 22:
		goto d2
	case 23:
		goto d3
	case 24:
		goto d4
	case 25:
		goto d5
	case 26:
		goto d6
	default:
	case 29:
		goto d7
	case 30:
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
l:
	aH = 1
I:
	x = aH
c:
	e1 = eB + base.I32_wrap_i64(x)
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if e2&-2 == 184 {
		eB = e1
		goto dI
	}
	if e2 == 22 {
		goto d9
	}
	mP = e1
	aB = e2
ea:
	J = mP + I
	if aB == 120 {
		goto eb
	}
	if aB != 19 {
		goto aT
	}
	if aA != cf {
		goto aT
	}
	A1 = m.G0
	K = A1 - 16
	m.G0 = K
	cZ = 0
ec:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = py
	pz = J + F + cZ
	hN = py
ed:
	Dd = Fn20105(m, hN+pz, K+12)
	a = m.M
	hO = hN + base.I32_wrap_i64(Dd)
	hP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if hP&-2 == 184 {
		hN = hO
		goto ed
	}
	if hP == 22 {
		goto ee
	}
	pC = hO
	hT = hP
ef:
	switch hT - 19 {
	case 0, 4, 5, 6, 77, 95, 101, 102, 104, 105, 106, 107, 114:
		goto am
	case 1, 2, 3, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 96, 97, 98, 99, 100, 103, 108, 109, 110, 111, 112, 113:
		goto eg
	default:
	}
	if hT == 186 {
		goto am
	}
eg:
	cZ = pC + cZ
	goto ec
J:
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(bb&255)+uint32(_consts[31]))))
	if vC&70 == 0 {
		aE = Y
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ez = base.I32_wrap_i64(Y) + o + 1
	rg = Y
eh:
	rh = rg + 1
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(vD)+uint32(_consts[31]))))
	if vE&70 != 0 {
		ez = ez + 1
		rg = rh
		goto eh
	}
	aE = rh
	goto G
an:
	cd = 0
	dk = df
	ce = ld
	a8 = lc
ei:
	if uint32((ce-58)&255) <= 245 {
		goto ej
	}
	lt = a8
ek:
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(cd+(o+1)))))
	cd = cd + 1
	dk = dk + 1
	ce = vA
	a8 = lt
	goto ei
v:
	eq = o + base.I32_wrap_i64(X)
	rd = X - 1
el:
	re = rd + 1
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(vy)+uint32(_consts[31]))))
	if vz&70 != 0 {
		eq = eq + 1
		rd = re
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	w = re
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto k
dD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = 0
	goto b
dE:
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if vw != 187 {
		X = bZ
		goto v
	}
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if vx != 191 {
		X = bZ
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	w = 3
	goto b
df:
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if vu != 39 {
		X = bZ
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	lp = o + 1
	q9 = 1
em:
	dj = q9 + 1
	en = lp + 1
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(lq)+uint32(_consts[31]))))
	if vv&8 != 0 {
		lp = en
		q9 = dj
		goto em
	}
	if lq == 39 {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	eo = en
	i1 = dj
ep:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if ep == 0 {
		goto aV
	}
	if ep == 39 {
		goto aV
	}
	eo = eo + 1
	i1 = i1 + 1
	goto ep
dg:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(vj)+uint32(_consts[37]))))
	if 2 < uint32(vk) {
		X = bZ
		goto v
	}
	ej = o + 2
	q6 = 1
eq:
	N = q6 + 1
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[37]))))
	if uint32(vl) < 3 {
		ej = ej + 1
		q6 = N
		goto eq
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[31]))))
	if vm&70 != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(N)-1))))
	CF = int64(*(*uint8)(unsafe.Add(a, uint32(vn)+uint32(_consts[38]))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	CG = int64(*(*uint8)(unsafe.Add(a, uint32(lk)+uint32(_consts[38]))))
	CH = base.I64_rem_s(N^(CF*3^CG<<2), int64(127))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CH))+uint32(_consts[39]))))
	if ll != 0 {
		goto es
	}
aW:
	w = N
	goto b
dh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if lf == 0 {
		goto et
	}
	lg = lf
	W = 1
	aC = df
eu:
	eh = lg & 255
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[31]))))
	if vg&70 != 0 {
		goto ev
	}
	if eh != 40 {
		goto aX
	}
	if aC <= 0 {
		goto aX
	}
	ei = o + base.I32_wrap_i64(W) + 1
	iX = W + 1
ew:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if cb == 0 {
		goto ex
	}
	q2 = iX + 1
	if cb != 41 {
		goto ey
	}
ez:
	if cb == 41 {
		aE = q2
		goto G
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = iX
	goto b
di:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	eg = o + 1
	q0 = df
eA:
	q1 = q0 + 1
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if 246 <= uint32((vf-58)&255) {
		eg = eg + 1
		q0 = q1
		goto eA
	}
	aE = q1
	goto G
eB:
	ef = o + 1
	iW = 1
eC:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if le == 0 {
		goto eD
	}
	qZ = iW + 1
	if le != 93 {
		ef = ef + 1
		iW = qZ
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	w = qZ
	goto b
aQ:
	lc = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = lc
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ld != 48 {
		goto an
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if vb|32 != 120 {
		goto an
	}
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(vc)+uint32(_consts[31]))))
	if vd&8 == 0 {
		goto an
	}
	ed = o + 3
	iV = 3
eE:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[31]))))
	if ve&8 == 0 {
		goto eF
	}
eG:
	ed = ed + 1
	iV = iV + 1
	goto eE
dC:
	va = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 245 < uint32((va-58)&255) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto k
eH:
	if a7 == 39 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	w = dh
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = qY
	goto b
eJ:
	iT = 1
	la = k5
eK:
	if a7 == la&255 {
		goto eL
	}
	qX = iT
eM:
	iU = qX + 1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(iU)))))
	if lb != 0 {
		iT = iU
		la = lb
		goto eK
	}
	qY = iU
	goto aY
dB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto k
dA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto k
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto k
dm:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if u8 != 124 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	w = 2
	goto b
dr:
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if u7 != 61 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	w = 2
	goto b
dp:
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch u6 - 61 {
	case 0:
		goto eP
	case 1:
		goto eQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto k
do:
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch u5 - 60 {
	case 0:
		goto eR
	case 1:
		goto eS
	case 2:
		goto eT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto k
dq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if u4 == 61 {
		goto eU
	}
	qW = 1
eV:
	w = qW
	goto b
dy:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto k
ds:
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if u2 != 42 {
		goto aU
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if k7 == 0 {
		goto aU
	}
	ca = o + 3
	dg = 3
	k8 = k7
eW:
	if k8&255 == 42 {
		goto eX
	}
eY:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if k9 == 0 {
		qV = dg
		goto aZ
	}
	ca = ca + 1
	dg = dg + 1
	k8 = k9
	goto eW
dx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto k
dw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto k
dv:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto k
du:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto k
dt:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto k
dn:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch uZ - 45 {
	case 0:
		goto eZ
	default:
	case 17:
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto k
dj:
	eb = o + 1
	qS = df
e1:
	qT = qS + 1
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	k6 = 1
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(uX)+uint32(_consts[31]))))
	if uY&k6 != 0 {
		eb = eb + k6
		qS = qT
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	w = qT
	goto b
dk:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if k5 != 0 {
		goto eJ
	}
	qY = 1
	goto aY
dl:
	if a7 != 93 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	w = 1
	goto b
e0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if u1 == 62 {
		goto e2
	}
	qU = 2
e3:
	w = qU
	goto b
eZ:
	ec = o + 2
	iS = 2
e4:
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	switch u0 {
	case 0, 10:
		goto e5
	default:
	}
	ec = ec + 1
	iS = iS + 1
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	w = iS
	goto b
e2:
	qU = 3
	goto e3
aZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	w = qV
	goto b
e6:
	qV = dg + 1
	goto aZ
eX:
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if u3 == 47 {
		goto e6
	}
	goto eY
eU:
	qW = 2
	goto eV
eR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	w = 2
	goto b
eT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	w = 2
	goto b
eS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	w = 2
	goto b
eQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	w = 2
	goto b
eP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	w = 2
	goto b
eO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto k
eN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto k
eL:
	dh = iT + 1
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(dh)))))
	if u9 != a7 {
		goto eH
	}
	qX = dh
	goto eM
eI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	w = dh
	goto b
eF:
	if ee != 95 {
		Y = iV
		bb = ee
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto eG
eD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = iW
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	w = q5
	goto b
et:
	q5 = 1
	goto a0
e7:
	if i0 != 0 {
		aE = di
		goto G
	}
	q5 = di
	goto a0
ao:
	goto e7
a1:
	iZ = q4 + 1
	li = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(iZ)))))
	if li != 0 {
		lg = li
		W = iZ
		aC = iY
		goto eu
	}
	di = iZ
	i0 = iY
	goto ao
ev:
	q4 = W
	iY = aC + 1
	goto a1
aX:
	if eh != 58 {
		di = W
		i0 = aC
		goto ao
	}
	q3 = W + 1
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(q3)))))
	if vi != 58 {
		di = W
		i0 = aC
		goto ao
	}
	q4 = q3
	iY = aC
	goto a1
ey:
	lh = 1
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[31]))))
	if vh&lh == 0 {
		ei = ei + lh
		iX = q2
		goto ew
	}
	goto ez
er:
	X = N + 1
	goto v
a2:
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = vt
	goto aW
es:
	lm = ll
e8:
	cc = lm & 255
	CI = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[41]))))
	if N != CI {
		goto aa
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[42]))))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[43]))))
	if lk&223 != vo {
		goto aa
	}
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[44]))))
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if vp != vq&223 {
		goto aa
	}
	if N < 3 {
		goto a2
	}
	q7 = N - 2
	el = o + 2
	em = ek + 23764818
e9:
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if vr != vs&223 {
		goto aa
	}
	ln = 1
	q8 = q7 - 1
	if q8 != 0 {
		q7 = q8
		el = el + ln
		em = em + ln
		goto e9
	}
	goto a2
aa:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[45]))))
	if lo != 0 {
		lm = lo
		goto e8
	}
	goto aW
a3:
	w = rc + rb
	goto b
en:
	ra = 1
	if dj&ra == 0 {
		rb = dj
		rc = ra
		goto a3
	}
	goto eo
fa:
	rb = i1
	rc = base.I64_extend_i32_u(base.B2i32(ep != 0))
	goto a3
aV:
	goto fa
a4:
	if (ba|32)&255 != 101 {
		Y = aD
		bb = ba
		goto J
	}
	lz = o + lx
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz+1))))
	if uint32((lA-58)&255) <= 245 {
		goto fb
	}
fc:
	if ly == 156 {
		goto fd
	}
fe:
	ex = base.I32_wrap_i64(aD) + o + 2
	i5 = aD + 2
ff:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if uint32((ey-58)&255) <= 245 {
		goto fg
	}
fh:
	ex = ex + 1
	i5 = i5 + 1
	goto ff
a5:
	a9 = lu
	i3 = dk
	et = 154
	eu = a8
	er = a9
	i2 = i3
	es = et
	lv = eu
a6:
	if er == 0 {
		goto fi
	}
	ev = base.I32_wrap_i64(i2)
	rf = i2
fj:
	lw = ev + 1
	i4 = rf + 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev+(o+1)))))
	if 245 < uint32((ew-58)&255) {
		ev = lw
		rf = i4
		goto fj
	}
	if ew&255 != 95 {
		lx = lw
		aD = i4
		ba = ew
		ly = lv
		goto a4
	}
	a9 = 0
	i3 = i4
	et = 183
	er = a9
	i2 = i3
	es = et
	goto a6
fk:
	lu = 1
	goto a5
ej:
	lr = ce & 255
	if lr == 95 {
		ls = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = ls
		lt = ls
		goto ek
	}
	if lr != 46 {
		lx = cd
		aD = dk
		ba = ce
		ly = a8
		goto a4
	}
	if a8 != 156 {
		goto fk
	}
	lu = 0
	goto a5
fi:
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	a9 = 1
	eu = es
	er = a9
	lv = eu
	goto a6
fb:
	switch lA - 43 {
	case 0, 2:
	default:
		Y = aD
		bb = ba
		goto J
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(lz+2))))
	if uint32((vB-58)&255) < 246 {
		Y = aD
		bb = ba
		goto J
	}
	goto fc
fd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto fe
fg:
	if ey&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto fh
	}
	Y = i5
	bb = ey
	goto J
dG:
	if az&36 != 0 {
		goto fl
	}
	if az&8 != 0 {
		goto fm
	}
	if az&18 == 0 {
		Z = qR
		goto x
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if vJ == 0 {
		Z = qR
		goto x
	}
	vK = m.G0
	lD = 16
	bc = vK - lD
	m.G0 = bc
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 0
	vL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	vO = Fn20109(m, vL, bc+8, vM, vN)
	a = m.M
	CK = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	m.G0 = bc + lD
	Z = CK
x:
	aA = base.I32_wrap_i64(Z)
	H = 0
	goto al
fl:
	CJ = *(*int64)(unsafe.Add(a, uint32(G)))
	Z = CJ
	goto x
fm:
	k2 = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(k2, float64(-9.223372036854775e+18)) != 0 {
		goto fn
	}
	if base.F64_gt(k2, float64(9.223372036854775e+18)) != 0 {
		goto fo
	}
	Z = base.I64_trunc_sat_f64_s(k2)
	goto x
fn:
	Z = int64(-9223372036854775807 - 1)
	goto x
fo:
	Z = 9223372036854775807
	goto x
aR:
	lF = -1
	if az&1 != 0 {
		aA = lF
		H = 0
		goto al
	}
	vR = Fn19937(m, G, 1)
	a = m.M
	vS = m.ExcPending
	if vS != 0 {
		goto u
	}
	aA = lF
	H = vR
	goto al
fp:
	h3 = 0
fq:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	b = h3 + (bO + F)
	k = n + 76
	d1 = 0
	b7 = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[37]))))
	switch A7 {
	case 0:
		goto fr
	case 1:
		goto fs
	case 2, 27:
		aw = b7
		goto y
	case 3:
		goto a7
	case 4, 5:
		goto ft
	case 6:
		goto fu
	case 7:
		goto fv
	case 8:
		goto fw
	case 9:
		goto fx
	case 10:
		goto fy
	case 11:
		goto fz
	case 12:
		goto fA
	case 13:
		goto fB
	case 14:
		goto fC
	case 15:
		goto fD
	case 16:
		goto fE
	case 17:
		goto fF
	case 18:
		goto fG
	case 19:
		goto fH
	case 20:
		goto fI
	case 21:
		goto fJ
	case 22:
		goto fK
	case 23:
		goto fL
	case 24:
		goto fM
	case 25:
		goto fN
	case 26:
		goto fO
	default:
	case 29:
		goto fP
	case 30:
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
m:
	a2 = 1
K:
	E = a2
d:
	BQ = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if 4294967293 < uint32(BQ-186) {
		h3 = h3 + base.I32_wrap_i64(E)
		goto fq
	}
	l = n + 72
	uE = 0
	b8 = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[37]))))
	switch BR {
	case 0:
		goto fR
	case 1:
		goto fS
	case 2, 27:
		a4 = b8
		goto z
	case 3:
		goto a8
	case 4, 5:
		goto fT
	case 6:
		goto fU
	case 7:
		goto fV
	case 8:
		goto fW
	case 9:
		goto fX
	case 10:
		goto fY
	case 11:
		goto fZ
	case 12:
		goto f0
	case 13:
		goto f1
	case 14:
		goto f2
	case 15:
		goto f3
	case 16:
		goto f4
	case 17:
		goto f5
	case 18:
		goto f6
	case 19:
		goto f7
	case 20:
		goto f8
	case 21:
		goto f9
	case 22:
		goto ga
	case 23:
		goto gb
	case 24:
		goto gc
	case 25:
		goto gd
	case 26:
		goto ge
	default:
	case 29:
		goto gf
	case 30:
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
a:
	Cy = *(*int32)(unsafe.Add(a, uint32(n)+72))
	switch Cy - 23 {
	case 0, 2:
		goto gh
	default:
		qP = 9300121
		qQ = I
	}
gi:
	CA = *(*int32)(unsafe.Add(a, uint32(l0)))
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = qP
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = qQ
	CC = Fn20114(m, CB, 8558544, n+32)
	a = m.M
	CD = m.ExcPending
	if CD != 0 {
		goto u
	}
	Fn20062(m, l0, CC, -1, 1, 14054)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto u
	}
	goto t
ab:
	if H != 0 {
		goto gj
	}
	pL = -1
	Fn20062(m, l0, F, pL, 1, pL)
	a = m.M
	A6 = m.ExcPending
	if A6 != 0 {
		goto u
	}
	goto t
gk:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = h1
	if 0 < bO {
		goto fp
	}
	goto ab
ap:
	if bO == 0 {
		lG = h2
		cf = cf + 1
		goto dH
	}
	goto gk
aq:
	bO = bN
	h1 = bM
	h2 = bN
	goto ap
gl:
	if bM == 19 {
		goto aq
	}
	if bM == 125 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	Fn20938(m, l0, 8575981, n)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto u
	}
	goto t
L:
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(bh&255)+uint32(_consts[31]))))
	if wz&70 == 0 {
		aH = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	e0 = base.I32_wrap_i64(ac) + p + 1
	rG = ac
gm:
	rH = rG + 1
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(wA)+uint32(_consts[31]))))
	if wB&70 != 0 {
		e0 = e0 + 1
		rG = rH
		goto gm
	}
	aH = rH
	goto I
ar:
	cj = 0
	dq = dl
	ck = lQ
	be = lP
gn:
	if uint32((ck-58)&255) <= 245 {
		goto gp
	}
	l9 = be
gq:
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(cj+(p+1)))))
	cj = cj + 1
	dq = dq + 1
	ck = wx
	be = l9
	goto gn
w:
	eR = p + base.I32_wrap_i64(ab)
	rD = ab - 1
gr:
	rE = rD + 1
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(wv)+uint32(_consts[31]))))
	if ww&70 != 0 {
		eR = eR + 1
		rD = rE
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	x = rE
	goto c
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto l
d7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = 0
	goto c
d8:
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if wt != 187 {
		ab = b0
		goto w
	}
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if wu != 191 {
		ab = b0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	x = 3
	goto c
dJ:
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if wr != 39 {
		ab = b0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	l5 = p + 1
	rz = 1
gs:
	dp = rz + 1
	eO = l5 + 1
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+uint32(_consts[31]))))
	if ws&8 != 0 {
		l5 = eO
		rz = dp
		goto gs
	}
	if l6 == 39 {
		goto gt
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	eP = eO
	jf = dp
gv:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if eQ == 0 {
		goto ba
	}
	if eQ == 39 {
		goto ba
	}
	eP = eP + 1
	jf = jf + 1
	goto gv
dK:
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(wg)+uint32(_consts[37]))))
	if 2 < uint32(wh) {
		ab = b0
		goto w
	}
	eK = p + 2
	rw = 1
gw:
	O = rw + 1
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[37]))))
	if uint32(wi) < 3 {
		eK = eK + 1
		rw = O
		goto gw
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[31]))))
	if wj&70 != 0 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(O)-1))))
	CL = int64(*(*uint8)(unsafe.Add(a, uint32(wk)+uint32(_consts[38]))))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	CM = int64(*(*uint8)(unsafe.Add(a, uint32(lX)+uint32(_consts[38]))))
	CN = base.I64_rem_s(O^(CL*3^CM<<2), int64(127))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CN))+uint32(_consts[39]))))
	if lY != 0 {
		goto gy
	}
bb:
	x = O
	goto c
dL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if lS == 0 {
		goto gz
	}
	lT = lS
	aa = 1
	aF = dl
gA:
	eI = lT & 255
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[31]))))
	if wd&70 != 0 {
		goto gB
	}
	if eI != 40 {
		goto bc
	}
	if aF <= 0 {
		goto bc
	}
	eJ = p + base.I32_wrap_i64(aa) + 1
	jb = aa + 1
gC:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if ch == 0 {
		goto gD
	}
	rs = jb + 1
	if ch != 41 {
		goto gE
	}
gF:
	if ch == 41 {
		aH = rs
		goto I
	}
gD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = jb
	goto c
dM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	eH = p + 1
	rq = dl
gG:
	rr = rq + 1
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if 246 <= uint32((wc-58)&255) {
		eH = eH + 1
		rq = rr
		goto gG
	}
	aH = rr
	goto I
gH:
	eG = p + 1
	ja = 1
gI:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if lR == 0 {
		goto gJ
	}
	rp = ja + 1
	if lR != 93 {
		eG = eG + 1
		ja = rp
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	x = rp
	goto c
aS:
	lP = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = lP
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lQ != 48 {
		goto ar
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if v8|32 != 120 {
		goto ar
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(v9)+uint32(_consts[31]))))
	if wa&8 == 0 {
		goto ar
	}
	eE = p + 3
	i9 = 3
gK:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[31]))))
	if wb&8 == 0 {
		goto gL
	}
gM:
	eE = eE + 1
	i9 = i9 + 1
	goto gK
d6:
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 245 < uint32((v7-58)&255) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto l
gN:
	if bd == 39 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	x = dn
	goto c
bd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = ro
	goto c
gP:
	i7 = 1
	lN = lI
gQ:
	if bd == lN&255 {
		goto gR
	}
	rn = i7
gS:
	i8 = rn + 1
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(i8)))))
	if lO != 0 {
		i7 = i8
		lN = lO
		goto gQ
	}
	ro = i8
	goto bd
d5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto l
d4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto l
d3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto l
dQ:
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if v5 != 124 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	x = 2
	goto c
dV:
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if v4 != 61 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	x = 2
	goto c
dT:
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch v3 - 61 {
	case 0:
		goto gV
	case 1:
		goto gW
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto l
dS:
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch v2 - 60 {
	case 0:
		goto gX
	case 1:
		goto gY
	case 2:
		goto gZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto l
dU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if v1 == 61 {
		goto g0
	}
	rm = 1
g1:
	x = rm
	goto c
d2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto l
dW:
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if vZ != 42 {
		goto a9
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if lK == 0 {
		goto a9
	}
	cg = p + 3
	dm = 3
	lL = lK
g2:
	if lL&255 == 42 {
		goto g3
	}
g4:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if lM == 0 {
		rl = dm
		goto be
	}
	cg = cg + 1
	dm = dm + 1
	lL = lM
	goto g2
d1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto l
d0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto l
dZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto l
dY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto l
dX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto l
dR:
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch vW - 45 {
	case 0:
		goto g5
	default:
	case 17:
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto l
dN:
	eC = p + 1
	ri = dl
g7:
	rj = ri + 1
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	lJ = 1
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(vU)+uint32(_consts[31]))))
	if vV&lJ != 0 {
		eC = eC + lJ
		ri = rj
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	x = rj
	goto c
dO:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if lI != 0 {
		goto gP
	}
	ro = 1
	goto bd
dP:
	if bd != 93 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	x = 1
	goto c
g6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if vY == 62 {
		goto g8
	}
	rk = 2
g9:
	x = rk
	goto c
g5:
	eD = p + 2
	i6 = 2
ha:
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	switch vX {
	case 0, 10:
		goto hb
	default:
	}
	eD = eD + 1
	i6 = i6 + 1
	goto ha
hb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	x = i6
	goto c
g8:
	rk = 3
	goto g9
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	x = rl
	goto c
hc:
	rl = dm + 1
	goto be
g3:
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if v0 == 47 {
		goto hc
	}
	goto g4
g0:
	rm = 2
	goto g1
gX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	x = 2
	goto c
gZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	x = 2
	goto c
gY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	x = 2
	goto c
gW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	x = 2
	goto c
gV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	x = 2
	goto c
gU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto l
gT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto l
gR:
	dn = i7 + 1
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(dn)))))
	if v6 != bd {
		goto gN
	}
	rn = dn
	goto gS
gO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	x = dn
	goto c
gL:
	if eF != 95 {
		ac = i9
		bh = eF
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto gM
gJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = ja
	goto c
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	x = rv
	goto c
gz:
	rv = 1
	goto bf
hd:
	if je != 0 {
		aH = do
		goto I
	}
	rv = do
	goto bf
as:
	goto hd
bg:
	jd = ru + 1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(jd)))))
	if lV != 0 {
		lT = lV
		aa = jd
		aF = jc
		goto gA
	}
	do = jd
	je = jc
	goto as
gB:
	ru = aa
	jc = aF + 1
	goto bg
bc:
	if eI != 58 {
		do = aa
		je = aF
		goto as
	}
	rt = aa + 1
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(rt)))))
	if wf != 58 {
		do = aa
		je = aF
		goto as
	}
	ru = rt
	jc = aF
	goto bg
gE:
	lU = 1
	we = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[31]))))
	if we&lU == 0 {
		eJ = eJ + lU
		jb = rs
		goto gC
	}
	goto gF
gx:
	ab = O + 1
	goto w
bh:
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = wq
	goto bb
gy:
	lZ = lY
he:
	ci = lZ & 255
	CO = int64(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[41]))))
	if O != CO {
		goto ac
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[42]))))
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[43]))))
	if lX&223 != wl {
		goto ac
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[44]))))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if wm != wn&223 {
		goto ac
	}
	if O < 3 {
		goto bh
	}
	rx = O - 2
	eM = p + 2
	eN = eL + 23764818
hf:
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if wo != wp&223 {
		goto ac
	}
	l3 = 1
	ry = rx - 1
	if ry != 0 {
		rx = ry
		eM = eM + l3
		eN = eN + l3
		goto hf
	}
	goto bh
ac:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[45]))))
	if l4 != 0 {
		lZ = l4
		goto he
	}
	goto bb
bi:
	x = rC + rB
	goto c
gt:
	rA = 1
	if dp&rA == 0 {
		rB = dp
		rC = rA
		goto bi
	}
	goto gu
hg:
	rB = jf
	rC = base.I64_extend_i32_u(base.B2i32(eQ != 0))
	goto bi
ba:
	goto hg
bj:
	if (bg|32)&255 != 101 {
		ac = aG
		bh = bg
		goto L
	}
	mf = p + md
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf+1))))
	if uint32((mg-58)&255) <= 245 {
		goto hh
	}
hi:
	if me == 156 {
		goto hj
	}
hk:
	eY = base.I32_wrap_i64(aG) + p + 2
	jj = aG + 2
hl:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if uint32((eZ-58)&255) <= 245 {
		goto hm
	}
hn:
	eY = eY + 1
	jj = jj + 1
	goto hl
bk:
	bf = ma
	jh = dq
	eU = 154
	eV = be
	eS = bf
	jg = jh
	eT = eU
	mb = eV
bl:
	if eS == 0 {
		goto ho
	}
	eW = base.I32_wrap_i64(jg)
	rF = jg
hp:
	mc = eW + 1
	ji = rF + 1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW+(p+1)))))
	if 245 < uint32((eX-58)&255) {
		eW = mc
		rF = ji
		goto hp
	}
	if eX&255 != 95 {
		md = mc
		aG = ji
		bg = eX
		me = mb
		goto bj
	}
	bf = 0
	jh = ji
	eU = 183
	eS = bf
	jg = jh
	eT = eU
	goto bl
hq:
	ma = 1
	goto bk
gp:
	l7 = ck & 255
	if l7 == 95 {
		l8 = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = l8
		l9 = l8
		goto gq
	}
	if l7 != 46 {
		md = cj
		aG = dq
		bg = ck
		me = be
		goto bj
	}
	if be != 156 {
		goto hq
	}
	ma = 0
	goto bk
ho:
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	bf = 1
	eV = eT
	eS = bf
	mb = eV
	goto bl
hh:
	switch mg - 43 {
	case 0, 2:
	default:
		ac = aG
		bh = bg
		goto L
	}
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(mf+2))))
	if uint32((wy-58)&255) < 246 {
		ac = aG
		bh = bg
		goto L
	}
	goto hi
hj:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto hk
hm:
	if eZ&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto hn
	}
	ac = jj
	bh = eZ
	goto L
d9:
	e3 = e1
	cl = 1
hr:
	q = e3 + eA
	e = n + 76
	dr = 0
	b1 = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[37]))))
	switch wC {
	case 0:
		goto hs
	case 1:
		goto ht
	case 2, 27:
		ae = b1
		goto A
	case 3:
		goto bm
	case 4, 5:
		goto hu
	case 6:
		goto hv
	case 7:
		goto hw
	case 8:
		goto hx
	case 9:
		goto hy
	case 10:
		goto hz
	case 11:
		goto hA
	case 12:
		goto hB
	case 13:
		goto hC
	case 14:
		goto hD
	case 15:
		goto hE
	case 16:
		goto hF
	case 17:
		goto hG
	case 18:
		goto hH
	case 19:
		goto hI
	case 20:
		goto hJ
	case 21:
		goto hK
	case 22:
		goto hL
	case 23:
		goto hM
	case 24:
		goto hN
	case 25:
		goto hO
	case 26:
		goto hP
	default:
	case 29:
		goto hQ
	case 30:
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
n:
	aK = 1
M:
	y = aK
e:
	ft = *(*int32)(unsafe.Add(a, uint32(n)+76))
	switch ft - 22 {
	case 0:
		goto hS
	case 1:
		goto hT
	default:
	}
	if ft != 186 {
		fu = ft
		cr = cl
		goto at
	}
	goto ab
hU:
	mP = mO
	aB = fu
	goto ea
N:
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(bm&255)+uint32(_consts[31]))))
	if xi&70 == 0 {
		aK = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	fs = base.I32_wrap_i64(af) + q + 1
	r6 = af
hV:
	r7 = r6 + 1
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(xj)+uint32(_consts[31]))))
	if xk&70 != 0 {
		fs = fs + 1
		r6 = r7
		goto hV
	}
	aK = r7
	goto M
au:
	cp = 0
	dw = dr
	cq = mp
	bj = mo
hW:
	if uint32((cq-58)&255) <= 245 {
		goto hX
	}
	mF = bj
hY:
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(cp+(q+1)))))
	cp = cp + 1
	dw = dw + 1
	cq = xg
	bj = mF
	goto hW
A:
	fj = q + base.I32_wrap_i64(ae)
	r3 = ae - 1
hZ:
	r4 = r3 + 1
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(xe)+uint32(_consts[31]))))
	if xf&70 != 0 {
		fj = fj + 1
		r3 = r4
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y = r4
	goto e
bn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto n
hQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = 0
	goto e
hR:
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if xc != 187 {
		ae = b1
		goto A
	}
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if xd != 191 {
		ae = b1
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	y = 3
	goto e
hs:
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if xa != 39 {
		ae = b1
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	mB = q + 1
	rZ = 1
h0:
	dv = rZ + 1
	fg = mB + 1
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+uint32(_consts[31]))))
	if xb&8 != 0 {
		mB = fg
		rZ = dv
		goto h0
	}
	if mC == 39 {
		goto h1
	}
h2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	fh = fg
	jt = dv
h3:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if fi == 0 {
		goto bo
	}
	if fi == 39 {
		goto bo
	}
	fh = fh + 1
	jt = jt + 1
	goto h3
ht:
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(wZ)+uint32(_consts[37]))))
	if 2 < uint32(w0) {
		ae = b1
		goto A
	}
	fc = q + 2
	rW = 1
h4:
	P = rW + 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(mv)+uint32(_consts[37]))))
	if uint32(w1) < 3 {
		fc = fc + 1
		rW = P
		goto h4
	}
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(mv)+uint32(_consts[31]))))
	if w2&70 != 0 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(P)-1))))
	CP = int64(*(*uint8)(unsafe.Add(a, uint32(w3)+uint32(_consts[38]))))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	CQ = int64(*(*uint8)(unsafe.Add(a, uint32(mw)+uint32(_consts[38]))))
	CR = base.I64_rem_s(P^(CP*3^CQ<<2), int64(127))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CR))+uint32(_consts[39]))))
	if mx != 0 {
		goto h6
	}
bp:
	y = P
	goto e
hu:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if mr == 0 {
		goto h7
	}
	ms = mr
	ad = 1
	aI = dr
h8:
	fa = ms & 255
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[31]))))
	if wW&70 != 0 {
		goto h9
	}
	if fa != 40 {
		goto bq
	}
	if aI <= 0 {
		goto bq
	}
	fb = q + base.I32_wrap_i64(ad) + 1
	jp = ad + 1
ia:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if cn == 0 {
		goto ib
	}
	rS = jp + 1
	if cn != 41 {
		goto ic
	}
id:
	if cn == 41 {
		aK = rS
		goto M
	}
ib:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = jp
	goto e
hv:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	e9 = q + 1
	rQ = dr
ie:
	rR = rQ + 1
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if 246 <= uint32((wV-58)&255) {
		e9 = e9 + 1
		rQ = rR
		goto ie
	}
	aK = rR
	goto M
ig:
	e8 = q + 1
	jo = 1
ih:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if mq == 0 {
		goto ii
	}
	rP = jo + 1
	if mq != 93 {
		e8 = e8 + 1
		jo = rP
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y = rP
	goto e
bm:
	mo = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = mo
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if mp != 48 {
		goto au
	}
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wR|32 != 120 {
		goto au
	}
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(wS)+uint32(_consts[31]))))
	if wT&8 == 0 {
		goto au
	}
	e6 = q + 3
	jn = 3
ij:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[31]))))
	if wU&8 == 0 {
		goto ik
	}
il:
	e6 = e6 + 1
	jn = jn + 1
	goto ij
hP:
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if 245 < uint32((wQ-58)&255) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto n
im:
	if bi == 39 {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y = dt
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = rO
	goto e
io:
	jl = 1
	mm = mh
ip:
	if bi == mm&255 {
		goto iq
	}
	rN = jl
ir:
	jm = rN + 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(jm)))))
	if mn != 0 {
		jl = jm
		mm = mn
		goto ip
	}
	rO = jm
	goto br
hO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto n
hN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto n
hM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto n
hz:
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wO != 124 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	y = 2
	goto e
hE:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wN != 61 {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	y = 2
	goto e
hC:
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch wM - 61 {
	case 0:
		goto iu
	case 1:
		goto iv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto n
hB:
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch wL - 60 {
	case 0:
		goto iw
	case 1:
		goto ix
	case 2:
		goto iy
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto n
hD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wK == 61 {
		goto iz
	}
	rM = 1
iA:
	y = rM
	goto e
hL:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto n
hF:
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if wI != 42 {
		goto bn
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if mj == 0 {
		goto bn
	}
	cm = q + 3
	ds = 3
	mk = mj
iB:
	if mk&255 == 42 {
		goto iC
	}
iD:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ml == 0 {
		rL = ds
		goto bs
	}
	cm = cm + 1
	ds = ds + 1
	mk = ml
	goto iB
hK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto n
hJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto n
hI:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto n
hH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto n
hG:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto n
hA:
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch wF - 45 {
	case 0:
		goto iE
	default:
	case 17:
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto n
hw:
	e4 = q + 1
	rI = dr
iG:
	rJ = rI + 1
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	mi = 1
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(wD)+uint32(_consts[31]))))
	if wE&mi != 0 {
		e4 = e4 + mi
		rI = rJ
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	y = rJ
	goto e
hx:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if mh != 0 {
		goto io
	}
	rO = 1
	goto br
hy:
	if bi != 93 {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y = 1
	goto e
iF:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if wH == 62 {
		goto iH
	}
	rK = 2
iI:
	y = rK
	goto e
iE:
	e5 = q + 2
	jk = 2
iJ:
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	switch wG {
	case 0, 10:
		goto iK
	default:
	}
	e5 = e5 + 1
	jk = jk + 1
	goto iJ
iK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	y = jk
	goto e
iH:
	rK = 3
	goto iI
bs:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	y = rL
	goto e
iL:
	rL = ds + 1
	goto bs
iC:
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if wJ == 47 {
		goto iL
	}
	goto iD
iz:
	rM = 2
	goto iA
iw:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	y = 2
	goto e
iy:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	y = 2
	goto e
ix:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	y = 2
	goto e
iv:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	y = 2
	goto e
iu:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	y = 2
	goto e
it:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto n
is:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto n
iq:
	dt = jl + 1
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(dt)))))
	if wP != bi {
		goto im
	}
	rN = dt
	goto ir
in:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	y = dt
	goto e
ik:
	if e7 != 95 {
		af = jn
		bm = e7
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto il
ii:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = jo
	goto e
bt:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	y = rV
	goto e
h7:
	rV = 1
	goto bt
iM:
	if js != 0 {
		aK = du
		goto M
	}
	rV = du
	goto bt
av:
	goto iM
bu:
	jr = rU + 1
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(jr)))))
	if mu != 0 {
		ms = mu
		ad = jr
		aI = jq
		goto h8
	}
	du = jr
	js = jq
	goto av
h9:
	rU = ad
	jq = aI + 1
	goto bu
bq:
	if fa != 58 {
		du = ad
		js = aI
		goto av
	}
	rT = ad + 1
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(rT)))))
	if wY != 58 {
		du = ad
		js = aI
		goto av
	}
	rU = rT
	jq = aI
	goto bu
ic:
	mt = 1
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[31]))))
	if wX&mt == 0 {
		fb = fb + mt
		jp = rS
		goto ia
	}
	goto id
h5:
	ae = P + 1
	goto A
bv:
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = w9
	goto bp
h6:
	my = mx
iN:
	co = my & 255
	CS = int64(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[41]))))
	if P != CS {
		goto ad
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[42]))))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[43]))))
	if mw&223 != w4 {
		goto ad
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[44]))))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if w5 != w6&223 {
		goto ad
	}
	if P < 3 {
		goto bv
	}
	rX = P - 2
	fe = q + 2
	ff = fd + 23764818
iO:
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if w7 != w8&223 {
		goto ad
	}
	mz = 1
	rY = rX - 1
	if rY != 0 {
		rX = rY
		fe = fe + mz
		ff = ff + mz
		goto iO
	}
	goto bv
ad:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[45]))))
	if mA != 0 {
		my = mA
		goto iN
	}
	goto bp
bw:
	y = r2 + r1
	goto e
h1:
	r0 = 1
	if dv&r0 == 0 {
		r1 = dv
		r2 = r0
		goto bw
	}
	goto h2
iP:
	r1 = jt
	r2 = base.I64_extend_i32_u(base.B2i32(fi != 0))
	goto bw
bo:
	goto iP
bx:
	if (bl|32)&255 != 101 {
		af = aJ
		bm = bl
		goto N
	}
	mL = q + mJ
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL+1))))
	if uint32((mM-58)&255) <= 245 {
		goto iQ
	}
iR:
	if mK == 156 {
		goto iS
	}
iT:
	fq = base.I32_wrap_i64(aJ) + q + 2
	jx = aJ + 2
iU:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if uint32((fr-58)&255) <= 245 {
		goto iV
	}
iW:
	fq = fq + 1
	jx = jx + 1
	goto iU
by:
	bk = mG
	jv = dw
	fm = 154
	fn = bj
	fk = bk
	ju = jv
	fl = fm
	mH = fn
bz:
	if fk == 0 {
		goto iX
	}
	fo = base.I32_wrap_i64(ju)
	r5 = ju
iY:
	mI = fo + 1
	jw = r5 + 1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo+(q+1)))))
	if 245 < uint32((fp-58)&255) {
		fo = mI
		r5 = jw
		goto iY
	}
	if fp&255 != 95 {
		mJ = mI
		aJ = jw
		bl = fp
		mK = mH
		goto bx
	}
	bk = 0
	jv = jw
	fm = 183
	fk = bk
	ju = jv
	fl = fm
	goto bz
iZ:
	mG = 1
	goto by
hX:
	mD = cq & 255
	if mD == 95 {
		mE = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = mE
		mF = mE
		goto hY
	}
	if mD != 46 {
		mJ = cp
		aJ = dw
		bl = cq
		mK = bj
		goto bx
	}
	if bj != 156 {
		goto iZ
	}
	mG = 0
	goto by
iX:
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	bk = 1
	fn = fl
	fk = bk
	mH = fn
	goto bz
iQ:
	switch mM - 43 {
	case 0, 2:
	default:
		af = aJ
		bm = bl
		goto N
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(mL+2))))
	if uint32((xh-58)&255) < 246 {
		af = aJ
		bm = bl
		goto N
	}
	goto iR
iS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto iT
iV:
	if fr&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto iW
	}
	af = jx
	bm = fr
	goto N
at:
	mO = e3 + base.I32_wrap_i64(y)
	if 0 < cr {
		e3 = mO
		cl = cr
		goto hr
	}
	goto hU
hT:
	mN = 22
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = mN
	fu = mN
	cr = cl - 1
	goto at
hS:
	fu = 22
	cr = cl + 1
	goto at
bA:
	A3 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if A3 != 0 {
		goto i0
	}
	goto gl
bB:
	pF = pE + gR
	A2 = m.G0
	L = A2 - 16
	m.G0 = L
	c2 = 0
i1:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = pG
	pH = F + pF + c2
	hU = pG
i2:
	Df = Fn20105(m, hU+pH, L+12)
	a = m.M
	hV = hU + base.I32_wrap_i64(Df)
	hW = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if hW&-2 == 184 {
		hU = hV
		goto i2
	}
	if hW == 22 {
		goto i3
	}
	pK = hV
	h0 = hW
i4:
	switch h0 - 19 {
	case 0, 4, 5, 6, 77, 95, 101, 102, 104, 105, 106, 107, 114:
		goto aw
	case 1, 2, 3, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 96, 97, 98, 99, 100, 103, 108, 109, 110, 111, 112, 113:
		goto i5
	default:
	}
	if h0 == 186 {
		goto aw
	}
i5:
	c2 = pK + c2
	goto i1
bC:
	bM = 125
	bN = gR
	goto bA
bD:
	if 3 <= uint32(cY-23) {
		pD = cY
		pE = pw
		goto bB
	}
	goto bC
eb:
	if base.B2i32(aA == cf)|base.B2i32(H != 0) == 0 {
		I = J
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 1
	cs = 0
i6:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	r = J + F + cs
	f = n + 76
	dx = 0
	b2 = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[37]))))
	switch xl {
	case 0:
		goto i7
	case 1:
		goto i8
	case 2, 27:
		ah = b2
		goto B
	case 3:
		goto bE
	case 4, 5:
		goto i9
	case 6:
		goto ja
	case 7:
		goto jb
	case 8:
		goto jc
	case 9:
		goto jd
	case 10:
		goto je
	case 11:
		goto jf
	case 12:
		goto jg
	case 13:
		goto jh
	case 14:
		goto ji
	case 15:
		goto jj
	case 16:
		goto jk
	case 17:
		goto jl
	case 18:
		goto jm
	case 19:
		goto jn
	case 20:
		goto jo
	case 21:
		goto jp
	case 22:
		goto jq
	case 23:
		goto jr
	case 24:
		goto js
	case 25:
		goto jt
	case 26:
		goto ju
	default:
	case 29:
		goto jv
	case 30:
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
o:
	aN = 1
O:
	z = aN
f:
	x4 = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if 4294967293 < uint32(x4-186) {
		cs = cs + base.I32_wrap_i64(z)
		goto i6
	}
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = nm
	nn = cs + J
	fU = F + nn
	fV = nm
jx:
	s = fV + fU
	g = n + 76
	dD = 0
	b3 = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[37]))))
	switch x5 {
	case 0:
		goto jy
	case 1:
		goto jz
	case 2, 27:
		ak = b3
		goto C
	case 3:
		goto bF
	case 4, 5:
		goto jA
	case 6:
		goto jB
	case 7:
		goto jC
	case 8:
		goto jD
	case 9:
		goto jE
	case 10:
		goto jF
	case 11:
		goto jG
	case 12:
		goto jH
	case 13:
		goto jI
	case 14:
		goto jJ
	case 15:
		goto jK
	case 16:
		goto jL
	case 17:
		goto jM
	case 18:
		goto jN
	case 19:
		goto jO
	case 20:
		goto jP
	case 21:
		goto jQ
	case 22:
		goto jR
	case 23:
		goto jS
	case 24:
		goto jT
	case 25:
		goto jU
	case 26:
		goto jV
	default:
	case 29:
		goto jW
	case 30:
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
p:
	aQ = 1
P:
	A = aQ
g:
	gl = fV + base.I32_wrap_i64(A)
	gm = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if gm&-2 == 184 {
		fV = gl
		goto jx
	}
	if gm != 22 {
		cL = gl
		gQ = gm
		goto bG
	}
	gn = gl
	cD = 1
jY:
	t = gn + fU
	h = n + 76
	dJ = 0
	b4 = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[37]))))
	switch yO {
	case 0:
		goto jZ
	case 1:
		goto j0
	case 2, 27:
		an = b4
		goto D
	case 3:
		goto bH
	case 4, 5:
		goto j1
	case 6:
		goto j2
	case 7:
		goto j3
	case 8:
		goto j4
	case 9:
		goto j5
	case 10:
		goto j6
	case 11:
		goto j7
	case 12:
		goto j8
	case 13:
		goto j9
	case 14:
		goto ka
	case 15:
		goto kb
	case 16:
		goto kc
	case 17:
		goto kd
	case 18:
		goto ke
	case 19:
		goto kf
	case 20:
		goto kg
	case 21:
		goto kh
	case 22:
		goto ki
	case 23:
		goto kj
	case 24:
		goto kk
	case 25:
		goto kl
	case 26:
		goto km
	default:
	case 29:
		goto kn
	case 30:
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
q:
	aT = 1
Q:
	B = aT
h:
	gO = gn + base.I32_wrap_i64(B)
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+76))
	switch cJ - 22 {
	case 0:
		goto kp
	case 1:
		goto kq
	default:
	}
	if cJ != 186 {
		gP = cJ
		cK = cD
		goto ax
	}
	cL = gO
	gQ = cJ
bG:
	if H != 0 {
		goto kr
	}
ks:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = or
	gR = cL + nn
	os = F + gR
	gS = or
kt:
	u = os + gS
	i = n + 76
	dP = 0
	b5 = 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[37]))))
	switch zz {
	case 0:
		goto ku
	case 1:
		goto kv
	case 2, 27:
		aq = b5
		goto E
	case 3:
		goto bI
	case 4, 5:
		goto kw
	case 6:
		goto kx
	case 7:
		goto ky
	case 8:
		goto kz
	case 9:
		goto kA
	case 10:
		goto kB
	case 11:
		goto kC
	case 12:
		goto kD
	case 13:
		goto kE
	case 14:
		goto kF
	case 15:
		goto kG
	case 16:
		goto kH
	case 17:
		goto kI
	case 18:
		goto kJ
	case 19:
		goto kK
	case 20:
		goto kL
	case 21:
		goto kM
	case 22:
		goto kN
	case 23:
		goto kO
	case 24:
		goto kP
	case 25:
		goto kQ
	case 26:
		goto kR
	default:
	case 29:
		goto kS
	case 30:
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
r:
	aW = 1
R:
	C = aW
i:
	hi = gS + base.I32_wrap_i64(C)
	hj = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if hj&-2 == 184 {
		gS = hi
		goto kt
	}
	if hj == 22 {
		goto kU
	}
	cY = hj
	pw = hi
kV:
	px = cY - 96
	if 25 < uint32(px) {
		goto bD
	}
	if int32(1)<<(uint(px)%32)&50593793 == 0 {
		goto bD
	}
	goto bC
S:
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(br&255)+uint32(_consts[31]))))
	if x1&70 == 0 {
		aN = ai
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	fT = base.I32_wrap_i64(ai) + r + 1
	sw = ai
kW:
	sx = sw + 1
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(x2)+uint32(_consts[31]))))
	if x3&70 != 0 {
		fT = fT + 1
		sw = sx
		goto kW
	}
	aN = sx
	goto O
ay:
	cw = 0
	dC = dx
	cx = mY
	bo = mX
kX:
	if uint32((cx-58)&255) <= 245 {
		goto kY
	}
	ne = bo
kZ:
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+(r+1)))))
	cw = cw + 1
	dC = dC + 1
	cx = xZ
	bo = ne
	goto kX
B:
	fK = r + base.I32_wrap_i64(ah)
	st = ah - 1
k0:
	su = st + 1
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(xX)+uint32(_consts[31]))))
	if xY&70 != 0 {
		fK = fK + 1
		st = su
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	z = su
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto o
jv:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = 0
	goto f
jw:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xV != 187 {
		ah = b2
		goto B
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if xW != 191 {
		ah = b2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	z = 3
	goto f
i7:
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xT != 39 {
		ah = b2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	na = r + 1
	sp = 1
k1:
	dB = sp + 1
	fH = na + 1
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+uint32(_consts[31]))))
	if xU&8 != 0 {
		na = fH
		sp = dB
		goto k1
	}
	if nb == 39 {
		goto k2
	}
k3:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	fI = fH
	jH = dB
k4:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if fJ == 0 {
		goto bK
	}
	if fJ == 39 {
		goto bK
	}
	fI = fI + 1
	jH = jH + 1
	goto k4
i8:
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(xI)+uint32(_consts[37]))))
	if 2 < uint32(xJ) {
		ah = b2
		goto B
	}
	fD = r + 2
	sm = 1
k5:
	Q = sm + 1
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+uint32(_consts[37]))))
	if uint32(xK) < 3 {
		fD = fD + 1
		sm = Q
		goto k5
	}
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+uint32(_consts[31]))))
	if xL&70 != 0 {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(Q)-1))))
	CT = int64(*(*uint8)(unsafe.Add(a, uint32(xM)+uint32(_consts[38]))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	CU = int64(*(*uint8)(unsafe.Add(a, uint32(m5)+uint32(_consts[38]))))
	CV = base.I64_rem_s(Q^(CT*3^CU<<2), int64(127))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CV))+uint32(_consts[39]))))
	if m6 != 0 {
		goto k7
	}
bL:
	z = Q
	goto f
i9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if m0 == 0 {
		goto k8
	}
	m1 = m0
	ag = 1
	aL = dx
k9:
	fB = m1 & 255
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[31]))))
	if xF&70 != 0 {
		goto la
	}
	if fB != 40 {
		goto bM
	}
	if aL <= 0 {
		goto bM
	}
	fC = r + base.I32_wrap_i64(ag) + 1
	jD = ag + 1
lb:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if cu == 0 {
		goto lc
	}
	si = jD + 1
	if cu != 41 {
		goto ld
	}
le:
	if cu == 41 {
		aN = si
		goto O
	}
lc:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = jD
	goto f
ja:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	fA = r + 1
	sg = dx
lf:
	sh = sg + 1
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if 246 <= uint32((xE-58)&255) {
		fA = fA + 1
		sg = sh
		goto lf
	}
	aN = sh
	goto O
lg:
	fz = r + 1
	jC = 1
lh:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if mZ == 0 {
		goto li
	}
	sf = jC + 1
	if mZ != 93 {
		fz = fz + 1
		jC = sf
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	z = sf
	goto f
bE:
	mX = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = mX
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if mY != 48 {
		goto ay
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xA|32 != 120 {
		goto ay
	}
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(xB)+uint32(_consts[31]))))
	if xC&8 == 0 {
		goto ay
	}
	fx = r + 3
	jB = 3
lj:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[31]))))
	if xD&8 == 0 {
		goto lk
	}
ll:
	fx = fx + 1
	jB = jB + 1
	goto lj
ju:
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 245 < uint32((xz-58)&255) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto o
lm:
	if bn == 39 {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	z = dz
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = se
	goto f
lo:
	jz = 1
	mV = mQ
lp:
	if bn == mV&255 {
		goto lq
	}
	sd = jz
lr:
	jA = sd + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(jA)))))
	if mW != 0 {
		jz = jA
		mV = mW
		goto lp
	}
	se = jA
	goto bN
jt:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto o
js:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto o
jr:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto o
je:
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xx != 124 {
		goto ls
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	z = 2
	goto f
jj:
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xw != 61 {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	z = 2
	goto f
jh:
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch xv - 61 {
	case 0:
		goto lu
	case 1:
		goto lv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto o
jg:
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch xu - 60 {
	case 0:
		goto lw
	case 1:
		goto lx
	case 2:
		goto ly
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto o
ji:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xt == 61 {
		goto lz
	}
	sc = 1
lA:
	z = sc
	goto f
jq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto o
jk:
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xr != 42 {
		goto bJ
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if mS == 0 {
		goto bJ
	}
	ct = r + 3
	dy = 3
	mT = mS
lB:
	if mT&255 == 42 {
		goto lC
	}
lD:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if mU == 0 {
		sb = dy
		goto bO
	}
	ct = ct + 1
	dy = dy + 1
	mT = mU
	goto lB
jp:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto o
jo:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto o
jn:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto o
jm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto o
jl:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto o
jf:
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch xo - 45 {
	case 0:
		goto lE
	default:
	case 17:
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto o
jb:
	fv = r + 1
	r8 = dx
lG:
	r9 = r8 + 1
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	mR = 1
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(xm)+uint32(_consts[31]))))
	if xn&mR != 0 {
		fv = fv + mR
		r8 = r9
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	z = r9
	goto f
jc:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if mQ != 0 {
		goto lo
	}
	se = 1
	goto bN
jd:
	if bn != 93 {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	z = 1
	goto f
lF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if xq == 62 {
		goto lH
	}
	sa = 2
lI:
	z = sa
	goto f
lE:
	fw = r + 2
	jy = 2
lJ:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	switch xp {
	case 0, 10:
		goto lK
	default:
	}
	fw = fw + 1
	jy = jy + 1
	goto lJ
lK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	z = jy
	goto f
lH:
	sa = 3
	goto lI
bO:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	z = sb
	goto f
lL:
	sb = dy + 1
	goto bO
lC:
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if xs == 47 {
		goto lL
	}
	goto lD
lz:
	sc = 2
	goto lA
lw:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	z = 2
	goto f
ly:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	z = 2
	goto f
lx:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	z = 2
	goto f
lv:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	z = 2
	goto f
lu:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	z = 2
	goto f
lt:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto o
ls:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto o
lq:
	dz = jz + 1
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(dz)))))
	if xy != bn {
		goto lm
	}
	sd = dz
	goto lr
ln:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	z = dz
	goto f
lk:
	if fy != 95 {
		ai = jB
		br = fy
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto ll
li:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = jC
	goto f
bP:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	z = sl
	goto f
k8:
	sl = 1
	goto bP
lM:
	if jG != 0 {
		aN = dA
		goto O
	}
	sl = dA
	goto bP
az:
	goto lM
bQ:
	jF = sk + 1
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(jF)))))
	if m3 != 0 {
		m1 = m3
		ag = jF
		aL = jE
		goto k9
	}
	dA = jF
	jG = jE
	goto az
la:
	sk = ag
	jE = aL + 1
	goto bQ
bM:
	if fB != 58 {
		dA = ag
		jG = aL
		goto az
	}
	sj = ag + 1
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(sj)))))
	if xH != 58 {
		dA = ag
		jG = aL
		goto az
	}
	sk = sj
	jE = aL
	goto bQ
ld:
	m2 = 1
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[31]))))
	if xG&m2 == 0 {
		fC = fC + m2
		jD = si
		goto lb
	}
	goto le
k6:
	ah = Q + 1
	goto B
bR:
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = xS
	goto bL
k7:
	m7 = m6
lN:
	cv = m7 & 255
	CW = int64(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[41]))))
	if Q != CW {
		goto ae
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[42]))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[43]))))
	if m5&223 != xN {
		goto ae
	}
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[44]))))
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if xO != xP&223 {
		goto ae
	}
	if Q < 3 {
		goto bR
	}
	sn = Q - 2
	fF = r + 2
	fG = fE + 23764818
lO:
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if xQ != xR&223 {
		goto ae
	}
	m8 = 1
	so = sn - 1
	if so != 0 {
		sn = so
		fF = fF + m8
		fG = fG + m8
		goto lO
	}
	goto bR
ae:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[45]))))
	if m9 != 0 {
		m7 = m9
		goto lN
	}
	goto bL
bS:
	z = ss + sr
	goto f
k2:
	sq = 1
	if dB&sq == 0 {
		sr = dB
		ss = sq
		goto bS
	}
	goto k3
lP:
	sr = jH
	ss = base.I64_extend_i32_u(base.B2i32(fJ != 0))
	goto bS
bK:
	goto lP
bT:
	if (bq|32)&255 != 101 {
		ai = aM
		br = bq
		goto S
	}
	nk = r + ni
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk+1))))
	if uint32((nl-58)&255) <= 245 {
		goto lQ
	}
lR:
	if nj == 156 {
		goto lS
	}
lT:
	fR = base.I32_wrap_i64(aM) + r + 2
	jL = aM + 2
lU:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if uint32((fS-58)&255) <= 245 {
		goto lV
	}
lW:
	fR = fR + 1
	jL = jL + 1
	goto lU
bU:
	bp = nf
	jJ = dC
	fN = 154
	fO = bo
	fL = bp
	jI = jJ
	fM = fN
	ng = fO
bV:
	if fL == 0 {
		goto lX
	}
	fP = base.I32_wrap_i64(jI)
	sv = jI
lY:
	nh = fP + 1
	jK = sv + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+(r+1)))))
	if 245 < uint32((fQ-58)&255) {
		fP = nh
		sv = jK
		goto lY
	}
	if fQ&255 != 95 {
		ni = nh
		aM = jK
		bq = fQ
		nj = ng
		goto bT
	}
	bp = 0
	jJ = jK
	fN = 183
	fL = bp
	jI = jJ
	fM = fN
	goto bV
lZ:
	nf = 1
	goto bU
kY:
	nc = cx & 255
	if nc == 95 {
		nd = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = nd
		ne = nd
		goto kZ
	}
	if nc != 46 {
		ni = cw
		aM = dC
		bq = cx
		nj = bo
		goto bT
	}
	if bo != 156 {
		goto lZ
	}
	nf = 0
	goto bU
lX:
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	bp = 1
	fO = fM
	fL = bp
	ng = fO
	goto bV
lQ:
	switch nl - 43 {
	case 0, 2:
	default:
		ai = aM
		br = bq
		goto S
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(nk+2))))
	if uint32((x0-58)&255) < 246 {
		ai = aM
		br = bq
		goto S
	}
	goto lR
lS:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto lT
lV:
	if fS&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto lW
	}
	ai = jL
	br = fS
	goto S
T:
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(bw&255)+uint32(_consts[31]))))
	if yL&70 == 0 {
		aQ = al
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	gk = base.I32_wrap_i64(al) + s + 1
	sW = al
l0:
	sX = sW + 1
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(yM)+uint32(_consts[31]))))
	if yN&70 != 0 {
		gk = gk + 1
		sW = sX
		goto l0
	}
	aQ = sX
	goto P
aA:
	cB = 0
	dI = dD
	cC = nw
	bt = nv
l1:
	if uint32((cC-58)&255) <= 245 {
		goto l2
	}
	nM = bt
l3:
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB+(s+1)))))
	cB = cB + 1
	dI = dI + 1
	cC = yJ
	bt = nM
	goto l1
C:
	gb = s + base.I32_wrap_i64(ak)
	sT = ak - 1
l4:
	sU = sT + 1
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(yH)+uint32(_consts[31]))))
	if yI&70 != 0 {
		gb = gb + 1
		sT = sU
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	A = sU
	goto g
bW:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto p
jW:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = 0
	goto g
jX:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yF != 187 {
		ak = b3
		goto C
	}
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if yG != 191 {
		ak = b3
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	A = 3
	goto g
jy:
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yD != 39 {
		ak = b3
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	nI = s + 1
	sP = 1
l5:
	dH = sP + 1
	f8 = nI + 1
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(nJ)+uint32(_consts[31]))))
	if yE&8 != 0 {
		nI = f8
		sP = dH
		goto l5
	}
	if nJ == 39 {
		goto l6
	}
l7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	f9 = f8
	jV = dH
l8:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if ga == 0 {
		goto bX
	}
	if ga == 39 {
		goto bX
	}
	f9 = f9 + 1
	jV = jV + 1
	goto l8
jz:
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(ys)+uint32(_consts[37]))))
	if 2 < uint32(yt) {
		ak = b3
		goto C
	}
	f4 = s + 2
	sM = 1
l9:
	R = sM + 1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(nC)+uint32(_consts[37]))))
	if uint32(yu) < 3 {
		f4 = f4 + 1
		sM = R
		goto l9
	}
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(nC)+uint32(_consts[31]))))
	if yv&70 != 0 {
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(R)-1))))
	CX = int64(*(*uint8)(unsafe.Add(a, uint32(yw)+uint32(_consts[38]))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	CY = int64(*(*uint8)(unsafe.Add(a, uint32(nD)+uint32(_consts[38]))))
	CZ = base.I64_rem_s(R^(CX*3^CY<<2), int64(127))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(CZ))+uint32(_consts[39]))))
	if nE != 0 {
		goto mb
	}
bY:
	A = R
	goto g
jA:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if ny == 0 {
		goto mc
	}
	nz = ny
	aj = 1
	aO = dD
md:
	f2 = nz & 255
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[31]))))
	if yp&70 != 0 {
		goto me
	}
	if f2 != 40 {
		goto bZ
	}
	if aO <= 0 {
		goto bZ
	}
	f3 = s + base.I32_wrap_i64(aj) + 1
	jR = aj + 1
mf:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	if cz == 0 {
		goto mg
	}
	sI = jR + 1
	if cz != 41 {
		goto mh
	}
mi:
	if cz == 41 {
		aQ = sI
		goto P
	}
mg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = jR
	goto g
jB:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	f1 = s + 1
	sG = dD
mj:
	sH = sG + 1
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if 246 <= uint32((yo-58)&255) {
		f1 = f1 + 1
		sG = sH
		goto mj
	}
	aQ = sH
	goto P
mk:
	f0 = s + 1
	jQ = 1
ml:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if nx == 0 {
		goto mm
	}
	sF = jQ + 1
	if nx != 93 {
		f0 = f0 + 1
		jQ = sF
		goto ml
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	A = sF
	goto g
bF:
	nv = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = nv
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if nw != 48 {
		goto aA
	}
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yk|32 != 120 {
		goto aA
	}
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(yl)+uint32(_consts[31]))))
	if ym&8 == 0 {
		goto aA
	}
	fY = s + 3
	jP = 3
mn:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[31]))))
	if yn&8 == 0 {
		goto mo
	}
mp:
	fY = fY + 1
	jP = jP + 1
	goto mn
jV:
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if 245 < uint32((yj-58)&255) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto p
mq:
	if bs == 39 {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	A = dF
	goto g
b0:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = sE
	goto g
ms:
	jN = 1
	nt = no
mt:
	if bs == nt&255 {
		goto mu
	}
	sD = jN
mv:
	jO = sD + 1
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(jO)))))
	if nu != 0 {
		jN = jO
		nt = nu
		goto mt
	}
	sE = jO
	goto b0
jU:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto p
jT:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto p
jS:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto p
jF:
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yh != 124 {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	A = 2
	goto g
jK:
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yg != 61 {
		goto mx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	A = 2
	goto g
jI:
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch yf - 61 {
	case 0:
		goto my
	case 1:
		goto mz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto p
jH:
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch ye - 60 {
	case 0:
		goto mA
	case 1:
		goto mB
	case 2:
		goto mC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto p
jJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yd == 61 {
		goto mD
	}
	sC = 1
mE:
	A = sC
	goto g
jR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto p
jL:
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yb != 42 {
		goto bW
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if nq == 0 {
		goto bW
	}
	cy = s + 3
	dE = 3
	nr = nq
mF:
	if nr&255 == 42 {
		goto mG
	}
mH:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if ns == 0 {
		sB = dE
		goto b1
	}
	cy = cy + 1
	dE = dE + 1
	nr = ns
	goto mF
jQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto p
jP:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto p
jO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto p
jN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto p
jM:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto p
jG:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch x8 - 45 {
	case 0:
		goto mI
	default:
	case 17:
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto p
jC:
	fW = s + 1
	sy = dD
mK:
	sz = sy + 1
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	np = 1
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(x6)+uint32(_consts[31]))))
	if x7&np != 0 {
		fW = fW + np
		sy = sz
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	A = sz
	goto g
jD:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if no != 0 {
		goto ms
	}
	sE = 1
	goto b0
jE:
	if bs != 93 {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	A = 1
	goto g
mJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if ya == 62 {
		goto mL
	}
	sA = 2
mM:
	A = sA
	goto g
mI:
	fX = s + 2
	jM = 2
mN:
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	switch x9 {
	case 0, 10:
		goto mO
	default:
	}
	fX = fX + 1
	jM = jM + 1
	goto mN
mO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	A = jM
	goto g
mL:
	sA = 3
	goto mM
b1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	A = sB
	goto g
mP:
	sB = dE + 1
	goto b1
mG:
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if yc == 47 {
		goto mP
	}
	goto mH
mD:
	sC = 2
	goto mE
mA:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	A = 2
	goto g
mC:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	A = 2
	goto g
mB:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	A = 2
	goto g
mz:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	A = 2
	goto g
my:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	A = 2
	goto g
mx:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto p
mw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto p
mu:
	dF = jN + 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(dF)))))
	if yi != bs {
		goto mq
	}
	sD = dF
	goto mv
mr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	A = dF
	goto g
mo:
	if fZ != 95 {
		al = jP
		bw = fZ
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto mp
mm:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = jQ
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	A = sL
	goto g
mc:
	sL = 1
	goto b2
mQ:
	if jU != 0 {
		aQ = dG
		goto P
	}
	sL = dG
	goto b2
aB:
	goto mQ
b3:
	jT = sK + 1
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(jT)))))
	if nB != 0 {
		nz = nB
		aj = jT
		aO = jS
		goto md
	}
	dG = jT
	jU = jS
	goto aB
me:
	sK = aj
	jS = aO + 1
	goto b3
bZ:
	if f2 != 58 {
		dG = aj
		jU = aO
		goto aB
	}
	sJ = aj + 1
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(sJ)))))
	if yr != 58 {
		dG = aj
		jU = aO
		goto aB
	}
	sK = sJ
	jS = aO
	goto b3
mh:
	nA = 1
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[31]))))
	if yq&nA == 0 {
		f3 = f3 + nA
		jR = sI
		goto mf
	}
	goto mi
ma:
	ak = R + 1
	goto C
b4:
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = yC
	goto bY
mb:
	nF = nE
mR:
	cA = nF & 255
	C0 = int64(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[41]))))
	if R != C0 {
		goto af
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[42]))))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[43]))))
	if nD&223 != yx {
		goto af
	}
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[44]))))
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if yy != yz&223 {
		goto af
	}
	if R < 3 {
		goto b4
	}
	sN = R - 2
	f6 = s + 2
	f7 = f5 + 23764818
mS:
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if yA != yB&223 {
		goto af
	}
	nG = 1
	sO = sN - 1
	if sO != 0 {
		sN = sO
		f6 = f6 + nG
		f7 = f7 + nG
		goto mS
	}
	goto b4
af:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[45]))))
	if nH != 0 {
		nF = nH
		goto mR
	}
	goto bY
b5:
	A = sS + sR
	goto g
l6:
	sQ = 1
	if dH&sQ == 0 {
		sR = dH
		sS = sQ
		goto b5
	}
	goto l7
mT:
	sR = jV
	sS = base.I64_extend_i32_u(base.B2i32(ga != 0))
	goto b5
bX:
	goto mT
b6:
	if (bv|32)&255 != 101 {
		al = aP
		bw = bv
		goto T
	}
	nS = s + nQ
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(nS+1))))
	if uint32((nT-58)&255) <= 245 {
		goto mU
	}
mV:
	if nR == 156 {
		goto mW
	}
mX:
	gi = base.I32_wrap_i64(aP) + s + 2
	jZ = aP + 2
mY:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if uint32((gj-58)&255) <= 245 {
		goto mZ
	}
m0:
	gi = gi + 1
	jZ = jZ + 1
	goto mY
b7:
	bu = nN
	jX = dI
	ge = 154
	gf = bt
	gc = bu
	jW = jX
	gd = ge
	nO = gf
b8:
	if gc == 0 {
		goto m1
	}
	gg = base.I32_wrap_i64(jW)
	sV = jW
m2:
	nP = gg + 1
	jY = sV + 1
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(gg+(s+1)))))
	if 245 < uint32((gh-58)&255) {
		gg = nP
		sV = jY
		goto m2
	}
	if gh&255 != 95 {
		nQ = nP
		aP = jY
		bv = gh
		nR = nO
		goto b6
	}
	bu = 0
	jX = jY
	ge = 183
	gc = bu
	jW = jX
	gd = ge
	goto b8
m3:
	nN = 1
	goto b7
l2:
	nK = cC & 255
	if nK == 95 {
		nL = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = nL
		nM = nL
		goto l3
	}
	if nK != 46 {
		nQ = cB
		aP = dI
		bv = cC
		nR = bt
		goto b6
	}
	if bt != 156 {
		goto m3
	}
	nN = 0
	goto b7
m1:
	*(*int32)(unsafe.Add(a, uint32(g))) = gd
	bu = 1
	gf = gd
	gc = bu
	nO = gf
	goto b8
mU:
	switch nT - 43 {
	case 0, 2:
	default:
		al = aP
		bw = bv
		goto T
	}
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(nS+2))))
	if uint32((yK-58)&255) < 246 {
		al = aP
		bw = bv
		goto T
	}
	goto mV
mW:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto mX
mZ:
	if gj&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto m0
	}
	al = jZ
	bw = gj
	goto T
m4:
	cL = gO
	gQ = gP
	goto bG
U:
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(bB&255)+uint32(_consts[31]))))
	if zu&70 == 0 {
		aT = ao
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	gN = base.I32_wrap_i64(ao) + t + 1
	tm = ao
m5:
	tn = tm + 1
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(zv)+uint32(_consts[31]))))
	if zw&70 != 0 {
		gN = gN + 1
		tm = tn
		goto m5
	}
	aT = tn
	goto Q
aC:
	cH = 0
	dO = dJ
	cI = n2
	by = n1
m6:
	if uint32((cI-58)&255) <= 245 {
		goto m7
	}
	oi = by
m8:
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(cH+(t+1)))))
	cH = cH + 1
	dO = dO + 1
	cI = zs
	by = oi
	goto m6
D:
	gE = t + base.I32_wrap_i64(an)
	tj = an - 1
m9:
	tk = tj + 1
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(zq)+uint32(_consts[31]))))
	if zr&70 != 0 {
		gE = gE + 1
		tj = tk
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	B = tk
	goto h
b9:
	*(*int32)(unsafe.Add(a, uint32(h))) = 110
	goto q
kn:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = 0
	goto h
ko:
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if zo != 187 {
		an = b4
		goto D
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if zp != 191 {
		an = b4
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	B = 3
	goto h
jZ:
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if zm != 39 {
		an = b4
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 155
	oe = t + 1
	tf = 1
na:
	dN = tf + 1
	gB = oe + 1
	of = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(of)+uint32(_consts[31]))))
	if zn&8 != 0 {
		oe = gB
		tf = dN
		goto na
	}
	if of == 39 {
		goto nb
	}
nc:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	gC = gB
	j9 = dN
nd:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if gD == 0 {
		goto ca
	}
	if gD == 39 {
		goto ca
	}
	gC = gC + 1
	j9 = j9 + 1
	goto nd
j0:
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(zb)+uint32(_consts[37]))))
	if 2 < uint32(zc) {
		an = b4
		goto D
	}
	gx = t + 2
	tc = 1
ne:
	S = tc + 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(n8)+uint32(_consts[37]))))
	if uint32(zd) < 3 {
		gx = gx + 1
		tc = S
		goto ne
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(n8)+uint32(_consts[31]))))
	if ze&70 != 0 {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(S)-1))))
	C1 = int64(*(*uint8)(unsafe.Add(a, uint32(zf)+uint32(_consts[38]))))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	C2 = int64(*(*uint8)(unsafe.Add(a, uint32(n9)+uint32(_consts[38]))))
	C3 = base.I64_rem_s(S^(C1*3^C2<<2), int64(127))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(C3))+uint32(_consts[39]))))
	if oa != 0 {
		goto ng
	}
cb:
	B = S
	goto h
j1:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if n4 == 0 {
		goto nh
	}
	n5 = n4
	am = 1
	aR = dJ
ni:
	gv = n5 & 255
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[31]))))
	if y8&70 != 0 {
		goto nj
	}
	if gv != 40 {
		goto cc
	}
	if aR <= 0 {
		goto cc
	}
	gw = t + base.I32_wrap_i64(am) + 1
	j5 = am + 1
nk:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if cF == 0 {
		goto nl
	}
	s8 = j5 + 1
	if cF != 41 {
		goto nm
	}
nn:
	if cF == 41 {
		aT = s8
		goto Q
	}
nl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = j5
	goto h
j2:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	gu = t + 1
	s6 = dJ
no:
	s7 = s6 + 1
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if 246 <= uint32((y7-58)&255) {
		gu = gu + 1
		s6 = s7
		goto no
	}
	aT = s7
	goto Q
np:
	gt = t + 1
	j4 = 1
nq:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if n3 == 0 {
		goto nr
	}
	s5 = j4 + 1
	if n3 != 93 {
		gt = gt + 1
		j4 = s5
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	B = s5
	goto h
bH:
	n1 = 156
	*(*int32)(unsafe.Add(a, uint32(h))) = n1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n2 != 48 {
		goto aC
	}
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if y3|32 != 120 {
		goto aC
	}
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(y4)+uint32(_consts[31]))))
	if y5&8 == 0 {
		goto aC
	}
	gr = t + 3
	j3 = 3
ns:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+uint32(_consts[31]))))
	if y6&8 == 0 {
		goto nt
	}
nu:
	gr = gr + 1
	j3 = j3 + 1
	goto ns
km:
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if 245 < uint32((y2-58)&255) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 142
	goto q
nv:
	if bx == 39 {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	B = dL
	goto h
cd:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = s4
	goto h
nx:
	j1 = 1
	nZ = nU
ny:
	if bx == nZ&255 {
		goto nz
	}
	s3 = j1
nA:
	j2 = s3 + 1
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(j2)))))
	if n0 != 0 {
		j1 = j2
		nZ = n0
		goto ny
	}
	s4 = j2
	goto cd
kl:
	*(*int32)(unsafe.Add(a, uint32(h))) = 115
	goto q
kk:
	*(*int32)(unsafe.Add(a, uint32(h))) = 103
	goto q
kj:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	goto q
j6:
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if y0 != 124 {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 112
	B = 2
	goto h
kb:
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if yZ != 61 {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	B = 2
	goto h
j9:
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch yY - 61 {
	case 0:
		goto nD
	case 1:
		goto nE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 55
	goto q
j8:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch yX - 60 {
	case 0:
		goto nF
	case 1:
		goto nG
	case 2:
		goto nH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 57
	goto q
ka:
	*(*int32)(unsafe.Add(a, uint32(h))) = 54
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if yW == 61 {
		goto nI
	}
	s2 = 1
nJ:
	B = s2
	goto h
ki:
	*(*int32)(unsafe.Add(a, uint32(h))) = 111
	goto q
kc:
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if yU != 42 {
		goto b9
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if nW == 0 {
		goto b9
	}
	cE = t + 3
	dK = 3
	nX = nW
nK:
	if nX&255 == 42 {
		goto nL
	}
nM:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if nY == 0 {
		s1 = dK
		goto ce
	}
	cE = cE + 1
	dK = dK + 1
	nX = nY
	goto nK
kh:
	*(*int32)(unsafe.Add(a, uint32(h))) = 109
	goto q
kg:
	*(*int32)(unsafe.Add(a, uint32(h))) = 107
	goto q
kf:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto q
ke:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23
	goto q
kd:
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	goto q
j7:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch yR - 45 {
	case 0:
		goto nN
	default:
	case 17:
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 108
	goto q
j3:
	gp = t + 1
	sY = dJ
nP:
	sZ = sY + 1
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	nV = 1
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(yP)+uint32(_consts[31]))))
	if yQ&nV != 0 {
		gp = gp + nV
		sY = sZ
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	B = sZ
	goto h
j4:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if nU != 0 {
		goto nx
	}
	s4 = 1
	goto cd
j5:
	if bx != 93 {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	B = 1
	goto h
nO:
	*(*int32)(unsafe.Add(a, uint32(h))) = 113
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if yT == 62 {
		goto nQ
	}
	s0 = 2
nR:
	B = s0
	goto h
nN:
	gq = t + 2
	j0 = 2
nS:
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	switch yS {
	case 0, 10:
		goto nT
	default:
	}
	gq = gq + 1
	j0 = j0 + 1
	goto nS
nT:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	B = j0
	goto h
nQ:
	s0 = 3
	goto nR
ce:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	B = s1
	goto h
nU:
	s1 = dK + 1
	goto ce
nL:
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if yV == 47 {
		goto nU
	}
	goto nM
nI:
	s2 = 2
	goto nJ
nF:
	*(*int32)(unsafe.Add(a, uint32(h))) = 105
	B = 2
	goto h
nH:
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	B = 2
	goto h
nG:
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
	B = 2
	goto h
nE:
	*(*int32)(unsafe.Add(a, uint32(h))) = 106
	B = 2
	goto h
nD:
	*(*int32)(unsafe.Add(a, uint32(h))) = 58
	B = 2
	goto h
nC:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	goto q
nB:
	*(*int32)(unsafe.Add(a, uint32(h))) = 104
	goto q
nz:
	dL = j1 + 1
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(dL)))))
	if y1 != bx {
		goto nv
	}
	s3 = dL
	goto nA
nw:
	*(*int32)(unsafe.Add(a, uint32(h))) = 118
	B = dL
	goto h
nt:
	if gs != 95 {
		ao = j3
		bB = gs
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 183
	goto nu
nr:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = j4
	goto h
cf:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	B = tb
	goto h
nh:
	tb = 1
	goto cf
nV:
	if j8 != 0 {
		aT = dM
		goto Q
	}
	tb = dM
	goto cf
aD:
	goto nV
cg:
	j7 = ta + 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(j7)))))
	if n7 != 0 {
		n5 = n7
		am = j7
		aR = j6
		goto ni
	}
	dM = j7
	j8 = j6
	goto aD
nj:
	ta = am
	j6 = aR + 1
	goto cg
cc:
	if gv != 58 {
		dM = am
		j8 = aR
		goto aD
	}
	s9 = am + 1
	za = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(s9)))))
	if za != 58 {
		dM = am
		j8 = aR
		goto aD
	}
	ta = s9
	j6 = aR
	goto cg
nm:
	n6 = 1
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[31]))))
	if y9&n6 == 0 {
		gw = gw + n6
		j5 = s8
		goto nk
	}
	goto nn
nf:
	an = S + 1
	goto D
ch:
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = zl
	goto cb
ng:
	ob = oa
nW:
	cG = ob & 255
	C4 = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[41]))))
	if S != C4 {
		goto ag
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[42]))))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[43]))))
	if n9&223 != zg {
		goto ag
	}
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[44]))))
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if zh != zi&223 {
		goto ag
	}
	if S < 3 {
		goto ch
	}
	td = S - 2
	gz = t + 2
	gA = gy + 23764818
nX:
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if zj != zk&223 {
		goto ag
	}
	oc = 1
	te = td - 1
	if te != 0 {
		td = te
		gz = gz + oc
		gA = gA + oc
		goto nX
	}
	goto ch
ag:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[45]))))
	if od != 0 {
		ob = od
		goto nW
	}
	goto cb
ci:
	B = ti + th
	goto h
nb:
	tg = 1
	if dN&tg == 0 {
		th = dN
		ti = tg
		goto ci
	}
	goto nc
nY:
	th = j9
	ti = base.I64_extend_i32_u(base.B2i32(gD != 0))
	goto ci
ca:
	goto nY
cj:
	if (bA|32)&255 != 101 {
		ao = aS
		bB = bA
		goto U
	}
	oo = t + om
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo+1))))
	if uint32((op-58)&255) <= 245 {
		goto nZ
	}
n0:
	if on == 156 {
		goto n1
	}
n2:
	gL = base.I32_wrap_i64(aS) + t + 2
	kd = aS + 2
n3:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if uint32((gM-58)&255) <= 245 {
		goto n4
	}
n5:
	gL = gL + 1
	kd = kd + 1
	goto n3
ck:
	bz = oj
	kb = dO
	gH = 154
	gI = by
	gF = bz
	ka = kb
	gG = gH
	ok = gI
cl:
	if gF == 0 {
		goto n6
	}
	gJ = base.I32_wrap_i64(ka)
	tl = ka
n7:
	ol = gJ + 1
	kc = tl + 1
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ+(t+1)))))
	if 245 < uint32((gK-58)&255) {
		gJ = ol
		tl = kc
		goto n7
	}
	if gK&255 != 95 {
		om = ol
		aS = kc
		bA = gK
		on = ok
		goto cj
	}
	bz = 0
	kb = kc
	gH = 183
	gF = bz
	ka = kb
	gG = gH
	goto cl
n8:
	oj = 1
	goto ck
m7:
	og = cI & 255
	if og == 95 {
		oh = 183
		*(*int32)(unsafe.Add(a, uint32(h))) = oh
		oi = oh
		goto m8
	}
	if og != 46 {
		om = cH
		aS = dO
		bA = cI
		on = by
		goto cj
	}
	if by != 156 {
		goto n8
	}
	oj = 0
	goto ck
n6:
	*(*int32)(unsafe.Add(a, uint32(h))) = gG
	bz = 1
	gI = gG
	gF = bz
	ok = gI
	goto cl
nZ:
	switch op - 43 {
	case 0, 2:
	default:
		ao = aS
		bB = bA
		goto U
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(oo+2))))
	if uint32((zt-58)&255) < 246 {
		ao = aS
		bB = bA
		goto U
	}
	goto n0
n1:
	*(*int32)(unsafe.Add(a, uint32(h))) = 154
	goto n2
n4:
	if gM&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 183
		goto n5
	}
	ao = kd
	bB = gM
	goto U
ax:
	if 0 < cK {
		gn = gO
		cD = cK
		goto jY
	}
	goto m4
kq:
	oq = 22
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = oq
	gP = oq
	cK = cD - 1
	goto ax
kp:
	gP = 22
	cK = cD + 1
	goto ax
kr:
	zx = Fn20936(m, l0, gQ, fU, cL, H, n+68)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto u
	}
	if zx != 0 {
		goto t
	}
	goto ks
V:
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(bG&255)+uint32(_consts[31]))))
	if Af&70 == 0 {
		aW = ar
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	hh = base.I32_wrap_i64(ar) + u + 1
	tM = ar
n9:
	tN = tM + 1
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(Ag)+uint32(_consts[31]))))
	if Ah&70 != 0 {
		hh = hh + 1
		tM = tN
		goto n9
	}
	aW = tN
	goto R
aE:
	cP = 0
	dU = dP
	cQ = oB
	bD = oA
oa:
	if uint32((cQ-58)&255) <= 245 {
		goto ob
	}
	oR = bD
oc:
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(cP+(u+1)))))
	cP = cP + 1
	dU = dU + 1
	cQ = Ad
	bD = oR
	goto oa
E:
	g8 = u + base.I32_wrap_i64(aq)
	tJ = aq - 1
od:
	tK = tJ + 1
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(Ab)+uint32(_consts[31]))))
	if Ac&70 != 0 {
		g8 = g8 + 1
		tJ = tK
		goto od
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	C = tK
	goto i
cm:
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	goto r
kS:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = 0
	goto i
kT:
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if z9 != 187 {
		aq = b5
		goto E
	}
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if Aa != 191 {
		aq = b5
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 184
	C = 3
	goto i
ku:
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if z7 != 39 {
		aq = b5
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 155
	oN = u + 1
	tF = 1
oe:
	dT = tF + 1
	g5 = oN + 1
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+uint32(_consts[31]))))
	if z8&8 != 0 {
		oN = g5
		tF = dT
		goto oe
	}
	if oO == 39 {
		goto of
	}
og:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	g6 = g5
	kn = dT
oh:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if g7 == 0 {
		goto cn
	}
	if g7 == 39 {
		goto cn
	}
	g6 = g6 + 1
	kn = kn + 1
	goto oh
kv:
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(zW)+uint32(_consts[37]))))
	if 2 < uint32(zX) {
		aq = b5
		goto E
	}
	g1 = u + 2
	tC = 1
oi:
	T = tC + 1
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+uint32(_consts[37]))))
	if uint32(zY) < 3 {
		g1 = g1 + 1
		tC = T
		goto oi
	}
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+uint32(_consts[31]))))
	if zZ&70 != 0 {
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(T)-1))))
	C5 = int64(*(*uint8)(unsafe.Add(a, uint32(z0)+uint32(_consts[38]))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	C6 = int64(*(*uint8)(unsafe.Add(a, uint32(oI)+uint32(_consts[38]))))
	C7 = base.I64_rem_s(T^(C5*3^C6<<2), int64(127))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(C7))+uint32(_consts[39]))))
	if oJ != 0 {
		goto ok
	}
co:
	C = T
	goto i
kw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 157
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if oD == 0 {
		goto ol
	}
	oE = oD
	ap = 1
	aU = dP
om:
	gZ = oE & 255
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+uint32(_consts[31]))))
	if zT&70 != 0 {
		goto on
	}
	if gZ != 40 {
		goto cp
	}
	if aU <= 0 {
		goto cp
	}
	g0 = u + base.I32_wrap_i64(ap) + 1
	kj = ap + 1
oo:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if cN == 0 {
		goto op
	}
	ty = kj + 1
	if cN != 41 {
		goto oq
	}
or:
	if cN == 41 {
		aW = ty
		goto R
	}
op:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = kj
	goto i
kx:
	*(*int32)(unsafe.Add(a, uint32(i))) = 157
	gY = u + 1
	tw = dP
os:
	tx = tw + 1
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if 246 <= uint32((zS-58)&255) {
		gY = gY + 1
		tw = tx
		goto os
	}
	aW = tx
	goto R
ot:
	gX = u + 1
	ki = 1
ou:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	if oC == 0 {
		goto ov
	}
	tv = ki + 1
	if oC != 93 {
		gX = gX + 1
		ki = tv
		goto ou
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	C = tv
	goto i
bI:
	oA = 156
	*(*int32)(unsafe.Add(a, uint32(i))) = oA
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if oB != 48 {
		goto aE
	}
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zO|32 != 120 {
		goto aE
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(zP)+uint32(_consts[31]))))
	if zQ&8 == 0 {
		goto aE
	}
	gV = u + 3
	kh = 3
ow:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[31]))))
	if zR&8 == 0 {
		goto ox
	}
oy:
	gV = gV + 1
	kh = kh + 1
	goto ow
kR:
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if 245 < uint32((zN-58)&255) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 142
	goto r
oz:
	if bC == 39 {
		goto oA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	C = dR
	goto i
cq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = tu
	goto i
oB:
	kf = 1
	oy = ot
oC:
	if bC == oy&255 {
		goto oD
	}
	tt = kf
oE:
	kg = tt + 1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(kg)))))
	if oz != 0 {
		kf = kg
		oy = oz
		goto oC
	}
	tu = kg
	goto cq
kQ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	goto r
kP:
	*(*int32)(unsafe.Add(a, uint32(i))) = 103
	goto r
kO:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25
	goto r
kB:
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zL != 124 {
		goto oF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 112
	C = 2
	goto i
kG:
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zK != 61 {
		goto oG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 53
	C = 2
	goto i
kE:
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch zJ - 61 {
	case 0:
		goto oH
	case 1:
		goto oI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 55
	goto r
kD:
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch zI - 60 {
	case 0:
		goto oJ
	case 1:
		goto oK
	case 2:
		goto oL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 57
	goto r
kF:
	*(*int32)(unsafe.Add(a, uint32(i))) = 54
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zH == 61 {
		goto oM
	}
	ts = 1
oN:
	C = ts
	goto i
kN:
	*(*int32)(unsafe.Add(a, uint32(i))) = 111
	goto r
kH:
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if zF != 42 {
		goto cm
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if ov == 0 {
		goto cm
	}
	cM = u + 3
	dQ = 3
	ow = ov
oO:
	if ow&255 == 42 {
		goto oP
	}
oQ:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if ox == 0 {
		tr = dQ
		goto cr
	}
	cM = cM + 1
	dQ = dQ + 1
	ow = ox
	goto oO
kM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 109
	goto r
kL:
	*(*int32)(unsafe.Add(a, uint32(i))) = 107
	goto r
kK:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto r
kJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 23
	goto r
kI:
	*(*int32)(unsafe.Add(a, uint32(i))) = 22
	goto r
kC:
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch zC - 45 {
	case 0:
		goto oR
	default:
	case 17:
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 108
	goto r
ky:
	gT = u + 1
	to = dP
oT:
	tp = to + 1
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	ou = 1
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(zA)+uint32(_consts[31]))))
	if zB&ou != 0 {
		gT = gT + ou
		to = tp
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 184
	C = tp
	goto i
kz:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if ot != 0 {
		goto oB
	}
	tu = 1
	goto cq
kA:
	if bC != 93 {
		goto ot
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	C = 1
	goto i
oS:
	*(*int32)(unsafe.Add(a, uint32(i))) = 113
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if zE == 62 {
		goto oU
	}
	tq = 2
oV:
	C = tq
	goto i
oR:
	gU = u + 2
	ke = 2
oW:
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	switch zD {
	case 0, 10:
		goto oX
	default:
	}
	gU = gU + 1
	ke = ke + 1
	goto oW
oX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 185
	C = ke
	goto i
oU:
	tq = 3
	goto oV
cr:
	*(*int32)(unsafe.Add(a, uint32(i))) = 185
	C = tr
	goto i
oY:
	tr = dQ + 1
	goto cr
oP:
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if zG == 47 {
		goto oY
	}
	goto oQ
oM:
	ts = 2
	goto oN
oJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 105
	C = 2
	goto i
oL:
	*(*int32)(unsafe.Add(a, uint32(i))) = 53
	C = 2
	goto i
oK:
	*(*int32)(unsafe.Add(a, uint32(i))) = 56
	C = 2
	goto i
oI:
	*(*int32)(unsafe.Add(a, uint32(i))) = 106
	C = 2
	goto i
oH:
	*(*int32)(unsafe.Add(a, uint32(i))) = 58
	C = 2
	goto i
oG:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	goto r
oF:
	*(*int32)(unsafe.Add(a, uint32(i))) = 104
	goto r
oD:
	dR = kf + 1
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(dR)))))
	if zM != bC {
		goto oz
	}
	tt = dR
	goto oE
oA:
	*(*int32)(unsafe.Add(a, uint32(i))) = 118
	C = dR
	goto i
ox:
	if gW != 95 {
		ar = kh
		bG = gW
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 183
	goto oy
ov:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = ki
	goto i
cs:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	C = tB
	goto i
ol:
	tB = 1
	goto cs
oZ:
	if km != 0 {
		aW = dS
		goto R
	}
	tB = dS
	goto cs
aF:
	goto oZ
ct:
	kl = tA + 1
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(kl)))))
	if oG != 0 {
		oE = oG
		ap = kl
		aU = kk
		goto om
	}
	dS = kl
	km = kk
	goto aF
on:
	tA = ap
	kk = aU + 1
	goto ct
cp:
	if gZ != 58 {
		dS = ap
		km = aU
		goto aF
	}
	tz = ap + 1
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(tz)))))
	if zV != 58 {
		dS = ap
		km = aU
		goto aF
	}
	tA = tz
	kk = aU
	goto ct
oq:
	oF = 1
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[31]))))
	if zU&oF == 0 {
		g0 = g0 + oF
		kj = ty
		goto oo
	}
	goto or
oj:
	aq = T + 1
	goto E
cu:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(i))) = z6
	goto co
ok:
	oK = oJ
o0:
	cO = oK & 255
	C8 = int64(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[41]))))
	if T != C8 {
		goto ah
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(cO<<1)+uint32(_consts[42]))))
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[43]))))
	if oI&223 != z1 {
		goto ah
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[44]))))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if z2 != z3&223 {
		goto ah
	}
	if T < 3 {
		goto cu
	}
	tD = T - 2
	g3 = u + 2
	g4 = g2 + 23764818
o1:
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if z4 != z5&223 {
		goto ah
	}
	oL = 1
	tE = tD - 1
	if tE != 0 {
		tD = tE
		g3 = g3 + oL
		g4 = g4 + oL
		goto o1
	}
	goto cu
ah:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[45]))))
	if oM != 0 {
		oK = oM
		goto o0
	}
	goto co
cv:
	C = tI + tH
	goto i
of:
	tG = 1
	if dT&tG == 0 {
		tH = dT
		tI = tG
		goto cv
	}
	goto og
o2:
	tH = kn
	tI = base.I64_extend_i32_u(base.B2i32(g7 != 0))
	goto cv
cn:
	goto o2
cw:
	if (bF|32)&255 != 101 {
		ar = aV
		bG = bF
		goto V
	}
	oX = u + oV
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(oX+1))))
	if uint32((oY-58)&255) <= 245 {
		goto o3
	}
o4:
	if oW == 156 {
		goto o5
	}
o6:
	hf = base.I32_wrap_i64(aV) + u + 2
	kr = aV + 2
o7:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	if uint32((hg-58)&255) <= 245 {
		goto o8
	}
o9:
	hf = hf + 1
	kr = kr + 1
	goto o7
cx:
	bE = oS
	kp = dU
	hb = 154
	hc = bD
	g9 = bE
	ko = kp
	ha = hb
	oT = hc
cy:
	if g9 == 0 {
		goto pa
	}
	hd = base.I32_wrap_i64(ko)
	tL = ko
pb:
	oU = hd + 1
	kq = tL + 1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+(u+1)))))
	if 245 < uint32((he-58)&255) {
		hd = oU
		tL = kq
		goto pb
	}
	if he&255 != 95 {
		oV = oU
		aV = kq
		bF = he
		oW = oT
		goto cw
	}
	bE = 0
	kp = kq
	hb = 183
	g9 = bE
	ko = kp
	ha = hb
	goto cy
pc:
	oS = 1
	goto cx
ob:
	oP = cQ & 255
	if oP == 95 {
		oQ = 183
		*(*int32)(unsafe.Add(a, uint32(i))) = oQ
		oR = oQ
		goto oc
	}
	if oP != 46 {
		oV = cP
		aV = dU
		bF = cQ
		oW = bD
		goto cw
	}
	if bD != 156 {
		goto pc
	}
	oS = 0
	goto cx
pa:
	*(*int32)(unsafe.Add(a, uint32(i))) = ha
	bE = 1
	hc = ha
	g9 = bE
	oT = hc
	goto cy
o3:
	switch oY - 43 {
	case 0, 2:
	default:
		ar = aV
		bG = bF
		goto V
	}
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(oX+2))))
	if uint32((Ae-58)&255) < 246 {
		ar = aV
		bG = bF
		goto V
	}
	goto o4
o5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	goto o6
o8:
	if hg&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 183
		goto o9
	}
	ar = kr
	bG = hg
	goto V
kU:
	hk = hi
	cR = 1
pd:
	v = os + hk
	j = n + 76
	dV = 0
	b6 = 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[37]))))
	switch Ai {
	case 0:
		goto pe
	case 1:
		goto pf
	case 2, 27:
		at = b6
		goto F
	case 3:
		goto cz
	case 4, 5:
		goto pg
	case 6:
		goto ph
	case 7:
		goto pi
	case 8:
		goto pj
	case 9:
		goto pk
	case 10:
		goto pl
	case 11:
		goto pm
	case 12:
		goto pn
	case 13:
		goto po
	case 14:
		goto pp
	case 15:
		goto pq
	case 16:
		goto pr
	case 17:
		goto ps
	case 18:
		goto pt
	case 19:
		goto pu
	case 20:
		goto pv
	case 21:
		goto pw
	case 22:
		goto px
	case 23:
		goto py
	case 24:
		goto pz
	case 25:
		goto pA
	case 26:
		goto pB
	default:
	case 29:
		goto pC
	case 30:
		goto pD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
s:
	aZ = 1
W:
	D = aZ
j:
	hK = hk + base.I32_wrap_i64(D)
	hL = *(*int32)(unsafe.Add(a, uint32(n)+76))
	switch hL - 22 {
	case 0:
		goto pE
	case 1:
		goto pF
	default:
	}
	if hL != 186 {
		hM = hL
		cX = cR
		goto aG
	}
	pD = 186
	pE = hK
	goto bB
pG:
	cY = hM
	pw = hK
	goto kV
X:
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(bL&255)+uint32(_consts[31]))))
	if AY&70 == 0 {
		aZ = au
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	hJ = base.I32_wrap_i64(au) + v + 1
	uc = au
pH:
	ud = uc + 1
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(AZ)+uint32(_consts[31]))))
	if A0&70 != 0 {
		hJ = hJ + 1
		uc = ud
		goto pH
	}
	aZ = ud
	goto W
aH:
	cV = 0
	d0 = dV
	cW = o7
	bI = o6
pI:
	if uint32((cW-58)&255) <= 245 {
		goto pJ
	}
	pn = bI
pK:
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+(v+1)))))
	cV = cV + 1
	d0 = d0 + 1
	cW = AW
	bI = pn
	goto pI
F:
	hA = v + base.I32_wrap_i64(at)
	t9 = at - 1
pL:
	ua = t9 + 1
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(AU)+uint32(_consts[31]))))
	if AV&70 != 0 {
		hA = hA + 1
		t9 = ua
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	D = ua
	goto j
cA:
	*(*int32)(unsafe.Add(a, uint32(j))) = 110
	goto s
pC:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = 0
	goto j
pD:
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if AS != 187 {
		at = b6
		goto F
	}
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if AT != 191 {
		at = b6
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 184
	D = 3
	goto j
pe:
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if AQ != 39 {
		at = b6
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 155
	pj = v + 1
	t5 = 1
pM:
	dZ = t5 + 1
	hx = pj + 1
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(pk)+uint32(_consts[31]))))
	if AR&8 != 0 {
		pj = hx
		t5 = dZ
		goto pM
	}
	if pk == 39 {
		goto pN
	}
pO:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	hy = hx
	kB = dZ
pP:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if hz == 0 {
		goto cB
	}
	if hz == 39 {
		goto cB
	}
	hy = hy + 1
	kB = kB + 1
	goto pP
pf:
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(AF)+uint32(_consts[37]))))
	if 2 < uint32(AG) {
		at = b6
		goto F
	}
	ht = v + 2
	t2 = 1
pQ:
	U = t2 + 1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+uint32(_consts[37]))))
	if uint32(AH) < 3 {
		ht = ht + 1
		t2 = U
		goto pQ
	}
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+uint32(_consts[31]))))
	if AI&70 != 0 {
		goto pR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(U)-1))))
	C9 = int64(*(*uint8)(unsafe.Add(a, uint32(AJ)+uint32(_consts[38]))))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Da = int64(*(*uint8)(unsafe.Add(a, uint32(pe)+uint32(_consts[38]))))
	Db = base.I64_rem_s(U^(C9*3^Da<<2), int64(127))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Db))+uint32(_consts[39]))))
	if pf != 0 {
		goto pS
	}
cC:
	D = U
	goto j
pg:
	*(*int32)(unsafe.Add(a, uint32(j))) = 157
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if o9 == 0 {
		goto pT
	}
	pa = o9
	as = 1
	aX = dV
pU:
	hr = pa & 255
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[31]))))
	if AC&70 != 0 {
		goto pV
	}
	if hr != 40 {
		goto cD
	}
	if aX <= 0 {
		goto cD
	}
	hs = v + base.I32_wrap_i64(as) + 1
	kx = as + 1
pW:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if cT == 0 {
		goto pX
	}
	tY = kx + 1
	if cT != 41 {
		goto pY
	}
pZ:
	if cT == 41 {
		aZ = tY
		goto W
	}
pX:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = kx
	goto j
ph:
	*(*int32)(unsafe.Add(a, uint32(j))) = 157
	hq = v + 1
	tW = dV
p0:
	tX = tW + 1
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if 246 <= uint32((AB-58)&255) {
		hq = hq + 1
		tW = tX
		goto p0
	}
	aZ = tX
	goto W
p1:
	hp = v + 1
	kw = 1
p2:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if o8 == 0 {
		goto p3
	}
	tV = kw + 1
	if o8 != 93 {
		hp = hp + 1
		kw = tV
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	D = tV
	goto j
cz:
	o6 = 156
	*(*int32)(unsafe.Add(a, uint32(j))) = o6
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if o7 != 48 {
		goto aH
	}
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Ax|32 != 120 {
		goto aH
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(Ay)+uint32(_consts[31]))))
	if Az&8 == 0 {
		goto aH
	}
	hn = v + 3
	kv = 3
p4:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[31]))))
	if AA&8 == 0 {
		goto p5
	}
p6:
	hn = hn + 1
	kv = kv + 1
	goto p4
pB:
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if 245 < uint32((Aw-58)&255) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 142
	goto s
p7:
	if bH == 39 {
		goto p8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	D = dX
	goto j
cE:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = tU
	goto j
p9:
	kt = 1
	o4 = oZ
qa:
	if bH == o4&255 {
		goto qb
	}
	tT = kt
qc:
	ku = tT + 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(ku)))))
	if o5 != 0 {
		kt = ku
		o4 = o5
		goto qa
	}
	tU = ku
	goto cE
pA:
	*(*int32)(unsafe.Add(a, uint32(j))) = 115
	goto s
pz:
	*(*int32)(unsafe.Add(a, uint32(j))) = 103
	goto s
py:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	goto s
pl:
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Au != 124 {
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 112
	D = 2
	goto j
pq:
	At = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if At != 61 {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 53
	D = 2
	goto j
po:
	As = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch As - 61 {
	case 0:
		goto qf
	case 1:
		goto qg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 55
	goto s
pn:
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch Ar - 60 {
	case 0:
		goto qh
	case 1:
		goto qi
	case 2:
		goto qj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 57
	goto s
pp:
	*(*int32)(unsafe.Add(a, uint32(j))) = 54
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Aq == 61 {
		goto qk
	}
	tS = 1
ql:
	D = tS
	goto j
px:
	*(*int32)(unsafe.Add(a, uint32(j))) = 111
	goto s
pr:
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Ao != 42 {
		goto cA
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if o1 == 0 {
		goto cA
	}
	cS = v + 3
	dW = 3
	o2 = o1
qm:
	if o2&255 == 42 {
		goto qn
	}
qo:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if o3 == 0 {
		tR = dW
		goto cF
	}
	cS = cS + 1
	dW = dW + 1
	o2 = o3
	goto qm
pw:
	*(*int32)(unsafe.Add(a, uint32(j))) = 109
	goto s
pv:
	*(*int32)(unsafe.Add(a, uint32(j))) = 107
	goto s
pu:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto s
pt:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23
	goto s
ps:
	*(*int32)(unsafe.Add(a, uint32(j))) = 22
	goto s
pm:
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch Al - 45 {
	case 0:
		goto qp
	default:
	case 17:
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 108
	goto s
pi:
	hl = v + 1
	tO = dV
qr:
	tP = tO + 1
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	o0 = 1
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(Aj)+uint32(_consts[31]))))
	if Ak&o0 != 0 {
		hl = hl + o0
		tO = tP
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 184
	D = tP
	goto j
pj:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if oZ != 0 {
		goto p9
	}
	tU = 1
	goto cE
pk:
	if bH != 93 {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	D = 1
	goto j
qq:
	*(*int32)(unsafe.Add(a, uint32(j))) = 113
	An = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if An == 62 {
		goto qs
	}
	tQ = 2
qt:
	D = tQ
	goto j
qp:
	hm = v + 2
	ks = 2
qu:
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	switch Am {
	case 0, 10:
		goto qv
	default:
	}
	hm = hm + 1
	ks = ks + 1
	goto qu
qv:
	*(*int32)(unsafe.Add(a, uint32(j))) = 185
	D = ks
	goto j
qs:
	tQ = 3
	goto qt
cF:
	*(*int32)(unsafe.Add(a, uint32(j))) = 185
	D = tR
	goto j
qw:
	tR = dW + 1
	goto cF
qn:
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if Ap == 47 {
		goto qw
	}
	goto qo
qk:
	tS = 2
	goto ql
qh:
	*(*int32)(unsafe.Add(a, uint32(j))) = 105
	D = 2
	goto j
qj:
	*(*int32)(unsafe.Add(a, uint32(j))) = 53
	D = 2
	goto j
qi:
	*(*int32)(unsafe.Add(a, uint32(j))) = 56
	D = 2
	goto j
qg:
	*(*int32)(unsafe.Add(a, uint32(j))) = 106
	D = 2
	goto j
qf:
	*(*int32)(unsafe.Add(a, uint32(j))) = 58
	D = 2
	goto j
qe:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	goto s
qd:
	*(*int32)(unsafe.Add(a, uint32(j))) = 104
	goto s
qb:
	dX = kt + 1
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(dX)))))
	if Av != bH {
		goto p7
	}
	tT = dX
	goto qc
p8:
	*(*int32)(unsafe.Add(a, uint32(j))) = 118
	D = dX
	goto j
p5:
	if ho != 95 {
		au = kv
		bL = ho
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 183
	goto p6
p3:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = kw
	goto j
cG:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	D = t1
	goto j
pT:
	t1 = 1
	goto cG
qx:
	if kA != 0 {
		aZ = dY
		goto W
	}
	t1 = dY
	goto cG
aI:
	goto qx
cH:
	kz = t0 + 1
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(kz)))))
	if pc != 0 {
		pa = pc
		as = kz
		aX = ky
		goto pU
	}
	dY = kz
	kA = ky
	goto aI
pV:
	t0 = as
	ky = aX + 1
	goto cH
cD:
	if hr != 58 {
		dY = as
		kA = aX
		goto aI
	}
	tZ = as + 1
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(tZ)))))
	if AE != 58 {
		dY = as
		kA = aX
		goto aI
	}
	t0 = tZ
	ky = aX
	goto cH
pY:
	pb = 1
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[31]))))
	if AD&pb == 0 {
		hs = hs + pb
		kx = tY
		goto pW
	}
	goto pZ
pR:
	at = U + 1
	goto F
cI:
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(j))) = AP
	goto cC
pS:
	pg = pf
qy:
	cU = pg & 255
	Dc = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[41]))))
	if U != Dc {
		goto ai
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(cU<<1)+uint32(_consts[42]))))
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[43]))))
	if pe&223 != AK {
		goto ai
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[44]))))
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if AL != AM&223 {
		goto ai
	}
	if U < 3 {
		goto cI
	}
	t3 = U - 2
	hv = v + 2
	hw = hu + 23764818
qz:
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if AN != AO&223 {
		goto ai
	}
	ph = 1
	t4 = t3 - 1
	if t4 != 0 {
		t3 = t4
		hv = hv + ph
		hw = hw + ph
		goto qz
	}
	goto cI
ai:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[45]))))
	if pi != 0 {
		pg = pi
		goto qy
	}
	goto cC
cJ:
	D = t8 + t7
	goto j
pN:
	t6 = 1
	if dZ&t6 == 0 {
		t7 = dZ
		t8 = t6
		goto cJ
	}
	goto pO
qA:
	t7 = kB
	t8 = base.I64_extend_i32_u(base.B2i32(hz != 0))
	goto cJ
cB:
	goto qA
cK:
	if (bK|32)&255 != 101 {
		au = aY
		bL = bK
		goto X
	}
	pt = v + pr
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(pt+1))))
	if uint32((pu-58)&255) <= 245 {
		goto qB
	}
qC:
	if ps == 156 {
		goto qD
	}
qE:
	hH = base.I32_wrap_i64(aY) + v + 2
	kF = aY + 2
qF:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	if uint32((hI-58)&255) <= 245 {
		goto qG
	}
qH:
	hH = hH + 1
	kF = kF + 1
	goto qF
cL:
	bJ = po
	kD = d0
	hD = 154
	hE = bI
	hB = bJ
	kC = kD
	hC = hD
	pp = hE
cM:
	if hB == 0 {
		goto qI
	}
	hF = base.I32_wrap_i64(kC)
	ub = kC
qJ:
	pq = hF + 1
	kE = ub + 1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF+(v+1)))))
	if 245 < uint32((hG-58)&255) {
		hF = pq
		ub = kE
		goto qJ
	}
	if hG&255 != 95 {
		pr = pq
		aY = kE
		bK = hG
		ps = pp
		goto cK
	}
	bJ = 0
	kD = kE
	hD = 183
	hB = bJ
	kC = kD
	hC = hD
	goto cM
qK:
	po = 1
	goto cL
pJ:
	pl = cW & 255
	if pl == 95 {
		pm = 183
		*(*int32)(unsafe.Add(a, uint32(j))) = pm
		pn = pm
		goto pK
	}
	if pl != 46 {
		pr = cV
		aY = d0
		bK = cW
		ps = bI
		goto cK
	}
	if bI != 156 {
		goto qK
	}
	po = 0
	goto cL
qI:
	*(*int32)(unsafe.Add(a, uint32(j))) = hC
	bJ = 1
	hE = hC
	hB = bJ
	pp = hE
	goto cM
qB:
	switch pu - 43 {
	case 0, 2:
	default:
		au = aY
		bL = bK
		goto X
	}
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(pt+2))))
	if uint32((AX-58)&255) < 246 {
		au = aY
		bL = bK
		goto X
	}
	goto qC
qD:
	*(*int32)(unsafe.Add(a, uint32(j))) = 154
	goto qE
qG:
	if hI&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 183
		goto qH
	}
	au = kF
	bL = hI
	goto X
aG:
	if 0 < cX {
		hk = hK
		cR = cX
		goto pd
	}
	goto pG
pF:
	pv = 22
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = pv
	hM = pv
	cX = cR - 1
	goto aG
pE:
	hM = 22
	cX = cR + 1
	goto aG
aT:
	switch aB - 23 {
	case 0:
		goto ab
	case 1:
		I = J
		goto H
	case 2:
		goto qL
	default:
	}
	if aB != 186 {
		I = J
		goto H
	}
	goto ab
qM:
	bO = cZ + J
	h1 = 19
	h2 = J
	goto ap
qN:
	m.G0 = K + 16
	goto qM
am:
	goto qN
ee:
	hQ = hO
	c0 = 1
qO:
	De = Fn20105(m, hQ+pz, K+12)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	switch hR - 22 {
	case 0:
		goto qP
	case 1:
		goto qQ
	default:
	}
	if hR != 186 {
		hS = hR
		c1 = c0
		goto aJ
	}
	goto am
qR:
	pC = pB
	hT = hS
	goto ef
aJ:
	pB = hQ + base.I32_wrap_i64(De)
	if 0 < c1 {
		hQ = pB
		c0 = c1
		goto qO
	}
	goto qR
qQ:
	pA = 22
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = pA
	hS = pA
	c1 = c0 - 1
	goto aJ
qP:
	hS = 22
	c1 = c0 + 1
	goto aJ
qL:
	bO = 0
	h1 = aB
	h2 = J
	goto ap
qS:
	bM = pD
	bN = c2 + pF
	goto bA
qT:
	m.G0 = L + 16
	goto qS
aw:
	goto qT
i3:
	hX = hV
	c3 = 1
qU:
	Dg = Fn20105(m, hX+pH, L+12)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	switch hY - 22 {
	case 0:
		goto qV
	case 1:
		goto qW
	default:
	}
	if hY != 186 {
		hZ = hY
		c4 = c3
		goto aK
	}
	goto aw
qX:
	pK = pJ
	h0 = hZ
	goto i4
aK:
	pJ = hX + base.I32_wrap_i64(Dg)
	if 0 < c4 {
		hX = pJ
		c3 = c4
		goto qU
	}
	goto qX
qW:
	pI = 22
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = pI
	hZ = pI
	c4 = c3 - 1
	goto aK
qV:
	hZ = 22
	c4 = c3 + 1
	goto aK
i0:
	if aA < 0 {
		I = bN
		goto H
	}
	if bM != 19 {
		I = bN
		goto H
	}
	goto aq
gj:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
	Fn20938(m, l0, 8570261, n+16)
	a = m.M
	A5 = m.ExcPending
	if A5 != 0 {
		goto u
	}
	goto t
Y:
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(bT&255)+uint32(_consts[31]))))
	if BN&70 == 0 {
		a2 = ax
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	it = base.I32_wrap_i64(ax) + b + 1
	uC = ax
qY:
	uD = uC + 1
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(BO)+uint32(_consts[31]))))
	if BP&70 != 0 {
		it = it + 1
		uC = uD
		goto qY
	}
	a2 = uD
	goto K
aL:
	c8 = 0
	d6 = d1
	c9 = pU
	bQ = pT
qZ:
	if uint32((c9-58)&255) <= 245 {
		goto q0
	}
	qa = bQ
q1:
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(c8+(b+1)))))
	c8 = c8 + 1
	d6 = d6 + 1
	c9 = BL
	bQ = qa
	goto qZ
y:
	ik = b + base.I32_wrap_i64(aw)
	uz = aw - 1
q2:
	uA = uz + 1
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(BJ)+uint32(_consts[31]))))
	if BK&70 != 0 {
		ik = ik + 1
		uz = uA
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	E = uA
	goto d
cN:
	*(*int32)(unsafe.Add(a, uint32(k))) = 110
	goto m
fP:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = 0
	goto d
fQ:
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if BH != 187 {
		aw = b7
		goto y
	}
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if BI != 191 {
		aw = b7
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 184
	E = 3
	goto d
fr:
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if BF != 39 {
		aw = b7
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 155
	p6 = b + 1
	uv = 1
q3:
	d5 = uv + 1
	ih = p6 + 1
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(p7)+uint32(_consts[31]))))
	if BG&8 != 0 {
		p6 = ih
		uv = d5
		goto q3
	}
	if p7 == 39 {
		goto q4
	}
q5:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	ii = ih
	kP = d5
q6:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	if ij == 0 {
		goto cO
	}
	if ij == 39 {
		goto cO
	}
	ii = ii + 1
	kP = kP + 1
	goto q6
fs:
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(Bu)+uint32(_consts[37]))))
	if 2 < uint32(Bv) {
		aw = b7
		goto y
	}
	ic = b + 2
	us = 1
q7:
	V = us + 1
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+uint32(_consts[37]))))
	if uint32(Bw) < 3 {
		ic = ic + 1
		us = V
		goto q7
	}
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+uint32(_consts[31]))))
	if Bx&70 != 0 {
		goto q8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	By = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(V)-1))))
	Dh = int64(*(*uint8)(unsafe.Add(a, uint32(By)+uint32(_consts[38]))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Di = int64(*(*uint8)(unsafe.Add(a, uint32(p1)+uint32(_consts[38]))))
	Dj = base.I64_rem_s(V^(Dh*3^Di<<2), int64(127))
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Dj))+uint32(_consts[39]))))
	if p2 != 0 {
		goto q9
	}
cP:
	E = V
	goto d
ft:
	*(*int32)(unsafe.Add(a, uint32(k))) = 157
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pW == 0 {
		goto ra
	}
	pX = pW
	av = 1
	a0 = d1
rb:
	ia = pX & 255
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[31]))))
	if Br&70 != 0 {
		goto rc
	}
	if ia != 40 {
		goto cQ
	}
	if a0 <= 0 {
		goto cQ
	}
	ib = b + base.I32_wrap_i64(av) + 1
	kL = av + 1
rd:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if c6 == 0 {
		goto re
	}
	uo = kL + 1
	if c6 != 41 {
		goto rf
	}
rg:
	if c6 == 41 {
		a2 = uo
		goto K
	}
re:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = kL
	goto d
fu:
	*(*int32)(unsafe.Add(a, uint32(k))) = 157
	h9 = b + 1
	um = d1
rh:
	un = um + 1
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	if 246 <= uint32((Bq-58)&255) {
		h9 = h9 + 1
		um = un
		goto rh
	}
	a2 = un
	goto K
ri:
	h8 = b + 1
	kK = 1
rj:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if pV == 0 {
		goto rk
	}
	ul = kK + 1
	if pV != 93 {
		h8 = h8 + 1
		kK = ul
		goto rj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	E = ul
	goto d
a7:
	pT = 156
	*(*int32)(unsafe.Add(a, uint32(k))) = pT
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if pU != 48 {
		goto aL
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bm|32 != 120 {
		goto aL
	}
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(Bn)+uint32(_consts[31]))))
	if Bo&8 == 0 {
		goto aL
	}
	h6 = b + 3
	kJ = 3
rl:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+uint32(_consts[31]))))
	if Bp&8 == 0 {
		goto rm
	}
rn:
	h6 = h6 + 1
	kJ = kJ + 1
	goto rl
fO:
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 245 < uint32((Bl-58)&255) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 142
	goto m
ro:
	if bP == 39 {
		goto rp
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	E = d3
	goto d
cR:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = uk
	goto d
rq:
	kH = 1
	pR = pM
rr:
	if bP == pR&255 {
		goto rs
	}
	uj = kH
rt:
	kI = uj + 1
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(kI)))))
	if pS != 0 {
		kH = kI
		pR = pS
		goto rr
	}
	uk = kI
	goto cR
fN:
	*(*int32)(unsafe.Add(a, uint32(k))) = 115
	goto m
fM:
	*(*int32)(unsafe.Add(a, uint32(k))) = 103
	goto m
fL:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25
	goto m
fy:
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bj != 124 {
		goto ru
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 112
	E = 2
	goto d
fD:
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bi != 61 {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 53
	E = 2
	goto d
fB:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Bh - 61 {
	case 0:
		goto rw
	case 1:
		goto rx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 55
	goto m
fA:
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Bg - 60 {
	case 0:
		goto ry
	case 1:
		goto rz
	case 2:
		goto rA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 57
	goto m
fC:
	*(*int32)(unsafe.Add(a, uint32(k))) = 54
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bf == 61 {
		goto rB
	}
	ui = 1
rC:
	E = ui
	goto d
fK:
	*(*int32)(unsafe.Add(a, uint32(k))) = 111
	goto m
fE:
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Bd != 42 {
		goto cN
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if pO == 0 {
		goto cN
	}
	c5 = b + 3
	d2 = 3
	pP = pO
rD:
	if pP&255 == 42 {
		goto rE
	}
rF:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if pQ == 0 {
		uh = d2
		goto cS
	}
	c5 = c5 + 1
	d2 = d2 + 1
	pP = pQ
	goto rD
fJ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 109
	goto m
fI:
	*(*int32)(unsafe.Add(a, uint32(k))) = 107
	goto m
fH:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto m
fG:
	*(*int32)(unsafe.Add(a, uint32(k))) = 23
	goto m
fF:
	*(*int32)(unsafe.Add(a, uint32(k))) = 22
	goto m
fz:
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Ba - 45 {
	case 0:
		goto rG
	default:
	case 17:
		goto rH
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 108
	goto m
fv:
	h4 = b + 1
	ue = d1
rI:
	uf = ue + 1
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	pN = 1
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(A8)+uint32(_consts[31]))))
	if A9&pN != 0 {
		h4 = h4 + pN
		ue = uf
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 184
	E = uf
	goto d
fw:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pM != 0 {
		goto rq
	}
	uk = 1
	goto cR
fx:
	if bP != 93 {
		goto ri
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	E = 1
	goto d
rH:
	*(*int32)(unsafe.Add(a, uint32(k))) = 113
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Bc == 62 {
		goto rJ
	}
	ug = 2
rK:
	E = ug
	goto d
rG:
	h5 = b + 2
	kG = 2
rL:
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	switch Bb {
	case 0, 10:
		goto rM
	default:
	}
	h5 = h5 + 1
	kG = kG + 1
	goto rL
rM:
	*(*int32)(unsafe.Add(a, uint32(k))) = 185
	E = kG
	goto d
rJ:
	ug = 3
	goto rK
cS:
	*(*int32)(unsafe.Add(a, uint32(k))) = 185
	E = uh
	goto d
rN:
	uh = d2 + 1
	goto cS
rE:
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if Be == 47 {
		goto rN
	}
	goto rF
rB:
	ui = 2
	goto rC
ry:
	*(*int32)(unsafe.Add(a, uint32(k))) = 105
	E = 2
	goto d
rA:
	*(*int32)(unsafe.Add(a, uint32(k))) = 53
	E = 2
	goto d
rz:
	*(*int32)(unsafe.Add(a, uint32(k))) = 56
	E = 2
	goto d
rx:
	*(*int32)(unsafe.Add(a, uint32(k))) = 106
	E = 2
	goto d
rw:
	*(*int32)(unsafe.Add(a, uint32(k))) = 58
	E = 2
	goto d
rv:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	goto m
ru:
	*(*int32)(unsafe.Add(a, uint32(k))) = 104
	goto m
rs:
	d3 = kH + 1
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(d3)))))
	if Bk != bP {
		goto ro
	}
	uj = d3
	goto rt
rp:
	*(*int32)(unsafe.Add(a, uint32(k))) = 118
	E = d3
	goto d
rm:
	if h7 != 95 {
		ax = kJ
		bT = h7
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 183
	goto rn
rk:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = kK
	goto d
cT:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	E = ur
	goto d
ra:
	ur = 1
	goto cT
rO:
	if kO != 0 {
		a2 = d4
		goto K
	}
	ur = d4
	goto cT
aM:
	goto rO
cU:
	kN = uq + 1
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(kN)))))
	if pZ != 0 {
		pX = pZ
		av = kN
		a0 = kM
		goto rb
	}
	d4 = kN
	kO = kM
	goto aM
rc:
	uq = av
	kM = a0 + 1
	goto cU
cQ:
	if ia != 58 {
		d4 = av
		kO = a0
		goto aM
	}
	up = av + 1
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(up)))))
	if Bt != 58 {
		d4 = av
		kO = a0
		goto aM
	}
	uq = up
	kM = a0
	goto cU
rf:
	pY = 1
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[31]))))
	if Bs&pY == 0 {
		ib = ib + pY
		kL = uo
		goto rd
	}
	goto rg
q8:
	aw = V + 1
	goto y
cV:
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(k))) = BE
	goto cP
q9:
	p3 = p2
rP:
	c7 = p3 & 255
	Dk = int64(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[41]))))
	if V != Dk {
		goto aj
	}
	id = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[42]))))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[43]))))
	if p1&223 != Bz {
		goto aj
	}
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[44]))))
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if BA != BB&223 {
		goto aj
	}
	if V < 3 {
		goto cV
	}
	ut = V - 2
	ie = b + 2
	ig = id + 23764818
rQ:
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if BC != BD&223 {
		goto aj
	}
	p4 = 1
	uu = ut - 1
	if uu != 0 {
		ut = uu
		ie = ie + p4
		ig = ig + p4
		goto rQ
	}
	goto cV
aj:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[45]))))
	if p5 != 0 {
		p3 = p5
		goto rP
	}
	goto cP
cW:
	E = uy + ux
	goto d
q4:
	uw = 1
	if d5&uw == 0 {
		ux = d5
		uy = uw
		goto cW
	}
	goto q5
rR:
	ux = kP
	uy = base.I64_extend_i32_u(base.B2i32(ij != 0))
	goto cW
cO:
	goto rR
cX:
	if (bS|32)&255 != 101 {
		ax = a1
		bT = bS
		goto Y
	}
	qg = b + qe
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(qg+1))))
	if uint32((qh-58)&255) <= 245 {
		goto rS
	}
rT:
	if qf == 156 {
		goto rU
	}
rV:
	ir = base.I32_wrap_i64(a1) + b + 2
	kT = a1 + 2
rW:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if uint32((is-58)&255) <= 245 {
		goto rX
	}
rY:
	ir = ir + 1
	kT = kT + 1
	goto rW
cY:
	bR = qb
	kR = d6
	in = 154
	io = bQ
	il = bR
	kQ = kR
	im = in
	qc = io
cZ:
	if il == 0 {
		goto rZ
	}
	ip = base.I32_wrap_i64(kQ)
	uB = kQ
r0:
	qd = ip + 1
	kS = uB + 1
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip+(b+1)))))
	if 245 < uint32((iq-58)&255) {
		ip = qd
		uB = kS
		goto r0
	}
	if iq&255 != 95 {
		qe = qd
		a1 = kS
		bS = iq
		qf = qc
		goto cX
	}
	bR = 0
	kR = kS
	in = 183
	il = bR
	kQ = kR
	im = in
	goto cZ
r1:
	qb = 1
	goto cY
q0:
	p8 = c9 & 255
	if p8 == 95 {
		p9 = 183
		*(*int32)(unsafe.Add(a, uint32(k))) = p9
		qa = p9
		goto q1
	}
	if p8 != 46 {
		qe = c8
		a1 = d6
		bS = c9
		qf = bQ
		goto cX
	}
	if bQ != 156 {
		goto r1
	}
	qb = 0
	goto cY
rZ:
	*(*int32)(unsafe.Add(a, uint32(k))) = im
	bR = 1
	io = im
	il = bR
	qc = io
	goto cZ
rS:
	switch qh - 43 {
	case 0, 2:
	default:
		ax = a1
		bT = bS
		goto Y
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(qg+2))))
	if uint32((BM-58)&255) < 246 {
		ax = a1
		bT = bS
		goto Y
	}
	goto rT
rU:
	*(*int32)(unsafe.Add(a, uint32(k))) = 154
	goto rV
rX:
	if is&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(k))) = 183
		goto rY
	}
	ax = kT
	bT = is
	goto Y
Z:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(bY&255)+uint32(_consts[31]))))
	if Cv&70 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	iR = base.I32_wrap_i64(b9) + b + 1
r2:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(Cw)+uint32(_consts[31]))))
	if Cx&70 != 0 {
		iR = iR + 1
		goto r2
	}
	goto a
aN:
	dd = 0
	d8 = uE
	de = qq
	bV = qp
r3:
	if uint32((de-58)&255) <= 245 {
		goto r4
	}
	qH = bV
r5:
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(dd+(b+1)))))
	dd = dd + 1
	d8 = d8 + 1
	de = Ct
	bV = qH
	goto r3
z:
	iI = b + base.I32_wrap_i64(a4)
r6:
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(Cr)+uint32(_consts[31]))))
	if Cs&70 != 0 {
		iI = iI + 1
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(l))) = 110
	goto a
gf:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
gg:
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Cp != 187 {
		a4 = b8
		goto z
	}
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Cq != 191 {
		a4 = b8
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 184
	goto a
fR:
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Cn != 39 {
		a4 = b8
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 155
	qC = b + 1
	uO = 1
r7:
	uP = uO + 1
	iG = qC + 1
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+uint32(_consts[31]))))
	if Co&8 != 0 {
		qC = iG
		uO = uP
		goto r7
	}
	if qD == 39 {
		goto r8
	}
r9:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	iH = iG
sa:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if qE == 0 {
		goto c1
	}
	if qE == 39 {
		goto c1
	}
	iH = iH + 1
	goto sa
fS:
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(Cc)+uint32(_consts[37]))))
	if 2 < uint32(Cd) {
		a4 = b8
		goto z
	}
	iC = b + 2
	uL = 1
sb:
	ay = uL + 1
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(qw)+uint32(_consts[37]))))
	if uint32(Ce) < 3 {
		iC = iC + 1
		uL = ay
		goto sb
	}
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(qw)+uint32(_consts[31]))))
	if Cf&70 != 0 {
		goto sc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(ay)-1))))
	Dl = int64(*(*uint8)(unsafe.Add(a, uint32(Cg)+uint32(_consts[38]))))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Dm = int64(*(*uint8)(unsafe.Add(a, uint32(qx)+uint32(_consts[38]))))
	Dn = base.I64_rem_s(ay^(Dl*3^Dm<<2), int64(127))
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Dn))+uint32(_consts[39]))))
	if qy != 0 {
		goto sd
	}
c2:
	goto a
fT:
	*(*int32)(unsafe.Add(a, uint32(l))) = 157
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if qs == 0 {
		goto c3
	}
	qt = qs
	d7 = 1
	a3 = uE
se:
	iA = qt & 255
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[31]))))
	if B9&70 != 0 {
		goto sf
	}
	if iA != 40 {
		goto c4
	}
	if a3 <= 0 {
		goto c4
	}
	iB = b + base.I32_wrap_i64(d7) + 1
sg:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	if db == 0 {
		goto sh
	}
	if db != 41 {
		goto si
	}
sj:
	if db == 41 {
		goto a
	}
sh:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
fU:
	*(*int32)(unsafe.Add(a, uint32(l))) = 157
	iz = b + 1
sk:
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if 246 <= uint32((B8-58)&255) {
		iz = iz + 1
		goto sk
	}
	goto a
sl:
	iy = b + 1
sm:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if qr == 0 {
		goto sn
	}
	if qr != 93 {
		iy = iy + 1
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	goto a
a8:
	qp = 156
	*(*int32)(unsafe.Add(a, uint32(l))) = qp
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if qq != 48 {
		goto aN
	}
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B4|32 != 120 {
		goto aN
	}
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(B5)+uint32(_consts[31]))))
	if B6&8 == 0 {
		goto aN
	}
	iw = b + 3
	kV = 3
so:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+uint32(_consts[31]))))
	if B7&8 == 0 {
		goto sp
	}
sq:
	iw = iw + 1
	kV = kV + 1
	goto so
ge:
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 245 < uint32((B3-58)&255) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 142
	goto a
sr:
	if bU == 39 {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	goto a
c5:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
st:
	kU = 1
	qn = qi
su:
	if bU == qn&255 {
		goto sv
	}
	uG = kU
sw:
	uH = uG + 1
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(uH)))))
	if qo != 0 {
		kU = uH
		qn = qo
		goto su
	}
	goto c5
gd:
	*(*int32)(unsafe.Add(a, uint32(l))) = 115
	goto a
gc:
	*(*int32)(unsafe.Add(a, uint32(l))) = 103
	goto a
gb:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25
	goto a
fY:
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B1 != 124 {
		goto sx
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 112
	goto a
f3:
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B0 != 61 {
		goto sy
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 53
	goto a
f1:
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch BZ - 61 {
	case 0:
		goto sz
	case 1:
		goto sA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 55
	goto a
f0:
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch BY - 60 {
	case 0:
		goto sB
	case 1:
		goto sC
	case 2:
		goto sD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 57
	goto a
f2:
	*(*int32)(unsafe.Add(a, uint32(l))) = 54
	goto a
ga:
	*(*int32)(unsafe.Add(a, uint32(l))) = 111
	goto a
f4:
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if BW != 42 {
		goto c0
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if qk == 0 {
		goto c0
	}
	da = b + 3
	ql = qk
sE:
	if ql&255 == 42 {
		goto sF
	}
sG:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if qm == 0 {
		goto c6
	}
	da = da + 1
	ql = qm
	goto sE
f9:
	*(*int32)(unsafe.Add(a, uint32(l))) = 109
	goto a
f8:
	*(*int32)(unsafe.Add(a, uint32(l))) = 107
	goto a
f7:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto a
f6:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23
	goto a
f5:
	*(*int32)(unsafe.Add(a, uint32(l))) = 22
	goto a
fZ:
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch BU - 45 {
	case 0:
		goto sH
	default:
	case 17:
		goto sI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 108
	goto a
fV:
	iu = b + 1
sJ:
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	qj = 1
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(BS)+uint32(_consts[31]))))
	if BT&qj != 0 {
		iu = iu + qj
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 184
	goto a
fW:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if qi != 0 {
		goto st
	}
	goto c5
fX:
	if bU != 93 {
		goto sl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	goto a
sI:
	*(*int32)(unsafe.Add(a, uint32(l))) = 113
	goto a
sH:
	iv = b + 2
sK:
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	switch BV {
	case 0, 10:
		goto sL
	default:
	}
	iv = iv + 1
	goto sK
sL:
	*(*int32)(unsafe.Add(a, uint32(l))) = 185
	goto a
c6:
	*(*int32)(unsafe.Add(a, uint32(l))) = 185
	goto a
sF:
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if BX == 47 {
		goto c6
	}
	goto sG
sB:
	*(*int32)(unsafe.Add(a, uint32(l))) = 105
	goto a
sD:
	*(*int32)(unsafe.Add(a, uint32(l))) = 53
	goto a
sC:
	*(*int32)(unsafe.Add(a, uint32(l))) = 56
	goto a
sA:
	*(*int32)(unsafe.Add(a, uint32(l))) = 106
	goto a
sz:
	*(*int32)(unsafe.Add(a, uint32(l))) = 58
	goto a
sy:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
sx:
	*(*int32)(unsafe.Add(a, uint32(l))) = 104
	goto a
sv:
	uF = kU + 1
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(uF)))))
	if B2 != bU {
		goto sr
	}
	uG = uF
	goto sw
ss:
	*(*int32)(unsafe.Add(a, uint32(l))) = 118
	goto a
sp:
	if ix != 95 {
		b9 = kV
		bY = ix
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 183
	goto sq
sn:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
c3:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto a
sM:
	if kX != 0 {
		goto a
	}
	goto c3
aO:
	goto sM
c7:
	uK = uJ + 1
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(uK)))))
	if qv != 0 {
		qt = qv
		d7 = uK
		a3 = kW
		goto se
	}
	kX = kW
	goto aO
sf:
	uJ = d7
	kW = a3 + 1
	goto c7
c4:
	if iA != 58 {
		kX = a3
		goto aO
	}
	uI = d7 + 1
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(uI)))))
	if Cb != 58 {
		kX = a3
		goto aO
	}
	uJ = uI
	kW = a3
	goto c7
si:
	qu = 1
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[31]))))
	if Ca&qu == 0 {
		iB = iB + qu
		goto sg
	}
	goto sj
sc:
	a4 = ay + 1
	goto z
c8:
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(l))) = Cm
	goto c2
sd:
	qz = qy
sN:
	dc = qz & 255
	Do = int64(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[41]))))
	if ay != Do {
		goto ak
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(dc<<1)+uint32(_consts[42]))))
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[43]))))
	if qx&223 != Ch {
		goto ak
	}
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[44]))))
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Ci != Cj&223 {
		goto ak
	}
	if ay < 3 {
		goto c8
	}
	uM = ay - 2
	iE = b + 2
	iF = iD + 23764818
sO:
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if Ck != Cl&223 {
		goto ak
	}
	qA = 1
	uN = uM - 1
	if uN != 0 {
		uM = uN
		iE = iE + qA
		iF = iF + qA
		goto sO
	}
	goto c8
ak:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[45]))))
	if qB != 0 {
		qz = qB
		goto sN
	}
	goto c2
c9:
	goto a
r8:
	if uP&1 == 0 {
		goto c9
	}
	goto r9
c1:
	goto c9
da:
	if (bX|32)&255 != 101 {
		b9 = a5
		bY = bX
		goto Z
	}
	qN = b + qL
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(qN+1))))
	if uint32((qO-58)&255) <= 245 {
		goto sP
	}
sQ:
	if qM == 156 {
		goto sR
	}
sS:
	iP = base.I32_wrap_i64(a5) + b + 2
	k1 = a5 + 2
sT:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	if uint32((iQ-58)&255) <= 245 {
		goto sU
	}
sV:
	iP = iP + 1
	k1 = k1 + 1
	goto sT
db:
	bW = qI
	kZ = d8
	iL = 154
	iM = bV
	iJ = bW
	kY = kZ
	iK = iL
	qJ = iM
dc:
	if iJ == 0 {
		goto sW
	}
	iN = base.I32_wrap_i64(kY)
	uQ = kY
sX:
	qK = iN + 1
	k0 = uQ + 1
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN+(b+1)))))
	if 245 < uint32((iO-58)&255) {
		iN = qK
		uQ = k0
		goto sX
	}
	if iO&255 != 95 {
		qL = qK
		a5 = k0
		bX = iO
		qM = qJ
		goto da
	}
	bW = 0
	kZ = k0
	iL = 183
	iJ = bW
	kY = kZ
	iK = iL
	goto dc
sY:
	qI = 1
	goto db
r4:
	qF = de & 255
	if qF == 95 {
		qG = 183
		*(*int32)(unsafe.Add(a, uint32(l))) = qG
		qH = qG
		goto r5
	}
	if qF != 46 {
		qL = dd
		a5 = d8
		bX = de
		qM = bV
		goto da
	}
	if bV != 156 {
		goto sY
	}
	qI = 0
	goto db
sW:
	*(*int32)(unsafe.Add(a, uint32(l))) = iK
	bW = 1
	iM = iK
	iJ = bW
	qJ = iM
	goto dc
sP:
	switch qO - 43 {
	case 0, 2:
	default:
		b9 = a5
		bY = bX
		goto Z
	}
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(qN+2))))
	if uint32((Cu-58)&255) < 246 {
		b9 = a5
		bY = bX
		goto Z
	}
	goto sQ
sR:
	*(*int32)(unsafe.Add(a, uint32(l))) = 154
	goto sS
sU:
	if iQ&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(l))) = 183
		goto sV
	}
	b9 = k1
	bY = iQ
	goto Z
gh:
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(eA-1))))
	qP = 9357320
	qQ = I - base.B2i32(Cz == 44)
	goto gi
}
func Fn21605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, b3, a0, B, g, b4, j, b5, b, b6, a1, r, C, am, a2, an int32
	var b7, a3, a4, a5, D, a6, a7, E, b8, b9, ca, cb, s, cc, cd, a8 int32
	var a9, ce, cf, cg, ch, ci, ba, bb, c, k, F, cj, ck, t, bc, bd int32
	var be, bf, cl, cm, G, h, l, bg, bh, cn, co, cp, f, u, bi, bj int32
	var ao, v, bk, n, H, ap, aq, ar, bl, cq, cr, cs, bm, as, at, I int32
	var bn, J, K, L, ct, cu, cv, bo, N, bp, bq, au, cw, br, o, O int32
	var av, aw, ax, bs, cx, cy, cz, bt, ay, az, P, bu, Q, R, S, cA int32
	var cB, cC, bv, T, cD, cE, cF, cG, cH, cI, bw, cJ, bx, cK, by, cL int32
	var aA, aB, cM, w, bz, cN, cO, x, y, i, d, cP, bA, bB, aC, z int32
	var bC, p, U, aD, aE, aF, bD, cQ, cR, cS, bE, aG, aH, V, bF, W int32
	var X, Y, cT, cU, cV, bG, Z, bH, aI, cW, bI, q, aa, aJ, aK, aL int32
	var bJ, cX, cY, cZ, bK, aM, aN, ab, bL, ac, ad, ae, c0, c1, c2, bM int32
	var af, c3, c4, c5, c6, bN, c7, bO, c8, c9, aO, aP, da, db, bP, dc int32
	var bQ, aQ, ag, bR, aR, dd, bS, bT, bU, ah, bV, bW, ai, de, df, dg int32
	var dh, bX, di, dj, dk, dl, aj, dm, bY, bZ, dn, aS, b0, ak, aT, do int32
	var dp, al, aU, dq, aV, dr, ds, dt, du, dv, aW, dw, e, aX, b1, aY int32
	var b2, dx, dy, A int32
	aZ = 0
	b3 = m.G0
	a0 = 16
	B = b3 - a0
	m.G0 = B
	g = B + 12
	b4 = m.G0
	j = b4 - a0
	m.G0 = j
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if b5&1 == aZ {
		goto C
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if b6&4194304 == 0 {
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(a1 != 32)&base.B2i32(a1 != 9) == 0 {
		goto D
	}
	s = l0 + 1560
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = 0
	a9 = Fn21604(m, l0, cc, cd, a8, a8, j+12)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cf != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	if a9 != 0 {
		e = a9
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	ba = ci
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = ba & -4194305
t:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if l2 == bb {
		goto d
	}
	c = l0 + 1560
	k = l2
	F = l1
H:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if cj&1 == 0 {
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if ck&128 == 0 {
		goto I
	}
	t = 0
J:
	bc = t + F
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if base.B2i32(bd != 32)&base.B2i32(bd != 9) != 0 {
		goto K
	}
	be = t + 1
	if k != be {
		t = be
		goto J
	}
	G = k
	h = k + F
	l = 0
u:
	bg = Fn28008(m, h, 10, l)
	a = m.M
	if bg == 0 {
		goto L
	}
	w = bg - h + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	bz = Fn22169(m, c, h, w)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if bz != 0 {
		e = bz
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cO + (G + w)
	x = w + h
	y = l - w
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if cP == 0 {
		goto M
	}
	if i == 0 {
		goto c
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dc - 10 {
	case 0, 3:
		goto c
	default:
	}
	if y == 0 {
		goto N
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(bQ != 32)&base.B2i32(bQ != 9) != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ag == 0 {
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ag+aQ-1))))
	if bR == 10 {
		goto O
	}
	bS = ag
	bT = bR
P:
	bU = bS - base.B2i32(bT&255 == 13)
	if bU == 0 {
		goto h
	}
	ah = bU
Q:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(aQ-1)))))
	if base.B2i32(bV != 32)&base.B2i32(bV != 9) != 0 {
		ai = ah
		goto R
	}
	bW = ah - 1
	if bW != 0 {
		ah = bW
		goto Q
	}
h:
	ai = 0
R:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ai) <= uint32(de) {
		goto S
	}
T:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = dh | 8388608
	aS = y
	b0 = x
U:
	if aS != 0 {
		k = aS
		F = b0
		goto H
	}
d:
	ak = 0
i:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if ak != 0 {
		al = aT
		goto j
	}
	if aT&1 != 0 {
		al = aT
		goto j
	}
	Fn21972(m, l0+1560)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	al = dp
j:
	aU = 0
	if al&1 != 0 {
		e = aU
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if dq&1 != 0 {
		aW = aU
		goto v
	}
	aV = l0 + 1560
	dr = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if dr == 0 {
		aW = aU
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aV)))
	dt = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	du = Fn21886(m, l0, 1, ds, dt)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aW = du
v:
	Fn21972(m, l0+1560)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	e = aW
b:
	m.G0 = j + 16
	if e != 0 {
		A = e
		goto g
	}
	aX = 0
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if b1&2 != 0 {
		A = aX
		goto g
	}
	if b1&1 != 0 {
		A = aX
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if l3|base.B2i32(l2 != aY) == 0 {
		A = aX
		goto g
	}
	if l3 != 0 {
		goto V
	}
	b2 = 1
W:
	dx = Fn21886(m, l0, b2, l1+aY, l2-aY)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	A = dx
g:
	m.G0 = B + 16
	return A
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	e = aZ
	goto b
D:
	r = l0 + 1560
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if C == 0 {
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C+am-1))))
	if a2 == 10 {
		goto X
	}
	a3 = C
	a4 = a2
Y:
	a5 = a3 - base.B2i32(a4&255 == 13)
	if a5 == 0 {
		goto k
	}
	D = a5
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+(am-1)))))
	if base.B2i32(a6 != 32)&base.B2i32(a6 != 9) != 0 {
		E = D
		goto aa
	}
	a7 = D - 1
	if a7 != 0 {
		D = a7
		goto Z
	}
k:
	E = 0
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(E) <= uint32(b8) {
		goto ab
	}
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	ba = cb | 8388608
	goto G
X:
	an = C - 1
	if an == 0 {
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(an+am-1))))
	a3 = an
	a4 = b7
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(b9+E))) = uint8(ca)
	goto ac
a:
	return 0
E:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(ch)
	goto F
I:
	G = 0
	h = F
	l = k
	goto u
K:
	bf = Fn22169(m, c, 9300121, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if bf != 0 {
		e = bf
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = cm & -8388609
	G = t
	h = bc
	l = k - t
	goto u
L:
	bh = Fn22169(m, c, h, l)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if bh != 0 {
		e = bh
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = co + (G + l)
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if cp != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	if bj == 0 {
		au = bi
		goto w
	}
	ao = bj
ad:
	v = *(*int32)(unsafe.Add(a, uint32(ao)))
	bk = Fn28022(m, v)
	a = m.M
	if uint32(bk) < uint32(u) {
		goto ae
	}
	n = u
af:
	if v == 0 {
		goto x
	}
	if f == 0 {
		goto x
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if n == 0 {
		goto ag
	}
	if H == 0 {
		goto ah
	}
	ap = v + 1
	aq = f
	ar = n
	bl = H
ai:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[46]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[46]))))
	if cq != cs {
		goto aj
	}
	bm = 1
	as = aq + bm
	at = ar - bm
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if I == 0 {
		J = as
		K = I
		L = at
		goto l
	}
	bn = 1
	if ar != bn {
		ap = ap + bn
		aq = as
		ar = at
		bl = I
		goto ai
	}
	J = as
	K = I
	L = at
l:
	if L == 0 {
		goto ak
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[46]))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[46]))))
	N = base.B2i32(ct == cv)
m:
	if N == 0 {
		goto al
	}
	bq = 0
	if 4 < uint32(u) {
		ak = bq
		goto i
	}
	au = bq
w:
	cw = 9214188
	br = 5
	if uint32(br) <= uint32(u) {
		goto am
	}
	o = u
an:
	if f == 0 {
		goto ao
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if o == 0 {
		goto ap
	}
	if O == 0 {
		goto aq
	}
	av = 9214189
	aw = f
	ax = o
	bs = O
ar:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[46]))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[46]))))
	if cx != cz {
		goto as
	}
	bt = 1
	ay = aw + bt
	az = ax - bt
	P = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if P == 0 {
		Q = ay
		R = P
		S = az
		goto n
	}
	bu = 1
	if ax != bu {
		av = av + bu
		aw = ay
		ax = az
		bs = P
		goto ar
	}
	Q = ay
	R = P
	S = az
n:
	if S == 0 {
		goto at
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[46]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[46]))))
	T = base.B2i32(cA == cC)
o:
	if au == 0 {
		goto d
	}
	if T != 0 {
		ak = 0
		goto i
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	cE = cD & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(cE)
	if b == 0 {
		goto e
	}
	switch int32(2) {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	default:
	}
e:
	bw = 8819195
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if 9 < uint32(cJ) {
		goto ax
	}
	bx = 8
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if cK&bx != 0 {
		aA = bw
		aB = bx
		goto y
	}
	by = 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if cL&4 != 0 {
		ak = by
		goto i
	}
	aA = 8896934
	aB = by
y:
	Fn21514(m, l0, aA, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	e = aB
	goto b
ae:
	n = bk
	goto af
x:
	bo = 0
	N = base.B2i32(v|f == bo) & base.B2i32(n != bo)
	goto m
ag:
	J = f
	K = H
	L = n
	goto l
ah:
	J = f
	K = H
	L = n
	goto l
aj:
	N = 0
	goto m
ak:
	N = 1
	goto m
al:
	bp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bp != 0 {
		ao = bp
		goto ad
	}
	au = bi
	goto w
am:
	o = br
	goto an
ao:
	bv = 0
	T = base.B2i32(cw|f == bv) & base.B2i32(o != bv)
	goto o
ap:
	Q = f
	R = O
	S = o
	goto n
aq:
	Q = f
	R = O
	S = o
	goto n
as:
	T = 0
	goto o
at:
	T = 1
	goto o
aw:
	cH = Fn21384(m, b)
	a = m.M
	if cH != 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cI | 4
	goto e
av:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cG | 4
	goto e
au:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cF & -5
	goto e
ax:
	aA = bw
	aB = 8
	goto y
N:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = dn | 4194304
	goto d
c:
	bX = Fn21604(m, l0, d, i, x, y, j+8)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dj != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aj != 0 {
		goto aA
	}
	bY = y
	bZ = x
aB:
	if bX == 0 {
		aS = bY
		b0 = bZ
		goto U
	}
	e = bX
	goto b
M:
	bA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	if bB == 0 {
		aI = bA
		goto z
	}
	aC = bB
aC:
	z = *(*int32)(unsafe.Add(a, uint32(aC)))
	bC = Fn28022(m, z)
	a = m.M
	if uint32(bC) < uint32(i) {
		goto aD
	}
	p = i
aE:
	if z == 0 {
		goto A
	}
	if d == 0 {
		goto A
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if p == 0 {
		goto aF
	}
	if U == 0 {
		goto aG
	}
	aD = z + 1
	aE = d
	aF = p
	bD = U
aH:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[46]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[46]))))
	if cQ != cS {
		goto aI
	}
	bE = 1
	aG = aE + bE
	aH = aF - bE
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if V == 0 {
		W = aG
		X = V
		Y = aH
		goto p
	}
	bF = 1
	if aF != bF {
		aD = aD + bF
		aE = aG
		aF = aH
		bD = V
		goto aH
	}
	W = aG
	X = V
	Y = aH
p:
	if Y == 0 {
		goto aJ
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[46]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[46]))))
	Z = base.B2i32(cT == cV)
q:
	if Z == 0 {
		goto aK
	}
	if 4 < uint32(i) {
		goto c
	}
	aI = 0
z:
	cW = 9214188
	bI = 5
	if uint32(bI) <= uint32(i) {
		goto aL
	}
	q = i
aM:
	if d == 0 {
		goto aN
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if q == 0 {
		goto aO
	}
	if aa == 0 {
		goto aP
	}
	aJ = 9214189
	aK = d
	aL = q
	bJ = aa
aQ:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[46]))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[46]))))
	if cX != cZ {
		goto aR
	}
	bK = 1
	aM = aK + bK
	aN = aL - bK
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ab == 0 {
		ac = aM
		ad = ab
		ae = aN
		goto r
	}
	bL = 1
	if aL != bL {
		aJ = aJ + bL
		aK = aM
		aL = aN
		bJ = ab
		goto aQ
	}
	ac = aM
	ad = ab
	ae = aN
r:
	if ae == 0 {
		goto aS
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[46]))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[46]))))
	af = base.B2i32(c0 == c2)
s:
	if aI == 0 {
		goto c
	}
	if af != 0 {
		goto c
	}
	if b == 0 {
		goto f
	}
	switch int32(2) {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	}
f:
	bN = 8819195
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+197)))
	if 9 < uint32(c7) {
		aO = bN
		aP = 8
		goto B
	}
	bO = 8
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if c8&bO != 0 {
		aO = bN
		aP = bO
		goto B
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2068)))
	if c9&4 != 0 {
		goto aW
	}
	aO = 8896934
	aP = 1
B:
	Fn21514(m, l0, aO, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e = aP
	goto b
aD:
	p = bC
	goto aE
A:
	bG = 0
	Z = base.B2i32(z|d == bG) & base.B2i32(p != bG)
	goto q
aF:
	W = d
	X = U
	Y = p
	goto p
aG:
	W = d
	X = U
	Y = p
	goto p
aI:
	Z = 0
	goto q
aJ:
	Z = 1
	goto q
aK:
	bH = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bH != 0 {
		aC = bH
		goto aC
	}
	aI = bA
	goto z
aL:
	q = bI
	goto aM
aN:
	bM = 0
	af = base.B2i32(cW|d == bM) & base.B2i32(q != bM)
	goto s
aO:
	ac = d
	ad = aa
	ae = q
	goto r
aP:
	ac = d
	ad = aa
	ae = q
	goto r
aR:
	af = 0
	goto s
aS:
	af = 1
	goto s
aV:
	c5 = Fn21384(m, b)
	a = m.M
	if c5 != 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = c6 | 4
	goto f
aU:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = c4 | 4
	goto f
aT:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = c3 & -5
	goto f
aW:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	bP = db & -2
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(bP)
	al = bP
	goto j
O:
	aR = ag - 1
	if aR == 0 {
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aQ-1))))
	bS = aR
	bT = dd
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(df+ai))) = uint8(dg)
	goto T
ay:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dl)
	goto az
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dm + aj
	bY = y - aj
	bZ = aj + x
	goto aB
V:
	b2 = 129
	goto W
}
func Fn22812(m *base.Module, l0 int32) {
	a := m.M
	var bA, fF, fG, bB, fH, an, fI, fJ, c, fK, k, e, v, G, fL, H int32
	var ao, bC, Q, fM, aH, bD, c1, fN, c2, h, R, fO, aI, bE, c3, fP int32
	var c4, o, S, aJ, fQ, bF, c5, fR, c6, p, T, aK, fS, bG, c7, fT int32
	var c8, C, U, aL, fU, bH, c9, fV, da, w, V, aM, fW, bI, db, fX int32
	var dc, aN, fY, ap, bJ, fZ, f0, dd, f1, f2, de, df, dg, f3, f4, dh int32
	var bK, di, dj, dk, bL, aO, f5, bM, aP, dl, bN, dm, dn, do, dp, dq int32
	var dr, f6, ds, dt, du, dv, bO, W, dw, dx, f7, aQ, f8, dy, f9, ga int32
	var dz, dA, bP, bQ, bR, dB, x, aR, bS, dC, aS, u, dD, aq, dE, aT int32
	var aU, aV, aW, gb, ar, gc, as, gd, at, ge, bT, dF, dG, dH, aX, dI int32
	var dJ, dK, dL, dM, aY, dN, au, dO, aZ, gf, dP, bU, dQ, dR, D, bV int32
	var a0, dS, dT, bW, gg, dU, dV, bX, a1, dW, bY, gh, dX, dY, a2, bZ int32
	var dZ, d0, a3, b0, d1, gi, gj, d2, b, d, b1, b2, b3, b4, b5, b6 int32
	var d3, av, b7, gk, gl, d4, aw, gm, gn, I, gp, gq, a4, d5, gr, d6 int32
	var d7, d8, d9, ea, eb, l, f, y, J, gs, K, ax, b8, X, gt, a5 int32
	var b9, ec, gu, ed, i, Y, gv, a6, ca, ee, gw, ef, q, Z, a7, gx int32
	var cb, eg, gy, eh, r, aa, a8, gz, cc, ei, gA, ej, E, ab, a9, gB int32
	var cd, ek, gC, el, z, ac, ba, gD, ce, em, gE, en, bb, gF, ay, cf int32
	var gG, gH, eo, gI, gJ, ep, eq, er, gK, gL, es, cg, et, eu, ev, ch int32
	var bc, gM, ci, bd, ew, cj, ex, ey, ez, eA, eB, eC, gN, eD, eE, eF int32
	var eG, ck, ad, eH, eI, gO, be, gP, eJ, gQ, gR, eK, eL, cl, cm, cn int32
	var n, g, A, L, gS, N, az, co, ae, gT, bf, cp, eM, gU, eN, j int32
	var af, gV, bg, cq, eO, gW, eP, s, ag, bh, gX, cr, eQ, gY, eR, t int32
	var ah, bi, gZ, cs, eS, g0, eT, F, ai, bj, g1, ct, eU, g2, eV, B int32
	var aj, bk, g3, cu, eW, g4, eX, bl, g5, aA, cv, g6, g7, eY, g8, g9 int32
	var eZ, e0, e1, ha, hb, e2, cw, e3, e4, e5, cx, bm, hc, cy, bn, e6 int32
	var cz, e7, e8, e9, fa, fb, fc, hd, fd, fe, ff, fg, cA, ak, fh, fi int32
	var he, bo, hf, fj, hg, hh, fk, fl, cB, cC, cD, cE, fm, aB, al, am int32
	var fn, fo, O, bp, hi, hj, hk, hl, cF, bq, fp, fq, fr, fs, aC, hm int32
	var cG, br, bs, bt, bu, aD, ft, cH, cI, aE, fu, fv, fw, fx, fy, cJ int32
	var cK, cL, cM, cN, bv, bw, cO, cP, cQ, cR, fz, aF, cS, cT, cU, cV int32
	var aG, cW, cX, cY, cZ, fA, P, bx, by, bz, hn, ho, fB, c0, hp, hq int32
	var hr, hs, ht, hu, hv, fC, fD, hw, hx, hy, hz int32
	var fE int64
	_, _, _, _, _, _, _, _ = gb, gc, gd, ge, gf, gg, gh, gr
	bA = 0
	fF = m.G0
	m.G0 = fF - 32
	fG = m.G0
	if fG < bA {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	fH = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fH
	an = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	c = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, an<<5)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto t
	}
	fE = 133143986176
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fE
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 270582939648
	*(*int64)(unsafe.Add(a, uint32(c))) = fE
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	H = *(*int32)(unsafe.Add(a, uint32(fL)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao <= bC {
		goto b
	}
	if v < G {
		goto b
	}
	if k < e {
		goto b
	}
	Q = bC
E:
	fM = *(*int32)(unsafe.Add(a, uint32(H+Q<<2)))
	aH = G
F:
	bD = fM + e<<1 + aH<<6
	c1 = k - e + 1
G:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if fN != 0 {
		goto H
	}
	c2 = c1 - 1
	if c2 != 0 {
		bD = bD + 2
		c1 = c2
		goto G
	}
	if aH != v {
		aH = aH + 1
		goto F
	}
	if Q != ao {
		Q = Q + 1
		goto E
	}
b:
	h = bC
I:
	if ao <= h {
		goto c
	}
	if v < G {
		goto c
	}
	if k < e {
		goto c
	}
	R = ao
J:
	fO = *(*int32)(unsafe.Add(a, uint32(H+R<<2)))
	aI = G
K:
	bE = fO + e<<1 + aI<<6
	c3 = k - e + 1
L:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if fP != 0 {
		goto M
	}
	c4 = c3 - 1
	if c4 != 0 {
		bE = bE + 2
		c3 = c4
		goto L
	}
	if aI != v {
		aI = aI + 1
		goto K
	}
	if h < R {
		R = R - 1
		goto J
	}
c:
	o = ao
N:
	if v <= G {
		goto d
	}
	if o < h {
		goto d
	}
	if k < e {
		goto d
	}
	S = G
O:
	aJ = h
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(H+aJ<<2)))
	bF = fQ + S<<6 + e<<1
	c5 = k - e + 1
Q:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if fR != 0 {
		goto R
	}
	c6 = c5 - 1
	if c6 != 0 {
		bF = bF + 2
		c5 = c6
		goto Q
	}
	if o != aJ {
		aJ = aJ + 1
		goto P
	}
	if v != S {
		S = S + 1
		goto O
	}
d:
	p = G
S:
	if v <= p {
		goto e
	}
	if o < h {
		goto e
	}
	if k < e {
		goto e
	}
	T = v
T:
	aK = h
U:
	fS = *(*int32)(unsafe.Add(a, uint32(H+aK<<2)))
	bG = fS + T<<6 + e<<1
	c7 = k - e + 1
V:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if fT != 0 {
		goto W
	}
	c8 = c7 - 1
	if c8 != 0 {
		bG = bG + 2
		c7 = c8
		goto V
	}
	if aK != o {
		aK = aK + 1
		goto U
	}
	if p < T {
		T = T - 1
		goto T
	}
e:
	C = v
X:
	if k <= e {
		goto f
	}
	if o < h {
		goto f
	}
	if C < p {
		goto f
	}
	U = e
Y:
	aL = h
Z:
	fU = *(*int32)(unsafe.Add(a, uint32(H+aL<<2)))
	bH = fU + p<<6 + U<<1
	c9 = C - p + 1
aa:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if fV != 0 {
		goto ab
	}
	da = c9 - 1
	if da != 0 {
		bH = bH - -64
		c9 = da
		goto aa
	}
	if aL != o {
		aL = aL + 1
		goto Z
	}
	if U != k {
		U = U + 1
		goto Y
	}
f:
	w = e
ac:
	if k <= w {
		goto g
	}
	if o < h {
		goto g
	}
	if C < p {
		goto g
	}
	V = k
ad:
	aM = h
ae:
	fW = *(*int32)(unsafe.Add(a, uint32(H+aM<<2)))
	bI = fW + p<<6 + V<<1
	db = C - p + 1
af:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if fX != 0 {
		goto ag
	}
	dc = db - 1
	if dc != 0 {
		bI = bI - -64
		db = dc
		goto af
	}
	if aM != o {
		aM = aM + 1
		goto ae
	}
	if w < V {
		V = V - 1
		goto ad
	}
g:
	aN = k
ah:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ap = 2
	bJ = fY << (uint(ap) % 32)
	fZ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[48])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ<<(uint(ap)%32))+uint32(_consts[49])))
	dd = f0 * (C - p) << (uint(ap) % 32)
	f1 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[50])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1<<(uint(ap)%32))+uint32(_consts[49])))
	de = 3
	df = f2 * (o - h) << (uint(de) % 32)
	dg = aN - w
	f3 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[51])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3<<(uint(ap)%32))+uint32(_consts[49])))
	dh = dg * f4 << (uint(de) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dd*dd + df*df + dh*dh
	bK = 0
	if o < h {
		bR = bK
		goto u
	}
	if C < p {
		bR = bK
		goto u
	}
	di = aN + 1
	dj = 3
	dk = (di - w) & dj
	bL = bK
	aO = h
ai:
	if w <= aN {
		goto aj
	}
	bQ = bL
ak:
	if aO != o {
		bL = bQ
		aO = aO + 1
		goto ai
	}
	bR = bQ
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bR
	dB = 1
	if an < 2 {
		aB = dB
		goto v
	}
	x = dB
	aR = bA
	bS = 1
al:
	if x<<1 <= an {
		goto am
	}
	aS = 0
	if 3 <= uint32(aR) {
		goto an
	}
	dK = c
	dL = aS
	dM = aS
ao:
	aY = dK
	dN = dL
	au = dM
	dO = bS & 3
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+24)))
	gf = base.B2i32(au < aZ)
	if au < aZ {
		goto aq
	}
	dP = au
ar:
	if au < aZ {
		goto as
	}
	bU = dN
at:
	dQ = dO - 1
	if dQ != 0 {
		aY = aY + 32
		dN = bU
		au = dP
		dO = dQ
		goto ap
	}
	b = bU
a:
	if b == 0 {
		aB = x
		goto v
	}
	d = c + x<<5
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b6
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	av = 2
	b7 = d3 << (uint(av) % 32)
	gk = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[51])))
	gl = *(*int32)(unsafe.Add(a, uint32(gk<<(uint(av)%32))+uint32(_consts[49])))
	d4 = 3
	aw = gl * (b3 - b6) << (uint(d4) % 32)
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[48])))
	gn = *(*int32)(unsafe.Add(a, uint32(gm<<(uint(av)%32))+uint32(_consts[49])))
	I = gn * (b2 - b5) << (uint(av) % 32)
	gp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[50])))
	gq = *(*int32)(unsafe.Add(a, uint32(gp<<(uint(av)%32))+uint32(_consts[49])))
	a4 = gq * (b1 - b4) << (uint(d4) % 32)
	if int32(1)<<(uint(d3)%32)&4292 != 0 {
		goto au
	}
	gr = base.B2i32(I < aw)
	if I < aw {
		goto av
	}
	d6 = I
aw:
	if d6 < a4 {
		goto ax
	}
	if I < aw {
		goto ay
	}
	d7 = 1
az:
	d8 = d7
aA:
	switch d8 - 1 {
	case 0:
		goto aB
	case 1:
		goto w
	default:
	}
ax:
	d9 = base.I32_div_s(b4+b1, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
x:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	K = *(*int32)(unsafe.Add(a, uint32(gs)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax <= b8 {
		goto h
	}
	if y < J {
		goto h
	}
	if l < f {
		goto h
	}
	X = b8
aC:
	gt = *(*int32)(unsafe.Add(a, uint32(K+X<<2)))
	a5 = J
aD:
	b9 = gt + f<<1 + a5<<6
	ec = l - f + 1
aE:
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if gu != 0 {
		goto aF
	}
	ed = ec - 1
	if ed != 0 {
		b9 = b9 + 2
		ec = ed
		goto aE
	}
	if a5 != y {
		a5 = a5 + 1
		goto aD
	}
	if X != ax {
		X = X + 1
		goto aC
	}
h:
	i = b8
aG:
	if ax <= i {
		goto i
	}
	if y < J {
		goto i
	}
	if l < f {
		goto i
	}
	Y = ax
aH:
	gv = *(*int32)(unsafe.Add(a, uint32(K+Y<<2)))
	a6 = J
aI:
	ca = gv + f<<1 + a6<<6
	ee = l - f + 1
aJ:
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if gw != 0 {
		goto aK
	}
	ef = ee - 1
	if ef != 0 {
		ca = ca + 2
		ee = ef
		goto aJ
	}
	if a6 != y {
		a6 = a6 + 1
		goto aI
	}
	if i < Y {
		Y = Y - 1
		goto aH
	}
i:
	q = ax
aL:
	if y <= J {
		goto j
	}
	if q < i {
		goto j
	}
	if l < f {
		goto j
	}
	Z = J
aM:
	a7 = i
aN:
	gx = *(*int32)(unsafe.Add(a, uint32(K+a7<<2)))
	cb = gx + Z<<6 + f<<1
	eg = l - f + 1
aO:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if gy != 0 {
		goto aP
	}
	eh = eg - 1
	if eh != 0 {
		cb = cb + 2
		eg = eh
		goto aO
	}
	if q != a7 {
		a7 = a7 + 1
		goto aN
	}
	if y != Z {
		Z = Z + 1
		goto aM
	}
j:
	r = J
aQ:
	if y <= r {
		goto k
	}
	if q < i {
		goto k
	}
	if l < f {
		goto k
	}
	aa = y
aR:
	a8 = i
aS:
	gz = *(*int32)(unsafe.Add(a, uint32(K+a8<<2)))
	cc = gz + aa<<6 + f<<1
	ei = l - f + 1
aT:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if gA != 0 {
		goto aU
	}
	ej = ei - 1
	if ej != 0 {
		cc = cc + 2
		ei = ej
		goto aT
	}
	if a8 != q {
		a8 = a8 + 1
		goto aS
	}
	if r < aa {
		aa = aa - 1
		goto aR
	}
k:
	E = y
aV:
	if l <= f {
		goto l
	}
	if q < i {
		goto l
	}
	if E < r {
		goto l
	}
	ab = f
aW:
	a9 = i
aX:
	gB = *(*int32)(unsafe.Add(a, uint32(K+a9<<2)))
	cd = gB + r<<6 + ab<<1
	ek = E - r + 1
aY:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if gC != 0 {
		goto aZ
	}
	el = ek - 1
	if el != 0 {
		cd = cd - -64
		ek = el
		goto aY
	}
	if a9 != q {
		a9 = a9 + 1
		goto aX
	}
	if ab != l {
		ab = ab + 1
		goto aW
	}
l:
	z = f
a0:
	if l <= z {
		goto m
	}
	if q < i {
		goto m
	}
	if E < r {
		goto m
	}
	ac = l
a1:
	ba = i
a2:
	gD = *(*int32)(unsafe.Add(a, uint32(K+ba<<2)))
	ce = gD + r<<6 + ac<<1
	em = E - r + 1
a3:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if gE != 0 {
		goto a4
	}
	en = em - 1
	if en != 0 {
		ce = ce - -64
		em = en
		goto a3
	}
	if ba != q {
		ba = ba + 1
		goto a2
	}
	if z < ac {
		ac = ac - 1
		goto a1
	}
m:
	bb = l
a5:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ay = 2
	cf = gF << (uint(ay) % 32)
	gG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[48])))
	gH = *(*int32)(unsafe.Add(a, uint32(gG<<(uint(ay)%32))+uint32(_consts[49])))
	eo = gH * (E - r) << (uint(ay) % 32)
	gI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[50])))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI<<(uint(ay)%32))+uint32(_consts[49])))
	ep = 3
	eq = gJ * (q - i) << (uint(ep) % 32)
	er = bb - z
	gK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[51])))
	gL = *(*int32)(unsafe.Add(a, uint32(gK<<(uint(ay)%32))+uint32(_consts[49])))
	es = er * gL << (uint(ep) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eo*eo + eq*eq + es*es
	cg = 0
	if q < i {
		cn = cg
		goto y
	}
	if E < r {
		cn = cg
		goto y
	}
	et = bb + 1
	eu = 3
	ev = (et - z) & eu
	ch = cg
	bc = i
a6:
	if z <= bb {
		goto a7
	}
	cm = ch
a8:
	if bc != q {
		ch = cm
		bc = bc + 1
		goto a6
	}
	cn = cm
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	N = *(*int32)(unsafe.Add(a, uint32(gS)+28))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if az <= co {
		goto n
	}
	if A < L {
		goto n
	}
	if n < g {
		goto n
	}
	ae = co
a9:
	gT = *(*int32)(unsafe.Add(a, uint32(N+ae<<2)))
	bf = L
ba:
	cp = gT + g<<1 + bf<<6
	eM = n - g + 1
bb:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if gU != 0 {
		goto bc
	}
	eN = eM - 1
	if eN != 0 {
		cp = cp + 2
		eM = eN
		goto bb
	}
	if bf != A {
		bf = bf + 1
		goto ba
	}
	if ae != az {
		ae = ae + 1
		goto a9
	}
n:
	j = co
bd:
	if az <= j {
		goto o
	}
	if A < L {
		goto o
	}
	if n < g {
		goto o
	}
	af = az
be:
	gV = *(*int32)(unsafe.Add(a, uint32(N+af<<2)))
	bg = L
bf:
	cq = gV + g<<1 + bg<<6
	eO = n - g + 1
bg:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if gW != 0 {
		goto bh
	}
	eP = eO - 1
	if eP != 0 {
		cq = cq + 2
		eO = eP
		goto bg
	}
	if bg != A {
		bg = bg + 1
		goto bf
	}
	if j < af {
		af = af - 1
		goto be
	}
o:
	s = az
bi:
	if A <= L {
		goto p
	}
	if s < j {
		goto p
	}
	if n < g {
		goto p
	}
	ag = L
bj:
	bh = j
bk:
	gX = *(*int32)(unsafe.Add(a, uint32(N+bh<<2)))
	cr = gX + ag<<6 + g<<1
	eQ = n - g + 1
bl:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if gY != 0 {
		goto bm
	}
	eR = eQ - 1
	if eR != 0 {
		cr = cr + 2
		eQ = eR
		goto bl
	}
	if s != bh {
		bh = bh + 1
		goto bk
	}
	if A != ag {
		ag = ag + 1
		goto bj
	}
p:
	t = L
bn:
	if A <= t {
		goto q
	}
	if s < j {
		goto q
	}
	if n < g {
		goto q
	}
	ah = A
bo:
	bi = j
bp:
	gZ = *(*int32)(unsafe.Add(a, uint32(N+bi<<2)))
	cs = gZ + ah<<6 + g<<1
	eS = n - g + 1
bq:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	if g0 != 0 {
		goto br
	}
	eT = eS - 1
	if eT != 0 {
		cs = cs + 2
		eS = eT
		goto bq
	}
	if bi != s {
		bi = bi + 1
		goto bp
	}
	if t < ah {
		ah = ah - 1
		goto bo
	}
q:
	F = A
bs:
	if n <= g {
		goto r
	}
	if s < j {
		goto r
	}
	if F < t {
		goto r
	}
	ai = g
bt:
	bj = j
bu:
	g1 = *(*int32)(unsafe.Add(a, uint32(N+bj<<2)))
	ct = g1 + t<<6 + ai<<1
	eU = F - t + 1
bv:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if g2 != 0 {
		goto bw
	}
	eV = eU - 1
	if eV != 0 {
		ct = ct - -64
		eU = eV
		goto bv
	}
	if bj != s {
		bj = bj + 1
		goto bu
	}
	if ai != n {
		ai = ai + 1
		goto bt
	}
r:
	B = g
bx:
	if n <= B {
		goto s
	}
	if s < j {
		goto s
	}
	if F < t {
		goto s
	}
	aj = n
by:
	bk = j
bz:
	g3 = *(*int32)(unsafe.Add(a, uint32(N+bk<<2)))
	cu = g3 + t<<6 + aj<<1
	eW = F - t + 1
bA:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if g4 != 0 {
		goto bB
	}
	eX = eW - 1
	if eX != 0 {
		cu = cu - -64
		eW = eX
		goto bA
	}
	if bk != s {
		bk = bk + 1
		goto bz
	}
	if B < aj {
		aj = aj - 1
		goto by
	}
s:
	bl = n
bC:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aA = 2
	cv = g5 << (uint(aA) % 32)
	g6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6<<(uint(aA)%32))+uint32(_consts[49])))
	eY = g7 * (F - t) << (uint(aA) % 32)
	g8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[50])))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8<<(uint(aA)%32))+uint32(_consts[49])))
	eZ = 3
	e0 = g9 * (s - j) << (uint(eZ) % 32)
	e1 = bl - B
	ha = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[51])))
	hb = *(*int32)(unsafe.Add(a, uint32(ha<<(uint(aA)%32))+uint32(_consts[49])))
	e2 = e1 * hb << (uint(eZ) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eY*eY + e0*e0 + e2*e2
	cw = 0
	if s < j {
		cD = cw
		goto z
	}
	if F < t {
		cD = cw
		goto z
	}
	e3 = bl + 1
	e4 = 3
	e5 = (e3 - B) & e4
	cx = cw
	bm = j
bD:
	if B <= bl {
		goto bE
	}
	cC = cx
bF:
	if bm != s {
		cx = cC
		bm = bm + 1
		goto bD
	}
	cD = cC
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cD
	cE = 1
	fm = x + cE
	if fm != an {
		x = fm
		aR = aR + cE
		bS = bS + cE
		goto al
	}
	aB = an
v:
	al = bA
bG:
	am = c + al<<5
	fn = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if fo < fn {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(am)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bp < O {
		goto B
	}
	hi = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(am)))
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+28))
	cF = 1
	bq = 0
	fp = bq
	fq = bq
	fr = bq
	fs = bq
	aC = hj
bH:
	hm = *(*int32)(unsafe.Add(a, uint32(hl+aC<<2)))
	cG = aC<<3 | 4
	br = fp
	bs = fq
	bt = fr
	bu = fs
	aD = fn
bI:
	ft = 2
	cH = aD<<(uint(ft)%32) | ft
	cI = hm + O<<1 + aD<<6
	if (O+bp)&cF != 0 {
		goto bJ
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if aE != 0 {
		goto bK
	}
	fu = br
	fv = bs
	fw = bt
	fx = bu
bL:
	fy = cI + 2
	cJ = fu
	cK = fv
	cL = fw
	cM = fx
	cN = O + cF
bM:
	if O != bp {
		goto bN
	}
	P = cJ
	bx = cK
	by = cL
	bz = cM
bO:
	if aD != fo {
		br = P
		bs = bx
		bt = by
		bu = bz
		aD = aD + 1
		goto bI
	}
	if aC != hi {
		fp = P
		fq = bx
		fr = by
		fs = bz
		aC = aC + 1
		goto bH
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	fB = 1
	c0 = P >> (uint(fB) % 32)
	hp = base.I32_div_s(bz+c0, P)
	*(*uint8)(unsafe.Add(a, uint32(ho+al))) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	hs = base.I32_div_s(c0+by, P)
	*(*uint8)(unsafe.Add(a, uint32(hr+al))) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+8))
	hv = base.I32_div_s(c0+bx, P)
	*(*uint8)(unsafe.Add(a, uint32(hu+al))) = uint8(hv)
	fC = al + fB
	if fC != aB {
		al = fC
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aB
	fD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fD)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(fD)+20)) = 96
	hw = *(*int32)(unsafe.Add(a, uint32(l0)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	m.T0[hx].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+32)) = 1
	hz = m.G0
	m.G0 = hz + 32
	return
D:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	return
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	h = Q
	goto I
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	o = R
	goto N
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	p = S
	goto S
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	C = T
	goto X
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	w = U
	goto ac
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aN = V
	goto ah
aj:
	f5 = *(*int32)(unsafe.Add(a, uint32(H+aO<<2)))
	bM = bL
	aP = p
bP:
	dl = f5 + w<<1 + aP<<6
	if dk == 0 {
		goto bQ
	}
	bN = dl
	dm = w
	dn = bM
	do = dk
bR:
	dp = bN + 2
	dq = 1
	dr = dm + dq
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	ds = dn + base.B2i32(f6 != 0)
	dt = do - dq
	if dt != 0 {
		bN = dp
		dm = dr
		dn = ds
		do = dt
		goto bR
	}
	du = dp
	dv = dr
	bO = ds
bS:
	if base.B2i32(uint32(dg) < uint32(dj)) == 0 {
		goto bT
	}
	bP = bO
bU:
	if aP != C {
		bM = bP
		aP = aP + 1
		goto bP
	}
	bQ = bP
	goto ak
bQ:
	du = dl
	dv = w
	bO = bM
	goto bS
bT:
	W = du
	dw = di - dv
	dx = bO
bV:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aQ = 0
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(W+2))))
	dy = 4
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(W+dy))))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(W+6))))
	dz = dx + base.B2i32(f7 != aQ) + base.B2i32(f8 != aQ) + base.B2i32(f9 != aQ) + base.B2i32(ga != aQ)
	dA = dw - dy
	if dA != 0 {
		W = W + 8
		dw = dA
		dx = dz
		goto bV
	}
	bP = dz
	goto bU
C:
	gi = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	if gi <= d1 {
		b = b0
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	if 0 < gj {
		goto bW
	}
	d2 = b0
bX:
	b = d2
	goto a
bY:
	dR = 0
	D = c
	bV = dR
	a0 = dR
	dS = x & -2
bZ:
	dT = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if a0 < dT {
		goto b0
	}
	bX = bV
	a1 = a0
b1:
	dW = *(*int32)(unsafe.Add(a, uint32(D+60)))
	if a1 < dW {
		goto b2
	}
	a2 = bX
	bZ = a1
b3:
	dZ = D - -64
	d0 = dS - 2
	if d0 != 0 {
		D = dZ
		bV = a2
		a0 = bZ
		dS = d0
		goto bZ
	}
	if x&1 == 0 {
		b = a2
		goto a
	}
	a3 = dZ
	b0 = a2
	d1 = bZ
	goto C
am:
	if aR != 0 {
		goto bY
	}
	dC = 0
	a3 = c
	b0 = dC
	d1 = dC
	goto C
an:
	u = c
	dD = aS
	aq = aS
	dE = x & -4
b4:
	aT = *(*int32)(unsafe.Add(a, uint32(u+120)))
	aU = *(*int32)(unsafe.Add(a, uint32(u+88)))
	aV = *(*int32)(unsafe.Add(a, uint32(u+56)))
	aW = *(*int32)(unsafe.Add(a, uint32(u+24)))
	gb = base.B2i32(aq < aW)
	if aq < aW {
		goto b5
	}
	ar = aq
b6:
	gc = base.B2i32(ar < aV)
	if ar < aV {
		goto b7
	}
	as = ar
b8:
	gd = base.B2i32(as < aU)
	if as < aU {
		goto b9
	}
	at = as
ca:
	ge = base.B2i32(at < aT)
	if at < aT {
		goto cb
	}
	bT = at
cc:
	if aq < aW {
		goto cd
	}
	dF = dD
ce:
	if ar < aV {
		goto cf
	}
	dG = dF
cg:
	if as < aU {
		goto ch
	}
	dH = dG
ci:
	if at < aT {
		goto cj
	}
	aX = dH
ck:
	dI = u + 128
	dJ = dE - 4
	if dJ != 0 {
		u = dI
		dD = aX
		aq = bT
		dE = dJ
		goto b4
	}
	if x&3 == 0 {
		b = aX
		goto a
	}
	dK = dI
	dL = aX
	dM = bT
	goto ao
b5:
	ar = aW
	goto b6
b7:
	as = aV
	goto b8
b9:
	at = aU
	goto ca
cb:
	bT = aT
	goto cc
cd:
	dF = u
	goto ce
cf:
	dG = u + 32
	goto cg
ch:
	dH = u - -64
	goto ci
cj:
	aX = u + 96
	goto ck
aq:
	dP = aZ
	goto ar
as:
	bU = aY
	goto at
b0:
	bW = *(*int32)(unsafe.Add(a, uint32(D+24)))
	gg = base.B2i32(0 < bW)
	if 0 < bW {
		goto cl
	}
	dU = bV
cm:
	if 0 < bW {
		goto cn
	}
	dV = a0
co:
	bX = dU
	a1 = dV
	goto b1
cl:
	dU = D
	goto cm
cn:
	dV = dT
	goto co
b2:
	bY = *(*int32)(unsafe.Add(a, uint32(D+56)))
	gh = base.B2i32(0 < bY)
	if 0 < bY {
		goto cp
	}
	dX = bX
cq:
	if 0 < bY {
		goto cr
	}
	dY = a1
cs:
	a2 = dX
	bZ = dY
	goto b3
cp:
	dX = D + 32
	goto cq
cr:
	dY = dW
	goto cs
bW:
	d2 = a3
	goto bX
w:
	eb = base.I32_div_s(b3+b6, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eb + 1
	goto x
aB:
	ea = base.I32_div_s(b5+b2, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ea + 1
	goto x
au:
	if I < a4 {
		goto ct
	}
	d5 = I
cu:
	if d5 < aw {
		goto w
	}
	d8 = base.B2i32(a4 <= I)
	goto aA
ct:
	d5 = a4
	goto cu
av:
	d6 = aw
	goto aw
ay:
	d7 = 2
	goto az
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	i = X
	goto aG
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	q = Y
	goto aL
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	r = Z
	goto aQ
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	E = aa
	goto aV
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	z = ab
	goto a0
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	bb = ac
	goto a5
a7:
	gM = *(*int32)(unsafe.Add(a, uint32(K+bc<<2)))
	ci = ch
	bd = r
cv:
	ew = gM + z<<1 + bd<<6
	if ev == 0 {
		goto cw
	}
	cj = ew
	ex = z
	ey = ci
	ez = ev
cx:
	eA = cj + 2
	eB = 1
	eC = ex + eB
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	eD = ey + base.B2i32(gN != 0)
	eE = ez - eB
	if eE != 0 {
		cj = eA
		ex = eC
		ey = eD
		ez = eE
		goto cx
	}
	eF = eA
	eG = eC
	ck = eD
cy:
	if base.B2i32(uint32(er) < uint32(eu)) == 0 {
		goto cz
	}
	cl = ck
cA:
	if bd != E {
		ci = cl
		bd = bd + 1
		goto cv
	}
	cm = cl
	goto a8
cw:
	eF = ew
	eG = z
	ck = ci
	goto cy
cz:
	ad = eF
	eH = et - eG
	eI = ck
cB:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	be = 0
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(ad+2))))
	eJ = 4
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ad+eJ))))
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(ad+6))))
	eK = eI + base.B2i32(gO != be) + base.B2i32(gP != be) + base.B2i32(gQ != be) + base.B2i32(gR != be)
	eL = eH - eJ
	if eL != 0 {
		ad = ad + 8
		eH = eL
		eI = eK
		goto cB
	}
	cl = eK
	goto cA
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	j = ae
	goto bd
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	s = af
	goto bi
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	t = ag
	goto bn
br:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	F = ah
	goto bs
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	B = ai
	goto bx
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	bl = aj
	goto bC
bE:
	hc = *(*int32)(unsafe.Add(a, uint32(N+bm<<2)))
	cy = cx
	bn = t
cC:
	e6 = hc + B<<1 + bn<<6
	if e5 == 0 {
		goto cD
	}
	cz = e6
	e7 = B
	e8 = cy
	e9 = e5
cE:
	fa = cz + 2
	fb = 1
	fc = e7 + fb
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	fd = e8 + base.B2i32(hd != 0)
	fe = e9 - fb
	if fe != 0 {
		cz = fa
		e7 = fc
		e8 = fd
		e9 = fe
		goto cE
	}
	ff = fa
	fg = fc
	cA = fd
cF:
	if base.B2i32(uint32(e1) < uint32(e4)) == 0 {
		goto cG
	}
	cB = cA
cH:
	if bn != F {
		cy = cB
		bn = bn + 1
		goto cC
	}
	cC = cB
	goto bF
cD:
	ff = e6
	fg = B
	cA = cy
	goto cF
cG:
	ak = ff
	fh = e3 - fg
	fi = cA
cI:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bo = 0
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	fj = 4
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(ak+fj))))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(ak+6))))
	fk = fi + base.B2i32(he != bo) + base.B2i32(hf != bo) + base.B2i32(hg != bo) + base.B2i32(hh != bo)
	fl = fh - fj
	if fl != 0 {
		ak = ak + 8
		fh = fl
		fi = fk
		goto cI
	}
	cB = fk
	goto cH
B:
	goto B
A:
	goto A
bJ:
	fy = cI
	cJ = br
	cK = bs
	cL = bt
	cM = bu
	cN = O
	goto bM
bK:
	fu = aE + br
	fv = aE*(O<<3|4) + bs
	fw = aE*cH + bt
	fx = aE*cG + bu
	goto bL
bN:
	bv = fy
	bw = cN<<3 + 12
	cO = cJ
	cP = cK
	cQ = cL
	cR = cM
	fz = bp + cF - cN
cJ:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if aF != 0 {
		goto cK
	}
	cS = cO
	cT = cP
	cU = cQ
	cV = cR
cL:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bv+2))))
	if aG != 0 {
		goto cM
	}
	cW = cS
	cX = cT
	cY = cU
	cZ = cV
cN:
	fA = fz - 2
	if fA != 0 {
		bv = bv + 4
		bw = bw + 16
		cO = cW
		cP = cX
		cQ = cY
		cR = cZ
		fz = fA
		goto cJ
	}
	P = cW
	bx = cX
	by = cY
	bz = cZ
	goto bO
cK:
	cS = aF + cO
	cT = (bw-8)*aF + cP
	cU = aF*cH + cQ
	cV = aF*cG + cR
	goto cL
cM:
	cW = aG + cS
	cX = aG*bw + cT
	cY = aG*cH + cU
	cZ = aG*cG + cV
	goto cN
}
func Fn22819(m *base.Module, l0 int32) {
	a := m.M
	var bA, fH, fI, bB, fJ, am, fK, fL, c, fM, k, e, v, G, fN, H int32
	var an, bC, Q, fO, aB, bD, c4, fP, c5, h, R, fQ, aC, bE, c6, fR int32
	var c7, o, S, aD, fS, bF, c8, fT, c9, p, T, aE, fU, bG, da, fV int32
	var db, C, U, aF, fW, bH, dc, fX, dd, w, V, aG, fY, bI, de, fZ int32
	var df, aH, f0, aI, bJ, f1, f2, dg, f3, f4, dh, di, dj, f5, f6, dk int32
	var bK, dl, dm, dn, bL, aJ, f7, bM, aK, do, bN, dp, dq, dr, ds, dt int32
	var du, f8, dv, dw, dx, dy, bO, W, dz, dA, f9, aL, ga, dB, gb, gc int32
	var dC, dD, bP, bQ, bR, dE, x, aM, bS, dF, aN, u, dG, ao, dH, aO int32
	var aP, aQ, aR, gd, ap, ge, aq, gf, ar, gg, bT, dI, dJ, dK, aS, dL int32
	var dM, dN, dO, dP, aT, dQ, as, dR, aU, gh, dS, bU, dT, dU, D, bV int32
	var aV, dV, dW, bW, gi, dX, dY, bX, aW, dZ, bY, gj, d0, d1, aX, bZ int32
	var d2, d3, aY, b0, d4, gk, gl, d5, b, d, b1, b2, b3, b4, b5, b6 int32
	var d6, aZ, b7, gm, gn, d7, at, gp, gq, I, gr, gs, a0, d8, gt, d9 int32
	var ea, eb, ec, ed, ee, l, f, y, J, gu, K, au, b8, X, gv, a1 int32
	var b9, ef, gw, eg, i, Y, gx, a2, ca, eh, gy, ei, q, Z, a3, gz int32
	var cb, ej, gA, ek, r, aa, a4, gB, cc, el, gC, em, E, ab, a5, gD int32
	var cd, en, gE, eo, z, ac, a6, gF, ce, ep, gG, eq, a7, gH, a8, cf int32
	var gI, gJ, er, gK, gL, es, et, eu, gM, gN, ev, cg, ew, ex, ey, ch int32
	var a9, gO, ci, ba, ez, cj, eA, eB, eC, eD, eE, eF, gP, eG, eH, eI int32
	var eJ, ck, ad, eK, eL, gQ, bb, gR, eM, gS, gT, eN, eO, cl, cm, cn int32
	var n, g, A, L, gU, N, av, co, ae, gV, bc, cp, eP, gW, eQ, j int32
	var af, gX, bd, cq, eR, gY, eS, s, ag, be, gZ, cr, eT, g0, eU, t int32
	var ah, bf, g1, cs, eV, g2, eW, F, ai, bg, g3, ct, eX, g4, eY, B int32
	var aj, bh, g5, cu, eZ, g6, e0, bi, g7, bj, cv, g8, g9, e1, ha, hb int32
	var e2, e3, e4, hc, hd, e5, cw, e6, e7, e8, cx, bk, he, cy, bl, e9 int32
	var cz, fa, fb, fc, fd, fe, ff, hf, fg, fh, fi, fj, cA, ak, fk, fl int32
	var hg, bm, hh, fm, hi, hj, fn, fo, cB, cC, cD, cE, fp, aw, hk, hl int32
	var bn, al, fq, fr, O, bo, hm, hn, cF, bp, fs, ft, fu, fv, ax, ho int32
	var cG, bq, br, bs, bt, bu, fw, cH, cI, ay, fx, fy, fz, fA, fB, cJ int32
	var cK, cL, cM, cN, bv, bw, cO, cP, cQ, cR, fC, az, cS, cT, cU, cV int32
	var aA, cW, cX, cY, cZ, fD, P, bx, by, bz, c0, c1, c2, hp, c3, hq int32
	var hr, hs, ht, hu, fE, fF, hv, hw, hx, hy int32
	var fG int64
	_, _, _, _, _, _, _, _ = gd, ge, gf, gg, gh, gi, gj, gt
	bA = 0
	fH = m.G0
	m.G0 = fH - 32
	fI = m.G0
	if fI < bA {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	fJ = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fJ
	am = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	c = m.T0[fL].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, am<<5)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto t
	}
	fG = 133143986176
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fG
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 270582939648
	*(*int64)(unsafe.Add(a, uint32(c))) = fG
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	H = *(*int32)(unsafe.Add(a, uint32(fN)+28))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= bC {
		goto b
	}
	if v < G {
		goto b
	}
	if k < e {
		goto b
	}
	Q = bC
E:
	fO = *(*int32)(unsafe.Add(a, uint32(H+Q<<2)))
	aB = G
F:
	bD = fO + e<<1 + aB<<6
	c4 = k - e + 1
G:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if fP != 0 {
		goto H
	}
	c5 = c4 - 1
	if c5 != 0 {
		bD = bD + 2
		c4 = c5
		goto G
	}
	if aB != v {
		aB = aB + 1
		goto F
	}
	if Q != an {
		Q = Q + 1
		goto E
	}
b:
	h = bC
I:
	if an <= h {
		goto c
	}
	if v < G {
		goto c
	}
	if k < e {
		goto c
	}
	R = an
J:
	fQ = *(*int32)(unsafe.Add(a, uint32(H+R<<2)))
	aC = G
K:
	bE = fQ + e<<1 + aC<<6
	c6 = k - e + 1
L:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if fR != 0 {
		goto M
	}
	c7 = c6 - 1
	if c7 != 0 {
		bE = bE + 2
		c6 = c7
		goto L
	}
	if aC != v {
		aC = aC + 1
		goto K
	}
	if h < R {
		R = R - 1
		goto J
	}
c:
	o = an
N:
	if v <= G {
		goto d
	}
	if o < h {
		goto d
	}
	if k < e {
		goto d
	}
	S = G
O:
	aD = h
P:
	fS = *(*int32)(unsafe.Add(a, uint32(H+aD<<2)))
	bF = fS + S<<6 + e<<1
	c8 = k - e + 1
Q:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if fT != 0 {
		goto R
	}
	c9 = c8 - 1
	if c9 != 0 {
		bF = bF + 2
		c8 = c9
		goto Q
	}
	if o != aD {
		aD = aD + 1
		goto P
	}
	if v != S {
		S = S + 1
		goto O
	}
d:
	p = G
S:
	if v <= p {
		goto e
	}
	if o < h {
		goto e
	}
	if k < e {
		goto e
	}
	T = v
T:
	aE = h
U:
	fU = *(*int32)(unsafe.Add(a, uint32(H+aE<<2)))
	bG = fU + T<<6 + e<<1
	da = k - e + 1
V:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if fV != 0 {
		goto W
	}
	db = da - 1
	if db != 0 {
		bG = bG + 2
		da = db
		goto V
	}
	if aE != o {
		aE = aE + 1
		goto U
	}
	if p < T {
		T = T - 1
		goto T
	}
e:
	C = v
X:
	if k <= e {
		goto f
	}
	if o < h {
		goto f
	}
	if C < p {
		goto f
	}
	U = e
Y:
	aF = h
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(H+aF<<2)))
	bH = fW + p<<6 + U<<1
	dc = C - p + 1
aa:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if fX != 0 {
		goto ab
	}
	dd = dc - 1
	if dd != 0 {
		bH = bH - -64
		dc = dd
		goto aa
	}
	if aF != o {
		aF = aF + 1
		goto Z
	}
	if U != k {
		U = U + 1
		goto Y
	}
f:
	w = e
ac:
	if k <= w {
		goto g
	}
	if o < h {
		goto g
	}
	if C < p {
		goto g
	}
	V = k
ad:
	aG = h
ae:
	fY = *(*int32)(unsafe.Add(a, uint32(H+aG<<2)))
	bI = fY + p<<6 + V<<1
	de = C - p + 1
af:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if fZ != 0 {
		goto ag
	}
	df = de - 1
	if df != 0 {
		bI = bI - -64
		de = df
		goto af
	}
	if aG != o {
		aG = aG + 1
		goto ae
	}
	if w < V {
		V = V - 1
		goto ad
	}
g:
	aH = k
ah:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aI = 2
	bJ = f0 << (uint(aI) % 32)
	f1 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[52])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1<<(uint(aI)%32))+uint32(_consts[53])))
	dg = f2 * (C - p) << 6
	f3 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[54])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3<<(uint(aI)%32))+uint32(_consts[53])))
	dh = 7
	di = f4 * (o - h) << (uint(dh) % 32)
	dj = aH - w
	f5 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[55])))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5<<(uint(aI)%32))+uint32(_consts[53])))
	dk = dj * f6 << (uint(dh) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dg*dg + di*di + dk*dk
	bK = 0
	if o < h {
		bR = bK
		goto u
	}
	if C < p {
		bR = bK
		goto u
	}
	dl = aH + 1
	dm = 3
	dn = (dl - w) & dm
	bL = bK
	aJ = h
ai:
	if w <= aH {
		goto aj
	}
	bQ = bL
ak:
	if aJ != o {
		bL = bQ
		aJ = aJ + 1
		goto ai
	}
	bR = bQ
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bR
	dE = 1
	if am < 2 {
		aw = dE
		goto v
	}
	x = dE
	aM = bA
	bS = 1
al:
	if x<<1 <= am {
		goto am
	}
	aN = 0
	if 3 <= uint32(aM) {
		goto an
	}
	dN = c
	dO = aN
	dP = aN
ao:
	aT = dN
	dQ = dO
	as = dP
	dR = bS & 3
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	gh = base.B2i32(as < aU)
	if as < aU {
		goto aq
	}
	dS = as
ar:
	if as < aU {
		goto as
	}
	bU = dQ
at:
	dT = dR - 1
	if dT != 0 {
		aT = aT + 32
		dQ = bU
		as = dS
		dR = dT
		goto ap
	}
	b = bU
a:
	if b == 0 {
		aw = x
		goto v
	}
	d = c + x<<5
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b6
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aZ = 2
	b7 = d6 << (uint(aZ) % 32)
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[55])))
	gn = *(*int32)(unsafe.Add(a, uint32(gm<<(uint(aZ)%32))+uint32(_consts[53])))
	d7 = 7
	at = gn * (b3 - b6) << (uint(d7) % 32)
	gp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[52])))
	gq = *(*int32)(unsafe.Add(a, uint32(gp<<(uint(aZ)%32))+uint32(_consts[53])))
	I = gq * (b2 - b5) << 6
	gr = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[54])))
	gs = *(*int32)(unsafe.Add(a, uint32(gr<<(uint(aZ)%32))+uint32(_consts[53])))
	a0 = gs * (b1 - b4) << (uint(d7) % 32)
	if int32(1)<<(uint(d6)%32)&4292 != 0 {
		goto au
	}
	gt = base.B2i32(I < at)
	if I < at {
		goto av
	}
	d9 = I
aw:
	if d9 < a0 {
		goto ax
	}
	if I < at {
		goto ay
	}
	ea = 1
az:
	eb = ea
aA:
	switch eb - 1 {
	case 0:
		goto aB
	case 1:
		goto w
	default:
	}
ax:
	ec = base.I32_div_s(b4+b1, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(d))) = ec + 1
x:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	K = *(*int32)(unsafe.Add(a, uint32(gu)+28))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if au <= b8 {
		goto h
	}
	if y < J {
		goto h
	}
	if l < f {
		goto h
	}
	X = b8
aC:
	gv = *(*int32)(unsafe.Add(a, uint32(K+X<<2)))
	a1 = J
aD:
	b9 = gv + f<<1 + a1<<6
	ef = l - f + 1
aE:
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if gw != 0 {
		goto aF
	}
	eg = ef - 1
	if eg != 0 {
		b9 = b9 + 2
		ef = eg
		goto aE
	}
	if a1 != y {
		a1 = a1 + 1
		goto aD
	}
	if X != au {
		X = X + 1
		goto aC
	}
h:
	i = b8
aG:
	if au <= i {
		goto i
	}
	if y < J {
		goto i
	}
	if l < f {
		goto i
	}
	Y = au
aH:
	gx = *(*int32)(unsafe.Add(a, uint32(K+Y<<2)))
	a2 = J
aI:
	ca = gx + f<<1 + a2<<6
	eh = l - f + 1
aJ:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if gy != 0 {
		goto aK
	}
	ei = eh - 1
	if ei != 0 {
		ca = ca + 2
		eh = ei
		goto aJ
	}
	if a2 != y {
		a2 = a2 + 1
		goto aI
	}
	if i < Y {
		Y = Y - 1
		goto aH
	}
i:
	q = au
aL:
	if y <= J {
		goto j
	}
	if q < i {
		goto j
	}
	if l < f {
		goto j
	}
	Z = J
aM:
	a3 = i
aN:
	gz = *(*int32)(unsafe.Add(a, uint32(K+a3<<2)))
	cb = gz + Z<<6 + f<<1
	ej = l - f + 1
aO:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if gA != 0 {
		goto aP
	}
	ek = ej - 1
	if ek != 0 {
		cb = cb + 2
		ej = ek
		goto aO
	}
	if q != a3 {
		a3 = a3 + 1
		goto aN
	}
	if y != Z {
		Z = Z + 1
		goto aM
	}
j:
	r = J
aQ:
	if y <= r {
		goto k
	}
	if q < i {
		goto k
	}
	if l < f {
		goto k
	}
	aa = y
aR:
	a4 = i
aS:
	gB = *(*int32)(unsafe.Add(a, uint32(K+a4<<2)))
	cc = gB + aa<<6 + f<<1
	el = l - f + 1
aT:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if gC != 0 {
		goto aU
	}
	em = el - 1
	if em != 0 {
		cc = cc + 2
		el = em
		goto aT
	}
	if a4 != q {
		a4 = a4 + 1
		goto aS
	}
	if r < aa {
		aa = aa - 1
		goto aR
	}
k:
	E = y
aV:
	if l <= f {
		goto l
	}
	if q < i {
		goto l
	}
	if E < r {
		goto l
	}
	ab = f
aW:
	a5 = i
aX:
	gD = *(*int32)(unsafe.Add(a, uint32(K+a5<<2)))
	cd = gD + r<<6 + ab<<1
	en = E - r + 1
aY:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if gE != 0 {
		goto aZ
	}
	eo = en - 1
	if eo != 0 {
		cd = cd - -64
		en = eo
		goto aY
	}
	if a5 != q {
		a5 = a5 + 1
		goto aX
	}
	if ab != l {
		ab = ab + 1
		goto aW
	}
l:
	z = f
a0:
	if l <= z {
		goto m
	}
	if q < i {
		goto m
	}
	if E < r {
		goto m
	}
	ac = l
a1:
	a6 = i
a2:
	gF = *(*int32)(unsafe.Add(a, uint32(K+a6<<2)))
	ce = gF + r<<6 + ac<<1
	ep = E - r + 1
a3:
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if gG != 0 {
		goto a4
	}
	eq = ep - 1
	if eq != 0 {
		ce = ce - -64
		ep = eq
		goto a3
	}
	if a6 != q {
		a6 = a6 + 1
		goto a2
	}
	if z < ac {
		ac = ac - 1
		goto a1
	}
m:
	a7 = l
a5:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a8 = 2
	cf = gH << (uint(a8) % 32)
	gI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[52])))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI<<(uint(a8)%32))+uint32(_consts[53])))
	er = gJ * (E - r) << 6
	gK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[54])))
	gL = *(*int32)(unsafe.Add(a, uint32(gK<<(uint(a8)%32))+uint32(_consts[53])))
	es = 7
	et = gL * (q - i) << (uint(es) % 32)
	eu = a7 - z
	gM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[55])))
	gN = *(*int32)(unsafe.Add(a, uint32(gM<<(uint(a8)%32))+uint32(_consts[53])))
	ev = eu * gN << (uint(es) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er*er + et*et + ev*ev
	cg = 0
	if q < i {
		cn = cg
		goto y
	}
	if E < r {
		cn = cg
		goto y
	}
	ew = a7 + 1
	ex = 3
	ey = (ew - z) & ex
	ch = cg
	a9 = i
a6:
	if z <= a7 {
		goto a7
	}
	cm = ch
a8:
	if a9 != q {
		ch = cm
		a9 = a9 + 1
		goto a6
	}
	cn = cm
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	N = *(*int32)(unsafe.Add(a, uint32(gU)+28))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= co {
		goto n
	}
	if A < L {
		goto n
	}
	if n < g {
		goto n
	}
	ae = co
a9:
	gV = *(*int32)(unsafe.Add(a, uint32(N+ae<<2)))
	bc = L
ba:
	cp = gV + g<<1 + bc<<6
	eP = n - g + 1
bb:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if gW != 0 {
		goto bc
	}
	eQ = eP - 1
	if eQ != 0 {
		cp = cp + 2
		eP = eQ
		goto bb
	}
	if bc != A {
		bc = bc + 1
		goto ba
	}
	if ae != av {
		ae = ae + 1
		goto a9
	}
n:
	j = co
bd:
	if av <= j {
		goto o
	}
	if A < L {
		goto o
	}
	if n < g {
		goto o
	}
	af = av
be:
	gX = *(*int32)(unsafe.Add(a, uint32(N+af<<2)))
	bd = L
bf:
	cq = gX + g<<1 + bd<<6
	eR = n - g + 1
bg:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if gY != 0 {
		goto bh
	}
	eS = eR - 1
	if eS != 0 {
		cq = cq + 2
		eR = eS
		goto bg
	}
	if bd != A {
		bd = bd + 1
		goto bf
	}
	if j < af {
		af = af - 1
		goto be
	}
o:
	s = av
bi:
	if A <= L {
		goto p
	}
	if s < j {
		goto p
	}
	if n < g {
		goto p
	}
	ag = L
bj:
	be = j
bk:
	gZ = *(*int32)(unsafe.Add(a, uint32(N+be<<2)))
	cr = gZ + ag<<6 + g<<1
	eT = n - g + 1
bl:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if g0 != 0 {
		goto bm
	}
	eU = eT - 1
	if eU != 0 {
		cr = cr + 2
		eT = eU
		goto bl
	}
	if s != be {
		be = be + 1
		goto bk
	}
	if A != ag {
		ag = ag + 1
		goto bj
	}
p:
	t = L
bn:
	if A <= t {
		goto q
	}
	if s < j {
		goto q
	}
	if n < g {
		goto q
	}
	ah = A
bo:
	bf = j
bp:
	g1 = *(*int32)(unsafe.Add(a, uint32(N+bf<<2)))
	cs = g1 + ah<<6 + g<<1
	eV = n - g + 1
bq:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	if g2 != 0 {
		goto br
	}
	eW = eV - 1
	if eW != 0 {
		cs = cs + 2
		eV = eW
		goto bq
	}
	if bf != s {
		bf = bf + 1
		goto bp
	}
	if t < ah {
		ah = ah - 1
		goto bo
	}
q:
	F = A
bs:
	if n <= g {
		goto r
	}
	if s < j {
		goto r
	}
	if F < t {
		goto r
	}
	ai = g
bt:
	bg = j
bu:
	g3 = *(*int32)(unsafe.Add(a, uint32(N+bg<<2)))
	ct = g3 + t<<6 + ai<<1
	eX = F - t + 1
bv:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if g4 != 0 {
		goto bw
	}
	eY = eX - 1
	if eY != 0 {
		ct = ct - -64
		eX = eY
		goto bv
	}
	if bg != s {
		bg = bg + 1
		goto bu
	}
	if ai != n {
		ai = ai + 1
		goto bt
	}
r:
	B = g
bx:
	if n <= B {
		goto s
	}
	if s < j {
		goto s
	}
	if F < t {
		goto s
	}
	aj = n
by:
	bh = j
bz:
	g5 = *(*int32)(unsafe.Add(a, uint32(N+bh<<2)))
	cu = g5 + t<<6 + aj<<1
	eZ = F - t + 1
bA:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if g6 != 0 {
		goto bB
	}
	e0 = eZ - 1
	if e0 != 0 {
		cu = cu - -64
		eZ = e0
		goto bA
	}
	if bh != s {
		bh = bh + 1
		goto bz
	}
	if B < aj {
		aj = aj - 1
		goto by
	}
s:
	bi = n
bC:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bj = 2
	cv = g7 << (uint(bj) % 32)
	g8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[52])))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8<<(uint(bj)%32))+uint32(_consts[53])))
	e1 = g9 * (F - t) << 6
	ha = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[54])))
	hb = *(*int32)(unsafe.Add(a, uint32(ha<<(uint(bj)%32))+uint32(_consts[53])))
	e2 = 7
	e3 = hb * (s - j) << (uint(e2) % 32)
	e4 = bi - B
	hc = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[55])))
	hd = *(*int32)(unsafe.Add(a, uint32(hc<<(uint(bj)%32))+uint32(_consts[53])))
	e5 = e4 * hd << (uint(e2) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e1*e1 + e3*e3 + e5*e5
	cw = 0
	if s < j {
		cD = cw
		goto z
	}
	if F < t {
		cD = cw
		goto z
	}
	e6 = bi + 1
	e7 = 3
	e8 = (e6 - B) & e7
	cx = cw
	bk = j
bD:
	if B <= bi {
		goto bE
	}
	cC = cx
bF:
	if bk != s {
		cx = cC
		bk = bk + 1
		goto bD
	}
	cD = cC
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cD
	cE = 1
	fp = x + cE
	if fp != am {
		x = fp
		aM = aM + cE
		bS = bS + cE
		goto al
	}
	aw = am
v:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+28))
	bn = bA
bG:
	al = c + bn<<5
	fq = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if fr < fq {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bo < O {
		goto B
	}
	hm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(al)))
	cF = 1
	bp = 0
	fs = bp
	ft = bp
	fu = bp
	fv = bp
	ax = hn
bH:
	ho = *(*int32)(unsafe.Add(a, uint32(hl+ax<<2)))
	cG = ax<<7 | 64
	bq = fs
	br = ft
	bs = fu
	bt = fv
	bu = fq
bI:
	fw = bu << 6
	cH = fw | 32
	cI = fw + (ho + O<<1)
	if (O+bo)&cF != 0 {
		goto bJ
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if ay != 0 {
		goto bK
	}
	fx = bq
	fy = br
	fz = bs
	fA = bt
bL:
	fB = cI + 2
	cJ = fx
	cK = fy
	cL = fz
	cM = fA
	cN = O + cF
bM:
	if O != bo {
		goto bN
	}
	P = cJ
	bx = cK
	by = cL
	bz = cM
bO:
	if bu != fr {
		bq = P
		br = bx
		bs = by
		bt = bz
		bu = bu + 1
		goto bI
	}
	if ax != hm {
		fs = P
		ft = bx
		fu = by
		fv = bz
		ax = ax + 1
		goto bH
	}
	c0 = 1
	c1 = bn << (uint(c0) % 32)
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hp = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = P >> (uint(c0) % 32)
	hq = base.I32_div_s(bz+c3, P)
	*(*uint16)(unsafe.Add(a, uint32(c1+hp))) = uint16(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	hs = base.I32_div_s(c3+by, P)
	*(*uint16)(unsafe.Add(a, uint32(hr+c1))) = uint16(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	hu = base.I32_div_s(c3+bx, P)
	*(*uint16)(unsafe.Add(a, uint32(ht+c1))) = uint16(hu)
	fE = bn + c0
	if fE != aw {
		bn = fE
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aw
	fF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fF)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(fF)+20)) = 96
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	m.T0[hw].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+32)) = 1
	hy = m.G0
	m.G0 = hy + 32
	return
D:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	return
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	h = Q
	goto I
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	o = R
	goto N
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	p = S
	goto S
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	C = T
	goto X
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	w = U
	goto ac
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aH = V
	goto ah
aj:
	f7 = *(*int32)(unsafe.Add(a, uint32(H+aJ<<2)))
	bM = bL
	aK = p
bP:
	do = f7 + w<<1 + aK<<6
	if dn == 0 {
		goto bQ
	}
	bN = do
	dp = w
	dq = bM
	dr = dn
bR:
	ds = bN + 2
	dt = 1
	du = dp + dt
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	dv = dq + base.B2i32(f8 != 0)
	dw = dr - dt
	if dw != 0 {
		bN = ds
		dp = du
		dq = dv
		dr = dw
		goto bR
	}
	dx = ds
	dy = du
	bO = dv
bS:
	if base.B2i32(uint32(dj) < uint32(dm)) == 0 {
		goto bT
	}
	bP = bO
bU:
	if aK != C {
		bM = bP
		aK = aK + 1
		goto bP
	}
	bQ = bP
	goto ak
bQ:
	dx = do
	dy = w
	bO = bM
	goto bS
bT:
	W = dx
	dz = dl - dy
	dA = bO
bV:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aL = 0
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(W+2))))
	dB = 4
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(W+dB))))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(W+6))))
	dC = dA + base.B2i32(f9 != aL) + base.B2i32(ga != aL) + base.B2i32(gb != aL) + base.B2i32(gc != aL)
	dD = dz - dB
	if dD != 0 {
		W = W + 8
		dz = dD
		dA = dC
		goto bV
	}
	bP = dC
	goto bU
C:
	gk = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	if gk <= d4 {
		b = b0
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	if 0 < gl {
		goto bW
	}
	d5 = b0
bX:
	b = d5
	goto a
bY:
	dU = 0
	D = c
	bV = dU
	aV = dU
	dV = x & -2
bZ:
	dW = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if aV < dW {
		goto b0
	}
	bX = bV
	aW = aV
b1:
	dZ = *(*int32)(unsafe.Add(a, uint32(D+60)))
	if aW < dZ {
		goto b2
	}
	aX = bX
	bZ = aW
b3:
	d2 = D - -64
	d3 = dV - 2
	if d3 != 0 {
		D = d2
		bV = aX
		aV = bZ
		dV = d3
		goto bZ
	}
	if x&1 == 0 {
		b = aX
		goto a
	}
	aY = d2
	b0 = aX
	d4 = bZ
	goto C
am:
	if aM != 0 {
		goto bY
	}
	dF = 0
	aY = c
	b0 = dF
	d4 = dF
	goto C
an:
	u = c
	dG = aN
	ao = aN
	dH = x & -4
b4:
	aO = *(*int32)(unsafe.Add(a, uint32(u+120)))
	aP = *(*int32)(unsafe.Add(a, uint32(u+88)))
	aQ = *(*int32)(unsafe.Add(a, uint32(u+56)))
	aR = *(*int32)(unsafe.Add(a, uint32(u+24)))
	gd = base.B2i32(ao < aR)
	if ao < aR {
		goto b5
	}
	ap = ao
b6:
	ge = base.B2i32(ap < aQ)
	if ap < aQ {
		goto b7
	}
	aq = ap
b8:
	gf = base.B2i32(aq < aP)
	if aq < aP {
		goto b9
	}
	ar = aq
ca:
	gg = base.B2i32(ar < aO)
	if ar < aO {
		goto cb
	}
	bT = ar
cc:
	if ao < aR {
		goto cd
	}
	dI = dG
ce:
	if ap < aQ {
		goto cf
	}
	dJ = dI
cg:
	if aq < aP {
		goto ch
	}
	dK = dJ
ci:
	if ar < aO {
		goto cj
	}
	aS = dK
ck:
	dL = u + 128
	dM = dH - 4
	if dM != 0 {
		u = dL
		dG = aS
		ao = bT
		dH = dM
		goto b4
	}
	if x&3 == 0 {
		b = aS
		goto a
	}
	dN = dL
	dO = aS
	dP = bT
	goto ao
b5:
	ap = aR
	goto b6
b7:
	aq = aQ
	goto b8
b9:
	ar = aP
	goto ca
cb:
	bT = aO
	goto cc
cd:
	dI = u
	goto ce
cf:
	dJ = u + 32
	goto cg
ch:
	dK = u - -64
	goto ci
cj:
	aS = u + 96
	goto ck
aq:
	dS = aU
	goto ar
as:
	bU = aT
	goto at
b0:
	bW = *(*int32)(unsafe.Add(a, uint32(D+24)))
	gi = base.B2i32(0 < bW)
	if 0 < bW {
		goto cl
	}
	dX = bV
cm:
	if 0 < bW {
		goto cn
	}
	dY = aV
co:
	bX = dX
	aW = dY
	goto b1
cl:
	dX = D
	goto cm
cn:
	dY = dW
	goto co
b2:
	bY = *(*int32)(unsafe.Add(a, uint32(D+56)))
	gj = base.B2i32(0 < bY)
	if 0 < bY {
		goto cp
	}
	d0 = bX
cq:
	if 0 < bY {
		goto cr
	}
	d1 = aW
cs:
	aX = d0
	bZ = d1
	goto b3
cp:
	d0 = D + 32
	goto cq
cr:
	d1 = dZ
	goto cs
bW:
	d5 = aY
	goto bX
w:
	ee = base.I32_div_s(b3+b6, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ee + 1
	goto x
aB:
	ed = base.I32_div_s(b5+b2, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ed
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ed + 1
	goto x
au:
	if I < a0 {
		goto ct
	}
	d8 = I
cu:
	if d8 < at {
		goto w
	}
	eb = base.B2i32(a0 <= I)
	goto aA
ct:
	d8 = a0
	goto cu
av:
	d9 = at
	goto aw
ay:
	ea = 2
	goto az
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	i = X
	goto aG
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	q = Y
	goto aL
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	r = Z
	goto aQ
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	E = aa
	goto aV
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	z = ab
	goto a0
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	a7 = ac
	goto a5
a7:
	gO = *(*int32)(unsafe.Add(a, uint32(K+a9<<2)))
	ci = ch
	ba = r
cv:
	ez = gO + z<<1 + ba<<6
	if ey == 0 {
		goto cw
	}
	cj = ez
	eA = z
	eB = ci
	eC = ey
cx:
	eD = cj + 2
	eE = 1
	eF = eA + eE
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	eG = eB + base.B2i32(gP != 0)
	eH = eC - eE
	if eH != 0 {
		cj = eD
		eA = eF
		eB = eG
		eC = eH
		goto cx
	}
	eI = eD
	eJ = eF
	ck = eG
cy:
	if base.B2i32(uint32(eu) < uint32(ex)) == 0 {
		goto cz
	}
	cl = ck
cA:
	if ba != E {
		ci = cl
		ba = ba + 1
		goto cv
	}
	cm = cl
	goto a8
cw:
	eI = ez
	eJ = z
	ck = ci
	goto cy
cz:
	ad = eI
	eK = ew - eJ
	eL = ck
cB:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bb = 0
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(ad+2))))
	eM = 4
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(ad+eM))))
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(ad+6))))
	eN = eL + base.B2i32(gQ != bb) + base.B2i32(gR != bb) + base.B2i32(gS != bb) + base.B2i32(gT != bb)
	eO = eK - eM
	if eO != 0 {
		ad = ad + 8
		eK = eO
		eL = eN
		goto cB
	}
	cl = eN
	goto cA
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	j = ae
	goto bd
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	s = af
	goto bi
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	t = ag
	goto bn
br:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	F = ah
	goto bs
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	B = ai
	goto bx
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	bi = aj
	goto bC
bE:
	he = *(*int32)(unsafe.Add(a, uint32(N+bk<<2)))
	cy = cx
	bl = t
cC:
	e9 = he + B<<1 + bl<<6
	if e8 == 0 {
		goto cD
	}
	cz = e9
	fa = B
	fb = cy
	fc = e8
cE:
	fd = cz + 2
	fe = 1
	ff = fa + fe
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	fg = fb + base.B2i32(hf != 0)
	fh = fc - fe
	if fh != 0 {
		cz = fd
		fa = ff
		fb = fg
		fc = fh
		goto cE
	}
	fi = fd
	fj = ff
	cA = fg
cF:
	if base.B2i32(uint32(e4) < uint32(e7)) == 0 {
		goto cG
	}
	cB = cA
cH:
	if bl != F {
		cy = cB
		bl = bl + 1
		goto cC
	}
	cC = cB
	goto bF
cD:
	fi = e9
	fj = B
	cA = cy
	goto cF
cG:
	ak = fi
	fk = e6 - fj
	fl = cA
cI:
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bm = 0
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	fm = 4
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(ak+fm))))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(ak+6))))
	fn = fl + base.B2i32(hg != bm) + base.B2i32(hh != bm) + base.B2i32(hi != bm) + base.B2i32(hj != bm)
	fo = fk - fm
	if fo != 0 {
		ak = ak + 8
		fk = fo
		fl = fn
		goto cI
	}
	cB = fn
	goto cH
B:
	goto B
A:
	goto A
bJ:
	fB = cI
	cJ = bq
	cK = br
	cL = bs
	cM = bt
	cN = O
	goto bM
bK:
	fx = ay + bq
	fy = ay*(O<<7|64) + br
	fz = ay*cH + bs
	fA = ay*cG + bt
	goto bL
bN:
	bv = fB
	bw = cN<<7 + 192
	cO = cJ
	cP = cK
	cQ = cL
	cR = cM
	fC = bo + cF - cN
cJ:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if az != 0 {
		goto cK
	}
	cS = cO
	cT = cP
	cU = cQ
	cV = cR
cL:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(bv+2))))
	if aA != 0 {
		goto cM
	}
	cW = cS
	cX = cT
	cY = cU
	cZ = cV
cN:
	fD = fC - 2
	if fD != 0 {
		bv = bv + 4
		bw = bw + 256
		cO = cW
		cP = cX
		cQ = cY
		cR = cZ
		fC = fD
		goto cJ
	}
	P = cW
	bx = cX
	by = cY
	bz = cZ
	goto bO
cK:
	cS = az + cO
	cT = (bw-128)*az + cP
	cU = az*cH + cQ
	cV = az*cG + cR
	goto cL
cM:
	cW = aA + cS
	cX = aA*bw + cT
	cY = aA*cH + cU
	cZ = aA*cG + cV
	goto cN
}
func Fn23870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, aU, b, aV, T, U, aW, j, aX, f, h, g, D, V, W, aY int32
	var aZ, c, a0, d, a1, u, E, X, v, a2, Y, a3, a4, Z, aa, ab int32
	var F, ac, w, G, H, ad, a5, ae, a6, a7, a8, af, ag, I, a9, ah int32
	var ai, J, aj, ba, bb, ak, bc, al, bd, be, bf, bg, am, bh, K, bi int32
	var bj, bk, bl, bm, bn, bo, bp, n, o, bq, an, ao, x, ap, L, k int32
	var aq, ar, br, as, at, au, y, p, av, aw, bs, ax, ay, az, N, q int32
	var r, bt, aA, aB, z, aC, O, l, aD, aE, bu, aF, aG, aH, A, s int32
	var aI, aJ, bv, aK, aL, aM, P, bw, bx, by, bz, Q, R, bA, bB, B int32
	var bC, aN, bD, bE, bF, aO, bG, aP, aQ, bH, bI, bJ, bK, aR, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var i, e, t, S, aS int64
	var ct, aT float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bH, bJ, bM, bO, bS, bW, bY, b4, b6, cb, cd, cj, cl, cn, cp
	_ = cr
	C = 0
	aU = m.G0
	b = aU - 416
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if T < C {
		goto o
	}
	U = T >> 5
p:
	if U == 0 {
		goto q
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 281474976645120
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aX)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23914328
	f = b + 136
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23910404
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 281474976645120
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(h)
	g = b + 296
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23910404
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = t
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(D)
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = t
	V = b + 8
	W = V | 4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(D)
	Fn23868(m, V, l0, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aZ <= 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23914328
	cn = Fn23597(m, g)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn23597(m, f)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn26714(m, W)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
t:
	m.G0 = b + 416
	return
o:
	U = aV
	goto p
q:
	Fn23643(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		goto t
	}
a:
	return
r:
	c = b + 8
	a0 = m.G0
	d = a0 - 256
	m.G0 = d
	switch l2 {
	case 0:
		u = C
		goto c
	case 1:
		goto u
	default:
	}
	u = 1
c:
	S = *(*int64)(unsafe.Add(a, uint32(c)+72))
	E = base.I32_wrap_i64(int64(uint64(S) >> 16))
	aS = 281470681743360
	if S&aS == aS {
		goto v
	}
	X = base.I32_extend16_s(E)
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+728)) = X
	v = 65535
	a2 = base.B2i32(E&v != v)
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(a2)
	if E&v != v {
		goto x
	}
	Y = -1
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if a3 != 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if a4 <= 0 {
		goto d
	}
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aa < Z {
		goto z
	}
	ab = aa
A:
	w = ab
	G = C
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < H {
		goto B
	}
	ae = b + 136
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if base.B2i32(a6 == 0) == 0 {
		goto C
	}
	I = -1
	if u&1 == 0 {
		goto D
	}
	ah = I
	ai = I
E:
	*(*int64)(unsafe.Add(a, uint32(l1)+712)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = -1
	J = I
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = J
	aj = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if ba == aj {
		goto F
	}
G:
	ak = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(l1)+45)) = uint8(ak)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+203)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+47)) = uint8(bc)
	al = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = G
	am = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = am
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(bh)
	K = am
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = K
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, d+192, c, 256)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	m.T0[bm].(func(*base.Module, int32, int32, int32))(m, d+128, c, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bo == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = -1
	Fn26696(m, l1+372)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(bV)
K:
	bW = Fn26720(m, l1+520, d+192)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn26720(m, l1+648, d+128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+404)))
	if b0 == 1 {
		goto L
	}
	Fn26696(m, l1+172)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn26696(m, l1+300)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
M:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if ch == 1 {
		goto N
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if ci == 1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
h:
	cj = Fn26714(m, d+128)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn26714(m, d+192)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.G0 = d + 256
	goto s
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	u = a1
	goto c
v:
	X = -1
	goto w
x:
	Y = base.I32_extend16_s(base.I32_wrap_i64(S))
	goto y
d:
	F = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ac != 0 {
		w = F
		G = ac
		goto e
	}
	w = F
	G = base.B2i32(F == 0)
	goto e
z:
	ab = Z
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l1)+712)) = 0
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = H
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	J = a5 + H
	goto f
C:
	if u&1 == 0 {
		goto P
	}
	af = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = af
	aT = float64(0)
Q:
	ag = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = ag
	*(*float64)(unsafe.Add(a, uint32(l1)+712)) = aT
	J = ag
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = w
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = a7
	ct = Fn23620(m, ae)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aT = ct
	goto Q
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ah = w
	ai = a9
	goto E
F:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bb == 0 {
		ak = aj
		goto H
	}
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = al
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if be != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 1
		K = -1
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+96))
	K = bg
	goto g
J:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+116))
	n = d + 192
	o = 0
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if an < o {
		goto R
	}
	ao = an >> 5
S:
	if ao <= 0 {
		N = o
		goto i
	}
	x = o
	ap = o
	L = o
T:
	k = Fn26731(m, n, L)
	a = m.M
	switch ap - 1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	aq = 39
	y = base.B2i32(k == aq)
	p = x + base.B2i32(k != aq)
j:
	if uint32(k) < 65536 {
		goto X
	}
	av = 2
Y:
	aw = av + L
	bs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if ax < 0 {
		goto Z
	}
	ay = ax >> 5
aa:
	if aw < ay {
		x = p
		ap = y
		L = aw
		goto T
	}
	az = 1
	if uint32(az) < uint32(y-az) {
		N = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	N = p
i:
	q = d + 128
	r = 0
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if aA < r {
		goto ab
	}
	aB = aA >> 5
ac:
	if aB <= 0 {
		P = r
		goto k
	}
	z = r
	aC = r
	O = r
ad:
	l = Fn26731(m, q, O)
	a = m.M
	switch aC - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	aD = 39
	A = base.B2i32(l == aD)
	s = z + base.B2i32(l != aD)
l:
	if uint32(l) < 65536 {
		goto ah
	}
	aI = 2
ai:
	aJ = aI + O
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if aK < 0 {
		goto aj
	}
	aL = aK >> 5
ak:
	if aJ < aL {
		z = s
		aC = A
		O = aJ
		goto ad
	}
	aM = 1
	if uint32(aM) < uint32(A-aM) {
		P = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	P = s
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = bp + N + P
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	m.T0[bx].(func(*base.Module, int32, int32, int32))(m, d - -64, c, 1024)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(d)+68)))
	if Q < 0 {
		goto al
	}
	R = Q >> 5
am:
	switch R - 1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	aR = Fn26712(m, d, d - -64, 1, R-2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26722(m, l1+372, aR)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn26714(m, aR)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = bR
	bS = Fn26714(m, d - -64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto K
R:
	ao = bq
	goto S
m:
	y = au
	p = x + 1
	goto j
W:
	if k == 39 {
		goto ap
	}
	at = 3
aq:
	au = at
	goto m
V:
	br = base.B2i32(k != 39)
	if k != 39 {
		goto ar
	}
	as = 3
as:
	y = as
	p = x + br
	goto j
U:
	if k != 39 {
		goto at
	}
	ar = 0
au:
	au = ar
	goto m
at:
	ar = 2
	goto au
ar:
	as = 2
	goto as
ap:
	at = 2
	goto aq
X:
	av = 1
	goto Y
Z:
	ay = bs
	goto aa
ab:
	aB = bt
	goto ac
n:
	A = aH
	s = z + 1
	goto l
ag:
	if l == 39 {
		goto av
	}
	aG = 3
aw:
	aH = aG
	goto n
af:
	bu = base.B2i32(l != 39)
	if l != 39 {
		goto ax
	}
	aF = 3
ay:
	A = aF
	s = z + bu
	goto l
ae:
	if l != 39 {
		goto az
	}
	aE = 0
aA:
	aH = aE
	goto n
az:
	aE = 2
	goto aA
ax:
	aF = 2
	goto ay
av:
	aG = 2
	goto aw
ah:
	aI = 1
	goto ai
aj:
	aL = bv
	goto ak
ao:
	B = l1 + 372
	bC = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if Q&2 != 0 {
		goto aB
	}
	aN = bC
aC:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if bD == 39 {
		goto aD
	}
	bJ = Fn26720(m, B, d - -64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
an:
	bA = Fn26720(m, l1+372, d - -64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
al:
	R = bz
	goto am
aB:
	aN = d + 70
	goto aC
aD:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bE&1 != 0 {
		goto aE
	}
aF:
	aO = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+376)))
	if aP < aO {
		goto aG
	}
	aQ = aP >> 5
aH:
	bH = Fn26711(m, B, aO, aQ, 23914246, 0, -1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
aE:
	bF = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(bF)
	goto aF
aG:
	aQ = bG
	goto aH
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	m.T0[b2].(func(*base.Module, int32, int32, int32))(m, d - -64, c, 768)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn26722(m, l1+172, d - -64)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn26714(m, d - -64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	m.T0[b9].(func(*base.Module, int32, int32, int32))(m, d - -64, c, 512)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn26722(m, l1+300, d - -64)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn26714(m, d - -64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 2
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 3
	goto h
}
func Fn23915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, a2, b, a3, j, C, aj, a4, D, ak, a5, a6, a7, a8, n, s int32
	var a9, al, E, F, ba, am, h, t, bb, G, c, bc, H, bd, be, bf int32
	var bg, o, I, an, bh, bi, bj, bk, bl, J, ao, K, u, bm, L, ap int32
	var aq, d, bn, ar, v, bo, N, bp, bq, br, bs, p, O, as, bt, bu int32
	var bv, bw, bx, P, Q, w, by, at, au, R, S, bz, e, av, bA, x int32
	var bB, T, U, q, aw, ax, r, V, bC, y, ay, W, bD, bE, X, Y int32
	var Z, az, aA, aB, aC, aD, aE, aF, aa, z, aG, aH, aI, aJ, ab, ac int32
	var ad, aK, bF, bG, k, A, B, f, bH, bI, aL, aM, ae, aN, aO, bJ int32
	var aP, bK, bL, af, aQ, bM, bN, bO, bP, aR, i, bQ, l, aS, bR, ag int32
	var aT, aU, aV, aW, aX, bS, ah, bT, ai, bU, aY, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, aZ, df, dg int32
	var dh, a0, di, dj, dk, dl, dm int32
	var a1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, bh, bj, bt, bv, bV, bX, bZ, b1, b3, b5, b7, b9, cb, cd, cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ch, cj, cl, cn, cp, cr, ct, cv, cx, cz, cB, cD, cF, cH, cJ, cL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cN, cP, cR, cT, cV, cX, cZ, c1, c3, c5, c7, c9, db, dd, dl
	g = 0
	a2 = m.G0
	b = a2 - 688
	m.G0 = b
	a3 = m.G0
	j = a3 - 16
	m.G0 = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if aj&17 != 0 {
		D = g
		goto d
	}
	if aj&2 != 0 {
		D = C + 6
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = a4
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D + ak<<1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = Fn26703(m, b+624, 0, j+12, a5-ak)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a7
	m.G0 = j + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+628)))
	if n < 0 {
		goto s
	}
	s = n >> 5
t:
	if s <= 0 {
		h = g
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+640))
	if n&2 != 0 {
		goto u
	}
	al = a9
v:
	E = al
	F = g
w:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if ba == 45 {
		h = F
		goto e
	}
	am = F + 1
	if s != am {
		E = E + 2
		F = am
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
f:
	dl = Fn26714(m, b+624)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.G0 = b + 688
	return
y:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+576)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b + 577
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = t
	if n&17 != 0 {
		G = t
		goto g
	}
	if n&2 != 0 {
		G = b + 630
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+640))
	G = bb
g:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = G
	c = b + 16
	bc = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	H = *(*int32)(unsafe.Add(a, uint32(b+564)))
	if H == 0 {
		goto z
	}
	if h < -1 {
		goto h
	}
	if 1&base.B2i32(h == -1) != 0 {
		goto h
	}
	if h != -1 {
		o = h
		I = 8
		goto A
	}
	bf = Fn26959(m, H)
	a = m.M
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = bf
	I = bg
A:
	if o <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	an = I | -32
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 0
i:
	bh = Fn25470(m, b+568, c, b+508)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn26714(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	J = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if J == 26 {
		a0 = 65811
		goto j
	}
	ao = 0
	if ao < J {
		a0 = J
		goto j
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = b + 517
	*(*uint16)(unsafe.Add(a, uint32(b)+516)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = K
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+628)))
	if u&17 != 0 {
		L = ao
		goto k
	}
	if u&2 != 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+640))
	L = bm
k:
	ap = 1
	aq = h + ap
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = L + aq<<(uint(ap)%32)
	d = b + 16
	bn = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if u < 0 {
		goto E
	}
	ar = u >> 5
F:
	v = ar - aq
	bo = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	N = *(*int32)(unsafe.Add(a, uint32(b+500)))
	if N == 0 {
		goto G
	}
	if v < -1 {
		goto l
	}
	if 1&base.B2i32(v == -1) != 0 {
		goto l
	}
	if v != -1 {
		p = v
		O = 8
		goto H
	}
	br = Fn26959(m, N)
	a = m.M
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	p = br
	O = bs
H:
	if p <= 1023 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	as = O | -32
J:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + 0
m:
	bt = Fn25470(m, b+508, d, b+504)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn26714(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	P = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if P == 26 {
		aZ = 65811
		goto n
	}
	if 0 < P {
		aZ = P
		goto n
	}
	Q = 0
K:
	w = b + 16 + Q
	by = 17
	*(*uint8)(unsafe.Add(a, uint32(w)+10)) = uint8(by)
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(w))) = 23905156
	au = Q + 12
	if au != 480 {
		Q = au
		goto K
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+568))
	bz = m.G0
	e = bz - 32
	m.G0 = e
	av = b + 504
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if R < bA {
		i = g
		goto b
	}
	x = e + 8
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	if S == 0 {
		goto L
	}
	bB = Fn28022(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bB
M:
	a1 = *(*int64)(unsafe.Add(a, uint32(x)))
	T = 24
	U = R
N:
	q = e + 24
	aw = T + U
	ax = 2
	r = base.I32_div_s(aw, ax)
	V = *(*int32)(unsafe.Add(a, uint32(r<<(uint(ax)%32))+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V == 0 {
		goto O
	}
	bC = Fn28022(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bC
P:
	*(*int64)(unsafe.Add(a, uint32(e))) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a1
	y = 0
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if y < W {
		goto Q
	}
	aH = y
R:
	if aH < ay {
		goto S
	}
	aI = y
T:
	aJ = aI
U:
	ab = aJ
V:
	if ab < 0 {
		goto W
	}
	if ab == 0 {
		goto X
	}
	ac = r
	ad = U
Y:
	if ad < ac {
		T = ac
		U = ad
		goto N
	}
	i = g
b:
	m.G0 = e + 32
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bQ <= 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
o:
	bX = Fn23502(m, b+484)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn23502(m, b+472)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn23502(m, b+460)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn23502(m, b+448)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn23502(m, b+436)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn23502(m, b+424)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn23502(m, b+412)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn23502(m, b+400)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn23502(m, b+388)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn23502(m, b+376)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn23502(m, b+364)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn23502(m, b+352)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn23502(m, b+340)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn23502(m, b+328)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn23502(m, b+316)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn23502(m, b+304)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn23502(m, b+292)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn23502(m, b+280)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn23502(m, b+268)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn23502(m, b+256)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn23502(m, b+244)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn23502(m, b+232)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn23502(m, b+220)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn23502(m, b+208)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn23502(m, b+196)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn23502(m, b+184)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn23502(m, b+172)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn23502(m, b+160)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn23502(m, b+148)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn23502(m, b+136)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn23502(m, b+124)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = Fn23502(m, b+112)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn23502(m, b+100)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = Fn23502(m, b+88)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = Fn23502(m, b+76)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn23502(m, b - -64)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn23502(m, b+52)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = Fn23502(m, b+40)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = Fn23502(m, b+16|12)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = Fn23502(m, b+16)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
aa:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+516)))
	if df == 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Fn25474(m, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
p:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if di == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+568))
	Fn25474(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto f
e:
	if h != s {
		goto y
	}
	goto x
s:
	s = a8
	goto t
u:
	al = b + 630
	goto v
z:
	bd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bd)
	goto i
h:
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(be)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
B:
	an = I&31 | o<<5
	goto C
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	goto p
D:
	L = b + 630
	goto k
E:
	ar = bn
	goto F
G:
	bp = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bp)
	goto m
l:
	bq = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto m
I:
	as = O&31 | p<<5
	goto J
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aZ
	goto aa
L:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	goto M
X:
	if uint32(aw+3) < 2 {
		i = g
		goto b
	}
	aK = r << 2
	bF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[57])))
	bG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[58])))
	k = bF - bG
	if k <= 40 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 15
	i = k
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto P
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	X = ay
	Y = bD
	Z = bE
	az = y
	aA = W
ac:
	if X == 0 {
		goto ad
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aC = base.I32_extend8_s(aB)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aE = base.I32_extend8_s(aD)
	if aE < aC {
		goto ae
	}
	aF = az
af:
	if aC < aE {
		goto ag
	}
	aa = aF
ah:
	if aB != aD {
		aJ = aa
		goto U
	}
	z = 1
	aG = aA - z
	if aG != 0 {
		X = X - z
		Y = Y + z
		Z = Z + z
		az = aa
		aA = aG
		goto ac
	}
	aH = W
	goto R
ad:
	ab = 1
	goto V
ae:
	aF = 1
	goto af
ag:
	aa = -1
	goto ah
S:
	aI = -1
	goto T
W:
	ac = T
	ad = r + 1
	goto Y
ab:
	if k <= 0 {
		i = k
		goto b
	}
	A = g
ai:
	B = b + 16 + A*12
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(A)
	*(*uint8)(unsafe.Add(a, uint32(B)+10)) = uint8(r)
	f = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if f != 0 {
		goto aj
	}
ak:
	aR = A + 1
	if aR != k {
		A = aR
		goto ai
	}
	i = k
	goto b
aj:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Fn24939(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < aL {
		goto al
	}
am:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bM != 0 {
		goto an
	}
ao:
	Fn24939(m, f)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 0
	goto ak
al:
	aM = 0
	ae = aM
	aN = aM
	aO = aL
ap:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(bJ+ae)))
	if aP != 0 {
		goto aq
	}
	af = aO
ar:
	aQ = aN + 1
	if aQ < af {
		ae = ae + 4
		aN = aQ
		aO = af
		goto ap
	}
	goto am
aq:
	Fn24939(m, aP)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = bL
	goto ar
an:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn25474(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ao
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
	goto o
as:
	l = b + 16
	aS = i
at:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l)+10)))
	if ag == -1 {
		goto au
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aT != 0 {
		goto av
	}
	aW = -1
	if ag < 0 {
		ah = aW
		goto q
	}
	aX = int32(*(*int16)(unsafe.Add(a, uint32(l)+8)))
	if aX < 0 {
		ah = aW
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[58])))
	ah = bS + aX
q:
	bT = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[59])))
	ai = bT
r:
	bU = Fn28015(m, bR, ai)
	a = m.M
	if bU != 0 {
		goto aw
	}
	bV = Fn23494(m, l1+16, l)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto o
Z:
	if i <= 0 {
		goto c
	}
	goto as
au:
	ai = 9357320
	goto r
av:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	if aU != 0 {
		goto ax
	}
	aV = 9357320
ay:
	ai = aV
	goto r
ax:
	aV = aU
	goto ay
aw:
	aY = aS - 1
	if aY != 0 {
		l = l + 12
		aS = aY
		goto at
	}
	goto c
	goto c
}
func Fn23930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bu, c, aj, bv, bw, bx, by, bz, f, ak, bA, h, bB, b, al, D int32
	var E, bC, t, bD, g, am, an, bE, bF, ao, ap, bG, F, G, u, aq int32
	var H, I, bH, n, bI, bJ, ar, as, o, j, bK, bL, i, bM, at, d int32
	var bN, J, bO, v, au, av, bP, aw, ax, ay, K, bQ, L, k, bR, N int32
	var az, O, aA, bS, P, w, Q, aB, aC, aD, s, bT, aE, R, bU, aF int32
	var aG, aH, aI, bV, S, x, aJ, bW, bX, bY, p, T, bZ, aK, aL, b0 int32
	var aM, b1, b2, b3, b4, aN, b5, b6, b7, y, e, l, b8, b9, aO, aP int32
	var ca, cb, cc, cd, ce, cf, cg, aQ, aR, ch, U, aS, aT, ci, aU, aV int32
	var cj, V, aW, aX, ck, cl, z, cm, aY, aZ, W, a0, cn, a1, co, cp int32
	var X, a2, cq, cr, cs, a3, a4, Y, a5, a6, ct, Z, cu, cv, cw, cx int32
	var aa, a7, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, a8, a9, ab int32
	var ba, bb, cJ, bc, cK, cL, ac, bd, cM, cN, cO, be, cP, cQ, cR, bf int32
	var bg, ad, bh, bi, cS, bj, cT, cU, ae, bk, cV, cW, cX, bl, bm, af int32
	var bn, bo, cY, ag, cZ, c0, c1, c2, ah, bp, c3, c4, c5 int32
	var bq, r, c6, c7, c8, br, bs, bt, c9, da, q, A, db, dc, dd, de float64
	var df, dg, dh, di, ai, B, C float64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	_, _, _, _ = bW, b2, b6, cF
	bu = m.G0
	c = bu - 208
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	m.T0[bw].(func(*base.Module, int32, int32, int32, int32))(m, aj, l1, l2, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < by {
		goto f
	}
	Fn23638(m, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = c + 88
	ak = l0 + 4
	bq = Fn23620(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	h = l2 + 96
	bB = m.G0
	b = bB - 240
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if al <= 0 {
		n = 0
		goto g
	}
	r = base.F64_mul(base.F64_abs(bq), float64(1.0000000000000002))
	D = 0
	E = al - 1
o:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	t = *(*int32)(unsafe.Add(a, uint32(bC+D)))
	c6 = *(*float64)(unsafe.Add(a, uint32(t)+104))
	bD = *(*int32)(unsafe.Add(a, uint32(t+4)+8))
	g = *(*int32)(unsafe.Add(a, uint32(bD)))
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if an == am {
		goto p
	}
	bF = Fn28015(m, an, 8448819)
	a = m.M
	if bF != 0 {
		q = r
		goto h
	}
	if base.F64_lt(r, float64(0)) != 0 {
		goto q
	}
	br = r
r:
	bs = base.F64_add(br, float64(0.5))
	if base.F64_gt(bs, float64(17)) != 0 {
		goto s
	}
	bt = bs
t:
	ao = base.I32_trunc_sat_f64_s(bt) << 3
	c9 = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[60])))
	da = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[61])))
	q = base.F64_mul(base.F64_add(c9, da), float64(0.5))
h:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if ap != 0 {
		goto u
	}
	dd = *(*float64)(unsafe.Add(a, uint32(g)+160))
	de = *(*float64)(unsafe.Add(a, uint32(g)+152))
	C = base.F64_div(base.F64_mul(q, dd), de)
c:
	if base.F64_ge(C, c6) != 0 {
		n = t
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto o
	}
	n = t
g:
	if h == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if bI != 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+120))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(n)+116)))
	if ar < 0 {
		goto v
	}
	as = ar >> 5
w:
	if 0 < as {
		goto x
	}
	y = b + 112
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	e = b + 208
	l = b + 112
	b8 = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b9 == 9 {
		goto y
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l)+21)))
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cc
z:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cd
	dq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(h))) = ds
d:
	Fn25048(m, b - -64, n+4, bq, h, l3)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn23495(m, b, n+176, l3)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cg
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ch)
	U = b + 80
	if U == aQ {
		goto A
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
i:
	dt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = dt
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aV
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(f)+72)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	V = b + 20
	if V == aU {
		goto B
	}
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
j:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = cl
	du = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = du
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	Fn24939(m, z)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < aY {
		goto C
	}
D:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cq != 0 {
		goto E
	}
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < a3 {
		goto G
	}
H:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if cy != 0 {
		goto I
	}
J:
	m.G0 = b + 240
	cB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cB {
		goto k
	}
	Fn23495(m, c+8, c+144, l3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn23673(m, c+76, c+8, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn23496(m, l2+336, c+76)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn23502(m, c+76)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn24939(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < a8 {
		goto K
	}
L:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cM != 0 {
		goto M
	}
N:
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < be {
		goto k
	}
	Fn23929(m, c+88|4, l1, l2, be)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
k:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	Fn24939(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if 0 < bf {
		goto O
	}
P:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if cV != 0 {
		goto Q
	}
R:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < bl {
		goto S
	}
T:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if c3 == 0 {
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Fn25474(m, c4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
f:
	m.G0 = c + 208
	return
a:
	return
b:
	C = B
	goto c
U:
	df = *(*float64)(unsafe.Add(a, uint32(g)+168))
	dg = *(*float64)(unsafe.Add(a, uint32(g)+152))
	dh = *(*float64)(unsafe.Add(a, uint32(g)+160))
	di = *(*float64)(unsafe.Add(a, uint32(g)+176))
	ai = base.F64_sub(base.F64_mul(base.F64_add(r, df), base.F64_div(dg, dh)), di)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+184)))
	if bH != 1 {
		B = ai
		goto b
	}
	if base.F64_eq(ai, float64(0)) != 0 {
		goto V
	}
	B = base.F64_div(float64(1), ai)
	goto b
p:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if bE == 0 {
		goto U
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(g)+152))
	c8 = *(*float64)(unsafe.Add(a, uint32(g)+160))
	q = base.F64_div(base.F64_mul(r, c7), c8)
	goto h
q:
	br = base.F64_neg(r)
	goto r
s:
	bt = float64(17)
	goto t
u:
	bG = Fn28015(m, ap, 8448819)
	a = m.M
	if bG != 0 {
		B = q
		goto b
	}
	if base.F64_lt(q, float64(0)) != 0 {
		goto W
	}
	A = q
X:
	if base.F64_ge(A, float64(55.8)) != 0 {
		B = float64(17)
		goto b
	}
	F = 18
	G = am
Y:
	u = int32(uint32(F+G) >> 1)
	db = *(*float64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[60])))
	if base.F64_lt(A, db) == 0 {
		goto Z
	}
	H = u
	I = G
aa:
	if I < H {
		F = H
		G = I
		goto Y
	}
ab:
	C = base.F64_convert_i32_u(u)
	goto c
W:
	A = base.F64_neg(q)
	goto X
Z:
	aq = u + 1
	dc = *(*float64)(unsafe.Add(a, uint32(aq<<3)+uint32(_consts[60])))
	if base.F64_gt(A, dc) == 0 {
		goto ab
	}
	H = F
	I = aq
	goto aa
V:
	C = math.Float64frombits(uint64(0x7ff0000000000000))
	goto c
v:
	as = bJ
	goto w
x:
	o = b + 208
	j = Fn26707(m, b+144, n+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = m.G0
	i = bL - 80
	m.G0 = i
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 23944392
	d = i + 16
	bN = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	J = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if J == 0 {
		goto ad
	}
	v = Fn26959(m, J)
	a = m.M
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if v <= 1023 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	av = au | -32
af:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + 1
ag:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aw = 1
	ax = bP & aw
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ay&aw != 0 {
		goto ah
	}
	if ax != 0 {
		goto ai
	}
	K = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = base.I32_extend16_s(ay)
	if L < K {
		goto aj
	}
	k = L >> 5
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if L&2 != 0 {
		goto al
	}
	N = bR
am:
	az = 0
	if az < k {
		goto an
	}
	O = az
ao:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if aA&1 != 0 {
		goto ap
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = base.I32_extend16_s(aA)
	if P < 0 {
		goto aq
	}
	w = P >> 5
ar:
	if K < w {
		goto as
	}
	Q = w
at:
	aB = w - Q
	if k < aB {
		goto au
	}
	aC = aB
av:
	aD = 0
	if aD <= k {
		goto aw
	}
	s = aD
ax:
	if N == 0 {
		goto ay
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = k & (k >> 31) << 1
	R = N + aE
	if O < 0 {
		goto az
	}
	aF = O
aA:
	if aF != s {
		goto aB
	}
	aG = 1
	if s == 0 {
		S = aG
		goto l
	}
	if P&2 != 0 {
		goto aC
	}
	aH = bT
aD:
	aI = Q<<1 + aH
	if aI == R {
		S = aG
		goto l
	}
	bV = Fn26970(m, aI, R, s)
	a = m.M
	S = base.B2i32(bV == 0)
l:
	x = S
e:
	aJ = base.B2i32(x == 0)
aE:
	bW = Fn26714(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bY
	if aJ != 0 {
		goto m
	}
	p = i + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(T)
	if aK < T {
		goto aF
	}
	aL = aK >> 5
aG:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aL
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b0 + 20
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	Fn23890(m, p, o, l3)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
n:
	m.G0 = i + 80
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b5
	dj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(h))) = dl
	b6 = Fn26714(m, j)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto d
ac:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	goto n
ad:
	bO = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bO)
	goto ag
ae:
	av = au&31 | v<<5
	goto af
m:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto n
ai:
	b2 = Fn26714(m, d)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b4
	goto m
ah:
	aJ = base.B2i32(ax == 0)
	goto aE
aj:
	k = bQ
	goto ak
al:
	N = i + 22
	goto am
an:
	O = k
	goto ao
ap:
	x = 0
	goto e
aq:
	w = bS
	goto ar
as:
	Q = K
	goto at
au:
	aC = k
	goto av
aw:
	s = aC
	goto ax
ay:
	x = base.B2i32(s == 0)
	goto e
az:
	bU = Fn26959(m, R+aE)
	a = m.M
	aF = bU
	goto aA
aB:
	x = 0
	goto e
aC:
	aH = j + 6
	goto aD
aF:
	aL = bZ
	goto aG
y:
	dm = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dp
	goto z
A:
	aS = c + 108
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS
	aT = aR << 2
	if aT == 0 {
		goto i
	}
	base.MemoryCopy(m, aS, U, aT)
	goto i
B:
	aW = c + 164
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aW
	aX = aV << 2
	if aX == 0 {
		goto j
	}
	base.MemoryCopy(m, aW, V, aX)
	goto j
C:
	aZ = 0
	W = z
	a0 = aY
aH:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(cn+W)))
	if a1 != 0 {
		goto aI
	}
	X = a0
aJ:
	a2 = aZ + 1
	if a2 < X {
		aZ = a2
		W = W + 4
		a0 = X
		goto aH
	}
	goto D
aI:
	Fn24939(m, a1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = cp
	goto aJ
E:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto F
G:
	a4 = 0
	Y = a4
	a5 = a3
	a6 = a4
aK:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(ct+Y)))
	if Z != 0 {
		goto aL
	}
	aa = a5
aM:
	a7 = a6 + 1
	if a7 < aa {
		Y = Y + 4
		a5 = aa
		a6 = a7
		goto aK
	}
	goto H
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.T0[cv].(func(*base.Module, int32))(m, Z)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aa = cx
	goto aM
I:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn25474(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto J
K:
	a9 = 0
	ab = a9
	ba = a8
	bb = a9
aN:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(cJ+ab)))
	if bc != 0 {
		goto aO
	}
	ac = ba
aP:
	bd = bb + 1
	if bd < ac {
		ab = ab + 4
		ba = ac
		bb = bd
		goto aN
	}
	goto L
aO:
	Fn24939(m, bc)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = cL
	goto aP
M:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn25474(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto N
O:
	bg = 0
	ad = bg
	bh = bf
	bi = bg
aQ:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bj = *(*int32)(unsafe.Add(a, uint32(cS+ad)))
	if bj != 0 {
		goto aR
	}
	ae = bh
aS:
	bk = bi + 1
	if bk < ae {
		ad = ad + 4
		bh = ae
		bi = bk
		goto aQ
	}
	goto P
aR:
	Fn24939(m, bj)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ae = cU
	goto aS
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	Fn25474(m, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto R
S:
	bm = 0
	af = bm
	bn = bm
	bo = bl
aT:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(cY+af)))
	if ag != 0 {
		goto aU
	}
	ah = bo
aV:
	bp = bn + 1
	if bp < ah {
		af = af + 4
		bn = bp
		bo = ah
		goto aT
	}
	goto T
aU:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	m.T0[c0].(func(*base.Module, int32))(m, ag)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ah = c2
	goto aV
}
func Fn24590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, aH, b, Q, aI, R, S, z, T, A, U, aJ, V, W, aK, aL int32
	var X, s, B, C, aM, aN, Y, Z, t, u, aa, ab, ac, aO, aP, ad int32
	var aQ, aR, ae, h, i, l, n, o, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var af, D, E, a0, a1, a2, a3, ag, c, f, j, d, e, r, F, a4 int32
	var a5, ah, G, ai, a6, aj, a7, ak, a8, H, a9, p, al, I, J, ba int32
	var am, v, K, L, an, ao, bb, bc, bd, be, bf, bg, ap, q, N, w int32
	var aq, ar, as, at, au, av, aw, bh, bi, bj, bk, bl, bm, x, ax, bn int32
	var ay, bo, az, aA, aB, aC, bp, y, aD, bq, br, O, bs, P, bt, bu int32
	var bv, bw, bx, by, bz, k int32
	var aE, aF, aG int64
	_, _, _, _, _, _ = bd, bf, bj, bl, bw, by
	g = 0
	aH = m.G0
	b = aH - 960
	m.G0 = b
	if base.B2i32(l1 == l3)&base.B2i32(l2 == l4) != 0 {
		k = g
		goto b
	}
	if l2 < 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	if l4 == l2 {
		k = g
		goto b
	}
	t = l2
e:
	u = 1
	aa = l3 + l4<<(uint(u)%32)
	ab = l1 + l2<<(uint(u)%32)
	ac = l0 + 8
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	ad = int32(uint32(aP)>>(uint(u)%32)) & u
	if t != 0 {
		h = t
		i = ad
		l = ac
		n = ab
		o = aa
		goto f
	}
	c = 0
	f = ad
	j = ac
	d = ab
	e = aa
c:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if F < 0 {
		p = r
		goto d
	}
	if l2 != c {
		goto k
	}
l:
	if l4 != c {
		goto m
	}
n:
	ah = r + 56
	G = c << 1
	ai = l1 + G
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	if 0 <= l2 {
		goto o
	}
	ak = -1
	a8 = Fn24367(m, aj, ah, F, ai, ak, l3+G, ak)
	a = m.M
	H = a8
p:
	if H != -2 {
		x = H
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	p = a9
d:
	al = 1
	I = c << (uint(al) % 32)
	J = l1 + I
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ba&al == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+860)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+852)) = uint8(f)
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = ap
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+512)) = uint8(q)
	N = 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 520
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = w
	aq = 23944864
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ar
	as = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = as
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+952)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(w)+24))
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+892)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e
	aw = l3 + I
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l3
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(at)
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	bh = Fn24563(m, b+480, b, p, l5)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn25123(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn25123(m, b+480)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	x = bh
g:
	if x != 0 {
		k = x
		goto b
	}
	ax = 0
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if ay < 61440 {
		k = ax
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bo {
		k = ax
		goto b
	}
	az = 1
	aA = c << (uint(az) % 32)
	aB = l3 + aA
	aC = l1 + aA
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	if ay&az == 0 {
		goto r
	}
	O = Fn24592(m, b+480, y, aC, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	P = Fn24592(m, b, y, aB, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn24591(m, y, O, P)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 23936688
	bw = Fn26714(m, P+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 23936688
	by = Fn26714(m, O+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = bu
b:
	m.G0 = b + 960
	return k
f:
	if l2 != h {
		goto s
	}
t:
	if l4 == h {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l3+h<<1))))
	aY = Fn24247(m, aW, aX, i)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		c = h
		f = i
		j = l
		d = n
		e = o
		goto c
	}
v:
	if h < 2 {
		goto w
	}
	af = 1
	D = h<<(uint(af)%32) + l1 - 2
	E = h + af
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	a2 = Fn24247(m, a0, a1, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto y
	}
	ag = E - 1
	if 3 <= ag {
		D = D - 2
		E = ag
		goto x
	}
	c = 0
	f = i
	j = l
	d = n
	e = o
	goto c
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	ae = 1
	c = g
	f = int32(uint32(aR)>>(uint(ae)%32)) & ae
	j = l0 + 8
	d = g
	e = g
	goto c
h:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if Q != aI {
		goto z
	}
	R = 2
	S = g
	z = l3 + R
	T = Q
	A = l1 + R
A:
	if T&65535 == 0 {
		k = g
		goto b
	}
	U = S + 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	W = 2
	if V == aJ {
		S = U
		z = z + W
		T = V
		A = A + W
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	X = 1
	h = U
	i = int32(uint32(aL)>>(uint(X)%32)) & X
	l = l0 + 8
	n = 0
	o = g
	goto f
i:
	s = g
	B = l1
	C = l3
B:
	if l4 == s {
		goto C
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aM != aN {
		t = s
		goto e
	}
	Y = 2
	Z = s + 1
	if l2 != Z {
		s = Z
		B = B + Y
		C = C + Y
		goto B
	}
	goto j
C:
	t = l4
	goto e
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l1+h<<1))))
	aU = Fn24247(m, aS, aT, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto v
	}
	goto t
a:
	return 0
u:
	c = l4
	f = i
	j = l
	d = n
	e = o
	goto c
w:
	c = 0
	f = i
	j = l
	d = n
	e = o
	goto c
y:
	c = E - 2
	f = i
	j = l
	d = n
	e = o
	goto c
k:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+c<<1))))
	if 383 < uint32(a4) {
		p = r
		goto d
	}
	goto l
m:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l3+c<<1))))
	if 383 < uint32(a5) {
		p = r
		goto d
	}
	goto n
o:
	a7 = Fn24367(m, aj, ah, F, ai, l2-c, l3+G, l4-c)
	a = m.M
	H = a7
	goto p
q:
	*(*uint8)(unsafe.Add(a, uint32(b)+852)) = uint8(f)
	am = -1
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = am
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aE
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+512)) = uint8(v)
	K = 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+860)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 520
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = L
	an = 23944792
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = l3 + I
	bb = Fn24563(m, b+480, b, p, l5)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn24238(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn24238(m, b+480)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = bb
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aC
	aD = 23936556
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = aD
	aG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	bq = Fn24591(m, y, b+480, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	k = bq
	goto b
}
func Fn24850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	a := m.M
	var aZ, k, a0, i, a1, V, a2, l, a3, G, a4, s, W, X, a5, a6 int32
	var a7, a8, a9, b, ba, Y, bb, c, bc, H, bd, t, Z, aa, be, ab int32
	var u, bf, bg, bh, bi, bj, f, ac, ad, bk, bl, ae, bm, bn, bo, bp int32
	var bq, af, br, bs, bt, bu, bv, bw, bx, d, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, o, bH, bI, bJ, bK, bL, bM, p, bN, bO, bP, bQ, bR int32
	var bS, I, bT, bU, ag, bV, bW, ah, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var ai, b5, b6, b7, b8, aj, b9, ca, cb, e, ak, al, cc, cd, am, an int32
	var ao, ce, cf, cg, ch, ci, cj, ck, j, ap, aq, cl, cm, ar, cn, co int32
	var cp, cq, J, as, at, K, cr, v, cs, L, w, ct, r, au, av, cu int32
	var x, aw, cv, N, y, O, ax, ay, az, z, A, cw, aA, aB, P, Q int32
	var B, aC, cx, R, C, aD, cy, cz, cA, cB, cC, cD, g, aE, aF, cE int32
	var cF, aG, cG, cH, cI, cJ, cK, h, aH, aI, cL, cM, aJ, aK, aL, cN int32
	var cO, cP, cQ, cR, aM, aN, cS, aO, cT, aP, S, cU, T, aQ, cV, aR int32
	var cW, D, E, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, q, dc, dd, de, df, dg, aS, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aT, dz, n, aU, U int32
	var dA, F, aV, aW, dB, dC, dD, dE int32
	var aX, aY int64
	var dF, dG float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, bh, bo, bT, bV, cg, cj, cp, cz, cB, cI, cP, dm, do, dq, ds
	_, _, _ = du, dw, dC
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = m.G0
	i = a0 - 80
	m.G0 = i
	Fn26696(m, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	switch l2 - 1 {
	case 0:
		goto o
	case 1, 3:
		goto p
	default:
	}
b:
	m.G0 = i + 80
	return
a:
	return
p:
	a9 = m.G0
	b = a9 - 880
	m.G0 = b
	Fn26696(m, l4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Y = Fn25391(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if Y != 0 {
		goto q
	}
r:
	m.G0 = b + 880
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(dy) {
		goto b
	}
	aT = Fn25391(m, l1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if aT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aT
	n = i + 16
	aU = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24309316
	U = *(*int32)(unsafe.Add(a, uint32(i+aU)))
	if U == 0 {
		goto s
	}
	F = Fn26959(m, U)
	a = m.M
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if F <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	aW = aV | -32
u:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F + 1
v:
	Fn24841(m, k, n, l4)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = Fn26714(m, n)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dE
	goto b
o:
	V = Fn25391(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	l = i + 16
	a3 = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
	G = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if G == 0 {
		goto w
	}
	s = Fn26959(m, G)
	a = m.M
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if s <= 1023 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	X = W | -32
y:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s + 1
z:
	Fn24841(m, k, l, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn26714(m, l)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	goto b
w:
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(a4)
	goto z
x:
	X = W&31 | s<<5
	goto y
q:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = Y
	c = b + 816
	bc = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	H = *(*int32)(unsafe.Add(a, uint32(b+812)))
	if H == 0 {
		goto A
	}
	t = Fn26959(m, H)
	a = m.M
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if t <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	aa = Z | -32
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 1
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+812))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	ab = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if l2 == 2 {
		goto E
	}
	u = 8
F:
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+40))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, c, u, l4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if uint32(bj) <= 31 {
		goto G
	}
H:
	dw = Fn26714(m, c)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto r
A:
	bd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bd)
	goto D
B:
	aa = Z&31 | t<<5
	goto C
E:
	u = 1
	goto F
G:
	f = b + 672
	ac = b + 736
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	if ac == ad {
		goto I
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 32
J:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	bo = m.T0[bn].(func(*base.Module, int32, int32, float64, int32) int32)(m, ae, c, l3, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(bq) < 32 {
		goto c
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = af
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+24))
	m.T0[bs].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l1, l3, af, b+664, b+660, b+668)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if 0 < bu {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if bv != 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+48))
	d = m.T0[bx].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	bz = Fn12170(m, d, 23940660, 23921916, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto e
	}
	bB = Fn12170(m, d, 23940660, 23937440, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto e
	}
	bD = Fn12170(m, d, 23940660, 23935552, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto e
	}
	bF = Fn12170(m, d, 23940660, 23949936, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto j
	}
e:
	o = b + 400
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(o))) = 23943252
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+60))
	bJ = m.T0[bI].(func(*base.Module, int32, float64, int32, int32) int32)(m, d, l3, 1, o)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto k
	}
	dF = *(*float64)(unsafe.Add(a, uint32(o)+8))
	if base.F64_lt(base.F64_sub(l3, dF), float64(1.58976e+10)) == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if bM != 0 {
		ag = 0
		goto K
	}
k:
	p = b + 80
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(p))) = 23943252
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+56))
	bP = m.T0[bO].(func(*base.Module, int32, float64, int32, int32) int32)(m, d, l3, 0, p)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		I = 1
		goto l
	}
	dG = *(*float64)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(base.F64_sub(dG, l3), float64(1.58976e+10)) == 0 {
		I = 1
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	I = base.B2i32(bS == 0)
l:
	bT = Fn24982(m, p)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ag = I
K:
	bV = Fn24982(m, o)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aj = ag
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.T0[ca].(func(*base.Module, int32))(m, d)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aj == 0 {
		goto i
	}
	e = b + 336
	ak = b + 400
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	if ak == al {
		goto M
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 128
N:
	am = *(*int32)(unsafe.Add(a, uint32(k)+40))
	an = 2
	if l2 == an {
		goto O
	}
	ao = 16
P:
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+48))
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, am, c, ao, l3, e)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 32 <= uint32(ci) {
		goto Q
	}
R:
	cB = Fn26714(m, e)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
i:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(cD) {
		goto c
	}
	g = b + 80
	aE = b + 400
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309316
	if aE == aF {
		goto S
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aE
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 128
T:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32, int32) int32)(m, aG, f, u, g)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if 32 <= uint32(cK) {
		goto U
	}
V:
	ds = Fn26714(m, g)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
c:
	du = Fn26714(m, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto H
I:
	bk = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bk)
	goto J
j:
	ah = 0
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	m.T0[bY].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, d, base.F64_add(l3, float64(-1.58976e+10)), ah, b+664, b+660, b+668)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if b0 == 0 {
		goto W
	}
	ai = ah
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if b5 <= 0 {
		aj = ai
		goto L
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.T0[b7].(func(*base.Module, int32))(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto c
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+24))
	m.T0[b2].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, d, base.F64_add(l3, float64(1.58976e+10)), 0, b+664, b+660, b+668)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	ai = base.B2i32(b4 == 0)
	goto X
M:
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cc)
	goto N
O:
	ao = an
	goto P
Q:
	cj = Fn26708(m, l4, e, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	j = b + 16
	ap = b + 80
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309316
	if ap == aq {
		goto Y
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 128
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	cp = m.T0[co].(func(*base.Module, int32, int32, int32, int32) int32)(m, ar, f, u, j)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	as = 1
	at = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if at&as != 0 {
		aD = (J ^ -1) & as
		goto aa
	}
	K = 0
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J < K {
		goto ab
	}
	v = J >> 5
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	L = base.I32_extend16_s(at)
	if L&2 != 0 {
		goto ad
	}
	w = cs
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L < 0 {
		goto af
	}
	r = L >> 5
ag:
	au = 0
	if au < r {
		goto ah
	}
	av = au
ai:
	cu = m.G0
	x = cu - 16
	m.G0 = x
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aw&1 != 0 {
		C = 255
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = base.I32_extend16_s(aw)
	if N < 0 {
		goto aj
	}
	y = N >> 5
ak:
	if K < y {
		goto al
	}
	O = y
am:
	ax = y - O
	if v < ax {
		goto an
	}
	ay = ax
ao:
	az = 0
	if az <= v {
		goto ap
	}
	z = az
aq:
	if w != 0 {
		goto ar
	}
	A = 0
as:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if N&2 != 0 {
		goto at
	}
	aA = cw
au:
	aB = O<<1 + aA
	if w != 0 {
		goto av
	}
	P = 0
aw:
	Q = w + P<<1
	if aB != Q {
		goto ax
	}
	if A < 0 {
		goto ay
	}
	R = A
az:
	if z == R {
		goto m
	}
	C = int32(uint32(z-R)>>24) | 1
f:
	m.G0 = x + 16
	aD = base.I32_extend8_s(C)
aa:
	if aD == 0 {
		goto aA
	}
aB:
	cz = Fn26714(m, j)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto R
Y:
	cl = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cl)
	goto Z
ab:
	v = cr
	goto ac
ad:
	w = b + 22
	goto ae
af:
	r = ct
	goto ag
ah:
	av = r
	goto ai
aj:
	y = cv
	goto ak
al:
	O = K
	goto am
an:
	ay = v
	goto ao
ap:
	z = ay
	goto aq
ar:
	A = av
	goto as
m:
	C = 0
	goto f
at:
	aA = b + 342
	goto au
av:
	P = r & (r >> 31)
	goto aw
ax:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = B
	aC = Fn26940(m, aB, z, Q, A, 65536, B, B, x+12)
	a = m.M
	if aC == B {
		goto m
	}
	C = int32(uint32(aC)>>24) | 1
	goto f
ay:
	cx = Fn26959(m, Q+P<<1)
	a = m.M
	R = cx
	goto az
aA:
	Fn26696(m, l4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aB
S:
	cE = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cE)
	goto T
U:
	h = b + 16
	aH = b + 336
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24309316
	if aH == aI {
		goto aC
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 32
aD:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+236))
	if aK != 0 {
		goto aE
	}
	aL = 9357320
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+32))
	cP = m.T0[cO].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, f, aL, h)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if uint32(cR) < 32 {
		goto n
	}
	aM = 0
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if aN&1 != 0 {
		goto aG
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aO&1 != 0 {
		D = aM
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = base.I32_extend16_s(aN)
	if aP < 0 {
		goto aH
	}
	S = aP >> 5
aI:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = base.I32_extend16_s(aO)
	if T < 0 {
		goto aJ
	}
	aQ = T >> 5
aK:
	if S != aQ {
		D = aM
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T&2 != 0 {
		goto aL
	}
	aR = cV
aM:
	cW = Fn26726(m, h, aR, S)
	a = m.M
	D = base.B2i32(cW != 0)
g:
	if (D^-1)&1 == 0 {
		goto n
	}
	E = Fn24764(m, h)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+664))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+660))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+24))
	m.T0[c1].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, E, base.F64_add(base.F64_add(l3, base.F64_convert_i32_s(cY)), base.F64_convert_i32_s(cZ)), 1, b+12, b+8, b+668)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	m.T0[c4].(func(*base.Module, int32))(m, E)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if 0 < c6 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c7 == c8 {
		goto aN
	}
aO:
	db = m.G0
	q = db - 16
	m.G0 = q
	Fn26696(m, l4)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(dd) < 32 {
		goto d
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(de) < 32 {
		goto d
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if uint32(df) < 32 {
		goto d
	}
	Fn26561(m, 25707380)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aS = Fn24840(m, k, c, f, base.B2i32(l2 == 2), g)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27846(m, di)
	a = m.M
	if aS == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aS
	Fn26706(m, l4, 1, q+12, -1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dl
d:
	m.G0 = q + 16
h:
	dq = Fn26714(m, h)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto V
aC:
	cL = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cL)
	goto aD
aE:
	aL = aK
	goto aF
n:
	do = Fn26708(m, l4, g, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto h
aG:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = cS
	goto g
aH:
	S = cT
	goto aI
aJ:
	aQ = cU
	goto aK
aL:
	aR = b + 822
	goto aM
aQ:
	dm = Fn26708(m, l4, g, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto h
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	da = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c9 == da {
		goto aQ
	}
	goto aO
aP:
	Fn26696(m, l4)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto d
s:
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(dA)
	goto v
t:
	aW = aV&31 | F<<5
	goto u
}
func Fn25384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, a2, c, a3, d, O, a4, A, a5, a6, a7, a8, a9, n, B, ab int32
	var ba, ac, bb, bc, ad, bd, ae, f, P, be, C, bf, bg, bh, bi, bj int32
	var o, D, af, bk, bl, b, e, bm, bn, ag, bo, p, bp, ah, ai, bq int32
	var br, bs, aj, bt, u, E, ak, bu, bv, al, Q, am, bw, an, ao, bx int32
	var ap, aq, by, ar, as, at, bz, bA, bB, au, bC, bD, bE, v, bF, bG int32
	var bH, av, bI, bJ, bK, aw, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, ax, bW, bX, bY, ay, bZ, b0, g, F, b1, b2, az, b3, b4, b5 int32
	var w, G, R, b6, b7, b8, b9, x, ca, aA, aB, S, y, q, k, cb int32
	var T, cc, cd, ce, H, cf, j, cg, ch, ci, cj, ck, aC, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, I, aD, cw, cx, aE, U, aF, cy int32
	var aG, aH, cz, aI, aJ, cA, aK, aL, aM, aN, cB, cC, aO, cD, aP, V int32
	var aQ, cE, aR, cF, l, cG, cH, aS, aT, aU, cI, W, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, X, aV, aW, Y, cS, cT, r, cU, h, cV, cW int32
	var cX, cY, J, cZ, c0, aX, c1, c2, c3, z, K, Z, c4, c5, c6, c7 int32
	var c8, c9, aa, da, db, dc, dd, de, s, df, dg, dh, di, dj, dk, i int32
	var dl, dm, dn, do, aY, aZ, a0, a1, dp, dq, L, N int32
	var dr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bD, bO, bQ, bS, bU, b1, b3, cK, cM, cO, cW, cZ, c1, dd, dj, dn
	_ = dp
	t = 0
	a2 = m.G0
	c = a2 - 224
	m.G0 = c
	if l6 == t {
		L = t
		N = c
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < a3 {
		L = t
		N = c
		goto f
	}
	if l0 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0
	d = c + 88
	O = int32(uint32(l1) >> 31)
	a4 = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	A = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if A == 0 {
		goto u
	}
	if l1 < -1 {
		goto g
	}
	if base.B2i32(O == 0)&base.B2i32(l1 == -1) != 0 {
		goto g
	}
	if O == 0 {
		goto j
	}
	if l1 == -1 {
		goto j
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(A+l1<<1))))
	if a6 != 0 {
		goto g
	}
	n = l1
	B = 8
k:
	if n <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	ab = B | -32
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + base.B2i32(O != 0)
l:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	if l5 != 0 {
		goto x
	}
	ac = c + 152
y:
	if l3 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	f = c + 20
	P = int32(uint32(l4) >> 31)
	be = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if C == 0 {
		goto A
	}
	if l4 < -1 {
		goto h
	}
	if base.B2i32(P == 0)&base.B2i32(l4 == -1) != 0 {
		goto h
	}
	if P == 0 {
		goto m
	}
	if l4 == -1 {
		goto m
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(C+l4<<1))))
	if bg != 0 {
		goto h
	}
	o = l4
	D = 8
n:
	if o <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	af = D | -32
C:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o + base.B2i32(P != 0)
o:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	bl = m.G0
	b = bl - 656
	m.G0 = b
	e = Fn25263(m, b+276, l6)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn25265(m, e, f, l2, ac, l6)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ag = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ag < bo {
		i = ag
		goto b
	}
	p = e + 28
	bp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	switch bp {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
p:
	x = Fn27063(m, b+20, l6)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aB < aA {
		goto F
	}
	S = aB
G:
	if S <= 0 {
		goto H
	}
	y = e + 4
	q = t
	k = 1
I:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cb <= q {
		goto d
	}
	T = 0
	if q < T {
		H = T
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cc <= q {
		H = T
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+q<<2)))
	H = ce
q:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if uint32(cf) < 32 {
		goto d
	}
	j = Fn25373(m, H, 0, l6)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ch {
		goto J
	}
	if j == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	cl = *(*int32)(unsafe.Add(a, uint32(aC-4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cn = *(*int32)(unsafe.Add(a, _consts[63]))
	if cm != cn {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.T0[ct].(func(*base.Module, int32))(m, j)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
d:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cv != 0 {
		goto L
	}
	X = k
M:
	aV = q + 1
	if aV != S {
		q = aV
		k = X
		goto I
	}
	aW = X - 1
N:
	Y = Fn25472(m, 88)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if Y == 0 {
		goto O
	}
	cT = m.G0
	r = cT + -64
	m.G0 = r
	cU = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(r))) = 24309316
	h = Fn25360(m, Y, r, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn26714(m, r)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 23945344
	Fn25167(m, h, x, l6)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.G0 = r - -64
	J = h + 4
	cZ = Fn26720(m, J, d)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(aX)
	c1 = Fn26695(m, J, b+212, aX, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	z = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	if z < 0 {
		goto P
	}
	K = z >> 5
Q:
	Z = K - 1
	if Z != 0 {
		goto r
	}
	if z&1 == 0 {
		goto r
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if c4&1 != 0 {
		goto R
	}
e:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aa != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = c9
O:
	dd = Fn27067(m, x)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	s = Y
i:
	if s != 0 {
		i = s
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < df {
		i = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
U:
	i = 0
b:
	Fn25264(m, e)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.G0 = b + 656
	dm = *(*int32)(unsafe.Add(a, uint32(l6)))
	dn = Fn26714(m, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aY = 0
	if dm <= aY {
		goto V
	}
	aZ = aY
W:
	a0 = c
	a1 = aZ
X:
	dp = Fn26714(m, d)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	L = a1
	N = a0
f:
	m.G0 = N + 224
	return L
t:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	L = t
	N = c
	goto f
u:
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a5)
	goto l
j:
	if l1 != -1 {
		n = l1
		B = 8
		goto k
	}
	a8 = Fn26959(m, A)
	a = m.M
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = a8
	B = a9
	goto k
g:
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto l
v:
	ab = B&31 | n<<5
	goto w
x:
	ac = l5
	goto y
z:
	bb = Fn25373(m, d, l2, l6)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ad = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bd <= ad {
		goto Y
	}
	ae = ad
Z:
	a0 = c
	a1 = ae
	goto X
a:
	return 0
Y:
	ae = bb
	goto Z
A:
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bf)
	goto o
m:
	if l4 != -1 {
		o = l4
		D = 8
		goto n
	}
	bi = Fn26959(m, C)
	a = m.M
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	o = bi
	D = bj
	goto n
h:
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto o
B:
	af = D&31 | o<<5
	goto C
c:
	dj = Fn27067(m, x)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto U
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	m.T0[dh].(func(*base.Module, int32))(m, W)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto c
E:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bB != 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if au != 0 {
		goto ab
	}
	ax = 0
	bW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bW <= ax {
		ay = ax
		goto ac
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+0)))
	ay = bY
ac:
	bZ = Fn25373(m, ay, 0, l6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = bZ
ad:
	if g == 0 {
		goto ae
	}
	F = g + 4
	b1 = Fn26720(m, F, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(az)
	b3 = Fn26695(m, F, b+212, az, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if w < 0 {
		goto af
	}
	G = w >> 5
ag:
	R = G - 1
	if R != 0 {
		goto s
	}
	if w&1 == 0 {
		goto s
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if b6&1 != 0 {
		goto ah
	}
ai:
	i = g
	goto b
D:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto aj
	}
	if ah != 1 {
		goto p
	}
	aj = Fn25472(m, 84)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aj == 0 {
		goto ak
	}
	u = e + 4
	E = 0
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if E < ak {
		goto al
	}
	at = E
am:
	bz = Fn25269(m, aj, d, at, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	i = bz
	goto b
aj:
	ai = Fn25472(m, 76)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ai == 0 {
		goto an
	}
	br = Fn25291(m, ai)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	i = br
	goto b
an:
	s = 0
	goto i
ak:
	s = 0
	goto i
al:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(0+bu)))
	al = ak - 1
	if al != 0 {
		goto ao
	}
	as = al
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	at = bv
	goto am
ao:
	Q = E
	am = E
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	an = bw + Q
	ao = 4
	bx = *(*int32)(unsafe.Add(a, uint32(an+ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bx
	ap = 1
	aq = am + ap
	by = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ar = by - ap
	if aq < ar {
		Q = Q + ao
		am = aq
		goto aq
	}
	as = ar
	goto ap
ab:
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+216)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 24309316
	bD = Fn26646(m, au, b+212, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	v = b + 20
	bF = 59
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(bF)
	bG = 34
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(v))) = 24309316
	Fn26694(m, b+84, b+212, v)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	av = 0
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bI <= av {
		aw = av
		goto ar
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+0)))
	aw = bK
ar:
	Fn26694(m, b+148, b+84, aw)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn25373(m, b+148, 0, l6)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn26714(m, b+148)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn26714(m, b+84)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn26714(m, v)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn26714(m, b+212)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	g = bM
	goto ad
ae:
	s = 0
	goto i
s:
	if G == 0 {
		i = g
		goto b
	}
	if G <= 1024 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	b9 = w | 65504
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(b9)
	i = g
	goto b
af:
	G = b5
	goto ag
ah:
	b7 = 2
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(b7)
	goto ai
as:
	b8 = w&31 | R<<5
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(b8)
	i = g
	goto b
r:
	if K == 0 {
		goto e
	}
	if K <= 1024 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	c8 = z | 65504
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(c8)
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < c6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto c
F:
	S = aA
	goto G
H:
	aW = 0
	goto N
J:
	if j == 0 {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	m.T0[cj].(func(*base.Module, int32))(m, j)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto c
K:
	Fn27071(m, x, j, l6)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cp <= 0 {
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	m.T0[cr].(func(*base.Module, int32))(m, j)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
L:
	I = 0
	aD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if I < aD {
		goto av
	}
	aM = I
aw:
	aN = Fn25472(m, 84)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aN == 0 {
		goto au
	}
	cC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 24309316
	aO = 0
	cD = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	if cD != 0 {
		goto ax
	}
	aR = aO
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 23945322
	dr = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	Fn26754(m, b+148, b+8)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	l = b + 84
	cG = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
	if uint32(k) <= 65535 {
		goto az
	}
	if 1114111 < uint32(k) {
		goto aA
	}
	cH = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(cH)
	aS = k&1023 | -9216
	aT = 8
	aU = 66
aB:
	*(*uint16)(unsafe.Add(a, uint32(l+aT))) = uint16(aS)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(aU)
aA:
	Fn26694(m, b+212, b+148, l)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	W = Fn25269(m, aN, b+212, aM, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn26714(m, b+212)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = Fn26714(m, l)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn26714(m, b+148)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn27071(m, x, W, l6)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cR {
		goto aa
	}
	X = k + 1
	goto M
av:
	cw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(0+cw)))
	aE = aD - 1
	if aE != 0 {
		goto aC
	}
	aL = aE
aD:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aL
	aM = cx
	goto aw
aC:
	U = I
	aF = I
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aG = cy + U
	aH = 4
	cz = *(*int32)(unsafe.Add(a, uint32(aG+aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cz
	aI = 1
	aJ = aF + aI
	cA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aK = cA - aI
	if aJ < aK {
		U = U + aH
		aF = aJ
		goto aE
	}
	aL = aK
	goto aD
ax:
	aP = aO
	V = 23945324
aF:
	aQ = aP + 1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if cE != 0 {
		aP = aQ
		V = V + 2
		goto aF
	}
	aR = aQ
	goto ay
az:
	aS = k
	aT = 6
	aU = 34
	goto aB
P:
	K = c3
	goto Q
R:
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(c5)
	goto e
at:
	c7 = z&31 | Z<<5
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(c7)
	goto e
S:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	m.T0[db].(func(*base.Module, int32))(m, aa)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto T
V:
	aZ = i
	goto W
}
func Fn26202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, a5, b, a6, v, ah, p, Q, ai, a7, w, a8, R, aj, S, ak int32
	var j, q, x, T, al, am, U, V, a9, an, W, ba, X, ao, ap, aq int32
	var Y, ar, bb, as, bc, Z, bd, be, at, bf, d, bg, au, av, aw, bh int32
	var aa, ax, bi, ay, ab, az, bj, bk, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, bl, y, z, A, B, C, D, E, F, G, bm, bn, bo, bp, bq int32
	var br, r, aJ, e, aK, c, aL, aM, ac, aN, aO, aP, bs, aQ, aR, H int32
	var ad, aS, aT, aU, I, aV, aW, aX, ae, bt, k, s, J, bu, bv, bw int32
	var aY, aZ, a0, l, f, g, h, K, L, i, n, bx, by, af, o, a1 int32
	var bz, bA, a2, bB, bC, N, bD, O, t, P, bE, a3, bF, a4, ag, bG int32
	var bH, bI, bJ, bK int32
	u = 0
	a5 = m.G0
	b = a5 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if l5 == u {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < a6 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	if l3 != 0 {
		goto n
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
a:
	m.G0 = b + 32
	return
n:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(l4) < uint32(v) {
		goto b
	}
	if 2147483649 <= uint32(l2) {
		goto o
	}
	ah = l2 + 2147483647
p:
	p = l2 - base.B2i32(ah == l2)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) < uint32(Q) {
		goto b
	}
	if base.B2i32(l4-v < 0)&base.B2i32(uint32(v) < uint32(l4)) != 0 {
		goto b
	}
	ai = p - Q
	if base.B2i32(uint32(ai) < 2147483647)|base.B2i32(uint32(p) <= uint32(Q)) == 0 {
		goto b
	}
	if ai&1 == 0 {
		goto q
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
q:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+65)))
	if 0 < a7 {
		goto r
	}
s:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	bd = 28
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	at = 0
	bf = m.G0
	d = bf - 32
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if Z != 0 {
		goto t
	}
	aw = 0
u:
	bh = *(*int32)(unsafe.Add(a, uint32(au)+24))
	aa = aw
	ax = bh
v:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l0)+254)))
	if 0 <= ab {
		goto w
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = 0 - ab
	if aA != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - ab
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	aC = aa
	aD = -1
	aE = bj
	aF = bk
	aG = ay
z:
	aH = l0 + 68
	aI = l0 + 222
	bl = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = aC
	z = aD
	A = Z
	B = bl
	C = aE
	D = bi
	E = aG
	F = ay
	G = aF
e:
	if 0 < B {
		r = 1
		goto c
	}
	m.T0[ax].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bn {
		r = 1
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bo == 0 {
		r = 1
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bp != bq {
		r = 1
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	r = base.B2i32(br != 0)
c:
	aJ = y
	e = z
	aK = 0
	c = A
	aL = C
	aM = D
	ac = E
	aN = 1
	aO = F
	aP = G
A:
	if c == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = bs - aM
	aR = aQ >> 1
	if 0 < aR {
		goto C
	}
	ae = c
D:
	if e < 0 {
		k = ae
		s = e
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = ae
	s = bt + (e - aO)
j:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0)+254)))
	if J < 0 {
		goto E
	}
F:
	l = aJ
	f = aL
	g = ac
	h = aP
	K = s
G:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l5)))
	if n <= 0 {
		goto H
	}
	if aN == 0 {
		goto k
	}
	if 19 < uint32(n) {
		goto k
	}
	if int32(1)<<(uint(n)%32)&793600 != 0 {
		goto I
	}
k:
	if g == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = bC - i
	if 0 < N {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(f)
d:
	m.G0 = d + 32
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bK
	goto a
o:
	ah = -1
	goto p
r:
	w = b + 28
	if w != 0 {
		goto L
	}
	R = 0
M:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(l0)+65)))
	if 0 < S {
		goto N
	}
	Y = R
	ar = aj
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(bb)
	if Y != 0 {
		goto P
	}
Q:
	as = 0
R:
	if as != 0 {
		goto a
	}
	goto s
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	R = a8
	goto M
N:
	ak = l0 + 116
	j = R
	q = aj
	x = ak
	T = u
S:
	if p == q {
		goto T
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ba)
	if j != 0 {
		goto U
	}
	X = 0
V:
	ao = 2
	ap = q + ao
	aq = T - 1
	if 0-S != aq {
		j = X
		q = ap
		x = x + ao
		T = aq
		goto S
	}
	Y = X
	ar = ap
	goto O
T:
	al = 0
	am = al
	U = x
	V = ak
W:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(a9)
	an = 2
	W = am + 1
	if W+(al-T) < S {
		am = W
		U = U + an
		V = V + an
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(W)
	if j != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	as = 1
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	goto Y
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	X = j + 4
	goto V
P:
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	goto Q
t:
	av = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if av != 0 {
		aa = at
		ax = av
		goto v
	}
	aw = -1
	goto u
w:
	az = 0
	aC = az
	aD = aa
	aE = at
	aF = u
	aG = az
	goto z
x:
	base.MemoryCopy(m, d, l0+222, aA)
	goto y
f:
	return
B:
	k = 0
	s = e
	goto j
C:
	if e < 0 {
		goto Z
	}
	H = e - aK
aa:
	if H == 0 {
		goto g
	}
	ad = c + aQ<<1
	if H <= 0 {
		goto ab
	}
	I = c
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 <= aV {
		goto ad
	}
ae:
	aW = I + 4
	if uint32(aW) < uint32(ad) {
		I = aW
		goto ac
	}
g:
	aX = c + aR<<2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	ae = aX
	goto D
Z:
	H = -1
	goto aa
ab:
	aS = c + 4
	if uint32(aS) < uint32(ad) {
		goto af
	}
	aT = aS
ag:
	aU = (c^-1+aT)&-4 + 4
	if aU == 0 {
		goto g
	}
	base.MemoryFill(m, c, int32(255), aU)
	goto g
af:
	aT = ad
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + H
	goto ae
E:
	if ac != 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 5
		goto F
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = 0 - J
	if aY != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - J
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	a0 = s + J
	l = s
	f = bu
	g = bw
	h = bv
	K = a0 | a0>>31
	goto G
ah:
	base.MemoryCopy(m, d, aI, aY)
	goto ai
h:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bE)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if a3 != 1 {
		ag = a3
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bF != 10 {
		ag = 1
		goto l
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = a4
	ag = a4
l:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bH].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, bG, b, aH, P, ag, l5)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	aJ = l
	e = K
	aK = P
	c = k
	aL = f
	aM = L
	ac = g
	aN = 0
	aO = i
	aP = h
	goto A
m:
	if t == 0 {
		P = t
		goto h
	}
	base.MemoryCopy(m, aH, l0+37, t)
	P = t
	goto h
H:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(bx) {
		y = l
		z = K
		A = k
		B = n
		C = f
		D = L
		E = g
		F = i
		G = h
		goto e
	}
	if g != 0 {
		goto aj
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if by == 0 {
		goto d
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	if 0 < af {
		goto ak
	}
	if r != 0 {
		y = l
		z = K
		A = k
		B = n
		C = f
		D = L
		E = 0
		F = i
		G = h
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(o)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if a2 == o {
		goto d
	}
	m.T0[a2].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto f
	}
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(f)
	y = l
	z = l
	A = k
	B = n
	C = f
	D = L
	E = 0
	F = i
	G = h
	goto e
ak:
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l5))) = 11
	t = af
	goto m
I:
	O = int32(*(*int8)(unsafe.Add(a, uint32(l0)+36)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(O)
	if O <= 0 {
		P = O
		goto h
	}
	t = O
	goto m
J:
	if N != 0 {
		goto al
	}
am:
	bD = 0 - N
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(bD)
	goto K
al:
	base.MemoryCopy(m, aI, i, N)
	goto am
}
func Fn27430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cE, b, bO, cF, c, cG, bP, u, bF, v, cH, bG, w, bQ, bH, cI int32
	var cJ, bR, cK, cL, bS, cM, bT, bU, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, bV, c3, d, c4, bW, bX, x, bI int32
	var y, c5, bJ, z, bY, bK, c6, c7, bZ, c8, c9, b0, da, b1, b2, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, b3, dt, du, b4, dv, dw, b5, dx, dy, b6, A, dz, f, dA, dB int32
	var dC, dD, dE, dF, dG, b7, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, b8, d5 int32
	var e, d6, b9, B, bL, C, d7, bM, D, ca, bN, d8, d9, cb, ea, eb int32
	var cc, ec, cd, ce, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, cf, cg, et, eu, ch, ev, ew, ci, ex, ey, ez, eA int32
	var cj, E, F, G, eB, H, I, g, eC, J, K, eD, L, N, eE, O int32
	var P, Q, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, R, S, T, eV, U, V, h, eW, W, X, eX, Y, Z, eY int32
	var aa, ab, ac, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ad, ae, af, ff, ag, ah, i, fg, ai, aj, fh, ak, al int32
	var fi, am, an, ao, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, ap, aq, ar, fz, as, at, j, fA, au, av, fB, aw int32
	var ax, fC, ay, az, aA, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, fS, aB, aC, aD, fT, aE, aF, k, fU, aG, aH, fV int32
	var aI, aJ, fW, aK, aL, aM, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, aN, aO, aP, gd, aQ, aR, l, ge, aS, aT int32
	var gf, aU, aV, gg, aW, aX, aY, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, aZ, a0, a1, gy, a2, a3, n, gz, a4 int32
	var a5, gA, a6, a7, gB, a8, a9, ba, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, bb, bc, bd, gS, be, bf, o, gT int32
	var bg, bh, gU, bi, bj, gV, bk, bl, bm, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, bn, bo, bp, hc, bq, br, p int32
	var hd, bs, bt, he, bu, bv, hf, bw, bx, by, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, bz, r int32
	var bA, hA, bB, s, q, hB, bC, hC, bD, hD, bE, t, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int64
	var iH, iI, iJ, ck, cl, iK, iL, cm, cn, iM, iN, co, cp, iO, iP, cq int64
	var cr, iQ, iR, cs, ct, iS, iT, cu, cv, iU, iV, cw, cx, iW, iX, cy int64
	var cz, iY, iZ, cA, cB, i0, i1, cC, cD int64
	cE = m.G0
	b = cE - 752
	m.G0 = b
	bO = b + 512
	cF = m.G0
	c = cF - 176
	m.G0 = c
	cG = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	hU = *(*int64)(unsafe.Add(a, uint32(l3+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = hU
	bP = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	u = c
	bF = bP
	v = 4
	for {
		if v&3 != 0 {
			bS = bF
		} else {
			cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>2))+uint32(_consts[65]))))
			bG = 24
			w = base.I32_rotl(bF, bG)
			bQ = 8
			bH = 255
			cI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(bQ)%32))&bH)+uint32(_consts[66]))))
			cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w&bH)+uint32(_consts[66]))))
			bR = 16
			cK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(bR)%32))&bH)+uint32(_consts[66]))))
			cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(bG)%32)))+uint32(_consts[66]))))
			bS = cH ^ (cI<<(uint(bQ)%32) | cJ | cK<<(uint(bR)%32) | cL<<(uint(bG)%32))
		}
		cM = *(*int32)(unsafe.Add(a, uint32(u)))
		bT = bS ^ cM
		*(*int32)(unsafe.Add(a, uint32(u+16))) = bT
		bU = v + 1
		if bU != 44 {
			u = u + 4
			bF = bT
			v = bU
			continue
		}
		break
		break
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = cN
	hV = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+516))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+524))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+532))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+540))) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+548))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+556))) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+564))) = h1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+572))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bO - -64))) = cP
	h2 = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+580))) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+588))) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+596))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+604))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+612))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+620))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+628))) = h8
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+636))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+640))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+644))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+648))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+652))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+656))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+660))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+664))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+668))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+672))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+676))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+680))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+684))) = c2
	m.G0 = c + 176
	bV = b + 336
	c3 = m.G0
	d = c3 - 176
	m.G0 = d
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	bW = 4
	h9 = *(*int64)(unsafe.Add(a, uint32(l3+bW)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = h9
	bX = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bX
	x = d
	bI = bX
	y = bW
	for {
		if y&3 != 0 {
			b0 = bI
		} else {
			c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>2))+uint32(_consts[65]))))
			bJ = 24
			z = base.I32_rotl(bI, bJ)
			bY = 8
			bK = 255
			c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bY)%32))&bK)+uint32(_consts[66]))))
			c7 = int32(*(*uint8)(unsafe.Add(a, uint32(z&bK)+uint32(_consts[66]))))
			bZ = 16
			c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bZ)%32))&bK)+uint32(_consts[66]))))
			c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bJ)%32)))+uint32(_consts[66]))))
			b0 = c5 ^ (c6<<(uint(bY)%32) | c7 | c8<<(uint(bZ)%32) | c9<<(uint(bJ)%32))
		}
		da = *(*int32)(unsafe.Add(a, uint32(x)))
		b1 = b0 ^ da
		*(*int32)(unsafe.Add(a, uint32(x+16))) = b1
		b2 = y + 1
		if b2 != 44 {
			x = x + 4
			bI = b1
			y = b2
			continue
		}
		break
		break
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = db
	ia = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b+340))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b+348))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b+356))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b+364))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b+372))) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b+380))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = ih
	dc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b+396))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bV - -64))) = dd
	ii = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = il
	im = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = im
	in = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(b+444))) = in
	io = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(b+452))) = io
	de = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b+460))) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(b+464))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b+468))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b+476))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b+480))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(b+488))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(b+492))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(b+496))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(b+500))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(b+504))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(b+508))) = dq
	m.G0 = d + 176
	dr = *(*int32)(unsafe.Add(a, uint32(b)+592))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+416))
	b3 = dr ^ ds
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b3
	dt = *(*int32)(unsafe.Add(a, uint32(b)+596))
	du = *(*int32)(unsafe.Add(a, uint32(b)+420))
	b4 = dt ^ du
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b4
	dv = *(*int32)(unsafe.Add(a, uint32(b)+600))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	b5 = dv ^ dw
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b5
	dx = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+428))
	b6 = dx ^ dy
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b6
	A = b3 | b4 | b5 | b6
	if int32(uint32(A)>>24)|(A|(int32(uint32(A)>>16)|int32(uint32(A)>>8)))&255 == 0 {
		dz = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
		f = 90
		dA = dz ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(dA)
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1))))
		dC = dB ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(dC)
		dD = int32(*(*uint8)(unsafe.Add(a, uint32(l3+2))))
		dE = dD ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(dE)
		dF = int32(*(*uint8)(unsafe.Add(a, uint32(l3+3))))
		dG = dF ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(dG)
		b7 = 4
		dH = int32(*(*uint8)(unsafe.Add(a, uint32(l3+b7))))
		dI = dH ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(dI)
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+5))))
		dK = dJ ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+325)) = uint8(dK)
		dL = int32(*(*uint8)(unsafe.Add(a, uint32(l3+6))))
		dM = dL ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+326)) = uint8(dM)
		dN = int32(*(*uint8)(unsafe.Add(a, uint32(l3+7))))
		dO = dN ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(dO)
		dP = int32(*(*uint8)(unsafe.Add(a, uint32(l3+8))))
		dQ = dP ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(dQ)
		dR = int32(*(*uint8)(unsafe.Add(a, uint32(l3+9))))
		dS = dR ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+329)) = uint8(dS)
		dT = int32(*(*uint8)(unsafe.Add(a, uint32(l3+10))))
		dU = dT ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+330)) = uint8(dU)
		dV = int32(*(*uint8)(unsafe.Add(a, uint32(l3+11))))
		dW = dV ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+331)) = uint8(dW)
		dX = int32(*(*uint8)(unsafe.Add(a, uint32(l3+12))))
		dY = dX ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(dY)
		dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+13))))
		d0 = dZ ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+333)) = uint8(d0)
		d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+14))))
		d2 = d1 ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+334)) = uint8(d2)
		d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+15))))
		d4 = d3 ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(d4)
		b8 = b + 336
		d5 = m.G0
		e = d5 - 176
		m.G0 = e
		d6 = *(*int32)(unsafe.Add(a, uint32(b+320)))
		*(*int32)(unsafe.Add(a, uint32(e))) = d6
		ip = *(*int64)(unsafe.Add(a, uint32(b+324)))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = ip
		b9 = *(*int32)(unsafe.Add(a, uint32(b+332)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = b9
		B = e
		bL = b9
		C = b7
		for {
			if C&3 != 0 {
				cc = bL
			} else {
				d7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>2))+uint32(_consts[65]))))
				bM = 24
				D = base.I32_rotl(bL, bM)
				ca = 8
				bN = 255
				d8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(ca)%32))&bN)+uint32(_consts[66]))))
				d9 = int32(*(*uint8)(unsafe.Add(a, uint32(D&bN)+uint32(_consts[66]))))
				cb = 16
				ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(cb)%32))&bN)+uint32(_consts[66]))))
				eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(bM)%32)))+uint32(_consts[66]))))
				cc = d7 ^ (d8<<(uint(ca)%32) | d9 | ea<<(uint(cb)%32) | eb<<(uint(bM)%32))
			}
			ec = *(*int32)(unsafe.Add(a, uint32(B)))
			cd = cc ^ ec
			*(*int32)(unsafe.Add(a, uint32(B+16))) = cd
			ce = C + 1
			if ce != 44 {
				B = B + 4
				bL = cd
				C = ce
				continue
			}
			break
			break
		}
		ed = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(b8))) = ed
		iq = *(*int64)(unsafe.Add(a, uint32(e)+4))
		*(*int64)(unsafe.Add(a, uint32(b+340))) = iq
		ir = *(*int64)(unsafe.Add(a, uint32(e)+12))
		*(*int64)(unsafe.Add(a, uint32(b+348))) = ir
		is = *(*int64)(unsafe.Add(a, uint32(e)+20))
		*(*int64)(unsafe.Add(a, uint32(b+356))) = is
		it = *(*int64)(unsafe.Add(a, uint32(e)+28))
		*(*int64)(unsafe.Add(a, uint32(b+364))) = it
		iu = *(*int64)(unsafe.Add(a, uint32(e)+36))
		*(*int64)(unsafe.Add(a, uint32(b+372))) = iu
		iv = *(*int64)(unsafe.Add(a, uint32(e)+44))
		*(*int64)(unsafe.Add(a, uint32(b+380))) = iv
		iw = *(*int64)(unsafe.Add(a, uint32(e)+52))
		*(*int64)(unsafe.Add(a, uint32(b+388))) = iw
		ee = *(*int32)(unsafe.Add(a, uint32(e)+60))
		*(*int32)(unsafe.Add(a, uint32(b+396))) = ee
		ef = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(b8 - -64))) = ef
		ix = *(*int64)(unsafe.Add(a, uint32(e)+68))
		*(*int64)(unsafe.Add(a, uint32(b+404))) = ix
		iy = *(*int64)(unsafe.Add(a, uint32(e)+76))
		*(*int64)(unsafe.Add(a, uint32(b+412))) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(e)+84))
		*(*int64)(unsafe.Add(a, uint32(b+420))) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(e)+92))
		*(*int64)(unsafe.Add(a, uint32(b+428))) = iA
		iB = *(*int64)(unsafe.Add(a, uint32(e)+100))
		*(*int64)(unsafe.Add(a, uint32(b+436))) = iB
		iC = *(*int64)(unsafe.Add(a, uint32(e)+108))
		*(*int64)(unsafe.Add(a, uint32(b+444))) = iC
		iD = *(*int64)(unsafe.Add(a, uint32(e)+116))
		*(*int64)(unsafe.Add(a, uint32(b+452))) = iD
		eg = *(*int32)(unsafe.Add(a, uint32(e)+124))
		*(*int32)(unsafe.Add(a, uint32(b+460))) = eg
		eh = *(*int32)(unsafe.Add(a, uint32(e)+128))
		*(*int32)(unsafe.Add(a, uint32(b+464))) = eh
		ei = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(b+468))) = ei
		ej = *(*int32)(unsafe.Add(a, uint32(e)+136))
		*(*int32)(unsafe.Add(a, uint32(b+472))) = ej
		ek = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(b+476))) = ek
		el = *(*int32)(unsafe.Add(a, uint32(e)+144))
		*(*int32)(unsafe.Add(a, uint32(b+480))) = el
		em = *(*int32)(unsafe.Add(a, uint32(e)+148))
		*(*int32)(unsafe.Add(a, uint32(b+484))) = em
		en = *(*int32)(unsafe.Add(a, uint32(e)+152))
		*(*int32)(unsafe.Add(a, uint32(b+488))) = en
		eo = *(*int32)(unsafe.Add(a, uint32(e)+156))
		*(*int32)(unsafe.Add(a, uint32(b+492))) = eo
		ep = *(*int32)(unsafe.Add(a, uint32(e)+160))
		*(*int32)(unsafe.Add(a, uint32(b+496))) = ep
		eq = *(*int32)(unsafe.Add(a, uint32(e)+164))
		*(*int32)(unsafe.Add(a, uint32(b+500))) = eq
		er = *(*int32)(unsafe.Add(a, uint32(e)+168))
		*(*int32)(unsafe.Add(a, uint32(b+504))) = er
		es = *(*int32)(unsafe.Add(a, uint32(e)+172))
		*(*int32)(unsafe.Add(a, uint32(b+508))) = es
		m.G0 = e + 176
	} else {
	}
	cf = b + 416
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iF
	Fn27431(m, b+736, l2, b+512)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+740))
	et = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = cg ^ (et ^ eu)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+736))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = ch ^ (ev ^ ew)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+748))
	ex = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = ci ^ (ex ^ ey)
	ez = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+344))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+744))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = ez ^ eA ^ cj
	iG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iJ
	E = b + 704
	F = b + 304
	G = b + 288
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(F)+12))
	I = 22
	g = 1020
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(I)%32))&g)+uint32(_consts[67])))
	J = *(*int32)(unsafe.Add(a, uint32(F)+8))
	K = 14
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(K)%32))&g)+uint32(_consts[68])))
	L = *(*int32)(unsafe.Add(a, uint32(F)+4))
	N = 6
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(N)%32))&g)+uint32(_consts[69])))
	O = *(*int32)(unsafe.Add(a, uint32(F)))
	P = 255
	Q = 2
	eF = *(*int32)(unsafe.Add(a, uint32(O&P<<(uint(Q)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(E))) = eB ^ (eC ^ (eD ^ (eE ^ eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(I)%32))&g)+uint32(_consts[67])))
	eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&g)+uint32(_consts[68])))
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(N)%32))&g)+uint32(_consts[69])))
	eK = *(*int32)(unsafe.Add(a, uint32(L&P<<(uint(Q)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = eG ^ (eH ^ (eI ^ (eJ ^ eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(I)%32))&g)+uint32(_consts[67])))
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&g)+uint32(_consts[68])))
	eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(N)%32))&g)+uint32(_consts[69])))
	eP = *(*int32)(unsafe.Add(a, uint32(J&P<<(uint(Q)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = eL ^ (eM ^ (eN ^ (eO ^ eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(I)%32))&g)+uint32(_consts[67])))
	eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&g)+uint32(_consts[68])))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&g)+uint32(_consts[69])))
	eU = *(*int32)(unsafe.Add(a, uint32(H&P<<(uint(Q)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eQ ^ (eR ^ (eS ^ (eT ^ eU)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	iK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iL
	R = b + 704
	S = b + 272
	T = b + 256
	eV = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(S)+12))
	V = 22
	h = 1020
	eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&h)+uint32(_consts[67])))
	W = *(*int32)(unsafe.Add(a, uint32(S)+8))
	X = 14
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(X)%32))&h)+uint32(_consts[68])))
	Y = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Z = 6
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&h)+uint32(_consts[69])))
	aa = *(*int32)(unsafe.Add(a, uint32(S)))
	ab = 255
	ac = 2
	eZ = *(*int32)(unsafe.Add(a, uint32(aa&ab<<(uint(ac)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(R))) = eV ^ (eW ^ (eX ^ (eY ^ eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&h)+uint32(_consts[67])))
	e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(X)%32))&h)+uint32(_consts[68])))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(Z)%32))&h)+uint32(_consts[69])))
	e4 = *(*int32)(unsafe.Add(a, uint32(Y&ab<<(uint(ac)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e0 ^ (e1 ^ (e2 ^ (e3 ^ e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&h)+uint32(_consts[67])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&h)+uint32(_consts[68])))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(Z)%32))&h)+uint32(_consts[69])))
	e9 = *(*int32)(unsafe.Add(a, uint32(W&ab<<(uint(ac)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = e5 ^ (e6 ^ (e7 ^ (e8 ^ e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&h)+uint32(_consts[67])))
	fc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&h)+uint32(_consts[68])))
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&h)+uint32(_consts[69])))
	fe = *(*int32)(unsafe.Add(a, uint32(U&ab<<(uint(ac)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = fa ^ (fb ^ (fc ^ (fd ^ fe)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	iM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iN
	ad = b + 704
	ae = b + 240
	af = b + 224
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ah = 22
	i = 1020
	fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ah)%32))&i)+uint32(_consts[67])))
	ai = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aj = 14
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(aj)%32))&i)+uint32(_consts[68])))
	ak = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	al = 6
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&i)+uint32(_consts[69])))
	am = *(*int32)(unsafe.Add(a, uint32(ae)))
	an = 255
	ao = 2
	fj = *(*int32)(unsafe.Add(a, uint32(am&an<<(uint(ao)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff ^ (fg ^ (fh ^ (fi ^ fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ah)%32))&i)+uint32(_consts[67])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(aj)%32))&i)+uint32(_consts[68])))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(al)%32))&i)+uint32(_consts[69])))
	fo = *(*int32)(unsafe.Add(a, uint32(ak&an<<(uint(ao)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = fk ^ (fl ^ (fm ^ (fn ^ fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ah)%32))&i)+uint32(_consts[67])))
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(aj)%32))&i)+uint32(_consts[68])))
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(al)%32))&i)+uint32(_consts[69])))
	ft = *(*int32)(unsafe.Add(a, uint32(ai&an<<(uint(ao)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = fp ^ (fq ^ (fr ^ (fs ^ ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ah)%32))&i)+uint32(_consts[67])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(aj)%32))&i)+uint32(_consts[68])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&i)+uint32(_consts[69])))
	fy = *(*int32)(unsafe.Add(a, uint32(ag&an<<(uint(ao)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = fu ^ (fv ^ (fw ^ (fx ^ fy)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = co
	iO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iP
	ap = b + 704
	aq = b + 208
	ar = b + 192
	fz = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	at = 22
	j = 1020
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(at)%32))&j)+uint32(_consts[67])))
	au = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	av = 14
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(av)%32))&j)+uint32(_consts[68])))
	aw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ax = 6
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&j)+uint32(_consts[69])))
	ay = *(*int32)(unsafe.Add(a, uint32(aq)))
	az = 255
	aA = 2
	fD = *(*int32)(unsafe.Add(a, uint32(ay&az<<(uint(aA)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ap))) = fz ^ (fA ^ (fB ^ (fC ^ fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(at)%32))&j)+uint32(_consts[67])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(av)%32))&j)+uint32(_consts[68])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ax)%32))&j)+uint32(_consts[69])))
	fI = *(*int32)(unsafe.Add(a, uint32(aw&az<<(uint(aA)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = fE ^ (fF ^ (fG ^ (fH ^ fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(at)%32))&j)+uint32(_consts[67])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&j)+uint32(_consts[68])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ax)%32))&j)+uint32(_consts[69])))
	fN = *(*int32)(unsafe.Add(a, uint32(au&az<<(uint(aA)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = fJ ^ (fK ^ (fL ^ (fM ^ fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&j)+uint32(_consts[67])))
	fQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&j)+uint32(_consts[68])))
	fR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ax)%32))&j)+uint32(_consts[69])))
	fS = *(*int32)(unsafe.Add(a, uint32(as&az<<(uint(aA)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = fO ^ (fP ^ (fQ ^ (fR ^ fS)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	iQ = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iR
	aB = b + 704
	aC = b + 176
	aD = b + 160
	fT = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aF = 22
	k = 1020
	fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&k)+uint32(_consts[67])))
	aG = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aH = 14
	fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&k)+uint32(_consts[68])))
	aI = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aJ = 6
	fW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&k)+uint32(_consts[69])))
	aK = *(*int32)(unsafe.Add(a, uint32(aC)))
	aL = 255
	aM = 2
	fX = *(*int32)(unsafe.Add(a, uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fT ^ (fU ^ (fV ^ (fW ^ fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aF)%32))&k)+uint32(_consts[67])))
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aH)%32))&k)+uint32(_consts[68])))
	f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&k)+uint32(_consts[69])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = fY ^ (fZ ^ (f0 ^ (f1 ^ f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aF)%32))&k)+uint32(_consts[67])))
	f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&k)+uint32(_consts[68])))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aJ)%32))&k)+uint32(_consts[69])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = f3 ^ (f4 ^ (f5 ^ (f6 ^ f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&k)+uint32(_consts[67])))
	ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&k)+uint32(_consts[68])))
	gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&k)+uint32(_consts[69])))
	gc = *(*int32)(unsafe.Add(a, uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = f8 ^ (f9 ^ (ga ^ (gb ^ gc)))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	iS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iT
	aN = b + 704
	aO = b + 144
	aP = b + 128
	gd = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aR = 22
	l = 1020
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aR)%32))&l)+uint32(_consts[67])))
	aS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aT = 14
	gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aT)%32))&l)+uint32(_consts[68])))
	aU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aV = 6
	gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aV)%32))&l)+uint32(_consts[69])))
	aW = *(*int32)(unsafe.Add(a, uint32(aO)))
	aX = 255
	aY = 2
	gh = *(*int32)(unsafe.Add(a, uint32(aW&aX<<(uint(aY)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aN))) = gd ^ (ge ^ (gf ^ (gg ^ gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aR)%32))&l)+uint32(_consts[67])))
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aT)%32))&l)+uint32(_consts[68])))
	gl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aV)%32))&l)+uint32(_consts[69])))
	gm = *(*int32)(unsafe.Add(a, uint32(aU&aX<<(uint(aY)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = gi ^ (gj ^ (gk ^ (gl ^ gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aR)%32))&l)+uint32(_consts[67])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aT)%32))&l)+uint32(_consts[68])))
	gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aV)%32))&l)+uint32(_consts[69])))
	gs = *(*int32)(unsafe.Add(a, uint32(aS&aX<<(uint(aY)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = gn ^ (gp ^ (gq ^ (gr ^ gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aR)%32))&l)+uint32(_consts[67])))
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aT)%32))&l)+uint32(_consts[68])))
	gw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aV)%32))&l)+uint32(_consts[69])))
	gx = *(*int32)(unsafe.Add(a, uint32(aQ&aX<<(uint(aY)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = gt ^ (gu ^ (gv ^ (gw ^ gx)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	iU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iV
	aZ = b + 704
	a0 = b + 112
	a1 = b + 96
	gy = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a3 = 22
	n = 1020
	gz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a3)%32))&n)+uint32(_consts[67])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a5 = 14
	gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a5)%32))&n)+uint32(_consts[68])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a7 = 6
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a7)%32))&n)+uint32(_consts[69])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a9 = 255
	ba = 2
	gC = *(*int32)(unsafe.Add(a, uint32(a8&a9<<(uint(ba)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gy ^ (gz ^ (gA ^ (gB ^ gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a3)%32))&n)+uint32(_consts[67])))
	gF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a5)%32))&n)+uint32(_consts[68])))
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a7)%32))&n)+uint32(_consts[69])))
	gH = *(*int32)(unsafe.Add(a, uint32(a6&a9<<(uint(ba)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = gD ^ (gE ^ (gF ^ (gG ^ gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a3)%32))&n)+uint32(_consts[67])))
	gK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a5)%32))&n)+uint32(_consts[68])))
	gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a7)%32))&n)+uint32(_consts[69])))
	gM = *(*int32)(unsafe.Add(a, uint32(a4&a9<<(uint(ba)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a3)%32))&n)+uint32(_consts[67])))
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a5)%32))&n)+uint32(_consts[68])))
	gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a7)%32))&n)+uint32(_consts[69])))
	gR = *(*int32)(unsafe.Add(a, uint32(a2&a9<<(uint(ba)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = gN ^ (gO ^ (gP ^ (gQ ^ gR)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	iW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iX
	bb = b + 704
	bc = b + 80
	bd = b - -64
	gS = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bf = 22
	o = 1020
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bf)%32))&o)+uint32(_consts[67])))
	bg = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bh = 14
	gU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bh)%32))&o)+uint32(_consts[68])))
	bi = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bj = 6
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bj)%32))&o)+uint32(_consts[69])))
	bk = *(*int32)(unsafe.Add(a, uint32(bc)))
	bl = 255
	bm = 2
	gW = *(*int32)(unsafe.Add(a, uint32(bk&bl<<(uint(bm)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bb))) = gS ^ (gT ^ (gU ^ (gV ^ gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bf)%32))&o)+uint32(_consts[67])))
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bh)%32))&o)+uint32(_consts[68])))
	g0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bj)%32))&o)+uint32(_consts[69])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bi&bl<<(uint(bm)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = gX ^ (gY ^ (gZ ^ (g0 ^ g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bf)%32))&o)+uint32(_consts[67])))
	g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bh)%32))&o)+uint32(_consts[68])))
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bj)%32))&o)+uint32(_consts[69])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bg&bl<<(uint(bm)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bf)%32))&o)+uint32(_consts[67])))
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bh)%32))&o)+uint32(_consts[68])))
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bj)%32))&o)+uint32(_consts[69])))
	hb = *(*int32)(unsafe.Add(a, uint32(be&bl<<(uint(bm)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = g7 ^ (g8 ^ (g9 ^ (ha ^ hb)))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	iY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iZ
	bn = b + 704
	bo = b + 48
	bp = b + 32
	hc = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	br = 22
	p = 1020
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(br)%32))&p)+uint32(_consts[67])))
	bs = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bt = 14
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bt)%32))&p)+uint32(_consts[68])))
	bu = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bv = 6
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bv)%32))&p)+uint32(_consts[69])))
	bw = *(*int32)(unsafe.Add(a, uint32(bo)))
	bx = 255
	by = 2
	hg = *(*int32)(unsafe.Add(a, uint32(bw&bx<<(uint(by)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bn))) = hc ^ (hd ^ (he ^ (hf ^ hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(br)%32))&p)+uint32(_consts[67])))
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bt)%32))&p)+uint32(_consts[68])))
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bv)%32))&p)+uint32(_consts[69])))
	hl = *(*int32)(unsafe.Add(a, uint32(bu&bx<<(uint(by)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = hh ^ (hi ^ (hj ^ (hk ^ hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(br)%32))&p)+uint32(_consts[67])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bt)%32))&p)+uint32(_consts[68])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bv)%32))&p)+uint32(_consts[69])))
	hq = *(*int32)(unsafe.Add(a, uint32(bs&bx<<(uint(by)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = hm ^ (hn ^ (ho ^ (hp ^ hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(br)%32))&p)+uint32(_consts[67])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bt)%32))&p)+uint32(_consts[68])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(bv)%32))&p)+uint32(_consts[69])))
	hv = *(*int32)(unsafe.Add(a, uint32(bq&bx<<(uint(by)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = hr ^ (hs ^ (ht ^ (hu ^ hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ci ^ hw
	hx = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cj ^ hx
	hy = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cg ^ hy
	hz = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ch ^ hz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = i1
	bz = b + 704
	r = 16
	bA = b + r
	hA = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	s = 8
	q = 255
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(s)%32))&q)+uint32(_consts[66]))))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bC&q)+uint32(_consts[66]))))
	bD = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(r)%32))&q)+uint32(_consts[66]))))
	bE = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	t = 24
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(t)%32)))+uint32(_consts[66]))))
	*(*int32)(unsafe.Add(a, uint32(bz))) = hA ^ (hB<<(uint(s)%32) | hC | hD<<(uint(r)%32) | hE<<(uint(t)%32))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bB&q)+uint32(_consts[66]))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(s)%32))&q)+uint32(_consts[66]))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(r)%32))&q)+uint32(_consts[66]))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(t)%32)))+uint32(_consts[66]))))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = hF ^ (hG | hH<<(uint(s)%32) | hI<<(uint(r)%32) | hJ<<(uint(t)%32))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bD&q)+uint32(_consts[66]))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(s)%32))&q)+uint32(_consts[66]))))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(r)%32))&q)+uint32(_consts[66]))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(t)%32)))+uint32(_consts[66]))))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = hK ^ (hL | hM<<(uint(s)%32) | hN<<(uint(r)%32) | hO<<(uint(t)%32))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE&q)+uint32(_consts[66]))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(s)%32))&q)+uint32(_consts[66]))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(r)%32))&q)+uint32(_consts[66]))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(t)%32)))+uint32(_consts[66]))))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = hP ^ (hQ | hR<<(uint(s)%32) | hS<<(uint(r)%32) | hT<<(uint(t)%32))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = cC
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = cD
	m.G0 = b + 752
	return
}
func Fn27432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cu, b, by, cv, c, cw, bz, W, bo, X, cx, bp, Y, bA, bq, cy int32
	var cz, bB, cA, cB, bC, cC, bD, bE, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, bF, cT, d, cU, bG, bH, Z, br int32
	var aa, cV, bs, ab, bI, bt, cW, cX, bJ, cY, cZ, bK, c0, bL, bM, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, bN, dj, dk, bO, dl, dm, bP, dn, do, bQ, ac, dp, f, dq, dr int32
	var ds, dt, du, dv, dw, bR, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bS, dV int32
	var e, dW, bT, ad, bu, ae, dX, bv, af, bU, bw, dY, dZ, bV, d0, d1 int32
	var bW, d2, bX, bY, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, bZ, bx, ag, b0, b1, b2, ej, ek, b3, el, em, b4 int32
	var en, eo, ep, eq, b5, b6, er, es, b7, r, et, eu, b8, ev, ew, s int32
	var ex, ey, b9, ah, ai, aj, ez, ak, u, g, eA, al, eB, am, eC, an int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, ao, ap, aq, eX, ar, v, h, eY, as, eZ, at, w int32
	var e0, au, x, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, av, aw, ax, fl, ay, y, i, fm, az int32
	var fn, aA, z, fo, aB, A, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, aC, aD, aE, fJ, aF, B int32
	var j, fK, aG, fL, aH, C, fM, aI, D, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, aJ, aK, aL int32
	var f7, aM, E, k, f8, aN, f9, aO, F, ga, aP, G, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var aQ, aR, aS, gw, aT, H, l, gx, aU, gy, aV, I, gz, aW, J, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, aX, aY, aZ, gU, a0, K, n, gV, a1, gW, a2, L, gX int32
	var a3, N, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, a4, a5, a6, hi, a7, O, o, hj, a8, hk int32
	var a9, P, hl, ba, Q, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, bb, bc, bd, hG, be, R, p int32
	var hH, bf, hI, bg, S, hJ, bh, T, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int32
	var bi, t, bj, h8, bk, U, q, h9, bl, ia, bm, ib, bn, V, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int64
	var jf, ca, cb, jg, jh, cc, cd, ji, jj, ce, cf, jk, jl, cg, ch, jm int64
	var jn, ci, cj, jo, jp, ck, cl, jq, jr, cm, cn, js, jt, co, cp, ju int64
	var jv, cq, cr, jw, jx, cs, ct int64
	cu = m.G0
	b = cu - 928
	m.G0 = b
	by = b + 512
	cv = m.G0
	c = cv - 176
	m.G0 = c
	cw = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	it = *(*int64)(unsafe.Add(a, uint32(l2+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = it
	bz = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	W = c
	bo = bz
	X = 4
	for {
		if X&3 != 0 {
			bC = bo
		} else {
			cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X)>>2))+uint32(_consts[65]))))
			bp = 24
			Y = base.I32_rotl(bo, bp)
			bA = 8
			bq = 255
			cy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(bA)%32))&bq)+uint32(_consts[66]))))
			cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y&bq)+uint32(_consts[66]))))
			bB = 16
			cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(bB)%32))&bq)+uint32(_consts[66]))))
			cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(bp)%32)))+uint32(_consts[66]))))
			bC = cx ^ (cy<<(uint(bA)%32) | cz | cA<<(uint(bB)%32) | cB<<(uint(bp)%32))
		}
		cC = *(*int32)(unsafe.Add(a, uint32(W)))
		bD = bC ^ cC
		*(*int32)(unsafe.Add(a, uint32(W+16))) = bD
		bE = X + 1
		if bE != 44 {
			W = W + 4
			bo = bD
			X = bE
			continue
		}
		break
		break
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cD
	iu = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+516))) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+524))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+532))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+540))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+548))) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+556))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+564))) = iA
	cE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+572))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(by - -64))) = cF
	iB = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+580))) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+588))) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+596))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+604))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+612))) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+620))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+628))) = iH
	cG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+636))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+640))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+644))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+648))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+652))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+656))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+660))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+664))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+668))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+672))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+676))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+680))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+684))) = cS
	m.G0 = c + 176
	bF = b + 336
	cT = m.G0
	d = cT - 176
	m.G0 = d
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	bG = 4
	iI = *(*int64)(unsafe.Add(a, uint32(l2+bG)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = iI
	bH = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bH
	Z = d
	br = bH
	aa = bG
	for {
		if aa&3 != 0 {
			bK = br
		} else {
			cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>2))+uint32(_consts[65]))))
			bs = 24
			ab = base.I32_rotl(br, bs)
			bI = 8
			bt = 255
			cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(bI)%32))&bt)+uint32(_consts[66]))))
			cX = int32(*(*uint8)(unsafe.Add(a, uint32(ab&bt)+uint32(_consts[66]))))
			bJ = 16
			cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(bJ)%32))&bt)+uint32(_consts[66]))))
			cZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(bs)%32)))+uint32(_consts[66]))))
			bK = cV ^ (cW<<(uint(bI)%32) | cX | cY<<(uint(bJ)%32) | cZ<<(uint(bs)%32))
		}
		c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
		bL = bK ^ c0
		*(*int32)(unsafe.Add(a, uint32(Z+16))) = bL
		bM = aa + 1
		if bM != 44 {
			Z = Z + 4
			br = bL
			aa = bM
			continue
		}
		break
		break
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c1
	iJ = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b+340))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b+348))) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b+356))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b+364))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b+372))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b+380))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = iP
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b+396))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bF - -64))) = c3
	iQ = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(b+444))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(b+452))) = iW
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b+460))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(b+464))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b+468))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b+476))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b+480))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(b+488))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(b+492))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(b+496))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(b+500))) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(b+504))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(b+508))) = dg
	m.G0 = d + 176
	dh = *(*int32)(unsafe.Add(a, uint32(b)+592))
	di = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bN = dh ^ di
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bN
	dj = *(*int32)(unsafe.Add(a, uint32(b)+596))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bO = dj ^ dk
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bO
	dl = *(*int32)(unsafe.Add(a, uint32(b)+600))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bP = dl ^ dm
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bP
	dn = *(*int32)(unsafe.Add(a, uint32(b)+604))
	do = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bQ = dn ^ do
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bQ
	ac = bN | bO | bP | bQ
	if int32(uint32(ac)>>24)|(ac|(int32(uint32(ac)>>16)|int32(uint32(ac)>>8)))&255 == 0 {
		dp = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		f = 90
		dq = dp ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(dq)
		dr = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
		ds = dr ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(ds)
		dt = int32(*(*uint8)(unsafe.Add(a, uint32(l2+2))))
		du = dt ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(du)
		dv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+3))))
		dw = dv ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(dw)
		bR = 4
		dx = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bR))))
		dy = dx ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(dy)
		dz = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
		dA = dz ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+325)) = uint8(dA)
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+6))))
		dC = dB ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+326)) = uint8(dC)
		dD = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
		dE = dD ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(dE)
		dF = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
		dG = dF ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(dG)
		dH = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
		dI = dH ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+329)) = uint8(dI)
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+10))))
		dK = dJ ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+330)) = uint8(dK)
		dL = int32(*(*uint8)(unsafe.Add(a, uint32(l2+11))))
		dM = dL ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+331)) = uint8(dM)
		dN = int32(*(*uint8)(unsafe.Add(a, uint32(l2+12))))
		dO = dN ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(dO)
		dP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
		dQ = dP ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+333)) = uint8(dQ)
		dR = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
		dS = dR ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+334)) = uint8(dS)
		dT = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
		dU = dT ^ f
		*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dU)
		bS = b + 336
		dV = m.G0
		e = dV - 176
		m.G0 = e
		dW = *(*int32)(unsafe.Add(a, uint32(b+320)))
		*(*int32)(unsafe.Add(a, uint32(e))) = dW
		iX = *(*int64)(unsafe.Add(a, uint32(b+324)))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = iX
		bT = *(*int32)(unsafe.Add(a, uint32(b+332)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bT
		ad = e
		bu = bT
		ae = bR
		for {
			if ae&3 != 0 {
				bW = bu
			} else {
				dX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae)>>2))+uint32(_consts[65]))))
				bv = 24
				af = base.I32_rotl(bu, bv)
				bU = 8
				bw = 255
				dY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(bU)%32))&bw)+uint32(_consts[66]))))
				dZ = int32(*(*uint8)(unsafe.Add(a, uint32(af&bw)+uint32(_consts[66]))))
				bV = 16
				d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(bV)%32))&bw)+uint32(_consts[66]))))
				d1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(bv)%32)))+uint32(_consts[66]))))
				bW = dX ^ (dY<<(uint(bU)%32) | dZ | d0<<(uint(bV)%32) | d1<<(uint(bv)%32))
			}
			d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
			bX = bW ^ d2
			*(*int32)(unsafe.Add(a, uint32(ad+16))) = bX
			bY = ae + 1
			if bY != 44 {
				ad = ad + 4
				bu = bX
				ae = bY
				continue
			}
			break
			break
		}
		d3 = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(bS))) = d3
		iY = *(*int64)(unsafe.Add(a, uint32(e)+4))
		*(*int64)(unsafe.Add(a, uint32(b+340))) = iY
		iZ = *(*int64)(unsafe.Add(a, uint32(e)+12))
		*(*int64)(unsafe.Add(a, uint32(b+348))) = iZ
		i0 = *(*int64)(unsafe.Add(a, uint32(e)+20))
		*(*int64)(unsafe.Add(a, uint32(b+356))) = i0
		i1 = *(*int64)(unsafe.Add(a, uint32(e)+28))
		*(*int64)(unsafe.Add(a, uint32(b+364))) = i1
		i2 = *(*int64)(unsafe.Add(a, uint32(e)+36))
		*(*int64)(unsafe.Add(a, uint32(b+372))) = i2
		i3 = *(*int64)(unsafe.Add(a, uint32(e)+44))
		*(*int64)(unsafe.Add(a, uint32(b+380))) = i3
		i4 = *(*int64)(unsafe.Add(a, uint32(e)+52))
		*(*int64)(unsafe.Add(a, uint32(b+388))) = i4
		d4 = *(*int32)(unsafe.Add(a, uint32(e)+60))
		*(*int32)(unsafe.Add(a, uint32(b+396))) = d4
		d5 = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(bS - -64))) = d5
		i5 = *(*int64)(unsafe.Add(a, uint32(e)+68))
		*(*int64)(unsafe.Add(a, uint32(b+404))) = i5
		i6 = *(*int64)(unsafe.Add(a, uint32(e)+76))
		*(*int64)(unsafe.Add(a, uint32(b+412))) = i6
		i7 = *(*int64)(unsafe.Add(a, uint32(e)+84))
		*(*int64)(unsafe.Add(a, uint32(b+420))) = i7
		i8 = *(*int64)(unsafe.Add(a, uint32(e)+92))
		*(*int64)(unsafe.Add(a, uint32(b+428))) = i8
		i9 = *(*int64)(unsafe.Add(a, uint32(e)+100))
		*(*int64)(unsafe.Add(a, uint32(b+436))) = i9
		ja = *(*int64)(unsafe.Add(a, uint32(e)+108))
		*(*int64)(unsafe.Add(a, uint32(b+444))) = ja
		jb = *(*int64)(unsafe.Add(a, uint32(e)+116))
		*(*int64)(unsafe.Add(a, uint32(b+452))) = jb
		d6 = *(*int32)(unsafe.Add(a, uint32(e)+124))
		*(*int32)(unsafe.Add(a, uint32(b+460))) = d6
		d7 = *(*int32)(unsafe.Add(a, uint32(e)+128))
		*(*int32)(unsafe.Add(a, uint32(b+464))) = d7
		d8 = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(b+468))) = d8
		d9 = *(*int32)(unsafe.Add(a, uint32(e)+136))
		*(*int32)(unsafe.Add(a, uint32(b+472))) = d9
		ea = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(b+476))) = ea
		eb = *(*int32)(unsafe.Add(a, uint32(e)+144))
		*(*int32)(unsafe.Add(a, uint32(b+480))) = eb
		ec = *(*int32)(unsafe.Add(a, uint32(e)+148))
		*(*int32)(unsafe.Add(a, uint32(b+484))) = ec
		ed = *(*int32)(unsafe.Add(a, uint32(e)+152))
		*(*int32)(unsafe.Add(a, uint32(b+488))) = ed
		ee = *(*int32)(unsafe.Add(a, uint32(e)+156))
		*(*int32)(unsafe.Add(a, uint32(b+492))) = ee
		ef = *(*int32)(unsafe.Add(a, uint32(e)+160))
		*(*int32)(unsafe.Add(a, uint32(b+496))) = ef
		eg = *(*int32)(unsafe.Add(a, uint32(e)+164))
		*(*int32)(unsafe.Add(a, uint32(b+500))) = eg
		eh = *(*int32)(unsafe.Add(a, uint32(e)+168))
		*(*int32)(unsafe.Add(a, uint32(b+504))) = eh
		ei = *(*int32)(unsafe.Add(a, uint32(e)+172))
		*(*int32)(unsafe.Add(a, uint32(b+508))) = ei
		m.G0 = e + 176
	} else {
	}
	Fn27431(m, b+736, l1, b+512)
	a = m.M
	bZ = b + 752
	base.MemoryCopy(m, bZ, b+336, int32(176))
	bx = 0
	for {
		ag = bZ + bx
		b0 = ag + 28
		b1 = 16
		b2 = ag + b1
		ej = *(*int32)(unsafe.Add(a, uint32(b2)))
		ek = Fn27409(m, ej)
		a = m.M
		b3 = ag + 20
		el = *(*int32)(unsafe.Add(a, uint32(b3)))
		em = Fn27409(m, el)
		a = m.M
		b4 = ag + 24
		en = *(*int32)(unsafe.Add(a, uint32(b4)))
		eo = Fn27409(m, en)
		a = m.M
		ep = *(*int32)(unsafe.Add(a, uint32(b0)))
		eq = Fn27409(m, ep)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b0))) = eq
		*(*int32)(unsafe.Add(a, uint32(b4))) = eo
		*(*int32)(unsafe.Add(a, uint32(b3))) = em
		*(*int32)(unsafe.Add(a, uint32(b2))) = ek
		b5 = bx + b1
		if b5 != 144 {
			bx = b5
			continue
		}
		break
		break
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	er = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	es = *(*int32)(unsafe.Add(a, uint32(b)+916))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b6 ^ (er ^ es)
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	r = 16
	et = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+912))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = b7 ^ (et ^ eu)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	ev = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+924))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = b8 ^ (ev ^ ew)
	s = 24
	ex = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+920))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = ex ^ ey ^ b9
	jc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jf
	ah = b + 704
	ai = b + 304
	aj = b + 288
	ez = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	u = 8
	g = 255
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(u)%32))&g)+uint32(_consts[71]))))
	al = *(*int32)(unsafe.Add(a, uint32(ai)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(al&g)+uint32(_consts[71]))))
	am = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(r)%32))&g)+uint32(_consts[71]))))
	an = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(s)%32)))+uint32(_consts[71]))))
	eE = Fn27409(m, eA<<(uint(u)%32)|eB|eC<<(uint(r)%32)|eD<<(uint(s)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = ez ^ eE
	eF = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(an&g)+uint32(_consts[71]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(u)%32))&g)+uint32(_consts[71]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(r)%32))&g)+uint32(_consts[71]))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(s)%32)))+uint32(_consts[71]))))
	eK = Fn27409(m, eG|eH<<(uint(u)%32)|eI<<(uint(r)%32)|eJ<<(uint(s)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = eF ^ eK
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(am&g)+uint32(_consts[71]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(u)%32))&g)+uint32(_consts[71]))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(r)%32))&g)+uint32(_consts[71]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(s)%32)))+uint32(_consts[71]))))
	eQ = Fn27409(m, eM|eN<<(uint(u)%32)|eO<<(uint(r)%32)|eP<<(uint(s)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = eL ^ eQ
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ak&g)+uint32(_consts[71]))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(u)%32))&g)+uint32(_consts[71]))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(r)%32))&g)+uint32(_consts[71]))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(s)%32)))+uint32(_consts[71]))))
	eW = Fn27409(m, eS|eT<<(uint(u)%32)|eU<<(uint(r)%32)|eV<<(uint(s)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = eR ^ eW
	ca = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	jg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jh
	ao = b + 704
	ap = b + 272
	aq = b + 256
	eX = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	v = 8
	h = 255
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(v)%32))&h)+uint32(_consts[71]))))
	as = *(*int32)(unsafe.Add(a, uint32(ap)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(as&h)+uint32(_consts[71]))))
	at = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = 16
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(w)%32))&h)+uint32(_consts[71]))))
	au = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x = 24
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(x)%32)))+uint32(_consts[71]))))
	e2 = Fn27409(m, eY<<(uint(v)%32)|eZ|e0<<(uint(w)%32)|e1<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = eX ^ e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(au&h)+uint32(_consts[71]))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(v)%32))&h)+uint32(_consts[71]))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(w)%32))&h)+uint32(_consts[71]))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(x)%32)))+uint32(_consts[71]))))
	e8 = Fn27409(m, e4|e5<<(uint(v)%32)|e6<<(uint(w)%32)|e7<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e3 ^ e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(at&h)+uint32(_consts[71]))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(v)%32))&h)+uint32(_consts[71]))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(w)%32))&h)+uint32(_consts[71]))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32)))+uint32(_consts[71]))))
	fe = Fn27409(m, fa|fb<<(uint(v)%32)|fc<<(uint(w)%32)|fd<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = e9 ^ fe
	ff = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ar&h)+uint32(_consts[71]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(v)%32))&h)+uint32(_consts[71]))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(w)%32))&h)+uint32(_consts[71]))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(x)%32)))+uint32(_consts[71]))))
	fk = Fn27409(m, fg|fh<<(uint(v)%32)|fi<<(uint(w)%32)|fj<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ff ^ fk
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cc
	ji = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jj
	av = b + 704
	aw = b + 240
	ax = b + 224
	fl = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	y = 8
	i = 255
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(y)%32))&i)+uint32(_consts[71]))))
	az = *(*int32)(unsafe.Add(a, uint32(aw)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(az&i)+uint32(_consts[71]))))
	aA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	z = 16
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(z)%32))&i)+uint32(_consts[71]))))
	aB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	A = 24
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(A)%32)))+uint32(_consts[71]))))
	fq = Fn27409(m, fm<<(uint(y)%32)|fn|fo<<(uint(z)%32)|fp<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = fl ^ fq
	fr = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aB&i)+uint32(_consts[71]))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(y)%32))&i)+uint32(_consts[71]))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(z)%32))&i)+uint32(_consts[71]))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(A)%32)))+uint32(_consts[71]))))
	fw = Fn27409(m, fs|ft<<(uint(y)%32)|fu<<(uint(z)%32)|fv<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fr ^ fw
	fx = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aA&i)+uint32(_consts[71]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(y)%32))&i)+uint32(_consts[71]))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(z)%32))&i)+uint32(_consts[71]))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(A)%32)))+uint32(_consts[71]))))
	fC = Fn27409(m, fy|fz<<(uint(y)%32)|fA<<(uint(z)%32)|fB<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = fx ^ fC
	fD = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ay&i)+uint32(_consts[71]))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(y)%32))&i)+uint32(_consts[71]))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(z)%32))&i)+uint32(_consts[71]))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(A)%32)))+uint32(_consts[71]))))
	fI = Fn27409(m, fE|fF<<(uint(y)%32)|fG<<(uint(z)%32)|fH<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = fD ^ fI
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ce
	jk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jl
	aC = b + 704
	aD = b + 208
	aE = b + 192
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	B = 8
	j = 255
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(B)%32))&j)+uint32(_consts[71]))))
	aG = *(*int32)(unsafe.Add(a, uint32(aD)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aG&j)+uint32(_consts[71]))))
	aH = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	C = 16
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(C)%32))&j)+uint32(_consts[71]))))
	aI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	D = 24
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(D)%32)))+uint32(_consts[71]))))
	fO = Fn27409(m, fK<<(uint(B)%32)|fL|fM<<(uint(C)%32)|fN<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC))) = fJ ^ fO
	fP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aI&j)+uint32(_consts[71]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(B)%32))&j)+uint32(_consts[71]))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(C)%32))&j)+uint32(_consts[71]))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(D)%32)))+uint32(_consts[71]))))
	fU = Fn27409(m, fQ|fR<<(uint(B)%32)|fS<<(uint(C)%32)|fT<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fP ^ fU
	fV = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aH&j)+uint32(_consts[71]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(B)%32))&j)+uint32(_consts[71]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(C)%32))&j)+uint32(_consts[71]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(D)%32)))+uint32(_consts[71]))))
	f0 = Fn27409(m, fW|fX<<(uint(B)%32)|fY<<(uint(C)%32)|fZ<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = fV ^ f0
	f1 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF&j)+uint32(_consts[71]))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(B)%32))&j)+uint32(_consts[71]))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(C)%32))&j)+uint32(_consts[71]))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(D)%32)))+uint32(_consts[71]))))
	f6 = Fn27409(m, f2|f3<<(uint(B)%32)|f4<<(uint(C)%32)|f5<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = f1 ^ f6
	cg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	jm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jn
	aJ = b + 704
	aK = b + 176
	aL = b + 160
	f7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	E = 8
	k = 255
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(E)%32))&k)+uint32(_consts[71]))))
	aN = *(*int32)(unsafe.Add(a, uint32(aK)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(aN&k)+uint32(_consts[71]))))
	aO = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	F = 16
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(F)%32))&k)+uint32(_consts[71]))))
	aP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	G = 24
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(G)%32)))+uint32(_consts[71]))))
	gc = Fn27409(m, f8<<(uint(E)%32)|f9|ga<<(uint(F)%32)|gb<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7 ^ gc
	gd = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aP&k)+uint32(_consts[71]))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(E)%32))&k)+uint32(_consts[71]))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(F)%32))&k)+uint32(_consts[71]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(G)%32)))+uint32(_consts[71]))))
	gi = Fn27409(m, ge|gf<<(uint(E)%32)|gg<<(uint(F)%32)|gh<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = gd ^ gi
	gj = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aO&k)+uint32(_consts[71]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(E)%32))&k)+uint32(_consts[71]))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(F)%32))&k)+uint32(_consts[71]))))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(G)%32)))+uint32(_consts[71]))))
	gp = Fn27409(m, gk|gl<<(uint(E)%32)|gm<<(uint(F)%32)|gn<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = gj ^ gp
	gq = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(aM&k)+uint32(_consts[71]))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(E)%32))&k)+uint32(_consts[71]))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(F)%32))&k)+uint32(_consts[71]))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(G)%32)))+uint32(_consts[71]))))
	gv = Fn27409(m, gr|gs<<(uint(E)%32)|gt<<(uint(F)%32)|gu<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = gq ^ gv
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	jo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jp
	aQ = b + 704
	aR = b + 144
	aS = b + 128
	gw = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	H = 8
	l = 255
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(H)%32))&l)+uint32(_consts[71]))))
	aU = *(*int32)(unsafe.Add(a, uint32(aR)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aU&l)+uint32(_consts[71]))))
	aV = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	I = 16
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(I)%32))&l)+uint32(_consts[71]))))
	aW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	J = 24
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(J)%32)))+uint32(_consts[71]))))
	gB = Fn27409(m, gx<<(uint(H)%32)|gy|gz<<(uint(I)%32)|gA<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gw ^ gB
	gC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aW&l)+uint32(_consts[71]))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(H)%32))&l)+uint32(_consts[71]))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(I)%32))&l)+uint32(_consts[71]))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(J)%32)))+uint32(_consts[71]))))
	gH = Fn27409(m, gD|gE<<(uint(H)%32)|gF<<(uint(I)%32)|gG<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = gC ^ gH
	gI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV&l)+uint32(_consts[71]))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(H)%32))&l)+uint32(_consts[71]))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(I)%32))&l)+uint32(_consts[71]))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(J)%32)))+uint32(_consts[71]))))
	gN = Fn27409(m, gJ|gK<<(uint(H)%32)|gL<<(uint(I)%32)|gM<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gI ^ gN
	gO = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aT&l)+uint32(_consts[71]))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(H)%32))&l)+uint32(_consts[71]))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(I)%32))&l)+uint32(_consts[71]))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(J)%32)))+uint32(_consts[71]))))
	gT = Fn27409(m, gP|gQ<<(uint(H)%32)|gR<<(uint(I)%32)|gS<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gO ^ gT
	ck = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	jq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jr
	aX = b + 704
	aY = b + 112
	aZ = b + 96
	gU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	K = 8
	n = 255
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(K)%32))&n)+uint32(_consts[71]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a1&n)+uint32(_consts[71]))))
	a2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	L = 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(L)%32))&n)+uint32(_consts[71]))))
	a3 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	N = 24
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(N)%32)))+uint32(_consts[71]))))
	gZ = Fn27409(m, gV<<(uint(K)%32)|gW|gX<<(uint(L)%32)|gY<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX))) = gU ^ gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(a3&n)+uint32(_consts[71]))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(K)%32))&n)+uint32(_consts[71]))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(L)%32))&n)+uint32(_consts[71]))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(N)%32)))+uint32(_consts[71]))))
	g5 = Fn27409(m, g1|g2<<(uint(K)%32)|g3<<(uint(L)%32)|g4<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = g0 ^ g5
	g6 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2&n)+uint32(_consts[71]))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(K)%32))&n)+uint32(_consts[71]))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(L)%32))&n)+uint32(_consts[71]))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(N)%32)))+uint32(_consts[71]))))
	hb = Fn27409(m, g7|g8<<(uint(K)%32)|g9<<(uint(L)%32)|ha<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = g6 ^ hb
	hc = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(a0&n)+uint32(_consts[71]))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(K)%32))&n)+uint32(_consts[71]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(L)%32))&n)+uint32(_consts[71]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(N)%32)))+uint32(_consts[71]))))
	hh = Fn27409(m, hd|he<<(uint(K)%32)|hf<<(uint(L)%32)|hg<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = hc ^ hh
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	js = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jt
	a4 = b + 704
	a5 = b + 80
	a6 = b - -64
	hi = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	O = 8
	o = 255
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(O)%32))&o)+uint32(_consts[71]))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(a8&o)+uint32(_consts[71]))))
	a9 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	P = 16
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(P)%32))&o)+uint32(_consts[71]))))
	ba = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	Q = 24
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(Q)%32)))+uint32(_consts[71]))))
	hn = Fn27409(m, hj<<(uint(O)%32)|hk|hl<<(uint(P)%32)|hm<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4))) = hi ^ hn
	ho = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ba&o)+uint32(_consts[71]))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(O)%32))&o)+uint32(_consts[71]))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(P)%32))&o)+uint32(_consts[71]))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(Q)%32)))+uint32(_consts[71]))))
	ht = Fn27409(m, hp|hq<<(uint(O)%32)|hr<<(uint(P)%32)|hs<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ho ^ ht
	hu = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(a9&o)+uint32(_consts[71]))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(O)%32))&o)+uint32(_consts[71]))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(P)%32))&o)+uint32(_consts[71]))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(Q)%32)))+uint32(_consts[71]))))
	hz = Fn27409(m, hv|hw<<(uint(O)%32)|hx<<(uint(P)%32)|hy<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = hu ^ hz
	hA = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(a7&o)+uint32(_consts[71]))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(O)%32))&o)+uint32(_consts[71]))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(P)%32))&o)+uint32(_consts[71]))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(Q)%32)))+uint32(_consts[71]))))
	hF = Fn27409(m, hB|hC<<(uint(O)%32)|hD<<(uint(P)%32)|hE<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = hA ^ hF
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	ju = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jv
	bb = b + 704
	bc = b + 48
	bd = b + 32
	hG = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	R = 8
	p = 255
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(R)%32))&p)+uint32(_consts[71]))))
	bf = *(*int32)(unsafe.Add(a, uint32(bc)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bf&p)+uint32(_consts[71]))))
	bg = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	S = 16
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(S)%32))&p)+uint32(_consts[71]))))
	bh = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	T = 24
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(T)%32)))+uint32(_consts[71]))))
	hL = Fn27409(m, hH<<(uint(R)%32)|hI|hJ<<(uint(S)%32)|hK<<(uint(T)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb))) = hG ^ hL
	hM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bh&p)+uint32(_consts[71]))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(R)%32))&p)+uint32(_consts[71]))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(S)%32))&p)+uint32(_consts[71]))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(T)%32)))+uint32(_consts[71]))))
	hR = Fn27409(m, hN|hO<<(uint(R)%32)|hP<<(uint(S)%32)|hQ<<(uint(T)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = hM ^ hR
	hS = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bg&p)+uint32(_consts[71]))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(R)%32))&p)+uint32(_consts[71]))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(S)%32))&p)+uint32(_consts[71]))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(T)%32)))+uint32(_consts[71]))))
	hX = Fn27409(m, hT|hU<<(uint(R)%32)|hV<<(uint(S)%32)|hW<<(uint(T)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = hS ^ hX
	hY = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(be&p)+uint32(_consts[71]))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(R)%32))&p)+uint32(_consts[71]))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(S)%32))&p)+uint32(_consts[71]))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(T)%32)))+uint32(_consts[71]))))
	h3 = Fn27409(m, hZ|h0<<(uint(R)%32)|h1<<(uint(S)%32)|h2<<(uint(T)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = hY ^ h3
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+764))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b8 ^ h4
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b9 ^ h5
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+756))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b6 ^ h6
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b7 ^ h7
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cq
	jw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = jx
	bi = b + 704
	t = 16
	bj = b + t
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	U = 8
	q = 255
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(U)%32))&q)+uint32(_consts[71]))))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bl&q)+uint32(_consts[71]))))
	bm = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(t)%32))&q)+uint32(_consts[71]))))
	bn = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	V = 24
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(V)%32)))+uint32(_consts[71]))))
	*(*int32)(unsafe.Add(a, uint32(bi))) = h8 ^ (h9<<(uint(U)%32) | ia | ib<<(uint(t)%32) | ic<<(uint(V)%32))
	id = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bn&q)+uint32(_consts[71]))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(U)%32))&q)+uint32(_consts[71]))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(t)%32))&q)+uint32(_consts[71]))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(V)%32)))+uint32(_consts[71]))))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = id ^ (ie | ig<<(uint(U)%32) | ih<<(uint(t)%32) | ii<<(uint(V)%32))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bm&q)+uint32(_consts[71]))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(U)%32))&q)+uint32(_consts[71]))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(t)%32))&q)+uint32(_consts[71]))))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(V)%32)))+uint32(_consts[71]))))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = ij ^ (ik | il<<(uint(U)%32) | im<<(uint(t)%32) | in<<(uint(V)%32))
	io = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bk&q)+uint32(_consts[71]))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(U)%32))&q)+uint32(_consts[71]))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(t)%32))&q)+uint32(_consts[71]))))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(V)%32)))+uint32(_consts[71]))))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = io ^ (ip | iq<<(uint(U)%32) | ir<<(uint(t)%32) | is<<(uint(V)%32))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = cs
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 928
	return
}
func Fn27433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, bZ, b, a9, b0, c, b1, ba, bb, x, aG, y, b2, aH, z, bc int32
	var aI, b3, b4, bd, b5, b6, be, b7, bf, bg, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, bh, co, d, cp, bi, A int32
	var aJ, B, cq, aK, C, bj, aL, cr, cs, bk, ct, cu, bl, cv, bm, bn int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, bo, cO, cP, bp, cQ, cR, bq, cS, cT, br, D, cU, g, cV int32
	var cW, cX, cY, cZ, c0, c1, bs, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bt int32
	var dq, e, dr, bu, E, aM, F, ds, aN, G, bv, aO, dt, du, bw, dv int32
	var dw, bx, dx, by, bz, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, bA, bB, bC, bD, bE, q, aP, H, aQ int32
	var I, aR, J, aS, K, aT, L, aU, N, aV, O, aW, P, aX, Q, aY int32
	var R, aZ, S, a0, a1, a2, a3, a4, dQ, dR, o, T, a5, a6, bF, dS int32
	var bG, dT, bH, dU, dV, dW, dX, U, bI, V, W, X, dY, Y, Z, i int32
	var dZ, aa, ab, d0, ac, ad, d1, ae, af, ag, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, bJ, ah, ai, aj, ei, ak int32
	var al, j, ej, am, an, ek, ao, ap, el, aq, ar, as, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, bK, at, au, av int32
	var eC, aw, r, k, eD, ax, eE, ay, s, eF, az, t, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, aA, p, aB, eW int32
	var aC, u, l, eX, aD, eY, aE, eZ, aF, v, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, bL, bM, bN, bO, fg, h int32
	var bP, bQ, fh, fi, bR, f, bS, bT, fj, bU, bV, bW, bX, bY int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, w, a7, a8 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int64
	_ = dO
	n = 0
	bZ = m.G0
	b = bZ - 560
	m.G0 = b
	a9 = b + 384
	b0 = m.G0
	c = b0 - 176
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	ba = 4
	fk = *(*int64)(unsafe.Add(a, uint32(l2+ba)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fk
	bb = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	x = c
	aG = bb
	y = ba
	for {
		if y&3 != 0 {
			be = aG
		} else {
			b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>2))+uint32(_consts[65]))))
			aH = 24
			z = base.I32_rotl(aG, aH)
			bc = 8
			aI = 255
			b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bc)%32))&aI)+uint32(_consts[66]))))
			b4 = int32(*(*uint8)(unsafe.Add(a, uint32(z&aI)+uint32(_consts[66]))))
			bd = 16
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bd)%32))&aI)+uint32(_consts[66]))))
			b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(aH)%32)))+uint32(_consts[66]))))
			be = b2 ^ (b3<<(uint(bc)%32) | b4 | b5<<(uint(bd)%32) | b6<<(uint(aH)%32))
		}
		b7 = *(*int32)(unsafe.Add(a, uint32(x)))
		bf = be ^ b7
		*(*int32)(unsafe.Add(a, uint32(x+16))) = bf
		bg = y + 1
		if bg != 44 {
			x = x + 4
			aG = bf
			y = bg
			continue
		}
		break
		break
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b8
	fl = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+396))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = fr
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(a9 - -64))) = ca
	fs = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+452))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+460))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+468))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+476))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+484))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+492))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+500))) = fy
	cb = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+508))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+512))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+516))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+520))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+524))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+528))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+532))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+536))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+540))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+544))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+548))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+552))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+556))) = cn
	m.G0 = c + 176
	bh = b + 208
	co = m.G0
	d = co - 176
	m.G0 = d
	cp = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	fz = *(*int64)(unsafe.Add(a, uint32(l2+20)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = fz
	bi = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi
	A = d
	aJ = bi
	B = 4
	for {
		if B&3 != 0 {
			bl = aJ
		} else {
			cq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>2))+uint32(_consts[65]))))
			aK = 24
			C = base.I32_rotl(aJ, aK)
			bj = 8
			aL = 255
			cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(bj)%32))&aL)+uint32(_consts[66]))))
			cs = int32(*(*uint8)(unsafe.Add(a, uint32(C&aL)+uint32(_consts[66]))))
			bk = 16
			ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(bk)%32))&aL)+uint32(_consts[66]))))
			cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(aK)%32)))+uint32(_consts[66]))))
			bl = cq ^ (cr<<(uint(bj)%32) | cs | ct<<(uint(bk)%32) | cu<<(uint(aK)%32))
		}
		cv = *(*int32)(unsafe.Add(a, uint32(A)))
		bm = bl ^ cv
		*(*int32)(unsafe.Add(a, uint32(A+16))) = bm
		bn = B + 1
		if bn != 44 {
			A = A + 4
			aJ = bm
			B = bn
			continue
		}
		break
		break
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cw
	fA = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b+212))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b+220))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b+228))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b+236))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b+244))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b+252))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b+260))) = fG
	cx = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b+268))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bh - -64))) = cy
	fH = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b+276))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(b+284))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b+292))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b+300))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b+308))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(b+316))) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(b+324))) = fN
	cz = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b+332))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(b+336))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b+340))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(b+344))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b+352))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(b+356))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(b+360))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(b+364))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(b+368))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(b+372))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(b+376))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = cL
	m.G0 = d + 176
	cM = *(*int32)(unsafe.Add(a, uint32(b)+464))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bo = cM ^ cN
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bo
	cO = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bp = cO ^ cP
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bp
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bq = cQ ^ cR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bq
	cS = *(*int32)(unsafe.Add(a, uint32(b)+476))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	br = cS ^ cT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	D = bo | bp | bq | br
	if int32(uint32(D)>>24)|(D|(int32(uint32(D)>>16)|int32(uint32(D)>>8)))&255 == 0 {
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		g = 90
		cV = cU ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(cV)
		cW = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
		cX = cW ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(cX)
		cY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+2))))
		cZ = cY ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(cZ)
		c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+3))))
		c1 = c0 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(c1)
		bs = 4
		c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bs))))
		c3 = c2 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(c3)
		c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
		c5 = c4 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+197)) = uint8(c5)
		c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+6))))
		c7 = c6 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+198)) = uint8(c7)
		c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
		c9 = c8 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+199)) = uint8(c9)
		da = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
		db = da ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(db)
		dc = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
		dd = dc ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(dd)
		de = int32(*(*uint8)(unsafe.Add(a, uint32(l2+10))))
		df = de ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+202)) = uint8(df)
		dg = int32(*(*uint8)(unsafe.Add(a, uint32(l2+11))))
		dh = dg ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(dh)
		di = int32(*(*uint8)(unsafe.Add(a, uint32(l2+12))))
		dj = di ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(dj)
		dk = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
		dl = dk ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(dl)
		dm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
		dn = dm ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+206)) = uint8(dn)
		do = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
		dp = do ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+207)) = uint8(dp)
		bt = b + 208
		dq = m.G0
		e = dq - 176
		m.G0 = e
		dr = *(*int32)(unsafe.Add(a, uint32(b+192)))
		*(*int32)(unsafe.Add(a, uint32(e))) = dr
		fO = *(*int64)(unsafe.Add(a, uint32(b+196)))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = fO
		bu = *(*int32)(unsafe.Add(a, uint32(b+204)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
		E = e
		aM = bu
		F = bs
		for {
			if F&3 != 0 {
				bx = aM
			} else {
				ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>2))+uint32(_consts[65]))))
				aN = 24
				G = base.I32_rotl(aM, aN)
				bv = 8
				aO = 255
				dt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bv)%32))&aO)+uint32(_consts[66]))))
				du = int32(*(*uint8)(unsafe.Add(a, uint32(G&aO)+uint32(_consts[66]))))
				bw = 16
				dv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bw)%32))&aO)+uint32(_consts[66]))))
				dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(aN)%32)))+uint32(_consts[66]))))
				bx = ds ^ (dt<<(uint(bv)%32) | du | dv<<(uint(bw)%32) | dw<<(uint(aN)%32))
			}
			dx = *(*int32)(unsafe.Add(a, uint32(E)))
			by = bx ^ dx
			*(*int32)(unsafe.Add(a, uint32(E+16))) = by
			bz = F + 1
			if bz != 44 {
				E = E + 4
				aM = by
				F = bz
				continue
			}
			break
			break
		}
		dy = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(bt))) = dy
		fP = *(*int64)(unsafe.Add(a, uint32(e)+4))
		*(*int64)(unsafe.Add(a, uint32(b+212))) = fP
		fQ = *(*int64)(unsafe.Add(a, uint32(e)+12))
		*(*int64)(unsafe.Add(a, uint32(b+220))) = fQ
		fR = *(*int64)(unsafe.Add(a, uint32(e)+20))
		*(*int64)(unsafe.Add(a, uint32(b+228))) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(e)+28))
		*(*int64)(unsafe.Add(a, uint32(b+236))) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(e)+36))
		*(*int64)(unsafe.Add(a, uint32(b+244))) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(e)+44))
		*(*int64)(unsafe.Add(a, uint32(b+252))) = fU
		fV = *(*int64)(unsafe.Add(a, uint32(e)+52))
		*(*int64)(unsafe.Add(a, uint32(b+260))) = fV
		dz = *(*int32)(unsafe.Add(a, uint32(e)+60))
		*(*int32)(unsafe.Add(a, uint32(b+268))) = dz
		dA = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(bt - -64))) = dA
		fW = *(*int64)(unsafe.Add(a, uint32(e)+68))
		*(*int64)(unsafe.Add(a, uint32(b+276))) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(e)+76))
		*(*int64)(unsafe.Add(a, uint32(b+284))) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(e)+84))
		*(*int64)(unsafe.Add(a, uint32(b+292))) = fY
		fZ = *(*int64)(unsafe.Add(a, uint32(e)+92))
		*(*int64)(unsafe.Add(a, uint32(b+300))) = fZ
		f0 = *(*int64)(unsafe.Add(a, uint32(e)+100))
		*(*int64)(unsafe.Add(a, uint32(b+308))) = f0
		f1 = *(*int64)(unsafe.Add(a, uint32(e)+108))
		*(*int64)(unsafe.Add(a, uint32(b+316))) = f1
		f2 = *(*int64)(unsafe.Add(a, uint32(e)+116))
		*(*int64)(unsafe.Add(a, uint32(b+324))) = f2
		dB = *(*int32)(unsafe.Add(a, uint32(e)+124))
		*(*int32)(unsafe.Add(a, uint32(b+332))) = dB
		dC = *(*int32)(unsafe.Add(a, uint32(e)+128))
		*(*int32)(unsafe.Add(a, uint32(b+336))) = dC
		dD = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(b+340))) = dD
		dE = *(*int32)(unsafe.Add(a, uint32(e)+136))
		*(*int32)(unsafe.Add(a, uint32(b+344))) = dE
		dF = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(b+348))) = dF
		dG = *(*int32)(unsafe.Add(a, uint32(e)+144))
		*(*int32)(unsafe.Add(a, uint32(b+352))) = dG
		dH = *(*int32)(unsafe.Add(a, uint32(e)+148))
		*(*int32)(unsafe.Add(a, uint32(b+356))) = dH
		dI = *(*int32)(unsafe.Add(a, uint32(e)+152))
		*(*int32)(unsafe.Add(a, uint32(b+360))) = dI
		dJ = *(*int32)(unsafe.Add(a, uint32(e)+156))
		*(*int32)(unsafe.Add(a, uint32(b+364))) = dJ
		dK = *(*int32)(unsafe.Add(a, uint32(e)+160))
		*(*int32)(unsafe.Add(a, uint32(b+368))) = dK
		dL = *(*int32)(unsafe.Add(a, uint32(e)+164))
		*(*int32)(unsafe.Add(a, uint32(b+372))) = dL
		dM = *(*int32)(unsafe.Add(a, uint32(e)+168))
		*(*int32)(unsafe.Add(a, uint32(b+376))) = dM
		dN = *(*int32)(unsafe.Add(a, uint32(e)+172))
		*(*int32)(unsafe.Add(a, uint32(b+380))) = dN
		m.G0 = e + 176
	} else {
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	dO = base.B2i32(a7|(a8^4294901760) == w)
	if a7|(a8^4294901760) == w {
		dP = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+186)) = uint16(dP)
		bA = -65536
		bB = 1
	} else {
		bA = 16777216
		bB = 0
	}
	if a7|(a8^4294901760) == w {
		bC = 96
	} else {
		bC = 0
	}
	bD = b + 368
	bE = b + 544
	aP = bA
	aQ = bB
	aR = 0
	aS = n
	aT = n
	aU = n
	aV = n
	aW = n
	aX = n
	aY = n
	aZ = n
	a0 = n
	a2 = bC
	a4 = n
	q = aP
	H = aQ
	I = aR
	J = aS
	K = aT
	L = aU
	N = aV
	O = aW
	P = aX
	Q = aY
	R = aZ
	S = a0
	a1 = a2
	a3 = a4
	for {
		dQ = *(*int32)(unsafe.Add(a, uint32(b)+396))
		*(*int32)(unsafe.Add(a, uint32(b)+172)) = dQ ^ q
		dR = *(*int32)(unsafe.Add(a, uint32(b)+220))
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = dR ^ q
		o = 255
		T = 16
		a5 = 24
		a6 = 8
		bF = P&o | (R&o<<(uint(T)%32) | S<<(uint(a5)%32) | Q&o<<(uint(a6)%32))
		dS = *(*int32)(unsafe.Add(a, uint32(b)+392))
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF ^ dS
		bG = K&o | (N&o<<(uint(T)%32) | O<<(uint(a5)%32) | L&o<<(uint(a6)%32))
		dT = *(*int32)(unsafe.Add(a, uint32(b)+388))
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG ^ dT
		bH = a3&o | (J&o<<(uint(T)%32) | H<<(uint(a5)%32) | I&o<<(uint(a6)%32))
		dU = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH ^ dU
		dV = *(*int32)(unsafe.Add(a, uint32(b)+216))
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = dV ^ bF
		dW = *(*int32)(unsafe.Add(a, uint32(b)+212))
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW ^ bG
		dX = *(*int32)(unsafe.Add(a, uint32(b)+208))
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = dX ^ bH
		U = T
		for {
			f3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
			*(*int64)(unsafe.Add(a, uint32(b)+112)) = f3
			f4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = f4
			bI = b + 384 + U
			f5 = *(*int64)(unsafe.Add(a, uint32(bI)))
			*(*int64)(unsafe.Add(a, uint32(b)+96)) = f5
			f6 = *(*int64)(unsafe.Add(a, uint32(bI)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = f6
			V = b + 128
			W = b + 112
			X = b + 96
			dY = *(*int32)(unsafe.Add(a, uint32(X)))
			Y = *(*int32)(unsafe.Add(a, uint32(W)+12))
			Z = 22
			i = 1020
			dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&i)+uint32(_consts[67])))
			aa = *(*int32)(unsafe.Add(a, uint32(W)+8))
			ab = 14
			d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ab)%32))&i)+uint32(_consts[68])))
			ac = *(*int32)(unsafe.Add(a, uint32(W)+4))
			ad = 6
			d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ad)%32))&i)+uint32(_consts[69])))
			ae = *(*int32)(unsafe.Add(a, uint32(W)))
			af = 255
			ag = 2
			d2 = *(*int32)(unsafe.Add(a, uint32(ae&af<<(uint(ag)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(V))) = dY ^ (dZ ^ (d0 ^ (d1 ^ d2)))
			d3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
			d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&i)+uint32(_consts[67])))
			d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ab)%32))&i)+uint32(_consts[68])))
			d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ad)%32))&i)+uint32(_consts[69])))
			d7 = *(*int32)(unsafe.Add(a, uint32(ac&af<<(uint(ag)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(V)+4)) = d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))
			d8 = *(*int32)(unsafe.Add(a, uint32(X)+8))
			d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Z)%32))&i)+uint32(_consts[67])))
			ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ab)%32))&i)+uint32(_consts[68])))
			eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ad)%32))&i)+uint32(_consts[69])))
			ec = *(*int32)(unsafe.Add(a, uint32(aa&af<<(uint(ag)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(V)+8)) = d8 ^ (d9 ^ (ea ^ (eb ^ ec)))
			ed = *(*int32)(unsafe.Add(a, uint32(X)+12))
			ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&i)+uint32(_consts[67])))
			ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ab)%32))&i)+uint32(_consts[68])))
			eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ad)%32))&i)+uint32(_consts[69])))
			eh = *(*int32)(unsafe.Add(a, uint32(Y&af<<(uint(ag)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(V)+12)) = ed ^ (ee ^ (ef ^ (eg ^ eh)))
			f7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+168)) = f7
			f8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+160)) = f8
			f9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
			ga = *(*int64)(unsafe.Add(a, uint32(b)+152))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = ga
			bJ = b + 208 + U
			gb = *(*int64)(unsafe.Add(a, uint32(bJ)))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = gb
			gc = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = gc
			ah = b + 128
			ai = b + 80
			aj = b - -64
			ei = *(*int32)(unsafe.Add(a, uint32(aj)))
			ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
			al = 22
			j = 1020
			ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&j)+uint32(_consts[67])))
			am = *(*int32)(unsafe.Add(a, uint32(ai)+8))
			an = 14
			ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(an)%32))&j)+uint32(_consts[68])))
			ao = *(*int32)(unsafe.Add(a, uint32(ai)+4))
			ap = 6
			el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ap)%32))&j)+uint32(_consts[69])))
			aq = *(*int32)(unsafe.Add(a, uint32(ai)))
			ar = 255
			as = 2
			em = *(*int32)(unsafe.Add(a, uint32(aq&ar<<(uint(as)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(ah))) = ei ^ (ej ^ (ek ^ (el ^ em)))
			en = *(*int32)(unsafe.Add(a, uint32(aj)+4))
			eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(al)%32))&j)+uint32(_consts[67])))
			ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(an)%32))&j)+uint32(_consts[68])))
			eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ap)%32))&j)+uint32(_consts[69])))
			er = *(*int32)(unsafe.Add(a, uint32(ao&ar<<(uint(as)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(ah)+4)) = en ^ (eo ^ (ep ^ (eq ^ er)))
			es = *(*int32)(unsafe.Add(a, uint32(aj)+8))
			et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(al)%32))&j)+uint32(_consts[67])))
			eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(an)%32))&j)+uint32(_consts[68])))
			ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ap)%32))&j)+uint32(_consts[69])))
			ew = *(*int32)(unsafe.Add(a, uint32(am&ar<<(uint(as)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(ah)+8)) = es ^ (et ^ (eu ^ (ev ^ ew)))
			ex = *(*int32)(unsafe.Add(a, uint32(aj)+12))
			ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&j)+uint32(_consts[67])))
			ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(an)%32))&j)+uint32(_consts[68])))
			eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ap)%32))&j)+uint32(_consts[69])))
			eB = *(*int32)(unsafe.Add(a, uint32(ak&ar<<(uint(as)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ex ^ (ey ^ (ez ^ (eA ^ eB)))
			gd = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+152)) = gd
			ge = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+144)) = ge
			bK = U + 16
			if bK != 160 {
				U = bK
				continue
			}
			break
			break
		}
		gf = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(bE)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = gh
		gi = *(*int64)(unsafe.Add(a, uint32(bE)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = gi
		at = b + 128
		au = b + 48
		av = b + 32
		eC = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = *(*int32)(unsafe.Add(a, uint32(au)+4))
		r = 8
		k = 255
		eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(r)%32))&k)+uint32(_consts[66]))))
		ax = *(*int32)(unsafe.Add(a, uint32(au)))
		eE = int32(*(*uint8)(unsafe.Add(a, uint32(ax&k)+uint32(_consts[66]))))
		ay = *(*int32)(unsafe.Add(a, uint32(au)+8))
		s = 16
		eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(s)%32))&k)+uint32(_consts[66]))))
		az = *(*int32)(unsafe.Add(a, uint32(au)+12))
		t = 24
		eG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(t)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(at))) = eC ^ (eD<<(uint(r)%32) | eE | eF<<(uint(s)%32) | eG<<(uint(t)%32))
		eH = *(*int32)(unsafe.Add(a, uint32(av)+4))
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(aw&k)+uint32(_consts[66]))))
		eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(r)%32))&k)+uint32(_consts[66]))))
		eK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(s)%32))&k)+uint32(_consts[66]))))
		eL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(t)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(at)+4)) = eH ^ (eI | eJ<<(uint(r)%32) | eK<<(uint(s)%32) | eL<<(uint(t)%32))
		eM = *(*int32)(unsafe.Add(a, uint32(av)+8))
		eN = int32(*(*uint8)(unsafe.Add(a, uint32(ay&k)+uint32(_consts[66]))))
		eO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(r)%32))&k)+uint32(_consts[66]))))
		eP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(s)%32))&k)+uint32(_consts[66]))))
		eQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(t)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(at)+8)) = eM ^ (eN | eO<<(uint(r)%32) | eP<<(uint(s)%32) | eQ<<(uint(t)%32))
		eR = *(*int32)(unsafe.Add(a, uint32(av)+12))
		eS = int32(*(*uint8)(unsafe.Add(a, uint32(az&k)+uint32(_consts[66]))))
		eT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(r)%32))&k)+uint32(_consts[66]))))
		eU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(s)%32))&k)+uint32(_consts[66]))))
		eV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(t)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(at)+12)) = eR ^ (eS | eT<<(uint(r)%32) | eU<<(uint(s)%32) | eV<<(uint(t)%32))
		gj = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = gj
		gk = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = gk
		gl = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(bD)))
		*(*int64)(unsafe.Add(a, uint32(b))) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(bD)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
		aA = b + 128
		p = 16
		aB = b + p
		eW = *(*int32)(unsafe.Add(a, uint32(b)))
		aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
		u = 8
		l = 255
		eX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(u)%32))&l)+uint32(_consts[66]))))
		aD = *(*int32)(unsafe.Add(a, uint32(aB)))
		eY = int32(*(*uint8)(unsafe.Add(a, uint32(aD&l)+uint32(_consts[66]))))
		aE = *(*int32)(unsafe.Add(a, uint32(aB)+8))
		eZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(p)%32))&l)+uint32(_consts[66]))))
		aF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
		v = 24
		e0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(v)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(aA))) = eW ^ (eX<<(uint(u)%32) | eY | eZ<<(uint(p)%32) | e0<<(uint(v)%32))
		e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aC&l)+uint32(_consts[66]))))
		e3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(u)%32))&l)+uint32(_consts[66]))))
		e4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(p)%32))&l)+uint32(_consts[66]))))
		e5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(v)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+4)) = e1 ^ (e2 | e3<<(uint(u)%32) | e4<<(uint(p)%32) | e5<<(uint(v)%32))
		e6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE&l)+uint32(_consts[66]))))
		e8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(u)%32))&l)+uint32(_consts[66]))))
		e9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(p)%32))&l)+uint32(_consts[66]))))
		fa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(v)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+8)) = e6 ^ (e7 | e8<<(uint(u)%32) | e9<<(uint(p)%32) | fa<<(uint(v)%32))
		fb = *(*int32)(unsafe.Add(a, uint32(b)+12))
		fc = int32(*(*uint8)(unsafe.Add(a, uint32(aF&l)+uint32(_consts[66]))))
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(u)%32))&l)+uint32(_consts[66]))))
		fe = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(p)%32))&l)+uint32(_consts[66]))))
		ff = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(v)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fb ^ (fc | fd<<(uint(u)%32) | fe<<(uint(p)%32) | ff<<(uint(v)%32))
		gq = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = gq
		gr = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = gr
		bL = 0
		bM = a1 ^ 127
		bN = 15
		bO = int32(uint32(bM)>>3) ^ bN
		fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bO))))
		h = 7
		bP = bM & h
		bQ = int32(uint32(fg) >> (uint(bP) % 32))
		fh = *(*int32)(unsafe.Add(a, uint32(b)+172))
		fi = *(*int32)(unsafe.Add(a, uint32(b)+156))
		bR = 24
		f = 1
		bS = b + 176 | bO
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
		fj = (bL-(bQ^int32(uint32(fh^fi)>>(uint(bR)%32)))&f^bT)&(f<<(uint(bP)%32)) ^ bT
		*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(fj)
		bU = q << (uint(f) % 32)
		bV = int32(uint32(q) >> (uint(bN) % 32))
		bW = int32(uint32(q) >> (uint(h) % 32))
		bX = 254
		bY = a1 + f
		if bY != 128 {
			aP = bU&-33554432 | (bL-bQ&f)&f<<(uint(bR)%32) | ((bU|bV&f)&255 | (bW&bX|int32(uint32(q)>>23)&f)<<8 | (bV&bX|int32(uint32(q)>>31))<<16)
			aQ = int32(uint32(K)>>(uint(h)%32))&f | H<<(uint(f)%32)
			aR = int32(uint32(J)>>(uint(h)%32))&f | I<<(uint(f)%32)
			aS = int32(uint32(H)>>(uint(h)%32))&f | J<<(uint(f)%32)
			aT = int32(uint32(L)>>(uint(h)%32))&f | K<<(uint(f)%32)
			aU = int32(uint32(N)>>(uint(h)%32))&f | L<<(uint(f)%32)
			aV = int32(uint32(O)>>(uint(h)%32))&f | N<<(uint(f)%32)
			aW = int32(uint32(P)>>(uint(h)%32))&f | O<<(uint(f)%32)
			aX = int32(uint32(Q)>>(uint(h)%32))&f | P<<(uint(f)%32)
			aY = int32(uint32(R)>>(uint(h)%32))&f | Q<<(uint(f)%32)
			aZ = int32(uint32(S)>>(uint(h)%32))&f | R<<(uint(f)%32)
			a0 = bW&f | S<<(uint(f)%32)
			a2 = bY
			a4 = int32(uint32(I)>>(uint(h)%32))&f | a3<<(uint(f)%32)
			q = aP
			H = aQ
			I = aR
			J = aS
			K = aT
			L = aU
			N = aV
			O = aW
			P = aX
			Q = aY
			R = aZ
			S = a0
			a1 = a2
			a3 = a4
			continue
		}
		break
		break
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gt
	m.G0 = b + 560
	return
}
func Fn27434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, bY, b, a9, bZ, c, b0, ba, bb, x, aG, y, b1, aH, z, bc int32
	var aI, b2, b3, bd, b4, b5, be, b6, bf, bg, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, bh, cn, d, co, bi, A int32
	var aJ, B, cp, aK, C, bj, aL, cq, cr, bk, cs, ct, bl, cu, bm, bn int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, bo, cN, cO, bp, cP, cQ, bq, cR, cS, br, D, cT, g, cU int32
	var cV, cW, cX, cY, cZ, c0, bs, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, bt int32
	var dp, e, dq, bu, E, aM, F, dr, aN, G, bv, aO, ds, dt, bw, du int32
	var dv, bx, dw, by, bz, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, bA, bB, bC, bD, bE, q, aP, H, aQ int32
	var I, aR, J, aS, K, aT, L, aU, N, aV, O, aW, P, aX, Q, aY int32
	var R, aZ, S, a0, a1, a2, a3, a4, dP, dQ, o, T, a5, a6, bF, dR int32
	var bG, dS, bH, dT, dU, dV, dW, U, bI, V, W, X, dX, Y, Z, i int32
	var dY, aa, ab, dZ, ac, ad, d0, ae, af, ag, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, bJ, ah, ai, aj, eh, ak int32
	var al, j, ei, am, an, ej, ao, ap, ek, aq, ar, as, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, bK, at, au, av int32
	var eB, aw, r, k, eC, ax, eD, ay, s, eE, az, t, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, aA, p, aB, eV int32
	var aC, u, l, eW, aD, eX, aE, eY, aF, v, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bL, bM, bN, ff, h, bO int32
	var fg, fh, bP, f, bQ, bR, bS, fi, bT, bU, bV, bW, bX int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, w, a7, a8 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	_ = dN
	n = 0
	bY = m.G0
	b = bY - 560
	m.G0 = b
	a9 = b + 384
	bZ = m.G0
	c = bZ - 176
	m.G0 = c
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	ba = 4
	fj = *(*int64)(unsafe.Add(a, uint32(l2+ba)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fj
	bb = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	x = c
	aG = bb
	y = ba
	for {
		if y&3 != 0 {
			be = aG
		} else {
			b1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>2))+uint32(_consts[65]))))
			aH = 24
			z = base.I32_rotl(aG, aH)
			bc = 8
			aI = 255
			b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bc)%32))&aI)+uint32(_consts[66]))))
			b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z&aI)+uint32(_consts[66]))))
			bd = 16
			b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bd)%32))&aI)+uint32(_consts[66]))))
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(aH)%32)))+uint32(_consts[66]))))
			be = b1 ^ (b2<<(uint(bc)%32) | b3 | b4<<(uint(bd)%32) | b5<<(uint(aH)%32))
		}
		b6 = *(*int32)(unsafe.Add(a, uint32(x)))
		bf = be ^ b6
		*(*int32)(unsafe.Add(a, uint32(x+16))) = bf
		bg = y + 1
		if bg != 44 {
			x = x + 4
			aG = bf
			y = bg
			continue
		}
		break
		break
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b7
	fk = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+396))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = fq
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(a9 - -64))) = b9
	fr = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+452))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+460))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+468))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+476))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+484))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+492))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+500))) = fx
	ca = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+508))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+512))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+516))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+520))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+524))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+528))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+532))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+536))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+540))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+544))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+548))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+552))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+556))) = cm
	m.G0 = c + 176
	bh = b + 208
	cn = m.G0
	d = cn - 176
	m.G0 = d
	co = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	fy = *(*int64)(unsafe.Add(a, uint32(l2+20)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = fy
	bi = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi
	A = d
	aJ = bi
	B = 4
	for {
		if B&3 != 0 {
			bl = aJ
		} else {
			cp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>2))+uint32(_consts[65]))))
			aK = 24
			C = base.I32_rotl(aJ, aK)
			bj = 8
			aL = 255
			cq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(bj)%32))&aL)+uint32(_consts[66]))))
			cr = int32(*(*uint8)(unsafe.Add(a, uint32(C&aL)+uint32(_consts[66]))))
			bk = 16
			cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(bk)%32))&aL)+uint32(_consts[66]))))
			ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(aK)%32)))+uint32(_consts[66]))))
			bl = cp ^ (cq<<(uint(bj)%32) | cr | cs<<(uint(bk)%32) | ct<<(uint(aK)%32))
		}
		cu = *(*int32)(unsafe.Add(a, uint32(A)))
		bm = bl ^ cu
		*(*int32)(unsafe.Add(a, uint32(A+16))) = bm
		bn = B + 1
		if bn != 44 {
			A = A + 4
			aJ = bm
			B = bn
			continue
		}
		break
		break
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv
	fz = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b+212))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b+220))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b+228))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b+236))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b+244))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b+252))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b+260))) = fF
	cw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b+268))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bh - -64))) = cx
	fG = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b+276))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(b+284))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b+292))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(b+300))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(b+308))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(b+316))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(b+324))) = fM
	cy = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(b+332))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(b+336))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(b+340))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(b+344))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(b+352))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(b+356))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(b+360))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(b+364))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(b+368))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(b+372))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(b+376))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = cK
	m.G0 = d + 176
	cL = *(*int32)(unsafe.Add(a, uint32(b)+464))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bo = cL ^ cM
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bo
	cN = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bp = cN ^ cO
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bp
	cP = *(*int32)(unsafe.Add(a, uint32(b)+472))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bq = cP ^ cQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bq
	cR = *(*int32)(unsafe.Add(a, uint32(b)+476))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	br = cR ^ cS
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	D = bo | bp | bq | br
	if int32(uint32(D)>>24)|(D|(int32(uint32(D)>>16)|int32(uint32(D)>>8)))&255 == 0 {
		cT = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		g = 90
		cU = cT ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(cU)
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
		cW = cV ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(cW)
		cX = int32(*(*uint8)(unsafe.Add(a, uint32(l2+2))))
		cY = cX ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(cY)
		cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+3))))
		c0 = cZ ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(c0)
		bs = 4
		c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bs))))
		c2 = c1 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(c2)
		c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
		c4 = c3 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+197)) = uint8(c4)
		c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+6))))
		c6 = c5 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+198)) = uint8(c6)
		c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
		c8 = c7 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+199)) = uint8(c8)
		c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
		da = c9 ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(da)
		db = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
		dc = db ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(dc)
		dd = int32(*(*uint8)(unsafe.Add(a, uint32(l2+10))))
		de = dd ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+202)) = uint8(de)
		df = int32(*(*uint8)(unsafe.Add(a, uint32(l2+11))))
		dg = df ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(dg)
		dh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+12))))
		di = dh ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(di)
		dj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+13))))
		dk = dj ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(dk)
		dl = int32(*(*uint8)(unsafe.Add(a, uint32(l2+14))))
		dm = dl ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+206)) = uint8(dm)
		dn = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
		do = dn ^ g
		*(*uint8)(unsafe.Add(a, uint32(b)+207)) = uint8(do)
		bt = b + 208
		dp = m.G0
		e = dp - 176
		m.G0 = e
		dq = *(*int32)(unsafe.Add(a, uint32(b+192)))
		*(*int32)(unsafe.Add(a, uint32(e))) = dq
		fN = *(*int64)(unsafe.Add(a, uint32(b+196)))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = fN
		bu = *(*int32)(unsafe.Add(a, uint32(b+204)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
		E = e
		aM = bu
		F = bs
		for {
			if F&3 != 0 {
				bx = aM
			} else {
				dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>2))+uint32(_consts[65]))))
				aN = 24
				G = base.I32_rotl(aM, aN)
				bv = 8
				aO = 255
				ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bv)%32))&aO)+uint32(_consts[66]))))
				dt = int32(*(*uint8)(unsafe.Add(a, uint32(G&aO)+uint32(_consts[66]))))
				bw = 16
				du = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bw)%32))&aO)+uint32(_consts[66]))))
				dv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(aN)%32)))+uint32(_consts[66]))))
				bx = dr ^ (ds<<(uint(bv)%32) | dt | du<<(uint(bw)%32) | dv<<(uint(aN)%32))
			}
			dw = *(*int32)(unsafe.Add(a, uint32(E)))
			by = bx ^ dw
			*(*int32)(unsafe.Add(a, uint32(E+16))) = by
			bz = F + 1
			if bz != 44 {
				E = E + 4
				aM = by
				F = bz
				continue
			}
			break
			break
		}
		dx = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(bt))) = dx
		fO = *(*int64)(unsafe.Add(a, uint32(e)+4))
		*(*int64)(unsafe.Add(a, uint32(b+212))) = fO
		fP = *(*int64)(unsafe.Add(a, uint32(e)+12))
		*(*int64)(unsafe.Add(a, uint32(b+220))) = fP
		fQ = *(*int64)(unsafe.Add(a, uint32(e)+20))
		*(*int64)(unsafe.Add(a, uint32(b+228))) = fQ
		fR = *(*int64)(unsafe.Add(a, uint32(e)+28))
		*(*int64)(unsafe.Add(a, uint32(b+236))) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(e)+36))
		*(*int64)(unsafe.Add(a, uint32(b+244))) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(e)+44))
		*(*int64)(unsafe.Add(a, uint32(b+252))) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(e)+52))
		*(*int64)(unsafe.Add(a, uint32(b+260))) = fU
		dy = *(*int32)(unsafe.Add(a, uint32(e)+60))
		*(*int32)(unsafe.Add(a, uint32(b+268))) = dy
		dz = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(bt - -64))) = dz
		fV = *(*int64)(unsafe.Add(a, uint32(e)+68))
		*(*int64)(unsafe.Add(a, uint32(b+276))) = fV
		fW = *(*int64)(unsafe.Add(a, uint32(e)+76))
		*(*int64)(unsafe.Add(a, uint32(b+284))) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(e)+84))
		*(*int64)(unsafe.Add(a, uint32(b+292))) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(e)+92))
		*(*int64)(unsafe.Add(a, uint32(b+300))) = fY
		fZ = *(*int64)(unsafe.Add(a, uint32(e)+100))
		*(*int64)(unsafe.Add(a, uint32(b+308))) = fZ
		f0 = *(*int64)(unsafe.Add(a, uint32(e)+108))
		*(*int64)(unsafe.Add(a, uint32(b+316))) = f0
		f1 = *(*int64)(unsafe.Add(a, uint32(e)+116))
		*(*int64)(unsafe.Add(a, uint32(b+324))) = f1
		dA = *(*int32)(unsafe.Add(a, uint32(e)+124))
		*(*int32)(unsafe.Add(a, uint32(b+332))) = dA
		dB = *(*int32)(unsafe.Add(a, uint32(e)+128))
		*(*int32)(unsafe.Add(a, uint32(b+336))) = dB
		dC = *(*int32)(unsafe.Add(a, uint32(e)+132))
		*(*int32)(unsafe.Add(a, uint32(b+340))) = dC
		dD = *(*int32)(unsafe.Add(a, uint32(e)+136))
		*(*int32)(unsafe.Add(a, uint32(b+344))) = dD
		dE = *(*int32)(unsafe.Add(a, uint32(e)+140))
		*(*int32)(unsafe.Add(a, uint32(b+348))) = dE
		dF = *(*int32)(unsafe.Add(a, uint32(e)+144))
		*(*int32)(unsafe.Add(a, uint32(b+352))) = dF
		dG = *(*int32)(unsafe.Add(a, uint32(e)+148))
		*(*int32)(unsafe.Add(a, uint32(b+356))) = dG
		dH = *(*int32)(unsafe.Add(a, uint32(e)+152))
		*(*int32)(unsafe.Add(a, uint32(b+360))) = dH
		dI = *(*int32)(unsafe.Add(a, uint32(e)+156))
		*(*int32)(unsafe.Add(a, uint32(b+364))) = dI
		dJ = *(*int32)(unsafe.Add(a, uint32(e)+160))
		*(*int32)(unsafe.Add(a, uint32(b+368))) = dJ
		dK = *(*int32)(unsafe.Add(a, uint32(e)+164))
		*(*int32)(unsafe.Add(a, uint32(b+372))) = dK
		dL = *(*int32)(unsafe.Add(a, uint32(e)+168))
		*(*int32)(unsafe.Add(a, uint32(b+376))) = dL
		dM = *(*int32)(unsafe.Add(a, uint32(e)+172))
		*(*int32)(unsafe.Add(a, uint32(b+380))) = dM
		m.G0 = e + 176
	} else {
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	dN = base.B2i32(a7|(a8^4294901760) == w)
	if a7|(a8^4294901760) == w {
		dO = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+186)) = uint16(dO)
		bA = -65536
		bB = 1
	} else {
		bA = 16777216
		bB = 0
	}
	if a7|(a8^4294901760) == w {
		bC = 96
	} else {
		bC = 0
	}
	bD = b + 368
	bE = b + 544
	aP = bA
	aQ = bB
	aR = 0
	aS = n
	aT = n
	aU = n
	aV = n
	aW = n
	aX = n
	aY = n
	aZ = n
	a0 = n
	a2 = bC
	a4 = n
	q = aP
	H = aQ
	I = aR
	J = aS
	K = aT
	L = aU
	N = aV
	O = aW
	P = aX
	Q = aY
	R = aZ
	S = a0
	a1 = a2
	a3 = a4
	for {
		dP = *(*int32)(unsafe.Add(a, uint32(b)+396))
		*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP ^ q
		dQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = dQ ^ q
		o = 255
		T = 16
		a5 = 24
		a6 = 8
		bF = P&o | (R&o<<(uint(T)%32) | S<<(uint(a5)%32) | Q&o<<(uint(a6)%32))
		dR = *(*int32)(unsafe.Add(a, uint32(b)+392))
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF ^ dR
		bG = K&o | (N&o<<(uint(T)%32) | O<<(uint(a5)%32) | L&o<<(uint(a6)%32))
		dS = *(*int32)(unsafe.Add(a, uint32(b)+388))
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG ^ dS
		bH = a3&o | (J&o<<(uint(T)%32) | H<<(uint(a5)%32) | I&o<<(uint(a6)%32))
		dT = *(*int32)(unsafe.Add(a, uint32(b)+384))
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH ^ dT
		dU = *(*int32)(unsafe.Add(a, uint32(b)+216))
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = dU ^ bF
		dV = *(*int32)(unsafe.Add(a, uint32(b)+212))
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV ^ bG
		dW = *(*int32)(unsafe.Add(a, uint32(b)+208))
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = dW ^ bH
		U = T
		for {
			f2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
			*(*int64)(unsafe.Add(a, uint32(b)+112)) = f2
			f3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = f3
			bI = b + 384 + U
			f4 = *(*int64)(unsafe.Add(a, uint32(bI)))
			*(*int64)(unsafe.Add(a, uint32(b)+96)) = f4
			f5 = *(*int64)(unsafe.Add(a, uint32(bI)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = f5
			V = b + 128
			W = b + 112
			X = b + 96
			dX = *(*int32)(unsafe.Add(a, uint32(X)))
			Y = *(*int32)(unsafe.Add(a, uint32(W)+12))
			Z = 22
			i = 1020
			dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&i)+uint32(_consts[67])))
			aa = *(*int32)(unsafe.Add(a, uint32(W)+8))
			ab = 14
			dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ab)%32))&i)+uint32(_consts[68])))
			ac = *(*int32)(unsafe.Add(a, uint32(W)+4))
			ad = 6
			d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ad)%32))&i)+uint32(_consts[69])))
			ae = *(*int32)(unsafe.Add(a, uint32(W)))
			af = 255
			ag = 2
			d1 = *(*int32)(unsafe.Add(a, uint32(ae&af<<(uint(ag)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(V))) = dX ^ (dY ^ (dZ ^ (d0 ^ d1)))
			d2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
			d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&i)+uint32(_consts[67])))
			d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ab)%32))&i)+uint32(_consts[68])))
			d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ad)%32))&i)+uint32(_consts[69])))
			d6 = *(*int32)(unsafe.Add(a, uint32(ac&af<<(uint(ag)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(V)+4)) = d2 ^ (d3 ^ (d4 ^ (d5 ^ d6)))
			d7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
			d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Z)%32))&i)+uint32(_consts[67])))
			d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ab)%32))&i)+uint32(_consts[68])))
			ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ad)%32))&i)+uint32(_consts[69])))
			eb = *(*int32)(unsafe.Add(a, uint32(aa&af<<(uint(ag)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(V)+8)) = d7 ^ (d8 ^ (d9 ^ (ea ^ eb)))
			ec = *(*int32)(unsafe.Add(a, uint32(X)+12))
			ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&i)+uint32(_consts[67])))
			ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ab)%32))&i)+uint32(_consts[68])))
			ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ad)%32))&i)+uint32(_consts[69])))
			eg = *(*int32)(unsafe.Add(a, uint32(Y&af<<(uint(ag)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(V)+12)) = ec ^ (ed ^ (ee ^ (ef ^ eg)))
			f6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+168)) = f6
			f7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+160)) = f7
			f8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = f8
			f9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
			bJ = b + 208 + U
			ga = *(*int64)(unsafe.Add(a, uint32(bJ)))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = ga
			gb = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = gb
			ah = b + 128
			ai = b + 80
			aj = b - -64
			eh = *(*int32)(unsafe.Add(a, uint32(aj)))
			ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
			al = 22
			j = 1020
			ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&j)+uint32(_consts[67])))
			am = *(*int32)(unsafe.Add(a, uint32(ai)+8))
			an = 14
			ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(an)%32))&j)+uint32(_consts[68])))
			ao = *(*int32)(unsafe.Add(a, uint32(ai)+4))
			ap = 6
			ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ap)%32))&j)+uint32(_consts[69])))
			aq = *(*int32)(unsafe.Add(a, uint32(ai)))
			ar = 255
			as = 2
			el = *(*int32)(unsafe.Add(a, uint32(aq&ar<<(uint(as)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(ah))) = eh ^ (ei ^ (ej ^ (ek ^ el)))
			em = *(*int32)(unsafe.Add(a, uint32(aj)+4))
			en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(al)%32))&j)+uint32(_consts[67])))
			eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(an)%32))&j)+uint32(_consts[68])))
			ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ap)%32))&j)+uint32(_consts[69])))
			eq = *(*int32)(unsafe.Add(a, uint32(ao&ar<<(uint(as)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(ah)+4)) = em ^ (en ^ (eo ^ (ep ^ eq)))
			er = *(*int32)(unsafe.Add(a, uint32(aj)+8))
			es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(al)%32))&j)+uint32(_consts[67])))
			et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(an)%32))&j)+uint32(_consts[68])))
			eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ap)%32))&j)+uint32(_consts[69])))
			ev = *(*int32)(unsafe.Add(a, uint32(am&ar<<(uint(as)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(ah)+8)) = er ^ (es ^ (et ^ (eu ^ ev)))
			ew = *(*int32)(unsafe.Add(a, uint32(aj)+12))
			ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&j)+uint32(_consts[67])))
			ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(an)%32))&j)+uint32(_consts[68])))
			ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ap)%32))&j)+uint32(_consts[69])))
			eA = *(*int32)(unsafe.Add(a, uint32(ak&ar<<(uint(as)%32))+uint32(_consts[70])))
			*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ew ^ (ex ^ (ey ^ (ez ^ eA)))
			gc = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+152)) = gc
			gd = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+144)) = gd
			bK = U + 16
			if bK != 160 {
				U = bK
				continue
			}
			break
			break
		}
		ge = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(bE)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(bE)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = gh
		at = b + 128
		au = b + 48
		av = b + 32
		eB = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = *(*int32)(unsafe.Add(a, uint32(au)+4))
		r = 8
		k = 255
		eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(r)%32))&k)+uint32(_consts[66]))))
		ax = *(*int32)(unsafe.Add(a, uint32(au)))
		eD = int32(*(*uint8)(unsafe.Add(a, uint32(ax&k)+uint32(_consts[66]))))
		ay = *(*int32)(unsafe.Add(a, uint32(au)+8))
		s = 16
		eE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(s)%32))&k)+uint32(_consts[66]))))
		az = *(*int32)(unsafe.Add(a, uint32(au)+12))
		t = 24
		eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(t)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(at))) = eB ^ (eC<<(uint(r)%32) | eD | eE<<(uint(s)%32) | eF<<(uint(t)%32))
		eG = *(*int32)(unsafe.Add(a, uint32(av)+4))
		eH = int32(*(*uint8)(unsafe.Add(a, uint32(aw&k)+uint32(_consts[66]))))
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(r)%32))&k)+uint32(_consts[66]))))
		eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(s)%32))&k)+uint32(_consts[66]))))
		eK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(t)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(at)+4)) = eG ^ (eH | eI<<(uint(r)%32) | eJ<<(uint(s)%32) | eK<<(uint(t)%32))
		eL = *(*int32)(unsafe.Add(a, uint32(av)+8))
		eM = int32(*(*uint8)(unsafe.Add(a, uint32(ay&k)+uint32(_consts[66]))))
		eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(r)%32))&k)+uint32(_consts[66]))))
		eO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(s)%32))&k)+uint32(_consts[66]))))
		eP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(t)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(at)+8)) = eL ^ (eM | eN<<(uint(r)%32) | eO<<(uint(s)%32) | eP<<(uint(t)%32))
		eQ = *(*int32)(unsafe.Add(a, uint32(av)+12))
		eR = int32(*(*uint8)(unsafe.Add(a, uint32(az&k)+uint32(_consts[66]))))
		eS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(r)%32))&k)+uint32(_consts[66]))))
		eT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(s)%32))&k)+uint32(_consts[66]))))
		eU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(t)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(at)+12)) = eQ ^ (eR | eS<<(uint(r)%32) | eT<<(uint(s)%32) | eU<<(uint(t)%32))
		gi = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = gi
		gj = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = gj
		gk = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = gk
		gl = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(bD)))
		*(*int64)(unsafe.Add(a, uint32(b))) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(bD)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = gn
		aA = b + 128
		p = 16
		aB = b + p
		eV = *(*int32)(unsafe.Add(a, uint32(b)))
		aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
		u = 8
		l = 255
		eW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(u)%32))&l)+uint32(_consts[66]))))
		aD = *(*int32)(unsafe.Add(a, uint32(aB)))
		eX = int32(*(*uint8)(unsafe.Add(a, uint32(aD&l)+uint32(_consts[66]))))
		aE = *(*int32)(unsafe.Add(a, uint32(aB)+8))
		eY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(p)%32))&l)+uint32(_consts[66]))))
		aF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
		v = 24
		eZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(v)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(aA))) = eV ^ (eW<<(uint(u)%32) | eX | eY<<(uint(p)%32) | eZ<<(uint(v)%32))
		e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC&l)+uint32(_consts[66]))))
		e2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(u)%32))&l)+uint32(_consts[66]))))
		e3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(p)%32))&l)+uint32(_consts[66]))))
		e4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(v)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+4)) = e0 ^ (e1 | e2<<(uint(u)%32) | e3<<(uint(p)%32) | e4<<(uint(v)%32))
		e5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE&l)+uint32(_consts[66]))))
		e7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(u)%32))&l)+uint32(_consts[66]))))
		e8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(p)%32))&l)+uint32(_consts[66]))))
		e9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(v)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+8)) = e5 ^ (e6 | e7<<(uint(u)%32) | e8<<(uint(p)%32) | e9<<(uint(v)%32))
		fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
		fb = int32(*(*uint8)(unsafe.Add(a, uint32(aF&l)+uint32(_consts[66]))))
		fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(u)%32))&l)+uint32(_consts[66]))))
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(p)%32))&l)+uint32(_consts[66]))))
		fe = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(v)%32)))+uint32(_consts[66]))))
		*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fa ^ (fb | fc<<(uint(u)%32) | fd<<(uint(p)%32) | fe<<(uint(v)%32))
		gp = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = gp
		gq = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = gq
		bL = a1 ^ 127
		bM = 15
		bN = int32(uint32(bL)>>3) ^ bM
		ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bN))))
		h = 7
		bO = bL & h
		fg = *(*int32)(unsafe.Add(a, uint32(b)+172))
		fh = *(*int32)(unsafe.Add(a, uint32(b)+156))
		bP = 24
		f = 1
		bQ = 0 - (int32(uint32(ff)>>(uint(bO)%32))^int32(uint32(fg^fh)>>(uint(bP)%32)))&f
		bR = b + 176 | bN
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
		fi = (bQ^bS)&(f<<(uint(bO)%32)) ^ bS
		*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(fi)
		bT = q << (uint(f) % 32)
		bU = int32(uint32(q) >> (uint(bM) % 32))
		bV = int32(uint32(q) >> (uint(h) % 32))
		bW = 254
		bX = a1 + f
		if bX != 128 {
			aP = bQ&f<<(uint(bP)%32) | bT&-33554432 | ((bT|bU&f)&255 | (bV&bW|int32(uint32(q)>>23)&f)<<8 | (bU&bW|int32(uint32(q)>>31))<<16)
			aQ = int32(uint32(K)>>(uint(h)%32))&f | H<<(uint(f)%32)
			aR = int32(uint32(J)>>(uint(h)%32))&f | I<<(uint(f)%32)
			aS = int32(uint32(H)>>(uint(h)%32))&f | J<<(uint(f)%32)
			aT = int32(uint32(L)>>(uint(h)%32))&f | K<<(uint(f)%32)
			aU = int32(uint32(N)>>(uint(h)%32))&f | L<<(uint(f)%32)
			aV = int32(uint32(O)>>(uint(h)%32))&f | N<<(uint(f)%32)
			aW = int32(uint32(P)>>(uint(h)%32))&f | O<<(uint(f)%32)
			aX = int32(uint32(Q)>>(uint(h)%32))&f | P<<(uint(f)%32)
			aY = int32(uint32(R)>>(uint(h)%32))&f | Q<<(uint(f)%32)
			aZ = int32(uint32(S)>>(uint(h)%32))&f | R<<(uint(f)%32)
			a0 = bV&f | S<<(uint(f)%32)
			a2 = bX
			a4 = int32(uint32(I)>>(uint(h)%32))&f | a3<<(uint(f)%32)
			q = aP
			H = aQ
			I = aR
			J = aS
			K = aT
			L = aU
			N = aV
			O = aW
			P = aX
			Q = aY
			R = aZ
			S = a0
			a1 = a2
			a3 = a4
			continue
		}
		break
		break
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gs
	m.G0 = b + 560
	return
}
