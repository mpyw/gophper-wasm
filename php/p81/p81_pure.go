//go:build !arm64 && !amd64

package p81

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p80"
	"math"
	"unsafe"
)

func Fn212(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn11250(m, l1, 8754543, 11)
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
	aa = 9748244
v:
	ab = Fn288(m, Y+16, aO, b+28, aa)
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
	aW = Fn325(m, ab+72)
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
	Fn320(m, ab)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn329(m, a2)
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
	a5 = Fn323(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
	I = -1
	i = Fn11250(m, l1, 8415594, 1)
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
	a8 = Fn11633(m, i, 0)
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
	j = Fn11250(m, l1, 8701568, 1)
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
	bc = Fn11633(m, j, 0)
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
	k = Fn11250(m, l1, 8961760, 1)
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
	bg = Fn11633(m, k, 0)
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
	l = Fn11250(m, l1, 8744695, 1)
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
	bk = Fn11633(m, l, 0)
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
	n = Fn11250(m, l1, 8733408, 1)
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
	bo = Fn11633(m, n, 0)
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
	o = Fn11250(m, l1, 8580241, 1)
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
	bs = Fn11633(m, o, 0)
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
	p = Fn11250(m, l1, 8772134, 1)
	a = m.M
	if p != 0 {
		goto R
	}
S:
	q = -1
	r = Fn11250(m, l1, 8415175, 7)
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
	bB = Fn11633(m, r, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	s = bB
d:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bD)+56)) = s
	t = Fn11250(m, l1, 8593570, 16)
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
	bF = Fn11633(m, t, 0)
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
	v = Fn11250(m, l1, 8768780, 17)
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
	bJ = Fn11633(m, v, 0)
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
	x = Fn11250(m, l1, 8448866, 6)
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
	bN = Fn11633(m, x, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	y = bN
g:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = y
	z = Fn11250(m, l1, 8497203, 4)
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
	ay = Fn11646(m, z)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = ay
	az = ay
Z:
	co = Fn27938(m, az+16)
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
	Fn9438(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
b:
	Q = 0
	A = Fn11250(m, l1, 8808253, 12)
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
	b0 = Fn11633(m, A, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	B = b0
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+80)) = B
	C = Fn11250(m, l1, 8455303, 14)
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
	aD = Fn11646(m, C)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	e = aD
	aE = aD
ac:
	cp = Fn27938(m, aE+16)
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
	Fn9438(m, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
c:
	g = 0
	D = Fn11250(m, l1, 8776903, 21)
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
	cc = Fn11633(m, D, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	E = cc
i:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+96)) = E
	F = Fn11250(m, l1, 8776925, 21)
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
	cg = Fn11633(m, F, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	G = cg
j:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ci)+100)) = G
	H = Fn11250(m, l1, 8710759, 13)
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
	Fn11869(m, 0, 8573019, b)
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
	Fn324(m, af)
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
	Fn324(m, ag)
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
	cr = Fn11645(m, p)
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
	Fn11644(m, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	N = 0
	goto t
am:
	Fn11644(m, c)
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
	cl = Fn11633(m, H, 0)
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
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, bn, b, an, L, bo, aw, ax, c, d, o, ay, az, N, z, ao int32
	var g, O, Z, ap, bp, aA, aB, aC, aD, aE, aF, G, t, u, aa, aG int32
	var H, bq, aH, aI, A, br, bs, B, aJ, aK, aq, bt, ab, P, aL, aM int32
	var ac, Q, bu, aN, aO, p, aP, bv, bw, R, C, ar, h, S, ad, as int32
	var bx, aQ, aR, aS, aT, aU, aV, I, v, w, ae, af, T, by, aW, aX int32
	var x, bz, bA, J, ag, aY, k, l, aZ, a0, bB, bC, a1, a2, a3, bD int32
	var bE, bF, a4, bG, a5, a6, bH, bI, a7, bJ, bK, U, bL, ah, a8, ai int32
	var bM, a9, y, D, bN, V, bO, aj, ba, ak, bP, bb, n, E, bQ, at int32
	var al, bR, K, bS, au, bc, am, bT, bd, be, q, r, W, X, bU, f int32
	var bf, bg, bV, i, j, av, Y, bW, bh, bi, F, bj, bk, bX, bY, bl int32
	var bZ, b0, b1, b2, b3, bm, s int32
	e = 0
	bn = m.G0
	b = bn - 16
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(an) {
		c = an
		goto n
	}
	L = an
z:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aw = bo - 9
	if 23 < uint32(aw) {
		c = L
		goto n
	}
	if int32(1)<<(uint(aw)%32)&8388627 == 0 {
		c = L
		goto n
	}
	ax = L + 1
	if ax != l1 {
		L = ax
		goto z
	}
	c = l1
n:
	if l1 != c {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	s = e
d:
	m.G0 = b + 16
	return s
B:
	if l1 == F {
		goto C
	}
	bl = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bZ != b0 {
		s = bl
		goto d
	}
	b1 = Fn1759(m, b+4, l1, l2, 1)
	a = m.M
	if b1 == 0 {
		s = bl
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if b2 != 0 {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if b3 != 0 {
		goto E
	}
	bm = 0
F:
	s = bm
	goto d
A:
	if 500 < uint32(l3) {
		goto G
	}
	d = 1
	o = c + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ay - 91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto s
	case 11:
		goto I
	case 19:
		goto J
	case 25:
		goto K
	case 32:
		goto L
	default:
	}
	if ay != 34 {
		goto s
	}
	az = 4
	N = b + az
	z = 0
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(l1) <= uint32(ao) {
		t = ao
		u = z
		goto f
	}
	g = ao
M:
	O = g + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z != 92 {
		goto N
	}
	if l1 == O {
		t = O
		u = z
		goto f
	}
	ap = g + 2
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch bp - 34 {
	case 0, 13, 58, 64, 68, 76, 80, 82:
		G = ap
		goto i
	default:
		t = ap
		u = z
	case 83:
		goto O
	}
f:
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	aa = u
o:
	W = az
	X = aa
j:
	if X != 0 {
		f = W
		goto a
	}
	i = 1
	j = 0
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l1) <= uint32(av) {
		F = av
		goto p
	}
	Y = av
P:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bh = bW - 9
	if 23 < uint32(bh) {
		F = Y
		goto p
	}
	if int32(1)<<(uint(bh)%32)&8388627 == 0 {
		F = Y
		goto p
	}
	bi = Y + 1
	if bi != l1 {
		Y = bi
		goto P
	}
	F = l1
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	bj = 0
	if base.B2i32(l3 != bj)|i == bj {
		goto B
	}
	if l3 != 0 {
		goto Q
	}
	bk = 0
R:
	s = bk
	goto d
G:
	s = e
	goto d
a:
	bf = 1
	bg = l2 + f<<2
	bV = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bV + bf
	i = 0
	j = bf
	goto b
S:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if bU != 101 {
		i = d
		j = e
		goto b
	}
	f = d
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = c + base.B2i32(bK == 45)
	if uint32(l1) <= uint32(U) {
		y = U
		D = e
		goto k
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32((bL-58)&255) < 246 {
		y = U
		D = e
		goto k
	}
	ah = 1
	a8 = U + ah
	if uint32(l1) <= uint32(a8) {
		goto T
	}
	ai = a8
U:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if uint32((bM-58)&255) < 246 {
		y = ai
		D = ah
		goto k
	}
	a9 = ai + 1
	if uint32(a9) < uint32(l1) {
		ai = a9
		goto U
	}
	y = l1
	D = ah
k:
	if l1 == y {
		q = y
		r = D
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = y + base.B2i32(bN == 46)
	if uint32(l1) <= uint32(V) {
		n = V
		E = D
		goto l
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32((bO-58)&255) < 246 {
		n = V
		E = D
		goto l
	}
	aj = 1
	ba = V + aj
	if uint32(l1) <= uint32(ba) {
		goto V
	}
	ak = ba
W:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32((bP-58)&255) < 246 {
		n = ak
		E = aj
		goto l
	}
	bb = ak + 1
	if uint32(bb) < uint32(l1) {
		ak = bb
		goto W
	}
	n = l1
	E = aj
l:
	if l1 == n {
		q = n
		r = E
		goto e
	}
	if E == 0 {
		q = n
		r = E
		goto e
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bQ|32 == 101 {
		goto X
	}
	be = n
Y:
	q = be
	r = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	W = 2
	X = r
	goto j
J:
	a5 = c + 4
	if uint32(l1) < uint32(a5) {
		goto Z
	}
	a6 = a5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if uint32(l1) <= uint32(o) {
		f = d
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bH != 117 {
		goto ab
	}
	if uint32(l1) <= uint32(c+2) {
		goto ac
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bI != 108 {
		goto ad
	}
	a7 = c + 3
	if uint32(l1) <= uint32(a7) {
		goto ae
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if bJ == 108 {
		f = d
		goto a
	}
	i = d
	j = e
	goto b
I:
	a2 = c + 5
	if uint32(l1) < uint32(a2) {
		goto af
	}
	a3 = a2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if uint32(l1) <= uint32(o) {
		f = d
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bD != 97 {
		goto ah
	}
	if uint32(l1) <= uint32(c+2) {
		goto ai
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bE != 108 {
		goto aj
	}
	if uint32(l1) <= uint32(c+3) {
		goto ak
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bF != 115 {
		goto al
	}
	a4 = c + 4
	if uint32(l1) <= uint32(a4) {
		goto am
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if bG == 101 {
		f = d
		goto a
	}
	i = d
	j = e
	goto b
K:
	aZ = c + 4
	if uint32(l1) < uint32(aZ) {
		goto an
	}
	a0 = aZ
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if uint32(l1) <= uint32(o) {
		f = d
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB != 114 {
		goto ap
	}
	if uint32(l1) <= uint32(c+2) {
		goto aq
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bC != 117 {
		goto ar
	}
	a1 = c + 3
	if uint32(a1) < uint32(l1) {
		goto S
	}
	f = d
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	ac = o
as:
	if uint32(l1) <= uint32(ac) {
		k = ac
		l = e
		goto c
	}
	Q = ac
at:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aN = bu - 9
	if 23 < uint32(aN) {
		p = Q
		goto t
	}
	if int32(1)<<(uint(aN)%32)&8388627 == 0 {
		p = Q
		goto t
	}
	aO = Q + 1
	if aO != l1 {
		Q = aO
		goto at
	}
	p = l1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l1 == p {
		k = p
		l = e
		goto c
	}
	aP = p + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bv == 125 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bw != 34 {
		goto av
	}
	R = b + 12
	C = 0
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(l1) <= uint32(ar) {
		v = ar
		w = C
		goto g
	}
	h = ar
aw:
	S = h + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ad != 92 {
		goto ax
	}
	if l1 == S {
		v = S
		w = C
		goto g
	}
	as = h + 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch bx - 34 {
	case 0, 13, 58, 64, 68, 76, 80, 82:
		I = as
		goto m
	default:
		v = as
		w = C
	case 83:
		goto ay
	}
g:
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	ae = w
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae == 0 {
		k = af
		l = e
		goto c
	}
	if uint32(l1) <= uint32(af) {
		x = af
		goto r
	}
	T = af
az:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aW = by - 9
	if 23 < uint32(aW) {
		x = T
		goto r
	}
	if int32(1)<<(uint(aW)%32)&8388627 == 0 {
		x = T
		goto r
	}
	aX = T + 1
	if aX != l1 {
		T = aX
		goto az
	}
	x = l1
r:
	if l1 == x {
		k = x
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bz != 58 {
		goto aA
	}
	bA = Fn1759(m, b+12, l1, l2, l3+2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bA == 0 {
		goto aB
	}
	if l1 == J {
		goto aC
	}
	ag = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aY == 44 {
		ac = ag
		goto as
	}
	if aY == 125 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	k = ag
	l = e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	W = 3
	X = l
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	aG = 0
	if uint32(l1) <= uint32(o) {
		P = o
		goto h
	}
	H = o
u:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aH = bq - 9
	if 23 < uint32(aH) {
		A = H
		goto v
	}
	if int32(1)<<(uint(aH)%32)&8388627 == 0 {
		A = H
		goto v
	}
	aI = H + 1
	if aI != l1 {
		H = aI
		goto u
	}
	A = l1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	if l1 == A {
		P = A
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if br != 93 {
		goto aE
	}
	aK = A
aF:
	aq = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bt + aq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + aq
	W = aG
	X = aq
	goto j
aG:
	t = G
	u = z
	goto f
i:
	if uint32(G) < uint32(l1) {
		g = G
		goto M
	}
	goto aG
aH:
	t = O
	u = 1
	goto f
N:
	if Z == 0 {
		goto aI
	}
	if Z == 34 {
		goto aH
	}
	G = O
	goto i
aI:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	aa = Z
	goto o
O:
	if l1-ap < 4 {
		goto aJ
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 245 < uint32((aA-58)&255) {
		goto w
	}
	switch aA - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto w
	default:
		t = g + 3
		u = z
		goto f
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(N))) = l1
	aa = 0
	goto o
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 245 < uint32((aB-58)&255) {
		goto aK
	}
	switch aB - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		t = g + 4
		u = z
		goto f
	}
aK:
	aC = g + 5
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 245 < uint32((aD-58)&255) {
		goto aL
	}
	switch aD - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		t = aC
		u = z
		goto f
	}
aL:
	aE = g + 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if 245 < uint32((aF-58)&255) {
		goto aM
	}
	switch aF - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		G = aE
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = g + 6
	aa = 0
	goto o
aM:
	G = aE
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	W = aG
	X = aM
	goto j
h:
	aL = P
	aM = 0
	goto x
aN:
	P = ab
	goto h
aO:
	ab = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	if uint32(ab) < uint32(l1) {
		H = ab
		goto u
	}
	goto aN
aE:
	bs = Fn1759(m, b+8, l1, l2, l3+2)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bs == 0 {
		P = B
		goto h
	}
	if l1 == B {
		P = B
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aJ == 44 {
		goto aO
	}
	if aJ != 93 {
		aL = B
		aM = 0
		goto x
	}
	aK = B
	goto aF
av:
	k = p + 1
	l = e
	goto c
aA:
	k = x + 1
	l = e
	goto c
au:
	k = aP
	l = 1
	goto c
aP:
	v = I
	w = C
	goto g
m:
	if uint32(I) < uint32(l1) {
		h = I
		goto aw
	}
	goto aP
aQ:
	v = S
	w = 1
	goto g
ax:
	if ad == 0 {
		goto aR
	}
	if ad == 34 {
		goto aQ
	}
	I = S
	goto m
aR:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	ae = ad
	goto q
ay:
	if l1-as < 4 {
		goto aS
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if 245 < uint32((aQ-58)&255) {
		goto y
	}
	switch aQ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto y
	default:
		v = h + 3
		w = C
		goto g
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(R))) = l1
	ae = 0
	goto q
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if 245 < uint32((aR-58)&255) {
		goto aT
	}
	switch aR - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		v = h + 4
		w = C
		goto g
	}
aT:
	aS = h + 5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if 245 < uint32((aT-58)&255) {
		goto aU
	}
	switch aT - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		v = aS
		w = C
		goto g
	}
aU:
	aU = h + 6
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if 245 < uint32((aV-58)&255) {
		goto aV
	}
	switch aV - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		I = aU
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h + 6
	ae = 0
	goto q
aV:
	I = aU
	goto m
aB:
	k = J
	l = e
	goto c
aC:
	k = J
	l = e
	goto c
aD:
	k = ag
	l = 1
	goto c
an:
	a0 = l1
	goto ao
ap:
	i = d
	j = e
	goto b
aq:
	f = d
	goto a
ar:
	i = d
	j = e
	goto b
af:
	a3 = l1
	goto ag
ah:
	i = d
	j = e
	goto b
ai:
	f = d
	goto a
aj:
	i = d
	j = e
	goto b
ak:
	f = d
	goto a
al:
	i = d
	j = e
	goto b
am:
	f = d
	goto a
Z:
	a6 = l1
	goto aa
ab:
	i = d
	j = e
	goto b
ac:
	f = d
	goto a
ad:
	i = d
	j = e
	goto b
ae:
	f = d
	goto a
T:
	y = l1
	D = ah
	goto k
V:
	n = l1
	E = aj
	goto l
X:
	at = 0
	al = n + 1
	if l1 == al {
		goto aW
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch bR - 43 {
	case 0, 2:
		goto aX
	default:
		K = al
	}
aY:
	if uint32(l1) <= uint32(K) {
		goto aZ
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((bS-58)&255) < 246 {
		goto a0
	}
	au = 1
	bc = K + au
	if l1 == bc {
		goto a1
	}
	am = bc
a2:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32((bT-58)&255) < 246 {
		q = am
		r = au
		goto e
	}
	bd = am + 1
	if bd != l1 {
		am = bd
		goto a2
	}
	be = l1
	goto Y
aW:
	q = al
	r = at
	goto e
aX:
	K = n + 2
	goto aY
aZ:
	q = K
	r = at
	goto e
a0:
	q = K
	r = at
	goto e
a1:
	q = l1
	r = au
	goto e
Q:
	bk = j
	goto R
C:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if bX == 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		s = base.B2i32(bY != 0)
		goto d
	}
	s = 1
	goto d
D:
	s = 2
	goto d
E:
	bm = 2
	goto F
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, c, R, r, u, v, au, B, av, aw, ax, S, T, U, C, ay int32
	var az, aA, D, aB, aC, aD, g, f, E, F, V, k, G, W, H, aE int32
	var X, w, Y, l, x, aF, Z, I, aa, y, aG, h, n, o, i, p int32
	var ab, ac, aH, J, aI, aJ, aK, z, q, K, ad, aL, ae, aM, aN, af int32
	var ag, ah, aO, ai, aj, ak, aP, aQ, al, aR, aS, L, aT, aU, aV, s int32
	var j, A, aW, N, am, aX, aY, O, an, aZ, a0, a1, ao, ap, a2, a3 int32
	var aq, a4, ar, a5, d, e, P, a6, a7, a8, as, Q, a9, ba, bb, t int32
	var bc, bd, be, b int32
	at = m.G0
	c = at - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = R + 16
	u = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = Fn27941(m, r, 58, u)
	a = m.M
	if v != 0 {
		goto h
	}
	au = Fn27941(m, r, 46, u)
	a = m.M
	if au != 0 {
		goto h
	}
	B = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if av != 0 {
		b = B
		goto a
	}
	if l1&268435456 != 0 {
		goto k
	}
	Fn11796(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = B
a:
	m.G0 = c + 32
	return b
h:
	S = l1 & 2097152
	T = l1 & 1048576
	if T != 0 {
		goto m
	}
	U = 0
n:
	if U != 0 {
		goto f
	}
	if T == 0 {
		goto i
	}
	if v == 0 {
		goto i
	}
	C = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay != 0 {
		b = C
		goto a
	}
	if l1&268435456 != 0 {
		goto o
	}
	Fn11796(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = C
	goto a
k:
	Fn11796(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		b = -1
		goto a
	}
c:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = B
	goto a
f:
	if v == 0 {
		goto q
	}
	aS = Fn1836(m, r, u, c)
	a = m.M
	if aS == 0 {
		goto r
	}
	s = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j <= 8192 {
		goto s
	}
	N = 0
	switch j - 8193 {
	case 0:
		goto t
	case 1:
		d = s
		e = N
		goto b
	default:
	}
u:
	if j&-512 == 64512 {
		goto v
	}
	if j&-64 != 65152 {
		goto w
	}
	d = 1
	e = 0
b:
	if l1&536870912 != 0 {
		goto x
	}
	as = 0
	if base.B2i32(l1&8388608 == as)|(e^1) == as {
		goto y
	}
	t = 0
	if base.B2i32(l1&4194304 == t)|(d^1) != 0 {
		b = t
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	if bc != 0 {
		b = t
		goto a
	}
	if l1&268435456 != 0 {
		goto z
	}
	Fn11796(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = t
	goto a
m:
	U = S
	goto n
i:
	if S == 0 {
		goto f
	}
	if v != 0 {
		goto f
	}
	D = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB != 0 {
		b = D
		goto a
	}
	if l1&268435456 != 0 {
		goto B
	}
	Fn11796(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = D
	goto a
o:
	Fn11796(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = C
	goto a
B:
	Fn11796(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = D
	goto a
g:
	if q < 240 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 256 <= a5 {
		b = 0
		goto a
	}
	d = z
	e = 0
	goto b
q:
	g = r + u
	f = r
	E = 0
E:
	if uint32(g) <= uint32(f) {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((F-58)&255) < 246 {
		goto d
	}
	V = 1
	k = f + V
	G = (F - 48) & 255
	W = 0
	H = g - f
	if H == V {
		goto F
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	X = (aE - 48) & 255
	if 9 < uint32(X) {
		goto G
	}
	w = G*10 + X
	if 255 < uint32(w) {
		goto d
	}
	Y = 2
	l = f + Y
	x = 1
	if H == Y {
		goto H
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = (aF - 48) & 255
	if 9 < uint32(Z) {
		goto I
	}
	I = w*10 + Z
	if 255 < uint32(I) {
		goto d
	}
	aa = 3
	y = f + aa
	if H == aa {
		goto J
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((aG-48)&255) < 10 {
		goto d
	}
	h = y
	n = y
	o = l
	i = I
	p = x
e:
	if i|p != 0 {
		goto K
	}
	ab = 0
L:
	if ab != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+E))) = i
	ac = E + 4
	if ac != 16 {
		goto M
	}
	if h == g {
		goto N
	}
d:
	J = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if aI != 0 {
		b = J
		goto a
	}
	if l1&268435456 != 0 {
		goto O
	}
	Fn11796(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = J
	goto a
N:
	z = 1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q <= 168 {
		goto Q
	}
	switch q - 169 {
	case 0:
		goto R
	default:
		goto g
	case 3:
		goto S
	case 23:
		goto T
	case 29:
		goto U
	case 34:
		goto V
	}
F:
	h = g
	n = k
	o = f
	i = G
	p = W
	goto e
G:
	h = k
	n = k
	o = f
	i = G
	p = W
	goto e
H:
	h = g
	n = l
	o = k
	i = w
	p = x
	goto e
I:
	h = l
	n = l
	o = k
	i = w
	p = x
	goto e
J:
	h = g
	n = y
	o = l
	i = I
	p = x
	goto e
K:
	ab = base.B2i32(F == 48)
	goto L
M:
	if uint32(g) <= uint32(n) {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aH == 46 {
		f = o + 2
		E = ac
		goto E
	}
	goto d
O:
	Fn11796(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = J
	goto a
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ != 0 {
		goto W
	}
	al = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR == 113 {
		d = 0
		e = al
		goto b
	}
	b = al
	goto a
U:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai&-2 == 18 {
		goto X
	}
	if ai != 51 {
		goto Y
	}
	ak = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP == 100 {
		d = 0
		e = ak
		goto b
	}
	b = ak
	goto a
Z:
	if ag != 0 {
		b = af
		goto a
	}
	ah = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch aO {
	case 0, 2:
		d = ah
		e = ah
		goto b
	default:
		b = af
		goto a
	}
j:
	d = 0
	e = 1
	goto b
T:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ag != 168 {
		goto Z
	}
	goto j
S:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN&-16 != 16 {
		goto aa
	}
	d = 0
	e = 1
	goto b
R:
	ae = 0
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM == 254 {
		d = z
		e = ae
		goto b
	}
	b = ae
	goto a
ab:
	ad = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL&-64 == 64 {
		d = ad
		e = K
		goto b
	}
	b = ad
	goto a
Q:
	K = 0
	switch q {
	case 0:
		d = z
		e = K
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto g
	case 10:
		goto j
	default:
	}
	if q == 100 {
		goto ab
	}
	if q == 127 {
		d = z
		e = K
		goto b
	}
	goto g
aa:
	b = 0
	goto a
X:
	aj = 0
	d = aj
	e = aj
	goto b
Y:
	b = 0
	goto a
W:
	b = 0
	goto a
r:
	L = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if aT != 0 {
		b = L
		goto a
	}
	if l1&268435456 != 0 {
		goto ac
	}
	Fn11796(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = L
	goto a
ac:
	Fn11796(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = L
	goto a
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar < 512 {
		goto ae
	}
	if ar == 3512 {
		d = s
		e = N
		goto b
	}
	b = 0
	goto a
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 0 {
		goto ag
	}
	aq = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 == aq {
		d = s
		e = aq
		goto b
	}
	b = A
	goto a
ah:
	am = 0
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX|aY != 0 {
		b = am
		goto a
	}
	O = 0
	an = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = a0 | a1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(aZ|(ao|ap) == O)&base.B2i32(uint32(a2) < 2) != 0 {
		d = an
		e = O
		goto b
	}
	if base.B2i32(ao == 0)&base.B2i32(ap == 65535) != 0 {
		d = an
		e = O
		goto b
	}
	b = am
	goto a
s:
	if j == 0 {
		goto ah
	}
	A = 0
	if j == 100 {
		b = A
		goto a
	}
	if j != 256 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW == 0 {
		goto af
	}
	b = A
	goto a
ag:
	b = A
	goto a
ae:
	d = s
	e = N
	goto b
v:
	d = s
	e = 1
	goto b
w:
	b = 0
	goto a
D:
	b = 0
	goto a
x:
	P = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a6 != 0 {
		b = P
		goto a
	}
	if l1&268435456 != 0 {
		goto ai
	}
	Fn11796(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = P
	goto a
ai:
	Fn11796(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = P
	goto a
y:
	Q = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a9 != 0 {
		b = Q
		goto a
	}
	if l1&268435456 != 0 {
		goto ak
	}
	Fn11796(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = Q
	goto a
ak:
	Fn11796(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = Q
	goto a
z:
	Fn11796(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = t
	goto a
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, D, r, s, ae, af, ag, ah, ai, aj, E, bh, bi, ak, al, bj int32
	var F, am, an, ao, e, c, G, b, f, g, ap, bk, aq, bl, t, ar int32
	var H, as, at, au, av, n, u, v, bm, bn, aw, k, l, bo, bp, bq int32
	var br, ax, o, ay, az, aA, aB, d, bs, aC, I, aD, aE, aF, J, K int32
	var aG, L, aH, N, O, aI, aJ, aK, aL, P, Q, aM, R, aN, S, T int32
	var aO, aP, aQ, aR, U, V, aS, W, aT, X, Y, bt, w, x, aU, aV int32
	var aW, aX, aY, aZ, Z, bu, bv, a0, a1, a2, a3, a4, j, i, h, a5 int32
	var a6, bw, aa, a7, ab, a8, a9, ba, bb, bc, bd, ac, bx, by, be, bf int32
	var y, bg, z, A, B, C, p, q int32
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = l1 + base.B2i32(ad != 0)
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(r-s) < uint32(D) {
		goto o
	}
	F = ad
	am = s
	an = r
p:
	if F != 0 {
		goto q
	}
	ao = 0
r:
	e = l0
	c = l1
	G = ao
	b = F
	f = am
	g = an
i:
	if G == 0 {
		goto s
	}
	if uint32(b) <= 1119 {
		t = b<<1 + 22085152
		goto f
	}
	if uint32(b+-8192) <= 4351 {
		t = b<<1 + 22071008
		goto f
	}
	if uint32(b-19968) <= 20991 {
		t = b<<1 + 22056160
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b) < uint32(aq) {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bl) <= uint32(b) {
		goto j
	}
	t = (b-aq)<<1 + 22138080
f:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ar == 0 {
		goto k
	}
	n = ar
l:
	if b != 0 {
		goto t
	}
	d = n
a:
	if base.B2i32(b != 35)&base.B2i32(9 < uint32(b-48)) == 0 {
		goto u
	}
	switch b - 169 {
	case 0:
		j = e
		i = c
		h = 37464
		goto b
	default:
	case 5:
		goto v
	}
	if uint32(b-8252) <= 4701 {
		goto w
	}
	if uint32(b-127359) <= 1340 {
		goto x
	}
	if 1542 < uint32(b-1042477) {
		goto c
	}
	aR = b - 983040
	U = 36
	V = 0
y:
	aS = U + V
	W = int32(uint32(aS) >> 1)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS&-2)+uint32(_consts[4]))))
	if aR < aT {
		goto z
	}
	if uint32(aR) <= uint32(aT) {
		goto A
	}
	X = U
	Y = W + 1
B:
	if Y <= X {
		U = X
		V = Y
		goto y
	}
c:
	if b == 0 {
		goto m
	}
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, b, 2750, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(w-x) {
		z = e
		A = c
		B = x
		C = w
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aV = 1
	aW = w - aU - 16
	aX = int32(uint32(aW) >> (uint(aV) % 32))
	if uint32(c) < uint32(aX) {
		goto C
	}
	aY = c
D:
	aZ = aY + aW
	Z = Fn9502(m, aU, aV, aZ, 17)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto e
	}
	if Z == 0 {
		p = x
		q = w
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Z
	a0 = 16
	a1 = Z + a0
	z = e
	A = c
	B = a1 + (x - bv) - a0
	C = a1 + aZ
g:
	e = z
	c = A
	G = 0
	f = B
	g = C
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	af = 1
	ag = r - ae - 16
	ah = int32(uint32(ag) >> (uint(af) % 32))
	if uint32(D) < uint32(ah) {
		goto E
	}
	ai = D
F:
	aj = ai + ag
	E = Fn9502(m, ae, af, aj, 17)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	if E == 0 {
		p = s
		q = r
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = E
	ak = 16
	al = E + ak
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = bj
	am = al + (s - bi) - ak
	an = aj + al
	goto p
E:
	ai = ah
	goto F
e:
	return
G:
	ao = 1
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto G
s:
	if c == 0 {
		p = f
		q = g
		goto d
	}
	ap = 1
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	e = e + 4
	c = c - ap
	G = ap
	b = bk
	goto i
t:
	if 4294934400 < uint32(n-32896) {
		d = n
		goto a
	}
	u = 22138544
	v = 1
H:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bm == b {
		goto I
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(u+2))))
	if b == bn {
		aB = v
		goto n
	}
	aw = v + 2
	if aw != 95 {
		u = u + 4
		v = aw
		goto H
	}
	k = 22139072
	l = 3
J:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bo == b {
		goto K
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if b == bp {
		goto L
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	if bq != b {
		goto M
	}
	o = l - 1
h:
	ay = 65535
	az = 94
	aA = base.I32_div_u_s(o&ay, az)
	d = (o - aA*az + aA<<8 + 31009) & ay
	goto a
N:
	d = 8780
	goto a
O:
	d = 8562
	goto a
P:
	d = 8561
	goto a
Q:
	d = 8514
	goto a
R:
	d = 8512
	goto a
k:
	av = 0
	if b <= 65339 {
		goto S
	}
	switch b - 65504 {
	case 0:
		goto P
	case 1:
		goto O
	case 2:
		goto N
	default:
	}
	if b == 65340 {
		goto R
	}
	n = av
	goto l
j:
	H = b - 57344
	if 1879 < uint32(H) {
		goto k
	}
	as = 65535
	at = 94
	au = base.I32_div_u_s(H&as, at)
	d = (au<<8 | (H - au*at) + 32545) & as
	goto a
S:
	if b == 165 {
		d = 8559
		goto a
	}
	if b == 8741 {
		goto Q
	}
	if b != 65293 {
		n = av
		goto l
	}
	d = 8541
	goto a
n:
	d = aB + 11553
	goto a
I:
	aB = v - 1
	goto n
L:
	o = l - 2
	goto h
K:
	o = l - 3
	goto h
M:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(k+6))))
	if b == br {
		o = l
		goto h
	}
	ax = l + 4
	if ax != 379 {
		k = k + 8
		l = ax
		goto J
	}
	d = 0
	goto a
b:
	a5 = int32(uint32(h)>>8) & 255
	if uint32(a5) < 95 {
		goto T
	}
	a6 = 177
U:
	bw = int32(uint32(a5+511)>>1) + a6
	aa = h & 255
	if h&256 != 0 {
		goto V
	}
	a7 = aa + 126
W:
	ab = i + 2
	if uint32(g-f) < uint32(ab) {
		goto X
	}
	y = f
	bg = g
Y:
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bw)
	z = j
	A = i
	B = y + 2
	C = bg
	goto g
A:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[5]))))
	a3 = 94
	a4 = base.I32_div_u_s(a2, a3)
	j = e
	i = c
	h = a4<<8 + (a2-a4*a3+33)&65535 + 8448
	goto b
v:
	j = e
	i = c
	h = 37469
	goto b
u:
	if c == 0 {
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs != 8419 {
		goto c
	}
	if b == 48 {
		goto aa
	}
	aC = b + 10549
ab:
	if b == 35 {
		goto ac
	}
	I = aC
ad:
	aD = 65535
	aE = 94
	aF = base.I32_div_u_s(I&aD, aE)
	j = e + 4
	i = c - 1
	h = (aF<<8 | (I - aF*aE) + 8481) & aD
	goto b
Z:
	if l3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	p = f
	q = g
	goto d
aa:
	aC = 10607
	goto ab
ac:
	I = 10596
	goto ad
w:
	J = 62
	K = 0
ae:
	aG = J + K
	L = int32(uint32(aG) >> 1)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG&-2)+uint32(_consts[6]))))
	if b < aH {
		goto af
	}
	if uint32(b) <= uint32(aH) {
		goto ag
	}
	N = J
	O = L + 1
ah:
	if O <= N {
		J = N
		K = O
		goto ae
	}
	goto c
ag:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[7]))))
	aJ = 94
	aK = base.I32_div_u_s(aI, aJ)
	j = e
	i = c
	h = aK<<8 + (aI-aK*aJ+33)&65535 + 8448
	goto b
af:
	N = L - 1
	O = K
	goto ah
x:
	aL = b - 65536
	P = 168
	Q = 0
ai:
	aM = P + Q
	R = int32(uint32(aM) >> 1)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM&-2)+uint32(_consts[8]))))
	if aL < aN {
		goto aj
	}
	if uint32(aL) <= uint32(aN) {
		goto ak
	}
	S = P
	T = R + 1
al:
	if T <= S {
		P = S
		Q = T
		goto ai
	}
	goto c
ak:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[9]))))
	aP = 94
	aQ = base.I32_div_u_s(aO, aP)
	j = e
	i = c
	h = aQ<<8 + (aO-aQ*aP+33)&65535 + 8448
	goto b
aj:
	S = R - 1
	T = Q
	goto al
z:
	X = W - 1
	Y = V
	goto B
m:
	if uint32(d) <= 255 {
		goto am
	}
	j = e
	i = c
	h = d
	goto b
C:
	aY = aX
	goto D
am:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	z = e
	A = c
	B = f + 1
	C = g
	goto g
T:
	a6 = 113
	goto U
V:
	a7 = aa - base.B2i32(uint32(aa) < 96) + 32
	goto W
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = 1
	ba = g - a8 - 16
	bb = int32(uint32(ba) >> (uint(a9) % 32))
	if uint32(ab) < uint32(bb) {
		goto an
	}
	bc = ab
ao:
	bd = bc + ba
	ac = Fn9502(m, a8, a9, bd, 17)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	if ac == 0 {
		p = f
		q = g
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ac
	be = 16
	bf = ac + be
	y = bf + (f - by) - be
	bg = bf + bd
	goto Y
an:
	bc = bb
	goto ao
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, ad, ae, af, ag, ah, ai, B, a4, a5, aj, ak, al, am, C int32
	var t, c, d, f, r, b, a6, a7, a8, a9, ba, bb, bc, an, bd, u int32
	var D, E, F, G, ao, be, H, I, bf, bg, g, J, K, ap, L, aq int32
	var N, O, bh, h, P, Q, R, ar, v, bi, bj, S, T, bk, w, bl int32
	var U, as, bm, bn, bo, l, s, bp, V, at, bq, br, bs, bt, x, y int32
	var au, av, aw, ax, ay, az, W, bu, bv, aA, aB, z, A, X, aC, aD int32
	var aE, aF, aG, aH, Y, bw, bx, aI, aJ, Z, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, e, aa, aU, aV, aW, aX, aY, aZ, ab, by, bz, a0 int32
	var a1, ac, a2, a3, bA, i, j, k, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(l1) {
		goto l
	}
	if l1 == 0 {
		k = l2
		n = q
		o = p
		goto c
	}
	al = q
	am = p
m:
	C = l0
	t = l1
	c = l2
	d = al
	f = am
n:
	r = t - 1
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	if b == 0 {
		goto o
	}
	if uint32(b) <= 1105 {
		goto p
	}
	if uint32(b+-8192) <= 1602 {
		goto q
	}
	if uint32(b-12288) <= 981 {
		goto r
	}
	if uint32(b-19968) <= 20991 {
		goto s
	}
	if uint32(b-63744) <= 302 {
		goto t
	}
	if uint32(b-65072) <= 31 {
		goto u
	}
	if uint32(b-65104) <= 31 {
		goto v
	}
	if uint32(b-65280) <= 254 {
		goto w
	}
	u = b - 57344
	if 2148 < uint32(u) {
		goto h
	}
	if uint32(b) < 59238 {
		goto x
	}
	D = 32
	E = 0
y:
	F = int32(uint32(D+E) >> 1)
	G = F * 6
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[10]))))
	if uint32(b) < uint32(ao) {
		goto z
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	if uint32(b&65535) <= uint32(be) {
		goto A
	}
	H = D
	I = F + 1
B:
	if uint32(I) < uint32(H) {
		D = H
		E = I
		goto y
	}
h:
	if 7981 < uint32(b-11905) {
		h = 0
		goto f
	}
	J = 78
	K = 0
C:
	ap = J + K
	L = int32(uint32(ap) >> 1)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap&-2)+uint32(_consts[12]))))
	if b < aq {
		goto D
	}
	if uint32(b) <= uint32(aq) {
		goto E
	}
	N = J
	O = L + 1
F:
	if O <= N {
		J = N
		K = O
		goto C
	}
	h = 0
f:
	if 65407 < uint32(b-128) {
		l = h
		goto g
	}
	if h != 0 {
		l = h
		goto g
	}
	P = 205
	Q = 0
G:
	R = P + Q
	ar = 1
	v = R >> (uint(ar) % 32)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(R&2147483646<<(uint(ar)%32))+uint32(_consts[13]))))
	if uint32(b) < uint32(bi) {
		goto H
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1|2)+uint32(_consts[13]))))
	if uint32(b&65535) <= uint32(bj) {
		goto I
	}
	S = P
	T = v + 1
J:
	if T <= S {
		P = S
		Q = T
		goto G
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn3932(m, b, 2763, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(r) <= uint32(x-y) {
		i = y
		j = x
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = 1
	aw = x - au - 16
	ax = int32(uint32(aw) >> (uint(av) % 32))
	if uint32(r) < uint32(ax) {
		goto K
	}
	ay = r
L:
	az = ay + aw
	W = Fn9502(m, au, av, az, 17)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	if W == 0 {
		k = c
		n = y
		o = x
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	aA = 16
	aB = W + aA
	i = aB + (y - bv) - aA
	j = az + aB
e:
	if r != 0 {
		C = C + 4
		t = r
		d = i
		f = j
		goto n
	}
	k = c
	n = i
	o = j
c:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	return
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ae = 1
	af = p - ad - 16
	ag = int32(uint32(af) >> (uint(ae) % 32))
	if uint32(l1) < uint32(ag) {
		goto M
	}
	ah = l1
N:
	ai = ah + af
	B = Fn9502(m, ad, ae, ai, 17)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	if B == 0 {
		k = l2
		n = q
		o = p
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	aj = 16
	ak = B + aj
	al = ak + (q - a5) - aj
	am = ai + ak
	goto m
M:
	ah = ag
	goto N
d:
	return
o:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a6)
	i = d + 1
	j = f
	goto e
a:
	aa = t + 1
	if uint32(f-d) < uint32(aa) {
		goto O
	}
	ac = d
	a2 = f
P:
	a3 = 8
	bA = e<<(uint(a3)%32) | int32(uint32(e&65280)>>(uint(a3)%32))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(bA)
	i = ac + 2
	j = a2
	goto e
x:
	if uint32(b) <= 58565 {
		goto Q
	}
	aO = b + 6970
	aP = 65535
	aQ = 96
	aR = base.I32_div_u_s(aO&aP, aQ)
	aS = (aO - aR*aQ) & aP
	if 62 < uint32(aS) {
		goto R
	}
	aT = 64
S:
	e = aR<<8 + (aT + aS) + 41216
	goto a
j:
	X = t + 3
	if uint32(f-d) < uint32(X) {
		goto T
	}
	Z = d
	aK = f
U:
	aL = 8
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(aL)%32)) ^ base.I32_rotr(A, aL)
	i = Z + 4
	j = aK
	goto e
k:
	if uint32(z) < 16777216 {
		e = z
		goto a
	}
	A = z
	goto j
V:
	if 127 < uint32(l) {
		z = l
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	i = d + 1
	j = f
	goto e
g:
	s = b - 65536
	if uint32(s) <= 1048575 {
		goto W
	}
	if l != 0 {
		goto V
	}
	goto i
b:
	if g != 0 {
		l = g
		goto g
	}
	goto h
A:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[14]))))
	g = bg + (b - ao)
	goto b
X:
	e = 64925
	goto a
Y:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[15]))))
	g = bf
	goto b
p:
	if b != 505 {
		goto Y
	}
	e = 43199
	goto a
q:
	if b != 8364 {
		a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[16]))))
		g = a7
		goto b
	}
	e = 41699
	goto a
r:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[17]))))
	g = a8
	goto b
s:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[18]))))
	g = a9
	goto b
t:
	if b <= 63974 {
		goto Z
	}
	switch b - 63975 {
	case 0:
		goto aa
	default:
	case 10:
		goto ab
	}
ac:
	if 29 < uint32(b-64012) {
		h = 0
		goto f
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[19]))))
	g = ba
	goto b
Z:
	if b == 63788 {
		goto ad
	}
	if b == 63865 {
		goto X
	}
	if b != 63893 {
		goto ac
	}
	e = 64926
	goto a
ad:
	e = 64924
	goto a
ab:
	e = 64928
	goto a
aa:
	e = 64927
	goto a
u:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[20]))))
	g = bb
	goto b
v:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[20]))))
	g = bc
	goto b
w:
	an = b & 255
	if an == 4 {
		goto ae
	}
	if an == 94 {
		goto af
	}
	if uint32(b-65281) <= 92 {
		goto ag
	}
	if 5 < uint32(b-65504) {
		h = 0
		goto f
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[21]))))
	g = bd
	goto b
ae:
	e = 41447
	goto a
af:
	e = 41387
	goto a
ag:
	e = b - 23392
	goto a
z:
	H = F
	I = E
	goto B
E:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[22]))))
	h = bh
	goto f
D:
	N = L - 1
	O = K
	goto F
I:
	if v < 0 {
		goto i
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[23]))))
	w = b - bk
	bl = base.I32_div_u_s(w, int32(12600))
	U = 10
	as = base.I32_div_u_s(w, U)
	bm = base.I32_rem_u_s(as, int32(126))
	bn = base.I32_div_u_s(w, int32(1260))
	bo = base.I32_rem_u_s(bn, U)
	z = bl<<24 + (bm<<8 + (w - as*U) + 33024 | bo<<16) - 2127560656
	goto k
H:
	S = v - 1
	T = Q
	goto J
W:
	bp = base.I32_div_u_s(s, int32(12600))
	V = 10
	at = base.I32_div_u_s(s, V)
	bq = base.I32_rem_u_s(at, int32(126))
	br = base.I32_div_u_s(s, int32(1260))
	bs = base.I32_rem_u_s(br&65535, V)
	A = bp<<24 - 1879048192 | (bq<<8 + (s - at*V) + 33024 | bs<<16) | 3145776
	goto j
K:
	ay = ax
	goto L
T:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = 1
	aE = f - aC - 16
	aF = int32(uint32(aE) >> (uint(aD) % 32))
	if uint32(X) < uint32(aF) {
		goto ah
	}
	aG = X
ai:
	aH = aG + aE
	Y = Fn9502(m, aC, aD, aH, 17)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
	if Y == 0 {
		k = c
		n = d
		o = f
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	aI = 16
	aJ = Y + aI
	Z = aJ + (d - bx) - aI
	aK = aJ + aH
	goto U
ah:
	aG = aF
	goto ai
Q:
	aM = base.I32_div_u_s(u&65535, int32(94))
	if uint32(u) < 564 {
		goto aj
	}
	aN = 242
ak:
	e = (aM+aN)<<8 | (u-aM*94+161)&65535
	goto a
aj:
	aN = 170
	goto ak
R:
	aT = 65
	goto S
O:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = 1
	aW = f - aU - 16
	aX = int32(uint32(aW) >> (uint(aV) % 32))
	if uint32(aa) < uint32(aX) {
		goto al
	}
	aY = aa
am:
	aZ = aY + aW
	ab = Fn9502(m, aU, aV, aZ, 17)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	if ab == 0 {
		k = c
		n = d
		o = f
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	a0 = 16
	a1 = ab + a0
	ac = a1 + (d - bz) - a0
	a2 = a1 + aZ
	goto P
al:
	aY = aX
	goto am
}
func Fn3917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3932(m, b, 2939, l2)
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
	az = Fn9502(m, bD, bE, bI, 17)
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
	V = Fn9502(m, aA, aB, aF, 17)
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
	p = 22734342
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
	p = 22734366
	q = d
	goto d
l:
	l = a6
	n = a7
	o = -10248
	p = 22734342
	q = a8
	goto d
m:
	aM = b - 127464
	if uint32(aM) <= 18 {
		goto J
	}
	aW = -10248
	aX = 22734342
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
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4&-2)+uint32(_consts[24]))))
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
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[25]))))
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
	Fn3932(m, b, 2939, l2)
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
	W = Fn9502(m, aO, aP, aT, 17)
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
	bP = *(*int32)(unsafe.Add(a, uint32(k<<(uint(aN)%32))+uint32(_consts[26])))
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
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY&-2)+uint32(_consts[27]))))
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
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[28]))))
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
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1&-2)+uint32(_consts[29]))))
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
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[30]))))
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
	p = 22734336
	q = d
	goto d
G:
	l = h
	n = i
	o = -10529
	p = 22734348
	q = d
	goto d
H:
	l = h
	n = i
	o = -10624
	p = 22734354
	q = d
	goto d
I:
	l = h
	n = i
	o = -10905
	p = 22734360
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
	aq = Fn9502(m, a9, ba, be, 17)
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
	at = Fn9502(m, bj, bk, bo, 17)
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
	aw = Fn9502(m, bu, bv, bz, 17)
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
func Fn5232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, aR, d, aS, aT, c, aU, aV, aW, aX, aY, aZ, a0, b, i, x int32
	var a1, E, a2, a3, V, W, a4, X, F, a5, a6, Y, a7, a8, G, Z int32
	var a9, ba, bb, bc, H, bd, be, aa, bf, bg, ab, ac, ad, ae, af, bh int32
	var f, ag, ah, ai, aj, ak, bi, j, bj, bk, bl, al, bm, am, g, h int32
	var y, I, bn, bo, bp, an, bq, ao, J, ap, aq, br, bs, ar, bt, bu int32
	var bv, bw, bx, by, k, bz, bA, as, bB, at, bC, bD, bE, bF, bG, bH int32
	var bI, au, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, K, av, bS, bT, z int32
	var aw, bU, l, bV, bW, ax, bX, ay, bY, az, n, aA, bZ, aB, b0, o int32
	var aC, b1, aD, b2, b3, b4, L, N, s, t, u, v, b5, O, p, A int32
	var b6, aE, b7, aF, b8, b9, ca, P, aG, cb, cc, cd, ce, aH, cf, cg int32
	var ch, B, ci, aI, aJ, Q, q, R, w, aK, S, aL, aM, C, D, aN int32
	var aO, cj, ck, cl, T, cm, cn, r, co, cp, aP, cq, U, cr, aQ, cs int32
	_, _, _ = aV, bn, cg
	e = 0
	aR = m.G0
	d = aR - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aS == 8 {
		goto t
	}
u:
	aU = *(*int32)(unsafe.Add(a, _consts[31]))
	aV = Fn9980(m, aU, 8413189, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
w:
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-9) <= 4294967291 {
		goto x
	}
	E = l0 + 48
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a2 == 6 {
		goto y
	}
	V = 1
	W = Fn9542(m, E, V)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if W != 0 {
		X = W
		goto k
	}
	s = E
	t = V
	u = 4
	v = 9
d:
	Fn9525(m, v, t, 0, u, s)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	O = -1
l:
	m.G0 = b + 32
	if O == -1 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if b6&2 != 0 {
		goto A
	}
	cb = Fn5446(m, c, A, p)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if 0 <= cb {
		goto m
	}
	Fn9438(m, A)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	aX = Fn5545(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if 0 <= aX {
		goto w
	}
	Fn5012(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto v
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(aT-8)))
	if c != 0 {
		goto B
	}
	goto u
a:
	return
x:
	Fn9524(m, 5, 8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = e
	t = e
	u = e
	v = 1
	goto d
k:
	F = l0 - -64
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a5 == 4 {
		goto C
	}
	Y = 2
	a7 = Fn9548(m, F, b+16, Y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		L = F
		N = Y
		goto i
	}
D:
	G = l0 + 96
	Z = 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a9 == Z {
		goto E
	}
	bb = Fn9548(m, G, b+20, 4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		L = G
		N = Z
		goto i
	}
F:
	H = l0 + 112
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bd == 4 {
		goto G
	}
	aa = 5
	bf = Fn9548(m, H, b+12, aa)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		L = H
		N = aa
		goto i
	}
H:
	if x == 5 {
		g = e
		h = e
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ab == 3 {
		f = 1
		goto n
	}
	ac = 2
	if ab != ac {
		goto I
	}
	f = 0
n:
	if uint32(x) < 7 {
		g = f
		h = e
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if ag == 3 {
		j = 1
		goto o
	}
	ah = 2
	if ag != ah {
		goto J
	}
	j = 0
o:
	if x != 8 {
		g = f
		h = j
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if bj == 1 {
		g = f
		h = j
		goto c
	}
	bk = Fn5439(m, l0+160, b+28, b+24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		g = f
		h = j
		goto c
	}
	al = 0
	Fn8924(m, al, 2, 8536087, al)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	g = f
	h = j
c:
	y = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	bn = base.B2i32(I != 7)
	if I != 7 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	if bp != 0 {
		goto p
	}
	an = 0
	Fn8924(m, an, 2, 8391457, an)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	O = -1
	goto l
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	X = a3
	goto k
i:
	s = L
	t = N
	u = e
	v = 9
	goto d
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	goto D
E:
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	goto F
G:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	goto H
I:
	ad = 6
	ae = l0 + 128
	af = Fn9545(m, ae, ad)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if af == 2 {
		s = ae
		t = ad
		u = ac
		v = 9
		goto d
	}
	f = base.B2i32(af != 0)
	goto n
J:
	ai = 7
	aj = l0 + 144
	ak = Fn9545(m, aj, ai)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ak == 2 {
		s = aj
		t = ai
		u = ah
		v = 9
		goto d
	}
	j = base.B2i32(ak != 0)
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = g + h + base.B2i32(ao != J) + base.B2i32(ap != J) + base.B2i32(ao|ap != J) + 5
	if I != 7 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+24))
	ar = aq + bs + 1
L:
	Fn5440(m, b, ar, 9104321, 7)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn5479(m, b, X)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5476(m, b, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bx == 7 {
		goto M
	}
	k = Fn5552(m, c, y)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn5479(m, b, k)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if as&64 != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	at = bB - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto e
	}
	if as&128 != 0 {
		goto N
	}
	Fn9438(m, k)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
e:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5476(m, b, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if g != 0 {
		goto O
	}
P:
	if h != 0 {
		goto Q
	}
R:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bJ == 0 {
		goto q
	}
	if au == 0 {
		goto q
	}
	Fn5441(m, b, 9190189, 5)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5479(m, b, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
S:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5479(m, b, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
T:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bQ != 7 {
		goto r
	}
	Fn5441(m, b, 9036682, 4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if av == 0 {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+16))
	z = bT
	aw = av
U:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if bU == 0 {
		goto f
	}
	l = Fn5552(m, c, z)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn5479(m, b, l)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ax&64 != 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = bX - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto f
	}
	if ax&128 != 0 {
		goto V
	}
	Fn9438(m, l)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
f:
	az = aw - 1
	if az != 0 {
		z = z + (bS<<1&8 ^ 24)
		aw = az
		goto U
	}
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aA&64 != 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto g
	}
	if aA&128 != 0 {
		goto W
	}
	Fn9438(m, n)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aC&64 != 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto h
	}
	if aC&128 != 0 {
		goto X
	}
	Fn9438(m, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = b4
	O = 0
	goto l
K:
	ar = aq
	goto L
M:
	Fn5441(m, b, 9355702, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto e
N:
	Fn27978(m, k)
	a = m.M
	goto e
O:
	Fn5441(m, b, 9008345, 4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto P
Q:
	Fn5441(m, b, 9116945, 7)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto R
q:
	if au == 0 {
		goto T
	}
	Fn5441(m, b, 9089295, 4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto S
V:
	Fn27978(m, l)
	a = m.M
	goto f
W:
	Fn27978(m, n)
	a = m.M
	goto g
X:
	Fn27978(m, o)
	a = m.M
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	Fn9438(m, A)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if aH == 0 {
		goto Y
	}
	if aH&2 != 0 {
		goto s
	}
	B = Fn5458(m, c, d+12)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if B != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aE != 0 {
		goto ab
	}
ac:
	Fn11741(m, c+136, p)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+140))
	P = ca
	aG = b9
ad:
	if p != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p + P
	goto m
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(p) < uint32(b7-aF) {
		P = aF
		aG = aE
		goto ad
	}
	goto ac
ae:
	base.MemoryCopy(m, P+aG, A, p)
	goto af
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cg = Fn5486(m, l0, l1, c, 0, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
s:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = Fn5549(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(T))) = 3820
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(T)+4)) = uint8(cn)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if co != 10 {
		goto ag
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if aQ&65280 == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cs + 1
	goto b
Z:
	aI = 9121617
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aJ == 0 {
		goto ah
	}
	Q = B + 1
	q = aI
	R = 6
	w = aJ
ai:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != aK {
		C = q
		D = w
		goto j
	}
	if aK == 0 {
		C = q
		D = w
		goto j
	}
	if R == 0 {
		C = q
		D = w
		goto j
	}
	S = 1
	aL = q + S
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aM != 0 {
		Q = Q + S
		q = aL
		R = R - S
		w = aM
		goto ai
	}
	C = aL
	D = 0
j:
	aN = C
	aO = D
aj:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	Fn9438(m, B)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aO-cj == 0 {
		goto s
	}
	goto aa
ah:
	aN = aI
	aO = 0
	goto aj
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if aP&65280 == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cq + 1
	goto b
}
func Fn5542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cE, p, aN, cF, aO, aP, g, cG, cH, c, aQ, aR, cI, b, aS, q int32
	var aT, w, x, aU, cJ, aV, cK, aW, y, aX, z, cL, i, aY, cM, aZ int32
	var cN, cO, n, cP, cQ, cR, cS, a0, a1, a2, A, B, a3, cT, a4, cU int32
	var a5, C, a6, D, cV, cW, cX, r, a7, a8, E, F, a9, cY, ba, cZ int32
	var bb, G, bc, H, c0, c1, c2, I, bd, be, J, K, bf, c3, bg, c4 int32
	var bh, L, bi, N, c5, O, s, bj, P, Q, bk, c6, bl, c7, bm, R int32
	var bn, S, c8, j, bo, c9, bp, da, db, dc, dd, o, de, df, dg, dh int32
	var T, di, dj, dk, bq, br, U, V, bs, dl, bt, dm, bu, W, bv, X int32
	var bw, dn, bx, do, t, by, bz, Y, Z, bA, dp, bB, dq, bC, aa, bD int32
	var ab, dr, ds, dt, du, dv, ac, bE, bF, ad, ae, bG, dw, bH, dx, bI int32
	var af, bJ, ag, dy, ah, bK, bL, ai, aj, bM, dz, bN, dA, bO, ak, bP int32
	var al, dB, bQ, dC, dD, dE, dF, am, bR, dG, bS, k, bT, dH, dI, u int32
	var bU, dJ, dK, dL, bV, dM, dN, an, bW, bX, ao, ap, bY, dO, bZ, dP int32
	var b0, aq, b1, ar, dQ, b2, b3, b4, as, at, b5, dR, b6, dS, b7, au int32
	var b8, av, dT, v, b9, dU, aw, ca, dV, cb, h, cc, dW, dX, e, cd int32
	var ce, dY, f, cf, cg, ch, ax, ay, ci, dZ, cj, d0, ck, az, cl, aA int32
	var d1, d2, d3, d4, aB, d5, aC, cm, cn, aD, aE, co, d6, cp, d7, cq int32
	var aF, cr, aG, d8, cs, ct, cu, aH, aI, cv, d9, cw, ea, cx, aJ, cy int32
	var aK, eb, ec, ed, ee, ef, aL, eg, eh, ei, ej, aM, cz, l, cA, ek int32
	var cB, el, cC, d, em, cD int32
	var en, eo, ep, eq float64
	cE = m.G0
	p = cE - 16
	m.G0 = p
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aN != 0 {
		goto C
	}
D:
	cD = 0
E:
	m.G0 = p + 16
	return cD
c:
	Fn11873(m, d, 0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	cD = -1
	goto E
C:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = 0
	aP = aN
	g = cF
F:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cG&4 != 0 {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = cH
	aQ = g + 24
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aR == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if aR == 10 {
		goto I
	}
	b = g
J:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS != 4 {
		r = aS
		goto i
	}
	q = c + 16
	aT = 8439047
	if q == aT {
		goto K
	}
	w = q
	x = aT
	aU = 4
L:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[32]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[32]))))
	if aV == aW {
		goto M
	}
	z = aV - aW
j:
	if z == 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 != 4 {
		r = a1
		goto i
	}
	a2 = 8448181
	if q == a2 {
		goto O
	}
	A = q
	B = a2
	a3 = 4
P:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[32]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[32]))))
	if a4 == a5 {
		goto Q
	}
	D = a4 - a5
k:
	if D == 0 {
		goto R
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = cX
i:
	if r == 14 {
		goto S
	}
	I = r
T:
	if I == 11 {
		goto U
	}
	O = I
V:
	if O != 10 {
		t = O
		goto f
	}
	s = c + 16
	bj = 8459962
	if s == bj {
		goto W
	}
	P = s
	Q = bj
	bk = 10
X:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[32]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[32]))))
	if bl == bm {
		goto Y
	}
	S = bl - bm
l:
	if S != 0 {
		goto Z
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c8 != 6 {
		goto aa
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j == 0 {
		goto ab
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bo&64 != 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto g
	}
	if bo&128 == 0 {
		goto ac
	}
	Fn27978(m, j)
	a = m.M
g:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dd != 6 {
		goto ad
	}
ab:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if de&64 != 0 {
		T = o
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = df + 1
	T = o
m:
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = T
a:
	cC = aP - 1
	if cC != 0 {
		aO = c
		aP = cC
		g = aQ
		goto F
	}
	goto D
G:
	c = aO
	aQ = g + 16
	goto H
I:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	b = cI + 8
	goto J
K:
	z = 0
	goto j
ae:
	z = 0
	goto j
M:
	y = 1
	aX = aU - y
	if aX != 0 {
		w = w + y
		x = x + y
		aU = aX
		goto L
	}
	goto ae
N:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cL != 6 {
		goto af
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto ag
	}
ah:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cP&64 != 0 {
		a0 = n
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto a
af:
	d = 8438884
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	goto a
ai:
	cR = Fn11646(m, b)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	a0 = cR
	goto n
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aY&64 != 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = cM - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto h
	}
	if aY&128 != 0 {
		goto aj
	}
	Fn9438(m, i)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
h:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cO != 6 {
		goto ai
	}
	goto ah
aj:
	Fn27978(m, i)
	a = m.M
	goto h
b:
	return 0
O:
	D = 0
	goto k
ak:
	D = 0
	goto k
Q:
	C = 1
	a6 = a3 - C
	if a6 != 0 {
		A = A + C
		B = B + C
		a3 = a6
		goto P
	}
	goto ak
R:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cV == 4 {
		cW = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cW
		goto a
	}
	d = 8448076
	goto c
S:
	a7 = c + 16
	a8 = 8437691
	if a7 == a8 {
		goto al
	}
	E = a7
	F = a8
	a9 = 14
am:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[32]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[32]))))
	if ba == bb {
		goto an
	}
	H = ba - bb
o:
	if H == 0 {
		goto ao
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = c2
	goto T
al:
	H = 0
	goto o
ap:
	H = 0
	goto o
an:
	G = 1
	bc = a9 - G
	if bc != 0 {
		E = E + G
		F = F + G
		a9 = bc
		goto am
	}
	goto ap
ao:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch c0 - 4 {
	case 0:
	case 1:
		goto aq
	default:
		d = 8437414
		goto c
	}
	eo = Fn11645(m, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = eo
	goto a
aq:
	en = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = en
	goto a
f:
	if t == 13 {
		goto ar
	}
	ac = t
as:
	if ac == 3 {
		goto at
	}
	ah = ac
au:
	if ah != 4 {
		an = ah
		goto p
	}
	bK = c + 16
	bL = 8733714
	if bK == bL {
		goto av
	}
	ai = bK
	aj = bL
	bM = 4
aw:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[32]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+uint32(_consts[32]))))
	if bN == bO {
		goto ax
	}
	al = bN - bO
q:
	if al != 0 {
		goto ay
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dB&254 == 6 {
		goto az
	}
	d = 8532926
	goto c
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq != 10 {
		t = bq
		goto f
	}
	br = 8550255
	if s == br {
		goto aA
	}
	U = s
	V = br
	bs = 10
aB:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[32]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[32]))))
	if bt == bu {
		goto aC
	}
	X = bt - bu
r:
	if X == 0 {
		goto aD
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = do
	goto f
aa:
	dj = Fn11659(m, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(dj)
	goto a
ad:
	dg = Fn11646(m, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	T = dg
	goto m
ac:
	Fn9438(m, j)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	goto g
aE:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch da - 4 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
		d = 8437611
		goto c
	}
U:
	bd = c + 16
	be = 8437706
	if bd == be {
		goto aH
	}
	J = bd
	K = be
	bf = 11
aI:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[32]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[32]))))
	if bg == bh {
		goto aJ
	}
	N = bg - bh
s:
	if N == 0 {
		goto aE
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = c5
	goto V
aH:
	N = 0
	goto s
aK:
	N = 0
	goto s
aJ:
	L = 1
	bi = bf - L
	if bi != 0 {
		J = J + L
		K = K + L
		bf = bi
		goto aI
	}
	goto aK
W:
	S = 0
	goto l
aL:
	S = 0
	goto l
Y:
	R = 1
	bn = bk - R
	if bn != 0 {
		P = P + R
		Q = Q + R
		bk = bn
		goto X
	}
	goto aL
aF:
	eq = Fn11645(m, b)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = eq
	goto a
aG:
	ep = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = ep
	goto a
aA:
	X = 0
	goto r
aM:
	X = 0
	goto r
aC:
	W = 1
	bv = bs - W
	if bv != 0 {
		U = U + W
		V = V + W
		bs = bv
		goto aB
	}
	goto aM
aD:
	bw = 8608417
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dn != 4 {
		d = bw
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if bx < 0 {
		d = bw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bx
	goto a
ar:
	by = c + 16
	bz = 8715193
	if by == bz {
		goto aN
	}
	Y = by
	Z = bz
	bA = 13
aO:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[32]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[32]))))
	if bB == bC {
		goto aP
	}
	ab = bB - bC
t:
	if ab == 0 {
		goto aQ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = dv
	goto as
aN:
	ab = 0
	goto t
aR:
	ab = 0
	goto t
aP:
	aa = 1
	bD = bA - aa
	if bD != 0 {
		Y = Y + aa
		Z = Z + aa
		bA = bD
		goto aO
	}
	goto aR
aQ:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch dr - 4 {
	case 0:
		goto aS
	case 1:
	default:
		d = 8715170
		goto c
	}
	dt = Fn11633(m, b, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dt
	goto a
aS:
	ds = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ds
	goto a
p:
	if an == 8 {
		goto aT
	}
	b2 = an
aU:
	if b2 != 7 {
		goto u
	}
	b3 = c + 16
	b4 = 8770391
	if b3 == b4 {
		goto aV
	}
	as = b3
	at = b4
	b5 = 7
aW:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[32]))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[32]))))
	if b6 == b7 {
		goto aX
	}
	av = b6 - b7
v:
	if av != 0 {
		goto u
	}
	dT = m.G0
	v = dT - 16
	m.G0 = v
	b9 = -1
	if l0 == 0 {
		l = b9
		goto d
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dU != 7 {
		l = b9
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if ca != 0 {
		goto aY
	}
aZ:
	l = 0
d:
	m.G0 = v + 16
	if l == 0 {
		goto a
	}
	d = 8524192
	goto c
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = dN
	goto p
az:
	Fn5438(m, l0, b)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	goto a
a0:
	bQ = 8524164
	if l0 == 0 {
		d = bQ
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dC != 7 {
		d = bQ
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dD == 0 {
		goto a1
	}
a2:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bR == 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(am)+16))
	bS = bR
	k = dG
	bT = 0
a3:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if dH&4 != 0 {
		goto a4
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	u = dI
	bU = k + 24
a5:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if dJ == 0 {
		goto w
	}
	if u == 0 {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9268(m, dK, 8702339, u+16, k)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
w:
	bV = bS - 1
	if bV != 0 {
		bS = bV
		k = bU
		bT = u
		goto a3
	}
	goto a
at:
	bE = c + 16
	bF = 8702339
	if bE == bF {
		goto a6
	}
	ad = bE
	ae = bF
	bG = 3
a7:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[32]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[32]))))
	if bH == bI {
		goto a8
	}
	ag = bH - bI
x:
	if ag == 0 {
		goto a0
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = dy
	goto au
a6:
	ag = 0
	goto x
a9:
	ag = 0
	goto x
a8:
	af = 1
	bJ = bG - af
	if bJ != 0 {
		ad = ad + af
		ae = ae + af
		bG = bJ
		goto a7
	}
	goto a9
av:
	al = 0
	goto q
ba:
	al = 0
	goto q
ax:
	ak = 1
	bP = bM - ak
	if bP != 0 {
		ai = ai + ak
		aj = aj + ak
		bM = bP
		goto aw
	}
	goto ba
a1:
	dE = Fn9266(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dE
	goto a2
a4:
	u = bT
	bU = k + 16
	goto a5
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 16
	Fn8924(m, 0, 2, 9262559, p)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	goto a
bb:
	cA = 8617771
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ek != 4 {
		d = cA
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	if cB < 0 {
		d = cA
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cB
	goto a
aT:
	bW = c + 16
	bX = 8801388
	if bW == bX {
		goto bc
	}
	ao = bW
	ap = bX
	bY = 8
bd:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[32]))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[32]))))
	if bZ == b0 {
		goto be
	}
	ar = bZ - b0
y:
	if ar == 0 {
		goto bb
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = dQ
	goto aU
bc:
	ar = 0
	goto y
bf:
	ar = 0
	goto y
be:
	aq = 1
	b1 = bY - aq
	if b1 != 0 {
		ao = ao + aq
		ap = ap + aq
		bY = b1
		goto bd
	}
	goto bf
aV:
	av = 0
	goto v
bg:
	av = 0
	goto v
aX:
	au = 1
	b8 = b5 - au
	if b8 != 0 {
		as = as + au
		at = at + au
		b5 = b8
		goto aW
	}
	goto bg
aY:
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	cb = 0
	h = dV
	cc = ca
bh:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if dW&4 != 0 {
		goto bi
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e = dX
	cd = h + 24
bj:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ce == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	if ce == 10 {
		goto bk
	}
	f = h
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cf == 9 {
		goto bm
	}
	aC = cf
bn:
	if aC == 4 {
		goto bo
	}
	cs = aC
bp:
	if cs == 3 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(v))) = e + 16
	Fn8924(m, 0, 2, 9262584, v)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
e:
	cz = cc - 1
	if cz != 0 {
		cb = e
		h = cd
		cc = cz
		goto bh
	}
	goto aZ
bi:
	e = cb
	cd = h + 16
	goto bj
bk:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	f = dY + 8
	goto bl
bm:
	cg = e + 16
	ch = 8697147
	if cg == ch {
		goto bs
	}
	ax = cg
	ay = ch
	ci = 9
bt:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[32]))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[32]))))
	if cj == ck {
		goto bu
	}
	aA = cj - ck
z:
	if aA == 0 {
		goto bv
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = d5
	goto bn
bs:
	aA = 0
	goto z
bw:
	aA = 0
	goto z
bu:
	az = 1
	cl = ci - az
	if cl != 0 {
		ax = ax + az
		ay = ay + az
		ci = cl
		goto bt
	}
	goto bw
bv:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if d1 == 4 {
		goto bx
	}
	d3 = Fn11633(m, f, 0)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	aB = d3
by:
	if 6 < uint32(aB) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	goto e
bx:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = d2
	goto by
bz:
	l = -1
	goto d
bA:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if eg == 4 {
		goto bB
	}
	ei = Fn11633(m, f, 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto b
	}
	aM = ei
bC:
	if aM < 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aM * 1000
	goto e
bE:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ec == 4 {
		goto bF
	}
	ee = Fn11633(m, f, 0)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	aL = ee
bG:
	if aL < 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aL * 1000
	goto e
bo:
	cm = e + 16
	cn = 8801599
	if cm == cn {
		goto bI
	}
	aD = cm
	aE = cn
	co = 4
bJ:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[32]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[32]))))
	if cp == cq {
		goto bK
	}
	aG = cp - cq
A:
	if aG == 0 {
		goto bE
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = d8
	goto bp
bI:
	aG = 0
	goto A
bL:
	aG = 0
	goto A
bK:
	aF = 1
	cr = co - aF
	if cr != 0 {
		aD = aD + aF
		aE = aE + aF
		co = cr
		goto bJ
	}
	goto bL
bq:
	ct = e + 16
	cu = 8631089
	if ct == cu {
		goto bM
	}
	aH = ct
	aI = cu
	cv = 3
bN:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[32]))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[32]))))
	if cw == cx {
		goto bO
	}
	aK = cw - cx
B:
	if aK == 0 {
		goto bA
	}
	goto br
bM:
	aK = 0
	goto B
bP:
	aK = 0
	goto B
bO:
	aJ = 1
	cy = cv - aJ
	if cy != 0 {
		aH = aH + aJ
		aI = aI + aJ
		cv = cy
		goto bN
	}
	goto bP
bF:
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = ed
	goto bG
bH:
	l = -1
	goto d
bB:
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = eh
	goto bC
bD:
	l = -1
	goto d
}
func Fn5927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aS, b, r, x, Y, aT, aU, aV, aW, y, aX, i, aY, aZ, d int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, Z, ba, bb, bc, bd, be int32
	var bf, aa, bg, bh, bi, bj, bk, bl, bm, bn, bo, ab, ac, bp, ad, ae int32
	var z, bq, A, B, C, af, ag, ah, D, ai, E, br, bs, bt, aj, bu int32
	var ak, bv, s, al, bw, bx, t, am, by, an, ao, bz, bA, ap, F, bB int32
	var G, H, I, aq, ar, as, J, at, K, bC, bD, au, bE, bF, e, bG int32
	var j, k, L, bH, av, N, bI, O, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, aw, bX, bY, bZ, b0, f, b1, l, n, P int32
	var b2, ax, Q, b3, R, b4, b5, b6, b7, g, b8, ay, b9, az, ca, cb int32
	var cc, cd, ce, cf, cg, aA, ch, ci, cj, ck, h, cl, o, p, S, cm int32
	var aB, T, cn, U, co, cp, cq, cr, aC, aD, cs, ct, cu, cv, V, cw int32
	var q, cx, cy, u, W, v, X, aE, cz, cA, cB, cC, cD, cE, aF, cF int32
	var cG, aG, cH, cI, aH, cJ, cK, cL, cM, aI, cN, cO, cP, aJ, cQ, cR int32
	var cS, c int32
	var aK, aL, aM, cT, aN, cU, cV, aO, aP, aQ, cW, cX, aR, cY, cZ int64
	var c0, c1, c2, c3, c4, c5 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aU, aY, be, bl, bR, cb, ct, cx, cz, cC, cF, cH, cJ, cL, cO, cR
	w = l1
	aS = m.G0
	b = aS - 2128
	m.G0 = b
	r = l0 + 16
	x = r + w<<2
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y == 0 {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(w)
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = aW
	y = b + 1104
	aX = m.G0
	i = aX - 16
	m.G0 = i
	if y != 0 {
		goto n
	}
o:
	m.G0 = i + 16
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	aN = 1000
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	cV = base.I64_div_s(cU, aN)
	d = l0 + 83044
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+120)))
	if a1 != 1 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+120)))
	if a3 == 1 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = Fn5910(m, a5, 9350462, 15)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(a8)+120)) = uint16(a9)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+164))
	*(*int32)(unsafe.Add(a, uint32(Z)+164)) = ba + 15
e:
	bb = Fn5911(m, l0, l2, l3, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == -1 {
		goto r
	}
	aa = Fn5912(m, l0, l0+83024)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if aa <= 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+120)))
	if bj == 1 {
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	switch bn - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
f:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cv != 0 {
		goto w
	}
	u = 0
x:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	if W != 0 {
		v = u
		X = W
		goto g
	}
	if u == 0 {
		goto p
	}
	v = u
	X = W
g:
	if X&65535 != 0 {
		goto y
	}
	if (v^1)&base.B2i32(aa != -1) == 0 {
		goto z
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = aI
	c = aI
b:
	m.G0 = b + 2128
	return base.I32_extend16_s(c)
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aT = *(*int32)(unsafe.Add(a, _consts[37]))
	aU = Fn10001(m, aT, 0, 8597841, b)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		c = 65535
		goto b
	}
a:
	return 0
n:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	aY = Fn27713(m, 0, 1000, i+8)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aL = 1000000000
	aM = base.I64_div_u_s(aK, aL)
	*(*int64)(unsafe.Add(a, uint32(y))) = aM
	aZ = base.I32_div_u_s(base.I32_wrap_i64(aK-aM*aL), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(aZ)
	goto o
h:
	cQ = *(*int32)(unsafe.Add(a, _consts[37]))
	cR = Fn9980(m, cQ, aJ, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	c = 65535
	goto b
q:
	cN = *(*int32)(unsafe.Add(a, _consts[37]))
	cO = Fn9980(m, cN, 8454771, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c = 65535
	goto b
r:
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	be = Fn9980(m, bd, 8597969, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = 65535
	goto b
s:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))))
	v = 0
	X = bh
	goto g
t:
	bk = *(*int32)(unsafe.Add(a, _consts[37]))
	bl = Fn9980(m, bk, 8761383, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = 65535
	goto b
v:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ce = Fn9111(m, b+1104, 1024, 8431132, b - -64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	aA = Fn11250(m, cg, b+1104, ce)
	a = m.M
	if aA != 0 {
		goto A
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))))
	h = Fn9462(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = o
	*(*uint16)(unsafe.Add(a, uint32(h)+36)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ck)
	p = h + 8
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*float64)(unsafe.Add(a, uint32(S)+24))
	c5 = *(*float64)(unsafe.Add(a, uint32(S)+32))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+68)))
	aB = 0
	T = Fn5544(m, d, cj, ci, c4, c5, cm, aB, aB)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+20))
	Fn5436(m, T, cp, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aC = h
B:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = aD
	if aD != 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, _consts[37]))
	ct = Fn9980(m, cs, 8653539, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	c = 65535
	goto b
u:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))))
	ab = *(*int32)(unsafe.Add(a, uint32(r+bo<<2)))
	if ab != 0 {
		goto C
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT
	bU = Fn9111(m, b+1104, 1024, 8952218, b+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	aw = Fn11250(m, bW, b+1104, bU)
	a = m.M
	if aw != 0 {
		goto D
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))))
	f = Fn9462(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l
	*(*uint16)(unsafe.Add(a, uint32(f)+36)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(b0)
	n = f + 8
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*float64)(unsafe.Add(a, uint32(P)+24))
	c3 = *(*float64)(unsafe.Add(a, uint32(P)+32))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+68)))
	ax = 0
	Q = Fn5544(m, d, bZ, bY, c2, c3, b2, ax, ax)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	Fn5436(m, Q, b5, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	g = f
d:
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+36)) = uint16(b8)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(r+ay<<2))) = g
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = az
	if az != 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, _consts[37]))
	cb = Fn9980(m, ca, 8653576, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	c = 65535
	goto b
C:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	if bp != ad {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	if z != bq {
		goto j
	}
	A = 0
	if z == A {
		E = A
		goto k
	}
	B = ae + 16
	C = d
	af = z
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ag == ah {
		goto F
	}
	E = ag - ah
k:
	if E == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	br = Fn9111(m, b+1104, 1024, 8952218, b+48)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	aj = Fn11250(m, bt, b+1104, br)
	a = m.M
	if aj != 0 {
		goto G
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))))
	bv = *(*int32)(unsafe.Add(a, uint32(r+ak<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(bv)+40))
	if s == 0 {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if al != 0 {
		goto I
	}
J:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	e = Fn9462(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ak)
	k = e + 8
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*float64)(unsafe.Add(a, uint32(L)+24))
	c1 = *(*float64)(unsafe.Add(a, uint32(L)+32))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(L)+68)))
	av = 0
	N = Fn5544(m, d, bF, bE, c0, c1, bH, av, av)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(O)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Fn5436(m, N, bK, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	bO = Fn9111(m, b+80, 1024, 8952218, b+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = e
	bR = Fn11292(m, bQ, b+80, bO, b+1104)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	g = e
	goto d
F:
	D = 1
	ai = af - D
	if ai != 0 {
		B = B + D
		C = C + D
		af = ai
		goto E
	}
	E = A
	goto k
G:
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = bu
	goto d
H:
	aJ = 9220947
	goto h
I:
	bw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = bx
	am = al
K:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if by == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if an == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))))
	if bz != bA {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	F = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	if F != bB {
		goto c
	}
	G = 0
	if F == G {
		K = G
		goto l
	}
	H = ap + 16
	I = d
	aq = F
L:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ar == as {
		goto M
	}
	K = ar - as
l:
	if K != 0 {
		goto c
	}
	bC = Fn5924(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto i
	}
	aJ = 8596419
	goto h
c:
	au = am - 1
	if au != 0 {
		t = t + (bw<<1&8 ^ 24)
		am = au
		goto K
	}
	goto J
M:
	J = 1
	at = aq - J
	if at != 0 {
		H = H + J
		I = I + J
		aq = at
		goto L
	}
	K = G
	goto l
D:
	bX = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = bX
	goto d
A:
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = ch
	goto B
w:
	V = b + 1104
	cw = m.G0
	q = cw - 16
	m.G0 = q
	if V != 0 {
		goto N
	}
O:
	m.G0 = q + 16
	cW = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	aR = 1000
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	cZ = base.I64_div_s(cY, aR)
	u = base.B2i32(cW <= cX*aR-base.I64_extend32_s(cT*aN+cV)+cZ)
	goto x
N:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	cx = Fn27713(m, 0, 1000, q+8)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aP = 1000000000
	aQ = base.I64_div_u_s(aO, aP)
	*(*int64)(unsafe.Add(a, uint32(V))) = aQ
	cy = base.I32_div_u_s(base.I32_wrap_i64(aO-aQ*aP), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(cy)
	goto O
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if aE != 0 {
		goto P
	}
Q:
	cB = *(*int32)(unsafe.Add(a, _consts[37]))
	cC = Fn9980(m, cB, 9245642, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	c = 65535
	goto b
P:
	cz = Fn11308(m, 25636484, aE)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto Q
z:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	aF = 1
	cF = Fn5447(m, cE, aF, aF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if aG != 0 {
		goto R
	}
S:
	aH = *(*int32)(unsafe.Add(a, _consts[37]))
	if v != 0 {
		goto T
	}
	cL = Fn9980(m, aH, 9288214, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	c = 65535
	goto b
R:
	cH = Fn11308(m, 25636484, aG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto S
T:
	cJ = Fn9980(m, aH, 9288159, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	c = 65535
	goto b
}
func Fn7519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aR = Fn27950(m, l2, 9225977)
	a = m.M
	T = aR + l2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aS != 0 {
		goto u
	}
	D = i
v:
	aT = Fn27950(m, l2, 9225989)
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
	Fn9217(m, l0, l5, l3, 34, 8852988, X)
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
	ac = 8625294
	ad = 8390214
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aZ = Fn27955(m, ac)
	a = m.M
	ae = Fn11250(m, aY, ac, aZ)
	a = m.M
	if ae == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = Fn27955(m, ad)
	a = m.M
	a2 = Fn11250(m, a0, ad, a1)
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
	Fn9217(m, l0, l5, l3, 36, 8853682, ag)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = ag
	goto b
C:
	Y = 97
	Z = Fn27947(m, l2, Y)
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
	Fn9217(m, l0, l5, l3, 36, 8525346, W)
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
	c = Fn7520(m, l0, l1, l3, l5, b+128, b+684, b+136, b+132)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if c == 0 {
		goto H
	}
	a7 = Fn9240(m, c, 9350478, 8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(z)
	a9 = Fn9244(m, c, b+160, 511, z)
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
	bf = Fn9244(m, c, b+160, 511, 0)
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
	Fn9217(m, l0, l5, l3, 54, 9036531, b)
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
	Fn9438(m, x)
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
	a3 = Fn7556(m, l0, l1, l2, l3, l4, l5)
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
	ah = Fn27940(m, b+160, E, 10)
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
	Fn9247(m, c, 9350344, b+112)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(ai)
	bk = Fn9244(m, c, b+160, 511, ai)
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
	bq = Fn27940(m, b+160, 0, 10)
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
	P = Fn7521(m, c, b+144, b+140)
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
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	Q = P
	R = t
	B = 0
l:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aH != 0 {
		goto V
	}
	aI = 9215187
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 160
	Fn9247(m, c, 9349649, b+48)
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
	b4 = Fn11843(m, b+120, 0, 8952043, b+32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	S = 0
	g = Fn9276(m, b6, b4, 8, 2, S, S, l5, b+124, S)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9438(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if g == 0 {
		goto Z
	}
	C = Fn7522(m, c, b+160)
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
	cc = Fn9230(m, g, 3)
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
	bs = Fn9244(m, c, b+160, 511, 0)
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
	Fn9217(m, l0, l5, l3, 18, 8930134, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 20
	w = d
	goto e
ac:
	*(*int32)(unsafe.Add(a, _consts[45])) = 44
	w = d
	goto e
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	Q = P
	R = t
	B = 0
	goto l
d:
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bZ
	Q = k
	R = l
	B = n
	goto l
ad:
	aG = Fn7521(m, c, b+144, b+140)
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
	Fn9217(m, l0, l5, l3, 57, 8953973, b - -64)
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
	aD = 8625294
	aE = 8786903
	bI = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bJ = Fn27955(m, aD)
	a = m.M
	aF = Fn11250(m, bI, aD, bJ)
	a = m.M
	if aF == 0 {
		goto af
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aF)))
	bL = Fn27955(m, aE)
	a = m.M
	bM = Fn11250(m, bK, aE, bL)
	a = m.M
	L = bM
ag:
	if L == 0 {
		N = K
		goto n
	}
	bN = Fn11659(m, L)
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
	Fn9247(m, c, 9350355, b+96)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	O = Fn7522(m, c, b+160)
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
	ak = Fn27947(m, b+160, aj)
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
	Fn9234(m, l5, 5, ay, b+160, d, ay, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	h = r
q:
	j = Fn7521(m, c, b+144, b+140)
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
	az = 8625294
	aA = 8523177
	bA = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bB = Fn27955(m, az)
	a = m.M
	aB = Fn11250(m, bA, az, bB)
	a = m.M
	if aB == 0 {
		goto aq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	bD = Fn27955(m, aA)
	a = m.M
	bE = Fn11250(m, bC, aA, bD)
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
	Fn9247(m, c, 9350157, b+80)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	J = Fn7522(m, c, b+160)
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
	Fn9265(m, g, l5)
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
	Fn9234(m, l5, 7, v, v, v, v, B)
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
	ci = Fn9277(m, g, 57, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if 0 <= ci {
		goto at
	}
au:
	Fn9217(m, l0, l5, l3, 56, 8853939, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn9230(m, g, 3)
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
	Fn8076(m, p)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	f = g
	goto b
at:
	ck = Fn9278(m, g, 1)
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
	Fn8076(m, aL)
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
	Fn9234(m, l5, 9, 2, b+160, e, aM, aM)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
t:
	cv = Fn9230(m, c, 3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 160
	Fn9217(m, l0, l5, l3, 60, 8563597, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto P
Q:
	Fn27978(m, x)
	a = m.M
	f = o
	goto b
}
func Fn9311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bu, e, O, d, ao, P, bv, ap, Q, s, R, x, y, aq, ar int32
	var as, t, z, at, au, av, bw, aw, bx, S, T, ax, by, ay, az, bz int32
	var U, bA, bB, aA, aB, aC, aD, bC, bD, aE, bE, bF, aF, bG, bH, bI int32
	var bJ, aG, bK, bL, bM, A, bN, bO, aH, aI, bP, bQ, bR, bS, bT, bU int32
	var V, bV, aJ, aK, aL, B, f, bW, bX, bY, aM, W, bZ, aN, aO, aP int32
	var C, g, b0, b1, b2, aQ, aR, X, b3, Y, b4, h, Z, b5, D, E int32
	var b6, aS, aT, aU, b7, aa, i, b8, b9, aV, ca, aW, cb, aX, aY, aZ int32
	var a0, a1, cc, a2, ab, u, cd, ac, a3, ce, a4, a5, cf, cg, ch, ad int32
	var a6, ae, ci, af, a7, F, a8, G, a9, H, I, j, ag, J, cj, k int32
	var ba, ck, bb, bc, bd, cl, ah, l, cm, cn, ai, co, be, bf, bg, cp int32
	var bh, v, cq, o, cr, cs, ct, b, bi, cu, cv, aj, cw, cx, ak, al int32
	var bj, K, cy, cz, cA, bk, cB, bl, cC, cD, bm, cE, cF, w, bn, am int32
	var n, bo, cG, cH, bp, cI, cJ, L, cK, cL, cM, cN, c int32
	var bq, cO, cP, cQ, br, an, bs, bt, cR, cS, p, q, r int64
	_, _ = cD, cF
	N = 0
	bu = m.G0
	e = bu - 288
	m.G0 = e
	O = -2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == N {
		c = O
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto t
	default:
		c = O
	case 3:
		goto u
	case 6:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	}
a:
	m.G0 = e + 288
	return c
i:
	c = 0
	goto a
v:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch bM - 2 {
	case 0:
		goto y
	default:
		c = O
		goto a
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	}
w:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Fn9574(m, l3, 8437811, 9, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Fn9574(m, l3, 8929180, 7, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	aG = 3
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	Fn9574(m, l3, 8768745, aG, int32(uint32(bK&8)>>(uint(aG)%32)))
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	goto i
u:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cS
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(aF)
	c = aF
	goto a
t:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = base.B2i32(l2 != 0)
	bE = Fn8974(m, bD, aE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		c = -1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aE)
	c = bC
	goto a
x:
	if l2 == -1 {
		goto E
	}
	br = base.I64_extend_i32_s(l2)
F:
	an = br
	bs = 0
G:
	ao = -1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == ao {
		c = ao
		goto a
	}
	if l2 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 12801
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	ap = 0
	Q = e + 32
	s = 1
	if 2147483 <= uint64(an) {
		goto J
	}
	R = base.I32_wrap_i64(an*1000 + bs)
K:
	x = Q
	y = 1
L:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= aq {
		goto M
	}
	if uint32(y) < uint32(s) {
		goto j
	}
N:
	bz = Fn12024(m, Q, s, R)
	a = m.M
	U = bz
k:
	if U <= 0 {
		c = ap
		goto a
	}
	bA = int32(*(*int16)(unsafe.Add(a, uint32(e)+38)))
	if bA <= 0 {
		c = ap
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = bB
O:
	aB = Fn12015(m, aA, e+32, 1, 65)
	a = m.M
	if aB == 0 {
		c = -1
		goto a
	}
	aC = 0
	if aC <= aB {
		c = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[45]))
	c = 0 - base.B2i32(aD != 6)&base.B2i32(aD != 35)
	goto a
E:
	bq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if bq != -1 {
		cP = *(*int64)(unsafe.Add(a, uint32(d)+16))
		cQ = base.I64_div_s(cP, int64(1000))
		an = bq
		bs = cQ
		goto G
	}
	cO = int64(*(*int32)(unsafe.Add(a, _consts[50])))
	br = cO
	goto F
H:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if bv&4 == 0 {
		aA = P
		goto O
	}
	goto I
J:
	R = -1
	goto K
j:
	x = x + 8
	y = y + 1
	goto L
l:
	if ar == as {
		goto N
	}
	t = Fn27977(m, 8)
	a = m.M
	if t != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 48
	U = -1
	goto k
M:
	ar = Fn12031(m, aq)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(s) <= uint32(y) {
		goto l
	}
	if ar != as {
		goto l
	}
	goto j
P:
	z = 0
	at = s
Q:
	au = z + t
	bt = *(*int64)(unsafe.Add(a, uint32(Q+z)))
	*(*int64)(unsafe.Add(a, uint32(au))) = bt
	av = base.I32_wrap_i64(bt)
	if 0 <= av {
		goto R
	}
S:
	aw = at - 1
	if aw != 0 {
		z = z + 8
		at = aw
		goto Q
	}
	bx = Fn12024(m, t, s, R)
	a = m.M
	S = t + 6
	T = e + 38
	ax = 1
T:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(by)
	ay = 8
	az = ax - 1
	if az != 0 {
		S = S + ay
		T = T + ay
		ax = az
		goto T
	}
	Fn27978(m, t)
	a = m.M
	U = bx
	goto k
R:
	bw = Fn12031(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = bw
	goto S
b:
	return 0
D:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cL)>>1)&12)+uint32(_consts[51])))
	cN = Fn12020(m, cK, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = cN
	goto i
B:
	ad = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	af = base.B2i32(ci&3 != ad)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	F = (l3 + 56) & (a7 << 30 >> 31)
	a8 = ad - a7&1
	G = a8 & (l3 + 48)
	a9 = a8 & (l3 + 52)
	H = m.G0
	I = H + -64
	m.G0 = I
	if G|F != 0 {
		goto U
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = Fn12015(m, cI, a6, ae, af)
	a = m.M
	L = cJ
e:
	m.G0 = I - -64
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = L
	c = ad
	goto a
C:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	Y = b3 & 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if Z != 0 {
		goto V
	}
	cd = Fn12016(m, h, aR, X, Y)
	a = m.M
	ac = cd
W:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ac
	a3 = 0
	if ac != -1 {
		c = a3
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[45]))
	a4 = 0
	a5 = Fn8972(m, ce, a4, a4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a5
	Fn9216(m, l0, 0, 2, 1, 54, 8580213, e+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	Fn9438(m, a5)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	c = a3
	goto a
A:
	W = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aO = W - aN&1
	aP = 48
	C = m.G0
	g = C + -64
	m.G0 = g
	q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	b0 = Fn12012(m, bZ, C+-48, C+-52)
	a = m.M
	if b0 == W {
		goto X
	}
	aQ = -1
Y:
	m.G0 = g - -64
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aQ
	c = W
	goto a
z:
	V = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aK = V - aJ&1
	aL = 48
	B = m.G0
	f = B + -64
	m.G0 = f
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aL
	bW = Fn12011(m, bV, B+-48, B+-52)
	a = m.M
	if bW == V {
		goto Z
	}
	aM = -1
aa:
	m.G0 = f - -64
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aM
	c = V
	goto a
y:
	A = 0
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	aH = Fn12007(m, bN, bO)
	a = m.M
	if aH != 0 {
		goto ab
	}
	aI = A
ac:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aI
	if aH == 0 {
		c = A
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bP&4 == 0 {
		c = A
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[45]))
	bR = Fn8972(m, bQ, e+32, 256)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	bT = Fn11845(m, 0, 8580213, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = bT
	c = A
	goto a
ab:
	aI = -1
	goto ac
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8970(m, B+-48, bX, (l3+56)&(aJ<<30>>31), aK&(l3+aL), aK&(l3+52))
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	aM = 0
	goto aa
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8970(m, C+-48, b1, (l3+56)&(aN<<30>>31), aO&(l3+aP), aO&(l3+52))
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	aQ = 0
	goto Y
V:
	b5 = m.G0
	D = b5 - 160
	m.G0 = D
	E = -1
	if h < 0 {
		goto ad
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b6 <= h {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, _consts[53]))
	if aS == 0 {
		goto af
	}
	aT = aS + h*20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 0 <= aU {
		aa = aU
		goto m
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if b7 != 1 {
		aa = h
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 8
	aa = -1
m:
	i = aa
f:
	if i < 0 {
		u = E
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[54]))
	if b8 <= i {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[55]))
	aV = b9 + i*12
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ca != 1 {
		goto n
	}
	if Z == 0 {
		aX = N
		aY = N
		goto o
	}
	aW = Fn12005(m, Z, b4, D)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if 0 <= aW {
		aX = D
		aY = aW
		goto o
	}
	u = E
c:
	m.G0 = D + 160
	ac = u
	goto W
ad:
	i = h
	goto f
ae:
	i = h
	goto f
af:
	i = h
	goto f
o:
	aZ = 2147483647
	if uint32(aZ) <= uint32(X) {
		goto ag
	}
	a0 = X
ah:
	a1 = Y & 1
	if Y&64 == 0 {
		goto ai
	}
aj:
	a2 = a1 | 2
ak:
	ab = m.Gophper.Sock_send(m, i, aR, a0, a2, aX, aY)
	a = m.M
	if 0 <= ab {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 0 - ab
	u = E
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[45])) = 57
	u = E
	goto c
ag:
	a0 = aZ
	goto ah
ai:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if cc != 1 {
		a2 = a1
		goto ak
	}
	goto aj
al:
	u = ab
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 48
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = H + -48
	J = H + -52
	cj = m.G0
	k = cj - 176
	m.G0 = k
	ba = -1
	if j < 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, _consts[52]))
	if ck <= j {
		goto an
	}
	bb = *(*int32)(unsafe.Add(a, _consts[53]))
	if bb == 0 {
		goto ao
	}
	bc = bb + j*20
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 0 <= bd {
		ah = bd
		goto p
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if cl != 1 {
		ah = j
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 8
	ah = -1
p:
	l = ah
g:
	if l < 0 {
		n = ba
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, _consts[54]))
	if cm <= l {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, _consts[55]))
	ai = cn + l*12
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if co != 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	be = 2147483647
	if uint32(be) <= uint32(ae) {
		goto ap
	}
	bf = ae
aq:
	bg = af & 1
	if af&64 == 0 {
		goto ar
	}
as:
	bh = bg | 2
at:
	v = m.Gophper.Sock_recv(m, l, a6, bf, bh, k+16, int32(159), k+12)
	a = m.M
	if J == 0 {
		goto h
	}
	if ag == 0 {
		goto h
	}
	if v < 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = k + 16
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(cq+o))) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ct = m.G0
	b = ct - 96
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	if cs == 3 {
		goto au
	}
	aj = Fn27961(m, o, 58)
	a = m.M
	if aj == 0 {
		goto av
	}
	cx = Fn27927(m, aj+1)
	a = m.M
	ak = aj - o
	al = cx
aw:
	bj = 47
	if uint32(bj) <= uint32(ak) {
		goto ax
	}
	K = ak
ay:
	if K != 0 {
		goto az
	}
aA:
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(K+b))) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cz == 91 {
		goto aB
	}
	bm = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bm)
	cE = Fn1795(m, al&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(cE)
	cF = Fn27767(m, bm, b, b+48|4)
	a = m.M
	w = 16
r:
	if ag == 0 {
		goto s
	}
	if J == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(w) < uint32(bn) {
		goto aC
	}
	am = bn
aD:
	if am != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(J))) = w
s:
	m.G0 = b + 96
	n = v
d:
	m.G0 = k + 176
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bo != 0 {
		goto aG
	}
	if F != 0 {
		goto aH
	}
aI:
	if G == 0 {
		L = n
		goto e
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = bp
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	L = n
	goto e
am:
	l = j
	goto g
an:
	l = j
	goto g
ao:
	l = j
	goto g
q:
	*(*int32)(unsafe.Add(a, _consts[45])) = 57
	n = ba
	goto d
ap:
	bf = be
	goto aq
ar:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if cp != 1 {
		bh = bg
		goto at
	}
	goto as
h:
	if 0 <= v {
		n = v
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 0 - v
	n = -1
	goto d
au:
	bi = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bi)
	cu = Fn27959(m, b+48|2, o, 107)
	a = m.M
	cv = Fn27955(m, cu)
	a = m.M
	w = cv + bi
	goto r
av:
	cw = Fn27955(m, o)
	a = m.M
	ak = cw
	al = 0
	goto aw
ax:
	K = bj
	goto ay
az:
	base.MemoryCopy(m, b, o, K)
	goto aA
aB:
	cA = Fn27955(m, b)
	a = m.M
	bk = 1
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+b-bk))) = uint8(cB)
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bl)
	cC = Fn1795(m, al&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(cC)
	cD = Fn27767(m, bl, b|bk, b+48|8)
	a = m.M
	w = 32
	goto r
aC:
	am = w
	goto aD
aE:
	base.MemoryCopy(m, ag, b+48, am)
	goto aF
aG:
	Fn8970(m, H+-48, bo, F, G, a9)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	L = n
	goto e
aH:
	cH = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	goto aI
}
func Fn9439(m *base.Module, l0 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	al = i + aY - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	K = aX ^ aZ ^ al
	am = 8
	if int32(uint32((K^base.I32_rotr(K, int32(16)))&-16711936)>>(uint(am)%32))^base.I32_rotr(K, am) == J {
		i = J
		ad = ak
		goto q
	}
	Fn9435(m, 8903246)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn9435(m, 8903246)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn9435(m, 8903246)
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
	Fn9435(m, 8903246)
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
	Fn9435(m, 8903246)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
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
	Fn9435(m, 8903246)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	ar = c + a4 - 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	N = a3 ^ a5 ^ ar
	as = 8
	if e != int32(uint32((N^base.I32_rotr(N, int32(16)))&-16711936)>>(uint(as)%32))^base.I32_rotr(N, as) {
		goto I
	}
	goto O
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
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
	Fn9435(m, 8903246)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn9435(m, 8903246)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn9435(m, 8903246)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn9435(m, 8903246)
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
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57])))
	if bf != int32(uint32(y)>>16)&1023 {
		*(*int32)(unsafe.Add(a, uint32(R))) = S | -2147483648
		bi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
		B = bi
		n = h
		o = k
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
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
	Fn27978(m, f)
	a = m.M
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ab != 0 {
		goto ab
	}
	Fn27978(m, b)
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
func Fn9629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aO, d, aP, I, J, aQ, aR, aS, k, K, t, L, N, u, e, aT int32
	var p, aU, aV, v, b, aW, aX, aY, aZ, f, O, a0, w, P, Q, R int32
	var S, T, x, g, a1, q, U, a2, a3, y, z, a4, V, A, W, r int32
	var s, a5, X, a6, a7, Y, B, Z, C, h, D, aa, a8, a9, i, ba int32
	var ab, bb, ac, bc, bd, be, bf, ad, ae, af, ag, ah, bg, bh, bi, bj int32
	var bk, E, ai, bl, aj, bm, bn, bo, bp, bq, br, bs, F, ak, bt, bu int32
	var l, bv, bw, bx, al, by, bz, bA, bB, am, an, ao, ap, aq, ar, bC int32
	var bD, bE, bF, bG, as, bH, bI, bJ, at, bK, bL, bM, bN, G, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, au, bY, c, bZ, b0, av, aw, b1 int32
	var b2, b3, b4, b5, ax, b6, b7, ay, b8, b9, ca, cb, az, cc, cd, n int32
	var ce, cf, cg, aA, ch, ci, cj, aB, aC, ck, aD, aE, j, aF, cl, cm int32
	var aG, cn, co, aH, aI, cp, o, cq, cr, cs, aJ, ct, cu, aK, aL, cv int32
	var cw, cx, cy, aM, cz, cA, cB, aN, cC, cD int32
	var cE, cF, H int64
	_, _, _, _ = a2, bd, by, cv
	aO = m.G0
	d = aO - 48
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	I = aP & 33554431
	if I == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J | 256
	if l3&128 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J | 2097408
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aQ == 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, _consts[60]))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 40 <= uint32(K-t) {
		goto s
	}
	L = 56
	N = K - k
	if uint32(N) <= uint32(L) {
		goto t
	}
	u = N
u:
	e = Fn9485(m, u)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[60])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + u
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 56
	p = e + 16
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aU != 11 {
		b = p
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = aV & -4097
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	if l3&16 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v | 33554432
	b = p
e:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aW != 6 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if aY&64 != 0 {
		goto i
	}
	Fn9838(m, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	f = l3 | base.B2i32(l3&7 == 0)
	if f&7297 == 129 {
		goto x
	}
	O = l3 & 7168
	if O == 0 {
		g = f
		goto j
	}
	if I == 0 {
		goto y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(f&7<<1)+uint32(_consts[61]))))
	if uint32(O) < uint32(a0) {
		goto z
	}
	w = f & -7169
	P = 1025
	if f&P == P {
		goto A
	}
	Q = f
B:
	R = 2050
	if l3&R == R {
		goto C
	}
	S = Q
D:
	T = 4100
	if l3&T == T {
		goto E
	}
	x = S
F:
	g = int32(uint32(x)>>7)&32 | x
j:
	if g&512 == 0 {
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
c:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bQ != 1 {
		c = l1
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+76)))
	if bS == 1 {
		goto G
	}
	au = l1
H:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if bY != 0 {
		goto I
	}
	c = au
l:
	if g&1 != 0 {
		goto J
	}
	if g&4 != 0 {
		goto K
	}
	ay = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b9 == ay {
		goto L
	}
	az = 0
M:
	cc = Fn9851(m, 9226329, ay, c+16, b8, az)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	n = cc
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	ce = *(*int32)(unsafe.Add(a, _consts[62]))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ch != 1 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+76)))
	if cj != 1 {
		goto m
	}
	if base.I32_wrap_i64(int64(uint64(H)>>32))&4194304 == 0 {
		goto N
	}
	aB = base.I32_wrap_i64(H)
	aC = aB + 4
	ck = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = aC
	aE = aC + ck<<3
O:
	j = aD
P:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aF&16777216 != 0 {
		goto Q
	}
	if aF&4194304 == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = aH + 4
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	o = aI
R:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	if cq&1 != 0 {
		goto S
	}
T:
	aK = o + 8
	if uint32(aK) < uint32(aI+cp<<3) {
		o = aK
		goto R
	}
n:
	aL = j + 8
	if uint32(aL) < uint32(aE) {
		j = aL
		goto P
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	cv = Fn11285(m, l0+88, c, d+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.G0 = d + 48
	return b
r:
	aR = Fn9436(m, 40)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		b = aR
		goto e
	}
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 40
	p = t
	goto v
t:
	u = L
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v | 67108864
	b = p
	goto e
I:
	Fn11865(m, 16, 8903637, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cB
	if cA == 1 {
		goto U
	}
	aN = 64
V:
	Fn11865(m, aN, 8394068, d+16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cx == 1 {
		goto W
	}
	aM = 64
X:
	Fn11865(m, aM, 8811955, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	g = f | 2048
	goto j
A:
	Q = w
	goto B
C:
	S = w
	goto D
E:
	x = w
	goto F
k:
	q = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto Y
	}
	y = U
Z:
	z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z+(a4|y)<<2)))
	if V == -1 {
		goto aa
	}
	A = V + z
	W = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if W == l1 {
		C = A
		goto o
	}
	r = A
	s = W
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a5 != y {
		goto g
	}
	if s == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X != a6 {
		goto g
	}
	a7 = Fn27942(m, s+16, l1+16, X)
	a = m.M
	if a7 == 0 {
		C = r
		goto o
	}
g:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Y == -1 {
		goto ac
	}
	B = Y + z
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z != l1 {
		r = B
		s = Z
		goto ab
	}
	C = B
o:
	h = C
p:
	if g&16 != 0 {
		goto ad
	}
	if h != 0 {
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = 1
	ao = am + an
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = am<<(uint(ap)%32) + 32
	aq = ao << (uint(ap) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bC == an {
		goto af
	}
	bF = Fn9486(m, ar, aq)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	as = bF
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = as
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bH != 1 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = Fn9492(m, bI, bJ<<2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = at
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(at+bL<<2-4))) = b
q:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	G = bM + (bN-32)&-16
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(G))) = cF
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = base.B2i32(bP == 0)
	goto c
Y:
	a2 = Fn11765(m, l1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = a3
	goto Z
aa:
	h = 0
	goto p
ac:
	h = 0
	goto p
ad:
	if h != 0 {
		goto ah
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = 1
	af = ad + ae
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = af
	ag = af << 4
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bg == ae {
		goto ai
	}
	bj = Fn9486(m, ah, ag)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	E = bj
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	ai = E
ak:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = ai + bl<<4
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(aj))) = cE
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bn != 0 {
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bo != 1 {
		c = l1
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+76)))
	if bq != 1 {
		goto c
	}
	br = Fn11877(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = br
	goto c
ah:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn11796(m, a8+aa<<4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if i == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ba != l0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab&64 != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = bb - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto b
	}
	if ab&128 != 0 {
		goto al
	}
	Fn9438(m, i)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	bd = Fn11308(m, q, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = bf
	goto ak
al:
	Fn27978(m, i)
	a = m.M
	goto b
ai:
	bh = Fn9492(m, ah, ag)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	E = bh
	goto aj
ae:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn11796(m, bt+(ak-32)&-16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if l == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bv != l0 {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bw&64 != 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	al = bx - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto d
	}
	Fn27978(m, l)
	a = m.M
d:
	by = Fn11308(m, q, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(bA+int32(uint32(bB-32)>>2)&1073741820))) = b
	goto q
af:
	bD = Fn9492(m, ar, aq)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = bD
	goto ag
G:
	bT = *(*int32)(unsafe.Add(a, _consts[62]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bU&64 == 0 {
		goto am
	}
an:
	bW = m.T0[bT].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	au = bW
	goto H
am:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bV + 1
	goto an
J:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bZ&64 != 0 {
		n = c
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
	n = c
	goto f
K:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = 16
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b3 == 1 {
		goto ao
	}
	ax = 0
ap:
	b6 = Fn9851(m, av+aw, b1, c+aw, b2, ax)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	n = b6
	goto f
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+76)))
	ax = base.B2i32(b5 == 1)
	goto ap
L:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+76)))
	az = base.B2i32(cb == 1)
	goto M
N:
	aD = b + 24
	aE = b + 32
	goto O
Q:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	cm = *(*int32)(unsafe.Add(a, _consts[62]))
	aG = m.T0[cm].(func(*base.Module, int32) int32)(m, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn11879(m, aG)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	goto n
S:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	cs = *(*int32)(unsafe.Add(a, _consts[62]))
	aJ = m.T0[cs].(func(*base.Module, int32) int32)(m, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn11879(m, aJ)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	goto T
W:
	aM = 16
	goto X
U:
	aN = 16
	goto V
}
func Fn9998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cj, b, ck, cl, aH, A, cm, B, j, cn, aI, co, ae, af, aJ, aK int32
	var aL, C, aM, D, aN, aO, cp, E, aP, cq, aQ, F, cr, c, f, aR int32
	var v, r, cs, aS, ct, ag, ah, aT, aU, aV, G, aW, H, aX, aY, cu int32
	var w, aZ, k, cv, a0, cw, ai, aj, a1, a2, a3, I, a4, J, a5, a6 int32
	var cx, cy, a7, a8, cz, cA, ak, cB, cC, x, cD, cE, cF, cG, d, a9 int32
	var K, l, cH, ba, cI, al, am, bb, bc, bd, L, be, N, bf, bg, cJ int32
	var cK, bh, bi, cL, cM, an, cN, cO, y, cP, cQ, cR, cS, g, bj, O int32
	var n, cT, bk, cU, ao, ap, bl, bm, bn, P, bo, Q, bp, bq, cV, cW int32
	var br, bs, cX, cY, aq, cZ, c0, c1, c2, c3, ar, c4, c5, c6, c7, c8 int32
	var c9, bt, da, db, dc, as, dd, de, df, bu, dg, e, dh, s, di, dj int32
	var dk, t, dl, dm, dn, h, do, at, dp, dq, bv, dr, ds, dt, du, dv int32
	var R, dw, dx, bw, dy, dz, dA, bx, dB, dC, dD, by, dE, dF, dG, bz int32
	var dH, dI, bA, dJ, bB, S, o, dK, bC, dL, au, av, bD, bE, bF, T int32
	var bG, U, bH, bI, dM, dN, bJ, bK, dO, dP, aw, dQ, bL, bM, dR, ax int32
	var bN, dS, dT, ay, dU, u, dV, V, p, dW, bO, dX, az, aA, bP, bQ int32
	var bR, W, bS, X, bT, bU, dY, i, bV, Y, dZ, bW, d0, aB, aC, bX int32
	var bY, bZ, Z, b0, aa, b1, d1, aD, b2, b3, ab, q, d2, b4, d3, aE int32
	var aF, b5, b6, b7, ac, b8, ad, b9, ca, d4, d5, cb, cc, d6, d7, aG int32
	var d8, cd, ce, d9, cf, cg, z, ea, ch, eb, ec, ed, ee, ef, ci int32
	var eg int64
	_ = c5
	cj = m.G0
	b = cj - 192
	m.G0 = b
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ck != 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, _consts[56]))
	A = l0 + 16
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	if B != j {
		goto x
	}
	E = j
y:
	aP = Fn11250(m, E+44, 8753985, 16)
	a = m.M
	if aP != 0 {
		goto z
	}
	aQ = 0
A:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 48
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cr == 8 {
		goto B
	}
	z = aH
C:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	ea = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ea&64 != 0 {
		goto D
	}
	ch = 262
E:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = *(*int32)(unsafe.Add(a, _consts[64]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+120))
	Fn9644(m, E, eb, ed, b+144)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	ef = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ef&64 != 0 {
		goto F
	}
	ci = 262
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ci
H:
	m.G0 = b + 192
	return
w:
	Fn9523(m)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		goto H
	}
a:
	return
x:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if cn&1 != 0 {
		goto I
	}
	aL = B
J:
	C = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = base.B2i32(C == j)
	if C == j {
		D = aM
		goto d
	}
	if C != 0 {
		aL = C
		goto J
	}
	D = aM
d:
	aN = D
K:
	if aN&1 != 0 {
		goto L
	}
	aO = 25637984
M:
	cp = *(*int32)(unsafe.Add(a, uint32(aO)))
	E = cp
	goto y
I:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if aI == 0 {
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)+288))
	ae = co
	af = aI - 1
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	aK = base.B2i32(aJ == j)
	if aJ == j {
		D = aK
		goto d
	}
	if af != 0 {
		ae = ae + 4
		af = af - 1
		goto O
	}
	D = aK
	goto d
N:
	aN = 0
	goto K
L:
	aO = 25637860
	goto M
z:
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cq
	goto A
B:
	c = A
	f = aH
P:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	if v != r {
		goto Q
	}
	w = v
	aZ = aR
R:
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	if k != w {
		goto S
	}
	a7 = aZ
	a8 = k
T:
	cz = *(*int32)(unsafe.Add(a, _consts[64]))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+112))
	ak = Fn9653(m, a8, a7, cA, 0, b+160)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if cC == 6 {
		goto U
	}
	cF = Fn11646(m, ak)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = cF
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	if K != l {
		goto V
	}
	bh = l
	bi = a9
W:
	cL = *(*int32)(unsafe.Add(a, _consts[64]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	an = Fn9653(m, bh, bi, cM, 0, b+160)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if cO == 6 {
		goto X
	}
	cR = Fn11646(m, an)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g = cR
n:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	if O != n {
		goto Y
	}
	br = n
	bs = bj
Z:
	cX = *(*int32)(unsafe.Add(a, _consts[64]))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aq = Fn9653(m, br, bs, cY, 0, b+160)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if c0 == 4 {
		goto aa
	}
	c2 = Fn11633(m, aq, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ar = c2
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	c5 = Fn10030(m, b+96, b+76)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if c7 != 6 {
		goto ac
	}
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	da = *(*int32)(unsafe.Add(a, _consts[66]))
	if bt == da {
		goto o
	}
	db = *(*int32)(unsafe.Add(a, _consts[67]))
	if bt == db {
		goto o
	}
	e = d
b:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if dh != 6 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+176))
	di = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if di == 0 {
		goto p
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dj&64 != 0 {
		h = s
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dk + 1
	h = s
q:
	do = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if do != 0 {
		goto ae
	}
	at = 9355702
af:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dr != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	*(*int32)(unsafe.Add(a, uint32(b+16))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	du = Fn11845(m, 0, 9030162, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	R = du
ah:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dw&64 != 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = dx - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto r
	}
	Fn9438(m, h)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
r:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dz&64 != 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = dA - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto s
	}
	Fn9438(m, f)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
s:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dC&64 != 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	by = dD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto t
	}
	Fn9438(m, e)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
t:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dF&64 != 0 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = dG - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto u
	}
	Fn9438(m, g)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
u:
	Fn11796(m, b+176)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dJ | 32
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	if S != o {
		goto ai
	}
	bJ = o
	bK = bB
aj:
	dO = *(*int32)(unsafe.Add(a, _consts[64]))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+104))
	aw = Fn9653(m, bJ, bK, dP, 0, b+160)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bL == 10 {
		goto ak
	}
	ax = aw
	bN = bL
al:
	if bN&255 != 8 {
		ay = R
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ax)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+4)))
	if dT&32 == 0 {
		c = ax
		f = R
		goto P
	}
	ay = R
v:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dU != 8 {
		goto c
	}
	u = A
am:
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	p = *(*int32)(unsafe.Add(a, _consts[63]))
	if V != p {
		goto an
	}
	i = p
ao:
	if i == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if i != Y {
		goto ap
	}
	aD = bV
aq:
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if b2&32 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = b2 & -33
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	if ab != q {
		goto ar
	}
	cb = q
	cc = b3
as:
	d6 = *(*int32)(unsafe.Add(a, _consts[64]))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+104))
	aG = Fn9653(m, cb, cc, d7, 0, b+160)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if cd == 10 {
		goto at
	}
	cf = aG
	cg = cd
au:
	if cg&255 == 8 {
		u = cf
		goto am
	}
c:
	z = ay
	goto C
Q:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if cs&1 != 0 {
		goto av
	}
	aV = v
aw:
	G = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = base.B2i32(G == r)
	if G == r {
		H = aW
		goto e
	}
	if G != 0 {
		aV = G
		goto aw
	}
	H = aW
e:
	aX = H
ax:
	if aX == 0 {
		goto ay
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	w = cu
	aZ = aY
	goto R
av:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if aS == 0 {
		goto az
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)+288))
	ag = ct
	ah = aS - 1
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	aU = base.B2i32(aT == r)
	if aT == r {
		H = aU
		goto e
	}
	if ah != 0 {
		ag = ag + 4
		ah = ah - 1
		goto aA
	}
	H = aU
	goto e
az:
	aX = 0
	goto ax
ay:
	ay = f
	goto v
S:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if cv&1 != 0 {
		goto aB
	}
	a3 = w
aC:
	I = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a4 = base.B2i32(I == k)
	if I == k {
		J = a4
		goto f
	}
	if I != 0 {
		a3 = I
		goto aC
	}
	J = a4
f:
	a5 = J
aD:
	if a5&1 != 0 {
		goto aE
	}
	a6 = 25637984
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = cy
	a8 = cx
	goto T
aB:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if a0 == 0 {
		goto aG
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)+288))
	ai = cw
	aj = a0 - 1
aH:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a2 = base.B2i32(a1 == k)
	if a1 == k {
		J = a2
		goto f
	}
	if aj != 0 {
		ai = ai + 4
		aj = aj - 1
		goto aH
	}
	J = a2
	goto f
aG:
	a5 = 0
	goto aD
aE:
	a6 = 25637860
	goto aF
U:
	x = *(*int32)(unsafe.Add(a, uint32(ak)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cD&64 != 0 {
		d = x
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cE + 1
	d = x
	goto m
V:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cH&1 != 0 {
		goto aI
	}
	bd = K
aJ:
	L = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = base.B2i32(L == l)
	if L == l {
		N = be
		goto g
	}
	if L != 0 {
		bd = L
		goto aJ
	}
	N = be
g:
	bf = N
aK:
	if bf&1 != 0 {
		goto aL
	}
	bg = 25637984
aM:
	cJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = cJ
	bi = cK
	goto W
aI:
	ba = *(*int32)(unsafe.Add(a, uint32(K)+272))
	if ba == 0 {
		goto aN
	}
	cI = *(*int32)(unsafe.Add(a, uint32(K)+288))
	al = cI
	am = ba - 1
aO:
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = base.B2i32(bb == l)
	if bb == l {
		N = bc
		goto g
	}
	if am != 0 {
		al = al + 4
		am = am - 1
		goto aO
	}
	N = bc
	goto g
aN:
	bf = 0
	goto aK
aL:
	bg = 25637860
	goto aM
X:
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cP&64 != 0 {
		g = y
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ + 1
	g = y
	goto n
Y:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cT&1 != 0 {
		goto aP
	}
	bn = O
aQ:
	P = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = base.B2i32(P == n)
	if P == n {
		Q = bo
		goto h
	}
	if P != 0 {
		bn = P
		goto aQ
	}
	Q = bo
h:
	bp = Q
aR:
	if bp&1 != 0 {
		goto aS
	}
	bq = 25637984
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	br = cV
	bs = cW
	goto Z
aP:
	bk = *(*int32)(unsafe.Add(a, uint32(O)+272))
	if bk == 0 {
		goto aU
	}
	cU = *(*int32)(unsafe.Add(a, uint32(O)+288))
	ao = cU
	ap = bk - 1
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	bm = base.B2i32(bl == n)
	if bl == n {
		Q = bm
		goto h
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap - 1
		goto aV
	}
	Q = bm
	goto h
aU:
	bp = 0
	goto aR
aS:
	bq = 25637860
	goto aT
aa:
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = c1
	goto ab
ac:
	Fn11796(m, b+176)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto ad
o:
	dc = Fn27963(m, d+16, 9291883)
	a = m.M
	if dc == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	as = Fn11845(m, 0, 8921008, b - -64)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if de&64 != 0 {
		e = as
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = df - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		e = as
		goto b
	}
	Fn9438(m, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	e = as
	goto b
aW:
	e = d
	goto b
p:
	t = Fn9460(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+26)) = uint8(dm)
	eg = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eg
	dn = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(t)+24)) = uint16(dn)
	h = t
	goto q
ae:
	at = 9290630
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = f
	*(*int32)(unsafe.Add(a, uint32(b+52))) = at
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	ds = Fn11845(m, 0, 9030157, b+32)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	R = ds
	goto ah
ai:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if dK&1 != 0 {
		goto aX
	}
	bF = S
aY:
	T = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	bG = base.B2i32(T == o)
	if T == o {
		U = bG
		goto i
	}
	if T != 0 {
		bF = T
		goto aY
	}
	U = bG
i:
	bH = U
aZ:
	if bH&1 != 0 {
		goto a0
	}
	bI = 25637984
a1:
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = dM
	bK = dN
	goto aj
aX:
	bC = *(*int32)(unsafe.Add(a, uint32(S)+272))
	if bC == 0 {
		goto a2
	}
	dL = *(*int32)(unsafe.Add(a, uint32(S)+288))
	au = dL
	av = bC - 1
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	bE = base.B2i32(bD == o)
	if bD == o {
		U = bE
		goto i
	}
	if av != 0 {
		au = au + 4
		av = av - 1
		goto a3
	}
	U = bE
	goto i
a2:
	bH = 0
	goto aZ
a0:
	bI = 25637860
	goto a1
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	ax = bM + 8
	bN = dR
	goto al
an:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if dW&1 != 0 {
		goto a4
	}
	bR = V
a5:
	W = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bS = base.B2i32(W == p)
	if W == p {
		X = bS
		goto j
	}
	if W != 0 {
		bR = W
		goto a5
	}
	X = bS
j:
	bT = X
a6:
	if bT&1 != 0 {
		goto a7
	}
	bU = 25637984
a8:
	dY = *(*int32)(unsafe.Add(a, uint32(bU)))
	i = dY
	goto ao
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(V)+272))
	if bO == 0 {
		goto a9
	}
	dX = *(*int32)(unsafe.Add(a, uint32(V)+288))
	az = dX
	aA = bO - 1
ba:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	bQ = base.B2i32(bP == p)
	if bP == p {
		X = bQ
		goto j
	}
	if aA != 0 {
		az = az + 4
		aA = aA - 1
		goto ba
	}
	X = bQ
	goto j
a9:
	bT = 0
	goto a6
a7:
	bU = 25637860
	goto a8
ap:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if dZ&1 != 0 {
		goto bb
	}
	bZ = Y
bc:
	Z = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	b0 = base.B2i32(Z == i)
	if Z == i {
		aa = b0
		goto k
	}
	if Z != 0 {
		bZ = Z
		goto bc
	}
	aa = b0
k:
	b1 = aa
bd:
	if b1 == 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = d1
	goto aq
bb:
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+272))
	if bW == 0 {
		goto be
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)+288))
	aB = d0
	aC = bW - 1
bf:
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	bY = base.B2i32(bX == i)
	if bX == i {
		aa = bY
		goto k
	}
	if aC != 0 {
		aB = aB + 4
		aC = aC - 1
		goto bf
	}
	aa = bY
	goto k
be:
	b1 = 0
	goto bd
ar:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if d2&1 != 0 {
		goto bg
	}
	b7 = ab
bh:
	ac = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	b8 = base.B2i32(ac == q)
	if ac == q {
		ad = b8
		goto l
	}
	if ac != 0 {
		b7 = ac
		goto bh
	}
	ad = b8
l:
	b9 = ad
bi:
	if b9&1 != 0 {
		goto bj
	}
	ca = 25637984
bk:
	d4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	d5 = *(*int32)(unsafe.Add(a, uint32(u)))
	cb = d4
	cc = d5
	goto as
bg:
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	if b4 == 0 {
		goto bl
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	aE = d3
	aF = b4 - 1
bm:
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	b6 = base.B2i32(b5 == q)
	if b5 == q {
		ad = b6
		goto l
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF - 1
		goto bm
	}
	ad = b6
	goto l
bl:
	b9 = 0
	goto bi
bj:
	ca = 25637860
	goto bk
at:
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	cf = ce + 8
	cg = d9
	goto au
D:
	ch = 6
	goto E
F:
	ci = 6
	goto G
}
func Fn12570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, dm, b, dn, do, bI, dp, f, dq, dr, ds, dt, bJ, du, dv, dw int32
	var Z, dx, aa, ab, B, bK, C, dy, ac, dz, dA, bL, dB, dC, dD, dE int32
	var p, aO, bM, D, aP, bN, E, dF, ad, dG, dH, bO, dI, dJ, dK, dL int32
	var F, G, bP, q, dM, ae, dN, dO, bQ, dP, dQ, dR, dS, H, aQ, bR int32
	var I, bS, r, dT, af, dU, dV, bT, dW, dX, dY, dZ, ag, h, d0, d1 int32
	var d2, ah, ai, aj, J, bU, K, d3, ak, d4, d5, bV, d6, d7, d8, d9 int32
	var s, bW, L, aR, bX, bY, N, ea, al, eb, ec, bZ, ed, ee, ef, eg int32
	var O, P, b0, t, eh, am, ei, ej, b1, ek, el, em, en, Q, b2, R int32
	var b3, u, b4, eo, an, ep, eq, b5, er, es, et, eu, ao, aS, ap, aT int32
	var aq, ev, ew, ar, ex, ey, d, ez, eA, v, w, aU, aV, b6, b7, as int32
	var eB, aW, at, eC, b8, eD, x, S, eE, b9, ca, aX, aY, cb, au, cc int32
	var cd, aZ, ce, eF, av, eG, cf, eH, c, T, aw, a0, ax, eI, eJ, ay int32
	var eK, eL, az, eM, a1, a2, a3, cg, eN, ch, U, aA, aB, a4, ci, eO int32
	var eP, aC, eQ, eR, y, cj, ck, cl, z, k, cm, cn, co, cp, cq, cr int32
	var a5, cs, ct, a6, cu, cv, a7, cw, cx, cy, cz, a8, a9, ba, bb, cA int32
	var cB, bc, cC, cD, cE, i, cF, bd, cG, eS, eT, eU, eV, eW, eX, cH int32
	var be, bf, cI, eY, l, cJ, A, n, cK, cL, cM, cN, cO, cP, bg, cQ int32
	var cR, bh, cS, cT, bi, cU, cV, cW, cX, bj, bk, bl, bm, cY, cZ, bn int32
	var c0, c1, c2, j, c3, bo, c4, eZ, e0, e1, e2, e3, e4, c5, bp, bq int32
	var c6, e5, o, aD, br, c7, e6, e7, aE, e8, e9, aF, bs, bt, bu, bv int32
	var c8, fa, c9, V, da, aG, bw, db, fb, fc, aH, fd, fe, bx, ff, by int32
	var dc, dd, bz, bA, bB, bC, de, fg, df, W, aI, bD, dg, fh, fi, aJ int32
	var fj, fk, X, fl, bE, bF, bG, dh, fm, di, Y, aK, aL, bH, dj, fn int32
	var fo, aM, fp, fq, aN, dk, dl, fr, fs, ft, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ev, ex, eI, eK, eO, eQ, e6, e8, fb, fd, fh, fj, fn, fp
	g = 0
	dm = m.G0
	b = dm - 288
	m.G0 = b
	if l1 == g {
		e = g
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dn == 0 {
		goto P
	}
	if l2 == 0 {
		e = g
		goto c
	}
Q:
	if l4 == 0 {
		e = g
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bI == 0 {
		e = g
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dp == 0 {
		e = g
		goto c
	}
	if l3 != 0 {
		goto R
	}
S:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aj != 0 {
		goto T
	}
	if ai == 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if P == 0 {
		goto D
	}
	b0 = 8527451
	t = 0
	eh = m.G0
	am = eh - 16
	m.G0 = am
	if P == t {
		Q = t
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ei == 0 {
		Q = t
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(P)+16))
	b1 = 0
	ek = Fn12224(m, ej, b0, t, ah, b1)
	a = m.M
	el = Fn12225(m, P, b0, t, ah, ek, am+12)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if em == b1 {
		Q = t
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(el)+16))
	Q = en
r:
	m.G0 = am + 16
	if Q != 0 {
		d = Q
		goto g
	}
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b2 == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b2)+44))
	if R == 0 {
		goto h
	}
	b3 = 8527451
	u = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eo = m.G0
	an = eo - 16
	m.G0 = an
	if R == u {
		ao = u
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ep == 0 {
		ao = u
		goto s
	}
	eq = *(*int32)(unsafe.Add(a, uint32(R)+16))
	b5 = 0
	er = Fn12224(m, eq, b3, u, b4, b5)
	a = m.M
	es = Fn12225(m, R, b3, u, b4, er, an+12)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if et == b5 {
		ao = u
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(es)+16))
	ao = eu
s:
	m.G0 = an + 16
	aS = ao
U:
	if aS != 0 {
		d = aS
		goto g
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aT != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	ar = 0
	ex = Fn12533(m, l0, l2, 533, 2, ap, ar, ar, ar, 9309578, b)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	e = ar
c:
	m.G0 = b + 288
	return e
P:
	if l2 == 0 {
		e = g
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if do != 0 {
		goto Q
	}
	e = g
	goto c
g:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l1 != 0 {
		goto W
	}
	v = 0
X:
	switch ez - 2 {
	case 0, 1, 3, 8:
		goto Y
	case 2, 4:
		goto Z
	case 5:
		goto aa
	case 6, 7:
		goto ab
	default:
		c = 1
	}
b:
	T = c
i:
	if T != 0 {
		az = 1
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if a0 != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	ay = 0
	eK = Fn12533(m, l0, l2, 516, 2, aw, ay, ay, ay, 9322371, b+192)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	az = ay
E:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if eM != 4 {
		y = az
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l5 == a1 {
		goto ad
	}
	if l5 == 0 {
		goto ae
	}
	if a1 == 0 {
		goto af
	}
	a2 = l5
	a3 = a1
ag:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cg != eN {
		goto ah
	}
	ch = 1
	if cg != 0 {
		a2 = a2 + ch
		a3 = a3 + ch
		goto ag
	}
	U = 1
j:
	if U != 0 {
		y = az
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if a4 != 0 {
		goto ai
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aB
	eQ = Fn12533(m, l0, l2, 500, 2, aB, aA, aC, aC, 9346908, b+160)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	y = aC
t:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cj == 10 {
		goto aj
	}
	by = y
	dc = cj
ak:
	if dc != 9 {
		X = by
		goto u
	}
	dd = d + 52
al:
	bz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if bz != 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bD != 0 {
		goto an
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	fj = Fn12533(m, l0, l2, 502, 2, l5, aI, aJ, aJ, 9304991, b - -64)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	X = aJ
u:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fl != 4 {
		aN = X
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bE == l5 {
		goto ao
	}
	if bE == 0 {
		goto ap
	}
	if l5 == 0 {
		goto aq
	}
	bF = bE
	bG = l5
ar:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dh != fm {
		goto as
	}
	di = 1
	if dh != 0 {
		bF = bF + di
		bG = bG + di
		goto ar
	}
	Y = 1
k:
	if Y != 0 {
		aN = X
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bH != 0 {
		goto at
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	fp = Fn12533(m, l0, l2, 508, 2, aL, aK, aM, aM, 9347297, b+32)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	aN = aM
v:
	dk = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if dk != 0 {
		goto au
	}
	dl = 8527451
av:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fs = Fn12569(m, l0, l1, dl, fr, l5)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	e = fs & aN
	goto c
R:
	f = Fn12397(m, bI, l3, b+224, 50)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if f == 0 {
		goto aw
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ab != 0 {
		goto ax
	}
	if aa == 0 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if G == 0 {
		goto F
	}
	bP = 8527451
	q = 0
	dM = m.G0
	ae = dM - 16
	m.G0 = ae
	if G == q {
		H = q
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dN == 0 {
		H = q
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bQ = 0
	dP = Fn12224(m, dO, bP, q, f, bQ)
	a = m.M
	dQ = Fn12225(m, G, bP, q, f, dP, ae+12)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if dR == bQ {
		H = q
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	H = dS
w:
	m.G0 = ae + 16
	if H != 0 {
		h = H
		goto d
	}
F:
	aQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bR == aQ {
		h = aQ
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	if I == 0 {
		h = aQ
		goto d
	}
	bS = 8527451
	r = 0
	dT = m.G0
	af = dT - 16
	m.G0 = af
	if I == r {
		ag = r
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dU == 0 {
		ag = r
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bT = 0
	dW = Fn12224(m, dV, bS, r, f, bT)
	a = m.M
	dX = Fn12225(m, I, bS, r, f, dW, af+12)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if dY == bT {
		ag = r
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	ag = dZ
x:
	m.G0 = af + 16
	h = ag
d:
	if f == b+224 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f == d0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[d1].(func(*base.Module, int32))(m, f)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
G:
	if h != 0 {
		d = h
		goto g
	}
	goto S
a:
	return 0
aw:
	if l0 != 0 {
		goto ay
	}
	Z = 0
	Fn12202(m, Z, Z, Z, 23, Z)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	e = g
	goto c
ay:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dr&2 != 0 {
		goto az
	}
	bJ = 0
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, bJ, du, dv, 23, bJ)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	e = g
	goto c
az:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, ds)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	e = g
	goto c
ax:
	if aa == 0 {
		goto H
	}
	B = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if B == 0 {
		goto H
	}
	bK = 8527451
	C = 0
	dy = m.G0
	ac = dy - 16
	m.G0 = ac
	if B == C {
		p = C
		goto l
	}
	if ab == 0 {
		p = C
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dz == 0 {
		p = C
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bL = 0
	dB = Fn12224(m, dA, ab, bK, f, bL)
	a = m.M
	dC = Fn12225(m, B, ab, bK, f, dB, ac+12)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if dD == bL {
		p = C
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	p = dE
l:
	m.G0 = ac + 16
	if p != 0 {
		h = p
		goto d
	}
H:
	aO = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bM == aO {
		h = aO
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(bM)+44))
	if D == 0 {
		h = aO
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bN = 8527451
	E = 0
	dF = m.G0
	ad = dF - 16
	m.G0 = ad
	if D == E {
		F = E
		goto m
	}
	if aP == 0 {
		F = E
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dG == 0 {
		F = E
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bO = 0
	dI = Fn12224(m, dH, aP, bN, f, bO)
	a = m.M
	dJ = Fn12225(m, D, aP, bN, f, dI, ad+12)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if dK == bO {
		F = E
		goto m
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	F = dL
m:
	m.G0 = ad + 16
	h = F
	goto d
T:
	if ai == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if J == 0 {
		goto I
	}
	bU = 8527451
	K = 0
	d3 = m.G0
	ak = d3 - 16
	m.G0 = ak
	if J == K {
		s = K
		goto n
	}
	if aj == 0 {
		s = K
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if d4 == 0 {
		s = K
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bV = 0
	d6 = Fn12224(m, d5, aj, bU, ah, bV)
	a = m.M
	d7 = Fn12225(m, J, aj, bU, ah, d6, ak+12)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if d8 == bV {
		s = K
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	s = d9
n:
	m.G0 = ak + 16
	if s != 0 {
		d = s
		goto g
	}
I:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bW == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	if L == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bX = 8527451
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = 0
	ea = m.G0
	al = ea - 16
	m.G0 = al
	if L == N {
		O = N
		goto o
	}
	if aR == 0 {
		O = N
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if eb == 0 {
		O = N
		goto o
	}
	ec = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bZ = 0
	ed = Fn12224(m, ec, aR, bX, bY, bZ)
	a = m.M
	ee = Fn12225(m, L, aR, bX, bY, ed, al+12)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if ef == bZ {
		O = N
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	O = eg
o:
	m.G0 = al + 16
	aS = O
	goto U
V:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	ev = Fn12533(m, l0, l2, 533, 2, aT, ap, aq, aq, 9309628, b+16)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	e = aq
	goto c
W:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	v = eA & 4
	goto X
aA:
	T = base.B2i32(cb == 0)
	goto i
aa:
	av = 0
	if l5 == av {
		c = av
		goto b
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if eG == 0 {
		c = av
		goto b
	}
	cf = Fn12257(m, l5, -1, v|2)
	a = m.M
	if cf == 0 {
		c = av
		goto b
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	T = base.B2i32(eH == 0)
	goto i
ab:
	x = 0
	if l5 == x {
		c = x
		goto b
	}
	S = l5
aB:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	b9 = eE - 9
	if 23 < uint32(b9) {
		goto J
	}
	if int32(1)<<(uint(b9)%32)&8388627 == 0 {
		goto J
	}
	S = S + 1
	goto aB
Y:
	at = 0
	if l5 == at {
		c = at
		goto b
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if eC == 0 {
		c = at
		goto b
	}
	b8 = Fn12257(m, l5, -1, v)
	a = m.M
	if b8 == 0 {
		c = at
		goto b
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	T = base.B2i32(eD == 0)
	goto i
Z:
	w = 0
	if l5 == w {
		c = w
		goto b
	}
	aU = Fn12257(m, l5, -1, v)
	a = m.M
	if aU == 0 {
		c = w
		goto b
	}
	if aU == l5 {
		c = w
		goto b
	}
	aV = aU
aC:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if b6 != 32 {
		T = base.B2i32(b6 == 0)
		goto i
	}
	b7 = aV
aD:
	as = b7 + 1
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eB == 32 {
		b7 = as
		goto aD
	}
	aW = Fn12257(m, as, -1, v)
	a = m.M
	if aW == 0 {
		c = w
		goto b
	}
	if aW != as {
		aV = aW
		goto aC
	}
	c = w
	goto b
aE:
	ca = v | 2
	aX = Fn12257(m, S, -1, ca)
	a = m.M
	if aX == 0 {
		c = x
		goto b
	}
	if S == aX {
		c = x
		goto b
	}
	aY = aX
aF:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cb != 32 {
		goto aA
	}
	au = aY
	cc = 32
aG:
	cd = cc & 255
	if cd != 32 {
		goto aH
	}
	ce = au + 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	au = ce
	cc = eF
	goto aG
J:
	goto aE
aH:
	if cd == 0 {
		c = 1
		goto b
	}
	aZ = Fn12257(m, au, -1, ca)
	a = m.M
	if aZ == 0 {
		c = x
		goto b
	}
	if au != aZ {
		aY = aZ
		goto aF
	}
	c = x
	goto b
ac:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a0
	eI = Fn12533(m, l0, l2, 516, 2, a0, aw, ax, ax, 9322427, b+208)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	az = ax
	goto E
ad:
	U = 1
	goto j
ae:
	U = 0
	goto j
af:
	U = 0
	goto j
ah:
	U = 0
	goto j
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	ci = 0
	eO = Fn12533(m, l0, l2, 500, 2, a4, aB, aA, ci, 9346972, b+176)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	y = ci
	goto t
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cl == 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(cl)+36))
	if z == 0 {
		goto K
	}
	k = 0
	if z == k {
		l = k
		goto e
	}
	if l5 == 0 {
		l = k
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cm == 0 {
		l = k
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)+16))
	co = base.I32_rotl(cn, int32(15))
	cp = cn ^ 15104
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if cq != 0 {
		goto aI
	}
	a7 = cp
	cw = co
aJ:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	cy = a7 * 81
	cz = 7
	a8 = 5
	a9 = base.I32_rotl(cy+base.I32_rotl(cw+a7*9, cz)*a8, cz) * a8
	ba = a9 ^ cy + base.I32_rotl(a9, int32(14))
	bb = ba ^ a9 + base.I32_rotl(ba, int32(26))
	cA = bb ^ ba + base.I32_rotl(bb, a8)
	cB = cA ^ bb + base.I32_rotl(cA, int32(24))
	bc = cm - 1
	cC = cB & bc
	cD = cx + cC*20
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE == 0 {
		l = k
		goto e
	}
	i = cD
	cF = cE
	bd = 0
aK:
	if cF != cB|-2147483648 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if eS == 0 {
		goto z
	}
	if l5 != cG {
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eT != 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eU == 0 {
		goto L
	}
z:
	eV = Fn27948(m, cG, l5)
	a = m.M
	if eV != 0 {
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eW != 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eX == 0 {
		goto L
	}
y:
	cH = bd + (cC + 1)
	if cH&bc != 0 {
		goto aL
	}
	be = cx
aM:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == 0 {
		l = k
		goto e
	}
	cI = bd + 1
	if uint32(cI) <= uint32((cH-bf)&bc) {
		i = be
		cF = bf
		bd = cI
		goto aK
	}
	l = k
e:
	if l != 0 {
		aF = y
		goto A
	}
K:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cJ == 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(cJ)+36))
	if A == 0 {
		goto M
	}
	n = 0
	if A == n {
		o = n
		goto f
	}
	if l5 == 0 {
		o = n
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cK == 0 {
		o = n
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cM = base.I32_rotl(cL, int32(15))
	cN = cL ^ 15104
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if cO != 0 {
		goto aN
	}
	bi = cN
	cU = cM
aO:
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	cW = bi * 81
	cX = 7
	bj = 5
	bk = base.I32_rotl(cW+base.I32_rotl(cU+bi*9, cX)*bj, cX) * bj
	bl = bk ^ cW + base.I32_rotl(bk, int32(14))
	bm = bl ^ bk + base.I32_rotl(bl, int32(26))
	cY = bm ^ bl + base.I32_rotl(bm, bj)
	cZ = cY ^ bm + base.I32_rotl(cY, int32(24))
	bn = cK - 1
	c0 = cZ & bn
	c1 = cV + c0*20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 == 0 {
		o = n
		goto f
	}
	j = c1
	c3 = c2
	bo = 0
aP:
	if c3 != cZ|-2147483648 {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if eZ == 0 {
		goto C
	}
	if l5 != c4 {
		goto C
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e0 != 0 {
		goto C
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e1 == 0 {
		goto N
	}
C:
	e2 = Fn27948(m, c4, l5)
	a = m.M
	if e2 != 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3 != 0 {
		goto B
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e4 == 0 {
		goto N
	}
B:
	c5 = bo + (c0 + 1)
	if c5&bn != 0 {
		goto aQ
	}
	bp = cV
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		o = n
		goto f
	}
	c6 = bo + 1
	if uint32(c6) <= uint32((c5-bq)&bn) {
		j = bp
		c3 = bq
		bo = c6
		goto aP
	}
	o = n
f:
	if o != 0 {
		aF = y
		goto A
	}
M:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if br != 0 {
		goto aS
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	e8 = Fn12533(m, l0, l2, 537, 2, l5, aD, aE, aE, 9315043, b+128)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	aF = aE
A:
	if ck != 0 {
		goto aT
	}
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bw != 0 {
		goto aV
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l5
	fd = Fn12533(m, l0, l2, 527, 2, l5, aG, aH, aH, 9306465, b+96)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bx = aH
O:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+40))
	by = bx
	dc = ff
	goto ak
aI:
	cr = cq
	a5 = l5 + 1
	cs = cp
	ct = co
aW:
	a6 = (cs + cr&255) * 9
	cu = base.I32_rotl(a6+ct, int32(7)) * 5
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cv != 0 {
		cr = cv
		a5 = a5 + 1
		cs = a6
		ct = cu
		goto aW
	}
	a7 = a6
	cw = cu
	goto aJ
aX:
	eY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l = eY
	goto e
L:
	goto aX
aL:
	be = i + 20
	goto aM
aN:
	cP = cO
	bg = l5 + 1
	cQ = cN
	cR = cM
aY:
	bh = (cQ + cP&255) * 9
	cS = base.I32_rotl(bh+cR, int32(7)) * 5
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cT != 0 {
		cP = cT
		bg = bg + 1
		cQ = bh
		cR = cS
		goto aY
	}
	bi = bh
	cU = cS
	goto aO
aZ:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	o = e5
	goto f
N:
	goto aZ
aQ:
	bp = j + 20
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	c7 = 0
	e6 = Fn12533(m, l0, l2, 537, 2, l5, br, aD, c7, 9315108, b+144)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aF = c7
	goto A
aT:
	bs = ck
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == l5 {
		goto a1
	}
	if bt == 0 {
		goto a2
	}
	if l5 == 0 {
		goto a3
	}
	bu = bt
	bv = l5
a4:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if c8 != fa {
		goto a5
	}
	c9 = 1
	if c8 != 0 {
		bu = bu + c9
		bv = bv + c9
		goto a4
	}
	V = 1
p:
	if V != 0 {
		bx = aF
		goto O
	}
	da = *(*int32)(unsafe.Add(a, uint32(bs)))
	if da != 0 {
		bs = da
		goto a0
	}
	goto aU
a1:
	V = 1
	goto p
a2:
	V = 0
	goto p
a3:
	V = 0
	goto p
a5:
	V = 0
	goto p
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l5
	db = 0
	fb = Fn12533(m, l0, l2, 527, 2, l5, bw, aG, db, 9306541, b+112)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bx = db
	goto O
am:
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == l5 {
		goto a6
	}
	if bA == 0 {
		goto a7
	}
	if l5 == 0 {
		goto a8
	}
	bB = bA
	bC = l5
a9:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if de != fg {
		goto ba
	}
	df = 1
	if de != 0 {
		bB = bB + df
		bC = bC + df
		goto a9
	}
	W = 1
q:
	if W == 0 {
		dd = bz
		goto al
	}
	X = by
	goto u
a6:
	W = 1
	goto q
a7:
	W = 0
	goto q
a8:
	W = 0
	goto q
ba:
	W = 0
	goto q
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l5
	dg = 0
	fh = Fn12533(m, l0, l2, 502, 2, l5, bD, aI, dg, 9305061, b+80)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	X = dg
	goto u
ao:
	Y = 1
	goto k
ap:
	Y = 0
	goto k
aq:
	Y = 0
	goto k
as:
	Y = 0
	goto k
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	dj = 0
	fn = Fn12533(m, l0, l2, 508, 2, bH, aL, aK, dj, 9347343, b+48)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aN = dj
	goto v
au:
	dl = dk
	goto av
}
func Fn13154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b4, b, b5, b6, b7, b8, b9, ca, aH, cb, cc, I, Y, Z, aI int32
	var cd, aJ, y, aK, aL, aM, aN, aO, aP, aQ, aR, aS, ce, aa, cf, cg int32
	var ch, aT, ci, cj, J, ck, c, aU, ab, ac, aV, cl, ad, aW, cm, aX int32
	var aY, cn, aZ, co, a0, cp, g, t, ae, u, af, ag, ah, cq, a1, a2 int32
	var a3, a4, ai, aj, ak, al, am, cr, a5, a6, a7, a8, an, cs, ct, cu int32
	var cv, ao, ap, aq, ar, a9, cw, ba, z, bb, cx, bc, as, bd, be, cy int32
	var bf, cz, A, o, K, cA, bg, cB, L, at, bh, au, bi, N, cC, bj int32
	var O, av, j, bk, k, cD, bl, cE, bm, bn, cF, bo, cG, bp, bq, br int32
	var bs, bt, B, C, cH, v, cI, bu, P, bv, cJ, cK, bw, bx, aw, by int32
	var Q, bz, bA, bB, w, cL, cM, cN, R, ax, bC, cO, cP, cQ, bD, bE int32
	var cR, bF, bG, d, e, f, cS, bH, cT, bI, D, S, E, bJ, F, G int32
	var bK, bL, bM, bN, cU, ay, az, bO, cV, cW, cX, bP, x, T, U, p int32
	var cY, bQ, cZ, c0, bR, l, V, H, bS, aA, bT, bU, bV, bW, aB, c1 int32
	var W, X, c2, bX, c3, c4, bY, bZ, c5, c6, c7, b0, aC, c8, c9, da int32
	var db, dc, b1, q, dd, aD, n, de, b2, h, df, s, dg, dh, di, dj int32
	var dk, dl, dm, aE, aF, dn, r, do, dp, dq, dr, ds, dt, b3 int32
	var aG int64
	_, _ = cF, c6
	i = 0
	b4 = m.G0
	b = b4 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b5 == 1 {
		goto v
	}
	b3 = b
w:
	m.G0 = b3 + 32
	return
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b7 = Fn12471(m, b6, l1, b+28)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 < 0 {
		goto x
	}
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I == 0 {
		aD = l2
		n = b
		goto j
	}
	if I == l3 {
		goto z
	}
	if I == 0 {
		goto A
	}
	if l3 == 0 {
		goto B
	}
	Y = I
	Z = l3
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aI != cd {
		goto D
	}
	aJ = 1
	if aI != 0 {
		Y = Y + aJ
		Z = Z + aJ
		goto C
	}
	y = 1
e:
	if y != 0 {
		aD = l2
		n = b
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aK == 0 {
		goto E
	}
	aL = Fn27955(m, aK)
	a = m.M
	aM = 0
	if aM < aL {
		goto F
	}
	aN = aM
G:
	aO = aN
H:
	if aO <= 2000 {
		goto I
	}
J:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = Fn12622(m, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	if aa != 0 {
		bR = l0
		l = l2
		V = aa
		H = b
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cg + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aT = 0
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12202(m, ch, aT, ci, 11, aT)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	r = b
d:
	do = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dp = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[dp].(func(*base.Module, int32))(m, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ds = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[ds].(func(*base.Module, int32))(m, dr)
	a = m.M
	dt = m.ExcPending
	if dt == 0 {
		b3 = r
		goto w
	}
a:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b9 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aH = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12202(m, ca, aH, cb, 11, aH)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto y
j:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(n))) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 8873668
	if n != 0 {
		goto K
	}
	b2 = 0
L:
	h = Fn12444(m, aD, 8801599, b2, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if h != 0 {
		goto M
	}
N:
	r = n
	goto d
z:
	y = 1
	goto e
A:
	y = 0
	goto e
B:
	y = 0
	goto e
D:
	y = 0
	goto e
n:
	if V == 0 {
		goto o
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bS == 0 {
		goto o
	}
	aA = V
	bT = bS
O:
	if 47 == bT {
		goto P
	}
	bU = aA + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if bV != 0 {
		aA = bU
		bT = bV
		goto O
	}
o:
	bW = 0
Q:
	if bW == 0 {
		aD = l
		n = H
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)+24))
	c1 = m.G0
	W = c1 - 16
	m.G0 = W
	if l == 0 {
		goto R
	}
	X = -1
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch c2 - 1 {
	case 0, 1:
		goto S
	default:
		q = X
	case 8, 12:
		goto T
	}
c:
	m.G0 = W + 16
	if 0 <= q {
		r = H
		goto d
	}
	Fn13152(m, bR)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	r = H
	goto d
U:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = m.G0
	c = ck - 16
	m.G0 = c
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	ab = 1
	ac = b + 24
	if ac == aU {
		x = l0
		T = l2
		U = ab
		p = b
		goto f
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aV
	if J == aV {
		x = l0
		T = l2
		U = ab
		p = b
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cl == 0 {
		x = l0
		T = l2
		U = ab
		p = b
		goto f
	}
	ad = -1
	aW = Fn12515(m, J, c+12, c+4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aW < 0 {
		F = ad
		G = i
		goto g
	}
	if aW != 0 {
		goto V
	}
	if l3 == 0 {
		goto p
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if co == 0 {
		goto p
	}
	a0 = Fn12515(m, l3, c+8, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if a0 < 0 {
		F = ad
		G = i
		goto g
	}
	g = 0
	if a0 != 0 {
		d = g
		e = i
		f = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae != af {
		goto W
	}
X:
	a4 = 0
Y:
	ai = a4
q:
	if ai != 0 {
		d = g
		e = i
		f = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aj != ak {
		goto Z
	}
aa:
	a8 = 0
ab:
	an = a8
r:
	if an != 0 {
		d = g
		e = i
		f = g
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if cs != ct {
		d = g
		e = i
		f = g
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cu != cv {
		d = g
		e = i
		f = g
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if ao == ap {
		goto ac
	}
	if ao == 0 {
		goto ad
	}
	if ap == 0 {
		goto ae
	}
	aq = ao
	ar = ap
af:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if a9 != cw {
		goto ag
	}
	ba = 1
	if a9 != 0 {
		aq = aq + ba
		ar = ar + ba
		goto af
	}
	z = 1
h:
	if z != 0 {
		goto ah
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if bd == 0 {
		goto ai
	}
	if as == 0 {
		goto aj
	}
	A = as
	o = g
	K = bd
ak:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bg = 47
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(cA == bg) == base.B2i32(cB != bg) {
		d = g
		e = i
		f = o
		goto b
	}
	L = 0
al:
	at = L + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L+A))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	if au == 0 {
		goto am
	}
	if au == bh&255 {
		L = at
		goto al
	}
am:
	if au == bh&255 {
		goto an
	}
	bi = 0
	if at == 1 {
		O = bi
		goto s
	}
	N = at - 1
ao:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N+A-1))))
	if cC == 47 {
		O = N
		goto s
	}
	bj = N - 1
	if bj != 0 {
		N = bj
		goto ao
	}
	O = 0
s:
	av = O + K
	j = bi
ap:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bk != 47 {
		goto aq
	}
	bn = j + 1
ar:
	av = av + 1
	j = bn
	goto ap
E:
	aO = 0
	goto H
F:
	aN = aL
	goto G
I:
	if l3 == 0 {
		goto as
	}
	aP = Fn27955(m, l3)
	a = m.M
	aQ = 0
	if aQ < aP {
		goto at
	}
	aR = aQ
au:
	aS = aR
av:
	if aS < 2001 {
		goto U
	}
	goto J
as:
	aS = 0
	goto av
at:
	aR = aP
	goto au
f:
	m.G0 = c + 16
	if U < 0 {
		goto aw
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if bQ != 0 {
		bR = x
		l = T
		V = bQ
		H = p
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	Fn13149(m, x, l1, 1605, 9312724, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	r = p
	goto d
t:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bO != 0 {
		goto ax
	}
ay:
	if ay == 0 {
		goto az
	}
	cW = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[cW].(func(*base.Module, int32))(m, az)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bP = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bP
	x = l0
	T = l2
	U = ay
	p = b
	goto f
u:
	Fn12496(m, bM)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ay = bL
	az = bN
	goto t
g:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bK == 0 {
		ay = F
		az = G
		goto t
	}
	bL = F
	bM = bK
	bN = G
	goto u
i:
	if S == 0 {
		F = E
		G = D
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = 0
	bL = E
	bM = bJ
	bN = D
	goto u
b:
	if d != 0 {
		D = e
		S = f
		E = d
		goto i
	}
	if e != 0 {
		D = e
		S = f
		E = d
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = Fn12509(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bH != 0 {
		goto aB
	}
	bI = -1
aC:
	D = bH
	S = f
	E = bI
	goto i
V:
	aX = 0
	aY = Fn12622(m, J)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aY != 0 {
		goto aD
	}
	aZ = -1
aE:
	d = aZ
	e = aY
	f = aX
	goto b
aD:
	aZ = aX
	goto aE
p:
	bG = 0
	d = bG
	e = i
	f = bG
	goto b
W:
	if ae == 0 {
		goto aF
	}
	if af == 0 {
		goto aG
	}
	ag = ae
	ah = af
aH:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a2 = cq - a1
	if a2 != 0 {
		a4 = a2
		goto Y
	}
	a3 = 1
	if a1 != 0 {
		ag = ag + a3
		ah = ah + a3
		goto aH
	}
	goto X
aF:
	ai = -1
	goto q
aG:
	ai = 1
	goto q
Z:
	if aj == 0 {
		goto aI
	}
	if ak == 0 {
		goto aJ
	}
	al = aj
	am = ak
aK:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a6 = cr - a5
	if a6 != 0 {
		a8 = a6
		goto ab
	}
	a7 = 1
	if a5 != 0 {
		al = al + a7
		am = am + a7
		goto aK
	}
	goto aa
aI:
	an = -1
	goto r
aJ:
	an = 1
	goto r
ac:
	z = 1
	goto h
ad:
	z = 0
	goto h
ae:
	z = 0
	goto h
ag:
	z = 0
	goto h
ah:
	bb = Fn12622(m, 9355702)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if bb != 0 {
		goto aL
	}
	bc = -1
aM:
	d = bc
	e = bb
	f = g
	goto b
aL:
	bc = 0
	goto aM
an:
	bE = Fn12622(m, 9355702)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if bE != 0 {
		goto aN
	}
	bF = -1
aO:
	d = bF
	e = bE
	f = o
	goto b
k:
	bC = Fn12512(m, R, 9225953)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[cP].(func(*base.Module, int32))(m, R)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if bC != 0 {
		goto aP
	}
	bD = -1
aQ:
	d = bD
	e = bC
	f = ax
	goto b
ai:
	be = Fn12622(m, as)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if be == 0 {
		F = ad
		G = i
		goto g
	}
	R = be
	ax = g
	goto k
aj:
	bf = 9215187
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bf
	cz = *(*int32)(unsafe.Add(a, uint32(t)+24))
	A = bf
	o = 1
	K = cz
	goto ak
aR:
	bq = 0
	if k == bq {
		goto aS
	}
	br = Fn27955(m, k)
	a = m.M
	bs = 0
	if bs < br {
		goto aT
	}
	bt = bs
aU:
	B = bt
aV:
	C = B + 1
	cH = *(*int32)(unsafe.Add(a, _consts[71]))
	v = m.T0[cH].(func(*base.Module, int32) int32)(m, C+j*3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if v == 0 {
		D = bq
		S = o
		E = -1
		goto i
	}
	bu = j & 3
	if bu == 0 {
		goto aW
	}
	P = v
	bv = bu
aX:
	cJ = 11822
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(cJ)
	cK = 47
	*(*uint8)(unsafe.Add(a, uint32(P+2))) = uint8(cK)
	bw = P + 3
	bx = bv - 1
	if bx != 0 {
		P = bw
		bv = bx
		goto aX
	}
	aw = bw
	by = j & -4
aY:
	if 4 <= uint32(j) {
		goto aZ
	}
	w = aw
a0:
	if C == 0 {
		goto l
	}
	if uint32(w) <= uint32(v) {
		goto l
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cL != 47 {
		goto l
	}
	if B != 0 {
		goto a1
	}
a2:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(w+C-2))) = uint8(cM)
	R = v
	ax = o
	goto k
a3:
	if k == 0 {
		goto a4
	}
	cF = Fn27955(m, k)
	a = m.M
a4:
	bo = Fn12512(m, k, 9225953)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bo != 0 {
		goto a5
	}
	bp = -1
a6:
	d = bp
	e = bo
	f = o
	goto b
aq:
	if bk != 0 {
		bn = j
		goto ar
	}
	k = O + A
	if j != 0 {
		goto aR
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cD != 0 {
		goto a3
	}
	bl = Fn12622(m, 9215180)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bl != 0 {
		goto a7
	}
	bm = -1
a8:
	d = bm
	e = bl
	f = o
	goto b
a7:
	bm = 0
	goto a8
a5:
	bp = 0
	goto a6
aS:
	B = 0
	goto aV
aT:
	bt = br
	goto aU
aW:
	aw = v
	by = j
	goto aY
aZ:
	Q = aw
	bz = by
a9:
	*(*int64)(unsafe.Add(a, uint32(Q))) = 3327649050063220270
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 791555631
	bA = Q + 12
	bB = bz - 4
	if bB != 0 {
		Q = bA
		bz = bB
		goto a9
	}
	w = bA
	goto a0
l:
	if C != 0 {
		goto ba
	}
bb:
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(w+B))) = uint8(cN)
	R = v
	ax = o
	goto k
a1:
	base.MemoryCopy(m, w, k+1, B)
	goto a2
ba:
	base.MemoryCopy(m, w, k, C)
	goto bb
aP:
	bD = 0
	goto aQ
aN:
	bF = 0
	goto aO
aB:
	bI = 0
	goto aC
ax:
	Fn12496(m, bO)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto ay
az:
	bP = az
	goto aA
aw:
	Fn13152(m, x)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	r = p
	goto d
P:
	bW = aA
	goto Q
R:
	q = -1
	goto c
S:
	c6 = Fn12462(m, l, 8873668, W+12)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if b0 == 0 {
		q = X
		goto c
	}
	aC = Fn12516(m, aB)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if aC == 0 {
		q = X
		goto c
	}
	c9 = Fn12467(m, l, b0, 8801599, aC)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[db].(func(*base.Module, int32))(m, aC)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if c9 != 0 {
		goto bc
	}
	b1 = -1
bd:
	q = b1
	goto c
T:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bX != 0 {
		goto be
	}
bf:
	if aB == 0 {
		goto bg
	}
	bZ = Fn12516(m, aB)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = bZ
	if bZ == 0 {
		q = X
		goto c
	}
	q = 0
	goto c
be:
	c3 = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[c3].(func(*base.Module, int32))(m, bX)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto bf
bg:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = bY
	q = bY
	goto c
bc:
	b1 = 0
	goto bd
K:
	de = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b2 = de
	goto L
M:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != 0 {
		goto bh
	}
bi:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aF != 0 {
		goto bj
	}
bk:
	if aE != 0 {
		goto bl
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	Fn12414(m, h)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto N
bh:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dg == 2 {
		goto bn
	}
	dj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h == dj {
		goto bo
	}
bp:
	dl = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dl != h {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dm
m:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	goto bi
bn:
	dh = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if dh != h {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = di
	goto m
bo:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dk
	goto bp
bj:
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = aE
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = aF
	goto bm
}
func Fn13275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, y, a4, a5, G, W, X, Y, a6, H, a7, I, Z, aa, a8, a9 int32
	var J, ab, ac, ad, ba, bb, ae, o, r, s, K, af, ag, p, ah, ai int32
	var aj, ak, al, bc, z, t, e, bd, u, be, v, bf, w, x, bg, am int32
	var bh, A, bi, bj, bk, bl, an, bm, B, bn, bo, bp, bq, ao, br, C int32
	var bs, bt, bu, bv, ap, bw, D, bx, by, bz, bA, aq, ar, as, q, at int32
	var au, av, aw, ax, bB, bC, bD, bE, bF, ay, b, c, d, bG, az, bH int32
	var aA, bI, aB, bJ, aC, bK, aD, bL, aE, bM, aF, bN, aG, bO, aH, bP int32
	var aI, bQ, aJ, bR, aK, bS, aL, bT, aM, bU, aN, bV, aO, bW, aP, bX int32
	var aQ, bY, aR, bZ, L, E, N, f, aS, O, b0, j, i, b1, g, aT int32
	var b2, b3, aU, b4, b5, aV, b6, b7, aW, b8, b9, aX, ca, cb, aY, cc int32
	var cd, aZ, a0, ce, cf, a1, a2, P, k, l, F, cg, ch, Q, ci, a3 int32
	var cj, R, ck, cl, S, cm, cn, T, co, cp, U, cq, cr, V, cs, ct int32
	var n int32
	h = 0
	if l1 == h {
		goto f
	}
	y = l0 ^ -1
	if 23 <= uint32(l2) {
		goto g
	}
	L = l1
	E = l2
	N = y
h:
	if 8 <= uint32(E) {
		goto i
	}
	k = L
	l = E
	F = N
j:
	if l == 0 {
		n = F
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^F)&255<<2)+uint32(_consts[72])))
	Q = ch ^ int32(uint32(F)>>8)
	if l == 1 {
		n = Q
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	a3 = 2
	cj = *(*int32)(unsafe.Add(a, uint32((ci^Q)&255<<(uint(a3)%32))+uint32(_consts[72])))
	R = cj ^ int32(uint32(Q)>>8)
	if l == a3 {
		n = R
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	cl = *(*int32)(unsafe.Add(a, uint32((ck^R)&255<<2)+uint32(_consts[72])))
	S = cl ^ int32(uint32(R)>>8)
	if l == 3 {
		n = S
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^S)&255<<2)+uint32(_consts[72])))
	T = cn ^ int32(uint32(S)>>8)
	if l == 4 {
		n = T
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	cp = *(*int32)(unsafe.Add(a, uint32((co^T)&255<<2)+uint32(_consts[72])))
	U = cp ^ int32(uint32(T)>>8)
	if l == 5 {
		n = U
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^U)&255<<2)+uint32(_consts[72])))
	V = cr ^ int32(uint32(U)>>8)
	if l == 6 {
		n = V
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	ct = *(*int32)(unsafe.Add(a, uint32((cs^V)&255<<2)+uint32(_consts[72])))
	n = ct ^ int32(uint32(V)>>8)
a:
	return n ^ -1
f:
	return 0
g:
	if l1&3 == 0 {
		o = l1
		r = l2
		s = y
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a5 = *(*int32)(unsafe.Add(a, uint32((a4^y)&255<<2)+uint32(_consts[72])))
	G = a5 ^ int32(uint32(y)>>8)
	W = 1
	X = l1 + W
	Y = l2 - W
	if Y == 0 {
		goto c
	}
	if X&3 == 0 {
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	H = 2
	a7 = *(*int32)(unsafe.Add(a, uint32((a6^G)&255<<(uint(H)%32))+uint32(_consts[72])))
	I = a7 ^ int32(uint32(G)>>8)
	Z = l1 + H
	aa = l2 - H
	if aa == 0 {
		goto d
	}
	if Z&3 == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	a9 = *(*int32)(unsafe.Add(a, uint32((a8^I)&255<<2)+uint32(_consts[72])))
	J = a9 ^ int32(uint32(I)>>8)
	ab = 3
	ac = l1 + ab
	ad = l2 - ab
	if ad == 0 {
		goto e
	}
	if ac&3 == 0 {
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bb = *(*int32)(unsafe.Add(a, uint32((ba^J)&255<<2)+uint32(_consts[72])))
	ae = 4
	o = l1 + ae
	r = l2 - ae
	s = bb ^ int32(uint32(J)>>8)
b:
	K = base.I32_div_u_s(r, int32(20))
	af = K - 1
	if af == 0 {
		goto k
	}
	ag = s
	p = o
	ah = h
	ai = h
	aj = h
	ak = h
	al = af
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	z = bc ^ ag
	t = 22
	e = 1020
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(t)%32))&e)+uint32(_consts[73])))
	u = 14
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(u)%32))&e)+uint32(_consts[74])))
	v = 6
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(v)%32))&e)+uint32(_consts[75])))
	w = 255
	x = 2
	bg = *(*int32)(unsafe.Add(a, uint32(z&w<<(uint(x)%32))+uint32(_consts[76])))
	am = bd ^ (be ^ (bf ^ bg))
	bh = *(*int32)(unsafe.Add(a, uint32(p+16)))
	A = bh ^ ak
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(t)%32))&e)+uint32(_consts[73])))
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[74])))
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[75])))
	bl = *(*int32)(unsafe.Add(a, uint32(A&w<<(uint(x)%32))+uint32(_consts[76])))
	an = bi ^ (bj ^ (bk ^ bl))
	bm = *(*int32)(unsafe.Add(a, uint32(p+12)))
	B = bm ^ aj
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(t)%32))&e)+uint32(_consts[73])))
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[74])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[75])))
	bq = *(*int32)(unsafe.Add(a, uint32(B&w<<(uint(x)%32))+uint32(_consts[76])))
	ao = bn ^ (bo ^ (bp ^ bq))
	br = *(*int32)(unsafe.Add(a, uint32(p+8)))
	C = br ^ ah
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(t)%32))&e)+uint32(_consts[73])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[74])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[75])))
	bv = *(*int32)(unsafe.Add(a, uint32(C&w<<(uint(x)%32))+uint32(_consts[76])))
	ap = bs ^ (bt ^ (bu ^ bv))
	bw = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = bw ^ ai
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(t)%32))&e)+uint32(_consts[73])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[74])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[75])))
	bA = *(*int32)(unsafe.Add(a, uint32(D&w<<(uint(x)%32))+uint32(_consts[76])))
	aq = bx ^ (by ^ (bz ^ bA))
	ar = al - 1
	if ar != 0 {
		ag = am
		p = p + 20
		ah = ap
		ai = aq
		aj = ao
		ak = an
		al = ar
		goto l
	}
	as = 20
	q = o + K*as - as
	at = am
	au = ap
	av = aq
	aw = ao
	ax = an
m:
	bB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = bF ^ at
	b = 8
	c = 255
	d = 2
	bG = *(*int32)(unsafe.Add(a, uint32(ay&c<<(uint(d)%32))+uint32(_consts[72])))
	az = int32(uint32(ay)>>(uint(b)%32)) ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[72])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[72])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[72])))
	aC = bE ^ (bJ ^ av) ^ int32(uint32(aB)>>(uint(b)%32))
	bK = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[72])))
	aD = int32(uint32(aC)>>(uint(b)%32)) ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[72])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[72])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[72])))
	aG = bD ^ (bN ^ au) ^ int32(uint32(aF)>>(uint(b)%32))
	bO = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[72])))
	aH = int32(uint32(aG)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[72])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[72])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[72])))
	aK = bC ^ (bR ^ aw) ^ int32(uint32(aJ)>>(uint(b)%32))
	bS = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[72])))
	aL = int32(uint32(aK)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[72])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[72])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[72])))
	aO = bB ^ (bV ^ ax) ^ int32(uint32(aN)>>(uint(b)%32))
	bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[72])))
	aP = int32(uint32(aO)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[72])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[72])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[72])))
	L = q + 20
	E = r + K*-20
	N = int32(uint32(aR)>>(uint(b)%32)) ^ bZ
	goto h
c:
	o = X
	r = Y
	s = G
	goto b
d:
	o = Z
	r = aa
	s = I
	goto b
e:
	o = ac
	r = ad
	s = J
	goto b
k:
	q = o
	at = s
	au = h
	av = h
	aw = h
	ax = h
	goto m
i:
	f = L
	aS = E
	O = N
n:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = 255
	i = 2
	b1 = *(*int32)(unsafe.Add(a, uint32((b0^O)&j<<(uint(i)%32))+uint32(_consts[72])))
	g = 8
	aT = b1 ^ int32(uint32(O)>>(uint(g)%32))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b3 = *(*int32)(unsafe.Add(a, uint32((b2^aT)&j<<(uint(i)%32))+uint32(_consts[72])))
	aU = int32(uint32(aT)>>(uint(g)%32)) ^ b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	b5 = *(*int32)(unsafe.Add(a, uint32((b4^aU)&j<<(uint(i)%32))+uint32(_consts[72])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b7 = *(*int32)(unsafe.Add(a, uint32((b6^aV)&j<<(uint(i)%32))+uint32(_consts[72])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	b9 = *(*int32)(unsafe.Add(a, uint32((b8^aW)&j<<(uint(i)%32))+uint32(_consts[72])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cb = *(*int32)(unsafe.Add(a, uint32((ca^aX)&j<<(uint(i)%32))+uint32(_consts[72])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aY)&j<<(uint(i)%32))+uint32(_consts[72])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cd
	a0 = 7
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aZ)&j<<(uint(i)%32))+uint32(_consts[72])))
	a1 = int32(uint32(aZ)>>(uint(g)%32)) ^ cf
	a2 = f + g
	P = aS - g
	if uint32(a0) < uint32(P) {
		f = a2
		aS = P
		O = a1
		goto n
	}
	k = a2
	l = P
	F = a1
	goto j
}
func Fn13846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aL, d, u, v, aM, w, U, aN, aO, aP, aQ, V, aR, W, X int32
	var aS, Y, x, Z, aa, aT, aU, y, aV, aW, ab, aX, e, aY, aZ, a0 int32
	var a1, z, a2, A, ac, ad, a3, q, l, a4, a5, ae, r, a6, a7, af int32
	var ag, i, j, k, a8, n, f, h, o, ah, ai, a9, ba, aj, bb, p int32
	var bc, bd, B, be, bf, bg, bh, C, bi, ak, bj, bk, bl, al, bm, s int32
	var am, bn, bo, bp, bq, br, bs, bt, bu, D, bv, bw, bx, by, bz, bA int32
	var an, g, bB, bC, bD, E, bE, ao, bF, bG, bH, bI, bJ, bK, ap, bL int32
	var F, bM, bN, bO, bP, bQ, bR, bS, bT, G, bU, bV, bW, bX, t, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, H, b6, b7, b8, I, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, J, co, cp, cq, aq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, K, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, L, cJ, cK, cL, cM, ar, cN, as, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, at, cZ, au, N, av, O, c0, c1, aw, ax int32
	var ay, c2, c3, P, c4, Q, az, aA, aB, R, c5, c6, c7, c8, S, aC int32
	var c9, aD, T, da, db, dc, dd, de, aE, aF, df, dg, aG, dh, di, b int32
	var aH, dj, aI, aJ, dk, aK, dl int64
	c = 0
	aL = m.G0
	d = aL - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	u = 2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM != 772 {
		b = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(v)+744))
	if U == 0 {
		goto q
	}
r:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aO == 1 {
		goto s
	}
	Y = v
	x = c
	Z = U
t:
	if Z == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+716))
	if aa == 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ab = aW & 255
	if uint32(ab) <= 14 {
		goto v
	}
	e = 0
w:
	if e == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aY != 1 {
		goto i
	}
	if e == x {
		goto i
	}
	i = e
	j = c
	k = c
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if a8 == 0 {
		b = u
		goto b
	}
	n = i
	f = 1
	h = j
	o = k
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if ah == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+716))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	aj = ba & 255
	if uint32(aj) <= 14 {
		goto y
	}
	p = 0
z:
	if p == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if bf != 1 {
		goto j
	}
	if x == p {
		goto j
	}
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1406, 8719480)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 80, 219, C, C)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b = C
b:
	m.G0 = d + 16
	return b
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if aN == 0 {
		b = u
		goto b
	}
	goto r
h:
	i = 0
	j = c
	k = c
	goto d
s:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = Fn13382(m, l0)
	a = m.M
	V = aQ & 255
	if uint32(V) <= 14 {
		goto B
	}
	W = 0
C:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aS = *(*int32)(unsafe.Add(a, uint32(X)+744))
	Y = X
	x = W
	Z = aS
	goto t
B:
	aR = *(*int32)(unsafe.Add(a, uint32(aP+V<<2)+840))
	W = aR
	goto C
u:
	Fn14959(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1294, 8719480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, 786691, y, y)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		b = y
		goto b
	}
a:
	return 0
v:
	aX = *(*int32)(unsafe.Add(a, uint32(w+ab<<2)+840))
	e = aX
	goto w
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if aZ != 0 {
		goto D
	}
E:
	aH = Fn16051(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+748))
	dj = *(*int64)(unsafe.Add(a, uint32(z)+696))
	aI = aH - dj
	if uint64(aI) <= uint64(aH) {
		goto F
	}
	aJ = 0
G:
	dk = base.I64_div_u_s(aJ, int64(1000000000))
	A = base.I32_wrap_i64(dk)
	ac = A - base.B2i32(A != 0)
	if uint32(a2) < uint32(ac) {
		goto H
	}
	aK = base.I64_extend_i32_u(ac) * 1000
	ad = base.I32_wrap_i64(aK)
	if 2 <= uint32(A) {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+752))
	q = a3 + ad
	l = Fn15111(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if l <= 0 {
		i = e
		j = l
		k = q
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2256))
	ae = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = ae
	r = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if a6 == r {
		n = e
		f = r
		h = l
		o = q
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if a7 != 1 {
		n = e
		f = r
		h = l
		o = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2420)) = ae
	n = e
	f = r
	h = l
	o = q
	goto f
K:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2420))
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = af
	ag = 0
	if ag < af {
		n = e
		f = ag
		h = c
		o = c
		goto f
	}
	i = e
	j = c
	k = c
	goto d
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if a0 == 0 {
		goto K
	}
	goto E
F:
	aJ = aI
	goto G
H:
	i = e
	j = 0
	k = c
	goto d
I:
	if base.I32_wrap_i64(int64(uint64(aK)>>32)) != 0 {
		i = e
		j = 0
		k = ad
		goto d
	}
	goto J
k:
	bn = Fn15882(m, l1, 41, 2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto l
	}
	bp = Fn15871(m, l1, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto l
	}
	br = Fn15871(m, l1, 2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto L
	}
l:
	Fn14959(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1421, 8719480)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 786691, D, D)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	b = D
	goto b
x:
	ai = 0
	s = ai
	am = ai
	goto k
y:
	bb = *(*int32)(unsafe.Add(a, uint32(w+aj<<2)+840))
	p = bb
	goto z
A:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1397, 8719480)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 80, 219, B, B)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b = B
	goto b
j:
	ak = Fn15111(m, p)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 0 < ak {
		s = ak
		am = p
		goto k
	}
	Fn14959(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1412, 8719480)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	al = 0
	Fn13931(m, l0, 80, 219, al, al)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = 0
	goto b
L:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if bw == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if bx != 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+1908))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+744))
	an = by + (bA + (s + h)) + 4
	g = Fn15838(m, an, 8975409, 1441)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if g == 0 {
		goto M
	}
	ao = 0
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = Fn16293(m, bF, g, an, ao)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG <= 0 {
		goto N
	}
	F = g + 4
	if f == 0 {
		goto O
	}
	t = F
P:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if bY != 0 {
		goto Q
	}
	I = t
R:
	b9 = Fn15872(m, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto e
	}
	cb = Fn15871(m, l1, 2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto e
	}
	if f == 0 {
		goto S
	}
T:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if cf != 0 {
		goto U
	}
V:
	ci = Fn15872(m, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto e
	}
	ck = Fn15872(m, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto W
	}
e:
	Fn14959(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1483, 8719480)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	J = 0
	Fn13931(m, l0, 80, 786691, J, J)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15841(m, g, 8975409, 1484)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	b = J
	goto b
g:
	b = 1
	goto b
m:
	if f != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+740))
	cs = *(*int32)(unsafe.Add(a, uint32(aq)+744))
	ct = Fn15885(m, l1, cr, cs, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto X
	}
Y:
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1495, 8719480)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	K = 0
	Fn13931(m, l0, 80, 786691, K, K)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	b = K
	goto b
M:
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1443, 8719480)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 786691, E, E)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	b = E
	goto b
N:
	Fn15841(m, g, 8975409, 1448)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1449, 8719480)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ap = 0
	Fn13931(m, l0, 80, 786691, ap, ap)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	b = ao
	goto b
O:
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+744))
	bO = Fn15885(m, l1, F, bN, 2)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto Z
	}
aa:
	Fn14959(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1460, 8719480)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	G = 0
	Fn13931(m, l0, 80, 786691, G, G)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15841(m, g, 8975409, 1461)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b = G
	goto b
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+744))
	t = F + bX
	goto P
Z:
	bQ = Fn15882(m, l1, dl, 4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto ab
	}
	goto aa
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1908))
	b0 = Fn15885(m, l1, t, bZ, 2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto ac
	}
ad:
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1469, 8719480)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	H = 0
	Fn13931(m, l0, 80, 786691, H, H)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15841(m, g, 8975409, 1470)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b = H
	goto b
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+1908))
	I = t + b8
	goto R
ac:
	b2 = Fn15882(m, l1, 0, 4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto ae
	}
	goto ad
W:
	Fn15841(m, g, 8975409, 1487)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto g
S:
	cd = Fn15885(m, l1, I, h, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto e
	}
	goto T
U:
	cg = Fn15885(m, l1, I, s, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto e
	}
	goto V
n:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if cA != 0 {
		goto af
	}
ag:
	cL = Fn15872(m, l1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto c
	}
	ar = d + 12
	if ar == 0 {
		goto ah
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	as = 1
ai:
	if as == 0 {
		goto c
	}
	cO = Fn15871(m, l1, 2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto c
	}
	if f == 0 {
		goto aj
	}
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if cS != 0 {
		goto al
	}
am:
	cV = Fn15872(m, l1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto c
	}
	cX = Fn15872(m, l1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto c
	}
	at = d + 8
	if at == 0 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	au = 1
ao:
	if au == 0 {
		goto c
	}
	N = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if av == N {
		ay = N
		goto ap
	}
	O = av
aq:
	c0 = Fn15870(m, l1, O, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		ax = N
		goto ar
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw != 0 {
		O = aw
		goto aq
	}
	ax = 1
ar:
	ay = ax
ap:
	if ay != 0 {
		goto as
	}
c:
	Fn14959(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1525, 8719480)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	P = 0
	Fn13931(m, l0, 80, 786691, P, P)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	b = P
	goto b
X:
	cv = Fn15882(m, l1, base.I64_extend_i32_u(o), 4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto n
	}
	goto Y
af:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+1908))
	cD = Fn15885(m, l1, cB, cC, 2)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto at
	}
au:
	Fn14959(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1504, 8719480)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	L = 0
	Fn13931(m, l0, 80, 786691, L, L)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	b = L
	goto b
av:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+2256))
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = cK + 1
	goto ag
at:
	cF = Fn15882(m, l1, 0, 4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto av
	}
	goto au
as:
	Q = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az == Q {
		goto aw
	}
	R = az
ax:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if c5&1 != 0 {
		goto ay
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = R + c8
o:
	aC = S
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = aC - c9
	if f == 0 {
		goto aA
	}
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if aE == 0 {
		goto g
	}
	aF = 0
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 1
	dh = Fn13786(m, l0, am, aD, df, aF, dg, aE, aG, aG)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh != 1 {
		b = aF
		goto b
	}
	goto g
ah:
	as = 0
	goto ai
aj:
	cQ = Fn15869(m, l1, h, d+4, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto c
	}
	goto ak
al:
	cT = Fn15869(m, l1, s, d, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto c
	}
	goto am
an:
	au = 0
	goto ao
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA == 0 {
		S = Q
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		S = Q
		goto o
	}
	R = aB
	goto ax
ay:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = R + c6 - c7
	goto az
aA:
	T = 0
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	dd = Fn13786(m, l0, n, aD, da, T, db, dc, 1, T)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 1 {
		b = T
		goto b
	}
	goto p
	goto p
}
func Fn15332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ej, b, be, A, bf, bg, aG, bh, aH, bi, bj, bk, bl, aI, aJ, f int32
	var g, bm, B, bn, bo, aK, bp, aL, bq, br, bs, bt, aM, aN, bu, c int32
	var bv, bw, bx, by, aO, X, bz, aw, aP, bA, aQ, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, h, bL, bM, bN, aR, bO, aS int32
	var bP, bQ, bR, aT, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN int32
	var C, aU, D, Y, Z, o, K, p, L, ax, q, aV, ay, ag, ah, aW int64
	var cw, N, cx, O, cy, ai, cz, aj, cA, cB, ak, eO, cC, aX, aY, cD int64
	var cE, cF, cG, cH, cI, cJ, eP, cK, cL, al, eQ, cM, cN, eR, cO, cP int64
	var cQ, eS, cR, cS, cT, eT, eU, cU, cV, eV, cW, cX, eW, eX, E, aZ int64
	var F, aa, ab, r, P, s, Q, az, t, a0, aA, am, an, a1, cY, R int64
	var cZ, S, c0, ao, c1, ap, c2, c3, aq, eY, c4, a2, a3, c5, c6, c7 int64
	var c8, c9, da, db, eZ, dc, dd, ar, e0, de, df, e1, dg, dh, di, e2 int64
	var dj, dk, dl, e3, e4, dm, dn, e5, do, dp, e6, e7, G, u, as, H int64
	var v, at, a4, T, w, ac, i, dq, d, dr, e, ad, a5, aB, a6, U int64
	var ds, j, dt, k, aC, du, dv, l, dw, a7, a8, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, n, dG, dH, dI, dJ, dK, aD, dL, dM, dN, dO, dP int64
	var dQ, dR, I, a9, J, ae, af, x, V, y, W, aE, z, ba, aF, au int64
	var av, bb, dS, dT, dU, dV, dW, dX, e8, dY, bc, bd, dZ, d0, d1, d2 int64
	var d3, d4, d5, e9, d6, d7, fa, d8, d9, fb, ea, eb, ec, fc, ed, ee int64
	var fd, fe, ef, eg, ff, eh, ei, fg, fh int64
	ej = m.G0
	b = ej - 48
	m.G0 = b
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 1
	C = base.I64_extend_i32_s(be << (uint(A) % 32))
	aU = base.I64_extend_i32_s(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = base.I64_extend_i32_s(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = base.I64_extend_i32_s(bg << (uint(A) % 32))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = base.I64_extend_i32_s(aG << (uint(A) % 32))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = base.I64_extend_i32_s(bh << (uint(A) % 32))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = base.I64_extend_i32_s(aH)
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = base.I64_extend_i32_s(bi << (uint(A) % 32))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bk = 19
	L = base.I64_extend_i32_s(bj * bk)
	ax = base.I64_extend_i32_s(bj)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = 38
	q = base.I64_extend_i32_s(bl * aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aV = base.I64_extend_i32_s(aJ << (uint(A) % 32))
	ay = base.I64_extend_i32_s(aG)
	ag = base.I64_extend_i32_s(bg)
	ah = base.I64_extend_i32_s(aJ * aI)
	aW = base.I64_extend_i32_s(aJ)
	cw = o*C + ag*ag + p*D + ah*aW + L*base.I64_extend_i32_s(aH<<(uint(A)%32)) + q*Z
	N = 33554432
	cx = cw + N
	O = 26
	cy = o*D + Y*aU + ay*p + L*aV + q*K + cx>>(uint(O)%64)
	ai = 16777216
	cz = cy + ai
	aj = 25
	cA = C*aU + D*Y + Z*o + K*p + L*ax + q*aV + cz>>(uint(aj)%64)
	cB = cA + N
	ak = 4227858432
	eO = cA - cB&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(eO)
	cC = base.I64_extend_i32_s(bh)
	aX = base.I64_extend_i32_s(aH * bk)
	aY = base.I64_extend_i32_s(bf << (uint(A) % 32))
	cD = base.I64_extend_i32_s(bi)
	cE = base.I64_extend_i32_s(aG*aI)*ay + cD*cD + aX*aY + C*ah + L*Y + o*q
	cF = cE + N
	cG = Z*aX + p*cC + D*ah + L*C + q*ag + cF>>(uint(O)%64)
	cH = cG + ai
	cI = p*ag + o*cC + aX*K + Z*ah + L*aY + q*C + cH>>(uint(aj)%64)
	cJ = cI + N
	eP = cI - cJ&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(eP)
	cK = Y*ay + D*C + o*K + p*aW + q*ax + cB>>(uint(O)%64)
	cL = cK + ai
	al = 4261412864
	eQ = cK - cL&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(eQ)
	cM = p*aU + o*ag + K*ah + L*Z + q*D + cJ>>(uint(O)%64)
	cN = cM + ai
	eR = cM - cN&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(eR)
	cO = base.I64_extend_i32_s(bl)
	cP = K*Y + D*D + C*Z + o*aV + p*ax + q*cO + cL>>(uint(aj)%64)
	cQ = cP + N
	eS = cP - cQ&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(eS)
	cR = -67108864
	cS = cw - cx&cR + cN>>(uint(aj)%64)
	cT = cS + N
	eT = cy - cz&al + int64(uint64(cT)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(eT)
	eU = cS - cT&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(eU)
	cU = C*K + ay*aY + Y*aW + o*ax + p*cO + cQ>>(uint(O)%64)
	cV = cU + ai
	eV = cU - cV&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(eV)
	cW = cE - cF&cR + cV>>(uint(aj)%64)*19
	cX = cW + N
	eW = cG - cH&al + int64(uint64(cX)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(eW)
	eX = cW - cX&ak
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(eX)
	f = l0 + 80
	g = l1 + 40
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = 1
	E = base.I64_extend_i32_s(bm << (uint(B) % 32))
	aZ = base.I64_extend_i32_s(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = base.I64_extend_i32_s(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = base.I64_extend_i32_s(bo << (uint(B) % 32))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = base.I64_extend_i32_s(aK << (uint(B) % 32))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = base.I64_extend_i32_s(bp << (uint(B) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	P = base.I64_extend_i32_s(aL)
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.I64_extend_i32_s(bq << (uint(B) % 32))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = 19
	Q = base.I64_extend_i32_s(br * bs)
	az = base.I64_extend_i32_s(br)
	bt = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aM = 38
	t = base.I64_extend_i32_s(bt * aM)
	aN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a0 = base.I64_extend_i32_s(aN << (uint(B) % 32))
	aA = base.I64_extend_i32_s(aK)
	am = base.I64_extend_i32_s(bo)
	an = base.I64_extend_i32_s(aN * aM)
	a1 = base.I64_extend_i32_s(aN)
	cY = r*E + am*am + s*F + an*a1 + Q*base.I64_extend_i32_s(aL<<(uint(B)%32)) + t*ab
	R = 33554432
	cZ = cY + R
	S = 26
	c0 = r*F + aa*aZ + aA*s + Q*a0 + t*P + cZ>>(uint(S)%64)
	ao = 16777216
	c1 = c0 + ao
	ap = 25
	c2 = E*aZ + F*aa + ab*r + P*s + Q*az + t*a0 + c1>>(uint(ap)%64)
	c3 = c2 + R
	aq = 4227858432
	eY = c2 - c3&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+24)) = uint32(eY)
	c4 = base.I64_extend_i32_s(bp)
	a2 = base.I64_extend_i32_s(aL * bs)
	a3 = base.I64_extend_i32_s(bn << (uint(B) % 32))
	c5 = base.I64_extend_i32_s(bq)
	c6 = base.I64_extend_i32_s(aK*aM)*aA + c5*c5 + a2*a3 + E*an + Q*aa + r*t
	c7 = c6 + R
	c8 = ab*a2 + s*c4 + F*an + Q*E + t*am + c7>>(uint(S)%64)
	c9 = c8 + ao
	da = s*am + r*c4 + a2*P + ab*an + Q*a3 + t*E + c9>>(uint(ap)%64)
	db = da + R
	eZ = da - db&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(eZ)
	dc = aa*aA + F*E + r*P + s*a1 + t*az + c3>>(uint(S)%64)
	dd = dc + ao
	ar = 4261412864
	e0 = dc - dd&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+28)) = uint32(e0)
	de = s*aZ + r*am + P*an + Q*ab + t*F + db>>(uint(S)%64)
	df = de + ao
	e1 = de - df&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+12)) = uint32(e1)
	dg = base.I64_extend_i32_s(bt)
	dh = P*aa + F*F + E*ab + r*a0 + s*az + t*dg + dd>>(uint(ap)%64)
	di = dh + R
	e2 = dh - di&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+32)) = uint32(e2)
	dj = -67108864
	dk = cY - cZ&dj + df>>(uint(ap)%64)
	dl = dk + R
	e3 = c0 - c1&ar + int64(uint64(dl)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+20)) = uint32(e3)
	e4 = dk - dl&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+16)) = uint32(e4)
	dm = E*P + aA*a3 + aa*a1 + r*az + s*dg + di>>(uint(S)%64)
	dn = dm + ao
	e5 = dm - dn&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+36)) = uint32(e5)
	do = c6 - c7&dj + dn>>(uint(ap)%64)*19
	dp = do + R
	e6 = c8 - c9&ar + int64(uint64(dp)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(e6)
	e7 = do - dp&aq
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(e7)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c = 1
	G = base.I64_extend_i32_s(bu << (uint(c) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	u = base.I64_extend_i32_s(bv << (uint(c) % 32))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	as = base.I64_extend_i32_s(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	H = base.I64_extend_i32_s(bx)
	by = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	v = base.I64_extend_i32_s(by << (uint(c) % 32))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	X = 38
	at = base.I64_extend_i32_s(aO * X)
	a4 = base.I64_extend_i32_s(aO)
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aw = 19
	T = base.I64_extend_i32_s(bz * aw)
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	w = base.I64_extend_i32_s(bA * X)
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	ac = base.I64_extend_i32_s(aQ << (uint(c) % 32))
	i = 1
	dq = (G*u + as*as + H*v + at*a4 + T*base.I64_extend_i32_s(aP<<(uint(c)%32)) + w*ac) << (uint(i) % 64)
	d = 33554432
	dr = dq + d
	e = 26
	ad = base.I64_extend_i32_s(bw << (uint(c) % 32))
	a5 = base.I64_extend_i32_s(bu)
	aB = base.I64_extend_i32_s(aQ)
	a6 = base.I64_extend_i32_s(aO << (uint(c) % 32))
	U = base.I64_extend_i32_s(aP)
	ds = dr>>(uint(e)%64) + (u*H+ad*a5+aB*v+T*a6+w*U)<<(uint(i)%64)
	j = 16777216
	dt = ds + j
	k = 25
	aC = base.I64_extend_i32_s(bz)
	du = dt>>(uint(k)%64) + (G*a5+H*ad+u*ac+v*U+T*aC+w*a6)<<(uint(i)%64)
	dv = du + d
	l = 4227858432
	bB = base.I32_wrap_i64(du - dv&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB
	dw = base.I64_extend_i32_s(by)
	a7 = base.I64_extend_i32_s(aP * aw)
	a8 = base.I64_extend_i32_s(bx << (uint(c) % 32))
	dx = (base.I64_extend_i32_s(aQ*X)*aB + dw*dw + a7*a8 + G*at + T*ad + u*w) << (uint(i) % 64)
	dy = dx + d
	dz = base.I64_extend_i32_s(bv)
	dA = dy>>(uint(e)%64) + (a7*ac+v*dz+H*at+T*G+w*as)<<(uint(i)%64)
	dB = dA + j
	dC = dB>>(uint(k)%64) + (v*as+u*dz+a7*U+ac*at+T*a8+w*G)<<(uint(i)%64)
	dD = dC + d
	bC = base.I32_wrap_i64(dC - dD&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bC
	dE = (ad*aB+H*G+u*U+v*a4+w*aC)<<(uint(i)%64) + dv>>(uint(e)%64)
	dF = dE + j
	n = 4261412864
	bD = base.I32_wrap_i64(dE - dF&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD
	dG = (v*a5+u*as+U*at+T*ac+w*H)<<(uint(i)%64) + dD>>(uint(e)%64)
	dH = dG + j
	bE = base.I32_wrap_i64(dG - dH&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE
	dI = base.I64_extend_i32_s(bA)
	dJ = (U*ad+H*H+G*ac+u*a6+v*aC+w*dI)<<(uint(i)%64) + dF>>(uint(k)%64)
	dK = dJ + d
	bF = base.I32_wrap_i64(dJ - dK&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bF
	aD = -67108864
	dL = dq - dr&aD + dH>>(uint(k)%64)
	dM = dL + d
	bG = base.I32_wrap_i64(ds - dt&n + int64(uint64(dM)>>(uint(e)%64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bG
	bH = base.I32_wrap_i64(dL - dM&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bH
	dN = (G*U+aB*a8+ad*a4+u*aC+v*dI)<<(uint(i)%64) + dK>>(uint(e)%64)
	dO = dN + j
	bI = base.I32_wrap_i64(dN - dO&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bI
	dP = 19
	dQ = dx - dy&aD + dO>>(uint(k)%64)*dP
	dR = dQ + d
	bJ = base.I32_wrap_i64(dA - dB&n + int64(uint64(dR)>>(uint(e)%64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bJ
	bK = base.I32_wrap_i64(dQ - dR&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bK
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	el = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ek + el
	em = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = em + en
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eo + ep
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eq + er
	es = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	et = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = es + et
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eu + ev
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ew + ex
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ey + ez
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eA + eB
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eC + eD
	h = l0 + 40
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = base.I64_extend_i32_s(bL << (uint(c) % 32))
	a9 = base.I64_extend_i32_s(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	J = base.I64_extend_i32_s(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = base.I64_extend_i32_s(bN << (uint(c) % 32))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	af = base.I64_extend_i32_s(aR << (uint(c) % 32))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = base.I64_extend_i32_s(bO << (uint(c) % 32))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	V = base.I64_extend_i32_s(aS)
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	y = base.I64_extend_i32_s(bP << (uint(c) % 32))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	W = base.I64_extend_i32_s(bQ * aw)
	aE = base.I64_extend_i32_s(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(h)+36))
	z = base.I64_extend_i32_s(bR * X)
	aT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ba = base.I64_extend_i32_s(aT << (uint(c) % 32))
	aF = base.I64_extend_i32_s(aR)
	au = base.I64_extend_i32_s(bN)
	av = base.I64_extend_i32_s(aT * X)
	bb = base.I64_extend_i32_s(aT)
	dS = x*I + au*au + y*J + av*bb + W*base.I64_extend_i32_s(aS<<(uint(c)%32)) + z*af
	dT = dS + d
	dU = x*J + ae*a9 + aF*y + W*ba + z*V + dT>>(uint(e)%64)
	dV = dU + j
	dW = I*a9 + J*ae + af*x + V*y + W*aE + z*ba + dV>>(uint(k)%64)
	dX = dW + d
	e8 = dW - dX&l
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(e8)
	dY = base.I64_extend_i32_s(bO)
	bc = base.I64_extend_i32_s(aS * aw)
	bd = base.I64_extend_i32_s(bM << (uint(c) % 32))
	dZ = base.I64_extend_i32_s(bP)
	d0 = base.I64_extend_i32_s(aR*X)*aF + dZ*dZ + bc*bd + I*av + W*ae + x*z
	d1 = d0 + d
	d2 = af*bc + y*dY + J*av + W*I + z*au + d1>>(uint(e)%64)
	d3 = d2 + j
	d4 = y*au + x*dY + bc*V + af*av + W*bd + z*I + d3>>(uint(k)%64)
	d5 = d4 + d
	e9 = d4 - d5&l
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(e9)
	d6 = ae*aF + J*I + x*V + y*bb + z*aE + dX>>(uint(e)%64)
	d7 = d6 + j
	fa = d6 - d7&n
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(fa)
	d8 = y*a9 + x*au + V*av + W*af + z*J + d5>>(uint(e)%64)
	d9 = d8 + j
	fb = d8 - d9&n
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(fb)
	ea = base.I64_extend_i32_s(bR)
	eb = V*ae + J*J + I*af + x*ba + y*aE + z*ea + d7>>(uint(k)%64)
	ec = eb + d
	fc = eb - ec&l
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(fc)
	ed = dS - dT&aD + d9>>(uint(k)%64)
	ee = ed + d
	fd = dU - dV&n + int64(uint64(ee)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(fd)
	fe = ed - ee&l
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(fe)
	ef = I*V + aF*bd + ae*bb + x*aE + y*ea + ec>>(uint(e)%64)
	eg = ef + j
	ff = ef - eg&n
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ff)
	eh = d0 - d1&aD + eg>>(uint(k)%64)*dP
	ei = eh + d
	fg = d2 - d3&n + int64(uint64(ei)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(fg)
	fh = eh - ei&l
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(fh)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bU = bS + bT
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bX = bV + bW
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = bY + bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b3 = b1 + b2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b6 = b4 + b5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b9 = b7 + b8
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b9
	ca = b8 - b7
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ca
	cb = b5 - b4
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cb
	cc = b2 - b1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cc
	cd = bZ - bY
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cd
	ce = bW - bV
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ce
	cf = bT - bS
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ci = cg + ch
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cl = cj - ck
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cl
	cm = ck + cj
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cp = cn - co
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cp
	cq = cn + co
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ct = cr - cs
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ct
	cu = ch - cg
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cu
	cv = cr + cs
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cv
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE - bU
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eF - bX
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eG - b0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eH - b3
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI - b6
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eJ - b9
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eK - ci
	eL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eL - cm
	eM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eM - cq
	eN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bI - ct
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bF - cp
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD - cl
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB - cu
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bG - ca
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bH - cb
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE - cc
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bC - cd
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bJ - ce
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bK - cf
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eN - cv
	m.G0 = b + 48
	return
}
func Fn17544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a1, c, y, a2, a3, z, a4, b, ac, a5, a6, A, a7, a8, i, j int32
	var a9, ba, B, bb, bc, bd, C, be, e, ad, D, ae, af, ag, ah, ai int32
	var E, g, aj, k, bf, bg, bh, F, bi, bj, bk, bl, bm, bn, bo, G int32
	var bp, bq, br, bs, ak, bt, al, am, an, u, ao, H, bu, l, ap, aq int32
	var ar, as, at, I, au, av, bv, bw, aw, bx, ax, ay, J, az, f, v int32
	var h, K, L, aA, N, aB, r, O, aC, aD, by, aE, aF, bz, aG, P int32
	var aH, Q, R, aI, S, bA, aJ, s, p, bB, aK, aL, aM, bC, bD, aN int32
	var T, aO, bE, bF, aP, bG, t, bH, U, w, aQ, aR, aS, q, bI, bJ int32
	var bK, bL, bM, bN, aT, n, aU, aV, bO, bP, bQ, bR, V, bS, bT, bU int32
	var bV, bW, bX, bY, W, bZ, X, x, b0, b1, b2, b3, Y, b4, o, Z int32
	var b5, b6, aa, b7, b8, b9, ca, cb, cc, cd, ce, ab, cf, cg, ch, aW int32
	var aX, ci, aY, aZ, cj, ck, cl, a0, d int32
	_ = bB
	a1 = m.G0
	c = a1 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if y&8 == 0 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ac != 0 {
		goto m
	}
	t = l0 + 72
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bH != 0 {
		goto n
	}
	aT = 0
	n = l5 & (aT - b)
	aU = aT
o:
	aV = 0
	if b != aU {
		X = l1
		x = aV
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bO&3 == 1 {
		goto p
	}
q:
	if uint32(l3) < uint32(b) {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l0+16, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	X = l1 + b
	x = b
e:
	if n == 0 {
		aX = x
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if b0&3 != 1 {
		o = n
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != b1 {
		o = n
		goto g
	}
	if uint32(n) < uint32(b) {
		goto t
	}
	o = n - b
g:
	Z = x + o
	if uint32(l3) < uint32(Z) {
		goto u
	}
	if o == 0 {
		aX = Z
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, X, b8, o)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cg + o
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = ch - o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	aY = Z
	aZ = aW
w:
	if aZ != 0 {
		goto x
	}
	a0 = 1
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	d = a0
b:
	m.G0 = c + 16
	return d
l:
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8979176, 242, 8791962)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 114, z, z)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		d = z
		goto b
	}
a:
	return 0
m:
	if l4 == 0 {
		goto d
	}
	if l1 != l4 {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	if y&1 != 0 {
		goto z
	}
d:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8979176, 257, 8791962)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, 102, A, A)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = A
	goto b
z:
	if y&2 == 0 {
		goto A
	}
	a8 = base.I32_rem_u_s(l5, b)
	i = b - a8
	j = i + l5
	if uint32(l3) < uint32(j) {
		goto B
	}
	if 257 <= uint32(i) {
		goto C
	}
	e = i - 1
	if ac != 768 {
		goto D
	}
	if uint32(i) < 2 {
		goto h
	}
	if e == 0 {
		goto h
	}
	base.MemoryFill(m, l1+l5, int32(0), e)
h:
	*(*uint8)(unsafe.Add(a, uint32(l1+l5+i-1))) = uint8(e)
	k = j
c:
	bf = base.I32_rem_u_s(k, b)
	if bf != 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, k)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bq != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ak = 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bt&2 != 0 {
		d = ak
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	am = l0 + 88
	an = l0 + 92
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ao = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch H - 768 {
	case 0:
		goto I
	case 1:
		goto J
	case 2, 3:
		goto i
	default:
	}
	switch H - 65277 {
	case 0, 2:
		goto i
	case 1:
		T = ao
		goto j
	default:
	}
	if H != 256 {
		T = ao
		goto j
	}
i:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = bx - b
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	ay = ax
	J = l1 + b
K:
	az = u + base.B2i32(b != 1)
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(az) <= uint32(f) {
		goto L
	}
	aN = 0
M:
	T = aN
j:
	aO = T
N:
	if aO != 0 {
		d = ak
		goto b
	}
	Fn14959(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn14960(m, 8979176, 315, 8791962)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aP = 0
	Fn14961(m, 57, 102, aP, aP)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = 0
	goto b
A:
	k = l5
	goto c
B:
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn14960(m, 8979176, 270, 8791962)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 57, 102, B, B)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = B
	goto b
C:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8979176, 275, 8791962)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 102, C, C)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = C
	goto b
D:
	if uint32(j) <= uint32(l5) {
		k = j
		goto c
	}
	ad = i & 7
	if ad != 0 {
		goto O
	}
	ai = l5
P:
	if uint32(i-1) < 7 {
		k = j
		goto c
	}
	E = ai
Q:
	g = l1 + E
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+7))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+6))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+4))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(e)
	aj = E + 8
	if uint32(aj) < uint32(j) {
		E = aj
		goto Q
	}
	k = j
	goto c
O:
	D = l5
	ae = ad
R:
	*(*uint8)(unsafe.Add(a, uint32(l1+D))) = uint8(e)
	af = 1
	ag = D + af
	ah = ae - af
	if ah != 0 {
		D = ag
		ae = ah
		goto R
	}
	ai = ag
	goto P
E:
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8979176, 292, 8791962)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 102, F, F)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = F
	goto b
F:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8979176, 298, 8791962)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 57, 102, G, G)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = G
	goto b
G:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15841(m, br, 8979176, 303)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto H
I:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = u + 1
	if uint32(ap) <= uint32(l) {
		goto S
	}
	aw = 0
T:
	aO = aw
	goto N
J:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = bu
	J = l1
	goto K
S:
	aq = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l-aq))))
	as = ar + aq
	at = 0
	I = ar + ap
	au = (b-as)&(b^-1) | (l - I ^ I | (I ^ l) ^ l)
	if at <= au {
		goto U
	}
	av = at
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - av
	bv = Fn19850(m, l2, l, l1, am, an, b, u, au>>31^-1, al)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = bv
	goto T
U:
	av = as
	goto V
L:
	if b != 1 {
		goto W
	}
	aM = -1
X:
	bC = Fn19850(m, l2, ay, J, am, an, b, u, aM, al)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aN = bC
	goto M
W:
	v = J + f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	K = az + h
	L = (f - K ^ K | (K ^ f) ^ f ^ -1) >> 31
	if f == 0 {
		s = L
		goto k
	}
	if f != 1 {
		goto Y
	}
	R = 0
	aI = L
Z:
	S = -1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+(R^S)))))
	if uint32(h) < uint32(R) {
		goto aa
	}
	aJ = bA ^ h ^ S
ab:
	s = aJ & aI
k:
	p = 255
	bB = base.B2i32(s&p == p)
	if s&p == p {
		goto ac
	}
	aK = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + f
	if s&p == p {
		goto ae
	}
	aL = 0
af:
	aM = aL
	goto X
Y:
	aA = 256
	if uint32(aA) <= uint32(f) {
		goto ag
	}
	N = f
ah:
	aB = 1
	r = 0
	O = v - aB
	aC = L
ai:
	aD = -1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(h) < uint32(r) {
		goto aj
	}
	aE = by ^ h ^ aD | -256
ak:
	aF = -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(v+(r^-2)))))
	if uint32(h) <= uint32(r) {
		goto al
	}
	aG = bz ^ h ^ aF | -256
am:
	P = aE & aC & aG
	aH = 2
	Q = r + aH
	if N&510 != Q {
		r = Q
		O = O - aH
		aC = P
		goto ai
	}
	if N&aB == 0 {
		s = P
		goto k
	}
	R = Q
	aI = P
	goto Z
ag:
	N = aA
	goto ah
aj:
	aE = aD
	goto ak
al:
	aG = aF
	goto am
aa:
	aJ = S
	goto ab
ac:
	aK = h ^ -1
	goto ad
ae:
	aL = -1
	goto af
n:
	U = c + 12
	w = c + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = b - aR
	if uint32(aQ) < uint32(aS) {
		goto an
	}
	q = aS
ao:
	if q != 0 {
		goto ap
	}
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ - q
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bK + q
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bL + q
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = bM & (0 - b)
	aU = bN
	goto o
an:
	q = aQ
	goto ao
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	base.MemoryCopy(m, l0+16+aR, bI, q)
	goto aq
p:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP == 0 {
		X = l1
		x = aV
		goto e
	}
	goto q
r:
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8979176, 334, 8791962)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 57, 106, V, V)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = V
	goto b
s:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8979176, 338, 8791962)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 57, 102, W, W)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = W
	goto b
f:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = aX
	aZ = ci
	goto w
t:
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8979176, 348, 8791962)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 57, 106, Y, Y)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = Y
	goto b
u:
	Fn14959(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn14960(m, 8979176, 355, 8791962)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 57, 106, aa, aa)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = aa
	goto b
v:
	Fn14959(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn14960(m, 8979176, 361, 8791962)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 57, 102, ab, ab)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d = ab
	goto b
x:
	cj = Fn19828(m, l0+16, t, b, c+12, c+8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
		a0 = base.B2i32(cl == 0)
		goto y
	}
	d = 0
	goto b
}
func Fn18679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, aB, W, ao, c, b, p, q, r, S, T, z, A, B, C, D int32
	var s, t, u, v, w, x, y, E, F, G, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, ap, a1, aq, a2, V, a3, a4, a5, H, I, J, e, f int32
	var g, h, i, j, k, K, L, N, O, P, Q, R, l, n, o, ar int32
	var as, at, a6, Z, au, a7, a8, av, a9, aw, ax, ba, bb, aa, bc, bd int32
	var be, ab, bf, bg, ac, bh, bi, bj, bk, ad, bl, bm, ae, bn, bo, bp int32
	var bq, af, br, bs, ag, bt, bu, bv, bw, ah, bx, by, ai, bz, bA, bB int32
	var bC, bD, bE, aj, bF, bG, ak, bH, bI, bJ, bK, al, bL, bM, am, bN int32
	var bO, an, bP, bQ, bR, bS, bT, bU, X, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, ay, b6, b7, Y, b8, az, b9, aA, ca, cb, U int32
	var cc int64
	d = 0
	aB = m.G0
	W = aB - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = d
	if l0 == d {
		U = d
		goto d
	}
	if l1 == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		goto l
	}
	c = l1
	b = ao
	p = d
	q = d
	r = d
	S = d
	T = d
	z = d
	A = d
	B = d
	C = d
	D = d
	s = d
	t = d
	u = d
	v = d
	w = d
	x = d
	y = d
	E = d
	F = d
	G = d
r:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aC - 97 {
	case 0:
		goto s
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
	case 2:
		goto t
	case 3:
		goto u
	case 10:
		goto v
	case 15:
		goto w
	case 18:
		goto x
	case 20:
		goto y
	}
c:
	ar = c + 20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		c = ar
		b = as
		p = H
		q = I
		r = J
		S = e
		T = f
		z = g
		A = h
		B = i
		C = j
		D = k
		s = K
		t = L
		u = N
		v = O
		w = P
		x = Q
		y = R
		E = l
		F = n
		G = o
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at == 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Z = a6
A:
	if n == 0 {
		goto m
	}
	au = l0 + 4
	a7 = Fn17074(m, au, n, k, Z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = 1
	ax = int32(uint32(a9)>>(uint(aw)%32)) & aw
D:
	if ax == 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8984331, 560, 8529696)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 57, 183, aa, aa)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	U = aa
d:
	m.G0 = W + 16
	return U
n:
	U = 1
	goto d
l:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
	}
E:
	goto n
e:
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8966804, V, 8611831)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b
	Fn14961(m, 57, 252, 8908320, W)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	U = 0
	goto d
F:
	if s == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = c
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = c
		goto c
	}
	V = 273
	goto e
b:
	H = p
	I = q
	J = r
	e = S
	f = T
	g = z
	h = A
	i = B
	j = C
	k = D
	K = s
	L = t
	N = u
	O = v
	P = w
	Q = x
	R = y
	l = E
	n = F
	o = G
	goto c
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch a0 - 107 {
	case 0:
		goto G
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	case 8:
		goto H
	}
x:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aR - 101 {
	case 0:
		goto I
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	case 16:
		goto J
	}
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aJ - 97 {
	case 0:
		goto K
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	case 17:
		goto L
	}
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aG != 101 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aH != 121 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aI != 0 {
		goto b
	}
	if r == 0 {
		H = p
		I = q
		J = c
		e = c
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 124
	goto e
u:
	aF = Fn27948(m, 8445567, b+1)
	a = m.M
	if aF != 0 {
		goto b
	}
	if x == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = c
		R = y
		l = E
		n = c
		o = G
		goto c
	}
	V = 90
	goto e
t:
	aE = Fn27948(m, 8764704, b+1)
	a = m.M
	if aE != 0 {
		goto b
	}
	if y == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = c
		l = c
		n = F
		o = G
		goto c
	}
	V = 79
	goto e
s:
	aD = Fn27948(m, 8636051, b+1)
	a = m.M
	if aD != 0 {
		goto b
	}
	if p == 0 {
		H = c
		I = q
		J = r
		e = S
		f = T
		g = c
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 68
	goto e
L:
	aQ = Fn27948(m, 8549526, b+2)
	a = m.M
	if aQ != 0 {
		goto b
	}
	if v == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = c
		K = s
		L = t
		N = u
		O = c
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 183
	goto e
K:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aK != 114 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aL != 116 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aM != 121 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	switch aN - 117 {
	case 0:
		goto M
	case 1:
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	aP = Fn27948(m, 8636067, b+6)
	a = m.M
	if aP != 0 {
		goto b
	}
	if w == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = c
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = c
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 168
	goto e
M:
	aO = Fn27948(m, 8636067, b+6)
	a = m.M
	if aO != 0 {
		goto b
	}
	if q == 0 {
		H = p
		I = c
		J = r
		e = S
		f = c
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 157
	goto e
J:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aT != 112 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aU != 112 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aV != 45 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aW != 112 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	switch aX - 114 {
	case 0:
		goto N
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	case 3:
		goto O
	}
I:
	aS = Fn27948(m, 8483562, b+2)
	a = m.M
	if aS != 0 {
		goto b
	}
	if r == 0 {
		H = p
		I = q
		J = c
		e = c
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 199
	goto e
O:
	aZ = Fn27948(m, 8635515, b+7)
	a = m.M
	if aZ != 0 {
		goto b
	}
	if t == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = c
		k = D
		K = s
		L = c
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 241
	goto e
N:
	aY = Fn27948(m, 8635220, b+7)
	a = m.M
	if aY != 0 {
		goto b
	}
	if u == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = c
		j = C
		k = D
		K = s
		L = t
		N = c
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 230
	goto e
H:
	a2 = Fn27948(m, 8507515, b+2)
	a = m.M
	if a2 == 0 {
		goto F
	}
	goto b
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ap != 109 {
		goto P
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aq = a1
Q:
	if aq != 0 {
		goto b
	}
	if q == 0 {
		H = p
		I = c
		J = r
		e = S
		f = c
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 262
	goto e
P:
	aq = 109 - ap
	goto Q
a:
	return 0
z:
	Z = 0
	goto A
m:
	if e == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bd == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be == 0 {
		goto f
	}
	ab = l0 + 12
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn15841(m, bf, 8984331, 430)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	bh = Fn15926(m, e, ab, ac, l0+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		U = ac
		goto d
	}
f:
	if g == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bj == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bk == 0 {
		goto g
	}
	ad = l0 + 20
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	Fn15841(m, bl, 8984331, 430)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	bn = Fn15926(m, g, ad, ae, l0+24)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		U = ae
		goto d
	}
g:
	if f == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bp == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bq == 0 {
		goto h
	}
	af = l0 + 28
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn15841(m, br, 8984331, 430)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	bt = Fn15926(m, f, af, ag, l0+44)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		U = ag
		goto d
	}
h:
	if h == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bv == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bw == 0 {
		goto i
	}
	ah = l0 + 32
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn15841(m, bx, 8984331, 430)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	bz = Fn15926(m, h, ah, ai, l0+48)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		U = ai
		goto d
	}
i:
	if o == 0 {
		goto o
	}
	bB = Fn15907(m, o, l0+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto o
	}
	U = 0
	goto d
B:
	U = 0
	goto d
C:
	ax = 0
	goto D
o:
	if j != 0 {
		goto R
	}
S:
	if i == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bJ == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK == 0 {
		goto j
	}
	al = l0 + 40
	bL = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn15841(m, bL, 8984331, 430)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	bN = Fn15926(m, i, al, am, l0+56)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		U = am
		goto d
	}
j:
	if l == 0 {
		U = 1
		goto d
	}
	an = 0
	bP = Fn15941(m, l, W+12)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		U = an
		goto d
	}
	if k != 0 {
		goto T
	}
U:
	bT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = Fn15078(m, Z, bT, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if X == 0 {
		goto p
	}
	bW = Fn15101(m, X, 9065930)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto V
	}
	bY = Fn15101(m, X, 9065966)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto W
	}
	b0 = Fn15101(m, X, 9065943)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto X
	}
	b2 = Fn15101(m, X, 9065956)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto p
	}
	Y = 3
k:
	*(*int32)(unsafe.Add(a, uint32(W+4))) = Y
	Fn15057(m, X)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	az = 1
Y:
	if az == 0 {
		U = an
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aA = b9 << 4
	cc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = cc
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ca
	goto n
R:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bD == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bE == 0 {
		goto q
	}
	aj = l0 + 36
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn15841(m, bF, 8984331, 430)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	bH = Fn15926(m, j, aj, ak, l0+52)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		U = ak
		goto d
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto S
T:
	bR = Fn15941(m, k, W+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		U = an
		goto d
	}
	goto U
p:
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8984331, 100, 8892593)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ay = 0
	Fn14961(m, 57, 145, ay, ay)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15057(m, X)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	az = 0
	goto Y
V:
	Y = 0
	goto k
W:
	Y = 1
	goto k
X:
	Y = 2
	goto k
	goto E
}
func Fn19447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bJ = Fn16374(m, l2, l1, bI, dD, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if 0 < bJ {
		bL = bJ
		goto e
	}
	Fn14959(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1136, 8401074)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bK = 0
	Fn14961(m, 57, 524292, bK, bK)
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
	Fn14959(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1124, 8401074)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn14961(m, 57, 168, 8896357, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	e = g
	goto c
t:
	aK = Fn15111(m, aD)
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
	ci = Fn16374(m, l2, l1, aN, ch, 3)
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
	k = Fn15015(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	f = Fn15111(m, E)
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
	Fn14959(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn14960(m, 8976769, 78, 9200414)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 4, 136, H, H)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c = 0
	d = H
b:
	Fn15841(m, c, 8976769, 152)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn15016(m, k)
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
	Fn14959(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1114, 8401074)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aw = 0
	Fn14961(m, 57, 524292, aw, aw)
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
	b5 = Fn19449(m, l0, aJ, h+12, 0, l1, l2)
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
	bV = Fn19434(m, aE, l3, l4, aG, aG, l1, l2, z)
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
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1071, 8401074)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, 524292, A, A)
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
	b2 = Fn14336(m, b1)
	a = m.M
	b3 = base.I32_div_s(b2+7, int32(8))
	B = Fn15838(m, b3, 8983269, 625)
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
	Fn14959(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1094, 8401074)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	Fn14961(m, 57, 166, 8953555, h)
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
	ce = Fn14336(m, cd)
	a = m.M
	cf = base.I32_div_s(ce+7, int32(8))
	D = Fn15838(m, cf, 8983269, 625)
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
	Fn14959(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1105, 8401074)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aO = 0
	Fn14961(m, 57, 524292, aO, aO)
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
	cy = Fn14336(m, cx)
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
	Fn14959(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn14960(m, 8976769, 99, 9200414)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 4, 109, ai, ai)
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
	Fn14959(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn14960(m, 8976769, 85, 9200414)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 4, 133, af, af)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	c = 0
	d = af
	goto b
X:
	Fn14959(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn14960(m, 8976769, 93, 9200414)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bj = 0
	Fn14961(m, 4, 109, bj, bj)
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
	b = Fn15838(m, i, 8976769, 108)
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
	cO = Fn16406(m, b, i, bk, f, bl)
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
	Fn14959(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn14960(m, 8976769, 126, 9200414)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	Fn14961(m, 4, 136, 8961211, j)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	c = b
	d = 0
	goto b
ax:
	Fn14959(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn14960(m, 8976769, 103, 9200414)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 4, 134, ak, ak)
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
	Fn14959(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn14960(m, 8976769, 120, 9200414)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 4, 135, ap, ap)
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
	dd = Fn15022(m, k, E)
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
	df = Fn15023(m, k, 23545604, 8)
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
	dh = Fn15023(m, k, l3, f)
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
	dl = Fn15025(m, k, j+16, 0)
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
	Fn14959(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn14960(m, 8976769, 144, 9200414)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bE = 0
	Fn14961(m, 4, 104, bE, bE)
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
	dj = Fn15023(m, k, q+b, aq)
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
	dA = Fn14336(m, dz)
	a = m.M
	dB = base.I32_div_s(dA+7, int32(8))
	ax = Fn15838(m, dB, 8983269, 625)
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
func Fn20037(m *base.Module, l0 int32, l1 int32) int32 {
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
	fy = Fn27955(m, l1)
	a = m.M
	Fn19867(m, b+128, l1, fy&1073741823)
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
	fW = Fn19879(m, b+128)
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
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+2)) = uint8(dI)
	dJ = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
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
	Fn19867(m, b+128, 9297736, 3)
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
	Fn19867(m, b+128, R, o)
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
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[81]))))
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
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(G&255)+uint32(_consts[82]))))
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
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[82]))))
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
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[82]))))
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
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[82]))))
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
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[81]))))
	if 2 < uint32(ec) {
		t = K
		goto g
	}
	ax = d + 2
	dc = 1
a4:
	n = dc + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[81]))))
	if uint32(ed) < 3 {
		ax = ax + 1
		dc = n
		goto a4
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[82]))))
	if ee&70 != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(n)-1))))
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[83]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[83]))))
	f1 = base.I64_rem_s(n^(fZ*3^f0<<2), int64(127))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(f1))+uint32(_consts[84]))))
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
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[82]))))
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
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[82]))))
	if d5&8 == 0 {
		goto r
	}
	ar = d + 3
	bb = 3
bi:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[82]))))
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
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[82]))))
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
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[82]))))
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
	el = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	goto B
a6:
	bN = bM
bM:
	U = bN & 255
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[86]))))
	if n != f2 {
		goto n
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[87]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[88]))))
	if bL&223 != eg {
		goto n
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[89]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eh != ei&223 {
		goto n
	}
	if n < 3 {
		goto H
	}
	dd = n - 2
	az = d + 2
	aA = ay + 23762786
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
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[90]))))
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
	Fn19867(m, b+128, A, v)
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
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[82]))))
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
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[82]))))
	if eG&8 == b6 {
		k = b6
		l = 0
		goto f
	}
	b7 = 1
	b8 = (int32(uint32(base.I32_extend8_s(Y<<(uint(b7)%32)))>>7)&9 + Y) & 15
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[82]))))
	if eH&8 == 0 {
		k = b8
		l = b7
		goto f
	}
	b9 = 4
	ca = (int32(uint32(base.I32_extend8_s(aO<<1))>>7)&9+aO)&15 | b8<<(uint(b9)%32)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i+b9))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[82]))))
	if eI&8 == 0 {
		goto b9
	}
	cb = (int32(uint32(base.I32_extend8_s(aP<<1))>>7)&9+aP)&15 | ca<<4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82]))))
	if eJ&8 == 0 {
		k = cb
		l = 3
		goto f
	}
	cc = 4
	cd = (int32(uint32(base.I32_extend8_s(aQ<<1))>>7)&9+aQ)&15 | cb<<(uint(cc)%32)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[82]))))
	if eK&8 == 0 {
		k = cd
		l = cc
		goto f
	}
	ce = 7
	cf = (int32(uint32(base.I32_extend8_s(aR<<1))>>(uint(ce)%32))&9+aR)&15 | cd<<4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i+ce))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[82]))))
	if eL&8 == 0 {
		goto ca
	}
	cg = (int32(uint32(base.I32_extend8_s(aS<<1))>>7)&9+aS)&15 | cf<<4
	cX = 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i+cX))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[82]))))
	if eM&cX == 0 {
		k = cg
		l = 6
		goto f
	}
	ch = 7
	ci = 9
	cj = (int32(uint32(base.I32_extend8_s(aT<<1))>>(uint(ch)%32))&ci+aT)&15 | cg<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+ci))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[82]))))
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
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[82]))))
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
	Fn19867(m, b+128, 9081039, 4)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto b
	}
	goto e
aK:
	f3 = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f3
	Fn19872(m, b+128, 8886096, b+80)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	goto e
aL:
	f6 = *(*float64)(unsafe.Add(a, uint32(a5)))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = f6
	Fn19872(m, b+128, 8767506, b - -64)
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
	Fn19872(m, b+128, 9265257, b+32)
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
	e5 = Fn19921(m, b+88, e4, f4, cM, 0)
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
	fa = Fn19998(m, b+88, 1)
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
	Fn19872(m, b+128, 9265257, b+48)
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
	Fn19982(m, b+88)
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
	Fn19872(m, b+128, 9240785, b+16)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
	goto e
aO:
	Fn19867(m, b+128, 9259142, 2)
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
	Fn19872(m, b+128, 8421885, b)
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
	Fn19867(m, b+128, 9272111, 1)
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
	fJ = *(*int32)(unsafe.Add(a, _consts[91]))
	if fJ != 0 {
		goto cj
	}
ck:
	fR = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn19856(m, j, h)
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
	fK = *(*int32)(unsafe.Add(a, _consts[93]))
	fL = m.T0[fK].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto b
	}
	fN = 25702016
	fO = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = fO - fL
	fP = 25702052
	fQ = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = fQ - 1
	goto ck
}
func Fn20271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, g, F, G, f, n, H, h, I, o, J, p, q, c, e int32
	var b, K, L, N, O, P, Q, R, r, S, i, s, j, t, T, U int32
	var V, k, u, l, v, W, X, w, x, y, z, A, B, C, Y, Z int32
	var aa, ab, D int32
	E = m.G0
	d = E - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = Fn20335(m, F+f*56)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	D = n
f:
	m.G0 = d + 16
	return D
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = I + f
	if o <= 1 {
		goto g
	}
	p = 1
	q = 56
	c = h + (f|p)*q
	e = int32(uint32(o) >> (uint(p) % 32))
	b = h + f&65534*q
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(g)+40))
	r = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, d+12, N, O, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if r < 0 {
		goto c
	}
	if r != 0 {
		goto d
	}
	if uint32(c) <= uint32(b) {
		goto d
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = 56
	T = base.I32_div_s(b-j, t)
	*(*int32)(unsafe.Add(a, uint32(i+e<<(uint(s)%32)))) = T
	U = *(*int32)(unsafe.Add(a, uint32(i+(e^1)<<(uint(s)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	w = j + U*t
	x = j
	y = b
	z = i
i:
	A = int32(uint32(e) >> 1)
	if A != 0 {
		c = w
		e = A
		b = y
		goto h
	}
	B = x
	C = z
j:
	Y = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B+Y*56)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(Z == 0)
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+23)))
	D = ab
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = h
	C = J
	goto j
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = 2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 56
	W = base.I32_div_s(c-l, v)
	*(*int32)(unsafe.Add(a, uint32(k+e<<(uint(u)%32)))) = W
	X = *(*int32)(unsafe.Add(a, uint32(k+(e^1)<<(uint(u)%32))))
	w = c
	x = l
	y = l + X*v
	z = k
	goto i
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto a
}
func Fn20335(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, bp, bq, ae, aJ, aK, aL, aM, r, G, c, aN, aO, aP, aQ, br int64
	var af, aR, s, H, ag, ah, I, J, t, K, ai, aj, L, N, u, v int64
	var bs, aS, bt, bu, aT, bv, aU, j int64
	var bw, d, b, bx, aV, k, by, aW, f, bz, ak, aX, h, l, al, aY int32
	var w, O, P, bA, bB, bC, am, bD, g, bE, bF, e, bG, x, y, an int32
	var Q, bH, ao, ap, bI, bJ, aZ, a0, n, aq, R, a1, bK, a2, a3, bL int32
	var bM, bN, a4, S, a5, a6, ar, as, a7, bO, at, a8, au, i, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, av, T, z, aw, A, o, a9, B, ba, bb int32
	var bX, bY, bZ, b0, ax, ay, az, bc, U, V, W, b1, C, aA, D, p int32
	var bd, E, be, bf, b2, b3, b4, b5, aB, aC, aD, bg, X, Y, Z, b6 int32
	var bh, b7, q, aa, aE, F, bi, b8, b9, ca, cb, bj, bk, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, aF, aG, cm, bl, aH, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, aI, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, ab, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, bm int32
	var cU, bn, cV, bo, cW, cX, ac int32
	_, _, _, _, _, _, _, _ = cg, ci, cr, ct, cB, cD, cN, cP
	ad = 0
	bw = m.G0
	d = bw - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
	bp = *(*int64)(unsafe.Add(a, uint32(l0)))
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bq <= bp {
		goto h
	}
i:
	bn = Fn20337(m, l0, d+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if bn != 0 {
		ac = bn
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bo
	cW = Fn20338(m, l0, bo, l0+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ac = cW
b:
	m.G0 = d + 32
	return ac
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != 0 {
		goto j
	}
k:
	bl = 0
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aH != 0 {
		goto m
	}
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aI != 0 {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ab != 0 {
		goto q
	}
r:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	ac = bl
	goto b
s:
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = Fn20336(m, cT, l0, b+32, aU)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if bm != 0 {
		ac = bm
		goto b
	}
	goto i
j:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aJ = base.I64_extend_i32_s(aW)
	f = Fn19863(m, aJ)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if f == 0 {
		goto t
	}
	aK = base.I64_rem_s(ae, aJ)
	aX = 0
	aL = ae - aK
	h = aW
	l = bx
	al = base.I32_wrap_i64(aK)
u:
	aY = b + 48
	aM = base.I64_extend_i32_s(h)
	w = al
	O = aX
	r = aL
	P = al
	G = ad
v:
	bA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	am = bA + bC*56
	bD = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if bD == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(am)+20))
	c = base.I64_extend_i32_s(g)
	aN = c + (r + base.I64_extend_i32_s(w))
	aO = c
w:
	aP = aN + 1
	aQ = int64(uint64(aO) >> 7)
	if aQ != 0 {
		aN = aP
		aO = aQ
		goto w
	}
	br = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	if ae+br < aP {
		goto c
	}
	if uint32(g) <= 127 {
		goto x
	}
	if uint32(g) <= 16383 {
		goto y
	}
	e = d + 22
	if uint64(c) <= 72057594037927935 {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(c)
	au = base.I32_wrap_i64(c)
	i = 128
	bP = int32(uint32(au)>>8) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bP)
	bQ = int32(uint32(au)>>15) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bQ)
	bR = int32(uint32(au)>>22) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bR)
	bS = base.I32_wrap_i64(int64(uint64(c)>>29)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bS)
	bT = base.I32_wrap_i64(int64(uint64(c)>>36)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bT)
	bU = base.I32_wrap_i64(int64(uint64(c)>>43)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bU)
	bV = base.I32_wrap_i64(int64(uint64(c)>>50)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bV)
	bW = base.I32_wrap_i64(int64(uint64(c)>>57)) | i
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bW)
	av = 9
A:
	if av <= 0 {
		U = w
		V = O
		I = r
		W = P
		J = G
		goto d
	}
	T = av
e:
	z = w
	aw = O
	A = T
	s = r
	o = P
	H = G
B:
	if aw != 0 {
		U = z
		V = aw
		I = s
		W = o
		J = H
		goto d
	}
	a9 = h - z
	if A < a9 {
		goto C
	}
	B = a9
D:
	if B != 0 {
		goto E
	}
F:
	ba = z + B
	if h == ba {
		goto G
	}
	ax = ba
	ay = 0
	ag = s
	az = o
	ah = H
H:
	bc = A - B
	if 0 < bc {
		z = ax
		aw = ay
		A = bc
		s = ag
		o = az
		H = ah
		goto B
	}
	U = ax
	V = ay
	I = ag
	W = az
	J = ah
d:
	if g <= 0 {
		X = U
		Y = V
		L = I
		Z = W
		N = J
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(am)+32))
	C = U
	aA = V
	D = g
	t = I
	p = W
	K = J
I:
	if aA != 0 {
		X = C
		Y = aA
		L = t
		Z = p
		N = K
		goto f
	}
	bd = h - C
	if D < bd {
		goto J
	}
	E = bd
K:
	if E != 0 {
		goto L
	}
M:
	be = C + E
	if h == be {
		goto N
	}
	aB = be
	aC = 0
	ai = t
	aD = p
	aj = K
O:
	bg = D - E
	if 0 < bg {
		C = aB
		aA = aC
		D = bg
		t = ai
		p = aD
		K = aj
		goto I
	}
	X = aB
	Y = aC
	L = ai
	Z = aD
	N = aj
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = Fn20271(m, b6, d+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if bh == 0 {
		w = X
		O = Y
		r = L
		P = Z
		G = N
		goto v
	}
	q = X
	aa = Y
	aE = bh
	u = L
	F = Z
	v = N
P:
	if aa == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u + base.I64_extend_i32_s(q)
	bu = *(*int64)(unsafe.Add(a, uint32(k)+80))
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = bu + v
	if f == 0 {
		aF = aa
		goto g
	}
	bk = aa
R:
	cc = *(*int32)(unsafe.Add(a, _consts[91]))
	if cc != 0 {
		goto S
	}
T:
	ck = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ck].(func(*base.Module, int32))(m, f)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aF = bk
g:
	aT = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	bv = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	if aE != 0 {
		goto U
	}
	aG = aF
V:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aU == aT {
		goto W
	}
X:
	if aG != 0 {
		bl = aG
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cm == 0 {
		goto s
	}
	goto k
a:
	return 0
t:
	ak = 0
	aX = 7
	aL = ad
	h = ak
	l = ak
	al = ak
	goto u
Y:
	q = w
	aa = O
	aE = 0
	u = r
	F = P
	v = G
	goto P
c:
	goto Y
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(g)
	T = 1
	goto e
y:
	bE = g & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(bE)
	bF = int32(uint32(g)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bF)
	T = 2
	goto e
z:
	bG = m.G0
	x = bG - 16
	af = c
	y = 1
	an = x + 3
	Q = 0
Z:
	bH = base.I32_wrap_i64(af) | 128
	*(*uint8)(unsafe.Add(a, uint32(Q+(x+6)))) = uint8(bH)
	ao = 1
	ap = Q + ao
	aR = int64(uint64(af) >> 7)
	if aR != 0 {
		af = aR
		y = y + ao
		an = an + ao
		Q = ap
		goto Z
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	bJ = bI & 127
	*(*uint8)(unsafe.Add(a, uint32(x)+6)) = uint8(bJ)
	aZ = y & 3
	a0 = 0
	if 4 <= uint32(y) {
		goto aa
	}
	a5 = Q
	a6 = a0
ab:
	ar = e + a6
	as = x + 6 + a5
	a7 = aZ
ac:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bO)
	at = 1
	a8 = a7 - at
	if a8 != 0 {
		ar = ar + at
		as = as - at
		a7 = a8
		goto ac
	}
ad:
	av = ap
	goto A
aa:
	n = an
	aq = a0
ae:
	R = e + aq
	a1 = 3
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n+a1))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bK)
	a2 = 1
	a3 = 2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n+a3))))
	*(*uint8)(unsafe.Add(a, uint32(R+a2))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n+a2))))
	*(*uint8)(unsafe.Add(a, uint32(R+a3))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(R+a1))) = uint8(bN)
	a4 = 4
	S = aq + a4
	if y&-4 != S {
		n = n - a4
		aq = S
		goto ae
	}
	if aZ == 0 {
		goto ad
	}
	a5 = S ^ -1 + ap
	a6 = S
	goto ab
C:
	B = A
	goto D
E:
	base.MemoryCopy(m, z+f, d+22+(T-A), B)
	goto F
G:
	bb = h - o
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, o+f, bb, base.I64_extend_i32_s(o)+s)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ax = 0
	ay = bZ
	ag = s + aM
	az = 0
	ah = H + base.I64_extend_i32_s(bb)
	goto H
J:
	E = D
	goto K
L:
	base.MemoryCopy(m, C+f, b1+(g-D), E)
	goto M
N:
	bf = h - p
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, p+f, bf, base.I64_extend_i32_s(p)+t)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aB = 0
	aC = b4
	ai = t + aM
	aD = 0
	aj = K + base.I64_extend_i32_s(bf)
	goto O
Q:
	if f == 0 {
		goto af
	}
	if F < q {
		goto ag
	}
	bj = 0
	aS = v
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u + base.I64_extend_i32_s(q)
	bt = *(*int64)(unsafe.Add(a, uint32(k)+80))
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = bt + aS
	bk = bj
	goto R
af:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u + base.I64_extend_i32_s(q)
	bs = *(*int64)(unsafe.Add(a, uint32(k)+80))
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = bs + v
	aF = 0
	goto g
ag:
	bi = q - F
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, F+f, bi, u+base.I64_extend_i32_s(F))
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bj = ca
	aS = v + base.I64_extend_i32_u(bi)
	goto ah
S:
	cd = *(*int32)(unsafe.Add(a, _consts[93]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 25702016
	ch = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = ch - ce
	ci = 25702052
	cj = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cj - 1
	goto T
U:
	aG = aE
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	goto X
m:
	cn = *(*int32)(unsafe.Add(a, _consts[91]))
	if cn != 0 {
		goto ai
	}
aj:
	cv = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[cv].(func(*base.Module, int32))(m, aH)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto n
ai:
	co = *(*int32)(unsafe.Add(a, _consts[93]))
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 25702016
	cs = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cs - cp
	ct = 25702052
	cu = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cu - 1
	goto aj
o:
	cx = *(*int32)(unsafe.Add(a, _consts[91]))
	if cx != 0 {
		goto ak
	}
al:
	cF = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[cF].(func(*base.Module, int32))(m, aI)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto p
ak:
	cy = *(*int32)(unsafe.Add(a, _consts[93]))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 25702016
	cC = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cC - cz
	cD = 25702052
	cE = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cE - 1
	goto al
q:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Fn20231(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[91]))
	if cJ != 0 {
		goto am
	}
an:
	cR = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[cR].(func(*base.Module, int32))(m, ab)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto r
am:
	cK = *(*int32)(unsafe.Add(a, _consts[93]))
	cL = m.T0[cK].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = 25702016
	cO = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cO - cL
	cP = 25702052
	cQ = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cQ - 1
	goto an
}
func Fn20467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b1, c, b, b2, b3, aE, b4, aF, b5, b6, aG, aH, b7, L, aI int32
	var N, O, b8, b9, ca, aJ, cb, aK, cc, cd, ce, cf, aL, cg, u, i int32
	var ch, aM, aN, P, ci, v, w, x, aO, aP, cj, aQ, aR, aS, ck, Q int32
	var cl, cm, cn, aT, co, cp, cq, R, y, aU, z, j, cr, S, T, cs int32
	var A, B, C, aV, aW, ct, aX, aY, aZ, cu, cv, a0, g, q, D, E int32
	var U, cw, cx, a1, cy, a2, a3, V, a4, a5, a6, W, cz, a7, cA, cB int32
	var a8, a9, ba, bb, bc, bd, be, F, cC, cD, X, Y, Z, bf, cE, cF int32
	var bg, bh, aa, r, bi, bj, bk, k, ab, o, ac, ad, bl, bm, bn, cG int32
	var s, bo, bp, G, cH, ae, af, ag, bq, cI, cJ, br, H, ah, bs, cK int32
	var cL, bt, bu, ai, bv, bw, bx, aj, by, cM, cN, bz, bA, bB, bC, bD int32
	var bE, bF, I, cO, cP, ak, al, am, bG, cQ, cR, bH, bI, an, bJ, bK int32
	var ao, bL, J, ap, aq, ar, as, at, bM, cS, au, cT, av, bN, cU, cV int32
	var bO, bP, t, cW, cX, cY, aw, cZ, bQ, ax, ay, az, c0, bR, l, c1 int32
	var bS, c2, aA, c3, aB, aC, aD, bT, c4, c5, bU, bV, bW, p, bX, c6 int32
	var c7, c8, c9, bY, bZ, da, K, b0, db, e, d, n, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, f int32
	_, _, _ = c6, dn, dp
	h = 0
	b1 = m.G0
	c = b1 - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if b2 != 0 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(b4)
	aF = l0 + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+78)))
	if b6&1 == 0 {
		goto w
	}
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 2 <= L {
		goto y
	}
z:
	if b5&1 == 0 {
		goto A
	}
B:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if cd == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce | 16
o:
	if l1 == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aL == 0 {
		f = c
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Fn19876(m, cg, base.I64_extend_i32_u(u)+1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if i == 0 {
		f = c
		goto b
	}
	if u != 0 {
		goto F
	}
G:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(u+i))) = uint8(aM)
	aN = -1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[82]))))
	if aM <= ci {
		g = i
		q = aN
		goto d
	}
	if P == 91 {
		goto H
	}
	v = P
I:
	w = 1
	x = i
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w+i))))
	if v == aO {
		goto K
	}
	aQ = aO
	aR = w
L:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aQ)
	aS = 1
	w = aR + aS
	x = x + aS
	goto J
b:
	m.G0 = f + 16
	return
e:
	if d == 0 {
		f = n
		goto b
	}
	if e == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(dc) <= uint32(d) {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(dd) <= uint32(d) {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(d) < uint32(df) {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = d
	f = n
	goto b
N:
	Fn19917(m, l0, 8894845, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e = b
	d = k
	n = c
	goto e
f:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bM <= 0 {
		e = b
		d = J
		n = c
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = l0
	cT = l1
	av = bM
	bN = b
	cU = J
	cV = ap
	bO = aq
	bP = at
	t = h
	cW = ar
	cX = c
	cY = as
	aw = cS
O:
	if base.B2i32(bO != t)&base.B2i32(0 <= bO) != 0 {
		K = av
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if bQ == 0 {
		K = av
		goto g
	}
	ax = int32(1) << (uint(t) % 32)
	ay = bQ
P:
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+43)))
	if c0 == 1 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bR == 0 {
		goto h
	}
	l = bR
Q:
	if base.B2i32(l == cV)|(base.B2i32(cT == 0)|base.B2i32(az == cW)) != 0 {
		goto i
	}
	if cY != 0 {
		goto R
	}
S:
	if bP == 0 {
		goto c
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+52)))
	if bS == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aA = 0
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+aA<<2)))
	aB = c3
	aC = bP
U:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == bT {
		goto V
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[83]))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[83]))))
	if c4 != c5 {
		goto W
	}
X:
	bU = 1
	aB = aB + bU
	aC = aC + bU
	goto U
j:
	bl = Fn20055(m, b, k, o)
	a = m.M
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bm < bn {
		goto Y
	}
Z:
	ao = 0
aa:
	if ao == 0 {
		goto ab
	}
	bL = ao
ac:
	J = k
	ap = bL
	aq = ac
	ar = bl
	as = ad
	at = 0
	goto f
r:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a2 == 0 {
		goto ad
	}
	a3 = a2
	V = g + 1
	a4 = h
ae:
	a5 = (a4 + a3&223) * -1640531535
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a6 != 0 {
		a3 = a6
		V = V + 1
		a4 = a5
		goto ae
	}
	W = a5
af:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	if a7 != 0 {
		goto ag
	}
	a9 = b + 436
	ba = b + 440
ah:
	bb = 25702500
	bc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if bc == 0 {
		aa = bb
		goto k
	}
	bd = ba
	be = bc
ai:
	F = *(*int32)(unsafe.Add(a, uint32(bd)))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if W != cC {
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	X = cD
	Y = g
aj:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z == bf {
		goto ak
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[83]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[83]))))
	if cE != cF {
		goto s
	}
al:
	bg = 1
	X = X + bg
	Y = Y + bg
	goto aj
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cy + 1
	f = c
	goto b
w:
	aG = 0
	aH = Fn20054(m, b, aG, aF, aG)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aH != 0 {
		a1 = aH
		goto t
	}
	goto x
a:
	return
y:
	aI = 4
	N = L<<(uint(aI)%32) - aI
	O = L + 1
am:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+N)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+78)))
	if ca&1 == 0 {
		goto an
	}
ao:
	aK = O - 1
	if 2 < uint32(aK) {
		N = N - 16
		O = aK
		goto am
	}
	goto z
an:
	aJ = Fn20054(m, b, O-2, aF, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aJ != 0 {
		a1 = aJ
		goto t
	}
	goto ao
A:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cc & -2
	goto B
C:
	J = h
	ap = h
	aq = -1
	ar = h
	as = h
	at = 0
	goto f
d:
	D = 0
ap:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+g))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[96]))))
	if E == U {
		goto aq
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[83]))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[83]))))
	if cw != cx {
		goto r
	}
ar:
	D = D + 1
	goto ap
as:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cl != 0 {
		goto at
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+180)))
	R = l1
	y = cq
au:
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if aU == 0 {
		f = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = Fn19876(m, b, base.I64_extend_i32_u(z)+1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if j == 0 {
		f = c
		goto b
	}
	if z != 0 {
		goto av
	}
aw:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[82]))))
	if cs < S {
		goto ax
	}
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(cv+y<<4)))
	if a0 != 0 {
		k = j
		ab = S
		o = a0
		ac = y
		ad = h
		goto j
	}
	g = j
	q = y
	goto d
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf != 0 {
		goto as
	}
	goto E
F:
	base.MemoryCopy(m, i, aL, u)
	goto G
H:
	v = 93
	goto I
az:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ck)
	g = i
	q = aN
	goto d
K:
	aP = w + 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+aP))))
	if cj != v {
		goto az
	}
	aQ = v
	aR = aP
	goto L
at:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+181)))
	if cm != 0 {
		goto aA
	}
	aT = Fn20480(m, Q, l1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if 0 <= aT {
		R = l2
		y = aT
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn19917(m, l0, 9029876, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	f = c
	goto b
aA:
	Fn19917(m, l0, 8801117, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = c
	goto b
av:
	base.MemoryCopy(m, j, aU, z)
	goto aw
ax:
	if T == 91 {
		goto aB
	}
	A = T
aC:
	B = 1
	C = j
aD:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+j))))
	if A == aV {
		goto aE
	}
	aX = aV
	aY = B
aF:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aX)
	aZ = 1
	B = aY + aZ
	C = C + aZ
	goto aD
aB:
	A = 93
	goto aC
aG:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cu)
	goto ay
aE:
	aW = B + 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j+aW))))
	if ct != A {
		goto aG
	}
	aX = A
	aY = aW
	goto aF
aq:
	if E != 0 {
		goto ar
	}
	goto r
ad:
	W = h
	goto af
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cB = base.I32_rem_u_s(W, cA)
	a8 = a7 + cB<<3
	a9 = a8
	ba = a8 + 4
	goto ah
k:
	r = base.B2i32(E == U)
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bi == 0 {
		goto aH
	}
	bj = 0
	bk = 20
	if bi+cz*bk != bk {
		J = g
		ap = bj
		aq = q
		ar = h
		as = r
		at = g
		goto f
	}
	k = g
	ab = r
	o = bj
	ac = q
	ad = r
	goto j
aI:
	aa = bb
	goto k
s:
	bh = be - 1
	if bh != 0 {
		bd = F
		be = bh
		goto ai
	}
	goto aI
ak:
	if Z != 0 {
		goto al
	}
	aa = F
	goto k
aH:
	k = g
	ab = r
	o = 0
	ac = q
	ad = r
	goto j
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = bm
aJ:
	bo = base.B2i32(uint32(s) < 2)
	bp = cG + (s^bo)<<4
	G = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if o == 0 {
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bp)))
	ae = cH
	af = o
aK:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag == bq {
		goto aL
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[83]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[83]))))
	if cI != cJ {
		goto aM
	}
aN:
	br = 1
	ae = ae + br
	af = af + br
	goto aK
m:
	bK = s + 1
	if bK != bn {
		s = bK
		goto aJ
	}
	goto Z
l:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bt == 0 {
		goto aO
	}
	bu = bt
	ai = k + 1
	bv = 0
aP:
	bw = (bv + bu&223) * -1640531535
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bx != 0 {
		bu = bx
		ai = ai + 1
		bv = bw
		goto aP
	}
	aj = bw
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if by != 0 {
		goto aR
	}
	bA = G + 28
	bB = G + 32
aS:
	bC = 25702500
	bD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bD == 0 {
		an = bC
		goto n
	}
	bE = bB
	bF = bD
aT:
	I = *(*int32)(unsafe.Add(a, uint32(bE)))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if aj != cO {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ak = cP
	al = k
aU:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == bG {
		goto aV
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[83]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[83]))))
	if cQ != cR {
		goto u
	}
aW:
	bH = 1
	ak = ak + bH
	al = al + bH
	goto aU
aM:
	if bo != s {
		goto m
	}
	H = 0
aX:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[97]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(H+o))))
	if ah == bs {
		goto aY
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[83]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[83]))))
	if cK != cL {
		goto m
	}
aZ:
	H = H + 1
	goto aX
aL:
	if ag != 0 {
		goto aN
	}
	goto l
aY:
	if ah != 0 {
		goto aZ
	}
	goto l
aO:
	aj = 0
	goto aQ
aR:
	cM = *(*int32)(unsafe.Add(a, uint32(G)+24))
	cN = base.I32_rem_u_s(aj, cM)
	bz = by + cN<<3
	bA = bz
	bB = bz + 4
	goto aS
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if bJ != 0 {
		ao = bJ
		goto aa
	}
	goto m
a0:
	an = bC
	goto n
u:
	bI = bF - 1
	if bI != 0 {
		bE = I
		bF = bI
		goto aT
	}
	goto a0
aV:
	if am != 0 {
		goto aW
	}
	an = I
	goto n
ab:
	if base.B2i32(bl == 0)&(ab^1) != 0 {
		goto N
	}
	bL = 0
	goto ac
a1:
	e = bN
	d = cU
	n = cX
	goto e
g:
	b0 = t + 1
	if b0 < K {
		av = K
		t = b0
		aw = aw + 16
		goto O
	}
	goto a1
a2:
	da = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	K = da
	goto g
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bZ != 0 {
		ay = bZ
		goto P
	}
	goto a2
c:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bY != 0 {
		l = bY
		goto Q
	}
	goto h
i:
	bW = *(*int32)(unsafe.Add(a, uint32(au)+120))
	if bW != 0 {
		goto a3
	}
	p = au
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if bX&ax != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = int32(int64(bX) | int64(ax))
	if t != 1 {
		goto v
	}
	c6 = Fn19935(m, p)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = int32(int64(c8) | int64(ax))
	Fn20507(m, au, l, -1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto c
R:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+56)))
	if c1&8 != 0 {
		goto i
	}
	goto S
W:
	bV = aA + 1
	if bV != bS {
		aA = bV
		goto T
	}
	goto c
V:
	if aD != 0 {
		goto X
	}
	goto i
a3:
	p = bW
	goto a4
p:
	dj = *(*int32)(unsafe.Add(a, _consts[91]))
	if dj != 0 {
		goto a5
	}
a6:
	dr = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[dr].(func(*base.Module, int32))(m, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f = n
	goto b
q:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if dh == 0 {
		goto p
	}
	Fn19856(m, e, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f = n
	goto b
M:
	de = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
	f = n
	goto b
a5:
	dk = *(*int32)(unsafe.Add(a, _consts[93]))
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = 25702016
	do = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = do - dl
	dp = 25702052
	dq = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = dq - 1
	goto a6
}
func Fn21549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aq = Fn21819(m, l0, 1, l3, l4)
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
	bD = *(*int32)(unsafe.Add(a, _consts[98]))
	if bD <= 0 {
		b = j
		goto a
	}
G:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bE
	Fn21457(m, l0, 8415680, d+96)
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
	V = Fn22102(m, g, c, 1)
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
	aM = Fn21819(m, l0, 1, c, h)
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
	aD = *(*int32)(unsafe.Add(a, _consts[98]))
	if aD <= 0 {
		goto e
	}
R:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ag
	Fn21457(m, l0, 8541119, d+48)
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[99]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[99]))))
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
	Fn21447(m, l0, 9264889, d+32)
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
	Fn21447(m, l0, 8956433, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4294967305
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_extend8_s(o)
	Fn21447(m, l0, 8422075, d+16)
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
	aC = *(*int32)(unsafe.Add(a, _consts[98]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[98]))
	if aS <= 0 {
		l = i
		goto g
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h
	Fn21457(m, l0, 8675387, d - -64)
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
	aR = *(*int32)(unsafe.Add(a, _consts[98]))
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
	S = Fn22102(m, g, 9350794, 2)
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
	T = Fn21534(m, l0, q, x)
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
	bd = Fn21819(m, l0, y, q, x)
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
	bi = *(*int32)(unsafe.Add(a, _consts[98]))
	if bi <= 0 {
		goto h
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = q
	Fn21457(m, l0, 9262389, d+80)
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
	bh = *(*int32)(unsafe.Add(a, _consts[98]))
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
	by = *(*int32)(unsafe.Add(a, _consts[98]))
	if by <= 0 {
		b = f
		goto a
	}
ao:
	Fn21457(m, l0, 8787388, 0)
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
	bx = *(*int32)(unsafe.Add(a, _consts[98]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[98]))
	if 0 < bC {
		goto G
	}
	b = j
	goto a
}
func Fn21595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, ar, as, X, y, g, d, j, e, z, at, au, av, Y, o, A int32
	var Z, B, C, D, E, aa, aw, ax, ay, ab, F, G, p, ac, H, I int32
	var J, az, aA, aB, q, K, aC, aD, aE, r, L, s, N, ad, t, k int32
	var aF, O, ae, l, aG, af, b, P, Q, R, ag, aH, ah, aI, aJ, h int32
	var aK, ai, aj, aL, n, S, u, v, w, aM, ak, aN, aO, aP, aQ, c int32
	var T, aR, al, aS, aT, f, am, U, i, an, ao, ap, x, aU int32
	var aV, aW, aX, aY, aq, V int64
	_ = aS
	W = 0
	ar = m.G0
	m.G0 = ar - 32
	as = m.G0
	if as < W {
		goto m
	}
	X = l4 + 1
	if 40 < uint32(X) {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	y = l0 + 104
	g = l1
	d = l2
	j = W
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	z = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	switch at {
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
	default:
		i = z
	case 7:
		goto v
	case 8:
		ap = j
		goto w
	}
e:
	an = i + j
	ao = d - i
	if ao != 0 {
		g = g + i
		d = ao
		j = an
		goto p
	}
	ap = an
w:
	x = ap
f:
	aU = m.G0
	m.G0 = aU + 32
	return x
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = -1
	goto f
o:
	x = 0
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = V
	i = U
	goto e
b:
	U = 0
	V = 0
	goto g
a:
	if j != 0 {
		goto x
	}
	am = f
y:
	x = am
	goto f
c:
	switch c + 2 {
	case 0, 1:
		f = c
		goto a
	case 2:
		goto z
	default:
	}
	if uint32(c-268435456) < 2 {
		f = c
		goto a
	}
	i = c
	goto e
A:
	aP = Fn21596(m, l0, g, d, l3, X)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	c = aP
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 7
	U = z
	V = aq
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 2
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aO
	goto b
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aG == 0 {
		goto A
	}
	af = -1
	if 38 < l4 {
		f = af
		goto a
	}
	b = z
	P = 0
	Q = g
	R = d
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if (base.B2i32(uint32(ag) < uint32(aH))|P)&1 != 0 {
		goto C
	}
	n = ag
D:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if n == 0 {
		goto E
	}
	u = S - n
	if n == S {
		goto k
	}
	if u == 0 {
		goto k
	}
	base.MemoryCopy(m, y, n+y, u)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	v = u
F:
	if 256 <= uint32(v) {
		goto G
	}
	w = Fn21596(m, l0, v+y, 256-v, l3, l4+2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	switch w + 2 {
	case 0, 1:
		goto H
	case 2:
		goto I
	default:
	}
	if 2 <= uint32(w-268435456) {
		goto J
	}
H:
	if b != 0 {
		goto K
	}
	ak = w
L:
	c = ak
	goto c
t:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	O = base.I32_wrap_i64(aX)
	if uint32(O) <= 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 4
	goto b
i:
	L = Fn27955(m, r)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	s = base.I32_wrap_i64(aV)
	if uint32(s) < uint32(L) {
		goto N
	}
	N = s - L
	if 1 < uint32(N) {
		goto O
	}
	ad = N + 9350794
	t = 2 - N
P:
	if uint32(t) < uint32(d) {
		goto Q
	}
	k = d
R:
	if k != 0 {
		goto S
	}
T:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aW + base.I64_extend_i32_u(k)
	if t != 0 {
		i = k
		goto e
	}
O:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aF
	goto b
r:
	if e == 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	r = aE
	goto i
s:
	if e == 0 {
		goto U
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 8815322
	Z = 12
	if o == 0 {
		goto V
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == 0 {
		goto W
	}
	C = o + 1
	D = A
	E = Z
	aa = B
X:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[100]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[100]))))
	if aw != ay {
		goto Y
	}
	ab = 1
	F = D + ab
	G = E - ab
	p = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if p == 0 {
		H = F
		I = p
		J = G
		goto l
	}
	ac = 1
	if E != ac {
		C = C + ac
		D = F
		E = G
		aa = p
		goto X
	}
	H = F
	I = p
	J = G
l:
	if J == 0 {
		goto Z
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[100]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[100]))))
	q = base.B2i32(az == aB)
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		r = K
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aC != 58 {
		r = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 2
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aD
	goto b
q:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av&2 != 0 {
		goto aa
	}
	Y = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Y
	goto b
aa:
	Y = 4
	goto ab
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 3
	goto b
V:
	q = base.B2i32(o|A == 0) & 1
	goto j
W:
	H = A
	I = B
	J = Z
	goto l
Y:
	q = 0
	goto j
Z:
	q = 1
	goto j
N:
	ad = r + s
	t = L - s
	goto P
Q:
	k = t
	goto R
S:
	base.MemoryCopy(m, g, ad, k)
	goto T
M:
	ae = 2 - O
	if uint32(ae) < uint32(d) {
		goto ac
	}
	l = d
ad:
	if l != 0 {
		goto ae
	}
af:
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	U = l
	V = aY + base.I64_extend_i32_u(l)
	goto g
ac:
	l = ae
	goto ad
ae:
	base.MemoryCopy(m, g, O+9350794, l)
	goto af
ag:
	b = b + h
	Q = h + Q
	R = R - h
	goto h
C:
	ah = P & 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	h = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, R, ah, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	if h != 0 {
		goto ah
	}
	if ah != 0 {
		c = b
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = aL
	goto D
d:
	return 0
ah:
	ai = 2
	if uint32(ai) <= uint32(h+ai) {
		goto ag
	}
	if b != 0 {
		goto ai
	}
	aj = h
aj:
	c = aj
	goto c
ai:
	aj = b
	goto aj
E:
	v = S
	goto F
G:
	if b != 0 {
		c = b
		goto c
	}
	f = af
	goto a
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aN + w
	goto h
I:
	P = 1
	goto h
K:
	ak = b
	goto L
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 8
	T = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aR != 2 {
		f = T
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al == 0 {
		f = T
		goto a
	}
	aS = Fn27885(m, al)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	f = T
	goto a
x:
	am = j
	goto y
}
func Fn21596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, o, R, b, C, p, f, d, j, g, D, S, T, w, E, k int32
	var q, F, G, H, I, l, r, x, y, J, n, z, s, U, K, V int32
	var t, h, L, N, i, W, X, Y, O, A, P, Z, aa, ab, ac, ad int32
	var ae, c, e, u int32
	var Q, af, ag, ah, ai, aj, ak, al, v, am int64
	B = l4 + 1
	if 40 < uint32(B) {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(o+1) < 2 {
		u = o
		goto d
	}
	if uint32(o-268435456) < 2 {
		u = o
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if Q == -1 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if af < Q {
		goto g
	}
	e = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = e
	u = e
d:
	return u
k:
	return -1
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch R - 2 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Z&4 == 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1, l2, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto i
	}
	c = ad
e:
	switch c + 2 {
	case 0:
		u = c
		goto d
	case 1, 2:
		e = c
		goto a
	default:
	}
	if uint32(c-268435456) < 2 {
		e = c
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = am + base.I64_extend_i32_u(c)
	e = c
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if W < 0 {
		goto q
	}
	Y = Fn27882(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y == 0 {
		A = O
		goto j
	}
	Fn27883(m, i)
	a = m.M
	A = O
j:
	if int32(uint32(A)>>4)&1 == 0 {
		goto h
	}
	e = 0
	goto a
m:
	if B == 40 {
		goto r
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = b + 12
	p = b - -64
	f = l1
	d = l2
	j = 0
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch S {
	case 0, 4:
		goto t
	default:
		h = D
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		c = j
		goto e
	}
f:
	L = h + j
	N = d - h
	if N != 0 {
		f = f + h
		d = N
		j = L
		goto s
	}
	c = L
	goto e
r:
	e = -1
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	h = t
	goto f
c:
	t = 0
	v = 0
	goto b
w:
	if g == 0 {
		goto x
	}
	s = Fn21595(m, g, f, d, l3, l4+2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	switch s + 2 {
	case 0, 1:
		goto y
	case 2:
		goto z
	default:
	}
	if 2 <= uint32(s-268435456) {
		h = s
		goto f
	}
y:
	if j != 0 {
		goto A
	}
	K = s
B:
	c = K
	goto e
v:
	if g != 0 {
		goto C
	}
	ak = *(*int64)(unsafe.Add(a, uint32(p)+8))
	r = base.I32_wrap_i64(ak)
	if uint32(r) < 46 {
		goto D
	}
	x = r - 46
	if 4 <= uint32(x) {
		z = 0
		goto E
	}
	y = 4 - x
	J = x + 9350738
F:
	if uint32(y) < uint32(d) {
		goto G
	}
	n = d
H:
	if n != 0 {
		goto I
	}
J:
	al = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = al + base.I64_extend_i32_u(n)
	z = n
E:
	if z != 0 {
		h = z
		goto f
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	goto c
u:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+72))
	w = base.I32_wrap_i64(ag)
	if uint32(w) <= 3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 6
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	t = D
	v = 2
	goto b
L:
	E = 4 - w
	if uint32(E) < uint32(d) {
		goto M
	}
	k = d
N:
	if k != 0 {
		goto O
	}
P:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+72))
	t = k
	v = ah + base.I64_extend_i32_u(k)
	goto b
M:
	k = E
	goto N
O:
	base.MemoryCopy(m, f, w+9225759, k)
	goto P
C:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+72))
	q = base.I32_wrap_i64(ai)
	if uint32(q) <= 45 {
		goto Q
	}
	F = q - 46
	if 1 < uint32(F) {
		goto K
	}
	G = F + 9350794
	H = 48
R:
	I = H - q
	if uint32(I) < uint32(d) {
		goto S
	}
	l = d
T:
	if l != 0 {
		goto U
	}
V:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	t = l
	v = aj + base.I64_extend_i32_u(l)
	goto b
Q:
	G = q + C
	H = 46
	goto R
S:
	l = I
	goto T
U:
	base.MemoryCopy(m, f, G, l)
	goto V
D:
	y = 46 - r
	J = C + r
	goto F
G:
	n = y
	goto H
I:
	base.MemoryCopy(m, f, J, n)
	goto J
x:
	*(*int32)(unsafe.Add(a, uint32(p))) = 8
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto c
i:
	return 0
A:
	K = j
	goto B
q:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	A = X
	goto j
n:
	e = 0
	goto a
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aa == 0 {
		ab = 1
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ab)
		goto p
	}
	return -2
}
func Fn21713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, b, e, a5, a6, a7, Y, Z, aa, a8, D, ab, ac, a9, ba, ad int32
	var n, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, t, ae int32
	var E, af, o, bo, ag, bp, bq, br, ah, bs, bt, bu, bv, bw, bx, ai int32
	var by, F, aj, bz, G, bA, bB, ak, bC, bD, i, bE, bF, al, bG, u int32
	var am, bH, an, bI, j, ao, ap, H, I, bJ, aq, bK, J, bL, bM, h int32
	var bN, bO, K, bP, ar, bQ, bR, g, bS, bT, bU, bV, bW, bX, v, bY int32
	var as, bZ, b0, b1, b2, at, b3, b4, au, b5, av, b6, b7, aw, w, b8 int32
	var L, b9, ca, cb, cc, cd, ax, ay, ce, az, cf, cg, aA, ch, aB, ci int32
	var cj, ck, cl, cm, cn, co, f, cp, aC, aD, cq, cr, cs, N, ct, x int32
	var cu, cv, cw, cx, aE, cy, O, cz, cA, aF, aG, aH, cB, p, cC, aI int32
	var cD, cE, cF, cG, aJ, aK, y, cH, cI, cJ, aL, cK, aM, cL, cM, cN int32
	var P, aN, cO, Q, aO, cP, R, d, aP, S, cQ, aQ, cR, aR, cS, aS int32
	var aT, cT, aU, cU, cV, cW, cX, cY, cZ, c0, aV, c1, c2, c3, c4, k int32
	var aW, c5, c6, c int32
	var c7, T, c8, c9, z, aX, da, U, db, l, dc, A, dd, V, aY, W int64
	var aZ, X, de, a0, q, a1, a2, r, df, B, dg, C, s, a3 int64
	_, _, _, _, _ = bk, bP, cP, cX, c4
	a4 = m.G0
	b = a4 - 384
	m.G0 = b
	e = Fn21473(m, l0, 8394642)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(a6)
	if e == 0 {
		goto s
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if a7&1 != 0 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if bS == 1 {
		goto u
	}
	bW = Fn12035(m, g, b+240)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	v = bW
v:
	if v == -1 {
		goto w
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+2200)) = U
	bY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	as = base.B2i32(g == -1) | base.B2i32(bY&61440 == 16384)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(as)
	db = *(*int64)(unsafe.Add(a, uint32(b)+288))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	if bZ != 0 {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if b0 == 0 {
		goto h
	}
	b1 = Fn21892(m, l0, U)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto h
	}
	c = 0
b:
	m.G0 = b + 384
	return c
a:
	return 0
s:
	c = 2
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = 47
	aa = Fn27947(m, Y, Z)
	a = m.M
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a8 == Z {
		goto x
	}
	D = 0
y:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(ab)
	ac = 37
	if D == ab {
		c = ac
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if a9 == 0 {
		c = ac
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+876))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	if c7 == 0 {
		goto z
	}
	ad = 268439553
A:
	n = Fn12033(m, Y, ad, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if n < 0 {
		goto B
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	if T != -1 {
		goto C
	}
D:
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if c8 < 0 {
		goto E
	}
F:
	bn = m.G0
	t = bn - 16
	m.G0 = t
	ae = b + 180
	E = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	af = b + 96
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == E {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if ag == 0 {
		goto H
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+488)))
	if bq&64 != 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+240))
	if ah != 0 {
		goto J
	}
K:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	bx = *(*int32)(unsafe.Add(a, _consts[101]))
	ai = m.T0[bx].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+240)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if ai == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F)+244)) = aj
	G = F
M:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(G)+488)))
	bB = bA | 64
	*(*uint16)(unsafe.Add(a, uint32(G)+488)) = uint16(bB)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+240))
	*(*int32)(unsafe.Add(a, uint32(af))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+244))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bD
	i = 0
e:
	m.G0 = t + 16
	if i != 0 {
		K = i
		goto k
	}
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	al = Fn21835(m, l0, bE, bF, b+228, b+239)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if al != 0 {
		h = al
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if u == 0 {
		goto O
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if z != 0 {
		goto P
	}
	am = u
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = am
	ao = bH
R:
	ap = 55
	H = Fn12018(m, n, ao, j)
	a = m.M
	I = 0
	bJ = base.B2i32(I <= H)
	if I <= H {
		goto S
	}
	aq = I
T:
	*(*int32)(unsafe.Add(a, uint32(b+232))) = aq
	if bJ == 0 {
		h = ap
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bK != j {
		h = ap
		goto c
	}
	if j != 0 {
		goto U
	}
V:
	J = Fn21708(m, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if J != 0 {
		h = J
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+239)))
	if bM&1 == 0 {
		goto N
	}
	h = J
c:
	if h != 0 {
		K = h
		goto k
	}
	bN = Fn21695(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	K = bN
k:
	bP = Fn12021(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+488)))
	bR = bQ & 65471
	*(*uint16)(unsafe.Add(a, uint32(ar)+488)) = uint16(bR)
	c = K
	goto b
x:
	D = aa
	goto y
z:
	ad = 268472320
	goto A
B:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn21447(m, l0, 8752036, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = 23
	goto b
C:
	if 0 <= T {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	bh = bg & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(bh)
X:
	goto D
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = T
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	bf = be | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(bf)
	goto X
E:
	bi = Fn12035(m, n, b+240)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		c9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = c9
		goto F
	}
	bk = Fn12021(m, n)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	Fn21447(m, l0, 8567268, b - -64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = 23
	goto b
G:
	Fn21447(m, l0, 8834381, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	i = 2
	goto e
H:
	Fn21447(m, l0, 9210749, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	i = 2
	goto e
I:
	Fn21447(m, l0, 8895006, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = 81
	goto e
J:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+244))
	if uint32(ag) <= uint32(bs) {
		G = o
		goto M
	}
	bt = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[bt].(func(*base.Module, int32))(m, ah)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(bv)+240)) = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	Fn21447(m, l0, 8540232, t)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	i = 27
	goto e
O:
	h = 0
	goto c
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0
	an = base.I32_wrap_i64(z)
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = u - an
	ao = bI + an
	goto R
P:
	aX = base.I64_extend_i32_u(u)
	if z < aX {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = z - aX
	am = 0
	goto Q
S:
	aq = H
	goto T
U:
	da = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+1096)) = da + base.I64_extend_i32_u(j)
	Fn21774(m, l0+1112, j)
	a = m.M
	goto V
l:
	co = m.G0
	f = co - 32
	m.G0 = f
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if cp&2 == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	if aC == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	aD = f + 12
	cq = Fn22123(m, aD, f+24, 9223372036854775807)
	a = m.M
	cr = Fn22121(m, aD, 45)
	a = m.M
	if cr != 0 {
		goto f
	}
	cs = Fn22123(m, f+12, f+16, 9223372036854775807)
	a = m.M
	if cs != 0 {
		goto Z
	}
	if cq != 0 {
		goto aa
	}
	aY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	W = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if aY < W {
		goto f
	}
	aZ = aY - W
	if aZ == 9223372036854775807 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aZ + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = W
i:
	N = 0
ab:
	m.G0 = f + 32
	if N != 0 {
		c = N
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if X < 0 {
		goto ac
	}
	q = X
ad:
	if 0 < q {
		goto ae
	}
	a1 = A
af:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if 0 < a2 {
		goto ag
	}
	r = a1
ah:
	x = base.B2i32(v != -1) & base.B2i32(0 < r)
	if x != 0 {
		goto ai
	}
	B = q
aj:
	if B != 0 {
		goto ak
	}
al:
	aI = Fn21659(m, l0, b+96, b+180)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if aI != 0 {
		k = aI
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cE == 0 {
		goto am
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = m.G0
	P = cN - 16
	m.G0 = P
	aN = Fn27732(m, cM, P+12, 25709156, 25709160, 1)
	a = m.M
	if aN == -1 {
		goto an
	}
	cO = *(*int32)(unsafe.Add(a, _consts[103]))
	Q = Fn27725(m, aN, cO, 67117060)
	a = m.M
	if Q == -1 {
		R = 0
		goto n
	}
	aO = Fn12040(m, Q)
	a = m.M
	if aO != 0 {
		R = aO
		goto n
	}
	cP = Fn12021(m, Q)
	a = m.M
	R = 0
n:
	d = R
ao:
	m.G0 = P + 16
	if d == 0 {
		goto ap
	}
	aP = Fn27698(m, d)
	a = m.M
	if aP != 0 {
		goto aq
	}
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn27978(m, cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn27978(m, cW)
	a = m.M
	Fn27978(m, d)
	a = m.M
	cX = Fn12021(m, cU)
	a = m.M
o:
	cY = Fn21695(m, l0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	k = cY
d:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+488)))
	c6 = c5 & 65503
	*(*uint16)(unsafe.Add(a, uint32(aW)+488)) = uint16(c6)
	c = k
	goto b
u:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = Fn12064(m, bT, b+240)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	v = bU
	goto v
w:
	A = -1
	goto l
h:
	if as != 0 {
		goto as
	}
	l = db
at:
	if 0 <= l {
		goto au
	}
av:
	b7 = m.G0
	aw = 16
	w = b7 - aw
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = U
	b8 = Fn27783(m, w+8, b+180)
	a = m.M
	m.G0 = w + aw
	if b8 != 0 {
		goto aw
	}
	L = 43
ax:
	if L != 0 {
		c = L
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b9
	dc = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = base.I64_rotl(dc, int64(32))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb + 1900
	cc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cd = *(*int32)(unsafe.Add(a, uint32(cc<<2)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	ax = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ax != 0 {
		goto ay
	}
	ay = 6
az:
	ce = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	az = b + 96
	cf = Fn21616(m, az, 80, 9350241, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = Fn21819(m, l0, 4, az, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aA != 0 {
		c = aA
		goto b
	}
	aB = Fn21819(m, l0, 4, 9350794, 2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aB != 0 {
		c = aB
		goto b
	}
	if 0 <= l {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	cm = cl & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(cm)
aB:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if cn&1 == 0 {
		A = l
		goto l
	}
	c = 0
	goto b
as:
	l = -1
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	at = b + 96
	b3 = Fn21616(m, at, 80, 9350008, b+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	au = Fn21819(m, l0, 4, at, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if au != 0 {
		c = au
		goto b
	}
	av = Fn21819(m, l0, 4, 23804160, 22)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if av != 0 {
		c = av
		goto b
	}
	goto av
aw:
	L = 0
	goto ax
ay:
	ay = ax - 1
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = l
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	ck = cj | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(ck)
	goto aB
f:
	N = 33
	goto ab
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = -1
	goto i
Z:
	dd = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = dd
	goto i
aa:
	V = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if V == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0 - V
	goto i
ac:
	if v != -1 {
		de = *(*int64)(unsafe.Add(a, uint32(b)+288))
		a0 = de + X
		*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = a0
		q = a0
		goto ad
	}
	Fn21447(m, l0, 9222055, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c = 26
	goto b
p:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn27978(m, c2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn27978(m, c3)
	a = m.M
	Fn27978(m, d)
	a = m.M
	c4 = Fn12021(m, c1)
	a = m.M
	k = aV
	goto d
aC:
	Fn21447(m, l0, 8608742, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c = 36
	goto b
ae:
	if A < q {
		goto aC
	}
	a1 = A - q
	goto af
ag:
	r = a2
	goto ah
ai:
	if 0 <= r {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	cx = cw & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(cx)
aE:
	df = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	B = df
	goto aj
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = r
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	cv = cu | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(cv)
	goto aE
ak:
	aE = 36
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cy != 0 {
		c = aE
		goto b
	}
	O = 0
	cz = base.B2i32(g < O)
	if g < O {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, _consts[52]))
	if cA <= g {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, _consts[53]))
	if aF == 0 {
		goto aF
	}
	aG = aF + g*20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 0 <= aH {
		p = aH
		goto g
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if cB != 1 {
		p = g
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 8
	C = -1
j:
	if C != B {
		c = aE
		goto b
	}
	goto al
g:
	cC = Fn12000(m, p)
	a = m.M
	if cC != 0 {
		goto aG
	}
	dg = Fn27710(m, p, B, O)
	a = m.M
	C = dg
	goto j
q:
	if cz == 0 {
		p = g
		goto g
	}
	C = -1
	goto j
aF:
	p = g
	goto g
aG:
	*(*int32)(unsafe.Add(a, _consts[45])) = 70
	C = -1
	goto j
am:
	s = r
aH:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aJ = cG - 1
	if base.B2i32(s < base.I64_extend_i32_u(aJ))&x != 0 {
		goto aI
	}
	aK = aJ
aJ:
	y = Fn12017(m, g, cF, aK)
	a = m.M
	if y <= 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(cH+y))) = uint8(cI)
	if x&base.B2i32(s == 0) != 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = Fn21819(m, l0, 1, cJ, y)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if aL != 0 {
		k = aL
		goto d
	}
	if x != 0 {
		goto aK
	}
	a3 = 0
aL:
	aM = Fn21708(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if aM == 0 {
		s = s - a3
		goto aH
	}
	k = aM
	goto d
aI:
	aK = base.I32_wrap_i64(s)
	goto aJ
aK:
	a3 = base.I64_extend_i32_u(y)
	goto aL
an:
	*(*int32)(unsafe.Add(a, _consts[45])) = 44
	d = 0
	goto ao
ap:
	k = 26
	goto d
aq:
	S = aP
aM:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if cQ != 46 {
		goto aN
	}
r:
	aU = Fn27698(m, d)
	a = m.M
	if aU != 0 {
		S = aU
		goto aM
	}
	goto ar
aN:
	aQ = S + 9
	cR = Fn27955(m, aQ)
	a = m.M
	aR = Fn21819(m, l0, 1, aQ, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if aR != 0 {
		aV = aR
		goto p
	}
	aS = 1
	aT = Fn21819(m, l0, aS, 9355080, aS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aT != 0 {
		aV = aT
		goto p
	}
	goto r
	goto r
}
func Fn23372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn26805(m, 0, 8998691, l2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn26792(m, e, 8998527, e, l2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn26792(m, e, l0, e, l2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn26792(m, e, 8555817, e, l2)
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
	Fn26767(m, e)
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
	b = Fn27021(m, i+12, j, l2)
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
	g = Fn26780(m, e, 0, l2)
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
	c = Fn27940(m, H, i+8, 10)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cK = Fn27955(m, H)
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
	z = Fn25405(m, v<<2)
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
	Fn25407(m, cn)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	F = 0
c:
	eA = Fn27022(m, b)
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
	Fn26767(m, g)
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
	cM = Fn27028(m, b, c+1, l2)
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
	cQ = Fn27028(m, b, r+1, l2)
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
	h = Fn26780(m, g, 0, l2)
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
	c2 = Fn27948(m, ac, 8450371)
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
	Fn26767(m, h)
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
	dc = Fn27948(m, ac, 8922278)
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
	dg = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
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
	ah = 23902142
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
	ad = 24325656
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
	a8 = Fn26820(m, de+20, df, i+4)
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
	Fn26767(m, h)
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
	Fn26767(m, g)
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
	f = Fn25405(m, 20)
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
	Fn25407(m, b0)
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
	d0 = Fn27704(m, A)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(A)))
	eE = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + b2
	co = 1000
	eF = base.I64_div_s(eE, co)
	aP = base.F64_convert_i64_s(eD*co + eF)
	B = Fn24702(m)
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
	ed = Fn23282(m, ay, D, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < ee {
		goto v
	}
	ef = Fn25721(m, ay, 719162, E+12)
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
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aB<<1+cd<<24>>23)+uint32(_consts[107]))))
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
	Fn25407(m, ex)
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
func Fn24204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, cj, b, aJ, ck, aK, s, cl, aL, N, cm, aM, t, O, aN, cn int32
	var P, aO, aP, aQ, Q, aR, u, co, aS, aT, v, k, cp, aU, cq, cr int32
	var aV, cs, aW, aX, ct, cu, aY, R, l, S, cv, T, U, cw, aZ, cx int32
	var g, V, cy, W, a0, w, cz, cA, cB, X, c, a1, cC, Y, Z, aa int32
	var cD, a2, n, x, a3, cE, ab, a4, cF, a5, f, a6, y, h, ac, cG int32
	var ad, a7, ae, a8, cH, cI, af, z, ag, a9, cJ, ah, ba, cK, bb, o int32
	var bc, bd, A, i, ai, cL, aj, be, ak, bf, B, C, bg, cM, bh, bi int32
	var bj, bk, bl, al, bm, bn, bo, bp, am, an, ao, j, D, cN, ap, E int32
	var aq, bq, cO, br, ar, as, bs, cP, bt, at, cQ, bu, cR, cS, p, F int32
	var au, bv, G, bw, cT, av, H, aw, bx, by, bz, q, cU, bA, cV, ax int32
	var ay, bB, bC, az, bD, aA, bE, bF, bG, bH, bI, r, bJ, bK, cW, aB int32
	var bL, cX, bM, bN, cY, bO, bP, cZ, aC, bQ, c0, bR, bS, c1, bT, bU int32
	var c2, aD, bV, c3, bW, bX, c4, bY, aE, bZ, c5, b0, b1, c6, c7, c8 int32
	var c9, aF, b2, da, b3, b4, db, dc, dd, de, df, dg, aG, dh, b5, b6 int32
	var di, b7, dj, I, dk, dl int32
	var d, b8, dm, J, e, b9, dn, K, ca, cb, cc, aH, aI, cd, ce, cf int64
	var cg, ch, ci, do int64
	var dp, dq float64
	_, _, _, _, _ = ct, cz, cR, df, dk
	L = 0
	cj = m.G0
	b = cj - 96
	m.G0 = b
	aJ = 58
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aK < L {
		goto r
	}
	s = aK >> 5
s:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aL&2 != 0 {
		goto t
	}
	N = cl
u:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = base.I32_extend16_s(aL)
	if aM < 0 {
		goto v
	}
	t = aM >> 5
w:
	if L < t {
		goto x
	}
	O = t
y:
	aN = 0
	cn = m.G0
	P = cn - 16
	m.G0 = P
	*(*uint16)(unsafe.Add(a, uint32(P)+14)) = uint16(aJ)
	aO = t - O
	if s < aO {
		goto z
	}
	aP = aO
A:
	aQ = 0
	if aQ <= s {
		goto B
	}
	Q = aQ
C:
	if Q <= 0 {
		v = aN
		goto h
	}
	aR = Q << 1
	u = N + O<<1
D:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aJ == co {
		goto E
	}
	aS = 2
	aT = aR - aS
	if aT != 0 {
		aR = aT
		u = u + aS
		goto D
	}
	v = aN
h:
	m.G0 = P + 16
	if v != 0 {
		goto F
	}
	k = -1
G:
	if k != -1 {
		goto H
	}
I:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(aG) < 32 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = base.I32_extend16_s(aG)
	if b5 < 0 {
		goto J
	}
	b6 = b5 >> 5
K:
	if b6 == 0 {
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aG&2 != 0 {
		goto L
	}
	b7 = di
M:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if dj != 39 {
		goto d
	}
	I = 0
	dk = Fn26644(m, l1, I, 1, I, I, I)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
d:
	m.G0 = b + 96
	return
r:
	s = ck
	goto s
t:
	N = l1 + 6
	goto u
v:
	t = cm
	goto w
x:
	O = L
	goto y
z:
	aP = s
	goto A
B:
	Q = aP
	goto C
E:
	v = u
	goto h
F:
	k = (v - N) >> 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24307284
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(cp)
	aU = b + 32
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if cq&1 != 0 {
		goto N
	}
O:
	aV = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aW < aV {
		goto P
	}
	aX = aW >> 5
Q:
	ct = Fn26684(m, b+32, aV, aX, l1, 0, k)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	aY = 1
	R = b + 40
	l = k + aY
	S = k<<(uint(aY)%32) + 2
R:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if T < 0 {
		goto S
	}
	U = T >> 5
T:
	if l < U {
		goto U
	}
V:
	w = 0
	cz = Fn26644(m, l1, w, l, w, w, w)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if X < 0 {
		goto W
	}
	c = X >> 5
X:
	if c == 0 {
		goto Y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X&2 != 0 {
		goto Z
	}
	Y = cC
aa:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y+c<<1-2))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if 9 < uint32((aa-48)&65535) {
		p = Z
		F = aa
		goto f
	}
	if Z&65535 == 120 {
		p = Z
		F = aa
		goto f
	}
	if c <= 0 {
		goto ab
	}
	a2 = b + 38
	n = 0
	x = 2
	d = 0
ac:
	a3 = 65535
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if ab < 0 {
		goto ad
	}
	a4 = ab >> 5
ae:
	if uint32(a4) <= uint32(n) {
		y = a3
		h = a3
		goto af
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab&2 != 0 {
		goto ag
	}
	a5 = cF
ah:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(a5+x-2))))
	a6 = f - 48
	if uint32(a6&65535) <= 9 {
		goto ai
	}
	switch f - 47 {
	case 0, 15:
		goto aj
	default:
		y = f
		h = f
	}
af:
	ac = 0
	if h < ac {
		ad = ac
		goto i
	}
	if uint32(h) <= 255 {
		goto ak
	}
	if 27 < uint32(h-8206) {
		ad = ac
		goto i
	}
	ad = base.B2i32(uint32(h-8232) < 4294967272)
i:
	a7 = ad
al:
	if y&65533 == 44 {
		ae = y
		J = d
		goto j
	}
	if a7 == 0 {
		goto b
	}
	ae = y
	J = d
j:
	a8 = n + 1
	if c != a8 {
		n = a8
		x = x + 2
		d = J
		goto ac
	}
	Fn24205(m, l0, J, l2)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	j = c
	D = ae
g:
	if D != 62 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if ap < 0 {
		goto am
	}
	E = ap >> 5
an:
	if E <= j {
		goto a
	}
	aq = E - j
	if uint32(aq) <= uint32(E) {
		goto ao
	}
	bq = 0
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap&2 != 0 {
		goto aq
	}
	br = cO
ar:
	ar = j<<1 + br
	as = bq
	bs = aq
as:
	if as == 0 {
		goto b
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cP != 62 {
		goto b
	}
	bt = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bt <= 0 {
		goto b
	}
	at = 1
	cQ = bt - at
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(cQ)
	bu = bs - at
	if bu != 0 {
		ar = ar + 2
		as = as - at
		bs = bu
		goto as
	}
a:
	df = Fn26647(m, b+32)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	goto I
N:
	cr = 2
	*(*uint16)(unsafe.Add(a, uint32(aU)+4)) = uint16(cr)
	goto O
P:
	aX = cs
	goto Q
c:
	return
S:
	U = cv
	goto T
U:
	if uint32(l) < uint32(U) {
		goto at
	}
	g = 65535
au:
	V = 0
	if g < V {
		W = V
		goto k
	}
	if uint32(g) <= 255 {
		goto av
	}
	if 27 < uint32(g-8206) {
		W = V
		goto k
	}
	W = base.B2i32(uint32(g-8232) < 4294967272)
k:
	a0 = W
aw:
	if a0 != 0 {
		l = l + 1
		S = S + 2
		goto R
	}
	goto V
at:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if T&2 != 0 {
		goto ax
	}
	aZ = cw
ay:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+S))))
	g = cx
	goto au
ax:
	aZ = l1 + 6
	goto ay
av:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))))
	a0 = int32(uint32(cy)>>2) & 1
	goto aw
f:
	au = b + 32
	bv = 0
	G = 2
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(au)+4)))
	if bw&1 != 0 {
		r = 255
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.I32_extend16_s(bw)
	if av < 0 {
		goto az
	}
	H = av >> 5
aA:
	if bv < H {
		goto aB
	}
	aw = H
aC:
	bx = H - aw
	if c < bx {
		goto aD
	}
	by = bx
aE:
	bz = 0
	if bz <= c {
		goto aF
	}
	q = bz
aG:
	cU = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bA = 23927172
	cV = base.B2i32(q < G)
	ax = base.B2i32(G < q) - cV
	if q < G {
		goto aH
	}
	ay = G
aI:
	if ay <= 0 {
		r = ax
		goto e
	}
	if av&2 != 0 {
		goto aJ
	}
	bB = cU
aK:
	bC = aw<<1 + bB
	if bC == bA {
		r = ax
		goto e
	}
	az = bC
	bD = ay + 1
	aA = bA
aL:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bE == bF {
		goto aM
	}
	r = int32(uint32(bE-bF)>>15) | 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23927172
	if base.I32_extend8_s(r) == 0 {
		goto aN
	}
	if c != 3 {
		goto a
	}
	bJ = F & 65535
	if bJ != 48 {
		goto l
	}
	if p&65535 != 120 {
		goto l
	}
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3
	cW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aB < bK {
		goto aO
	}
	bL = aB >> 5
aP:
	if 2 <= uint32(bL) {
		goto aQ
	}
	bO = 65535
aR:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(bO)
	goto a
W:
	c = cB
	goto X
Y:
	a1 = 65535
	p = a1
	F = a1
	goto f
Z:
	Y = b + 38
	goto aa
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	cR = Fn26647(m, b+32)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	goto d
ab:
	Fn24205(m, l0, 0, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	j = 0
	D = 32
	goto g
aj:
	Fn24205(m, l0, d, l2)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	if f != 47 {
		j = n
		D = f
		goto g
	}
	af = n + 1
	if af < c {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	bo = af
	bp = 47
aT:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	am = bo
	an = bp
	ao = 0
m:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(ao)
	j = am
	D = an
	goto g
ad:
	a4 = cE
	goto ae
ag:
	a5 = a2
	goto ah
ai:
	b8 = base.I64_extend_i32_u(a6)
	if 0 < d {
		goto aU
	}
	if d < -922337203685477580 {
		goto b
	}
aV:
	ae = f
	J = d*10 + b8
	goto j
aU:
	dm = base.I64_div_u_s(b8^9223372036854775806, int64(10))
	if uint64(d) <= uint64(dm) {
		goto aV
	}
	goto b
ak:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))))
	a7 = int32(uint32(cG)>>2) & 1
	goto al
aS:
	z = af
	ag = x
	e = 0
aW:
	a9 = 65535
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if ah < 0 {
		goto aX
	}
	ba = ah >> 5
aY:
	if uint32(z) < uint32(ba) {
		goto aZ
	}
	A = a9
	i = a9
a0:
	ai = 0
	if i < ai {
		aj = ai
		goto n
	}
	if uint32(i) <= 255 {
		goto a1
	}
	if 27 < uint32(i-8206) {
		aj = ai
		goto n
	}
	aj = base.B2i32(uint32(i-8232) < 4294967272)
n:
	be = aj
a2:
	if A&65533 == 44 {
		ak = A
		K = e
		goto o
	}
	if be == 0 {
		goto b
	}
	ak = A
	K = e
o:
	bf = z + 1
	if c != bf {
		z = bf
		ag = ag + 2
		e = K
		goto aW
	}
	B = c
	ca = K
	C = ak
a3:
	bg = base.I32_wrap_i64(ca)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	if bg == 0 {
		bo = B
		bp = C
		goto aT
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l0)))
	if cb <= 0 {
		am = B
		an = C
		ao = 0
		goto m
	}
	dp = Fn27843(m, base.F64_convert_i64_u(cb))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dq = Fn27843(m, base.F64_convert_i32_s(cM))
	a = m.M
	bh = base.I32_trunc_sat_f64_s(base.F64_div(dp, dq))
	bi = bh + 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = bi & 65535
	if bj == 0 {
		goto a4
	}
	cc = base.I64_extend_i32_u(bj)
	if bk&1 != 0 {
		goto a5
	}
	aH = 1
a6:
	bl = int32(uint32(bk) >> 1)
	if bl != 0 {
		goto a7
	}
	ch = aH
a8:
	ci = ch
a9:
	do = *(*int64)(unsafe.Add(a, uint32(l0)))
	if do < ci {
		goto ba
	}
	bn = bi
bb:
	am = B
	an = C
	ao = bn
	goto m
aX:
	ba = cJ
	goto aY
aZ:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ah&2 != 0 {
		goto bc
	}
	bb = cK
bd:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(bb+ag))))
	bc = o - 48
	if uint32(bc&65535) <= 9 {
		goto be
	}
	bd = 62
	if o == bd {
		B = z
		ca = e
		C = bd
		goto a3
	}
	A = o
	i = o
	goto a0
bc:
	bb = a2
	goto bd
be:
	b9 = base.I64_extend_i32_u(bc)
	if 0 < e {
		goto bf
	}
	if e < -922337203685477580 {
		goto b
	}
bg:
	ak = o
	K = e*10 + b9
	goto o
bf:
	dn = base.I64_div_u_s(b9^9223372036854775806, int64(10))
	if uint64(e) <= uint64(dn) {
		goto bg
	}
	goto b
a1:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))))
	be = int32(uint32(cL)>>2) & 1
	goto a2
a4:
	ci = 0
	goto a9
a5:
	aH = cc
	goto a6
a7:
	al = bl
	aI = cc
	cd = aH
bh:
	ce = aI * aI
	if al&1 != 0 {
		goto bi
	}
	cf = 1
bj:
	cg = cf * cd
	bm = int32(uint32(al)>>1) & 32767
	if bm != 0 {
		al = bm
		aI = ce
		cd = cg
		goto bh
	}
	ch = cg
	goto a8
bi:
	cf = ce
	goto bj
ba:
	bn = bh
	goto bb
am:
	E = cN
	goto an
ao:
	bq = aq
	goto ap
aq:
	br = b + 38
	goto ar
az:
	H = cT
	goto aA
aB:
	aw = bv
	goto aC
aD:
	by = c
	goto aE
aF:
	q = by
	goto aG
aH:
	ay = q
	goto aI
aJ:
	bB = b + 38
	goto aK
aM:
	bG = 2
	bH = 1
	bI = bD - bH
	if bH < bI {
		az = az + bG
		bD = bI
		aA = aA + bG
		goto aL
	}
	r = ax
	goto e
aN:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto a
l:
	if bJ != 120 {
		goto p
	}
	if p&65535 != 120 {
		goto p
	}
	bP = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -2
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aC < bP {
		goto bk
	}
	bQ = aC >> 5
bl:
	if 2 <= uint32(bQ) {
		goto bm
	}
	bT = 65535
bn:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(bT)
	goto a
aO:
	bL = cW
	goto aP
aQ:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bM = 2
	if aB&bM != 0 {
		goto bo
	}
	bN = cX + bM
bp:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	bO = cY
	goto aR
bo:
	bN = R
	goto bp
p:
	if F&65535 != 120 {
		goto q
	}
	if p&65535 != 48 {
		goto q
	}
	bU = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aD < bU {
		goto bq
	}
	bV = aD >> 5
br:
	if 2 <= uint32(bV) {
		goto bs
	}
	bY = 65535
bt:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(bY)
	goto a
bk:
	bQ = cZ
	goto bl
bm:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bR = 2
	if aC&bR != 0 {
		goto bu
	}
	bS = c0 + bR
bv:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	bT = c1
	goto bn
bu:
	bS = R
	goto bv
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23927178
	aE = b + 32
	bZ = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(aE)+4)))
	if b0 < bZ {
		goto bw
	}
	b1 = b0 >> 5
bx:
	c6 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	c7 = Fn26661(m, aE, bZ, b1, c6, 0, 3)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	if c7 == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23927186
	aF = b + 32
	b2 = 0
	da = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(aF)+4)))
	if b3 < b2 {
		goto bz
	}
	b4 = b3 >> 5
bA:
	db = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dc = Fn26661(m, aF, b2, b4, db, 0, 3)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dd
	if dc != 0 {
		goto a
	}
	de = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -5
	goto a
bq:
	bV = c2
	goto br
bs:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bW = 2
	if aD&bW != 0 {
		goto bB
	}
	bX = c3 + bW
bC:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = c4
	goto bt
bB:
	bX = R
	goto bC
bw:
	b1 = c5
	goto bx
by:
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -6
	goto a
bz:
	b4 = da
	goto bA
J:
	b6 = dh
	goto K
L:
	b7 = l1 + 6
	goto M
}
func Fn25751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn25407(m, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
m:
	Z = 0
	Fn25407(m, Z)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24037724
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	c4 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4 + l0<<3
	c5 = base.B2i32(l0 <= x)
	if c5 == x {
		goto N
	}
	aL = Z
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24037724
	Fn25407(m, aL)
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
	eA = Fn27837(m, float32(2.524355e-29))
	a = m.M
	J = eA
d:
	*(*float32)(unsafe.Add(a, uint32(aU))) = base.F32_div(float32(1), base.F32_add(J, float32(1)))
n:
	aW = 0
	Fn25407(m, aW)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	de = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de + l0<<2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24037724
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
	a1 = 24037724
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24037724
	Fn25407(m, a6)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24037724
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25407(m, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24037724
	dH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25407(m, dH)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24037724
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24037724
	Fn25407(m, bb)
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
	eb = Fn27837(m, float32(2.524355e-29))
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
	ee = Fn27837(m, float32(2.524355e-29))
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
	eh = Fn27837(m, float32(2.524355e-29))
	a = m.M
	D = eh
g:
	*(*float32)(unsafe.Add(a, uint32(aA))) = base.F32_div(float32(1), base.F32_add(D, float32(1)))
aq:
	X = 0
	Fn25407(m, X)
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
	eq = Fn27837(m, float32(2.524355e-29))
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
	eJ = *(*float64)(unsafe.Add(a, _consts[109]))
	eK = *(*float64)(unsafe.Add(a, _consts[110]))
	by = base.F64_mul(eK, base.F64_promote_f32(e))
	bz = *(*float64)(unsafe.Add(a, _consts[111]))
	bA = base.F64_add(by, bz)
	K = base.F64_sub(by, base.F64_sub(bA, bz))
	eL = *(*float64)(unsafe.Add(a, _consts[112]))
	eM = *(*float64)(unsafe.Add(a, _consts[113]))
	bZ = base.I64_reinterpret_f64(bA)
	fj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(bZ)&31<<3)+uint32(_consts[114])))
	bc = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eJ, K), eL), base.F64_mul(K, K)), base.F64_add(base.F64_mul(eM, K), float64(1))), base.F64_reinterpret_i64(bZ<<47+fj)))
	goto r
am:
	B = base.F32_add(e, e)
	goto e
an:
	ea = Fn27837(m, float32(1.5845633e+29))
	a = m.M
	B = ea
	goto e
t:
	C = be
	goto f
s:
	eN = *(*float64)(unsafe.Add(a, _consts[109]))
	eO = *(*float64)(unsafe.Add(a, _consts[110]))
	bB = base.F64_mul(eO, base.F64_promote_f32(f))
	bC = *(*float64)(unsafe.Add(a, _consts[111]))
	bD = base.F64_add(bB, bC)
	L = base.F64_sub(bB, base.F64_sub(bD, bC))
	eP = *(*float64)(unsafe.Add(a, _consts[112]))
	eQ = *(*float64)(unsafe.Add(a, _consts[113]))
	b0 = base.I64_reinterpret_f64(bD)
	fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b0)&31<<3)+uint32(_consts[114])))
	be = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eN, L), eP), base.F64_mul(L, L)), base.F64_add(base.F64_mul(eQ, L), float64(1))), base.F64_reinterpret_i64(b0<<47+fk)))
	goto t
ao:
	C = base.F32_add(f, f)
	goto f
ap:
	ed = Fn27837(m, float32(1.5845633e+29))
	a = m.M
	C = ed
	goto f
v:
	D = bf
	goto g
u:
	eR = *(*float64)(unsafe.Add(a, _consts[109]))
	eS = *(*float64)(unsafe.Add(a, _consts[110]))
	bE = base.F64_mul(eS, base.F64_promote_f32(g))
	bF = *(*float64)(unsafe.Add(a, _consts[111]))
	bG = base.F64_add(bE, bF)
	N = base.F64_sub(bE, base.F64_sub(bG, bF))
	eT = *(*float64)(unsafe.Add(a, _consts[112]))
	eU = *(*float64)(unsafe.Add(a, _consts[113]))
	b1 = base.I64_reinterpret_f64(bG)
	fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b1)&31<<3)+uint32(_consts[114])))
	bf = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eR, N), eT), base.F64_mul(N, N)), base.F64_add(base.F64_mul(eU, N), float64(1))), base.F64_reinterpret_i64(b1<<47+fl)))
	goto v
as:
	D = base.F32_add(g, g)
	goto g
at:
	eg = Fn27837(m, float32(1.5845633e+29))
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
	ek = Fn27837(m, float32(2.524355e-29))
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
	en = Fn27837(m, float32(2.524355e-29))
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
	eV = *(*float64)(unsafe.Add(a, _consts[109]))
	eW = *(*float64)(unsafe.Add(a, _consts[110]))
	bH = base.F64_mul(eW, base.F64_promote_f32(h))
	bI = *(*float64)(unsafe.Add(a, _consts[111]))
	bJ = base.F64_add(bH, bI)
	O = base.F64_sub(bH, base.F64_sub(bJ, bI))
	eX = *(*float64)(unsafe.Add(a, _consts[112]))
	eY = *(*float64)(unsafe.Add(a, _consts[113]))
	b2 = base.I64_reinterpret_f64(bJ)
	fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b2)&31<<3)+uint32(_consts[114])))
	bg = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eV, O), eX), base.F64_mul(O, O)), base.F64_add(base.F64_mul(eY, O), float64(1))), base.F64_reinterpret_i64(b2<<47+fm)))
	goto z
az:
	E = base.F32_add(h, h)
	goto i
aA:
	ej = Fn27837(m, float32(1.5845633e+29))
	a = m.M
	E = ej
	goto i
B:
	F = bi
	goto j
A:
	eZ = *(*float64)(unsafe.Add(a, _consts[109]))
	e0 = *(*float64)(unsafe.Add(a, _consts[110]))
	bK = base.F64_mul(e0, base.F64_promote_f32(i))
	bL = *(*float64)(unsafe.Add(a, _consts[111]))
	bM = base.F64_add(bK, bL)
	P = base.F64_sub(bK, base.F64_sub(bM, bL))
	e1 = *(*float64)(unsafe.Add(a, _consts[112]))
	e2 = *(*float64)(unsafe.Add(a, _consts[113]))
	b3 = base.I64_reinterpret_f64(bM)
	fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b3)&31<<3)+uint32(_consts[114])))
	bi = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(eZ, P), e1), base.F64_mul(P, P)), base.F64_add(base.F64_mul(e2, P), float64(1))), base.F64_reinterpret_i64(b3<<47+fn)))
	goto B
aB:
	F = base.F32_add(i, i)
	goto j
aC:
	em = Fn27837(m, float32(1.5845633e+29))
	a = m.M
	F = em
	goto j
x:
	G = bj
	goto h
w:
	e3 = *(*float64)(unsafe.Add(a, _consts[109]))
	e4 = *(*float64)(unsafe.Add(a, _consts[110]))
	bN = base.F64_mul(e4, base.F64_promote_f32(j))
	bO = *(*float64)(unsafe.Add(a, _consts[111]))
	bP = base.F64_add(bN, bO)
	Q = base.F64_sub(bN, base.F64_sub(bP, bO))
	e5 = *(*float64)(unsafe.Add(a, _consts[112]))
	e6 = *(*float64)(unsafe.Add(a, _consts[113]))
	b4 = base.I64_reinterpret_f64(bP)
	fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b4)&31<<3)+uint32(_consts[114])))
	bj = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(e3, Q), e5), base.F64_mul(Q, Q)), base.F64_add(base.F64_mul(e6, Q), float64(1))), base.F64_reinterpret_i64(b4<<47+fo)))
	goto x
aw:
	G = base.F32_add(j, j)
	goto h
ax:
	ep = Fn27837(m, float32(1.5845633e+29))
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
	bn = Fn27857(m, base.F32_mul(c, float32(-2)))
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
		er = Fn27857(m, base.F32_add(c, c))
		a = m.M
		o = base.F32_sub(float32(1), base.F32_div(bl, base.F32_add(er, bl)))
		goto b
	}
	o = base.F32_add(base.F32_div(float32(0), c), float32(1))
	goto b
aF:
	bm = Fn27857(m, base.F32_add(c, c))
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
	eu = Fn27837(m, float32(2.524355e-29))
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
	ex = Fn27837(m, float32(2.524355e-29))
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
	e7 = *(*float64)(unsafe.Add(a, _consts[109]))
	e8 = *(*float64)(unsafe.Add(a, _consts[110]))
	bQ = base.F64_mul(e8, base.F64_promote_f32(k))
	bR = *(*float64)(unsafe.Add(a, _consts[111]))
	bS = base.F64_add(bQ, bR)
	R = base.F64_sub(bQ, base.F64_sub(bS, bR))
	e9 = *(*float64)(unsafe.Add(a, _consts[112]))
	fa = *(*float64)(unsafe.Add(a, _consts[113]))
	b5 = base.I64_reinterpret_f64(bS)
	fp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b5)&31<<3)+uint32(_consts[114])))
	bp = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(e7, R), e9), base.F64_mul(R, R)), base.F64_add(base.F64_mul(fa, R), float64(1))), base.F64_reinterpret_i64(b5<<47+fp)))
	goto D
aJ:
	H = base.F32_add(k, k)
	goto k
aK:
	et = Fn27837(m, float32(1.5845633e+29))
	a = m.M
	H = et
	goto k
F:
	I = br
	goto l
E:
	fb = *(*float64)(unsafe.Add(a, _consts[109]))
	fc = *(*float64)(unsafe.Add(a, _consts[110]))
	bT = base.F64_mul(fc, base.F64_promote_f32(l))
	bU = *(*float64)(unsafe.Add(a, _consts[111]))
	bV = base.F64_add(bT, bU)
	S = base.F64_sub(bT, base.F64_sub(bV, bU))
	fd = *(*float64)(unsafe.Add(a, _consts[112]))
	fe = *(*float64)(unsafe.Add(a, _consts[113]))
	b6 = base.I64_reinterpret_f64(bV)
	fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b6)&31<<3)+uint32(_consts[114])))
	br = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(fb, S), fd), base.F64_mul(S, S)), base.F64_add(base.F64_mul(fe, S), float64(1))), base.F64_reinterpret_i64(b6<<47+fq)))
	goto F
aL:
	I = base.F32_add(l, l)
	goto l
aM:
	ew = Fn27837(m, float32(1.5845633e+29))
	a = m.M
	I = ew
	goto l
p:
	J = bs
	goto d
o:
	ff = *(*float64)(unsafe.Add(a, _consts[109]))
	fg = *(*float64)(unsafe.Add(a, _consts[110]))
	bW = base.F64_mul(fg, base.F64_promote_f32(n))
	bX = *(*float64)(unsafe.Add(a, _consts[111]))
	bY = base.F64_add(bW, bX)
	T = base.F64_sub(bW, base.F64_sub(bY, bX))
	fh = *(*float64)(unsafe.Add(a, _consts[112]))
	fi = *(*float64)(unsafe.Add(a, _consts[113]))
	b7 = base.I64_reinterpret_f64(bY)
	fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b7)&31<<3)+uint32(_consts[114])))
	bs = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(ff, T), fh), base.F64_mul(T, T)), base.F64_add(base.F64_mul(fi, T), float64(1))), base.F64_reinterpret_i64(b7<<47+fr)))
	goto p
R:
	J = base.F32_add(n, n)
	goto d
S:
	ez = Fn27837(m, float32(1.5845633e+29))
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
	bw = Fn27857(m, base.F32_mul(d, float32(-2)))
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
		eG = Fn27857(m, base.F32_add(d, d))
		a = m.M
		p = base.F32_sub(float32(1), base.F32_div(bu, base.F32_add(eG, bu)))
		goto c
	}
	p = base.F32_add(base.F32_div(float32(0), d), float32(1))
	goto c
aR:
	bv = Fn27857(m, base.F32_add(d, d))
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
func Fn26145(m *base.Module, l0 int32, l1 int32) {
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
	bN = Fn26288(m, bM, i+14, aL)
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
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(a1)+uint32(_consts[115]))))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[116])))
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[117]))))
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
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<(uint(bd)%32))+uint32(_consts[118]))))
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[119]))))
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[120]))))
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
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<(uint(ba)%32))+uint32(_consts[118]))))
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
func Fn26255(m *base.Module, l0 int32, l1 int32) {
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
	cm = int32(*(*int8)(unsafe.Add(a, uint32(ao)+uint32(_consts[121]))))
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
	co = int32(*(*int8)(unsafe.Add(a, uint32(aw)+uint32(_consts[121]))))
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
func Fn27304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[45])) = 5
b:
	Y = 0
g:
	m.G0 = b + 288
	return Y
y:
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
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
	cj = Fn27315(m, b+224, 8422325, b+176)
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
	cK = Fn27315(m, s, 8431220, b+80)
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
	at = Fn27315(m, l3, 8433155, b - -64)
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
	bR = Fn27315(m, ab, 8433155, b+48)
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
	bV = Fn27315(m, ac, 8433155, b+32)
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
	bZ = Fn27315(m, ad, 8433155, b+16)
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
	b1 = Fn27315(m, au, 8431220, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Y = l3
	goto g
d:
	*(*int32)(unsafe.Add(a, _consts[45])) = 35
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
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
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
	bl = Fn27315(m, E, 8433155, b+144)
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
	cu = Fn27315(m, bn, 8433155, b+128)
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
	cy = Fn27315(m, bq, 8433155, b+112)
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
	*(*int32)(unsafe.Add(a, _consts[45])) = 35
	goto b
f:
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = Fn27315(m, E, 8422325, b+160)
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
	cC = Fn27315(m, bs, 8433155, b+96)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn27955(m, E)
	a = m.M
	L = cE + E
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[45])) = 35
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
func Fn27323(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var bx, b, by, be, bz, bf, bA, bg, bh, l, bB, bi, n, o, k, p int32
	var q, r, bj, bk, bl, bm, s, t, u, bC, v, w, c, bD, x, y int32
	var bE, z, A, bF, B, C, D, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, E, F, G, bW, H, I, d, bX, J int32
	var K, bY, L, N, bZ, O, P, Q, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, R, S, T, cg, U, V, e, ch int32
	var W, X, ci, Y, Z, cj, aa, ab, ac, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, ad, ae, af, cA, ag, ah, f int32
	var cB, ai, aj, cC, ak, al, cD, am, an, ao, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ap, aq, ar, cU, as, at int32
	var g, cV, au, av, cW, aw, ax, cX, ay, az, aA, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, aB, aC, aD, de, aE int32
	var aF, h, df, aG, aH, dg, aI, aJ, dh, aK, aL, aM, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aN, aO, aP, dy int32
	var aQ, aR, i, dz, aS, aT, dA, aU, aV, dB, aW, aX, aY, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, aZ, a0, dS int32
	var a1, a2, j, dT, a3, a4, dU, a5, a6, dV, a7, a8, a9, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ba, ed int32
	var bb, ee, bc, ef, bd, eg, bn, eh, bo, ei, bp, ej, bq, br, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, bs, eE, eF, eG, bt, eH, eI, eJ, bu, eK, eL, eM, bv, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5 int32
	var bw, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT int64
	bx = m.G0
	b = bx - 288
	m.G0 = b
	by = *(*int32)(unsafe.Add(a, uint32(l4+44)))
	bw = 29
	be = by ^ base.I32_wrap_i64(int64(uint64(l3)>>(uint(bw)%64)))
	bz = *(*int32)(unsafe.Add(a, uint32(l4+36)))
	bf = bz ^ base.I32_wrap_i64(int64(uint64(l2)>>(uint(bw)%64)))
	bA = *(*int32)(unsafe.Add(a, uint32(l4+40)))
	bg = 3
	bh = bA ^ base.I32_wrap_i64(l3)<<(uint(bg)%32)
	l = l4 + 32
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = bB ^ base.I32_wrap_i64(l2)<<(uint(bg)%32)
	n = l4 + 16
	o = l4 + 48
	k = l4 - -64
	p = l4 + 80
	q = l4 + 96
	r = l4 + 112
	bj = l4 + 68
	bk = l4 + 72
	bl = l4 + 76
	bm = 7
	for {
		e6 = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = e6
		e7 = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e7
		e8 = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = e8
		e9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = e9
		fa = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = fb
		s = b + 256
		t = b + 240
		u = b + 224
		bC = *(*int32)(unsafe.Add(a, uint32(u)))
		v = *(*int32)(unsafe.Add(a, uint32(t)+12))
		w = 22
		c = 1020
		bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(w)%32))&c)+uint32(_consts[122])))
		x = *(*int32)(unsafe.Add(a, uint32(t)+8))
		y = 14
		bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(y)%32))&c)+uint32(_consts[123])))
		z = *(*int32)(unsafe.Add(a, uint32(t)+4))
		A = 6
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))&c)+uint32(_consts[124])))
		B = *(*int32)(unsafe.Add(a, uint32(t)))
		C = 255
		D = 2
		bG = *(*int32)(unsafe.Add(a, uint32(B&C<<(uint(D)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(s))) = bC ^ (bD ^ (bE ^ (bF ^ bG)))
		bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
		bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&c)+uint32(_consts[122])))
		bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(y)%32))&c)+uint32(_consts[123])))
		bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(A)%32))&c)+uint32(_consts[124])))
		bL = *(*int32)(unsafe.Add(a, uint32(z&C<<(uint(D)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = bH ^ (bI ^ (bJ ^ (bK ^ bL)))
		bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
		bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(w)%32))&c)+uint32(_consts[122])))
		bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(y)%32))&c)+uint32(_consts[123])))
		bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(A)%32))&c)+uint32(_consts[124])))
		bQ = *(*int32)(unsafe.Add(a, uint32(x&C<<(uint(D)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(s)+8)) = bM ^ (bN ^ (bO ^ (bP ^ bQ)))
		bR = *(*int32)(unsafe.Add(a, uint32(u)+12))
		bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(w)%32))&c)+uint32(_consts[122])))
		bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(y)%32))&c)+uint32(_consts[123])))
		bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(A)%32))&c)+uint32(_consts[124])))
		bV = *(*int32)(unsafe.Add(a, uint32(v&C<<(uint(D)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = bR ^ (bS ^ (bT ^ (bU ^ bV)))
		fc = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(r))) = fd
		fe = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = fh
		E = b + 256
		F = b + 208
		G = b + 192
		bW = *(*int32)(unsafe.Add(a, uint32(G)))
		H = *(*int32)(unsafe.Add(a, uint32(F)+12))
		I = 22
		d = 1020
		bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(I)%32))&d)+uint32(_consts[122])))
		J = *(*int32)(unsafe.Add(a, uint32(F)+8))
		K = 14
		bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(K)%32))&d)+uint32(_consts[123])))
		L = *(*int32)(unsafe.Add(a, uint32(F)+4))
		N = 6
		bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(N)%32))&d)+uint32(_consts[124])))
		O = *(*int32)(unsafe.Add(a, uint32(F)))
		P = 255
		Q = 2
		b0 = *(*int32)(unsafe.Add(a, uint32(O&P<<(uint(Q)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(E))) = bW ^ (bX ^ (bY ^ (bZ ^ b0)))
		b1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
		b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(I)%32))&d)+uint32(_consts[122])))
		b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&d)+uint32(_consts[123])))
		b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(N)%32))&d)+uint32(_consts[124])))
		b5 = *(*int32)(unsafe.Add(a, uint32(L&P<<(uint(Q)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = b1 ^ (b2 ^ (b3 ^ (b4 ^ b5)))
		b6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
		b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(I)%32))&d)+uint32(_consts[122])))
		b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&d)+uint32(_consts[123])))
		b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(N)%32))&d)+uint32(_consts[124])))
		ca = *(*int32)(unsafe.Add(a, uint32(J&P<<(uint(Q)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(E)+8)) = b6 ^ (b7 ^ (b8 ^ (b9 ^ ca)))
		cb = *(*int32)(unsafe.Add(a, uint32(G)+12))
		cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(I)%32))&d)+uint32(_consts[122])))
		cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&d)+uint32(_consts[123])))
		ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&d)+uint32(_consts[124])))
		cf = *(*int32)(unsafe.Add(a, uint32(H&P<<(uint(Q)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(E)+12)) = cb ^ (cc ^ (cd ^ (ce ^ cf)))
		fi = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(q))) = fj
		fk = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = fk
		fl = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = fl
		fm = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = fm
		fn = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = fn
		R = b + 256
		S = b + 176
		T = b + 160
		cg = *(*int32)(unsafe.Add(a, uint32(T)))
		U = *(*int32)(unsafe.Add(a, uint32(S)+12))
		V = 22
		e = 1020
		ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&e)+uint32(_consts[122])))
		W = *(*int32)(unsafe.Add(a, uint32(S)+8))
		X = 14
		ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(X)%32))&e)+uint32(_consts[123])))
		Y = *(*int32)(unsafe.Add(a, uint32(S)+4))
		Z = 6
		cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&e)+uint32(_consts[124])))
		aa = *(*int32)(unsafe.Add(a, uint32(S)))
		ab = 255
		ac = 2
		ck = *(*int32)(unsafe.Add(a, uint32(aa&ab<<(uint(ac)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(R))) = cg ^ (ch ^ (ci ^ (cj ^ ck)))
		cl = *(*int32)(unsafe.Add(a, uint32(T)+4))
		cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&e)+uint32(_consts[122])))
		cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(X)%32))&e)+uint32(_consts[123])))
		co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(Z)%32))&e)+uint32(_consts[124])))
		cp = *(*int32)(unsafe.Add(a, uint32(Y&ab<<(uint(ac)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = cl ^ (cm ^ (cn ^ (co ^ cp)))
		cq = *(*int32)(unsafe.Add(a, uint32(T)+8))
		cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&e)+uint32(_consts[122])))
		cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&e)+uint32(_consts[123])))
		ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(Z)%32))&e)+uint32(_consts[124])))
		cu = *(*int32)(unsafe.Add(a, uint32(W&ab<<(uint(ac)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(R)+8)) = cq ^ (cr ^ (cs ^ (ct ^ cu)))
		cv = *(*int32)(unsafe.Add(a, uint32(T)+12))
		cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&e)+uint32(_consts[122])))
		cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&e)+uint32(_consts[123])))
		cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&e)+uint32(_consts[124])))
		cz = *(*int32)(unsafe.Add(a, uint32(U&ab<<(uint(ac)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = cv ^ (cw ^ (cx ^ (cy ^ cz)))
		fo = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fo
		fp = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(p))) = fp
		fq = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = fq
		fr = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = fr
		fs = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = fs
		ft = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = ft
		ad = b + 256
		ae = b + 144
		af = b + 128
		cA = *(*int32)(unsafe.Add(a, uint32(af)))
		ag = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		ah = 22
		f = 1020
		cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ah)%32))&f)+uint32(_consts[122])))
		ai = *(*int32)(unsafe.Add(a, uint32(ae)+8))
		aj = 14
		cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(aj)%32))&f)+uint32(_consts[123])))
		ak = *(*int32)(unsafe.Add(a, uint32(ae)+4))
		al = 6
		cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&f)+uint32(_consts[124])))
		am = *(*int32)(unsafe.Add(a, uint32(ae)))
		an = 255
		ao = 2
		cE = *(*int32)(unsafe.Add(a, uint32(am&an<<(uint(ao)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(ad))) = cA ^ (cB ^ (cC ^ (cD ^ cE)))
		cF = *(*int32)(unsafe.Add(a, uint32(af)+4))
		cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ah)%32))&f)+uint32(_consts[122])))
		cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(aj)%32))&f)+uint32(_consts[123])))
		cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(al)%32))&f)+uint32(_consts[124])))
		cJ = *(*int32)(unsafe.Add(a, uint32(ak&an<<(uint(ao)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cF ^ (cG ^ (cH ^ (cI ^ cJ)))
		cK = *(*int32)(unsafe.Add(a, uint32(af)+8))
		cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ah)%32))&f)+uint32(_consts[122])))
		cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(aj)%32))&f)+uint32(_consts[123])))
		cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(al)%32))&f)+uint32(_consts[124])))
		cO = *(*int32)(unsafe.Add(a, uint32(ai&an<<(uint(ao)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cK ^ (cL ^ (cM ^ (cN ^ cO)))
		cP = *(*int32)(unsafe.Add(a, uint32(af)+12))
		cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ah)%32))&f)+uint32(_consts[122])))
		cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(aj)%32))&f)+uint32(_consts[123])))
		cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&f)+uint32(_consts[124])))
		cT = *(*int32)(unsafe.Add(a, uint32(ag&an<<(uint(ao)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cP ^ (cQ ^ (cR ^ (cS ^ cT)))
		fu = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = fu
		fv = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(k))) = fv
		fw = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = fx
		fy = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = fy
		fz = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = fz
		ap = b + 256
		aq = b + 112
		ar = b + 96
		cU = *(*int32)(unsafe.Add(a, uint32(ar)))
		as = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		at = 22
		g = 1020
		cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(at)%32))&g)+uint32(_consts[122])))
		au = *(*int32)(unsafe.Add(a, uint32(aq)+8))
		av = 14
		cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(av)%32))&g)+uint32(_consts[123])))
		aw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
		ax = 6
		cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&g)+uint32(_consts[124])))
		ay = *(*int32)(unsafe.Add(a, uint32(aq)))
		az = 255
		aA = 2
		cY = *(*int32)(unsafe.Add(a, uint32(ay&az<<(uint(aA)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(ap))) = cU ^ (cV ^ (cW ^ (cX ^ cY)))
		cZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
		c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(at)%32))&g)+uint32(_consts[122])))
		c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(av)%32))&g)+uint32(_consts[123])))
		c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ax)%32))&g)+uint32(_consts[124])))
		c3 = *(*int32)(unsafe.Add(a, uint32(aw&az<<(uint(aA)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cZ ^ (c0 ^ (c1 ^ (c2 ^ c3)))
		c4 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
		c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(at)%32))&g)+uint32(_consts[122])))
		c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&g)+uint32(_consts[123])))
		c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ax)%32))&g)+uint32(_consts[124])))
		c8 = *(*int32)(unsafe.Add(a, uint32(au&az<<(uint(aA)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(ap)+8)) = c4 ^ (c5 ^ (c6 ^ (c7 ^ c8)))
		c9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&g)+uint32(_consts[122])))
		db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&g)+uint32(_consts[123])))
		dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ax)%32))&g)+uint32(_consts[124])))
		dd = *(*int32)(unsafe.Add(a, uint32(as&az<<(uint(aA)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(ap)+12)) = c9 ^ (da ^ (db ^ (dc ^ dd)))
		fA = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(o))) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = fE
		fF = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
		aB = b + 256
		aC = b + 80
		aD = b - -64
		de = *(*int32)(unsafe.Add(a, uint32(aD)))
		aE = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		aF = 22
		h = 1020
		df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[122])))
		aG = *(*int32)(unsafe.Add(a, uint32(aC)+8))
		aH = 14
		dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[123])))
		aI = *(*int32)(unsafe.Add(a, uint32(aC)+4))
		aJ = 6
		dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[124])))
		aK = *(*int32)(unsafe.Add(a, uint32(aC)))
		aL = 255
		aM = 2
		di = *(*int32)(unsafe.Add(a, uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aB))) = de ^ (df ^ (dg ^ (dh ^ di)))
		dj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
		dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aF)%32))&h)+uint32(_consts[122])))
		dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[123])))
		dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&h)+uint32(_consts[124])))
		dn = *(*int32)(unsafe.Add(a, uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dj ^ (dk ^ (dl ^ (dm ^ dn)))
		do = *(*int32)(unsafe.Add(a, uint32(aD)+8))
		dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[122])))
		dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&h)+uint32(_consts[123])))
		dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aJ)%32))&h)+uint32(_consts[124])))
		ds = *(*int32)(unsafe.Add(a, uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aB)+8)) = do ^ (dp ^ (dq ^ (dr ^ ds)))
		dt = *(*int32)(unsafe.Add(a, uint32(aD)+12))
		du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[122])))
		dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[123])))
		dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[124])))
		dx = *(*int32)(unsafe.Add(a, uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dt ^ (du ^ (dv ^ (dw ^ dx)))
		fG = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = fG
		fH = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l))) = fH
		fI = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = fI
		fJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = fJ
		fK = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fK
		fL = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = fL
		aN = b + 256
		aO = b + 48
		aP = b + 32
		dy = *(*int32)(unsafe.Add(a, uint32(aP)))
		aQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
		aR = 22
		i = 1020
		dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aR)%32))&i)+uint32(_consts[122])))
		aS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
		aT = 14
		dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aT)%32))&i)+uint32(_consts[123])))
		aU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
		aV = 6
		dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aV)%32))&i)+uint32(_consts[124])))
		aW = *(*int32)(unsafe.Add(a, uint32(aO)))
		aX = 255
		aY = 2
		dC = *(*int32)(unsafe.Add(a, uint32(aW&aX<<(uint(aY)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aN))) = dy ^ (dz ^ (dA ^ (dB ^ dC)))
		dD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
		dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aR)%32))&i)+uint32(_consts[122])))
		dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aT)%32))&i)+uint32(_consts[123])))
		dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aV)%32))&i)+uint32(_consts[124])))
		dH = *(*int32)(unsafe.Add(a, uint32(aU&aX<<(uint(aY)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dD ^ (dE ^ (dF ^ (dG ^ dH)))
		dI = *(*int32)(unsafe.Add(a, uint32(aP)+8))
		dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aR)%32))&i)+uint32(_consts[122])))
		dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aT)%32))&i)+uint32(_consts[123])))
		dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aV)%32))&i)+uint32(_consts[124])))
		dM = *(*int32)(unsafe.Add(a, uint32(aS&aX<<(uint(aY)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dI ^ (dJ ^ (dK ^ (dL ^ dM)))
		dN = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aR)%32))&i)+uint32(_consts[122])))
		dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aT)%32))&i)+uint32(_consts[123])))
		dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aV)%32))&i)+uint32(_consts[124])))
		dR = *(*int32)(unsafe.Add(a, uint32(aQ&aX<<(uint(aY)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dN ^ (dO ^ (dP ^ (dQ ^ dR)))
		fM = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(n))) = fN
		fO = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fO
		fP = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = fP
		fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b))) = fQ
		fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = fR
		aZ = b + 256
		a0 = b + 16
		dS = *(*int32)(unsafe.Add(a, uint32(b)))
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
		a2 = 22
		j = 1020
		dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&j)+uint32(_consts[122])))
		a3 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
		a4 = 14
		dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a4)%32))&j)+uint32(_consts[123])))
		a5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
		a6 = 6
		dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a6)%32))&j)+uint32(_consts[124])))
		a7 = *(*int32)(unsafe.Add(a, uint32(a0)))
		a8 = 255
		a9 = 2
		dW = *(*int32)(unsafe.Add(a, uint32(a7&a8<<(uint(a9)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aZ))) = dS ^ (dT ^ (dU ^ (dV ^ dW)))
		dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a2)%32))&j)+uint32(_consts[122])))
		dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a4)%32))&j)+uint32(_consts[123])))
		d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a6)%32))&j)+uint32(_consts[124])))
		d1 = *(*int32)(unsafe.Add(a, uint32(a5&a8<<(uint(a9)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dX ^ (dY ^ (dZ ^ (d0 ^ d1)))
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a2)%32))&j)+uint32(_consts[122])))
		d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a4)%32))&j)+uint32(_consts[123])))
		d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a6)%32))&j)+uint32(_consts[124])))
		d6 = *(*int32)(unsafe.Add(a, uint32(a3&a8<<(uint(a9)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = d2 ^ (d3 ^ (d4 ^ (d5 ^ d6)))
		d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&j)+uint32(_consts[122])))
		d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a4)%32))&j)+uint32(_consts[123])))
		ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a6)%32))&j)+uint32(_consts[124])))
		eb = *(*int32)(unsafe.Add(a, uint32(a1&a8<<(uint(a9)%32))+uint32(_consts[125])))
		*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = d7 ^ (d8 ^ (d9 ^ (ea ^ eb)))
		fS = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l4))) = fT
		ec = *(*int32)(unsafe.Add(a, uint32(l4)+12))
		ba = ec ^ be
		*(*int32)(unsafe.Add(a, uint32(l4)+12)) = ba
		ed = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		bb = ed ^ bh
		*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bb
		ee = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		bc = ee ^ bf
		*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bc
		ef = *(*int32)(unsafe.Add(a, uint32(l4)))
		bd = ef ^ bi
		*(*int32)(unsafe.Add(a, uint32(l4))) = bd
		eg = *(*int32)(unsafe.Add(a, uint32(k)))
		bn = eg ^ bi
		*(*int32)(unsafe.Add(a, uint32(k))) = bn
		eh = *(*int32)(unsafe.Add(a, uint32(bj)))
		bo = eh ^ bf
		*(*int32)(unsafe.Add(a, uint32(bj))) = bo
		ei = *(*int32)(unsafe.Add(a, uint32(bk)))
		bp = ei ^ bh
		*(*int32)(unsafe.Add(a, uint32(bk))) = bp
		ej = *(*int32)(unsafe.Add(a, uint32(bl)))
		bq = ej ^ be
		*(*int32)(unsafe.Add(a, uint32(bl))) = bq
		br = bm - 1
		if br != 0 {
			bm = br
			continue
		}
		break
		break
	}
	switch l1 - 16 {
	case 0:
		ek = *(*int32)(unsafe.Add(a, uint32(l4+16)))
		el = *(*int32)(unsafe.Add(a, uint32(l4+48)))
		em = *(*int32)(unsafe.Add(a, uint32(l4+32)))
		en = *(*int32)(unsafe.Add(a, uint32(l4+96)))
		eo = *(*int32)(unsafe.Add(a, uint32(l4+80)))
		ep = *(*int32)(unsafe.Add(a, uint32(l4+20)))
		eq = *(*int32)(unsafe.Add(a, uint32(l4+52)))
		er = *(*int32)(unsafe.Add(a, uint32(l4+36)))
		es = *(*int32)(unsafe.Add(a, uint32(l4+100)))
		et = *(*int32)(unsafe.Add(a, uint32(l4+84)))
		eu = *(*int32)(unsafe.Add(a, uint32(l4+24)))
		ev = *(*int32)(unsafe.Add(a, uint32(l4+56)))
		ew = *(*int32)(unsafe.Add(a, uint32(l4+40)))
		ex = *(*int32)(unsafe.Add(a, uint32(l4+104)))
		ey = *(*int32)(unsafe.Add(a, uint32(l4+88)))
		ez = *(*int32)(unsafe.Add(a, uint32(l4+28)))
		eA = *(*int32)(unsafe.Add(a, uint32(l4+60)))
		eB = *(*int32)(unsafe.Add(a, uint32(l4+44)))
		eC = *(*int32)(unsafe.Add(a, uint32(l4+92)))
		eD = *(*int32)(unsafe.Add(a, uint32(l4+108)))
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = ez ^ (eA ^ (eB ^ (eC ^ eD))) ^ bq ^ ba
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = eu ^ (ev ^ (ew ^ (ex ^ ey))) ^ bp ^ bb
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = ep ^ (eq ^ (er ^ (es ^ et))) ^ bo ^ bc
		*(*int32)(unsafe.Add(a, uint32(l0))) = ek ^ (el ^ (em ^ (en ^ eo))) ^ bn ^ bd
	default:
		if l1 == 0 {
		} else {
			base.MemoryFill(m, l0, int32(0), l1)
		}
	case 16:
		bs = 16
		eE = *(*int32)(unsafe.Add(a, uint32(l4+bs)))
		eF = *(*int32)(unsafe.Add(a, uint32(l4+48)))
		eG = *(*int32)(unsafe.Add(a, uint32(l4+32)))
		bt = 20
		eH = *(*int32)(unsafe.Add(a, uint32(l4+bt)))
		eI = *(*int32)(unsafe.Add(a, uint32(l4+52)))
		eJ = *(*int32)(unsafe.Add(a, uint32(l4+36)))
		bu = 24
		eK = *(*int32)(unsafe.Add(a, uint32(l4+bu)))
		eL = *(*int32)(unsafe.Add(a, uint32(l4+56)))
		eM = *(*int32)(unsafe.Add(a, uint32(l4+40)))
		bv = 28
		eN = *(*int32)(unsafe.Add(a, uint32(l4+bv)))
		eO = *(*int32)(unsafe.Add(a, uint32(l4+60)))
		eP = *(*int32)(unsafe.Add(a, uint32(l4+44)))
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = eN ^ (eO ^ eP) ^ ba
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = eK ^ (eL ^ eM) ^ bb
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = eH ^ (eI ^ eJ) ^ bc
		*(*int32)(unsafe.Add(a, uint32(l0))) = eE ^ (eF ^ eG) ^ bd
		eQ = *(*int32)(unsafe.Add(a, uint32(l4+80)))
		eR = *(*int32)(unsafe.Add(a, uint32(l4 - -64)))
		eS = *(*int32)(unsafe.Add(a, uint32(l4+112)))
		eT = *(*int32)(unsafe.Add(a, uint32(l4+96)))
		eU = *(*int32)(unsafe.Add(a, uint32(l4+84)))
		eV = *(*int32)(unsafe.Add(a, uint32(l4+68)))
		eW = *(*int32)(unsafe.Add(a, uint32(l4+116)))
		eX = *(*int32)(unsafe.Add(a, uint32(l4+100)))
		eY = *(*int32)(unsafe.Add(a, uint32(l4+88)))
		eZ = *(*int32)(unsafe.Add(a, uint32(l4+72)))
		e0 = *(*int32)(unsafe.Add(a, uint32(l4+120)))
		e1 = *(*int32)(unsafe.Add(a, uint32(l4+104)))
		e2 = *(*int32)(unsafe.Add(a, uint32(l4+92)))
		e3 = *(*int32)(unsafe.Add(a, uint32(l4+76)))
		e4 = *(*int32)(unsafe.Add(a, uint32(l4+124)))
		e5 = *(*int32)(unsafe.Add(a, uint32(l4+108)))
		*(*int32)(unsafe.Add(a, uint32(l0+bv))) = e2 ^ (e3 ^ (e4 ^ e5))
		*(*int32)(unsafe.Add(a, uint32(l0+bu))) = eY ^ (eZ ^ (e0 ^ e1))
		*(*int32)(unsafe.Add(a, uint32(l0+bt))) = eU ^ (eV ^ (eW ^ eX))
		*(*int32)(unsafe.Add(a, uint32(l0+bs))) = eQ ^ (eR ^ (eS ^ eT))
	}
	m.G0 = b + 288
	return
}
func Fn27767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b6, g, an, P, ao, b7, ap, u, k, aq, b8, Q, ar, as, at int32
	var v, b9, au, av, R, aw, ca, ax, w, l, ay, cb, S, az, aA, aB int32
	var x, cc, aC, aD, T, aE, cd, aF, y, n, aG, ce, U, aH, aI, aJ int32
	var z, cf, aK, aL, V, aM, cg, aN, A, o, aO, ch, W, aP, aQ, aR int32
	var ci, aS, cj, aT, f, h, X, i, aU, aV, aW, aX, Y, aY, aZ, a0 int32
	var Z, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var B, C, aa, D, ab, bg, bh, ck, ac, bi, bj, p, E, F, ad, bk int32
	var ae, bl, bm, bn, bo, bp, j, G, bq, c, cl, br, cm, bs, cn, bt int32
	var co, bu, cp, bv, cq, bw, cr, bx, cs, ct, by, bz, bA, e, bB, af int32
	var bC, cu, bD, H, q, bE, cv, ag, bF, bG, bH, I, cw, bI, bJ, ah int32
	var bK, cx, bL, J, r, bM, cy, ai, bN, bO, bP, K, cz, bQ, bR, aj int32
	var bS, cA, bT, L, s, bU, cB, ak, bV, bW, bX, N, cC, bY, bZ, al int32
	var b0, cD, b1, O, t, b2, cE, am, b3, b4, b5, cF, b int32
	_, _, _, _, _, _, _, _ = b8, cb, ce, ch, cv, cy, cB, cE
	d = 0
	b6 = m.G0
	g = b6 - 16
	switch l0 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 5
	return -1
a:
	return b
i:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aS == 58 {
		goto j
	}
	aT = l1
k:
	f = 0
	h = aT
	X = aS
	i = -1
l:
	aU = 0
	if base.B2i32(X&255 == 58)&base.B2i32(i < aU) == aU {
		goto m
	}
	Z = 1
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<(uint(Z)%32)))) = uint16(a1)
	a2 = h + Z
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if a3 == a1 {
		goto n
	}
	if f != 7 {
		by = a3
		bz = a2
		bA = f
		goto d
	}
o:
	return 0
h:
	an = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	P = an - 48
	if 9 < uint32(P) {
		b = d
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32(ao-48) {
		goto p
	}
	if an == 48 {
		b = d
		goto a
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	ap = 48
	u = b7 - ap
	k = 10
	aq = P*k + ao - ap
	b8 = base.B2i32(uint32(u) < uint32(k))
	if uint32(u) < uint32(k) {
		goto q
	}
	Q = aq
r:
	if 255 < uint32(Q) {
		b = d
		goto a
	}
	if uint32(u) < uint32(k) {
		goto s
	}
	ar = 2
t:
	as = Q
	at = ar
u:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(as)
	v = l1 + at
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b9 != 46 {
		b = d
		goto a
	}
	au = v + 1
	av = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	R = av - 48
	if 9 < uint32(R) {
		b = d
		goto a
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	if 9 < uint32(aw-48) {
		goto v
	}
	if av == 48 {
		b = d
		goto a
	}
	ca = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	ax = 48
	w = ca - ax
	l = 10
	ay = R*l + aw - ax
	cb = base.B2i32(uint32(w) < uint32(l))
	if uint32(w) < uint32(l) {
		goto w
	}
	S = ay
x:
	if 255 < uint32(S) {
		b = d
		goto a
	}
	if uint32(w) < uint32(l) {
		goto y
	}
	az = 2
z:
	aA = S
	aB = az
A:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(aA)
	x = aB + au
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cc != 46 {
		b = d
		goto a
	}
	aC = x + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	T = aD - 48
	if 9 < uint32(T) {
		b = d
		goto a
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if 9 < uint32(aE-48) {
		goto B
	}
	if aD == 48 {
		b = d
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	aF = 48
	y = cd - aF
	n = 10
	aG = T*n + aE - aF
	ce = base.B2i32(uint32(y) < uint32(n))
	if uint32(y) < uint32(n) {
		goto C
	}
	U = aG
D:
	if 255 < uint32(U) {
		b = d
		goto a
	}
	if uint32(y) < uint32(n) {
		goto E
	}
	aH = 2
F:
	aI = U
	aJ = aH
G:
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aI)
	z = aJ + aC
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cf != 46 {
		b = d
		goto a
	}
	aK = z + 1
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	V = aL - 48
	if 9 < uint32(V) {
		b = d
		goto a
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if uint32(aM-48) <= 9 {
		goto H
	}
	aQ = V
	aR = 1
I:
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(aQ)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aR))))
	return base.B2i32(ci == 0)
p:
	as = P
	at = 1
	goto u
q:
	Q = u + aq*k
	goto r
s:
	ar = 3
	goto t
v:
	aA = R
	aB = 1
	goto A
w:
	S = w + ay*l
	goto x
y:
	az = 3
	goto z
B:
	aI = T
	aJ = 1
	goto G
C:
	U = y + aG*n
	goto D
E:
	aH = 3
	goto F
H:
	if aL == 48 {
		b = d
		goto a
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	aN = 48
	A = cg - aN
	o = 10
	aO = V*o + aM - aN
	ch = base.B2i32(uint32(A) < uint32(o))
	if uint32(A) < uint32(o) {
		goto J
	}
	W = aO
K:
	if 255 < uint32(W) {
		b = d
		goto a
	}
	if uint32(A) < uint32(o) {
		goto L
	}
	aP = 2
M:
	aQ = W
	aR = aP
	goto I
J:
	W = A + aO*o
	goto K
L:
	aP = 3
	goto M
j:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if cj == 58 {
		aT = l1 + 1
		goto k
	}
	return 0
N:
	e = 0
	bB = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	af = bB - 48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32(bC-48) {
		goto O
	}
	if bB == 48 {
		b = e
		goto a
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bD = 48
	H = cu - bD
	q = 10
	bE = af*q + bC - bD
	cv = base.B2i32(uint32(H) < uint32(q))
	if uint32(H) < uint32(q) {
		goto P
	}
	ag = bE
Q:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(H) < uint32(q) {
		goto R
	}
	bF = 2
S:
	bG = ag
	bH = bF
T:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(bG)
	I = j + bH
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cw != 46 {
		b = e
		goto a
	}
	bI = I + 1
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	ah = bJ - 48
	if 9 < uint32(ah) {
		b = e
		goto a
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if 9 < uint32(bK-48) {
		goto U
	}
	if bJ == 48 {
		b = e
		goto a
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	bL = 48
	J = cx - bL
	r = 10
	bM = ah*r + bK - bL
	cy = base.B2i32(uint32(J) < uint32(r))
	if uint32(J) < uint32(r) {
		goto V
	}
	ai = bM
W:
	if 255 < uint32(ai) {
		b = e
		goto a
	}
	if uint32(J) < uint32(r) {
		goto X
	}
	bN = 2
Y:
	bO = ai
	bP = bN
Z:
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(bO)
	K = bP + bI
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cz != 46 {
		b = e
		goto a
	}
	bQ = K + 1
	bR = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	aj = bR - 48
	if 9 < uint32(aj) {
		b = e
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if 9 < uint32(bS-48) {
		goto aa
	}
	if bR == 48 {
		b = e
		goto a
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	bT = 48
	L = cA - bT
	s = 10
	bU = aj*s + bS - bT
	cB = base.B2i32(uint32(L) < uint32(s))
	if uint32(L) < uint32(s) {
		goto ab
	}
	ak = bU
ac:
	if 255 < uint32(ak) {
		b = e
		goto a
	}
	if uint32(L) < uint32(s) {
		goto ad
	}
	bV = 2
ae:
	bW = ak
	bX = bV
af:
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(bW)
	N = bX + bQ
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cC != 46 {
		b = e
		goto a
	}
	bY = N + 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	al = bZ - 48
	if 9 < uint32(al) {
		b = e
		goto a
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if uint32(b0-48) <= 9 {
		goto ag
	}
	b4 = al
	b5 = 1
ah:
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(b4)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bY+b5))))
	b = base.B2i32(cF == 0)
	goto a
d:
	f = f + 1
	h = bz
	X = by
	i = bA
	goto l
ai:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	by = ct
	bz = aa + 1
	bA = i
	goto d
b:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	cl = bq<<(uint(c)%32) | int32(uint32(bq)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(cl)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	cm = br<<(uint(c)%32) | int32(uint32(br)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(cm)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cn = bs<<(uint(c)%32) | int32(uint32(bs)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cn)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	co = bt<<(uint(c)%32) | int32(uint32(bt)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(co)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	cp = bu<<(uint(c)%32) | int32(uint32(bu)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(cp)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	cq = bv<<(uint(c)%32) | int32(uint32(bv)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(cq)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	cr = bw<<(uint(c)%32) | int32(uint32(bw)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(cr)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	cs = bx<<(uint(c)%32) | int32(uint32(bx)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(cs)
	if G == 0 {
		goto N
	}
	return 1
e:
	bk = 1
	ae = g + ad<<(uint(bk)%32)
	bl = (p-ad)<<(uint(bk)%32) + 2
	if bl != 0 {
		goto aj
	}
ak:
	if 6 < p {
		j = E
		G = F
		goto b
	}
	bm = 1
	bn = 7 - p
	if bn <= bm {
		goto al
	}
	bo = bn
am:
	bp = bo << 1
	if bp == 0 {
		j = E
		G = F
		goto b
	}
	base.MemoryFill(m, ae, int32(0), bp)
	j = E
	G = F
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<1))) = uint16(B)
	aa = h + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if D == 0 {
		goto an
	}
	ab = 0
	if f == 7 {
		b = ab
		goto a
	}
	if D == 58 {
		goto ai
	}
	if D != 46 {
		b = ab
		goto a
	}
	if base.B2i32(i < 0)&base.B2i32(uint32(f) <= 5) != 0 {
		b = ab
		goto a
	}
	bg = 1
	bh = f + bg
	ck = 0
	*(*uint16)(unsafe.Add(a, uint32(g|bh&7<<(uint(bg)%32)))) = uint16(ck)
	ac = bh
f:
	bi = 0
	bj = base.B2i32(D == bi)
	if i < bi {
		j = h
		G = bj
		goto b
	}
	p = ac
	E = h
	F = bj
	ad = i
	goto e
g:
	a5 = 4
	a6 = a4 + Y<<(uint(a5)%32)
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	a8 = a7 - 48
	if 10 <= uint32(a8) {
		goto ao
	}
	ba = a8
ap:
	bb = a6<<(uint(a5)%32) + ba
	bc = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	bd = bc - 48
	if 10 <= uint32(bd) {
		goto aq
	}
	bf = bd
ar:
	B = bb<<4 + bf
	C = 4
	goto c
as:
	a4 = a0 - 87
	goto g
m:
	aV = base.I32_extend8_s(X)
	aW = aV - 48
	if 10 <= uint32(aW) {
		goto at
	}
	Y = aW
au:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	aZ = aY - 48
	if uint32(aZ) < 10 {
		a4 = aZ
		goto g
	}
	a0 = aY | 32
	if uint32(a0-97) <= 5 {
		goto as
	}
	B = Y
	C = 1
	goto c
at:
	aX = aV | 32
	if 5 < uint32(aX-97) {
		goto o
	}
	Y = aX - 87
	goto au
n:
	p = f
	E = a2
	F = Z
	ad = f
	goto e
av:
	B = bb
	C = 3
	goto c
aw:
	B = a6
	C = 2
	goto c
ao:
	a9 = a7 | 32
	if 5 < uint32(a9-97) {
		goto aw
	}
	ba = a9 - 87
	goto ap
aq:
	be = bc | 32
	if 5 < uint32(be-97) {
		goto av
	}
	bf = be - 87
	goto ar
an:
	if 0 <= i {
		ac = f
		goto f
	}
	if f == 7 {
		ac = f
		goto f
	}
	return 0
aj:
	base.MemoryCopy(m, ae-p<<1+14, ae, bl)
	goto ak
al:
	bo = bm
	goto am
O:
	bG = af
	bH = 1
	goto T
P:
	ag = H + bE*q
	goto Q
R:
	bF = 3
	goto S
U:
	bO = ah
	bP = 1
	goto Z
V:
	ai = J + bM*r
	goto W
X:
	bN = 3
	goto Y
aa:
	bW = aj
	bX = 1
	goto af
ab:
	ak = L + bU*s
	goto ac
ad:
	bV = 3
	goto ae
ag:
	if bZ == 48 {
		b = e
		goto a
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	b1 = 48
	O = cD - b1
	t = 10
	b2 = al*t + b0 - b1
	cE = base.B2i32(uint32(O) < uint32(t))
	if uint32(O) < uint32(t) {
		goto ax
	}
	am = b2
ay:
	if 255 < uint32(am) {
		b = e
		goto a
	}
	if uint32(O) < uint32(t) {
		goto az
	}
	b3 = 2
aA:
	b4 = am
	b5 = b3
	goto ah
ax:
	am = O + b2*t
	goto ay
az:
	b3 = 3
	goto aA
}
func Fn27941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var u, N, v, g, w, x, h, O, y, i, z, A, j, P, q, k int32
	var B, C, l, Q, D, E, a, b, c, R, n, r, S, F, G, H int32
	var I, s, t, o, e, f, p, J, T, K, L int32
	u = 0
	if l0&3 == u {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if N == l1&255 {
		goto f
	}
	v = 1
	g = l2 - v
	w = 0
	x = base.B2i32(g != w)
	h = l0 + v
	if h&3 == w {
		a = h
		b = g
		c = x
		goto a
	}
	if g == 0 {
		a = h
		b = g
		c = x
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	if O == l1&255 {
		e = h
		f = g
		goto b
	}
	y = 2
	i = l2 - y
	z = 0
	A = base.B2i32(i != z)
	j = l0 + y
	if j&3 == z {
		a = j
		b = i
		c = A
		goto a
	}
	if i == 0 {
		a = j
		b = i
		c = A
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if P == l1&255 {
		e = j
		f = i
		goto b
	}
	q = 3
	k = l2 - q
	B = 0
	C = base.B2i32(k != B)
	l = l0 + q
	if l&q == B {
		a = l
		b = k
		c = C
		goto a
	}
	if k == 0 {
		a = l
		b = k
		c = C
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if Q == l1&255 {
		e = l
		f = k
		goto b
	}
	D = 4
	E = l2 - D
	a = l0 + D
	b = E
	c = base.B2i32(E != 0)
a:
	if c == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if R == l1&255 {
		t = a
		o = b
		goto e
	}
	if uint32(b) < 4 {
		t = a
		o = b
		goto e
	}
	n = a
	r = b
g:
	S = *(*int32)(unsafe.Add(d, uint32(n)))
	F = S ^ l1&255*16843009
	G = -2139062144
	if (16843008-F|F)&G != G {
		e = n
		f = r
		goto b
	}
	H = 4
	I = n + H
	s = r - H
	if 3 < uint32(s) {
		n = I
		r = s
		goto g
	}
	t = I
	o = s
e:
	if o == 0 {
		goto d
	}
	e = t
	f = o
b:
	p = e
	J = f
h:
	T = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if l1&255 == T {
		goto i
	}
	K = 1
	L = J - K
	if L != 0 {
		p = p + K
		J = L
		goto h
	}
d:
	return 0
c:
	a = l0
	b = l2
	c = base.B2i32(l2 != u)
	goto a
f:
	e = l0
	f = l2
	goto b
i:
	return p
}
