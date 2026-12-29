//go:build !arm64 && !amd64

package p82

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p81"
	"math"
	"unsafe"
)

func Fn217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, b, f, aN, Y, aO, Z, aa, ab, aP, ac, aQ, L, ad, aR, aS int32
	var aT, ae, aU, af, aV, aW, aX, aY, h, aZ, a0, a1, a2, a3, ag, a4 int32
	var a5, a6, i, ah, a7, a8, a9, ai, ba, j, aj, bb, bc, bd, ak, be int32
	var k, al, bf, bg, bh, am, bi, l, an, bj, bk, bl, ao, bm, n, ap int32
	var bn, bo, bp, aq, bq, o, ar, br, bs, bt, as, bu, p, bv, bw, bx int32
	var by, N, bz, q, r, at, bA, bB, bC, s, bD, t, au, bE, bF, bG int32
	var u, bH, av, v, aw, bI, bJ, bK, w, bL, O, x, ax, bM, bN, bO int32
	var y, bP, z, P, bQ, bR, ay, bS, d, az, bT, bU, bV, bW, aA, bX int32
	var bY, Q, A, aB, bZ, b0, b1, B, b2, C, aC, b3, aD, b4, e, aE int32
	var b5, b6, b7, b8, aF, b9, ca, g, D, aG, cb, cc, cd, E, ce, F int32
	var aH, cf, cg, ch, G, ci, H, cj, ck, cl, cm, aI, cn int32
	var I, R, S, J, T, U, K, V, W, co, cp int64
	var cq, cr, aJ, c, aK, X, aL float64
	aM = m.G0
	b = aM - 32
	m.G0 = b
	f = Fn11258(m, l1, 8755464, 11)
	a = m.M
	if f == 0 {
		goto k
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aN != 6 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if Z != 0 {
		goto u
	}
	aa = 9749860
v:
	ab = Fn293(m, Y+16, aO, b+28, aa)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 0 < aQ {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		goto x
	}
y:
	aW = Fn330(m, ab+72)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	aY = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aZ&64 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
B:
	Fn325(m, ab)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn334(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
C:
	m.G0 = b + 32
	return
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto D
	}
E:
	a5 = Fn328(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
	I = -1
	i = Fn11258(m, l1, 8415655, 1)
	a = m.M
	if i == 0 {
		R = I
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if 6 < uint32(ah) {
		R = I
		goto l
	}
	if ah == 4 {
		goto F
	}
	a8 = Fn11642(m, i, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ai = a8
G:
	R = base.I64_extend_i32_s(ai)
l:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = R
	j = Fn11258(m, l1, 8702489, 1)
	a = m.M
	if j == 0 {
		S = I
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if 6 < uint32(aj) {
		S = I
		goto m
	}
	if aj == 4 {
		goto H
	}
	bc = Fn11642(m, j, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ak = bc
I:
	S = base.I64_extend_i32_s(ak)
m:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = S
	J = -1
	k = Fn11258(m, l1, 8963286, 1)
	a = m.M
	if k == 0 {
		T = J
		goto n
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if 6 < uint32(al) {
		T = J
		goto n
	}
	if al == 4 {
		goto J
	}
	bg = Fn11642(m, k, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	am = bg
K:
	T = base.I64_extend_i32_s(am)
n:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = T
	l = Fn11258(m, l1, 8745616, 1)
	a = m.M
	if l == 0 {
		U = J
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if 6 < uint32(an) {
		U = J
		goto o
	}
	if an == 4 {
		goto L
	}
	bk = Fn11642(m, l, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ao = bk
M:
	U = base.I64_extend_i32_s(ao)
o:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = U
	K = -1
	n = Fn11258(m, l1, 8734329, 1)
	a = m.M
	if n == 0 {
		V = K
		goto p
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if 6 < uint32(ap) {
		V = K
		goto p
	}
	if ap == 4 {
		goto N
	}
	bo = Fn11642(m, n, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aq = bo
O:
	V = base.I64_extend_i32_s(aq)
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bq)+32)) = V
	o = Fn11258(m, l1, 8580701, 1)
	a = m.M
	if o == 0 {
		W = K
		goto q
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if 6 < uint32(ar) {
		W = K
		goto q
	}
	if ar == 4 {
		goto P
	}
	bs = Fn11642(m, o, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	as = bs
Q:
	W = base.I64_extend_i32_s(as)
q:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bu)+40)) = W
	p = Fn11258(m, l1, 8773055, 1)
	a = m.M
	if p != 0 {
		goto R
	}
S:
	q = -1
	r = Fn11258(m, l1, 8415236, 7)
	a = m.M
	if r == 0 {
		s = q
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if 6 < uint32(at) {
		s = q
		goto d
	}
	if at == 4 {
		goto T
	}
	bB = Fn11642(m, r, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	s = bB
d:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bD)+56)) = s
	t = Fn11258(m, l1, 8594157, 16)
	a = m.M
	if t == 0 {
		u = q
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if 6 < uint32(au) {
		u = q
		goto e
	}
	if au == 4 {
		goto U
	}
	bF = Fn11642(m, t, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	u = bF
e:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+60)) = u
	av = -1
	v = Fn11258(m, l1, 8769701, 17)
	a = m.M
	if v == 0 {
		w = av
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if 6 < uint32(aw) {
		w = av
		goto f
	}
	if aw == 4 {
		goto V
	}
	bJ = Fn11642(m, v, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	w = bJ
f:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+64)) = w
	O = 0
	x = Fn11258(m, l1, 8449024, 6)
	a = m.M
	if x == O {
		y = O
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if 6 < uint32(ax) {
		y = O
		goto g
	}
	if ax == 4 {
		goto W
	}
	bN = Fn11642(m, x, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	y = bN
g:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = y
	z = Fn11258(m, l1, 8497361, 4)
	a = m.M
	if z == 0 {
		goto r
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if P == 2 {
		goto X
	}
	if 6 < uint32(P) {
		goto r
	}
	if P == 6 {
		goto Y
	}
	ay = Fn11655(m, z)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = ay
	az = ay
Z:
	co = Fn28005(m, az+16)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bU)+72)) = co
	if d == 0 {
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bV&64 != 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = bW - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
b:
	Q = 0
	A = Fn11258(m, l1, 8809174, 12)
	a = m.M
	if A == Q {
		B = Q
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if 6 < uint32(aB) {
		B = Q
		goto h
	}
	if aB == 4 {
		goto aa
	}
	b0 = Fn11642(m, A, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	B = b0
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+80)) = B
	C = Fn11258(m, l1, 8455461, 14)
	a = m.M
	if C == 0 {
		goto s
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if 6 < uint32(aC) {
		goto s
	}
	if aC == 6 {
		goto ab
	}
	aD = Fn11655(m, C)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	e = aD
	aE = aD
ac:
	cp = Fn28005(m, aE+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b6)+88)) = cp
	if e == 0 {
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b7&64 != 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
c:
	g = 0
	D = Fn11258(m, l1, 8777824, 21)
	a = m.M
	if D == g {
		E = g
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if 6 < uint32(aG) {
		E = g
		goto i
	}
	if aG == 4 {
		goto ad
	}
	cc = Fn11642(m, D, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	E = cc
i:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+96)) = E
	F = Fn11258(m, l1, 8777846, 21)
	a = m.M
	if F == 0 {
		G = g
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if 6 < uint32(aH) {
		G = g
		goto j
	}
	if aH == 4 {
		goto ae
	}
	cg = Fn11642(m, F, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	G = cg
j:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ci)+100)) = G
	H = Fn11258(m, l1, 8711680, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	if H != 0 {
		goto af
	}
ag:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cn)
	goto C
u:
	aa = Z
	goto v
a:
	return
w:
	L = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	if ad != 0 {
		goto ah
	}
	ae = 32
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_extend8_s(ae)
	Fn11878(m, 0, 8573436, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto B
ah:
	ae = ad
	goto ai
x:
	Fn329(m, af)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto y
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
	goto A
D:
	Fn329(m, ag)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = a7
	goto G
H:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = bb
	goto I
J:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	am = bf
	goto K
L:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = bj
	goto M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = bn
	goto O
P:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	as = br
	goto Q
R:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bv == 5 {
		goto aj
	}
	cr = Fn11654(m, p)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aJ = cr
ak:
	c = base.F64_mul(aJ, float64(1e+06))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto al
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto am
	}
	N = base.I32_trunc_sat_f64_s(c)
t:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bz)+48)) = base.I64_extend_i32_s(N)
	goto S
aj:
	cq = *(*float64)(unsafe.Add(a, uint32(p)))
	aJ = cq
	goto ak
al:
	Fn11653(m, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	N = 0
	goto t
am:
	Fn11653(m, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aK = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aK)), c)
	if base.F64_lt(X, float64(0)) != 0 {
		goto an
	}
	aL = X
ao:
	N = base.I32_trunc_sat_f64_u(aL)
	goto t
an:
	aL = base.F64_add(base.F64_ceil(X), aK)
	goto ao
T:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	s = bA
	goto d
U:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	u = bE
	goto e
V:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	w = bI
	goto f
W:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	y = bM
	goto g
r:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bY)+72)) = -1
	goto b
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bQ)+72)) = -9999999
	goto b
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	d = 0
	az = bR
	goto Z
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	B = bZ
	goto h
s:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ca)+88)) = -1
	goto c
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	e = 0
	aE = b3
	goto ac
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	E = cb
	goto i
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	G = cf
	goto j
af:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cj == 4 {
		goto ap
	}
	cl = Fn11642(m, H, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aI = cl
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	goto ag
ap:
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = ck
	goto aq
}
func Fn359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, R, S, T, k, U, V, W, X, Y, Z, aa, ab, ac int32
	var l, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, n, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var o, aX, aY, aZ, a0, a1, a2, a3, a4, p, a5, a6, q, a7, r, g int32
	var a8, s, t, a9, u, ba, c, bb, v, bc, bd, be, bf, bg, bh, i int32
	var f, bi, d, bj, w, bk, bl, bm, bn, bo, bp, x, y, bq, br, bs int32
	var bt, e, bu, z, bv, bw, bx, by, bz, bA, A, B, bB, bC, bD, bE int32
	var C, bF, bG, bH, bI, D, bJ, bK, bL, bM, j, bN, bO, bP, bQ, bR int32
	var h, bS, bT, bU, E, bV, bW, bX, bY, bZ, F, b0, b1, G, b2, H int32
	var b3, b4, b5, b6, b7, b8, I, J, K, L, N, O int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = S, W, Y, ab, ad, af, ah, aj, al, an, ap, ar, at, av, ax, az
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aD, aF, aH, aJ, aL, aN, aP, aR, aT, aV, aX, aZ, a1, bm, bs
	_, _, _, _, _, _, _ = bx, bD, bH, bL, bT, bY, b2
	P = m.G0
	b = P - 528
	m.G0 = b
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if Q == 0 {
		goto f
	}
g:
	W = Fn9955(m, 9073355, 14, 21504, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9958(m, 9073449, 21, 9184152, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = Fn9958(m, 9073471, 21, aa, 1, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 1
	ad = Fn9955(m, 9059520, 14, l, l, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9955(m, 9024736, 12, 2, 1, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn9955(m, 9102916, 13, 8388608, 1, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn9955(m, 9126519, 14, 4, 1, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9955(m, 9053885, 14, 8, 1, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9955(m, 9122394, 15, 16, 1, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9955(m, 9058243, 14, 32, 1, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9955(m, 9098123, 16, 64, 1, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn9955(m, 9045722, 15, 256, 1, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9955(m, 9116428, 15, 1024, 1, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9955(m, 9076854, 14, 8192, 1, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn9955(m, 9134103, 14, 16384, 1, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9955(m, 9029442, 12, 2048, 1, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9955(m, 9128157, 15, 128, 1, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9955(m, 9030787, 14, 65536, 1, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn9955(m, 9084225, 16, 2, 1, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn9955(m, 9115302, 16, 524288, 1, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9955(m, 9051122, 15, 4194304, 1, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn9955(m, 9099828, 17, 4, 1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = 1
	aP = Fn9955(m, 9106560, 20, n, n, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn9955(m, 9125460, 21, 8192, 1, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn9955(m, 9119746, 20, 4, 1, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn9955(m, 9109924, 15, 0, 1, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = 1
	aX = Fn9955(m, 9097890, 18, o, o, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn9955(m, 9056559, 16, 2, 1, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn9955(m, 9084789, 16, 3, 1, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = Fn11258(m, a3, 8616094, 28)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+336))
	q = 2
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = 0
	g = Fn9728(m, p+32, a6, q, base.B2i32(a7 != q), r, r)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+356))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = t
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a9&64 != 0 {
		goto h
	}
	u = 262
i:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(s)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ba
	c = Fn9441(m, 72)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 210453397504
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(v)
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(bc)
	b3 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = c
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = be
	base.MemoryFill(m, b+196, v, int32(332))
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, 8593313, 11, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bg
	f = Fn9623(m, b+196, i, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	d = Fn9441(m, 24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(w)
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bl
	I = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	bm = Fn9635(m, f, d, b+176, 1, w, b+40)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bo&64 != 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	x = bp - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto b
	}
	Fn28045(m, d)
	a = m.M
b:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	J = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	bs = Fn9635(m, f, br, b+152, 1, y, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	e = Fn9441(m, 24)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(z)
	bv = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(bv)
	bw = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bw
	K = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	bx = Fn9635(m, f, e, b+128, 1, z, b+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bz&64 != 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	A = bA - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	Fn28045(m, e)
	a = m.M
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	L = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	bD = Fn9635(m, f, bC, b+104, 1, B, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	N = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	bH = Fn9635(m, f, bG, b+80, 1, C, b+8)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	O = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	bL = Fn9635(m, f, bK, b+56, 1, D, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = f
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	if j == 0 {
		goto d
	}
	bN = Fn28015(m, j, 8730510)
	a = m.M
	if bN != 0 {
		goto j
	}
e:
	bP = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(bP)
k:
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 172
	*(*int32)(unsafe.Add(a, _consts[24])) = 173
	*(*int32)(unsafe.Add(a, _consts[25])) = 174
l:
	bR = m.G0
	h = bR - 16
	m.G0 = h
	bS = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(h))) = 9750896
	bT = Fn11304(m, 25563512, bS, h)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[27]))
	bV = Fn28022(m, E)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, _consts[26]))
	bX = *(*int32)(unsafe.Add(a, _consts[28]))
	bY = Fn9955(m, E, bV, bW, 1, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	F = Fn9960(m, 9023913, 15)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1 + G
	b2 = 25491144
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = H + G
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, _consts[29])) = H
	m.G0 = b + 528
	return 0
f:
	Fn12462(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25498436
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[3])) = T
	*(*int32)(unsafe.Add(a, _consts[2])) = 171
	k = 0
	Fn11260(m, 25528320, k, k, 1)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = 1
		*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(V)
		goto g
	}
a:
	return 0
h:
	u = 6
	goto i
d:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bQ == 0 {
		goto l
	}
	goto k
j:
	bO = Fn28015(m, j, 8934636)
	a = m.M
	if bO != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fh, A, fi, aa, fj, ab, b2, fk, fl, fm, b3, fn, ac, ad, b4, b5 int32
	var b6, B, b7, ae, b8, b9, fo, fp, fq, ca, fr, af, ag, cb, cc, cd int32
	var C, fs, ah, ft, ce, f, ai, cf, aj, ak, i, al, q, cg, fu, am int32
	var s, D, ch, E, an, ao, ci, cj, fv, ck, cl, cm, cn, co, cp, cq int32
	var cr, ap, aq, ar, cs, ct, as, F, cu, cv, at, au, av, cw, aw, ax int32
	var ay, cx, cy, cz, cA, cB, az, fw, cC, aA, aB, cD, cE, fx, cF, fy int32
	var aC, cG, cH, cI, fz, G, cJ, aD, aE, r, fA, cK, H, t, I, aF int32
	var cL, J, aG, aH, cM, cN, fB, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var e, aI, o, aJ, aK, aL, g, aM, cX, u, cY, cZ, aN, c0, c1, c2 int32
	var K, aO, aP, aQ, aR, fC, aS, aT, c3, c4, c5, aU, fD, c6, c7, aV int32
	var c8, aW, c9, v, L, da, fE, fF, fG, db, dc, fH, fI, fJ, dd, aX int32
	var de, df, dg, fK, fL, fM, dh, di, fN, aY, aZ, dj, dk, dl, a0, fO int32
	var dm, dn, a1, do, a2, fP, dp, dq, k, N, a3, dr, ds, O, dt, P int32
	var Q, fQ, a4, fR, du, fS, dv, fT, a5, dw, dx, dy, a6, a7, dz, fU int32
	var dA, dB, dC, d, a8, a9, ba, h, bb, l, bc, c, bd, w, be, dD int32
	var bf, dE, x, dF, dG, bg, dH, dI, dJ, R, bh, bi, bj, bk, fV, bl int32
	var bm, dK, dL, dM, bn, fW, dN, dO, bo, dP, bp, dQ, y, S, dR, fX int32
	var fY, fZ, dS, dT, f0, f1, f2, dU, bq, dV, dW, dX, f3, f4, f5, dY int32
	var dZ, f6, br, bs, d0, d1, d2, bt, f7, d3, d4, d5, d6, d7, bu, d8 int32
	var bv, bw, d9, ea, n, f8, T, eb, f9, ga, bx, ec, ed, ee, U, by int32
	var bz, bA, bB, gb, bC, bD, ef, eg, eh, bE, gc, ei, ej, bF, ek, bG int32
	var el, z, V, em, gd, ge, gf, en, eo, gg, gh, gi, ep, bH, eq, er int32
	var es, gj, gk, gl, et, eu, gm, bI, bJ, ev, ew, ex, bK, gn, ey, ez int32
	var bL, eA, eB, gp, bM, bN, eC, eD, bO, bP, p, gq, eE, eF, gr, bQ int32
	var eG, W, eH, eI, eJ, eK, bR, bS, bT, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, bU, gs, bV, bW, eW, eX, gt, eY, gu, b, eZ, gv int32
	var e0, X, e1, bX, gw, e2, gx, gy, gz, e3, gA, bY, bZ, e4, e5, e6 int32
	var Y, e7, gB, gC, gD, gE, e8, e9, gF, fa, fb, fc, gG, gH, gI, fd int32
	var gJ, b0, b1, fe, ff, fg, Z, gK, j int32
	_ = gq
	fh = m.G0
	A = fh - 16
	m.G0 = A
	if l1 == 0 {
		goto A
	}
	if 0 <= l1 {
		goto B
	}
	b9 = 1
	fo = *(*int32)(unsafe.Add(a, _consts[30]))
	if l0 == fo {
		C = b9
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ca = fp + fq
	if ca == 0 {
		C = b9
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = fr
	ag = ca - 1
C:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cc = base.B2i32(cb == 0)
	if cb != 0 {
		C = cc
		goto c
	}
	cd = 1
	if ag != 0 {
		af = af + cd
		ag = ag - cd
		goto C
	}
	C = cc
c:
	if C == 0 {
		goto D
	}
	j = 4
a:
	m.G0 = A + 16
	return j
A:
	Fn895(m, l2)
	a = m.M
	fi = m.ExcPending
	if fi == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[31]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = aa
		fj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		*(*int32)(unsafe.Add(a, uint32(aa)+12)) = fj + 1
		j = 0
		goto a
	}
b:
	return 0
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = base.I32_div_u_s(int32(-1), f)
	if uint32(cf) < uint32(ai) {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cf) < uint32(aj) {
		goto F
	}
	ak = ai * f
	i = aj * f
	if uint32(i^-1) < uint32(ak) {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = ai + aj
	cg = al + q - 1
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 4 < uint32(q) {
		goto l
	}
	am = ak + i
	if 8 < uint32(am) {
		goto l
	}
	if q == 0 {
		goto H
	}
	s = q
	D = cg
I:
	ch = 4
	if uint32(ch) <= uint32(s) {
		goto J
	}
	E = s
K:
	if uint32(s) <= 3 {
		goto L
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D-3)))
	co = 983055
	cp = int32(uint32(cn)>>8)&co + cn&co*10
	cq = cp&255*100 + int32(uint32(cp)>>16)
M:
	cr = s - E
	if cr != 0 {
		s = cr
		D = D - E
		goto I
	}
	ap = cq
N:
	if f&1 != 0 {
		goto O
	}
	aq = f
	ar = ap
P:
	cs = int32(uint32(aq) >> 1)
	ct = ar * ar
	if aq&2 == 0 {
		aq = cs
		ar = ct
		goto P
	}
	as = cs
	F = ct
Q:
	cu = int32(uint32(as) >> 1)
	if cu != 0 {
		goto R
	}
	cB = F
S:
	az = Fn894(m, ak, i)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto b
	}
	if am == 0 {
		b = az
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = cC + am - 1
	aB = cB
T:
	cD = 10
	cE = base.I32_div_u_s(aB, cD)
	fx = aB - cE*cD
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(fx)
	cF = aA - 1
	if uint32(cC) <= uint32(cF) {
		aA = cF
		aB = cE
		goto T
	}
	b = az
m:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if gv != 0 {
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(e0) < 2 {
		goto d
	}
	X = eZ + 1
	e1 = e0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	bX = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if gw != 0 {
		goto d
	}
	if 2 <= uint32(bX) {
		X = X + 1
		e1 = bX
		goto U
	}
d:
	e2 = 1
	gx = *(*int32)(unsafe.Add(a, _consts[30]))
	if b == gx {
		Y = e2
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e3 = gy + gz
	if e3 == 0 {
		Y = e2
		goto e
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = gA
	bZ = e3 - 1
V:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	e5 = base.B2i32(e4 == 0)
	if e4 != 0 {
		Y = e5
		goto e
	}
	e6 = 1
	if bZ != 0 {
		bY = bY + e6
		bZ = bZ - e6
		goto V
	}
	Y = e5
e:
	if Y != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.B2i32(fu == 1) & f
X:
	if l1 < 0 {
		goto Y
	}
	e9 = 0
	Fn895(m, l2)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l3) < uint32(fa) {
		goto Z
	}
	fb = fa
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fb
	fc = 1
	gG = *(*int32)(unsafe.Add(a, _consts[30]))
	if b == gG {
		Z = fc
		goto f
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = gH + gI
	if fd == 0 {
		Z = fc
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b0 = gJ
	b1 = fd - 1
ab:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	ff = base.B2i32(fe == 0)
	if fe != 0 {
		Z = ff
		goto f
	}
	fg = 1
	if b1 != 0 {
		b0 = b0 + fg
		b1 = b1 - fg
		goto ab
	}
	Z = ff
f:
	if Z == 0 {
		j = e9
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(gK)+16)) = 0
	j = e9
	goto a
D:
	ce = l3
	f = 0 - l1
	goto k
ac:
	Fn895(m, l2)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ft + 1
	j = 0
	goto a
B:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = 1
	fk = *(*int32)(unsafe.Add(a, _consts[30]))
	if l0 == fk {
		B = b2
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = fl + fm
	if b3 == 0 {
		B = b2
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = fn
	ad = b3 - 1
ad:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	b5 = base.B2i32(b4 == 0)
	if b4 != 0 {
		B = b5
		goto g
	}
	b6 = 1
	if ad != 0 {
		ac = ac + b6
		ad = ad - b6
		goto ad
	}
	B = b5
g:
	if B != 0 {
		goto ac
	}
	b7 = l1 * ab
	if uint32(ab) < uint32(l3) {
		goto ae
	}
	ae = ab
af:
	if uint32(b7) < uint32(ae) {
		goto ag
	}
	b8 = ae
ah:
	ce = b8
	f = l1
	goto k
ae:
	ae = l3
	goto af
ag:
	b8 = b7
	goto ah
E:
	j = 1
	goto a
F:
	j = 2
	goto a
G:
	j = 3
	goto a
l:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if fy == 0 {
		goto ai
	}
	G = q
aj:
	cJ = 0
	aD = int32(uint32(G+3) >> 2)
	aE = aD * f
	r = Fn9493(m, aE, 12, cJ)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto b
	}
	cK = aE << 2
	H = r + cK
	if G != 0 {
		goto ak
	}
al:
	cW = H + cK
	if f&1 != 0 {
		goto am
	}
	aI = cW
	aJ = r
	aL = f
	aM = aD
	e = aI
	o = aJ
	aK = aL
	g = aM
an:
	cX = 1
	u = g << (uint(cX) % 32)
	cY = 0
	if g != cX {
		goto n
	}
	if g != 1 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = cZ * cZ
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if u != 2 {
		goto h
	}
	c0 = 10000
	c1 = base.I32_div_u_s(aN, c0)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN - c1*c0
ao:
	a1 = e + g<<3 - 4
	do = u | 1
ap:
	a2 = do - 1
	fP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fP == 0 {
		a1 = a1 - 4
		do = a2
		goto ap
	}
	dp = int32(uint32(aK) >> 1)
	if aK&2 == 0 {
		aI = o
		aJ = e
		aL = dp
		aM = a2
		e = aI
		o = aJ
		aK = aL
		g = aM
		goto an
	}
	dq = o
	k = a2
	N = e
	a3 = dp
aq:
	if k == 0 {
		goto o
	}
	dr = k & 3
	ds = 0
	if 4 <= uint32(k) {
		goto ar
	}
	dw = ds
as:
	dx = 2
	dy = dw << (uint(dx) % 32)
	a6 = r + (dy + aE<<(uint(dx)%32))
	a7 = dy + N
	dz = dr
at:
	fU = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = fU
	dA = 4
	dB = dz - 1
	if dB != 0 {
		a6 = a6 + dA
		a7 = a7 + dA
		dz = dB
		goto at
	}
o:
	dC = int32(uint32(a3) >> 1)
	if dC != 0 {
		goto au
	}
	bO = k
	bP = H
av:
	p = bO << 2
	gq = base.B2i32(uint32(i) < uint32(p))
	if uint32(i) < uint32(p) {
		goto aw
	}
	eE = 1
ax:
	eF = Fn894(m, eE, i)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	eG = i + 1
	if uint32(i) < uint32(p) {
		goto ay
	}
	W = eG - p
az:
	if W != 0 {
		goto aA
	}
aB:
	eH = bQ + W
	if uint32(i) < uint32(p) {
		goto aC
	}
	eI = eG
aD:
	eJ = 1
	eK = bQ + eI - eJ
	bR = bO - eJ
	if bR != 0 {
		goto aE
	}
	bU = eK
aF:
	if uint32(eH) <= uint32(bU) {
		goto aG
	}
aH:
	Fn9443(m, r)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	b = eF
	goto m
H:
	ap = 0
	goto N
J:
	E = ch
	goto K
L:
	an = 1
	ao = D
	ci = 0
	cj = E
aI:
	fv = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	ck = an*fv + ci
	cl = 1
	cm = cj - cl
	if cm != 0 {
		an = an * 10
		ao = ao - cl
		ci = ck
		cj = cm
		goto aI
	}
	cq = ck
	goto M
O:
	as = f
	F = ap
	goto Q
R:
	at = as
	av = F
	aw = F
	ay = cu
	cv = at
	au = av
	cw = aw
	ax = ay
aJ:
	cx = au * au
	if cv&2 != 0 {
		goto aK
	}
	cy = 1
aL:
	cz = cy * cw
	cA = int32(uint32(ax) >> 1)
	if cA != 0 {
		at = ax
		av = cx
		aw = cz
		ay = cA
		cv = at
		au = av
		cw = aw
		ax = ay
		goto aJ
	}
	cB = cz
	goto S
aK:
	cy = cx
	goto aL
ai:
	aC = al + 1
	cG = q
aM:
	cH = 1
	cI = cG - cH
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if fz == 0 {
		aC = aC + cH
		cG = cI
		goto aM
	}
	G = cI
	goto aj
ak:
	t = G
	I = cg
	aF = cJ
aN:
	cL = 4
	if uint32(cL) <= uint32(t) {
		goto aO
	}
	J = t
aP:
	if uint32(t) <= 3 {
		goto aQ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I-3)))
	cS = 983055
	cT = int32(uint32(cR)>>8)&cS + cR&cS*10
	cU = cT&255*100 + int32(uint32(cT)>>16)
aR:
	*(*int32)(unsafe.Add(a, uint32(r+aF<<2))) = cU
	cV = t - J
	if cV != 0 {
		t = cV
		I = I - J
		aF = aF + 1
		goto aN
	}
	goto al
aO:
	J = cL
	goto aP
aQ:
	aG = 1
	aH = I
	cM = 0
	cN = J
aS:
	fB = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	cO = aG*fB + cM
	cP = 1
	cQ = cN - cP
	if cQ != 0 {
		aG = aG * 10
		aH = aH - cP
		cM = cO
		cN = cQ
		goto aS
	}
	cU = cO
	goto aR
am:
	dq = cW
	k = aD
	N = r
	a3 = f
	goto aq
h:
	goto ao
n:
	if u == 0 {
		goto p
	}
	c2 = u << 2
	if c2 == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), c2)
p:
	K = u - 1
	if g != 0 {
		goto aT
	}
aU:
	if K == 0 {
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = e
	aZ = fN
	dj = K
aV:
	dk = 10000
	dl = base.I32_div_u_s(aZ, dk)
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ - dl*dk
	a0 = aY + 4
	fO = *(*int32)(unsafe.Add(a, uint32(a0)))
	dm = fO + dl
	*(*int32)(unsafe.Add(a, uint32(a0))) = dm
	dn = dj - 1
	if dn != 0 {
		aY = a0
		aZ = dm
		dj = dn
		goto aV
	}
	goto h
aT:
	aO = cY
	aP = cY
	aQ = e
aW:
	if uint32(aO) < 42 {
		aV = aO
		goto q
	}
	aR = 0
	if K == aR {
		aV = aR
		goto q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = e
	aT = fC
	c3 = K
aX:
	c4 = 10000
	c5 = base.I32_div_u_s(aT, c4)
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT - c5*c4
	aU = aS + 4
	fD = *(*int32)(unsafe.Add(a, uint32(aU)))
	c6 = fD + c5
	*(*int32)(unsafe.Add(a, uint32(aU))) = c6
	c7 = c3 - 1
	if c7 != 0 {
		aS = aU
		aT = c6
		c3 = c7
		goto aX
	}
	aV = aR
q:
	if g == 0 {
		goto r
	}
	c8 = aP << 2
	aW = o + c8
	c9 = 0
	if g != 1 {
		goto aY
	}
	de = c9
aZ:
	df = de << 2
	dg = df + (e + c8)
	fK = *(*int32)(unsafe.Add(a, uint32(dg)))
	fL = *(*int32)(unsafe.Add(a, uint32(o+df)))
	fM = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = fK + fL*fM
r:
	dh = 1
	di = aP + dh
	if di != g {
		aO = aV + dh
		aP = di
		aQ = aQ + 4
		goto aW
	}
	goto aU
aY:
	v = aQ
	L = o
	da = c9
a0:
	fE = *(*int32)(unsafe.Add(a, uint32(v)))
	fF = *(*int32)(unsafe.Add(a, uint32(L)))
	fG = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(v))) = fE + fF*fG
	db = 4
	dc = v + db
	fH = *(*int32)(unsafe.Add(a, uint32(dc)))
	fI = *(*int32)(unsafe.Add(a, uint32(L+db)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = fH + fI*fJ
	dd = 8
	aX = da + 2
	if g&-2 != aX {
		v = v + dd
		L = L + dd
		da = aX
		goto a0
	}
	if g&1 == 0 {
		goto r
	}
	de = aX
	goto aZ
ar:
	O = 0
	dt = ds
a1:
	P = O + H
	Q = O + N
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = fQ
	a4 = 4
	fR = *(*int32)(unsafe.Add(a, uint32(Q+a4)))
	*(*int32)(unsafe.Add(a, uint32(P+a4))) = fR
	du = 8
	fS = *(*int32)(unsafe.Add(a, uint32(Q+du)))
	*(*int32)(unsafe.Add(a, uint32(P+du))) = fS
	dv = 12
	fT = *(*int32)(unsafe.Add(a, uint32(Q+dv)))
	*(*int32)(unsafe.Add(a, uint32(P+dv))) = fT
	a5 = dt + a4
	if k&-4 != a5 {
		O = O + 16
		dt = a5
		goto a1
	}
	if dr == 0 {
		goto o
	}
	dw = a5
	goto as
au:
	a8 = dq
	ba = dC
	bb = k
	bc = k
	bd = N
	be = H
	bf = a3
	d = a8
	a9 = ba
	h = bb
	l = bc
	c = bd
	w = be
	dD = bf
a2:
	dE = 1
	x = h << (uint(dE) % 32)
	dF = 0
	if h != dE {
		goto s
	}
	if h != 1 {
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = dG * dG
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if x != 2 {
		goto i
	}
	dH = 10000
	dI = base.I32_div_u_s(bg, dH)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(d))) = bg - dI*dH
a3:
	d5 = h << 3
	d6 = 4
	d7 = x | 1
	bu = d5 + d - d6
	d8 = d7
	bv = d7 + l
	bw = c + (d5 + l<<2) - d6
a4:
	d9 = 4
	ea = 1
	n = d8 - ea
	f8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if f8 == 0 {
		bu = bu - d9
		d8 = n
		bv = bv - ea
		bw = bw - d9
		goto a4
	}
	if dD&2 == 0 {
		goto a5
	}
	T = n + l
	eb = 0
	if l != 1 {
		goto t
	}
	if n != 1 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ga = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = f9 * ga
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if T != 2 {
		goto j
	}
	ec = 10000
	ed = base.I32_div_u_s(bx, ec)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(c))) = bx - ed*ec
a6:
	bL = bw
	eA = bv
a7:
	eB = eA - 1
	gp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if gp == 0 {
		bL = bL - 4
		eA = eB
		goto a7
	}
	bM = eB
	bN = c
	eC = w
a8:
	eD = int32(uint32(a9) >> 1)
	if eD != 0 {
		a8 = eC
		ba = eD
		bb = n
		bc = bM
		bd = d
		be = bN
		bf = a9
		d = a8
		a9 = ba
		h = bb
		l = bc
		c = bd
		w = be
		dD = bf
		goto a2
	}
	bO = bM
	bP = bN
	goto av
i:
	goto a3
s:
	if x == 0 {
		goto u
	}
	dJ = x << 2
	if dJ == 0 {
		goto u
	}
	base.MemoryFill(m, d, int32(0), dJ)
u:
	R = x - 1
	if h != 0 {
		goto a9
	}
ba:
	if R == 0 {
		goto i
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	br = d
	bs = f6
	d0 = R
bb:
	d1 = 10000
	d2 = base.I32_div_u_s(bs, d1)
	*(*int32)(unsafe.Add(a, uint32(br))) = bs - d2*d1
	bt = br + 4
	f7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	d3 = f7 + d2
	*(*int32)(unsafe.Add(a, uint32(bt))) = d3
	d4 = d0 - 1
	if d4 != 0 {
		br = bt
		bs = d3
		d0 = d4
		goto bb
	}
	goto i
a9:
	bh = dF
	bi = dF
	bj = d
bc:
	if uint32(bh) < 42 {
		bo = bh
		goto v
	}
	bk = 0
	if R == bk {
		bo = bk
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = d
	bm = fV
	dK = R
bd:
	dL = 10000
	dM = base.I32_div_u_s(bm, dL)
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm - dM*dL
	bn = bl + 4
	fW = *(*int32)(unsafe.Add(a, uint32(bn)))
	dN = fW + dM
	*(*int32)(unsafe.Add(a, uint32(bn))) = dN
	dO = dK - 1
	if dO != 0 {
		bl = bn
		bm = dN
		dK = dO
		goto bd
	}
	bo = bk
v:
	if h == 0 {
		goto w
	}
	dP = bi << 2
	bp = c + dP
	dQ = 0
	if h != 1 {
		goto be
	}
	dV = dQ
bf:
	dW = dV << 2
	dX = dW + (d + dP)
	f3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c+dW)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = f3 + f4*f5
w:
	dY = 1
	dZ = bi + dY
	if dZ != h {
		bh = bo + dY
		bi = dZ
		bj = bj + 4
		goto bc
	}
	goto ba
be:
	y = bj
	S = c
	dR = dQ
bg:
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	fY = *(*int32)(unsafe.Add(a, uint32(S)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(y))) = fX + fY*fZ
	dS = 4
	dT = y + dS
	f0 = *(*int32)(unsafe.Add(a, uint32(dT)))
	f1 = *(*int32)(unsafe.Add(a, uint32(S+dS)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = f0 + f1*f2
	dU = 8
	bq = dR + 2
	if h&-2 != bq {
		y = y + dU
		S = S + dU
		dR = bq
		goto bg
	}
	if h&1 == 0 {
		goto w
	}
	dV = bq
	goto bf
a5:
	bM = l
	bN = w
	eC = c
	goto a8
j:
	goto a6
t:
	if T == 0 {
		goto x
	}
	ee = T << 2
	if ee == 0 {
		goto x
	}
	base.MemoryFill(m, c, int32(0), ee)
x:
	U = T - 1
	if l != 0 {
		goto bh
	}
bi:
	if U == 0 {
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = c
	bJ = gm
	ev = U
bj:
	ew = 10000
	ex = base.I32_div_u_s(bJ, ew)
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ - ex*ew
	bK = bI + 4
	gn = *(*int32)(unsafe.Add(a, uint32(bK)))
	ey = gn + ex
	*(*int32)(unsafe.Add(a, uint32(bK))) = ey
	ez = ev - 1
	if ez != 0 {
		bI = bK
		bJ = ey
		ev = ez
		goto bj
	}
	goto j
bh:
	by = eb
	bz = eb
	bA = c
bk:
	if uint32(by) < 42 {
		bF = by
		goto y
	}
	bB = 0
	if U == bB {
		bF = bB
		goto y
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = c
	bD = gb
	ef = U
bl:
	eg = 10000
	eh = base.I32_div_u_s(bD, eg)
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD - eh*eg
	bE = bC + 4
	gc = *(*int32)(unsafe.Add(a, uint32(bE)))
	ei = gc + eh
	*(*int32)(unsafe.Add(a, uint32(bE))) = ei
	ej = ef - 1
	if ej != 0 {
		bC = bE
		bD = ei
		ef = ej
		goto bl
	}
	bF = bB
y:
	if n == 0 {
		goto z
	}
	ek = bz << 2
	bG = w + ek
	el = 0
	if n != 1 {
		goto bm
	}
	eq = el
bn:
	er = eq << 2
	es = er + (c + ek)
	gj = *(*int32)(unsafe.Add(a, uint32(es)))
	gk = *(*int32)(unsafe.Add(a, uint32(d+er)))
	gl = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(es))) = gj + gk*gl
z:
	et = 1
	eu = bz + et
	if eu != l {
		by = bF + et
		bz = eu
		bA = bA + 4
		goto bk
	}
	goto bi
bm:
	z = bA
	V = d
	em = el
bo:
	gd = *(*int32)(unsafe.Add(a, uint32(z)))
	ge = *(*int32)(unsafe.Add(a, uint32(V)))
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = gd + ge*gf
	en = 4
	eo = z + en
	gg = *(*int32)(unsafe.Add(a, uint32(eo)))
	gh = *(*int32)(unsafe.Add(a, uint32(V+en)))
	gi = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = gg + gh*gi
	ep = 8
	bH = em + 2
	if n&-2 != bH {
		z = z + ep
		V = V + ep
		em = bH
		goto bo
	}
	if n&1 == 0 {
		goto z
	}
	eq = bH
	goto bn
aw:
	eE = p - i
	goto ax
ay:
	W = 0
	goto az
aA:
	base.MemoryFill(m, bQ, int32(0), W)
	goto aB
aC:
	eI = p
	goto aD
aE:
	bS = eK
	bT = bP
	eL = bR
bp:
	eM = *(*int32)(unsafe.Add(a, uint32(bT)))
	eN = 100
	eO = base.I32_div_u_s(eM, eN)
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eM-eO*eN)+uint32(_consts[32]))))
	eQ = 4
	eR = 3855
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[32]))))
	*(*int32)(unsafe.Add(a, uint32(bS-3))) = (eP<<(uint(eQ)%32)|eP)&eR<<16 | (eS<<(uint(eQ)%32)|eS)&eR
	eT = 4
	eU = bS - eT
	eV = eL - 1
	if eV != 0 {
		bS = eU
		bT = bT + eT
		eL = eV
		goto bp
	}
	bU = eU
	goto aF
aG:
	gs = *(*int32)(unsafe.Add(a, uint32(bP+bR<<2)))
	bV = bU
	bW = gs
bq:
	eW = 10
	eX = base.I32_div_u_s(bW, eW)
	gt = bW - eX*eW
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(gt)
	eY = bV - 1
	if uint32(eH) <= uint32(eY) {
		bV = eY
		bW = eX
		goto bq
	}
	goto aH
W:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e7
	goto X
Y:
	gB = *(*int32)(unsafe.Add(a, _consts[31]))
	gC = Fn886(m, gB, b, l2, ce)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	Fn895(m, A+12)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto b
	}
	if gC != 0 {
		goto br
	}
	e8 = 4
bs:
	j = e8
	goto a
br:
	e8 = 0
	goto bs
Z:
	fb = l3
	goto aa
}
func Fn1032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, B, aX, ag, aY, C, aZ, D, d, a0, K, E, a1, ah, a2, L int32
	var N, ai, aj, ak, F, al, G, am, a3, c, a4, O, P, Q, an, ao int32
	var a5, a6, a7, ap, a8, R, aq, ar, as, at, a9, S, au, ba, bb, T int32
	var bc, bd, be, av, b, bf, H, bg, bh, bi, aw, bj, bk, bl, t, bm int32
	var bn, bo, bp, U, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ax, V int32
	var I, bA, bB, bC, W, X, bD, bE, bF, bG, Y, ay, Z, aa, bH, bI int32
	var bJ, bK, ab, ac, ad, bL, bM, bN, bO, ae, az, bP, bQ, u, bR, e int32
	var bS, aA, bT, bU, bV, bW, f, bX, aB, bY, bZ, b0, v, b1, g, b2 int32
	var aC, b3, b4, b5, b6, h, b7, aD, b8, b9, ca, w, cb, i, cc, aE int32
	var cd, ce, cf, cg, j, ch, aF, ci, cj, ck, x, cl, k, cm, aG, cn int32
	var co, cp, cq, l, cr, aH, cs, ct, cu, y, cv, n, cw, aI, cx, cy int32
	var cz, cA, o, cB, aJ, cC, cD, cE, z, cF, p, cG, aK, cH, cI, cJ int32
	var cK, q, cL, aL, cM, cN, cO, A, cP, r, cQ, aM, cR, cS, cT, cU int32
	var s, cV, aN, cW, cX, cY, cZ int32
	var af, aO, J, aP, aQ, aR, aS, aT, aU, aV int64
	aW = m.G0
	B = aW - 16
	m.G0 = B
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aX != 1 {
		goto w
	}
	D = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[33]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a0 == 8 {
		goto x
	}
	T = d
y:
	if T == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Fn9530(m, 3, 1, bd+16, 0, D)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	m.G0 = B + 16
	return
w:
	ag = 1
	Fn9529(m, ag, ag)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	C = 0
	Fn9530(m, 1, C, C, C, C)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		goto b
	}
a:
	return
A:
	av = c - 504
	b = *(*int32)(unsafe.Add(a, uint32(av)))
	bf = m.G0
	H = bf - 16
	m.G0 = H
	bg = Fn21399(m, H+8, b, 9, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	if bg == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = -1
	Fn21850(m, b+120, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aw = b + 96
	Fn21553(m, aw)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn21553(m, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn21996(m, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	t = 0
	base.MemoryFill(m, b+280, t, int32(760))
	bm = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bm
	bn = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bn
	bo = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bo
	Fn21979(m, b+780)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 14646
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 14780
	af = -1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1024)) = uint8(t)
	bp = 30
	*(*uint16)(unsafe.Add(a, uint32(b)+1004)) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1018)) = uint8(U)
	aO = 60000
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 86400
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = U
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	*(*int32)(unsafe.Add(a, uint32(b)+1029)) = bq&-245769 | 180224
	Fn22146(m, b+520)
	a = m.M
	Fn22146(m, b+616)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = 83886080
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 15
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = 420
	br = *(*int32)(unsafe.Add(a, uint32(b)+1033))
	*(*int32)(unsafe.Add(a, uint32(b)+1033)) = br | 196608
	Fn21926(m, b, 32)
	a = m.M
	Fn21926(m, b, 250)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 0
	bs = 1000
	*(*uint16)(unsafe.Add(a, uint32(b)+1006)) = uint16(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+988)) = 257698037820
	bt = 16
	*(*uint8)(unsafe.Add(a, uint32(b)+1027)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 281474976727040
	*(*int64)(unsafe.Add(a, uint32(b)+996)) = 21474836489
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+1025)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 86400000
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 118000
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1033))
	*(*int32)(unsafe.Add(a, uint32(b)+1033)) = bu&-3670241 | 128
	bv = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	*(*int32)(unsafe.Add(a, uint32(b)+1029)) = bv&2147221359 | -2147483632
	base.MemoryFill(m, b+1056, int32(0), int32(472))
	Fn21546(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = J
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1524)))
	by = bx | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1524)) = uint8(by)
	Fn21629(m, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
s:
	ax = H + 8
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+4)))
	if V == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if I == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if bA != -1059136595 {
		goto c
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(I)+24)))
	if uint32(bB) < uint32(V) {
		goto c
	}
	bC = V - 1
	*(*uint16)(unsafe.Add(a, uint32(I)+24)) = uint16(bC)
c:
	m.G0 = H + 16
	W = c - 496
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+48)))
	if bD != 0 {
		goto B
	}
	Y = X
C:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = ay
	Z = c - 492
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+48)))
	if bH != 0 {
		goto D
	}
	ab = aa
E:
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = 7
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = 0
	ac = c - 488
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+40)))
	if bL != 0 {
		goto F
	}
	ae = ad
G:
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(ae)+20)) = 0
	az = c - 472
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bP != 0 {
		goto H
	}
I:
	u = c - 464
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if bR != 0 {
		goto J
	}
K:
	v = c - 444
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 != 0 {
		goto L
	}
M:
	w = c - 424
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if cb != 0 {
		goto N
	}
O:
	x = c - 404
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if cl != 0 {
		goto P
	}
Q:
	y = c - 384
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if cv != 0 {
		goto R
	}
S:
	z = c - 364
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if cF != 0 {
		goto T
	}
U:
	A = c - 344
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if cP != 0 {
		goto V
	}
W:
	Fn1006(m, av)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
x:
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if d == 0 {
		c = K
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if E == d {
		c = K
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a1&1 != 0 {
		goto X
	}
	ak = E
Y:
	F = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(F == d)
	if F == d {
		G = al
		goto e
	}
	if F != 0 {
		ak = F
		goto Y
	}
	G = al
e:
	am = G
Z:
	if am == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	c = a3
t:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c-48))))
	if a4 != 1 {
		goto A
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	if P == O {
		S = O
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if an == 1 {
		at = Q
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+24)))
	if a5&252 == 204 {
		goto ab
	}
	R = Q
	aq = an
ac:
	switch aq - 1 {
	case 0:
		at = R
		goto v
	case 1:
		goto ad
	default:
		S = O
	}
u:
	au = S
ae:
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	Fn11878(m, 0, 8726032, B)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[33]))
	T = bb
	goto y
X:
	ah = *(*int32)(unsafe.Add(a, uint32(E)+272))
	if ah == 0 {
		goto af
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+288))
	L = a2
	N = ah - 1
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	aj = base.B2i32(ai == d)
	if ai == d {
		G = aj
		goto e
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto ag
	}
	G = aj
	goto e
af:
	am = 0
	goto Z
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	S = a9 + 16
	goto u
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ar != 0 {
		goto ah
	}
	as = 8676233
ai:
	au = as
	goto ae
ab:
	a6 = *(*int32)(unsafe.Add(a, _consts[38]))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	R = ap
	aq = a8
	goto ac
ah:
	as = ar + 16
	goto ai
z:
	Fn9530(m, 9, 1, 0, 18, D)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
B:
	Fn11805(m, X+40)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(bF)+48)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = bG
	goto C
D:
	Fn11805(m, aa+40)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+48)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = bK
	goto E
F:
	Fn11805(m, ad+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(bN)+40)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = bO
	goto G
H:
	Fn11805(m, c-480)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	goto I
J:
	e = *(*int32)(unsafe.Add(a, uint32(c-452)))
	if e == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = bS - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA == 0 {
		goto aj
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bU&-1008 != 0 {
		goto f
	}
	Fn11215(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
f:
	Fn9628(m, u)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c-448)))
	if f == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB == 0 {
		goto ak
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bZ&-1008 != 0 {
		goto g
	}
	Fn11215(m, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(u))) = aP
	goto K
aj:
	Fn11600(m, e)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto f
ak:
	Fn11600(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto g
L:
	g = *(*int32)(unsafe.Add(a, uint32(c-432)))
	if g == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC == 0 {
		goto al
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b4&-1008 != 0 {
		goto h
	}
	Fn11215(m, g)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
h:
	Fn9628(m, v)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c-428)))
	if h == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD == 0 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b9&-1008 != 0 {
		goto i
	}
	Fn11215(m, h)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(v))) = aQ
	goto M
al:
	Fn11600(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto h
am:
	Fn11600(m, h)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto i
N:
	i = *(*int32)(unsafe.Add(a, uint32(c-412)))
	if i == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = cc - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE == 0 {
		goto an
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ce&-1008 != 0 {
		goto j
	}
	Fn11215(m, i)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
j:
	Fn9628(m, w)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-408)))
	if j == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = ch - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF == 0 {
		goto ao
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cj&-1008 != 0 {
		goto k
	}
	Fn11215(m, j)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(w))) = aR
	goto O
an:
	Fn11600(m, i)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto j
ao:
	Fn11600(m, j)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto k
P:
	k = *(*int32)(unsafe.Add(a, uint32(c-392)))
	if k == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = cm - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG == 0 {
		goto ap
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if co&-1008 != 0 {
		goto l
	}
	Fn11215(m, k)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
l:
	Fn9628(m, x)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c-388)))
	if l == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = cr - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH == 0 {
		goto aq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ct&-1008 != 0 {
		goto m
	}
	Fn11215(m, l)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(x))) = aS
	goto Q
ap:
	Fn11600(m, k)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto l
aq:
	Fn11600(m, l)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto m
R:
	n = *(*int32)(unsafe.Add(a, uint32(c-372)))
	if n == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = cw - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI == 0 {
		goto ar
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cy&-1008 != 0 {
		goto n
	}
	Fn11215(m, n)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
n:
	Fn9628(m, y)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c-368)))
	if o == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = cB - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ == 0 {
		goto as
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cD&-1008 != 0 {
		goto o
	}
	Fn11215(m, o)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(y))) = aT
	goto S
ar:
	Fn11600(m, n)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto n
as:
	Fn11600(m, o)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto o
T:
	p = *(*int32)(unsafe.Add(a, uint32(c-352)))
	if p == 0 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = cG - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK == 0 {
		goto at
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cI&-1008 != 0 {
		goto p
	}
	Fn11215(m, p)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
p:
	Fn9628(m, z)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c-348)))
	if q == 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = cL - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL == 0 {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cN&-1008 != 0 {
		goto q
	}
	Fn11215(m, q)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(z))) = aU
	goto U
at:
	Fn11600(m, p)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto p
au:
	Fn11600(m, q)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto q
V:
	r = *(*int32)(unsafe.Add(a, uint32(c-332)))
	if r == 0 {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM == 0 {
		goto av
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cS&-1008 != 0 {
		goto r
	}
	Fn11215(m, r)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
r:
	Fn9628(m, A)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-328)))
	if s == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = cV - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN == 0 {
		goto aw
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cX&-1008 != 0 {
		goto d
	}
	Fn11215(m, s)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(A))) = aV
	goto W
av:
	Fn11600(m, r)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto r
aw:
	Fn11600(m, s)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, aF, aG, V, aH, aI, aJ, c, A, b, aK, B, C, g, p, q int32
	var aL, W, aM, D, X, Y, Z, aN, h, aO, aa, aP, E, aQ, ab, aR int32
	var aS, aT, aU, F, ac, G, i, r, s, aV, ad, aW, H, ae, af, I int32
	var J, j, t, u, aX, ag, aY, K, ah, ai, aj, aZ, k, a0, ak, a1 int32
	var L, a2, al, a3, a4, a5, am, a6, a7, an, a8, a9, ba, ao, bb, bc int32
	var e, bd, be, bf, bg, ap, bh, aq, bi, bj, bk, N, O, f, v, w int32
	var bl, ar, bm, n, as, at, au, av, P, aw, x, bn, y, bo, bp, bq int32
	var br, bs, bt, bu, bv, ax, ay, az, bw, Q, R, aA, S, o, T, aB int32
	var z, bx, aC, by, aD, U, d, bz int32
	var l int64
	aE = m.G0
	m.G0 = aE - 32
	aF = m.G0
	if aF < 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aH != 0 {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	c = 0
	A = l1
g:
	b = l1 + c
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aK {
	case 0:
		goto h
	default:
	case 9, 10, 12, 13, 32:
		goto i
	case 34, 39, 60, 61, 96:
		goto j
	case 38:
		goto k
	case 62:
		goto l
	}
d:
	ax = 1
	ay = c + ax
	az = l1 + ay
	if az != l2 {
		c = ay
		A = A + ax
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = bw
	R = az
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = R - Q
	if uint32(aA) < uint32(S+o) {
		goto n
	}
	aD = Q
	U = S
o:
	if o != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + U
	d = R
a:
	bz = m.G0
	m.G0 = bz + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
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
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
f:
	Q = l1
	R = l1
	goto m
j:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	Fn3119(m, bs, bu, 43)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	goto d
h:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bg == 1 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(O-f)) <= uint32(N) {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = Fn3535(m, v, b+(N-f-v)+4096)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto t
	}
	ar = w + (O - v)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + (N - v - f) + l1 + c + 4096
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = ar
	as = bm
z:
	at = b - f
	if at != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	au = b + (n - f)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(au+3) <= uint32(av) {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = av - P + 4099
	x = Fn3535(m, P, aw)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aw
	y = x + (n - P - f) + l1 + c
D:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 3
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bq, b, 45)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(J-j)) <= uint32(I) {
		goto E
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = Fn3535(m, t, l1+(I-j-t)+c+4096)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto u
	}
	ag = u + (J - t)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + (I - t - j) + l1 + c + 4096
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ag
	ah = aY
F:
	ai = b - j
	if ai != 0 {
		goto G
	}
H:
	aj = K - j
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj + l1 + c
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = l1 + (aj - a0) + c
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ak
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = Fn2986(m, a1, ak+1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = L
	if L == 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if al != 0 {
		goto J
	}
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+a5))) = uint8(am)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a6&16 == am {
		goto L
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+44)))
	if a8&1 != 0 {
		goto N
	}
	ao = an
O:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, l0, ao, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto P
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bf
	d = b + 1
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ac = b + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(ac+(G-i)) <= uint32(F) {
		goto Q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = Fn3535(m, r, l1+(F-i-r)+c+4097)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto v
	}
	ad = s + (G - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + (F - r - i) + l1 + c + 4097
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = ad
	ae = aW
R:
	af = b - i + 1
	if af != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2587
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2602
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H - i + l1 + c + 1
	d = ac
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(C-g)) <= uint32(B) {
		goto U
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = Fn3535(m, p, l1+(B-g-p)+c+4096)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto w
	}
	W = q + (C - p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + (B - p - g) + l1 + c + 4096
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = W
	X = aM
V:
	Y = b - g
	if Y != 0 {
		goto W
	}
X:
	Z = D - g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Z + l1 + c
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aa = l1 + (Z - aO) + c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aa
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = Fn2986(m, aP, aa+1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	if E == 0 {
		goto Y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ab != 0 {
		goto Z
	}
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aT))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	d = b + 1
	goto a
U:
	D = C
	X = g
	goto V
b:
	return 0
W:
	base.MemoryCopy(m, D, X, Y)
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, E, aR, ab)
	goto aa
Q:
	H = G
	ae = i
	goto R
S:
	base.MemoryCopy(m, H, ae, af)
	goto T
E:
	K = J
	ah = j
	goto F
G:
	base.MemoryCopy(m, K, ah, ai)
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, L, a3, al)
	goto K
L:
	Fn3370(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto M
N:
	Fn3371(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = ba
	goto O
P:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if be == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto a
	}
	d = l2
	goto a
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bi != 0 {
		goto ab
	}
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bj, ap, 16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	d = l2
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ap
	goto ac
y:
	n = O
	as = f
	goto z
A:
	base.MemoryCopy(m, n, as, at)
	goto B
C:
	y = n + (A - f)
	goto D
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = o + aA - T + 4096
	z = Fn3535(m, T, aB)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z + aB
	aC = z + (S - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aC
	by = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aD = by
	U = aC
	goto o
p:
	base.MemoryCopy(m, U, aD, o)
	goto q
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, E, ap, aq, ar, as, at, au, L, bs, bt, av, aw, ax, ay, az int32
	var aA, g, h, N, b, c, d, aB, bu, p, k, bv, bw, bx, by, w int32
	var aC, aD, O, bz, aE, aF, P, Q, aG, aH, i, e, aI, R, x, y int32
	var bA, aJ, bB, z, S, T, U, aK, A, bC, bD, V, W, aL, bE, bF int32
	var q, aM, X, Y, aN, Z, aO, aa, ab, bG, r, ac, ad, aP, ae, aQ int32
	var af, ag, bH, B, l, j, f, bI, F, G, aR, aS, aT, aU, aV, aW int32
	var ah, bJ, bK, aX, aY, ai, aZ, a0, a1, a2, a3, a4, aj, bL, bM, a5 int32
	var a6, H, a7, bN, ak, I, J, al, a8, a9, ba, bb, bc, bd, am, bO int32
	var bP, be, bf, K, bg, bh, bQ, bR, bS, an, bi, bj, bk, bl, bm, bn int32
	var ao, bT, bU, bo, bp, C, bq, bV, br, bW, bX, s, t, u, v, n int32
	var o int32
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(D-E) < uint32(l1) {
		goto p
	}
	ax = E
	ay = D
q:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az != 0 {
		goto r
	}
	aA = 0
s:
	g = l0
	h = l1
	N = aA
	b = az
	c = ax
	d = ay
k:
	if N == 0 {
		goto t
	}
	if uint32(b-12363) < 9 {
		goto e
	}
	if b == 230 {
		goto e
	}
	if uint32(b-596) < 150 {
		goto e
	}
	if b == 12791 {
		goto e
	}
	if 29 < uint32(b-12459) {
		i = g
		e = h
		goto l
	}
e:
	p = 22410800
	k = 3
u:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bv == b {
		goto v
	}
	if k == 27 {
		i = g
		e = h
		goto l
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if b == bw {
		goto w
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(p+8))))
	if bx != b {
		goto x
	}
	w = k - 1
g:
	if h == 0 {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = 2
	O = w + (base.B2i32(b == 596)|base.B2i32(b == 652)|base.B2i32(uint32(b-601) < uint32(aD)))&base.B2i32(aC == 769)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(aD)%32))+uint32(_consts[41]))))
	if aC == bz {
		goto z
	}
	aE = O
A:
	P = g
	Q = h
	aG = aE<<1 + 22434752
B:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if aH != 0 {
		l = P
		j = Q
		f = aH
		goto h
	}
	i = P
	e = Q
l:
	aI = 0
	if uint32(b) <= 1119 {
		x = aI
		y = aI
		goto f
	}
	R = 0
	if uint32(b) < 12288 {
		z = R
		goto m
	}
	if uint32(b) < 12544 {
		x = 1
		y = -12288
		goto f
	}
	if uint32(b) < 19968 {
		z = R
		goto m
	}
	if uint32(b) < 40960 {
		x = 2
		y = -19968
		goto f
	}
	if 65280 <= uint32(b) {
		goto C
	}
	if uint32(b-64107) < 4294967204 {
		goto n
	}
	x = 4
	y = -64015
f:
	bA = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[42])))
	aJ = 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+y<<(uint(aJ)%32)+b<<(uint(aJ)%32)))))
	z = bB
m:
	if 12287 < uint32(b-7680) {
		r = z
		goto c
	}
	if z != 0 {
		r = z
		goto c
	}
	S = 408
	T = 0
D:
	U = S + T
	aK = 1
	A = U >> (uint(aK) % 32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(U&2147483646<<(uint(aK)%32))+uint32(_consts[43]))))
	if uint32(b) < uint32(bC) {
		goto E
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1|2)+uint32(_consts[43]))))
	if uint32(b&65535) <= uint32(bD) {
		goto F
	}
	V = S
	W = A + 1
G:
	if W <= V {
		S = V
		T = W
		goto D
	}
	q = 0
i:
	if 42663 < uint32(b-131083) {
		r = q
		goto c
	}
	if q != 0 {
		r = q
		goto c
	}
	aM = b - 131072
	X = 302
	Y = 0
H:
	aN = X + Y
	Z = int32(uint32(aN) >> 1)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN&-2)+uint32(_consts[44]))))
	if aM < aO {
		goto I
	}
	if uint32(aM) <= uint32(aO) {
		goto J
	}
	aa = X
	ab = Z + 1
K:
	if ab <= aa {
		X = aa
		Y = ab
		goto H
	}
n:
	switch b - 65093 {
	case 0:
		ak = i
		I = e
		J = 9022
		goto j
	case 1:
		goto L
	default:
	}
	if 191 < uint32(b-63773) {
		B = 0
		goto o
	}
	ac = 6
	ad = 0
M:
	aP = ac + ad
	ae = int32(uint32(aP) >> 1)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP&-2)+uint32(_consts[45]))))
	if b < aQ {
		goto N
	}
	if uint32(b) <= uint32(aQ) {
		goto O
	}
	af = ac
	ag = ae + 1
P:
	if ag <= af {
		ac = af
		ad = ag
		goto M
	}
	B = 0
o:
	if b == 0 {
		l = i
		j = e
		f = B
		goto h
	}
	if B == 0 {
		goto Q
	}
	l = i
	j = e
	f = B
h:
	if 127 < uint32(f) {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	s = l
	t = j
	u = c + 1
	v = d
d:
	g = s
	h = t
	N = 0
	c = u
	d = v
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	return
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aq = 1
	ar = D - ap - 16
	as = int32(uint32(ar) >> (uint(aq) % 32))
	if uint32(l1) < uint32(as) {
		goto S
	}
	at = l1
T:
	au = at + ar
	L = Fn9507(m, ap, aq, au, 17)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if L == 0 {
		n = E
		o = D
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	av = 16
	aw = L + av
	ax = aw + (E - bt) - av
	ay = au + aw
	goto q
S:
	at = as
	goto T
b:
	return
U:
	aA = 1
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto U
t:
	if h == 0 {
		n = c
		o = d
		goto a
	}
	aB = 1
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	g = g + 4
	h = h - aB
	N = aB
	b = bu
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	n = c
	o = d
	goto a
W:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>7)&510)+uint32(_consts[46]))))
	an = j + 3
	if uint32(d-c) < uint32(an) {
		goto X
	}
	C = c
	bq = d
Y:
	bV = 143
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bV)
	br = 128
	bW = f | br
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(bW)
	bX = bS + 33 | br
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(bX)
	s = l
	t = j
	u = C + 3
	v = bq
	goto d
j:
	al = I + 2
	if uint32(d-c) < uint32(al) {
		goto Z
	}
	K = c
	bg = d
aa:
	bh = 128
	bQ = J ^ bh
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(bQ)
	bR = int32(uint32(J)>>8) | bh
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bR)
	s = ak
	t = I
	u = K + 2
	v = bg
	goto d
R:
	if uint32(f) <= 255 {
		goto ab
	}
	if 32511 < uint32(f) {
		goto W
	}
	ak = l
	I = j
	J = f
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2756, l2)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) <= uint32(F-G) {
		s = i
		t = e
		u = G
		v = F
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = F - aR - 16
	aU = int32(uint32(aT) >> (uint(aS) % 32))
	if uint32(e) < uint32(aU) {
		goto ac
	}
	aV = e
ad:
	aW = aV + aT
	ah = Fn9507(m, aR, aS, aW, 17)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if ah == 0 {
		n = G
		o = F
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ah
	aX = 16
	aY = ah + aX
	s = i
	t = e
	u = aY + (G - bK) - aX
	v = aY + aW
	goto d
w:
	w = k - 2
	goto g
v:
	w = k - 3
	goto g
x:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(p+12))))
	if b == by {
		w = k
		goto g
	}
	p = p + 16
	k = k + 4
	goto u
z:
	aF = 1
	P = g + 4
	Q = h - aF
	aG = O<<(uint(aF)%32) + 22410736
	goto B
y:
	if l3 == 0 {
		goto V
	}
	aE = w
	goto A
c:
	if r != 0 {
		l = i
		j = e
		f = r
		goto h
	}
	goto n
C:
	if uint32(b) <= 65509 {
		x = 3
		y = -65280
		goto f
	}
	q = R
	goto i
F:
	aL = 0
	if A < aL {
		q = aL
		goto i
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[47]))))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[43]))))
	q = b + bE - bF
	goto i
E:
	V = A - 1
	W = T
	goto G
J:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[48]))))
	r = bG
	goto c
I:
	aa = Z - 1
	ab = Y
	goto K
L:
	ak = i
	I = e
	J = 9021
	goto j
O:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[49]))))
	B = bH
	goto o
N:
	af = ae - 1
	ag = ad
	goto P
ac:
	aV = aU
	goto ad
ab:
	ai = j + 2
	if uint32(d-c) < uint32(ai) {
		goto ae
	}
	H = c
	a7 = d
af:
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(f)
	bN = 142
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bN)
	s = l
	t = j
	u = H + 2
	v = a7
	goto d
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a0 = 1
	a1 = d - aZ - 16
	a2 = int32(uint32(a1) >> (uint(a0) % 32))
	if uint32(ai) < uint32(a2) {
		goto ag
	}
	a3 = ai
ah:
	a4 = a3 + a1
	aj = Fn9507(m, aZ, a0, a4, 17)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if aj == 0 {
		n = c
		o = d
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aj
	a5 = 16
	a6 = aj + a5
	H = a6 + (c - bM) - a5
	a7 = a6 + a4
	goto af
ag:
	a3 = a2
	goto ah
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = 1
	ba = d - a8 - 16
	bb = int32(uint32(ba) >> (uint(a9) % 32))
	if uint32(al) < uint32(bb) {
		goto ai
	}
	bc = al
aj:
	bd = bc + ba
	am = Fn9507(m, a8, a9, bd, 17)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if am == 0 {
		n = c
		o = d
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = am
	be = 16
	bf = am + be
	K = bf + (c - bP) - be
	bg = bf + bd
	goto aa
ai:
	bc = bb
	goto aj
X:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bj = 1
	bk = d - bi - 16
	bl = int32(uint32(bk) >> (uint(bj) % 32))
	if uint32(an) < uint32(bl) {
		goto ak
	}
	bm = an
al:
	bn = bm + bk
	ao = Fn9507(m, bi, bj, bn, 17)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if ao == 0 {
		n = c
		o = d
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ao
	bo = 16
	bp = ao + bo
	C = bp + (c - bU) - bo
	bq = bp + bn
	goto Y
ak:
	bm = bl
	goto al
}
func Fn3778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, r, Q, R, S, T, U, V, z, bc, bd, W, X, Y, Z, A int32
	var e, f, g, a, s, be, d, aa, ab, j, bf, bg, ac, ad, ae, bh int32
	var bi, c, o, w, bj, B, x, y, af, ag, ah, ai, aj, ak, C, bk int32
	var bl, al, am, an, D, ao, ap, aq, ar, as, at, E, bm, bn, au, av int32
	var F, aw, bo, k, p, ax, ay, az, aA, aB, aC, G, bp, bq, aD, aE int32
	var H, aF, br, aG, I, aH, aI, aJ, aK, aL, aM, J, bs, bt, aN, aO int32
	var K, aP, bu, aQ, aR, aS, aT, aU, aV, L, bv, bw, aW, aX, t, N int32
	var bx, by, aY, aZ, u, v, a0, a1, l, n, bz, a2, a3, a4, a5, a6 int32
	var a7, a8, O, bA, bB, a9, ba, P, bb, bC, h, i int32
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(q-r) < uint32(l1) {
		goto i
	}
	if l1 == 0 {
		l = r
		n = q
		goto j
	}
	Y = r
	Z = q
k:
	A = l0
	e = Y
	f = Z
	g = l1 + 1
l:
	a = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(a) <= 1105 {
		goto m
	}
	if uint32(a+-8192) <= 1602 {
		goto n
	}
	if uint32(a-12288) <= 981 {
		goto o
	}
	if uint32(a-19968) <= 20903 {
		goto p
	}
	if 254 < uint32(a-65280) {
		goto q
	}
	ac = a & 255
	if ac == 4 {
		goto r
	}
	if ac == 94 {
		goto s
	}
	if uint32(a-65281) <= 92 {
		goto t
	}
	if a&65534 != 65504 {
		goto u
	}
	bh = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[50]))))
	c = bh
a:
	o = c & -32897
	w = 0
	if base.B2i32(base.B2i32(o == w)&base.B2i32(a != w) == w)&base.B2i32(8352 < uint32(o-128)) == w {
		goto v
	}
	an = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if uint32(o) <= 127 {
		goto w
	}
	aG = f - e
	if an != 1 {
		goto x
	}
	if uint32(g) <= uint32(aG) {
		t = e
		N = f
		goto f
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	aR = 1
	aS = f - aQ - 16
	aT = int32(uint32(aS) >> (uint(aR) % 32))
	if uint32(g) < uint32(aT) {
		goto y
	}
	aU = g
z:
	aV = aU + aS
	L = Fn9507(m, aQ, aR, aV, 17)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	if L == 0 {
		h = e
		i = f
		goto b
	}
	bw = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = L
	aW = 16
	aX = L + aW
	t = aX + (e - bw) - aW
	N = aX + aV
f:
	bx = c & 127
	*(*uint8)(unsafe.Add(b, uint32(t)+1)) = uint8(bx)
	by = int32(uint32(o) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(by)
	aY = t
	aZ = N
A:
	u = aY + 2
	v = aZ
d:
	a0 = 1
	a1 = g - a0
	if a1 != a0 {
		A = A + 4
		e = u
		f = v
		g = a1
		goto l
	}
	l = u
	n = v
j:
	if l3 == 0 {
		h = l
		i = n
		goto b
	}
	bz = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bz == 0 {
		h = l
		i = n
		goto b
	}
	if uint32(n-l) <= 1 {
		goto B
	}
	P = l
	bb = n
C:
	bC = 32126
	*(*uint16)(unsafe.Add(b, uint32(P))) = uint16(bC)
	h = P + 2
	i = bb
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	return
i:
	Q = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	R = 1
	S = q - Q - 16
	T = int32(uint32(S) >> (uint(R) % 32))
	if uint32(l1) < uint32(T) {
		goto D
	}
	U = l1
E:
	V = U + S
	z = Fn9507(m, Q, R, V, 17)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if z == 0 {
		h = r
		i = q
		goto b
	}
	bd = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = z
	W = 16
	X = z + W
	Y = X + (r - bd) - W
	Z = X + V
	goto k
D:
	U = T
	goto E
c:
	return
m:
	s = 0
	if a&2046 == 714 {
		c = s
		goto a
	}
	if a <= 592 {
		goto F
	}
	switch a - 593 {
	case 0, 16:
		c = s
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if a == 729 {
		c = s
		goto a
	}
e:
	be = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[51]))))
	c = be
	goto a
F:
	switch a - 324 {
	case 0, 4:
		c = s
		goto a
	case 1, 2, 3:
		goto e
	default:
	}
	if a != 183 {
		goto e
	}
	c = s
	goto a
g:
	if uint32(a-9552) < 36 {
		c = d
		goto a
	}
	if a == 8895 {
		c = d
		goto a
	}
	if a == 9737 {
		c = d
		goto a
	}
	if uint32(a-9601) < 15 {
		c = d
		goto a
	}
	if aa == 9660 {
		c = d
		goto a
	}
	if uint32(a-9698) < 4 {
		c = d
		goto a
	}
	if uint32(a-9619) < 3 {
		c = d
		goto a
	}
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[52]))))
	c = bi
	goto a
h:
	if a == 8786 {
		c = d
		goto a
	}
	if a == 8853 {
		c = d
		goto a
	}
	goto g
n:
	if a == 8213 {
		goto G
	}
	d = 0
	if a == 8481 {
		c = d
		goto a
	}
	if a == 8457 {
		c = d
		goto a
	}
	if a == 8453 {
		c = d
		goto a
	}
	if a&10223 == 8229 {
		c = d
		goto a
	}
	if a == 8214 {
		c = d
		goto a
	}
	if a == 8211 {
		c = d
		goto a
	}
	if a&10235 == 8208 {
		c = d
		goto a
	}
	if uint32(a-8560) < 10 {
		c = d
		goto a
	}
	aa = a & 10238
	if aa == 8806 {
		c = d
		goto a
	}
	if a <= 8724 {
		goto H
	}
	ab = a - 8725
	if 14 < uint32(ab) {
		goto h
	}
	if int32(1)<<(uint(ab)%32)&17409 == 0 {
		goto h
	}
	c = d
	goto a
G:
	c = 41386
	goto a
H:
	if 4 <= uint32(a-8598) {
		goto g
	}
	c = d
	goto a
o:
	if a == 12539 {
		goto I
	}
	j = 0
	if 13055 < uint32(a) {
		c = j
		goto a
	}
	if a == 12963 {
		c = j
		goto a
	}
	if a == 12849 {
		c = j
		goto a
	}
	if a == 12306 {
		c = j
		goto a
	}
	if a&13310 == 12294 {
		c = j
		goto a
	}
	if uint32(a-12312) < 41 {
		c = j
		goto a
	}
	if uint32(a-12443) < 4 {
		c = j
		goto a
	}
	if uint32(a-12540) < 3 {
		c = j
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[53]))))
	c = bf
	goto a
I:
	c = 41380
	goto a
p:
	bg = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[54]))))
	c = bg
	goto a
q:
	c = 0
	goto a
r:
	c = 41447
	goto a
s:
	c = 41387
	goto a
t:
	c = a - 23392
	goto a
u:
	if a == 65507 {
		goto J
	}
	ad = 0
K:
	if a == 65509 {
		goto L
	}
	ae = ad
M:
	c = ae
	goto a
J:
	ad = 41982
	goto K
L:
	ae = 41892
	goto M
v:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	Fn3937(m, a, 2766, l2)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	B = g - 2
	x = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(B) <= uint32(x-y) {
		u = y
		v = x
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ag = 1
	ah = x - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(B) < uint32(ai) {
		goto N
	}
	aj = B
O:
	ak = aj + ah
	C = Fn9507(m, af, ag, ak, 17)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	if C == 0 {
		h = y
		i = x
		goto b
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = C
	al = 16
	am = C + al
	u = am + (y - bl) - al
	v = am + ak
	goto d
N:
	aj = ai
	goto O
w:
	if an != 0 {
		goto P
	}
	k = e
	p = f
Q:
	if o == 126 {
		goto R
	}
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(o)
	u = k + 1
	v = p
	goto d
P:
	D = g + 1
	if uint32(f-e) < uint32(D) {
		goto S
	}
	F = e
	aw = f
T:
	bo = 32126
	*(*uint16)(unsafe.Add(b, uint32(F))) = uint16(bo)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
	k = F + 2
	p = aw
	goto Q
S:
	ao = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ap = 1
	aq = f - ao - 16
	ar = int32(uint32(aq) >> (uint(ap) % 32))
	if uint32(D) < uint32(ar) {
		goto U
	}
	as = D
V:
	at = as + aq
	E = Fn9507(m, ao, ap, at, 17)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	if E == 0 {
		h = e
		i = f
		goto b
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = E
	au = 16
	av = E + au
	F = av + (e - bn) - au
	aw = av + at
	goto T
U:
	as = ar
	goto V
R:
	if uint32(p-k) < uint32(g) {
		goto W
	}
	H = k
	aF = p
X:
	br = 32382
	*(*uint16)(unsafe.Add(b, uint32(H))) = uint16(br)
	aY = H
	aZ = aF
	goto A
W:
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ay = 1
	az = p - ax - 16
	aA = int32(uint32(az) >> (uint(ay) % 32))
	if uint32(g) < uint32(aA) {
		goto Y
	}
	aB = g
Z:
	aC = aB + az
	G = Fn9507(m, ax, ay, aC, 17)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if G == 0 {
		h = k
		i = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = G
	aD = 16
	aE = G + aD
	H = aE + (k - bq) - aD
	aF = aE + aC
	goto X
Y:
	aB = aA
	goto Z
x:
	I = g + 2
	if uint32(aG) < uint32(I) {
		goto aa
	}
	K = e
	aP = f
ab:
	bu = 31614
	*(*uint16)(unsafe.Add(b, uint32(K))) = uint16(bu)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 1
	t = K + 2
	N = aP
	goto f
aa:
	aH = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	aI = 1
	aJ = f - aH - 16
	aK = int32(uint32(aJ) >> (uint(aI) % 32))
	if uint32(I) < uint32(aK) {
		goto ac
	}
	aL = I
ad:
	aM = aL + aJ
	J = Fn9507(m, aH, aI, aM, 17)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if J == 0 {
		h = e
		i = f
		goto b
	}
	bt = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = J
	aN = 16
	aO = J + aN
	K = aO + (e - bt) - aN
	aP = aO + aM
	goto ab
ac:
	aL = aK
	goto ad
y:
	aU = aT
	goto z
B:
	a2 = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	a3 = 1
	a4 = 2
	a5 = n - a2 - 16
	a6 = int32(uint32(a5) >> (uint(a3) % 32))
	if uint32(a6) <= uint32(a4) {
		goto ae
	}
	a7 = a6
af:
	a8 = a7 + a5
	O = Fn9507(m, a2, a3, a8, 17)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	if O == 0 {
		h = l
		i = n
		goto b
	}
	bB = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = O
	a9 = 16
	ba = O + a9
	P = ba + (l - bB) - a9
	bb = ba + a8
	goto C
ae:
	a7 = a4
	goto af
}
func Fn3922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, aA, aB, aC, aD, aE, aF, V, bL, bM, aG, aH, aI, aJ, v int32
	var G, e, g, f, c, b, bN, aK, aL, bO, aM, j, k, aN, bP, bQ int32
	var J, K, aO, aP, aQ, aR, aS, aT, W, bR, bS, aU, aV, aW, aX, X int32
	var Y, aY, Z, aZ, aa, ab, ac, bT, a0, ad, ae, a1, af, a2, ag, ah int32
	var ai, bU, a3, aj, ak, a4, al, a5, am, an, ao, bV, h, i, d, a6 int32
	var a7, a8, l, n, o, p, q, bW, L, H, B, N, O, P, ap, a9 int32
	var ba, bb, bc, bd, be, aq, bX, bY, bf, bg, Q, bh, bZ, b0, w, x int32
	var r, bi, ar, R, as, bj, bk, bl, bm, bn, bo, at, b1, b2, bp, bq int32
	var I, br, bs, bt, b3, b4, b5, au, S, C, av, bu, bv, bw, bx, by int32
	var bz, aw, b6, b7, bA, bB, D, bC, ax, ay, b8, b9, ca, cb, cc, T int32
	var U, bD, bE, bF, bG, bH, bI, az, cd, ce, bJ, bK, y, s, t, u int32
	var z, A int32
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(E-F) < uint32(l1) {
		goto n
	}
	if l1 == 0 {
		z = F
		A = E
		goto e
	}
	aI = F
	aJ = E
o:
	v = l0
	G = l1
	e = aI
	g = aJ
p:
	f = v + 4
	c = G - 1
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b) <= 1114111 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, b, 2939, l2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(T-U) {
		y = f
		s = c
		t = U
		u = T
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bE = 1
	bF = T - bD - 16
	bG = int32(uint32(bF) >> (uint(bE) % 32))
	if uint32(c) < uint32(bG) {
		goto r
	}
	bH = c
s:
	bI = bH + bF
	az = Fn9507(m, bD, bE, bI, 17)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto c
	}
	if az == 0 {
		z = U
		A = T
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = az
	bJ = 16
	bK = az + bJ
	y = f
	s = c
	t = bK + (U - ce) - bJ
	u = bI + bK
f:
	if s != 0 {
		v = y
		G = s
		e = t
		g = u
		goto p
	}
	z = t
	A = u
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	return
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aB = 1
	aC = E - aA - 16
	aD = int32(uint32(aC) >> (uint(aB) % 32))
	if uint32(l1) < uint32(aD) {
		goto t
	}
	aE = l1
u:
	aF = aE + aC
	V = Fn9507(m, aA, aB, aF, 17)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
	if V == 0 {
		z = F
		A = E
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = V
	aG = 16
	aH = V + aG
	aI = aH + (F - bM) - aG
	aJ = aF + aH
	goto o
t:
	aE = aD
	goto u
c:
	return
q:
	if b != 35 {
		goto v
	}
	aL = 35
	if c == 0 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bO != 8419 {
		N = f
		O = c
		P = aL
		goto h
	}
	l = v + 8
	n = G - 2
	o = -10248
	p = 22736006
	q = 10263
d:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	L = l
	H = n
	B = bW + (o + q)
x:
	if 127 < uint32(B) {
		goto y
	}
	N = L
	O = H
	P = B
h:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	y = N
	s = O
	t = e + 1
	u = g
	goto f
i:
	av = S + 4
	if uint32(g-e) < uint32(av) {
		goto z
	}
	D = e
	bC = g
A:
	ax = 63
	ay = 128
	b8 = C&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(b8)
	b9 = int32(uint32(C)>>6)&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(b9)
	ca = int32(uint32(C)>>12)&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(ca)
	cb = int32(uint32(C)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cb)
	y = au
	s = S
	t = D + 4
	u = bC
	goto f
k:
	as = ar + 3
	if uint32(g-e) < uint32(as) {
		goto B
	}
	I = e
	br = g
C:
	bs = 63
	bt = 128
	b3 = R&bs | bt
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(b3)
	b4 = int32(uint32(R)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(b4)
	b5 = int32(uint32(R)>>6)&bs | bt
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(b5)
	y = bi
	s = ar
	t = I + 3
	u = br
	goto f
g:
	if 65535 < uint32(r) {
		au = w
		S = x
		C = r
		goto i
	}
	bi = w
	ar = x
	R = r
	goto k
y:
	if 2047 < uint32(B) {
		w = L
		x = H
		r = B
		goto g
	}
	ap = H + 2
	if uint32(g-e) < uint32(ap) {
		goto D
	}
	Q = e
	bh = g
E:
	bZ = B&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Q)+1)) = uint8(bZ)
	b0 = int32(uint32(B)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(b0)
	y = L
	s = H
	t = Q + 2
	u = bh
	goto f
F:
	if uint32(d) < 10529 {
		w = h
		x = i
		r = b
		goto g
	}
	if uint32(d) < 10619 {
		goto G
	}
	if uint32(d) < 10624 {
		w = h
		x = i
		r = b
		goto g
	}
	if uint32(d) < 10701 {
		goto H
	}
	if uint32(d) < 10905 {
		w = h
		x = i
		r = b
		goto g
	}
	if uint32(d) < 10981 {
		goto I
	}
	if uint32(d-11062) < 4294967234 {
		w = h
		x = i
		r = b
		goto g
	}
	l = h
	n = i
	o = -11000
	p = 22736030
	q = d
	goto d
l:
	l = a6
	n = a7
	o = -10248
	p = 22736006
	q = a8
	goto d
m:
	aM = b - 127464
	if uint32(aM) <= 18 {
		goto J
	}
	aW = -10248
	aX = 22736006
	switch b - 169 {
	case 0:
		l = f
		n = c
		o = aW
		p = aX
		q = 10325
		goto d
	default:
	case 5:
		goto K
	}
	if uint32(b-8482) <= 4471 {
		goto L
	}
	if uint32(b-126980) <= 1724 {
		goto M
	}
	if 2488 < uint32(b-1041605) {
		L = f
		H = c
		B = b
		goto x
	}
	a3 = b - 983040
	aj = 14
	ak = 0
N:
	a4 = aj + ak
	al = int32(uint32(a4) >> 1)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4&-2)+uint32(_consts[55]))))
	if a3 < a5 {
		goto O
	}
	if uint32(a3) <= uint32(a5) {
		ao = al
		goto P
	}
	am = aj
	an = al + 1
Q:
	if an <= am {
		aj = am
		ak = an
		goto N
	}
	ao = -1
P:
	if ao < 0 {
		au = f
		S = c
		C = b
		goto i
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[56]))))
	h = f
	i = c
	d = bV
j:
	if d < 10153 {
		w = h
		x = i
		r = b
		goto g
	}
	if uint32(d) < 10243 {
		goto R
	}
	if uint32(d) < 10248 {
		w = h
		x = i
		r = b
		goto g
	}
	if 10338 <= uint32(d) {
		goto F
	}
	a6 = h
	a7 = i
	a8 = d
	goto l
v:
	if c == 0 {
		goto m
	}
	if 10 <= uint32(b-48) {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if bN != 8419 {
		N = f
		O = c
		P = b
		goto h
	}
	if b == 48 {
		goto S
	}
	aK = b + 10226
T:
	a6 = v + 8
	a7 = G - 2
	a8 = aK
	goto l
S:
	aK = 10284
	goto T
w:
	N = f
	O = 0
	P = aL
	goto h
J:
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 19 < uint32(j-127463) {
		goto a
	}
	switch aM {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	default:
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	case 15:
		goto ac
	case 18:
		goto ad
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, b, 2939, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(J-K) {
		y = f
		s = c
		t = K
		u = J
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aP = 1
	aQ = J - aO - 16
	aR = int32(uint32(aQ) >> (uint(aP) % 32))
	if uint32(c) < uint32(aR) {
		goto ae
	}
	aS = c
af:
	aT = aS + aQ
	W = Fn9507(m, aO, aP, aT, 17)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	if W == 0 {
		z = K
		A = J
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = W
	aU = 16
	aV = W + aU
	y = f
	s = c
	t = aV + (K - bS) - aU
	u = aT + aV
	goto f
b:
	aN = 2
	bP = *(*int32)(unsafe.Add(a, uint32(k<<(uint(aN)%32))+uint32(_consts[57])))
	h = v + 8
	i = G - aN
	d = bP
	goto j
ad:
	if j != 127480 {
		goto a
	}
	k = 9
	goto b
ac:
	if j != 127482 {
		goto a
	}
	k = 8
	goto b
ab:
	if j != 127479 {
		goto a
	}
	k = 7
	goto b
aa:
	if j != 127477 {
		goto a
	}
	k = 6
	goto b
Z:
	if j != 127481 {
		goto a
	}
	k = 5
	goto b
Y:
	if j != 127463 {
		goto a
	}
	k = 4
	goto b
X:
	if j != 127479 {
		goto a
	}
	k = 3
	goto b
W:
	if j != 127480 {
		goto a
	}
	k = 2
	goto b
V:
	if j != 127466 {
		goto a
	}
	k = 1
	goto b
U:
	if j != 127475 {
		goto a
	}
	k = 0
	goto b
ae:
	aS = aR
	goto af
K:
	l = f
	n = c
	o = aW
	p = aX
	q = 10326
	goto d
L:
	X = 69
	Y = 0
ag:
	aY = X + Y
	Z = int32(uint32(aY) >> 1)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY&-2)+uint32(_consts[58]))))
	if b < aZ {
		goto ah
	}
	if uint32(b) <= uint32(aZ) {
		ac = Z
		goto ai
	}
	aa = X
	ab = Z + 1
aj:
	if ab <= aa {
		X = aa
		Y = ab
		goto ag
	}
	ac = -1
ai:
	if ac < 0 {
		bi = f
		ar = c
		R = b
		goto k
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[59]))))
	h = f
	i = c
	d = bT
	goto j
ah:
	aa = Z - 1
	ab = Y
	goto aj
M:
	a0 = b - 65536
	ad = 386
	ae = 0
ak:
	a1 = ad + ae
	af = int32(uint32(a1) >> 1)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1&-2)+uint32(_consts[60]))))
	if a0 < a2 {
		goto al
	}
	if uint32(a0) <= uint32(a2) {
		ai = af
		goto am
	}
	ag = ad
	ah = af + 1
an:
	if ah <= ag {
		ad = ag
		ae = ah
		goto ak
	}
	ai = -1
am:
	if ai < 0 {
		au = f
		S = c
		C = b
		goto i
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[61]))))
	h = f
	i = c
	d = bU
	goto j
al:
	ag = af - 1
	ah = ae
	goto an
O:
	am = al - 1
	an = ak
	goto Q
R:
	l = h
	n = i
	o = -10153
	p = 22736000
	q = d
	goto d
G:
	l = h
	n = i
	o = -10529
	p = 22736012
	q = d
	goto d
H:
	l = h
	n = i
	o = -10624
	p = 22736018
	q = d
	goto d
I:
	l = h
	n = i
	o = -10905
	p = 22736024
	q = d
	goto d
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ba = 1
	bb = g - a9 - 16
	bc = int32(uint32(bb) >> (uint(ba) % 32))
	if uint32(ap) < uint32(bc) {
		goto ao
	}
	bd = ap
ap:
	be = bd + bb
	aq = Fn9507(m, a9, ba, be, 17)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	if aq == 0 {
		z = e
		A = g
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aq
	bf = 16
	bg = aq + bf
	Q = bg + (e - bY) - bf
	bh = bg + be
	goto E
ao:
	bd = bc
	goto ap
B:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bk = 1
	bl = g - bj - 16
	bm = int32(uint32(bl) >> (uint(bk) % 32))
	if uint32(as) < uint32(bm) {
		goto aq
	}
	bn = as
ar:
	bo = bn + bl
	at = Fn9507(m, bj, bk, bo, 17)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	if at == 0 {
		z = e
		A = g
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = at
	bp = 16
	bq = at + bp
	I = bq + (e - b2) - bp
	br = bq + bo
	goto C
aq:
	bn = bm
	goto ar
z:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bv = 1
	bw = g - bu - 16
	bx = int32(uint32(bw) >> (uint(bv) % 32))
	if uint32(av) < uint32(bx) {
		goto as
	}
	by = av
at:
	bz = by + bw
	aw = Fn9507(m, bu, bv, bz, 17)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto c
	}
	if aw == 0 {
		z = e
		A = g
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aw
	bA = 16
	bB = aw + bA
	D = bB + (e - b7) - bA
	bC = bB + bz
	goto A
as:
	by = bx
	goto at
r:
	bH = bG
	goto s
}
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, bw, b, bx, s, by, bz, aj, bA, bB, l, t, u, bC, ak, bD int32
	var bE, bF, al, am, bG, bH, an, bI, ao, v, w, n, x, ap, y, e int32
	var z, aq, bJ, ar, d, as, bK, bL, f, at, bM, bN, o, bO, au, av int32
	var A, B, aw, bP, ax, bQ, ay, C, az, D, bR, bS, bT, c, aA, aB int32
	var aC, E, F, aD, bU, aE, bV, aF, G, aG, H, bW, I, p, aH, J int32
	var K, aI, bX, aJ, bY, aK, L, aL, N, aM, aN, O, P, aO, bZ, aP int32
	var b0, aQ, Q, aR, R, b1, q, aS, aT, S, T, aU, b2, aV, b3, aW int32
	var U, aX, V, b4, aY, aZ, a0, W, X, a1, b5, a2, b6, a3, Y, a4 int32
	var Z, a5, b7, b8, a6, b9, ca, cb, cc, aa, ab, ac, ad, ae, cd, ce int32
	var cf, cg, ch, ci, cj, ck, af, a7, cl, cm, g, a8, a9, ba, cn, bb int32
	var ag, co, cp, bc, bd, cq, be, cr, bf, cs, ct, cu, cv, cw, bg, cx int32
	var cy, bh, cz, bi, cA, cB, r, bj, cC, cD, h, bk, bl, bm, cE, bn int32
	var ah, cF, cG, bo, cH, ai, cI, cJ, cK, cL, cM, cN, bp, cO, bq, cP int32
	var br, cQ, cR, cS, cT, bs, cU, cV, cW, cX, cY, cZ, i int32
	var j int64
	var c0, c1, bt, c2, c3, bu, c4, c5, bv float64
	k = 0
	bw = m.G0
	b = bw - 112
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 108
	s = -1
	by = Fn9565(m, bx, 8994915, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == -1 {
		i = s
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	switch bA - 4 {
	case 0, 1:
		t = 2
		goto i
	default:
	case 3:
		goto v
	}
j:
	ak = 0
	Fn8929(m, ak, 2, 8527340, ak)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	i = s
c:
	m.G0 = b + 112
	return i
a:
	return 0
d:
	x = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ap == x {
		goto w
	}
	e = 0
	z = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aq == e {
		aa = x
		ab = e
		ac = e
		ad = k
		ae = e
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ar = e
	d = bJ
	as = aq
x:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bK&4 != 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = bL
	at = d + 24
z:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch bM {
	case 0:
		goto b
	default:
		o = d
	case 10:
		goto A
	}
B:
	if f == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bO != 5 {
		goto f
	}
	au = f + 16
	av = 9024139
	if au == av {
		goto C
	}
	A = au
	B = av
	aw = 5
D:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[62]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[62]))))
	if ax == ay {
		goto E
	}
	D = ax - ay
k:
	if D != 0 {
		goto f
	}
	bR = Fn5393(m, o, b - -64)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != -1 {
		goto b
	}
	i = -1
	goto c
F:
	ao = 1
	v = ao
	w = l + 2
	n = ao
	goto d
g:
	an = 0
	Fn8929(m, an, 2, 8649347, an)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = s
	goto c
G:
	am = 2
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	if bH != am {
		goto g
	}
	v = am
	w = t + 3
	n = 0
	goto d
H:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if bF == 0 {
		goto g
	}
	al = 2
	v = al
	w = t + al
	n = 0
	goto d
I:
	if uint32(l) < 6 {
		goto j
	}
	if l&1 == 0 {
		goto F
	}
	goto j
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch bC - 6 {
	case 0:
		goto H
	case 1:
		goto G
	default:
		goto g
	}
v:
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	l = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	if l != 2 {
		goto I
	}
	t = 3
	goto i
e:
	Fn5445(m, b+48, v+w+ad+ab+ae+ac+aa, 9094434, 9)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5485(m, b+48, ce, cf, l1, l4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if n == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(be)+8)))
	if cr != 7 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	Fn5446(m, b+48, 9074021, 9)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	Fn5481(m, b+48, int32(uint32(ct)>>1))
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	r = bf
K:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bj == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	h = cD
	bk = bj
L:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	switch bl {
	case 0:
		goto M
	default:
		bn = bl
		ah = h
	case 10:
		goto N
	}
O:
	if bn&255 == 5 {
		goto P
	}
	c3 = Fn11654(m, ah)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bu = c3
Q:
	Fn5480(m, b+48, bu)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
M:
	bo = bk - 1
	if bo != 0 {
		h = h + (cC<<1&8 ^ 24)
		bk = bo
		goto L
	}
l:
	if n == 0 {
		goto R
	}
S:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		goto T
	}
U:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bq != 0 {
		goto V
	}
W:
	br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if br != 0 {
		goto X
	}
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch cR - 1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bs == 0 {
		goto n
	}
	Fn5446(m, b+48, 9024139, 5)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn5481(m, b+48, bs)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if cW&1 == 0 {
		goto n
	}
	Fn5446(m, b+48, 9010097, 3)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
n:
	if 0 < bp+bq+br {
		goto ab
	}
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cZ
	i = 0
	goto c
w:
	y = 0
	aa = x
	ab = y
	ac = y
	ad = k
	ae = y
	goto e
ad:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b8 != 0 {
		goto ae
	}
	a6 = 0
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = a6
	ab = ca
	ac = base.B2i32(b9 != 0)
	ad = cb
	ae = cc
	goto e
y:
	f = ar
	at = d + 16
	goto z
b:
	a5 = as - 1
	if a5 != 0 {
		ar = f
		d = at
		as = a5
		goto x
	}
	goto ad
A:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	o = bN + 8
	goto B
f:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bT != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aA == 9 {
		goto ag
	}
	I = aA
ah:
	if I != 8 {
		q = I
		goto o
	}
	p = c + 16
	aH = 9021109
	if p == aH {
		goto ai
	}
	J = p
	K = aH
	aI = 8
aj:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[62]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[62]))))
	if aJ == aK {
		goto ak
	}
	N = aJ - aK
p:
	if N == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 8 {
		q = aM
		goto o
	}
	aN = 9092669
	if p == aN {
		goto am
	}
	O = p
	P = aN
	aO = 8
an:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[62]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[62]))))
	if aP == aQ {
		goto ao
	}
	R = aP - aQ
q:
	if R == 0 {
		goto ap
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = b1
o:
	if q == 3 {
		goto aq
	}
	aY = q
ar:
	if aY != 4 {
		goto b
	}
	aZ = c + 16
	a0 = 9127435
	if aZ == a0 {
		goto as
	}
	W = aZ
	X = a0
	a1 = 4
at:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[62]))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[62]))))
	if a2 == a3 {
		goto au
	}
	Z = a2 - a3
r:
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2
	goto b
C:
	D = 0
	goto k
av:
	D = 0
	goto k
E:
	C = 1
	az = aw - C
	if az != 0 {
		A = A + C
		B = B + C
		aw = az
		goto D
	}
	goto av
ag:
	aB = c + 16
	aC = 9119996
	if aB == aC {
		goto aw
	}
	E = aB
	F = aC
	aD = 9
ax:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[62]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[62]))))
	if aE == aF {
		goto ay
	}
	H = aE - aF
s:
	if H == 0 {
		goto az
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = bW
	goto ah
aw:
	H = 0
	goto s
aA:
	H = 0
	goto s
ay:
	G = 1
	aG = aD - G
	if aG != 0 {
		E = E + G
		F = F + G
		aD = aG
		goto ax
	}
	goto aA
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto b
ai:
	N = 0
	goto p
aB:
	N = 0
	goto p
ak:
	L = 1
	aL = aI - L
	if aL != 0 {
		J = J + L
		K = K + L
		aI = aL
		goto aj
	}
	goto aB
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	goto b
am:
	R = 0
	goto q
aC:
	R = 0
	goto q
ao:
	Q = 1
	aR = aO - Q
	if aR != 0 {
		O = O + Q
		P = P + Q
		aO = aR
		goto an
	}
	goto aC
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	goto b
aq:
	aS = c + 16
	aT = 9127513
	if aS == aT {
		goto aE
	}
	S = aS
	T = aT
	aU = 3
aF:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[62]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[62]))))
	if aV == aW {
		goto aG
	}
	V = aV - aW
t:
	if V == 0 {
		goto aD
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = b4
	goto ar
aE:
	V = 0
	goto t
aH:
	V = 0
	goto t
aG:
	U = 1
	aX = aU - U
	if aX != 0 {
		S = S + U
		T = T + U
		aU = aX
		goto aF
	}
	goto aH
as:
	Z = 0
	goto r
aI:
	Z = 0
	goto r
au:
	Y = 1
	a4 = a1 - Y
	if a4 != 0 {
		W = W + Y
		X = X + Y
		a1 = a4
		goto at
	}
	goto aI
ae:
	a6 = b7 | 2
	goto af
h:
	Fn5446(m, b+48, 9038686, 8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if cI == 5 {
		goto aJ
	}
	c5 = Fn11654(m, ai)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bv = c5
aK:
	Fn5480(m, b+48, bv)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto l
u:
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fn5446(m, b+48, 9014263, 5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	r = cA
	goto K
aL:
	Fn5446(m, b+48, 9062769, 10)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn5446(m, b+48, bg+16, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if cz != 7 {
		goto h
	}
	bi = bh
	goto u
J:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+8)))
	if ci != 7 {
		goto aL
	}
	Fn5446(m, b+48, 9031176, 10)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = *(*int32)(unsafe.Add(a, uint32(ck)))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if a7 != 0 {
		goto aM
	}
aN:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+8)))
	if cq == 7 {
		bi = bd
		goto u
	}
	goto h
aM:
	cl = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+16))
	g = cm
	a8 = a7
aO:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	switch a9 {
	case 0:
		goto aP
	default:
		bb = a9
		ag = g
	case 10:
		goto aQ
	}
aR:
	if bb&255 == 5 {
		goto aS
	}
	c1 = Fn11654(m, ag)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bt = c1
aT:
	Fn5480(m, b+48, bt)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
aP:
	bc = a8 - 1
	if bc != 0 {
		g = g + (cl<<1&8 ^ 24)
		a8 = bc
		goto aO
	}
	goto aN
aQ:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	bb = cn
	ag = ba + 8
	goto aR
aS:
	c0 = *(*float64)(unsafe.Add(a, uint32(ag)))
	bt = c0
	goto aT
N:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	bn = cE
	ah = bm + 8
	goto O
P:
	c2 = *(*float64)(unsafe.Add(a, uint32(ah)))
	bu = c2
	goto Q
aJ:
	c4 = *(*float64)(unsafe.Add(a, uint32(ai)))
	bv = c4
	goto aK
R:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn5446(m, b+48, cL, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto S
T:
	Fn5446(m, b+48, 9119996, 9)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto U
V:
	Fn5446(m, b+48, 9021109, 8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto W
X:
	Fn5446(m, b+48, 9092669, 8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto Y
aa:
	Fn5446(m, b+48, 9127435, 4)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto m
Z:
	Fn5446(m, b+48, 9127513, 3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto ac
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, bn, b, bo, Z, bp, c, d, bq, br, bs, bt, l, bu, bv, aa int32
	var G, bw, y, n, bx, by, ab, ac, ad, bz, H, bA, bB, bC, ae, bD int32
	var bE, bF, af, bG, g, bH, ag, bI, z, ah, ai, A, B, aj, ak, bJ int32
	var al, am, an, ao, ap, aq, ar, e, f, as, at, bK, au, av, bL, aw int32
	var ax, bM, ay, az, bN, aA, aB, C, bO, bP, bQ, bR, aC, bS, I, o int32
	var aD, p, aE, bT, aF, bU, aG, aH, bV, J, bW, bX, bY, aI, j, aJ int32
	var aK, aL, bZ, h, q, aM, aN, K, b0, L, b1, b2, N, b3, aO, b4 int32
	var b5, r, s, aP, b6, aQ, b7, aR, aS, b8, aT, b9, ca, aU, cb, aV int32
	var cc, aW, aX, aY, t, cd, aZ, a0, a1, a2, u, k, ce, cf, cg, O int32
	var P, Q, a3, ch, D, v, ci, cj, a4, a5, a6, ck, R, cl, cm, cn int32
	var co, S, a7, a8, cp, a9, cq, ba, E, cr, bb, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, bc, cF, bd, cG, cH, T, cI, be int32
	var cJ, bf, bg, bh, cK, cL, w, cM, U, F, bi, cN, V, bj, cO, bk int32
	var cP, cQ, W, X, Y, cR, cS, cT, cU, bl, cV, cW, cX, bm, cY, cZ int32
	var i int32
	var c0, c1, c2, c3, c4 int64
	_, _, _, _, _ = bB, bX, cn, cv, cB
	x = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bo == 8 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = b
b:
	m.G0 = i + 80
	return
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq != 0 {
		goto r
	}
	g = Fn9498(m, d, 16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[37]))
	bI = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if uint32(bI) < uint32(d) {
		C = -1
		goto d
	}
	z = 0
	if d == z {
		C = z
		goto d
	}
	ah = ag + 48
	ai = d & 3
	if ai == 0 {
		goto s
	}
	A = g
	B = ah
	aj = ai
t:
	c0 = *(*int64)(unsafe.Add(a, uint32(B)))
	ak = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(B+ak)))
	*(*int32)(unsafe.Add(a, uint32(A+ak))) = bJ
	*(*int64)(unsafe.Add(a, uint32(A))) = c0
	al = 16
	am = B + al
	an = A + al
	ao = aj - 1
	if ao != 0 {
		A = an
		B = am
		aj = ao
		goto t
	}
	ap = an
	aq = am
	ar = d & -4
u:
	if uint32(d) < 4 {
		C = z
		goto d
	}
	e = ap
	f = aq
	as = ar
v:
	c1 = *(*int64)(unsafe.Add(a, uint32(f)))
	at = 8
	bK = *(*int32)(unsafe.Add(a, uint32(f+at)))
	*(*int32)(unsafe.Add(a, uint32(e+at))) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = c1
	au = 16
	c2 = *(*int64)(unsafe.Add(a, uint32(f+au)))
	av = 24
	bL = *(*int32)(unsafe.Add(a, uint32(f+av)))
	*(*int32)(unsafe.Add(a, uint32(e+av))) = bL
	*(*int64)(unsafe.Add(a, uint32(e+au))) = c2
	aw = 32
	c3 = *(*int64)(unsafe.Add(a, uint32(f+aw)))
	ax = 40
	bM = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	*(*int32)(unsafe.Add(a, uint32(e+ax))) = bM
	*(*int64)(unsafe.Add(a, uint32(e+aw))) = c3
	ay = 48
	c4 = *(*int64)(unsafe.Add(a, uint32(f+ay)))
	az = 56
	bN = *(*int32)(unsafe.Add(a, uint32(f+az)))
	*(*int32)(unsafe.Add(a, uint32(e+az))) = bN
	*(*int64)(unsafe.Add(a, uint32(e+ay))) = c4
	aA = -64
	aB = as - 4
	if aB != 0 {
		e = e - aA
		f = f - aA
		as = aB
		goto v
	}
	C = z
d:
	if C == -1 {
		goto w
	}
	if d == 1 {
		goto x
	}
	aC = Fn11261(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if d <= 0 {
		j = aC
		goto y
	}
	I = aC
z:
	o = g
	aD = d
A:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = o + 8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bT != 10 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	if aH&65280 == 0 {
		goto f
	}
	J = aG
C:
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bW + 1
f:
	bX = Fn11308(m, I, b+48)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aI = aD - 1
	if aI != 0 {
		o = o + 16
		aD = aI
		goto A
	}
	j = I
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aJ == 0 {
		goto D
	}
	h = j
	q = aJ
	aM = x
	aN = 3
E:
	K = Fn9498(m, q, 4)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	L = Fn9498(m, q, 4)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	N = Fn9498(m, b2, 4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aO != 0 {
		goto F
	}
G:
	t = Fn9464(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aZ = t + 16
	if l3 != 0 {
		goto H
	}
I:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+aZ))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 < a1 {
		goto J
	}
	V = x
K:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = cO - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bk != 0 {
		W = V
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11804(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	W = V
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	X = b
	Y = 4
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	Fn9443(m, K)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn9443(m, L)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn9443(m, N)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aM|base.B2i32(aN&255 == 0) != 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = cU - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	Fn11804(m, h)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
i:
	Fn9443(m, g)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	i = X
	goto b
o:
	Z = l0 + 16
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	c = *(*int32)(unsafe.Add(a, uint32(bp-8)))
	if c != 0 {
		goto q
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	br = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	bs = Fn9566(m, d, Z, 9227700, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		goto L
	}
	l = Fn11261(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < bv {
		goto M
	}
N:
	Fn5595(m, l0, l1, c, l2, l3, b - -64, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	af = bF - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		i = b
		goto b
	}
	Fn11804(m, l)
	a = m.M
	bG = m.ExcPending
	if bG == 0 {
		i = b
		goto b
	}
a:
	return
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = b
	goto b
M:
	aa = x
	G = 8
O:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = bw + G
	n = *(*int32)(unsafe.Add(a, uint32(y-8)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bx != 10 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	if ad&65280 == 0 {
		goto j
	}
	H = ac
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bA + 1
j:
	bB = Fn11308(m, l, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ae = aa + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ae < bD {
		aa = ae
		G = G + 16
		goto O
	}
	goto N
P:
	by = *(*int32)(unsafe.Add(a, uint32(y-4)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	if ab&65280 != 0 {
		H = n
		goto Q
	}
	goto j
s:
	ap = g
	aq = ah
	ar = d
	goto u
w:
	Fn9443(m, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = b
	goto b
e:
	Fn9443(m, g)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = b
	goto b
D:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = cX - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto e
	}
	Fn11804(m, j)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
R:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL == 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = aK
	q = aL
	aM = 1
	aN = int32(uint32(bZ) >> 8)
	goto E
x:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bP == 7 {
		goto R
	}
	bQ = Fn11261(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	I = bQ
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	bU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	if aF&65280 != 0 {
		J = p
		goto C
	}
	goto f
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = b5
	s = 0
	aP = aO
S:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	switch b6 {
	case 0:
		aX = s
		goto k
	default:
	case 6:
		goto T
	}
	aQ = 0
	Fn8929(m, aQ, 1, 9221415, aQ)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	X = b
	Y = 2
	goto h
k:
	aY = aP - 1
	if aY != 0 {
		r = r + (b4<<1&8 ^ 24)
		s = aX
		aP = aY
		goto S
	}
	goto G
T:
	aR = 2
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = L + s<<(uint(aR)%32)
	b9 = Fn5631(m, c, aS+16, b8, aT)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		X = b
		Y = aR
		goto h
	}
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(K+s<<(uint(aU)%32)))) = r
	cb = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = N + cb<<(uint(aU)%32)
	cc = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cc + aW
	aX = s + aW
	goto k
H:
	base.MemoryCopy(m, aZ, l2, l3)
	goto I
J:
	a2 = a1
	u = 0
	k = x
U:
	ce = *(*int32)(unsafe.Add(a, uint32(N+u<<2)))
	if ce != 0 {
		goto V
	}
	U = a2
	F = k
W:
	bi = u + 1
	if bi < U {
		a2 = U
		u = bi
		k = F
		goto U
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if cN == 0 {
		W = F
		goto g
	}
	V = F
	goto K
V:
	cf = Fn11261(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	if 0 < q {
		goto X
	}
Y:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if cp == 0 {
		w = k
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cq - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		w = k
		goto c
	}
	bg = k
	bh = b + 24
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	Fn11804(m, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	w = bg
c:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cM
	F = w
	goto W
aa:
	E = u << 4
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = E + cr
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cs == 1 {
		goto ab
	}
	cB = Fn10036(m, bb, b - -64, b+48, 1, b+24)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
l:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if cE == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cF - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11804(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
m:
	T = cD + k
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if cI == 0 {
		w = T
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cJ = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		w = T
		goto c
	}
	bg = T
	bh = b + 48
	goto Z
X:
	O = 0
	P = L
	Q = K
	a3 = q
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if u == ch {
		goto ad
	}
	S = O
ae:
	a7 = 4
	a8 = a3 - 1
	if a8 != 0 {
		O = S
		P = P + a7
		Q = Q + a7
		a3 = a8
		goto ac
	}
	if S != 0 {
		goto aa
	}
	goto Y
ad:
	D = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = *(*int32)(unsafe.Add(a, uint32(D)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ci != 10 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	ck = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	if a6&65280 == 0 {
		goto n
	}
	R = a5
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cl + 1
n:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cn = Fn11308(m, cm, b+48)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	S = O + 1
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	cj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	if a4&65280 != 0 {
		R = v
		goto ag
	}
	goto n
ab:
	Fn5633(m, bb, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cv = Fn10036(m, cu+E, b - -64, b+48, 1, b+24)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn5634(m, 9078381, b+24, cx+E)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn5636(m, cz+E, b+48, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a6, b, a7, a8, a9, I, f, ag, ba, bb, ah, bc, ai, j, aj, bd int32
	var be, J, K, bf, ak, L, al, t, u, bg, am, bh, bi, an, N, ao int32
	var O, v, w, bj, bk, h, bl, bm, bn, P, p, bo, bp, bq, Q, ap int32
	var br, bs, aq, ar, bt, x, bu, bv, as, bw, at, bx, by, au, bz, k int32
	var av, bA, bB, R, S, bC, aw, T, ax, y, z, bD, ay, bE, bF, az int32
	var U, aA, V, W, i, bG, bH, bI, X, q, bJ, aB, bK, bL, Y, aC int32
	var bM, bN, aD, aE, A, bO, bP, aF, Z, aG, B, aH, C, r, bQ, o int32
	var e, bR, aI, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, aJ, b2 int32
	var b3, b4, aK, b5, aL, D, c, b6, aM, b7, aa, ab, aN, aO, aP, E int32
	var aQ, F, aR, aS, ac, b8, b9, aT, l, aU, ca, cb, cc, cd, ce, cf int32
	var cg, aV, G, ch, ci, d, cj, aW, ck, cl, cm, cn, ad, s, co, cp int32
	var cq, ae, aX, cr, cs, aY, aZ, ct, H, cu, cv, a0, cw, cx, a1, cy int32
	var a2, af, cz, cA, a3, n, a4, a5, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ int32
	_, _, _, _, _, _, _, _, _ = bd, bm, bA, bH, bY, ce, cm, cD, cI
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 76
	a8 = Fn9565(m, a7, 9053415, b - -64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == -1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if f == 0 {
		goto p
	}
	ai = f + 88
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aj == 0 {
		goto q
	}
	J = aj
r:
	K = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K+(bf|J)<<2)))
	if ak == -1 {
		goto s
	}
	L = ak + K
	al = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if al == j {
		O = L
		goto g
	}
	t = L
	u = al
t:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bg != J {
		goto c
	}
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if am != bh {
		goto c
	}
	bi = Fn28009(m, u+16, j+16, am)
	a = m.M
	if bi == 0 {
		O = t
		goto g
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if an == -1 {
		goto u
	}
	N = an + K
	ao = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ao != j {
		t = N
		u = ao
		goto t
	}
	O = N
g:
	v = O
h:
	if v == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bj&4 != 0 {
		goto v
	}
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bl = *(*int32)(unsafe.Add(a, _consts[64]))
	bm = Fn9574(m, l1, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn9464(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bp&64 == 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	Q = 6
	*(*int32)(unsafe.Add(a, uint32(P-8))) = Q
	*(*int32)(unsafe.Add(a, uint32(P-12))) = f
	*(*int32)(unsafe.Add(a, uint32(P-16))) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = h
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if br&64 != 0 {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
	aq = 262
A:
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+20))
	x = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+48)) = x
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bu&64 != 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bv + 1
	as = 262
C:
	*(*int32)(unsafe.Add(a, uint32(ar)+56)) = as
b:
	m.G0 = b + 80
	return
a:
	return
p:
	ag = *(*int32)(unsafe.Add(a, _consts[65]))
	if ag != 0 {
		goto D
	}
E:
	ah = 0
	Fn11878(m, ah, 8491231, ah)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
D:
	ba = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bb = *(*int32)(unsafe.Add(a, _consts[66]))
	if ba == bb {
		goto b
	}
	goto E
i:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(I-24))))
	if bw == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(I-32)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)+20))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	au = m.T0[by].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if av == 0 {
		goto F
	}
	R = av
G:
	S = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(S+(bC|R)<<2)))
	if aw == -1 {
		goto H
	}
	T = aw + S
	ax = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if ax == k {
		V = T
		goto k
	}
	y = T
	z = ax
I:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bD != R {
		goto d
	}
	if z == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ay != bE {
		goto d
	}
	bF = Fn28009(m, z+16, k+16, ay)
	a = m.M
	if bF == 0 {
		V = y
		goto k
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if az == -1 {
		goto J
	}
	U = az + S
	aA = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aA != k {
		y = U
		z = aA
		goto I
	}
	V = U
k:
	W = V
l:
	if W == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = *(*int32)(unsafe.Add(a, _consts[64]))
	bH = Fn9574(m, l1, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = Fn9464(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bK&64 == aB {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	Y = 6
	*(*int32)(unsafe.Add(a, uint32(X-8))) = Y
	*(*int32)(unsafe.Add(a, uint32(X-12))) = f
	*(*int32)(unsafe.Add(a, uint32(X-16))) = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = i
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bM&64 != 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
	aD = 262
N:
	*(*int32)(unsafe.Add(a, uint32(aC)+40)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+48)) = A
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if bO&64 != 0 {
		goto O
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bP + 1
	aF = 262
P:
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = aF
	goto b
q:
	bd = Fn11774(m, j)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = be
	goto r
s:
	v = 0
	goto h
u:
	v = 0
	goto h
v:
	bk = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bk != f {
		goto i
	}
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + 1
	goto y
z:
	aq = Q
	goto A
B:
	as = Q
	goto C
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if uint32(aG) < 2 {
		goto e
	}
	B = Z + 16
	aH = B + aG
	C = B
Q:
	if uint32(aH-2) < uint32(C) {
		goto e
	}
	r = Fn28008(m, C, 58, aH-1-C)
	a = m.M
	if r == 0 {
		goto e
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bQ != 58 {
		C = r + 1
		goto Q
	}
	o = r - B
	e = Fn9490(m, o&-8+24)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aI = e + 16
	if o != 0 {
		goto R
	}
S:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aI))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	g = Fn10044(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if g == 0 {
		goto T
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b3&64 != 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto m
	}
	Fn9443(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
m:
	aL = 2
	D = r + aL
	c = bU - o - aL
	if g == f {
		goto n
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if b6&1 != 0 {
		goto U
	}
	aP = f
V:
	E = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = base.B2i32(E == g)
	if E == g {
		F = aQ
		goto f
	}
	if E != 0 {
		aP = E
		goto V
	}
	F = aQ
f:
	aR = F
W:
	if aR != 0 {
		goto n
	}
	aS = c & -8
	ac = aS + 24
	if 32769 <= uint32(ac) {
		goto X
	}
	aT = b - (aS+39)&-16
	m.G0 = aT
	l = aT
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aU = l + 16
	if c != 0 {
		goto Z
	}
aa:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aU))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	cd = *(*int32)(unsafe.Add(a, _consts[66]))
	ce = Fn10008(m, cd, -1, 9036198, b+48)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if uint32(ac) < 32769 {
		goto b
	}
	Fn9443(m, l)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
F:
	bA = Fn11774(m, k)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = bB
	goto G
H:
	W = 0
	goto l
J:
	W = 0
	goto l
K:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bL + 1
	goto L
M:
	aD = Y
	goto N
O:
	aF = Y
	goto P
e:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	cH = *(*int32)(unsafe.Add(a, _consts[66]))
	cI = Fn10008(m, cH, 0, 8440476, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
R:
	base.MemoryCopy(m, aI, B, o)
	goto S
T:
	bW = *(*int32)(unsafe.Add(a, _consts[65]))
	if bW == 0 {
		goto ab
	}
ac:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b0&64 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	bX = *(*int32)(unsafe.Add(a, _consts[66]))
	bY = Fn10008(m, bX, -1, 8440695, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ac
n:
	aV = Fn11258(m, g+88, D, c)
	a = m.M
	if aV == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ch&4 != 0 {
		goto ad
	}
ae:
	d = Fn9490(m, c&-8+24)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aW = d + 16
	if c != 0 {
		goto af
	}
ag:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aW))) = uint8(ck)
	cl = *(*int32)(unsafe.Add(a, _consts[64]))
	cm = Fn9574(m, l1, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Fn9464(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cp&64 == 0 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	ae = 6
	*(*int32)(unsafe.Add(a, uint32(ad-8))) = ae
	*(*int32)(unsafe.Add(a, uint32(ad-12))) = g
	*(*int32)(unsafe.Add(a, uint32(ad-16))) = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aX)+32)) = d
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cr&64 != 0 {
		goto aj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cs + 1
	aY = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+20))
	H = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+48)) = H
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if cu&64 != 0 {
		goto al
	}
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cv + 1
	a0 = 262
am:
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = a0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cw&64 != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = cx - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
U:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if aM == 0 {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aa = b7
	ab = aM - 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	aO = base.B2i32(aN == g)
	if aN == g {
		F = aO
		goto f
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab - 1
		goto ao
	}
	F = aO
	goto f
an:
	aR = 0
	goto W
X:
	b8 = Fn9490(m, ac)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	l = b8
	goto Y
Z:
	base.MemoryCopy(m, aU, D, c)
	goto aa
o:
	a2 = c & -8
	af = a2 + 24
	if 32769 <= uint32(af) {
		goto ap
	}
	a3 = b - (a2+39)&-16
	m.G0 = a3
	n = a3
aq:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	a4 = n + 16
	if c != 0 {
		goto ar
	}
as:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+a4))) = uint8(a5)
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	cC = *(*int32)(unsafe.Add(a, _consts[66]))
	cD = Fn10008(m, cC, a5, 8440476, b+32)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if uint32(af) < 32769 {
		goto b
	}
	Fn9443(m, n)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ci != g {
		goto o
	}
	goto ae
af:
	base.MemoryCopy(m, aW, D, c)
	goto ag
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
	goto ai
aj:
	aY = ae
	goto ak
al:
	a0 = ae
	goto am
ap:
	cz = Fn9490(m, af)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	n = cz
	goto aq
ar:
	base.MemoryCopy(m, a4, D, c)
	goto as
}
func Fn7392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, a9, b, s, ac, ba, E, bb, ad, ae, bc, af, F, ag, bd, be int32
	var ah, O, bf, bg, ai, bh, bi, bj, P, G, aj, ak, al, am, an, bk int32
	var t, u, v, w, bl, x, i, ao, ap, bm, bn, H, bo, y, bp, bq int32
	var br, Q, aq, bs, bt, I, bu, z, bv, bw, bx, J, ar, R, S, T int32
	var as, by, bz, k, l, o, bA, bB, at, bC, au, av, aw, ax, A, K int32
	var bD, bE, ay, bF, az, bG, aA, bH, aB, bI, aC, bJ, bK, U, bL, aD int32
	var bM, aE, bN, aF, bO, aG, bP, bQ, B, C, e, c, aH, bR, V, bS int32
	var bT, bU, aI, aJ, aK, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, p, aY, n, L, aZ, a0, N, a1, a2, a3, a4, bV, bW int32
	var bX, D, a5, W, q, bY, bZ, b0, b1, b2, g, a6, X, r, b3, b4 int32
	var b5, b6, b7, j, a7, Y, Z, b8, b9, ca, cb, cc, d, aa, ab, a8 int32
	_, _, _ = b1, b6, cb
	h = 0
	a9 = m.G0
	b = a9 - 65568
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 268435456
	base.MemoryFill(m, b+28, h, int32(65536))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-6) <= 4294967290 {
		goto v
	}
	E = l0 + 48
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bb != 6 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af != 0 {
		F = af
		goto l
	}
	ah = 0
x:
	if s == 1 {
		goto y
	}
	O = l0 - -64
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bf == 4 {
		goto z
	}
	ai = 2
	bh = Fn9553(m, O, b+65564, ai)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto m
	}
	t = 9
	u = O
	v = 0
	w = ai
g:
	Fn9530(m, t, w, 0, v, u)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
d:
	m.G0 = b + 65568
	return
h:
	bA = Fn11261(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	if k != 0 {
		goto A
	}
	at = 13
B:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if bC == 268435456 {
		goto C
	}
	au = 0
D:
	if l != 0 {
		goto E
	}
	av = au
F:
	aw = 0
	ax = b + 40
	A = 1
	K = av
G:
	switch K + 1 {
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
	case 8:
		goto P
	case 9:
		goto Q
	case 10:
		goto R
	case 11:
		goto S
	case 12:
		goto T
	case 13:
		goto U
	case 14:
		aa = 0
		ab = K
		goto k
	default:
		e = 255
		c = K
	}
c:
	aH = Fn12080(m, ah+16, e, b+28)
	a = m.M
	if aH < 0 {
		goto V
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = 65535
	aK = aI & aJ
	aL = 8
	aM = (aK<<(uint(aL)%32) | int32(uint32(aK)>>(uint(aL)%32))) & aJ
	aN = int32(uint32(aI) >> 16)
	aO = 8
	aP = (aN<<(uint(aO)%32) | int32(uint32(aN)>>(uint(aO)%32))) & 65535
	f = b + 28 + aH
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = 65535
	aS = aQ & aR
	aT = 8
	aU = (aS<<(uint(aT)%32) | int32(uint32(aS)>>(uint(aT)%32))) & aR
	aV = int32(uint32(aQ) >> 16)
	aW = 8
	aX = (aV<<(uint(aW)%32) | int32(uint32(aV)>>(uint(aW)%32))) & 65535
	if aM == 0 {
		D = ax
		goto n
	}
	p = ax
	aY = aM + 1
W:
	if uint32(f) <= uint32(p) {
		goto o
	}
	n = p
X:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if L == 0 {
		goto Y
	}
	if 192 <= uint32(L) {
		goto Z
	}
	if f-n <= L {
		goto o
	}
	a0 = n + L + 1
	if uint32(a0) < uint32(f) {
		n = a0
		goto X
	}
o:
	N = -1
p:
	if 0 <= N {
		goto aa
	}
	a4 = 0
	Fn8929(m, a4, 2, 8898681, a4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
ab:
	if 4294901760 < uint32(ar-65536) {
		k = J
		l = 1
		o = Q
		goto h
	}
	Fn9538(m, 2, 8780685, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
q:
	as = 0
	if R == 268435456 {
		k = S
		l = as
		o = T
		goto h
	}
	if R&-251721780 == 0 {
		k = S
		l = as
		o = T
		goto h
	}
	Fn9538(m, 2, 8470267, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
e:
	ao = l0 + 80
	ap = Fn11261(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bn == 10 {
		goto ac
	}
	y = ao
ad:
	Fn11806(m, y)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	Q = y
ae:
	if i == 0 {
		goto af
	}
	aq = Fn11261(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bt == 10 {
		goto ag
	}
	z = i
ah:
	Fn11806(m, z)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	J = z
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if x != 0 {
		goto ab
	}
	R = ar
	S = J
	T = Q
	goto q
ai:
	x = base.B2i32(an != 0)
	i = G
	goto e
v:
	ac = 1
	Fn9529(m, ac, 5)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		t = ac
		u = h
		v = h
		w = h
		goto g
	}
a:
	return
l:
	ag = 16
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	be = Fn28022(m, F+ag)
	a = m.M
	if bd == be {
		ah = F
		goto x
	}
	t = 9
	u = E
	v = ag
	w = 1
	goto g
w:
	ad = 1
	ae = Fn9547(m, E, ad)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ae != 0 {
		F = ae
		goto l
	}
	t = 9
	u = E
	v = 16
	w = ad
	goto g
y:
	k = h
	l = 0
	o = h
	goto h
m:
	if uint32(s) <= 2 {
		goto aj
	}
	P = 0
	if s == 3 {
		x = P
		i = h
		goto e
	}
	G = l0 + 96
	if s != 5 {
		x = P
		i = G
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aj == 3 {
		goto ak
	}
	ak = 2
	if aj == ak {
		x = P
		i = G
		goto e
	}
	al = 5
	am = l0 + 112
	an = Fn9550(m, am, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if an != 2 {
		goto ai
	}
	t = 9
	u = am
	v = ak
	w = al
	goto g
z:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = bg
	goto m
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	R = bj
	S = h
	T = h
	goto q
ak:
	x = 1
	i = G
	goto e
al:
	bq = Fn9646(m, H, ap)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto d
	}
	Q = H + 8
	goto ae
ac:
	H = *(*int32)(unsafe.Add(a, uint32(ao)))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bo != 0 {
		goto al
	}
	y = H + 8
	goto ad
af:
	J = 0
	goto r
am:
	bw = Fn9646(m, I, aq)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == -1 {
		goto d
	}
	J = I + 8
	goto r
ag:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if bu != 0 {
		goto am
	}
	z = I + 8
	goto ah
A:
	at = 15
	goto B
C:
	au = 14
	goto D
E:
	av = -1
	goto F
k:
	a8 = ab + 1
	if a8 < at {
		A = aa
		K = a8
		goto G
	}
	goto d
b:
	aa = A
	ab = d
	goto k
i:
	if B == 0 {
		d = C
		goto b
	}
	e = B
	c = C
	goto c
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	B = bQ
	C = 12
	goto i
U:
	aG = 12
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))))
	if bP&32 == 0 {
		d = aG
		goto b
	}
	e = 257
	c = aG
	goto c
T:
	aF = 11
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))))
	if bO&1 == 0 {
		d = aF
		goto b
	}
	e = 38
	c = aF
	goto c
S:
	aE = 10
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))))
	if bN&4 == 0 {
		d = aE
		goto b
	}
	e = 35
	c = aE
	goto c
R:
	aD = 9
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))))
	if bM&2 == 0 {
		d = aD
		goto b
	}
	e = 33
	c = aD
	goto c
Q:
	U = 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))))
	if bL&U == 0 {
		d = U
		goto b
	}
	e = 28
	c = U
	goto c
P:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	B = int32(uint32(bK)>>11) & 16
	C = 7
	goto i
O:
	aC = 6
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))))
	if bJ&64 == 0 {
		d = aC
		goto b
	}
	e = 15
	c = aC
	goto c
N:
	aB = 5
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))))
	if bI&16 == 0 {
		d = aB
		goto b
	}
	e = 13
	c = aB
	goto c
M:
	aA = 4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))))
	if bH&8 == 0 {
		d = aA
		goto b
	}
	e = 12
	c = aA
	goto c
L:
	az = 3
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))))
	if bG&32 == 0 {
		d = az
		goto b
	}
	e = 6
	c = az
	goto c
K:
	ay = 2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))))
	if bF&16 == 0 {
		d = ay
		goto b
	}
	e = 5
	c = ay
	goto c
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	B = bE & 2
	C = 1
	goto i
I:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	B = bD & 1
	C = 0
	goto i
V:
	bR = *(*int32)(unsafe.Add(a, _consts[70]))
	switch bR - 1 {
	case 0, 3:
		aa = A
		ab = c
		goto k
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	V = 8924077
s:
	Fn8929(m, 0, 2, V, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
an:
	V = 9224363
	goto s
ao:
	V = 9224398
	goto s
n:
	if aP == 0 {
		g = D
		goto j
	}
	if uint32(f) <= uint32(D) {
		g = D
		goto j
	}
	a5 = D
	W = aP - 1
ap:
	q = Fn7393(m, a5, f, b+28, e, A, l, b+8)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bZ == 0 {
		goto t
	}
	if A == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = Fn11308(m, b0, b+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
t:
	if W == 0 {
		g = q
		goto j
	}
	if q == 0 {
		g = q
		goto j
	}
	if uint32(q) < uint32(f) {
		a5 = q
		W = W - 1
		goto ap
	}
	g = q
j:
	if base.B2i32(k|o != aw) == 0 {
		d = c
		goto b
	}
	if aU == 0 {
		j = g
		goto f
	}
	if g == 0 {
		j = g
		goto f
	}
	if uint32(f) <= uint32(g) {
		j = g
		goto f
	}
	a6 = g
	X = aU
aq:
	r = Fn7393(m, a6, f, b+28, 255, base.B2i32(o != aw), l, b+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if b4 != 0 {
		goto ar
	}
as:
	if uint32(X) < 2 {
		j = r
		goto f
	}
	if r == 0 {
		j = r
		goto f
	}
	if uint32(r) < uint32(f) {
		a6 = r
		X = X - 1
		goto aq
	}
	j = r
f:
	if k == 0 {
		d = c
		goto b
	}
	if aX == 0 {
		d = c
		goto b
	}
	if j == 0 {
		d = c
		goto b
	}
	if uint32(f) <= uint32(j) {
		d = c
		goto b
	}
	a7 = j
	Y = aX
at:
	Z = Fn7393(m, a7, f, b+28, 255, 1, l, b+8)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if b9 != 0 {
		goto au
	}
u:
	if uint32(Y) < 2 {
		d = c
		goto b
	}
	if Z == 0 {
		d = c
		goto b
	}
	if uint32(Z) < uint32(f) {
		a7 = Z
		Y = Y - 1
		goto at
	}
	d = c
	goto b
Y:
	N = n - p + 1
	goto p
Z:
	if uint32(f) <= uint32(n+1) {
		goto av
	}
	aZ = n - p + 2
aw:
	N = aZ
	goto p
av:
	aZ = -1
	goto aw
aa:
	a1 = p + N + 4
	a2 = 1
	a3 = aY - a2
	if a2 < a3 {
		p = a1
		aY = a3
		goto W
	}
	D = a1
	goto n
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	b6 = Fn11308(m, b5, b+8)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto as
au:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = Fn11308(m, ca, b+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, aQ, b, aR, T, aS, D, aT, U, aU, V, W, aV, X, aW, Y int32
	var Z, aX, aa, ab, y, ac, ad, aY, aZ, ae, a0, a1, a2, af, a3, a4 int32
	var ag, a5, c, a6, a7, a8, z, a9, ba, bb, bc, bd, be, bf, bg, E int32
	var ah, bh, p, bi, bj, ai, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var d, aj, ak, bu, F, A, q, G, al, am, an, bv, ao, ap, aq, ar int32
	var as, H, at, au, av, aw, bw, ax, I, r, bx, ay, by, h, j, bz int32
	var az, aA, bA, bB, aB, bC, bD, bE, s, bF, aC, bG, J, bH, K, aD int32
	var aE, bI, bJ, aF, bK, bL, bM, L, bN, bO, N, bP, bQ, O, bR, t int32
	var P, bS, bT, bU, bV, bW, aG, bX, k, l, n, bY, bZ, b0, b1, Q int32
	var R, B, aH, aI, b2, aJ, b3, aK, b4, b5, b6, S, g, b7, b8, b9 int32
	var ca, C, cb, cc, cd, ce, u, v, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, w, e, aL, cs, ct, aM, cu, cv, cw, cx, cy int32
	var o, aN, cz, x, aO, cA, aP, cB, f int32
	_, _, _, _ = a7, cc, cn, cv
	i = 0
	aQ = m.G0
	b = aQ - 688
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	aR = Fn28017(m, l2, 9227529)
	a = m.M
	T = aR + l2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aS != 0 {
		goto u
	}
	D = i
v:
	aT = Fn28017(m, l2, 9227541)
	a = m.M
	U = aT + l2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aU != 0 {
		goto w
	}
	V = 0
x:
	if V != 0 {
		goto y
	}
	if D != 0 {
		y = 1
		goto h
	}
	X = 0
	Fn9222(m, l0, l5, l3, 34, 8854154, X)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = X
b:
	m.G0 = b + 688
	return f
u:
	D = T
	goto v
h:
	if l5 == 0 {
		goto i
	}
	ac = 8625881
	ad = 8390224
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aZ = Fn28022(m, ac)
	a = m.M
	ae = Fn11258(m, aY, ac, aZ)
	a = m.M
	if ae == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = Fn28022(m, ad)
	a = m.M
	a2 = Fn11258(m, a0, ad, a1)
	a = m.M
	af = a2
A:
	if af == 0 {
		goto i
	}
	if y == 1 {
		goto B
	}
	ag = 0
	Fn9222(m, l0, l5, l3, 36, 8854848, ag)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = ag
	goto b
C:
	Y = 97
	Z = Fn28014(m, l2, Y)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aX == Y {
		goto D
	}
	aa = 0
E:
	if aa != 0 {
		goto F
	}
	ab = 2
G:
	y = ab
	goto h
w:
	V = U
	goto x
y:
	if D == 0 {
		goto C
	}
	W = 0
	Fn9222(m, l0, l5, l3, 36, 8525542, W)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		f = W
		goto b
	}
a:
	return 0
D:
	aa = Z
	goto E
F:
	ab = 3
	goto G
i:
	c = Fn7525(m, l0, l1, l3, l5, b+128, b+684, b+136, b+132)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if c == 0 {
		goto H
	}
	a7 = Fn9245(m, c, 9352096, 8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(z)
	a9 = Fn9249(m, c, b+160, 511, z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		e = z
		goto c
	}
I:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if 9 < uint32((bb-48)&255) {
		goto g
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if 9 < uint32((bc-48)&255) {
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+162)))
	if 9 < uint32((bd-48)&255) {
		goto g
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+163)))
	if be == 32 {
		goto J
	}
g:
	bf = Fn9249(m, c, b+160, 511, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto I
	}
	e = z
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if aL != 0 {
		goto K
	}
L:
	if c != 0 {
		goto M
	}
N:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if cx != 0 {
		goto O
	}
P:
	o = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == o {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	Fn9222(m, l0, l5, l3, 54, 9038083, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aO&64 != 0 {
		f = o
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = cA - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		f = o
		goto b
	}
	if aO&128 != 0 {
		goto Q
	}
	Fn9443(m, x)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	f = o
	goto b
z:
	af = 0
	goto A
B:
	a3 = Fn7561(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = a3
	goto b
H:
	e = 0
	goto c
J:
	E = 0
	ah = Fn28007(m, b+160, E, 10)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if uint32(ah-300) < 4294967196 {
		e = ah
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+684))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	Fn9252(m, c, 9351962, b+112)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(ai)
	bk = Fn9249(m, c, b+160, 511, ai)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		d = E
		goto j
	}
R:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if 9 < uint32((bm-48)&255) {
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if 9 < uint32((bn-48)&255) {
		goto f
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+162)))
	if 9 < uint32((bo-48)&255) {
		goto f
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+163)))
	if bp != 32 {
		goto f
	}
	bq = Fn28007(m, b+160, 0, 10)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = bq
j:
	switch y - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		t = d
	}
k:
	P = Fn7526(m, c, b+144, b+140)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if P == 0 {
		w = t
		goto e
	}
	if y != 2 {
		goto U
	}
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	Q = P
	R = t
	B = 0
l:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aH != 0 {
		goto V
	}
	aI = 9216739
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 160
	Fn9252(m, c, 9351267, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ == 0 {
		goto X
	}
	aK = aJ
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	b4 = Fn11852(m, b+120, 0, 8953569, b+32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	S = 0
	g = Fn9281(m, b6, b4, 8, 2, S, S, l5, b+124, S)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9443(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if g == 0 {
		goto Z
	}
	C = Fn7527(m, c, b+160)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if C == 125 {
		goto m
	}
	if C == 150 {
		goto m
	}
	cc = Fn9235(m, g, 3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = C
	goto c
aa:
	d = E
	goto j
f:
	bs = Fn9249(m, c, b+160, 511, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto R
	}
	goto aa
e:
	e = w
	goto c
ab:
	Fn9222(m, l0, l5, l3, 18, 8931619, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 20
	w = d
	goto e
ac:
	*(*int32)(unsafe.Add(a, _consts[73])) = 44
	w = d
	goto e
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	Q = P
	R = t
	B = 0
	goto l
d:
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bZ
	Q = k
	R = l
	B = n
	goto l
ad:
	aG = Fn7526(m, c, b+144, b+140)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aG == 0 {
		e = d
		goto c
	}
	k = aG
	l = d
	n = r
	goto d
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	Fn9222(m, l0, l5, l3, 57, 8955499, b - -64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = J
	goto c
T:
	K = 0
	if l5 == K {
		N = K
		goto n
	}
	aD = 8625881
	aE = 8787824
	bI = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bJ = Fn28022(m, aD)
	a = m.M
	aF = Fn11258(m, bI, aD, bJ)
	a = m.M
	if aF == 0 {
		goto af
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aF)))
	bL = Fn28022(m, aE)
	a = m.M
	bM = Fn11258(m, bK, aE, bL)
	a = m.M
	L = bM
ag:
	if L == 0 {
		N = K
		goto n
	}
	bN = Fn11668(m, L)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	N = bN
n:
	if 99 < uint32(d-200) {
		t = d
		goto k
	}
	if N == 0 {
		goto ab
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	Fn9252(m, c, 9351973, b+96)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	O = Fn7527(m, c, b+160)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if uint32(O-300) < 4294967196 {
		e = O
		goto c
	}
	t = O
	goto k
S:
	if uint32(d-300) < 4294967196 {
		goto ac
	}
	aj = 32
	ak = Fn28014(m, b+160, aj)
	a = m.M
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bu == aj {
		goto ah
	}
	F = 0
ai:
	if F == 0 {
		goto aj
	}
	A = F + 1
o:
	q = A + 1
	G = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	al = G & 255
	if al == 32 {
		A = q
		goto o
	}
	if 4294967290 < uint32(G-14) {
		A = q
		goto o
	}
	am = 1
	switch al - 43 {
	case 0:
		an = am
		goto p
	default:
	case 2:
		goto ak
	}
	ao = q - 1
	ap = G
	aq = am
al:
	ar = 0
	as = ap - 48
	if uint32(as) <= 9 {
		goto am
	}
	I = ar
an:
	if aq != 0 {
		goto ao
	}
	r = I
ap:
	if l5 == 0 {
		goto ad
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bx == 0 {
		h = r
		goto q
	}
	ay = 0
	Fn9239(m, l5, 5, ay, b+160, d, ay, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	h = r
q:
	j = Fn7526(m, c, b+144, b+140)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if j == 0 {
		w = d
		goto e
	}
	if l5 == 0 {
		k = j
		l = d
		n = h
		goto d
	}
	az = 8625881
	aA = 8523335
	bA = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bB = Fn28022(m, az)
	a = m.M
	aB = Fn11258(m, bA, az, bB)
	a = m.M
	if aB == 0 {
		goto aq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	bD = Fn28022(m, aA)
	a = m.M
	bE = Fn11258(m, bC, aA, bD)
	a = m.M
	s = bE
ar:
	if s == 0 {
		k = j
		l = d
		n = h
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bF != 4 {
		k = j
		l = d
		n = h
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if aC <= 0 {
		k = j
		l = d
		n = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn9252(m, c, 9351775, b+80)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	J = Fn7527(m, c, b+160)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if uint32(J-400) <= 4294967195 {
		goto ae
	}
	k = j
	l = J
	n = h
	goto d
ah:
	F = ak
	goto ai
aj:
	h = 0
	goto q
p:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	ao = q
	ap = bv
	aq = an
	goto al
ak:
	an = 0
	goto p
am:
	H = ao + 1
	at = as
	au = ar
as:
	av = 10
	aw = au*av - at
	bw = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	ax = bw - 48
	if uint32(ax) < uint32(av) {
		H = H + 1
		at = ax
		au = aw
		goto as
	}
	I = aw
	goto an
ao:
	r = 0 - I
	goto ap
aq:
	s = 0
	goto ar
af:
	L = 0
	goto ag
V:
	aI = aH + 16
	goto W
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aK = b3 + 16
	goto Y
Z:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(ca)
	w = R
	goto e
m:
	Fn9270(m, g, l5)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if l5 == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	if u == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = B
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = v
	cf = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cf | 1
	Fn9239(m, l5, 7, v, v, v, v, B)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
r:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ch == 0 {
		goto s
	}
	ci = Fn9282(m, g, 57, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if 0 <= ci {
		goto at
	}
au:
	Fn9222(m, l0, l5, l3, 56, 8855105, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn9235(m, g, 3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(cp)
	e = C
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = c
	Fn8081(m, p)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	f = g
	goto b
at:
	ck = Fn9283(m, g, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if 0 <= ck {
		goto s
	}
	goto au
K:
	Fn8081(m, aL)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto L
M:
	if l5 == 0 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ct == 0 {
		goto t
	}
	aM = 0
	Fn9239(m, l5, 9, 2, b+160, e, aM, aM)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
t:
	cv = Fn9235(m, c, 3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 160
	Fn9222(m, l0, l5, l3, 60, 8563819, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto P
Q:
	Fn28045(m, x)
	a = m.M
	f = o
	goto b
}
func Fn9297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, g, i, X, p, Y, Z, aa, ab, ac, ad, A, ae, k, af int32
	var ag, ah, ai, q, B, aj, ak, al, r, C, D, am, E, F, an, ao int32
	var ap, G, d, H, aq, ar, l, n, j, as, at, au, av, aw, ax, ay int32
	var az, I, aA, s, aB, aC, aD, aE, t, aF, f, aG, J, aH, u, aI int32
	var aJ, aK, K, aL, aM, aN, aO, aP, aQ, L, aR, o, aS, aT, aU, aV int32
	var v, N, aW, aX, aY, w, O, P, aZ, Q, R, a0, a1, a2, S, e int32
	var a3, a4, x, a5, a6, y, h, a7, a8, a9, ba, bb, bc, bd, be, T int32
	var bf, z, bg, bh, bi, bj, bk, bl, bm, bn, U, V, c int32
	var bo, bp, bq, br, bs, bt, bu int64
	W = m.G0
	b = W - 160
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1 {
	case 0, 1, 2, 3:
		goto k
	default:
		c = -2
	case 5:
		goto l
	case 9:
		goto m
	case 11:
		goto n
	}
b:
	m.G0 = b + 160
	return c
o:
	if v != 3 {
		goto p
	}
	V = 0
q:
	c = V
	goto b
r:
	if q == 3 {
		goto s
	}
	U = 0
t:
	c = U
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	x = 4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	if l1 == x {
		goto u
	}
	if l1&-2 != 2 {
		goto v
	}
	if l3 == 0 {
		y = 1024
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = a6
f:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
v:
	h = Fn9466(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+33)) = uint8(a8)
	bt = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bu
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = Fn10041(m, ba, h, b+96, 3, b+112)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bd&64 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	T = be - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto g
	}
	Fn9443(m, h)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
g:
	z = -1
	if bb == z {
		goto w
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if bk == 0 {
		c = z
		goto b
	}
	bl = Fn11668(m, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn11805(m, b+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = bl - 1
	goto b
m:
	f = Fn9465(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(J)
	bq = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(f)+23)) = br
	if l2 == J {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = Fn10041(m, aM, f, b+112, 1, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aP&64 != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	L = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto h
	}
	Fn9443(m, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	o = -1
	if aN == o {
		goto z
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	N = 2
	if uint32(v-N) < uint32(N) {
		goto o
	}
	if v == 0 {
		c = o
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	w = b + 112
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if O == 10 {
		goto A
	}
	Q = w
	R = O
B:
	switch R&255 - 2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8, 9, 13, 15:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 14:
		goto O
	case 16:
		goto P
	case 17:
		goto Q
	default:
		S = 8710982
	}
R:
	e = S
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 16
	Fn9221(m, l0, 0, 2, 1, 77, 8680748, b - -64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn11805(m, b+112)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = o
	goto b
l:
	l = l2 & 4
	switch l2&-5 - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		n = l
	case 7:
		goto U
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	j = Fn9465(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(at)
	bp = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bp
	au = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(j)+23)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = Fn10041(m, av, j, b+112, 1, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ay&64 != 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	I = az - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto i
	}
	Fn9443(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	s = -1
	if aw == s {
		goto V
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if t == 0 {
		c = s
		goto b
	}
	if t&254 == 2 {
		goto W
	}
	Fn11805(m, b+112)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = -2
	goto b
n:
	i = Fn9465(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+26)) = uint8(p)
	bo = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bo
	Y = int32(*(*uint16)(unsafe.Add(a, _consts[86])))
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = Fn10041(m, Z, i, b+112, p, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ac&64 != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto j
	}
	Fn9443(m, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	k = -1
	if aa == k {
		goto X
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	B = 2
	if uint32(q-B) < uint32(B) {
		goto r
	}
	if q == 0 {
		c = k
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	r = b + 112
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C == 10 {
		goto Y
	}
	E = r
	F = C
Z:
	switch F&255 - 2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8, 9, 13, 15:
		goto ai
	case 10:
		goto aj
	case 11:
		goto ak
	case 12:
		goto al
	case 14:
		goto am
	case 16:
		goto an
	case 17:
		goto ao
	default:
		G = 8710982
	}
ap:
	d = G
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + H
	Fn9221(m, l0, 0, 2, 1, 77, 8680696, b+H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn11805(m, b+112)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		c = k
		goto b
	}
a:
	return 0
X:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 16
	Fn9221(m, l0, 0, 2, 1, 39, 9100657, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = k
	goto b
an:
	G = 8705109
	goto ap
ab:
	d = 8780740
	goto d
aa:
	d = 8800673
	goto d
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	d = 8493992
	goto d
am:
	d = 8896023
	goto d
al:
	d = 8891287
	goto d
af:
	d = 8414685
	goto d
ak:
	d = 8839066
	goto d
aj:
	d = 8839331
	goto d
ah:
	d = 8869551
	goto d
ae:
	d = 8758555
	goto d
ad:
	d = 8494133
	goto d
ac:
	d = 8459864
	goto d
ag:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d = ap + 16
	goto d
Y:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	F = am
	goto Z
U:
	n = l | 3
	goto e
T:
	n = l | 2
	goto e
S:
	n = l | 1
	goto e
V:
	if l2 == 0 {
		goto aq
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 16
	Fn9221(m, l0, 0, 2, 1, 39, 9290724, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = s
	goto b
aq:
	c = 0
	goto b
W:
	c = base.B2i32(t == 2)
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = 0
	aI = Fn9632(m, b+112, aH, 2, u, u, u)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn11805(m, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = aI - 1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	Fn9443(m, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = -1
	goto b
z:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 16
	Fn9221(m, l0, 0, 2, 1, 39, 9290797, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = o
	goto b
P:
	S = 8705109
	goto R
D:
	e = 8780740
	goto c
C:
	e = 8800673
	goto c
K:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	e = 8493992
	goto c
O:
	e = 8896023
	goto c
N:
	e = 8891287
	goto c
H:
	e = 8414685
	goto c
M:
	e = 8839066
	goto c
L:
	e = 8839331
	goto c
J:
	e = 8869551
	goto c
G:
	e = 8758555
	goto c
F:
	e = 8494133
	goto c
E:
	e = 8459864
	goto c
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	e = a2 + 16
	goto c
A:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	R = aZ
	goto B
u:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(bs)
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y = a5
	goto f
w:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 16
	Fn9221(m, l0, 0, 2, 1, 39, 9290615, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = z
	goto b
s:
	U = -1
	goto t
p:
	V = -1
	goto q
}
func Fn9444(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, aS, aT, aU, r, g, s, E, i, ad, ae, aV, F, G, H, af int32
	var aW, ag, ah, ai, I, aj, ak, J, aX, aY, al, aZ, K, am, a0, j int32
	var c, an, a1, ao, ap, L, a2, aq, e, a3, a4, ar, a5, N, as, a6 int32
	var at, a7, au, t, a8, a9, av, ba, O, aw, bb, bc, bd, P, u, ax int32
	var be, b, ay, Q, az, aA, d, h, k, v, aB, w, x, aC, R, y int32
	var S, T, bf, l, bg, aD, U, z, aE, aF, aG, bh, V, A, aH, bi int32
	var B, n, o, aI, W, p, bj, bk, aJ, bl, bm, bn, C, aK, bo, bp int32
	var X, aL, q, bq, aM, br, aN, bs, f, bt, bu, bv, aO, bw, Y, aP int32
	var Z, bx, aa, by, bz, aQ, ab, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var aR, bJ, bK, ac, bL int32
	var bM float64
	D = 0
	aS = m.G0
	m.G0 = aS - 32
	aT = m.G0
	if aT < D {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aR == 0 {
		goto o
	}
	bJ = m.T0[aR].(func(*base.Module) int32)(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ac = bJ
f:
	bL = m.G0
	m.G0 = bL + 32
	return ac
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = D
p:
	g = r << 2
	s = l0 + 20 + g
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E == 0 {
		goto b
	}
	i = E
	ad = 0
q:
	ae = i & -2097152
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aV != l0 {
		goto r
	}
	F = ae + 432
	G = int32(uint32(i)>>12) & 511
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	if H&1073741824 != 0 {
		goto s
	}
	ag = G
	ah = H
t:
	ai = int32(uint32(ah)>>16) & 1023
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	if uint32(I) <= uint32(ai) {
		goto u
	}
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(F+ag<<2))) = aj<<16 + (r | -2147483648)
	ak = base.B2i32(aj == I) | ad
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	al = i + aY - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	K = aX ^ aZ ^ al
	am = 8
	if int32(uint32((K^base.I32_rotr(K, int32(16)))&-16711936)>>(uint(am)%32))^base.I32_rotr(K, am) == J {
		i = J
		ad = ak
		goto q
	}
	Fn9440(m, 8904480)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn9440(m, 8904480)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn9440(m, 8904480)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	b = be
	ay = 1
	Q = D
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 2 <= uint32(az) {
		goto y
	}
	W = Q
z:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay|base.B2i32(bj != 511) != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bk != b {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bl != b {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aJ
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = p
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	C = bn - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = C
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bM = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	if base.F64_lt(base.F64_convert_i32_s(aK+C), base.F64_add(bM, float64(0.1))) != 0 {
		goto C
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if C != bp {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if aL < 4 {
		goto E
	}
	q = X
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aK + 1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq ^ (b + 12) ^ (int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(aM)%32)) ^ base.I32_rotr(q, aM))
c:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if p != bC {
		b = p
		ay = 0
		Q = W
		goto x
	}
	ac = W << 12
	goto f
b:
	ax = r + 1
	if ax != 30 {
		r = ax
		goto p
	}
	goto w
v:
	if ak&1 == 0 {
		goto b
	}
	j = s
	c = E
G:
	an = c & -2097152
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if l0 == a1 {
		goto H
	}
	Fn9440(m, 8904480)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = G - int32(uint32(H)>>16)&511
	aW = *(*int32)(unsafe.Add(a, uint32(F+af<<2)))
	ag = af
	ah = aW
	goto t
a:
	return 0
d:
	if u != 0 {
		j = P
		c = u
		goto G
	}
	goto b
I:
	Fn9440(m, 8904480)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ao = an + 432
	ap = int32(uint32(c)>>12) & 511
	L = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	if L&1073741824 != 0 {
		goto J
	}
	aq = L
K:
	if I == int32(uint32(aq)>>16)&1023 {
		goto L
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == c {
		goto M
	}
	if t == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = c + a8 - 4
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	O = a9 ^ ba ^ av
	aw = 8
	if t == int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(aw)%32))^base.I32_rotr(O, aw) {
		P = c
		u = t
		goto d
	}
	Fn9440(m, 8904480)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(ao+(ap-int32(uint32(L)>>16)&511)<<2)))
	aq = a2
	goto K
L:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	if j != s {
		goto P
	}
Q:
	P = j
	u = e
	goto d
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	ar = c + a4 - 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	N = a3 ^ a5 ^ ar
	as = 8
	if e != int32(uint32((N^base.I32_rotr(N, int32(16)))&-16711936)>>(uint(as)%32))^base.I32_rotr(N, as) {
		goto I
	}
	goto O
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	at = j + a6 - 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = 8
	*(*int32)(unsafe.Add(a, uint32(at))) = at ^ (a7 ^ (int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(au)%32)) ^ base.I32_rotr(e, au)))
	goto Q
M:
	P = c
	u = t
	goto d
R:
	Fn9440(m, 8904480)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn9440(m, 8904480)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn9440(m, 8904480)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn9440(m, 8904480)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aA = b + 368
	d = 1
	h = az
	k = Q
T:
	v = int32(uint32(d) >> 5)
	aB = v << 2
	w = aA + aB
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = int32(1) << (uint(d) % 32)
	if x&aC == 0 {
		goto U
	}
	R = b + 432 + d<<2
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	if y < 0 {
		goto V
	}
	B = y & 1023
	n = h
	o = k
e:
	aI = d + B
	if uint32(aI) < uint32(n) {
		d = aI
		h = n
		k = o
		goto T
	}
	W = o
	goto z
U:
	B = 1
	n = h
	o = k
	goto e
V:
	S = y & 31
	T = S << 2
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
	if bf != int32(uint32(y)>>16)&1023 {
		*(*int32)(unsafe.Add(a, uint32(R))) = S | -2147483648
		bi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
		B = bi
		n = h
		o = k
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + bg
	if int32(1)<<(uint(S)%32)&851967 != 0 {
		goto W
	}
	aD = d & 31
	U = d + l - 1
	z = int32(uint32(U) >> 5)
	if z != v {
		goto X
	}
	A = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x & (A<<(uint(aD)%32)&int32(uint32(A)>>(uint(U^A)%32)) ^ A)
g:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	if d+l == h {
		goto Y
	}
	aH = h
Z:
	B = l
	n = aH
	o = l + k
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & int32(int64(aC)^int64(int32(-1)))
	goto g
X:
	aE = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x & int32(int64(aE<<(uint(aD)%32))^int64(aE))
	if v+1 == z {
		goto h
	}
	aF = (z + (v ^ -1)) << 2
	if aF == 0 {
		goto h
	}
	base.MemoryFill(m, aB+(b+372), int32(0), aF)
h:
	aG = aA + z<<2
	bh = *(*int32)(unsafe.Add(a, uint32(aG)))
	V = -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bh & (int32(uint32(V)>>(uint(U^V)%32)) ^ V)
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aH = d
	goto Z
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = b
	goto c
aa:
	Fn28045(m, f)
	a = m.M
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ab != 0 {
		goto ab
	}
	Fn28045(m, b)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = aQ
	goto j
ac:
	aQ = aL + 1
	goto k
l:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(bu) < uint32(bt) {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = bv ^ (f + 12)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = aO ^ bw
	aP = 8
	Z = int32(uint32((Y^base.I32_rotr(Y, int32(16)))&-16711936)>>(uint(aP)%32)) ^ base.I32_rotr(Y, aP)
	if Z&2097151 != 0 {
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bx != Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO ^ (b + 12)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 0 {
		goto aa
	}
	by = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.T0[by].(func(*base.Module, int32, int32, int32))(m, aa, f, 2097152)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto i
E:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bs - 2097152
	if X == 0 {
		goto ac
	}
	f = X
	goto l
D:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = br - 2097152
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aN != 0 {
		f = aN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = C
	aQ = 0
	goto k
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	q = bo
	goto F
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[bA].(func(*base.Module, int32, int32, int32))(m, ab, b, 2097152)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
o:
	ac = 0
	goto f
}
func Fn12449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, c, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, X, aW, aX int32
	var g, aY, aZ, a0, a1, w, Y, a2, a3, Z, a4, a5, aa, a6, a7, ab int32
	var a8, a9, ba, bb, x, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, ac, bq, br, bs, bt, bu, h, bv, q, bw, bx, by, bz int32
	var bA, bB, y, ad, bC, bD, ae, bE, bF, af, bG, bH, ag, bI, bJ, bK int32
	var bL, bM, bN, bO, z, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ah, ai, b1, b2, aj, k, b3, A, B, C, ak, b4, al, l, D int32
	var am, E, F, G, H, an, b5, ao, n, b6, ap, b7, I, b8, aq, b9 int32
	var ca, d, cb, cc, cd, ce, cf, cg, ch, ci, r, cj, ck, cl, cm, J int32
	var cn, co, K, s, cp, ar, as, cq, cr, cs, at, ct, cu, cv, L, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, t, cO, cP, i, au, N, O, av, cQ, aw, u, o, cR, ax, P int32
	var Q, R, ay, az, S, aA, T, cS, cT, cU, cV, cW, cX, aB, cY, cZ int32
	var c0, c1, c2, aC, U, j, aD, p, V, c3, c4, aE, c5, W, aF, c6 int32
	var c7, aG, v, aH, aI, c8, c9, aJ, aK, da, e, db, dc, dd, aL, de int32
	var df int32
	_, _, _ = cU, c1, dc
	aM = m.G0
	b = aM - 128
	m.G0 = b
	c = Fn12467(m, l1, b+124)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if c == 0 {
		goto y
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if f == 0 {
		goto z
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bj != 120 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bk != 109 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bl != 108 {
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if bm != 110 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bn != 115 {
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bo != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp != 0 {
		h = l2
		goto r
	}
	ac = Fn12322(m, l0, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ac != 0 {
		h = ac
		goto r
	}
	Fn12391(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bt = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[bt].(func(*base.Module, int32))(m, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
c:
	m.G0 = b + 128
	return
a:
	return
y:
	Fn12391(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aL == 0 {
		goto c
	}
	de = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[de].(func(*base.Module, int32))(m, aL)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto c
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = Fn12492(m, b9, ca, c, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if d == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cd == 0 {
		goto B
	}
	if l2 == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn12486(m, ci, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	if r == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
j:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cl == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cm == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if cn == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if co == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	if cE != 0 {
		goto E
	}
F:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cH = Fn12635(m, l0+108, J, cG, d, l2)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cH & cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cK & -9
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto i
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 120 {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aQ != 109 {
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aR != 108 {
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aS != 110 {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aT != 115 {
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aU != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV != 0 {
		g = l2
		goto s
	}
	X = Fn12322(m, l0, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if X != 0 {
		g = X
		goto s
	}
	Fn12391(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
s:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aY == 0 {
		goto t
	}
	aZ = Fn12561(m, g, b+120)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ < 0 {
		goto G
	}
H:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a3 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Z = 0
	Fn12393(m, l0, 3, 100, 1, c, l2, Z, Z, 9320438, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aa = a5
K:
	Fn12563(m, aa)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = Fn12471(m, a7, g, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ab == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ba == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bb == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if bc == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	be = Fn12637(m, l0+108, x, bd, l3, ab, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = be & bg
g:
	if l2 == g {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[bh].(func(*base.Module, int32))(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
G:
	Fn12391(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Y = 0
	Fn12393(m, l0, 3, 99, 1, c, l2, Y, Y, 9329125, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto t
J:
	aa = w
	goto K
L:
	Fn12391(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto g
e:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bX = Fn12520(m, bW, f, b+120)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX < 0 {
		goto M
	}
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(b2)+44))
	if aj == 0 {
		goto i
	}
	k = aj
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if b3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c == A {
		goto Q
	}
	if c == 0 {
		goto R
	}
	if A == 0 {
		goto S
	}
	B = c
	C = A
T:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ak != b4 {
		goto U
	}
	al = 1
	if ak != 0 {
		B = B + al
		C = C + al
		goto T
	}
	l = 1
l:
	if l == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	am = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if D != am {
		goto V
	}
	ap = D
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	I = 0
	Fn12393(m, l0, 1, 42, 3, c, I, I, I, 9325257, b+112)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
r:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bv == 0 {
		goto X
	}
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if bx == 0 {
		goto o
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if by == 0 {
		goto o
	}
	bz = Fn12561(m, h, b+120)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz < 0 {
		goto Z
	}
aa:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto ab
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if bD != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = 0
	Fn12393(m, l0, 3, 100, 1, c, l2, ae, ae, 9320438, b - -64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	af = bF
ad:
	Fn12563(m, af)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
o:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ag = Fn12471(m, bH, h, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[bK].(func(*base.Module, int32))(m, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if ag == 0 {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bN == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bO == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if bP == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bR = Fn12637(m, l0+108, z, bQ, l3, ag, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bR & bT
h:
	if l2 == h {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[bU].(func(*base.Module, int32))(m, h)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
X:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn12393(m, l0, 3, 204, 2, c, q, q, q, 9310583, b+80)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto Y
Z:
	Fn12391(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ad = 0
	Fn12393(m, l0, 3, 99, 1, c, l2, ad, ad, 9329125, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto o
ac:
	af = y
	goto ad
ae:
	Fn12391(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto h
M:
	Fn12391(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto N
O:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	ai = 0
	Fn12393(m, l0, 3, 201, 2, ah, c, ai, ai, 9325606, b+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto i
n:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aq != 0 {
		k = aq
		goto P
	}
	goto i
Q:
	l = 1
	goto l
R:
	l = 0
	goto l
S:
	l = 0
	goto l
U:
	l = 0
	goto l
V:
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	F = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if E == F {
		goto af
	}
	if E == 0 {
		goto ag
	}
	if F == 0 {
		goto ah
	}
	G = E
	H = F
ai:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an != b5 {
		goto aj
	}
	ao = 1
	if an != 0 {
		G = G + ao
		H = H + ao
		goto ai
	}
	n = 1
m:
	if n == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = b6
	goto W
af:
	n = 1
	goto m
ag:
	n = 0
	goto m
ah:
	n = 0
	goto m
aj:
	n = 0
	goto m
A:
	Fn12391(m, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
B:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cf = Fn12485(m, ce, d, l2, -1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if 0 <= cf {
		goto j
	}
	Fn12391(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto j
C:
	Fn12391(m, l0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto j
k:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cL&8 != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if cN != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cO != 3 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if cP != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)+40))
	au = 8894202
	if l1 == au {
		goto ak
	}
	if l1 == 0 {
		goto al
	}
	N = l1
	O = au
am:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if av != cQ {
		goto an
	}
	aw = 1
	if av != 0 {
		N = N + aw
		O = O + aw
		goto am
	}
	u = 1
p:
	if u != 0 {
		goto ao
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = Fn12621(m, cW, cX, d)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if aB < 0 {
		goto ap
	}
	if aB != 0 {
		goto aq
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = 0
	if d == j {
		e = j
		goto d
	}
	if aC == 0 {
		goto ar
	}
	p = aC
as:
	V = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if V == 0 {
		goto at
	}
au:
	if U == 0 {
		e = j
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if c4 == 13 {
		e = j
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aE != 0 {
		goto av
	}
	W = 0
aw:
	if V == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if aF == 0 {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aG = Fn12298(m, aF, c6, W, c7)
	a = m.M
	if aG != 0 {
		aK = aG
		goto ax
	}
u:
	v = 0
	aH = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if aH == v {
		e = v
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	if aI == 0 {
		e = v
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aJ = Fn12298(m, aI, c8, W, c9)
	a = m.M
	if aJ == 0 {
		e = v
		goto d
	}
	aK = aJ
ax:
	da = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	e = base.B2i32(uint32(da-3) < 2)
d:
	if e == 0 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = Fn12625(m, l0+108, db, i, d)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
D:
	K = l0 + 108
	s = Fn12322(m, l0, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto ay
	}
	at = Fn12633(m, K, as, ar, l1, s)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if at == 0 {
		goto az
	}
	cu = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[cu].(func(*base.Module, int32))(m, s)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	L = at
aA:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cy = Fn12635(m, K, cw, cx, d, L)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cy & cA
	cB = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[cB].(func(*base.Module, int32))(m, L)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
ay:
	cq = Fn12635(m, K, as, ar, d, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cq & cs
	goto b
az:
	L = s
	goto aA
E:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cF | 8
	goto F
ak:
	u = 1
	goto p
al:
	u = 0
	goto p
an:
	u = 0
	goto p
ao:
	if i == 0 {
		goto aB
	}
	o = i
aC:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ax = cR - 9
	if 23 < uint32(ax) {
		goto v
	}
	if int32(1)<<(uint(ax)%32)&8388627 == 0 {
		goto v
	}
	o = o + 1
	goto aC
w:
	if aA != 0 {
		goto aD
	}
aE:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cU = Fn12619(m, l0+108, cT, i, d)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
aB:
	aA = -1
	goto w
v:
	P = 1
	Q = Fn12324(m, o, -1, P)
	a = m.M
	if Q == 0 {
		S = P
		goto q
	}
	if o == Q {
		S = P
		goto q
	}
	R = Q
aF:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	az = ay - 9
	if 23 < uint32(az) {
		goto x
	}
	if int32(1)<<(uint(az)%32)&8388627 == 0 {
		goto x
	}
	R = R + 1
	goto aF
q:
	aA = S
	goto w
x:
	S = base.B2i32(ay&255 != 0)
	goto q
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	T = 0
	Fn12393(m, l0, 1, 539, 2, i, T, T, T, 9322391, b+32)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aE
ap:
	Fn12391(m, l0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = Fn12619(m, l0+108, c0, i, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aD == 0 {
		e = j
		goto d
	}
	p = aD
	goto as
at:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if c3 == 0 {
		e = j
		goto d
	}
	goto au
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	W = c5
	goto aw
}
func Fn13522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, ai, b, aj, ak, al, am, an, ao, ap, aq, ar, as, F, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, h, s, aM, aN, aO, n, aP, aQ, f, aR, aS, G, i, g, H int32
	var I, J, aT, d, aU, j, aV, K, aW, aX, L, aY, t, aZ, u, a0 int32
	var a1, v, a2, w, o, a3, a4, a5, c, a6, a7, x, a8, p, N, O int32
	var a9, ba, bb, e, bc, bd, be, P, bf, Q, bg, bh, R, bi, S, bj int32
	var bk, bl, y, z, bm, A, bn, bo, bp, bq, br, T, bs, bt, bu, U int32
	var V, W, bv, bw, bx, B, by, bz, bA, bB, X, bC, bD, C, bE, Y int32
	var Z, bF, bG, q, bH, D, bI, bJ, bK, bL, bM, aa, bN, E, bO, bP int32
	var bQ, bR, ab, bS, bT, bU, bV, bW, bX, k, ac, bY, bZ, ad, b0, b1 int32
	var b2, b3, b4, b5, b6, ae, b7, b8, af, b9, ca, cb, cc, l, cd, ce int32
	var cf, cg, ch, ci, ag, cj, ck, cl int32
	var ah, cm, cn, co, cp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, ao, ar, at, av, ay, aB, aE, aH, aK, aM, aP, aR, aV, bg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bj, bq, bs, bv, bA, bF, bO, bW, b0, b3, ca, cd, ch, ck
	r = 0
	ai = m.G0
	b = ai - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = r
	aj = Fn14335(m, l0, 9305128, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1
	al = Fn14335(m, l0, 9316389, b+224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+2400))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	ao = Fn14335(m, l0, 9326390, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2408)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = Fn14335(m, l0, 9303991, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+2412))
	if F == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	av = Fn14335(m, l0, 9304017, b+176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+2404))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = Fn14335(m, l0, 9326361, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+2436))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = Fn14335(m, l0, 9326221, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+1856))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = Fn14335(m, l0, 9326408, b+128)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+2416))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = Fn14335(m, l0, 9326374, b+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+2424))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = Fn14335(m, l0, 9326154, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+2284))
	if h != 0 {
		goto m
	}
n:
	aM = Fn14335(m, l0, 9329335, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
f:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+2452))
	if b9 != 0 {
		goto o
	}
p:
	m.G0 = b + 256
	return
a:
	return
k:
	at = Fn14335(m, l0, 9306102, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
q:
	if s == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	n = aO
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aP = Fn14335(m, l0, 9326066, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	f = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aR = Fn14335(m, l0, 9299083, b - -64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = b + 240
	i = b + 236
	g = b + 232
	H = b + 252
	I = b + 248
	J = 0
	aT = m.G0
	d = aT - 80
	m.G0 = d
	aU = m.G0
	j = aU - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ah = 1000000000
	aV = Fn27780(m, J, ah, j+8)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(j)+8))
	cn = base.I64_div_u_s(cm, ah)
	m.G0 = j + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	if h == K {
		goto b
	}
	if G == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if H == 0 {
		goto b
	}
	if I != 0 {
		goto u
	}
b:
	Fn15026(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15027(m, 8986229, 957, 8636624)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 20, 786690, L, L)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	k = J
c:
	m.G0 = d + 80
	ac = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if k != 1 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bZ != 0 {
		goto w
	}
	ad = 9357320
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	cp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	b0 = Fn14335(m, l0, 9309839, b+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = Fn14335(m, l0, 9315431, b+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn15908(m, b5, 8982989, 810)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ae = 811
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn15908(m, b7, 8982989, ae)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	af = f + 1
	if n != af {
		f = af
		goto t
	}
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 0 {
		goto q
	}
	goto n
r:
	n = -1
	goto s
u:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto d
	}
	if t == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aZ
A:
	if u <= f {
		goto d
	}
	if f < 0 {
		goto d
	}
	if u != 0 {
		goto B
	}
d:
	Fn15026(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15027(m, 8986229, 962, 8636624)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 20, 524550, v, v)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = v
	goto c
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	o = 0
	if w == o {
		c = o
		goto e
	}
	if f < 0 {
		c = o
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a3 <= f {
		c = o
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+f<<2)))
	c = a5
e:
	if c == 0 {
		goto C
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	co = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(G))) = cn - co
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != 0 {
		goto D
	}
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(H))) = base.B2i32(ba != 0)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	e = Fn14296(m, 23331388)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if e == 0 {
		goto F
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Q != 65037 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 65037
	if R != 0 {
		goto H
	}
	S = 9082591
I:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = S
	bj = Fn14335(m, e, 9007814, d+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bl != 0 {
		goto J
	}
K:
	W = 0
	bv = Fn14335(m, e, 9227424, W)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx != 0 {
		goto L
	}
M:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto N
	}
	Z = 0
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	bF = Fn14335(m, e, 9006656, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
P:
	q = Fn14304(m, e, 3, 0, d+76)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if q < 0 {
		goto g
	}
	D = Fn15905(m, q+1, 8986229, 1011)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto g
	}
	bJ = Fn14306(m, e, D, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if 0 < bJ {
		goto Q
	}
	Fn15026(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15027(m, 8986229, 1015, 8636624)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 20, 786691, aa, aa)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
g:
	E = e
h:
	bO = Fn14297(m, E)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn15908(m, bQ, 8986229, 1023)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn15908(m, bS, 8986229, 1025)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	k = ab
	goto c
z:
	u = -1
	goto A
C:
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8986229, 967, 8636624)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 20, 524550, x, x)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = x
	goto c
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(bU+q))) = uint8(bV)
	bW = Fn14297(m, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	k = 1
	goto c
D:
	O = Fn15919(m, N, 8986229, 974)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		E = p
		goto h
	}
	goto E
F:
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8986229, 983, 8636624)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 20, 786691, P, P)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	E = p
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = Q
	bg = Fn14335(m, e, 9007665, d - -64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto P
H:
	S = R
	goto I
J:
	y = 4
	z = 0
R:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = bm + y
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(A-4))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	bq = Fn14335(m, e, 8421572, d+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(z) < uint32(T-1) {
		goto S
	}
	U = T
T:
	V = z + 1
	if V != U {
		y = y + 6
		z = V
		goto R
	}
	goto K
S:
	bs = Fn14335(m, e, 9227519, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = bu
	goto T
L:
	B = W
U:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+B))))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	bA = Fn14335(m, e, 8421946, d+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	X = B + 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X != bC {
		B = X
		goto U
	}
	goto M
N:
	if C == 0 {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = bE
W:
	Z = Y
	goto O
V:
	Y = -1
	goto W
v:
	Fn15908(m, ac, 8982989, 803)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ae = 804
	goto y
w:
	ad = 9228779
	goto x
o:
	ca = Fn14335(m, l0, 9156511, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+2456))
	if cc != 0 {
		goto X
	}
i:
	ck = Fn14335(m, l0, 9356698, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto p
X:
	l = 0
Y:
	if l == 0 {
		goto j
	}
	if l&15 != 0 {
		goto j
	}
	cd = Fn14335(m, l0, 9300055, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
j:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+2452))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+l))))
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	ch = Fn14335(m, l0, 9158312, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ag = l + 1
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+2456))
	if ag != cj {
		l = ag
		goto Y
	}
	goto i
	goto i
}
func Fn13710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, aC, g, i, L, aD, aE, N, aF, aG, O, aH, P, n, Q, R int32
	var aI, S, b, aJ, T, aK, aL, aM, aN, aO, u, aP, U, aQ, V, aR int32
	var aS, aT, W, aU, X, Y, aV, aW, Z, aX, j, aa, aY, aZ, ab, ac int32
	var ad, ae, a0, a1, v, a2, a3, d, af, ag, ah, a4, w, x, a5, ai int32
	var f, aj, ak, a6, a7, a8, a9, y, ba, z, bb, al, am, bc, bd, be int32
	var bf, an, ao, ap, bg, bh, aq, ar, as, q, bi, r, bj, bk, k, bl int32
	var e, bm, bn, bo, bp, bq, at, o, br, s, bs, bt, bu, bv, A, bw int32
	var bx, by, bz, bA, B, bB, bC, bD, bE, bF, C, bG, l, p, bH, bI int32
	var au, bJ, av, bK, aw, bL, bM, h, bN, D, E, bO, ax, bP, bQ, bR int32
	var bS, bT, F, bU, bV, bW, bX, ay, bY, G, bZ, b0, H, b1, b2, b3 int32
	var I, b4, J, az, b5, b6, aA, b7, b8, aB, b9, ca, cb, cc, K, cd int32
	var c int32
	t = 0
	aC = m.G0
	g = aC - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(L)+116))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+40)))
	if aE&8 != 0 {
		n = i
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N < 772 {
		n = i
		goto g
	}
	if N == 65536 {
		n = i
		goto g
	}
	if i == 116 {
		goto u
	}
	if i == 6 {
		goto v
	}
	P = i
w:
	n = P
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+960))
	if R == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+968))
	S = R
	b = aI
x:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if l1 != aJ {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aK == 0 {
		goto h
	}
	aL = Fn13711(m, l0, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto z
	}
h:
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2856, 8765631)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 47, 370, u, u)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = u
b:
	m.G0 = g + 16
	return c
u:
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2845, 8765631)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = 0
	Fn13998(m, l0, 47, 370, O, O)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		c = t
		goto b
	}
a:
	return 0
v:
	P = 912
	goto w
z:
	if n != -1 {
		j = n
		goto m
	}
	U = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn13491(m, l2, U, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if V == 0 {
		goto A
	}
	X = -1
	Y = *(*int32)(unsafe.Add(a, uint32(V)))
	if Y != X {
		j = Y
		goto m
	}
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2873, 8765631)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = 0
	Fn13998(m, l0, 47, 370, Z, Z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = X
	goto b
y:
	T = S - 1
	if T != 0 {
		S = T
		b = b + 60
		goto x
	}
	goto h
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+116))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+40)))
	if aZ&8 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab < 772 {
		goto i
	}
	if ab == 65536 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ac == 64 {
		goto j
	}
	if ac == 675 {
		goto j
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if j == ad {
		goto B
	}
	ae = 6
	if j != ae {
		goto j
	}
	if ad == 912 {
		d = ae
		goto k
	}
j:
	Fn15026(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2885, 8765631)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	v = 0
	Fn13998(m, l0, 47, 370, v, v)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = v
	goto b
A:
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2865, 8765631)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = 0
	Fn13998(m, l0, 47, 370, W, W)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = U
	goto b
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= 911 {
		goto C
	}
	switch d - 979 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	switch d - 1087 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if d == 912 {
		goto H
	}
n:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(af)+992))
	if ah == ag {
		ak = ag
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+220))
	w = a4
	x = t
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == a5 {
		f = x + 9
		goto c
	}
	ai = x + 1
	if ah != ai {
		w = w + 8
		x = ai
		goto J
	}
	aj = t
K:
	ak = aj
I:
	if ak != 0 {
		goto L
	}
M:
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2893, 8765631)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 47, 370, y, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = y
	goto b
B:
	if j != 912 {
		d = j
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = a3
	goto k
N:
	if j == 408 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+18)))
	if bD&3 == 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2925, 8765631)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	C = 0
	Fn13998(m, l0, 40, 370, C, C)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c = C
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = f
	aj = 1
	goto K
H:
	f = 1
	goto c
G:
	f = 8
	goto c
F:
	f = 7
	goto c
E:
	f = 6
	goto c
D:
	f = 5
	goto c
P:
	f = 3
	goto c
C:
	if d <= 407 {
		goto Q
	}
	if d == 408 {
		goto P
	}
	if d != 811 {
		goto n
	}
	f = 4
	goto c
Q:
	if d == 6 {
		f = 0
		goto c
	}
	if d != 116 {
		goto n
	}
	f = 2
	goto c
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a6 == a7 {
		goto N
	}
	goto M
o:
	az = 8
	b5 = l1<<(uint(az)%32) | int32(uint32(l1)>>(uint(az)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = Fn13713(m, b6, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aA != 0 {
		goto R
	}
S:
	Fn15026(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2952, 8765631)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	K = 0
	Fn13998(m, l0, 40, 370, K, K)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c = K
	goto b
T:
	Fn15026(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2904, 8765631)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	I = 0
	Fn13998(m, l0, 47, 378, I, I)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	c = I
	goto b
e:
	l = g + 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(p)+18)))
	switch bH&3 - 1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bI != 1 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if au == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+48))
	h = bJ
d:
	if h == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = h
	E = bN
X:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bO != l1 {
		goto Y
	}
	if D != 0 {
		goto Z
	}
q:
	bP = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bP == 64 {
		goto aa
	}
ab:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2937, 8765631)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	F = 0
	Fn13998(m, l0, 40, 370, F, F)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c = F
	goto b
O:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+116))
	al = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	if al&8 != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if am < 772 {
		goto r
	}
	if am != 65536 {
		goto ac
	}
r:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+18)))
	if bd&3 == 0 {
		aq = z
		ar = al
		goto ad
	}
ac:
	be = Fn13712(m, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if be != an {
		goto ae
	}
	ao = 0
af:
	if ao != 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+116))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	aq = ap
	ar = bh
ad:
	if ar&8 != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	if as < 772 {
		goto s
	}
	if as != 65536 {
		goto e
	}
s:
	q = 0
	bi = m.G0
	r = bi + -64
	m.G0 = r
	bj = Fn15683(m, l2, r, 50, q)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		s = q
		goto l
	}
	k = Fn16145(m, r)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if k == 0 {
		s = q
		goto l
	}
	e = -360
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	if k != bm {
		goto ah
	}
	o = e + 23324072
f:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	s = br
l:
	m.G0 = r - -64
	bs = Fn13703(m, l0, s, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto ai
	}
	if l1&65279 == 1027 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if by&196608 == 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2919, 8765631)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 40, 370, B, B)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = B
	goto b
ae:
	ao = an
	goto af
aj:
	o = e + 23324080
	goto f
ak:
	o = e + 23324088
	goto f
al:
	o = e + 23324096
	goto f
am:
	o = e + 23324104
	goto f
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if bn == k {
		goto aj
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	if bo == k {
		goto ak
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	if bp == k {
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	if bq == k {
		goto am
	}
	at = e + 40
	if at != 0 {
		e = at
		goto ag
	}
	s = q
	goto l
ai:
	Fn15026(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2911, 8765631)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	A = 0
	Fn13998(m, l0, 47, 378, A, A)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = A
	goto b
t:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ay = bX & 255
	if uint32(ay) <= 14 {
		goto an
	}
	G = 0
ao:
	if G != 0 {
		J = G
		goto o
	}
	Fn15026(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15027(m, 8989007, 2941, 8765631)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	H = 0
	Fn13998(m, l0, 40, 368, H, H)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	c = H
	goto b
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bV != 0 {
		goto t
	}
	J = 0
	goto o
V:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23323702
	h = 1
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23323700
	h = 1
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23323700
	h = 2
	goto d
p:
	av = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if av == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		bL = *(*int32)(unsafe.Add(a, uint32(aw)+972))
		*(*int32)(unsafe.Add(a, uint32(l))) = bL
		bM = *(*int32)(unsafe.Add(a, uint32(aw)+964))
		h = bM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	bK = *(*int32)(unsafe.Add(a, uint32(p)+40))
	h = bK
	goto d
Y:
	ax = D - 1
	if ax != 0 {
		D = ax
		E = E + 2
		goto X
	}
	goto q
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if bR&196609 == 0 {
		goto t
	}
	goto ab
an:
	bY = *(*int32)(unsafe.Add(a, uint32(bW+ay<<2)+840))
	G = bY
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+740)) = b
	c = 1
	goto b
R:
	if J != 0 {
		goto aq
	}
	aB = 0
ar:
	b9 = Fn13489(m, l0, 327693, aA, aB, g+10)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto ap
	}
	goto S
aq:
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = b8
	goto ar
}
func Fn14011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ds, dt, O, du, dv, dw, dx, dy, dz, dA, dB, bu, bv, dC, bw int32
	var dD, dE, dF, dG, dH, bx, dI, by, bz, dJ, bA, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, bB, dU, dV, bC, P, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, Q, R, ee, bD int32
	var x, ef, eg, eh, ei, ej, ek, el, em, en, u, eo, bE, S, ep, eq int32
	var bF, er, es, et, y, eu, ev, ew, bG, ex, g, T, ey, ez, eA, z int32
	var i, eB, U, V, W, eC, bH, eD, X, G, bI, bJ, bK, Y, bL, bM int32
	var Z, aa, bN, bO, ab, ac, bP, ad, ae, bQ, af, ag, bR, bS, bT, bU int32
	var bV, bW, bX, bY, eE, ah, bZ, b0, ai, b1, aj, ak, b2, al, am, b3 int32
	var an, ao, b4, b5, ap, eF, B, eG, H, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, b6, aq, C, b7, b8, b9, eW, ca int32
	var ar, D, as, cb, cc, eX, eY, cd, ce, cf, cg, ch, I, at, au, av int32
	var eZ, ci, e0, aw, J, cj, ck, cl, ax, cm, cn, ay, az, co, cp, aA int32
	var aB, cq, aC, aD, cr, aE, aF, cs, ct, cu, cv, cw, cx, cy, cz, e1 int32
	var aG, cA, cB, aH, cC, aI, aJ, cD, aK, aL, cE, aM, aN, cF, cG, aO int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, j, aP, aQ, fb, fc, fd, k int32
	var v, cH, aR, cI, fe, c, cJ, w, ff, s, fg, e, fh, h, fi, f int32
	var fj, fk, fl, fm, fn, fo, r, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var K, fy, fz, fA, fB, aS, aT, cK, l, n, o, p, q, fC, fD, fE int32
	var fF, fG, fH, d, fI, fJ, aU, fK, aV, aW, aX, fL, cL, fM, aY, L int32
	var cM, cN, cO, aZ, cP, cQ, a0, a1, cR, cS, a2, a3, cT, a4, a5, cU int32
	var a6, a7, cV, cW, cX, cY, cZ, c0, c1, c2, fN, a8, c3, c4, a9, c5 int32
	var ba, bb, c6, bc, bd, c7, be, bf, c8, c9, bg, da, N, fO, fP, fQ int32
	var bh, fR, db, bi, bj, dc, dd, de, fS, df, bk, E, bl, dg, dh, fT int32
	var fU, di, dj, dk, dl, dm, fV, fW, dn, do, dp, bm, bn, bo, bp, F int32
	var fX, fY, fZ, f0, f1, f2, f3, bq, f4, dq, f5, f6, dr, br, bs, f7 int32
	var bt, f8, f9, ga, t, A, gb int32
	var gc, gd int64
	b = 0
	ds = m.G0
	m.G0 = ds - 32
	dt = m.G0
	if dt < b {
		goto z
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = O
	du = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch du - 13 {
	case 0:
		goto A
	default:
	case 3:
		goto B
	case 5:
		goto C
	case 7:
		goto D
	case 34:
		goto E
	}
b:
	t = 2
e:
	A = t
g:
	gb = m.G0
	m.G0 = gb + 32
	return A
z:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+116))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+40)))
	if ga&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2032)) = 1
	goto b
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bD = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	if bD&32 != 0 {
		goto F
	}
	if R != 0 {
		goto m
	}
	if bD&8 != 0 {
		goto m
	}
	Fn15026(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4076, 8720767)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	bq = 0
	Fn13998(m, l0, 80, 524550, bq, bq)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	br = bq
	bs = Q
n:
	Fn15910(m, br, bs, 8976964, 4123)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+700)) = 0
	bt = 0
o:
	if bt == 0 {
		t = O
		goto e
	}
	goto b
E:
	ea = Fn14006(m, l0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 1 {
		goto G
	}
	ec = Fn13752(m, l0, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != 0 {
		goto b
	}
	A = 0
	goto g
D:
	dS = Fn14006(m, l0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 1 {
		goto H
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+116))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+40)))
	if dV&8 != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC < 772 {
		goto b
	}
	if bC == 65536 {
		goto b
	}
	P = 0
	dW = Fn14050(m, l0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		t = P
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if dY == 4 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+116))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	d2 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, l0, 274)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		t = P
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if d4&32 == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+116))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	d8 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, l0, 273)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 0 {
		goto b
	}
	t = P
	goto e
C:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+116))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+40)))
	if dC&8 != 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bw < 772 {
		goto p
	}
	if bw != 65536 {
		goto b
	}
p:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if dD == 1 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dE != 2 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if dF == 0 {
		goto q
	}
	dG = Fn13750(m, l0, 82)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto b
	}
	A = 0
	goto g
A:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dv != 2 {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if dw == 0 {
		goto r
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if dx&16 != 0 {
		goto j
	}
	dy = Fn13750(m, l0, 82)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		t = O
		goto e
	}
	goto j
r:
	dA = Fn14006(m, l0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto j
	}
	A = 4
	goto g
a:
	return 0
q:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*int32)(unsafe.Add(a, uint32(bx)+716)) = dI
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	if bz != 0 {
		goto I
	}
	bA = 0
J:
	*(*int32)(unsafe.Add(a, uint32(bx)+712)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(bv)))
	dL = m.T0[dK].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		t = by
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+116))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	dQ = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, l0, 18)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto b
	}
	t = by
	goto e
I:
	dJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dJ
	goto J
H:
	A = 5
	goto g
G:
	A = 4
	goto g
F:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	eh = Fn16507(m, ef, eg)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		S = b
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	en = *(*int32)(unsafe.Add(a, uint32(x)+672))
	u = Fn16506(m, ej, ek, el, em, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if u == 0 {
		S = b
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+2652))
	if bE != 0 {
		goto K
	}
	S = u
s:
	Fn15026(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn15027(m, 8980164, 353, 8483438)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bF = 0
	Fn13998(m, l0, 80, 786691, bF, bF)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	do = S
L:
	dp = 0
	bm = do
	bn = dp
	bo = b
	bp = b
	F = dp
t:
	Fn14404(m, bp)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	Fn14404(m, bo)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if F != 0 {
		goto M
	}
N:
	Fn14404(m, bm)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if bn == 0 {
		br = R
		bs = Q
		goto n
	}
	bt = 1
	goto o
K:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	et = *(*int32)(unsafe.Add(a, uint32(l0)+2640))
	y = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, es, et)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if y == 0 {
		goto O
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	ez = *(*int32)(unsafe.Add(a, uint32(x)+672))
	eA = m.G0
	z = eA - 32
	m.G0 = z
	if g == 0 {
		k = b
		goto h
	}
	if T == 0 {
		k = b
		goto h
	}
	if y == 0 {
		k = b
		goto h
	}
	i = Fn15082(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if i == 0 {
		k = b
		goto h
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = V - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if eC&4 != 0 {
		goto P
	}
	if V == 0 {
		goto Q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(eE+W<<2)))
	bZ = 0
	b0 = 16
	ai = int32(uint32(ah) >> (uint(b0) % 32))
	if ai != 0 {
		goto R
	}
	b1 = bZ
S:
	if ai != 0 {
		goto T
	}
	aj = ah
U:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto V
	}
	b2 = 0
W:
	if ak != 0 {
		goto X
	}
	al = aj
Y:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto Z
	}
	b3 = 0
aa:
	if am != 0 {
		goto ab
	}
	an = al
ac:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto ad
	}
	b4 = 0
ae:
	if ao != 0 {
		goto af
	}
	b5 = an
ag:
	ap = W<<5 | base.B2i32(ah != bZ) | b1 | b2 | b3 | b4 + base.B2i32(1 < uint32(b5))
u:
	eF = base.I32_div_s(ap+7, int32(8))
	B = Fn15905(m, eF, 8988507, 157)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if B == 0 {
		aP = b
		aQ = b
		goto v
	}
	H = Fn15101(m, ey, 9203405, ez)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if H == 0 {
		aP = b
		aQ = b
		goto v
	}
	eI = Fn15089(m, i, H)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 0 {
		j = b
		goto c
	}
	eK = Fn28022(m, T)
	a = m.M
	eL = Fn15090(m, i, T, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		j = b
		goto c
	}
	eN = Fn15090(m, i, 9159778, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		j = b
		goto c
	}
	eP = Fn28022(m, y)
	a = m.M
	eQ = Fn15090(m, i, y, eP)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		j = b
		goto c
	}
	eS = Fn15092(m, i, z, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS == 0 {
		j = b
		goto c
	}
	eU = Fn15089(m, i, H)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		j = b
		goto c
	}
	b6 = 0
	aq = Fn14403(m, g)
	a = m.M
	C = base.I32_div_s(aq+7, int32(8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b7 == b6 {
		goto ah
	}
	if uint32(aq+14) < 15 {
		goto ai
	}
	b8 = 1
	b9 = 0
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = 2
	ar = b9 - eW<<(uint(ca)%32)
	D = b9
	as = C
	cb = b6
aj:
	cc = 31
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+D&-4)))
	cd = 255
	ce = ar >> (uint(cc) % 32) & int32(uint32(eY)>>(uint(D<<3)%32)) & cd
	cf = ce + cb
	*(*uint8)(unsafe.Add(a, uint32(as+(B-b8)))) = uint8(cf)
	cg = 1
	ch = as - cg
	if ch != 0 {
		ar = ar + cg
		D = int32(uint32(D+(b8-b7<<(uint(ca)%32)))>>(uint(cc)%32)) + D
		as = ch
		cb = base.B2i32(uint32(cf&cd) < uint32(ce))
		goto aj
	}
ak:
	I = C
k:
	if I < 0 {
		j = b
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = au - 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if eZ&4 != 0 {
		goto al
	}
	if au == 0 {
		goto am
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(e1+av<<2)))
	cA = 0
	cB = 16
	aH = int32(uint32(aG) >> (uint(cB) % 32))
	if aH != 0 {
		goto an
	}
	cC = cA
ao:
	if aH != 0 {
		goto ap
	}
	aI = aG
aq:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto ar
	}
	cD = 0
as:
	if aJ != 0 {
		goto at
	}
	aK = aI
au:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto av
	}
	cE = 0
aw:
	if aL != 0 {
		goto ax
	}
	aM = aK
ay:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto az
	}
	cF = 0
aA:
	if aN != 0 {
		goto aB
	}
	cG = aM
aC:
	aO = av<<5 | base.B2i32(aG != cA) | cC | cD | cE | cF + base.B2i32(1 < uint32(cG))
w:
	e2 = base.I32_div_s(aO+7, int32(8))
	e3 = Fn15090(m, i, B, e2)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		j = b
		goto c
	}
	e5 = Fn15090(m, i, z, 20)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		j = b
		goto c
	}
	e7 = Fn15092(m, i, z, 0)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		j = b
		goto c
	}
	e9 = Fn14416(m, z, 20, 0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	j = e9
c:
	aP = H
	aQ = j
v:
	Fn15079(m, aP)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn15908(m, B, 8988507, 184)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	Fn15083(m, i)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	k = aQ
h:
	m.G0 = z + 32
	if k != 0 {
		goto aD
	}
aE:
	Fn15026(m)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	Fn15027(m, 8980164, 371, 8483438)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	aU = 0
	Fn13998(m, l0, 80, 786691, aU, aU)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bm = u
	bn = 0
	bo = k
	bp = aU
	F = y
	goto t
O:
	Fn15026(m)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	Fn15027(m, 8980164, 359, 8483438)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bG = 0
	Fn13998(m, l0, 80, 234, bG, bG)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	do = u
	goto L
P:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < bH {
		goto aF
	}
	bX = U
aG:
	if V != 0 {
		goto aH
	}
	bY = 0
aI:
	ap = bY
	goto u
aF:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	X = eD
	G = W
	bI = U
	bJ = bH
	bK = U
aJ:
	if G != 0 {
		goto aK
	}
	Y = -1
aL:
	bL = 0
	bM = 16
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = int32(uint32(Z) >> (uint(bM) % 32))
	if aa != 0 {
		goto aM
	}
	bN = bL
aN:
	bO = 0
	if aa != 0 {
		goto aO
	}
	ab = Z
aP:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto aQ
	}
	bP = bO
aR:
	if ac != 0 {
		goto aS
	}
	ad = ab
aT:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto aU
	}
	bQ = 0
aV:
	if ae != 0 {
		goto aW
	}
	af = ad
aX:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto aY
	}
	bR = 0
aZ:
	if ag != 0 {
		goto a0
	}
	bS = af
a1:
	if G != 0 {
		goto a2
	}
	bT = bN | base.B2i32(Z != bO) | bP | bQ | bR + base.B2i32(1 < uint32(bS))
a3:
	bU = (Y^-1)&32 + bI + bT
	bV = 1
	bW = bJ - bV
	if bW != 0 {
		X = X + 4
		G = G - bV
		bI = bU
		bJ = bW
		bK = Y
		goto aJ
	}
	bX = bU
	goto aG
aK:
	Y = bK
	goto aL
aM:
	bN = bM
	goto aN
aO:
	ab = aa
	goto aP
aQ:
	bP = 8
	goto aR
aS:
	ad = ac
	goto aT
aU:
	bQ = 4
	goto aV
aW:
	af = ae
	goto aX
aY:
	bR = 2
	goto aZ
a0:
	bS = ag
	goto a1
a2:
	bT = bL
	goto a3
aH:
	bY = bX
	goto aI
Q:
	ap = 0
	goto u
R:
	b1 = b0
	goto S
T:
	aj = ai
	goto U
V:
	b2 = 8
	goto W
X:
	al = ak
	goto Y
Z:
	b3 = 4
	goto aa
ab:
	an = am
	goto ac
ad:
	b4 = 2
	goto ae
af:
	b5 = ao
	goto ag
ah:
	if uint32(aq+14) < 15 {
		goto a4
	}
	if C == 0 {
		goto ak
	}
	base.MemoryFill(m, B, int32(0), C)
	I = C
	goto k
a4:
	I = 0
	goto k
ai:
	I = 0
	goto k
al:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < ci {
		goto a5
	}
	cy = at
a6:
	if au != 0 {
		goto a7
	}
	cz = 0
a8:
	aO = cz
	goto w
a5:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = e0
	J = av
	cj = at
	ck = ci
	cl = at
a9:
	if J != 0 {
		goto ba
	}
	ax = -1
bb:
	cm = 0
	cn = 16
	ay = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = int32(uint32(ay) >> (uint(cn) % 32))
	if az != 0 {
		goto bc
	}
	co = cm
bd:
	cp = 0
	if az != 0 {
		goto be
	}
	aA = ay
bf:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto bg
	}
	cq = cp
bh:
	if aB != 0 {
		goto bi
	}
	aC = aA
bj:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto bk
	}
	cr = 0
bl:
	if aD != 0 {
		goto bm
	}
	aE = aC
bn:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto bo
	}
	cs = 0
bp:
	if aF != 0 {
		goto bq
	}
	ct = aE
br:
	if J != 0 {
		goto bs
	}
	cu = co | base.B2i32(ay != cp) | cq | cr | cs + base.B2i32(1 < uint32(ct))
bt:
	cv = (ax^-1)&32 + cj + cu
	cw = 1
	cx = ck - cw
	if cx != 0 {
		aw = aw + 4
		J = J - cw
		cj = cv
		ck = cx
		cl = ax
		goto a9
	}
	cy = cv
	goto a6
ba:
	ax = cl
	goto bb
bc:
	co = cn
	goto bd
be:
	aA = az
	goto bf
bg:
	cq = 8
	goto bh
bi:
	aC = aB
	goto bj
bk:
	cr = 4
	goto bl
bm:
	aE = aD
	goto bn
bo:
	cs = 2
	goto bp
bq:
	ct = aF
	goto br
bs:
	cu = cm
	goto bt
a7:
	cz = cy
	goto a8
am:
	aO = 0
	goto w
an:
	cC = cB
	goto ao
ap:
	aI = aH
	goto aq
ar:
	cD = 8
	goto as
at:
	aK = aJ
	goto au
av:
	cE = 4
	goto aw
ax:
	aM = aL
	goto ay
az:
	cF = 2
	goto aA
aB:
	cG = aN
	goto aC
bu:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = aW - 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if fL&4 != 0 {
		goto bv
	}
	if aW == 0 {
		goto bw
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(fN+aX<<2)))
	c3 = 0
	c4 = 16
	a9 = int32(uint32(a8) >> (uint(c4) % 32))
	if a9 != 0 {
		goto bx
	}
	c5 = c3
by:
	if a9 != 0 {
		goto bz
	}
	ba = a8
bA:
	bb = int32(uint32(ba) >> 8)
	if bb != 0 {
		goto bB
	}
	c6 = 0
bC:
	if bb != 0 {
		goto bD
	}
	bc = ba
bE:
	bd = int32(uint32(bc) >> 4)
	if bd != 0 {
		goto bF
	}
	c7 = 0
bG:
	if bd != 0 {
		goto bH
	}
	be = bc
bI:
	bf = int32(uint32(be) >> 2)
	if bf != 0 {
		goto bJ
	}
	c8 = 0
bK:
	if bf != 0 {
		goto bL
	}
	c9 = be
bM:
	bg = aX<<5 | base.B2i32(a8 != c3) | c5 | c6 | c7 | c8 + base.B2i32(1 < uint32(c9))
x:
	da = base.I32_div_s(bg+7, int32(8))
	N = Fn15905(m, da, 8980164, 376)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if N == 0 {
		goto bN
	}
	db = 0
	bi = Fn14403(m, d)
	a = m.M
	bj = base.I32_div_s(bi+7, int32(8))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc == db {
		goto bO
	}
	if uint32(bi+14) < 15 {
		goto i
	}
	dd = 1
	de = 0
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = 2
	bk = de - fS<<(uint(df)%32)
	E = de
	bl = bj
	dg = db
bP:
	dh = 31
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+E&-4)))
	di = 255
	dj = bk >> (uint(dh) % 32) & int32(uint32(fU)>>(uint(E<<3)%32)) & di
	dk = dj + dg
	*(*uint8)(unsafe.Add(a, uint32(bl+(N-dd)))) = uint8(dk)
	dl = 1
	dm = bl - dl
	if dm != 0 {
		bk = bk + dl
		E = int32(uint32(E+(dd-dc<<(uint(df)%32)))>>(uint(dh)%32)) + E
		bl = dm
		dg = base.B2i32(uint32(dk&di) < uint32(dj))
		goto bP
	}
i:
	fV = Fn13451(m, l0, N, da, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dn = fV
bQ:
	bm = u
	bn = dn
	bo = k
	bp = d
	F = y
	goto t
aD:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+2664))
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	fe = *(*int32)(unsafe.Add(a, uint32(x)+672))
	c = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	if cJ == c {
		d = c
		goto f
	}
	if k == 0 {
		d = c
		goto f
	}
	if aR == 0 {
		d = c
		goto f
	}
	if v == 0 {
		d = c
		goto f
	}
	if cH == 0 {
		d = c
		goto f
	}
	if u == 0 {
		d = c
		goto f
	}
	w = Fn14379(m, cI)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if w == 0 {
		d = c
		goto f
	}
	s = Fn14407(m)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if s == 0 {
		goto y
	}
	e = Fn14407(m)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if e == 0 {
		goto y
	}
	h = Fn14407(m)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if h == 0 {
		goto bR
	}
	f = Fn14407(m)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if f == 0 {
		aS = e
		aT = h
		goto l
	}
	gc = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gd
	fk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fk&-4 | (fl&1 | 4) | 2
	fm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = fm | 4
	fn = Fn14397(m, s, aR, f, v, w)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn == 0 {
		goto bS
	}
	r = Fn16506(m, v, aR, v, cI, fe)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if r == 0 {
		goto bT
	}
	fq = Fn14458(m, e, s, r, v, w)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	fs = Fn14455(m, s, cH, e, v, w)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if fs == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	fu = Fn14480(m, h, u, f, w)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	fw = Fn14447(m, e, cJ, h)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	K = Fn14407(m)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if K == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	fz = Fn14397(m, K, s, e, v, w)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz != 0 {
		goto bU
	}
	Fn14406(m, K)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	l = r
	n = c
	o = e
	p = f
	q = h
d:
	Fn14383(m, w)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	Fn14406(m, p)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	Fn14404(m, s)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn14404(m, o)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Fn14404(m, q)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	Fn14406(m, l)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	d = n
f:
	if d != 0 {
		goto bu
	}
	goto aE
l:
	cK = 0
	l = cK
	n = c
	o = aS
	p = cK
	q = aT
	goto d
y:
	aS = 0
	aT = c
	goto l
bR:
	aS = e
	aT = 0
	goto l
bS:
	l = 0
	n = c
	o = e
	p = f
	q = h
	goto d
bT:
	l = 0
	n = c
	o = e
	p = f
	q = h
	goto d
bU:
	l = r
	n = K
	o = e
	p = f
	q = h
	goto d
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cL {
		goto bV
	}
	c1 = aV
bW:
	if aW != 0 {
		goto bX
	}
	c2 = 0
bY:
	bg = c2
	goto x
bV:
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = fM
	L = aX
	cM = aV
	cN = cL
	cO = aV
bZ:
	if L != 0 {
		goto b0
	}
	aZ = -1
b1:
	cP = 0
	cQ = 16
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	a1 = int32(uint32(a0) >> (uint(cQ) % 32))
	if a1 != 0 {
		goto b2
	}
	cR = cP
b3:
	cS = 0
	if a1 != 0 {
		goto b4
	}
	a2 = a0
b5:
	a3 = int32(uint32(a2) >> 8)
	if a3 != 0 {
		goto b6
	}
	cT = cS
b7:
	if a3 != 0 {
		goto b8
	}
	a4 = a2
b9:
	a5 = int32(uint32(a4) >> 4)
	if a5 != 0 {
		goto ca
	}
	cU = 0
cb:
	if a5 != 0 {
		goto cc
	}
	a6 = a4
cd:
	a7 = int32(uint32(a6) >> 2)
	if a7 != 0 {
		goto ce
	}
	cV = 0
cf:
	if a7 != 0 {
		goto cg
	}
	cW = a6
ch:
	if L != 0 {
		goto ci
	}
	cX = cR | base.B2i32(a0 != cS) | cT | cU | cV + base.B2i32(1 < uint32(cW))
cj:
	cY = (aZ^-1)&32 + cM + cX
	cZ = 1
	c0 = cN - cZ
	if c0 != 0 {
		aY = aY + 4
		L = L - cZ
		cM = cY
		cN = c0
		cO = aZ
		goto bZ
	}
	c1 = cY
	goto bW
b0:
	aZ = cO
	goto b1
b2:
	cR = cQ
	goto b3
b4:
	a2 = a1
	goto b5
b6:
	cT = 8
	goto b7
b8:
	a4 = a3
	goto b9
ca:
	cU = 4
	goto cb
cc:
	a6 = a5
	goto cd
ce:
	cV = 2
	goto cf
cg:
	cW = a7
	goto ch
ci:
	cX = cP
	goto cj
bX:
	c2 = c1
	goto bY
bw:
	bg = 0
	goto x
bx:
	c5 = c4
	goto by
bz:
	ba = a9
	goto bA
bB:
	c6 = 8
	goto bC
bD:
	bc = bb
	goto bE
bF:
	c7 = 4
	goto bG
bH:
	be = bd
	goto bI
bJ:
	c8 = 2
	goto bK
bL:
	c9 = bf
	goto bM
bN:
	Fn15026(m)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	Fn15027(m, 8980164, 377, 8483438)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bh = 0
	Fn13998(m, l0, 80, 524303, bh, bh)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dn = bh
	goto bQ
bO:
	if uint32(bi+14) < 15 {
		goto i
	}
	if bj == 0 {
		goto i
	}
	base.MemoryFill(m, N, int32(0), bj)
	goto i
M:
	fZ = Fn28022(m, F)
	a = m.M
	Fn15910(m, F, fZ, 8980164, 387)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto N
m:
	dq = 1
	f5 = Fn13451(m, l0, R, Q, dq)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 != 0 {
		bt = dq
		goto o
	}
	dr = 0
	br = dr
	bs = dr
	goto n
}
func Fn14397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, db, dc, dd, bl, de, df, dg, dh, di, dj, bm, dk, dl, dm, dn int32
	var bn, do, dp, dq, dr, bo, ds, dt, bp, du, dv, dw, dx, dy, k, X int32
	var Y, Z, dz, bq, dA, aa, H, br, bs, bt, ab, bu, bv, ac, ad, bw int32
	var bx, ae, af, by, ag, ah, bz, ai, aj, bA, bB, bC, bD, bE, bF, bG int32
	var bH, dB, ak, bI, bJ, al, bK, am, an, bL, ao, ap, bM, aq, ar, bN int32
	var bO, v, as, dC, dD, dE, bP, bQ, dF, dG, bR, dH, bS, dI, bT, dJ int32
	var b, dK, dL, dM, bU, i, w, I, at, bV, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, bW, bX, x, bY, bZ, dV, dW, j, y, z, b0, b1, A, au int32
	var b2, dX, dY, dZ, av, b3, d0, d1, d2, d3, d4, d5, b4, d6, d7, o int32
	var B, r, C, d8, d9, ea, eb, D, b5, ec, ed, ee, ef, aw, eg, eh int32
	var ei, ej, d, e, ek, b6, el, b7, ax, em, J, b8, K, ay, az, b9 int32
	var ca, en, eo, aA, aB, aC, cb, ep, eq, aD, er, es, cc, cd, s, et int32
	var eu, p, ev, g, ew, ex, ey, ez, eA, ce, eB, aE, aF, aG, eC, cf int32
	var eD, aH, L, cg, ch, ci, aI, cj, ck, aJ, aK, cl, cm, aL, aM, cn int32
	var aN, aO, co, aP, aQ, cp, cq, cr, cs, ct, cu, cv, cw, eE, aR, cx int32
	var cy, aS, cz, aT, aU, cA, aV, aW, cB, aX, aY, cC, cD, l, N, eF int32
	var eG, eH, cE, cF, eI, eJ, h, cG, aZ, eK, E, eL, t, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, cH, F, eX, eY, a0, a1, cI, a2 int32
	var eZ, e0, e1, e2, a3, a4, e3, e4, e5, G, cJ, e6, e7, a5, cK, cL int32
	var cM, a6, q, a7, cN, e8, e9, fa, a8, O, cO, u, P, Q, R, a9 int32
	var cP, fb, fc, fd, S, ba, bb, cQ, cR, cS, cT, bc, cU, fe, ff, bd int32
	var cV, fg, fh, cW, fi, fj, fk, cX, cY, f, cZ, fl, c0, be, fm, T int32
	var c1, U, bf, bg, c2, c3, fn, fo, bh, bi, bj, c4, fp, fq, bk, fr int32
	var fs, c5, c6, V, ft, fu, fv, fw, W int32
	var c7, c8, c9, n, da int64
	c = 0
	db = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if db <= c {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l3)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bl = dd & 1
D:
	if bl != 0 {
		goto E
	}
	p = 0
	ev = m.G0
	g = ev - 192
	m.G0 = g
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ew&4 != 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ex&4 != 0 {
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ey&4 == 0 {
		goto F
	}
h:
	Fn15026(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn15027(m, 8979988, 183, 8630549)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ce = 0
	Fn15028(m, 3, 786689, ce, ce)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	W = p
f:
	m.G0 = g + 192
	return W
C:
	bl = 0
	goto D
E:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if de != 1 {
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if df != 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dg&4 != 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dh&4 != 0 {
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if di&4 != 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dk&4 == 0 {
		goto G
	}
H:
	Fn15026(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn15027(m, 8979988, 1188, 8878555)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bn = 0
	Fn15028(m, 3, 786689, bn, bn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	s = 0
e:
	return s
d:
	et = Fn14398(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	return et
I:
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dp <= 0 {
		goto J
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bo = dr & 1
K:
	if bo == 0 {
		goto L
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dv == 1 {
		goto M
	}
	k = bm
N:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Z = Y - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dz&4 != 0 {
		goto O
	}
	if Y == 0 {
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(dB+Z<<2)))
	bI = 0
	bJ = 16
	al = int32(uint32(ak) >> (uint(bJ) % 32))
	if al != 0 {
		goto Q
	}
	bK = bI
R:
	if al != 0 {
		goto S
	}
	am = ak
T:
	an = int32(uint32(am) >> 8)
	if an != 0 {
		goto U
	}
	bL = 0
V:
	if an != 0 {
		goto W
	}
	ao = am
X:
	ap = int32(uint32(ao) >> 4)
	if ap != 0 {
		goto Y
	}
	bM = 0
Z:
	if ap != 0 {
		goto aa
	}
	aq = ao
ab:
	ar = int32(uint32(aq) >> 2)
	if ar != 0 {
		goto ac
	}
	bN = 0
ad:
	if ar != 0 {
		goto ae
	}
	bO = aq
af:
	v = Z<<5 | base.B2i32(ak != bI) | bK | bL | bM | bN + base.B2i32(1 < uint32(bO))
i:
	if v == 0 {
		goto ag
	}
	if k == 0 {
		goto ah
	}
	Fn14384(m, l4)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bS = Fn14386(m, l4)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bT = Fn14386(m, l4)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if bT == 0 {
		d = c
		e = c
		goto b
	}
	b = Fn14471(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if b == 0 {
		goto ai
	}
	dL = Fn14473(m, b, l3, l4)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		d = b
		e = c
		goto b
	}
	if 2 <= v {
		goto aj
	}
	if k == 1 {
		goto j
	}
	D = bS
	b5 = k
ak:
	ec = Fn14415(m, D, b5)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		d = b
		e = c
		goto b
	}
	ee = Fn14441(m, D, D, b, l4)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		d = b
		e = c
		goto b
	}
	aw = D
k:
	eg = Fn14468(m, l0, aw, b, l4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg != 0 {
		goto l
	}
	d = b
	e = c
b:
	Fn14472(m, d)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if l4 != 0 {
		goto al
	}
m:
	s = e
	goto e
G:
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if dl&4 == 0 {
		goto I
	}
	goto H
a:
	return 0
J:
	bo = 0
	goto K
L:
	Fn15026(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn15027(m, 8979988, 1196, 8878555)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bp = 0
	Fn15028(m, 3, 102, bp, bp)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	s = 0
	goto e
M:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = base.I32_rem_u_s(bm, dx)
	k = dy
	goto N
O:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bq {
		goto am
	}
	bG = X
an:
	if Y != 0 {
		goto ao
	}
	bH = 0
ap:
	v = bH
	goto i
am:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = dA
	H = Z
	br = X
	bs = bq
	bt = X
aq:
	if H != 0 {
		goto ar
	}
	ab = -1
as:
	bu = 0
	bv = 16
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = int32(uint32(ac) >> (uint(bv) % 32))
	if ad != 0 {
		goto at
	}
	bw = bu
au:
	bx = 0
	if ad != 0 {
		goto av
	}
	ae = ac
aw:
	af = int32(uint32(ae) >> 8)
	if af != 0 {
		goto ax
	}
	by = bx
ay:
	if af != 0 {
		goto az
	}
	ag = ae
aA:
	ah = int32(uint32(ag) >> 4)
	if ah != 0 {
		goto aB
	}
	bz = 0
aC:
	if ah != 0 {
		goto aD
	}
	ai = ag
aE:
	aj = int32(uint32(ai) >> 2)
	if aj != 0 {
		goto aF
	}
	bA = 0
aG:
	if aj != 0 {
		goto aH
	}
	bB = ai
aI:
	if H != 0 {
		goto aJ
	}
	bC = bw | base.B2i32(ac != bx) | by | bz | bA + base.B2i32(1 < uint32(bB))
aK:
	bD = (ab^-1)&32 + br + bC
	bE = 1
	bF = bs - bE
	if bF != 0 {
		aa = aa + 4
		H = H - bE
		br = bD
		bs = bF
		bt = ab
		goto aq
	}
	bG = bD
	goto an
ar:
	ab = bt
	goto as
at:
	bw = bv
	goto au
av:
	ae = ad
	goto aw
ax:
	by = 8
	goto ay
az:
	ag = af
	goto aA
aB:
	bz = 4
	goto aC
aD:
	ai = ah
	goto aE
aF:
	bA = 2
	goto aG
aH:
	bB = aj
	goto aI
aJ:
	bC = bu
	goto aK
ao:
	bH = bG
	goto ap
P:
	v = 0
	goto i
Q:
	bK = bJ
	goto R
S:
	am = al
	goto T
U:
	bL = 8
	goto V
W:
	ao = an
	goto X
Y:
	bM = 4
	goto Z
aa:
	aq = ap
	goto ab
ac:
	bN = 2
	goto ad
ae:
	bO = ar
	goto af
ag:
	as = 1
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dC == as {
		goto aL
	}
aM:
	bP = 0
aN:
	if bP != 0 {
		goto aO
	}
	dF = Fn14415(m, l0, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	s = dF
	goto e
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(l3)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE == as {
		bP = as
		goto aN
	}
	goto aM
aO:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bQ
	s = 1
	goto e
ah:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bR
	s = 1
	goto e
ai:
	d = 0
	e = c
	goto b
l:
	d = b
	e = 1
	goto b
j:
	ei = Fn14415(m, l0, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		d = b
		e = c
		goto b
	}
	goto l
aj:
	bU = 1
	i = bS
	w = bT
	I = k
	at = bU
	bV = v - bU
aP:
	c7 = base.I64_extend_i32_u(I)
	c8 = c7 * c7
	if int64(uint64(c8)>>32) != 0 {
		goto aQ
	}
	bW = base.I32_wrap_i64(c8)
	if at == 0 {
		bX = bW
		goto n
	}
	j = i
	y = w
	z = bW
	b0 = 1
	b1 = 0
aR:
	A = bV - 1
	au = 0
	if A < au {
		av = au
		goto o
	}
	b2 = int32(uint32(A) >> 5)
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dX <= b2 {
		av = au
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+b2<<2)))
	av = int32(uint32(dZ)>>(uint(A)%32)) & 1
o:
	if av != 0 {
		goto aS
	}
	b3 = z
aT:
	o = j
	B = y
	r = b3
	C = b0
p:
	if 0 < A {
		i = o
		w = B
		I = r
		at = C
		bV = A
		goto aP
	}
	if r != 1 {
		goto aU
	}
	if C == 0 {
		aw = o
		goto k
	}
	goto j
q:
	dV = Fn14465(m, x, x, x, b, l4)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		d = b
		e = c
		goto b
	}
	j = x
	y = bY
	z = bZ
	b0 = 0
	b1 = 1
	goto aR
n:
	x = i
	bY = w
	bZ = bX
	goto q
aV:
	bX = 1
	goto n
aQ:
	if at != 0 {
		goto aW
	}
	dR = Fn14498(m, i, I)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		d = b
		e = c
		goto b
	}
	dT = Fn14396(m, 0, w, i, l3, l4)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		d = b
		e = c
		goto b
	}
	x = w
	bY = i
	bZ = 1
	goto q
aW:
	dN = Fn14415(m, i, I)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		d = b
		e = c
		goto b
	}
	dP = Fn14441(m, i, i, b, l4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto aV
	}
	d = b
	e = c
	goto b
aX:
	if b1 == 0 {
		goto aY
	}
	d4 = Fn14498(m, j, z)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 == 0 {
		d = b
		e = c
		goto b
	}
	b4 = 0
	d6 = Fn14396(m, b4, y, j, l3, l4)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 0 {
		o = y
		B = j
		r = k
		C = b4
		goto p
	}
	d = b
	e = c
	goto b
aS:
	c9 = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(z)
	if base.I32_wrap_i64(int64(uint64(c9)>>32)) != 0 {
		goto aX
	}
	b3 = base.I32_wrap_i64(c9)
	goto aT
aY:
	d0 = Fn14415(m, j, z)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		d = b
		e = c
		goto b
	}
	d2 = Fn14441(m, j, j, b, l4)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		o = j
		B = y
		r = k
		C = 0
		goto p
	}
	d = b
	e = c
	goto b
aU:
	if C != 0 {
		goto aZ
	}
	d8 = Fn14498(m, o, r)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		d = b
		e = c
		goto b
	}
	ea = Fn14396(m, 0, B, o, l3, l4)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		aw = B
		goto k
	}
	d = b
	e = c
	goto b
aZ:
	D = o
	b5 = r
	goto ak
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if b6 != 0 {
		goto a0
	}
	el = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	b7 = el - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = b7
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	em = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	J = *(*int32)(unsafe.Add(a, uint32(em+b7<<2)))
	if uint32(ax) <= uint32(J) {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	K = ax - J
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = b8 - K
	ay = 1
	az = (b8 - ay) & 15
	if K&ay == 0 {
		aA = K
		aB = az
		goto s
	}
	b9 = 1
	ca = K - b9
	if az != 0 {
		aA = ca
		aB = az - b9
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eo
	aA = ca
	aB = 15
s:
	if ax == J+ay {
		goto r
	}
	aC = aB
	cb = aA
a1:
	if aC == 0 {
		goto a2
	}
	aD = aC - 1
a3:
	if aD != 0 {
		goto a4
	}
	er = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = es
	cc = 15
a5:
	cd = cb - 2
	if cd != 0 {
		aC = cc
		cb = cd
		goto a1
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = J
	goto m
a0:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = b6 - 1
	goto m
a2:
	ep = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eq
	aD = 15
	goto a3
a4:
	cc = aD - 1
	goto a5
F:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = aF - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eC&4 != 0 {
		goto a6
	}
	if aF == 0 {
		goto a7
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(eE+aG<<2)))
	cx = 0
	cy = 16
	aS = int32(uint32(aR) >> (uint(cy) % 32))
	if aS != 0 {
		goto a8
	}
	cz = cx
a9:
	if aS != 0 {
		goto ba
	}
	aT = aR
bb:
	aU = int32(uint32(aT) >> 8)
	if aU != 0 {
		goto bc
	}
	cA = 0
bd:
	if aU != 0 {
		goto be
	}
	aV = aT
bf:
	aW = int32(uint32(aV) >> 4)
	if aW != 0 {
		goto bg
	}
	cB = 0
bh:
	if aW != 0 {
		goto bi
	}
	aX = aV
bj:
	aY = int32(uint32(aX) >> 2)
	if aY != 0 {
		goto bk
	}
	cC = 0
bl:
	if aY != 0 {
		goto bm
	}
	cD = aX
bn:
	l = aG<<5 | base.B2i32(aR != cx) | cz | cA | cB | cC + base.B2i32(1 < uint32(cD))
t:
	if l == 0 {
		goto bo
	}
	h = g + 12
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cG
	n = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cG
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	aZ = g + 32
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	da = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(aZ))) = da
	Fn14384(m, l4)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	E = Fn14386(m, l4)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	t = Fn14386(m, l4)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = t
	if t == 0 {
		f = p
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if eN != 0 {
		goto bp
	}
	eQ = Fn14482(m, g+12, l3)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if 0 < eQ {
		goto u
	}
	f = p
c:
	if l4 != 0 {
		goto bq
	}
v:
	V = g + 12
	if V == 0 {
		goto w
	}
	Fn14406(m, V)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	Fn14406(m, g+32)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+48)))
	if fv&1 == 0 {
		goto w
	}
	Fn15908(m, V, 8980315, 40)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
w:
	W = f
	goto f
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < cf {
		goto br
	}
	cv = aE
bs:
	if aF != 0 {
		goto bt
	}
	cw = 0
bu:
	l = cw
	goto t
br:
	eD = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = eD
	L = aG
	cg = aE
	ch = cf
	ci = aE
bv:
	if L != 0 {
		goto bw
	}
	aI = -1
bx:
	cj = 0
	ck = 16
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	aK = int32(uint32(aJ) >> (uint(ck) % 32))
	if aK != 0 {
		goto by
	}
	cl = cj
bz:
	cm = 0
	if aK != 0 {
		goto bA
	}
	aL = aJ
bB:
	aM = int32(uint32(aL) >> 8)
	if aM != 0 {
		goto bC
	}
	cn = cm
bD:
	if aM != 0 {
		goto bE
	}
	aN = aL
bF:
	aO = int32(uint32(aN) >> 4)
	if aO != 0 {
		goto bG
	}
	co = 0
bH:
	if aO != 0 {
		goto bI
	}
	aP = aN
bJ:
	aQ = int32(uint32(aP) >> 2)
	if aQ != 0 {
		goto bK
	}
	cp = 0
bL:
	if aQ != 0 {
		goto bM
	}
	cq = aP
bN:
	if L != 0 {
		goto bO
	}
	cr = cl | base.B2i32(aJ != cm) | cn | co | cp + base.B2i32(1 < uint32(cq))
bP:
	cs = (aI^-1)&32 + cg + cr
	ct = 1
	cu = ch - ct
	if cu != 0 {
		aH = aH + 4
		L = L - ct
		cg = cs
		ch = cu
		ci = aI
		goto bv
	}
	cv = cs
	goto bs
bw:
	aI = ci
	goto bx
by:
	cl = ck
	goto bz
bA:
	aL = aK
	goto bB
bC:
	cn = 8
	goto bD
bE:
	aN = aM
	goto bF
bG:
	co = 4
	goto bH
bI:
	aP = aO
	goto bJ
bK:
	cp = 2
	goto bL
bM:
	cq = aQ
	goto bN
bO:
	cr = cj
	goto bP
bt:
	cw = cv
	goto bu
a7:
	l = 0
	goto t
a8:
	cz = cy
	goto a9
ba:
	aT = aS
	goto bb
bc:
	cA = 8
	goto bd
be:
	aV = aU
	goto bf
bg:
	cB = 4
	goto bh
bi:
	aX = aW
	goto bj
bk:
	cC = 2
	goto bl
bm:
	cD = aY
	goto bn
bo:
	N = 1
	eF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eF == N {
		goto bQ
	}
bR:
	cE = 0
bS:
	if cE != 0 {
		goto bT
	}
	eI = Fn14415(m, l0, 1)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	W = eI
	goto f
bQ:
	eG = *(*int32)(unsafe.Add(a, uint32(l3)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if eH == N {
		cE = N
		goto bS
	}
	goto bR
bT:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cF
	W = N
	goto f
u:
	eU = Fn14451(m, t, l1, l3, l4)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		f = p
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eW == 0 {
		goto bU
	}
	if 671 < l {
		F = 6
		goto g
	}
	if 239 < l {
		F = 5
		goto g
	}
	if 79 < l {
		F = 4
		goto g
	}
	if l < 24 {
		a3 = 1
		goto bV
	}
	F = 3
g:
	eX = Fn14483(m, E, t, t, g+12, l4)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		f = p
		goto c
	}
	a0 = 2
	a1 = g - -64
bW:
	cI = a1 + 4
	a2 = Fn14386(m, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = a2
	if a2 == 0 {
		goto bX
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	e1 = Fn14483(m, a2, e0, E, g+12, l4)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 0 {
		goto bY
	}
	if int32(uint32(a0)>>(uint(F-1)%32)) == 0 {
		a0 = a0 + 1
		a1 = cI
		goto bW
	}
	a3 = F
bV:
	if l2 == l0 {
		goto bZ
	}
	G = l2
b0:
	cJ = 0
	e6 = Fn14415(m, l0, 1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		f = cJ
		goto c
	}
	a5 = l - 1
	cK = cJ
b1:
	cL = 1
	cM = cK & cL
	a6 = a5 - cL
	q = a5
b2:
	a7 = 0
	if q < a7 {
		a8 = a7
		goto x
	}
	cN = int32(uint32(q) >> 5)
	e8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if e8 <= cN {
		a8 = a7
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(G)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+cN<<2)))
	a8 = int32(uint32(fa)>>(uint(q)%32)) & 1
x:
	if a8 != 0 {
		goto b3
	}
	if cM != 0 {
		goto b4
	}
b5:
	bd = 1
	if q == 0 {
		f = bd
		goto c
	}
	a6 = a6 - bd
	q = q - bd
	goto b2
b6:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	eS = Fn14482(m, g+12, E)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS <= 0 {
		f = p
		goto c
	}
	goto u
bp:
	eO = Fn14411(m, E, l3)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO != 0 {
		goto b6
	}
	f = p
	goto c
bU:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cH
	f = 1
	goto c
bZ:
	a4 = Fn14386(m, l4)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if a4 == 0 {
		goto b7
	}
	e4 = Fn14411(m, a4, l2)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 != 0 {
		G = a4
		goto b0
	}
	f = 0
	goto c
bY:
	f = 0
	goto c
bX:
	f = 0
	goto c
b7:
	f = 0
	goto c
b8:
	f = cX
	goto c
y:
	fi = *(*int32)(unsafe.Add(a, uint32(g - -64 + cU<<2)))
	fj = Fn14483(m, l0, l0, fi, g+12, l4)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto b9
	}
	cX = 1
	cY = q + (bc ^ -1)
	if 0 <= cY {
		a5 = cY
		cK = cX
		goto b1
	}
	goto b8
ca:
	cV = bc + 1
cb:
	fg = Fn14483(m, l0, l0, l0, g+12, l4)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg != 0 {
		goto cc
	}
	f = 0
	goto c
cd:
	f = 0
	goto c
b3:
	O = 0
	if base.B2i32(uint32(a3) < 2) == O {
		goto ce
	}
	bc = O
	cU = O
cf:
	if cM == 0 {
		goto y
	}
	goto ca
ce:
	cO = 1
	u = a6
	P = O
	Q = cO
	R = cO
cg:
	if 0 <= u {
		goto ch
	}
	cS = P
	cT = R
ci:
	bc = cS
	cU = cT >> 1
	goto cf
ch:
	a9 = 0
	if u < a9 {
		S = a9
		goto z
	}
	cP = int32(uint32(u) >> 5)
	fb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if fb <= cP {
		S = a9
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(G)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+cP<<2)))
	S = int32(uint32(fd)>>(uint(u)%32)) & 1
z:
	if S != 0 {
		goto cj
	}
	ba = R
ck:
	if S != 0 {
		goto cl
	}
	bb = P
cm:
	cQ = 1
	cR = Q + cQ
	if a3 != cR {
		u = u - cQ
		P = bb
		Q = cR
		R = ba
		goto cg
	}
	cS = bb
	cT = ba
	goto ci
cj:
	ba = int32(int64(R<<(uint(Q-P)%32)) | int64(int32(1)))
	goto ck
cl:
	bb = Q
	goto cm
b4:
	fe = Fn14483(m, l0, l0, l0, g+12, l4)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto cd
	}
	goto b5
cc:
	cW = cV - 1
	if cW != 0 {
		cV = cW
		goto cb
	}
	goto y
b9:
	f = 0
	goto c
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if cZ != 0 {
		goto cn
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	c0 = fl - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = c0
	be = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	T = *(*int32)(unsafe.Add(a, uint32(fm+c0<<2)))
	if uint32(be) <= uint32(T) {
		goto A
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	U = be - T
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = c1 - U
	bf = 1
	bg = (c1 - bf) & 15
	if U&bf == 0 {
		bh = U
		bi = bg
		goto B
	}
	c2 = 1
	c3 = U - c2
	if bg != 0 {
		bh = c3
		bi = bg - c2
		goto B
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fo
	bh = c3
	bi = 15
B:
	if be == T+bf {
		goto A
	}
	bj = bi
	c4 = bh
co:
	if bj == 0 {
		goto cp
	}
	bk = bj - 1
cq:
	if bk != 0 {
		goto cr
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fs
	c5 = 15
cs:
	c6 = c4 - 2
	if c6 != 0 {
		bj = c5
		c4 = c6
		goto co
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = T
	goto v
cn:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = cZ - 1
	goto v
cp:
	fp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fq
	bk = 15
	goto cq
cr:
	c5 = bk - 1
	goto cs
}
func Fn15427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ca, b, cb, ah, cc, ai, s, d, aj, cd, ce, F, A, G, cf, ak int32
	var cg, al, am, o, ch, p, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, t, e, r, H, y, B, az, C, D, ci, aA, cj, aB, aC int32
	var ck, aD, aE, cl, aF, I, cm, J, aG, aH, K, L, aI, z, aJ, E int32
	var aK, cn, N, co, cp, aL, cq, aM, cr, cs, O, aN, aO, n, ct, aP int32
	var u, v, aQ, cu, cv int32
	var cw, cx, aR, cy, cz, q, aS, cA, cB, aT, cC, cD, aU, cE, cF, aV int64
	var cG, cH, aW, cI, cJ, aX, cK, cL, aY, cM, cN, aZ, cO, cP, a0, cQ int64
	var cR, a1, cS, cT, a2, cU, cV, a3, a4, cW, a5, cX, a6, a7, a8, a9 int64
	var ba, c, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, cY, cZ, w, P, c0, c1, Q, c2 int64
	var c3, R, c4, c5, S, c6, c7, bx, c8, c9, T, da, db, U, dc, dd int64
	var f, g, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, de, df int64
	var h, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, V, dw, dx, W, dy, dz, X, dA, dB, Y, dC, dD, bK, dE, dF int64
	var Z, dG, dH, aa, dI, dJ, i, j, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, dK, dL, x, ab, dM, dN, ac, dO, dP, ad, dQ, dR int64
	var ae, dS, dT, bX, dU, dV, af, dW, dX, ag, dY, dZ, k, l, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, d0, d1, d2, d3, d4, d5 int64
	var d6, d7 int64
	_, _ = cb, ct
	ca = m.G0
	b = ca - 336
	m.G0 = b
	cb = 23439312
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, _consts[97]))
	ai = ah + cc
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	cw = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	aR = cw + (cx + base.I64_extend_i32_u(base.B2i32(uint32(ai) < uint32(ah))))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aR)
	cy = int64(*(*uint32)(unsafe.Add(a, _consts[99])))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	q = 32
	aS = cy + (cz + int64(uint64(aR)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aS)
	cA = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	aT = cA + (cB + int64(uint64(aS)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aT)
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	aU = cC + (cD + int64(uint64(aT)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aU)
	cE = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	aV = cE + (cF + int64(uint64(aU)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aV)
	cG = int64(*(*uint32)(unsafe.Add(a, _consts[103])))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	aW = cG + (cH + int64(uint64(aV)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aW)
	cI = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	aX = cI + (cJ + int64(uint64(aW)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aX)
	cK = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	aY = cK + (cL + int64(uint64(aX)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aY)
	cM = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	aZ = cM + (cN + int64(uint64(aY)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aZ)
	cO = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+40)))
	a0 = cO + (cP + int64(uint64(aZ)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(a0)
	cQ = int64(*(*uint32)(unsafe.Add(a, _consts[108])))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	a1 = cQ + (cR + int64(uint64(a0)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(a1)
	cS = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+48)))
	a2 = cS + (cT + int64(uint64(a1)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(a2)
	cU = int64(*(*uint32)(unsafe.Add(a, _consts[110])))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	a3 = cU + (cV + int64(uint64(a2)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(a3)
	Fn15421(m, b, b, 23417424, base.I32_wrap_i64(int64(uint64(a3)>>(uint(q)%64))))
	a = m.M
	s = l0 + 128
	d = l0 - -64
	aj = 0
	cd = m.G0
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	F = aj - ce&1
	*(*int32)(unsafe.Add(a, uint32(cd-16)+12)) = F
	A = aj
	a4 = 0
b:
	G = b + A
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	a5 = base.I64_extend_i32_u(cf&F) + (a4 + cW)
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(a5)
	ak = G + 4
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112])))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	a6 = 32
	a7 = base.I64_extend_i32_u(cg&F) + (cX + int64(uint64(a5)>>(uint(a6)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(a7)
	a8 = int64(uint64(a7) >> (uint(a6) % 64))
	al = A + 8
	if al != 56 {
		A = al
		a4 = a8
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 31
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = am<<(uint(o)%32) | int32(uint32(ch)>>(uint(p)%32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an<<(uint(o)%32) | int32(uint32(ao)>>(uint(p)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao<<(uint(o)%32) | int32(uint32(am)>>(uint(p)%32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap<<(uint(o)%32) | int32(uint32(an)>>(uint(p)%32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq<<(uint(o)%32) | int32(uint32(ap)>>(uint(p)%32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar<<(uint(o)%32) | int32(uint32(aq)>>(uint(p)%32))
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as<<(uint(o)%32) | int32(uint32(ar)>>(uint(p)%32))
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at<<(uint(o)%32) | int32(uint32(as)>>(uint(p)%32))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au<<(uint(o)%32) | int32(uint32(at)>>(uint(p)%32))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av<<(uint(o)%32) | int32(uint32(au)>>(uint(p)%32))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw<<(uint(o)%32) | int32(uint32(av)>>(uint(p)%32))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax<<(uint(o)%32) | int32(uint32(aw)>>(uint(p)%32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(a8)<<(uint(o)%32) | int32(uint32(ay)>>(uint(p)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay<<(uint(o)%32) | int32(uint32(ax)>>(uint(p)%32))
	t = b + 192
	e = b + 128
	r = 18
c:
	if r != 18 {
		goto d
	}
e:
	H = r - 1
	y = 0
f:
	B = y * 90
	az = B + (r + 53)
	C = 3
	D = 536870908
	ci = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(az)>>(uint(C)%32))&D)))
	aA = B + (r + 35)
	cj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aA)>>(uint(C)%32))&D)))
	aB = 2
	aC = B + (r + 17)
	ck = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aC)>>(uint(C)%32))&D)))
	aD = 1
	aE = B + H
	cl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aE)>>(uint(C)%32))&D)))
	aF = int32(uint32(ci)>>(uint(az)%32))<<(uint(C)%32)&8 | (int32(uint32(cj)>>(uint(aA)%32))<<(uint(aB)%32)&4 | (int32(uint32(ck)>>(uint(aC)%32))<<(uint(aD)%32)&aB | int32(uint32(cl)>>(uint(aE)%32))&aD))
	I = B + (r + 71)
	if uint32(I) <= 445 {
		goto g
	}
	J = aF
h:
	aG = 0
	base.MemoryFill(m, b - -64, aG, int32(192))
	aH = int32(uint32(J)>>4) - 1
	K = l1 + y*3072
	L = (aH ^ J) & 15
	aI = aG
i:
	if L != 0 {
		goto j
	}
	z = 255
k:
	aJ = z ^ -1
	E = 0
l:
	aK = E + K
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	N = b - -64 + E
	co = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cp = co | z&cn
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aJ
	aL = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aJ
	aM = N + aL
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cs = cr | cq&z
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cs)
	O = E + 2
	if O != 192 {
		E = O
		goto l
	}
	aN = 1
	aO = aI + aN
	if aO != 16 {
		K = O + K
		L = L - aN
		aI = aO
		goto i
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+64))
	c = base.I64_extend_i32_s(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bb = c & (ba ^ a9)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9 ^ bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba ^ bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	be = c & (bd ^ bc)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc ^ be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd ^ be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bh = c & (bg ^ bf)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg ^ bh
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf ^ bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+152))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bk = c & (bj ^ bi)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi ^ bk
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj ^ bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bn = c & (bm ^ bl)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl ^ bn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm ^ bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bq = c & (bp ^ bo)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo ^ bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp ^ bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bt = c & (bs ^ br)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br ^ bt
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs ^ bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bw = c & (bv ^ bu)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu ^ bw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv ^ bw
	n = b + 256
	ct = 23439248
	cY = *(*int64)(unsafe.Add(a, _consts[113]))
	cZ = *(*int64)(unsafe.Add(a, uint32(t)))
	w = 144115188075855870
	P = cY - cZ + w
	*(*int64)(unsafe.Add(a, uint32(n))) = P
	c0 = *(*int64)(unsafe.Add(a, _consts[114]))
	c1 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	Q = c0 - c1 + w
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Q
	c2 = *(*int64)(unsafe.Add(a, _consts[115]))
	c3 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	R = c2 - c3 + w
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = R
	c4 = *(*int64)(unsafe.Add(a, _consts[116]))
	c5 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	S = c4 - c5 + w
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = S
	c6 = *(*int64)(unsafe.Add(a, _consts[117]))
	c7 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	bx = c6 - c7 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = bx
	c8 = *(*int64)(unsafe.Add(a, _consts[118]))
	c9 = *(*int64)(unsafe.Add(a, uint32(t)+40))
	T = c8 - c9 + w
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = T
	da = *(*int64)(unsafe.Add(a, _consts[119]))
	db = *(*int64)(unsafe.Add(a, uint32(t)+48))
	U = da - db + w
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = U
	dc = *(*int64)(unsafe.Add(a, uint32(t)+56))
	dd = *(*int64)(unsafe.Add(a, _consts[120]))
	f = 72057594037927935
	g = 56
	by = R&f + int64(uint64(Q)>>(uint(g)%64))
	bz = S&f + int64(uint64(R)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = int64(uint64(by)>>(uint(g)%64)) + bz&f
	bA = Q&f + int64(uint64(P)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = by&f + int64(uint64(bA)>>(uint(g)%64))
	bB = U&f + int64(uint64(T)>>(uint(g)%64))
	bC = dd - dc + w
	bD = int64(uint64(U)>>(uint(g)%64)) + bC&f
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = int64(uint64(bB)>>(uint(g)%64)) + bD&f
	bE = int64(uint64(bC) >> (uint(g) % 64))
	bF = P&f + bE
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bA&f + int64(uint64(bF)>>(uint(g)%64))
	bG = int64(uint64(bD) >> (uint(g) % 64))
	*(*int64)(unsafe.Add(a, uint32(n))) = bG + bF&f
	bH = bE + bx
	bI = T&f + int64(uint64(bH)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = bB&f + int64(uint64(bI)>>(uint(g)%64))
	bJ = bH&f + int64(uint64(S)>>(uint(g)%64)) + bG
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = bI&f + int64(uint64(bJ)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = bJ&f + int64(uint64(bz)>>(uint(g)%64))
	de = *(*int64)(unsafe.Add(a, uint32(b)+192))
	df = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	h = c ^ -1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = de&h | df&c
	dg = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dg&h | dh&c
	di = *(*int64)(unsafe.Add(a, uint32(b)+208))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = di&h | dj&c
	dk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dk&h | dl&c
	dm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dm&h | dn&c
	do = *(*int64)(unsafe.Add(a, uint32(b)+232))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = do&h | dp&c
	dq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dq&h | dr&c
	ds = *(*int64)(unsafe.Add(a, uint32(b)+248))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ds&h | dt&c
	aP = 0
	if base.B2i32(y == aP)&base.B2i32(r == 18) == aP {
		goto m
	}
	u = b - -64
	du = *(*int64)(unsafe.Add(a, uint32(u)))
	dv = *(*int64)(unsafe.Add(a, uint32(e)))
	V = du + dv
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	dw = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = dw + dx
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
	dy = *(*int64)(unsafe.Add(a, uint32(u)+16))
	dz = *(*int64)(unsafe.Add(a, uint32(e)+16))
	X = dy + dz
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	dA = *(*int64)(unsafe.Add(a, uint32(u)+24))
	dB = *(*int64)(unsafe.Add(a, uint32(e)+24))
	Y = dA + dB
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	dC = *(*int64)(unsafe.Add(a, uint32(u)+32))
	dD = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bK = dC + dD
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bK
	dE = *(*int64)(unsafe.Add(a, uint32(u)+40))
	dF = *(*int64)(unsafe.Add(a, uint32(e)+40))
	Z = dE + dF
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	dG = *(*int64)(unsafe.Add(a, uint32(u)+48))
	dH = *(*int64)(unsafe.Add(a, uint32(e)+48))
	aa = dG + dH
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aa
	dI = *(*int64)(unsafe.Add(a, uint32(u)+56))
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+56))
	i = 72057594037927935
	j = 56
	bL = X&i + int64(uint64(W)>>(uint(j)%64))
	bM = Y&i + int64(uint64(X)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(bL)>>(uint(j)%64)) + bM&i
	bN = W&i + int64(uint64(V)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bL&i + int64(uint64(bN)>>(uint(j)%64))
	bO = aa&i + int64(uint64(Z)>>(uint(j)%64))
	bP = dI + dJ
	bQ = int64(uint64(aa)>>(uint(j)%64)) + bP&i
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = int64(uint64(bO)>>(uint(j)%64)) + bQ&i
	bR = int64(uint64(bP) >> (uint(j) % 64))
	bS = V&i + bR
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bN&i + int64(uint64(bS)>>(uint(j)%64))
	bT = int64(uint64(bQ) >> (uint(j) % 64))
	*(*int64)(unsafe.Add(a, uint32(d))) = bT + bS&i
	bU = bR + bK
	bV = Z&i + int64(uint64(bU)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bO&i + int64(uint64(bV)>>(uint(j)%64))
	bW = bU&i + int64(uint64(Y)>>(uint(j)%64)) + bT
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bV&i + int64(uint64(bW)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bW&i + int64(uint64(bM)>>(uint(j)%64))
	v = b - -64
	dK = *(*int64)(unsafe.Add(a, uint32(e)))
	dL = *(*int64)(unsafe.Add(a, uint32(v)))
	x = 144115188075855870
	ab = dK - dL + x
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	dM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(v)+8))
	ac = dM - dN + x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	dO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	dP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	ad = dO - dP + x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dR = *(*int64)(unsafe.Add(a, uint32(v)+24))
	ae = dQ - dR + x
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	dS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	dT = *(*int64)(unsafe.Add(a, uint32(v)+32))
	bX = dS - dT + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bX
	dU = *(*int64)(unsafe.Add(a, uint32(e)+40))
	dV = *(*int64)(unsafe.Add(a, uint32(v)+40))
	af = dU - dV + x
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = af
	dW = *(*int64)(unsafe.Add(a, uint32(e)+48))
	dX = *(*int64)(unsafe.Add(a, uint32(v)+48))
	ag = dW - dX + x
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ag
	dY = *(*int64)(unsafe.Add(a, uint32(v)+56))
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+56))
	k = 72057594037927935
	l = 56
	bY = ad&k + int64(uint64(ac)>>(uint(l)%64))
	bZ = ae&k + int64(uint64(ad)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = int64(uint64(bY)>>(uint(l)%64)) + bZ&k
	b0 = ac&k + int64(uint64(ab)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY&k + int64(uint64(b0)>>(uint(l)%64))
	b1 = ag&k + int64(uint64(af)>>(uint(l)%64))
	b2 = dZ - dY + x
	b3 = int64(uint64(ag)>>(uint(l)%64)) + b2&k
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = int64(uint64(b1)>>(uint(l)%64)) + b3&k
	b4 = int64(uint64(b2) >> (uint(l) % 64))
	b5 = ab&k + b4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0&k + int64(uint64(b5)>>(uint(l)%64))
	b6 = int64(uint64(b3) >> (uint(l) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6 + b5&k
	b7 = b4 + bX
	b8 = af&k + int64(uint64(b7)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b1&k + int64(uint64(b8)>>(uint(l)%64))
	b9 = b7&k + int64(uint64(ae)>>(uint(l)%64)) + b6
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b8&k + int64(uint64(b9)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b9&k + int64(uint64(bZ)>>(uint(l)%64))
	Fn15409(m, l0+192, d, l0)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = d0
	d1 = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = d2
	d3 = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = d3
	d4 = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(s))) = d7
n:
	aQ = y + 1
	if aQ != 5 {
		y = aQ
		goto f
	}
	if H != 0 {
		r = H
		goto c
	}
	Fn15911(m, b - -64, 192)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn15911(m, b, 56)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.G0 = b + 336
	return
d:
	Fn15426(m, l0, l0, 0)
	a = m.M
	goto e
g:
	cm = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>3)&536870908)))
	J = int32(uint32(cm)>>(uint(I)%32))<<4&16 | aF
	goto h
j:
	z = 0
	goto k
m:
	Fn15428(m, l0, b - -64, base.B2i32(y == 4)&base.B2i32(r != 1))
	a = m.M
	goto n
a:
	return
}
func Fn16196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, d9, d, bP, ea, eb, bQ, ec, f, a1, j, ed, g, ee, bR, ef int32
	var eg, bS, eh, ei, ej, ek, el, b, Y, em, F, en, eo, au, ep, G int32
	var Z, eq, bT, aa, bU, er, es, et, bV, av, bW, bX, eu, ev, bY, H int32
	var ew, a2, bZ, b0, a3, I, a4, ab, b1, a5, b2, b3, aw, ax, b4, b5 int32
	var ex, a6, b6, b7, a7, J, a8, ac, b8, a9, b9, ca, ay, az, cb, cc int32
	var ey, cd, ez, ad, ae, eA, ce, af, cf, eB, eC, eD, cg, aA, ch, ci int32
	var eE, eF, cj, K, eG, ba, ck, cl, bb, L, bc, ag, cm, bd, cn, co int32
	var aB, aC, cp, cq, eH, be, cr, cs, bf, N, bg, ah, ct, bh, cu, cv int32
	var aD, aE, cw, cx, eI, cy, eJ, eK, eL, cz, eM, cA, cB, eN, O, bi int32
	var eO, eP, cC, eQ, bj, eR, eS, eT, eU, eV, eW, eX, l, c, aF, aG int32
	var aH, aI, cD, P, cE, eY, cF, cG, cH, aJ, cI, B, bk, bl, cJ, eZ int32
	var bm, e0, w, cK, cL, cM, bn, Q, bo, ai, cN, bp, cO, cP, aK, aL int32
	var cQ, cR, e1, bq, aj, e2, cS, ak, cT, e3, e4, e5, cU, aM, cV, cW int32
	var e6, e7, cX, R, e8, cY, e9, cZ, fa, fb, c0, fc, c1, c2, c3, fd int32
	var c4, c5, br, S, bs, al, c6, bt, c7, c8, aN, aO, c9, da, fe, db int32
	var bu, dc, bv, T, bw, am, dd, bx, de, df, aP, aQ, dg, dh, ff, di int32
	var dj, dk, dl, by, U, bz, an, dm, bA, dn, do, aR, aS, dp, dq, fg int32
	var fh, fi, dr, fj, ds, dt, fk, fl, du, fm, fn, fo, dv, dw, fp, fq int32
	var fr, dx, fs, h, i, C, ft, fu, bB, fv, fw, fx, V, fy, fz, dy int32
	var fA, e, fB, fC, fD, bC, fE, D, fF, bD, aT, W, dz, fG, dA, dB int32
	var fH, dC, ao, fI, dD, E, ap, bE, dE, q, aU, r, aV, aq, bF, X int32
	var dF, dG, bG, aW, aX, dH, bH, bI, bJ, dI, dJ, bK, x, ar, y, aY int32
	var dK, bL, aZ, bM, dL, n, o, p, fJ, fK, fL, dM, dN, dO, dP, dQ int32
	var bN, fM, fN, dR, fO, fP, fQ, fR, dS, bO, as, fS, fT, fU, fV, dT int32
	var fW, at, fX, fY, dU, dV, fZ, f0, f1, dW, f2, f3, f4, a0, f5, f6 int32
	var f7, z, s, t, u, A, v, f8, dX, dY, dZ, d0, f9, ga, d1, gb int32
	var d2, d3, d4, d5, gc, d6, d7, d8, gd, ge, gf, gg int32
	_, _, _ = fv, gd, gf
	k = 0
	d9 = m.G0
	d = d9 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	bP = 6
	if l5&bP == bP {
		goto G
	}
	f = l5 & 1
	if f != 0 {
		goto H
	}
	a1 = 23331388
I:
	j = Fn14296(m, a1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	g = Fn14296(m, a1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if g != 0 {
		goto J
	}
	bR = 0
K:
	if bR == 0 {
		goto L
	}
	if f != 0 {
		goto M
	}
	ek = Fn15905(m, 256, 8988655, 782)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	b = ek
N:
	if b == 0 {
		aF = k
		aG = g
		aH = f
		aI = j
		goto e
	}
	Y = Fn14313(m, l0, b, 255)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if Y <= 0 {
		goto s
	}
	F = l5 & -5
	if uint32(Y) < 4 {
		G = Y
		goto t
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if en^48111|(eo^191) != 0 {
		G = Y
		goto t
	}
	au = Y - 3
	if au != 0 {
		goto O
	}
P:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(b+au))) = uint8(ep)
	G = au
t:
	if F&2 != 0 {
		goto Q
	}
	if F&4 != 0 {
		goto R
	}
	av = 0
S:
	bW = b + av
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	switch bX - 10 {
	case 0, 3:
		H = av
		goto f
	default:
	}
	eu = Fn15865(m, base.I32_extend8_s(bX), 64)
	a = m.M
	if eu != 0 {
		goto T
	}
U:
	bY = av + 1
	if G != bY {
		av = bY
		goto S
	}
V:
	H = G
f:
	ew = 10
	*(*uint16)(unsafe.Add(a, uint32(b+H))) = uint16(ew)
	a2 = H + 1
	bZ = 9295617
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b0 == 0 {
		goto W
	}
	a3 = b + 1
	I = bZ
	a4 = 10
	ab = b0
X:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ab != b1 {
		aw = I
		ax = ab
		goto i
	}
	if b1 == 0 {
		aw = I
		ax = ab
		goto i
	}
	if a4 == 0 {
		aw = I
		ax = ab
		goto i
	}
	a5 = 1
	b2 = I + a5
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if b3 != 0 {
		a3 = a3 + a5
		I = b2
		a4 = a4 - a5
		ab = b3
		goto X
	}
	aw = b2
	ax = 0
i:
	b4 = aw
	b5 = ax
Y:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if b5-ex != 0 {
		goto u
	}
	if a2 < 6 {
		goto u
	}
	a6 = b + a2 - 6
	b6 = 9344773
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if b7 == 0 {
		goto Z
	}
	a7 = a6 + 1
	J = b6
	a8 = 5
	ac = b7
aa:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ac != b8 {
		ay = J
		az = ac
		goto j
	}
	if b8 == 0 {
		ay = J
		az = ac
		goto j
	}
	if a8 == 0 {
		ay = J
		az = ac
		goto j
	}
	a9 = 1
	b9 = J + a9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ca != 0 {
		a7 = a7 + a9
		J = b9
		a8 = a8 - a9
		ac = ca
		goto aa
	}
	ay = b9
	az = 0
j:
	cb = ay
	cc = az
ab:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc-ey == 0 {
		cA = a6
		cB = a2
		goto v
	}
u:
	cd = Fn14313(m, l0, b, 255)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if cd <= 0 {
		goto s
	}
	ad = cd
ac:
	if F&2 != 0 {
		goto ad
	}
	if F&4 != 0 {
		goto ae
	}
	aA = 0
af:
	ch = b + aA
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	switch ci - 10 {
	case 0, 3:
		K = aA
		goto g
	default:
	}
	eE = Fn15865(m, base.I32_extend8_s(ci), 64)
	a = m.M
	if eE != 0 {
		goto ag
	}
ah:
	cj = aA + 1
	if ad != cj {
		aA = cj
		goto af
	}
ai:
	K = ad
g:
	eG = 10
	*(*uint16)(unsafe.Add(a, uint32(b+K))) = uint16(eG)
	ba = K + 1
	ck = 9295617
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cl == 0 {
		goto aj
	}
	bb = b + 1
	L = ck
	bc = 10
	ag = cl
ak:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ag != cm {
		aB = L
		aC = ag
		goto k
	}
	if cm == 0 {
		aB = L
		aC = ag
		goto k
	}
	if bc == 0 {
		aB = L
		aC = ag
		goto k
	}
	bd = 1
	cn = L + bd
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if co != 0 {
		bb = bb + bd
		L = cn
		bc = bc - bd
		ag = co
		goto ak
	}
	aB = cn
	aC = 0
k:
	cp = aB
	cq = aC
al:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if cq-eH != 0 {
		goto w
	}
	if ba < 6 {
		goto w
	}
	be = b + ba - 6
	cr = 9344773
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cs == 0 {
		goto am
	}
	bf = be + 1
	N = cr
	bg = 5
	ah = cs
an:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ah != ct {
		aD = N
		aE = ah
		goto l
	}
	if ct == 0 {
		aD = N
		aE = ah
		goto l
	}
	if bg == 0 {
		aD = N
		aE = ah
		goto l
	}
	bh = 1
	cu = N + bh
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cv != 0 {
		bf = bf + bh
		N = cu
		bg = bg - bh
		ah = cv
		goto an
	}
	aD = cu
	aE = 0
l:
	cw = aD
	cx = aE
ao:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx-eI == 0 {
		cA = be
		cB = ba
		goto v
	}
w:
	cy = Fn14313(m, l0, b, 255)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if 0 < cy {
		ad = cy
		goto ac
	}
s:
	Fn15026(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	Fn15027(m, 8988655, 790, 8824771)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cz = 0
	Fn15028(m, 9, 108, cz, cz)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if f == 0 {
		goto x
	}
ap:
	Fn15915(m, b, 256, 8988655, 811)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	d1 = 0
	Fn15115(m, d1)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	d2 = d1
	d3 = 0
	d4 = g
	d5 = j
aq:
	Fn15915(m, d3, 0, 8988655, 1025)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	d6 = d2
	d7 = d4
	d8 = d5
ar:
	gd = Fn14297(m, d8)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = Fn14297(m, d7)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	m.G0 = d + 16
	return d6
y:
	Fn15908(m, dY, 8988655, 1025)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	d6 = dX
	d7 = dZ
	d8 = d0
	goto ar
c:
	Fn15115(m, z)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if A != 0 {
		d2 = s
		d3 = t
		d4 = u
		d5 = v
		goto aq
	}
	dX = s
	dY = t
	dZ = u
	d0 = v
	goto y
as:
	P = 1
	cE = Fn14313(m, l0, c, 255)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if cE <= 0 {
		goto z
	}
	cF = cE
	cG = k
	cH = k
	aJ = j
	cI = k
at:
	B = cF
	bk = cG
	bl = cI
	cJ = cH
au:
	if B == 254 {
		goto av
	}
	bm = 0
aw:
	if bk == 0 {
		goto ax
	}
	w = bk
ay:
	if w == 1 {
		goto az
	}
	cK = l5
aA:
	cL = 9296543
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cM == 0 {
		goto aB
	}
	bn = c + 1
	Q = cL
	bo = 8
	ai = cM
aC:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ai != cN {
		aK = Q
		aL = ai
		goto m
	}
	if cN == 0 {
		aK = Q
		aL = ai
		goto m
	}
	if bo == 0 {
		aK = Q
		aL = ai
		goto m
	}
	bp = 1
	cO = Q + bp
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cP != 0 {
		bn = bn + bp
		Q = cO
		bo = bo - bp
		ai = cP
		goto aC
	}
	aK = cO
	aL = 0
m:
	cQ = aK
	cR = aL
aD:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if cR-e1 != 0 {
		goto aE
	}
	bq = F
aF:
	if bq&2 != 0 {
		goto aG
	}
	if bq&4 != 0 {
		goto aH
	}
	aM = 0
aI:
	cV = c + aM
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	switch cW - 10 {
	case 0, 3:
		R = aM
		goto h
	default:
	}
	e6 = Fn15865(m, base.I32_extend8_s(cW), 64)
	a = m.M
	if e6 != 0 {
		goto aJ
	}
aK:
	cX = aM + 1
	if B != cX {
		aM = cX
		goto aI
	}
aL:
	R = B
h:
	e8 = 10
	*(*uint16)(unsafe.Add(a, uint32(c+R))) = uint16(e8)
	cY = R + 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e9 == 10 {
		goto aM
	}
	c4 = 9296543
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c5 == 0 {
		goto aN
	}
	br = c + 1
	S = c4
	bs = 8
	al = c5
aO:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if al != c6 {
		aN = S
		aO = al
		goto n
	}
	if c6 == 0 {
		aN = S
		aO = al
		goto n
	}
	if bs == 0 {
		aN = S
		aO = al
		goto n
	}
	bt = 1
	c7 = S + bt
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if c8 != 0 {
		br = br + bt
		S = c7
		bs = bs - bt
		al = c8
		goto aO
	}
	aN = c7
	aO = 0
n:
	c9 = aN
	da = aO
aP:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if da-fe == 0 {
		goto aQ
	}
	if bl != 0 {
		goto aR
	}
	fn = Fn14312(m, aJ, c)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn < 0 {
		h = g
		i = j
		C = P
		goto d
	}
	if w == 2 {
		goto aS
	}
	dv = 0
aT:
	dw = Fn14313(m, l0, c, 255)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if 0 < dw {
		B = dw
		bk = w
		bl = dv
		cJ = bm
		goto au
	}
z:
	Fn15026(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn15027(m, 8988655, 854, 8997151)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	dx = 0
	Fn15028(m, 9, 102, dx, dx)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	h = g
	i = j
	C = P
d:
	if f != 0 {
		goto aU
	}
	Fn15908(m, c, 8988655, 930)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
aV:
	bB = 0
	if C != 0 {
		goto aW
	}
	fv = Fn14304(m, h, 115, 0, d+4)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(fx)))
	if V < 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	if V == 0 {
		goto aY
	}
	e = Fn15114(m)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if e == 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	D = 0
	fF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	aT = e + 4
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W <= D {
		ao = D
		goto o
	}
	dz = W + aT
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(dz-1))))
	if fG != 61 {
		ao = 0
		goto o
	}
	dA = 1
	if W == dA {
		ao = dA
		goto o
	}
	dB = 2
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(dz-dB))))
	if fH == 61 {
		goto a0
	}
	dC = 1
a1:
	ao = dC
o:
	if V == 0 {
		goto a2
	}
	if V <= 0 {
		goto a3
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	if fI&2 != 0 {
		goto a4
	}
	dD = 23377504
a5:
	E = -1
	ap = bD
	bE = bD
	dE = V
	q = W
	aU = ao
	r = D
a6:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	if aV < 0 {
		n = q
		o = r
		p = E
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aV+dD))))
	if aq == 255 {
		n = q
		o = r
		p = E
		goto b
	}
	if aV == 61 {
		goto a7
	}
	if aU <= 0 {
		goto a8
	}
	if aq&236 != 224 {
		n = q
		o = r
		p = E
		goto b
	}
	bF = aU
a9:
	if 2 < bF {
		n = q
		o = r
		p = E
		goto b
	}
	X = bF
ba:
	dF = 242
	dG = base.B2i32(aq != dF)
	if aq == dF {
		bK = ap
		x = q
		ar = X
		y = r
		aY = dG
		goto A
	}
	if aq&236 != 224 {
		goto bb
	}
	bG = q
bc:
	if bG == 64 {
		goto bd
	}
	bH = ap
	bI = bG
	bJ = r
be:
	dI = 1
	dJ = dE - dI
	if dJ != 0 {
		ap = bH
		bE = bE + dI
		dE = dJ
		q = bI
		aU = X
		r = bJ
		goto a6
	}
	bK = bH
	x = bI
	ar = X
	y = bJ
	aY = dG
A:
	if x <= 0 {
		aZ = x
		bM = y
		goto B
	}
	if x&3 == 0 {
		goto bf
	}
	if aY == 0 {
		n = x
		o = y
		p = -1
		goto b
	}
	aZ = x
	bM = y
B:
	dL = 0
	n = aZ
	o = bM
	p = aY & (base.B2i32(ar == dL) | base.B2i32(aZ != dL))
b:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if 0 <= p {
		goto bg
	}
bh:
	Fn15026(m)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	Fn15027(m, 8988655, 996, 8419748)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dR = 0
	Fn15028(m, 9, 100, dR, dR)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	z = e
	s = D
	t = l
	u = h
	A = f
	v = i
	goto c
e:
	cD = 0
	z = cD
	s = cD
	t = aF
	u = aG
	A = aH
	v = aI
	goto c
G:
	Fn15026(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn15027(m, 8988655, 955, 8419748)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bQ = 0
	Fn15028(m, 9, 524550, bQ, bQ)
	a = m.M
	ec = m.ExcPending
	if ec == 0 {
		aF = k
		aG = k
		aH = l5 & 1
		aI = k
		goto e
	}
a:
	return 0
H:
	a1 = 23331444
	goto I
J:
	bR = j
	goto K
L:
	Fn15026(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn15027(m, 8988655, 963, 8419748)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bS = 0
	Fn15028(m, 9, 524320, bS, bS)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aF = k
	aG = g
	aH = f
	aI = j
	goto e
M:
	ei = Fn15905(m, 256, 8988655, 782)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b = ei
	goto N
C:
	if c != 0 {
		goto as
	}
	aF = l
	aG = g
	aH = f
	aI = j
	goto e
bi:
	if O != 0 {
		goto bj
	}
bk:
	Fn15908(m, b, 8988655, 811)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = Fn15905(m, 256, 8988655, 846)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	l = bi
	c = eW
	goto C
bl:
	bj = Fn15905(m, O, 8988655, 804)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if bj == 0 {
		goto ap
	}
	if O != 0 {
		goto bm
	}
bn:
	Fn15915(m, b, 256, 8988655, 811)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = Fn15905(m, 256, 8988655, 846)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	l = bj
	c = eT
	goto C
x:
	Fn15908(m, b, 8988655, 811)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cC = 0
	Fn15115(m, cC)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	dX = cC
	dY = 0
	dZ = g
	d0 = j
	goto y
v:
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(eN)
	O = cB - 16
	if f != 0 {
		goto bl
	}
	bi = Fn15905(m, O, 8988655, 804)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if bi != 0 {
		goto bi
	}
	goto x
O:
	base.MemoryCopy(m, b, b+3, au)
	goto P
Q:
	Z = G
bo:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(b+Z))))
	if 32 < eq {
		goto bp
	}
	if 0 < Z {
		Z = Z - 1
		goto bo
	}
	bT = -1
bq:
	H = bT + 1
	goto f
bp:
	bT = Z
	goto bq
R:
	aa = 0
br:
	bU = b + aa
	er = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	es = Fn15865(m, er, 1024)
	a = m.M
	if es == 0 {
		H = aa
		goto f
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	switch et - 10 {
	case 0, 3:
		H = aa
		goto f
	default:
	}
	bV = aa + 1
	if G != bV {
		aa = bV
		goto br
	}
	goto V
T:
	ev = 32
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(ev)
	goto U
W:
	b4 = bZ
	b5 = 0
	goto Y
Z:
	cb = b6
	cc = 0
	goto ab
ad:
	ae = ad
bs:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(b+ae))))
	if 32 < eA {
		goto bt
	}
	if 0 < ae {
		ae = ae - 1
		goto bs
	}
	ce = -1
bu:
	K = ce + 1
	goto g
bt:
	ce = ae
	goto bu
ae:
	af = 0
bv:
	cf = b + af
	eB = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	eC = Fn15865(m, eB, 1024)
	a = m.M
	if eC == 0 {
		K = af
		goto g
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	switch eD - 10 {
	case 0, 3:
		K = af
		goto g
	default:
	}
	cg = af + 1
	if ad != cg {
		af = cg
		goto bv
	}
	goto ai
ag:
	eF = 32
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(eF)
	goto ah
aj:
	cp = ck
	cq = 0
	goto al
am:
	cw = cr
	cx = 0
	goto ao
bm:
	base.MemoryCopy(m, bj, b+11, O)
	goto bn
bj:
	base.MemoryCopy(m, bi, b+11, O)
	goto bk
av:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+253)))
	bm = base.B2i32(eZ != 10)
	goto aw
ax:
	e0 = Fn28008(m, c, 58, B)
	a = m.M
	w = base.B2i32(e0 != 0)
	goto ay
az:
	cK = F
	goto aA
aB:
	cQ = cL
	cR = 0
	goto aD
aE:
	bq = cK
	goto aF
aG:
	aj = B
bw:
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(c+aj))))
	if 32 < e2 {
		goto bx
	}
	if 0 < aj {
		aj = aj - 1
		goto bw
	}
	cS = -1
by:
	R = cS + 1
	goto h
bx:
	cS = aj
	goto by
aH:
	ak = 0
bz:
	cT = c + ak
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	e4 = Fn15865(m, e3, 1024)
	a = m.M
	if e4 == 0 {
		R = ak
		goto h
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	switch e5 - 10 {
	case 0, 3:
		R = ak
		goto h
	default:
	}
	cU = ak + 1
	if B != cU {
		ak = cU
		goto bz
	}
	goto aL
aJ:
	e7 = 32
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(e7)
	goto aK
aM:
	if cJ&1 != 0 {
		c1 = w
		c2 = aJ
		goto D
	}
	cZ = 2
	if w != cZ {
		c1 = cZ
		c2 = g
		goto D
	}
	Fn15026(m)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	Fn15027(m, 8988655, 883, 8997151)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	c0 = 0
	Fn15028(m, 9, 102, c0, c0)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	h = g
	i = j
	C = P
	goto d
D:
	c3 = Fn14313(m, l0, c, 255)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if 0 < c3 {
		cF = c3
		cG = c1
		cH = bm
		aJ = c2
		cI = bl
		goto at
	}
	goto z
aN:
	c9 = c4
	da = 0
	goto aP
aQ:
	db = c + 9
	bu = Fn28022(m, l)
	a = m.M
	if bu == 0 {
		goto bA
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if dc == 0 {
		goto bB
	}
	bv = c + 10
	T = l
	bw = bu - 1
	am = dc
bC:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if am != dd {
		aP = T
		aQ = am
		goto p
	}
	if dd == 0 {
		aP = T
		aQ = am
		goto p
	}
	if bw == 0 {
		aP = T
		aQ = am
		goto p
	}
	bx = 1
	de = T + bx
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if df != 0 {
		bv = bv + bx
		T = de
		bw = bw - bx
		am = df
		goto bC
	}
	aP = de
	aQ = 0
p:
	dg = aP
	dh = aQ
bD:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	di = dh - ff
bE:
	if di == 0 {
		goto bF
	}
bG:
	Fn15026(m)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Fn15027(m, 8988655, 897, 8997151)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	dr = 0
	Fn15028(m, 9, 102, dr, dr)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	h = g
	i = j
	C = P
	goto d
bH:
	if w != 0 {
		goto bI
	}
	ds = g
bJ:
	if w != 0 {
		goto bK
	}
	dt = aJ
bL:
	h = dt
	i = ds
	C = 0
	goto d
bA:
	di = 0
	goto bE
bB:
	dg = l
	dh = 0
	goto bD
bF:
	dj = db + bu
	dk = 9344773
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if dl == 0 {
		goto bM
	}
	by = dj + 1
	U = dk
	bz = 5
	an = dl
bN:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if an != dm {
		aR = U
		aS = an
		goto q
	}
	if dm == 0 {
		aR = U
		aS = an
		goto q
	}
	if bz == 0 {
		aR = U
		aS = an
		goto q
	}
	bA = 1
	dn = U + bA
	do = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if do != 0 {
		by = by + bA
		U = dn
		bz = bz - bA
		an = do
		goto bN
	}
	aR = dn
	aS = 0
q:
	dp = aR
	dq = aS
bO:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if dq-fg == 0 {
		goto bH
	}
	goto bG
bM:
	dp = dk
	dq = 0
	goto bO
bI:
	ds = j
	goto bJ
bK:
	dt = g
	goto bL
aR:
	Fn15026(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Fn15027(m, 8988655, 907, 8997151)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	du = 0
	Fn15028(m, 9, 102, du, du)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	h = g
	i = j
	C = P
	goto d
aS:
	if 65 < cY {
		h = g
		i = j
		C = P
		goto d
	}
	dv = base.B2i32(cY != 65)
	goto aT
aU:
	Fn15915(m, c, 256, 8988655, 930)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto aV
aW:
	z = bB
	s = 0
	t = l
	u = h
	A = f
	v = i
	goto c
aX:
	Fn15026(m)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn15027(m, 8988655, 974, 8419748)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	dy = 0
	Fn15028(m, 9, 100, dy, dy)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	z = bB
	s = 0
	t = l
	u = h
	A = f
	v = i
	goto c
aY:
	z = bB
	s = 0
	t = l
	u = h
	A = f
	v = i
	goto c
aZ:
	Fn15026(m)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	Fn15027(m, 8988655, 985, 8419748)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bC = 0
	Fn15028(m, 9, 524294, bC, bC)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	z = bC
	s = 0
	t = l
	u = h
	A = f
	v = i
	goto c
bP:
	fP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = fQ + fR
	*(*int32)(unsafe.Add(a, uint32(fP))) = dS
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dS
	bO = 0
	as = Fn14304(m, i, 3, bO, bO)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = Fn16204(m, as+1, l5, 1003)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fT
	fV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dT = Fn16204(m, fV, l5, 1004)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dT
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at == 0 {
		a0 = at
		goto r
	}
	if dT == 0 {
		a0 = at
		goto r
	}
	if as != 0 {
		goto bQ
	}
	dV = at
bR:
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(as+dV))) = uint8(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dW = Fn14306(m, h, f0, f1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dW == f3 {
		goto bS
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = f4
r:
	Fn16205(m, a0, l5, 1019)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn16205(m, f6, l5, 1021)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	z = e
	s = bO
	t = l
	u = h
	A = f
	v = i
	goto c
a0:
	dC = dB
	goto a1
a2:
	n = W
	o = D
	p = D
	goto b
a3:
	bK = bD
	x = W
	ar = ao
	y = D
	aY = 1
	goto A
a4:
	dD = 23377376
	goto a5
a7:
	bF = aU + 1
	goto a9
a8:
	X = 0
	goto ba
bb:
	if 63 < q {
		n = q
		o = r
		p = E
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(q+aT))) = uint8(aV)
	bG = q + 1
	goto bc
bd:
	aW = 0
	aX = Fn15120(m, e, ap, aT, 64, X)
	a = m.M
	if aX < aW {
		n = aW
		o = r
		p = E
		goto b
	}
	dH = 0
	if base.B2i32(aX == dH)&base.B2i32(dH < X) != 0 {
		n = aW
		o = r
		p = E
		goto b
	}
	bH = ap + aX
	bI = aW
	bJ = aX + r
	goto be
bf:
	dK = -1
	bL = Fn15120(m, e, bK, aT, x, ar)
	a = m.M
	if bL < 0 {
		goto bT
	}
	if ar <= 0 {
		goto E
	}
	if bL != 0 {
		goto E
	}
	n = 0
	o = y
	p = dK
	goto b
bT:
	n = 0
	o = y
	p = dK
	goto b
E:
	aZ = 0
	bM = bL + y
	goto B
bg:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dM = d + 8
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if dO == dN {
		bN = 1
		goto F
	}
	dP = -1
	dQ = Fn15120(m, e, fK+fL, e+4, dO, dP)
	a = m.M
	if dQ < 0 {
		bN = dP
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dQ
	bN = 1
F:
	if 0 <= bN {
		goto bP
	}
	goto bh
bS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = dW
	z = e
	s = 1
	t = 0
	u = h
	A = f
	v = i
	goto c
bQ:
	fX = Fn14306(m, i, at, as)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as != fX {
		a0 = dU
		goto r
	}
	dV = dU
	goto bR
}
func Fn16232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, aN, b, Z, aO, aP, aa, aQ, aR, aS, aT, aU, ab, x, ac, y int32
	var aV, aW, z, A, B, ad, C, ae, D, aX, aY, E, aZ, af, ag, a0 int32
	var a1, a2, F, a3, ah, l, r, a4, a5, a6, k, ai, aj, G, ak, H int32
	var a7, a8, I, al, J, am, K, a9, ba, L, bb, bc, bd, be, an, bf int32
	var ao, N, bg, bh, bi, O, n, ap, P, bj, bk, bl, bm, bn, o, bo int32
	var bp, bq, aq, Q, br, bs, s, bt, bu, bv, bw, bx, by, ar, bz, bA int32
	var bB, f, bC, as, bD, bE, p, bF, bG, bH, bI, bJ, t, bK, g, at int32
	var bL, bM, bN, bO, bP, au, bQ, bR, bS, bT, bU, bV, bW, av, bX, bY int32
	var R, aw, bZ, b0, S, b1, ax, i, b2, b3, b4, ay, b5, b6, b7, b8 int32
	var b9, ca, az, aA, aB, cb, aC, cc, cd, ce, cf, aD, cg, ch, aE, c int32
	var ci, cj, ck, cl, cm, u, cn, h, co, cp, v, cq, cr, aF, cs, T int32
	var ct, cu, cv, cw, U, cx, cy, cz, cA, cB, V, cC, W, cD, cE, aG int32
	var X, aH, cF, cG, cH, cI, cJ, cK, aI, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, aJ, cT, j, cU, cV, aK, cW, cX, cY, cZ, c0, aL, c1, c2, c3 int32
	var aM, c4, c5, c6, c7, c8, c9, da, Y, db, w, e, dc, dd, de, df int32
	var dg, q int32
	_, _, _ = a1, bk, bp
	d = 0
	aN = m.G0
	b = aN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 != 0 {
		goto e
	}
	if l3 != 0 {
		goto e
	}
	if l4 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15027(m, 8976691, 63, 9189835)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 35, 104, aa, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = d
d:
	m.G0 = b + 96
	return q
e:
	if l2 == 0 {
		goto j
	}
	if l3 == 0 {
		goto j
	}
	aR = Fn16903(m, l3, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		q = d
		goto d
	}
	aT = Fn17028(m, l3, 23440220, b+16, b+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto k
	}
	q = d
	goto d
a:
	return 0
l:
	if l4 == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = a3
u:
	if 0 < ah {
		goto v
	}
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto m
	}
	bg = Fn16234(m, b+84, N, 427, 2048, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto m
	}
	e = d
b:
	Fn16221(m, e)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn16527(m, dd, 10281)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn16527(m, df, 10282)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	q = 0
	goto d
k:
	if l1 == 0 {
		goto x
	}
	A = l1
y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto z
	}
	ad = b + 4
	C = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	if ae == C {
		E = C
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if D == 0 {
		E = C
		goto n
	}
	if ad != 0 {
		goto A
	}
B:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = aY
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = aZ
	ag = E
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = Fn16233(m, b+80, l3, A, a0, ag, af)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	F = A
	goto l
j:
	if l3 == 0 {
		F = l1
		goto l
	}
	goto k
x:
	ab = b + 8
	x = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	if ac == x {
		z = x
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if y == 0 {
		z = x
		goto o
	}
	if ab != 0 {
		goto D
	}
E:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = aW
o:
	A = z
	goto y
D:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV
	goto E
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	af = B
	ag = b + 16
	goto C
A:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX
	goto B
t:
	ah = -1
	goto u
v:
	l = 0
F:
	r = 0
	if l4 == r {
		k = r
		goto f
	}
	if l < 0 {
		k = r
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a4 <= l {
		k = r
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+l<<2)))
	k = a6
f:
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = b + 92
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(k)+200))
	if ak == G {
		I = G
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if H == 0 {
		I = G
		goto p
	}
	if aj != 0 {
		goto G
	}
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = a8
p:
	al = b + 88
	J = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)+200))
	if am == J {
		L = J
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if K == 0 {
		L = J
		goto q
	}
	if al != 0 {
		goto I
	}
J:
	ba = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = ba
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bd = Fn16233(m, b+80, k, I, bb, L, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		e = d
		goto b
	}
	an = l + 1
	if l4 == 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4)))
	ao = bf
L:
	if an < ao {
		l = an
		goto F
	}
	goto w
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a7
	goto H
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a9
	goto J
K:
	ao = -1
	goto L
m:
	Fn16527(m, N, 10282)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	if l2 == O {
		S = O
		goto r
	}
	n = b + 80
	ap = 0
	P = Fn15484(m, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if P == 0 {
		t = ap
		goto g
	}
	bk = Fn15030(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn16136(m, 427)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	o = Fn15145(m, 0, bm, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn15031(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if o != 0 {
		goto M
	}
	aq = 427
N:
	Q = Fn16244(m, aq, o, l0, -1, 2048, P, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if Q == 0 {
		goto O
	}
	s = Fn14198(m, 23542568)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if s != 0 {
		goto P
	}
	Fn15026(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15027(m, 8985193, 237, 9162086)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 35, 524301, ar, ar)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn16210(m, Q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15124(m, o)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = 0
s:
	Fn14170(m, P)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if f == 0 {
		t = ap
		goto g
	}
	if n == 0 {
		g = f
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if as != 0 {
		goto Q
	}
	p = Fn16511(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if p != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	if p != 0 {
		goto T
	}
U:
	t = f
g:
	Fn16225(m, t)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = 0
h:
	if g == 0 {
		e = d
		goto b
	}
	at = Fn15485(m, l2, 417, -1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if 0 <= at {
		goto V
	}
W:
	au = Fn15485(m, l2, 856, -1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if 0 <= au {
		goto X
	}
Y:
	if F != 0 {
		goto Z
	}
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av != 0 {
		goto ab
	}
ac:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto ad
	}
	aw = 0
	bZ = Fn16234(m, b+84, R, -1, aw, aw)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		e = d
		goto b
	}
	S = R
r:
	Fn16527(m, S, 10282)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = Fn14198(m, 23542296)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if i == 0 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	b7 = Fn14099(m, b6, 3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto af
	}
ag:
	Fn16221(m, i)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aE = 0
ah:
	c = aE
ai:
	if c == 0 {
		goto aj
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = Fn14159(m, ax, 23542716, ci+20)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto ak
	}
	Fn16527(m, ax, 10281)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	cn = m.G0
	h = cn - 80
	m.G0 = h
	co = *(*int32)(unsafe.Add(a, _consts[129]))
	cp = m.G0
	v = cp - 16
	m.G0 = v
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn14193(m, cq, 23542396)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aF = Fn14198(m, 23542396)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	if aF == 0 {
		j = u
		goto c
	}
	T = Fn14153(m, 2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = T
	if T == 0 {
		goto al
	}
	cy = Fn14099(m, T, 2048)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto am
	}
	W = Fn15905(m, 16, 8982230, 428)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = W
	X = 0
	if W == X {
		j = X
		goto c
	}
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	cH = Fn16360(m, cG, W, aH, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH <= 0 {
		j = X
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aI = v + 12
	if aI != 0 {
		goto an
	}
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cN = Fn16134(m, co)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn14240(m, cM, cN, 5, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		j = 1
		goto c
	}
	Fn15026(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn15027(m, 8982230, 441, 8973508)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aJ = 0
	Fn15028(m, 35, 524301, aJ, aJ)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	j = 0
c:
	m.G0 = v + 16
	if j == 0 {
		goto ap
	}
	cX = Fn16242(m, c, l0, -1, h+16, h+12, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto aq
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aM = h + 8
	if aM != 0 {
		goto ar
	}
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c7 = Fn14148(m, c5, h+16, c6)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		w = 1
		goto i
	}
	Fn15026(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn15027(m, 8982230, 387, 8973493)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 35, 111, Y, Y)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	w = Y
i:
	m.G0 = h + 80
	if w != 0 {
		q = c
		goto d
	}
	e = c
	goto b
M:
	aq = -1
	goto N
O:
	Fn15124(m, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = 0
	goto s
P:
	bu = Fn16134(m, 151)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	Fn15124(m, o)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	f = s
	goto s
Q:
	bD = Fn16524(m, as, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		t = f
		goto g
	}
	g = f
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 10283
	goto S
T:
	bG = Fn16524(m, p, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		g = f
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn16515(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto U
V:
	bM = Fn15486(m, l2, at)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn16883(m, g+8, bM)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		e = d
		goto b
	}
	goto W
X:
	bR = Fn15486(m, l2, au)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn16883(m, g+8, bR)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		e = d
		goto b
	}
	goto Y
Z:
	bV = Fn16231(m, g, F, -1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		e = d
		goto b
	}
	goto aa
ab:
	bX = Fn16230(m, g, b+16, av)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		e = d
		goto b
	}
	goto ac
ad:
	S = 0
	goto r
ae:
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8977794, 23, 8419489)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ay = 0
	Fn15028(m, 35, 524301, ay, ay)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = 0
	goto ai
af:
	b9 = Fn16134(m, 21)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if aB != 0 {
		goto at
	}
au:
	aC = Fn14153(m, 4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = aC
	if aC != 0 {
		aE = i
		goto ah
	}
	Fn15026(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn15027(m, 8977794, 39, 8419489)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aD = 0
	Fn15028(m, 35, 524301, aD, aD)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ag
at:
	Fn15908(m, aB, 8988950, 497)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = 0
	goto au
aj:
	e = 0
	goto b
ak:
	Fn16221(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e = 0
	goto b
al:
	Fn15026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn15027(m, 8982230, 416, 8973508)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 35, 524301, U, U)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	j = U
	goto c
am:
	Fn15026(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15027(m, 8982230, 420, 8973508)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	V = 0
	Fn15028(m, 35, 524301, V, V)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	j = V
	goto c
an:
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cL
	goto ao
ap:
	Fn15026(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn15027(m, 8982230, 375, 8973493)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 35, 110, aK, aK)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	w = u
	goto i
aq:
	Fn15026(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn15027(m, 8982230, 382, 8973493)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 35, 109, aL, aL)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	w = u
	goto i
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	*(*int32)(unsafe.Add(a, uint32(aM))) = c4
	goto as
}
func Fn17488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var mG, e, b, c, dO, d, l, L, mH, g, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, mI, aE, aF, aa, aG, b4, b5, d0, b6, b7, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, o, ee, ef, p int32
	var eg, eh, ei, ej, ek, el, em, q, en, eo, r, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, b8, b9, ca int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, cb, cc, cd, eP, eQ, eR, eS, eT int32
	var eU, eV, ce, cf, cg, eW, eX, eY, eZ, e0, e1, ch, ci, cj, e2, e3 int32
	var e4, e5, N, e6, ab, e7, e8, mJ, e9, mK, mL, ck, mM, mN, mO, cl int32
	var aH, mP, mQ, mR, fa, fb, mS, mT, mU, mV, mW, mX, cm, mY, mZ, cn int32
	var m0, fc, ac, fd, fe, ff, m1, fg, m2, fh, fi, fj, m3, m4, fk, co int32
	var aI, fl, m5, m6, fm, fn, ad, fo, fp, fq, fr, fs, m7, m8, ft, m9 int32
	var fu, fv, na, cp, aJ, fw, nb, fx, nc, cq, fy, nd, h, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, ne, aK, aL, ae, aM, cr, cs, fK int32
	var ct, cu, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, s int32
	var fY, fZ, t, f0, f1, f2, f3, f4, f5, f6, u, f7, f8, v, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var cv, cw, cx, gs, gt, gu, gv, gw, gx, gy, gz, cy, cz, cA, gA, gB int32
	var gC, gD, gE, gF, gG, cB, cC, cD, gH, gI, gJ, gK, gL, gM, cE, cF int32
	var cG, gN, gO, gP, gQ, O, gR, af, gS, gT, nf, gU, ng, nh, cH, ni int32
	var nj, nk, cI, aN, nl, nm, nn, gV, gW, no, np, nq, nr, ns, nt, cJ int32
	var nu, nv, aO, ag, aP, gX, gY, ah, aQ, aR, aS, gZ, g0, nw, nx, i int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, ny, aT, aU, ai, aV int32
	var cK, cL, hc, cM, cN, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, w, hq, hr, x, hs, ht, hu, hv, hw, hx, hy, y, hz, hA int32
	var z, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, cO, cP, cQ, hT, hU, hV, hW, hX, hY, hZ, h0, cR, cS int32
	var cT, h1, h2, h3, h4, h5, h6, h7, cU, cV, cW, h8, h9, ia, ib, ic int32
	var id, cX, cY, cZ, ie, ig, ih, ii, P, ij, aj, ik, il, nz, im, nA int32
	var nB, c0, nC, nD, nE, c1, aW, nF, nG, nH, in, aX, io, ip, ak, aY int32
	var aZ, a0, iq, ir, a1, is, it, al, a2, a3, a4, iu, iv, nI, j, iw int32
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, nJ, a5, a6, am, a7, c2 int32
	var c3, iH, c4, c5, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, A, iV, iW, B, iX, iY, iZ, i0, i1, i2, i3, C, i4, i5, D int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, jn, c6, c7, c8, jo, jp, jq, jr, js, jt, ju, jv, c9, da, db int32
	var jw, jx, jy, jz, jA, jB, jC, dc, dd, de, jD, jE, jF, jG, jH, jI int32
	var df, dg, dh, jJ, jK, jL, jM, Q, jN, an, jO, jP, nK, jQ, nL, nM int32
	var di, nN, nO, nP, dj, a8, nQ, nR, nS, jR, a9, R, ba, jS, jT, ao int32
	var bb, bc, bd, jU, jV, J, dk, K, jW, be, jX, jY, ap, bf, bg, bh int32
	var jZ, j0, nT, dl, nU, j1, nV, dm, nW, j2, bi, j3, j4, nX, j5, nY int32
	var j6, nZ, n0, j7, j8, dn, j9, ka, n, E, bj, n1, k, kb, kc, kd int32
	var ke, kf, kg, kh, ki, kj, kk, kl, n2, bk, bl, aq, bm, do, dp, km int32
	var dq, dr, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, F int32
	var kA, kB, G, kC, kD, kE, kF, kG, kH, kI, H, kJ, kK, I, kL, kM int32
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	var ds, dt, du, k3, k4, k5, k6, k7, k8, k9, la, dv, dw, dx, lb, lc int32
	var ld, le, lf, lg, lh, dy, dz, dA, li, lj, lk, ll, lm, ln, dB, dC int32
	var dD, lo, lp, lq, lr, S, ls, ar, lt, lu, n3, lv, n4, n5, dE, n6 int32
	var n7, n8, dF, bn, n9, oa, ob, lw, lx, oc, od, oe, of, og, oh, dG int32
	var oi, oj, ok, ly, bo, as, bp, lz, lA, at, bq, br, bs, lB, lC, ol int32
	var lD, au, bt, lE, lF, av, bu, bv, bw, lG, lH, lI, om, on, oo, lJ int32
	var bx, T, by, lK, lL, aw, bz, bA, bB, lM, lN, op, lO, oq, lP, f int32
	var or, os, ot, ou, ov, bC, lQ, lR, ax, bD, bE, bF, lS, lT, bG, lU int32
	var lV, ay, bH, bI, bJ, lW, lX, ow, ox, oy, oz, oA, bK, dH, bL, lY int32
	var dI, oB, lZ, bM, U, bN, l5, l6, az, bO, bP, bQ, l7, l8, oC, l9 int32
	var oD, bR, oE, ma, bS, V, bT, mb, mc, aA, bU, bV, bW, md, me, aB int32
	var bX, mf, mg, aC, bY, bZ, b0, mh, mi, aD, oF, mj, oG, oH, oI, oJ int32
	var mk, ml, mm, mn, b1, mo, mp, oK, mq, oL, mr, oM, oN, ms, mt, W int32
	var b2, b3, mu, mv, oO, mw, oP, mx, oQ, oR, dJ, dK, dL, my, oS, oT int32
	var mz, dM, mA, dN, mB, X, Y, Z int32
	var mC, oU, oV, mD, oW, oX, oY, oZ, mE, mF, o0, o1, o2, o3, o4 int64
	_, _ = ou, oy
	mG = m.G0
	e = mG - 160
	m.G0 = e
	b = l0 + 376
	c = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	if dO&2 != 0 {
		au = dO
		goto e
	}
	if l1 == 0 {
		goto g
	}
	if c == -1 {
		goto g
	}
	if l4 != c+16 {
		Z = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 0
	d = l0 + 256
	l = l0 + 288
	L = e - -64
	if uint32(c) <= 64 {
		goto w
	}
	nd = m.G0
	h = nd + -64
	fz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	ne = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = e
	aL = 23628256
	ae = 64
	aM = ne
x:
	cr = fJ
	cs = fI
	fK = aM
	ct = fH
	cu = fG
	fL = 1634760805
	fM = fF
	fN = 857760878
	fO = fB
	fP = 2036477234
	fQ = fD
	fR = fz
	fS = fC
	fT = fE
	fU = fA
	fV = 1797285236
	fW = 22
y:
	fX = cu + fV
	s = 16
	fY = base.I32_rotl(fR^fX, s)
	fZ = fY + fS
	t = 12
	f0 = base.I32_rotl(fZ^cu, t)
	f1 = f0 + fX
	f2 = cr + fL
	f3 = base.I32_rotl(fK^f2, s)
	f4 = f3 + fM
	f5 = base.I32_rotl(f4^cr, t)
	f6 = f5 + f2
	u = 8
	f7 = base.I32_rotl(f6^f3, u)
	f8 = f7 + f4
	v = 7
	f9 = base.I32_rotl(f8^f5, v)
	ga = f1 + f9
	gb = ct + fP
	gc = base.I32_rotl(fU^gb, s)
	gd = gc + fQ
	ge = base.I32_rotl(gd^ct, t)
	gf = ge + gb
	gg = base.I32_rotl(gf^gc, u)
	gh = base.I32_rotl(ga^gg, s)
	gi = cs + fN
	gj = base.I32_rotl(fO^gi, s)
	gk = gj + fT
	gl = base.I32_rotl(gk^cs, t)
	gm = gl + gi
	gn = base.I32_rotl(gm^gj, u)
	gp = gn + gk
	gq = gh + gp
	gr = base.I32_rotl(gq^f9, t)
	cv = gr + ga
	cw = base.I32_rotl(cv^gh, u)
	cx = cw + gq
	gs = base.I32_rotl(cx^gr, v)
	gt = base.I32_rotl(fY^f1, u)
	gu = gt + fZ
	gv = base.I32_rotl(gu^f0, v)
	gw = gv + gf
	gx = base.I32_rotl(gw^gn, s)
	gy = gx + f8
	gz = base.I32_rotl(gy^gv, t)
	cy = gz + gw
	cz = base.I32_rotl(cy^gx, u)
	cA = cz + gy
	gA = base.I32_rotl(cA^gz, v)
	gB = gd + gg
	gC = base.I32_rotl(gB^ge, v)
	gD = gC + gm
	gE = base.I32_rotl(gD^f7, s)
	gF = gE + gu
	gG = base.I32_rotl(gF^gC, t)
	cB = gG + gD
	cC = base.I32_rotl(cB^gE, u)
	cD = cC + gF
	gH = base.I32_rotl(cD^gG, v)
	gI = base.I32_rotl(gl^gp, v)
	gJ = gI + f6
	gK = base.I32_rotl(gt^gJ, s)
	gL = gK + gB
	gM = base.I32_rotl(gL^gI, t)
	cE = gM + gJ
	cF = base.I32_rotl(cE^gK, u)
	cG = cF + gL
	gN = base.I32_rotl(cG^gM, v)
	gO = 2
	gP = fW - gO
	if uint32(gO) < uint32(gP) {
		cr = gs
		cs = gN
		fK = cC
		ct = gH
		cu = gA
		fL = cE
		fM = cA
		fN = cB
		fO = cz
		fP = cy
		fQ = cG
		fR = cF
		fS = cD
		fT = cx
		fU = cw
		fV = cv
		fW = gP
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = cF + fz
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = cw + fA
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = cz + fB
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cC + aM
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cD + fC
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cG + fD
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cx + fE
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cA + fF
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = gA + fG
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = gH + fH
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = gN + fI
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gs + fJ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cv + 1797285236
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cy + 2036477234
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cB + 857760878
	*(*int32)(unsafe.Add(a, uint32(h))) = cE + 1634760805
	gQ = 64
	if uint32(gQ) <= uint32(ae) {
		goto z
	}
	O = ae
A:
	gR = 0
	if ae != 1 {
		goto B
	}
	aN = gR
C:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(aN+h))))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aN))))
	nn = nl ^ nm
	*(*uint8)(unsafe.Add(a, uint32(aK+aN))) = uint8(nn)
D:
	gV = ae - O
	if gV != 0 {
		aK = aK + O
		aL = aL + O
		ae = gV
		aM = aM + 1
		goto x
	}
	gW = 0
	no = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = no
	np = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	mD = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gW
	ns = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ns & 268435455
	nt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = 268435452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nt & cJ
	nu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nu & cJ
	nv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nv & cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	aO = l0 + 644
	ag = 16
	aP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aP != 0 {
		goto E
	}
	aQ = aO
	aR = ag
F:
	aS = aR & 15
	if 16 <= uint32(aR) {
		goto G
	}
	g0 = aQ
H:
	if aS != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if nw&2 != 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if a1 != 0 {
		goto K
	}
	a2 = l3
	a3 = c
L:
	a4 = a3 & 15
	if 16 <= uint32(a3) {
		goto M
	}
	iv = a2
N:
	if a4 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
i:
	if c != 0 {
		goto P
	}
j:
	a9 = 23628256
	R = (0 - c) & 15
	ba = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ba != 0 {
		goto Q
	}
	bb = a9
	bc = R
R:
	bd = bc & 15
	if 16 <= uint32(bc) {
		goto S
	}
	jV = bb
T:
	if bd != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
k:
	J = 16
	dk = L
	K = L
	jW = 64
V:
	oW = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l0)+664))
	*(*int64)(unsafe.Add(a, uint32(dk))) = oX
	be = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if be != 0 {
		goto W
	}
	bf = K
	bg = J
X:
	bh = bg & 15
	if 16 <= uint32(bg) {
		goto Y
	}
	j0 = bf
Z:
	if bh != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
l:
	Fn15911(m, e, jW)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
	dl = l0 + 628
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if nU&2 != 0 {
		goto ab
	}
	j1 = K
ac:
	Fn17486(m, b, j1)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = -1
	dm = l1 + c
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if nW&2 != 0 {
		goto ad
	}
	j2 = 0
	bi = j2
	j3 = j2
ae:
	j4 = K + bi
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = l3 + c + bi
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	j6 = 1
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(j4+j6))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+j6))))
	j7 = j3 | (nX ^ nY) | (nZ ^ n0)
	j8 = bi + 2
	if 16 != j8 {
		bi = j8
		j3 = j7
		goto ae
	}
	if j7 != 0 {
		goto af
	}
	ka = l4 - 16
ag:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ka
	Z = 1
a:
	m.G0 = e + 160
	return Z
e:
	if l3 == 0 {
		goto ah
	}
	if l1 == 0 {
		goto ai
	}
	if au&1 != 0 {
		goto aj
	}
ak:
	lP = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = lP
	if c != lP {
		goto al
	}
	f = l4
am:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if or&2 != 0 {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bG != 0 {
		goto ao
	}
	bH = l3
	bI = f
ap:
	bJ = bI & 15
	if 16 <= uint32(bI) {
		goto aq
	}
	lX = bH
ar:
	if bJ != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
m:
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+4))
	oy = m.T0[ox].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0+128, l1, l3, f)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto b
	}
at:
	o2 = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = o2 + base.I64_extend_i32_u(f)
	if l4 == f {
		dN = l4
		goto f
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	bK = l1 + f
	dH = oA
	bL = f
	lY = 0
	dI = f + l3
au:
	if dH&1 != 0 {
		goto av
	}
aw:
	bR = l0 + 664
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	ma = oE & 15
	if ma != 0 {
		goto ax
	}
ay:
	aB = 16
	bX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bX != 0 {
		goto az
	}
	bY = bR
	bZ = aB
aA:
	b0 = bZ & 15
	if 16 <= uint32(bZ) {
		goto aB
	}
	mi = bY
aC:
	if b0 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
n:
	aD = l0 + 628
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if oF&2 != 0 {
		goto aE
	}
	mj = e
aF:
	Fn17486(m, b, mj)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto b
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	oI = oH & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oI)
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	mk = oJ & 2
	ml = 1
	mm = 0
	if (base.B2i32(dI == mm)|lY)&ml == mm {
		goto aG
	}
	if mk != 0 {
		X = l4
		Y = ml
		goto c
	}
	W = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	if b2 == W {
		goto aH
	}
	if b2 != 1 {
		goto aI
	}
	dL = W
	my = W
aJ:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(e+dL))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(aD+dL))))
	mz = my | (oS ^ oT)
aK:
	dM = mz
aL:
	if dM != 0 {
		goto aM
	}
	mA = l4
aN:
	X = mA
	Y = base.B2i32(dM == 0)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	Z = Y
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 0
	n = l0 + 304
	E = l0 + 256
	bj = l0 + 288
	n1 = m.G0
	k = n1 + -64
	kb = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(E)+28))
	kf = *(*int32)(unsafe.Add(a, uint32(E)+24))
	kg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(E)))
	n2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = n
	bl = 23628256
	aq = 64
	bm = n2
aO:
	do = kl
	dp = kk
	km = bm
	dq = kj
	dr = ki
	kn = 1634760805
	ko = kh
	kp = 857760878
	kq = kd
	kr = 2036477234
	ks = kf
	kt = kb
	ku = ke
	kv = kg
	kw = kc
	kx = 1797285236
	ky = 22
aP:
	kz = dr + kx
	F = 16
	kA = base.I32_rotl(kt^kz, F)
	kB = kA + ku
	G = 12
	kC = base.I32_rotl(kB^dr, G)
	kD = kC + kz
	kE = do + kn
	kF = base.I32_rotl(km^kE, F)
	kG = kF + ko
	kH = base.I32_rotl(kG^do, G)
	kI = kH + kE
	H = 8
	kJ = base.I32_rotl(kI^kF, H)
	kK = kJ + kG
	I = 7
	kL = base.I32_rotl(kK^kH, I)
	kM = kD + kL
	kN = dq + kr
	kO = base.I32_rotl(kw^kN, F)
	kP = kO + ks
	kQ = base.I32_rotl(kP^dq, G)
	kR = kQ + kN
	kS = base.I32_rotl(kR^kO, H)
	kT = base.I32_rotl(kM^kS, F)
	kU = dp + kp
	kV = base.I32_rotl(kq^kU, F)
	kW = kV + kv
	kX = base.I32_rotl(kW^dp, G)
	kY = kX + kU
	kZ = base.I32_rotl(kY^kV, H)
	k0 = kZ + kW
	k1 = kT + k0
	k2 = base.I32_rotl(k1^kL, G)
	ds = k2 + kM
	dt = base.I32_rotl(ds^kT, H)
	du = dt + k1
	k3 = base.I32_rotl(du^k2, I)
	k4 = base.I32_rotl(kA^kD, H)
	k5 = k4 + kB
	k6 = base.I32_rotl(k5^kC, I)
	k7 = k6 + kR
	k8 = base.I32_rotl(k7^kZ, F)
	k9 = k8 + kK
	la = base.I32_rotl(k9^k6, G)
	dv = la + k7
	dw = base.I32_rotl(dv^k8, H)
	dx = dw + k9
	lb = base.I32_rotl(dx^la, I)
	lc = kP + kS
	ld = base.I32_rotl(lc^kQ, I)
	le = ld + kY
	lf = base.I32_rotl(le^kJ, F)
	lg = lf + k5
	lh = base.I32_rotl(lg^ld, G)
	dy = lh + le
	dz = base.I32_rotl(dy^lf, H)
	dA = dz + lg
	li = base.I32_rotl(dA^lh, I)
	lj = base.I32_rotl(kX^k0, I)
	lk = lj + kI
	ll = base.I32_rotl(k4^lk, F)
	lm = ll + lc
	ln = base.I32_rotl(lm^lj, G)
	dB = ln + lk
	dC = base.I32_rotl(dB^ll, H)
	dD = dC + lm
	lo = base.I32_rotl(dD^ln, I)
	lp = 2
	lq = ky - lp
	if uint32(lp) < uint32(lq) {
		do = k3
		dp = lo
		km = dz
		dq = li
		dr = lb
		kn = dB
		ko = dx
		kp = dy
		kq = dw
		kr = dv
		ks = dD
		kt = dC
		ku = dA
		kv = du
		kw = dt
		kx = ds
		ky = lq
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = dC + kb
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = dt + kc
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = dw + kd
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = dz + bm
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = dA + ke
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = dD + kf
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = du + kg
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = dx + kh
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = lb + ki
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = li + kj
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = lo + kk
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = k3 + kl
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ds + 1797285236
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dv + 2036477234
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dy + 857760878
	*(*int32)(unsafe.Add(a, uint32(k))) = dB + 1634760805
	lr = 64
	if uint32(lr) <= uint32(aq) {
		goto aQ
	}
	S = aq
aR:
	ls = 0
	if aq != 1 {
		goto aS
	}
	bn = ls
aT:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(bn+k))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bn))))
	ob = n9 ^ oa
	*(*uint8)(unsafe.Add(a, uint32(bk+bn))) = uint8(ob)
aU:
	lw = aq - S
	if lw != 0 {
		bk = bk + S
		bl = bl + S
		aq = lw
		bm = bm + 1
		goto aO
	}
	lx = 0
	oc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(n)+28))
	mE = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = of
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lx
	og = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = og & 268435455
	oh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dG = 268435452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oh & dG
	oi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oi & dG
	oj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oj & dG
	mF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = mF
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = mF
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	ly = ok | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(ly)
	if c == -1 {
		au = ly
		goto e
	}
	bo = l0 + 644
	as = 13
	bp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bp != 0 {
		goto aV
	}
	bq = bo
	br = as
aW:
	bs = br & 15
	if 16 <= uint32(br) {
		goto aX
	}
	lC = bq
aY:
	if bs != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	lD = ol | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(lD)
	au = lD
	goto e
w:
	mH = m.G0
	g = mH + -64
	dP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	mI = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = e
	aF = 23628256
	aa = 128
	aG = mI
a0:
	b4 = dZ
	b5 = dY
	d0 = aG
	b6 = dX
	b7 = dW
	d1 = 1634760805
	d2 = dV
	d3 = 857760878
	d4 = dR
	d5 = 2036477234
	d6 = dT
	d7 = dP
	d8 = dS
	d9 = dU
	ea = dQ
	eb = 1797285236
	ec = 22
a1:
	ed = b7 + eb
	o = 16
	ee = base.I32_rotl(d7^ed, o)
	ef = ee + d8
	p = 12
	eg = base.I32_rotl(ef^b7, p)
	eh = eg + ed
	ei = b4 + d1
	ej = base.I32_rotl(d0^ei, o)
	ek = ej + d2
	el = base.I32_rotl(ek^b4, p)
	em = el + ei
	q = 8
	en = base.I32_rotl(em^ej, q)
	eo = en + ek
	r = 7
	ep = base.I32_rotl(eo^el, r)
	eq = eh + ep
	er = b6 + d5
	es = base.I32_rotl(ea^er, o)
	et = es + d6
	eu = base.I32_rotl(et^b6, p)
	ev = eu + er
	ew = base.I32_rotl(ev^es, q)
	ex = base.I32_rotl(eq^ew, o)
	ey = b5 + d3
	ez = base.I32_rotl(d4^ey, o)
	eA = ez + d9
	eB = base.I32_rotl(eA^b5, p)
	eC = eB + ey
	eD = base.I32_rotl(eC^ez, q)
	eE = eD + eA
	eF = ex + eE
	eG = base.I32_rotl(eF^ep, p)
	b8 = eG + eq
	b9 = base.I32_rotl(b8^ex, q)
	ca = b9 + eF
	eH = base.I32_rotl(ca^eG, r)
	eI = base.I32_rotl(ee^eh, q)
	eJ = eI + ef
	eK = base.I32_rotl(eJ^eg, r)
	eL = eK + ev
	eM = base.I32_rotl(eL^eD, o)
	eN = eM + eo
	eO = base.I32_rotl(eN^eK, p)
	cb = eO + eL
	cc = base.I32_rotl(cb^eM, q)
	cd = cc + eN
	eP = base.I32_rotl(cd^eO, r)
	eQ = et + ew
	eR = base.I32_rotl(eQ^eu, r)
	eS = eR + eC
	eT = base.I32_rotl(eS^en, o)
	eU = eT + eJ
	eV = base.I32_rotl(eU^eR, p)
	ce = eV + eS
	cf = base.I32_rotl(ce^eT, q)
	cg = cf + eU
	eW = base.I32_rotl(cg^eV, r)
	eX = base.I32_rotl(eB^eE, r)
	eY = eX + em
	eZ = base.I32_rotl(eI^eY, o)
	e0 = eZ + eQ
	e1 = base.I32_rotl(e0^eX, p)
	ch = e1 + eY
	ci = base.I32_rotl(ch^eZ, q)
	cj = ci + e0
	e2 = base.I32_rotl(cj^e1, r)
	e3 = 2
	e4 = ec - e3
	if uint32(e3) < uint32(e4) {
		b4 = eH
		b5 = e2
		d0 = cf
		b6 = eW
		b7 = eP
		d1 = ch
		d2 = cd
		d3 = ce
		d4 = cc
		d5 = cb
		d6 = cj
		d7 = ci
		d8 = cg
		d9 = ca
		ea = b9
		eb = b8
		ec = e4
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ci + dP
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = b9 + dQ
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = cc + dR
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cf + aG
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cg + dS
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cj + dT
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ca + dU
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cd + dV
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = eP + dW
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = eW + dX
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e2 + dY
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eH + dZ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b8 + 1797285236
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cb + 2036477234
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ce + 857760878
	*(*int32)(unsafe.Add(a, uint32(g))) = ch + 1634760805
	e5 = 64
	if uint32(e5) <= uint32(aa) {
		goto a2
	}
	N = aa
a3:
	e6 = 0
	if aa != 1 {
		goto a4
	}
	aH = e6
a5:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(aH+g))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF+aH))))
	mR = mP ^ mQ
	*(*uint8)(unsafe.Add(a, uint32(aE+aH))) = uint8(mR)
a6:
	fa = aa - N
	if fa != 0 {
		aE = aE + N
		aF = aF + N
		aa = fa
		aG = aG + 1
		goto a0
	}
	fb = 0
	mS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	mC = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fb
	mW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mW & 268435455
	mX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = 268435452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mX & cm
	mY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mY & cm
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mZ & cm
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	cn = e + 48
	oU = *(*int64)(unsafe.Add(a, uint32(l0)+644))
	*(*int64)(unsafe.Add(a, uint32(cn))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l0)+652))
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = oV
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if m0&2 != 0 {
		goto a7
	}
	if c == 0 {
		goto d
	}
	fn = 0
	if c != 1 {
		goto a8
	}
	aJ = fn
a9:
	fw = aJ + L
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(fx)
	nc = nb ^ fx
	*(*uint8)(unsafe.Add(a, uint32(l1+aJ))) = uint8(nc)
d:
	cq = (0 - c) & 15
	if cq != 0 {
		goto ba
	}
bb:
	fy = cq + c
	J = fy + 32
	dk = fy + L
	K = cn
	jW = 128
	goto V
a2:
	N = e5
	goto a3
a4:
	ab = e6
bc:
	e7 = aE + ab
	e8 = ab + g
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	e9 = aF + ab
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	mL = mJ ^ mK
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(mL)
	ck = 1
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(e8+ck))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(e9+ck))))
	mO = mM ^ mN
	*(*uint8)(unsafe.Add(a, uint32(e7+ck))) = uint8(mO)
	cl = ab + 2
	if N&126 != cl {
		ab = cl
		goto bc
	}
	if N&1 == 0 {
		goto a6
	}
	aH = cl
	goto a5
a7:
	if c == 0 {
		goto d
	}
	fc = 0
	if c != 1 {
		goto bd
	}
	aI = fc
be:
	fl = aI + L
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aI))))
	fm = m5 ^ m6
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(fm)
	*(*uint8)(unsafe.Add(a, uint32(l1+aI))) = uint8(fm)
	goto d
bd:
	ac = fc
bf:
	fd = l1 + ac
	fe = ac + e
	ff = fe - -64
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	fg = l3 + ac
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	fh = m1 ^ m2
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(fh)
	fi = 1
	fj = fe + 65
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(fg+fi))))
	fk = m3 ^ m4
	*(*uint8)(unsafe.Add(a, uint32(fd+fi))) = uint8(fk)
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(fk)
	co = ac + 2
	if c&126 != co {
		ac = co
		goto bf
	}
	if c&1 == 0 {
		goto d
	}
	aI = co
	goto be
a8:
	ad = fn
bg:
	fo = l1 + ad
	fp = l3 + ad
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	fr = ad + e
	fs = fr - -64
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	m8 = fq ^ m7
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(fq)
	ft = fr + 65
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	fu = 1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fp+fu))))
	*(*uint8)(unsafe.Add(a, uint32(ft))) = uint8(fv)
	na = m9 ^ fv
	*(*uint8)(unsafe.Add(a, uint32(fo+fu))) = uint8(na)
	cp = ad + 2
	if c&126 != cp {
		ad = cp
		goto bg
	}
	if c&1 == 0 {
		goto d
	}
	aJ = cp
	goto a9
ba:
	base.MemoryFill(m, c+L, int32(0), cq)
	goto bb
z:
	O = gQ
	goto A
B:
	af = gR
bh:
	gS = aK + af
	gT = af + h
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = aL + af
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	nh = nf ^ ng
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(nh)
	cH = 1
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(gT+cH))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(gU+cH))))
	nk = ni ^ nj
	*(*uint8)(unsafe.Add(a, uint32(gS+cH))) = uint8(nk)
	cI = af + 2
	if O&126 != cI {
		af = cI
		goto bh
	}
	if O&1 == 0 {
		goto D
	}
	aN = cI
	goto C
I:
	if aS != 0 {
		goto bi
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aS
	goto h
bk:
	base.MemoryCopy(m, gY, aO, ag)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ag + aP
	goto h
E:
	gX = l0 + 584
	gY = gX + aP
	ah = 16 - aP
	if uint32(ag) < uint32(ah) {
		goto bk
	}
	if ah != 0 {
		goto bl
	}
bm:
	Fn17485(m, b, gX, 16, 1)
	a = m.M
	aQ = aO + ah
	aR = ag - ah
	goto F
bl:
	base.MemoryCopy(m, gY, aO, ah)
	goto bm
G:
	gZ = aR & -16
	Fn17485(m, b, aQ, gZ, 1)
	a = m.M
	g0 = aQ + gZ
	goto H
bi:
	base.MemoryCopy(m, l0+584, g0, aS)
	goto bj
J:
	if c != 0 {
		goto bn
	}
bo:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aX != 0 {
		goto bp
	}
	aY = l1
	aZ = c
bq:
	a0 = aZ & 15
	if 16 <= uint32(aZ) {
		goto br
	}
	ir = aY
bs:
	if a0 != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
p:
	goto j
bn:
	nx = m.G0
	i = nx + -64
	g1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	ny = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = l1
	aU = l3
	ai = c
	aV = ny
bu:
	cK = hb
	cL = ha
	hc = aV
	cM = g9
	cN = g8
	hd = 1634760805
	he = g7
	hf = 857760878
	hg = g3
	hh = 2036477234
	hi = g5
	hj = g1
	hk = g4
	hl = g6
	hm = g2
	hn = 1797285236
	ho = 22
bv:
	hp = cN + hn
	w = 16
	hq = base.I32_rotl(hj^hp, w)
	hr = hq + hk
	x = 12
	hs = base.I32_rotl(hr^cN, x)
	ht = hs + hp
	hu = cK + hd
	hv = base.I32_rotl(hc^hu, w)
	hw = hv + he
	hx = base.I32_rotl(hw^cK, x)
	hy = hx + hu
	y = 8
	hz = base.I32_rotl(hy^hv, y)
	hA = hz + hw
	z = 7
	hB = base.I32_rotl(hA^hx, z)
	hC = ht + hB
	hD = cM + hh
	hE = base.I32_rotl(hm^hD, w)
	hF = hE + hi
	hG = base.I32_rotl(hF^cM, x)
	hH = hG + hD
	hI = base.I32_rotl(hH^hE, y)
	hJ = base.I32_rotl(hC^hI, w)
	hK = cL + hf
	hL = base.I32_rotl(hg^hK, w)
	hM = hL + hl
	hN = base.I32_rotl(hM^cL, x)
	hO = hN + hK
	hP = base.I32_rotl(hO^hL, y)
	hQ = hP + hM
	hR = hJ + hQ
	hS = base.I32_rotl(hR^hB, x)
	cO = hS + hC
	cP = base.I32_rotl(cO^hJ, y)
	cQ = cP + hR
	hT = base.I32_rotl(cQ^hS, z)
	hU = base.I32_rotl(hq^ht, y)
	hV = hU + hr
	hW = base.I32_rotl(hV^hs, z)
	hX = hW + hH
	hY = base.I32_rotl(hX^hP, w)
	hZ = hY + hA
	h0 = base.I32_rotl(hZ^hW, x)
	cR = h0 + hX
	cS = base.I32_rotl(cR^hY, y)
	cT = cS + hZ
	h1 = base.I32_rotl(cT^h0, z)
	h2 = hF + hI
	h3 = base.I32_rotl(h2^hG, z)
	h4 = h3 + hO
	h5 = base.I32_rotl(h4^hz, w)
	h6 = h5 + hV
	h7 = base.I32_rotl(h6^h3, x)
	cU = h7 + h4
	cV = base.I32_rotl(cU^h5, y)
	cW = cV + h6
	h8 = base.I32_rotl(cW^h7, z)
	h9 = base.I32_rotl(hN^hQ, z)
	ia = h9 + hy
	ib = base.I32_rotl(hU^ia, w)
	ic = ib + h2
	id = base.I32_rotl(ic^h9, x)
	cX = id + ia
	cY = base.I32_rotl(cX^ib, y)
	cZ = cY + ic
	ie = base.I32_rotl(cZ^id, z)
	ig = 2
	ih = ho - ig
	if uint32(ig) < uint32(ih) {
		cK = hT
		cL = ie
		hc = cV
		cM = h8
		cN = h1
		hd = cX
		he = cT
		hf = cU
		hg = cS
		hh = cR
		hi = cZ
		hj = cY
		hk = cW
		hl = cQ
		hm = cP
		hn = cO
		ho = ih
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = cY + g1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = cP + g2
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cS + g3
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = cV + aV
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = cW + g4
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cZ + g5
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cQ + g6
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cT + g7
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h1 + g8
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h8 + g9
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ie + ha
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hT + hb
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cO + 1797285236
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cR + 2036477234
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cU + 857760878
	*(*int32)(unsafe.Add(a, uint32(i))) = cX + 1634760805
	ii = 64
	if uint32(ii) <= uint32(ai) {
		goto bw
	}
	P = ai
bx:
	ij = 0
	if ai != 1 {
		goto by
	}
	aW = ij
bz:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(aW+i))))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aW))))
	nH = nF ^ nG
	*(*uint8)(unsafe.Add(a, uint32(aT+aW))) = uint8(nH)
bA:
	in = ai - P
	if in != 0 {
		aT = aT + P
		aU = aU + P
		ai = in
		aV = aV + 1
		goto bu
	}
	goto bo
bw:
	P = ii
	goto bx
by:
	aj = ij
bB:
	ik = aT + aj
	il = aj + i
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	im = aU + aj
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	nB = nz ^ nA
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(nB)
	c0 = 1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(il+c0))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(im+c0))))
	nE = nC ^ nD
	*(*uint8)(unsafe.Add(a, uint32(ik+c0))) = uint8(nE)
	c1 = aj + 2
	if P&126 != c1 {
		aj = c1
		goto bB
	}
	if P&1 == 0 {
		goto bA
	}
	aW = c1
	goto bz
bt:
	if a0 != 0 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a0
	goto p
bE:
	if c != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c + aX
	goto p
bp:
	io = l0 + 584
	ip = io + aX
	ak = 16 - aX
	if uint32(c) < uint32(ak) {
		goto bE
	}
	if ak != 0 {
		goto bH
	}
bI:
	Fn17485(m, b, io, 16, 1)
	a = m.M
	aY = l1 + ak
	aZ = c - ak
	goto bq
bH:
	base.MemoryCopy(m, ip, l1, ak)
	goto bI
br:
	iq = aZ & -16
	Fn17485(m, b, aY, iq, 1)
	a = m.M
	ir = aY + iq
	goto bs
bF:
	base.MemoryCopy(m, ip, l1, c)
	goto bG
bC:
	base.MemoryCopy(m, l0+584, ir, a0)
	goto bD
O:
	if a4 != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a4
	goto i
bL:
	if c != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c + a1
	goto i
K:
	is = l0 + 584
	it = is + a1
	al = 16 - a1
	if uint32(c) < uint32(al) {
		goto bL
	}
	if al != 0 {
		goto bO
	}
bP:
	Fn17485(m, b, is, 16, 1)
	a = m.M
	a2 = l3 + al
	a3 = c - al
	goto L
bO:
	base.MemoryCopy(m, it, l3, al)
	goto bP
M:
	iu = a3 & -16
	Fn17485(m, b, a2, iu, 1)
	a = m.M
	iv = a2 + iu
	goto N
bM:
	base.MemoryCopy(m, it, l3, c)
	goto bN
bJ:
	base.MemoryCopy(m, l0+584, iv, a4)
	goto bK
P:
	nI = m.G0
	j = nI + -64
	iw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(l)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	nJ = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = l1
	a6 = l3
	am = c
	a7 = nJ
bQ:
	c2 = iG
	c3 = iF
	iH = a7
	c4 = iE
	c5 = iD
	iI = 1634760805
	iJ = iC
	iK = 857760878
	iL = iy
	iM = 2036477234
	iN = iA
	iO = iw
	iP = iz
	iQ = iB
	iR = ix
	iS = 1797285236
	iT = 22
bR:
	iU = c5 + iS
	A = 16
	iV = base.I32_rotl(iO^iU, A)
	iW = iV + iP
	B = 12
	iX = base.I32_rotl(iW^c5, B)
	iY = iX + iU
	iZ = c2 + iI
	i0 = base.I32_rotl(iH^iZ, A)
	i1 = i0 + iJ
	i2 = base.I32_rotl(i1^c2, B)
	i3 = i2 + iZ
	C = 8
	i4 = base.I32_rotl(i3^i0, C)
	i5 = i4 + i1
	D = 7
	i6 = base.I32_rotl(i5^i2, D)
	i7 = iY + i6
	i8 = c4 + iM
	i9 = base.I32_rotl(iR^i8, A)
	ja = i9 + iN
	jb = base.I32_rotl(ja^c4, B)
	jc = jb + i8
	jd = base.I32_rotl(jc^i9, C)
	je = base.I32_rotl(i7^jd, A)
	jf = c3 + iK
	jg = base.I32_rotl(iL^jf, A)
	jh = jg + iQ
	ji = base.I32_rotl(jh^c3, B)
	jj = ji + jf
	jk = base.I32_rotl(jj^jg, C)
	jl = jk + jh
	jm = je + jl
	jn = base.I32_rotl(jm^i6, B)
	c6 = jn + i7
	c7 = base.I32_rotl(c6^je, C)
	c8 = c7 + jm
	jo = base.I32_rotl(c8^jn, D)
	jp = base.I32_rotl(iV^iY, C)
	jq = jp + iW
	jr = base.I32_rotl(jq^iX, D)
	js = jr + jc
	jt = base.I32_rotl(js^jk, A)
	ju = jt + i5
	jv = base.I32_rotl(ju^jr, B)
	c9 = jv + js
	da = base.I32_rotl(c9^jt, C)
	db = da + ju
	jw = base.I32_rotl(db^jv, D)
	jx = ja + jd
	jy = base.I32_rotl(jx^jb, D)
	jz = jy + jj
	jA = base.I32_rotl(jz^i4, A)
	jB = jA + jq
	jC = base.I32_rotl(jB^jy, B)
	dc = jC + jz
	dd = base.I32_rotl(dc^jA, C)
	de = dd + jB
	jD = base.I32_rotl(de^jC, D)
	jE = base.I32_rotl(ji^jl, D)
	jF = jE + i3
	jG = base.I32_rotl(jp^jF, A)
	jH = jG + jx
	jI = base.I32_rotl(jH^jE, B)
	df = jI + jF
	dg = base.I32_rotl(df^jG, C)
	dh = dg + jH
	jJ = base.I32_rotl(dh^jI, D)
	jK = 2
	jL = iT - jK
	if uint32(jK) < uint32(jL) {
		c2 = jo
		c3 = jJ
		iH = dd
		c4 = jD
		c5 = jw
		iI = df
		iJ = db
		iK = dc
		iL = da
		iM = c9
		iN = dh
		iO = dg
		iP = de
		iQ = c8
		iR = c7
		iS = c6
		iT = jL
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = dg + iw
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = c7 + ix
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = da + iy
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = dd + a7
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = de + iz
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dh + iA
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = c8 + iB
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = db + iC
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = jw + iD
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = jD + iE
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = jJ + iF
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = jo + iG
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c6 + 1797285236
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c9 + 2036477234
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dc + 857760878
	*(*int32)(unsafe.Add(a, uint32(j))) = df + 1634760805
	jM = 64
	if uint32(jM) <= uint32(am) {
		goto bS
	}
	Q = am
bT:
	jN = 0
	if am != 1 {
		goto bU
	}
	a8 = jN
bV:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(a8+j))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a8))))
	nS = nQ ^ nR
	*(*uint8)(unsafe.Add(a, uint32(a5+a8))) = uint8(nS)
bW:
	jR = am - Q
	if jR != 0 {
		a5 = a5 + Q
		a6 = a6 + Q
		am = jR
		a7 = a7 + 1
		goto bQ
	}
	goto j
bS:
	Q = jM
	goto bT
bU:
	an = jN
bX:
	jO = a5 + an
	jP = an + j
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = a6 + an
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	nM = nK ^ nL
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(nM)
	di = 1
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(jP+di))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(jQ+di))))
	nP = nN ^ nO
	*(*uint8)(unsafe.Add(a, uint32(jO+di))) = uint8(nP)
	dj = an + 2
	if Q&126 != dj {
		an = dj
		goto bX
	}
	if Q&1 == 0 {
		goto bW
	}
	a8 = dj
	goto bV
U:
	if bd != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bd
	goto k
b0:
	if R != 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = R + ba
	goto k
Q:
	jS = l0 + 584
	jT = jS + ba
	ao = 16 - ba
	if uint32(R) < uint32(ao) {
		goto b0
	}
	if ao != 0 {
		goto b3
	}
b4:
	Fn17485(m, b, jS, 16, 1)
	a = m.M
	bb = a9 + ao
	bc = R - ao
	goto R
b3:
	base.MemoryCopy(m, jT, a9, ao)
	goto b4
S:
	jU = bc & -16
	Fn17485(m, b, bb, jU, 1)
	a = m.M
	jV = bb + jU
	goto T
b1:
	base.MemoryCopy(m, jT, a9, R)
	goto b2
bY:
	base.MemoryCopy(m, l0+584, jV, bd)
	goto bZ
aa:
	if bh != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bh
	goto l
b7:
	if J != 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = J + be
	goto l
W:
	jX = l0 + 584
	jY = jX + be
	ap = 16 - be
	if uint32(J) < uint32(ap) {
		goto b7
	}
	if ap != 0 {
		goto ca
	}
cb:
	Fn17485(m, b, jX, 16, 1)
	a = m.M
	bf = K + ap
	bg = J - ap
	goto X
ca:
	base.MemoryCopy(m, jY, K, ap)
	goto cb
Y:
	jZ = bg & -16
	Fn17485(m, b, bf, jZ, 1)
	a = m.M
	j0 = bf + jZ
	goto Z
b8:
	base.MemoryCopy(m, jY, K, J)
	goto b9
b5:
	base.MemoryCopy(m, l0+584, j0, bh)
	goto b6
b:
	return 0
ab:
	j1 = dl
	goto ac
ad:
	oY = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = oZ
	ka = l4
	goto ag
af:
	dn = 0
	if uint32(l4) < 17 {
		Z = dn
		goto a
	}
	j9 = l4 - 16
	if j9 == 0 {
		Z = dn
		goto a
	}
	base.MemoryFill(m, dm-l4+16, int32(0), j9)
	Z = dn
	goto a
aQ:
	S = lr
	goto aR
aS:
	ar = ls
cc:
	lt = bk + ar
	lu = ar + k
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	lv = bl + ar
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	n5 = n3 ^ n4
	*(*uint8)(unsafe.Add(a, uint32(lt))) = uint8(n5)
	dE = 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(lu+dE))))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(lv+dE))))
	n8 = n6 ^ n7
	*(*uint8)(unsafe.Add(a, uint32(lt+dE))) = uint8(n8)
	dF = ar + 2
	if S&126 != dF {
		ar = dF
		goto cc
	}
	if S&1 == 0 {
		goto aU
	}
	bn = dF
	goto aT
aZ:
	if bs != 0 {
		goto cd
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bs
	goto o
cf:
	base.MemoryCopy(m, lA, bo, as)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = as + bp
	goto o
aV:
	lz = l0 + 584
	lA = lz + bp
	at = 16 - bp
	if uint32(as) < uint32(at) {
		goto cf
	}
	if at != 0 {
		goto cg
	}
ch:
	Fn17485(m, b, lz, 16, 1)
	a = m.M
	bq = bo + at
	br = as - at
	goto aW
cg:
	base.MemoryCopy(m, lA, bo, at)
	goto ch
aX:
	lB = br & -16
	Fn17485(m, b, bq, lB, 1)
	a = m.M
	lC = bq + lB
	goto aY
cd:
	base.MemoryCopy(m, l0+584, lC, bs)
	goto ce
q:
	mB = 0
	X = mB
	Y = mB
	goto c
f:
	X = dN
	Y = 1
	goto c
ah:
	bK = l1
	dH = au
	bL = c
	lY = base.B2i32(l4 == c)
	dI = 0
	goto au
ai:
	o0 = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	if o0 != 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bt != 0 {
		goto ci
	}
	bu = l3
	bv = l4
cj:
	bw = bv & 15
	if 16 <= uint32(bv) {
		goto ck
	}
	lH = bu
cl:
	if bw != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
r:
	o1 = *(*int64)(unsafe.Add(a, uint32(l0)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = o1 + base.I64_extend_i32_u(l4)
	lI = 1
	om = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	on = om | lI
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(on)
	X = l4
	Y = lI
	goto c
cm:
	if bw != 0 {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bw
	goto r
cp:
	if l4 != 0 {
		goto cq
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l4 + bt
	goto r
ci:
	lE = l0 + 584
	lF = lE + bt
	av = 16 - bt
	if uint32(l4) < uint32(av) {
		goto cp
	}
	if av != 0 {
		goto cs
	}
ct:
	Fn17485(m, b, lE, 16, 1)
	a = m.M
	bu = l3 + av
	bv = l4 - av
	goto cj
cs:
	base.MemoryCopy(m, lF, l3, av)
	goto ct
ck:
	lG = bv & -16
	Fn17485(m, b, bu, lG, 1)
	a = m.M
	lH = bu + lG
	goto cl
cq:
	base.MemoryCopy(m, lF, l3, l4)
	goto cr
cn:
	base.MemoryCopy(m, l0+584, lH, bw)
	goto co
aj:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	lJ = oo & 15
	if lJ != 0 {
		goto cu
	}
	lO = au
cv:
	oq = lO & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oq)
	goto ak
cu:
	bx = 23628256
	T = 16 - lJ
	by = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if by != 0 {
		goto cw
	}
	bz = bx
	bA = T
cx:
	bB = bA & 15
	if 16 <= uint32(bA) {
		goto cy
	}
	lN = bz
cz:
	if bB != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
s:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	lO = op
	goto cv
cA:
	if bB != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bB
	goto s
cD:
	if T != 0 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = T + by
	goto s
cw:
	lK = l0 + 584
	lL = lK + by
	aw = 16 - by
	if uint32(T) < uint32(aw) {
		goto cD
	}
	if aw != 0 {
		goto cG
	}
cH:
	Fn17485(m, b, lK, 16, 1)
	a = m.M
	bz = bx + aw
	bA = T - aw
	goto cx
cG:
	base.MemoryCopy(m, lL, bx, aw)
	goto cH
cy:
	lM = bA & -16
	Fn17485(m, b, bz, lM, 1)
	a = m.M
	lN = bz + lM
	goto cz
cE:
	base.MemoryCopy(m, lL, bx, T)
	goto cF
cB:
	base.MemoryCopy(m, l0+584, lN, bB)
	goto cC
al:
	if l4 != c+16 {
		goto q
	}
	f = c
	goto am
an:
	os = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	ot = *(*int32)(unsafe.Add(a, uint32(os)+4))
	ou = m.T0[ot].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0+128, l1, l3, f)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bC != 0 {
		goto cI
	}
	bD = l1
	bE = f
cJ:
	bF = bE & 15
	if 16 <= uint32(bE) {
		goto cK
	}
	lT = bD
cL:
	if bF != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
t:
	goto at
cM:
	if bF != 0 {
		goto cN
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bF
	goto t
cP:
	if f != 0 {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = f + bC
	goto t
cI:
	lQ = l0 + 584
	lR = lQ + bC
	ax = 16 - bC
	if uint32(f) < uint32(ax) {
		goto cP
	}
	if ax != 0 {
		goto cS
	}
cT:
	Fn17485(m, b, lQ, 16, 1)
	a = m.M
	bD = l1 + ax
	bE = f - ax
	goto cJ
cS:
	base.MemoryCopy(m, lR, l1, ax)
	goto cT
cK:
	lS = bE & -16
	Fn17485(m, b, bD, lS, 1)
	a = m.M
	lT = bD + lS
	goto cL
cQ:
	base.MemoryCopy(m, lR, l1, f)
	goto cR
cN:
	base.MemoryCopy(m, l0+584, lT, bF)
	goto cO
as:
	if bJ != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ
	goto m
cW:
	if f != 0 {
		goto cX
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = f + bG
	goto m
ao:
	lU = l0 + 584
	lV = lU + bG
	ay = 16 - bG
	if uint32(f) < uint32(ay) {
		goto cW
	}
	if ay != 0 {
		goto cZ
	}
c0:
	Fn17485(m, b, lU, 16, 1)
	a = m.M
	bH = l3 + ay
	bI = f - ay
	goto ap
cZ:
	base.MemoryCopy(m, lV, l3, ay)
	goto c0
aq:
	lW = bI & -16
	Fn17485(m, b, bH, lW, 1)
	a = m.M
	lX = bH + lW
	goto ar
cX:
	base.MemoryCopy(m, lV, l3, f)
	goto cY
cU:
	base.MemoryCopy(m, l0+584, lX, bJ)
	goto cV
av:
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	lZ = oB & 15
	if lZ != 0 {
		goto c1
	}
	l9 = dH
c2:
	oD = l9 & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oD)
	goto aw
c1:
	bM = 23628256
	U = 16 - lZ
	bN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bN != 0 {
		goto c3
	}
	bO = bM
	bP = U
c4:
	bQ = bP & 15
	if 16 <= uint32(bP) {
		goto c5
	}
	l8 = bO
c6:
	if bQ != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
u:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	l9 = oC
	goto c2
c7:
	if bQ != 0 {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bQ
	goto u
da:
	if U != 0 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = U + bN
	goto u
c3:
	l5 = l0 + 584
	l6 = l5 + bN
	az = 16 - bN
	if uint32(U) < uint32(az) {
		goto da
	}
	if az != 0 {
		goto dd
	}
de:
	Fn17485(m, b, l5, 16, 1)
	a = m.M
	bO = bM + az
	bP = U - az
	goto c4
dd:
	base.MemoryCopy(m, l6, bM, az)
	goto de
c5:
	l7 = bP & -16
	Fn17485(m, b, bO, l7, 1)
	a = m.M
	l8 = bO + l7
	goto c6
db:
	base.MemoryCopy(m, l6, bM, U)
	goto dc
c8:
	base.MemoryCopy(m, l0+584, l8, bQ)
	goto c9
ax:
	bS = 23628256
	V = 16 - ma
	bT = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bT != 0 {
		goto df
	}
	bU = bS
	bV = V
dg:
	bW = bV & 15
	if 16 <= uint32(bV) {
		goto dh
	}
	me = bU
di:
	if bW != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
v:
	goto ay
dj:
	if bW != 0 {
		goto dk
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bW
	goto v
dm:
	if V != 0 {
		goto dn
	}
do:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V + bT
	goto v
df:
	mb = l0 + 584
	mc = mb + bT
	aA = 16 - bT
	if uint32(V) < uint32(aA) {
		goto dm
	}
	if aA != 0 {
		goto dp
	}
dq:
	Fn17485(m, b, mb, 16, 1)
	a = m.M
	bU = bS + aA
	bV = V - aA
	goto dg
dp:
	base.MemoryCopy(m, mc, bS, aA)
	goto dq
dh:
	md = bV & -16
	Fn17485(m, b, bU, md, 1)
	a = m.M
	me = bU + md
	goto di
dn:
	base.MemoryCopy(m, mc, bS, V)
	goto do
dk:
	base.MemoryCopy(m, l0+584, me, bW)
	goto dl
aD:
	if b0 != 0 {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b0
	goto n
dt:
	base.MemoryCopy(m, mg, bR, aB)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aB + bX
	goto n
az:
	mf = l0 + 584
	mg = mf + bX
	aC = 16 - bX
	if uint32(aB) < uint32(aC) {
		goto dt
	}
	if aC != 0 {
		goto du
	}
dv:
	Fn17485(m, b, mf, 16, 1)
	a = m.M
	bY = bR + aC
	bZ = aB - aC
	goto aA
du:
	base.MemoryCopy(m, mg, bR, aC)
	goto dv
aB:
	mh = bZ & -16
	Fn17485(m, b, bY, mh, 1)
	a = m.M
	mi = bY + mh
	goto aC
dr:
	base.MemoryCopy(m, l0+584, mi, b0)
	goto ds
aE:
	mj = aD
	goto aF
dw:
	dN = l4 - 16
	goto f
aG:
	if mk != 0 {
		goto dx
	}
	mn = 0
	b1 = mn
	mo = mn
dy:
	mp = e + b1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(mp))))
	mq = dI + b1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(mq))))
	mr = 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(mp+mr))))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(mq+mr))))
	ms = mo | (oK ^ oL) | (oM ^ oN)
	mt = b1 + 2
	if 16 != mt {
		b1 = mt
		mo = ms
		goto dy
	}
	if ms == 0 {
		goto dw
	}
	if bL != 0 {
		goto dz
	}
dA:
	X = 0
	Y = 0
	goto c
dx:
	o3 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = o4
	dN = l4
	goto f
dz:
	base.MemoryFill(m, bK-bL, int32(0), bL)
	goto dA
aH:
	dM = 0
	goto aL
aI:
	b3 = W
	mu = W
dB:
	mv = e + b3
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(mv))))
	mw = aD + b3
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	mx = 1
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(mv+mx))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(mw+mx))))
	dJ = mu | (oO ^ oP) | (oQ ^ oR)
	dK = b3 + 2
	if b2&-2 != dK {
		b3 = dK
		mu = dJ
		goto dB
	}
	if b2&1 == 0 {
		mz = dJ
		goto aK
	}
	dL = dK
	my = dJ
	goto aJ
aM:
	mA = W
	goto aN
}
func Fn19514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, bQ, h, aD, bR, aE, z, bS, aF, bT, bU, aG, bV, bW, aH, bX int32
	var bY, A, bZ, aI, b0, b1, b2, b3, B, b4, aJ, b5, b6, b7, aK, b8 int32
	var aL, C, b9, ca, cb, aM, cc, cd, ce, cf, D, cg, aN, ch, ci, cj int32
	var ck, cl, aO, cm, cn, aP, E, aQ, F, co, j, aR, G, k, cp, f int32
	var cq, cr, cs, H, ct, r, n, I, J, K, cu, aS, cv, L, s, aT int32
	var aU, aV, N, aW, aX, O, P, aY, aZ, Q, R, a0, S, T, a1, U int32
	var V, a2, a3, a4, a5, a6, a7, a8, a9, cw, W, ba, bb, X, bc, Y int32
	var Z, bd, aa, ab, be, ac, ad, bf, bg, ae, cx, cy, bh, cz, o, cA int32
	var cB, af, cC, bi, ag, t, cD, cE, bj, cF, ah, cG, cH, ai, cI, u int32
	var aj, cJ, cK, cL, ak, cM, i, b, cN, bk, bl, cO, cP, bm, bn, bo int32
	var v, p, cQ, w, cR, cS, bp, bq, cT, cU, cV, br, bs, cW, cX, cY int32
	var bt, bu, cZ, c0, c1, al, am, an, x, bv, c2, c3, c4, ao, bw, c5 int32
	var c6, bx, y, q, by, c7, c8, ap, c9, bz, aq, da, db, dc, l, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, ar, as, at, bA, bB, bC, au int32
	var bD, av, dn, do, bE, dp, bF, bG, c, d, dq, dr, ds, dt, aw, du int32
	var dv, dw, dx, bH, dy, dz, dA, dB, ax, dC, bI, dD, dE, bJ, dF, dG int32
	var dH, bK, dI, bL, dJ, ay, az, aA, bM, bN, bO, aB, bP, aC, e int32
	g = 0
	bQ = m.G0
	h = bQ - 16
	m.G0 = h
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aD != 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if bH == 0 {
		goto n
	}
	bI = bH
o:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bJ = Fn16441(m, l2, l1, bI, dD, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if 0 < bJ {
		bL = bJ
		goto e
	}
	Fn15026(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1136, 8401084)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bK = 0
	Fn15028(m, 57, 524292, bK, bK)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	e = g
c:
	m.G0 = h + 16
	return e
e:
	if bL != l4 {
		e = g
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	ay = 0
	if l4 == ay {
		aC = ay
		goto f
	}
	az = l3
	aA = dJ
	bM = l4
p:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bN == bO {
		goto q
	}
	aC = bN - bO
f:
	e = base.B2i32(aC == 0)
	goto c
m:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch bR - 1 {
	case 0:
		goto r
	default:
	case 4:
		goto s
	case 5:
		goto t
	}
	Fn15026(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1124, 8401084)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn15028(m, 57, 168, 8897591, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	e = g
	goto c
t:
	aK = Fn15178(m, aD)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aL = 0
	if aL < aK {
		goto u
	}
	C = aL
v:
	if C != l4 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aM == 0 {
		goto x
	}
	aN = aM
y:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ci = Fn16441(m, l2, l1, aN, ch, 3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci <= 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cn
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	co = m.G0
	j = co - 80
	m.G0 = j
	aR = h + 12
	G = *(*int32)(unsafe.Add(a, uint32(aR)))
	k = Fn15082(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	f = Fn15178(m, E)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if f <= 0 {
		goto d
	}
	if G == -1 {
		r = f
		goto g
	}
	if -5 < G {
		r = G
		goto g
	}
	Fn15026(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15027(m, 8978295, 78, 9201966)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 4, 136, H, H)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c = 0
	d = H
b:
	Fn15908(m, c, 8978295, 152)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn15083(m, k)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.G0 = j + 80
	if 0 < d {
		e = 1
		goto c
	}
	Fn15026(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1114, 8401084)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aw = 0
	Fn15028(m, 57, 524292, aw, aw)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	e = aw
	goto c
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aI == 0 {
		goto A
	}
	aJ = aI
B:
	b5 = Fn19516(m, l0, aJ, h+12, 0, l1, l2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		e = g
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bL = b7
	goto e
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(bS)+48))
	if aF != 0 {
		goto C
	}
	aG = 0
	bV = Fn19501(m, aE, l3, l4, aG, aG, l1, l2, z)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aH = bV
D:
	if aH != 0 {
		e = 1
		goto c
	}
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1071, 8401084)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 524292, A, A)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e = A
	goto c
C:
	bT = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aE, l3, l4, l1, l2, z)
	a = m.M
	bU = m.ExcPending
	if bU == 0 {
		aH = bT
		goto D
	}
a:
	return 0
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	b2 = Fn14403(m, b1)
	a = m.M
	b3 = base.I32_div_s(b2+7, int32(8))
	B = Fn15905(m, b3, 8984821, 625)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = B
	if B == 0 {
		e = g
		goto c
	}
	aJ = B
	goto B
u:
	C = aK
	goto v
w:
	Fn15026(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1094, 8401084)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	Fn15028(m, 57, 166, 8955081, h)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = g
	goto c
x:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	ce = Fn14403(m, cd)
	a = m.M
	cf = base.I32_div_s(ce+7, int32(8))
	D = Fn15905(m, cf, 8984821, 625)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = D
	if D == 0 {
		e = g
		goto c
	}
	aN = D
	goto y
z:
	Fn15026(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1105, 8401084)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aO = 0
	Fn15028(m, 57, 524292, aO, aO)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	e = g
	goto c
d:
	bG = 0
	c = bG
	d = bG
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	K = J - 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cu&4 != 0 {
		goto E
	}
	if J == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(cw+K<<2)))
	ba = 0
	bb = 16
	X = int32(uint32(W) >> (uint(bb) % 32))
	if X != 0 {
		goto G
	}
	bc = ba
H:
	if X != 0 {
		goto I
	}
	Y = W
J:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto K
	}
	bd = 0
L:
	if Z != 0 {
		goto M
	}
	aa = Y
N:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto O
	}
	be = 0
P:
	if ab != 0 {
		goto Q
	}
	ac = aa
R:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto S
	}
	bf = 0
T:
	if ad != 0 {
		goto U
	}
	bg = ac
V:
	ae = K<<5 | base.B2i32(W != ba) | bc | bd | be | bf + base.B2i32(1 < uint32(bg))
h:
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	cy = Fn14403(m, cx)
	a = m.M
	bh = base.I32_div_s(cy+7, int32(8))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	o = (ae - 1) & 7
	if int32(uint32(cz)>>(uint(o)%32)) != 0 {
		goto W
	}
	bi = 0
	ag = base.B2i32(o == bi)
	t = bh - ag
	if t < f+2 {
		goto X
	}
	ah = t - f - 2
	if r == -3 {
		u = ah
		goto i
	}
	if r <= ah {
		u = r
		goto i
	}
	Fn15026(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn15027(m, 8978295, 99, 9201966)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 4, 109, ai, ai)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	c = 0
	d = ai
	goto b
E:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < aS {
		goto Y
	}
	a8 = I
Z:
	if J != 0 {
		goto aa
	}
	a9 = 0
ab:
	ae = a9
	goto h
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	L = cv
	s = K
	aT = I
	aU = aS
	aV = I
ac:
	if s != 0 {
		goto ad
	}
	N = -1
ae:
	aW = 0
	aX = 16
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = int32(uint32(O) >> (uint(aX) % 32))
	if P != 0 {
		goto af
	}
	aY = aW
ag:
	aZ = 0
	if P != 0 {
		goto ah
	}
	Q = O
ai:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto aj
	}
	a0 = aZ
ak:
	if R != 0 {
		goto al
	}
	S = Q
am:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto an
	}
	a1 = 0
ao:
	if T != 0 {
		goto ap
	}
	U = S
aq:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto ar
	}
	a2 = 0
as:
	if V != 0 {
		goto at
	}
	a3 = U
au:
	if s != 0 {
		goto av
	}
	a4 = aY | base.B2i32(O != aZ) | a0 | a1 | a2 + base.B2i32(1 < uint32(a3))
aw:
	a5 = (N^-1)&32 + aT + a4
	a6 = 1
	a7 = aU - a6
	if a7 != 0 {
		L = L + 4
		s = s - a6
		aT = a5
		aU = a7
		aV = N
		goto ac
	}
	a8 = a5
	goto Z
ad:
	N = aV
	goto ae
af:
	aY = aX
	goto ag
ah:
	Q = P
	goto ai
aj:
	a0 = 8
	goto ak
al:
	S = R
	goto am
an:
	a1 = 4
	goto ao
ap:
	U = T
	goto aq
ar:
	a2 = 2
	goto as
at:
	a3 = V
	goto au
av:
	a4 = aW
	goto aw
aa:
	a9 = a8
	goto ab
F:
	ae = 0
	goto h
G:
	bc = bb
	goto H
I:
	Y = X
	goto J
K:
	bd = 8
	goto L
M:
	aa = Z
	goto N
O:
	be = 4
	goto P
Q:
	ac = ab
	goto R
S:
	bf = 2
	goto T
U:
	bg = ad
	goto V
W:
	Fn15026(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15027(m, 8978295, 85, 9201966)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 4, 133, af, af)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	c = 0
	d = af
	goto b
X:
	Fn15026(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn15027(m, 8978295, 93, 9201966)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bj = 0
	Fn15028(m, 4, 109, bj, bj)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	c = 0
	d = bi
	goto b
i:
	aj = F + ag
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj+t-1))))
	if cJ != 188 {
		goto ax
	}
	i = t + (f ^ -1)
	b = Fn15905(m, i, 8978295, 108)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	bk = i + aj
	if aQ != 0 {
		goto ay
	}
	bl = E
az:
	cO = Fn16473(m, b, i, bk, f, bl)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO < 0 {
		goto aA
	}
	if i <= 0 {
		goto j
	}
	bm = 3
	bn = i & bm
	bo = 0
	if uint32(bm) <= uint32(ah) {
		goto aB
	}
	am = bo
aC:
	an = F + (am + ag)
	x = b + am
	bv = bn
aD:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	c4 = c2 ^ c3
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c4)
	ao = 1
	bw = bv - ao
	if bw != 0 {
		an = an + ao
		x = x + ao
		bv = bw
		goto aD
	}
j:
	if o != 0 {
		goto aE
	}
aF:
	if o != 0 {
		goto aG
	}
	bx = -1
aH:
	y = 0
aI:
	q = y + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b+y))))
	if by != 0 {
		goto aJ
	}
	if y < i-1 {
		y = q
		goto aI
	}
aJ:
	if by != 1 {
		goto aK
	}
	bz = f - bh - bx
	aq = i - q
	if u&-3 == -4 {
		goto k
	}
	if u+bz+q == -1 {
		goto k
	}
	Fn15026(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15027(m, 8978295, 126, 9201966)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	Fn15028(m, 4, 136, 8962737, j)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	c = b
	d = 0
	goto b
ax:
	Fn15026(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn15027(m, 8978295, 103, 9201966)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 4, 134, ak, ak)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	c = 0
	d = ak
	goto b
ay:
	bl = aQ
	goto az
aA:
	c = b
	d = 0
	goto b
aB:
	v = bo
aL:
	p = b + v
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	w = v + aj
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cS = cQ ^ cR
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cS)
	bp = 1
	bq = p + bp
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(w+bp))))
	cV = cT ^ cU
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(cV)
	br = 2
	bs = p + br
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(w+br))))
	cY = cW ^ cX
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(cY)
	bt = 3
	bu = p + bt
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(w+bt))))
	c1 = cZ ^ c0
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(c1)
	al = v + 4
	if i&2147483644 != al {
		v = al
		goto aL
	}
	if bn == 0 {
		goto j
	}
	am = al
	goto aC
aE:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c6 = c5 & int32(base.Ui32(int32(255))>>(uint(8-o)%32))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c6)
	goto aF
aG:
	bx = 0
	goto aH
aK:
	Fn15026(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn15027(m, 8978295, 120, 9201966)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 4, 135, ap, ap)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	c = b
	d = ap
	goto b
k:
	l = 0
	dd = Fn15089(m, k, E)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		c = b
		d = l
		goto b
	}
	df = Fn15090(m, k, 23547636, 8)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		c = b
		d = l
		goto b
	}
	dh = Fn15090(m, k, l3, f)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		c = b
		d = l
		goto b
	}
	if q+bz != -1 {
		goto aM
	}
aN:
	dl = Fn15092(m, k, j+16, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		c = b
		d = l
		goto b
	}
	ar = 0
	if f == ar {
		av = ar
		goto l
	}
	as = j + 16
	at = bk
	bA = f
aO:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bB == bC {
		goto aP
	}
	av = bB - bC
l:
	if av == 0 {
		goto aQ
	}
	Fn15026(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn15027(m, 8978295, 144, 9201966)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bE = 0
	Fn15028(m, 4, 104, bE, bE)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bF = l
aR:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aq
	c = b
	d = bF
	goto b
aM:
	dj = Fn15090(m, k, q+b, aq)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		c = b
		d = l
		goto b
	}
	goto aN
aP:
	au = 1
	bD = bA - au
	if bD != 0 {
		as = as + au
		at = at + au
		bA = bD
		goto aO
	}
	av = ar
	goto l
aQ:
	bF = 1
	goto aR
n:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	dA = Fn14403(m, dz)
	a = m.M
	dB = base.I32_div_s(dA+7, int32(8))
	ax = Fn15905(m, dB, 8984821, 625)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ax
	if ax == 0 {
		e = g
		goto c
	}
	bI = ax
	goto o
q:
	aB = 1
	bP = bM - aB
	if bP != 0 {
		az = az + aB
		aA = aA + aB
		bM = bP
		goto p
	}
	aC = ay
	goto f
}
func Fn20004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, a7, b, E, V, a8, F, G, a9, ba, bb, ak, bc, bd, W, w int32
	var al, am, be, an, bf, e, bg, g, ao, bh, bi, bj, ap, bk, bl, bm int32
	var aq, bn, ar, bo, bp, bq, br, as, bs, bt, X, at, bu, au, Y, bv int32
	var bw, bx, by, Z, av, aw, x, bz, bA, i, bB, bC, ax, aa, bD, bE int32
	var ay, H, I, n, h, c, f, y, bF, bG, o, bH, j, z, J, bI int32
	var bJ, bK, bL, bM, bN, az, bO, bP, bQ, ab, bR, p, bS, K, bT, bU int32
	var bV, L, bW, N, aA, aB, ac, aC, q, aD, aE, bX, bY, bZ, aF, b0 int32
	var aG, ad, b1, aH, ae, b2, A, b3, aI, b4, aJ, b5, aK, b6, b7, aL int32
	var b8, r, aM, aN, aO, b9, ca, cb, cc, cd, aP, aQ, O, ce, cf, cg int32
	var ch, ci, cj, aR, ck, s, B, cl, cm, cn, co, cp, cq, aS, cr, cs int32
	var ct, cu, cv, cw, k, t, cx, P, cy, cz, cA, l, aT, cB, cC, C int32
	var aU, aV, aW, cD, aX, cE, cF, cG, cH, cI, cJ, cK, D, u, cL, Q int32
	var cM, cN, cO, aY, R, S, cP, cQ, aZ, cR, cS, cT, a0, cU, cV, cW int32
	var cX, a1, cY, cZ, af, c0, a2, c1, a3, d, c2, c3, c4, c5, c6, c7 int32
	var ag, ah int32
	var ai, T, a4, aj, a5, U, c8, a6, c9 int64
	_, _ = c3, c6
	v = 0
	a7 = m.G0
	b = a7 - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a8
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 6 < uint32(F) {
		ah = F
		goto j
	}
	if int32(1)<<(uint(F)%32)&97 == 0 {
		ah = F
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 == 0 {
		goto k
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(V)+20)))
	if ba != 2 {
		goto k
	}
	W = 1
	w = 5
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		e = al
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = Fn19998(m, am, am, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if an != 0 {
		e = an
		goto m
	}
	H = 1
	I = v
f:
	n = H
	h = v
	c = I
	f = v
	y = v
c:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	o = *(*int32)(unsafe.Add(a, uint32(bG)+48))
	if l1 == 0 {
		q = n
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = bH
	z = n
	J = 1
n:
	if uint32(o) < uint32(j) {
		q = z
		goto g
	}
	if z != 0 {
		q = z
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, _consts[130]))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+36))
	bM = base.I32_div_u_s(bI, bL)
	if bM+1 != j {
		goto u
	}
	N = 0
	aA = j
v:
	aB = 1
	ac = aA + aB
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac
	aC = J + aB
	if l1 < 0 {
		j = ac
		z = N
		J = aC
		goto n
	}
	if J < l1 {
		j = ac
		z = N
		J = aC
		goto n
	}
	q = N
g:
	if q == 101 {
		goto o
	}
	if q != 0 {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o - aD + 1
	if uint32(o) < uint32(aD) {
		goto o
	}
	aE = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bX != 0 {
		d = aE
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(aF)+96)) = l0
	d = aE
b:
	if W == 0 {
		goto w
	}
x:
	if d == 3082 {
		goto y
	}
	ag = d
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = ag
j:
	m.G0 = b + 16
	return ah
k:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bb != 0 {
		goto A
	}
	ak = 0
	bc = Fn20005(m, E, ak, ak)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	W = v
	w = bc
	goto l
A:
	W = 1
	w = 0
	goto l
a:
	return 0
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao|w == 0 {
		goto B
	}
	if w != 0 {
		H = w
		I = g
		goto f
	}
	aq = ao
C:
	if aq != 0 {
		goto D
	}
	ar = l0 + 12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bo == 0 {
		goto E
	}
F:
	bq = Fn20005(m, e, 2, ar)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Z = bq
G:
	if Z != 0 {
		H = Z
		I = g
		goto f
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	av = e
H:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+5)))
	ax = base.B2i32(bC == 5)
	if ax == 0 {
		goto I
	}
	if x != i {
		goto q
	}
	n = 0
	h = i
	c = g
	f = i
	y = 1
	goto c
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+36))
	ap = 0
	bk = Fn20006(m, e, bj, ap, ap)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 7 {
		H = 7
		I = g
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = bm
	goto C
D:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = bn
	goto H
J:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	X = *(*int32)(unsafe.Add(a, uint32(bt)+40))
	at = 8
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(uint32((X^base.I32_rotr(X, int32(16)))&-16711936)>>(uint(at)%32)) ^ base.I32_rotr(X, at)
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+504))
	Y = *(*int32)(unsafe.Add(a, uint32(as)))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	if au <= bv {
		goto p
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+6)))
	if bw == 0 {
		goto p
	}
	bx = Fn20007(m, Y, au)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Z = bx
	goto G
E:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 1 < uint32(bp) {
		goto J
	}
	goto F
q:
	n = 8
	h = x
	c = g
	f = i
	y = ax
	goto c
I:
	aa = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bD != 0 {
		goto K
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ay = base.B2i32(bE == 0)
L:
	if ay != 0 {
		goto M
	}
	if x != i {
		goto q
	}
	n = aa
	h = x
	c = g
	f = i
	y = 0
	goto c
K:
	ay = aa
	goto L
M:
	n = aa
	h = x
	c = g
	f = i
	y = 0
	goto c
u:
	bN = *(*int32)(unsafe.Add(a, uint32(G)+220))
	az = m.T0[bN].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, j, b+8, 2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if az != 0 {
		L = az
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ab = Fn20008(m, l0, j, bQ, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		L = ab
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if bS&32 != 0 {
		goto N
	}
	Fn19977(m, p)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	L = ab
h:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = L
	aA = bW
	goto v
N:
	K = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+144))
	*(*int32)(unsafe.Add(a, uint32(K)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(K)+128))
	*(*int32)(unsafe.Add(a, uint32(K)+128)) = bU - 1
	L = ab
	goto h
o:
	if o != 0 {
		A = o
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+48)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b1
	aH = 1
	ae = Fn20009(m, ad)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if ae == 101 {
		A = aH
		goto r
	}
	if ae != 0 {
		d = ae
		goto b
	}
	A = aH
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = Fn20010(m, b3, aI, b4+aI)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aJ != 0 {
		d = aJ
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK != 0 {
		goto O
	}
P:
	if y != 0 {
		goto Q
	}
R:
	if f < h {
		goto S
	}
	cX = base.I32_div_s(f, h)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX * A
	a1 = 0
	cY = Fn20016(m, c, a1, a1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	af = cY
T:
	if af != 0 {
		d = af
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = Fn20018(m, c0, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if a2 != 0 {
		goto U
	}
	a3 = 101
V:
	d = a3
	goto b
O:
	Fn20011(m, aK)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto P
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = Fn20012(m, b7, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aL != 0 {
		d = aL
		goto b
	}
	goto R
S:
	ai = base.I64_extend_i32_s(f)
	r = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aM = base.I32_div_s(h, f)
	aN = 1
	aO = base.I32_div_s(A+aM-aN, aM)
	b9 = *(*int32)(unsafe.Add(a, _consts[130]))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+36))
	cd = base.I32_div_u_s(b9, cc)
	aP = aO - base.B2i32(aO == cd+aN)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aP) <= uint32(aQ) {
		goto W
	}
X:
	cB = Fn20016(m, c, 0, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	C = cB
Y:
	T = base.I64_extend_i32_s(A) * ai
	aU = base.B2i32(C == 0)
	if C != 0 {
		R = aU
		S = C
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, _consts[130]))
	a4 = base.I64_extend_i32_s(aV + h)
	if T < a4 {
		goto Z
	}
	aj = a4
aa:
	a5 = base.I64_extend_i32_s(aV + f)
	if aj <= a5 {
		R = aU
		S = C
		goto i
	}
	U = a5
ab:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	c8 = base.I64_div_s(U, ai)
	cD = *(*int32)(unsafe.Add(a, uint32(G)+220))
	aX = m.T0[cD].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, base.I32_wrap_i64(c8)+1, b+8, aW)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aX == 0 {
		goto ac
	}
	D = aX
ad:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto s
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if cL&32 != 0 {
		goto ae
	}
	Fn19977(m, u)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
s:
	aY = base.B2i32(D == 0)
	if D != 0 {
		R = aY
		S = D
		goto i
	}
	a6 = U + ai
	if a6 < aj {
		U = a6
		goto ab
	}
	R = aY
	S = D
i:
	if R == 0 {
		d = S
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+24))
	aZ = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, r, b+8)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if aZ != 0 {
		d = aZ
		goto b
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if T < c9 {
		goto af
	}
ag:
	cV = Fn20017(m, c, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	af = cV
	goto T
W:
	O = aP
ah:
	ce = *(*int32)(unsafe.Add(a, _consts[130]))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+36))
	ci = base.I32_div_u_s(ce, ch)
	if O == ci+1 {
		l = 0
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aR = m.T0[cj].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, O, b+8, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aR != 0 {
		l = aR
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if cl&4 == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(cm) < uint32(cn) {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if co == 0 {
		goto ai
	}
	cp = Fn20013(m, s)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	k = cp
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		l = k
		goto d
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if cx&32 != 0 {
		goto aj
	}
	Fn19977(m, t)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	l = k
d:
	if l == 0 {
		goto ak
	}
al:
	if l != 0 {
		C = l
		goto Y
	}
	goto X
t:
	aS = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if aS != 0 {
		k = aS
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(B)+156))
	cs = *(*int32)(unsafe.Add(a, uint32(B)+168))
	if uint32(cs) < uint32(cr) {
		goto am
	}
	cv = Fn20015(m, s)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	k = cv
	goto e
ai:
	k = 0
	goto e
am:
	ct = Fn20014(m, s)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	k = ct
	goto e
aj:
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(P)+144))
	*(*int32)(unsafe.Add(a, uint32(P)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(P)+128))
	*(*int32)(unsafe.Add(a, uint32(P)+128)) = cz - 1
	l = k
	goto d
ak:
	aT = O + 1
	if uint32(aT) <= uint32(aQ) {
		O = aT
		goto ah
	}
	goto al
Z:
	aj = T
	goto aa
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cJ = m.T0[cI].(func(*base.Module, int32, int32, int32, int64) int32)(m, r, cG, f, U)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	D = cJ
	goto ad
ae:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(Q)+144))
	*(*int32)(unsafe.Add(a, uint32(Q)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	*(*int32)(unsafe.Add(a, uint32(Q)+128)) = cN - 1
	goto s
af:
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	a0 = m.T0[cT].(func(*base.Module, int32, int64) int32)(m, r, T)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if a0 != 0 {
		d = a0
		goto b
	}
	goto ag
U:
	a3 = a2
	goto V
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c3 = Fn20019(m, c2, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c6 = Fn20018(m, c5, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto x
y:
	ag = 7
	goto z
}
func Fn20104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, dB, b, Q, dC, dD, bm, R, bn, o, bo, am, bp, bq, an, br int32
	var dE, dF, dG, dH, bs, dI, dJ, bt, ao, bu, dK, dL, bv, dM, dN, A int32
	var B, d, c, C, dO, bw, ap, dP, bx, dQ, dR, aq, dS, dT, dU, by int32
	var S, bz, dV, bA, dW, dX, dY, dZ, d0, bB, d1, bC, d2, bD, bE, d3 int32
	var d4, d5, ar, as, d6, at, bF, au, d7, bG, bH, av, d8, aw, T, bI int32
	var d9, ea, bJ, eb, ec, ax, bK, ed, ee, ef, bL, bM, bN, U, ay, eg int32
	var eh, ei, az, aA, ej, ek, bO, bP, el, em, bQ, aB, bR, en, aC, aD int32
	var eo, ep, aE, eq, er, V, W, D, bS, bT, bU, es, bV, aF, E, aG int32
	var aH, bW, aI, aJ, bX, aK, bY, F, bZ, b0, b1, et, aL, aM, G, eu int32
	var aN, ev, ew, ex, b2, ey, b3, v, b4, ez, eA, eB, p, eC, q, X int32
	var eD, eE, eF, i, b5, Y, b6, eG, b7, b8, aO, eH, b9, ca, aP, eI int32
	var cb, aQ, eJ, cc, cd, aR, eK, ce, cf, aS, eL, cg, aT, eM, ch, ci int32
	var cj, aU, eN, ck, k, l, eO, eP, H, eQ, aV, Z, cl, aW, cm, g int32
	var aX, cn, co, cp, cq, cr, cs, ct, cu, cv, eR, cw, eS, aY, aZ, a0 int32
	var eT, a1, aa, cx, cy, a2, w, a3, I, cz, a4, cA, cB, ab, ac, cC int32
	var cD, eU, cE, eV, eW, eX, cF, ad, ae, cG, cH, cI, eY, r, J, cJ int32
	var cK, eZ, e0, e1, a5, e2, e3, cL, cM, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, cN, cO, fm, fn, fo int32
	var fp, cP, a6, fq, fr, fs, cQ, cR, cS, ft, fu, fv, fw, cT, fx, fy int32
	var fz, fA, fB, h, j, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, cU, fT, cV, fU, fV, fW, fX, fY, cW, cX int32
	var a7, af, K, cY, cZ, a8, c0, ag, c1, c2, a9, ah, c3, ba, c4, bb int64
	var bc, c5, c6, c7, s, x, bd, c8, c9, da, be, bf, ai, bg, db, dc int64
	var n, fZ, f0, f1, f2, dd, de, df, aj, dg, bh, dh, di, t, dj, dk int64
	var ak, bi, bj, dl, bk, y, bl, u, dm, dn, z, e, do, L, dp, N int64
	var al, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, f, dA, f3, O, f4 int64
	var f5 int64
	var f6 float64
	_, _, _ = e5, fN, fP
	P = 0
	dB = m.G0
	b = dB - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+200))
	if 2 <= dD {
		goto O
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if dM != 0 {
		goto P
	}
	fy = Fn28022(m, l1)
	a = m.M
	Fn19934(m, b+128, l1, fy&1073741823)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto b
	}
h:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if fA != 0 {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cU == 0 {
		goto m
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(cU+fT))) = uint8(cV)
	fU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fU == cV {
		goto m
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+149)))
	if fV&4 != 0 {
		goto m
	}
	fW = Fn19946(m, b+128)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto b
	}
	cW = fW
R:
	m.G0 = b + 160
	return cW
O:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bm == 0 {
		goto h
	}
	R = l1
	bn = bm
S:
	o = 1
	bo = bn
T:
	am = R + o
	if bo&255 == 10 {
		goto U
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bp != 0 {
		o = o + 1
		bo = bp
		goto T
	}
U:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	an = bq + 3
	br = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(br) <= uint32(an) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = an
	dH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bs = dH + bq
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+2)) = uint8(dI)
	dJ = int32(*(*uint16)(unsafe.Add(a, _consts[132])))
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(dJ)
	bt = br
	ao = an
W:
	bu = o + ao
	if uint32(bt) <= uint32(bu) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	if o == 0 {
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	base.MemoryCopy(m, dL+ao, R, o)
u:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bv != 0 {
		R = am
		bn = bv
		goto S
	}
	goto h
V:
	Fn19934(m, b+128, 9299354, 3)
	a = m.M
	dE = m.ExcPending
	if dE == 0 {
		dF = *(*int32)(unsafe.Add(a, uint32(b)+136))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+144))
		bt = dF
		ao = dG
		goto W
	}
b:
	return 0
X:
	Fn19934(m, b+128, R, o)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	goto u
P:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dN == 0 {
		goto h
	}
	A = l1
	B = 1
Y:
	d = A
	a7 = 0
Z:
	c = b + 156
	af = 0
	K = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[133]))))
	switch dO {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2, 27:
		t = K
		goto g
	case 3:
		goto v
	case 4, 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9:
		goto ag
	case 10:
		goto ah
	case 11:
		goto ai
	case 12:
		goto aj
	case 13:
		goto ak
	case 14:
		goto al
	case 15:
		goto am
	case 16:
		goto an
	case 17:
		goto ao
	case 18:
		goto ap
	case 19:
		goto aq
	case 20:
		goto ar
	case 21:
		goto as
	case 22:
		goto at
	case 23:
		goto au
	case 24:
		goto av
	case 25:
		goto aw
	case 26:
		goto ax
	default:
	case 29:
		goto ay
	case 30:
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
c:
	z = 1
i:
	e = z
a:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ex == 157 {
		L = e
		dp = a7
		goto aA
	}
	do = e + a7
	b2 = d + base.I32_wrap_i64(e)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if ey != 0 {
		d = b2
		a7 = do
		goto Z
	}
	L = 0
	dp = do
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = base.I32_wrap_i64(dp)
	b4 = b3 + v
	ez = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(ez) <= uint32(b4) {
		goto aB
	}
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b4
	if v == 0 {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	base.MemoryCopy(m, eB+b3, A, v)
p:
	if L == 0 {
		goto h
	}
	p = A + v
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if eC == 63 {
		goto aC
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aZ == aY {
		ad = aY
		goto w
	}
	a0 = base.I32_wrap_i64(L)
	eT = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = 2
aD:
	aa = aZ + a1<<2
	cx = aa + 8
	if a0 == 0 {
		goto aE
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if cy == 0 {
		goto aF
	}
	a2 = aa + 9
	w = p
	a3 = a0 - 1
	I = cy
aG:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if I != cz {
		ab = w
		ac = I
		goto q
	}
	if cz == 0 {
		ab = w
		ac = I
		goto q
	}
	if a3 == 0 {
		ab = w
		ac = I
		goto q
	}
	a4 = 1
	cA = w + a4
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cB != 0 {
		a2 = a2 + a4
		w = cA
		a3 = a3 - a4
		I = cB
		goto aG
	}
	ab = cA
	ac = 0
q:
	cC = ab
	cD = ac
aH:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	cE = cD - eU
aI:
	if cE != 0 {
		goto x
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cx+a0))))
	if eV != 0 {
		goto x
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = eW
w:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = ad
y:
	cG = 1
	cH = ae + cG
	cI = p + base.I32_wrap_i64(L)
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = eY + ae*40
	J = int32(*(*uint16)(unsafe.Add(a, uint32(r-24))))
	if J&cG != 0 {
		goto aJ
	}
	a5 = r - 40
	if J&36 != 0 {
		goto aK
	}
	if J&8 != 0 {
		goto aL
	}
	if J&2 != 0 {
		goto aM
	}
	if J&1024 != 0 {
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cO = cN + 2
	fm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(fm) <= uint32(cO) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cO
	fo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fp = 10104
	*(*uint16)(unsafe.Add(a, uint32(fo+cN))) = uint16(fp)
aP:
	cP = *(*int32)(unsafe.Add(a, uint32(r-28)))
	if 0 < cP {
		goto aQ
	}
aR:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cS = cR + 1
	ft = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(ft) <= uint32(cS) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cS
	fv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fw = 39
	*(*uint8)(unsafe.Add(a, uint32(fv+cR))) = uint8(fw)
e:
	if B < cH {
		goto aT
	}
	cT = B
aU:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if fx != 0 {
		A = cI
		B = cT
		goto Y
	}
	goto h
j:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(G&255)+uint32(_consts[134]))))
	if eu&70 == 0 {
		z = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	aN = base.I32_wrap_i64(u) + d + 1
	dm = u
aV:
	dn = dm + 1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[134]))))
	if ew&70 != 0 {
		aN = aN + 1
		dm = dn
		goto aV
	}
	z = dn
	goto i
r:
	V = 0
	ak = af
	W = bE
	D = bD
aW:
	if uint32((W-58)&255) <= 245 {
		goto aX
	}
	bU = D
aY:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(V+(d+1)))))
	V = V + 1
	ak = ak + 1
	W = es
	D = bU
	goto aW
g:
	aE = d + base.I32_wrap_i64(t)
	dj = t - 1
aZ:
	dk = dj + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[134]))))
	if er&70 != 0 {
		aE = aE + 1
		dj = dk
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e = dk
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = 0
	goto a
az:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eo != 187 {
		t = K
		goto g
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ep != 191 {
		t = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	e = 3
	goto a
aa:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if em != 39 {
		t = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	bQ = d + 1
	df = 1
a0:
	aj = df + 1
	aB = bQ + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[134]))))
	if en&8 != 0 {
		bQ = aB
		df = aj
		goto a0
	}
	if bR == 39 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	aC = aB
	bh = aj
a3:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == 0 {
		goto A
	}
	if aD == 39 {
		goto A
	}
	aC = aC + 1
	bh = bh + 1
	goto a3
ab:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[133]))))
	if 2 < uint32(ec) {
		t = K
		goto g
	}
	ax = d + 2
	dc = 1
a4:
	n = dc + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[133]))))
	if uint32(ed) < 3 {
		ax = ax + 1
		dc = n
		goto a4
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[134]))))
	if ee&70 != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(n)-1))))
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[135]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[135]))))
	f1 = base.I64_rem_s(n^(fZ*3^f0<<2), int64(127))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(f1))+uint32(_consts[136]))))
	if bM != 0 {
		goto a6
	}
B:
	e = n
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bG == 0 {
		goto a7
	}
	bH = bG
	s = 1
	x = af
a8:
	av = bH & 255
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[134]))))
	if d8&70 != 0 {
		goto a9
	}
	if av != 40 {
		goto C
	}
	if x <= 0 {
		goto C
	}
	aw = d + base.I32_wrap_i64(s) + 1
	bd = s + 1
ba:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if T == 0 {
		goto bb
	}
	c8 = bd + 1
	if T != 41 {
		goto bc
	}
bd:
	if T == 41 {
		z = c8
		goto i
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = bd
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	au = d + 1
	c6 = af
be:
	c7 = c6 + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 246 <= uint32((d7-58)&255) {
		au = au + 1
		c6 = c7
		goto be
	}
	z = c7
	goto i
bf:
	at = d + 1
	bc = 1
bg:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bF == 0 {
		goto bh
	}
	c5 = bc + 1
	if bF != 93 {
		at = at + 1
		bc = c5
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e = c5
	goto a
v:
	bD = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bE != 48 {
		goto r
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d3|32 != 120 {
		goto r
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[134]))))
	if d5&8 == 0 {
		goto r
	}
	ar = d + 3
	bb = 3
bi:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[134]))))
	if d6&8 == 0 {
		goto bj
	}
bk:
	ar = ar + 1
	bb = bb + 1
	goto bi
ax:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((d2-58)&255) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto c
bl:
	if C == 39 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e = ah
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = c4
	goto a
bn:
	a9 = 1
	bB = bw
bo:
	if C == bB&255 {
		goto bp
	}
	c3 = a9
bq:
	ba = c3 + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(ba)))))
	if bC != 0 {
		a9 = ba
		bB = bC
		goto bo
	}
	c4 = ba
	goto D
aw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto c
ah:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d0 != 124 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	e = 2
	goto a
am:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dZ != 61 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	e = 2
	goto a
ak:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dY - 61 {
	case 0:
		goto bt
	case 1:
		goto bu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto c
aj:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dX - 60 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dW == 61 {
		goto by
	}
	c2 = 1
bz:
	e = c2
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto c
an:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dU != 42 {
		goto z
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if by == 0 {
		goto z
	}
	S = d + 3
	ag = 3
	bz = by
bA:
	if bz&255 == 42 {
		goto bB
	}
bC:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bA == 0 {
		c1 = ag
		goto E
	}
	S = S + 1
	ag = ag + 1
	bz = bA
	goto bA
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto c
ai:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dR - 45 {
	case 0:
		goto bD
	default:
	case 17:
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto c
ae:
	ap = d + 1
	cY = af
bF:
	cZ = cY + 1
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bx = 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[134]))))
	if dQ&bx != 0 {
		ap = ap + bx
		cY = cZ
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	e = cZ
	goto a
af:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bw != 0 {
		goto bn
	}
	c4 = 1
	goto D
ag:
	if C != 93 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e = 1
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dT == 62 {
		goto bG
	}
	c0 = 2
bH:
	e = c0
	goto a
bD:
	aq = d + 2
	a8 = 2
bI:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	switch dS {
	case 0, 10:
		goto bJ
	default:
	}
	aq = aq + 1
	a8 = a8 + 1
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	e = a8
	goto a
bG:
	c0 = 3
	goto bH
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	e = c1
	goto a
bK:
	c1 = ag + 1
	goto E
bB:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dV == 47 {
		goto bK
	}
	goto bC
by:
	c2 = 2
	goto bz
bv:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	e = 2
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	e = 2
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	e = 2
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	e = 2
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	e = 2
	goto a
bs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto c
br:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto c
bp:
	ah = a9 + 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(ah)))))
	if d1 != C {
		goto bl
	}
	c3 = ah
	goto bq
bm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	e = ah
	goto a
bj:
	if as != 95 {
		u = bb
		G = as
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto bk
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = bc
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e = db
	goto a
a7:
	db = 1
	goto F
bL:
	if bg != 0 {
		z = ai
		goto i
	}
	db = ai
	goto F
s:
	goto bL
G:
	bf = da + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bf)))))
	if bJ != 0 {
		bH = bJ
		s = bf
		x = be
		goto a8
	}
	ai = bf
	bg = be
	goto s
a9:
	da = s
	be = x + 1
	goto G
C:
	if av != 58 {
		ai = s
		bg = x
		goto s
	}
	c9 = s + 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(c9)))))
	if ea != 58 {
		ai = s
		bg = x
		goto s
	}
	da = c9
	be = x
	goto G
bc:
	bI = 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[134]))))
	if d9&bI == 0 {
		aw = aw + bI
		bd = c8
		goto ba
	}
	goto bd
a5:
	t = n + 1
	goto g
H:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[137]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	goto B
a6:
	bN = bM
bM:
	U = bN & 255
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[138]))))
	if n != f2 {
		goto n
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[139]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[140]))))
	if bL&223 != eg {
		goto n
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[141]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eh != ei&223 {
		goto n
	}
	if n < 3 {
		goto H
	}
	dd = n - 2
	az = d + 2
	aA = ay + 23764818
bN:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if ej != ek&223 {
		goto n
	}
	bO = 1
	de = dd - 1
	if de != 0 {
		dd = de
		az = az + bO
		aA = aA + bO
		goto bN
	}
	goto H
n:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[142]))))
	if bP != 0 {
		bN = bP
		goto bM
	}
	goto B
I:
	e = di + dh
	goto a
a1:
	dg = 1
	if aj&dg == 0 {
		dh = aj
		di = dg
		goto I
	}
	goto a2
bO:
	dh = bh
	di = base.I64_extend_i32_u(base.B2i32(aD != 0))
	goto I
A:
	goto bO
J:
	if (F|32)&255 != 101 {
		u = y
		G = F
		goto j
	}
	b0 = d + bY
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	if uint32((b1-58)&255) <= 245 {
		goto bP
	}
bQ:
	if bZ == 156 {
		goto bR
	}
bS:
	aL = base.I32_wrap_i64(y) + d + 2
	bl = y + 2
bT:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32((aM-58)&255) <= 245 {
		goto bU
	}
bV:
	aL = aL + 1
	bl = bl + 1
	goto bT
K:
	E = bV
	bj = ak
	aH = 154
	aI = D
	aF = E
	bi = bj
	aG = aH
	bW = aI
L:
	if aF == 0 {
		goto bW
	}
	aJ = base.I32_wrap_i64(bi)
	dl = bi
bX:
	bX = aJ + 1
	bk = dl + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+(d+1)))))
	if 245 < uint32((aK-58)&255) {
		aJ = bX
		dl = bk
		goto bX
	}
	if aK&255 != 95 {
		bY = bX
		y = bk
		F = aK
		bZ = bW
		goto J
	}
	E = 0
	bj = bk
	aH = 183
	aF = E
	bi = bj
	aG = aH
	goto L
bY:
	bV = 1
	goto K
aX:
	bS = W & 255
	if bS == 95 {
		bT = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = bT
		bU = bT
		goto aY
	}
	if bS != 46 {
		bY = V
		y = ak
		F = W
		bZ = D
		goto J
	}
	if D != 156 {
		goto bY
	}
	bV = 0
	goto K
bW:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	E = 1
	aI = aG
	aF = E
	bW = aI
	goto L
bP:
	switch b1 - 43 {
	case 0, 2:
	default:
		u = y
		G = F
		goto j
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b0+2))))
	if uint32((et-58)&255) < 246 {
		u = y
		G = F
		goto j
	}
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto bS
bU:
	if aM&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto bV
	}
	u = bl
	G = aM
	goto j
aB:
	Fn19934(m, b+128, A, v)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	goto p
aC:
	if !(2 <= L) {
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
		ae = B
		goto y
	}
	q = p + 1
	N = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if X == 45 {
		goto bZ
	}
	switch X - 43 {
	case 0:
		goto b0
	default:
		aV = q
		Z = X
		dq = N
	case 5:
		goto b1
	}
b2:
	if uint32((Z-58)&255) < 246 {
		goto k
	}
	if Z&255 == 48 {
		goto b3
	}
	g = aV
	aX = Z
b4:
	if 10 <= uint32((aX-48)&255) {
		f = N
		goto d
	}
	dr = base.I64_extend_i32_u(aX) & 15
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if 9 < uint32((cn-48)&255) {
		f = dr
		goto d
	}
	ds = dr*10 + base.I64_extend_i32_u(cn)&15
	co = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((co-48)&255) {
		f = ds
		goto d
	}
	dt = ds*10 + base.I64_extend_i32_u(co)&15
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 9 < uint32((cp-48)&255) {
		f = dt
		goto d
	}
	du = dt*10 + base.I64_extend_i32_u(cp)&15
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 9 < uint32((cq-48)&255) {
		f = du
		goto d
	}
	dv = du*10 + base.I64_extend_i32_u(cq)&15
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 9 < uint32((cr-48)&255) {
		f = dv
		goto d
	}
	dw = dv*10 + base.I64_extend_i32_u(cr)&15
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if 9 < uint32((cs-48)&255) {
		f = dw
		goto d
	}
	dx = dw*10 + base.I64_extend_i32_u(cs)&15
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if 9 < uint32((ct-48)&255) {
		f = dx
		goto d
	}
	dy = dx*10 + base.I64_extend_i32_u(ct)&15
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if 9 < uint32((cu-48)&255) {
		f = dy
		goto d
	}
	dz = dy*10 + base.I64_extend_i32_u(cu)&15
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if 9 < uint32((cv-48)&255) {
		f = dz
		goto d
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if uint32((eR-48)&255) < 10 {
		goto k
	}
	f = dz*10 + base.I64_extend_i32_u(cv)&15
d:
	if 2147483647 < f+dq {
		goto k
	}
	if X == 45 {
		goto b5
	}
	dA = f
b6:
	cw = base.I32_wrap_i64(dA)
b7:
	*(*int32)(unsafe.Add(a, uint32(b+152))) = cw
k:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ae = eS
	goto y
o:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aV = H
	Z = eQ
	dq = al
	goto b2
bZ:
	H = p + 2
	al = -1
	goto o
b0:
	H = p + 2
	al = N
	goto o
b1:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if eD|32 != 120 {
		H = q
		al = N
		goto o
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[134]))))
	if eF&8 == 0 {
		H = q
		al = N
		goto o
	}
	i = q
b8:
	b5 = i + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if Y == 48 {
		i = b5
		goto b8
	}
	b6 = 0
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[134]))))
	if eG&8 == b6 {
		k = b6
		l = 0
		goto f
	}
	b7 = 1
	b8 = (int32(uint32(base.I32_extend8_s(Y<<(uint(b7)%32)))>>7)&9 + Y) & 15
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[134]))))
	if eH&8 == 0 {
		k = b8
		l = b7
		goto f
	}
	b9 = 4
	ca = (int32(uint32(base.I32_extend8_s(aO<<1))>>7)&9+aO)&15 | b8<<(uint(b9)%32)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i+b9))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[134]))))
	if eI&8 == 0 {
		goto b9
	}
	cb = (int32(uint32(base.I32_extend8_s(aP<<1))>>7)&9+aP)&15 | ca<<4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[134]))))
	if eJ&8 == 0 {
		k = cb
		l = 3
		goto f
	}
	cc = 4
	cd = (int32(uint32(base.I32_extend8_s(aQ<<1))>>7)&9+aQ)&15 | cb<<(uint(cc)%32)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[134]))))
	if eK&8 == 0 {
		k = cd
		l = cc
		goto f
	}
	ce = 7
	cf = (int32(uint32(base.I32_extend8_s(aR<<1))>>(uint(ce)%32))&9+aR)&15 | cd<<4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i+ce))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[134]))))
	if eL&8 == 0 {
		goto ca
	}
	cg = (int32(uint32(base.I32_extend8_s(aS<<1))>>7)&9+aS)&15 | cf<<4
	cX = 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i+cX))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[134]))))
	if eM&cX == 0 {
		k = cg
		l = 6
		goto f
	}
	ch = 7
	ci = 9
	cj = (int32(uint32(base.I32_extend8_s(aT<<1))>>(uint(ch)%32))&ci+aT)&15 | cg<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+ci))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[134]))))
	if eN&8 == 0 {
		k = cj
		l = ch
		goto f
	}
	ck = cj << 4
	if ck < 0 {
		goto k
	}
	k = ck | (int32(uint32(base.I32_extend8_s(aU<<1))>>7)&9+aU)&15
	l = 8
f:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b5+l+1))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[134]))))
	if eP&8 == 0 {
		cw = k
		goto b7
	}
	goto k
b9:
	k = ca
	l = 2
	goto f
ca:
	k = cf
	l = 5
	goto f
b3:
	cl = aV
cb:
	aW = cl + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cm == 48 {
		cl = aW
		goto cb
	}
	g = aW
	aX = cm
	goto b4
b5:
	dA = 0 - f
	goto b6
cc:
	ad = aY
	goto w
x:
	eX = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	cF = eX + a1
	if cF < eT {
		a1 = cF
		goto aD
	}
	goto cc
aE:
	cE = 0
	goto aI
aF:
	cC = p
	cD = 0
	goto aH
aJ:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cK = cJ + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if !(uint32(eZ) <= uint32(cK)) {
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
		e1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
		*(*int32)(unsafe.Add(a, uint32(e1+cJ))) = 1280070990
		goto e
	}
	Fn19934(m, b+128, 9082591, 4)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto b
	}
	goto e
aK:
	f3 = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f3
	Fn19939(m, b+128, 8887330, b+80)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	goto e
aL:
	f6 = *(*float64)(unsafe.Add(a, uint32(a5)))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = f6
	Fn19939(m, b+128, 8768427, b - -64)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto b
	}
	goto e
aM:
	cL = r - 32
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+84)))
	if cM != 1 {
		goto cd
	}
	fh = *(*int32)(unsafe.Add(a, uint32(r-28)))
	fi = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	Fn19939(m, b+128, 9266875, b+32)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	goto e
cd:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	f4 = int64(*(*int32)(unsafe.Add(a, uint32(r-28))))
	e5 = Fn19988(m, b+88, e4, f4, cM, 0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto b
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if e7&2 == 0 {
		goto ce
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	if e9 == 1 {
		goto t
	}
	fa = Fn20065(m, b+88, 1)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	if fa != 7 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fc = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(fc)
t:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(f5, int64(32))
	Fn19939(m, b+128, 9266875, b+48)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if fe&144 == 0 {
		goto cf
	}
cg:
	Fn20049(m, b+88)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	goto e
ce:
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(e8)
	goto t
cf:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ff == 0 {
		goto e
	}
	goto cg
aN:
	fk = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk
	Fn19939(m, b+128, 9242337, b+16)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
	goto e
aO:
	Fn19934(m, b+128, 9260760, 2)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto b
	}
	goto aP
aQ:
	a6 = 0
ch:
	fq = *(*int32)(unsafe.Add(a, uint32(r-32)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+a6))))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	Fn19939(m, b+128, 8421946, b)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto b
	}
	cQ = a6 + 1
	if cP != cQ {
		a6 = cQ
		goto ch
	}
	goto aR
aS:
	Fn19934(m, b+128, 9273729, 1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto b
	}
	goto e
aT:
	cT = cH
	goto aU
m:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cW = fY
	goto R
Q:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+149)))
	if fB&4 == 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if h == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto M
	}
	fC = *(*int32)(unsafe.Add(a, uint32(j)+356))
	if uint32(fC) <= uint32(h) {
		goto N
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)+348))
	if uint32(fD) <= uint32(h) {
		goto ci
	}
	fF = *(*int32)(unsafe.Add(a, uint32(j)+352))
	if uint32(h) < uint32(fF) {
		goto N
	}
	fG = *(*int32)(unsafe.Add(a, uint32(j)+336))
	*(*int32)(unsafe.Add(a, uint32(h))) = fG
	*(*int32)(unsafe.Add(a, uint32(j)+336)) = h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto m
M:
	fJ = *(*int32)(unsafe.Add(a, _consts[143]))
	if fJ != 0 {
		goto cj
	}
ck:
	fR = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[fR].(func(*base.Module, int32))(m, h)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto b
	}
	goto l
N:
	fH = *(*int32)(unsafe.Add(a, uint32(j)+528))
	if fH == 0 {
		goto M
	}
	Fn19923(m, j, h)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto b
	}
	goto l
ci:
	fE = *(*int32)(unsafe.Add(a, uint32(j)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = fE
	*(*int32)(unsafe.Add(a, uint32(j)+344)) = h
	goto l
cj:
	fK = *(*int32)(unsafe.Add(a, _consts[145]))
	fL = m.T0[fK].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto b
	}
	fN = 25704416
	fO = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = fO - fL
	fP = 25704452
	fQ = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = fQ - 1
	goto ck
}
func Fn20256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, cb, f, aQ, n, aR, aS, o, aT, X, cc, cd, ce, aU, cf, cg int32
	var Y, ch, aV, aW, ci, cj, aX, ck, b, cl, cm, cn, aY, Z, z, aZ int32
	var co, A, cp, cq, cr, a0, cs, ct, u, aa, J, ab, B, a1, a2, cu int32
	var cv, a3, cw, cx, a4, a5, cy, cz, C, a6, a7, v, cA, cB, a8, a9 int32
	var cC, cD, ba, cE, bb, bc, ac, bd, be, D, ad, h, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, bf, bg, bh, K, cN, cO, c, ae, af, ag, L, bi int32
	var bj, ah, ai, aj, bk, p, ak, bl, al, bm, am, cP, an, ao, i, ap int32
	var cQ, bn, bo, bp, bq, br, bs, cR, q, aq, bt, ar, bu, as, cS, at int32
	var au, j, av, cT, bv, bw, bx, by, cU, cV, bz, bA, N, aw, ax, r int32
	var ay, bB, az, bC, aA, cW, aB, aC, k, aD, cX, bD, bE, bF, bG, cY int32
	var E, bH, aE, bI, cZ, aF, c0, c1, c2, w, c3, bJ, bK, c4, aG, bL int32
	var bM, bN, x, bO, O, bP, bQ, P, c5, bR, aH, aI, bS, aJ, c6, s int32
	var aK, Q, aL, F, g, d, c7, c8, bT, c9, da, y, db, dc, dd, bU int32
	var G, de, df, bV, dg, dh, aM, bW, bX, aN, bY, H, aO, l, di, dj int32
	var dk, dl, dm, dn, do, dp, bZ, b0, b1, b2, dq, R, dr, ds, b3, b4 int32
	var dt, b5, du, S, I, T, dv, e int32
	var dw, dx, dy, dz, dA, b6, dB, dC, dD, U, dE, b7, b8, dF, b9, t int64
	var dG, dH, dI, ca, dJ, dK, dL, dM, V, dN, dO, W int64
	aP = 0
	cb = m.G0
	f = cb - 32
	m.G0 = f
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aQ != 0 {
		e = aQ
		goto a
	}
	n = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aR <= l2 {
		e = n
		goto a
	}
	aS = base.B2i32(l1 != 1)
	o = l2 + aS
	if o < aR {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	if aS == 0 {
		goto q
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if b == 0 {
		goto r
	}
s:
	if o == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aY = 48
	Z = cn + o*aY
	z = Z - aY
	if z == 0 {
		goto i
	}
	aZ = Z - 28
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	A = Fn20186(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if A != 0 {
		goto t
	}
	e = 7
a:
	m.G0 = f + 32
	return e
o:
	aT = o
	X = o*48 + 16
u:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+X)))
	Fn20033(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	aU = aT + 1
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aU < cf {
		aT = aU
		X = X + 48
		goto u
	}
	goto p
b:
	return 0
q:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Y = cg + o*48
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if ch == 0 {
		e = n
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		e = n
		goto a
	}
	if aW == 23767432 {
		goto v
	}
	aX = n
w:
	ck = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ck
	e = aX
	goto a
v:
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(Y)+24)))
	dx = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	ci = Fn20251(m, aV, dw*(dx+4))
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	aX = ci
	goto w
r:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm == 0 {
		e = n
		goto a
	}
	goto s
e:
	Fn20033(m, T)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	if I != 0 {
		e = I
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = W
	e = 0
	goto a
j:
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(g)+24)))
	dO = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dN * (dO + 4)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if d != 0 {
		goto x
	}
	if aL != 0 {
		S = Q
		I = aL
		T = F
		W = V
		goto e
	}
f:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b3 = ds - 1
y:
	b4 = b3 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(dt) <= uint32(b4) {
		goto z
	}
	b5 = Fn20244(m, l0, f+8, F, 0, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	if b5 == 0 {
		b3 = b4
		goto y
	}
	S = Q
	I = b5
	T = F
	W = V
	goto e
g:
	dG = *(*int64)(unsafe.Add(a, uint32(x)))
	if t <= dG {
		goto A
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bQ
	P = Fn20243(m, l0, bQ, t, f+20, f+8)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bR == 0 {
		goto B
	}
	aH = bR
C:
	if P != 0 {
		s = P
		goto c
	}
	if aH == 0 {
		s = P
		goto c
	}
	aI = 1
D:
	dM = *(*int64)(unsafe.Add(a, uint32(x)))
	if t <= dM {
		goto E
	}
	bS = 1
	aJ = Fn20244(m, l0, x, O, bS, bS)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	if aJ != 0 {
		s = aJ
		goto c
	}
	if uint32(aI) < uint32(aH) {
		aI = aI + 1
		goto D
	}
	s = aJ
c:
	if s == 0 {
		goto g
	}
	aK = s
F:
	if bO != 0 {
		S = x
		I = aK
		T = O
		W = t
		goto e
	}
	Q = x
	aL = aK
	F = O
	g = bP
	V = t
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(aG))) = 0
	x = aG
	bO = bL
	O = bM
	bP = bN
	t = b9
	goto g
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(c2)
	w = l0 + 80
	U = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if c3 != 0 {
		aG = w
		bL = aP
		bM = A
		bN = z
		b9 = U
		goto k
	}
	dE = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(w))) = dE
	b7 = *(*int64)(unsafe.Add(a, uint32(Z-40)))
	if b7 == 0 {
		goto G
	}
	b8 = b7
l:
	dF = *(*int64)(unsafe.Add(a, uint32(w)))
	if b8 <= dF {
		goto H
	}
	bJ = 1
	bK = Fn20244(m, l0, w, A, bJ, bJ)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	if bK == 0 {
		goto l
	}
	Q = w
	aL = bK
	F = A
	g = z
	V = U
	goto j
i:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cr)
	if b == 0 {
		goto I
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cs == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	dz = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = dA
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b6 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = b6
	dB = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dD
	J = base.I32_wrap_i64(b6)
	if uint32(J+1) <= uint32(aa) {
		goto K
	}
	C = J
	a6 = n
L:
	if C == aa {
		goto d
	}
	if C == 0 {
		goto d
	}
	a7 = C + 33
	v = int32(uint32(a7) >> 12)
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cA <= v {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(cB+v<<2)))
	if a8 == 0 {
		goto m
	}
	if v != 0 {
		goto M
	}
	a9 = 136
N:
	bc = C
	ac = a8
	bd = a9
O:
	if v != 0 {
		goto P
	}
	be = 0
Q:
	D = bc - be
	ad = 0
R:
	h = ad + ac
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
	if D < cF {
		goto S
	}
T:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[149]))))
	if D < cH {
		goto U
	}
V:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))))
	if D < cJ {
		goto W
	}
X:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[151]))))
	if D < cL {
		goto Y
	}
Z:
	bf = ad + 8
	if bf != 16384 {
		ad = bf
		goto R
	}
	bg = D<<2 + bd
	bh = 16384 - bg
	if bh == 0 {
		goto d
	}
	base.MemoryFill(m, bg+ac, int32(0), bh)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	K = a6
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	cO = m.G0
	c = cO - 176
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ae != 0 {
		goto ab
	}
	bz = 0
	base.MemoryFill(m, c, bz, int32(128))
	bA = bz
ac:
	N = bA
	aw = 1
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(c+aw<<2)))
	if ax == 0 {
		E = N
		goto n
	}
	if N == 0 {
		goto ae
	}
	ay = N
	az = c + 128
	aA = ax
	r = ay
	bB = az
	bC = aA
af:
	cW = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aC = bB
	aD = bC
	aB = aC
	k = aD
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(cW) < uint32(cX) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = k
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bE != 0 {
		aC = k
		aD = bE
		aB = aC
		k = aD
		goto ag
	}
	bF = r
	bG = k
ai:
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = bF
	cY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	E = cY
n:
	bH = aw + 1
	if bH != 32 {
		N = E
		aw = bH
		goto ad
	}
	m.G0 = c + 176
	if K != 0 {
		e = K
		goto a
	}
	if E == 0 {
		e = K
		goto a
	}
	aE = E
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	aF = Fn20257(m, l0, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	if bI == 0 {
		e = aF
		goto a
	}
	if aF == 0 {
		aE = bI
		goto aj
	}
	e = aF
	goto a
I:
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	a0 = 0
	aG = l0 + 80
	bL = 1
	bM = a0
	bN = a0
	b9 = dy
	goto k
J:
	K = n
	goto aa
K:
	ab = J<<2 + 136
	B = J + 34
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a2 = int32(uint32(B) >> 12)
	if a2 == 0 {
		goto al
	}
	a3 = 2
	cw = *(*int32)(unsafe.Add(a, uint32(a1+a2<<(uint(a3)%32))))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+B&4095<<(uint(a3)%32))))
	a4 = cx
am:
	a5 = Fn20257(m, l0, a4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if a5 == 0 {
		goto an
	}
ao:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = cz
	a6 = a5
	goto L
al:
	cu = *(*int32)(unsafe.Add(a, uint32(a1)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+ab)))
	a4 = cv
	goto am
an:
	if uint32(B-32) <= uint32(aa) {
		ab = ab + 4
		B = B + 1
		goto ak
	}
	goto ao
m:
	cC = Fn20255(m, b, v, f+24)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ba == 0 {
		goto d
	}
	if cC != 0 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v != 0 {
		goto ap
	}
	bb = 136
aq:
	bc = cE
	ac = ba
	bd = bb
	goto O
M:
	a9 = 0
	goto N
ap:
	bb = 0
	goto aq
P:
	be = a7&-4096 - 34
	goto Q
S:
	cG = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))) = uint16(cG)
	goto T
U:
	cI = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[149]))) = uint16(cI)
	goto V
W:
	cK = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))) = uint16(cK)
	goto X
Y:
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[151]))) = uint16(cM)
	goto Z
ab:
	af = ae
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(af)+40))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ag
	if ag != 0 {
		af = ag
		goto ar
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	L = ae
as:
	bi = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bj
	ah = L
	ai = bj
at:
	aj = c + ai<<2
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bk == 0 {
		goto au
	}
	ak = bk
	al = c + 128
	am = ah
	p = ak
	bl = al
	bm = am
av:
	cP = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ao = bl
	ap = bm
	an = ao
	i = ap
aw:
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(cP) < uint32(cQ) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = i
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bo != 0 {
		ao = i
		ap = bo
		an = ao
		i = ap
		goto aw
	}
	bp = p
	bq = i
ay:
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = bp
	br = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	bs = ai + 1
	if bs != 31 {
		ah = br
		ai = bs
		goto at
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aq = cR
	ar = c + 128
	as = br
	q = aq
	bt = ar
	bu = as
az:
	cS = *(*int32)(unsafe.Add(a, uint32(q)+24))
	au = bt
	av = bu
	at = au
	j = av
aA:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(cS) < uint32(cT) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = j
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bw != 0 {
		au = j
		av = bw
		at = au
		j = av
		goto aA
	}
	bx = q
	by = j
aC:
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = bx
	cU = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cU
aD:
	if bi != 0 {
		L = bi
		goto as
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = cV
	goto ac
au:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	goto aD
ax:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = p
	bn = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bn != 0 {
		ak = bn
		al = p
		am = i
		p = ak
		bl = al
		bm = am
		goto av
	}
	bp = i
	bq = p
	goto ay
aB:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = q
	bv = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bv != 0 {
		aq = bv
		ar = q
		as = j
		q = aq
		bt = ar
		bu = as
		goto az
	}
	bx = j
	by = q
	goto aC
ae:
	E = ax
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = r
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bD != 0 {
		ay = bD
		az = r
		aA = k
		r = ay
		bB = az
		bC = aA
		goto af
	}
	bF = k
	bG = r
	goto ai
G:
	b8 = U
	goto l
H:
	x = w
	bO = aP
	O = A
	bP = z
	t = U
	goto g
A:
	aK = 0
	goto F
B:
	dH = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	ca = dH + dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if ca != dJ {
		s = P
		goto c
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	dL = base.I64_div_s(t-ca, dK+8)
	aH = base.I32_wrap_i64(dL)
	goto C
E:
	s = 0
	goto c
x:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if c7 != c8 {
		goto aE
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+32))
	y = da
aF:
	db = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(db) <= uint32(y) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = y
	dc = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dd
	if y == 0 {
		goto aG
	}
	bU = y + 33
	G = int32(uint32(bU) >> 12)
	de = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if G < de {
		goto aH
	}
aI:
	dg = Fn20255(m, d, G, f+24)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bW == 0 {
		R = aM
		goto h
	}
	if dg != 0 {
		R = aM
		goto h
	}
	bX = aM
	aN = bW
aJ:
	if G != 0 {
		goto aK
	}
	bY = 0
aL:
	H = bX - bY
	aO = 0
aM:
	l = aO + aN
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[148]))))
	if H < di {
		goto aN
	}
aO:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))))
	if H < dk {
		goto aP
	}
aQ:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[150]))))
	if H < dm {
		goto aR
	}
aS:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[151]))))
	if H < do {
		goto aT
	}
aU:
	bZ = aO + 8
	if bZ != 16384 {
		aO = bZ
		goto aM
	}
	if G != 0 {
		goto aV
	}
	b0 = 136
aW:
	b1 = H<<2 + b0
	b2 = 16384 - b1
	if b2 != 0 {
		goto aX
	}
aY:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+68))
	R = dq
h:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if uint32(dr) <= uint32(R) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	goto f
aE:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bT
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = c9
	y = bT
	goto aF
aG:
	R = 0
	goto h
aH:
	df = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(df+G<<2)))
	if bV != 0 {
		bX = y
		aN = bV
		goto aJ
	}
	goto aI
aK:
	bY = bU&-4096 - 34
	goto aL
aN:
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[148]))) = uint16(dj)
	goto aO
aP:
	dl = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))) = uint16(dl)
	goto aQ
aR:
	dn = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[150]))) = uint16(dn)
	goto aS
aT:
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[151]))) = uint16(dp)
	goto aU
aV:
	b0 = 0
	goto aW
aX:
	base.MemoryFill(m, b1+aN, int32(0), b2)
	goto aY
z:
	S = Q
	I = 0
	T = F
	W = V
	goto e
}
func Fn20838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, aL, b, aM, h, u, j, al, aN, aO, aP, aQ, aR, aS, aT, am int32
	var aU, F, aV, o, g, G, H, v, an, aW, aX, aY, aZ, ao, i, ap int32
	var w, a0, aq, a1, I, a2, p, d, a3, ar, a4, a5, J, a6, a7, a8 int32
	var a9, K, ba, bb, bc, bd, L, q, be, bf, N, O, bg, P, bh, Q int32
	var R, bi, S, bj, bk, x, as, bl, at, T, bm, bn, bo, bp, U, bq int32
	var br, bs, bt, V, k, bu, W, bv, X, bw, Y, Z, bx, by, bz, bA int32
	var l, au, bB, f, bC, av, bD, bE, aw, bF, bG, bH, bI, y, bJ, bK int32
	var e, ax, z, aa, ay, bL, bM, bN, az, A, ab, aA, bO, bP, B, bQ int32
	var aB, s, ac, aC, bR, c, bS, C, bT, aD, ad, aE, ae, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, aF, ca, af int32
	var cb, cc, ag, ah, cd, aG, ce, cf, cg, D, aH, aI, ai, aj, ch, ci int32
	var cj, aJ, ck, cl, cm, cn, co, cp, aK int32
	var n, r, E, ak int64
	_, _, _, _ = ce, ch, ck, cn
	t = 0
	aL = m.G0
	b = aL - 176
	m.G0 = b
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aM&8 == t {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if l1 != h+8 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = 0
	base.MemoryFill(m, b+108, al, int32(68))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = Fn20580(m, u, aN, al)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 48
	Fn20583(m, l0, b+108, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aS == 0 {
		goto v
	}
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if am != 0 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < aV {
		goto z
	}
	f = t
A:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bC != 0 {
		goto d
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if bD == av {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	bG = Fn20555(m, b+8, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if bI != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bK = m.G0
	e = bK - 32
	m.G0 = e
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 14165
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 14135
	if f == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax <= 0 {
		goto b
	}
	z = ax
	aa = f + 8
D:
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ay != 0 {
		goto E
	}
	if z < 2 {
		goto g
	}
F:
	z = z - 1
	aa = aa + 16
	goto D
f:
	m.G0 = b + 176
	return
a:
	return
v:
	Fn20585(m, l0, b+108)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto w
x:
	Fn20133(m, u, am)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto y
z:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = t
	G = t
G:
	H = F + 8 + G<<4
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	if v == 0 {
		l = g
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if an != 180 {
		goto H
	}
I:
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if aZ <= 0 {
		l = g
		goto c
	}
	ao = 0
	i = g
	ap = ao
	w = ao
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = a0 + w
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+10))))
	if a1&2 != 0 {
		x = i
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(aq)))
	if I != 0 {
		goto K
	}
	p = 0
L:
	d = Fn19943(m, o, base.I64_extend_i32_u(p+53))
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if d != 0 {
		goto M
	}
N:
	if i == 0 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ba <= K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	L = i + K<<4
	*(*int32)(unsafe.Add(a, uint32(L+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(L+8))) = d
	q = i
j:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if be != 0 {
		x = q
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	N = q + bf<<4 - 8
	O = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bg+w)))
	if P == O {
		S = O
		goto k
	}
	bh = Fn28022(m, P)
	a = m.M
	Q = bh + 1
	R = Fn19943(m, o, base.I64_extend_i32_u(Q))
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if R == 0 {
		S = O
		goto k
	}
	if Q != 0 {
		goto Q
	}
R:
	S = R
k:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = S
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(N)+9)))
	bk = bj & 65532
	*(*uint16)(unsafe.Add(a, uint32(N)+9)) = uint16(bk)
	x = q
i:
	as = ap + 1
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if as < bl {
		i = x
		ap = as
		w = w + 12
		goto J
	}
	l = x
c:
	au = G + 1
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if au < bB {
		g = l
		G = au
		goto G
	}
	f = l
	goto A
l:
	at = 0
	T = Fn20565(m, o, v, at, at)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if g == 0 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bq <= U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	V = g + U<<4
	*(*int32)(unsafe.Add(a, uint32(V+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(V+8))) = T
	k = g
m:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if bu != 0 {
		l = k
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if W == 0 {
		l = k
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	X = k + bv<<4 - 8
	bw = Fn28022(m, W)
	a = m.M
	Y = bw + 1
	Z = Fn19943(m, o, base.I64_extend_i32_u(Y))
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if Z == 0 {
		goto n
	}
	if Y == 0 {
		goto n
	}
	base.MemoryCopy(m, Z, W, Y)
n:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Z
	by = int32(*(*uint16)(unsafe.Add(a, uint32(X)+9)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(H)+9)))
	bA = by&65532 | bz&3
	*(*uint16)(unsafe.Add(a, uint32(X)+9)) = uint16(bA)
	l = k
	goto c
H:
	if an != 142 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aX != 180 {
		goto l
	}
	Fn19984(m, l0, 8553319, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto I
K:
	a2 = Fn28022(m, I)
	a = m.M
	p = a2 & 1073741823
	goto L
M:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	a4 = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(a4)
	a5 = 60
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a5)
	J = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if p == ar {
		goto o
	}
	if p == 0 {
		goto o
	}
	base.MemoryCopy(m, J, I, p)
o:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+J))) = uint8(a6)
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = Fn20509(m, a7, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	q = a8
	goto j
P:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = Fn20575(m, bb, i, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	q = bc
	goto j
Q:
	base.MemoryCopy(m, R, P, Q)
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = Fn20509(m, bn, T)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	k = bo
	goto m
T:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = Fn20575(m, br, g, T)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	k = bs
	goto m
d:
	if f != 0 {
		goto U
	}
p:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aK
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aK)
	goto f
B:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = bE
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aw + 1
	goto C
b:
	m.G0 = e + 32
	B = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = B
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y + bQ + 2
	if y <= 0 {
		goto V
	}
	aB = y
	s = B
	ac = f + 8
W:
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn20666(m, l0, aC, s)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c = aC
e:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = bS
X:
	switch C - 139 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto h
	case 29:
		goto Z
	case 31:
		goto aa
	case 33:
		goto ab
	case 38:
		goto q
	case 39:
		goto ac
	default:
	}
	if C == 36 {
		goto ad
	}
h:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if b8&1056 != 0 {
		goto ae
	}
	if C == 176 {
		goto af
	}
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	af = ca
r:
	ag = base.I32_extend8_s(af)
s:
	if ag != 69 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if cd <= ah {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = ah + 1
	cg = *(*int32)(unsafe.Add(a, uint32(j)+104))
	D = cg + ah*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D))) = 89
t:
	aH = 1
	aI = aB - aH
	if aI != 0 {
		aB = aI
		s = s + aH
		ac = ac + 16
		goto W
	}
	ai = y
ai:
	aj = ai + B
	ch = Fn20421(m, j, 99, B, ai, aj)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aJ = aj + 1
	ck = Fn20420(m, j, 129, cj, aJ)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+88))
	cn = Fn20421(m, j, 130, cm, aj, aJ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
aj:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	if bN == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 14113
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 14166
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az <= 0 {
		goto b
	}
	A = az
	ab = f + 8
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aA != 0 {
		goto al
	}
	if A < 2 {
		goto b
	}
am:
	A = A - 1
	ab = ab + 16
	goto ak
g:
	goto aj
E:
	bL = Fn20528(m, e, ay)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto g
	}
	if 1 < z {
		goto F
	}
	goto g
al:
	bO = Fn20528(m, e, aA)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto b
	}
	if 1 < A {
		goto am
	}
	goto b
V:
	ai = 0
	goto ai
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = Fn20481(m, cb, 0)
	a = m.M
	ag = base.I32_extend8_s(cc)
	goto s
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	c = b7
	goto e
ab:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b5 != 88 {
		goto h
	}
	goto q
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+b3<<4+8)))
	c = b4
	goto e
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	c = bZ
	goto e
u:
	aE = 68
	ae = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if ae < 0 {
		af = aE
		goto r
	}
	bU = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	if bU <= ae {
		af = aE
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+ae*12)+5)))
	ag = base.I32_extend8_s(bW)
	goto s
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aD == 0 {
		goto h
	}
	ad = aD
	goto u
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ad = bT
	goto u
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = b9
	goto e
af:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aF != 176 {
		C = aF
		goto X
	}
	goto ag
ah:
	aG = 0
	ce = Fn20127(m, j, 89, s, aG, aG)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto t
U:
	Fn20133(m, u, f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn21099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, aO, c, l, y, ah, aP, aQ, n, z, ai, aR, aS, o, A, aj int32
	var aT, aU, p, B, ak, aV, aW, q, C, al, aX, aY, r, D, am, aZ int32
	var a0, s, E, an, a1, a2, t, F, ao, a3, a4, u, G, ap, a5, a6 int32
	var H, a7, d, a8, a9, aq, ba, bb, I, bc, e, ar, J, as, at, bd int32
	var be, bf, bg, v, au, bh, bi, bj, bk, bl, bm, bn, bo, bp, K, bq int32
	var b, av, br, bs, L, bt, bu, aw, f, bv, bw, bx, by, w, ax, ay int32
	var bz, bA, N, bB, bC, az, g, bD, bE, bF, bG, aA, bH, bI, O, P int32
	var bJ, bK, aB, h, bL, bM, bN, bO, Q, aC, x, bP, bQ, R, bR, bS int32
	var aD, i, bT, bU, bV, bW, aE, aF, bX, bY, S, bZ, b0, aG, j, b1 int32
	var b2, b3, b4, aH, k int32
	var aI, b5, b6, T, aJ, b7, b8, U, aK, b9, ca, V, cb, cc, W, cd int64
	var ce, X, cf, cg, Y, ch, ci, Z, cj, ck, aa int64
	var ab, ac, ad, ae, aL, af, aM, aN float64
	_, _, _, _, _ = by, bG, bO, bW, b4
	ag = 0
	aO = m.G0
	c = aO - 16
	m.G0 = c
	if l1 == ag {
		goto m
	}
	l = ag
G:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[152]))))
	if y == ah {
		goto H
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[135]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[135]))))
	if aP == aQ {
		goto n
	}
	n = 0
I:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[153]))))
	if z == ai {
		goto J
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[135]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[135]))))
	if aR == aS {
		goto o
	}
	o = 0
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[154]))))
	if A == aj {
		goto L
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[135]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[135]))))
	if aT == aU {
		goto p
	}
	p = 0
M:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[155]))))
	if B == ak {
		goto N
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[135]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[135]))))
	if aV == aW {
		goto q
	}
	q = 0
O:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[156]))))
	if C == al {
		goto P
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[135]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[135]))))
	if aX == aY {
		goto r
	}
	r = 0
Q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[157]))))
	if D == am {
		goto R
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[135]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[135]))))
	if aZ == a0 {
		goto s
	}
	s = 0
S:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[158]))))
	if E == an {
		goto T
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[135]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[135]))))
	if a1 == a2 {
		goto t
	}
	t = 0
U:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[159]))))
	if F == ao {
		goto V
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[135]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[135]))))
	if a3 == a4 {
		goto u
	}
	u = 0
W:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[160]))))
	if G == ap {
		goto X
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[135]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[135]))))
	if a8 != a9 {
		goto m
	}
Y:
	u = u + 1
	goto W
c:
	m.G0 = c + 16
	return k
a:
	k = 0
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
n:
	l = l + 1
	goto G
Z:
	bX = Fn20107(m, l2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX != 1 {
		goto d
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if S&36 != 0 {
		goto aa
	}
	if S&8 != 0 {
		goto ab
	}
	if S&18 == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 0 {
		goto d
	}
	b0 = m.G0
	aG = 16
	j = b0 - aG
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	b4 = Fn20109(m, b1, j+8, b2, b3)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + aG
	aa = ck
v:
	aH = base.I32_wrap_i64(aa)
	if 4294901790 < uint32(aH-65537) {
		goto ac
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
H:
	if y == 0 {
		goto Z
	}
	goto n
o:
	n = n + 1
	goto I
ad:
	bP = Fn20107(m, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 1 {
		goto e
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if R&36 != 0 {
		goto ae
	}
	if R&8 != 0 {
		goto af
	}
	if R&18 == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bR == 0 {
		goto e
	}
	bS = m.G0
	aD = 16
	i = bS - aD
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	bW = Fn20109(m, bT, i+8, bU, bV)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + aD
	Z = ci
w:
	aE = 0
	aF = base.I32_wrap_i64(Z)
	if aE < aF {
		goto ag
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
J:
	if z == 0 {
		goto ad
	}
	goto o
p:
	o = o + 1
	goto K
ah:
	bH = Fn20107(m, l2)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH != 1 {
		goto x
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if O&36 != 0 {
		goto ai
	}
	if O&8 != 0 {
		goto aj
	}
	P = 0
	if O&18 == P {
		x = P
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 0 {
		x = P
		goto f
	}
	bK = m.G0
	aB = 16
	h = bK - aB
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	bO = Fn20109(m, bL, h+8, bM, bN)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + aB
	Y = cg
y:
	Q = base.I32_wrap_i64(Y)
	if uint32(Q) < 65 {
		goto ak
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
L:
	if A == 0 {
		goto ah
	}
	goto p
q:
	p = p + 1
	goto M
al:
	bz = Fn20107(m, l2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz != 1 {
		goto g
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if N&36 != 0 {
		goto am
	}
	if N&8 != 0 {
		goto an
	}
	if N&18 == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB == 0 {
		goto g
	}
	bC = m.G0
	az = 16
	g = bC - az
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	bG = Fn20109(m, bD, g+8, bE, bF)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + az
	X = ce
z:
	aA = base.I32_wrap_i64(X)
	if 4294967280 < uint32(aA-17) {
		goto ao
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
N:
	if B == 0 {
		goto al
	}
	goto q
r:
	q = q + 1
	goto O
ap:
	br = Fn20107(m, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br != 1 {
		goto A
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if L&36 != 0 {
		goto aq
	}
	if L&8 != 0 {
		goto ar
	}
	if L&18 == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto h
	}
	bu = m.G0
	aw = 16
	f = bu - aw
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	by = Fn20109(m, bv, f+8, bw, bx)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + aw
	W = cc
B:
	w = base.I32_wrap_i64(W)
	if 0 <= w {
		goto as
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
P:
	if C == 0 {
		goto ap
	}
	goto r
s:
	r = r + 1
	goto Q
at:
	bo = Fn20107(m, l2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 1 {
		goto au
	}
	aK = 0
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if K&36 != 0 {
		goto av
	}
	if K&8 != 0 {
		goto aw
	}
	if K&18 == 0 {
		V = aK
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		V = aK
		goto C
	}
	ca = Fn19935(m, l2)
	a = m.M
	V = ca
C:
	b = base.I32_wrap_i64(V)
i:
	if b < 0 {
		goto ax
	}
	if uint32(b) <= 100 {
		goto ay
	}
	av = 0
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = av
	goto a
R:
	if D == 0 {
		goto at
	}
	goto s
t:
	s = s + 1
	goto S
aA:
	J = 0
	if l2 == J {
		v = J
		goto l
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	at = 514
	if as&at != at {
		goto D
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if bd != 1 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = be
l:
	au = Fn21063(m, v, c+12, c+8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	switch au {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		k = au
		goto c
	}
T:
	if E == 0 {
		goto aA
	}
	goto t
u:
	t = t + 1
	goto U
aD:
	ba = Fn20107(m, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 1 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
V:
	if F == 0 {
		goto aD
	}
	goto u
aG:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = base.B2i32(d != aq)
	k = aq
	goto c
X:
	if G != 0 {
		goto Y
	}
	a5 = Fn20107(m, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 1 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
b:
	return 0
aH:
	aI = 0
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if H&36 != 0 {
		goto aJ
	}
	if H&8 != 0 {
		goto aK
	}
	if H&18 == 0 {
		T = aI
		goto E
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		T = aI
		goto E
	}
	b6 = Fn19935(m, l2)
	a = m.M
	T = b6
E:
	d = base.I32_wrap_i64(T)
j:
	if 0 <= d {
		goto aG
	}
	goto aI
aJ:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d = base.I32_wrap_i64(b5)
	goto j
aK:
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(ab, float64(-9.223372036854775e+18)) != 0 {
		goto aL
	}
	if base.F64_gt(ab, float64(9.223372036854775e+18)) != 0 {
		goto aM
	}
	d = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
	goto j
aL:
	d = 0
	goto j
aM:
	d = -1
	goto j
aN:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = base.B2i32(e != ar)
	k = ar
	goto c
aE:
	aJ = 0
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if I&36 != 0 {
		goto aO
	}
	if I&8 != 0 {
		goto aP
	}
	if I&18 == 0 {
		U = aJ
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc == 0 {
		U = aJ
		goto F
	}
	b8 = Fn19935(m, l2)
	a = m.M
	U = b8
F:
	e = base.I32_wrap_i64(U)
k:
	if 0 <= e {
		goto aN
	}
	goto aF
aO:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e = base.I32_wrap_i64(b7)
	goto k
aP:
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(ac, float64(-9.223372036854775e+18)) != 0 {
		goto aQ
	}
	if base.F64_gt(ac, float64(9.223372036854775e+18)) != 0 {
		goto aR
	}
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
	goto k
aQ:
	e = 0
	goto k
aR:
	e = -1
	goto k
D:
	if as&1 != 0 {
		v = J
		goto l
	}
	bf = Fn19937(m, l2, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	v = bf
	goto l
aC:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn19931(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn19931(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bn
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 10
	goto a
av:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b = base.I32_wrap_i64(b9)
	goto i
aw:
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(ad, float64(-9.223372036854775e+18)) != 0 {
		goto aS
	}
	if base.F64_gt(ad, float64(9.223372036854775e+18)) != 0 {
		goto aT
	}
	b = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
	goto i
aS:
	b = 0
	goto i
aT:
	b = -1
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 10
	goto a
ay:
	av = b
	goto az
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 16
	goto a
as:
	if uint32(w) <= 1 {
		goto h
	}
	ax = 1999
	if uint32(ax) <= uint32(w) {
		goto aU
	}
	ay = w
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ay
	goto a
aq:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = cb
	goto B
ar:
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(ae, float64(-9.223372036854775e+18)) != 0 {
		goto h
	}
	if base.F64_gt(ae, float64(9.223372036854775e+18)) != 0 {
		goto A
	}
	W = base.I64_trunc_sat_f64_s(ae)
	goto B
aU:
	ay = ax
	goto aV
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aA
	goto a
am:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	X = cd
	goto z
an:
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(base.F64_abs(aL), float64(9.223372036854775e+18)) != 0 {
		goto g
	}
	X = base.I64_trunc_sat_f64_s(aL)
	goto z
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = x
	goto a
ak:
	if Q == 1 {
		goto aW
	}
	aC = Q
aX:
	x = aC
	goto f
ai:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	Y = cf
	goto y
aj:
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(af, float64(-9.223372036854775e+18)) != 0 {
		x = 0
		goto f
	}
	if base.F64_gt(af, float64(9.223372036854775e+18)) != 0 {
		goto x
	}
	Y = base.I64_trunc_sat_f64_s(af)
	goto y
aW:
	aC = 4
	goto aX
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aF
	k = aE
	goto c
ae:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	Z = ch
	goto w
af:
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(base.F64_abs(aM), float64(9.223372036854775e+18)) != 0 {
		goto e
	}
	Z = base.I64_trunc_sat_f64_s(aM)
	goto w
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aH
	goto a
aa:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	aa = cj
	goto v
ab:
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(base.F64_abs(aN), float64(9.223372036854775e+18)) != 0 {
		goto d
	}
	aa = base.I64_trunc_sat_f64_s(aN)
	goto v
}
func Fn21616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, ai, d, aj, ak, al, am, an, ao, ap, aq, ar, s, n, g, c int32
	var e, as, o, t, at, D, au, av, E, aw, ax, F, G, H, I, J int32
	var K, p, L, N, u, O, ay, az, aA, P, aB, aC, aD, aE, aF, h int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, v, aO, aP, Q, aQ, aR, aS, aT int32
	var w, R, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, S, a5, q int32
	var x, T, a6, a7, a8, y, a9, ba, bb, bc, bd, be, z, bf, U, bg int32
	var bh, bi, bj, bk, bl, bm, bn, V, bo, bp, bq, br, bs, A, W, B int32
	var bt, X, Y, bu, bv, Z, bw, bx, by, bz, j, bA, aa, bB, bC, bD int32
	var bE, bF, r, k, bG, ab, ac, b int32
	var ad, C, ae, af, ag, ah, bH, i, bI, l int64
	f = 0
	ai = m.G0
	d = ai - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aj - 8 {
	case 0:
		b = f
		goto a
	case 1:
		goto c
	default:
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if ak&2 == 0 {
		goto i
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if al&1 != 0 {
		goto i
	}
	if l2 != 0 {
		goto r
	}
	aq = Fn21886(m, l0, 1, l3, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	s = aq
s:
	if s == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 25769803785
	b = s
a:
	m.G0 = d + 112
	return b
c:
	b = 56
	goto a
i:
	if l4 == 0 {
		b = f
		goto a
	}
	n = l1 + 33
	g = l1 + 16
	c = l3
	e = l4
d:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch as {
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
	case 8:
		b = f
		goto a
	case 9:
		goto c
	default:
		r = c
		k = e
	}
j:
	if k != 0 {
		c = r
		e = k
		goto d
	}
	b = f
	goto a
r:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, 1, l3, l4)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		s = ao
		goto s
	}
b:
	return 0
B:
	b = f
	goto a
f:
	ab = 1
	ac = e - ab
	if ac != 0 {
		c = c + ab
		e = ac
		goto d
	}
	goto B
l:
	bG = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bG + 1
	goto f
C:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 12884901897
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	r = c
	k = e
	goto j
x:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bt == 10 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 12884901897
	j = 56
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bA&8 == 0 {
		b = j
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aa != 0 {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, _consts[161]))
	if bD <= 0 {
		b = j
		goto a
	}
G:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bE
	Fn21524(m, l0, 8415741, d+96)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	b = j
	goto a
A:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch br - 10 {
	case 0:
		W = c
		B = e
		goto m
	default:
	case 3:
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	if e != 0 {
		goto d
	}
	b = f
	goto a
z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bp == 10 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 12884901897
	goto c
y:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a3 - 10 {
	case 0, 3:
		goto J
	default:
	}
	V = Fn22169(m, g, c, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if V == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 21474836489
	b = V
	goto a
w:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aU - 10 {
	case 0:
		goto K
	default:
		goto C
	case 3:
		goto n
	}
v:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	if ah < base.I64_extend_i32_u(e) {
		goto L
	}
	h = e
M:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if aG&2 != 0 {
		goto k
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if aH&1 != 0 {
		goto k
	}
	if l2 != 0 {
		goto N
	}
	aM = Fn21886(m, l0, 1, c, h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	v = aM
O:
	if v == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 25769803785
	b = v
	goto a
u:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az != 10 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aA&8 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if P != 0 {
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[161]))
	if aD <= 0 {
		goto e
	}
R:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ag
	Fn21524(m, l0, 8541315, d+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aF + 1
	goto f
t:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((o-48)&255) < 10 {
		goto o
	}
	switch o&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto o
	default:
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if E == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = n
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(E+n))) = uint8(ax)
	F = d + 108
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	G = 8
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32((I-103)&255) < 201 {
		u = G
		goto p
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[162]))))
	if J == 0 {
		u = G
		goto p
	}
	K = J
	p = H + 1
	C = ad
T:
	ae = base.I64_extend_i32_u(K) & 15
	if int64(uint64(9223372036854775807-ae)>>4) < C {
		goto U
	}
	af = C<<4 | ae
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((L-103)&255) < 201 {
		goto V
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[162]))))
	if N != 0 {
		K = N
		p = p + 1
		C = af
		goto T
	}
V:
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	u = 0
p:
	O = u
W:
	if O == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	Fn21514(m, l0, 9266507, d+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 8589934601
	goto c
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if !(16 <= uint32(t)) {
		*(*uint8)(unsafe.Add(a, uint32(t+n))) = uint8(o)
		D = 1
		au = t + D
		*(*uint8)(unsafe.Add(a, uint32(l1)+32)) = uint8(au)
		av = *(*int32)(unsafe.Add(a, uint32(l5)))
		*(*int32)(unsafe.Add(a, uint32(l5))) = av + D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	Fn21514(m, l0, 8957959, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4294967305
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_extend8_s(o)
	Fn21514(m, l0, 8422136, d+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto X
U:
	O = 7
	goto W
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	goto e
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aB <= 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, _consts[161]))
	if 0 < aC {
		goto R
	}
	goto e
L:
	h = base.I32_wrap_i64(ah)
	goto M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aO + h
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = bH - base.I64_extend_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(l1))) = i
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aP&8 == 0 {
		l = i
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if Q != 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, _consts[161]))
	if aS <= 0 {
		l = i
		goto g
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h
	Fn21524(m, l0, 8676168, d - -64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = bI
g:
	w = e - h
	R = c + h
	if l != 0 {
		r = R
		k = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	if w != 0 {
		c = R
		e = w
		goto d
	}
	b = f
	goto a
N:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, 1, c, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	v = aK
	goto O
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aQ <= 0 {
		l = i
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[161]))
	if 0 < aR {
		goto Z
	}
	l = i
	goto g
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a2 + 1
	goto f
K:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+32)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aX != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	a1 = a0&254 | aW&1
	*(*uint8)(unsafe.Add(a, uint32(l1)+50)) = uint8(a1)
	goto n
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	goto ab
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	if e != 0 {
		goto d
	}
	b = f
	goto a
ac:
	S = Fn22169(m, g, 9352412, 2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if S != 0 {
		goto ad
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = Fn21601(m, l0, q, x)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if T != 0 {
		goto ae
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if a7&2 != 0 {
		goto q
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if a8&2 != 0 {
		goto af
	}
	y = 68
ag:
	if l2 != 0 {
		goto ah
	}
	bd = Fn21886(m, l0, y, q, x)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	z = bd
ai:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bf&8 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if U != 0 {
		goto aj
	}
	bi = *(*int32)(unsafe.Add(a, _consts[161]))
	if bi <= 0 {
		goto h
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = q
	Fn21524(m, l0, 9264007, d+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
h:
	if z == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 25769803785
	b = z
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 21474836489
	b = S
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 12884901897
	b = T
	goto a
q:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bk != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bn == 10 {
		r = c
		k = e
		goto j
	}
	goto l
af:
	y = 84
	goto ag
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, y, q, x)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	z = bb
	goto ai
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bg <= 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, _consts[161]))
	if 0 < bh {
		goto ak
	}
	goto h
al:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(bm)
	goto am
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	bq = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bq + 1
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if B != 0 {
		c = W
		e = B
		goto d
	}
	b = f
	goto a
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l5)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = bs + A
	W = c + A
	B = e - A
	goto m
E:
	X = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(e - Y)
	bu = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bu + Y
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bv&X == 0 {
		b = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if Z != 0 {
		goto an
	}
	by = *(*int32)(unsafe.Add(a, _consts[161]))
	if by <= 0 {
		b = f
		goto a
	}
ao:
	Fn21524(m, l0, 8788309, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	b = f
	goto a
an:
	bw = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bw <= 0 {
		b = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[161]))
	if 0 < bx {
		goto ao
	}
	b = f
	goto a
F:
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bB <= 0 {
		b = j
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[161]))
	if 0 < bC {
		goto G
	}
	b = j
	goto a
}
func Fn23439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, cq, i, cr, e, cs, ct, cu, cv, cw, cx, cy, cz, cA, j, b int32
	var cB, cC, cD, cE, aR, q, g, cF, cG, cH, H, c, cI, cJ, cK, ab int32
	var cL, cM, cN, cO, I, r, cP, cQ, cR, aS, aT, cS, cT, aU, J, aV int32
	var cU, aW, cV, cW, cX, cY, aX, K, h, cZ, c0, c1, ac, c2, aY, aZ int32
	var c3, c4, a0, a1, c5, ad, c6, a2, ae, a3, s, c7, c8, a4, a5, a6 int32
	var c9, da, db, dc, a7, dd, de, df, a8, a9, L, ba, dg, af, ag, ah int32
	var bb, bc, dh, ai, bd, be, N, bf, bg, O, di, dj, dk, bh, bi, dl int32
	var dm, dn, do, dp, bj, aj, dq, dr, ds, bk, ak, k, bl, bm, dt, t int32
	var du, dv, bn, dw, bo, al, bp, dx, bq, br, dy, bs, bt, bu, am, P int32
	var an, ao, dz, u, dA, dB, bv, dC, bw, ap, bx, dD, by, bz, dE, bA int32
	var bB, aq, bC, bD, bE, ar, dF, bF, l, Q, R, dG, dH, S, bG, dI int32
	var bH, dJ, bI, as, bJ, dK, bK, bL, dL, bM, bN, at, dM, dN, v, w int32
	var x, y, n, z, dO, T, bO, bP, bQ, U, bR, V, W, dP, au, dQ int32
	var bS, dR, bT, dS, av, bU, bV, bW, aw, ax, dT, bX, bY, f, dU, bZ int32
	var dV, b0, dW, dX, b1, dY, d, dZ, b2, A, d0, B, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, b3, b4, ea, X, C, eb, ay, D, ec, E, ed int32
	var ee, ef, az, b5, eg, b6, b7, eh, aA, b8, ei, b9, Y, ej, ca, cb int32
	var aB, aC, aD, aE, cc, cd, ek, el, em, ce, en, o, eo, aF, aG, cf int32
	var ep, p, eq, cg, er, ch, aH, aI, aJ, ci, es, aK, aL, aM, et, cj int32
	var ck, eu, cl, ev, Z, ew, cm, ex, ey, cn, ez, F, eA, eB, aN, eC int32
	var aO int32
	var eD, eE, co, eF int64
	var aP, aQ, cp, aa float64
	_, _, _, _, _, _ = ct, cv, cx, cM, d0, eA
	G = 0
	cq = m.G0
	i = cq - 32
	m.G0 = i
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < cr {
		aO = G
		goto n
	}
	e = Fn26872(m, 0, 9000243, l2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn26859(m, e, 9000079, e, l2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn26859(m, e, l0, e, l2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn26859(m, e, 8556013, e, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cz <= 0 {
		goto A
	}
	aN = G
B:
	if e == 0 {
		aO = aN
		goto n
	}
	Fn26834(m, e)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	aO = aN
n:
	m.G0 = i + 32
	return aO
a:
	return 0
A:
	if e == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+108))
	j = cA
D:
	b = Fn27088(m, i+12, j, l2)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cC {
		F = G
		goto c
	}
	if e == 0 {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aR = base.B2i32(cD < cE-1)
F:
	if aR == 0 {
		goto G
	}
	q = 2147483647
H:
	g = Fn26847(m, e, 0, l2)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cG {
		goto b
	}
	if g == 0 {
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	H = cH
J:
	c = Fn28007(m, H, i+8, 10)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cK = Fn28022(m, H)
	a = m.M
	if cJ-H != cK {
		goto f
	}
	if c < 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab <= c {
		goto K
	}
	aW = ab
L:
	if c < aW {
		goto M
	}
N:
	if g == 0 {
		goto O
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+104))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aX = base.B2i32(cX < cY-1)
P:
	if aX != 0 {
		goto Q
	}
	bi = 0
R:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < dl {
		goto S
	}
T:
	if c < 0 {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if do <= c {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(dp+c<<2))) = -2147483391
g:
	if bi == 0 {
		goto U
	}
	if c < q {
		goto V
	}
	bj = q
W:
	aj = bj
X:
	if g != 0 {
		goto Y
	}
Z:
	if e == 0 {
		goto aa
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bk = base.B2i32(dr < ds-1)
ab:
	if bk != 0 {
		q = aj
		goto H
	}
	ak = aj
ac:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 == 0 {
		goto ad
	}
	bD = b + 4
	bE = b + 16
	if 0 < k {
		bF = k
		l = bE
		Q = j
		R = bD
		goto o
	}
	v = k
	w = bE
	x = 0
	y = j
	n = bD
d:
	z = Fn25472(m, v<<2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	if z != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	cn = 0
af:
	Fn25474(m, cn)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	F = 0
c:
	eA = Fn27089(m, b)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aN = F
	goto B
C:
	j = 0
	goto D
o:
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if dH != 0 {
		goto ag
	}
	S = 1
ah:
	bG = 0
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = dI - 1
	if bG < bH {
		goto ai
	}
	bN = bH
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at <= 0 {
		v = at
		w = l
		x = S
		y = Q
		n = R
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if dN == 0 {
		S = S + 1
		goto ah
	}
	v = at
	w = l
	x = S
	y = Q
	n = R
	goto d
b:
	ar = 0
	if g == ar {
		F = ar
		goto c
	}
	Fn26834(m, g)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	F = ar
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto b
E:
	aR = 0
	goto F
G:
	ak = 2147483647
	goto ac
I:
	H = 0
	goto J
K:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cL <= c {
		goto ak
	}
	I = ab
al:
	if I <= c {
		goto am
	}
	aV = I
an:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cU {
		goto b
	}
	aW = aV
	goto L
ak:
	cM = Fn27095(m, b, c+1, l2)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = cO
	goto al
am:
	r = I
ao:
	if -1 <= r {
		goto ap
	}
aq:
	cQ = Fn27095(m, b, r+1, l2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cQ == 0 {
		J = aS
		goto ar
	}
	aT = aS
as:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cS+aT<<2))) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = cT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	J = aU
ar:
	if J <= c {
		r = J
		goto ao
	}
	aV = J
	goto an
ap:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r < cP {
		aT = r
		goto as
	}
	goto aq
M:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+c<<2)))
	if cW != 0 {
		goto f
	}
	goto N
O:
	aX = 0
	goto P
Q:
	K = 1
at:
	h = Fn26847(m, g, 0, l2)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c0 {
		goto p
	}
	if h == 0 {
		goto au
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = c1
av:
	c2 = Fn28015(m, ac, 8450529)
	a = m.M
	if c2 != 0 {
		goto aw
	}
	aY = i + 4
	aZ = 0
	if l2 != 0 {
		goto ax
	}
ay:
	s = 0
q:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c7 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if c8 != 3 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(a4-32768) < 4294901760 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(a5-13) < 4294967284 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 4294967264 < uint32(a6-32) {
		goto az
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
p:
	if h == 0 {
		goto b
	}
	Fn26834(m, h)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
aA:
	bi = base.B2i32(O&255 == 0)
	goto R
i:
	if h != 0 {
		goto aB
	}
aC:
	if g == 0 {
		goto aD
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)+104))
	dk = *(*int32)(unsafe.Add(a, uint32(g)+108))
	bh = base.B2i32(dj < dk-1)
aE:
	if bh != 0 {
		K = O
		goto at
	}
	goto aA
aw:
	dc = Fn28015(m, ac, 8923677)
	a = m.M
	if dc != 0 {
		O = K
		goto i
	}
	a7 = 0
	if l2 != 0 {
		goto aF
	}
aG:
	L = 0
r:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	dg = int32(*(*uint16)(unsafe.Add(a, _consts[163])))
	af = ba - dg
	if ba == 0 {
		N = af
		goto e
	}
	if af != 0 {
		N = af
		goto e
	}
	ag = L + 2
	ah = 23904174
	bb = 4
aH:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	ai = bc - dh
	if bc == 0 {
		N = ai
		goto e
	}
	if ai != 0 {
		N = ai
		goto e
	}
	bd = 2
	be = bb - 1
	if be != 0 {
		ag = ag + bd
		ah = ah + bd
		bb = be
		goto aH
	}
	bf = 0
aI:
	if bf != 0 {
		goto aJ
	}
	bg = a7
aK:
	O = bg
	goto i
az:
	if c < 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if da <= c {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(db+c<<2))) = a5<<8 | a4<<16 | a6
s:
	O = K
	goto i
au:
	ac = 0
	goto av
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c3 {
		s = aZ
		goto q
	}
	if h != 0 {
		goto aL
	}
	a3 = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3
	goto ay
aL:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if a0&-268435456 == -536870912 {
		goto aN
	}
	a2 = 0
	ae = aZ
aO:
	if aY != 0 {
		goto aP
	}
aQ:
	if ae != 0 {
		s = ae
		goto q
	}
	a3 = 17
	goto aM
aN:
	a1 = a0 & 268435455
	if a1 != 0 {
		goto aR
	}
	ad = 24327688
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a2 = c6
	ae = ad + 4
	goto aO
aR:
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+20)+4))
	ad = c5 + a1<<2
	goto aS
aP:
	*(*int32)(unsafe.Add(a, uint32(aY))) = a2
	goto aQ
aF:
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dd {
		L = a7
		goto r
	}
	if h != 0 {
		goto aT
	}
	a9 = 1
aU:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9
	goto aG
aT:
	de = *(*int32)(unsafe.Add(a, uint32(h)+4))
	df = *(*int32)(unsafe.Add(a, uint32(h)+88))
	a8 = Fn26887(m, de+20, df, i+4)
	a = m.M
	if a8 != 0 {
		L = a8
		goto r
	}
	a9 = 17
	goto aU
e:
	bf = N
	goto aI
aJ:
	bg = K
	goto aK
aB:
	Fn26834(m, h)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aC
aD:
	bh = 0
	goto aE
S:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+c<<2)))
	if dn != 0 {
		goto g
	}
	goto T
U:
	if c < q {
		aj = q
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto b
V:
	bj = c
	goto W
Y:
	Fn26834(m, g)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto Z
aa:
	bk = 0
	goto ab
ad:
	if ak < k {
		goto aV
	}
	P = k
	an = j
aW:
	if 0 < P {
		goto aX
	}
	bC = P
aY:
	v = bC
	w = b + 16
	x = 0
	y = an
	n = b + 4
	goto d
aV:
	bl = k
	bm = j
aZ:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = bl - 1
	du = *(*int32)(unsafe.Add(a, uint32(dt+t<<2)))
	if 0 <= t {
		goto a0
	}
a1:
	bu = bm - base.B2i32(du != 0)
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak < am {
		bl = am
		bm = bu
		goto aZ
	}
	P = am
	an = bu
	goto aW
a0:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = dv - 1
	if t < bn {
		goto a2
	}
	bt = bn
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	goto a1
a2:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = t
	al = dw + t<<2
a4:
	bp = al + 4
	dx = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	bq = 1
	br = bo + bq
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = dy - bq
	if br < bs {
		bo = br
		al = bp
		goto a4
	}
	bt = bs
	goto a3
aX:
	ao = P
a5:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = ao - 1
	dA = *(*int32)(unsafe.Add(a, uint32(dz+u<<2)))
	if dA != 0 {
		goto a6
	}
	if 0 <= u {
		goto a7
	}
a8:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < aq {
		ao = aq
		goto a5
	}
	bC = aq
	goto aY
a6:
	bF = ao
	l = b + 16
	Q = an
	R = b + 4
	goto o
a7:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = dB - 1
	if u < bv {
		goto a9
	}
	bB = bv
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	goto a8
a9:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = u
	ap = dC + u<<2
bb:
	bx = ap + 4
	dD = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD
	by = 1
	bz = bw + by
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = dE - by
	if bz < bA {
		bw = bz
		ap = bx
		goto bb
	}
	bB = bA
	goto ba
ag:
	v = bF
	w = l
	x = 0
	y = Q
	n = R
	goto d
ai:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = bG
	as = dJ + 0
bc:
	bJ = as + 4
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dK
	bK = 1
	bL = bI + bK
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bM = dL - bK
	if bL < bM {
		bI = bL
		as = bJ
		goto bc
	}
	bN = bM
	goto aj
ae:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T <= 0 {
		goto t
	}
	bO = T & 3
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	bQ = 0
	if 4 <= uint32(T) {
		goto bd
	}
	bU = bQ
be:
	bV = bU << 2
	bW = bO
	aw = bP + bV
	ax = bV + z
bf:
	dT = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = dT
	bX = 4
	bY = bW - 1
	if bY != 0 {
		bW = bY
		aw = aw + bX
		ax = ax + bX
		goto bf
	}
t:
	f = Fn25472(m, 20)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if f != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	cn = z
	goto af
bd:
	U = 0
	bR = bQ
bh:
	V = U + z
	W = U + bP
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = dP
	au = 4
	dQ = *(*int32)(unsafe.Add(a, uint32(W+au)))
	*(*int32)(unsafe.Add(a, uint32(V+au))) = dQ
	bS = 8
	dR = *(*int32)(unsafe.Add(a, uint32(W+bS)))
	*(*int32)(unsafe.Add(a, uint32(V+bS))) = dR
	bT = 12
	dS = *(*int32)(unsafe.Add(a, uint32(W+bT)))
	*(*int32)(unsafe.Add(a, uint32(V+bT))) = dS
	av = bR + au
	if T&2147483644 != av {
		U = U + 16
		bR = av
		goto bh
	}
	if bO == 0 {
		goto t
	}
	bU = av
	goto be
bg:
	bZ = i + 8
	dV = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dV
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	Fn25474(m, b0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1
	dY = m.G0
	d = dY - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b1
	dZ = m.G0
	b2 = 16
	A = dZ - b2
	m.G0 = A
	d0 = Fn27771(m, A)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(A)))
	eE = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + b2
	co = 1000
	eF = base.I64_div_s(eE, co)
	aP = base.F64_convert_i64_s(eD*co + eF)
	B = Fn24769(m)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if B != 0 {
		goto bi
	}
	aQ = aP
bj:
	b3 = 16
	b4 = d + b3
	ea = m.G0
	X = ea - b3
	m.G0 = X
	C = d + 28
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < eb {
		goto u
	}
	cp = float64(8.64e+07)
	aa = base.F64_floor(base.F64_div(aQ, cp))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(aQ), base.F64_mul(aa, cp)))
	if base.F64_lt(aa, float64(-2.147483648e+09))|base.F64_gt(aa, float64(2.147483647e+09)) != 0 {
		goto bk
	}
	ay = base.I32_trunc_sat_f64_s(aa)
	D = X + 14
	ec = m.G0
	E = ec - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ay
	ed = Fn23349(m, ay, D, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < ee {
		goto v
	}
	ef = Fn25788(m, ay, 719162, E+12)
	a = m.M
	if ef != 0 {
		goto bl
	}
	az = 0
	b5 = 1
	eg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b6 = base.I32_rem_s(eg+b5, int32(7))
	if b6 < az {
		goto bm
	}
	b7 = b5
bn:
	eh = b7 + b6
	*(*uint8)(unsafe.Add(a, uint32(X+13))) = uint8(eh)
	aA = *(*int32)(unsafe.Add(a, uint32(b4)))
	if aA&3 != 0 {
		goto bo
	}
	ei = base.I32_rem_s(aA, int32(100))
	if ei != 0 {
		goto bp
	}
	Y = int32(*(*int16)(unsafe.Add(a, uint32(D))))
	ej = base.I32_rem_s(aA, int32(400))
	if ej != 0 {
		goto bq
	}
	ca = Y
	cb = base.B2i32(60 < Y)
br:
	aB = 12
	aC = cb
	aD = ca
	aE = 1
w:
	if aC != 0 {
		goto bs
	}
	cc = 0
bt:
	cd = base.I32_div_s((cc+aD)*12-6, int32(367))
	*(*uint8)(unsafe.Add(a, uint32(d+11))) = uint8(cd)
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aB<<1+cd<<24>>23)+uint32(_consts[164]))))
	em = ek - el
	*(*uint8)(unsafe.Add(a, uint32(d+10))) = uint8(em)
v:
	m.G0 = E + 16
u:
	m.G0 = X + 16
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ce
	en = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if en <= 0 {
		goto bu
	}
bv:
	m.G0 = d + 32
	ex = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn25474(m, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	F = f
	goto c
bi:
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+24))
	m.T0[d3].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, B, aP, 0, d+24, d+20, d+28)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	m.T0[d6].(func(*base.Module, int32))(m, B)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = base.F64_add(aP, base.F64_convert_i32_s(d8+d9))
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	goto u
bl:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	goto v
bm:
	b7 = 8
	goto bn
bo:
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(D))))
	aB = az
	aC = base.B2i32(59 < b8)
	aD = b8
	aE = 2
	goto w
bp:
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(D))))
	ca = b9
	cb = base.B2i32(60 < b9)
	goto br
bq:
	aB = az
	aC = base.B2i32(59 < Y)
	aD = Y
	aE = 2
	goto w
bs:
	cc = aE
	goto bt
bu:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eo = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	aF = eo + 1
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+10)))
	cf = d + 28
	ep = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 0 < ep {
		cl = -1
		goto x
	}
	if base.B2i32(4294967264 < uint32(aG-32))&base.B2i32(4294967284 <= uint32(aF-13)) == 0 {
		goto bw
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eq < 2 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	er = *(*int32)(unsafe.Add(a, uint32(cg+p<<2-4)))
	if er != -2147483391 {
		goto j
	}
	if p <= 0 {
		goto j
	}
	ch = 0
	aH = cg
	aI = ch
bx:
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aJ == 0 {
		goto y
	}
	if base.B2i32(-32769 < o) == 0 {
		goto by
	}
	if 32767 < o {
		goto k
	}
	if aJ <= aF<<8|o<<16|aG {
		goto k
	}
y:
	ci = aI - 1
	if ch-p != ci {
		aH = aH + 4
		aI = ci
		goto bx
	}
j:
	if 0 < p {
		goto bz
	}
bA:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = eu
l:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ew <= 0 {
		goto bB
	}
	cm = ce
bC:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cm
	goto bv
k:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = ev - aI
	goto l
x:
	Z = cl
	goto l
bw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = 1
	Z = -1
	goto l
by:
	if aJ != -2147483391 {
		goto y
	}
	goto k
bz:
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = es + p<<2 - 4
	aL = p + 1
bD:
	aM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aM == 0 {
		goto m
	}
	if base.B2i32(-32769 < o) == 0 {
		goto bE
	}
	if 32767 < o {
		goto z
	}
	if aF<<8|o<<16|aG < aM {
		goto m
	}
z:
	et = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = et + aL - 2
	goto x
m:
	cj = 1
	ck = aL - cj
	if uint32(cj) < uint32(ck) {
		aK = aK - 4
		aL = ck
		goto bD
	}
	goto bA
bE:
	if aM != -2147483391 {
		goto m
	}
	goto z
bB:
	cm = Z
	goto bC
}
func Fn24279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, f, n, as, d9, at, au, ea, bw, H, eb, bx, av, ec, by int32
	var I, aw, bz, bA, ed, J, bB, bC, bD, K, ee, bE, L, ef, bF, bG int32
	var o, p, bH, bI, d, bJ, eg, bK, N, O, ax, P, eh, ay, ei, Q int32
	var bL, bM, az, bN, bO, bP, bQ, bR, bS, bT, ej, aA, q, ek, bU, el int32
	var bV, R, bW, bX, r, aB, em, bY, aC, en, bZ, S, b0, b1, aD, b2 int32
	var b3, eo, T, b4, b5, b6, U, ep, b7, V, eq, b8, b9, s, h, er int32
	var aE, aF, aG, es, ca, et, cb, l, cc, eu, ev, ew, cd, ex, ce, cf int32
	var cg, ey, ez, eA, e, eB, aH, eC, eD, aI, ch, eE, ci, eF, cj, eG int32
	var ck, eH, eI, cl, eJ, eK, eL, i, eM, cm, cn, W, aJ, co, eN, aK int32
	var X, cp, cq, aL, cr, Y, eO, cs, ct, cu, cv, eP, aM, aN, cw, eQ int32
	var cx, cy, eR, eS, eT, eU, t, eV, eW, eX, eY, cz, eZ, cA, cB, Z int32
	var aO, cC, e0, aP, aa, cD, cE, aQ, cF, ab, e1, cG, cH, cI, cJ, e2 int32
	var aR, aS, cK, e3, ac, e4, e5, e6, cL, e7, cM, e8, cN, e9, fa, j int32
	var k, fb, fc, fd, aT, fe, cO, ad, ae, cP, ff, aU, af, aV, cQ, cR int32
	var cS, u, fg, cT, fh, aW, aX, cU, cV, aY, cW, aZ, cX, cY, cZ, c0 int32
	var c1, v, a0, fi, c2, ag, ah, c3, fj, a1, ai, a2, c4, c5, c6, w int32
	var fk, c7, fl, a3, a4, c8, c9, a5, da, a6, db, dc, dd, de, df, x int32
	var fm, dg, fn, fo, a7, fp, dh, aj, ak, di, fq, a8, al, a9, dj, dk int32
	var dl, y, fr, dm, fs, ba, bb, dn, do, bc, dp, bd, dq, dr, ds, dt int32
	var du, z, ft, fu, dv, fv, fw, be, A, fx, fy, fz, dw, fA, bf, fB int32
	var dx, am, an, dy, fC, bg, ao, bh, dz, dA, dB, B, fD, dC, fE, bi int32
	var bj, dD, dE, bk, dF, bl, dG, dH, dI, dJ, dK, C, dL, fF, bm, fG int32
	var bn, fH, dM, ap, aq, dN, fI, bo, ar, bp, dO, dP, dQ, D, fJ, dR int32
	var fK, bq, br, dS, dT, bs, dU, bt, dV, dW, dX, dY, dZ, E, c, bu int32
	var fL, fM, fN, fO, bv int32
	var fP, d0, fQ, d1, d2, d3, d4, fR, d5, d6 int64
	var F, d7, G, d8 float64
	_, _, _, _, _, _ = ey, eR, eT, eW, fL, fN
	g = m.G0
	b = g + -64
	m.G0 = b
	f = l0 + 16
	n = -1
	as = -44
u:
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[165])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	au = 0
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if bw < au {
		goto v
	}
	H = bw >> 5
w:
	eb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bx&2 != 0 {
		goto x
	}
	av = eb
y:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = base.I32_extend16_s(bx)
	if by < 0 {
		goto z
	}
	I = by >> 5
A:
	if au < I {
		goto B
	}
	aw = I
C:
	bz = av + aw<<1
	bA = 0
	ed = m.G0
	J = ed - 16
	m.G0 = J
	*(*uint16)(unsafe.Add(a, uint32(J)+14)) = uint16(at)
	bB = I - aw
	if H < bB {
		goto D
	}
	bC = bB
E:
	bD = 0
	if bD <= H {
		goto F
	}
	K = bD
G:
	if K <= 0 {
		o = bA
		goto j
	}
	if at&63488 == 55296 {
		goto H
	}
	bE = K << 1
	L = bz
I:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if at == ef {
		goto J
	}
	bF = 2
	bG = bE - bF
	if bG != 0 {
		bE = bG
		L = L + bF
		goto I
	}
	o = bA
j:
	m.G0 = J + 16
	if o != 0 {
		goto K
	}
	p = -1
L:
	if p < n {
		goto M
	}
	bH = n
N:
	if n == -1 {
		goto O
	}
	bI = bH
P:
	if p == -1 {
		goto Q
	}
	d = bI
R:
	bJ = as + 4
	if bJ != 0 {
		n = d
		as = bJ
		goto u
	}
	if d == -1 {
		goto S
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if bK < 0 {
		goto T
	}
	N = bK >> 5
U:
	O = N & (N >> 31)
	ax = N - O
	P = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if P&1 != 0 {
		bT = -1
		goto V
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if P&2 != 0 {
		goto W
	}
	ay = eh
X:
	ei = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P < 0 {
		goto Y
	}
	Q = P >> 5
Z:
	if O < Q {
		goto aa
	}
	bL = Q
ab:
	bM = 0
	if bM <= O {
		goto ac
	}
	az = bM
ad:
	bN = Q - az
	if ax < bN {
		goto ae
	}
	bO = bN
af:
	bP = 0
	if bP <= ax {
		goto ag
	}
	bQ = bP
ah:
	bR = Fn26957(m, ay+az<<1, bQ, 23929272, 3)
	a = m.M
	if bR != 0 {
		goto ai
	}
	bS = -1
aj:
	bT = bS
V:
	if bT == d {
		goto ak
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aA < 0 {
		goto al
	}
	q = aA >> 5
am:
	if uint32(d) < uint32(q) {
		goto an
	}
	bV = 65535
ao:
	R = bV & 65535
	bW = d + 1
	if bW < q {
		goto ap
	}
	bX = q
aq:
	if -1 <= d {
		goto ar
	}
	r = 0
as:
	aB = q - r
	em = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bY&2 != 0 {
		goto at
	}
	aC = em
au:
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bZ = base.I32_extend16_s(bY)
	if bZ < 0 {
		goto av
	}
	S = bZ >> 5
aw:
	if r < S {
		goto ax
	}
	b0 = S
ay:
	b1 = 0
	if b1 <= r {
		goto az
	}
	aD = b1
aA:
	b2 = aC + aD<<1
	b3 = 0
	eo = m.G0
	T = eo - 16
	m.G0 = T
	*(*uint16)(unsafe.Add(a, uint32(T)+14)) = uint16(R)
	b4 = S - aD
	if aB < b4 {
		goto aB
	}
	b5 = b4
aC:
	b6 = 0
	if b6 <= aB {
		goto aD
	}
	U = b6
aE:
	if U <= 0 {
		s = b3
		goto k
	}
	if R&63488 == 55296 {
		goto aF
	}
	b7 = U << 1
	V = b2
aG:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if R == eq {
		goto aH
	}
	b8 = 2
	b9 = b7 - b8
	if b9 != 0 {
		b7 = b9
		V = V + b8
		goto aG
	}
	s = b3
k:
	m.G0 = T + 16
	if s != 0 {
		goto aI
	}
	h = -1
aJ:
	if R != 60 {
		l = h
		goto c
	}
	if h == -1 {
		l = h
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aE < 0 {
		goto aK
	}
	aF = aE >> 5
aL:
	if aF-1 <= h {
		cc = h
		goto l
	}
	aG = h + 1
	if uint32(aF) <= uint32(aG) {
		l = h
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aE&2 != 0 {
		goto aM
	}
	ca = es
aN:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1+ca))))
	if et == 60 {
		goto aO
	}
	cb = h
aP:
	l = cb
c:
	if l != -1 {
		cc = l
		goto l
	}
	bv = 0
m:
	m.G0 = b - -64
	return bv
v:
	H = ea
	goto w
x:
	av = l0 + 22
	goto y
z:
	I = ec
	goto A
B:
	aw = au
	goto C
D:
	bC = H
	goto E
F:
	K = bC
	goto G
H:
	ee = Fn26957(m, bz, K, J+14, 1)
	a = m.M
	o = ee
	goto j
J:
	o = L
	goto j
K:
	p = (o - av) >> 1
	goto L
M:
	bH = p
	goto N
O:
	bI = p
	goto P
Q:
	d = n
	goto R
S:
	bv = 0
	goto m
l:
	eu = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eu)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ev&1 != 0 {
		goto aQ
	}
aR:
	cd = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ce < cd {
		goto aS
	}
	cf = ce >> 5
aT:
	cg = cc - d + 1
	ey = Fn26751(m, b, cd, cf, f, d, cg)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = 0
	eB = m.G0
	aH = eB - 16
	m.G0 = aH
	eC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < eC {
		c = e
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aI < 0 {
		goto aU
	}
	ch = aI >> 5
aV:
	if ch == 0 {
		c = e
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aI&2 != 0 {
		goto aW
	}
	ci = eE
aX:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	switch eF - 60 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	c = e
b:
	m.G0 = aH + 16
	bu = 0
	fL = Fn26711(m, f, d, cg, bu, bu, bu)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = Fn26714(m, b)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bv = c
	goto m
T:
	N = eg
	goto U
W:
	ay = l0 + 22
	goto X
Y:
	Q = ei
	goto Z
aa:
	bL = O
	goto ab
ac:
	az = bL
	goto ad
ae:
	bO = ax
	goto af
ag:
	bQ = bO
	goto ah
ai:
	bS = (bR - ay) >> 1
	goto aj
ak:
	l = d + 2
	goto c
al:
	q = ej
	goto am
an:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aA&2 != 0 {
		goto a1
	}
	bU = ek
a2:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+bU))))
	bV = el
	goto ao
a1:
	bU = l0 + 22
	goto a2
ap:
	bX = bW
	goto aq
ar:
	r = bX
	goto as
at:
	aC = l0 + 22
	goto au
av:
	S = en
	goto aw
ax:
	b0 = r
	goto ay
az:
	aD = b0
	goto aA
aB:
	b5 = aB
	goto aC
aD:
	U = b5
	goto aE
aF:
	ep = Fn26957(m, b2, U, T+14, 1)
	a = m.M
	s = ep
	goto k
aH:
	s = V
	goto k
aI:
	h = (s - aC) >> 1
	goto aJ
aK:
	aF = er
	goto aL
aM:
	ca = l0 + 22
	goto aN
aO:
	cb = aG
	goto aP
aQ:
	ew = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ew)
	goto aR
aS:
	cf = ex
	goto aT
a:
	return 0
aU:
	ch = eD
	goto aV
aZ:
	dL = Fn25472(m, 16)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if dL == 0 {
		c = e
		goto b
	}
	bm = Fn24181(m, dL, d, l1, b, l3)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = 23923120
	bn = 0
	fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dM = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dM < bn {
		goto a3
	}
	ap = dM >> 5
a4:
	aq = 2
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if dN&1 != 0 {
		E = 255
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = base.I32_extend16_s(dN)
	if bo < 0 {
		goto a5
	}
	ar = bo >> 5
a6:
	if bn < ar {
		goto a7
	}
	bp = ar
a8:
	dO = ar - bp
	if ap < dO {
		goto a9
	}
	dP = dO
ba:
	dQ = 0
	if dQ <= ap {
		goto bb
	}
	D = dQ
bc:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dR = 23923180
	fK = base.B2i32(D < aq)
	bq = base.B2i32(aq < D) - fK
	if D < aq {
		goto bd
	}
	br = aq
be:
	if br <= 0 {
		E = bq
		goto d
	}
	if bo&2 != 0 {
		goto bf
	}
	dS = fJ
bg:
	dT = bp<<1 + dS
	if dT == dR {
		E = bq
		goto d
	}
	bs = dT
	dU = br + 1
	bt = dR
bh:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if dV == dW {
		goto bi
	}
	E = int32(uint32(dV-dW)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 23923180
	if base.I32_extend8_s(E) != 0 {
		c = bm
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	c = bm
	goto b
a0:
	fR = *(*int64)(unsafe.Add(a, uint32(l0)))
	d5 = fR + 4
	if uint64(d5) <= 3 {
		goto bj
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if fu != 0 {
		goto bk
	}
	dv = Fn25472(m, 32)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if dv == 0 {
		c = e
		goto b
	}
	fw = m.G0
	be = fw - 16
	m.G0 = be
	A = Fn24181(m, dv, d, l1, b, l3)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 23923196
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	d6 = Fn24177(m, fy, fz)
	a = m.M
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = dw
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d6
	fA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dw < fA {
		goto n
	}
	if d6 == 0 {
		goto bl
	}
bm:
	bf = 0
	fB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dx = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dx < bf {
		goto bn
	}
	am = dx >> 5
bo:
	an = 3
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if dy&1 != 0 {
		C = 255
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = base.I32_extend16_s(dy)
	if bg < 0 {
		goto bp
	}
	ao = bg >> 5
bq:
	if bf < ao {
		goto br
	}
	bh = ao
bs:
	dz = ao - bh
	if am < dz {
		goto bt
	}
	dA = dz
bu:
	dB = 0
	if dB <= am {
		goto bv
	}
	B = dB
bw:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dC = 23923256
	fE = base.B2i32(B < an)
	bi = base.B2i32(an < B) - fE
	if B < an {
		goto bx
	}
	bj = an
by:
	if bj <= 0 {
		C = bi
		goto e
	}
	if bg&2 != 0 {
		goto bz
	}
	dD = fD
bA:
	dE = bh<<1 + dD
	if dE == dC {
		C = bi
		goto e
	}
	bk = dE
	dF = bj + 1
	bl = dC
bB:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if dG == dH {
		goto bC
	}
	C = int32(uint32(dG-dH)>>15) | 1
e:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 23923256
	if base.I32_extend8_s(C) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = l2
n:
	m.G0 = be + 16
	c = A
	goto b
aY:
	fP = *(*int64)(unsafe.Add(a, uint32(l0)))
	d0 = fP + 4
	if uint64(d0) <= 3 {
		goto bD
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if eI != 0 {
		goto bE
	}
	cK = Fn25472(m, 32)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if cK == 0 {
		c = e
		goto b
	}
	ac = Fn24181(m, cK, d, l1, b, l3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 23923440
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	d4 = Fn24177(m, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = d4
	if d4 == 0 {
		goto bF
	}
bG:
	c = ac
	goto b
aW:
	ci = g + -58
	goto aX
bD:
	if base.I32_wrap_i64(d0) == 3 {
		goto bH
	}
	cj = Fn25472(m, 16)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if cj == 0 {
		c = e
		goto b
	}
	ck = Fn24181(m, cj, d, l1, b, l3)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = 23923600
	c = ck
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	c = e
	goto b
bE:
	cl = Fn25472(m, 40)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if cl == 0 {
		c = e
		goto b
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = base.F64_convert_i64_s(fQ)
	eK = *(*int32)(unsafe.Add(a, uint32(eA)+124))
	eL = m.G0
	i = eL - 80
	m.G0 = i
	eM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cm < 0 {
		goto bI
	}
	cn = cm >> 5
bJ:
	W = 2
	aJ = cn - W
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if co&1 != 0 {
		goto bK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = base.I32_extend16_s(co)
	if aK < 0 {
		goto bL
	}
	X = aK >> 5
bM:
	if aJ < X {
		goto bN
	}
	cp = X
bO:
	cq = 0
	if cq <= aJ {
		goto bP
	}
	aL = cq
bQ:
	cr = X - aL
	if W < cr {
		goto bR
	}
	Y = cr
bS:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cs = 23923338
	if W != Y {
		goto bT
	}
	ct = 1
	if Y == 0 {
		aM = ct
		goto o
	}
	if aK&2 != 0 {
		goto bU
	}
	cu = eO
bV:
	cv = aL<<1 + cu
	if cv == cs {
		aM = ct
		goto o
	}
	eP = Fn26970(m, cv, cs, Y)
	a = m.M
	aM = base.B2i32(eP == 0)
o:
	aN = aM
p:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 23923338
	if aN != 0 {
		goto bW
	}
	eT = Fn26707(m, i+16, b)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
bX:
	t = Fn24181(m, cl, d, eK, i+16, l3)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = Fn26714(m, i+16)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(t))) = 23923888
	eY = Fn25785(m, F)
	a = m.M
	if eY != 0 {
		goto bY
	}
	d7 = float64(-1.8014398509481984e+16)
	if base.F64_lt(F, d7) != 0 {
		G = d7
		goto q
	}
	if base.F64_gt(F, float64(1.8014398509481984e+16)) == 0 {
		G = F
		goto q
	}
	G = float64(1.8014398509481984e+16)
q:
	cz = base.F64_lt(G, float64(0))
	if cz != 0 {
		goto bZ
	}
	d8 = G
b0:
	d1 = base.I64_trunc_sat_f64_s(base.F64_floor(d8))
	if cz != 0 {
		goto b1
	}
	d2 = d1
b2:
	d3 = d2
b3:
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = d3
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cA < 0 {
		goto b4
	}
	cB = cA >> 5
b5:
	Z = 2
	aO = cB - Z
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if cC&1 != 0 {
		goto b6
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = base.I32_extend16_s(cC)
	if aP < 0 {
		goto b7
	}
	aa = aP >> 5
b8:
	if aO < aa {
		goto b9
	}
	cD = aa
ca:
	cE = 0
	if cE <= aO {
		goto cb
	}
	aQ = cE
cc:
	cF = aa - aQ
	if Z < cF {
		goto cd
	}
	ab = cF
ce:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cG = 23923338
	if Z != ab {
		goto cf
	}
	cH = 1
	if ab == 0 {
		aR = cH
		goto r
	}
	if aP&2 != 0 {
		goto cg
	}
	cI = e1
ch:
	cJ = aQ<<1 + cI
	if cJ == cG {
		aR = cH
		goto r
	}
	e2 = Fn26970(m, cJ, cG, ab)
	a = m.M
	aR = base.B2i32(e2 == 0)
r:
	aS = aR
s:
	*(*uint8)(unsafe.Add(a, uint32(t)+32)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 23923338
	m.G0 = i + 80
	c = t
	goto b
bI:
	cn = eM
	goto bJ
bK:
	aN = 0
	goto p
bL:
	X = eN
	goto bM
bN:
	cp = aJ
	goto bO
bP:
	aL = cp
	goto bQ
bR:
	Y = W
	goto bS
bT:
	aN = 0
	goto p
bU:
	cu = g + -58
	goto bV
bW:
	cw = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cx < cw {
		goto ci
	}
	cy = cx >> 5
cj:
	eR = Fn26712(m, i+16, b, cw, cy-1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto bX
ci:
	cy = eQ
	goto cj
bY:
	d3 = 0
	goto b3
bZ:
	d8 = base.F64_neg(G)
	goto b0
b1:
	d2 = 0 - d1
	goto b2
b4:
	cB = eZ
	goto b5
b6:
	aS = 0
	goto s
b7:
	aa = e0
	goto b8
b9:
	cD = aO
	goto ca
cb:
	aQ = cD
	goto cc
cd:
	ab = Z
	goto ce
cf:
	aS = 0
	goto s
cg:
	cI = g + -58
	goto ch
bF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto bG
bj:
	if base.I32_wrap_i64(d5) == 3 {
		goto ck
	}
	cN = Fn25472(m, 20)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if cN == 0 {
		c = e
		goto b
	}
	fa = m.G0
	j = fa - 32
	m.G0 = j
	k = Fn24181(m, cN, d, l1, b, l3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = 256
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23923272
	fd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fd {
		goto f
	}
	aT = 0
	fe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cO < aT {
		goto cl
	}
	ad = cO >> 5
cm:
	ae = 2
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if cP&1 != 0 {
		v = 255
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = base.I32_extend16_s(cP)
	if aU < 0 {
		goto cn
	}
	af = aU >> 5
co:
	if aT < af {
		goto cp
	}
	aV = af
cq:
	cQ = af - aV
	if ad < cQ {
		goto cr
	}
	cR = cQ
cs:
	cS = 0
	if cS <= ad {
		goto ct
	}
	u = cS
cu:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = 23923332
	fh = base.B2i32(u < ae)
	aW = base.B2i32(ae < u) - fh
	if u < ae {
		goto cv
	}
	aX = ae
cw:
	if aX <= 0 {
		v = aW
		goto g
	}
	if aU&2 != 0 {
		goto cx
	}
	cU = fg
cy:
	cV = aV<<1 + cU
	if cV == cT {
		v = aW
		goto g
	}
	aY = cV
	cW = aX + 1
	aZ = cT
cz:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if cX == cY {
		goto cA
	}
	v = int32(uint32(cX-cY)>>15) | 1
g:
	if base.I32_extend8_s(v) == 0 {
		goto cB
	}
	a0 = 0
	fi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if c2 < a0 {
		goto cC
	}
	ag = c2 >> 5
cD:
	ah = 3
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if c3&1 != 0 {
		x = 255
		goto h
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = base.I32_extend16_s(c3)
	if a1 < 0 {
		goto cE
	}
	ai = a1 >> 5
cF:
	if a0 < ai {
		goto cG
	}
	a2 = ai
cH:
	c4 = ai - a2
	if ag < c4 {
		goto cI
	}
	c5 = c4
cJ:
	c6 = 0
	if c6 <= ag {
		goto cK
	}
	w = c6
cL:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = 23923256
	fl = base.B2i32(w < ah)
	a3 = base.B2i32(ah < w) - fl
	if w < ah {
		goto cM
	}
	a4 = ah
cN:
	if a4 <= 0 {
		x = a3
		goto h
	}
	if a1&2 != 0 {
		goto cO
	}
	c8 = fk
cP:
	c9 = a2<<1 + c8
	if c9 == c7 {
		x = a3
		goto h
	}
	a5 = c9
	da = a4 + 1
	a6 = c7
cQ:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if db == dc {
		goto cR
	}
	x = int32(uint32(db-dc)>>15) | 1
h:
	if base.I32_extend8_s(x) != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 23923256
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 23923332
t:
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(fo)
	a7 = 0
	fp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dh < a7 {
		goto cT
	}
	aj = dh >> 5
cU:
	ak = 3
	di = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if di&1 != 0 {
		z = 255
		goto i
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = base.I32_extend16_s(di)
	if a8 < 0 {
		goto cV
	}
	al = a8 >> 5
cW:
	if a7 < al {
		goto cX
	}
	a9 = al
cY:
	dj = al - a9
	if aj < dj {
		goto cZ
	}
	dk = dj
c0:
	dl = 0
	if dl <= aj {
		goto c1
	}
	y = dl
c2:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dm = 23923256
	fs = base.B2i32(y < ak)
	ba = base.B2i32(ak < y) - fs
	if y < ak {
		goto c3
	}
	bb = ak
c4:
	if bb <= 0 {
		z = ba
		goto i
	}
	if a8&2 != 0 {
		goto c5
	}
	dn = fr
c6:
	do = a9<<1 + dn
	if do == dm {
		z = ba
		goto i
	}
	bc = do
	dp = bb + 1
	bd = dm
c7:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if dq == dr {
		goto c8
	}
	z = int32(uint32(dq-dr)>>15) | 1
i:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 23923256
	if base.I32_extend8_s(z) != 0 {
		goto f
	}
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ft)
f:
	m.G0 = j + 32
	c = k
	goto b
ck:
	cL = Fn25472(m, 16)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if cL == 0 {
		c = e
		goto b
	}
	cM = Fn24181(m, cL, d, l1, b, l3)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = 23923768
	c = cM
	goto b
c9:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto f
cl:
	ad = fe
	goto cm
cn:
	af = ff
	goto co
cp:
	aV = aT
	goto cq
cr:
	cR = ad
	goto cs
ct:
	u = cR
	goto cu
cv:
	aX = u
	goto cw
cx:
	cU = g + -58
	goto cy
cA:
	cZ = 2
	c0 = 1
	c1 = cW - c0
	if c0 < c1 {
		aY = aY + cZ
		cW = c1
		aZ = aZ + cZ
		goto cz
	}
	v = aW
	goto g
cB:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 23923332
	goto t
cC:
	ag = fi
	goto cD
cE:
	ai = fj
	goto cF
cG:
	a2 = a0
	goto cH
cI:
	c5 = ag
	goto cJ
cK:
	w = c5
	goto cL
cM:
	a4 = w
	goto cN
cO:
	c8 = g + -58
	goto cP
cR:
	dd = 2
	de = 1
	df = da - de
	if de < df {
		a5 = a5 + dd
		da = df
		a6 = a6 + dd
		goto cQ
	}
	x = a3
	goto h
cS:
	fm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 23923256
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 23923332
	if l1 == fm {
		goto t
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dg == 0 {
		goto c9
	}
	fn = 1
	*(*uint8)(unsafe.Add(a, uint32(dg)+120)) = uint8(fn)
	goto f
cT:
	aj = fp
	goto cU
cV:
	al = fq
	goto cW
cX:
	a9 = a7
	goto cY
cZ:
	dk = aj
	goto c0
c1:
	y = dk
	goto c2
c3:
	bb = y
	goto c4
c5:
	dn = g + -58
	goto c6
c8:
	ds = 2
	dt = 1
	du = dp - dt
	if dt < du {
		bc = bc + ds
		dp = du
		bd = bd + ds
		goto c7
	}
	z = ba
	goto i
bk:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	c = e
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto bm
bn:
	am = fB
	goto bo
bp:
	ao = fC
	goto bq
br:
	bh = bf
	goto bs
bt:
	dA = am
	goto bu
bv:
	B = dA
	goto bw
bx:
	bj = B
	goto by
bz:
	dD = g + -58
	goto bA
bC:
	dI = 2
	dJ = 1
	dK = dF - dJ
	if dJ < dK {
		bk = bk + dI
		dF = dK
		bl = bl + dI
		goto bB
	}
	C = bi
	goto e
a3:
	ap = fH
	goto a4
a5:
	ar = fI
	goto a6
a7:
	bp = bn
	goto a8
a9:
	dP = ap
	goto ba
bb:
	D = dP
	goto bc
bd:
	br = D
	goto be
bf:
	dS = g + -58
	goto bg
bi:
	dX = 2
	dY = 1
	dZ = dU - dY
	if dY < dZ {
		bs = bs + dX
		dU = dZ
		bt = bt + dX
		goto bh
	}
	E = bq
	goto d
}
func Fn25818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var al, b8, b, b9, ca, cb, cc, U, V, cd, ce, cf, am, cg, ch, ci int32
	var cj, ck, cl, cm, cn, t, co, cp, cq, cr, u, cs, ct, cu, cv, cw int32
	var an, ao, cx, cy, cz, cA, ap, cB, cC, cD, cE, cF, cG, cH, cI, v int32
	var cJ, cK, cL, cM, w, cN, cO, cP, cQ, cR, aq, ar, cS, cT, cU, cV int32
	var as, cW, cX, cY, cZ, at, au, av, q, aw, ax, ay, W, az, aA, aB int32
	var X, c0, c1, aC, aD, r, aE, aF, aG, Y, aH, aI, aJ, c2, Z, c3 int32
	var x, c4, c5, aa, ab, c6, c7, c8, y, aK, c9, da, aL, db, aM, dc int32
	var aN, aO, aP, s, aQ, aR, aS, ac, aT, aU, aV, aW, dd, de, df, dg int32
	var dh, di, aX, ad, ae, dj, dk, dl, aY, aZ, dm, dn, do, dp, a0, a1 int32
	var a2, dq, dr, ds, dt, a3, z, af, du, dv, dw, dx, dy, a4, a5, dz int32
	var dA, dB, dC, dD, a6, dE, dF, dG, dH, dI, dJ, a7, ag, ah, dK, dL int32
	var dM, A, a8, dN, dO, ai, dP, dQ, dR, dS, aj, ak, dT, dU, dV, a9 int32
	var ba, dW, dX, dY, dZ, d0, bb, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, e, ea, eb, bc, B, bd, ec, f float32
	var ed, ee, be, C, ef, g, eg, eh, bf, D, ei, h, ej, ek, bg, E float32
	var bh, el, i, em, en, bi, F, eo, j, ep, eq, bj, G, bk, c, bl float32
	var er, bm, bn, o, bo, es, k, et, eu, bp, H, bq, ev, l, ew, ex float32
	var br, I, ey, n, ez, eA, bs, J, eB, eC, eD, eE, eF, bt, d, bu float32
	var eG, bv, bw, p, bx, eH, eI float32
	var eJ, eK, by, bz, bA, K, eL, eM, eN, eO, bB, bC, bD, L, eP, eQ float64
	var eR, eS, bE, bF, bG, N, eT, eU, eV, eW, bH, bI, bJ, O, eX, eY float64
	var eZ, e0, bK, bL, bM, P, e1, e2, e3, e4, bN, bO, bP, Q, e5, e6 float64
	var e7, e8, bQ, bR, bS, R, e9, fa, fb, fc, bT, bU, bV, S, fd, fe float64
	var ff, fg, bW, bX, bY, T, fh, fi float64
	var bZ, fj, b0, fk, b1, fl, b2, fm, b3, fn, b4, fo, b5, fp, b6, fq int64
	var b7, fr int64
	al = 0
	b8 = m.G0
	b = b8 - 48
	m.G0 = b
	b9 = *(*int32)(unsafe.Add(a, uint32(l7)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, l7)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if 0 < cb {
		goto G
	}
H:
	ck = *(*int32)(unsafe.Add(a, uint32(l7)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, l7)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if 0 < cm {
		goto I
	}
J:
	cF = *(*int32)(unsafe.Add(a, uint32(l7)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, l7)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if 0 < cH {
		goto K
	}
L:
	if 0 < l0 {
		goto M
	}
	Fn25474(m, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
m:
	Z = 0
	Fn25474(m, Z)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24039756
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	c4 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4 + l0<<3
	c5 = base.B2i32(l0 <= x)
	if c5 == x {
		goto N
	}
	aL = Z
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24039756
	Fn25474(m, aL)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aM = l0 * 3
	if l0 <= x {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	aN = dc + aM<<2
	aO = 0
	if l0 != 1 {
		goto P
	}
	aT = aO
Q:
	aU = aN + aT<<2
	ey = *(*float32)(unsafe.Add(a, uint32(aU)))
	n = base.F32_neg(ey)
	aV = int32(uint32(base.I32_reinterpret_f32(n))>>20) & 2047
	if uint32(aV) < 1067 {
		goto o
	}
	if base.F32_eq(n, math.Float32frombits(uint32(0xff800000))) != 0 {
		bs = float32(0)
		goto p
	}
	if 2040 <= uint32(aV) {
		goto R
	}
	if base.F32_gt(n, float32(88.72283)) != 0 {
		goto S
	}
	if base.F32_lt(n, float32(-103.97208)) == 0 {
		goto o
	}
	eA = Fn27904(m, float32(2.524355e-29))
	a = m.M
	J = eA
d:
	*(*float32)(unsafe.Add(a, uint32(aU))) = base.F32_div(float32(1), base.F32_add(J, float32(1)))
n:
	aW = 0
	Fn25474(m, aW)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	de = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de + l0<<2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24039756
	df = *(*int32)(unsafe.Add(a, uint32(l6)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dh = m.T0[dg].(func(*base.Module, int32) int32)(m, l6)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if 0 < dh {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	a1 = 24039756
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2 + l0<<1<<2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	dq = *(*int32)(unsafe.Add(a, uint32(l6)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	ds = m.T0[dr].(func(*base.Module, int32) int32)(m, l6)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if 0 < ds {
		goto V
	}
	a6 = aW
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24039756
	Fn25474(m, a6)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24039756
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25474(m, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24039756
	dH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25474(m, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if 0 < dJ {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	dO = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dO + aM<<2
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24039756
	dP = *(*int32)(unsafe.Add(a, uint32(l5)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if 0 < dR {
		goto Z
	}
	bb = ai
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24039756
	Fn25474(m, bb)
	a = m.M
	d1 = m.ExcPending
	if d1 == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
G:
	U = al
	V = al
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(l3)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	d2 = m.T0[ce].(func(*base.Module, int32, int32) float32)(m, l3, V)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*float32)(unsafe.Add(a, uint32(cf+U))) = d2
	am = V + 1
	cg = *(*int32)(unsafe.Add(a, uint32(l7)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, l7)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if am < ci {
		U = U + 4
		V = am
		goto ab
	}
	goto H
I:
	t = 0
ac:
	co = *(*int32)(unsafe.Add(a, uint32(l4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if 0 < cq {
		goto ad
	}
ae:
	ap = t + 1
	cB = *(*int32)(unsafe.Add(a, uint32(l7)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, l7)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if ap < cD {
		t = ap
		goto ac
	}
	goto J
ad:
	u = 0
af:
	cs = *(*int32)(unsafe.Add(a, uint32(l4)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	d3 = m.T0[ct].(func(*base.Module, int32, int32) float32)(m, l4, u)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	d4 = m.T0[cv].(func(*base.Module, int32, int32, int32) float32)(m, l1, u, t)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	an = cw + t<<2
	d5 = *(*float32)(unsafe.Add(a, uint32(an)))
	*(*float32)(unsafe.Add(a, uint32(an))) = base.F32_add(base.F32_mul(d3, d4), d5)
	ao = u + 1
	cx = *(*int32)(unsafe.Add(a, uint32(l4)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if ao < cz {
		u = ao
		goto af
	}
	goto ae
K:
	v = 0
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	cL = m.T0[cK].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if 0 < cL {
		goto ah
	}
ai:
	as = v + 1
	cW = *(*int32)(unsafe.Add(a, uint32(l7)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	cY = m.T0[cX].(func(*base.Module, int32) int32)(m, l7)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if as < cY {
		v = as
		goto ag
	}
	goto L
ah:
	w = 0
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(l5)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	d6 = m.T0[cO].(func(*base.Module, int32, int32) float32)(m, l5, w)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	d7 = m.T0[cQ].(func(*base.Module, int32, int32, int32) float32)(m, l2, w, v)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	aq = cR + v<<2
	d8 = *(*float32)(unsafe.Add(a, uint32(aq)))
	*(*float32)(unsafe.Add(a, uint32(aq))) = base.F32_add(base.F32_mul(d6, d7), d8)
	ar = w + 1
	cS = *(*int32)(unsafe.Add(a, uint32(l5)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if ar < cU {
		w = ar
		goto aj
	}
	goto ai
M:
	at = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	au = l0 - 1
	if au == 0 {
		goto ak
	}
	av = 0
	q = at
al:
	d9 = *(*float32)(unsafe.Add(a, uint32(q)))
	e = base.F32_neg(d9)
	aw = int32(uint32(base.I32_reinterpret_f32(e))>>20) & 2047
	if uint32(aw) < 1067 {
		goto q
	}
	if base.F32_eq(e, math.Float32frombits(uint32(0xff800000))) != 0 {
		bc = float32(0)
		goto r
	}
	if 2040 <= uint32(aw) {
		goto am
	}
	if base.F32_gt(e, float32(88.72283)) != 0 {
		goto an
	}
	if base.F32_lt(e, float32(-103.97208)) == 0 {
		goto q
	}
	eb = Fn27904(m, float32(2.524355e-29))
	a = m.M
	B = eb
e:
	bd = float32(1)
	*(*float32)(unsafe.Add(a, uint32(q))) = base.F32_div(float32(1), base.F32_add(B, bd))
	ax = q + 4
	ec = *(*float32)(unsafe.Add(a, uint32(ax)))
	f = base.F32_neg(ec)
	ay = int32(uint32(base.I32_reinterpret_f32(f))>>20) & 2047
	if uint32(ay) < 1067 {
		goto s
	}
	if base.F32_eq(f, math.Float32frombits(uint32(0xff800000))) != 0 {
		be = float32(0)
		goto t
	}
	if 2040 <= uint32(ay) {
		goto ao
	}
	if base.F32_gt(f, float32(88.72283)) != 0 {
		goto ap
	}
	if base.F32_lt(f, float32(-103.97208)) == 0 {
		goto s
	}
	ee = Fn27904(m, float32(2.524355e-29))
	a = m.M
	C = ee
f:
	*(*float32)(unsafe.Add(a, uint32(ax))) = base.F32_div(bd, base.F32_add(C, float32(1)))
	W = av + 2
	if l0&2147483646 != W {
		av = W
		q = q + 8
		goto al
	}
	if l0&1 == 0 {
		goto aq
	}
	az = W
ar:
	aA = at + az<<2
	ef = *(*float32)(unsafe.Add(a, uint32(aA)))
	g = base.F32_neg(ef)
	aB = int32(uint32(base.I32_reinterpret_f32(g))>>20) & 2047
	if uint32(aB) < 1067 {
		goto u
	}
	if base.F32_eq(g, math.Float32frombits(uint32(0xff800000))) != 0 {
		bf = float32(0)
		goto v
	}
	if 2040 <= uint32(aB) {
		goto as
	}
	if base.F32_gt(g, float32(88.72283)) != 0 {
		goto at
	}
	if base.F32_lt(g, float32(-103.97208)) == 0 {
		goto u
	}
	eh = Fn27904(m, float32(2.524355e-29))
	a = m.M
	D = eh
g:
	*(*float32)(unsafe.Add(a, uint32(aA))) = base.F32_div(float32(1), base.F32_add(D, float32(1)))
aq:
	X = 0
	Fn25474(m, X)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	aC = c1 + l0<<2
	if au != 0 {
		goto au
	}
	aH = X
av:
	aI = aC + aH<<2
	eo = *(*float32)(unsafe.Add(a, uint32(aI)))
	j = base.F32_neg(eo)
	aJ = int32(uint32(base.I32_reinterpret_f32(j))>>20) & 2047
	if uint32(aJ) < 1067 {
		goto w
	}
	if base.F32_eq(j, math.Float32frombits(uint32(0xff800000))) != 0 {
		bj = float32(0)
		goto x
	}
	if 2040 <= uint32(aJ) {
		goto aw
	}
	if base.F32_gt(j, float32(88.72283)) != 0 {
		goto ax
	}
	if base.F32_lt(j, float32(-103.97208)) == 0 {
		goto w
	}
	eq = Fn27904(m, float32(2.524355e-29))
	a = m.M
	G = eq
h:
	*(*float32)(unsafe.Add(a, uint32(aI))) = base.F32_div(float32(1), base.F32_add(G, float32(1)))
	goto m
ak:
	az = 0
	goto ar
r:
	B = bc
	goto e
q:
	eJ = *(*float64)(unsafe.Add(a, _consts[166]))
	eK = *(*float64)(unsafe.Add(a, _consts[167]))
	by = base.F64_mul(eK, base.F64_promote_f32(e))
	bz = *(*float64)(unsafe.Add(a, _consts[168]))
	bA = base.F64_add(by, bz)
	K = base.F64_sub(by, base.F64_sub(bA, bz))
	eL = *(*float64)(unsafe.Add(a, _consts[169]))
	eM = *(*float64)(unsafe.Add(a, _consts[170]))
	bZ = base.I64_reinterpret_f64(bA)
	fj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(bZ)&31<<3)+uint32(_consts[171])))
	bc = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eJ, K), eL), base.F64_mul(K, K)), base.F64_add(base.F64_mul(eM, K), float64(1))), base.F64_reinterpret_i64(bZ<<47+fj)))
	goto r
am:
	B = base.F32_add(e, e)
	goto e
an:
	ea = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	B = ea
	goto e
t:
	C = be
	goto f
s:
	eN = *(*float64)(unsafe.Add(a, _consts[166]))
	eO = *(*float64)(unsafe.Add(a, _consts[167]))
	bB = base.F64_mul(eO, base.F64_promote_f32(f))
	bC = *(*float64)(unsafe.Add(a, _consts[168]))
	bD = base.F64_add(bB, bC)
	L = base.F64_sub(bB, base.F64_sub(bD, bC))
	eP = *(*float64)(unsafe.Add(a, _consts[169]))
	eQ = *(*float64)(unsafe.Add(a, _consts[170]))
	b0 = base.I64_reinterpret_f64(bD)
	fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b0)&31<<3)+uint32(_consts[171])))
	be = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eN, L), eP), base.F64_mul(L, L)), base.F64_add(base.F64_mul(eQ, L), float64(1))), base.F64_reinterpret_i64(b0<<47+fk)))
	goto t
ao:
	C = base.F32_add(f, f)
	goto f
ap:
	ed = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	C = ed
	goto f
v:
	D = bf
	goto g
u:
	eR = *(*float64)(unsafe.Add(a, _consts[166]))
	eS = *(*float64)(unsafe.Add(a, _consts[167]))
	bE = base.F64_mul(eS, base.F64_promote_f32(g))
	bF = *(*float64)(unsafe.Add(a, _consts[168]))
	bG = base.F64_add(bE, bF)
	N = base.F64_sub(bE, base.F64_sub(bG, bF))
	eT = *(*float64)(unsafe.Add(a, _consts[169]))
	eU = *(*float64)(unsafe.Add(a, _consts[170]))
	b1 = base.I64_reinterpret_f64(bG)
	fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b1)&31<<3)+uint32(_consts[171])))
	bf = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eR, N), eT), base.F64_mul(N, N)), base.F64_add(base.F64_mul(eU, N), float64(1))), base.F64_reinterpret_i64(b1<<47+fl)))
	goto v
as:
	D = base.F32_add(g, g)
	goto g
at:
	eg = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	D = eg
	goto g
au:
	aD = X
	r = aC
ay:
	ei = *(*float32)(unsafe.Add(a, uint32(r)))
	h = base.F32_neg(ei)
	aE = int32(uint32(base.I32_reinterpret_f32(h))>>20) & 2047
	if uint32(aE) < 1067 {
		goto y
	}
	if base.F32_eq(h, math.Float32frombits(uint32(0xff800000))) != 0 {
		bg = float32(0)
		goto z
	}
	if 2040 <= uint32(aE) {
		goto az
	}
	if base.F32_gt(h, float32(88.72283)) != 0 {
		goto aA
	}
	if base.F32_lt(h, float32(-103.97208)) == 0 {
		goto y
	}
	ek = Fn27904(m, float32(2.524355e-29))
	a = m.M
	E = ek
i:
	bh = float32(1)
	*(*float32)(unsafe.Add(a, uint32(r))) = base.F32_div(float32(1), base.F32_add(E, bh))
	aF = r + 4
	el = *(*float32)(unsafe.Add(a, uint32(aF)))
	i = base.F32_neg(el)
	aG = int32(uint32(base.I32_reinterpret_f32(i))>>20) & 2047
	if uint32(aG) < 1067 {
		goto A
	}
	if base.F32_eq(i, math.Float32frombits(uint32(0xff800000))) != 0 {
		bi = float32(0)
		goto B
	}
	if 2040 <= uint32(aG) {
		goto aB
	}
	if base.F32_gt(i, float32(88.72283)) != 0 {
		goto aC
	}
	if base.F32_lt(i, float32(-103.97208)) == 0 {
		goto A
	}
	en = Fn27904(m, float32(2.524355e-29))
	a = m.M
	F = en
j:
	*(*float32)(unsafe.Add(a, uint32(aF))) = base.F32_div(bh, base.F32_add(F, float32(1)))
	Y = aD + 2
	if l0&2147483646 != Y {
		aD = Y
		r = r + 8
		goto ay
	}
	if l0&1 == 0 {
		goto m
	}
	aH = Y
	goto av
z:
	E = bg
	goto i
y:
	eV = *(*float64)(unsafe.Add(a, _consts[166]))
	eW = *(*float64)(unsafe.Add(a, _consts[167]))
	bH = base.F64_mul(eW, base.F64_promote_f32(h))
	bI = *(*float64)(unsafe.Add(a, _consts[168]))
	bJ = base.F64_add(bH, bI)
	O = base.F64_sub(bH, base.F64_sub(bJ, bI))
	eX = *(*float64)(unsafe.Add(a, _consts[169]))
	eY = *(*float64)(unsafe.Add(a, _consts[170]))
	b2 = base.I64_reinterpret_f64(bJ)
	fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b2)&31<<3)+uint32(_consts[171])))
	bg = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eV, O), eX), base.F64_mul(O, O)), base.F64_add(base.F64_mul(eY, O), float64(1))), base.F64_reinterpret_i64(b2<<47+fm)))
	goto z
az:
	E = base.F32_add(h, h)
	goto i
aA:
	ej = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	E = ej
	goto i
B:
	F = bi
	goto j
A:
	eZ = *(*float64)(unsafe.Add(a, _consts[166]))
	e0 = *(*float64)(unsafe.Add(a, _consts[167]))
	bK = base.F64_mul(e0, base.F64_promote_f32(i))
	bL = *(*float64)(unsafe.Add(a, _consts[168]))
	bM = base.F64_add(bK, bL)
	P = base.F64_sub(bK, base.F64_sub(bM, bL))
	e1 = *(*float64)(unsafe.Add(a, _consts[169]))
	e2 = *(*float64)(unsafe.Add(a, _consts[170]))
	b3 = base.I64_reinterpret_f64(bM)
	fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b3)&31<<3)+uint32(_consts[171])))
	bi = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eZ, P), e1), base.F64_mul(P, P)), base.F64_add(base.F64_mul(e2, P), float64(1))), base.F64_reinterpret_i64(b3<<47+fn)))
	goto B
aB:
	F = base.F32_add(i, i)
	goto j
aC:
	em = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	F = em
	goto j
x:
	G = bj
	goto h
w:
	e3 = *(*float64)(unsafe.Add(a, _consts[166]))
	e4 = *(*float64)(unsafe.Add(a, _consts[167]))
	bN = base.F64_mul(e4, base.F64_promote_f32(j))
	bO = *(*float64)(unsafe.Add(a, _consts[168]))
	bP = base.F64_add(bN, bO)
	Q = base.F64_sub(bN, base.F64_sub(bP, bO))
	e5 = *(*float64)(unsafe.Add(a, _consts[169]))
	e6 = *(*float64)(unsafe.Add(a, _consts[170]))
	b4 = base.I64_reinterpret_f64(bP)
	fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b4)&31<<3)+uint32(_consts[171])))
	bj = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(e3, Q), e5), base.F64_mul(Q, Q)), base.F64_add(base.F64_mul(e6, Q), float64(1))), base.F64_reinterpret_i64(b4<<47+fo)))
	goto x
aw:
	G = base.F32_add(j, j)
	goto h
ax:
	ep = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	G = ep
	goto h
N:
	aa = Z
	ab = 0
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bk = m.T0[c7].(func(*base.Module, int32, int32) float32)(m, b+32, ab)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = base.F32_abs(bk)
	y = base.I32_reinterpret_f32(c)
	if 1057791829 <= uint32(y) {
		goto aE
	}
	if 1048757625 <= uint32(y) {
		goto aF
	}
	if uint32(y) < 8388608 {
		o = c
		goto b
	}
	bn = Fn27924(m, base.F32_mul(c, float32(-2)))
	a = m.M
	o = base.F32_div(base.F32_neg(bn), base.F32_add(bn, float32(2)))
b:
	if base.I32_reinterpret_f32(bk) < 0 {
		goto aG
	}
	bo = o
aH:
	*(*float32)(unsafe.Add(a, uint32(c8+aa))) = bo
	aK = ab + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aK < c9 {
		aa = aa + 4
		ab = aK
		goto aD
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aL = da
	goto O
aE:
	if !(1092616193 <= uint32(y)) {
		bl = float32(2)
		er = Fn27924(m, base.F32_add(c, c))
		a = m.M
		o = base.F32_sub(float32(1), base.F32_div(bl, base.F32_add(er, bl)))
		goto b
	}
	o = base.F32_add(base.F32_div(float32(0), c), float32(1))
	goto b
aF:
	bm = Fn27924(m, base.F32_add(c, c))
	a = m.M
	o = base.F32_div(bm, base.F32_add(bm, float32(2)))
	goto b
aG:
	bo = base.F32_neg(o)
	goto aH
P:
	aP = aO
	s = aN
aI:
	es = *(*float32)(unsafe.Add(a, uint32(s)))
	k = base.F32_neg(es)
	aQ = int32(uint32(base.I32_reinterpret_f32(k))>>20) & 2047
	if uint32(aQ) < 1067 {
		goto C
	}
	if base.F32_eq(k, math.Float32frombits(uint32(0xff800000))) != 0 {
		bp = float32(0)
		goto D
	}
	if 2040 <= uint32(aQ) {
		goto aJ
	}
	if base.F32_gt(k, float32(88.72283)) != 0 {
		goto aK
	}
	if base.F32_lt(k, float32(-103.97208)) == 0 {
		goto C
	}
	eu = Fn27904(m, float32(2.524355e-29))
	a = m.M
	H = eu
k:
	bq = float32(1)
	*(*float32)(unsafe.Add(a, uint32(s))) = base.F32_div(float32(1), base.F32_add(H, bq))
	aR = s + 4
	ev = *(*float32)(unsafe.Add(a, uint32(aR)))
	l = base.F32_neg(ev)
	aS = int32(uint32(base.I32_reinterpret_f32(l))>>20) & 2047
	if uint32(aS) < 1067 {
		goto E
	}
	if base.F32_eq(l, math.Float32frombits(uint32(0xff800000))) != 0 {
		br = float32(0)
		goto F
	}
	if 2040 <= uint32(aS) {
		goto aL
	}
	if base.F32_gt(l, float32(88.72283)) != 0 {
		goto aM
	}
	if base.F32_lt(l, float32(-103.97208)) == 0 {
		goto E
	}
	ex = Fn27904(m, float32(2.524355e-29))
	a = m.M
	I = ex
l:
	*(*float32)(unsafe.Add(a, uint32(aR))) = base.F32_div(bq, base.F32_add(I, float32(1)))
	ac = aP + 2
	if l0&2147483646 != ac {
		aP = ac
		s = s + 8
		goto aI
	}
	if l0&1 == 0 {
		goto n
	}
	aT = ac
	goto Q
D:
	H = bp
	goto k
C:
	e7 = *(*float64)(unsafe.Add(a, _consts[166]))
	e8 = *(*float64)(unsafe.Add(a, _consts[167]))
	bQ = base.F64_mul(e8, base.F64_promote_f32(k))
	bR = *(*float64)(unsafe.Add(a, _consts[168]))
	bS = base.F64_add(bQ, bR)
	R = base.F64_sub(bQ, base.F64_sub(bS, bR))
	e9 = *(*float64)(unsafe.Add(a, _consts[169]))
	fa = *(*float64)(unsafe.Add(a, _consts[170]))
	b5 = base.I64_reinterpret_f64(bS)
	fp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b5)&31<<3)+uint32(_consts[171])))
	bp = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(e7, R), e9), base.F64_mul(R, R)), base.F64_add(base.F64_mul(fa, R), float64(1))), base.F64_reinterpret_i64(b5<<47+fp)))
	goto D
aJ:
	H = base.F32_add(k, k)
	goto k
aK:
	et = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	H = et
	goto k
F:
	I = br
	goto l
E:
	fb = *(*float64)(unsafe.Add(a, _consts[166]))
	fc = *(*float64)(unsafe.Add(a, _consts[167]))
	bT = base.F64_mul(fc, base.F64_promote_f32(l))
	bU = *(*float64)(unsafe.Add(a, _consts[168]))
	bV = base.F64_add(bT, bU)
	S = base.F64_sub(bT, base.F64_sub(bV, bU))
	fd = *(*float64)(unsafe.Add(a, _consts[169]))
	fe = *(*float64)(unsafe.Add(a, _consts[170]))
	b6 = base.I64_reinterpret_f64(bV)
	fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b6)&31<<3)+uint32(_consts[171])))
	br = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(fb, S), fd), base.F64_mul(S, S)), base.F64_add(base.F64_mul(fe, S), float64(1))), base.F64_reinterpret_i64(b6<<47+fq)))
	goto F
aL:
	I = base.F32_add(l, l)
	goto l
aM:
	ew = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	I = ew
	goto l
p:
	J = bs
	goto d
o:
	ff = *(*float64)(unsafe.Add(a, _consts[166]))
	fg = *(*float64)(unsafe.Add(a, _consts[167]))
	bW = base.F64_mul(fg, base.F64_promote_f32(n))
	bX = *(*float64)(unsafe.Add(a, _consts[168]))
	bY = base.F64_add(bW, bX)
	T = base.F64_sub(bW, base.F64_sub(bY, bX))
	fh = *(*float64)(unsafe.Add(a, _consts[169]))
	fi = *(*float64)(unsafe.Add(a, _consts[170]))
	b7 = base.I64_reinterpret_f64(bY)
	fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b7)&31<<3)+uint32(_consts[171])))
	bs = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(ff, T), fh), base.F64_mul(T, T)), base.F64_add(base.F64_mul(fi, T), float64(1))), base.F64_reinterpret_i64(b7<<47+fr)))
	goto p
R:
	J = base.F32_add(n, n)
	goto d
S:
	ez = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	J = ez
	goto d
T:
	aX = 0
	ad = aX
	ae = aX
aN:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	eB = m.T0[dk].(func(*base.Module, int32, int32) float32)(m, b+32, ae)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aY = dl + ad
	eC = *(*float32)(unsafe.Add(a, uint32(aY)))
	*(*float32)(unsafe.Add(a, uint32(aY))) = base.F32_mul(eB, eC)
	aZ = ae + 1
	dm = *(*int32)(unsafe.Add(a, uint32(l6)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, l6)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if aZ < do {
		ad = ad + 4
		ae = aZ
		goto aN
	}
	goto U
V:
	a3 = 0
	z = a3
	af = a3
aO:
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+12))
	eD = m.T0[dv].(func(*base.Module, int32, int32) float32)(m, b+16, z)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(b)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	eE = m.T0[dx].(func(*base.Module, int32, int32) float32)(m, b, z)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	a4 = dy + af
	eF = *(*float32)(unsafe.Add(a, uint32(a4)))
	*(*float32)(unsafe.Add(a, uint32(a4))) = base.F32_add(base.F32_mul(eD, eE), eF)
	a5 = z + 1
	dz = *(*int32)(unsafe.Add(a, uint32(l6)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, l6)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if a5 < dB {
		z = a5
		af = af + 4
		goto aO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = dD
	goto W
X:
	a7 = 0
	ag = a7
	ah = a7
aP:
	dK = *(*int32)(unsafe.Add(a, uint32(l6)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bt = m.T0[dL].(func(*base.Module, int32, int32) float32)(m, l6, ah)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	d = base.F32_abs(bt)
	A = base.I32_reinterpret_f32(d)
	if 1057791829 <= uint32(A) {
		goto aQ
	}
	if 1048757625 <= uint32(A) {
		goto aR
	}
	if uint32(A) < 8388608 {
		p = d
		goto c
	}
	bw = Fn27924(m, base.F32_mul(d, float32(-2)))
	a = m.M
	p = base.F32_div(base.F32_neg(bw), base.F32_add(bw, float32(2)))
c:
	if base.I32_reinterpret_f32(bt) < 0 {
		goto aS
	}
	bx = p
aT:
	*(*float32)(unsafe.Add(a, uint32(dM+ag))) = bx
	a8 = ah + 1
	dN = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if a8 < dN {
		ag = ag + 4
		ah = a8
		goto aP
	}
	goto Y
aQ:
	if !(1092616193 <= uint32(A)) {
		bu = float32(2)
		eG = Fn27924(m, base.F32_add(d, d))
		a = m.M
		p = base.F32_sub(float32(1), base.F32_div(bu, base.F32_add(eG, bu)))
		goto c
	}
	p = base.F32_add(base.F32_div(float32(0), d), float32(1))
	goto c
aR:
	bv = Fn27924(m, base.F32_add(d, d))
	a = m.M
	p = base.F32_div(bv, base.F32_add(bv, float32(2)))
	goto c
aS:
	bx = base.F32_neg(p)
	goto aT
Z:
	aj = ai
	ak = 0
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	eH = m.T0[dU].(func(*base.Module, int32, int32) float32)(m, b+32, ak)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	a9 = dV + aj
	eI = *(*float32)(unsafe.Add(a, uint32(a9)))
	*(*float32)(unsafe.Add(a, uint32(a9))) = base.F32_mul(eH, eI)
	ba = ak + 1
	dW = *(*int32)(unsafe.Add(a, uint32(l5)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	dY = m.T0[dX].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if ba < dY {
		aj = aj + 4
		ak = ba
		goto aU
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bb = d0
	goto aa
}
func Fn26212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, bl, i, O, y, b, D, u, ak, bm, bn, bo, bp, bq, br, bs int32
	var P, Q, R, E, n, l, t, p, j, q, bt, e, r, bu, bv, bw int32
	var bx, al, by, am, an, ao, S, bz, T, ap, w, bA, k, o, aq, bB int32
	var ar, bC, as, bD, bE, bF, at, bG, au, bH, bI, bJ, bK, av, aw, ax int32
	var v, ay, az, U, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, V, bL int32
	var aK, aL, bM, bN, W, aM, f, d, g, h, aN, bO, aO, bP, bQ, X int32
	var Y, bR, aP, aQ, bS, aR, F, bT, aS, Z, aT, aU, bU, bV, bW, bX int32
	var aa, aV, aW, aX, z, bY, A, ab, aY, bZ, c, b0, ac, aZ, a0, a1 int32
	var a2, b1, a3, B, a4, ad, a5, ae, s, a6, af, ag, G, a7, H, C int32
	var a8, b2, a9, b3, b4, ba, b5, I, b6, bb, b7, b8, bc, b9, ca, cb int32
	var cc, cd, bd, ce, be, cf, ah, J, ai, bf, bg, bh, aj, cg, ch, ci int32
	var cj, bi, ck, bj, cl, cm, cn, co, bk, cp, cq, cr, cs, K, L, N int32
	x = 0
	bl = m.G0
	i = bl - 16
	m.G0 = i
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(y)+8))
	D = b + 48
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm == x {
		goto v
	}
	P = x
	Q = x
	R = 1
l:
	E = R
	n = O
	l = ak
	t = P
	p = Q
	j = y
h:
	switch E {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ay = v - 33
	if 93 < uint32((t+223)&254) {
		goto m
	}
	if 93 < uint32(ay&255) {
		goto m
	}
	az = n + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = az
	U = t<<8 | v
	switch p - 4 {
	case 0:
		goto y
	default:
		V = U
	case 3:
		goto z
	}
A:
	bL = int32(uint32(V) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bL)
	aK = V
B:
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aK)
	aL = 2
	bM = *(*int32)(unsafe.Add(a, uint32(b+base.I32_extend8_s(p)<<(uint(aL)%32))))
	bN = Fn26355(m, bM, i+14, aL)
	a = m.M
	f = U
	d = bN
	g = az
	h = p
a:
	if uint32(d) <= 65533 {
		goto C
	}
	if 65536 <= uint32(d) {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 256 <= uint32(f) {
		goto E
	}
	aV = 1
	aW = f
F:
	*(*uint8)(unsafe.Add(a, uint32(aa)+37)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(aa)+36)) = uint8(aV)
	if d == 65534 {
		goto G
	}
	aX = 12
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aX
	z = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
I:
	m.G0 = i + 16
	return
J:
	P = bs
	Q = br
	R = 2
	goto l
v:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+36)))
	if bn != 1 {
		goto n
	}
	if uint32(u) <= uint32(O) {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if !(uint32(bo) <= uint32(ak)) {
		bp = 0
		*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(bp)
		bq = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
		br = int32(*(*uint8)(unsafe.Add(a, uint32(D+bq))))
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+37)))
		goto J
	}
n:
	P = x
	Q = x
	R = 0
	goto l
f:
	E = 0
	n = K
	l = L
	p = N
	goto h
x:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	A = i + 8
	ab = 0
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(u) <= uint32(aY) {
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ac = aY
	aZ = b0
K:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(j)+36)))
	b1 = a2 + a0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(a2+(j+37)))) = uint8(a1)
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(a1)+uint32(_consts[172]))))
	if a3 == 0 {
		goto L
	}
	B = aZ<<5 + a3
	a4 = 0
	ad = 74
	a5 = a4
	ae = a4
M:
	s = (ad + ae) >> 1
	if s == a5 {
		H = ab
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[173])))
	if a6 <= B {
		goto N
	}
	af = s
	ag = ae
O:
	if af != ag {
		ad = af
		a5 = s
		ae = ag
		goto M
	}
	H = ab
i:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
P:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(j)+36)))
	if ah < 2 {
		goto d
	}
	J = base.I32_extend8_s(ah - bZ)
	ai = base.I32_extend8_s(ah - 1)
	if ai <= J {
		goto Q
	}
	bf = J - ai
	*(*uint8)(unsafe.Add(a, uint32(j)+254)) = uint8(bf)
	bg = 0
	bh = bg - base.I32_extend8_s(bf)
	if bh == bg {
		aj = J
		goto o
	}
	base.MemoryCopy(m, j+222, j+38, bh)
	aj = J
o:
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(cg)
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ch - aj
d:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ci != 0 {
		goto R
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ck == 0 {
		goto S
	}
	bj = bi
T:
	if 0 < bj {
		goto j
	}
U:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cm == 0 {
		goto V
	}
W:
	co = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = co
	L = l
	N = p
	goto f
w:
	if uint32(u) <= uint32(n) {
		z = n
		goto e
	}
	q = n
X:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) < uint32(bt) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	z = q
	goto e
Z:
	z = u
	goto e
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aw)
	ax = q + 1
	if ax != u {
		q = ax
		goto X
	}
	goto Z
Y:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = base.I32_extend8_s(e)
	switch e - 10 {
	case 0, 3:
		goto aa
	default:
	case 4:
		goto ab
	case 5:
		goto ac
	case 17:
		goto ad
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(bz)
	T = q + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	ap = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(D+ap))))
	if 62 < uint32((r+95)&255) {
		k = w
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bA != 4 {
		k = w
		goto k
	}
	if w&252 != 4 {
		goto ae
	}
	k = w
k:
	o = q + 1
	switch k {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	default:
	case 8:
		goto aj
	}
	if uint32(o) < uint32(u) {
		goto ak
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bH)+37)) = uint8(r)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+36)) = uint8(bJ)
	z = o
	goto e
al:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(bK)
	av = q + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	f = 15
	d = 65535
	g = av
	h = p
	goto a
aj:
	if 63 <= uint32((r-33)&255) {
		goto am
	}
	au = e + 65344
an:
	f = e
	d = au
	g = o
	h = k
	goto a
ai:
	if r < 0 {
		f = e
		d = 65535
		g = o
		h = k
		goto a
	}
	if uint32(r) < 92 {
		goto ao
	}
	if e != 126 {
		goto ap
	}
	f = e
	d = 8254
	g = o
	h = k
	goto a
ah:
	if 0 <= r {
		goto aq
	}
	at = 65535
ar:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bG)
	f = e
	d = at
	g = o
	h = k
	goto a
ag:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bC)
	if r < 0 {
		goto as
	}
	as = e | 128
at:
	f = e
	d = as
	g = o
	h = k
	goto a
af:
	if r < 0 {
		goto au
	}
	ar = e
av:
	f = e
	d = ar
	g = o
	h = k
	goto a
ae:
	aq = e + 65216
	if ap < 2 {
		goto aw
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bB)
	f = e
	d = aq
	g = T
	h = w
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch am {
	case 0, 3:
		ao = am
		goto ax
	default:
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
	ao = an
ax:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(S)
	k = ao
	goto k
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 1
	n = q
	j = by
	goto h
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bv == 3 {
		goto ay
	}
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(bx)
	al = q + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	f = 14
	d = 65535
	g = al
	h = p
	goto a
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bu != 3 {
		goto al
	}
	aw = 0
	goto p
ay:
	bw = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(bw)
	aw = 1
	goto p
aw:
	f = e
	d = aq
	g = T
	h = w
	goto a
au:
	ar = 65535
	goto av
as:
	as = 65535
	goto at
aq:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+36))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE+(r|128)&255<<2))))
	at = bF
	goto ar
ao:
	f = e
	d = e
	g = o
	h = k
	goto a
ap:
	if e == 92 {
		f = e
		d = 165
		g = o
		h = k
		goto a
	}
	f = e
	d = e
	g = o
	h = k
	goto a
am:
	au = 65535
	goto an
ak:
	E = 2
	n = o
	t = e
	p = k
	goto h
m:
	W = 65535
	if uint32(ay&255) < 94 {
		goto az
	}
	if 31 < uint32(v) {
		goto q
	}
	if int32(1)<<(uint(v)%32)&134266880 == 0 {
		goto q
	}
	f = t
	d = W
	g = n
	h = p
	goto a
z:
	V = U + 32896
	goto A
y:
	aA = 1
	aB = t & aA
	aC = aB + t
	aD = aC & 255
	aE = int32(uint32(aD) >> (uint(aA) % 32))
	aF = 0
	if aF <= base.I32_extend8_s(aC) {
		goto aA
	}
	aG = aF
aB:
	if uint32(aD) < 96 {
		goto aC
	}
	aH = aG
aD:
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(aH)
	if uint32(v) < 96 {
		goto aE
	}
	aI = 32
aF:
	if aB != 0 {
		goto aG
	}
	aJ = 126
aH:
	aK = v + aJ
	goto B
aA:
	aG = aE - 80
	goto aB
aC:
	aH = aE + 112
	goto aD
aE:
	aI = 31
	goto aF
aG:
	aJ = aI
	goto aH
az:
	f = t
	d = W
	g = n
	h = p
	goto a
q:
	aM = n + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aM
	f = t<<8 | v + 65536
	d = W
	g = aM
	h = p
	goto a
C:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aN != 0 {
		goto aI
	}
aJ:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(d)
	K = g
	L = l + 2
	N = h
	goto f
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < 256 {
		goto aK
	}
	aO = -2
aL:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aN+(l-bO)<<1))) = aO + g - bP
	goto aJ
aK:
	aO = -1
	goto aL
D:
	bQ = int32(uint32(d+67043328)>>10) - 10240
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bQ)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == 0 {
		goto aM
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < 256 {
		goto aN
	}
	aQ = -2
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = aQ + g - bS
	*(*int32)(unsafe.Add(a, uint32(X+(l-aP)<<1))) = aR
	F = l + 2
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(F) < uint32(bT) {
		goto aP
	}
	aS = F
aQ:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = int32(*(*int8)(unsafe.Add(a, uint32(Z)+65)))
	aU = 1
	bU = aT + aU
	*(*uint8)(unsafe.Add(a, uint32(Z)+65)) = uint8(bU)
	bV = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(Z+aT<<(uint(aU)%32)+116))) = uint16(bV)
	K = g
	L = aS
	N = h
	goto f
r:
	K = g
	L = l + 4
	N = h
	goto f
aP:
	bX = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(X+(F-aP)<<1))) = aR
	goto r
aR:
	bW = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bW)
	goto r
aM:
	Y = l + 2
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Y) < uint32(bR) {
		goto aR
	}
	aS = Y
	goto aQ
aN:
	aQ = -1
	goto aO
E:
	*(*uint8)(unsafe.Add(a, uint32(aa)+38)) = uint8(f)
	aV = 2
	aW = int32(uint32(f) >> 8)
	goto F
G:
	aX = 10
	goto H
s:
	switch int32(-1) {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[174]))))
	a8 = base.I32_extend8_s(C)
	switch C - 1 {
	case 0, 1:
		goto aU
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto aV
	case 15:
		goto aW
	default:
	}
	if C == 255 {
		goto c
	}
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bd = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<(uint(bd)%32))+uint32(_consts[175]))))
	if int32(uint32(ce)>>(uint(a8)%32))&bd == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(C)
b:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if be <= 0 {
		goto aX
	}
	switch be - 18 {
	case 0:
		goto P
	case 1:
		goto t
	default:
		goto d
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto s
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	if G == 0 {
		goto d
	}
	if G == 255 {
		goto g
	}
	goto s
a0:
	H = B
	goto i
L:
	H = ab
	goto i
a1:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[176]))))
	if uint32(G-1) < 2 {
		goto aY
	}
	if G != 255 {
		goto a2
	}
	goto a0
N:
	if B <= a6 {
		goto a1
	}
	af = ad
	ag = s
	goto O
a2:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(u) <= uint32(a7) {
		goto aZ
	}
	ac = a7
	aZ = B
	goto K
t:
	*(*int32)(unsafe.Add(a, uint32(j)+256)) = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 19
	goto t
aS:
	if s != 48 {
		goto c
	}
	goto b
aT:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[177]))))
	switch I - 1 {
	case 0, 32:
		goto u
	case 1:
		goto a3
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto a4
	case 15:
		goto a5
	case 16:
		goto a6
	case 33:
		goto a7
	default:
	}
	if I == 255 {
		goto c
	}
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cc == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+51)) = uint8(I)
	goto b
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ba = 1
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<(uint(ba)%32))+uint32(_consts[175]))))
	if int32(uint32(b5)>>(uint(a8)%32))&ba == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(C)
	goto b
aW:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if b2 == 0 {
		goto g
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if a9 <= 1 {
		goto a8
	}
a9:
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(b3)
	goto b
a8:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(a9)
	goto a9
a7:
	cb = 34
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(cb)
	goto b
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(I)
	goto b
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ca == 0 {
		goto c
	}
	goto u
a6:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if b8 == 0 {
		goto g
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if bc <= 1 {
		goto ba
	}
bb:
	b9 = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(b9)
	goto b
a5:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if b6 == 0 {
		goto g
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if bb <= 1 {
		goto bc
	}
bd:
	b7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(b7)
	goto b
bc:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(bb)
	goto bd
ba:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(bc)
	goto bb
aX:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(cf)
	goto d
Q:
	aj = ai
	goto o
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	cr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cs)
	goto I
be:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bk)+256)) = 2
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cq = bY + (cp - n)
	*(*uint8)(unsafe.Add(a, uint32(bk)+36)) = uint8(cq)
	goto j
S:
	if 0 < bi {
		goto j
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if cl != 0 {
		goto be
	}
	goto U
R:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = cj
	goto T
V:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cn)
	goto W
}
func Fn26322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, h, aG, a1, a2, ck, aa, a3, k, cl, a4, a5, a6, a7, aH, a8 int32
	var a9, aI, x, aJ, l, aK, f, i, N, ab, ac, aL, ba, bb, bc, aM int32
	var ad, O, y, z, P, A, Q, R, aN, bd, aO, ae, be, bf, bg, bh int32
	var af, ag, ah, ai, aj, ak, s, al, am, an, ao, cm, ap, aP, aq, bi int32
	var bj, ar, bk, bl, bm, bn, bo, bp, bq, br, bs, n, o, bt, bu, aQ int32
	var S, T, d, b, as, at, bv, j, p, U, e, c, t, B, bw, q int32
	var V, u, bx, C, r, g, v, by, bz, bA, au, bB, W, bC, bD, bE int32
	var bF, w, bG, X, D, bH, bI, aR, bJ, bK, aS, aT, bL, Y, cn, aU int32
	var bM, aV, av, aW, bN, bO, aX, bP, aw, co, bQ, bR, cp, bS, bT, bU int32
	var bV, bW, bX, bY, ax, bZ, b0, b1, b2, aY, b3, b4, aZ, Z, cq, b5 int32
	var cr, cs, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ay, az int32
	var aA, aB, aC, aD, aE, aF, E, F, G, H, I, J, K, a0, ct, ci int32
	var cj int32
	_ = ct
	L = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = h + 37
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if a1 != 0 {
		goto r
	}
	a2 = 64
s:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+36)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	a6 = a5 & 3
	if a6 == 0 {
		goto t
	}
	if a4 <= 0 {
		goto u
	}
	a7 = -1
	if uint32(a3) < uint32(aa) {
		goto v
	}
	aH = a7
f:
	a8 = aH
	a9 = 0
w:
	aI = a9
	x = cl
	aJ = a8
	l = ck
	aK = L
	f = a3
	i = a2
	N = L
	ab = a4
	ac = a6
	aL = L
	ba = aa
	bb = a5
g:
	if aI == 0 {
		goto x
	}
	s = x
	al = ab
	am = ac
	an = bb >> 2
y:
	if uint32(k) <= uint32(s) {
		E = s
		F = l
		G = f
		H = i
		I = al
		J = am
		K = an
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(aG+base.I32_extend8_s(al)))) = uint8(ao)
	if uint32(ao) <= 32 {
		goto z
	}
	ap = ao - 13
A:
	aP = am - 1
	switch aP {
	case 0:
		aq = ap
		goto h
	case 1:
		goto B
	default:
	}
	aq = ap * 59049
h:
	bi = al + 1
	if aq < 0 {
		goto C
	}
	bj = s + 1
	ar = aq + an
	if aP != 0 {
		s = bj
		al = bi
		am = aP
		an = ar
		goto y
	}
	bk = 0
	bl = i + ar
	if 1114111 < uint32(bl) {
		goto D
	}
	bm = 1
	bn = bj
	bo = l
	bp = bl
	bq = f
	br = i
	bs = N + ac
	n = 0
	o = bk
	bt = f
	bu = ar
E:
	aQ = bm
	S = bn
	T = aJ
	d = bo
	b = bp
	as = bq
	at = br
	bv = bs
	j = bt
	p = bu
i:
	if aQ == 0 {
		goto F
	}
	if 4294924444 <= uint32(b-55204) {
		goto G
	}
	aZ = b&2147483520 | 64
	if 65535 < uint32(b) {
		goto H
	}
	Z = aZ
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(b)
	cf = d + 4
	cg = j + 2
	ch = Z
I:
	aQ = 0
	d = cf
	as = cg
	at = ch
	goto i
r:
	a2 = a1
	goto s
v:
	a8 = a7
	a9 = 1
	goto w
t:
	aH = L
	goto f
u:
	aH = L
	goto f
a:
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = base.B2i32(a0 == 12)
	if a0 == 12 {
		goto J
	}
	ci = K<<2 | J
K:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ci
	if a0 == 12 {
		goto L
	}
	cj = H
M:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cj
	return
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	E = az
	F = aA
	G = aB
	H = aC
	I = aD
	J = aE
	K = aF
	goto a
c:
	goto N
x:
	bc = (ba - f) >> 1
	aM = k - x
	if bc < aM {
		goto O
	}
	ad = aM
P:
	if ad <= 0 {
		af = x
		ag = l
		ah = f
		ai = i
		aj = N
		ak = ad
		goto e
	}
	O = x
	y = l
	z = f
	P = i
	A = N
	Q = ad
Q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if 0 <= base.I32_extend8_s(R-80) {
		goto R
	}
	if 32 < uint32(R) {
		af = O
		ag = y
		ah = z
		ai = P
		aj = A
		ak = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(R)
	if R != 32 {
		goto S
	}
	bd = P
T:
	aO = bd
U:
	ae = 1
	be = O + ae
	bf = z + 2
	bg = y + 4
	bh = A + ae
	if ae < Q {
		O = be
		y = bg
		z = bf
		P = aO
		A = bh
		Q = Q - ae
		goto Q
	}
	af = be
	ag = bg
	ah = bf
	ai = aO
	aj = bh
	ak = 0
e:
	bm = 0
	bn = af
	bo = ag
	bp = aK
	bq = ah
	br = ai
	bs = aj
	n = ab
	o = ak
	bt = aL
	bu = aM
	goto E
O:
	ad = bc
	goto P
R:
	aN = R + P - 144
	if 12287 < aN {
		af = O
		ag = y
		ah = z
		ai = P
		aj = A
		ak = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aN)
	aO = aN&-128 | 64
	goto U
S:
	bd = 64
	goto T
D:
	ay = 12
	az = s + 1
	aA = l
	aB = f
	aC = i
	aD = 0
	aE = bk
	aF = ar
	goto c
C:
	ay = 12
	az = s + 1
	aA = l
	aB = f
	aC = i
	aD = bi
	aE = am
	aF = an
	goto c
z:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(ao)+uint32(_consts[178]))))
	ap = cm
	goto A
B:
	aq = ap * 243
	goto h
j:
	*(*uint8)(unsafe.Add(a, uint32(b8+h))) = uint8(ce)
	ay = b6
	az = b7
	aA = b9
	aB = ca
	aC = cb
	aD = cc
	aE = o
	aF = cd
	goto c
F:
	if uint32(k) <= uint32(S) {
		E = S
		F = d
		G = as
		H = at
		I = n
		J = o
		K = p
		goto a
	}
	U = S
	e = d
	c = as
	t = at
	B = bv
V:
	if uint32(aa) <= uint32(c) {
		goto W
	}
	bw = 1
	q = U + bw
	V = B + bw
	u = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.I32_extend8_s(u-80) < 0 {
		goto X
	}
	bI = u
	aR = q
	bJ = V
	bK = t
	aS = V
	aT = B
	bL = t - 144
Y:
	Y = bL + bI&255
	if 12287 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = 0
	x = aR
	aJ = bJ
	l = e + 4
	aK = Y
	f = c + 2
	i = Y&-128 | 64
	N = aS
	ab = n
	ac = o
	aL = j
	ba = cn
	goto g
aa:
	E = ax
	F = b3
	G = b4
	H = aY
	I = n
	J = o
	K = p
	goto a
W:
	ay = 15
	az = U
	aA = e
	aB = c
	aC = t
	aD = n
	aE = o
	aF = p
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	b2 = bY & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b2)
	if b2 != 32 {
		goto ab
	}
	aY = b0
ac:
	b3 = e + 4
	b4 = c + 2
	if uint32(ax) < uint32(k) {
		U = ax
		e = b3
		c = b4
		t = aY
		B = b1
		goto V
	}
	goto aa
l:
	aQ = 1
	S = bS
	T = bT
	d = e
	b = bU
	as = c
	at = bV
	bv = bW
	j = c
	p = bX
	goto i
m:
	bN = aU & 255
	if 143 < uint32(bN) {
		goto ad
	}
	bO = -19504
ae:
	aX = bN*243 + bO
	bP = bM + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if 33 <= uint32(aw) {
		goto af
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(aw)+uint32(_consts[178]))))
	if int64(1)<<(uint(base.I64_extend_i32_u(aw))%64)&4496359297 != 0 {
		goto n
	}
	bQ = co
ag:
	bR = av + aX + bQ
	if 1114112 <= uint32(bR) {
		goto n
	}
	bS = bP
	bT = aV
	bU = bR
	bV = av
	bW = aV + 2
	bX = aX
	goto l
X:
	bx = u & 255
	if uint32(bx) < 33 {
		goto ah
	}
	if 213 < uint32((u-37)&255) {
		goto o
	}
	if uint32(k) <= uint32(q) {
		goto o
	}
	aU = u
	bM = U
	aV = B
	av = t
	aW = q
	goto m
ah:
	bY = u
	ax = q
	bZ = B
	b0 = t
	b1 = V
	goto k
o:
	if bx != 255 {
		goto ai
	}
	C = 64
	if uint32(k) <= uint32(q) {
		goto aj
	}
	r = q
	g = V
ak:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 0 <= base.I32_extend8_s(v-80) {
		goto al
	}
	bz = v & 255
	if uint32(bz) <= 32 {
		goto am
	}
	au = r + 1
	if 213 < uint32((v-37)&255) {
		goto p
	}
	if uint32(k) <= uint32(au) {
		goto p
	}
	aU = v
	bM = r
	aV = g
	av = C
	aW = r + 1
	goto m
q:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(W)
	w = W & 255
	if 80 <= uint32(w) {
		goto an
	}
	if 37 <= uint32(w) {
		goto ao
	}
	if W&255 == 33 {
		X = -14536567
		D = 3
		goto d
	}
	bG = w*59049 - 2195326
ap:
	X = bG
	D = 2
d:
	bH = 1
	aI = bH
	x = bF
	aJ = bC
	l = e
	aK = b
	f = c
	i = bD
	N = bE
	ab = bH
	ac = D
	aL = j
	bb = D | X<<2
	goto g
ai:
	W = u
	bC = B
	bD = t
	bE = V
	bF = q
	goto q
aj:
	E = q
	F = e
	G = c
	H = C
	I = n
	J = o
	K = p
	goto a
aq:
	bB = 1
	W = v
	bC = g
	bD = C
	bE = g + bB
	bF = r + bB
	goto q
al:
	by = 1
	bI = v
	aR = r + by
	bJ = g
	bK = C
	aS = g + by
	aT = g
	bL = -80
	goto Y
am:
	bA = 1
	bY = v
	ax = r + bA
	bZ = g
	b0 = C
	b1 = g + bA
	goto k
p:
	if bz != 255 {
		goto aq
	}
	if uint32(k) <= uint32(au) {
		E = au
		F = e
		G = c
		H = C
		I = n
		J = o
		K = p
		goto a
	}
	r = au
	g = g + 1
	goto ak
an:
	if uint32(w) <= 250 {
		goto ar
	}
	if W&255 == 254 {
		X = 187660
		D = 3
		goto d
	}
	bG = w*59049 - 14810786
	goto ap
ar:
	X = w*243 - 50480
	D = 1
	goto d
ao:
	X = w*243 - 19504
	D = 1
	goto d
Z:
	bS = aR
	bT = aT
	bU = Y
	bV = bK
	bW = aS
	bX = p
	goto l
ad:
	bO = -50480
	goto ae
n:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aU)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	b6 = 12
	b7 = bP
	b8 = 38
	b9 = e
	ca = c
	cb = av
	cc = 2
	cd = aX
	ce = cp
	goto j
af:
	bQ = aw - 13
	goto ag
ab:
	aY = 64
	goto ac
H:
	cq = int32(uint32(b)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cq)
	b5 = j + 2
	if uint32(b5) < uint32(aa) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	cs = b&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(h)+116)) = uint16(cs)
	b6 = 15
	b7 = S
	b8 = 65
	b9 = d + 4
	ca = b5
	cb = aZ
	cc = n
	cd = p
	ce = 1
	goto j
G:
	if uint32(b) < 12448 {
		Z = 12400
		goto b
	}
	if uint32(b-19968) < 20902 {
		Z = 30481
		goto b
	}
	if 44031 < uint32(b) {
		Z = 49617
		goto b
	}
	Z = b&65408 | 64
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	cr = b&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(cr)
	cf = d + 8
	cg = j + 4
	ch = aZ
	goto I
J:
	ci = 0
	goto K
L:
	cj = 64
	goto M
}
func Fn27371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var as, bM, b, bN, N, at, bO, aa, bP, ab, bQ, bR, bS, O, bT, ac int32
	var bU, bV, bW, P, bX, ad, bY, bZ, b0, au, b1, b2, Q, ae, av, b3 int32
	var b4, b5, aw, H, ax, b6, ay, az, aA, aB, aC, u, j, I, aD, R int32
	var b7, af, aE, aF, aG, aH, b8, aI, aJ, v, k, e, w, b9, aK, aL int32
	var aM, aN, aO, ca, aP, aQ, x, l, y, f, cb, aR, aS, aT, aU, aV int32
	var cc, aW, aX, z, n, A, g, cd, aY, aZ, a0, a1, a2, ce, a3, a4 int32
	var B, o, C, h, cf, a5, a6, a7, a8, a9, cg, ba, bb, p, J, q int32
	var i, ch, bc, bd, be, bf, ci, ag, bg, bh, bi, bj, K, r, bk, d int32
	var ah, cj, ck, cl, ai, D, aj, c, cm, cn, E, co, cp, S, cq, bl int32
	var cr, cs, bm, bn, ct, cu, cv, bo, cw, bp, bq, cx, cy, cz, br, cA int32
	var bs, cB, cC, cD, cE, cF, cG, cH, T, bt, L, cI, s, cJ, cK, cL int32
	var ak, F, cM, bu, bv, al, bw, bx, am, by, bz, bA, an, bB, t, G int32
	var U, bC, bD, bE, ao, bF, bG, ap, V, bH, aq, W, X, ar, bI, bJ int32
	var bK, bL, Y int32
	var Z int64
	_, _, _, _, _, _, _, _ = b1, b8, ca, cc, ce, cg, ci, cC
	as = 0
	bM = m.G0
	b = bM - 288
	m.G0 = b
	switch l0 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 5
b:
	Y = 0
g:
	m.G0 = b + 288
	return Y
y:
	*(*int32)(unsafe.Add(a, _consts[73])) = 28
	goto b
x:
	if uint32(l2-129) <= 4294967165 {
		goto z
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	Q = l1
	ae = as
A:
	av = b + 192 + ae
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 | (b4 | b5<<8)
	aw = ae + 4
	if aw != 32 {
		Q = Q + 2
		ae = aw
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ax = base.B2i32(H != 0)
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b6 != 0 {
		goto B
	}
	if H != 0 {
		goto C
	}
	aC = 2
D:
	u = aC
	j = ax
	I = as
	aD = 1
	R = -1
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b7 != 0 {
		goto F
	}
	aH = 1
	b8 = base.B2i32(j == -1)
	if j == -1 {
		goto G
	}
	aI = u + aH
H:
	if j == -1 {
		goto I
	}
	aJ = j
J:
	v = R
	k = aI
	e = aJ
	w = I
j:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b9 != 0 {
		goto K
	}
	aO = 1
	ca = base.B2i32(e == -1)
	if e == -1 {
		goto L
	}
	aP = k + aO
M:
	if e == -1 {
		goto N
	}
	aQ = e
O:
	x = v
	l = aP
	y = w
	f = aQ
k:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cb != 0 {
		goto P
	}
	aV = 1
	cc = base.B2i32(f == -1)
	if f == -1 {
		goto Q
	}
	aW = l + aV
R:
	if f == -1 {
		goto S
	}
	aX = f
T:
	z = x
	n = aW
	A = y
	g = aX
l:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cd != 0 {
		goto U
	}
	a2 = 1
	ce = base.B2i32(g == -1)
	if g == -1 {
		goto V
	}
	a3 = n + a2
W:
	if g == -1 {
		goto X
	}
	a4 = g
Y:
	B = z
	o = a3
	C = A
	h = a4
m:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cf != 0 {
		goto Z
	}
	a9 = 1
	cg = base.B2i32(h == -1)
	if h == -1 {
		goto aa
	}
	ba = o + a9
ab:
	if h == -1 {
		goto ac
	}
	bb = h
ad:
	p = B
	J = ba
	q = C
	i = bb
n:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ch != 0 {
		goto ae
	}
	bf = 1
	ci = base.B2i32(i == -1)
	if i == -1 {
		goto af
	}
	ag = J + bf
ag:
	bg = base.B2i32(p == -1) | base.B2i32(uint32(q) < uint32(ag))
	if bg != 0 {
		goto ah
	}
	bh = q
ai:
	if i == -1 {
		goto aj
	}
	bi = i
ak:
	if bg != 0 {
		goto al
	}
	bj = p
am:
	K = bj
	r = bh
o:
	if uint32(r) < 2 {
		goto an
	}
	bk = K
ao:
	if K != -1 {
		goto ap
	}
	d = K
aq:
	ah = d + r
	if d == -1 {
		goto p
	}
	if 0 < d {
		goto p
	}
	if 0 < ah {
		goto ar
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	cj = Fn27382(m, b+224, 8422386, b+176)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ai = cj + (b + 224)
q:
	D = 1
	aj = b + 192 | 4
	c = ai
as:
	if d == -1 {
		goto h
	}
	if D < d {
		goto h
	}
	if ah <= D {
		goto h
	}
	if D != d {
		T = c
		goto r
	}
	cm = 58
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cm)
	T = c + 1
r:
	bt = D + 1
	if bt != 8 {
		D = bt
		aj = aj + 4
		c = T
		goto as
	}
	L = T
at:
	if d == -1 {
		s = L
		goto s
	}
	if ah != 8 {
		s = L
		goto s
	}
	cI = 58
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cI)
	s = L + 1
s:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cJ)
	if l2 == -1 {
		ak = s
		goto t
	}
	if l2 == 128 {
		ak = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	cK = Fn27382(m, s, 8431328, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ak = cK + s
t:
	if uint32(l4) < uint32(ak-(b+224)) {
		goto au
	}
	F = b + 224
	if (F^l3)&3 != 0 {
		goto av
	}
	if F&3 == 0 {
		t = F
		G = l3
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bu)
	if bu == 0 {
		goto c
	}
	bv = l3 + 1
	al = b + 225
	if al&3 == 0 {
		goto aw
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(bw)
	if bw == 0 {
		goto c
	}
	bx = l3 + 2
	am = b + 226
	if am&3 == 0 {
		goto ax
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(by)
	if by == 0 {
		goto c
	}
	bz = 3
	bA = l3 + bz
	an = b + 227
	if an&bz == 0 {
		goto ay
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(bB)
	if bB == 0 {
		goto c
	}
	t = b + 228
	G = l3 + 4
e:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = -2139062144
	if (16843008-U|U)&bC != bC {
		aq = t
		W = U
		X = G
		goto u
	}
	bD = t
	bE = U
	ao = G
az:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bE
	bF = 4
	bG = ao + bF
	ap = bD + bF
	V = *(*int32)(unsafe.Add(a, uint32(ap)))
	bH = -2139062144
	if (16843008-V|V)&bH == bH {
		bD = ap
		bE = V
		ao = bG
		goto az
	}
	aq = ap
	W = V
	X = bG
u:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(W)
	if W&255 == 0 {
		goto c
	}
	ar = aq + 1
	bI = X
aA:
	bJ = 1
	bK = bI + bJ
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(bL)
	if bL != 0 {
		ar = ar + bJ
		bI = bK
		goto aA
	}
c:
	Y = l3
	goto g
w:
	if 32 < uint32(l2) {
		goto y
	}
	if uint32(l4) < 6 {
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	N = l3 + l4
	at = Fn27382(m, l3, 8433263, b - -64)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aa = l3 + at
	if uint32(N-aa) < 6 {
		goto d
	}
	if at != 0 {
		goto aB
	}
	ab = l3
aC:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = Fn27382(m, ab, 8433263, b+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	O = bR + ab
	if uint32(N-O) < 6 {
		goto d
	}
	if O != l3 {
		goto aD
	}
	ac = l3
aE:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = Fn27382(m, ac, 8433263, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	P = bV + ac
	if uint32(N-P) < 6 {
		goto d
	}
	if P != l3 {
		goto aF
	}
	ad = l3
aG:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = Fn27382(m, ad, 8433263, b+16)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if l2 == 32 {
		Y = l3
		goto g
	}
	au = bZ + ad
	if uint32(N-au) < 5 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	b1 = Fn27382(m, au, 8431328, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Y = l3
	goto g
d:
	*(*int32)(unsafe.Add(a, _consts[73])) = 35
	goto b
a:
	return 0
aB:
	bP = 46
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bP)
	ab = aa + 1
	goto aC
aD:
	bT = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bT)
	ac = O + 1
	goto aE
aF:
	bX = 46
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bX)
	ad = P + 1
	goto aG
z:
	*(*int32)(unsafe.Add(a, _consts[73])) = 28
	goto b
B:
	ay = -1
	az = 0
	aA = base.B2i32(H == az)
	if H != 0 {
		goto aH
	}
	aB = az
aI:
	u = aA
	j = ay
	I = aA
	aD = ax
	R = aB
	goto E
aH:
	aB = ay
	goto aI
C:
	aC = 1
	goto D
F:
	af = -1
	if j == af {
		v = R
		k = u
		e = af
		w = I
		goto j
	}
	aE = aD | base.B2i32(uint32(I) < uint32(u))
	if aE != 0 {
		goto aJ
	}
	aF = R
aK:
	if aE != 0 {
		goto aL
	}
	aG = I
aM:
	v = aF
	k = u
	e = af
	w = aG
	goto j
aJ:
	aF = j
	goto aK
aL:
	aG = u
	goto aM
G:
	aI = aH
	goto H
I:
	aJ = 2
	goto J
K:
	aK = -1
	if e == aK {
		x = v
		l = k
		y = w
		f = aK
		goto k
	}
	aL = base.B2i32(v == -1) | base.B2i32(uint32(w) < uint32(k))
	if aL != 0 {
		goto aN
	}
	aM = v
aO:
	if aL != 0 {
		goto aP
	}
	aN = w
aQ:
	x = aM
	l = k
	y = aN
	f = -1
	goto k
aN:
	aM = e
	goto aO
aP:
	aN = k
	goto aQ
L:
	aP = aO
	goto M
N:
	aQ = 3
	goto O
P:
	aR = -1
	if f == aR {
		z = x
		n = l
		A = y
		g = aR
		goto l
	}
	aS = base.B2i32(x == -1) | base.B2i32(uint32(y) < uint32(l))
	if aS != 0 {
		goto aR
	}
	aT = x
aS:
	if aS != 0 {
		goto aT
	}
	aU = y
aU:
	z = aT
	n = l
	A = aU
	g = -1
	goto l
aR:
	aT = f
	goto aS
aT:
	aU = l
	goto aU
Q:
	aW = aV
	goto R
S:
	aX = 4
	goto T
U:
	aY = -1
	if g == aY {
		B = z
		o = n
		C = A
		h = aY
		goto m
	}
	aZ = base.B2i32(z == -1) | base.B2i32(uint32(A) < uint32(n))
	if aZ != 0 {
		goto aV
	}
	a0 = z
aW:
	if aZ != 0 {
		goto aX
	}
	a1 = A
aY:
	B = a0
	o = n
	C = a1
	h = -1
	goto m
aV:
	a0 = g
	goto aW
aX:
	a1 = n
	goto aY
V:
	a3 = a2
	goto W
X:
	a4 = 5
	goto Y
Z:
	a5 = -1
	if h == a5 {
		p = B
		J = o
		q = C
		i = a5
		goto n
	}
	a6 = base.B2i32(B == -1) | base.B2i32(uint32(C) < uint32(o))
	if a6 != 0 {
		goto aZ
	}
	a7 = B
a0:
	if a6 != 0 {
		goto a1
	}
	a8 = C
a2:
	p = a7
	J = o
	q = a8
	i = -1
	goto n
aZ:
	a7 = h
	goto a0
a1:
	a8 = o
	goto a2
aa:
	ba = a9
	goto ab
ac:
	bb = 6
	goto ad
ae:
	if i == -1 {
		K = p
		r = q
		goto o
	}
	bc = base.B2i32(p == -1) | base.B2i32(uint32(q) < uint32(J))
	if bc != 0 {
		goto a3
	}
	bd = p
a4:
	if bc != 0 {
		goto a5
	}
	be = q
a6:
	K = bd
	r = be
	goto o
a3:
	bd = i
	goto a4
a5:
	be = J
	goto a6
af:
	ag = bf
	goto ag
ah:
	bh = ag
	goto ai
aj:
	bi = 7
	goto ak
al:
	bj = bi
	goto am
an:
	bk = -1
	goto ao
ap:
	d = bk
	goto aq
ar:
	if d != 0 {
		ai = b + 224
		goto q
	}
	cl = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(cl)
	ai = b + 224 | 1
	goto q
h:
	cn = 58
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cn)
	E = c + 1
	if d != 0 {
		goto f
	}
	if D != 6 {
		goto f
	}
	if r == 6 {
		goto v
	}
	if base.B2i32(r != 7) == 0 {
		goto a7
	}
a8:
	if r != 5 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cp != 65535 {
		goto f
	}
v:
	S = b + 274
	if uint32(S-E) < 6 {
		goto i
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	bl = Fn27382(m, E, 8433263, b+144)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = 46
	*(*uint16)(unsafe.Add(a, uint32(c+bl)+1)) = uint16(cs)
	bm = bl + 2
	bn = c + bm
	if uint32(S-bn) < 6 {
		goto i
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = Fn27382(m, bn, 8433263, b+128)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bo = cu + bm
	cw = 46
	*(*uint16)(unsafe.Add(a, uint32(c+bo))) = uint16(cw)
	bp = bo + 1
	bq = c + bp
	if uint32(S-bq) < 6 {
		goto i
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = Fn27382(m, bq, 8433263, b+112)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	br = cy + c + bp
	cA = 46
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(cA)
	bs = br + 1
	if 5 < uint32(S-bs) {
		goto a9
	}
i:
	*(*int32)(unsafe.Add(a, _consts[73])) = 35
	goto b
f:
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = Fn27382(m, E, 8422386, b+160)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	T = cG + E
	goto r
a7:
	co = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if co != 1 {
		goto v
	}
	goto a8
a9:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = Fn27382(m, bs, 8433263, b+96)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn28022(m, E)
	a = m.M
	L = cE + E
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[73])) = 35
	goto b
av:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aq = F
	W = cM
	X = l3
	goto u
aw:
	t = al
	G = bv
	goto e
ax:
	t = am
	G = bx
	goto e
ay:
	t = an
	G = bA
	goto e
}
