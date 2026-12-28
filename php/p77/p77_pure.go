//go:build !arm64 && !amd64

package p77

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p76"
	"unsafe"
)

func Fn1956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b3, f, b4, b5, b6, b7, b8, b, b9, c, ca, cb, d, cc, p int32
	var cd, ce, aO, cf, j, q, r, s, cg, aP, W, X, t, Y, k, aQ int32
	var Z, B, ch, aa, ab, ac, ad, u, aR, C, ae, af, g, aS, ag, h int32
	var ci, ah, aT, cj, ck, cl, aU, ai, cm, cn, aV, co, cp, aW, e, aX int32
	var aj, aY, v, D, ak, E, al, F, am, aZ, a0, a1, a2, a3, a4, a5 int32
	var an, w, x, G, cq, ao, ap, cr, aq, ar, cs, ct, cu, a6, as, H int32
	var cv, a7, cw, at, au, cx, cy, cz, a8, I, cA, a9, cB, av, aw, cC int32
	var cD, cE, ba, bb, J, K, L, bc, cF, y, ax, ay, cG, bd, az, z int32
	var be, aA, aB, cH, bf, i, aC, aD, N, aE, cI, cJ, bg, cK, bh, cL int32
	var bi, cM, bj, bk, bl, bm, bn, bo, aF, bp, bq, aG, br, bs, cN, aH int32
	var bt, bu, bv, bw, cO, aI, bx int32
	var aJ, by, bz, bA, bB, bC, bD, cP, cQ, cR, bE, O, bF, P, bG, Q float32
	var bH, R, bI, S, bJ, bK, aK, aL, aM, l, n, o, cS, cT, cU, cV float32
	var cW, cX, cY, cZ, c0, aN, bL, bM, bN, c1, c2, bO, bP, c3, c4, c5 float32
	var bQ, bR, c6, c7, c8, bS, bT, T, U, c9, V, bU, bV, bW, bX, bY float32
	var bZ, b0, b1, b2 float32
	A = 0
	b3 = m.G0
	f = b3 - 16
	m.G0 = f
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	b5 = Fn9560(m, 1, 9067766, f)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != -1 {
		goto f
	}
g:
	m.G0 = f + 16
	return
a:
	return
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b = *(*int32)(unsafe.Add(a, uint32(b8-8)))
	b9 = m.G0
	c = b9 - 144
	m.G0 = c
	if b == 0 {
		aI = A
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn2107(m, ca, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if d == 0 {
		aI = A
		goto b
	}
	p = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2133(m, d, b, p, p, p, p, cd, ce)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p < aO {
		goto h
	}
i:
	Fn2108(m, d)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aI = 1
b:
	m.G0 = c + 144
	if aI != 0 {
		goto j
	}
	bx = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bx
	goto g
h:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if cf != 0 {
		goto l
	}
	j = 1343
m:
	q = d + 2064
	r = d + 1040
	s = d + 16
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = aO
	W = cg
	X = A
	t = A
	Y = -1
n:
	if 0 < W {
		goto o
	}
	aH = aP
	bt = W
	bu = X
p:
	bv = 1
	bw = t + bv
	if bw < aH {
		aP = aH
		W = bt
		X = bu
		t = bw
		Y = Y + bv
		goto n
	}
	goto i
l:
	j = 1342
	goto m
o:
	k = 0
	aQ = X
	Z = -1
q:
	B = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, k, t)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aa = B << 2
	ab = 255
	aJ = float32(0)
	by = aJ
	ac = c + 96
	ad = c + 48
	bz = aJ
	bA = aJ
	u = 0
	aR = aQ
	C = c
r:
	ae = u * 12
	af = Z
	g = -12
	bB = by
	bC = bz
	bD = bA
	aS = aR
s:
	if u != 1 {
		goto c
	}
	if g != -8 {
		goto c
	}
	ag = 1056964608
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ag
	cP = *(*float32)(unsafe.Add(a, uint32(c+ae)+4))
	cQ = *(*float32)(unsafe.Add(a, uint32(c+48+ae)+4))
	cR = *(*float32)(unsafe.Add(a, uint32(c+96+ae)+4))
	aK = cQ
	aL = cP
	aM = cR
	e = aS
d:
	l = base.F32_add(bB, aL)
	n = base.F32_add(bC, aK)
	o = base.F32_add(bD, aM)
	aX = g + 4
	if aX != 0 {
		af = af + 1
		g = aX
		bB = l
		bC = n
		bD = o
		aS = e
		goto s
	}
	aj = 12
	aY = u + 1
	if aY != 3 {
		by = l
		ac = ac + aj
		ad = ad + aj
		bz = n
		bA = o
		u = aY
		aR = e
		C = C + aj
		goto r
	}
	v = 0
t:
	D = c + 96 + v
	ak = base.F32_eq(o, float32(0))
	if ak == 0 {
		goto u
	}
v:
	E = c + 48 + v
	al = base.F32_eq(n, float32(0))
	if al == 0 {
		goto w
	}
x:
	F = v + c
	am = base.F32_eq(l, float32(0))
	if am == 0 {
		goto y
	}
z:
	if ak == 0 {
		goto A
	}
B:
	if al == 0 {
		goto C
	}
D:
	if am == 0 {
		goto E
	}
F:
	if ak == 0 {
		goto G
	}
H:
	if al == 0 {
		goto I
	}
J:
	if am == 0 {
		goto K
	}
L:
	a5 = v + 12
	if a5 != 36 {
		v = a5
		goto t
	}
	an = k + 1
	aN = float32(0)
	w = Y
	x = 0
	bL = aN
	bM = aN
	bN = aN
M:
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, k-1, w)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ao = c + 48 + x
	c1 = *(*float32)(unsafe.Add(a, uint32(ao)))
	ap = c + 96 + x
	c2 = *(*float32)(unsafe.Add(a, uint32(ap)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if cr != 0 {
		goto N
	}
	ar = G << 2
	cs = *(*int32)(unsafe.Add(a, uint32(q+ar)))
	ct = *(*int32)(unsafe.Add(a, uint32(ar+r)))
	cu = *(*int32)(unsafe.Add(a, uint32(ar+s)))
	bO = base.F32_convert_i32_s(ct)
	a6 = cs
	bP = base.F32_convert_i32_s(cu)
O:
	as = x + c
	c3 = *(*float32)(unsafe.Add(a, uint32(as)))
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, k, w)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a7 = 4
	c4 = *(*float32)(unsafe.Add(a, uint32(ao+a7)))
	c5 = *(*float32)(unsafe.Add(a, uint32(ap+a7)))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if cw != 0 {
		goto P
	}
	au = H << 2
	cx = *(*int32)(unsafe.Add(a, uint32(q+au)))
	cy = *(*int32)(unsafe.Add(a, uint32(au+r)))
	cz = *(*int32)(unsafe.Add(a, uint32(au+s)))
	bQ = base.F32_convert_i32_s(cy)
	a8 = cx
	bR = base.F32_convert_i32_s(cz)
Q:
	c6 = *(*float32)(unsafe.Add(a, uint32(as+4)))
	I = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, an, w)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a9 = 8
	c7 = *(*float32)(unsafe.Add(a, uint32(ao+a9)))
	c8 = *(*float32)(unsafe.Add(a, uint32(ap+a9)))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if cB != 0 {
		goto R
	}
	aw = I << 2
	cC = *(*int32)(unsafe.Add(a, uint32(q+aw)))
	cD = *(*int32)(unsafe.Add(a, uint32(aw+r)))
	cE = *(*int32)(unsafe.Add(a, uint32(aw+s)))
	bS = base.F32_convert_i32_s(cD)
	ba = cC
	bT = base.F32_convert_i32_s(cE)
S:
	T = base.F32_add(base.F32_add(base.F32_add(bN, base.F32_mul(c1, bO)), base.F32_mul(c4, bQ)), base.F32_mul(c7, bS))
	U = base.F32_add(base.F32_add(base.F32_add(bM, base.F32_mul(c2, bP)), base.F32_mul(c5, bR)), base.F32_mul(c8, bT))
	c9 = *(*float32)(unsafe.Add(a, uint32(as+8)))
	V = base.F32_add(base.F32_add(base.F32_add(bL, base.F32_mul(c3, base.F32_convert_i32_s(a6))), base.F32_mul(c6, base.F32_convert_i32_s(a8))), base.F32_mul(c9, base.F32_convert_i32_s(ba)))
	bb = x + 12
	if bb != 36 {
		w = w + 1
		x = bb
		bL = V
		bM = U
		bN = T
		goto M
	}
	bU = float32(0)
	if base.F32_lt(U, bU) != 0 {
		goto T
	}
	bV = U
U:
	if base.F32_gt(U, float32(255)) != 0 {
		goto V
	}
	bW = bV
W:
	J = base.I32_trunc_sat_f32_s(bW)
	bX = float32(0)
	if base.F32_lt(T, bX) != 0 {
		goto X
	}
	bY = T
Y:
	if base.F32_gt(T, float32(255)) != 0 {
		goto Z
	}
	bZ = bY
aa:
	K = base.I32_trunc_sat_f32_s(bZ)
	b0 = float32(0)
	if base.F32_lt(V, b0) != 0 {
		goto ab
	}
	b1 = V
ac:
	if base.F32_gt(V, float32(255)) != 0 {
		goto ad
	}
	b2 = b1
ae:
	L = base.I32_trunc_sat_f32_s(b2)
	bc = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if cF == bc {
		goto af
	}
	aA = K<<8 + J<<16 + L + e<<24
ag:
	if aA == -1 {
		goto ah
	}
	br = aA
ai:
	Fn2115(m, b, k, t, br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an < bs {
		k = an
		aQ = e
		Z = Z + 1
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aH = cN
	bt = bs
	bu = e
	goto p
c:
	h = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, af, u+(t-1))
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if ah != 0 {
		goto aj
	}
	aT = h << 2
	cj = *(*int32)(unsafe.Add(a, uint32(s+aT)))
	ck = *(*int32)(unsafe.Add(a, uint32(aT+(d+6200))))
	cl = *(*int32)(unsafe.Add(a, uint32(aa+s)))
	aU = cj
	ai = ck
	bE = base.F32_convert_i32_s(cl)
ak:
	O = base.F32_sub(bE, base.F32_convert_i32_s(aU))
	if base.F32_eq(O, float32(0)) != 0 {
		goto al
	}
	if base.F32_lt(O, float32(0)) != 0 {
		goto am
	}
	bF = O
an:
	P = base.F32_div(float32(1), bF)
ao:
	*(*float32)(unsafe.Add(a, uint32(g+ac+12))) = P
	if ah != 0 {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r+h<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(aa+r)))
	aV = cm
	bG = base.F32_convert_i32_s(cn)
aq:
	Q = base.F32_sub(bG, base.F32_convert_i32_s(aV))
	if base.F32_eq(Q, float32(0)) != 0 {
		goto ar
	}
	if base.F32_lt(Q, float32(0)) != 0 {
		goto as
	}
	bH = Q
at:
	R = base.F32_div(float32(1), bH)
au:
	*(*float32)(unsafe.Add(a, uint32(g+ad+12))) = R
	if ah != 0 {
		goto av
	}
	co = *(*int32)(unsafe.Add(a, uint32(q+h<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(q+aa)))
	aW = co
	bI = base.F32_convert_i32_s(cp)
aw:
	S = base.F32_sub(bI, base.F32_convert_i32_s(aW))
	if base.F32_ne(S, float32(0)) != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g+C+12))) = 1065353216
	aK = R
	aL = float32(1)
	aM = P
	e = ai
	goto d
aj:
	aU = int32(uint32(h)>>16) & 255
	ai = int32(uint32(h)>>24) & 127
	bE = base.F32_convert_i32_u(int32(uint32(B)>>16) & ab)
	goto ak
al:
	P = float32(1)
	goto ao
am:
	bF = base.F32_neg(O)
	goto an
ap:
	aV = int32(uint32(h)>>8) & 255
	bG = base.F32_convert_i32_u(int32(uint32(B)>>8) & ab)
	goto aq
ar:
	R = float32(1)
	goto au
as:
	bH = base.F32_neg(Q)
	goto at
av:
	aW = h & 255
	bI = base.F32_convert_i32_u(B & ab)
	goto aw
ax:
	if base.F32_lt(S, float32(0)) != 0 {
		goto ay
	}
	bJ = S
az:
	bK = base.F32_div(float32(1), bJ)
	*(*float32)(unsafe.Add(a, uint32(g+C+12))) = bK
	aK = R
	aL = bK
	aM = P
	e = ai
	goto d
ay:
	bJ = base.F32_neg(S)
	goto az
u:
	cS = *(*float32)(unsafe.Add(a, uint32(D)))
	*(*float32)(unsafe.Add(a, uint32(D))) = base.F32_div(cS, o)
	goto v
w:
	cT = *(*float32)(unsafe.Add(a, uint32(E)))
	*(*float32)(unsafe.Add(a, uint32(E))) = base.F32_div(cT, n)
	goto x
y:
	cU = *(*float32)(unsafe.Add(a, uint32(F)))
	*(*float32)(unsafe.Add(a, uint32(F))) = base.F32_div(cU, l)
	goto z
A:
	aZ = D + 4
	cV = *(*float32)(unsafe.Add(a, uint32(aZ)))
	*(*float32)(unsafe.Add(a, uint32(aZ))) = base.F32_div(cV, o)
	goto B
C:
	a0 = E + 4
	cW = *(*float32)(unsafe.Add(a, uint32(a0)))
	*(*float32)(unsafe.Add(a, uint32(a0))) = base.F32_div(cW, n)
	goto D
E:
	a1 = F + 4
	cX = *(*float32)(unsafe.Add(a, uint32(a1)))
	*(*float32)(unsafe.Add(a, uint32(a1))) = base.F32_div(cX, l)
	goto F
G:
	a2 = D + 8
	cY = *(*float32)(unsafe.Add(a, uint32(a2)))
	*(*float32)(unsafe.Add(a, uint32(a2))) = base.F32_div(cY, o)
	goto H
I:
	a3 = E + 8
	cZ = *(*float32)(unsafe.Add(a, uint32(a3)))
	*(*float32)(unsafe.Add(a, uint32(a3))) = base.F32_div(cZ, n)
	goto J
K:
	a4 = F + 8
	c0 = *(*float32)(unsafe.Add(a, uint32(a4)))
	*(*float32)(unsafe.Add(a, uint32(a4))) = base.F32_div(c0, l)
	goto L
N:
	aq = 255
	bO = base.F32_convert_i32_u(int32(uint32(G)>>8) & aq)
	a6 = G & aq
	bP = base.F32_convert_i32_u(int32(uint32(G)>>16) & aq)
	goto O
P:
	at = 255
	bQ = base.F32_convert_i32_u(int32(uint32(H)>>8) & at)
	a8 = H & at
	bR = base.F32_convert_i32_u(int32(uint32(H)>>16) & at)
	goto Q
R:
	av = 255
	bS = base.F32_convert_i32_u(int32(uint32(I)>>8) & av)
	ba = I & av
	bT = base.F32_convert_i32_u(int32(uint32(I)>>16) & av)
	goto S
T:
	bV = bU
	goto U
V:
	bW = float32(255)
	goto W
X:
	bY = bX
	goto Y
Z:
	bZ = float32(255)
	goto aa
ab:
	b1 = b0
	goto ac
ad:
	b2 = float32(255)
	goto ae
af:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < y {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 1
	az = y
aC:
	z = b + az<<2
	*(*int32)(unsafe.Add(a, uint32(z+1040))) = K
	*(*int32)(unsafe.Add(a, uint32(z+16))) = J
	*(*int32)(unsafe.Add(a, uint32(z+2064))) = L
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = e
	*(*int32)(unsafe.Add(a, uint32(z+3088))) = 0
	be = az
aD:
	aA = be
	goto ag
aA:
	ax = b + 3088
	ay = bc
aE:
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cG != 0 {
		goto aF
	}
	bd = ay + 1
	if y != bd {
		ax = ax + 4
		ay = bd
		goto aE
	}
	if y == 256 {
		be = -1
		goto aD
	}
	goto aB
aF:
	az = ay
	goto aC
ah:
	aB = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if cH == aB {
		goto aG
	}
	aG = K<<8 + J<<16 + L + e<<24
e:
	br = aG
	goto ai
aH:
	i = b + 6200
	aC = 1
	aD = -1
	N = aB
	aE = aB
aI:
	cI = *(*int32)(unsafe.Add(a, uint32(i-3112)))
	if cI == 0 {
		goto aJ
	}
	bo = aC
	aF = aD
	bp = N
aK:
	bq = aE + 1
	if bf != bq {
		i = i + 4
		aC = bo
		aD = aF
		N = bp
		aE = bq
		goto aI
	}
	aG = aF
	goto e
aG:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < bf {
		goto aH
	}
	aG = -1
	goto e
aJ:
	cJ = *(*int32)(unsafe.Add(a, uint32(i-5160)))
	bg = cJ - K
	cK = *(*int32)(unsafe.Add(a, uint32(i-6184)))
	bh = cK - J
	cL = *(*int32)(unsafe.Add(a, uint32(i-4136)))
	bi = cL - L
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = cM - e
	bk = bg*bg + bh*bh + bi*bi + bj*bj
	bl = aC | base.B2i32(bk < N)
	if bl != 0 {
		goto aL
	}
	bm = N
aM:
	if bl != 0 {
		goto aN
	}
	bn = aD
aO:
	bo = 0
	aF = bn
	bp = bm
	goto aK
aL:
	bm = bk
	goto aM
aN:
	bn = aE
	goto aO
j:
	bx = 3
	goto k
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, av, be, aw, ax, bf, ay, az, bg, aA, bh, bi, bj, X, bk, i int32
	var q, v, r, s, Y, bl, bm, Z, bn, bo, aB, bp, aC, bq, br, bs int32
	var aD, aE, w, x, y, z, A, B, C, D, E, t, f, c, aa, e int32
	var F, d, G, j, ab, n, ac, O, ad, o, H, g, I, J, ae, bt int32
	var aF, aG, aH, aI, af, P, ag, aJ, aK, bu, ah, aL, aM, bv, bw, aN int32
	var aO, bx, aP, aQ, by, aR, bz, bA, bB, aS, u, ai, h, aT, aj, bC int32
	var aU, aV, aW, bD, aX, bE, bF, bG, aY, bH, aZ, bI, bJ, bK, a0, bL int32
	var bM, bN, ak, a1, bO, a2, bP, bQ, bR, Q, al, a3, am, bS, an, ao int32
	var ap, aq, bT, bU, bV, ar, a4, p, K, R, L, S, T, bW, U, a5 int32
	var V, W, a6, a7, as, at, bX, au, a8, a9, ba, bY, bZ, b0, bb, b1 int32
	var k, l, N, bc, bd int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	av = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if be == av {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if X != 0 {
		goto n
	}
	w = b
	x = b
	y = b
	z = b
	A = b
	B = b
	C = b
	D = b
	E = 2
d:
	f = E
	aa = w
	F = x
	G = y
	ab = z
	ac = A
	ad = X
	H = B
	I = C
	ae = D
	t = f
	c = aa
	e = F
	d = G
	j = ab
	n = ac
	O = ad
	o = H
	g = I
	J = ae
b:
	switch t {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	}
	u = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	h = base.I32_extend8_s(ai)
	if uint32((ai-58)&255) <= 245 {
		goto s
	}
	if l2 != u {
		goto t
	}
	bc = h
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(O)
v:
	bd = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	return bd
c:
	return N
l:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == aw {
		N = av
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bf) < uint32(ay+az) {
		goto w
	}
	aA = ay << 2
	if aA != 0 {
		goto x
	}
y:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bi + bj
	goto m
w:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bg)
	return 15
x:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bh+az<<2, ax, aA)
	goto y
z:
	w = i
	x = s
	y = r
	z = b
	A = q
	B = b
	C = b
	D = br
	E = 4
	goto d
h:
	w = i
	x = aD
	y = r
	z = aE
	A = q
	B = b
	C = b
	D = b
	E = 3
	goto d
n:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bk) {
		goto v
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(i) {
		N = 15
		goto c
	}
	v = l0 + 40
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if s != 0 {
		goto A
	}
	if r != 0 {
		goto B
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aC)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bq == aC {
		goto C
	}
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bs)
	aD = X
	aE = i
	goto h
A:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(Y)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(Y)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bl == Y {
		goto D
	}
	Z = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bn+i<<2))) = r
	if Z == q {
		goto E
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bo)
	aD = s
	aE = Z
	goto h
D:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = i
	x = s
	y = r
	z = b
	A = q
	B = bm
	C = b
	D = b
	E = 0
	goto d
E:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(s)
	return 15
B:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(aB)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aB)
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = i
	x = s
	y = r
	z = b
	A = q
	B = b
	C = bp
	D = b
	E = 1
	goto d
C:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto z
a:
	f = 2
	G = k
	I = l
	t = f
	d = G
	g = I
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b1+c<<2))) = bb
	k = d
	l = g
	goto a
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 == 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(a9+c) {
		goto G
	}
	ba = a9 << 2
	if ba != 0 {
		goto H
	}
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ + b0
	k = d
	l = g
	goto a
e:
	bX = *(*int32)(unsafe.Add(a, uint32(as<<3)+uint32(_consts[3])))
	au = bX + (p - at)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au
	if au != 2097151 {
		bb = au
		goto i
	}
	goto j
f:
	as = L
	at = S
	goto e
t:
	f = 1
	G = h
	I = u
	t = f
	d = G
	g = I
	goto b
J:
	f = 0
	F = ag
	H = P
	t = f
	e = F
	o = H
	goto b
K:
	a7 = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	N = a7
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ar = 255
	a4 = bV + (O&ar*12600 + d&ar*1260 + e&ar*10)
	p = a4 - 1687218
	if base.B2i32(uint32(p) <= 1237575)&base.B2i32(149580 < uint32(a4-1726637)) == 0 {
		goto M
	}
	if p != 7457 {
		goto N
	}
	a6 = 59335
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6
	bb = a6
	goto i
O:
	bT = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(bT)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bU)
	return 15
g:
	f = 3
	F = an
	ab = ao
	ac = ap
	H = aq
	t = f
	e = F
	j = ab
	n = ac
	o = H
	goto b
P:
	a2 = aH << 2
	if a2 != 0 {
		goto Q
	}
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bQ + bR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(al) <= uint32(Q) {
		goto S
	}
	am = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bS+Q<<2))) = d & 255
	if uint32(al) <= uint32(am) {
		goto O
	}
	an = e
	ao = am
	ap = al
	aq = o
	goto g
T:
	if l2 != P {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ag)
	bc = d
	goto u
U:
	a0 = aK << 2
	if a0 != 0 {
		goto V
	}
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = bM + bN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ak) < uint32(a1) {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bO)
	return 15
r:
	if 0 <= base.I32_extend8_s(e) {
		goto Y
	}
	aN = 255
	aO = e & aN
	if aO != aN {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(aQ+j) {
		goto ab
	}
	aR = aQ << 2
	if aR != 0 {
		goto ac
	}
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bA + bB
	k = d
	l = g
	goto a
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ah) {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aM) <= uint32(aL) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	an = bv
	ao = aL
	ap = aM
	aq = o
	goto g
p:
	af = 1
	P = g + af
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 129 < uint32((ag+af)&255) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ == 0 {
		N = af
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aK+c) <= uint32(n) {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	bu = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bu)
	return 15
o:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 245 < uint32((bt-58)&255) {
		goto L
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aG == 0 {
		N = aF
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aH+c) <= uint32(n) {
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(d)
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aI)
	return 15
ae:
	return 0
af:
	return 15
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bw+j<<2))) = e & 255
	k = d
	l = g
	goto a
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aS == l2 {
		goto K
	}
	f = 4
	aa = j
	ad = e
	ae = aS
	t = f
	c = aa
	O = ad
	J = ae
	goto b
Z:
	if aO != 128 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bx+j<<2))) = 8364
	k = d
	l = g
	goto a
aa:
	return 1
ab:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = by - 1
	return 15
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bz+j<<2, aP, aR)
	goto ad
s:
	if -1 <= h {
		goto ah
	}
ai:
	if uint32(h) < 127 {
		goto aj
	}
	aT = -260
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(O&255*760+aT+ai<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	if aj != 2097151 {
		goto al
	}
	if 0 <= h {
		goto am
	}
an:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == 0 {
		return 1
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(aY+c) {
		goto ao
	}
	aZ = aY << 2
	if aZ != 0 {
		goto ap
	}
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ + bK
	k = h
	l = u
	goto a
ar:
	if 0 <= h {
		goto as
	}
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == 0 {
		goto au
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(aW+c) {
		goto av
	}
	aX = aW << 2
	if aX != 0 {
		goto aw
	}
ax:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bF + bG
	k = h
	l = u
	goto a
ah:
	if 62 < uint32((h+-64)&255) {
		goto ar
	}
	goto ai
aj:
	aT = -256
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bC+c<<2))) = aj
	k = h
	l = u
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto an
as:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto at
au:
	return 1
av:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bD)
	return 15
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bE+c<<2, aV, aX)
	goto ax
ao:
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bH)
	return 15
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bI+c<<2, aU, aZ)
	goto aq
V:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bL+c<<2, aJ, a0)
	goto W
X:
	an = d
	ao = ak
	ap = a1
	aq = P
	goto g
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bP+c<<2, aG, a2)
	goto R
S:
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(d)
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(a3)
	return 15
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2097151
	goto j
N:
	K = 207
	R = 0
ay:
	L = int32(uint32(K-R)>>1) + R
	S = *(*int32)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[5])))
	if uint32(S) < uint32(p) {
		goto az
	}
	if uint32(S) <= uint32(p) {
		goto f
	}
	U = L - 1
	if U == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U<<3)+uint32(_consts[5])))
	if uint32(a5) <= uint32(p) {
		as = U
		at = a5
		goto e
	}
	V = U
	W = R
k:
	if uint32(W) < uint32(V) {
		K = V
		R = W
		goto ay
	}
	as = L
	at = S
	goto e
az:
	T = L + 1
	if uint32(K) <= uint32(T) {
		V = K
		W = T
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[5])))
	if uint32(p) < uint32(bW) {
		goto f
	}
	V = K
	W = T
	goto k
F:
	return 1
G:
	return 15
H:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bY+c<<2, a8, ba)
	goto I
}
func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, a7, a8, ak, a9, ba, bb, b, G, al, H, am, i, I, an, t int32
	var bc, ao, bd, J, ap, aq, be, j, bf, ar, bg, K, bh, as, bi, bj int32
	var bk, bl, bm, bn, at, bo, bp, bq, au, L, av, k, N, aw, u, br int32
	var ax, bs, O, ay, az, bt, l, bu, aA, bv, P, bw, aB, bx, by, bz int32
	var aC, aD, bA, bB, bC, bD, Q, bE, bF, bG, aE, bH, bI, d, bJ, bK int32
	var bL, v, f, w, n, o, R, aF, x, bM, aG, bN, S, aH, p, T int32
	var aI, y, bO, aJ, bP, U, aK, aL, z, aM, V, bQ, aN, aO, aP, W int32
	var aQ, q, X, aR, A, bR, aS, bS, Y, aT, B, bT, bU, Z, aa, bV int32
	var bW, bX, bY, ab, r, bZ, b0, aU, b1, b2, ac, b3, aV, b4, b5, b6 int32
	var aW, b7, b8, aX, b9, ca, cb, aY, cc, cd, e, ce, cf, cg, aZ, ad int32
	var a0, C, ch, D, ci, cj, ck, cl, cm, a1, cn, E, ae, co, af, ag int32
	var a2, ah, s, ai, a3, F, cp, a4, cq, aj, a5, c, cr int32
	var g, h int64
	_ = bQ
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ba != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		E = b
		goto c
	case 13:
		goto i
	default:
	}
	if G != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = bo | 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bp, b, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - av
	if uint32(au) < uint32(L+k) {
		goto k
	}
	O = L
	ay = av
l:
	if k != 0 {
		goto m
	}
n:
	az = k + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az - bu
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn2981(m, bv, aA+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = P
	if P == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB != 0 {
		goto p
	}
q:
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = b
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bB&16 == aC {
		goto r
	}
	Q = aD
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if bE&1 != 0 {
		goto t
	}
	aE = Q
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL
	c = b + 1
b:
	cr = m.G0
	m.G0 = cr + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
f:
	af = l1
	ag = l1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = af - ag
	if uint32(a2) < uint32(ah+s) {
		goto E
	}
	aj = ah
	a5 = ag
F:
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s + aj
	c = af
	goto b
I:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = ae
	ag = co
	goto D
c:
	ae = E + 1
	if ae != l2 {
		b = ae
		goto g
	}
	goto I
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = b - aQ
	if uint32(aP) < uint32(W+q) {
		goto J
	}
	Y = W
	aT = aQ
K:
	if q != 0 {
		goto L
	}
M:
	B = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bT == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aZ) < uint32(B+3) {
		goto O
	}
	D = B
P:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 3
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ck, b, 45)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = cn | 2
	E = b
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b + 1
	if uint32(l2) <= uint32(n) {
		goto Q
	}
	p = n - w
	if uint32(v) < uint32(f+p) {
		goto R
	}
	U = f
	aK = w
S:
	if p != 0 {
		goto T
	}
U:
	aL = U + p
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(z)
	aM = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aM
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bQ = base.B2i32(V == z)
	if V == z {
		goto V
	}
	aN = n
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	if V == z {
		goto X
	}
	aO = b
Y:
	E = aO
	goto c
j:
	if G != 39 {
		E = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - am
	if uint32(al) < uint32(H+i) {
		goto Z
	}
	J = H
	ap = am
aa:
	if i != 0 {
		goto ab
	}
ac:
	aq = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - bf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = Fn2981(m, bg, ar+1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	if K == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if as != 0 {
		goto ae
	}
af:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+bk))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2540
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b
	c = b + 1
	goto b
Z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = i + al - I + 4096
	t = Fn3530(m, I, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = bd
	goto aa
a:
	return 0
ab:
	base.MemoryCopy(m, J, ap, i)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, K, bi, as)
	goto af
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = k + au - N + 4096
	u = Fn3530(m, N, aw)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aw
	ax = u + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = ax
	ay = bs
	goto l
m:
	base.MemoryCopy(m, O, ay, k)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, P, bx, aB)
	goto q
r:
	Fn3365(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = bD
	goto s
t:
	Fn3366(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bG
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
Q:
	o = b - w
	if uint32(v) < uint32(f+o) {
		goto ag
	}
	S = f
	aH = w
ah:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2536
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = n
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = o + v - R + 4096
	x = Fn3530(m, R, aF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (f - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = aG
	aH = bN
	goto ah
ai:
	base.MemoryCopy(m, S, aH, o)
	goto aj
R:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + v - T + 4096
	y = Fn3530(m, T, aI)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aI
	aJ = y + (f - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = aJ
	aK = bP
	goto S
T:
	base.MemoryCopy(m, U, aK, p)
	goto U
V:
	aN = aM
	goto W
X:
	aO = n
	goto Y
J:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = q + aP - X + 4096
	A = Fn3530(m, X, aR)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + aR
	aS = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aS
	aT = bS
	goto K
L:
	base.MemoryCopy(m, Y, aT, q)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bV == 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bX, aa, 14)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = bZ - b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = b1 | 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = Fn2981(m, b2, aU+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	if ac == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aV != 0 {
		goto an
	}
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+b6))) = uint8(aW)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b7&16 == aW {
		goto ap
	}
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+44)))
	if b9&1 != 0 {
		goto ar
	}
	aY = aX
as:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto at
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cg
	c = l2
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, ac, b4, aV)
	goto ao
ap:
	Fn3365(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
ar:
	Fn3366(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = cb
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = aZ - ad + 4099
	C = Fn3530(m, ad, a0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + a0
	D = C + (B - ad)
	goto P
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = s + a2 - ai + 4096
	F = Fn3530(m, ai, a3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F + a3
	a4 = F + (ah - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = a4
	a5 = cq
	goto F
G:
	base.MemoryCopy(m, aj, a5, s)
	goto H
}
func Fn3390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, a7, a8, ak, a9, ba, bb, b, G, al, H, am, i, I, an, t int32
	var bc, ao, bd, J, ap, aq, be, j, bf, ar, bg, K, bh, as, bi, bj int32
	var bk, bl, bm, bn, at, bo, bp, bq, au, L, av, k, N, aw, u, br int32
	var ax, bs, O, ay, az, bt, l, bu, aA, bv, P, bw, aB, bx, by, bz int32
	var aC, aD, bA, bB, bC, bD, Q, bE, bF, bG, aE, bH, bI, d, bJ, bK int32
	var bL, v, f, w, n, o, R, aF, x, bM, aG, bN, S, aH, p, T int32
	var aI, y, bO, aJ, bP, U, aK, aL, z, aM, V, bQ, aN, aO, aP, W int32
	var aQ, q, X, aR, A, bR, aS, bS, Y, aT, B, bT, bU, Z, aa, bV int32
	var bW, bX, bY, ab, r, bZ, b0, aU, b1, b2, ac, b3, aV, b4, b5, b6 int32
	var aW, b7, b8, aX, b9, ca, cb, aY, cc, cd, e, ce, cf, cg, aZ, ad int32
	var a0, C, ch, D, ci, cj, ck, cl, cm, a1, cn, E, ae, co, af, ag int32
	var a2, ah, s, ai, a3, F, cp, a4, cq, aj, a5, c, cr int32
	var g, h int64
	_ = bQ
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ba != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		E = b
		goto c
	case 13:
		goto i
	default:
	}
	if G != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = bo | 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bp, b, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - av
	if uint32(au) < uint32(L+k) {
		goto k
	}
	O = L
	ay = av
l:
	if k != 0 {
		goto m
	}
n:
	az = k + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az - bu
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn2981(m, bv, aA+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = P
	if P == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB != 0 {
		goto p
	}
q:
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = b
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bB&16 == aC {
		goto r
	}
	Q = aD
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if bE&1 != 0 {
		goto t
	}
	aE = Q
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL
	c = b + 1
b:
	cr = m.G0
	m.G0 = cr + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
f:
	af = l1
	ag = l1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = af - ag
	if uint32(a2) < uint32(ah+s) {
		goto E
	}
	aj = ah
	a5 = ag
F:
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s + aj
	c = af
	goto b
I:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = ae
	ag = co
	goto D
c:
	ae = E + 1
	if ae != l2 {
		b = ae
		goto g
	}
	goto I
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = b - aQ
	if uint32(aP) < uint32(W+q) {
		goto J
	}
	Y = W
	aT = aQ
K:
	if q != 0 {
		goto L
	}
M:
	B = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bT == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aZ) < uint32(B+3) {
		goto O
	}
	D = B
P:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 3
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ck, b, 45)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = cn | 2
	E = b
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b + 1
	if uint32(l2) <= uint32(n) {
		goto Q
	}
	p = n - w
	if uint32(v) < uint32(f+p) {
		goto R
	}
	U = f
	aK = w
S:
	if p != 0 {
		goto T
	}
U:
	aL = U + p
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(z)
	aM = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aM
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bQ = base.B2i32(V == z)
	if V == z {
		goto V
	}
	aN = n
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	if V == z {
		goto X
	}
	aO = b
Y:
	E = aO
	goto c
j:
	if G != 34 {
		E = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - am
	if uint32(al) < uint32(H+i) {
		goto Z
	}
	J = H
	ap = am
aa:
	if i != 0 {
		goto ab
	}
ac:
	aq = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - bf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = Fn2981(m, bg, ar+1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	if K == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if as != 0 {
		goto ae
	}
af:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+bk))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2541
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b
	c = b + 1
	goto b
Z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = i + al - I + 4096
	t = Fn3530(m, I, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = bd
	goto aa
a:
	return 0
ab:
	base.MemoryCopy(m, J, ap, i)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, K, bi, as)
	goto af
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = k + au - N + 4096
	u = Fn3530(m, N, aw)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aw
	ax = u + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = ax
	ay = bs
	goto l
m:
	base.MemoryCopy(m, O, ay, k)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, P, bx, aB)
	goto q
r:
	Fn3365(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = bD
	goto s
t:
	Fn3366(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bG
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
Q:
	o = b - w
	if uint32(v) < uint32(f+o) {
		goto ag
	}
	S = f
	aH = w
ah:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2538
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = n
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = o + v - R + 4096
	x = Fn3530(m, R, aF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (f - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = aG
	aH = bN
	goto ah
ai:
	base.MemoryCopy(m, S, aH, o)
	goto aj
R:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + v - T + 4096
	y = Fn3530(m, T, aI)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aI
	aJ = y + (f - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = aJ
	aK = bP
	goto S
T:
	base.MemoryCopy(m, U, aK, p)
	goto U
V:
	aN = aM
	goto W
X:
	aO = n
	goto Y
J:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = q + aP - X + 4096
	A = Fn3530(m, X, aR)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + aR
	aS = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aS
	aT = bS
	goto K
L:
	base.MemoryCopy(m, Y, aT, q)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bV == 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bX, aa, 14)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = bZ - b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = b1 | 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = Fn2981(m, b2, aU+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	if ac == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aV != 0 {
		goto an
	}
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+b6))) = uint8(aW)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b7&16 == aW {
		goto ap
	}
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+44)))
	if b9&1 != 0 {
		goto ar
	}
	aY = aX
as:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto at
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cg
	c = l2
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, ac, b4, aV)
	goto ao
ap:
	Fn3365(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
ar:
	Fn3366(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = cb
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = aZ - ad + 4099
	C = Fn3530(m, ad, a0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + a0
	D = C + (B - ad)
	goto P
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = s + a2 - ai + 4096
	F = Fn3530(m, ai, a3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F + a3
	a4 = F + (ah - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = a4
	a5 = cq
	goto F
G:
	base.MemoryCopy(m, aj, a5, s)
	goto H
}
func Fn3391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, a7, a8, ak, a9, ba, bb, b, G, al, H, am, i, I, an, t int32
	var bc, ao, bd, J, ap, aq, be, j, bf, ar, bg, K, bh, as, bi, bj int32
	var bk, bl, bm, bn, at, bo, bp, bq, au, L, av, k, N, aw, u, br int32
	var ax, bs, O, ay, az, bt, l, bu, aA, bv, P, bw, aB, bx, by, bz int32
	var aC, aD, bA, bB, bC, bD, Q, bE, bF, bG, aE, bH, bI, d, bJ, bK int32
	var bL, v, f, w, n, o, R, aF, x, bM, aG, bN, S, aH, p, T int32
	var aI, y, bO, aJ, bP, U, aK, aL, z, aM, V, bQ, aN, aO, aP, W int32
	var aQ, q, X, aR, A, bR, aS, bS, Y, aT, B, bT, bU, Z, aa, bV int32
	var bW, bX, bY, ab, r, bZ, b0, aU, b1, b2, ac, b3, aV, b4, b5, b6 int32
	var aW, b7, b8, aX, b9, ca, cb, aY, cc, cd, e, ce, cf, cg, aZ, ad int32
	var a0, C, ch, D, ci, cj, ck, cl, cm, a1, cn, E, ae, co, af, ag int32
	var a2, ah, s, ai, a3, F, cp, a4, cq, aj, a5, c, cr int32
	var g, h int64
	_ = bQ
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ba != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		E = b
		goto c
	case 13:
		goto i
	default:
	}
	if G != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = bo | 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bp, b, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - av
	if uint32(au) < uint32(L+k) {
		goto k
	}
	O = L
	ay = av
l:
	if k != 0 {
		goto m
	}
n:
	az = k + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az - bu
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn2981(m, bv, aA+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = P
	if P == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB != 0 {
		goto p
	}
q:
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = b
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bB&16 == aC {
		goto r
	}
	Q = aD
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if bE&1 != 0 {
		goto t
	}
	aE = Q
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL
	c = b + 1
b:
	cr = m.G0
	m.G0 = cr + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
f:
	af = l1
	ag = l1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = af - ag
	if uint32(a2) < uint32(ah+s) {
		goto E
	}
	aj = ah
	a5 = ag
F:
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s + aj
	c = af
	goto b
I:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = ae
	ag = co
	goto D
c:
	ae = E + 1
	if ae != l2 {
		b = ae
		goto g
	}
	goto I
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = b - aQ
	if uint32(aP) < uint32(W+q) {
		goto J
	}
	Y = W
	aT = aQ
K:
	if q != 0 {
		goto L
	}
M:
	B = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bT == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aZ) < uint32(B+3) {
		goto O
	}
	D = B
P:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 3
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ck, b, 45)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = cn | 2
	E = b
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b + 1
	if uint32(l2) <= uint32(n) {
		goto Q
	}
	p = n - w
	if uint32(v) < uint32(f+p) {
		goto R
	}
	U = f
	aK = w
S:
	if p != 0 {
		goto T
	}
U:
	aL = U + p
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(z)
	aM = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aM
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bQ = base.B2i32(V == z)
	if V == z {
		goto V
	}
	aN = n
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	if V == z {
		goto X
	}
	aO = b
Y:
	E = aO
	goto c
j:
	if G != 39 {
		E = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - am
	if uint32(al) < uint32(H+i) {
		goto Z
	}
	J = H
	ap = am
aa:
	if i != 0 {
		goto ab
	}
ac:
	aq = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - bf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = Fn2981(m, bg, ar+1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	if K == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if as != 0 {
		goto ae
	}
af:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+bk))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2541
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b
	c = b + 1
	goto b
Z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = i + al - I + 4096
	t = Fn3530(m, I, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = bd
	goto aa
a:
	return 0
ab:
	base.MemoryCopy(m, J, ap, i)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, K, bi, as)
	goto af
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = k + au - N + 4096
	u = Fn3530(m, N, aw)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aw
	ax = u + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = ax
	ay = bs
	goto l
m:
	base.MemoryCopy(m, O, ay, k)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, P, bx, aB)
	goto q
r:
	Fn3365(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = bD
	goto s
t:
	Fn3366(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bG
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
Q:
	o = b - w
	if uint32(v) < uint32(f+o) {
		goto ag
	}
	S = f
	aH = w
ah:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2539
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = n
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = o + v - R + 4096
	x = Fn3530(m, R, aF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (f - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = aG
	aH = bN
	goto ah
ai:
	base.MemoryCopy(m, S, aH, o)
	goto aj
R:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + v - T + 4096
	y = Fn3530(m, T, aI)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aI
	aJ = y + (f - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = aJ
	aK = bP
	goto S
T:
	base.MemoryCopy(m, U, aK, p)
	goto U
V:
	aN = aM
	goto W
X:
	aO = n
	goto Y
J:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = q + aP - X + 4096
	A = Fn3530(m, X, aR)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + aR
	aS = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aS
	aT = bS
	goto K
L:
	base.MemoryCopy(m, Y, aT, q)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bV == 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bX, aa, 14)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = bZ - b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = b1 | 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = Fn2981(m, b2, aU+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	if ac == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aV != 0 {
		goto an
	}
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+b6))) = uint8(aW)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b7&16 == aW {
		goto ap
	}
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+44)))
	if b9&1 != 0 {
		goto ar
	}
	aY = aX
as:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto at
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cg
	c = l2
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, ac, b4, aV)
	goto ao
ap:
	Fn3365(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
ar:
	Fn3366(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = cb
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = aZ - ad + 4099
	C = Fn3530(m, ad, a0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + a0
	D = C + (B - ad)
	goto P
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = s + a2 - ai + 4096
	F = Fn3530(m, ai, a3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F + a3
	a4 = F + (ah - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = a4
	a5 = cq
	goto F
G:
	base.MemoryCopy(m, aj, a5, s)
	goto H
}
func Fn3674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, be, b, ai, bf, aj, bg, ak, Q, bh, bi, al, am, bj, an, ao int32
	var ap, aq, bk, D, r, E, F, ar, bl, as, c, R, at, bm, v, au int32
	var av, bn, aw, ax, w, ay, s, bo, S, bp, bq, az, br, j, G, H int32
	var bs, bt, aA, e, h, bu, aB, i, p, I, T, aC, bv, U, aD, aE int32
	var aF, aG, aH, bw, aI, aJ, V, aK, W, X, J, K, aL, k, Y, x int32
	var y, l, aM, aN, aO, bx, z, aP, Z, aQ, aR, by, aa, bz, aS, aT int32
	var g, n, t, aU, bA, bB, aV, bC, aW, bD, A, aX, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, aY, ab, B, aZ, ac, L, a0, bN, bO, bP, bQ int32
	var bR, C, q, bS, ad, N, a1, bT, a2, a3, a4, bU, bV, bW, bX, u int32
	var ae, bY, a5, O, af, a6, P, bZ, a7, a8, ag, a9, d, f, ba, b0 int32
	var b1, o, bb, bc, b2, b3, b4, bd int32
	ah = 0
	be = m.G0
	b = be - 576
	m.G0 = b
	ai = 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bf != ai {
		goto v
	}
	Q = l0 + 48
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bh == 6 {
		goto w
	}
	al = 1
	am = Fn9542(m, Q, al)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if am != 0 {
		D = am
		goto k
	}
	an = al
	ao = Q
	ap = 9
	aq = 4
x:
	Fn9525(m, ap, an, 0, aq, ao)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
y:
	m.G0 = b + 576
	return
k:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	E = D + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	F = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	ar = Fn9485(m, F+17)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	as = ar + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + as
	c = F + E
	if uint32(E) < uint32(c) {
		goto z
	}
A:
	ba = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[b0].(func(*base.Module, int32, int32, int32, int32))(m, ba, ba, b+12, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc - o - 16
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bb)
	if r != 22730240 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b2 == 4 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b3 | 512
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b4&64 != 0 {
		goto B
	}
	bd = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bd
	goto y
v:
	aj = 1
	Fn9524(m, aj, aj)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		ak = 0
		an = ak
		ao = ah
		ap = ai
		aq = ak
		goto x
	}
a:
	return
w:
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	D = bi
	goto k
z:
	R = c - 1
	at = F + D
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	v = E
	au = ah
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av != 61 {
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if bn != 63 {
		goto c
	}
	aw = c - v
	if aw < 6 {
		goto c
	}
	ax = 2
	w = v + ax
	ay = Fn27941(m, w, 63, aw-ax)
	a = m.M
	if ay == 0 {
		goto c
	}
	if c-ay < 3 {
		goto c
	}
	s = Fn27941(m, w, 63, c-w)
	a = m.M
	if s == 0 {
		goto c
	}
	if uint32(c) <= uint32(s+2) {
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if bo != 63 {
		goto c
	}
	S = Fn9495(m, w, s-w)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn27955(m, S)
	a = m.M
	az = Fn3935(m, S, bq)
	a = m.M
	Fn9438(m, S)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if az == 0 {
		goto c
	}
	j = s + 3
	if uint32(c-j) < 2 {
		goto g
	}
	G = j
E:
	if uint32(c-2) < uint32(G) {
		goto g
	}
	H = Fn27941(m, G, 63, R-G)
	a = m.M
	if H == 0 {
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if bs != 61 {
		G = H + 1
		goto E
	}
	e = H
m:
	h = Fn9485(m, e-j)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = h
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch aB - 66 {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto F
	case 15:
		goto o
	default:
	}
	switch aB - 98 {
	case 0:
		goto n
	default:
	case 15:
		goto o
	}
F:
	Fn9438(m, h)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
c:
	if au&1 != 0 {
		goto G
	}
H:
	switch av - 10 {
	case 0, 3:
		goto I
	default:
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = aY + 1
	if uint32(c) <= uint32(ab) {
		L = ab
		goto h
	}
	B = ab
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch aZ - 10 {
	case 0, 3:
		L = B
		goto h
	case 1, 2:
		goto K
	default:
	}
	if aZ == 61 {
		L = B
		goto h
	}
K:
	ac = B + 1
	if uint32(ac) < uint32(c) {
		B = ac
		goto J
	}
	L = ac
h:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = L - aY
L:
	a0 = b + 48
	bN = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+44, b+572, a0, 128, b+40)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[bP].(func(*base.Module, int32, int32, int32, int32))(m, a0, bN, b+12, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if bR != 0 {
		goto L
	}
I:
	C = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(c) <= uint32(q) {
		d = q
		f = C
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch bS - 10 {
	case 0, 3:
		goto M
	default:
		d = q
		f = C
	}
b:
	if uint32(d) < uint32(c) {
		v = d
		au = f
		goto D
	}
	goto A
i:
	Fn9438(m, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	u = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	ae = 0
	if uint32(c) <= uint32(u) {
		d = u
		f = ae
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	a5 = bY - 9
	if 23 < uint32(a5) {
		d = u
		f = ae
		goto b
	}
	if int32(1)<<(uint(a5)%32)&8388627 == 0 {
		d = u
		f = ae
		goto b
	}
	O = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	af = 1
	if uint32(c) <= uint32(O) {
		d = O
		f = af
		goto b
	}
	a6 = at + 13 - e
	P = O
N:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a7 = bZ - 9
	if 23 < uint32(a7) {
		goto p
	}
	if int32(1)<<(uint(a7)%32)&8388627 == 0 {
		goto p
	}
	a8 = 1
	ag = P + a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	a9 = a6 - a8
	if a9 != 0 {
		a6 = a9
		P = ag
		goto N
	}
	d = ag
	f = af
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = h
	goto i
g:
	if uint32(c) <= uint32(j) {
		e = c
		goto m
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bt == 63 {
		goto O
	}
	aA = c
P:
	e = aA
	goto m
O:
	aA = R
	goto P
e:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = A - h
	if A == h {
		goto i
	}
Q:
	aX = b + 48
	bE = *(*int32)(unsafe.Add(a, uint32(az)+32))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+572, b+568, aX, 128, b+40)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[bH].(func(*base.Module, int32, int32, int32, int32))(m, aX, bF, b+12, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if bJ != 0 {
		goto Q
	}
	goto i
n:
	if uint32(e) <= uint32(j) {
		goto q
	}
	aL = 0
	k = h
	Y = j
	x = aL
	y = aL
R:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = l - 9
	if int32(1)<<(uint(aM)%32)&8388627 != 0 {
		goto S
	}
	aN = 0
T:
	if aN != 0 {
		g = k
		n = x
		t = y
		goto f
	}
	if l == 61 {
		g = k
		n = x
		t = y
		goto f
	}
	aO = l - 65
	if uint32(aO&255) < 26 {
		z = aO
		goto d
	}
	if uint32((l-97)&255) <= 25 {
		goto U
	}
	if uint32((l-48)&255) <= 9 {
		goto V
	}
	switch l - 43 {
	case 0:
		z = 62
		goto d
	default:
	case 4:
		goto W
	}
	bx = 63
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bx)
	g = k + 1
	n = x
	t = y
f:
	aU = Y + 1
	if aU != e {
		k = g
		Y = aU
		x = n
		y = t
		goto R
	}
	switch t - 12 {
	case 0:
		goto X
	default:
		A = g
		goto e
	case 6:
		goto Y
	}
o:
	if uint32(e) <= uint32(j) {
		goto q
	}
	i = h
	p = j
Z:
	I = p + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T != 61 {
		goto aa
	}
	if e-I < 2 {
		V = I
		goto j
	}
	U = p + 3
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aE)+uint32(_consts[10]))))
	if aF < 0 {
		goto r
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(aD)+uint32(_consts[10]))))
	if aG < 0 {
		goto r
	}
	aH = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aH
	bw = aG&15 | aF<<4
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bw)
	W = U
	X = aH
s:
	J = X
	K = W
t:
	if uint32(K) < uint32(e) {
		i = J
		p = K
		goto Z
	}
	A = J
	goto e
j:
	aK = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aK
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	W = V
	X = aK
	goto s
aa:
	if T != 95 {
		V = I
		goto j
	}
	aC = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aC
	bv = 32
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bv)
	W = I
	X = aC
	goto s
r:
	aI = p + 2
	switch aE - 10 {
	case 0:
		J = i
		K = aI
		goto t
	default:
		V = U
		goto j
	case 3:
	}
	if aD == 10 {
		goto ab
	}
	aJ = aI
ac:
	J = i
	K = aJ
	goto t
ab:
	aJ = U
	goto ac
S:
	aN = base.B2i32(uint32(aM) <= 23)
	goto T
d:
	aP = 6
	Z = x << (uint(aP) % 32)
	aQ = Z | z&255
	aR = y + aP
	if aR != 24 {
		g = k
		n = aQ
		t = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = k + 1
	by = int32(uint32(Z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(by)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+572))
	bz = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bz)
	aS = aa + 2
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aS
	*(*uint8)(unsafe.Add(a, uint32(aa)+1)) = uint8(aQ)
	aT = 0
	g = aS
	n = aT
	t = aT
	goto f
U:
	z = l - 71
	goto d
V:
	z = l + 4
	goto d
W:
	z = 63
	goto d
Y:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g + aV
	bC = int32(uint32(n) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bC)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+572))
	bD = int32(uint32(n) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bD)
	A = aW + aV
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g + 1
	bA = int32(uint32(n) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+572))
	A = bB
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 32
	bL = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, b+48, 1, b+12, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto H
M:
	ad = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if uint32(c) <= uint32(ad) {
		goto ad
	}
	N = q + 2
	a1 = at + 15 - q
ae:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(N-1))))
	a2 = bT - 9
	if 23 < uint32(a2) {
		goto u
	}
	if int32(1)<<(uint(a2)%32)&8388627 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	a3 = 1
	a4 = a1 - a3
	if a4 != 0 {
		N = N + a3
		a1 = a4
		goto ae
	}
	d = c
	f = C
	goto b
ad:
	d = ad
	f = C
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 32
	bU = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[bU].(func(*base.Module, int32, int32, int32, int32))(m, b+48, 1, b+12, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = bW
	f = C
	goto b
af:
	d = P
	f = af
	goto b
p:
	goto af
B:
	bd = 6
	goto C
}
func Fn5218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, bC, e, bD, bE, c, bF, bG, bH, bI, bJ, bK, am, bL, b, G int32
	var an, bM, H, bN, bO, ao, ap, bP, f, bQ, s, I, aq, ar, as, bR int32
	var at, au, av, aw, ax, ay, az, bS, bT, d, o, aA, aB, aC, J, K int32
	var aD, bU, aE, bV, aF, L, aG, N, bW, O, aH, aI, P, Q, aJ, bX int32
	var aK, bY, aL, R, aM, S, bZ, aN, y, aO, T, U, aP, b0, aQ, b1 int32
	var aR, V, aS, W, b2, aT, b3, b4, aU, aV, b5, aW, b6, b7, z, b8 int32
	var b9, X, aX, aY, ca, cb, t, aZ, a0, a1, cc, Y, a2, u, cd, ce int32
	var cf, cg, j, ch, a3, ci, a4, cj, a5, ck, a6, Z, aa, a7, cl, a8 int32
	var cm, a9, ab, ba, ac, cn, co, cp, v, cq, cr, cs, ct, k, cu, bb int32
	var cv, bc, cw, cx, cy, cz, bd, be, cA, bf, cB, cC, ad, ae, bg, cD int32
	var bh, n, bi, cE, cF, A, bj, bk, cG, B, cH, cI, w, cJ, cK, cL int32
	var cM, l, cN, bl, cO, bm, cP, bn, cQ, bo, cR, cS, cT, cU, cV, g int32
	var h, cW, cX, af, p, C, cY, bp, cZ, bq, c0, c1, c2, br, ag, c3 int32
	var c4, c5, c6, bs, c7, c8, c9, D, da, bt, bu, ah, q, ai, x, bv int32
	var aj, bw, bx, E, F, by, bz, db, dc, dd, ak, de, df, r, dg, dh int32
	var bA, di, al, dj, bB, dk int32
	_, _ = bG, c8
	i = 0
	bC = m.G0
	e = bC - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bD == 8 {
		goto z
	}
A:
	bF = *(*int32)(unsafe.Add(a, _consts[11]))
	bG = Fn9980(m, bF, 8413189, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = e + 16
	return
C:
	am = 4
	bL = m.G0
	b = bL - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-am) <= 4294967292 {
		goto D
	}
	H = l0 + 48
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bN == 6 {
		goto E
	}
	ao = 1
	ap = Fn9542(m, H, ao)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if ap != 0 {
		f = ap
		goto j
	}
	at = ao
	au = H
	av = 4
F:
	aw = 9
	ax = av
	ay = at
	az = au
G:
	Fn9525(m, aw, ay, 0, ax, az)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	af = -1
k:
	m.G0 = b + 32
	if af == -1 {
		goto H
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if cY&2 != 0 {
		goto I
	}
	c3 = Fn5446(m, c, C, p)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if 0 <= c3 {
		goto l
	}
	Fn9438(m, C)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	bI = Fn5545(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 <= bI {
		goto C
	}
	Fn5012(m, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto B
z:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(bE-8)))
	if c != 0 {
		goto J
	}
	goto A
a:
	return
d:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aA == 9 {
		goto K
	}
	O = aA
L:
	if O == 7 {
		goto M
	}
	aN = O
N:
	if aN != 3 {
		goto g
	}
	y = f + 16
	aO = 9028331
	if y == aO {
		goto O
	}
	T = y
	U = aO
	aP = 3
P:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[12]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[12]))))
	if aQ == aR {
		goto Q
	}
	W = aQ - aR
m:
	if W == 0 {
		goto R
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ck != 3 {
		goto g
	}
	a6 = 9027697
	if y == a6 {
		goto S
	}
	Z = y
	aa = a6
	a7 = 3
T:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[12]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[12]))))
	if a8 == a9 {
		goto U
	}
	ac = a8 - a9
n:
	if ac != 0 {
		goto g
	}
	if o == 0 {
		goto o
	}
	if d == 0 {
		goto o
	}
	Fn5440(m, b+16, 3, 9097804, 6)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn5441(m, b+16, 9027697, 3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cp == 6 {
		goto V
	}
	cs = Fn11646(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	k = cs
p:
	Fn5479(m, b+16, k)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bb&64 != 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	bc = cv - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto h
	}
	if bb&128 != 0 {
		goto W
	}
	Fn9438(m, k)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
h:
	Fn5479(m, b+16, o)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
X:
	g = 0
	h = 3820
c:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e+am))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	af = g
	goto k
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	d = s
	o = bT
	goto d
D:
	an = 1
	Fn9524(m, an, 3)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aw = an
	ax = i
	ay = i
	az = i
	goto G
j:
	if G == 1 {
		d = i
		o = i
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bQ != 1 {
		goto Z
	}
	s = 0
aa:
	if G != 3 {
		d = s
		o = i
		goto d
	}
	I = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 6 {
		goto Y
	}
	if aq == 1 {
		d = s
		o = i
		goto d
	}
	ar = 3
	as = Fn9542(m, I, ar)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if as != 0 {
		d = s
		o = as
		goto d
	}
	at = ar
	au = I
	av = 5
	goto F
E:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	f = bO
	goto j
Z:
	s = l0 - -64
	goto aa
q:
	g = -1
	h = 4159
	goto c
r:
	Fn5440(m, b+16, 1, 9097804, 6)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn5479(m, b+16, f)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto X
K:
	aB = f + 16
	aC = 9029281
	if aB == aC {
		goto ab
	}
	J = aB
	K = aC
	aD = 9
ac:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[12]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[12]))))
	if aE == aF {
		goto ad
	}
	N = aE - aF
s:
	if N == 0 {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = bW
	goto L
ab:
	N = 0
	goto s
ae:
	N = 0
	goto s
ad:
	L = 1
	aG = aD - L
	if aG != 0 {
		J = J + L
		K = K + L
		aD = aG
		goto ac
	}
	goto ae
af:
	bo = 0
	Fn8924(m, bo, 2, 8539189, bo)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	g = -1
	h = ad
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 16
	Fn8924(m, 0, 2, 9262861, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	af = -1
	goto k
M:
	aH = f + 16
	aI = 9104052
	if aH == aI {
		goto ag
	}
	P = aH
	Q = aI
	aJ = 7
ah:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[12]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[12]))))
	if aK == aL {
		goto ai
	}
	S = aK - aL
t:
	if S == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = bZ
	goto N
ag:
	S = 0
	goto t
aj:
	S = 0
	goto t
ai:
	R = 1
	aM = aJ - R
	if aM != 0 {
		P = P + R
		Q = Q + R
		aJ = aM
		goto ah
	}
	goto aj
O:
	W = 0
	goto m
ak:
	W = 0
	goto m
Q:
	V = 1
	aS = aP - V
	if aS != 0 {
		T = T + V
		U = U + V
		aP = aS
		goto P
	}
	goto ak
R:
	if d == 0 {
		goto al
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch b2 - 6 {
	case 0:
		aW = 2
		goto u
	case 1:
		goto am
	default:
	}
al:
	aT = 0
	Fn8924(m, aT, 2, 9028283, aT)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto q
u:
	Fn5440(m, b+16, aW, 9097804, 6)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn5441(m, b+16, 9028331, 3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b8 == 6 {
		goto an
	}
	X = 0
	aX = 4159
	aY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aY == X {
		g = X
		h = aX
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	t = cb
	aZ = aY
ao:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	switch a0 {
	case 0:
		goto e
	default:
		Y = t
		a2 = a0
	case 10:
		goto ap
	}
aq:
	if a2&255 == 6 {
		goto ar
	}
	cf = Fn11646(m, Y)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	j = cf
v:
	Fn5479(m, b+16, j)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a3&64 != 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = ci - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto e
	}
	if a3&128 != 0 {
		goto as
	}
	Fn9438(m, j)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
e:
	a5 = aZ - 1
	if a5 != 0 {
		t = t + (ca<<1&8 ^ 24)
		aZ = a5
		goto ao
	}
	g = X
	h = aX
	goto c
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+24))
	if aU != 0 {
		aW = aU + 1
		goto u
	}
	aV = 0
	Fn8924(m, aV, 2, 9028242, aV)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto q
an:
	Fn5479(m, b+16, z)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	g = 0
	h = 4159
	goto c
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	Y = a1 + 8
	a2 = cc
	goto aq
ar:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cd&64 != 0 {
		j = u
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ce + 1
	j = u
	goto v
as:
	Fn27978(m, j)
	a = m.M
	goto e
S:
	ac = 0
	goto n
at:
	ac = 0
	goto n
U:
	ab = 1
	ba = a7 - ab
	if ba != 0 {
		Z = Z + ab
		aa = aa + ab
		a7 = ba
		goto T
	}
	goto at
o:
	if d == 0 {
		goto w
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cy != 7 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+24))
	if bd != 0 {
		goto au
	}
w:
	be = 0
	Fn8924(m, be, 2, 8539068, be)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = -1
	h = 3820
	goto c
V:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cq&64 != 0 {
		k = v
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cr + 1
	k = v
	goto p
W:
	Fn27978(m, k)
	a = m.M
	goto h
au:
	bf = 1
	Fn5440(m, b+16, bd<<(uint(bf)%32)|bf, 9097804, 6)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn5441(m, b+16, 9027697, 3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ad = 3820
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if bg == 0 {
		goto av
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	bh = 0
	n = cD
	bi = bg
aw:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if cE&4 != 0 {
		goto ax
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	A = cF
	bj = n + 24
ay:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bk == 0 {
		goto f
	}
	if A == 0 {
		goto af
	}
	if bk == 10 {
		goto az
	}
	B = n
aA:
	Fn5479(m, b+16, A)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if cI == 6 {
		goto aB
	}
	cL = Fn11646(m, B)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	l = cL
x:
	Fn5479(m, b+16, l)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bl&64 != 0 {
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = cO - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto f
	}
	if bl&128 != 0 {
		goto aC
	}
	Fn9438(m, l)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
f:
	bn = bi - 1
	if bn != 0 {
		bh = A
		n = bj
		bi = bn
		goto aw
	}
	g = 0
	h = ad
	goto c
av:
	g = 0
	h = ad
	goto c
ax:
	A = bh
	bj = n + 16
	goto ay
az:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	B = cG + 8
	goto aA
aB:
	w = *(*int32)(unsafe.Add(a, uint32(B)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cJ&64 != 0 {
		l = w
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cK + 1
	l = w
	goto x
aC:
	Fn27978(m, l)
	a = m.M
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn9438(m, C)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if bs == 0 {
		goto aD
	}
	if bs&2 != 0 {
		goto y
	}
	D = Fn5458(m, c, e+12)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if D != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if bp != 0 {
		goto aG
	}
aH:
	Fn11741(m, c+136, p)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	br = c1
	ag = c2
aI:
	if p != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p + ag
	goto l
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(p) < uint32(cZ-bq) {
		br = bp
		ag = bq
		goto aI
	}
	goto aH
aJ:
	base.MemoryCopy(m, br+ag, C, p)
	goto aK
aD:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = Fn5485(m, l0, l1, c, 0, c7)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
y:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = Fn5549(m, c)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(ak))) = 3856
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(ak)+4)) = uint8(df)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dg != 10 {
		goto aL
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	if bB&65280 == 0 {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dk + 1
	goto b
aE:
	bt = 9121617
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bu == 0 {
		goto aM
	}
	ah = D + 1
	q = bt
	ai = 6
	x = bu
aN:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if x != bv {
		E = q
		F = x
		goto i
	}
	if bv == 0 {
		E = q
		F = x
		goto i
	}
	if ai == 0 {
		E = q
		F = x
		goto i
	}
	aj = 1
	bw = q + aj
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bx != 0 {
		ah = ah + aj
		q = bw
		ai = ai - aj
		x = bx
		goto aN
	}
	E = bw
	F = 0
i:
	by = E
	bz = F
aO:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	Fn9438(m, D)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bz-db == 0 {
		goto y
	}
	goto aF
aM:
	by = bt
	bz = 0
	goto aO
aL:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if bA&65280 == 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = di + 1
	goto b
}
func Fn5566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, b, f, a9, J, g, K, Z, L, d, h, aa, ab, x, ac, ad int32
	var j, k, y, ae, af, N, l, O, z, ag, P, ah, ai, C, D, aj int32
	var ak, ba, E, bb, bc, bd, be, bf, bg, bh, bi, c, al, bj, bk, bl int32
	var bm, bn, bo, bp, am, an, bq, br, bs, ao, bt, ap, bu, bv, e, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, Q, bF, aq, n, A, bG, bH, ar int32
	var as, at, bI, R, bJ, bK, au, bL, av, bM, bN, aw, bO, bP, bQ, ax int32
	var bR, bS, bT, bU, o, ay, bV, az, bW, p, aA, bX, aB, bY, q, aC int32
	var bZ, aD, b0, r, aE, b1, aF, S, b2, aG, aH, aI, b3, b4, b5, T int32
	var b6, aJ, aK, aL, b7, aM, aN, b8, i, b9, aO, ca, aP, cb, cc, U int32
	var B, cd, aQ, aR, V, s, W, t, X, ce, cf, Y, aS, aT, aU, F int32
	var G, cg, ch, ci, aV, cj, ck, cl, cm, cn, aW, H, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, u, aX, cx, aY, cy, v, aZ, cz, a0, cA, w int32
	var a1, cB, a2, cC, cD, cE, I, a3, cF, cG, a4, a5 int32
	var a6, cH, a7, cI float64
	_ = bq
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	f = Fn9493(m, 1, 28)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	J = l1 + 16
	g = Fn27955(m, J)
	a = m.M
	if 0 < g {
		goto r
	}
s:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cF != 0 {
		a4 = f
		a5 = 0
		goto t
	}
b:
	Fn5567(m, f)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a4 = 0
	a5 = -1
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = b + 144
	return a5
a:
	return 0
r:
	K = 0
u:
	Z = K + 1
	if Z < g {
		goto v
	}
	L = Z
w:
	d = K
x:
	h = d + J
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(base.I32_extend8_s(aa)-9) < 5 {
		goto p
	}
	switch aa&255 - 32 {
	case 0, 12:
		goto p
	default:
	}
	if g <= d {
		goto y
	}
	x = d
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x+J))))
	if uint32(base.I32_extend8_s(ac)-9) < 5 {
		j = x
		goto q
	}
	switch ac&255 - 32 {
	case 0, 12:
		j = x
		goto q
	default:
	}
	ad = x + 1
	if g != ad {
		x = ad
		goto z
	}
	j = g
q:
	if j <= d {
		I = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4680673776000565248
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	y = j - d
	ae = 9156749
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af == 0 {
		goto A
	}
	N = h + 1
	l = ae
	O = 4
	z = af
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != ag {
		C = l
		D = z
		goto j
	}
	if ag == 0 {
		C = l
		D = z
		goto j
	}
	if O == 0 {
		C = l
		D = z
		goto j
	}
	P = 1
	ah = l + P
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ai != 0 {
		N = N + P
		l = ah
		O = O - P
		z = ai
		goto B
	}
	C = ah
	D = 0
j:
	aj = C
	ak = D
C:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak-ba == 0 {
		goto D
	}
	bh = Fn7982(m, h, y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = bh
E:
	if c == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bm == 0 {
		goto k
	}
	bn = Fn11253(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = bp + 16
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an != 0 {
		goto G
	}
	ao = Fn9494(m, am)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = ao
H:
	bu = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[bu].(func(*base.Module, int32, int32, int32))(m, 3, ap, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5561(m, e, 8478587, 6, b+108)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn5558(m, e, 8459962, 10, b+84)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn5561(m, e, 8801388, 8, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn5557(m, e, 8437660, 7, b+96)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn5557(m, e, 8437348, 12, b+88)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn5561(m, e, 8715114, 14, b+76)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn5559(m, e, 8892235, 13, b+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn5559(m, e, 8417330, 6, b+68)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn5563(m, e, 8733714, 4, b - -64, b+60)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Q = Fn11250(m, e, 8701267, 6)
	a = m.M
	if Q == 0 {
		goto I
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if bF == 7 {
		goto J
	}
	aq = 0
K:
	n = aq
L:
	if n == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bG != 10 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)+8))
	at = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	if at&65280 == 0 {
		goto l
	}
	R = as
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ + 1
l:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if bK == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bL - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11795(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aw == 0 {
		goto O
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ <= 0 {
		goto m
	}
P:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_le(a6, float64(0)) == 0 {
		goto Q
	}
m:
	ax = Fn9495(m, h, y)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn8924(m, 0, 2, 9256689, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn9438(m, ax)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ay&64 != 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bV - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto e
	}
	if ay&128 != 0 {
		goto R
	}
	Fn9438(m, o)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aA&64 != 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto f
	}
	if aA&128 != 0 {
		goto S
	}
	Fn9438(m, p)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aC&64 != 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto g
	}
	if aC&128 != 0 {
		goto T
	}
	Fn9438(m, q)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aE&64 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto b
	}
	if aE&128 == 0 {
		goto U
	}
	Fn27978(m, r)
	a = m.M
	goto b
v:
	L = g
	goto w
d:
	a3 = I + 1
	if a3 < g {
		K = a3
		goto u
	}
	goto s
p:
	ab = d + 1
	if L != ab {
		d = ab
		goto x
	}
	I = L
	goto d
y:
	I = d
	goto d
A:
	aj = ae
	ak = 0
	goto C
D:
	E = Fn9495(m, h, y)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	be = Fn7982(m, E, y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn9438(m, E)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = be
	goto E
F:
	al = Fn9495(m, h, y)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn8924(m, 0, 2, 9256689, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn9438(m, al)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 16
	bq = Fn11843(m, b+56, 0, 8563099, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ap = bs
	goto H
I:
	n = 0
	goto L
J:
	aq = Q
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	bH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	if ar&65280 != 0 {
		R = A
		goto N
	}
	goto l
c:
	Fn7980(m, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	I = j
	goto d
V:
	Fn9438(m, w)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
U:
	Fn9438(m, r)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
Q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != 0 {
		goto W
	}
	T = aw + 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	b6 = Fn27955(m, T)
	a = m.M
	aJ = T
	aK = b6
	aL = 0
	a7 = a6
X:
	cI = *(*float64)(unsafe.Add(a, uint32(b)+88))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		goto Y
	}
	aN = 0
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = Fn5544(m, aJ, aK, aL, a7, cI, b7, aN, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if 0 <= aO {
		goto aa
	}
ab:
	ca = *(*int32)(unsafe.Add(a, _consts[16]))
	aP = Fn11250(m, ca, 8666842, 25)
	a = m.M
	if aP != 0 {
		goto ac
	}
	U = 0
ad:
	if U != 0 {
		goto ae
	}
	B = 0
af:
	if B == 0 {
		goto n
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cd == 0 {
		goto n
	}
	aQ = 8817096
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aR != 0 {
		goto ag
	}
	aU = aQ
ah:
	F = aU
	G = 0
o:
	cg = Fn27806(m, G)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ci = Fn27806(m, ch)
	a = m.M
	if cg-ci == 0 {
		goto n
	}
	aV = 0
	Fn8924(m, aV, 8, 8760295, aV)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = 0
	ck = Fn11410(m, 8713390, 31)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = ck
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if cm == 7 {
		goto ai
	}
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	H = Fn9493(m, 1, 12)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5436(m, i, cs, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if S != 0 {
		goto ak
	}
al:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aX&64 != 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	aY = cx - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto h
	}
	if aX&128 != 0 {
		goto am
	}
	Fn9438(m, u)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aZ&64 != 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = cz - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto i
	}
	if aZ&128 != 0 {
		goto an
	}
	Fn9438(m, v)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if a1&64 != 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = cB - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto c
	}
	if a1&128 == 0 {
		goto V
	}
	Fn27978(m, w)
	a = m.M
	goto c
O:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bO == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bP {
		goto P
	}
	goto m
R:
	Fn27978(m, o)
	a = m.M
	goto e
S:
	Fn27978(m, p)
	a = m.M
	goto f
T:
	Fn27978(m, q)
	a = m.M
	goto g
W:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + aH
	if aG != 0 {
		goto ao
	}
	aI = 8629937
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	b3 = Fn11843(m, b+56, 0, 8561950, b+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+96))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = b5
	aK = b3
	aL = b2
	a7 = cH
	goto X
ao:
	aI = aG + aH
	goto ap
Y:
	aN = aM + 16
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = aO
	goto ab
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	U = cc
	goto ad
ae:
	B = U + 16
	goto af
ag:
	V = B + 1
	s = aQ
	W = 3
	t = aR
aq:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if X == 0 {
		F = s
		G = t
		goto o
	}
	if W == 0 {
		F = s
		G = t
		goto o
	}
	if t != X {
		goto ar
	}
as:
	Y = 1
	aS = s + Y
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aT != 0 {
		V = V + Y
		s = aS
		W = W - Y
		t = aT
		goto aq
	}
	aU = aS
	goto ah
ar:
	ce = Fn27806(m, t)
	a = m.M
	cf = Fn27806(m, X)
	a = m.M
	if ce != cf {
		F = s
		G = t
		goto o
	}
	goto as
ai:
	Fn5543(m, i, b+112)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto aj
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto al
am:
	Fn27978(m, u)
	a = m.M
	goto h
an:
	Fn27978(m, v)
	a = m.M
	goto i
}
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dc, f, e, dd, de, n, df, S, bf, bg, bh, T, U, bi, dg, bj int32
	var dh, bk, V, bl, W, bm, di, X, Y, bn, bo, Z, aa, bp, dj, bq int32
	var dk, br, ab, bs, ac, bt, dl, ad, ae, bu, bv, af, ag, bw, dm, bx int32
	var dn, by, ah, bz, ai, bA, do, aj, ak, bB, bC, al, am, bD, dp, bE int32
	var dq, bF, an, bG, ao, bH, dr, ap, aq, bI, bJ, ar, as, bK, ds, bL int32
	var dt, bM, at, bN, au, bO, du, av, aw, bP, bQ, ax, ay, bR, dv, bS int32
	var dw, bT, az, bU, aA, bV, dx, aB, bW, bX, bY, aC, aD, bZ, dy, b0 int32
	var dz, b1, aE, b2, aF, dA, d, b3, dB, t, aG, b4, dC, dD, aH, aI int32
	var dE, b5, aJ, b6, B, C, dF, b7, dG, dH, b8, aK, b9, aL, D, u int32
	var dI, dJ, dK, dL, dM, dN, dO, E, dP, dQ, aM, o, ca, dR, dS, dT int32
	var dU, p, dV, cb, dW, dX, cc, dY, dZ, d0, d1, d2, b, g, d3, d4 int32
	var d5, q, cd, d6, ce, d7, d8, d9, ea, eb, F, cf, aN, v, cg, ch int32
	var G, ci, cj, aO, ck, H, I, cl, i, w, cm, cn, co, cp, h, x int32
	var cq, cr, cs, J, y, ct, cu, cv, cw, ec, ed, K, ee, cx, k, aP int32
	var ef, cy, cz, cA, aQ, aR, cB, eg, cC, eh, cD, aS, cE, aT, ei, L int32
	var ej, ek, r, el, cF, aU, em, en, cG, c, N, cH, aV, cI, aW, aX int32
	var eo, ep, cJ, cK, eq, aY, cL, er, es, aZ, a0, et, cM, a1, cN, O int32
	var P, eu, cO, ev, ew, cP, a2, cQ, a3, Q, z, ex, ey, A, cR, ez int32
	var eA, eB, eC, cS, j, cT, eD, eE, eF, eG, R, eH, eI, a4, eJ, a5 int32
	var eK, eL, a6, cU, l, eM, cV, cW, cX, a7, a8, cY, eN, cZ, eO, c0 int32
	var a9, c1, ba, eP, eQ, c2, eR, c3, eS, c4, bb, c5, eT, eU, s, c6 int32
	var eV, c7, eW, eX, bc, c8, eY, eZ, e0, e1, bd, e2, be, c9, da, e3 int32
	var db int32
	_, _, _, _, _, _ = dC, dP, d4, ej, er, eH
	dc = m.G0
	f = dc - 48
	m.G0 = f
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	n = de & 128
	switch l3 - 1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
b:
	m.G0 = f + 48
	return
g:
	ee = *(*int32)(unsafe.Add(a, _consts[17]))
	cx = *(*int32)(unsafe.Add(a, uint32(ee)+264))
	k = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if k == ef {
		goto I
	}
	L = aP
J:
	ej = base.B2i32(n != 0)
	ek = m.G0
	r = ek - 16
	m.G0 = r
	el = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cF = el & -8
	aU = cF + 24
	if 32769 <= uint32(aU) {
		goto K
	}
	cG = r - (cF+39)&-16
	m.G0 = cG
	c = cG
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	cH = 16
	aV = c + cH
	cI = L + cH
	if N != 0 {
		goto M
	}
N:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+N))) = uint8(eq)
	aY = l4 + 12
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cL == 0 {
		goto O
	}
	aZ = cL
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	et = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(a0+(et|aZ)<<2)))
	if cM == -1 {
		goto Q
	}
	a1 = cM + a0
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if cN == c {
		a3 = a1
		goto n
	}
	O = a1
	P = cN
R:
	eu = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if eu != aZ {
		goto h
	}
	if P == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cO != ev {
		goto h
	}
	ew = Fn27942(m, P+16, c+16, cO)
	a = m.M
	if ew == 0 {
		a3 = O
		goto n
	}
h:
	cP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cP == -1 {
		goto S
	}
	a2 = cP + a0
	cQ = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if cQ != c {
		O = a2
		P = cQ
		goto R
	}
	a3 = a2
n:
	Q = a3
o:
	if Q != 0 {
		goto T
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = A&-8 + 24
	if n != 0 {
		goto U
	}
	eB = Fn9485(m, cR)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cS = 22
	j = eB
V:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	cT = j + 16
	if A != 0 {
		goto W
	}
X:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(cT+A))) = uint8(eD)
	if n != 0 {
		goto Y
	}
	R = j
Z:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	eH = Fn11284(m, aY, R, r)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	a4 = R
p:
	if 32769 <= uint32(aU) {
		goto aa
	}
ab:
	m.G0 = r + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a5 == eK {
		goto ac
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = a5
	c9 = eL
ad:
	da = be + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = da
	e3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = da
	db = c9 + be<<3
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(db))) = a4
	goto b
c:
	ed = *(*int32)(unsafe.Add(a, _consts[18]))
	K = ed
	goto g
i:
	ec = *(*int32)(unsafe.Add(a, _consts[19]))
	K = ec
	goto g
H:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 65536 <= uint32(ca) {
		goto ae
	}
	if n != 0 {
		goto af
	}
	d1 = Fn9460(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	b = o
	g = d1
ag:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	d4 = Fn11285(m, d3, b, f+32)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if q == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cd&64 != 0 {
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	ce = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto d
	}
	if cd&128 != 0 {
		goto ah
	}
	Fn9438(m, q)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
d:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d8&64 == 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = b
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ea&64 == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cf
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN != 0 {
		goto am
	}
	aO = F
an:
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aO)
	ck = 16
	H = aO & 255
	I = F
ao:
	cl = g + ck + I<<1
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) <= uint32(H) {
		h = H
		goto q
	}
	w = H
ap:
	cm = b + w
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm+16))))
	if cn == 42 {
		goto e
	}
	if cn == 63 {
		goto e
	}
	if uint32(i) <= uint32(w+1) {
		goto e
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cm+17))))
	if co == 63 {
		goto e
	}
	if co != 42 {
		h = w
		goto q
	}
e:
	cp = w + 1
	if i != cp {
		w = cp
		goto ap
	}
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(i)
	cs = i
aq:
	J = cs
	y = i
j:
	ct = 255
	cu = y - J&65535
	if uint32(ct) <= uint32(cu) {
		goto ar
	}
	cv = cu
as:
	*(*uint8)(unsafe.Add(a, uint32(I+(g+26)))) = uint8(cv)
	cw = I + 1
	if cw != 5 {
		H = y
		I = cw
		goto ao
	}
	goto b
G:
	if l1 == 0 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if df == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bf == 2 {
		goto at
	}
	X = bf
	Y = S
au:
	if X == 3 {
		goto av
	}
	ad = X
	ae = Y
aw:
	if ad == 4 {
		goto ax
	}
	aj = ad
	ak = ae
ay:
	if aj == 2 {
		goto az
	}
	ap = aj
	aq = ak
aA:
	if ap == 3 {
		goto aB
	}
	av = ap
	aw = aq
aC:
	if av == 4 {
		goto aD
	}
	aB = aw
	bW = av
aE:
	if bW == 5 {
		goto aF
	}
	d = aB
aG:
	b3 = 0
	dB = m.G0
	t = dB - 16
	m.G0 = t
	aG = l4 + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 == b3 {
		goto aH
	}
	aH = b4
aI:
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aI+(dE|aH)<<2)))
	if b5 == -1 {
		goto aJ
	}
	aJ = b5 + aI
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if b6 == d {
		aL = aJ
		goto r
	}
	B = aJ
	C = b6
aK:
	dF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if dF != aH {
		goto k
	}
	if C == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b7 != dG {
		goto k
	}
	dH = Fn27942(m, C+16, d+16, b7)
	a = m.M
	if dH == 0 {
		aL = B
		goto r
	}
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if b8 == -1 {
		goto aL
	}
	aK = b8 + aI
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if b9 != d {
		B = aK
		C = b9
		goto aK
	}
	aL = aK
r:
	D = aL
s:
	if D != 0 {
		goto aM
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dK&64 == 0 {
		goto aN
	}
aO:
	if n != b3 {
		goto aP
	}
	E = d
aQ:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	dP = Fn11284(m, aG, E, t)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aM = E
t:
	m.G0 = t + 16
	K = aM
	goto g
at:
	bg = S + 16
	bh = 8673057
	if bg == bh {
		goto aR
	}
	T = bg
	U = bh
	bi = 2
aS:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[12]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[12]))))
	if bj == bk {
		goto aT
	}
	W = bj - bk
u:
	if W == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	X = di
	Y = bm
	goto au
aR:
	W = 0
	goto u
aU:
	W = 0
	goto u
aT:
	V = 1
	bl = bi - V
	if bl != 0 {
		T = T + V
		U = U + V
		bi = bl
		goto aS
	}
	goto aU
av:
	bn = Y + 16
	bo = 8537793
	if bn == bo {
		goto aV
	}
	Z = bn
	aa = bo
	bp = 3
aW:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[12]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[12]))))
	if bq == br {
		goto aX
	}
	ac = bq - br
v:
	if ac == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ad = dl
	ae = bt
	goto aw
aV:
	ac = 0
	goto v
aY:
	ac = 0
	goto v
aX:
	ab = 1
	bs = bp - ab
	if bs != 0 {
		Z = Z + ab
		aa = aa + ab
		bp = bs
		goto aW
	}
	goto aY
ax:
	bu = ae + 16
	bv = 8779819
	if bu == bv {
		goto aZ
	}
	af = bu
	ag = bv
	bw = 4
a0:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[12]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[12]))))
	if bx == by {
		goto a1
	}
	ai = bx - by
w:
	if ai == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aj = do
	ak = bA
	goto ay
aZ:
	ai = 0
	goto w
a2:
	ai = 0
	goto w
a1:
	ah = 1
	bz = bw - ah
	if bz != 0 {
		af = af + ah
		ag = ag + ah
		bw = bz
		goto a0
	}
	goto a2
az:
	bB = ak + 16
	bC = 8633733
	if bB == bC {
		goto a3
	}
	al = bB
	am = bC
	bD = 2
a4:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[12]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[12]))))
	if bE == bF {
		goto a5
	}
	ao = bE - bF
x:
	if ao == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ap = dr
	aq = bH
	goto aA
a3:
	ao = 0
	goto x
a6:
	ao = 0
	goto x
a5:
	an = 1
	bG = bD - an
	if bG != 0 {
		al = al + an
		am = am + an
		bD = bG
		goto a4
	}
	goto a6
aB:
	bI = aq + 16
	bJ = 8770542
	if bI == bJ {
		goto a7
	}
	ar = bI
	as = bJ
	bK = 3
a8:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+uint32(_consts[12]))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[12]))))
	if bL == bM {
		goto a9
	}
	au = bL - bM
y:
	if au == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	av = du
	aw = bO
	goto aC
a7:
	au = 0
	goto y
ba:
	au = 0
	goto y
a9:
	at = 1
	bN = bK - at
	if bN != 0 {
		ar = ar + at
		as = as + at
		bK = bN
		goto a8
	}
	goto ba
aD:
	bP = aw + 16
	bQ = 8817096
	if bP == bQ {
		goto bb
	}
	ax = bP
	ay = bQ
	bR = 4
bc:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[12]))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[12]))))
	if bS == bT {
		goto bd
	}
	aA = bS - bT
z:
	if aA == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aB = bV
	bW = dx
	goto aE
bb:
	aA = 0
	goto z
be:
	aA = 0
	goto z
bd:
	az = 1
	bU = bR - az
	if bU != 0 {
		ax = ax + az
		ay = ay + az
		bR = bU
		goto bc
	}
	goto be
aF:
	bX = aB + 16
	bY = 8799752
	if bX == bY {
		goto bf
	}
	aC = bX
	aD = bY
	bZ = 5
bg:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[12]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[12]))))
	if b0 == b1 {
		goto bh
	}
	aF = b0 - b1
A:
	if aF == 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = dA
	goto aG
bf:
	aF = 0
	goto A
bi:
	aF = 0
	goto A
bh:
	aE = 1
	b2 = bZ - aE
	if b2 != 0 {
		aC = aC + aE
		aD = aD + aE
		bZ = b2
		goto bg
	}
	goto bi
aH:
	dC = Fn11765(m, d)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = dD
	goto aI
aJ:
	D = 0
	goto s
aL:
	D = 0
	goto s
aM:
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dI&64 != 0 {
		aM = u
		goto t
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dJ + 1
	aM = u
	goto t
aN:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
	goto aO
aP:
	dM = *(*int32)(unsafe.Add(a, _consts[20]))
	dN = m.T0[dM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dO = m.ExcPending
	if dO == 0 {
		E = dN
		goto aQ
	}
a:
	return
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ca
	Fn8924(m, 0, 2, 8875632, f+16)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
af:
	dS = *(*int32)(unsafe.Add(a, _consts[20]))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dT&64 == 0 {
		goto bj
	}
bk:
	p = m.T0[dS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cb&64 != 0 {
		goto bl
	}
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	cc = dX - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto l
	}
	if cb&128 != 0 {
		goto bm
	}
	Fn9438(m, p)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
l:
	dZ = Fn9436(m, 32)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b = p
	g = dZ
	goto ag
bj:
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = dU + 1
	goto bk
bl:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dW)
	goto l
bm:
	Fn27978(m, p)
	a = m.M
	goto l
ah:
	Fn27978(m, q)
	a = m.M
	goto d
ai:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d9 + 1
	goto aj
ak:
	eb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb + 1
	goto al
am:
	v = F
bn:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v+(b+16)))))
	if cg == 42 {
		G = v
		goto B
	}
	if cg == 63 {
		G = v
		goto B
	}
	ch = v + 1
	if aN != ch {
		v = ch
		goto bn
	}
	G = aN
B:
	ci = 255
	if uint32(ci) <= uint32(G) {
		goto bo
	}
	cj = G
bp:
	aO = cj
	goto an
bo:
	cj = ci
	goto bp
q:
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(h)
	if uint32(i) <= uint32(h) {
		J = h
		y = h
		goto j
	}
	x = h
bq:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(x+(b+ck)))))
	if cq == 42 {
		J = h
		y = x
		goto j
	}
	if cq == 63 {
		J = h
		y = x
		goto j
	}
	cr = x + 1
	if i != cr {
		x = cr
		goto bq
	}
	cs = h
	goto aq
ar:
	cv = ct
	goto as
ac:
	bc = a5 << 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bc
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		goto br
	}
	e0 = Fn9490(m, c8, 8, bc, 0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	bd = e0
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bd
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = e2
	c9 = bd
	goto ad
bt:
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a6 == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if l != eM {
		goto m
	}
	cV = 16
	cW = a6 + cV
	cX = cU + cV
	if cW == cX {
		goto bu
	}
	if l == 0 {
		goto C
	}
	a7 = cW
	a8 = cX
	cY = l
bv:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[12]))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[12]))))
	if cZ == c0 {
		goto bw
	}
	ba = cZ - c0
D:
	if ba != 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	eQ = *(*int32)(unsafe.Add(a, _consts[16]))
	c2 = Fn11250(m, eQ, 8630850, 8)
	a = m.M
	if c2 != 0 {
		goto bx
	}
	bb = 0
by:
	if bb != 0 {
		goto bz
	}
	c5 = 0
bA:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(f))) = eP
	Fn11863(m, 16, 9233591, f)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto b
I:
	cy = 16
	cz = aP + cy
	cA = cx + cy
	if cz == cA {
		goto bB
	}
	if k == 0 {
		goto E
	}
	aQ = cz
	aR = cA
	cB = k
bC:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[12]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[12]))))
	if cC == cD {
		goto bD
	}
	aT = cC - cD
F:
	if aT == 0 {
		goto bt
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = ei
	goto J
bB:
	aT = 0
	goto F
E:
	aT = base.B2i32(uint32(k) < uint32(k)) - base.B2i32(uint32(k) < uint32(k))
	goto F
bD:
	aS = 1
	cE = cB - aS
	if cE != 0 {
		aQ = aQ + aS
		aR = aR + aS
		cB = cE
		goto bC
	}
	goto E
K:
	em = Fn9485(m, aU)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	c = em
	goto L
M:
	aW = cI
	aX = aV
bE:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(ep)
	cJ = 1
	cK = aW + cJ
	if uint32(cK) < uint32(cI+N) {
		aW = cK
		aX = aX + cJ
		goto bE
	}
	goto N
O:
	er = Fn11765(m, c)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = es
	goto P
Q:
	Q = 0
	goto o
S:
	Q = 0
	goto o
T:
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if ex&64 != 0 {
		a4 = z
		goto p
	}
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ey + 1
	a4 = z
	goto p
U:
	ez = Fn9436(m, cR)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cS = 150
	j = ez
	goto V
W:
	base.MemoryCopy(m, cT, aV, A)
	goto X
Y:
	eE = *(*int32)(unsafe.Add(a, _consts[20]))
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	R = eF
	goto Z
aa:
	Fn9438(m, c)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto ab
m:
	eU = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if s == 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c6&64 != 0 {
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)))
	c7 = eV - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		goto f
	}
	if c6&128 != 0 {
		goto bF
	}
	Fn9438(m, s)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
f:
	eX = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = K
	goto b
bu:
	ba = 0
	goto D
C:
	ba = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto D
bw:
	a9 = 1
	c1 = cY - a9
	if c1 != 0 {
		a7 = a7 + a9
		a8 = a8 + a9
		cY = c1
		goto bv
	}
	goto C
bx:
	eR = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(eR+20)))
	eS = *(*int32)(unsafe.Add(a, _consts[18]))
	if c3 != 0 {
		goto bG
	}
	c4 = eS
bH:
	bb = c4
	goto by
bG:
	c4 = c3
	goto bH
bz:
	c5 = bb + 16
	goto bA
bF:
	Fn27978(m, s)
	a = m.M
	goto f
br:
	eY = Fn9491(m, c8, 8, bc, 0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bd = eY
	goto bs
}
func Fn7403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b5, c, aR, aS, b6, S, b7, aT, aU, b8, aV, T, aW, b9, ca int32
	var aX, aY, aZ, a0, a1, cb, U, V, W, X, cc, Y, a2, a3, cd, ce int32
	var cf, cg, Z, F, d, u, v, e, t, g, s, j, C, ch, y, b int32
	var ci, cj, ck, cl, cm, a4, cn, a5, co, cp, cq, a6, a7, cr, cs, aa int32
	var ct, cu, cv, cw, a8, cx, cy, cz, cA, cB, cC, ab, as, cD, cE, cF int32
	var cG, z, cH, a9, ba, cI, cJ, cK, D, at, cL, cM, bb, cN, cO, bc int32
	var G, cP, cQ, cR, cS, A, cT, cU, bd, be, cV, cW, cX, B, cY, bf int32
	var cZ, c0, bg, E, f, bh, au, bi, av, H, I, aw, c1, c2, bj, bk int32
	var bl, ac, ad, c3, c4, c5, bm, ax, bn, ay, J, K, az, c6, c7, bo int32
	var bp, bq, ae, af, c8, c9, da, db, aA, dc, dd, L, de, br, aB, bs int32
	var df, dg, bt, bu, bv, aC, dh, di, dj, dk, dl, dm, aD, ag, aE, bw int32
	var aF, N, O, aG, dn, do, bx, by, bz, ah, ai, dp, dq, dr, bA, aH int32
	var bB, aI, P, Q, aJ, ds, dt, bC, bD, bE, aj, ak, du, dv, dw, bF int32
	var dx, aK, dy, dz, R, dA, bG, aL, bH, dB, dC, bI, bJ, bK, aM, dD int32
	var dE, dF, dG, dH, al, am, bL, an, dI, dJ, bM, dK, bN, dL, dM, dN int32
	var w, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ao, ap int32
	var aq, b1, k, h, l, n, i, o, p, q, r, b2, dO, aN, aO, dP int32
	var dQ, aP, b3, ar, b4, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var aQ int64
	_, _ = dS, dX
	x = 0
	b5 = m.G0
	c = b5 - 32
	m.G0 = c
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aR-3) <= 4294967293 {
		goto K
	}
	S = l0 + 48
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b7 != 6 {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if aV != 0 {
		T = aV
		goto q
	}
	aX = 0
M:
	if aR == 1 {
		Y = 8
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aY == 3 {
		Y = 9
		goto e
	}
	aZ = 2
	if aY == aZ {
		goto N
	}
	a0 = l0 - -64
	a1 = Fn9545(m, a0, 2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if a1 != 2 {
		goto O
	}
	U = 9
	V = 2
	W = a0
	X = aZ
j:
	Fn9525(m, U, X, 0, V, W)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
e:
	a2 = 0
	a3 = Fn9264(m, aX+16, 8990680, Y, a2, a2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a3
	if a3 == 0 {
		goto P
	}
	Fn9208(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn11253(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cf
	Z = 0
	F = Z
	d = Z
	u = Z
	v = Z
	e = x
	t = x
	g = x
	s = x
	j = x
Q:
	C = 0
	ch = m.G0
	y = ch - 8208
	m.G0 = y
	base.MemoryFill(m, y, C, int32(8193))
	b = c + 4
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ci == C {
		goto R
	}
	a5 = C
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = Fn9237(m, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		E = C
		goto d
	}
	a6 = 5
	a7 = 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cr != 0 {
		goto T
	}
	aa = a5
U:
	switch aa - 9 {
	case 0, 1, 4:
		goto r
	default:
		G = aa
	case 23:
		E = a6
		goto d
	case 25, 30:
		as = aa
		goto s
	case 38:
		goto t
	case 51:
		f = a7
		goto c
	case 52:
		goto u
	case 53:
		goto v
	}
V:
	if base.B2i32(uint32(G-48) < 10)|base.B2i32(uint32(G|32-97) < 26) == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(G)
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	cQ = Fn9237(m, cP)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		B = G
		goto g
	}
X:
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	A = Fn9241(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if A == 0 {
		goto Y
	}
	if base.B2i32(uint32(A-48) < 10)|base.B2i32(uint32(A|32-97) < 26) == 0 {
		goto Z
	}
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(y+bd))) = uint8(A)
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	if be == 8192 {
		B = A
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	cW = Fn9237(m, cV)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto X
	}
	B = A
g:
	if B == 45 {
		goto w
	}
	if 4294967269 < uint32(B|32-123) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
w:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = Fn9485(m, cY+1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = c0 + 1
	if bg != 0 {
		goto ab
	}
ac:
	f = 6
c:
	m.G0 = y + 8208
	switch f {
	case 0:
		aN = d
		aO = e
		goto ad
	default:
	case 6:
		goto ae
	}
	if F != 4 {
		goto k
	}
	if f != 7 {
		goto k
	}
	if v == 0 {
		goto k
	}
	if u != 0 {
		goto af
	}
	aM = 0
	if t == aM {
		bW = aM
		goto x
	}
	if e != 0 {
		goto ag
	}
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dG = Fn9495(m, dE, dF)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bS = aM
	bT = dG
	bU = 1
ai:
	bV = 1
	k = bV
	h = d
	l = bS
	n = 0
	i = bT
	o = bU
	p = bV
	q = s
	r = j
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b2 != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	if k != 0 {
		F = f
		d = h
		u = l
		v = n
		e = i
		t = o
		g = p
		s = q
		j = r
		goto Q
	}
	aN = h
	aO = i
ad:
	if aO != 0 {
		goto al
	}
am:
	if aN != 0 {
		goto an
	}
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)+100))
	if b3 == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if ar == 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = dR + 1
	dS = Fn9230(m, aP, 3)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn9209(m, ar)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	Fn11497(m, dV)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto f
O:
	Y = base.B2i32(a1 != 0) | 8
	goto e
N:
	Y = 8
	goto e
K:
	aS = 1
	Fn9524(m, aS, 2)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		U = aS
		V = x
		W = x
		X = x
		goto j
	}
a:
	return
q:
	aW = 16
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ca = Fn27955(m, T+aW)
	a = m.M
	if b9 == ca {
		aX = T
		goto M
	}
	U = 9
	V = aW
	W = S
	X = 1
	goto j
L:
	aT = 1
	aU = Fn9542(m, S, aT)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aU != 0 {
		T = aU
		goto q
	}
	U = 9
	V = 16
	W = S
	X = aT
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
d:
	f = E
	goto c
R:
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = Fn9237(m, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		E = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = Fn9241(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if a4 == 0 {
		E = C
		goto d
	}
	a5 = a4
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = cs
	goto U
l:
	E = 0
	goto d
t:
	f = 3
	goto c
u:
	f = 4
	goto c
v:
	f = 2
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = Fn9237(m, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto ap
	}
aq:
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Fn9241(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if z == 0 {
		goto z
	}
	if as == z {
		D = z
		goto h
	}
	if z&-3 == 60 {
		D = z
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(y+a9))) = uint8(z)
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	if ba == 8192 {
		D = z
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = Fn9237(m, cI)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto aq
	}
	D = z
h:
	if D&-3 != 60 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
z:
	at = 7
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cL == 0 {
		f = at
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = Fn9485(m, cM+1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = cO + 1
	if bc == 0 {
		f = at
		goto c
	}
	base.MemoryCopy(m, bb, y, bc)
	f = at
	goto c
r:
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	cu = Fn9237(m, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = Fn9241(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if a8 == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	cz = Fn9237(m, cy)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cB != 0 {
		goto ar
	}
	ab = a8
as:
	switch ab - 9 {
	case 0, 1, 4:
		goto r
	default:
		G = ab
		goto V
	case 23:
		E = a6
		goto d
	case 25, 30:
		as = ab
		goto s
	case 38:
		goto t
	case 51:
		f = a7
		goto c
	case 52:
		goto u
	case 53:
		goto v
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = cC
	goto as
ap:
	D = as
	goto h
W:
	f = 8
	goto c
Y:
	B = 0
	goto g
Z:
	cU = Fn27941(m, 9158146, A, 5)
	a = m.M
	if cU == 0 {
		B = A
		goto g
	}
	goto aa
ab:
	base.MemoryCopy(m, bf, y, bg)
	goto ac
i:
	b1 = 1
	k = b1
	h = ao
	l = ap
	n = aq
	i = e
	o = t
	p = g
	q = s
	r = b1
	goto b
A:
	ao = 0
	ap = 1
	aq = b0
	goto i
B:
	ao = bY
	ap = 1
	aq = bZ
	goto i
x:
	bX = 0
	k = 1
	h = d
	l = bW
	n = bX
	i = e
	o = bX
	p = g
	q = s
	r = j
	goto b
ae:
	if F == 1 {
		goto at
	}
	if F != 3 {
		goto C
	}
	if s == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = 0
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bn == ax {
		ae = bm
		af = ax
		goto m
	}
	ay = 8948224
	J = bm
	K = bn
au:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if az == 0 {
		goto av
	}
	if K == az {
		goto D
	}
	c6 = Fn27806(m, K)
	a = m.M
	c7 = Fn27806(m, az)
	a = m.M
	if c6 == c7 {
		goto D
	}
	ae = J
	af = K
m:
	c8 = Fn27806(m, af)
	a = m.M
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	da = Fn27806(m, c9)
	a = m.M
	k = base.B2i32(c8-da != 0)
	h = d
	l = u
	n = v
	i = e
	o = t
	p = g
	q = 1
	r = j
	goto b
at:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = 0
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if bi == au {
		ac = bh
		ad = au
		goto n
	}
	av = 8994064
	H = bh
	I = bi
aw:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aw == 0 {
		goto ax
	}
	if I == aw {
		goto E
	}
	c1 = Fn27806(m, I)
	a = m.M
	c2 = Fn27806(m, aw)
	a = m.M
	if c1 == c2 {
		goto E
	}
	ac = H
	ad = I
n:
	c3 = Fn27806(m, ad)
	a = m.M
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c5 = Fn27806(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.B2i32(c3-c5 == 0)
	k = 1
	h = d
	l = u
	n = v
	i = e
	o = t
	p = g
	q = s
	r = j
	goto b
ay:
	ac = bk
	ad = au
	goto n
ax:
	ac = H
	ad = I
	goto n
E:
	bj = 1
	bk = H + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bl != 0 {
		av = av + bj
		H = bk
		I = bl
		goto aw
	}
	goto ay
C:
	if F != 4 {
		goto F
	}
	if v == 0 {
		goto F
	}
	if u != 0 {
		goto az
	}
	aC = 0
	if t == aC {
		bW = aC
		goto x
	}
	if e != 0 {
		goto aA
	}
aB:
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dk = Fn9495(m, di, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bS = aC
	bT = dk
	bU = 1
	goto ai
aC:
	ae = bp
	af = ax
	goto m
av:
	ae = J
	af = K
	goto m
D:
	bo = 1
	bp = J + bo
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bq != 0 {
		ay = ay + bo
		J = bp
		K = bq
		goto au
	}
	goto aC
F:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dm == 0 {
		goto aD
	}
	aD = 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = 0
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if bw == aE {
		ah = ag
		ai = aE
		goto o
	}
	aF = 8826754
	N = ag
	O = bw
aE:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aG == 0 {
		goto aF
	}
	if O == aG {
		goto G
	}
	dn = Fn27806(m, O)
	a = m.M
	do = Fn27806(m, aG)
	a = m.M
	if dn == do {
		goto G
	}
	ah = N
	ai = O
o:
	dp = Fn27806(m, ai)
	a = m.M
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dr = Fn27806(m, dq)
	a = m.M
	if dp-dr == 0 {
		goto aG
	}
	aH = 0
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bB == aH {
		aj = ag
		ak = aH
		goto p
	}
	aI = 8460309
	P = ag
	Q = bB
aH:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aJ == 0 {
		goto aI
	}
	if Q == aJ {
		goto H
	}
	ds = Fn27806(m, Q)
	a = m.M
	dt = Fn27806(m, aJ)
	a = m.M
	if ds == dt {
		goto H
	}
	aj = P
	ak = Q
p:
	du = Fn27806(m, ak)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	dw = Fn27806(m, dv)
	a = m.M
	if du-dw != 0 {
		k = aD
		h = d
		l = u
		n = v
		i = e
		o = t
		p = g
		q = s
		r = j
		goto b
	}
	bF = 1
	k = aD
	h = d
	l = 0
	n = bF
	i = e
	o = bF
	p = g
	q = s
	r = j
	goto b
az:
	if d != 0 {
		goto aJ
	}
aK:
	aA = 0
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = Fn9495(m, dc, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if L == 0 {
		b0 = aA
		goto A
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if br == 0 {
		bY = L
		bZ = aA
		goto B
	}
	aB = L
	bs = br
aL:
	df = Fn27941(m, 9298140, base.I32_extend8_s(bs), 13)
	a = m.M
	if df != 0 {
		goto aM
	}
aN:
	bt = 1
	bu = aB + bt
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if bv != 0 {
		aB = bu
		bs = bv
		goto aL
	}
	ao = L
	ap = bt
	aq = aA
	goto i
aJ:
	Fn9438(m, d)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aK
aM:
	dg = 95
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(dg)
	goto aN
aA:
	Fn9438(m, e)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aB
aD:
	k = 1
	h = d
	l = u
	n = v
	i = e
	o = t
	p = g
	q = s
	r = j
	goto b
aO:
	ah = by
	ai = aE
	goto o
aF:
	ah = N
	ai = O
	goto o
G:
	bx = 1
	by = N + bx
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bz != 0 {
		aF = aF + bx
		N = by
		O = bz
		goto aE
	}
	goto aO
aG:
	bA = 1
	k = aD
	h = d
	l = bA
	n = bA
	i = e
	o = 0
	p = g
	q = s
	r = j
	goto b
aP:
	aj = bD
	ak = aH
	goto p
aI:
	aj = P
	ak = Q
	goto p
H:
	bC = 1
	bD = P + bC
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bE != 0 {
		aI = aI + bC
		P = bD
		Q = bE
		goto aH
	}
	goto aP
k:
	al = 1
	switch f - al {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		k = al
		h = d
		l = u
		n = v
		i = e
		o = t
		p = g
		q = s
		r = j
		goto b
	}
af:
	if d != 0 {
		goto aS
	}
aT:
	aK = 0
	dy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = Fn9495(m, dy, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if R == 0 {
		b0 = aK
		goto A
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bG == 0 {
		bY = R
		bZ = aK
		goto B
	}
	aL = R
	bH = bG
aU:
	dB = Fn27941(m, 9298140, base.I32_extend8_s(bH), 13)
	a = m.M
	if dB != 0 {
		goto aV
	}
aW:
	bI = 1
	bJ = aL + bI
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK != 0 {
		aL = bJ
		bH = bK
		goto aU
	}
	ao = R
	ap = bI
	aq = aK
	goto i
aS:
	Fn9438(m, d)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aT
aV:
	dC = 95
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(dC)
	goto aW
ag:
	Fn9438(m, e)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto ah
I:
	k = al
	h = d
	l = bO
	n = 0
	i = e
	o = bP
	p = bQ
	q = 1
	r = bR
	goto b
aR:
	if j != 0 {
		goto aX
	}
	if g == 0 {
		goto J
	}
aY:
	Fn9438(m, e)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
J:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	k = al
	h = w
	l = w
	n = w
	i = w
	o = w
	p = w
	q = w
	r = w
	goto b
aQ:
	if v == 0 {
		bO = u
		bP = t
		bQ = g
		bR = j
		goto I
	}
	am = 0
	bO = am
	bP = am
	bQ = am
	bR = am
	goto I
aX:
	bL = Fn27955(m, d)
	a = m.M
	if bL != 0 {
		goto aZ
	}
a0:
	dK = Fn27955(m, d)
	a = m.M
	if g != 0 {
		goto a1
	}
	bN = 9355702
a2:
	Fn9577(m, l1, d, dK, bN)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if e != 0 {
		goto aY
	}
	goto J
aZ:
	an = d
a3:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dJ)
	bM = an + 1
	if uint32(bM) < uint32(d+bL) {
		an = bM
		goto a3
	}
	goto a0
a1:
	bN = e
	goto a2
aj:
	Fn9438(m, b2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto ak
al:
	Fn9438(m, aO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto am
an:
	Fn9438(m, aN)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto ao
y:
	dX = Fn9230(m, aP, 3)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn9209(m, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bn, b, bo, al, bp, am, bq, an, F, e, ao, br, ap, bs, aq, bt int32
	var ar, g, as, bu, at, G, au, H, I, bv, av, bw, l, aw, ax, J int32
	var ay, t, K, bx, az, u, by, bz, bA, bB, aA, L, bC, v, aB, bD int32
	var bE, aC, bF, aD, bG, N, w, bH, bI, aE, bJ, O, bK, bL, bM, bN int32
	var bO, aF, bP, n, bQ, x, bR, bS, bT, bU, bV, aG, P, bW, bX, bY int32
	var bZ, b0, aH, b1, b2, b3, b4, b5, b6, o, b7, b8, aI, h, b9, aJ int32
	var Q, aK, R, S, ca, aL, cb, p, T, cc, aM, j, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, U, cn, co, aN, cp, f, q, r, aO, V int32
	var cq, aP, aQ, aR, k, aS, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, c, cC, aT, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, s, y, z, W, X, A, cQ, cR, Y, cS, cT, B, Z, aa, aU int32
	var aV, cU, cV, C, cW, cX, ab, cY, ac, i, ad, aW, ae, cZ, aX, aY int32
	var af, ag, aZ, a0, a1, c0, c1, c2, c3, c4, c5, c6, c7, D, c8, ah int32
	var a2, a3, a4, a5, c9, da, db, a6, dc, E, a7, a8, ai, dd, a9, ba int32
	var bb, bc, bd, be, bf, de, df, bg, dg, bh, bi, bj, dh, bk, di, aj int32
	var dj, ak, dk, d, bl, dl int32
	var bm, dm, dn, do int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bD, bQ, bX, bZ, ch, cl, cv, cE, cG, cI, cK, cM, cW, cZ, c1, c4
	_ = c6
	bn = m.G0
	b = bn - 256
	m.G0 = b
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
	al = Fn11250(m, bo, 8737796, 13)
	a = m.M
	if al != 0 {
		goto x
	}
	F = 0
y:
	if F != 0 {
		goto z
	}
	e = 0
A:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ao
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	ap = Fn11250(m, br, 8745758, 8)
	a = m.M
	if ap == ao {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(bs+20)))
	bt = *(*int32)(unsafe.Add(a, _consts[18]))
	if aq != 0 {
		goto C
	}
	ar = bt
D:
	g = ar
E:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = as
	if g == as {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bu == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, _consts[25]))
	if at != 0 {
		l = at
		goto e
	}
	G = 0
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	if au == G {
		l = G
		goto e
	}
	H = au
F:
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != 0 {
		goto G
	}
H:
	av = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if av != 0 {
		H = av
		goto F
	}
	l = G
e:
	if l != 0 {
		goto I
	}
	aw = 9005694
J:
	ax = *(*int32)(unsafe.Add(a, _consts[27]))
	if ax != -1 {
		v = ax
		goto f
	}
	J = 0
	ay = *(*int32)(unsafe.Add(a, _consts[26]))
	if ay == J {
		v = J
		goto f
	}
	t = ay
K:
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if K != 0 {
		goto L
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if az != 0 {
		t = az
		goto K
	}
	v = J
f:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l1
	if l3 != 0 {
		goto N
	}
	aB = 9355702
O:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	bD = Fn11843(m, b+244, 0, 8570331, b+208)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if l3 == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bF = Fn27950(m, aC, 9350794)
	a = m.M
	aD = bF + aC
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bG != 0 {
		goto P
	}
	N = 0
Q:
	if N == 0 {
		goto o
	}
	w = N
R:
	bH = 32
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bH)
	bI = Fn27950(m, w, 9350794)
	a = m.M
	aE = bI + w
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bJ != 0 {
		goto S
	}
	O = 0
T:
	if O != 0 {
		w = O
		goto R
	}
o:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bK != 6 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(g+20))))
	if bL^1819507059|(bM^26479) != 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bN
	Fn9051(m, b+176)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9438(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
n:
	b6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b6 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	if o != 0 {
		goto V
	}
W:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if b8 != 0 {
		goto X
	}
	aI = 9350794
Y:
	h = aI
Z:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if b9 != 1 {
		f = l3
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if aJ != 0 {
		p = aJ
		goto i
	}
	Q = 0
	aK = *(*int32)(unsafe.Add(a, _consts[26]))
	if aK == Q {
		p = Q
		goto i
	}
	R = aK
aa:
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S != 0 {
		goto ab
	}
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if aL != 0 {
		R = aL
		goto aa
	}
	p = Q
i:
	if p != 0 {
		goto ad
	}
	T = 9005694
ae:
	cc = Fn27955(m, T)
	a = m.M
	aM = 0
	j = Fn7854(m, T, cc, aM, aM)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if l3 == 0 {
		goto q
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ce == 0 {
		goto q
	}
	cf = Fn7737(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j + 16
	ch = Fn11843(m, b+248, 0, 8558624, b+160)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
af:
	U = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cn&64 != 0 {
		f = U
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = co - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		f = U
		goto h
	}
	Fn9438(m, j)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	f = U
h:
	if f == 0 {
		goto j
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if q == 0 {
		goto j
	}
	if q < 33 {
		goto c
	}
	if q == 58 {
		goto c
	}
	if q&255 == 127 {
		goto c
	}
	r = f
	aO = q
ag:
	switch aO & 255 {
	case 0:
		goto j
	default:
		k = 1
	case 10:
		goto ah
	case 13:
		goto ai
	}
d:
	aS = r + k
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	r = aS
	aO = cr
	goto ag
x:
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	bq = *(*int32)(unsafe.Add(a, _consts[18]))
	if am != 0 {
		goto aj
	}
	an = bq
ak:
	F = an
	goto y
aj:
	an = am
	goto ak
z:
	e = F + 16
	goto A
B:
	g = 0
	goto E
C:
	ar = aq
	goto D
al:
	bw = *(*int32)(unsafe.Add(a, uint32(I)+104))
	l = bw
	goto e
G:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bv != 1 {
		goto al
	}
	goto H
I:
	aw = l + 16
	goto J
am:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto an
	}
	bz = *(*int32)(unsafe.Add(a, _consts[28]))
	if bz == 0 {
		goto k
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if bA != 149 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bB != 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[32]))
	if aA != 0 {
		L = aA
		goto r
	}
k:
	L = u
r:
	bC = *(*int32)(unsafe.Add(a, uint32(L)+20))
	v = bC
	goto f
L:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bx != 1 {
		goto am
	}
	goto M
an:
	by = *(*int32)(unsafe.Add(a, uint32(K)+68))
	L = by
	goto r
N:
	aB = l3
	goto O
a:
	return 0
P:
	N = aD
	goto Q
S:
	O = aE
	goto T
p:
	aF = b + 232
	bP = m.G0
	n = bP - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	bm = 1000000000
	bQ = Fn27713(m, 0, bm, n+8)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(n)+8))
	dn = base.I64_div_u_s(dm, bm)
	if aF != 0 {
		goto ao
	}
ap:
	m.G0 = n + 16
	do = *(*int64)(unsafe.Add(a, uint32(b)+232))
	x = Fn121(m, 8875584, 13, do, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 9355080
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x + 16
	bS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bS
	bT = Fn11843(m, b+240, 0, 8559375, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aG = 0
	P = Fn9264(m, g+16, 9004428, 1032, aG, aG)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if P != 0 {
		goto aq
	}
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aH&64 != 0 {
		goto s
	}
	if aH&128 != 0 {
		goto as
	}
	Fn9438(m, x)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn9438(m, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto U
ao:
	*(*int64)(unsafe.Add(a, uint32(aF))) = dn
	goto ap
aq:
	bX = Fn9240(m, P, bV, bT)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn9230(m, P, 3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ar
as:
	Fn27978(m, x)
	a = m.M
	goto s
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bl != 0 {
		goto at
	}
t:
	m.G0 = b + 256
	return d
g:
	d = 0
	goto b
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if b7 != 4 {
		h = 9355080
		goto Z
	}
	goto W
X:
	aI = 9355080
	goto Y
au:
	cb = *(*int32)(unsafe.Add(a, uint32(S)+104))
	p = cb
	goto i
ab:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ca != 1 {
		goto au
	}
	goto ac
ad:
	T = p + 16
	goto ae
q:
	cj = Fn7737(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j + 16
	cl = Fn11843(m, b+248, 0, 8561744, b+144)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto af
c:
	ak = 0
	Fn8924(m, ak, 2, 8615841, ak)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	d = ak
	goto b
j:
	if e == 0 {
		goto g
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cs == 0 {
		goto g
	}
	if l4 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l4 + 16
	cv = Fn11843(m, b+252, 0, 8564537, b+128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cy = Fn12048(m, cx, 8425703)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9438(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	c = cy
aw:
	if c != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bk = 0
	Fn8924(m, bk, 2, 9263368, b)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	d = bk
	goto b
ah:
	aQ = 2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 13 < uint32(aR) {
		k = aQ
		goto d
	}
	if int32(1)<<(uint(aR)%32)&9217 != 0 {
		goto c
	}
	k = aQ
	goto d
ai:
	V = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch cq {
	case 0, 13:
		goto c
	default:
		k = V
		goto d
	case 10:
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if 13 < uint32(aP) {
		k = V
		goto d
	}
	if int32(1)<<(uint(aP)%32)&9217 == 0 {
		k = V
		goto d
	}
	goto c
av:
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	ct = Fn12048(m, e, 8425703)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	c = ct
	goto aw
ay:
	aj = 0
	Fn8924(m, aj, 2, 8473175, aj)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	d = aj
	goto b
ax:
	cC = *(*int32)(unsafe.Add(a, _consts[33]))
	if cC == 2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	cG = Fn27900(m, c, 8559437, b+112)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	cI = Fn27900(m, c, 8559385, b+96)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if f != 0 {
		goto aA
	}
aB:
	cM = Fn27904(m, h, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cO != 2 {
		goto l
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if cP != 26220 {
		goto l
	}
	s = Fn27955(m, l2)
	a = m.M
	if s == 0 {
		goto m
	}
	y = s - 1
	if y != 0 {
		goto aC
	}
aD:
	cW = Fn27904(m, l2, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
m:
	c6 = Fn27904(m, h, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	D = Fn12049(m, c)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if D == -1 {
		goto aE
	}
	E = D & 127
	if uint32(D&65535-1) <= 254 {
		goto aF
	}
	if E != 0 {
		goto ay
	}
	bh = int32(uint32(D) >> 8)
	bi = bh & 255
	if bi == 0 {
		goto u
	}
	if bi == 75 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh & 255
	bj = 0
	Fn8924(m, bj, 2, 8957461, b - -64)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	d = bj
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	aT = 0
	Fn8924(m, aT, 2, 9261053, b+16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn12049(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	d = aT
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cK = Fn27900(m, c, 8559507, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aB
l:
	c4 = Fn27904(m, l2, c)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto m
aG:
	ab = Fn9485(m, s-C+1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ac = ab
	i = 0
aH:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	if uint32(y) <= uint32(i) {
		af = i
		ag = ad
		goto v
	}
	if ad&255 != 13 {
		af = i
		ag = ad
		goto v
	}
	aW = i + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aW))))
	cZ = base.B2i32(ae == 10)
	if ae == 10 {
		goto aI
	}
	aX = i
aJ:
	if ae == 10 {
		goto aK
	}
	aY = 13
aL:
	af = aX
	ag = aY
v:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ag)
	aZ = 1
	a0 = ac + aZ
	a1 = af + aZ
	if uint32(a1) < uint32(s) {
		ac = a0
		i = a1
		goto aH
	}
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(c0)
	c1 = Fn27904(m, ab, c)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9438(m, ab)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto m
aC:
	z = 0
	if s != 2 {
		goto aM
	}
	aa = z
	aU = z
aN:
	aV = l2 + aU
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cU != 13 {
		C = aa
		goto w
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	C = aa + base.B2i32(cV == 10)
w:
	if C != 0 {
		goto aG
	}
	goto aD
aM:
	W = z
	X = z
aO:
	A = l2 + X
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cQ == 13 {
		goto aP
	}
	Y = W
aQ:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	if cS == 13 {
		goto aR
	}
	B = Y
aS:
	Z = X + 2
	if y&-2 != Z {
		W = B
		X = Z
		goto aO
	}
	if y&1 == 0 {
		C = B
		goto w
	}
	aa = B
	aU = Z
	goto aN
aP:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	Y = W + base.B2i32(cR == 10)
	goto aQ
aR:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	B = Y + base.B2i32(cT == 10)
	goto aS
aI:
	aX = aW
	goto aJ
aK:
	aY = 10
	goto aL
aE:
	ah = *(*int32)(unsafe.Add(a, _consts[33]))
	a2 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a2 == 0 {
		goto aT
	}
	a4 = a2
aU:
	if uint32(ah) <= 76 {
		goto aV
	}
	a5 = 0
aW:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[35]))))
	da = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	db = Fn27816(m, c9+24457136, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	a6 = 0
	Fn8924(m, a6, 2, 9233095, b+32)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	d = a6
	goto b
aT:
	a3 = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = a3
	a4 = a3
	goto aU
aV:
	a5 = ah
	goto aW
aF:
	a7 = 23241328
	if 4294967232 <= uint32(E-65) {
		goto aX
	}
	bc = a7
aY:
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	if bd != 0 {
		goto aZ
	}
	be = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = be
	bf = be
a0:
	de = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	df = Fn27816(m, bc, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	bg = 0
	Fn8924(m, bg, 2, 9233061, b+48)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	d = bg
	goto b
aX:
	a8 = E
	ai = a7
a1:
	dd = Fn27955(m, ai)
	a = m.M
	a9 = 1
	ba = dd + ai + a9
	bb = a8 - a9
	if bb != 0 {
		a8 = bb
		ai = ba
		goto a1
	}
	bc = ba
	goto aY
aZ:
	bf = bd
	goto a0
u:
	d = 1
	goto b
at:
	Fn9438(m, bl)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, a8, B, an, ao, a9, ap, C, ba, af, bb, ag, J, bc, aq, K int32
	var bd, h, ar, as, be, at, au, av, bf, D, bg, bh, bi, s, bj, L int32
	var ah, i, bk, n, f, aw, N, bl, ax, O, bm, ay, az, P, bn, aA int32
	var bo, c, bp, bq, br, bs, bt, bu, aB, Q, j, aC, aD, aE, bv, bw int32
	var aF, aG, bx, aH, by, bz, bA, R, aI, aJ, bB, bC, S, bD, bE, t int32
	var bF, ai, b, aj, k, bG, o, aK, T, bH, aL, U, bI, aM, aN, V int32
	var bJ, aO, bK, d, bL, bM, bN, bO, bP, ak, bQ, bR, al, aP, W, bS int32
	var bT, u, bU, X, am, l, bV, p, g, aQ, Y, bW, aR, Z, bX, aS int32
	var aT, aa, bY, aU, bZ, e, b0, b1, b2, b3, b4, b5, q, aV, aW, r int32
	var aX, ab, b6, aY, E, v, b7, b8, w, b9, ca, aZ, a0, F, cb, cc int32
	var cd, ce, ac, cf, cg, ch, ci, a1, cj, x, ck, cl, y, cm, ad, cn int32
	var a2, a3, G, co, cp, ae, cq, H, z, cr, cs, A, ct, cu, a4, a5 int32
	var I, cv, cw, cx, cy, a6 int32
	_, _, _ = ca, cn, cu
	if uint32(l2) <= uint32(l1) {
		goto o
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a8 == 47 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ch)+72)) = 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ci - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto q
	default:
		a6 = l1
	}
r:
	return a6
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7)+72)) = 1
	return l2
e:
	a6 = 0
	goto r
p:
	B = l1 + 1
	if uint32(l2) <= uint32(B) {
		goto s
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch a9 - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto t
	default:
	case 58:
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = aW
	r = B
f:
	if uint32(l2) <= uint32(r) {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = r
v:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b6 != 47 {
		goto w
	}
	aY = 0
	E = ab + 1
	v = Fn8262(m, l0, E, l2, l3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if v == 0 {
		ac = aY
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if w != 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, cc, l3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	ac = aY
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8238(m, cf, l3)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return ac
h:
	ac = l2
	goto i
s:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = ao
	goto h
t:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = B
	h = B
y:
	if uint32(l2) <= uint32(h) {
		goto z
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch ar - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto A
	default:
	}
	switch ar - 58 {
	case 0:
		goto B
	default:
	case 6:
		goto C
	}
z:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = h
	bh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, l3, 4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = s
	if s != 0 {
		goto E
	}
	Fn8267(m, L, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
u:
	ap = l1 + 2
	C = Fn8269(m, l0, ap, l2, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ap
	if uint32(l2) <= uint32(C) {
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bb != 58 {
		r = C
		goto f
	}
	ag = C + 1
	if uint32(l2) <= uint32(ag) {
		K = l2
		goto k
	}
	J = ag
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 9 < uint32((bc-48)&255) {
		K = J
		goto k
	}
	aq = J + 1
	if aq != l2 {
		J = aq
		goto F
	}
	K = l2
k:
	*(*int32)(unsafe.Add(a, uint32(af)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = ag
	r = K
	goto f
a:
	return 0
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = h + 1
	*(*int32)(unsafe.Add(a, uint32(aB)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = h
	if uint32(l2) <= uint32(Q) {
		aP = Q
		goto G
	}
	j = Q
H:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 10 <= uint32(aC-48) {
		goto I
	}
	aF = j + 1
	if aF != l2 {
		j = aF
		goto H
	}
	aP = l2
G:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = aP
	bS = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, l3, 4)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = u
	if u != 0 {
		goto J
	}
	Fn8267(m, X, l3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	q = 0
g:
	if q != 0 {
		r = q
		goto f
	}
	goto e
A:
	as = Fn8270(m, l0, h, l2, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if as != 0 {
		h = as
		goto y
	}
	goto e
C:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = h + 1
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = h
	av = Fn8271(m, l0, au, l2, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if av != 0 {
		r = av
		goto f
	}
	goto e
D:
	Fn8267(m, D, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(L)+16))
	i = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bk = m.G0
	n = bk - 16
	m.G0 = n
	f = 1
	if s == 0 {
		c = f
		goto b
	}
	if ah == 0 {
		c = f
		goto b
	}
	if uint32(i) <= uint32(ah) {
		c = f
		goto b
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(aw)
	N = Fn8242(m, n+12, ah, i)
	a = m.M
	if N == aw {
		c = f
		goto b
	}
	if uint32(i) <= uint32(N) {
		c = f
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bl != 46 {
		c = f
		goto b
	}
	ax = n + 12
	Fn8243(m, ax, s)
	a = m.M
	O = Fn8242(m, ax, N+1, i)
	a = m.M
	if O == 0 {
		c = f
		goto b
	}
	if uint32(i) <= uint32(O) {
		c = f
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bm != 46 {
		c = f
		goto b
	}
	ay = n + 12
	az = 1
	Fn8243(m, ay, s+az)
	a = m.M
	P = Fn8242(m, ay, O+az, i)
	a = m.M
	if P == 0 {
		c = f
		goto b
	}
	if uint32(i) <= uint32(P) {
		c = f
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bn != 46 {
		c = f
		goto b
	}
	aA = n + 12
	Fn8243(m, aA, s+2)
	a = m.M
	bo = Fn8242(m, aA, P+1, i)
	a = m.M
	if bo != i {
		c = f
		goto b
	}
	Fn8243(m, n+12, s+3)
	a = m.M
	c = 0
b:
	m.G0 = n + 16
	if c == 0 {
		r = h
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	br = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[br].(func(*base.Module, int32, int32))(m, l3, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = 0
	r = h
	goto f
j:
	q = al
	goto g
K:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = j
	bD = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bD
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l3, 4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = t
	if t == 0 {
		ak = 0
		goto l
	}
	b = 1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	k = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	bG = m.G0
	o = bG - 16
	m.G0 = o
	if t == 0 {
		d = b
		goto c
	}
	if aj == 0 {
		d = b
		goto c
	}
	if uint32(k) <= uint32(aj) {
		d = b
		goto c
	}
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(aK)
	T = Fn8242(m, o+12, aj, k)
	a = m.M
	if T == aK {
		d = b
		goto c
	}
	if uint32(k) <= uint32(T) {
		d = b
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bH != 46 {
		d = b
		goto c
	}
	aL = o + 12
	Fn8243(m, aL, t)
	a = m.M
	U = Fn8242(m, aL, T+1, k)
	a = m.M
	if U == 0 {
		d = b
		goto c
	}
	if uint32(k) <= uint32(U) {
		d = b
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bI != 46 {
		d = b
		goto c
	}
	aM = o + 12
	aN = 1
	Fn8243(m, aM, t+aN)
	a = m.M
	V = Fn8242(m, aM, U+aN, k)
	a = m.M
	if V == 0 {
		d = b
		goto c
	}
	if uint32(k) <= uint32(V) {
		d = b
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bJ != 46 {
		d = b
		goto c
	}
	aO = o + 12
	Fn8243(m, aO, t+2)
	a = m.M
	bK = Fn8242(m, aO, V+1, k)
	a = m.M
	if bK != k {
		d = b
		goto c
	}
	Fn8243(m, o+12, t+3)
	a = m.M
	d = 0
c:
	m.G0 = o + 16
	if d == 0 {
		ak = b
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[bN].(func(*base.Module, int32, int32))(m, l3, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+24)) = 0
	ak = b
l:
	if ak != 0 {
		al = j
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, bQ, l3)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	al = 0
	goto j
L:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aI
	aJ = j + 1
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
	bB = Fn8271(m, l0, aJ, l2, l3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = bB
	goto g
M:
	aG = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bx)+40)) = aG
	aH = Fn8260(m, l0, j, l2, l3)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aH == 0 {
		al = aG
		goto j
	}
	bz = Fn8274(m, l0, aH, l2, l3)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	q = bz
	goto g
I:
	switch aC - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
	default:
		goto K
	case 4:
		goto M
	case 31:
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = aE
	bv = Fn8274(m, l0, j+1, l2, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	q = bv
	goto g
J:
	am = *(*int32)(unsafe.Add(a, uint32(X)+16))
	l = *(*int32)(unsafe.Add(a, uint32(X)+20))
	bV = m.G0
	p = bV - 16
	m.G0 = p
	g = 1
	if u == 0 {
		e = g
		goto d
	}
	if am == 0 {
		e = g
		goto d
	}
	if uint32(l) <= uint32(am) {
		e = g
		goto d
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(aQ)
	Y = Fn8242(m, p+12, am, l)
	a = m.M
	if Y == aQ {
		e = g
		goto d
	}
	if uint32(l) <= uint32(Y) {
		e = g
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bW != 46 {
		e = g
		goto d
	}
	aR = p + 12
	Fn8243(m, aR, u)
	a = m.M
	Z = Fn8242(m, aR, Y+1, l)
	a = m.M
	if Z == 0 {
		e = g
		goto d
	}
	if uint32(l) <= uint32(Z) {
		e = g
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bX != 46 {
		e = g
		goto d
	}
	aS = p + 12
	aT = 1
	Fn8243(m, aS, u+aT)
	a = m.M
	aa = Fn8242(m, aS, Z+aT, l)
	a = m.M
	if aa == 0 {
		e = g
		goto d
	}
	if uint32(l) <= uint32(aa) {
		e = g
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bY != 46 {
		e = g
		goto d
	}
	aU = p + 12
	Fn8243(m, aU, u+2)
	a = m.M
	bZ = Fn8242(m, aU, aa+1, l)
	a = m.M
	if bZ != l {
		e = g
		goto d
	}
	Fn8243(m, p+12, u+3)
	a = m.M
	e = 0
d:
	m.G0 = p + 16
	if e == 0 {
		q = l2
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[b2].(func(*base.Module, int32, int32))(m, l3, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b4)+24)) = 0
	q = l2
	goto g
w:
	ac = ab
	goto i
m:
	if uint32(v) < uint32(l2) {
		ab = v
		goto v
	}
	goto h
N:
	ce = *(*int32)(unsafe.Add(a, uint32(F)+52))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = w
	goto m
x:
	ca = base.B2i32(v == E)
	if v == E {
		goto O
	}
	aZ = v
P:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aZ
	if v == E {
		goto Q
	}
	a0 = E
R:
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if cb != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = w
	goto m
O:
	aZ = aX
	goto P
Q:
	a0 = aX
	goto R
q:
	a1 = Fn8272(m, l0, l1, l2, l3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if a1 == 0 {
		goto e
	}
	x = Fn8262(m, l0, a1, l2, l3)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if y == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, _consts[36]))
	cn = base.B2i32(l1 == x)
	if l1 == x {
		goto S
	}
	a2 = x
T:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a2
	if l1 == x {
		goto U
	}
	a3 = l1
V:
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if co == 0 {
		goto W
	}
	cp = *(*int32)(unsafe.Add(a, uint32(G)+52))
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = y
X:
	if uint32(l2) <= uint32(x) {
		goto Y
	}
	ae = x
Z:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cq != 47 {
		goto aa
	}
	H = ae + 1
	z = Fn8262(m, l0, H, l2, l3)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if A == 0 {
		goto n
	}
	cu = base.B2i32(H == z)
	if H == z {
		goto ab
	}
	a4 = z
ac:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a4
	if H == z {
		goto ad
	}
	a5 = H
ae:
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if cv == 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, uint32(I)+52))
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = A
ag:
	if uint32(z) < uint32(l2) {
		ae = z
		goto Z
	}
	return l2
n:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, cx, l3)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	goto e
S:
	a2 = ad
	goto T
U:
	a3 = ad
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = y
	goto X
Y:
	return l2
aa:
	return ae
ab:
	a4 = ad
	goto ac
ad:
	a5 = ad
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = A
	goto ag
}
func Fn8850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, aA, c, v, aB, w, e, g, d, p, q, F, G, aC, x, H int32
	var I, aD, aE, y, J, K, L, aF, b, f, N, aG, O, z, P, aH int32
	var Q, r, R, S, aI, aJ, aK, h, i, T, U, V, W, aL, aM, X int32
	var aN, aO, j, aP, k, aQ, Y, aR, Z, aS, aa, aT, aU, ab, s, l int32
	var A, ac, ad, ae, aV, af, ag, ah, ai, B, aj, aW, ak, aX, aY, al int32
	var am, aZ, n, a0, an, a1, ao, a2, ap, a3, aq, a4, a5, a6, o, a7 int32
	var ar, a8, a9, ba, bb, t, bc, as, bd, at, au, av, u int32
	var be, bf, bg, bh, aw, ax, ay, C, az, D int64
	var bi float64
	E = 0
	aA = m.G0
	c = aA - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	if l1 == E {
		goto n
	}
	if l2 != 0 {
		goto o
	}
p:
	u = 0
d:
	m.G0 = c + 48
	return u
n:
	u = 1
	goto d
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = v + aB
	e = l1
	g = l3
	d = v
	p = E
q:
	q = -2
	if d == w {
		goto r
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(F) <= 250 {
		goto s
	}
	x = w - d
	switch F - 251 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	if uint32(x) < 9 {
		goto w
	}
	y = d + 9
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	J = *(*int32)(unsafe.Add(a, uint32(d)+1))
	if J != -1 {
		b = J
		f = y
		goto b
	}
	K = y
x:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	au = K
y:
	av = e + 16
	if uint32(av) < uint32(l1+l2<<4) {
		e = av
		g = g + 96
		d = au
		p = p + 1
		goto q
	}
	goto p
b:
	if uint32(w-f) < uint32(b) {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+84)))
	R = r * 12
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if aJ != 1 {
		goto e
	}
	if uint32(r) <= 255 {
		goto A
	}
	h = 108
B:
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	if i == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T != h {
		goto C
	}
D:
	bf = *(*int64)(unsafe.Add(a, uint32(i)+1296))
	*(*int64)(unsafe.Add(a, uint32(i)+1296)) = bf + base.I64_extend_i32_u(b)
g:
	if l5 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l5)))
	if V != h {
		goto E
	}
F:
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+1296))
	*(*int64)(unsafe.Add(a, uint32(l5)+1296)) = bh + base.I64_extend_i32_u(b)
e:
	if r == 16 {
		goto G
	}
	if l4 == 0 {
		goto h
	}
	if S != 4 {
		goto h
	}
	Z = g + 72
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aS&64 != 0 {
		goto f
	}
	aa = b + f
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aU)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aI <= 3 {
		goto H
	}
	D = Fn27937(m, ab, 0, 10)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	al = aY & 32
	if 2147483647 < uint64(D) {
		goto I
	}
	am = 0
J:
	if am == 0 {
		goto K
	}
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = Fn9485(m, b&-8+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	an = n + 16
	if b != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+an))) = uint8(a1)
	ao = 262
O:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ao
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*uint8)(unsafe.Add(a, uint32(a2+b))) = uint8(aT)
c:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	at = bd + b
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = at
	au = at
	goto y
r:
	b = q
	f = d
	goto b
s:
	G = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b = aC
	f = G
	goto b
P:
	L = d + 3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	b = aF
	f = L
	goto b
v:
	if uint32(x) < 4 {
		goto Q
	}
	I = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	b = aD | aE<<16
	f = I
	goto b
u:
	if 3 <= uint32(x) {
		goto P
	}
	b = q
	f = d
	goto b
t:
	H = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	K = H
	goto x
Q:
	b = q
	f = d
	goto b
w:
	b = q
	f = d
	goto b
z:
	N = 0
	Fn8924(m, N, 2, 8485320, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = 1
	if p == 0 {
		u = O
		goto d
	}
	z = l1
	P = p
R:
	Fn11796(m, z)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Q = P - 1
	if Q != 0 {
		z = z + 16
		P = Q
		goto R
	}
	u = O
	goto d
a:
	return 0
A:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[41]))))
	h = aK
	goto B
C:
	U = i + h<<3
	be = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = be + 1
	if T == 161 {
		goto g
	}
	goto D
E:
	W = l5 + 8 + h<<3
	bg = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = bg + 1
	if V == 161 {
		goto e
	}
	goto F
G:
	Fn8730(m, e, g, 0, c+44, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aM - b
	if l4 != 0 {
		goto c
	}
	X = e + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aN != 4 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	j = Fn9111(m, c+16, 22, 8433155, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = Fn9485(m, j&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	Y = k + 16
	if j != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(X))) = 262
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(j+Y))) = uint8(aR)
	goto c
S:
	base.MemoryCopy(m, Y, c+16, j)
	goto T
f:
	if 2 <= uint32(b) {
		goto U
	}
	if b == 0 {
		goto V
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bb = *(*int32)(unsafe.Add(a, uint32(ba<<2)+uint32(_consts[42])))
	t = bb
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bc&64 != 0 {
		goto W
	}
	as = 262
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = as
	goto c
h:
	if l4 == 0 {
		goto f
	}
	if S != 5 {
		goto f
	}
	ap = b + f
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bi = Fn11780(m, a4, aq)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 5
	*(*float64)(unsafe.Add(a, uint32(e))) = bi
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*uint8)(unsafe.Add(a, uint32(a6+b))) = uint8(a3)
	goto c
j:
	ao = 4
	goto O
H:
	aw = 0
	s = ab
k:
	l = s + 1
	A = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	ac = A & 255
	if ac == 32 {
		s = l
		goto k
	}
	if 4294967290 < uint32(A-14) {
		s = l
		goto k
	}
	ad = 1
	switch ac - 43 {
	case 0:
		ae = ad
		goto l
	default:
	case 2:
		goto Y
	}
	af = l - 1
	ag = A
	ah = ad
Z:
	ai = ag - 48
	if uint32(ai) <= 9 {
		goto aa
	}
	C = aw
ab:
	if ah != 0 {
		goto ac
	}
	az = C
ad:
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(az)
	goto j
l:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	af = l
	ag = aV
	ah = ae
	goto Z
Y:
	ae = 0
	goto l
aa:
	B = af + 1
	aj = ai
	ax = aw
ae:
	ay = ax*10 - base.I64_extend_i32_u(aj)
	aW = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	ak = aW - 48
	if uint32(ak) < 10 {
		B = B + 1
		aj = ak
		ax = ay
		goto ae
	}
	C = ay
	goto ab
ac:
	az = 0 - C
	goto ad
m:
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(D)
	goto j
I:
	am = al
	goto J
K:
	if al != 0 {
		goto m
	}
	if 18446744069414584319 < uint64(D-2147483648) {
		goto m
	}
	goto L
M:
	base.MemoryCopy(m, an, aZ, b)
	goto N
U:
	o = Fn9488(m, b, 1, 24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ar = o + 16
	if b != 0 {
		goto af
	}
ag:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ar))) = uint8(a8)
	t = o
	goto i
af:
	base.MemoryCopy(m, ar, f, b)
	goto ag
V:
	a9 = *(*int32)(unsafe.Add(a, _consts[18]))
	t = a9
	goto i
W:
	as = 6
	goto X
}
func Fn8940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, d, T, f, aN, l, s, aO, U, t, u, v, V, W, X int32
	var w, Y, x, aP, aQ, y, z, aR, Z, A, B, C, aa, ab, ac, D int32
	var ad, E, e, F, aS, ae, aT, aU, aV, aW, aX, aY, aZ, a0, c, a1 int32
	var a2, a3, j, a4, a5, a6, a7, h, a8, a9, ba, bb, af, bc, ag, bd int32
	var be, bf, bg, bh, ah, G, ai, aj, ak, H, bi, bj, g, I, bk, bl int32
	var al, am, bm, bn, bo, bp, bq, br, bs, an, bt, bu, bv, bw, bx, ao int32
	var ap, by, aq, bz, bA, bB, ar, bC, as, bD, at, J, i, bE, au, bF int32
	var av, bG, aw, K, k, bH, L, bI, n, bJ, ax, bK, bL, ay, bM, bN int32
	var az, aA, bO, bP, N, bQ, bR, bS, bT, bU, O, bV, bW, bX, bY, bZ int32
	var b0, aB, aC, b1, b2, b3, aD, aE, aF, b4, b5, aG, b6, aH, b7, P int32
	var b8, b9, aI, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, o, p, aJ int32
	var Q, ck, aK, q, R, cl, S, cm, aL, cn, co, cp, cq, cr, r, cs int32
	var ct int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bm, bz, bK, bO, bV, bY, b1, b4, ce, ch, cj, cp, cq, cr
	aM = m.G0
	b = aM - 208
	m.G0 = b
	d = l0 & 30719
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	f = 1
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if aN != f {
		e = f
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	if l == 0 {
		e = f
		goto c
	}
	if l3 != l {
		goto v
	}
w:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aP != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aQ != l2 {
		e = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[47]))
	if y == l1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != aR {
		e = f
		goto c
	}
	Z = 16
	A = 0
	if z == A {
		E = A
		goto k
	}
	B = y + Z
	C = l1 + Z
	aa = z
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ab == ac {
		goto y
	}
	E = ab - ac
k:
	if E != 0 {
		e = f
		goto c
	}
j:
	e = 0
c:
	F = base.I32_popcnt(d)
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	if aS != 1 {
		goto e
	}
	if F != 1 {
		goto e
	}
	ae = base.I32_ctz(d)
	if 9 < uint32(ae) {
		goto e
	}
	if int32(1)<<(uint(ae)%32)&674 == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, _consts[28]))
	if aT != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn10002(m, aU, l3, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	m.G0 = b + 208
	return
v:
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if s != aO {
		e = f
		goto c
	}
	U = 16
	t = 0
	if s == t {
		x = t
		goto l
	}
	u = l + U
	v = l3 + U
	V = s
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if W == X {
		goto A
	}
	x = W - X
l:
	if x != 0 {
		e = f
		goto c
	}
	goto w
A:
	w = 1
	Y = V - w
	if Y != 0 {
		u = u + w
		v = v + w
		V = Y
		goto z
	}
	x = t
	goto l
y:
	D = 1
	ad = aa - D
	if ad != 0 {
		B = B + D
		C = C + D
		aa = ad
		goto x
	}
	E = A
	goto k
e:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if aW != 1 {
		c = T
		goto m
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aX == 0 {
		c = T
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, _consts[52]))
	aZ = Fn9995(m, aY, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = aZ
m:
	if e != 0 {
		goto B
	}
	h = l1
C:
	a8 = *(*int32)(unsafe.Add(a, _consts[53]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	if a9 == 0 {
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	bb = *(*int32)(unsafe.Add(a, _consts[55]))
	if bb != 0 {
		goto D
	}
	af = 0
E:
	bc = *(*int32)(unsafe.Add(a, _consts[56]))
	if bc != 0 {
		goto F
	}
	ag = 0
G:
	if (ba|af|ag)&32 != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, _consts[55]))
	if bd != 0 {
		goto n
	}
f:
	if e == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[57]))
	if bh&d|l0&48 == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if ai != 0 {
		goto o
	}
	if G&255 != 0 {
		goto o
	}
	if ah&1 != 0 {
		goto b
	}
o:
	aj = 5
	ak = 8589576
	if F != 1 {
		g = ak
		I = aj
		goto p
	}
	H = base.I32_ctz(d)
	if 14 < uint32(H) {
		g = ak
		I = aj
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[61])))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[62]))))
	g = bi
	I = bj
p:
	if ai != 0 {
		goto q
	}
	if ah&1 != 0 {
		an = G
		goto H
	}
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if bk != 1 {
		goto q
	}
	if G&255 != 0 {
		goto I
	}
q:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+180))) = c + 16
	if bl != 0 {
		goto J
	}
	al = 9355702
K:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h + am
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l3 + am
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	bm = Fn11843(m, b+196, 0, 8558286, b+160)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8920(m, bo, I)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn9438(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	an = bs
H:
	if an&255 == 0 {
		goto b
	}
I:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if bt&(bu^-1)&1 == 0 {
		goto L
	}
M:
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bw == 1 {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = Fn11250(m, bB, 8754681, 20)
	a = m.M
	if ar != 0 {
		goto O
	}
	J = 0
P:
	if J != 0 {
		goto Q
	}
	i = 0
R:
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	au = Fn11250(m, bE, 8754661, 19)
	a = m.M
	if au != 0 {
		goto S
	}
	K = 0
T:
	if K != 0 {
		goto U
	}
	k = 0
V:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if bH == 1 {
		goto W
	}
	N = *(*int32)(unsafe.Add(a, _consts[67]))
	bQ = Fn27948(m, N, 8728803)
	a = m.M
	if bQ == 0 {
		goto r
	}
	bR = Fn27948(m, N, 8729602)
	a = m.M
	if bR == 0 {
		goto r
	}
	bS = Fn27948(m, N, 8766484)
	a = m.M
	if bS != 0 {
		goto s
	}
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bT == 2 {
		goto t
	}
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto X
	}
	aD = 9355702
Y:
	*(*int32)(unsafe.Add(a, uint32(b+156))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+152))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	if b3 != 0 {
		goto Z
	}
	aE = 9355702
aa:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	if i != 0 {
		goto ab
	}
	aF = 9355702
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	b4 = Fn8921(m, 8579991, b+128)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG&64 != 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto g
	}
	if aG&128 != 0 {
		goto ad
	}
	Fn9438(m, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
g:
	if F != 1 {
		goto d
	}
	P = base.I32_ctz(d)
	if 12 < uint32(P) {
		goto d
	}
	if int32(1)<<(uint(P)%32)&4421 == 0 {
		goto ae
	}
af:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if b9 != 0 {
		goto ag
	}
	aI = 255
ah:
	*(*int32)(unsafe.Add(a, _consts[69])) = aI
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ca == 0 {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if cb != 0 {
		goto h
	}
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if cc&1 != 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, _consts[71]))
	if cd != 200 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8592817
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 34
	ce = Fn9096(m, 0, b+196)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
h:
	if l0&32768 != 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, _consts[72]))
	ch = Fn9503(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 25636644
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(p) < 2 {
		goto i
	}
	aJ = o + 4
	if p&1 == 0 {
		goto ai
	}
	aK = aJ
aj:
	if p&1073741823 == 2 {
		goto i
	}
	q = aK
ak:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if R&1 == 0 {
		goto al
	}
am:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if S&1 == 0 {
		goto an
	}
ao:
	aL = q + 8
	if aL != o+p<<2 {
		q = aL
		goto ak
	}
i:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if cn != 1 {
		goto u
	}
	if base.B2i32(d != 64)&base.B2i32(d != 4) != 0 {
		goto u
	}
	Fn9835(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 25635584
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	*(*int64)(unsafe.Add(a, _consts[77])) = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 12
	cq = 25635876
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
	cr = 25635944
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = 4
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	r = 0
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(r)
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(r)
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(r)
	*(*int32)(unsafe.Add(a, _consts[88])) = r
u:
	Fn11853(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
B:
	Fn8932(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l1 == 0 {
		goto ap
	}
	j = l1
aq:
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if a4&64 == 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, _consts[44])) = l3
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a6&64 == 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, _consts[46])) = l2
	*(*int32)(unsafe.Add(a, _consts[47])) = j
	h = j
	goto C
ap:
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	j = a3
	goto aq
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a5 + 1
	goto as
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a7 + 1
	goto au
D:
	af = 16
	goto E
F:
	ag = 32
	goto G
n:
	be = Fn8990(m, 17)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[55]))
	if bg != 0 {
		goto n
	}
	goto f
J:
	al = 9337313
	goto K
L:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if bv&1 == 0 {
		goto b
	}
	goto M
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(b+ao))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c + ao
	if bx != 0 {
		goto av
	}
	ap = 9355702
aw:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ap
	by = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3 + aq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + aq
	bz = Fn8921(m, 9139371, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
av:
	ap = 9337313
	goto aw
O:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	bD = *(*int32)(unsafe.Add(a, _consts[18]))
	if as != 0 {
		goto ax
	}
	at = bD
ay:
	J = at
	goto P
ax:
	at = as
	goto ay
Q:
	i = J + 16
	goto R
S:
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(bF+20)))
	bG = *(*int32)(unsafe.Add(a, _consts[18]))
	if av != 0 {
		goto az
	}
	aw = bG
aA:
	K = aw
	goto T
az:
	aw = av
	goto aA
U:
	k = K + 16
	goto V
W:
	if k != 0 {
		goto aB
	}
	L = 9355702
aC:
	switch d - 1 {
	case 0, 3:
		goto aD
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = L
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	if bN != 0 {
		goto aE
	}
	az = 9355702
aF:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if i != 0 {
		goto aG
	}
	aA = 9355702
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	bO = Fn8921(m, 8580025, b+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
aB:
	L = k
	goto aC
aD:
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = Fn8923(m, l3+16, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+84))) = L
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if i != 0 {
		goto aI
	}
	ax = 9355702
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n + 16
	bK = Fn8921(m, 8580120, b - -64)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ay&64 != 0 {
		goto b
	}
	if ay&128 != 0 {
		goto aK
	}
	Fn9438(m, n)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
aI:
	ax = i
	goto aJ
aK:
	Fn27978(m, n)
	a = m.M
	goto b
aE:
	az = 9337313
	goto aF
aG:
	aA = i
	goto aH
t:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	O = *(*int32)(unsafe.Add(a, _consts[91]))
	bV = Fn27900(m, O, 9295799, b+112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bY = Fn27911(m, l3+16, 1, bX, O)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = 16
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c + aB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h + aB
	if b0 != 0 {
		goto aL
	}
	aC = 9355702
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	b1 = Fn27900(m, O, 9308083, b+96)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
r:
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bU != 2 {
		goto s
	}
	goto t
aL:
	aC = 9337313
	goto aM
X:
	aD = k
	goto Y
Z:
	aE = 9337313
	goto aa
ab:
	aF = i
	goto ac
ad:
	Fn27978(m, c)
	a = m.M
	goto g
aN:
	Fn27763(m, -2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if P != 4 {
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if b8 == 0 {
		goto aN
	}
	goto af
ag:
	aI = 121
	goto ah
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if Q&1 == 0 {
		goto aO
	}
aP:
	aK = o + 8
	goto aj
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ck | 256
	goto aP
al:
	cl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cl | 256
	goto am
an:
	cm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cm | 256
	goto ao
}
func Fn9565(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, bO, bP, T, p, bQ, U, ay, q, az, V, aA, aB, W, f, bR int32
	var g, bS, bT, bU, h, i, aC, bV, bW, aD, bX, bY, y, aE, bZ, j int32
	var aF, b0, X, b1, d, k, b2, aG, b3, aH, aI, b4, b5, z, aJ, b6 int32
	var b7, Y, Z, b8, aK, aa, aL, A, B, b9, aM, ca, cb, aN, ab, aO int32
	var ac, C, cc, r, cd, ce, aP, aQ, cf, cg, aR, aS, ch, ad, ci, cj int32
	var ae, ck, af, cl, cm, D, ag, aT, aU, E, s, aV, ah, aW, aX, ai int32
	var l, cn, aY, co, cp, aZ, t, a0, F, G, aj, a1, cq, u, a2, a3 int32
	var cr, a4, cs, a5, H, a6, a7, a8, ak, al, ct, am, cu, a9, cv, cw int32
	var cx, cy, I, ba, cz, bb, cA, bc, J, cB, an, cC, cD, bd, cE, cF int32
	var cG, be, bf, cH, cI, cJ, cK, c, b, cL, bg, cM, ao, cN, bh, cO int32
	var cP, bi, cQ, bj, cR, bk, ap, bl, bm, cS, cT, cU, aq, K, L, bn int32
	var cV, v, bo, cW, bp, cX, bq, n, br, cY, cZ, c0, c1, bs, N, w int32
	var bt, c2, c3, c4, bu, c5, bv, c6, bw, bx, O, c7, c8, by, ar, P int32
	var c9, bz, da, db, dc, e, bA, dd, de, as, at, df, bB, au, bC, Q int32
	var R, dg, bD, dh, di, bE, av, bF, aw, S, dj, bG, dk, dl, dm, bH int32
	var bI, dn, do, dp, dq, dr, ds, bJ, dt, du, dv, bK, dw, dx, dy, ax int32
	var bL, bM, x, dz int32
	var bN int64
	_, _, _, _ = b6, db, dd, dl
	o = 0
	bO = m.G0
	m.G0 = bO - 32
	bP = m.G0
	if bP < o {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T&4096 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		h = o
		i = T
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[92]))
	U = *(*int32)(unsafe.Add(a, uint32(bQ+p)))
	if U != 0 {
		goto I
	}
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 16 <= uint32(az-V) {
		goto J
	}
	aA = 32
	aB = az - q
	if uint32(aB) <= uint32(aA) {
		goto K
	}
	W = aB
L:
	f = Fn9485(m, W)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[93])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + W
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 32
	g = f + 16
M:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(g))) = bN
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bS
	bT = *(*int32)(unsafe.Add(a, _consts[92]))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(bT+bU))) = g
	h = g
	i = T
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == 0 {
		goto r
	}
	bV = Fn9565(m, aC)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto r
	}
	x = -1
c:
	dz = m.G0
	m.G0 = dz + 32
	return x
H:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	x = bM
	goto c
b:
	bM = 0
	goto s
I:
	ay = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if ay&4096 == 0 {
		h = U
		i = ay
		goto q
	}
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 16
	g = V
	goto M
K:
	W = aA
	goto L
a:
	return 0
r:
	if i&16777216 == 0 {
		goto g
	}
	if p != 0 {
		goto N
	}
	y = l0 + 132
t:
	aE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aE == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	j = bZ
	aF = aE * 24
O:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if b0 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if b1 != 11 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(j+20)))
	k = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if l0 != k {
		goto P
	}
	aP = X
	aQ = k
Q:
	cf = Fn9564(m, aP, d, aQ)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto d
	}
	x = -1
	goto c
g:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ch == 0 {
		D = o
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ad&1 != 0 {
		goto R
	}
	ae = ad
S:
	if ae != 0 {
		D = ae
		goto h
	}
	Fn11577(m, l0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if af&1 == 0 {
		D = af
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, _consts[92]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+af)))
	D = cm
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto T
	}
	if i&33554432 == 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT != 0 {
		H = aT
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = aU << 4
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(E) <= uint32(aV-ah) {
		goto V
	}
	aW = E + 16
	aX = aV - s
	if uint32(aX) < uint32(aW) {
		goto W
	}
	ai = aX
X:
	l = Fn9485(m, ai)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[93])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + ai
	aY = l + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + E
	co = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aZ = co
	t = aY
	a0 = cp
Y:
	F = 0
Z:
	G = F + a0
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	a1 = 4
	cq = *(*int32)(unsafe.Add(a, uint32(G+a1)))
	u = F + t
	a2 = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(G+a2)))
	*(*int32)(unsafe.Add(a, uint32(u+a2))) = a3
	*(*int32)(unsafe.Add(a, uint32(u+a1))) = cq
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if a3&65280 != 0 {
		goto aa
	}
ab:
	a4 = 12
	cs = *(*int32)(unsafe.Add(a, uint32(G+a4)))
	*(*int32)(unsafe.Add(a, uint32(u+a4))) = cs
	a5 = 16
	if u+a5 != t+aZ<<4 {
		F = F + a5
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	H = t
i:
	if i&100663296 == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a6 != 0 {
		goto ac
	}
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cz == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bb == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bc = bb * 24
	J = cA
ae:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(J+8))))
	if cB == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if cC&16 == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(an)))
	bd = D + cD<<4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+8)))
	if cE != 11 {
		goto f
	}
	cF = Fn9566(m, bd, an)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto f
	}
	x = -1
	goto c
N:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aD != 0 {
		y = aD
		goto t
	}
	bX = Fn9563(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	y = bX
	goto t
d:
	aR = 24
	aS = aF - aR
	if aS != 0 {
		j = j + aR
		aF = aS
		goto O
	}
	goto g
P:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	if b2&1 == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+176))
	if aG == 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[92]))
	aH = *(*int32)(unsafe.Add(a, uint32(b3+aG)))
	if aH != 0 {
		goto af
	}
ag:
	b4 = Fn9563(m, k)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	z = b4
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aJ == 0 {
		goto ah
	}
	Y = aJ
ai:
	Z = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(Z+(b8|Y)<<2)))
	if aK == -1 {
		goto aj
	}
	aa = aK + Z
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aL == d {
		ac = aa
		goto w
	}
	A = aa
	B = aL
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if b9 != Y {
		goto j
	}
	if B == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aM != ca {
		goto j
	}
	cb = Fn27942(m, B+16, d+16, aM)
	a = m.M
	if cb == 0 {
		ac = A
		goto w
	}
j:
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aN == -1 {
		goto al
	}
	ab = aN + Z
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if aO != d {
		A = ab
		B = aO
		goto ak
	}
	ac = ab
w:
	C = ac
x:
	if C != 0 {
		goto am
	}
	r = 0
an:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cd != 11 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aP = r
	aQ = ce
	goto Q
u:
	z = k + 132
	goto v
af:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI != 0 {
		z = aI
		goto v
	}
	goto ag
ah:
	b6 = Fn11765(m, d)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = b7
	goto ai
aj:
	C = 0
	goto x
al:
	C = 0
	goto x
am:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	r = cc
	goto an
R:
	ci = *(*int32)(unsafe.Add(a, _consts[92]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+ad)))
	ae = cj
	goto S
T:
	H = ag
	goto i
U:
	H = ag
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + E
	aZ = aU
	t = ah
	a0 = ag
	goto Y
W:
	ai = aW
	goto X
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr + 1
	goto ab
e:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cH != 2 {
		goto k
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cI&16 == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if cJ == 0 {
		goto k
	}
	cK = m.G0
	c = cK - 48
	m.G0 = c
	b = Fn9462(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bg = 0
	Fn11252(m, b, bg, 1104, bg)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if ao != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = b
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = cU
y:
	K = l0 + 132
	L = aq
z:
	bn = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bn == 0 {
		ax = o
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)+16))
	v = cV
	bo = bn * 24
ap:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if cW == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+12)))
	if cX&64 == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	n = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n)+56)))
	if bq != br {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v+20)))
	N = n + 32
	if bq == 4 {
		goto ar
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bA == 0 {
		goto as
	}
	as = bA
at:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(at+(df|as)<<2)))
	if bB == -1 {
		goto au
	}
	au = bB + at
	bC = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bC == e {
		aw = au
		goto B
	}
	Q = au
	R = bC
av:
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if dg != as {
		goto m
	}
	if R == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bD != dh {
		goto m
	}
	di = Fn27942(m, R+16, e+16, bD)
	a = m.M
	if di == 0 {
		aw = Q
		goto B
	}
m:
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bE == -1 {
		goto aw
	}
	av = bE + at
	bF = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if bF != e {
		Q = av
		R = bF
		goto av
	}
	aw = av
B:
	S = aw
C:
	if S != 0 {
		goto ax
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+41)))
	if dj != 0 {
		goto ay
	}
az:
	dl = Fn11284(m, b, e, N)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
l:
	bH = 24
	bI = bo - bH
	if bI != 0 {
		v = v + bH
		bo = bI
		goto ap
	}
	ax = o
A:
	m.G0 = c + 48
	if ax == -1 {
		bM = -1
		goto s
	}
k:
	bL = i&-117444609 | 4096
	if p != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bL
	goto b
ac:
	a7 = 0
	a8 = a7
	ak = a7
	al = a6
aB:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	am = *(*int32)(unsafe.Add(a, uint32(ct+ak)))
	if am == 0 {
		I = al
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(am)))
	a9 = H + (cu-32)&-16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if cv != 11 {
		I = al
		goto D
	}
	cw = Fn9566(m, a9, am)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto aC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = cy
D:
	ba = a8 + 1
	if uint32(ba) < uint32(I) {
		a8 = ba
		ak = ak + 4
		al = I
		goto aB
	}
	goto ad
aC:
	x = -1
	goto c
f:
	be = 24
	bf = bc - be
	if bf != 0 {
		bc = bf
		J = J + be
		goto ae
	}
	goto e
ao:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cN != 2 {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, _consts[92]))
	cQ = *(*int32)(unsafe.Add(a, uint32(bi+ao)))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = b
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cR&1 == 0 {
		aq = bj
		goto y
	}
	bk = bi
	ap = bj
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(ao+bk)))
	if bl != 0 {
		goto aF
	}
aG:
	cS = Fn9563(m, l0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	K = cS
	L = ap
	goto z
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = b
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cO&1 == 0 {
		aq = bh
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, _consts[92]))
	bk = cP
	ap = bh
	goto aE
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if bm != 0 {
		K = bm
		L = ap
		goto z
	}
	goto aG
n:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dr&64 != 0 {
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = ds - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		goto o
	}
	Fn11312(m, b)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if du&128 != 0 {
		goto aH
	}
	Fn9438(m, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
o:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if bK == 0 {
		goto E
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dw != 2 {
		goto E
	}
	dx = *(*int32)(unsafe.Add(a, _consts[92]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+bK)))
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = 0
aI:
	ax = -1
	goto A
ax:
	dp = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	Fn11869(m, 0, 9036403, c+16)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto n
aJ:
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	Fn11869(m, 0, 9036403, c)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto n
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[94])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ<<2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cY
	Fn11871(m, 8567533, c+32)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto n
ar:
	w = *(*int32)(unsafe.Add(a, uint32(n)+48))
	bt = 0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c2&4 != 0 {
		goto aK
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+(c6|w)<<2)))
	if bw == -1 {
		ar = bt
		goto p
	}
	bx = bw
aL:
	O = bx + bv
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if c7 != w {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if c8 != 0 {
		goto F
	}
	P = O
G:
	if P != 0 {
		goto aJ
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+41)))
	if c9 != 0 {
		goto aM
	}
aN:
	db = Fn11299(m, b, w, N)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto l
p:
	P = ar
	goto G
aK:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(w) < uint32(c3) {
		goto aO
	}
aP:
	P = 0
	goto G
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = c4 + w<<4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+8)))
	if c5 != 0 {
		ar = bu
		goto p
	}
	goto aP
aQ:
	ar = bt
	goto p
F:
	by = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if by != -1 {
		bx = by
		goto aL
	}
	goto aQ
aM:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	da = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = da + 1
	goto aN
as:
	dd = Fn11765(m, e)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = de
	goto at
au:
	S = 0
	goto C
aw:
	S = 0
	goto C
ay:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	dk = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk + 1
	goto az
aH:
	Fn27978(m, b)
	a = m.M
	goto o
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	goto aI
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bL
	goto b
}
func Fn10012(m *base.Module) {
	a := m.M
	var s, aR, b, A, g, t, u, O, aS, aT, aU, aV, aW, aX, P, Q int32
	var R, v, h, aY, aZ, w, a0, a1, a2, a3, a4, a5, a6, a7, S, T int32
	var U, c, B, d, a8, a9, e, l, C, V, W, X, Y, o, Z, ba int32
	var bb, bc, bd, be, aa, ab, n, D, ac, ad, ae, af, p, ag, bf, bg int32
	var bh, bi, bj, ah, ai, aj, E, ak, bk, F, bl, bm, G, bn, bo, f int32
	var bp, bq, br, bs, x, H, bt, q, i, al, bu, bv, y, bw, bx, by int32
	var bz, am, bA, bB, an, ao, ap, bC, bD, aq, ar, as, at, au, bE, bF int32
	var av, I, j, J, bG, r, k, aw, bH, bI, z, bJ, bK, bL, ax, bM int32
	var bN, ay, az, aA, bO, bP, aB, aC, aD, aE, aF, bQ, bR, aG, K, aH int32
	var aI, aJ, bS, bT, bU, bV, bW, aK, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var aL, b5, b6, b7, aM, b8, aN, aO, L, aP, aQ, b9, N, ca, cb, cc int32
	var cd int32
	var ce int64
	_, _, _ = aV, a4, a6
	s = 0
	aR = m.G0
	b = aR - 368
	m.G0 = b
	A = s
	g = s
	t = s
	u = s
	O = -1
i:
	switch O - 1 {
	case 0:
		U = A
		c = g
		B = t
		d = u
		goto j
	case 1:
		R = A
		v = t
		h = u
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	aS = t & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = 25636280
	aW = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = b + 192
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	P = b + 192
	Q = b + 12
	if Q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = 0
	v = base.B2i32(aU == 0) & (aX ^ 1)
	h = aW
k:
	if R == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[95])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h
	w = v & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(w)
	Fn10009(m, w)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(w)
	Fn11312(m, 25637200)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(w)
	a2 = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn9438(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 25639804
	a5 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = a5 + 1
	a6 = 25636280
	a7 = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = b + 16
	S = b + 16
	T = b + 12
	if T == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = 0
	c = a7
	B = v
	d = h
j:
	if U == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	e = B & 1
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	aj = *(*int32)(unsafe.Add(a, _consts[99]))
	if aj != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
u:
	F = *(*int32)(unsafe.Add(a, _consts[100]))
	if F != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
w:
	G = *(*int32)(unsafe.Add(a, _consts[102]))
	if G != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bp == 1 {
		goto y
	}
	x = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if H == x {
		I = x
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = H
	i = bt + H*24
z:
	al = i - 24
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(i-16))))
	if bu == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, _consts[105]))
	if bv == q {
		I = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	y = *(*int32)(unsafe.Add(a, uint32(i-4)))
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn11612(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if by&64 != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	am = bz - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn9438(m, y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bB - 1
	an = 24
	ao = q*an - an
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aq = ap + (bC|bD)<<2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ao != ar {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i-12)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF
c:
	av = q - 1
	if av != 0 {
		q = av
		i = al
		goto z
	}
	I = 0
b:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	j = *(*int32)(unsafe.Add(a, _consts[106]))
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if J == 0 {
		K = x
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	r = J
	k = bG + J*24
B:
	aw = k - 24
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k-16))))
	if bH == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, _consts[107]))
	if bI == r {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	Fn11616(m, aw)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bK&64 != 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = bL - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn9438(m, z)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bN - 1
	ay = 24
	az = r*ay - ay
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(k-8)))
	aB = aA + (bO|bP)<<2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if az != aC {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k-12)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
f:
	aG = r - 1
	if aG != 0 {
		r = aG
		k = aw
		goto B
	}
	K = x
e:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
E:
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	if 25636056 < uint32(aH) {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11312(m, 25636236)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11312(m, 25636384)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11750(m, 25636568)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11750(m, 25636584)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11750(m, 25636600)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11312(m, 25636660)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	b3 = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9438(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	aL = *(*int32)(unsafe.Add(a, _consts[109]))
	if aL != 25636820 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11312(m, 25637356)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11312(m, 25637400)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
J:
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[111])) = aM
	m.G0 = b + 368
	return
a:
	b8 = int32(m.ExcTag)
	ce = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b8 == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	aY = v & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(aY)
	Fn11516(m, 25635636)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	a8 = B & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(a8)
	Fn11518(m, 25639772, 7441)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	C = *(*int32)(unsafe.Add(a, _consts[105]))
	V = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	if C != V {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	D = *(*int32)(unsafe.Add(a, _consts[107]))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = D
	if D != ac {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, _consts[73])) = 4294967296
	goto J
M:
	W = 24
	X = V * W
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = X + Y - 16
	Z = C*W - X
Q:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ba != 0 {
		goto R
	}
S:
	aa = 24
	ab = Z + aa
	if ab != 0 {
		o = o - aa
		Z = ab
		goto Q
	}
	goto N
R:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bb - 1
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(o+8)))
	be = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(Y+(bc|bd)<<2))) = be
	goto S
O:
	ad = 24
	ae = ac * ad
	af = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = ae + af - 16
	ag = D*ad - ae
T:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bf != 0 {
		goto U
	}
V:
	ah = 24
	ai = ag + ah
	if ai != 0 {
		p = p - ah
		ag = ai
		goto T
	}
	goto P
U:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bg - 1
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(af+(bh|bi)<<2))) = bj
	goto V
s:
	E = aj
W:
	ak = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn9438(m, E)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ak != 0 {
		E = ak
		goto W
	}
	goto t
v:
	bl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, _consts[100])) = bl
	Fn9438(m, F)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto u
x:
	bn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, _consts[102])) = bn
	Fn9438(m, G)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11319(m, f, 7442)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	br = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn11319(m, br, 7443)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto E
A:
	as = ar
X:
	at = as + ap
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if au != ao {
		as = au
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i-12)))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bE
	goto c
C:
	K = r
	goto e
D:
	aD = aC
Y:
	aE = aD + aA
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF != az {
		aD = aF
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k-12)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bQ
	goto f
F:
	aI = aH
Z:
	aJ = aI - 4
	*(*int32)(unsafe.Add(a, _consts[108])) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fn11312(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	bU = *(*int32)(unsafe.Add(a, _consts[108]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	Fn9482(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[108]))
	if 25636056 < uint32(aK) {
		aI = aK
		goto Z
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn9438(m, aL)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto I
K:
	aN = int32(ce)
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = b + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aQ == 0 {
		goto h
	}
	if aP == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b9 == aP {
		goto aa
	}
	N = 0
ab:
	if N != 0 {
		goto ac
	}
	Fn12098(m, L, aO)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	N = aQ
	goto ab
ac:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+367)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+356))
	A = aO
	g = cc
	t = ca
	u = cb
	O = N
	goto i
}
func Fn10834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bj, g, bk, W, am, an, bl, h, ao, ap, aq, ar, bm, as, at, bn int32
	var bo, bp, au, d, bq, br, bs, u, bt, N, O, bu, bv, P, z, X int32
	var av, bw, bx, by, bz, bA, aw, bB, Y, k, A, ax, bC, bD, bE, bF int32
	var bG, B, C, bH, bI, ay, bJ, i, az, bK, bL, c, bM, bN, D, aA int32
	var p, E, aB, aC, Z, bO, aD, bP, aE, bQ, bR, aF, bS, Q, aG, bT int32
	var aH, bU, F, q, bV, bW, aa, ab, bX, aI, bY, ac, ad, bZ, aJ, G int32
	var b0, R, b1, b2, j, ae, aK, e, H, b3, b4, b5, b6, v, b7, r int32
	var af, aL, b8, b9, aM, aN, ag, ca, cb, cc, aO, cd, I, aP, ce, cf int32
	var aQ, aR, cg, S, ch, ci, aS, aT, aU, cj, T, aV, ck, aW, cl, aX int32
	var aY, aZ, a0, w, cm, cn, co, cp, cq, cr, cs, ct, cu, x, cv, cw int32
	var a1, cx, a2, cy, cz, a3, cA, cB, l, n, cC, cD, cE, cF, s, cG int32
	var cH, a4, cI, cJ, ah, cK, cL, cM, cN, cO, cP, J, K, cQ, a5, a6 int32
	var cR, a7, cS, cT, cU, cV, cW, cX, cY, a8, U, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, ai, dd, de, df, dg, dh, di int32
	var dj, aj, a9, dk, dl, dm, dn, do, dp, dq, b, f, dr, y, ds, dt int32
	var du, ak, L, V, dv, dw, t, dx, ba, dy, bb, dz, bc, dA, bd, be int32
	var dB, bf, dC, bg, dD, al, dE, dF, dG, bh, dH, bi, dI, dJ, dK, o int32
	var dL, dM int64
	_, _ = cM, dF
	bj = m.G0
	g = bj - 48
	m.G0 = g
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = l0 + bk
	am = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if am == 10 {
		goto t
	}
	h = W
	ao = am
u:
	ap = ao & 255
	if ap != 7 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+br)+12))
	u = Fn11277(m, bs, h)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bu&4 != 0 {
		goto w
	}
	if uint32(O) <= uint32(u) {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	Y = u
	k = bB + u*24
x:
	A = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if A == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, _consts[109]))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+bD)+12))
	*(*int32)(unsafe.Add(a, uint32(bC+bE*12)+4)) = Y + 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bF == 0 {
		b = k
		f = A
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bG
	C = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if C == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bI&64 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 6
	b = k
	f = A
c:
	if f&255 != 10 {
		goto B
	}
C:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if du == 8 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0+bg))) = dD
	al = bg
l:
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 778
E:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = dE + 28
d:
	m.G0 = g + 48
	return o
e:
	dF = 25491588
	dG = *(*int32)(unsafe.Add(a, _consts[112]))
	bh = dG - 1
	*(*int32)(unsafe.Add(a, _consts[112])) = bh
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bh == 0 {
		goto F
	}
G:
	bi = l1 + dH
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if dI != 1 {
		o = bi
		goto d
	}
	dJ = Fn10119(m, l0, bi)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	o = dJ
	goto d
H:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+68))
	a8 = cY + 1
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = a8
	U = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if a8 == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	m.T0[cZ].(func(*base.Module, int32))(m, i)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[28]))
	if c1 != 0 {
		goto I
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != -1 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if c8 == 0 {
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if c9&6 != 0 {
		goto J
	}
K:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = db
	goto d
A:
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cX + 1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 262
	b = k
	f = A
	goto c
i:
	cT = *(*int32)(unsafe.Add(a, _consts[28]))
	if cT == 0 {
		goto e
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cU&6 != 0 {
		goto L
	}
M:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = cW
	goto d
N:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if bJ == 23163904 {
		goto O
	}
	i = 0
P:
	if i != 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(az)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	c = m.T0[bL].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0+bN)+12))
	aA = *(*int32)(unsafe.Add(a, _consts[109]))
	p = aA + D*12
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if c != E {
		goto Q
	}
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = b0
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b1) <= uint32(R) {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = b2 + R*24
	ae = R
T:
	aK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	switch aK {
	case 0:
		goto f
	default:
	case 12:
		goto U
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+24))
	if cz == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if a3 == 0 {
		goto n
	}
	cA = Fn11545(m, a2, a3, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto f
	}
n:
	l = j
	n = aK
g:
	cC = *(*int32)(unsafe.Add(a, _consts[109]))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+cD)+12))
	*(*int32)(unsafe.Add(a, uint32(cC+cE*12)+4)) = ae + 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cF == 0 {
		b = l
		f = n
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if s == 0 {
		goto V
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if cI != 0 {
		goto W
	}
	cM = Fn9852(m, s, g+44, g+40, g+36)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	J = *(*int32)(unsafe.Add(a, uint32(g)+36))
	K = Fn9485(m, J&-8+24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	a5 = K + 16
	if J != 0 {
		goto X
	}
Y:
	a6 = l0 + cO
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(a6))) = K
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(J+a5))) = uint8(cR)
	b = l
	f = n
	goto c
t:
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	h = an + 8
	ao = bl
	goto u
v:
	if ap == 8 {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq == 10 {
		goto Z
	}
	as = h
	at = aq
aa:
	switch at&255 - 2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	case 8, 9, 13, 15:
		goto aj
	case 10:
		goto ak
	case 11:
		goto al
	case 12:
		goto am
	case 14:
		goto an
	case 16:
		goto ao
	case 17:
		goto ap
	default:
		au = 8710061
	}
aq:
	d = au
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	Fn11863(m, 2, 8678870, g)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
ao:
	au = 8704188
	goto aq
ac:
	d = 8779819
	goto b
ab:
	d = 8799752
	goto b
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	d = 8493834
	goto b
an:
	d = 8894789
	goto b
am:
	d = 8890053
	goto b
ag:
	d = 8414624
	goto b
al:
	d = 8837936
	goto b
ak:
	d = 8838188
	goto b
ai:
	d = 8868385
	goto b
af:
	d = 8757634
	goto b
ae:
	d = 8493975
	goto b
ad:
	d = 8459706
	goto b
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	d = bp + 16
	goto b
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bm
	goto aa
a:
	return 0
w:
	if uint32(O) <= uint32(u) {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = u
	z = bv + u<<4
ar:
	X = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if X == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, _consts[109]))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l0+bx)+12))
	*(*int32)(unsafe.Add(a, uint32(bw+by*12)+4)) = P + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bz == 0 {
		b = z
		f = X
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = l0 + bA
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = P
	b = z
	f = X
	goto c
as:
	av = P + 1
	if O != av {
		P = av
		z = z + 16
		goto ar
	}
	goto e
y:
	ax = Y + 1
	if ax != O {
		Y = ax
		k = k + 24
		goto x
	}
	goto e
z:
	bH = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	b = k
	f = A
	goto c
O:
	i = ay
	goto P
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if D != aB {
		goto at
	}
	Q = E
au:
	if 4294967293 < uint32(Q-1) {
		goto o
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+10)))
	if aG == 255 {
		goto o
	}
	bT = aG - 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+10)) = uint8(bT)
o:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aH != 255 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bV&4 != 0 {
		goto ax
	}
	if uint32(F) <= uint32(q) {
		G = q
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = q
	ad = bY + q*24 + 8
ay:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bZ != 0 {
		G = ac
		goto h
	}
	aJ = ac + 1
	if F != aJ {
		ac = aJ
		ad = ad + 24
		goto ay
	}
az:
	G = F
h:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	goto R
at:
	aC = aB
aA:
	Z = aA + aC*12
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if c == bO {
		goto aB
	}
	aF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aF != D {
		aC = aF
		goto aA
	}
	Fn11276(m, D)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = bS
	goto au
aB:
	if 4294967293 < uint32(E-1) {
		goto p
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+10)))
	if aD == 255 {
		goto p
	}
	bP = aD - 1
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(bP)
p:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aE != 255 {
		goto aC
	}
aD:
	dL = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dL
	Fn11276(m, D)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = bR
	goto S
aC:
	bQ = aE + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bQ)
	goto aD
av:
	bU = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bU)
	goto aw
ax:
	if uint32(F) <= uint32(q) {
		G = q
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = q
	ab = bW + q<<4 + 8
aE:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bX != 0 {
		G = aa
		goto h
	}
	aI = aa + 1
	if F != aI {
		aa = aI
		ab = ab + 16
		goto aE
	}
	goto az
f:
	a7 = ae + 1
	cS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a7) < uint32(cS) {
		j = j + 24
		ae = a7
		goto T
	}
	goto i
U:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	b5 = Fn11545(m, b3, b4, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto f
	}
	if H&255 == 10 {
		l = e
		n = H
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+15)))
	if b7&64 != 0 {
		goto aF
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+184))
	aS = *(*int32)(unsafe.Add(a, uint32(ci+(e-v-32)>>2)))
	if aS != 0 {
		goto aG
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+108))
	if aU != 0 {
		goto aH
	}
aI:
	aZ = 0
aJ:
	a0 = aZ
aK:
	w = a0
aL:
	if w == 0 {
		l = e
		n = H
		goto g
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cm&128 != 0 {
		goto aM
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if cu&33554431 == 0 {
		l = e
		n = H
		goto g
	}
	x = Fn9460(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 111669149697
	dM = *(*int64)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = dM
	a1 = 778
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	Fn10103(m, x+24, w)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	l = e
	n = a1
	goto g
aF:
	r = v
aN:
	af = (e - r - 32) >> 4
	if af < 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if b8 <= af {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	aM = *(*int32)(unsafe.Add(a, uint32(b9+af<<2)))
	if aM == 0 {
		aR = r
		goto r
	}
	S = aM
j:
	w = S
	goto aL
r:
	cg = Fn11592(m, aR, e)
	a = m.M
	S = cg
	goto j
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+184))
	aQ = *(*int32)(unsafe.Add(a, uint32(cf+(e-I-32)>>2)))
	if aQ != 0 {
		S = aQ
		goto j
	}
	aR = I
	goto r
q:
	aN = 0
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ag < aN {
		S = aN
		goto j
	}
	if 1073741824 <= uint32(ag) {
		goto aP
	}
	I = r
	aP = ag
aQ:
	if aP&1073741824 != 0 {
		r = I
		goto aN
	}
	goto aO
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cb = Fn11325(m, 25636660, ca)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aO = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	I = aO
	aP = cd
	goto aQ
aG:
	a0 = aS
	goto aK
aH:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+104))
	T = cj
	aV = aU * 24
aR:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	if ck != 0 {
		goto aS
	}
aT:
	aX = 24
	aY = aV - aX
	if aY != 0 {
		T = T + aX
		aV = aY
		goto aR
	}
	goto aI
aS:
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cl == e-v {
		aZ = aW
		goto aJ
	}
	goto aT
aM:
	cn = *(*int32)(unsafe.Add(a, uint32(w)+20))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cp
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = co
	Fn11869(m, 0, 9031167, g+16)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cr&6 != 0 {
		goto aU
	}
aV:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = ct
	goto d
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cs)+8)) = 0
	goto aV
V:
	cG = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = l0 + cH
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = cG
	b = l
	f = n
	goto c
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + cJ
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cK&64 == 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = cL + 1
		*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 262
		b = l
		f = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 6
	b = l
	f = n
	goto c
X:
	base.MemoryCopy(m, a5, cP, J)
	goto Y
L:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cV)+8)) = 0
	goto M
m:
	dc = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = m.T0[dc].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, _consts[28]))
	if de != 0 {
		goto aW
	}
	if ai == 0 {
		goto e
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if di == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + dj
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a9 != 0 {
		goto aX
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp
s:
	dq = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	b = ai
	f = dq
	goto c
I:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if c2&6 != 0 {
		goto aY
	}
aZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = c4
	goto d
aY:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+c3)+8)) = 0
	goto aZ
J:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+da)+8)) = 0
	goto K
aW:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if df&6 != 0 {
		goto a0
	}
a1:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = dh
	goto d
a0:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+dg)+8)) = 0
	goto a1
aX:
	m.T0[a9].(func(*base.Module, int32, int32))(m, i, aj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, _consts[28]))
	if dl == 0 {
		goto s
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if dm&6 != 0 {
		goto a2
	}
a3:
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = do
	goto d
a2:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+dn)+8)) = 0
	goto a3
B:
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	y = Fn9460(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dr
	goto C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + ak
	if L == b {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	dv = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = dv + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if dw == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = dx - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba == 0 {
		goto a4
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bb == 26 {
		goto a5
	}
	bd = t
	be = bb
a6:
	if be&-1008 != 0 {
		goto k
	}
	Fn11207(m, bd)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = V
	al = ak
	goto l
a4:
	Fn11795(m, t)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = V
	al = ak
	goto l
a5:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if dz&2 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = bc
	be = dA
	goto a6
F:
	*(*int32)(unsafe.Add(a, _consts[112])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto G
}
func Fn11806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var z, bb, i, c, n, Y, Z, t, bc, aa, d, ab, bd, ac, be, bf int32
	var A, ad, ae, af, o, bg, ag, p, bh, ah, j, u, B, bi, bj, bk int32
	var bl, bm, v, bn, bo, bp, bq, ai, br, bs, bt, aj, ak, bu, bv, q int32
	var bw, al, C, bx, D, am, an, ao, by, e, E, F, bz, ap, bA, bB int32
	var bC, bD, bE, aq, bF, bG, bH, bI, G, H, I, ar, as, at, J, au int32
	var K, L, av, aw, bJ, bK, r, h, bL, bM, bN, bO, bP, ax, bQ, bR int32
	var ay, f, az, aA, bS, N, aB, s, aC, bT, bU, bV, aD, aE, aF, bW int32
	var bX, aG, aH, bY, aI, O, bZ, aJ, b0, aK, b1, P, b2, aL, aM, b3 int32
	var aN, aO, l, b4, b5, w, x, aP, b6, aQ, aR, k, aS, aT, b7, Q int32
	var R, S, aU, aV, aW, T, aX, U, aY, V, b8, aZ, g, a0, W, b9 int32
	var X, a1, y, a2, a3, ca, cb, a4, a5, cc, a6, cd, ce, b int32
	var a7, a8, cf, a9, ba, cg, ch, ci int64
	_ = bw
	z = 0
	bb = m.G0
	i = bb - 160
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = z
	base.MemoryFill(m, i+8, z, int32(144))
	if uint32(l1) < uint32(l2) {
		goto t
	}
u:
	if l7 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	b = l1
a:
	m.G0 = i + 160
	return b
d:
	aj = l0 + c
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if l1 == ak {
		goto e
	}
	if l5 == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, _consts[114]))
	if bu == 0 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	if a7 == 0 {
		goto w
	}
	ba = a7
x:
	al = -2128831035
	C = l0
y:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	D = bx ^ al*16777619
	am = C + 1
	if uint32(am) < uint32(aj) {
		al = D
		C = am
		goto y
	}
	an = D & 1023 << 2
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[115])))
	if ao == 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, _consts[116]))
	e = ao
	E = an + 25642492
	F = by
A:
	if F == 0 {
		goto g
	}
	cg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if ba <= cg {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bA == bB {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, _consts[117]))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	aq = bD - (ap + bE) - 34
C:
	*(*int32)(unsafe.Add(a, _consts[117])) = aq
	Fn27978(m, e)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[116]))
	L = E
	av = bF
D:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if aw != 0 {
		e = aw
		E = L
		F = av
		goto A
	}
e:
	if l5 == 0 {
		r = z
		goto h
	}
z:
	bJ = Fn12065(m, l0, i+8)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if 0 <= bJ {
		r = 1
		goto h
	}
	if l5 == 2 {
		b = -1
		goto a
	}
	r = 0
h:
	h = c + 1
	if uint32(h) < 32769 {
		goto E
	}
	bL = Fn9485(m, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	f = bL
F:
	az = 0
	aA = base.B2i32(h == az)
	if aA == az {
		goto G
	}
H:
	if r == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	N = bS & 61440
	if N == 40960 {
		goto I
	}
	aL = base.B2i32(N == 16384)
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = aL
	if l7 != 0 {
		goto J
	}
K:
	if n&base.B2i32(N != 16384) == 0 {
		goto i
	}
	aM = -1
	if uint32(h) < 32769 {
		b = aM
		goto a
	}
	Fn9438(m, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b = aM
	goto a
L:
	af = 1
	o = Fn11806(m, l0, l1, d-af, l3, l4, l5, af, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if uint32(o) <= uint32(l1) {
		goto j
	}
	if o == -1 {
		goto j
	}
	ag = o - 1
	if uint32(ag) <= uint32(l1) {
		goto M
	}
	p = ag
N:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	if bh == 47 {
		goto O
	}
	ah = p - 1
	if uint32(l1) < uint32(ah) {
		p = ah
		goto N
	}
	j = l1
	u = A
k:
	if l1 != 0 {
		b = j
		goto a
	}
	if j == 0 {
		goto P
	}
	v = l0 + u
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bn != 46 {
		b = j
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if bo != 46 {
		b = j
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if bp != 47 {
		b = j
		goto a
	}
	bq = 11822
	*(*uint16)(unsafe.Add(a, uint32(v+3))) = uint16(bq)
	ai = u + 5
	br = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+ai))) = uint8(br)
	b = ai
	goto a
t:
	c = l2
	n = l6
Q:
	Y = c - 1
	if uint32(l1) < uint32(Y) {
		goto R
	}
	Z = Y
S:
	t = c
T:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t-1))))
	if bc == 47 {
		d = t
		goto U
	}
	aa = t - 1
	if uint32(l1) < uint32(aa) {
		t = aa
		goto T
	}
	d = Z
U:
	if c == d {
		goto l
	}
	ab = d + 1
	if c == ab {
		goto V
	}
	ac = ab
W:
	if d+2 != c {
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if be != 46 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ac))))
	if bf != 46 {
		goto d
	}
	if l7 != 0 {
		goto X
	}
Y:
	A = l1 + 1
	if uint32(A) < uint32(d) {
		goto L
	}
	if l1 != 0 {
		goto Z
	}
	ad = c
aa:
	b = ad
	goto a
R:
	Z = l1
	goto S
l:
	ae = d - base.B2i32(d != 0)
	if uint32(l1) < uint32(ae) {
		c = ae
		n = 1
		goto Q
	}
	goto u
V:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if bd == 46 {
		goto l
	}
	ac = c
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto Y
Z:
	ad = l1
	goto aa
v:
	b = l1
	goto a
j:
	if l1|o != 0 {
		b = o
		goto a
	}
	bs = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bs)
	bt = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bt)
	b = 2
	goto a
b:
	return 0
M:
	j = l1
	u = A
	goto k
O:
	j = p
	u = p + 1
	goto k
P:
	B = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bi != 46 {
		b = B
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bj != 46 {
		b = B
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bk != 47 {
		b = B
		goto a
	}
	bl = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bl)
	bm = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(bm)
	b = 5
	goto a
E:
	ay = i - (c+16)&-16
	m.G0 = ay
	f = ay
	goto F
ab:
	if n&1 != 0 {
		goto ac
	}
ad:
	if l7 != 0 {
		goto ae
	}
af:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	ax = bP + 1
	if ax != 0 {
		goto ag
	}
ah:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	b = bR
	goto a
w:
	bv = m.G0
	q = bv - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	a8 = 1000000000
	bw = Fn27713(m, 0, a8, q+8)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(q)+8))
	a9 = base.I64_div_u_s(cf, a8)
	m.G0 = q + 16
	*(*int64)(unsafe.Add(a, uint32(l4))) = a9
	ba = a9
	goto x
g:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != bG {
		goto m
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if c != bH {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = 0
	if c == G {
		K = G
		goto n
	}
	H = l0
	I = bI
	ar = c
ai:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if as == at {
		goto aj
	}
	K = as - at
n:
	if K == 0 {
		goto ab
	}
m:
	L = e + 12
	av = F
	goto D
B:
	bC = *(*int32)(unsafe.Add(a, _consts[117]))
	aq = bC - ap - 33
	goto C
aj:
	J = 1
	au = ar - J
	if au != 0 {
		H = H + J
		I = I + J
		ar = au
		goto ai
	}
	K = G
	goto n
ac:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if bN&1 == 0 {
		b = -1
		goto a
	}
	goto ad
ae:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bO & 1
	goto af
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, l0, bQ, ax)
	goto ah
G:
	base.MemoryCopy(m, f, l0, h)
	goto H
f:
	aS = 0
	if base.B2i32(l1 == aS)|base.B2i32(r == aS) != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[114]))
	if aT == 0 {
		goto c
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if c != k {
		goto o
	}
	Q = 0
	if c == Q {
		U = Q
		goto p
	}
	R = f
	S = l0
	aU = c
ak:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aV == aW {
		goto al
	}
	U = aV - aW
p:
	if U != 0 {
		goto o
	}
	aY = 0
	V = c + 33
am:
	b8 = *(*int32)(unsafe.Add(a, _consts[117]))
	aZ = V + b8
	if aT < aZ {
		goto c
	}
	g = Fn27977(m, V)
	a = m.M
	if g == 0 {
		goto c
	}
	a0 = -2128831035
	W = f
an:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	X = b9 ^ a0*16777619
	a1 = W + 1
	if uint32(a1) < uint32(c+f) {
		a0 = X
		W = a1
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	y = g + 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	if aA == 0 {
		goto ao
	}
ap:
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(c)
	if aY == 0 {
		goto aq
	}
	a2 = y + h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2
	a3 = k + 1
	if a3 != 0 {
		goto ar
	}
as:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	a4 = ca
	a5 = cb & -2
at:
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(k)
	*(*int32)(unsafe.Add(a, _consts[117])) = aZ
	cc = a5 | base.B2i32(0 < b7)
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(cc)
	ci = int64(*(*int32)(unsafe.Add(a, _consts[116])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ch + ci
	a6 = a4 & 1023 << 2
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[115]))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cd
c:
	if 32769 <= uint32(h) {
		goto au
	}
q:
	b = k
	goto a
i:
	if uint32(l1+1) < uint32(d) {
		goto av
	}
	x = l1
aw:
	if uint32(c+x) < uint32(d+4095) {
		goto ax
	}
ay:
	aP = -1
	if uint32(h) < 32769 {
		b = aP
		goto a
	}
	Fn9438(m, f)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b = aP
	goto a
I:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aB + 1
	if aB <= 31 {
		goto az
	}
aA:
	aC = -1
	if uint32(h) < 32769 {
		b = aC
		goto a
	}
	Fn9438(m, f)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	b = aC
	goto a
aB:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bV == 47 {
		goto aC
	}
	aG = d + s
	if 4095 <= uint32(aG) {
		goto aD
	}
	aI = s + 1
	if aI != 0 {
		goto aE
	}
aF:
	O = d - 1
	if O != 0 {
		goto aG
	}
aH:
	bZ = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+O))) = uint8(bZ)
	aJ = Fn11806(m, l0, l1, aG, l3, l4, l5, n&1, i+156)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if aJ != -1 {
		P = aJ
		goto r
	}
	aK = -1
	if uint32(h) < 32769 {
		b = aK
		goto a
	}
	Fn9438(m, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b = aK
	goto a
az:
	s = Fn27741(m, f, l0, 4096)
	a = m.M
	if s != -1 {
		goto aB
	}
	goto aA
r:
	if l7 == 0 {
		k = P
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b2
	k = P
	goto f
aC:
	aD = -1
	aE = 1
	aF = Fn11806(m, l0, aE, s, l3, l4, l5, n&aE, i+156)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if aF != -1 {
		P = aF
		goto r
	}
	if uint32(h) < 32769 {
		b = aD
		goto a
	}
	Fn9438(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	b = aD
	goto a
aD:
	aH = -1
	if uint32(h) < 32769 {
		b = aH
		goto a
	}
	Fn9438(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	b = aH
	goto a
aE:
	base.MemoryCopy(m, l0+d, l0, aI)
	goto aF
aG:
	base.MemoryCopy(m, l0, f, O)
	goto aH
J:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aL
	goto K
ax:
	aQ = c - d
	aR = aQ + 1
	if aR != 0 {
		goto aI
	}
aJ:
	k = x + aQ
	goto f
av:
	aN = 1
	if r != 0 {
		goto aK
	}
	aO = l5
aL:
	l = Fn11806(m, l0, l1, d-aN, l3, l4, aO, 1, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	if uint32(l) <= uint32(l1) {
		w = l
		goto s
	}
	if l == -1 {
		w = l
		goto s
	}
	b5 = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+l))) = uint8(b5)
	w = l + 1
s:
	if w == -1 {
		goto ay
	}
	x = w
	goto aw
aK:
	aO = aN
	goto aL
aI:
	base.MemoryCopy(m, l0+x, d+f, aR)
	goto aJ
o:
	aY = 1
	V = c + k + 34
	goto am
al:
	T = 1
	aX = aU - T
	if aX != 0 {
		R = R + T
		S = S + T
		aU = aX
		goto ak
	}
	U = Q
	goto p
ao:
	base.MemoryCopy(m, y, f, h)
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	a4 = X
	a5 = 0
	goto at
ar:
	base.MemoryCopy(m, a2, l0, a3)
	goto as
au:
	Fn9438(m, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto q
	goto q
}
func Fn13723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, av, b, aw, ax, ay, L, az, N, aA, aB, aC, aD, aE, aF, d int32
	var aG, aH, aI, aJ, e, u, aK, O, aL, v, q, P, Q, aM, aN, aO int32
	var aP, aQ, aR, aS, R, aT, aU, aV, aW, aX, aY, aZ, w, a0, h, a1 int32
	var a2, a3, a4, x, a5, S, a6, a7, a8, T, f, r, s, U, t, n int32
	var a9, y, ba, V, bb, bc, bd, be, bf, W, X, bg, bh, bi, o, bj int32
	var Y, bk, Z, bl, z, bm, bn, bo, bp, bq, A, br, aa, ab, ac, i int32
	var j, ad, bs, ae, bt, bu, bv, B, C, D, E, af, bw, ag, bx, by int32
	var ah, ai, k, l, aj, bz, ak, bA, bB, bC, F, G, H, I, al, bD int32
	var am, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, an, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ao, b2, ap, b3, aq, b4 int32
	var b5, ar, b6, as, b7, J, b8, b9, ca, at, p, K, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, c int32
	var ck, au, cl, cm int64
	g = 0
	av = m.G0
	b = av - 752
	m.G0 = b
	if l2 == g {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if L == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	N = az
o:
	if N == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	aB = Fn15113(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto f
	}
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8982577, 203, 8607211)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 752
	return c
m:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8982577, 195, 8607211)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		c = g
		goto b
	}
a:
	return 0
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if d == 0 {
		goto p
	}
	if d == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aJ
r:
	if l3 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u-770) < 2 {
		goto g
	}
	switch u - 65277 {
	case 0, 2:
		goto g
	case 1:
		goto c
	default:
	}
	if u != 256 {
		goto c
	}
g:
	if e == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = aK & 983047
t:
	if O != 2 {
		goto c
	}
	if e == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aL
v:
	if v < 2 {
		goto c
	}
	q = l1 + 24
	P = l2
w:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if Q != aM {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = Fn16293(m, aQ, Q, v, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 < aR {
		goto y
	}
	Fn14959(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn14960(m, 8982577, 232, 8607211)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = g
	goto b
n:
	N = 0
	goto o
p:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8982577, 209, 8607211)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = g
	goto b
q:
	e = 0
	goto r
c:
	if e == 0 {
		goto z
	}
	if d == 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aZ
B:
	if w == 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = a0
D:
	if h == 0 {
		goto E
	}
	if l2 == 1 {
		goto h
	}
	if d == 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	x = a4
G:
	if x == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	S = a5
I:
	if S&8388608 != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8982577, 258, 8607211)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 406)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = g
	goto b
s:
	O = 0
	goto t
u:
	v = 0
	goto v
x:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8982577, 227, 8607211)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = g
	goto b
y:
	R = P - 1
	if R == 0 {
		goto c
	}
	q = q + 44
	P = R
	goto w
z:
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8982577, 239, 8607211)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = g
	goto b
A:
	w = 0
	goto B
C:
	h = 0
	goto D
E:
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8982577, 246, 8607211)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 186)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = g
	goto b
h:
	T = l0 + 2454
	f = b + 208
	r = l1 + 4
	s = b + 624
	U = l2
J:
	t = r + 4
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	if d == 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	y = a9
L:
	if y == 0 {
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)+16))
	V = ba
N:
	if V&2097152 != 0 {
		goto O
	}
	if l3 != 0 {
		goto i
	}
P:
	A = 0
	if n == A {
		c = A
		goto b
	}
	br = base.I32_rem_u_s(n, h)
	if br != 0 {
		c = A
		goto b
	}
i:
	aa = U - 1
	if aa != 0 {
		f = f + 13
		r = r + 44
		s = s + 4
		U = aa
		goto J
	}
	if l2 == 1 {
		goto j
	}
	ab = l2 & 3
	ac = 0
	if 4 <= uint32(l2) {
		goto Q
	}
	C = ac
R:
	D = C*44 + l1 + 20
	E = b + 80 + C<<2
	af = ab
S:
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	ag = af - 1
	if ag != 0 {
		D = D + 44
		E = E + 4
		af = ag
		goto S
	}
T:
	bx = Fn15074(m, d, 34, l2, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx <= 0 {
		goto U
	}
	ah = l2 & 3
	ai = 0
	if 4 <= uint32(l2) {
		goto V
	}
	G = ai
W:
	H = G*44 + l1 + 24
	I = b + 80 + G<<2
	al = ah
X:
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	am = al - 1
	if am != 0 {
		H = H + 44
		I = I + 4
		al = am
		goto X
	}
Y:
	bE = Fn15074(m, d, 35, l2, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if 0 < bE {
		goto Z
	}
aa:
	Fn14959(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14960(m, 8982577, 340, 8607211)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 406)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = 0
	goto b
F:
	x = 0
	goto G
H:
	S = 0
	goto I
k:
	o = 8
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(bj)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	bk = Y<<(uint(o)%32) | int32(uint32(Y)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(f+9))) = uint16(bk)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	bl = Z<<(uint(o)%32) | int32(uint32(Z)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(f+11))) = uint16(bl)
	z = Fn15074(m, d, 22, 13, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if z <= 0 {
		goto ab
	}
	if l3 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = n + z
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bq + z
	goto i
K:
	y = 0
	goto L
M:
	V = 0
	goto N
O:
	if l3 != 0 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+2484))
	if !(uint32(bb+bc) <= uint32(n)) {
		c = 0
		goto b
	}
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bd != 0 {
		goto ad
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+2452))
	*(*int64)(unsafe.Add(a, uint32(f))) = ck
	bh = Fn13768(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto k
	}
	c = 0
	goto b
ad:
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f+2))) = be
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(bf)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	X = 8
	bg = W<<(uint(X)%32) | int32(uint32(W)>>(uint(X)%32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bg)
	goto k
ab:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8982577, 302, 8607211)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c = 0
	goto b
U:
	Fn14959(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn14960(m, 8982577, 327, 8607211)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 406)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = 0
	goto b
j:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bL != 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+2592))
	if bM == 0 {
		goto e
	}
	if l3 != 0 {
		goto ae
	}
	an = 0
af:
	bO = Fn15074(m, d, 42, an, l0+2452)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 0 < bO {
		goto e
	}
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8982577, 360, 8607211)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c = 0
	goto b
Q:
	i = b + 80
	j = l1
	ad = ac
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	ae = 4
	bt = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	*(*int32)(unsafe.Add(a, uint32(i+ae))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(j+108)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(j+152)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bv
	B = ad + ae
	if l2&-4 != B {
		i = i + 16
		j = j + 176
		ad = B
		goto ag
	}
	if ab == 0 {
		goto T
	}
	C = B
	goto R
V:
	k = b + 80
	l = l1
	aj = ai
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	ak = 4
	bA = *(*int32)(unsafe.Add(a, uint32(l+68)))
	*(*int32)(unsafe.Add(a, uint32(k+ak))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l+112)))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l+156)))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bC
	F = aj + ak
	if l2&-4 != F {
		k = k + 16
		l = l + 176
		aj = F
		goto ah
	}
	if ah == 0 {
		goto Y
	}
	G = F
	goto W
Z:
	bG = Fn15074(m, d, 36, l2, b+624)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if 0 < bG {
		goto j
	}
	goto aa
e:
	if l2 != 1 {
		goto ai
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+624))
	bZ = Fn15064(m, d, bW, b+76, bX, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto aj
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b1
	ao = 1
	if l3 != 0 {
		c = ao
		goto b
	}
	if e == 0 {
		goto ak
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = b2 & 983047
al:
	if ap == 6 {
		goto am
	}
	if e == 0 {
		goto an
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = b5 & 983047
ao:
	if ar == 7 {
		goto ap
	}
	if h == 1 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(J-770) < 2 {
		goto l
	}
	switch J - 65277 {
	case 0, 2:
		goto l
	case 1:
		goto d
	default:
	}
	if J != 256 {
		goto d
	}
l:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b8 + h
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b9 + h
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ca - h
d:
	if l4 == 0 {
		c = ao
		goto b
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = at
	p = b + 32
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(p))) = 8972119
	K = b + 12
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	au = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(K))) = au
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	cl = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cm
	cc = Fn15075(m, d, b+32)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto aq
	}
	c = 1
	goto b
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	an = base.B2i32(bN == 0)
	goto af
ai:
	Fn14959(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn14960(m, 8982577, 367, 8607211)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c = 0
	goto b
aj:
	c = 0
	goto b
ak:
	ap = 0
	goto al
am:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b3 + aq
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b4 + aq
	goto d
an:
	ar = 0
	goto ao
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	as = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b6 + as
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b7 + as
	goto d
aq:
	Fn14959(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn14960(m, 8982577, 409, 8607211)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c = at
	goto b
}
func Fn15954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, bR, bS, az, bT, aA, aB, aC, aD, aE, E, bU, bV, bW, bX, aF int32
	var U, aG, bY, aH, aI, F, bZ, b0, b1, b2, b3, g, b4, aJ, aK, x int32
	var b5, aL, k, b6, aM, b7, b8, b9, ca, cb, cc, aN, cd, ce, V, cf int32
	var cg, d, aO, aP, aQ, aR, ch, ci, cj, ck, cl, cm, W, cn, co, aS int32
	var G, cp, cq, aT, cr, aU, cs, ct, cu, aV, aW, cv, cw, X, cx, aX int32
	var c, cy, cz, cA, Y, cB, cC, aY, cD, cE, cF, cG, aZ, cH, h, a0 int32
	var a1, cI, cJ, cK, cL, cM, cN, cO, a2, cP, a3, b, e, cQ, H, I int32
	var a4, a5, a6, J, Z, aa, cR, a7, cS, K, a8, q, a9, cT, ba, bb int32
	var r, bc, bd, ab, ac, ad, cU, ae, cV, y, be, s, bf, cW, bg, bh int32
	var L, bi, bj, bk, N, af, ag, cX, ah, cY, bl, t, bm, cZ, bn, bo int32
	var O, bp, bq, br, P, ai, aj, c0, ak, c1, z, bs, u, bt, c2, bu int32
	var bv, Q, bw, bx, by, R, al, am, c3, an, c4, v, c5, c6, ao, c7 int32
	var i, f, c8, bz, bA, c9, da, db, bB, dc, S, dd, bC, bD, bE, bF int32
	var de, df, dg, dh, bG, di, A, dj, dk, dl, dm, ap, dn, do, dp, aq int32
	var dq, B, dr, ds, bH, dt, bI, du, bJ, dv, dw, bK, dx, ar, T, dy int32
	var dz, dA, C, dB, bL, dC, bM, w, dD, dE, as, dF, l, n, j, o int32
	var dG, dH, dI, dJ, at, dK, au, dL, av, dM, dN, aw, bN, bO, bP, ax int32
	var dO, dP, dQ, dR, ay, bQ, dS, dT, dU, dV, p, dW int32
	_, _, _, _, _ = cS, cV, cY, c1, c4
	D = 0
	bR = m.G0
	m.G0 = bR - 32
	bS = m.G0
	if bS < D {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(l5)))
	if az != 1 {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if aB == 0 {
		goto g
	}
	aC = aB
	aD = l5 + 8
D:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(aE) < uint32(l1) {
		goto E
	}
	E = l1
F:
	if E != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	p = 1
c:
	dW = m.G0
	m.G0 = dW + 32
	return p
B:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if au == 0 {
		goto I
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	if dL&1 != 0 {
		goto J
	}
K:
	p = au
	goto c
g:
	if l3 == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF == 0 {
		goto i
	}
	U = l3
	aG = aF
L:
	bY = Fn27948(m, 8636211, aG)
	a = m.M
	if bY == 0 {
		goto M
	}
	aH = U + 20
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		U = aH
		aG = aI
		goto L
	}
i:
	F = 0
N:
	if F != 0 {
		goto O
	}
	g = 0
P:
	b4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch b4 - 2 {
	case 0:
		goto Q
	default:
	case 2:
		goto R
	}
S:
	Fn14959(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn14960(m, 8984611, 275, 8800039)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn14961(m, 15, 524550, 8931283, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	p = 0
	goto c
j:
	if az != 3 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, bU)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	au = bW
	goto h
C:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	if bT&1 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if aA == 0 {
		goto j
	}
	aC = aA
	aD = l5 + 20
	goto D
E:
	E = aE
	goto F
G:
	base.MemoryCopy(m, l0, aC, E)
	goto H
a:
	return 0
M:
	F = U
	goto N
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bZ == 4 {
		b3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
		g = b3
		goto P
	}
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8984611, 251, 8800039)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn14961(m, 15, 524550, 8488532, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	p = 0
	goto c
k:
	if l0 == 0 {
		goto l
	}
	if l1 == 0 {
		goto l
	}
	if l2 != 0 {
		goto T
	}
l:
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn14960(m, 8984611, 124, 8800062)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	X = 0
	Fn14961(m, 15, 786690, X, X)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	at = X
m:
	Fn16500(m, aV)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	au = at
	goto h
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if aU != 0 {
		aV = 0
		aW = aU
		goto k
	}
	goto S
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aK = 0
	x = Fn15839(m, 8, 8981317, 148)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if x == 0 {
		W = aK
		goto n
	}
	aL = 0
	k = Fn15839(m, 44, 8987163, 606)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if k != 0 {
		goto U
	}
V:
	Fn15841(m, k, 8987163, 620)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d = 0
W:
	if d == 0 {
		W = aK
		goto n
	}
	if d != 0 {
		goto X
	}
	aO = -1
Y:
	if aO < 0 {
		goto d
	}
	if d != 0 {
		goto Z
	}
	aP = -1
aa:
	if aP < 0 {
		goto d
	}
	if d != 0 {
		goto ab
	}
	aQ = -1
ac:
	if aQ < 0 {
		goto d
	}
	if d != 0 {
		goto ad
	}
	aR = -1
ae:
	if aR < 0 {
		goto d
	}
	ch = Fn16044(m, 25699436, 10412)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if cj&1 == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, _consts[119]))
	cl = Fn15811(m, d+36, ck, x)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto af
	}
d:
	W = d
n:
	Fn16500(m, W)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15841(m, x, 8981317, 157)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	G = 0
ag:
	if G != 0 {
		aV = G
		aW = G
		goto k
	}
	Fn14959(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn14960(m, 8984611, 266, 8800039)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aT = 0
	Fn14961(m, 15, 524328, aT, aT)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	p = 0
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l4
	if aJ != 0 {
		goto ah
	}
	aS = 10243
ai:
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	G = d
	goto ag
U:
	aM = Fn15852(m, 8602530, 8987163, 607)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM == 0 {
		V = aL
		goto o
	}
	b8 = Fn15809(m, 14, k, k+36)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		d = k
		goto W
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if ca == 0 {
		V = aL
		goto o
	}
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8987163, 617, 8878846)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aN = 0
	Fn14961(m, 40, 524303, aN, aN)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	V = ce
o:
	Fn15841(m, V, 8987163, 618)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 10408
	aO = 0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 10409
	aP = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10410
	aQ = 0
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10411
	aR = 0
	goto ae
ah:
	aS = aJ
	goto ai
T:
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	c = Fn16492(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if c == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aX != 0 {
		goto ak
	}
al:
	cH = m.G0
	h = cH - 32
	m.G0 = h
	if c == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if a1 == 0 {
		goto e
	}
	cI = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, 8800159, g)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	v = cI
p:
	m.G0 = h + 32
	if v == 0 {
		goto am
	}
	i = l1 + 1
	f = Fn15839(m, i, 8984611, 147)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if f == 0 {
		goto an
	}
	bA = Fn16495(m, c, v, 2, f, 0, l1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bA <= 0 {
		goto ao
	}
	if l4 == 0 {
		A = D
		goto q
	}
	S = Fn15839(m, i, 8984611, 162)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if S != 0 {
		goto ap
	}
	bC = f
	bD = i
aq:
	bE = 0
	l = bE
	n = bC
	j = bD
	o = bE
b:
	Fn15843(m, o, j, 8984611, 196)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn15843(m, n, j, 8984611, 197)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn15841(m, v, 8984611, 198)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn16494(m, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	at = l
	goto m
aj:
	Fn14959(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn14960(m, 8984611, 129, 8800062)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 15, 524328, Y, Y)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	at = Y
	goto m
ak:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aY&2 != 0 {
		goto ar
	}
	aZ = aY
as:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aZ & -3
	goto al
ar:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	m.T0[cE].(func(*base.Module, int32, int32))(m, c, cC)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = cG
	goto as
e:
	cK = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(h)+27)) = cK
	cL = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cL
	cM = int32(*(*uint16)(unsafe.Add(a, _consts[122])))
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(cM)
	cN = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cN
	cO = 58
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(cO)
	a2 = Fn27955(m, 8800159)
	a = m.M
	if g != 0 {
		goto at
	}
	a3 = a2 + 6
au:
	b = a3 + 2
	e = Fn15838(m, b, 8987163, 383)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if e != 0 {
		goto av
	}
	v = 0
	goto p
at:
	cP = Fn27955(m, g)
	a = m.M
	a3 = cP + a2 + 11
	goto au
av:
	H = h + 24
	if 2 <= uint32(b) {
		goto aw
	}
	if b == 0 {
		a7 = H
		goto ax
	}
	Z = e
	aa = H
r:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cR)
	a7 = aa
ax:
	cS = Fn27955(m, a7)
	a = m.M
	K = 8800159
	a8 = 0
	if b == a8 {
		goto ay
	}
	q = a8
az:
	a9 = e + q
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cT == 0 {
		goto aA
	}
	ba = q + 1
	if b != ba {
		q = ba
		goto az
	}
	ae = K
s:
	cV = Fn27955(m, ae)
	a = m.M
	if g != 0 {
		goto aB
	}
aC:
	z = h + 14
	bs = 0
	if b == bs {
		goto aD
	}
	u = bs
aE:
	bt = e + u
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if c2 == 0 {
		goto aF
	}
	bu = u + 1
	if b != bu {
		u = bu
		goto aE
	}
	an = z
t:
	c4 = Fn27955(m, an)
	a = m.M
	v = e
	goto p
aw:
	I = 0
aG:
	a4 = e + I
	a5 = H + I
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6 == 0 {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a6)
	J = I + 1
	if b-1 != J {
		I = J
		goto aG
	}
	Z = e + J
	aa = H + J
	goto r
aH:
	Z = a4
	aa = a5
	goto r
ay:
	ae = K
	goto s
aA:
	if q == b-1 {
		goto aI
	}
	bb = e + q
	r = 0
aJ:
	bc = r + bb
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[124]))))
	if bd == 0 {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bd)
	ab = r + 1
	if q^-1+b != ab {
		r = ab
		goto aJ
	}
	ac = r + 8800160
	ad = ab + bb
u:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cU)
	ae = ac
	goto s
aI:
	ac = K
	ad = a9
	goto u
aK:
	ac = K + r
	ad = bc
	goto u
aB:
	y = h + 16
	be = 0
	if b == be {
		goto aL
	}
	s = be
aM:
	bf = e + s
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cW == 0 {
		goto aN
	}
	bg = s + 1
	if b != bg {
		s = bg
		goto aM
	}
	ah = y
v:
	cY = Fn27955(m, ah)
	a = m.M
	bl = 0
	if b == bl {
		goto aO
	}
	t = bl
aP:
	bm = e + t
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cZ == 0 {
		goto aQ
	}
	bn = t + 1
	if b != bn {
		t = bn
		goto aP
	}
	ak = g
w:
	c1 = Fn27955(m, ak)
	a = m.M
	goto aC
aL:
	ah = y
	goto v
aN:
	if s == b-1 {
		goto aR
	}
	bh = e + s
	L = 0
aS:
	bi = L + bh
	bj = y + L
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk == 0 {
		goto aT
	}
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bk)
	N = L + 1
	if s^-1+b != N {
		L = N
		goto aS
	}
	af = y + N
	ag = N + bh
x:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(cX)
	ah = af
	goto v
aR:
	af = y
	ag = bf
	goto x
aT:
	af = bj
	ag = bi
	goto x
aO:
	ak = g
	goto w
aQ:
	if t == b-1 {
		goto aU
	}
	bo = e + t
	O = 0
aV:
	bp = O + bo
	bq = g + O
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if br == 0 {
		goto aW
	}
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(br)
	P = O + 1
	if t^-1+b != P {
		O = P
		goto aV
	}
	ai = g + P
	aj = P + bo
y:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(c0)
	ak = ai
	goto w
aU:
	ai = g
	aj = bm
	goto y
aW:
	ai = bq
	aj = bp
	goto y
aD:
	an = z
	goto t
aF:
	if u == b-1 {
		goto aX
	}
	bv = e + u
	Q = 0
aY:
	bw = Q + bv
	bx = z + Q
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by == 0 {
		goto aZ
	}
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(by)
	R = Q + 1
	if u^-1+b != R {
		Q = R
		goto aY
	}
	al = z + R
	am = R + bv
z:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(c3)
	an = al
	goto t
aX:
	al = z
	am = bt
	goto z
aZ:
	al = bx
	am = bw
	goto z
q:
	dj = Fn16498(m, c)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	switch dj + 2 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	B = bA - 1
	if B < 0 {
		goto a2
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bI == 0 {
		goto a3
	}
	du = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = du
a4:
	if bJ <= B {
		goto a5
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = 0
	if ar == T {
		C = T
		goto f
	}
	if B < 0 {
		C = T
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dy <= B {
		C = T
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+B<<2)))
	C = dA
f:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = 1
	if uint32(dB-bL) <= uint32(bL) {
		goto a6
	}
	bM = -1
a7:
	w = bM
A:
	if w < 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	if w != 0 {
		goto a9
	}
ba:
	l = 1
	n = f
	j = i
	o = A
	goto b
ap:
	bF = 0
	de = Fn16497(m, c, v, 2, S, bF, l1, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if 0 < de {
		A = S
		goto q
	}
	Fn14959(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn14960(m, 8984611, 171, 8800062)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bG = 0
	Fn14961(m, 15, 524328, bG, bG)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	l = bF
	n = f
	j = i
	o = S
	goto b
am:
	Fn14959(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn14960(m, 8984611, 142, 8800062)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 15, 524328, ao, ao)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bC = ao
	bD = l1 + 1
	goto aq
an:
	bz = 0
	l = bz
	n = bz
	j = i
	o = D
	goto b
ao:
	Fn14959(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn14960(m, 8984611, 156, 8800062)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bB = 0
	Fn14961(m, 15, 524328, bB, bB)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	l = 0
	n = f
	j = i
	o = D
	goto b
a1:
	Fn14959(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn14960(m, 8984611, 181, 8800062)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 15, 524328, aq, aq)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	l = aq
	n = f
	j = i
	o = A
	goto b
a0:
	Fn14959(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn14960(m, 8984611, 178, 8800062)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 15, 524553, ap, ap)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	l = ap
	n = f
	j = i
	o = A
	goto b
a2:
	Fn14959(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn14960(m, 8987163, 452, 8735128)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bH = 0
	Fn14961(m, 40, 103, bH, bH)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	w = -1
	goto A
a3:
	bJ = -1
	goto a4
a5:
	Fn14959(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn14960(m, 8987163, 456, 8735128)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bK = 0
	Fn14961(m, 40, 102, bK, bK)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	w = -1
	goto A
a6:
	dC = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bM = dC
	goto a7
a8:
	Fn14959(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn14960(m, 8984611, 186, 8800062)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	as = 0
	Fn14961(m, 15, 524328, as, as)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	l = as
	n = f
	j = i
	o = A
	goto b
a9:
	base.MemoryCopy(m, l0, f, w)
	goto ba
I:
	p = 0
	goto c
J:
	av = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if av == 0 {
		goto bb
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	bN = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if uint32(aw) <= uint32(bN) {
		ay = aw
		bQ = av
		goto bc
	}
	bO = aw
	bP = bN
bd:
	ax = Fn15842(m, av, bP, bO+1, 8984611, 291)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if ax == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = ax
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = dR
	bQ = ax
bc:
	if ay != 0 {
		goto bf
	}
bg:
	dS = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(l2)))
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(dS+dT))) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = dV
	goto K
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	dN = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	bO = dM
	bP = dN
	goto bd
be:
	dP = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn15844(m, l0, dP)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	p = 0
	goto c
bf:
	base.MemoryCopy(m, bQ, l0, ay)
	goto bg
}
func Fn16529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ax, c, ay, az, aA, aB, p, aC, aD, aE, aF, aG, e, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, N, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, O, bf, bg, bh, bi, P, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, Q, bv, bw, bx, by, bz, bA, R, S, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, j, q, h, T, bP, U int32
	var bQ, bR, bS, V, l, r, bT, bU, bV, i, bW, W, bX, bY, bZ, b0 int32
	var b1, X, Y, Z, b2, b3, b4, b5, b6, b7, aa, b8, b9, ca, cb, ab int32
	var ac, cc, ad, k, ae, af, cd, ce, cf, cg, ch, b, ci, ag, cj, f int32
	var ah, ck, g, ai, cl, cm, aj, cn, ak, s, co, cp, cq, B, cr, cs int32
	var ct, cu, cv, al, n, cw, cx, C, t, cy, cz, cA, u, cB, cC, cD int32
	var cE, cF, am, cG, cH, cI, cJ, an, cK, cL, ao, cM, ap, v, cN, cO int32
	var cP, D, cQ, cR, cS, cT, cU, aq, o, cV, cW, E, w, cX, cY, cZ int32
	var x, c0, c1, c2, c3, c4, ar, c5, c6, c7, c8, as, F, at, G, c9 int32
	var da, y, db, dc, dd, au, H, av, I, de, df, z, dg, dh, J, di int32
	var K, dj, aw, dk, dl, dm, L, dn, do, dp, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bw, bz, bQ, bZ, b6, b8, cl, cr, ct, cw, cB, cD, cG, cI, cK, cQ
	_, _, _, _, _, _, _, _, _, _ = cS, cV, c0, c2, c5, c7, dc, dg, dk, do
	A = 0
	ax = m.G0
	c = ax - 128
	m.G0 = c
	ay = Fn14242(m, l0, 9337217, 13)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		d = A
		goto b
	}
	aA = Fn14242(m, l0, 9337471, 10)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		d = A
		goto b
	}
	p = Fn16877(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if uint32(p) <= 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 9355702
	aF = Fn14268(m, l0, 9344345, c+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 < aF {
		goto h
	}
	d = 0
b:
	m.G0 = c + 128
	return d
a:
	return 0
h:
	e = 0
	aH = Fn14242(m, l0, 9157152, 22)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH <= 0 {
		d = e
		goto b
	}
	aJ = Fn16530(m, l0, l1+4, 12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		d = e
		goto b
	}
	aL = Fn14245(m, l0, 9355080)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL <= 0 {
		d = e
		goto b
	}
	aN = Fn14245(m, l0, 9298438)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN <= 0 {
		d = e
		goto b
	}
	aP = Fn16531(m, l0, l1+20, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 32
	aR = Fn14268(m, l0, 8989047, c+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		d = e
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	N = 0
	aU = Fn14057(m, l0, aT, N, N)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU <= 0 {
		d = e
		goto b
	}
	aW = Fn14242(m, l0, 9355080, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW <= 0 {
		d = e
		goto b
	}
	aY = Fn14242(m, l0, 9301480, 17)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY <= 0 {
		d = e
		goto b
	}
	a0 = Fn14242(m, l0, 9296682, 24)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		d = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a3 = Fn14527(m, l0, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		d = e
		goto b
	}
	a5 = Fn14242(m, l0, 9297514, 25)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 <= 0 {
		d = e
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a8 = Fn14527(m, l0, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		d = e
		goto b
	}
	ba = Fn14242(m, l0, 9355080, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 32
	bc = Fn14268(m, l0, 8989028, c - -64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		d = e
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	O = 0
	bf = Fn14057(m, l0, be, O, O)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		d = e
		goto b
	}
	bh = Fn14242(m, l0, 9355080, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh <= 0 {
		d = e
		goto b
	}
	P = c + 124
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if P != 0 {
		goto r
	}
s:
	bm = Fn14242(m, l0, 9337137, 33)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 9355702
	bo = Fn14268(m, l0, 9296300, c+48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		d = e
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	br = Fn14043(m, l0, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br <= 0 {
		d = e
		goto b
	}
	bt = Fn14245(m, l0, 9355080)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		d = e
		goto b
	}
	Q = Fn16834(m, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if Q == 0 {
		goto t
	}
	bz = Fn15613(m, l0, Q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
u:
	R = c + 120
	S = c + 124
	if S != 0 {
		goto v
	}
w:
	if R != 0 {
		goto x
	}
y:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if bD != 0 {
		goto z
	}
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bJ == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 9355702
	bK = Fn14268(m, l0, 9297413, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK <= 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bN = Fn16532(m, l0, bM, 12)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto i
	}
d:
	d = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = p + 1
	aD = Fn14268(m, l0, 9343381, c+96)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 < aD {
		goto h
	}
	d = 0
	goto b
r:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9355702
	bw = Fn14268(m, l0, 9301863, c+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn16490(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto u
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	goto w
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	goto y
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	q = m.G0
	h = q + -64
	m.G0 = h
	T = 1
	if j == 0 {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	U = bP
C:
	if U <= 0 {
		k = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8526865
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 8
	bQ = Fn14268(m, l0, 9337070, q+-16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if j == 0 {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	V = bS
E:
	if V <= 0 {
		k = T
		goto c
	}
	l = A
F:
	r = 0
	if j == r {
		i = r
		goto e
	}
	if l < 0 {
		i = r
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT <= l {
		i = r
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+l<<2)))
	i = bV
e:
	if i == 0 {
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	W = bW
H:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 12
	bX = Fn14268(m, l0, 8558177, q+-32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX <= 0 {
		goto I
	}
	bZ = Fn14043(m, l0, W)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if i == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = base.B2i32(0 < b1)
K:
	if X != 0 {
		goto L
	}
	Y = 9355702
M:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	Z = 0
	b2 = Fn14268(m, l0, 9313423, q+-48)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 <= 0 {
		k = Z
		goto c
	}
	b4 = Fn16719(m, l0, i, 16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto N
	}
O:
	ca = Fn14242(m, l0, 9355080, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca <= 0 {
		k = Z
		goto c
	}
	ab = 1
	ac = l + ab
	if j == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = cc
Q:
	if ac < ad {
		l = ac
		goto F
	}
	k = ab
c:
	m.G0 = h - -64
	if k == 0 {
		goto R
	}
	ae = c + 120
	af = c + 124
	if ae != 0 {
		goto S
	}
T:
	if af != 0 {
		goto U
	}
V:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cf = Fn16531(m, l0, cd, ce)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf <= 0 {
		goto W
	}
	ch = m.G0
	b = ch - 208
	m.G0 = b
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if ci == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if ag != 0 {
		goto X
	}
	f = 0
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if ah != 0 {
		goto Z
	}
	g = 0
aa:
	if f != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cI = Fn14268(m, l0, 9338407, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
ac:
	if g != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c7 = Fn14268(m, l0, 9338428, b+48)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
ae:
	as = b + 120
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if at == F {
		y = F
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if G == 0 {
		y = F
		goto k
	}
	if as != 0 {
		goto af
	}
ag:
	da = *(*int32)(unsafe.Add(a, uint32(G)+8))
	y = da
k:
	if y != 0 {
		goto ah
	}
ai:
	au = b + 124
	H = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if av == H {
		z = H
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if I == 0 {
		z = H
		goto l
	}
	if au != 0 {
		goto aj
	}
ak:
	df = *(*int32)(unsafe.Add(a, uint32(I)+8))
	z = df
l:
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dg = Fn14268(m, l0, 9297239, b+16)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	di = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J < di {
		goto al
	}
am:
	do = Fn14242(m, l0, 9355080, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
j:
	m.G0 = b + 208
	d = 1
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9355702
	bE = Fn14268(m, l0, 9297436, c+16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE <= 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bH = Fn16532(m, l0, bG, 12)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto d
	}
	goto A
B:
	U = -1
	goto C
D:
	V = -1
	goto E
G:
	W = 0
	goto H
I:
	k = 0
	goto c
J:
	X = 0
	goto K
L:
	Y = 8718827
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(h))) = 16
	b6 = Fn14268(m, l0, 8558177, h)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if i != 0 {
		goto an
	}
	aa = 0
ao:
	b8 = Fn16526(m, l0, aa)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto O
an:
	aa = i + 8
	goto ao
P:
	ad = -1
	goto Q
R:
	d = 0
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(ae))) = l1 + 80
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(af))) = l1 + 72
	goto V
W:
	d = 0
	goto b
X:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = cj
	goto Y
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = ck
	goto aa
ab:
	ai = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	cl = Fn14268(m, l0, 8558105, b+96)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	if f == aj {
		goto ap
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = cn
aq:
	if ak <= 0 {
		goto m
	}
	s = 0
	if f == s {
		B = s
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if co <= s {
		B = s
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+0)))
	B = cq
n:
	cr = Fn16076(m, b+128, 80, B, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn14245(m, l0, b+128)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	if f == 0 {
		goto ar
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	al = cv
as:
	if al < 2 {
		goto m
	}
	n = 2
at:
	cw = Fn14245(m, l0, 9298037)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	C = n - 1
	t = 0
	if f == t {
		u = t
		goto f
	}
	if C < 0 {
		u = t
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy <= C {
		u = t
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+C<<2)))
	u = cA
f:
	cB = Fn16076(m, b+128, 80, u, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn14245(m, l0, b+128)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	if f == 0 {
		goto au
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cF
av:
	if n < am {
		n = n + 1
		goto at
	}
m:
	cG = Fn14245(m, l0, 9355080)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto ac
ap:
	ak = -1
	goto aq
ar:
	al = -1
	goto as
au:
	am = -1
	goto av
ad:
	an = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cK = Fn14268(m, l0, 8558126, b - -64)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	if g == ao {
		goto aw
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = cM
ax:
	if ap <= 0 {
		goto o
	}
	v = 0
	if g == v {
		D = v
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if cN <= v {
		D = v
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+0)))
	D = cP
p:
	cQ = Fn16076(m, b+128, 80, D, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = Fn14245(m, l0, b+128)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	if g == 0 {
		goto ay
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = cU
az:
	if aq < 2 {
		goto o
	}
	o = 2
aA:
	cV = Fn14245(m, l0, 9298037)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	E = o - 1
	w = 0
	if g == w {
		x = w
		goto g
	}
	if E < 0 {
		x = w
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if cX <= E {
		x = w
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+E<<2)))
	x = cZ
g:
	c0 = Fn16076(m, b+128, 80, x, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn14245(m, l0, b+128)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	if g == 0 {
		goto aB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = c4
aC:
	if o < ar {
		o = o + 1
		goto aA
	}
o:
	c5 = Fn14245(m, l0, 9355080)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ae
aw:
	ap = -1
	goto ax
ay:
	aq = -1
	goto az
aB:
	ar = -1
	goto aC
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	db = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	dc = Fn14268(m, l0, 9307965, b+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ai
aj:
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(au))) = de
	goto ak
al:
	K = J
aD:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(K+z))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	if K != 0 {
		goto aE
	}
	aw = 9355702
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	dk = Fn14268(m, l0, 9014743, b)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	L = dm + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L < dn {
		K = L
		goto aD
	}
	goto am
aE:
	aw = 9158226
	goto aF
}
func Fn19090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, a6, a7, af, a8, ag, n, E, O, ah, a9, P, ba, b, ai, aj int32
	var bb, ak, bc, bd, Q, be, bf, t, bg, bh, u, bi, bj, f, bk, bl int32
	var g, al, am, an, R, S, T, p, c, j, q, U, d, e, v, h int32
	var V, w, bm, F, bn, ao, bo, bp, ap, bq, br, aq, bs, bt, ar, bu int32
	var as, at, G, au, bv, H, x, W, bw, bx, by, av, bz, X, aw, ax int32
	var ay, y, Y, bA, bB, bC, az, bD, aA, aB, aC, Z, bE, aD, I, aE int32
	var aF, z, i, aG, bF, aH, bG, aI, J, aJ, k, aK, bH, bI, aa, aL int32
	var K, aM, aN, aO, aP, aQ, bJ, aR, ab, bK, bL, L, A, aS, bM, bN int32
	var aT, bO, aU, aV, bP, bQ, aW, bR, ac, aX, aY, r, bS, bT, bU, ad int32
	var B, bV, N, bW, aZ, bX, bY, a0, bZ, b0, a1, b1, b2, a2, a3, b3 int32
	var b4, b5, b6, ae, b7, b8, b9, o, ca, C, cb, cc, cd, D, ce int32
	var cf, cg, a4, a5, ch, ci, l int64
	_, _, _ = bv, bF, bG
	s = 0
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < s {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if af != 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = Fn15712(m, cb, l1, l2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	D = cc
c:
	ce = m.G0
	m.G0 = ce + 32
	return D
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a8 == 0 {
		goto l
	}
	if uint32(af) < uint32(l2) {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = l0 + 112
	O = l0 + 28
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = m.G0
	b = ba - 688
	m.G0 = b
	if 1048575 < uint32(ah) {
		C = s
		goto d
	}
	ai = b + 448 | 8
	aj = Fn15101(m, n, 9175069)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aj != 0 {
		goto n
	}
	bc = Fn15101(m, n, 9201853)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto o
	}
	be = Fn15101(m, n, 9181682)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto p
	}
	bg = Fn15101(m, n, 9171683)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto q
	}
	bi = Fn15101(m, n, 9180403)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto r
	}
	bk = Fn15101(m, n, 9193378)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto s
	}
	if E == 0 {
		C = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	C = s
d:
	m.G0 = b + 688
	D = C
	goto c
l:
	if l2 == 13 {
		cf = *(*int64)(unsafe.Add(a, uint32(l1)+5))
		*(*int64)(unsafe.Add(a, uint32(l0)+33)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cg
		ag = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag
		D = ag
		goto c
	}
	D = 0
	goto c
m:
	D = 0
	goto c
e:
	e = base.I32_ctz(c)
	v = int32(uint32(p+c+255)>>(uint(e)%32)) + 1
	h = l2 + 13
	if c != 0 {
		goto t
	}
u:
	if 128 < uint32(P) {
		C = s
		goto d
	}
	if P != 0 {
		goto v
	}
w:
	V = 0
x:
	w = b + 320 + V
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	F = 54
	bn = bm ^ F
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bn)
	ao = w + 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bp = bo ^ F
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bp)
	ap = w + 2
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	br = bq ^ F
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(br)
	aq = w + 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bt = bs ^ F
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bt)
	ar = V + 4
	if c != ar {
		V = ar
		goto x
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	as = c - 1
	at = ah + 13
	G = int32(uint32(as+(d+at)-p) >> (uint(e) % 32))
	au = G - v
	bv = base.B2i32(uint32(v) < uint32(G))
	if uint32(v) < uint32(G) {
		goto y
	}
	H = 0
z:
	x = (c + h) << 3
	if aj == 0 {
		goto A
	}
	if d != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(q-8))) = x
D:
	if H == 0 {
		goto f
	}
	ch = *(*int64)(unsafe.Add(a, uint32(O)+5))
	*(*int64)(unsafe.Add(a, uint32(b)+197)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	av = c - 13
	if av != 0 {
		goto E
	}
F:
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, b+192)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	X = int32(uint32(H) >> (uint(e) % 32))
	if uint32(X) < 2 {
		goto f
	}
	aw = X - 1
	ax = 3
	ay = aw & ax
	if uint32(ax) <= uint32(X-2) {
		goto G
	}
	aB = 1
H:
	aC = ay
	Z = aB*c + l1 - 13
I:
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, Z)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aD = aC - 1
	if aD != 0 {
		aC = aD
		Z = Z + c
		goto I
	}
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	if uint32(v) < uint32(G) {
		goto J
	}
	I = 0
K:
	aE = I + v
	if uint32(I) <= uint32(aE) {
		goto L
	}
M:
	r = Fn15015(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if r == 0 {
		goto N
	}
	bT = Fn15022(m, r, n)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT <= 0 {
		o = 0
		goto b
	}
	ad = 0
O:
	B = b + 320 + ad
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	N = 106
	bW = bV ^ N
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bW)
	aZ = B + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	bY = bX ^ N
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(bY)
	a0 = B + 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	b0 = bZ ^ N
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(b0)
	a1 = B + 3
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	b2 = b1 ^ N
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(b2)
	a2 = ad + 4
	if c != a2 {
		ad = a2
		goto O
	}
	a3 = 0
	b3 = Fn15023(m, r, b+320, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 <= 0 {
		o = a3
		goto b
	}
	b5 = Fn15023(m, r, b+128, p)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 <= 0 {
		o = a3
		goto b
	}
	ae = 1
	b7 = Fn15024(m, r, l0+48, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if E == 0 {
		o = ae
		goto b
	}
	if b7 == 0 {
		o = ae
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	o = ae
b:
	Fn15016(m, r)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		C = o
		goto d
	}
a:
	return 0
n:
	ak = b + 464
	base.MemoryFill(m, b+480, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(ak))) = -1167088121787636991
	p = 16
	c = 64
	j = 13832
	q = ai
	U = 13831
	d = 8
	goto e
g:
	p = R
	c = 64
	j = S
	q = ai
	U = T
	d = 8
	goto e
o:
	Q = b + 464
	base.MemoryFill(m, b+484, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(Q))) = -1167088121787636991
	R = 20
	S = 13834
	T = 13833
	goto g
p:
	t = b + 464
	base.MemoryFill(m, b+496, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(t)+108)) = 28
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(t))) = 3926247204440088280
	R = 28
	S = 13836
	T = 13835
	goto g
q:
	u = b + 464
	base.MemoryFill(m, b+496, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(u))) = -4942790177982912921
	R = 32
	S = 13836
	T = 13835
	goto g
h:
	p = al
	c = 128
	j = am
	q = b + 464
	U = an
	d = 16
	goto e
r:
	f = b + 464
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(f))) = -3766243637369397544
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = a4
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(f)+208)) = 206158430208
	al = 48
	am = 13838
	an = 13837
	goto h
s:
	g = b + 464
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(g))) = 7640891576956012808
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(g)+208)) = 274877906944
	al = 64
	am = 13838
	an = 13837
	goto h
t:
	base.MemoryFill(m, b+320, int32(0), c)
	goto u
v:
	base.MemoryCopy(m, b+320, a9, P)
	goto w
y:
	H = au * c
	goto z
A:
	W = d - 4
	if W != 0 {
		goto P
	}
Q:
	bw = int32(uint32(x) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+448+W))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(q-1))) = uint8(x)
	bx = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(q-2))) = uint8(bx)
	by = int32(uint32(x) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(q-3))) = uint8(by)
	goto D
P:
	base.MemoryFill(m, b+448, int32(0), W)
	goto Q
B:
	base.MemoryFill(m, b+448, int32(0), d)
	goto C
E:
	base.MemoryCopy(m, b+192|13, l1, av)
	goto F
G:
	y = l1 - 13
	Y = 0
R:
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, y+c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, y+c<<1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, y+c*3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	az = y + c<<2
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, az)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aA = Y + 4
	if aw&-4 != aA {
		y = az
		Y = aA
		goto R
	}
	if ay == 0 {
		goto f
	}
	aB = Y + 5
	goto H
J:
	I = au
	goto K
L:
	aF = h & as
	z = H
	i = I
S:
	aG = -1
	bF = base.B2i32(i == int32(uint32(d+h)>>(uint(e)%32)))
	if i == int32(uint32(d+h)>>(uint(e)%32)) {
		goto T
	}
	aH = aG
U:
	bG = base.B2i32(i == int32(uint32(h)>>(uint(e)%32)))
	if i == int32(uint32(h)>>(uint(e)%32)) {
		goto V
	}
	aI = aH
W:
	if i == int32(uint32(d+h)>>(uint(e)%32)) {
		goto X
	}
	J = 0
Y:
	aJ = J ^ -1
	k = 0
Z:
	aK = k + z
	if uint32(aK) < 13 {
		goto aa
	}
	if uint32(at) <= uint32(aK) {
		aa = 0
		goto i
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k+(z+(l1-13))))))
	aa = bI
i:
	if uint32(aF) <= uint32(k) {
		goto ab
	}
	aL = 0
ac:
	if i == int32(uint32(h)>>(uint(e)%32)) {
		goto ad
	}
	K = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = K
	aM = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aM
	aN = aM&aa | K&128
	if uint32(k) <= uint32(aF) {
		goto af
	}
	aO = 0
ag:
	if i == int32(uint32(h)>>(uint(e)%32)) {
		goto ah
	}
	aP = aN
ai:
	aQ = aP & aI
	if uint32(c-d) <= uint32(k) {
		goto aj
	}
	aR = aQ
ak:
	*(*uint8)(unsafe.Add(a, uint32(k+b))) = uint8(aR)
	ab = k + 1
	if c != ab {
		k = ab
		goto Z
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.T0[U].(func(*base.Module, int32, int32))(m, b+464, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	L = b
	A = b + 128
	aS = p
al:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if i == int32(uint32(d+h)>>(uint(e)%32)) {
		goto am
	}
	aT = 0
an:
	bO = bM | aT
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bO)
	aU = 1
	aV = A + aU
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(L+aU))))
	if i == int32(uint32(d+h)>>(uint(e)%32)) {
		goto ao
	}
	aW = 0
ap:
	bR = bP | aW
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(bR)
	ac = 2
	aX = aS - ac
	if aX != 0 {
		L = L + ac
		A = A + ac
		aS = aX
		goto al
	}
	aY = i + 1
	if uint32(aY) <= uint32(aE) {
		z = ab + z
		i = aY
		goto S
	}
	goto M
T:
	aH = 0
	goto U
V:
	aI = aG
	goto W
X:
	J = 255
	goto Y
aa:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k+(z+O)))))
	aa = bH
	goto i
ab:
	aL = 255
	goto ac
ad:
	K = aL
	goto ae
af:
	aO = aN
	goto ag
ah:
	aP = aO
	goto ai
aj:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+(b+448+(d-c))))))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aJ
	aR = aQ&aJ&255 | J&bJ
	goto ak
am:
	aT = bN
	goto an
ao:
	aW = bQ
	goto ap
N:
	o = 0
	goto b
}
func Fn19458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, aF, b, X, v, l, w, n, o, p, q, r, aG, aH, aI, aJ int32
	var aK, aL, A, aM, aN, aO, s, c, f, h, i, j, Y, Z, aP, aQ int32
	var aR, aS, aa, aT, aU, y, g, I, t, d, e, J, aV, aW, K, aX int32
	var ab, aY, aZ, a0, a1, a2, a3, C, a4, a5, a6, a7, x, a8, a9, ac int32
	var ba, bb, bc, bd, ad, be, ae, bf, bg, bh, af, bi, bj, ag, bk, bl int32
	var bm, ah, bn, L, D, bo, N, bp, bq, br, ai, bs, bt, bu, bv, O int32
	var bw, bx, aj, by, bz, bA, bB, ak, P, al, am, B, bC, bD, an, bE int32
	var bF, bG, bH, bI, bJ, E, bK, ao, ap, bL, aq, ar, bM, as, at, au int32
	var Q, R, F, bN, bO, bP, bQ, av, bR, bS, bT, bU, bV, bW, G, bX int32
	var bY, aw, bZ, b0, b1, b2, b3, b4, b5, b6, ax, b7, z, S, ay, az int32
	var aA, T, b8, b9, ca, cb, U, V, cc, cd, ce, cf, aB, cg, aC, W int32
	var ch, ci, aD, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, H, cu int32
	var cv, cw, cx, cy, aE, cz, cA, cB, cC, k int32
	var cD, cE, cF, cG, cH, cI int64
	u = 0
	aF = m.G0
	b = aF - 256
	m.G0 = b
	if l0 == u {
		k = u
		goto c
	}
	if l1 == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 0 {
		goto f
	}
	v = l1
	l = u
	w = X
	n = u
	o = u
	p = u
	q = u
	r = u
r:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch aG - 97 {
	case 0:
		goto s
	default:
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
	case 3:
		goto t
	case 12:
		goto u
	case 15:
		goto v
	case 18:
		goto w
	}
d:
	Y = v + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		v = Y
		l = s
		w = Z
		n = c
		o = f
		p = h
		q = i
		r = j
		goto r
	}
	if j == 0 {
		goto m
	}
	aP = Fn15875(m, b+228, b+80, 128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch aU - 1 {
	case 0:
		goto y
	default:
	case 5:
		goto z
	}
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8983269, 367, 8892141)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	Fn14961(m, 57, 524556, 8961110, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
e:
	Fn15888(m, b+228)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	k = 0
c:
	m.G0 = b + 256
	return k
f:
	k = 1
	goto c
h:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8965987, A, 8613700)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	Fn14961(m, 57, 252, 8908320, b - -64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = 0
	goto c
w:
	aL = Fn27948(m, 8685763, w+1)
	a = m.M
	if aL != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if n == 0 {
		s = l
		c = v
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	A = 121
	goto h
v:
	aK = Fn27948(m, 8852562, w+1)
	a = m.M
	if aK != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if o == 0 {
		s = l
		c = n
		f = v
		h = p
		i = q
		j = r
		goto d
	}
	A = 110
	goto h
u:
	aJ = Fn27948(m, 8445218, w+1)
	a = m.M
	if aJ != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if p == 0 {
		s = l
		c = n
		f = o
		h = v
		i = q
		j = r
		goto d
	}
	A = 99
	goto h
t:
	aI = Fn27948(m, 8445567, w+1)
	a = m.M
	if aI != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if q == 0 {
		s = l
		c = n
		f = o
		h = p
		i = v
		j = r
		goto d
	}
	A = 75
	goto h
s:
	aH = Fn27948(m, 8893004, w+1)
	a = m.M
	if aH != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if l == 0 {
		s = v
		c = n
		f = o
		h = p
		i = q
		j = v
		goto d
	}
	A = 64
	goto h
a:
	return 0
m:
	if f == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cg == 4 {
		goto A
	}
	ck = Fn15909(m, f, aB)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto i
	}
	k = 0
	goto c
x:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8983269, 331, 8892141)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 57, 524303, aa, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	k = 0
	goto c
B:
	ax = b + 76
	if ax == 0 {
		goto C
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+228)+12))
	*(*int32)(unsafe.Add(a, uint32(ax))) = b7
C:
	z = b + 228
	S = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ay == S {
		goto D
	}
	T = ay
E:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if b8&1 != 0 {
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	U = T + cb
n:
	V = U
G:
	Fn15888(m, b+228)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if V != 0 {
		goto H
	}
I:
	k = 0
	goto c
o:
	b4 = Fn15880(m, b+228)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto B
	}
	goto e
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	switch ad + 4 {
	case 0:
		goto J
	default:
		L = ad
	case 3:
		goto K
	}
L:
	if 1 < uint32(L+3) {
		B = L
		goto M
	}
	D = -1
N:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = Fn15111(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if N <= 0 {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	bv = Fn14336(m, bu)
	a = m.M
	O = base.I32_div_s(bv+7, int32(8))
	if base.B2i32(3 <= O)&base.B2i32(N <= O-2) == 0 {
		goto P
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	bB = Fn14336(m, bA)
	a = m.M
	if bB&7 == 1 {
		goto Q
	}
	ak = -2
R:
	P = O - N + ak
	if P < D {
		goto S
	}
	al = D
T:
	if D < 0 {
		goto U
	}
	am = al
V:
	B = am
M:
	if B < 0 {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if B < bF {
		goto X
	}
	E = b + 208
	if E == 0 {
		goto Y
	}
	bK = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bK
	cD = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(E))) = cE
	ao = 1
Z:
	if ao == 0 {
		goto j
	}
	ap = b + 208
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL
	aq = 1
ab:
	if aq == 0 {
		goto j
	}
	ar = b + 208
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ar == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bM
	as = 1
ad:
	if as == 0 {
		goto j
	}
	at = b + 208
	if at == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = B
	au = 1
af:
	if au == 0 {
		goto j
	}
	Q = b + 208
	R = 0
	F = b + 228
	bN = Fn18672(m, F)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		G = R
		goto k
	}
	if Q == 0 {
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+224)))
	bQ = *(*int32)(unsafe.Add(a, _consts[128]))
	cF = *(*int64)(unsafe.Add(a, uint32(Q)))
	cG = *(*int64)(unsafe.Add(a, _consts[129]))
	cH = *(*int64)(unsafe.Add(a, uint32(b+216)))
	cI = *(*int64)(unsafe.Add(a, _consts[130]))
	av = base.B2i32(base.I64_extend_i32_u(bP^bQ)|(cF^cG|(cH^cI)) == 0)
ah:
	if av != 0 {
		goto p
	}
	bR = Fn19818(m, F, Q)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto p
	}
	G = R
k:
	if G != 0 {
		goto o
	}
j:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8983269, 362, 8892141)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aw = 0
	Fn14961(m, 57, 786691, aw, aw)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto e
y:
	y = b + 228
	g = 11
	I = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t <= 256 {
		goto ai
	}
	switch t - 1094 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	default:
	}
	switch t - 672 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	default:
	}
	if t != 257 {
		x = I
		goto g
	}
	d = 23760113
	e = g
b:
	J = 0
	aV = Fn18672(m, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		x = J
		goto g
	}
	K = 0
	aX = m.G0
	ab = aX - 16
	m.G0 = ab
	aY = Fn15881(m, y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		C = K
		goto l
	}
	a0 = Fn15872(m, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		C = K
		goto l
	}
	a2 = Fn15882(m, y, 5, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		C = K
		goto l
	}
	C = 1
l:
	m.G0 = ab + 16
	if C == 0 {
		x = J
		goto g
	}
	a4 = Fn18667(m, y, -1, d, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		x = J
		goto g
	}
	a6 = Fn18673(m, y)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	x = base.B2i32(a6 != 0)
g:
	if 0 < x {
		goto o
	}
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if x == 0 {
		goto at
	}
	Fn14960(m, 8983269, 346, 8892141)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn14961(m, 57, 524556, 8961521, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
ao:
	d = 23760102
	e = g
	goto b
an:
	d = 23760091
	e = g
	goto b
am:
	d = 23760080
	e = g
	goto b
al:
	d = 23760069
	e = g
	goto b
ak:
	d = 23760058
	e = g
	goto b
aj:
	d = 23760047
	e = g
	goto b
ar:
	d = 23760036
	e = g
	goto b
aq:
	d = 23760025
	e = g
	goto b
ap:
	d = 23760014
	e = g
	goto b
as:
	d = 23760003
	e = g
	goto b
au:
	if t != 64 {
		x = I
		goto g
	}
	d = 23759992
	e = g
	goto b
av:
	d = 23760132
	e = 7
	goto b
aw:
	d = 23759981
	e = g
	goto b
ai:
	if t <= 94 {
		goto ax
	}
	if t == 95 {
		goto av
	}
	if t != 117 {
		x = I
		goto g
	}
	d = 23760124
	e = 8
	goto b
ax:
	switch t - 3 {
	case 0:
		d = 23759970
		e = g
		goto b
	case 1:
		goto aw
	default:
		goto au
	}
at:
	Fn14960(m, 8983269, 343, 8892141)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 57, 786691, ac, ac)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto e
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = Fn15111(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if 0 < ag {
		D = ag
		goto N
	}
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8983269, 286, 8685726)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 57, 122, ah, ah)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto e
K:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = Fn15111(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 < ae {
		L = ae
		goto L
	}
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8983269, 280, 8685726)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 57, 122, af, af)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
O:
	Fn14959(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn14960(m, 8983269, 294, 8685726)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 57, 122, ai, ai)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
P:
	Fn14959(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn14960(m, 8983269, 298, 8685726)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 57, 158, aj, aj)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto e
Q:
	ak = -3
	goto R
S:
	al = P
	goto T
U:
	am = P
	goto V
W:
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8983269, 308, 8685726)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	an = 0
	Fn14961(m, 57, 786691, an, an)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
X:
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8983269, 311, 8685726)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	Fn14961(m, 57, 172, 8960716, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto e
Y:
	ao = 0
	goto Z
aa:
	aq = 0
	goto ab
ac:
	as = 0
	goto ad
ae:
	au = 0
	goto af
p:
	bT = Fn18667(m, F, -1, 23759959, 11)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		G = R
		goto k
	}
	bV = Fn18673(m, F)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	G = base.B2i32(bV != 0)
	goto k
ag:
	av = 1
	goto ah
D:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if az == 0 {
		U = S
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if aA == 0 {
		U = S
		goto n
	}
	T = aA
	goto E
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+8))
	V = T + b9 - ca
	goto G
H:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ce = Fn15929(m, j, V, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto m
	}
	goto I
i:
	if i == 0 {
		goto q
	}
	cq = Fn15927(m, i, l0+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto q
	}
	k = 0
	goto c
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[131])))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	co = Fn15927(m, f, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto i
	}
	k = 0
	goto c
A:
	aC = 1
	W = aB - aC
	if base.B2i32(uint32(W) <= 5)&(int32(base.Ui32(int32(53))>>(uint(W)%32))&aC) != 0 {
		goto ay
	}
	Fn14959(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1460, 8530475)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aD = 0
	Fn14961(m, 57, 786691, aD, aD)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto i
q:
	if h == 0 {
		goto az
	}
	cs = Fn15927(m, h, l0+96)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		k = 0
		goto c
	}
az:
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cu != 4 {
		goto aA
	}
	if uint32(H) <= 4294967291 {
		goto aB
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[132])))
	cB = Fn15927(m, c, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto f
	}
	k = 0
	goto c
aA:
	cv = Fn15909(m, c, H)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto f
	}
	k = 0
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	goto f
aB:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aE = Fn14270(m, cy, cx, 8961680, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if 0 < aE {
		goto aC
	}
	k = 0
	goto c
}
func Fn21065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, ay, g, az, aA, aB, aC, aD, aE, q, r, aF, aG, e, aH, R int32
	var S, T, aI, A, U, B, aJ, aK, aL, aM, aN, V, aO, aP, aQ, s int32
	var aR, aS, aT, aU, aV, C, aW, aX, aY, D, aZ, a0, W, a1, c, X int32
	var Y, E, a2, a3, F, a4, a5, G, Z, aa, a6, t, a7, ab, ac, a8 int32
	var k, a9, ba, u, bb, bc, bd, H, be, bf, I, bg, bh, bi, bj, ad int32
	var bk, bl, bm, ae, J, bn, bo, af, bp, K, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, l, ag int32
	var bK, bL, L, bM, bN, h, v, bO, bP, b, bQ, w, bR, N, bS, bT int32
	var bU, n, ah, ai, O, aj, ak, al, bV, am, bW, x, an, bX, bY, bZ int32
	var b0, ao, ap, aq, b1, y, b2, b3, b4, b5, b6, b7, b8, ar, o, i int32
	var j, d, b9, ca, cb, as, P, cc, cd, at, ce, Q, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var f int32
	var au, av, aw, ax, p int64
	_, _, _, _, _, _, _, _, _ = aX, bu, bw, bE, bG, cj, cl, ct, cv
	z = 0
	ay = m.G0
	g = ay - 32
	m.G0 = g
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az != 0 {
		i = l2
		j = l3
		d = l4
		goto c
	}
	if l1 != 9 {
		goto m
	}
	if l4 != 0 {
		goto m
	}
	f = z
b:
	m.G0 = g + 32
	return f
c:
	Fn21000(m, i)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn21000(m, j)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cb {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != 0 {
		goto v
	}
w:
	cp = *(*int32)(unsafe.Add(a, _consts[133]))
	if cp != 0 {
		goto x
	}
y:
	cx = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[cx].(func(*base.Module, int32))(m, d)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f = 0
	goto b
m:
	if l1 == 9 {
		goto z
	}
	if l2 == 0 {
		f = l3
		goto b
	}
z:
	if l1 == 9 {
		goto A
	}
	if l3 == 0 {
		f = l2
		goto b
	}
A:
	if l1 == 9 {
		goto B
	}
	ag = 2
	if l1 == 3 {
		h = ag
		goto d
	}
	if 2 < uint32(l1) {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 == bK {
		goto D
	}
	L = ag
E:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bM != l1 {
		h = L
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	h = L + bN - 1
d:
	v = h<<2 + 40
	bO = Fn19861(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto F
	}
G:
	if v == 0 {
		i = l2
		j = l3
		d = l4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	i = l2
	j = l3
	d = l4
	goto c
e:
	if o != 0 {
		f = o
		goto b
	}
	i = l2
	j = l3
	d = l4
	goto c
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aA == 0 {
		h = z
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if aC < 2 {
		h = z
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD != 0 {
		l = 0
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	q = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	r = q<<2 + 44
	aF = Fn19861(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto H
	}
I:
	R = 0
	if r <= R {
		l = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	l = 0
f:
	o = l
	goto e
J:
	if r != 0 {
		goto K
	}
L:
	S = l4 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	T = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 14166
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI - T
	if 0 < q {
		goto M
	}
N:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bk != 0 {
		goto O
	}
	if l4 != 0 {
		goto P
	}
Q:
	l = e
	goto f
a:
	return 0
H:
	e = Fn19863(m, base.I64_extend_i32_s(r))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e != 0 {
		goto J
	}
	goto I
K:
	base.MemoryFill(m, e, int32(0), r)
	goto L
M:
	A = e + 40
	U = q
	B = 32
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ != 0 {
		goto h
	}
	aK = Fn19861(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, _consts[133]))
	if aM != 0 {
		goto S
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[135]))
	W = m.T0[a0].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if W != 0 {
		c = W
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
h:
	ad = U - 1
	if ad != 0 {
		A = A + 4
		U = ad
		B = B + 24
		goto R
	}
	goto N
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E&7 == X {
		goto T
	}
	G = E
	Z = Y
U:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G + aa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(Z+G<<2))) = c
	t = a6 + B
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 != 0 {
		H = 0
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t-8)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac < 0 {
		goto V
	}
	k = ac
W:
	a9 = Fn19861(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto o
	}
	u = Fn19863(m, base.I64_extend_i32_s(k)+1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if u == 0 {
		goto o
	}
	if k != 0 {
		goto X
	}
Y:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(u+k))) = uint8(bc)
	H = u
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(t-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bf
	I = 0
	bg = Fn21067(m, l0, I, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn21065(m, l0, 9, I, I, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	goto h
S:
	aN = *(*int32)(unsafe.Add(a, _consts[136]))
	V = m.T0[aN].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(aP) <= 43 {
		goto Z
	}
aa:
	au = *(*int64)(unsafe.Add(a, _consts[138]))
	if au <= 0 {
		goto k
	}
	av = base.I64_extend_i32_s(V)
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[139])))
	if au-av <= aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 0
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[135]))
	s = m.T0[aQ].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[141]))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[139]))
	C = aT + aV
	*(*int32)(unsafe.Add(a, _consts[139])) = C
	aW = *(*int32)(unsafe.Add(a, _consts[142]))
	if uint32(aW) < uint32(C) {
		goto ac
	}
ad:
	aX = 25702052
	aY = *(*int32)(unsafe.Add(a, _consts[143]))
	D = aY + 1
	*(*int32)(unsafe.Add(a, _consts[143])) = D
	aZ = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(D) <= uint32(aZ) {
		c = s
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = D
	c = s
	goto j
Z:
	*(*int32)(unsafe.Add(a, _consts[137])) = 44
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
	ax = *(*int64)(unsafe.Add(a, _consts[145]))
	if ax == 0 {
		goto k
	}
	if aw < ax-av {
		goto k
	}
	goto i
ac:
	*(*int32)(unsafe.Add(a, _consts[142])) = C
	goto ad
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	H = 0
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	Fn21058(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto h
T:
	a2 = Fn19861(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto p
	}
	F = Fn19865(m, Y, base.I64_extend_i32_u(E<<2+32))
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if F == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = a5
	Z = F
	goto U
V:
	a8 = Fn27955(m, ab)
	a = m.M
	k = a8
	goto W
X:
	base.MemoryCopy(m, u, ab, k)
	goto Y
O:
	Fn21000(m, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	l = 0
	goto f
P:
	bm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 0 < bm {
		goto ae
	}
af:
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if K != 0 {
		goto ag
	}
ah:
	bA = *(*int32)(unsafe.Add(a, _consts[133]))
	if bA != 0 {
		goto ai
	}
aj:
	bI = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[bI].(func(*base.Module, int32))(m, l4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto Q
ae:
	ae = 0
	J = S
ak:
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn21058(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	af = ae + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if af < bp {
		ae = af
		J = J + 4
		goto ak
	}
	goto af
ag:
	bq = *(*int32)(unsafe.Add(a, _consts[133]))
	if bq != 0 {
		goto al
	}
am:
	by = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[by].(func(*base.Module, int32))(m, K)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ah
al:
	br = *(*int32)(unsafe.Add(a, _consts[141]))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 25702016
	bv = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = bv - bs
	bw = 25702052
	bx = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = bx - 1
	goto am
ai:
	bB = *(*int32)(unsafe.Add(a, _consts[141]))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 25702016
	bF = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = bF - bC
	bG = 25702052
	bH = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = bH - 1
	goto aj
C:
	h = 0
	goto d
D:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	L = bL + 1
	goto E
an:
	if v != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	switch l1 - 1 {
	case 0:
		ah = 14163
		goto q
	case 1:
		goto aq
	default:
	case 8:
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14167
	if l1 != 9 {
		goto r
	}
as:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 0 < ai {
		goto at
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+68))
	if b0 == 0 {
		f = b
		goto b
	}
	y = 9062264
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	Fn21061(m, l0, 9235645, g)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn21000(m, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	i = l2
	j = l3
	d = 0
	goto c
F:
	b = Fn19863(m, base.I64_extend_i32_u(v))
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if b != 0 {
		goto an
	}
	goto G
ao:
	base.MemoryFill(m, b, int32(0), v)
	goto ap
r:
	Fn21074(m, b, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn21074(m, b, l3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b6 < 257 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 256
	Fn21061(m, l0, 9242564, g+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn21000(m, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ar = 0
	i = ar
	j = ar
	d = l4
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	goto r
aq:
	ah = 14166
	goto q
ar:
	w = 14164
	bR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bR != 1 {
		n = w
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bS != 1 {
		n = w
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if bT != 0 {
		n = w
		goto g
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N)+21)))
	if bU != 0 {
		n = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	n = 14165
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	goto as
au:
	ao = 8800164
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if 1 < aq {
		y = ao
		goto l
	}
	if aq != 1 {
		o = b
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+21)))
	if b1 == 0 {
		o = b
		goto e
	}
	y = ao
	goto l
at:
	O = l4 + 12
	aj = 0
	ak = ai
av:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(al))) = b
	bV = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if bV == 0 {
		goto aw
	}
	x = ak
ax:
	an = aj + 1
	if an < x {
		O = O + 4
		aj = an
		ak = x
		goto av
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+68))
	if bY == 0 {
		o = b
		goto e
	}
	if x == 1 {
		goto au
	}
	y = 9062264
	goto l
aw:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	bW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	x = bW
	goto ax
s:
	f = 0
	goto b
t:
	as = 0
	P = d + 12
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn21058(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	at = as + 1
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at < ce {
		as = at
		P = P + 4
		goto ay
	}
	goto u
v:
	cf = *(*int32)(unsafe.Add(a, _consts[133]))
	if cf != 0 {
		goto az
	}
aA:
	cn = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[cn].(func(*base.Module, int32))(m, Q)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto w
az:
	cg = *(*int32)(unsafe.Add(a, _consts[141]))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 25702016
	ck = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = ck - ch
	cl = 25702052
	cm = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = cm - 1
	goto aA
x:
	cq = *(*int32)(unsafe.Add(a, _consts[141]))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 25702016
	cu = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = cu - cr
	cv = 25702052
	cw = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = cw - 1
	goto y
}
func Fn21683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, f3, z, x, d7, X, F, w, d, v, l, s, n, t, u, bo int32
	var p, d8, d9, R, G, Y, b, S, C, c, Z, ea, f4, aa, ab, eb int32
	var ac, ad, f5, T, D, f6, f7, bp, bq, ec, f8, ae, ed, H, f9, br int32
	var ee, ef, eg, bs, eh, ei, ej, ek, el, af, em, en, bt, eo, U, ep int32
	var A, eq, er, es, et, eu, ev, ew, ex, ey, ga, ez, eA, gb, eB, eC int32
	var eD, B, I, gc, ag, bu, bv, bw, eE, gd, ge, gf, eF, bx, by, ah int32
	var eG, ai, aj, ak, gg, gh, gi, eH, al, J, gj, am, bz, bA, bB, eI int32
	var gk, gl, gm, eJ, bC, bD, an, eK, ao, ap, aq, gn, gp, gq, eL, ar int32
	var K, gr, as, bE, bF, bG, eM, gs, gt, gu, eN, bH, bI, at, eO, au int32
	var av, aw, gv, gw, gx, eP, ax, L, gy, ay, bJ, bK, bL, eQ, gz, gA int32
	var gB, eR, bM, bN, az, eS, aA, aB, aC, gC, gD, gE, eT, aD, N, gF int32
	var aE, bO, bP, bQ, eU, gG, gH, gI, eV, bR, bS, aF, eW, aG, aH, aI int32
	var gJ, gK, gL, eX, aJ, O, gM, aK, bT, bU, bV, eY, gN, gO, gP, eZ int32
	var bW, bX, aL, e0, aM, aN, aO, gQ, gR, gS, e1, aP, P, gT, aQ, bY int32
	var bZ, b0, e2, gU, gV, gW, e3, b1, b2, aR, e4, aS, aT, aU, gX, gY int32
	var gZ, e5, aV, b3, e6, b4, b5, b6, b7, e7, g0, g1, g2, e8, b8, b9 int32
	var aW, e9, ca, cb, cc, g3, g4, g5, aX, cd, fa, ce, cf, cg, ch, fb int32
	var g6, g7, g8, fc, ci, cj, aY, fd, ck, cl, cm, g9, ha, hb, aZ, cn int32
	var fe, co, cp, cq, cr, ff, hc, hd, he, fg, cs, ct, a0, fh, cu, cv int32
	var cw, hf, hg, hh, a1, cx, fi, cy, cz, cA, cB, fj, hi, hj, hk, fk int32
	var cC, cD, a2, fl, cE, cF, cG, hl, hm, hn, a3, cH, fm, cI, cJ, cK int32
	var cL, fn, ho, hp, hq, fo, cM, cN, a4, fp, cO, cP, cQ, hr, hs, ht int32
	var a5, cR, fq, cS, cT, cU, cV, fr, hu, hv, hw, fs, cW, cX, a6, ft int32
	var cY, cZ, c0, hx, hy, hz, a7, c1, fu, c2, c3, c4, c5, fv, hA, hB int32
	var hC, fw, c6, c7, a8, fx, c8, c9, da, hD, hE, hF, a9, db, fy, dc int32
	var dd, de, df, fz, hG, hH, hI, fA, dg, dh, ba, fB, di, dj, dk, hJ int32
	var hK, hL, bb, dl, fC, dm, dn, do, dp, fD, hM, hN, hO, fE, dq, dr int32
	var bc, fF, ds, dt, du, hP, hQ, hR, bd, dv, fG, dw, dx, dy, dz, fH int32
	var hS, hT, hU, fI, dA, dB, be, fJ, dC, dD, dE, hV, hW, hX, bf, dF int32
	var fK, dG, dH, dI, dJ, fL, hY, hZ, h0, fM, dK, dL, bg, fN, dM, dN int32
	var dO, h1, h2, h3, bh, dP, fO, dQ, dR, dS, dT, fP, h4, h5, h6, fQ int32
	var dU, dV, bi, fR, dW, dX, dY, h7, h8, h9, bj, bk, dZ, ia, ib, fS int32
	var fT, ic, id, o, e, f, q, g, h, i, j, k, r, fU, Q, V int32
	var W, E, bl, d0, d1, bm, ie, d2, d3, fV, fW, fX, d4, d5, ig, ih int32
	var y int32
	var fY, d6, fZ, ii, f0, f1, ij, f2 int64
	_, _ = f5, ie
	bn = 0
	f3 = m.G0
	z = f3 - 16
	m.G0 = z
	x = -1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d7 == bn {
		Q = x
		V = x
		W = x
		E = x
		bl = x
		d0 = x
		d1 = x
		goto K
	}
	X = l0
	F = d7
	w = x
	d = x
	v = -1
	l = x
	s = x
	n = x
	t = x
	u = x
	bo = bn
	p = bn
an:
	d8 = F & 223
	if 245 < uint32((F-58)&255) {
		goto ao
	}
	if 229 < uint32((F&-33-91)&255) {
		goto ap
	}
	d9 = X
aq:
	R = d9 + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	Y = G & -33
	if 229 < uint32((Y-91)&255) {
		b = R
		S = Y
		C = G
		goto d
	}
	if G&255 == 0 {
		b = R
		S = Y
		C = G
		goto d
	}
	if uint32((G-58)&255) < 246 {
		d9 = R
		goto aq
	}
	b = R
	S = Y
	C = G
d:
	if uint32((S-65)&255) <= 25 {
		goto ar
	}
	if 9 < uint32((C-48)&255) {
		goto as
	}
	if s != -1 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ab = 255
	eb = C & ab
	ac = 10
	ad = 48
	f5 = base.B2i32(uint32((aa-ad)&ab) < uint32(ac))
	if uint32((aa-ad)&ab) < uint32(ac) {
		goto at
	}
	T = eb - ad
au:
	if 23 < T {
		goto c
	}
	if uint32((aa-ad)&ab) < uint32(ac) {
		goto av
	}
	D = b + 1
aw:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if f6 != 58 {
		goto c
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	bp = f7 - 48
	if 9 < uint32(bp&255) {
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32((bq-48)&255) {
		goto ax
	}
	ec = bp*10 + bq - 48
	if 59 < uint32(ec) {
		goto c
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	ae = ec
	ed = f8
	H = D + 3
ay:
	if ed != 58 {
		goto L
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	br = f9 - 48
	if 9 < uint32(br&255) {
		goto L
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if 9 < uint32((ee-48)&255) {
		goto az
	}
	ef = br*10 + ee - 48
	if 61 <= uint32(ef) {
		goto c
	}
	o = H + 3
	e = w
	f = d
	q = v
	g = l
	h = ef
	i = n
	j = T
	k = ae
	r = p
a:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if fU == 0 {
		Q = e
		V = f
		W = g
		E = h
		bl = i
		d0 = j
		d1 = k
		goto K
	}
	if uint32(bo) < 5 {
		X = o
		F = fU
		w = e
		d = f
		v = q
		l = g
		s = h
		n = i
		t = j
		u = k
		bo = bo + 1
		p = r
		goto an
	}
	Q = e
	V = f
	W = g
	E = h
	bl = i
	d0 = j
	d1 = k
K:
	if V == -1 {
		goto aA
	}
	if Q == -1 {
		goto aB
	}
	if W < 1583 {
		goto aC
	}
	bm = -1
	if 11 < Q {
		y = bm
		goto b
	}
	if 31 < V {
		y = bm
		goto b
	}
	ie = base.B2i32(E == -1)
	if E == -1 {
		goto aD
	}
	d2 = d1
aE:
	if 59 < d2 {
		y = bm
		goto b
	}
	if E == -1 {
		goto aF
	}
	d3 = E
aG:
	if 60 < d3 {
		y = bm
		goto b
	}
	fV = 0
	if bl != -1 {
		goto aH
	}
	fW = fV
aI:
	if E == -1 {
		goto aJ
	}
	fX = d0
aK:
	d4 = 2
	ij = int64(*(*int32)(unsafe.Add(a, uint32(Q<<(uint(d4)%32))+uint32(_consts[146]))))
	d5 = W - base.B2i32(Q < d4)
	ig = base.I32_div_u_s(d5, int32(100))
	ih = base.I32_div_u_s(d5, int32(400))
	f2 = 60
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(fW) + base.I64_extend_i32_s(d3) + (base.I64_extend_i32_s(d2)+(base.I64_extend_i32_s(fX)+(ij+(base.I64_extend_i32_s(int32(uint32(d5)>>(uint(d4)%32))-ig+ih-477)+(base.I64_extend_i32_s(V)+base.I64_extend_i32_s(W-1970)*365)))*24)*f2)*f2 - 86400
	y = fV
b:
	m.G0 = z + 16
	return base.B2i32(y == -1)
ao:
	b = X
	S = d8
	C = F
	goto d
ap:
	b = X
	S = d8
	C = F
	goto d
e:
	if c == 12 {
		goto aL
	}
	if v != -1 {
		goto i
	}
	if 3 < uint32(c) {
		goto aM
	}
	if c != 3 {
		goto f
	}
	B = 23803328
aN:
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	gc = Fn27955(m, I)
	a = m.M
	if gc != c {
		goto M
	}
	if b == 0 {
		goto N
	}
	if I == 0 {
		goto N
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto aO
	}
	if ag == 0 {
		goto aP
	}
	bu = b + 1
	bv = I
	bw = c
	eE = ag
aQ:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[147]))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[147]))))
	if gd != gf {
		goto aR
	}
	eF = 1
	bx = bv + eF
	by = bw - eF
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if ah == 0 {
		ai = bx
		aj = ah
		ak = by
		goto j
	}
	eG = 1
	if bw != eG {
		bu = bu + eG
		bv = bx
		bw = by
		eE = ah
		goto aQ
	}
	ai = bx
	aj = ah
	ak = by
j:
	if ak == 0 {
		goto aS
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[147]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+uint32(_consts[147]))))
	al = base.B2i32(gg == gi)
k:
	if al == 0 {
		goto M
	}
	o = b + c
	e = w
	f = d
	q = 0
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
ar:
	c = 0
	Z = C
aT:
	if 26 <= uint32((Z-97)&255) {
		goto aU
	}
	if 11 < uint32(c) {
		goto e
	}
aV:
	ea = 1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+ea))))
	c = c + ea
	Z = f4
	goto aT
aU:
	if base.I32_extend8_s(Z) < 65 {
		goto e
	}
	if 90 < uint32(Z&255) {
		goto e
	}
	if uint32(c) < 12 {
		goto aV
	}
	goto e
as:
	o = b
	e = w
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
L:
	o = H
	e = w
	f = d
	q = v
	g = l
	h = 0
	i = n
	j = T
	k = ae
	r = p
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b
	eg = z + 4
	bs = 8
	eh = z + bs
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(eh))) = fY
	ei = *(*int32)(unsafe.Add(a, uint32(eg)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if uint32((ej-58)&255) < 246 {
		bt = bs
		goto O
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[148]))))
	if ek == 0 {
		bt = bs
		goto O
	}
	el = ek
	af = ei + 1
	d6 = fY
aW:
	fZ = base.I64_extend_i32_u(el) & 15
	ii = base.I64_div_s(99999999-fZ, int64(10))
	if ii < d6 {
		goto aX
	}
	f0 = d6*10 + fZ
	em = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((em-58)&255) < 246 {
		goto aY
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[148]))))
	if en != 0 {
		el = en
		af = af + 1
		d6 = f0
		goto aW
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(eg))) = af
	*(*int64)(unsafe.Add(a, uint32(eh))) = f0
	bt = 0
O:
	eo = bt
aZ:
	if eo != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ep = U - b
	f1 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	A = base.I32_wrap_i64(f1)
	if uint32(b) <= uint32(l0) {
		goto g
	}
	if n != -1 {
		goto g
	}
	if ep != 4 {
		goto g
	}
	if 1400 < uint32(A) {
		goto g
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	switch eq - 43 {
	case 0, 2:
		goto a0
	default:
	}
h:
	if p != 0 {
		goto P
	}
	if d != -1 {
		goto l
	}
	eB = 1
	if 31 <= uint32(A-eB) {
		goto P
	}
	o = U
	e = w
	f = A
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = eB
	goto a
at:
	T = aa + eb*ac - 528
	goto au
av:
	D = b + 2
	goto aw
ax:
	ae = bp
	ed = bq
	H = D + 2
	goto ay
az:
	o = H + 2
	e = w
	f = d
	q = v
	g = l
	h = br
	i = n
	j = T
	k = ae
	r = p
	goto a
l:
	y = -1
	goto b
aX:
	eo = 7
	goto aZ
g:
	if ep != 8 {
		goto h
	}
	if l != -1 {
		goto h
	}
	if w != -1 {
		goto h
	}
	if d != -1 {
		goto h
	}
	ey = 100
	ga = base.I32_rem_u_s(A, ey)
	ez = 10000
	eA = base.I32_div_u_s(A, ez)
	gb = base.I32_div_u_s((A-eA*ez)&65535, ey)
	o = U
	e = gb - 1
	f = ga
	q = v
	g = eA
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
a0:
	er = base.I32_wrap_i64(f1)
	es = 65535
	et = 100
	eu = base.I32_div_u_s(er&es, et)
	ev = 60
	ew = (eu*ev + (er - eu*et)) & es * ev
	if eq == 43 {
		goto a1
	}
	ex = ew
a2:
	o = U
	e = w
	f = d
	q = v
	g = l
	h = s
	i = ex
	j = t
	k = u
	r = p
	goto a
a1:
	ex = 0 - ew
	goto a2
P:
	if l != -1 {
		goto l
	}
	if 70 < A {
		goto a3
	}
	eC = 2000
a4:
	if A < 100 {
		goto a5
	}
	eD = 0
a6:
	o = U
	e = w
	f = d
	q = v
	g = eD + A
	h = s
	i = n
	j = t
	k = u
	r = base.B2i32(d != -1)
	goto a
a3:
	eC = 1900
	goto a4
a5:
	eD = eC
	goto a6
aL:
	y = -1
	goto b
f:
	bk = -1
	if n != bk {
		y = bk
		goto b
	}
	if 4 < uint32(c) {
		y = bk
		goto b
	}
	dZ = z + 8
	if uint32(c) < 5 {
		goto a7
	}
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(ib)
a8:
	fS = 8
	fT = Fn27929(m, z+fS, 23803440, 69, fS, 14698)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a9
	}
	if fT == 0 {
		y = bk
		goto b
	}
	id = int32(*(*int16)(unsafe.Add(a, uint32(fT)+6)))
	o = b + c
	e = w
	f = d
	q = v
	g = l
	h = s
	i = id * 60
	j = t
	k = u
	r = p
	goto a
i:
	if w != -1 {
		goto f
	}
	if c != 3 {
		goto f
	}
	b3 = 8689083
	e6 = 3
	if b == 0 {
		goto ba
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b4 == 0 {
		goto bb
	}
	b5 = b + 1
	b6 = b3
	b7 = e6
	e7 = b4
bc:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[147]))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[147]))))
	if g0 != g2 {
		goto bd
	}
	e8 = 1
	b8 = b6 + e8
	b9 = b7 - e8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if aW == 0 {
		ca = b8
		cb = aW
		cc = b9
		goto Q
	}
	e9 = 1
	if b7 != e9 {
		b5 = b5 + e9
		b6 = b8
		b7 = b9
		e7 = aW
		goto bc
	}
	ca = b8
	cb = aW
	cc = b9
Q:
	if cc == 0 {
		goto be
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[147]))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+uint32(_consts[147]))))
	aX = base.B2i32(g3 == g5)
m:
	if aX != 0 {
		goto bf
	}
	cd = 8992502
	fa = 3
	if b == 0 {
		goto bg
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ce == 0 {
		goto bh
	}
	cf = b + 1
	cg = cd
	ch = fa
	fb = ce
bi:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[147]))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[147]))))
	if g6 != g8 {
		goto bj
	}
	fc = 1
	ci = cg + fc
	cj = ch - fc
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if aY == 0 {
		ck = ci
		cl = aY
		cm = cj
		goto R
	}
	fd = 1
	if ch != fd {
		cf = cf + fd
		cg = ci
		ch = cj
		fb = aY
		goto bi
	}
	ck = ci
	cl = aY
	cm = cj
R:
	if cm == 0 {
		goto bk
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[147]))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[147]))))
	aZ = base.B2i32(g9 == hb)
n:
	if aZ != 0 {
		goto bl
	}
	cn = 8622282
	fe = 3
	if b == 0 {
		goto bm
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if co == 0 {
		goto bn
	}
	cp = b + 1
	cq = cn
	cr = fe
	ff = co
bo:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[147]))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+uint32(_consts[147]))))
	if hc != he {
		goto bp
	}
	fg = 1
	cs = cq + fg
	ct = cr - fg
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if a0 == 0 {
		cu = cs
		cv = a0
		cw = ct
		goto S
	}
	fh = 1
	if cr != fh {
		cp = cp + fh
		cq = cs
		cr = ct
		ff = a0
		goto bo
	}
	cu = cs
	cv = a0
	cw = ct
S:
	if cw == 0 {
		goto bq
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[147]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[147]))))
	a1 = base.B2i32(hf == hh)
o:
	if a1 != 0 {
		goto br
	}
	cx = 8582545
	fi = 3
	if b == 0 {
		goto bs
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cy == 0 {
		goto bt
	}
	cz = b + 1
	cA = cx
	cB = fi
	fj = cy
bu:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[147]))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[147]))))
	if hi != hk {
		goto bv
	}
	fk = 1
	cC = cA + fk
	cD = cB - fk
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if a2 == 0 {
		cE = cC
		cF = a2
		cG = cD
		goto T
	}
	fl = 1
	if cB != fl {
		cz = cz + fl
		cA = cC
		cB = cD
		fj = a2
		goto bu
	}
	cE = cC
	cF = a2
	cG = cD
T:
	if cG == 0 {
		goto bw
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[147]))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+uint32(_consts[147]))))
	a3 = base.B2i32(hl == hn)
p:
	if a3 != 0 {
		goto bx
	}
	cH = 8415272
	fm = 3
	if b == 0 {
		goto by
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cI == 0 {
		goto bz
	}
	cJ = b + 1
	cK = cH
	cL = fm
	fn = cI
bA:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[147]))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+uint32(_consts[147]))))
	if ho != hq {
		goto bB
	}
	fo = 1
	cM = cK + fo
	cN = cL - fo
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if a4 == 0 {
		cO = cM
		cP = a4
		cQ = cN
		goto U
	}
	fp = 1
	if cL != fp {
		cJ = cJ + fp
		cK = cM
		cL = cN
		fn = a4
		goto bA
	}
	cO = cM
	cP = a4
	cQ = cN
U:
	if cQ == 0 {
		goto bC
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[147]))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[147]))))
	a5 = base.B2i32(hr == ht)
q:
	if a5 != 0 {
		goto bD
	}
	cR = 8641379
	fq = 3
	if b == 0 {
		goto bE
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cS == 0 {
		goto bF
	}
	cT = b + 1
	cU = cR
	cV = fq
	fr = cS
bG:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[147]))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[147]))))
	if hu != hw {
		goto bH
	}
	fs = 1
	cW = cU + fs
	cX = cV - fs
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if a6 == 0 {
		cY = cW
		cZ = a6
		c0 = cX
		goto V
	}
	ft = 1
	if cV != ft {
		cT = cT + ft
		cU = cW
		cV = cX
		fr = a6
		goto bG
	}
	cY = cW
	cZ = a6
	c0 = cX
V:
	if c0 == 0 {
		goto bI
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[147]))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[147]))))
	a7 = base.B2i32(hx == hz)
r:
	if a7 != 0 {
		goto bJ
	}
	c1 = 8702096
	fu = 3
	if b == 0 {
		goto bK
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c2 == 0 {
		goto bL
	}
	c3 = b + 1
	c4 = c1
	c5 = fu
	fv = c2
bM:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+uint32(_consts[147]))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[147]))))
	if hA != hC {
		goto bN
	}
	fw = 1
	c6 = c4 + fw
	c7 = c5 - fw
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if a8 == 0 {
		c8 = c6
		c9 = a8
		da = c7
		goto W
	}
	fx = 1
	if c5 != fx {
		c3 = c3 + fx
		c4 = c6
		c5 = c7
		fv = a8
		goto bM
	}
	c8 = c6
	c9 = a8
	da = c7
W:
	if da == 0 {
		goto bO
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[147]))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[147]))))
	a9 = base.B2i32(hD == hF)
s:
	if a9 != 0 {
		goto bP
	}
	db = 8744972
	fy = 3
	if b == 0 {
		goto bQ
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dc == 0 {
		goto bR
	}
	dd = b + 1
	de = db
	df = fy
	fz = dc
bS:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[147]))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[147]))))
	if hG != hI {
		goto bT
	}
	fA = 1
	dg = de + fA
	dh = df - fA
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if ba == 0 {
		di = dg
		dj = ba
		dk = dh
		goto X
	}
	fB = 1
	if df != fB {
		dd = dd + fB
		de = dg
		df = dh
		fz = ba
		goto bS
	}
	di = dg
	dj = ba
	dk = dh
X:
	if dk == 0 {
		goto bU
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[147]))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[147]))))
	bb = base.B2i32(hJ == hL)
t:
	if bb != 0 {
		goto bV
	}
	dl = 8629800
	fC = 3
	if b == 0 {
		goto bW
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dm == 0 {
		goto bX
	}
	dn = b + 1
	do = dl
	dp = fC
	fD = dm
bY:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[147]))))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+uint32(_consts[147]))))
	if hM != hO {
		goto bZ
	}
	fE = 1
	dq = do + fE
	dr = dp - fE
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if bc == 0 {
		ds = dq
		dt = bc
		du = dr
		goto Y
	}
	fF = 1
	if dp != fF {
		dn = dn + fF
		do = dq
		dp = dr
		fD = bc
		goto bY
	}
	ds = dq
	dt = bc
	du = dr
Y:
	if du == 0 {
		goto b0
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[147]))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+uint32(_consts[147]))))
	bd = base.B2i32(hP == hR)
u:
	if bd != 0 {
		goto b1
	}
	dv = 8493593
	fG = 3
	if b == 0 {
		goto b2
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dw == 0 {
		goto b3
	}
	dx = b + 1
	dy = dv
	dz = fG
	fH = dw
b4:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[147]))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+uint32(_consts[147]))))
	if hS != hU {
		goto b5
	}
	fI = 1
	dA = dy + fI
	dB = dz - fI
	be = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if be == 0 {
		dC = dA
		dD = be
		dE = dB
		goto Z
	}
	fJ = 1
	if dz != fJ {
		dx = dx + fJ
		dy = dA
		dz = dB
		fH = be
		goto b4
	}
	dC = dA
	dD = be
	dE = dB
Z:
	if dE == 0 {
		goto b6
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[147]))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+uint32(_consts[147]))))
	bf = base.B2i32(hV == hX)
v:
	if bf != 0 {
		goto b7
	}
	dF = 8426246
	fK = 3
	if b == 0 {
		goto b8
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dG == 0 {
		goto b9
	}
	dH = b + 1
	dI = dF
	dJ = fK
	fL = dG
ca:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[147]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[147]))))
	if hY != h0 {
		goto cb
	}
	fM = 1
	dK = dI + fM
	dL = dJ - fM
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if bg == 0 {
		dM = dK
		dN = bg
		dO = dL
		goto aa
	}
	fN = 1
	if dJ != fN {
		dH = dH + fN
		dI = dK
		dJ = dL
		fL = bg
		goto ca
	}
	dM = dK
	dN = bg
	dO = dL
aa:
	if dO == 0 {
		goto cc
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[147]))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[147]))))
	bh = base.B2i32(h1 == h3)
w:
	if bh != 0 {
		goto cd
	}
	dP = 8970698
	fO = 3
	if b == 0 {
		goto ce
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dQ == 0 {
		goto cf
	}
	dR = b + 1
	dS = dP
	dT = fO
	fP = dQ
cg:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[147]))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+uint32(_consts[147]))))
	if h4 != h6 {
		goto ch
	}
	fQ = 1
	dU = dS + fQ
	dV = dT - fQ
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if bi == 0 {
		dW = dU
		dX = bi
		dY = dV
		goto ab
	}
	fR = 1
	if dT != fR {
		dR = dR + fR
		dS = dU
		dT = dV
		fP = bi
		goto cg
	}
	dW = dU
	dX = bi
	dY = dV
ab:
	if dY == 0 {
		goto ci
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[147]))))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+uint32(_consts[147]))))
	bj = base.B2i32(h7 == h9)
x:
	if bj == 0 {
		goto f
	}
	o = b + c
	e = 11
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
M:
	J = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gj = Fn27955(m, J)
	a = m.M
	if gj != c {
		goto ac
	}
	if b == 0 {
		goto ad
	}
	if J == 0 {
		goto ad
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto cj
	}
	if am == 0 {
		goto ck
	}
	bz = b + 1
	bA = J
	bB = c
	eI = am
cl:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[147]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[147]))))
	if gk != gm {
		goto cm
	}
	eJ = 1
	bC = bA + eJ
	bD = bB - eJ
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if an == 0 {
		ao = bC
		ap = an
		aq = bD
		goto y
	}
	eK = 1
	if bB != eK {
		bz = bz + eK
		bA = bC
		bB = bD
		eI = an
		goto cl
	}
	ao = bC
	ap = an
	aq = bD
y:
	if aq == 0 {
		goto cn
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[147]))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[147]))))
	ar = base.B2i32(gn == gq)
z:
	if ar == 0 {
		goto ac
	}
	o = b + c
	e = w
	f = d
	q = 1
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
aM:
	B = 23803408
	goto aN
N:
	eH = 0
	al = base.B2i32(b|I == eH) & base.B2i32(c != eH)
	goto k
aO:
	ai = I
	aj = ag
	ak = c
	goto j
aP:
	ai = I
	aj = ag
	ak = c
	goto j
aR:
	al = 0
	goto k
aS:
	al = 1
	goto k
ac:
	K = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gr = Fn27955(m, K)
	a = m.M
	if gr != c {
		goto ae
	}
	if b == 0 {
		goto af
	}
	if K == 0 {
		goto af
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto co
	}
	if as == 0 {
		goto cp
	}
	bE = b + 1
	bF = K
	bG = c
	eM = as
cq:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[147]))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[147]))))
	if gs != gu {
		goto cr
	}
	eN = 1
	bH = bF + eN
	bI = bG - eN
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if at == 0 {
		au = bH
		av = at
		aw = bI
		goto A
	}
	eO = 1
	if bG != eO {
		bE = bE + eO
		bF = bH
		bG = bI
		eM = at
		goto cq
	}
	au = bH
	av = at
	aw = bI
A:
	if aw == 0 {
		goto cs
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[147]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[147]))))
	ax = base.B2i32(gv == gx)
B:
	if ax == 0 {
		goto ae
	}
	o = b + c
	e = w
	f = d
	q = 2
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
ad:
	eL = 0
	ar = base.B2i32(b|J == eL) & base.B2i32(c != eL)
	goto z
cj:
	ao = J
	ap = am
	aq = c
	goto y
ck:
	ao = J
	ap = am
	aq = c
	goto y
cm:
	ar = 0
	goto z
cn:
	ar = 1
	goto z
ae:
	L = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gy = Fn27955(m, L)
	a = m.M
	if gy != c {
		goto ag
	}
	if b == 0 {
		goto ah
	}
	if L == 0 {
		goto ah
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto ct
	}
	if ay == 0 {
		goto cu
	}
	bJ = b + 1
	bK = L
	bL = c
	eQ = ay
cv:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[147]))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+uint32(_consts[147]))))
	if gz != gB {
		goto cw
	}
	eR = 1
	bM = bK + eR
	bN = bL - eR
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if az == 0 {
		aA = bM
		aB = az
		aC = bN
		goto C
	}
	eS = 1
	if bL != eS {
		bJ = bJ + eS
		bK = bM
		bL = bN
		eQ = az
		goto cv
	}
	aA = bM
	aB = az
	aC = bN
C:
	if aC == 0 {
		goto cx
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[147]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[147]))))
	aD = base.B2i32(gC == gE)
D:
	if aD == 0 {
		goto ag
	}
	o = b + c
	e = w
	f = d
	q = 3
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
af:
	eP = 0
	ax = base.B2i32(b|K == eP) & base.B2i32(c != eP)
	goto B
co:
	au = K
	av = as
	aw = c
	goto A
cp:
	au = K
	av = as
	aw = c
	goto A
cr:
	ax = 0
	goto B
cs:
	ax = 1
	goto B
ag:
	N = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gF = Fn27955(m, N)
	a = m.M
	if gF != c {
		goto ai
	}
	if b == 0 {
		goto aj
	}
	if N == 0 {
		goto aj
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto cy
	}
	if aE == 0 {
		goto cz
	}
	bO = b + 1
	bP = N
	bQ = c
	eU = aE
cA:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[147]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[147]))))
	if gG != gI {
		goto cB
	}
	eV = 1
	bR = bP + eV
	bS = bQ - eV
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if aF == 0 {
		aG = bR
		aH = aF
		aI = bS
		goto E
	}
	eW = 1
	if bQ != eW {
		bO = bO + eW
		bP = bR
		bQ = bS
		eU = aF
		goto cA
	}
	aG = bR
	aH = aF
	aI = bS
E:
	if aI == 0 {
		goto cC
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[147]))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[147]))))
	aJ = base.B2i32(gJ == gL)
F:
	if aJ == 0 {
		goto ai
	}
	o = b + c
	e = w
	f = d
	q = 4
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
ah:
	eT = 0
	aD = base.B2i32(b|L == eT) & base.B2i32(c != eT)
	goto D
ct:
	aA = L
	aB = ay
	aC = c
	goto C
cu:
	aA = L
	aB = ay
	aC = c
	goto C
cw:
	aD = 0
	goto D
cx:
	aD = 1
	goto D
ai:
	O = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gM = Fn27955(m, O)
	a = m.M
	if gM != c {
		goto ak
	}
	if b == 0 {
		goto al
	}
	if O == 0 {
		goto al
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto cD
	}
	if aK == 0 {
		goto cE
	}
	bT = b + 1
	bU = O
	bV = c
	eY = aK
cF:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[147]))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+uint32(_consts[147]))))
	if gN != gP {
		goto cG
	}
	eZ = 1
	bW = bU + eZ
	bX = bV - eZ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if aL == 0 {
		aM = bW
		aN = aL
		aO = bX
		goto G
	}
	e0 = 1
	if bV != e0 {
		bT = bT + e0
		bU = bW
		bV = bX
		eY = aL
		goto cF
	}
	aM = bW
	aN = aL
	aO = bX
G:
	if aO == 0 {
		goto cH
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[147]))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+uint32(_consts[147]))))
	aP = base.B2i32(gQ == gS)
H:
	if aP == 0 {
		goto ak
	}
	o = b + c
	e = w
	f = d
	q = 5
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
aj:
	eX = 0
	aJ = base.B2i32(b|N == eX) & base.B2i32(c != eX)
	goto F
cy:
	aG = N
	aH = aE
	aI = c
	goto E
cz:
	aG = N
	aH = aE
	aI = c
	goto E
cB:
	aJ = 0
	goto F
cC:
	aJ = 1
	goto F
ak:
	P = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gT = Fn27955(m, P)
	a = m.M
	if gT != c {
		goto i
	}
	if b == 0 {
		goto am
	}
	if P == 0 {
		goto am
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto cI
	}
	if aQ == 0 {
		goto cJ
	}
	bY = b + 1
	bZ = P
	b0 = c
	e2 = aQ
cK:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[147]))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[147]))))
	if gU != gW {
		goto cL
	}
	e3 = 1
	b1 = bZ + e3
	b2 = b0 - e3
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if aR == 0 {
		aS = b1
		aT = aR
		aU = b2
		goto I
	}
	e4 = 1
	if b0 != e4 {
		bY = bY + e4
		bZ = b1
		b0 = b2
		e2 = aR
		goto cK
	}
	aS = b1
	aT = aR
	aU = b2
I:
	if aU == 0 {
		goto cM
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[147]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+uint32(_consts[147]))))
	aV = base.B2i32(gX == gZ)
J:
	if aV == 0 {
		goto i
	}
	o = b + c
	e = w
	f = d
	q = 6
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
al:
	e1 = 0
	aP = base.B2i32(b|O == e1) & base.B2i32(c != e1)
	goto H
cD:
	aM = O
	aN = aK
	aO = c
	goto G
cE:
	aM = O
	aN = aK
	aO = c
	goto G
cG:
	aP = 0
	goto H
cH:
	aP = 1
	goto H
am:
	e5 = 0
	aV = base.B2i32(b|P == e5) & base.B2i32(c != e5)
	goto J
cI:
	aS = P
	aT = aQ
	aU = c
	goto I
cJ:
	aS = P
	aT = aQ
	aU = c
	goto I
cL:
	aV = 0
	goto J
cM:
	aV = 1
	goto J
ba:
	aX = base.B2i32(b|b3 == 0) & 1
	goto m
bb:
	ca = b3
	cb = b4
	cc = e6
	goto Q
bd:
	aX = 0
	goto m
be:
	aX = 1
	goto m
bf:
	o = b + c
	e = 0
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bg:
	aZ = base.B2i32(b|cd == 0) & 1
	goto n
bh:
	ck = cd
	cl = ce
	cm = fa
	goto R
bj:
	aZ = 0
	goto n
bk:
	aZ = 1
	goto n
bl:
	o = b + c
	e = 1
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bm:
	a1 = base.B2i32(b|cn == 0) & 1
	goto o
bn:
	cu = cn
	cv = co
	cw = fe
	goto S
bp:
	a1 = 0
	goto o
bq:
	a1 = 1
	goto o
br:
	o = b + c
	e = 2
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bs:
	a3 = base.B2i32(b|cx == 0) & 1
	goto p
bt:
	cE = cx
	cF = cy
	cG = fi
	goto T
bv:
	a3 = 0
	goto p
bw:
	a3 = 1
	goto p
bx:
	o = b + c
	e = 3
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
by:
	a5 = base.B2i32(b|cH == 0) & 1
	goto q
bz:
	cO = cH
	cP = cI
	cQ = fm
	goto U
bB:
	a5 = 0
	goto q
bC:
	a5 = 1
	goto q
bD:
	o = b + c
	e = 4
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bE:
	a7 = base.B2i32(b|cR == 0) & 1
	goto r
bF:
	cY = cR
	cZ = cS
	c0 = fq
	goto V
bH:
	a7 = 0
	goto r
bI:
	a7 = 1
	goto r
bJ:
	o = b + c
	e = 5
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bK:
	a9 = base.B2i32(b|c1 == 0) & 1
	goto s
bL:
	c8 = c1
	c9 = c2
	da = fu
	goto W
bN:
	a9 = 0
	goto s
bO:
	a9 = 1
	goto s
bP:
	o = b + c
	e = 6
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bQ:
	bb = base.B2i32(b|db == 0) & 1
	goto t
bR:
	di = db
	dj = dc
	dk = fy
	goto X
bT:
	bb = 0
	goto t
bU:
	bb = 1
	goto t
bV:
	o = b + c
	e = 7
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bW:
	bd = base.B2i32(b|dl == 0) & 1
	goto u
bX:
	ds = dl
	dt = dm
	du = fC
	goto Y
bZ:
	bd = 0
	goto u
b0:
	bd = 1
	goto u
b1:
	o = b + c
	e = 8
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
b2:
	bf = base.B2i32(b|dv == 0) & 1
	goto v
b3:
	dC = dv
	dD = dw
	dE = fG
	goto Z
b5:
	bf = 0
	goto v
b6:
	bf = 1
	goto v
b7:
	o = b + c
	e = 9
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
b8:
	bh = base.B2i32(b|dF == 0) & 1
	goto w
b9:
	dM = dF
	dN = dG
	dO = fK
	goto aa
cb:
	bh = 0
	goto w
cc:
	bh = 1
	goto w
cd:
	o = b + c
	e = 10
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
ce:
	bj = base.B2i32(b|dP == 0) & 1
	goto x
cf:
	dW = dP
	dX = dQ
	dY = fO
	goto ab
ch:
	bj = 0
	goto x
ci:
	bj = 1
	goto x
a7:
	if c != 0 {
		goto cN
	}
cO:
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+c))) = uint8(ia)
	goto a8
cN:
	base.MemoryCopy(m, dZ, b, c)
	goto cO
a9:
	return 0
aA:
	y = -1
	goto b
aB:
	y = -1
	goto b
aC:
	y = -1
	goto b
aD:
	d2 = 0
	goto aE
aF:
	d3 = 0
	goto aG
aH:
	fW = bl
	goto aI
aJ:
	fX = 0
	goto aK
}
func Fn22844(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var r, bb, bc, an, bd, be, bf, bg, ao, ap, aq, bh, y, ar, e, as int32
	var at, c, z, au, A, av, aw, bi, B, bj, bk, bl, bm, bn, C, bo int32
	var bp, bq, br, ax, ay, az, bs, D, aA, i, aB, aC, E, F, G, H int32
	var I, j, J, aD, s, aE, aF, bt, K, bu, bv, bw, bx, by, L, bz int32
	var bA, bB, bC, aG, aH, aI, bD, N, aJ, t, aK, aL, aM, O, aN, f int32
	var P, aO, Q, aP, aQ, bE, R, bF, bG, bH, bI, bJ, S, bK, bL, bM int32
	var bN, aR, aS, aT, bO, T, aU, k, U, V, W, X, Y, g, u, bP int32
	var v, aV, aW, bQ, Z, bR, bS, bT, bU, bV, aa, bW, bX, bY, bZ, aX int32
	var aY, aZ, b0, ab, a0, w, a1, a2, a3, ac, h, a4, a5, b1, ad, b2 int32
	var b3, d, b4, b5, b6, a6, b7, a7, x, l, b8 int32
	var a8, b9, b, ae, af, ca, n, ag, ah, cb, o, ai, aj, cc, p, ak float64
	var al, cd, q, a9, ba, am float64
	r = 0
	a8 = float64(0)
	bb = m.G0
	m.G0 = bb - 32
	bc = m.G0
	if bc < r {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < an {
		x = r
		goto d
	}
	if 24 <= uint32(l2) {
		goto w
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bd&1 == 0 {
		goto x
	}
	ar = an
y:
	b9 = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	e = ar
	b = b9
n:
	if base.F64_gt(l1, b) != 0 {
		goto z
	}
	O = 0
	if base.F64_lt(l1, b) == O {
		ac = e
		h = O
		goto e
	}
	aN = -1
	if 0 < e {
		V = e
		W = O
		X = aN
		goto o
	}
	P = aN
	Q = r
	f = P
	aO = Q
A:
	if base.F64_gt(b, float64(1.838821689216e+17)) != 0 {
		goto B
	}
	if base.F64_lt(b, float64(-1.84303902528e+17)) != 0 {
		goto C
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		goto D
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	R = bE
	ai = b
p:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ai
	bF = R&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bF)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bG = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bG)
f:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	m.T0[bI].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, f, l3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aj = float64(0)
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < S {
		k = S
		p = aj
		goto g
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bK&1 == 0 {
		goto E
	}
	aU = S
F:
	cc = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	k = aU
	p = cc
g:
	if base.F64_eq(l1, p) != 0 {
		goto G
	}
	if base.F64_gt(l1, p) != 0 {
		goto H
	}
	U = f << 1
	if U == 0 {
		goto I
	}
	if k <= 0 {
		P = U
		Q = f
		f = P
		aO = Q
		goto A
	}
	V = k
	W = f
	X = U
o:
	Y = V
	g = W
	u = X
J:
	if g-u < 2 {
		ac = Y
		h = g
		goto e
	}
	if 0 < Y {
		d = g
		goto b
	}
	bP = base.I32_div_s(u-g, int32(2))
	v = bP + g
	if base.F64_gt(b, float64(1.838821689216e+17)) != 0 {
		goto K
	}
	if base.F64_lt(b, float64(-1.84303902528e+17)) != 0 {
		goto L
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		goto M
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Z = bQ
	ak = b
q:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ak
	bR = Z&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bR)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bS = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bS)
h:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	m.T0[bU].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, v, l3)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	al = float64(0)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aa {
		w = aa
		q = al
		goto i
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bW&1 == 0 {
		goto N
	}
	a0 = aa
O:
	cd = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	w = a0
	q = cd
i:
	a1 = base.F64_gt(l1, q)
	if a1 != 0 {
		goto P
	}
	a2 = v
Q:
	if a1 != 0 {
		goto R
	}
	a3 = u
S:
	if base.F64_ne(l1, q) != 0 {
		Y = w
		g = a2
		u = a3
		goto J
	}
	x = v
d:
	l = x
c:
	b8 = m.G0
	m.G0 = b8 + 32
	return l
v:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = 0
	goto c
x:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+124))
	m.T0[bf].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		e = ao
		b = a8
		goto n
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ap&20 == 4 {
		goto T
	}
	aq = -12
U:
	bh = aq&ap | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bh)
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		e = y
		b = a8
		goto n
	}
	ar = y
	goto y
a:
	return 0
T:
	aq = -10
	goto U
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+28))
	m.T0[b5].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, d, l3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b7 <= a6 {
		goto V
	}
	a7 = a6
W:
	x = a7
	goto d
e:
	if 0 < ac {
		d = h
		goto b
	}
	a9 = float64(1.838821689216e+17)
	if base.F64_gt(b, a9) != 0 {
		goto X
	}
	ba = float64(-1.84303902528e+17)
	if base.F64_lt(b, ba) != 0 {
		goto Y
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		goto Z
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	am = b
	ad = b1
r:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = am
	b2 = ad&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(b2)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b3)
	d = h
	goto b
z:
	as = 1
	at = 0
	if at < e {
		F = e
		G = at
		H = as
		goto s
	}
	z = as
	A = r
	c = z
	au = A
aa:
	if base.F64_gt(b, float64(1.838821689216e+17)) != 0 {
		goto ab
	}
	if base.F64_lt(b, float64(-1.84303902528e+17)) != 0 {
		goto ac
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		goto ad
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	B = bi
	ae = b
t:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ae
	bj = B&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bj)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bk)
j:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	m.T0[bm].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, c, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	af = float64(0)
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		i = C
		n = af
		goto k
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bo&1 == 0 {
		goto ae
	}
	aA = C
af:
	ca = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	i = aA
	n = ca
k:
	if base.F64_eq(l1, n) != 0 {
		goto ag
	}
	if base.F64_lt(l1, n) != 0 {
		goto ah
	}
	if c == 2147483647 {
		goto ai
	}
	aB = 2147483647
	aC = c << 1
	if uint32(aB) <= uint32(aC) {
		goto aj
	}
	E = aC
ak:
	if i <= 0 {
		z = E
		A = c
		c = z
		au = A
		goto aa
	}
	F = i
	G = c
	H = E
s:
	I = F
	j = G
	J = H
al:
	aD = J - j
	if aD < 2 {
		ac = I
		h = j
		goto e
	}
	if 0 < I {
		d = j
		goto b
	}
	s = int32(uint32(aD)>>1) + j
	if base.F64_gt(b, float64(1.838821689216e+17)) != 0 {
		goto am
	}
	if base.F64_lt(b, float64(-1.84303902528e+17)) != 0 {
		goto an
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		goto ao
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	K = bt
	ag = b
u:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ag
	bu = K&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bu)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bv = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bv)
l:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	m.T0[bx].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, s, l3)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ah = float64(0)
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < L {
		t = L
		o = ah
		goto m
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bz&1 == 0 {
		goto ap
	}
	aJ = L
aq:
	cb = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	t = aJ
	o = cb
m:
	aK = base.F64_lt(l1, o)
	if aK != 0 {
		goto ar
	}
	aL = s
as:
	if aK != 0 {
		goto at
	}
	aM = J
au:
	if base.F64_ne(l1, o) != 0 {
		I = t
		j = aL
		J = aM
		goto al
	}
	x = s
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
ab:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if av&16 != 0 {
		B = av
		ae = float64(1.838821689216e+17)
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
ac:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aw&16 != 0 {
		B = aw
		ae = float64(-1.84303902528e+17)
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+124))
	m.T0[bq].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ax {
		i = ax
		n = af
		goto k
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ay&20 == 4 {
		goto av
	}
	az = -12
aw:
	bs = az&ay | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bs)
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		i = D
		n = af
		goto k
	}
	aA = D
	goto af
av:
	az = -10
	goto aw
ag:
	l = c
	goto c
ah:
	F = i
	G = au
	H = c
	goto s
ai:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = 0
	goto c
aj:
	E = aB
	goto ak
ao:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto l
am:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aE&16 != 0 {
		K = aE
		ag = float64(1.838821689216e+17)
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto l
an:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aF&16 != 0 {
		K = aF
		ag = float64(-1.84303902528e+17)
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto l
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+124))
	m.T0[bB].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aG {
		t = aG
		o = ah
		goto m
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aH&20 == 4 {
		goto ax
	}
	aI = -12
ay:
	bD = aI&aH | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bD)
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < N {
		t = N
		o = ah
		goto m
	}
	aJ = N
	goto aq
ax:
	aI = -10
	goto ay
ar:
	aL = j
	goto as
at:
	aM = s
	goto au
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
B:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aP&16 != 0 {
		R = aP
		ai = float64(1.838821689216e+17)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
C:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aQ&16 != 0 {
		R = aQ
		ai = float64(-1.84303902528e+17)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
E:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+124))
	m.T0[bM].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aR {
		k = aR
		p = aj
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aS&20 == 4 {
		goto az
	}
	aT = -12
aA:
	bO = aT&aS | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bO)
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < T {
		k = T
		p = aj
		goto g
	}
	aU = T
	goto F
az:
	aT = -10
	goto aA
G:
	l = f
	goto c
H:
	V = k
	W = aO
	X = f
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
K:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aV&16 != 0 {
		Z = aV
		ak = float64(1.838821689216e+17)
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
L:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aW&16 != 0 {
		Z = aW
		ak = float64(-1.84303902528e+17)
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
N:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+124))
	m.T0[bY].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aX {
		w = aX
		q = al
		goto i
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aY&20 == 4 {
		goto aB
	}
	aZ = -12
aC:
	b0 = aZ&aY | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(b0)
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ab {
		w = ab
		q = al
		goto i
	}
	a0 = ab
	goto O
aB:
	aZ = -10
	goto aC
P:
	a2 = g
	goto Q
R:
	a3 = v
	goto S
Z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = h
	goto b
X:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a4&16 != 0 {
		am = a9
		ad = a4
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = h
	goto b
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a5&16 != 0 {
		am = ba
		ad = a5
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = h
	goto b
V:
	a7 = d
	goto W
}
func Fn23024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, d0, b, d1, d2, by, d3, x, aa, av, d4, d5, d6, d7, d8, d9 int32
	var aw, bz, ea, ax, ay, eb, az, j, bA, J, aA, aB, ec, ed, bB, ee int32
	var bC, bD, ef, bE, aC, bF, aD, bG, K, eg, aE, aF, eh, aG, bH, h int32
	var bI, bJ, bK, k, aH, aI, aJ, ei, ej, bL, ek, bM, bN, el, bO, em int32
	var en, f, ab, eo, bP, bQ, aK, bR, bS, aL, bT, bU, bV, aM, bW, l int32
	var y, ac, bX, bY, bZ, aN, b0, b1, aO, ad, b2, aP, ae, af, aQ, b3 int32
	var b4, b5, b6, ep, eq, b7, b8, b9, ag, L, er, i, es, et, eu, ca int32
	var ev, ew, ex, ey, ez, N, aR, cb, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, O, aS, cc, eK, eL, eM, eN, eO, eP, cd, ah, ce, eQ, eR int32
	var eS, eT, eU, eV, eW, P, eX, eY, eZ, e0, e1, e2, e3, ai, cf, e4 int32
	var e5, e6, e7, e8, e9, fa, cg, fb, fc, fd, fe, c, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, ch, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, e, z, ci, cj, fR, ck, cl, fS, cm, aj, aT, cn, co int32
	var fT, cp, fU, aU, aV, fV, aW, n, cq, Q, g, A, cr, cs, fW, ct int32
	var cu, fX, cv, ak, aX, cw, cx, fY, cy, fZ, aY, aZ, f0, a0, o, cz int32
	var R, cA, B, cB, cC, f1, cD, cE, f2, cF, al, a1, cG, cH, f3, cI int32
	var f4, a2, a3, f5, a4, p, cJ, S, cK, C, cL, cM, f6, cN, cO, f7 int32
	var cP, am, a5, cQ, cR, f8, cS, f9, a6, a7, ga, a8, q, cT, T, cU int32
	var D, cV, cW, gb, cX, cY, gc, cZ, an, a9, c0, c1, gd, c2, ge, ba int32
	var bb, gf, bc, r, c3, U, c4, E, c5, c6, gg, c7, c8, gh, c9, ao int32
	var bd, da, db, gi, dc, gj, be, bf, gk, bg, s, dd, V, de, F, df int32
	var dg, gl, dh, di, gm, dj, ap, bh, dk, dl, gn, dm, gp, bi, bj, gq int32
	var bk, t, dn, W, do, G, dp, dq, gr, dr, ds, gs, dt, aq, bl, du int32
	var dv, gt, dw, gu, bm, bn, gv, bo, u, dx, X, dy, H, dz, dA, gw int32
	var dB, dC, gx, dD, ar, bp, dE, dF, gy, dG, gz, bq, br, gA, bs, v int32
	var dH, Y, dI, I, dJ, dK, gB, dL, dM, gC, dN, as, bt, dO, dP, gD int32
	var dQ, gE, bu, bv, gF, bw, w, dR, Z, dS, dT, d, gG, gH, gI, gJ int32
	var gK, bx, gL, gM, gN, gO, gP, gQ, dU, gR, gS, gT, gU, gV, gW, dV int32
	var gX, gY, gZ, g0, g1, g2, dW, g3, g4, g5, g6, g7, g8, dX, g9, ha int32
	var hb, hc, hd, he, dY, hf, hg, hh, hi, hj, hk, dZ, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int32
	var at int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = em, eB, eD, eL, eN, e7, fL, fP, gS, gY, g4, g6, ha, hg, hm, ho
	_ = hr
	au = 0
	d0 = m.G0
	b = d0 - 224
	m.G0 = b
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au < d1 {
		goto t
	}
	Fn23025(m, l0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if l4 == 0 {
		goto B
	}
	x = l4
	aa = au
C:
	av = 23891340
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d4 {
		f = av
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if d5 != 10 {
		f = av
		goto u
	}
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(x)+72)))
	if d6 != 0 {
		f = av
		goto u
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(x)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	m.T0[d8].(func(*base.Module, int32, int32))(m, b+160, x)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aw = b + 160
	bz = 0
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(aw)+4)))
	if ax < bz {
		goto D
	}
	ay = ax >> 5
E:
	if uint32(ay) <= uint32(bz) {
		J = 65535
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax&2 != 0 {
		goto F
	}
	az = eb
G:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(az+0))))
	if j&63488 != 55296 {
		J = j
		goto f
	}
	if j&1024 == 0 {
		goto H
	}
	J = j
f:
	aA = J
I:
	aB = l0 + 260
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if ec&1 != 0 {
		goto J
	}
K:
	bB = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+264)))
	if bC < bB {
		goto L
	}
	bD = bC >> 5
M:
	Fn26683(m, aB, bB, bD, aA)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bE = aA
	aC = 0
	bF = au
N:
	aD = b + 160
	if uint32(bE) < 65536 {
		goto O
	}
	bG = 2
P:
	K = bG + bF
	eg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(aD)+4)))
	if aE < 0 {
		goto Q
	}
	aF = aE >> 5
R:
	if uint32(aF) <= uint32(K) {
		k = 65535
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if aE&2 != 0 {
		goto S
	}
	aG = eh
T:
	bH = aG + K<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if h&63488 != 55296 {
		k = h
		goto c
	}
	if h&1024 == 0 {
		goto U
	}
	if K <= 0 {
		k = h
		goto c
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bH-2))))
	if bK&64512 != 55296 {
		k = h
		goto c
	}
	k = h + bK<<10 - 56613888
c:
	aH = k
V:
	aI = l0 + aC
	aJ = aI + 1156
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if ei&1 != 0 {
		goto W
	}
X:
	bL = 0
	ek = *(*int32)(unsafe.Add(a, uint32(aI+1164)))
	bM = int32(*(*int16)(unsafe.Add(a, uint32(aI+1160))))
	if bM < bL {
		goto Y
	}
	bN = bM >> 5
Z:
	Fn26683(m, aJ, bL, bN, aH)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bO = aC - -64
	if bO != 576 {
		bE = aH
		aC = bO
		bF = K
		goto N
	}
	em = Fn26647(m, b+160)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	f = x + 73
u:
	ab = l0 + 2426
	if (f^ab)&3 != 0 {
		goto aa
	}
	if f&3 == 0 {
		l = f
		y = ab
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bP)
	if bP == 0 {
		goto d
	}
	bQ = l0 + 2427
	aK = f + 1
	if aK&3 == 0 {
		goto ab
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(bR)
	if bR == 0 {
		goto d
	}
	bS = l0 + 2428
	aL = f + 2
	if aL&3 == 0 {
		goto ac
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(bT)
	if bT == 0 {
		goto d
	}
	bU = 3
	bV = l0 + 2429
	aM = f + bU
	if aM&bU == 0 {
		goto ad
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(bW)
	if bW == 0 {
		goto d
	}
	l = f + 4
	y = l0 + 2430
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	bX = -2139062144
	if (16843008-ac|ac)&bX != bX {
		aP = l
		ae = ac
		af = y
		goto w
	}
	bY = l
	bZ = ac
	aN = y
ae:
	*(*int32)(unsafe.Add(a, uint32(aN))) = bZ
	b0 = 4
	b1 = aN + b0
	aO = bY + b0
	ad = *(*int32)(unsafe.Add(a, uint32(aO)))
	b2 = -2139062144
	if (16843008-ad|ad)&b2 == b2 {
		bY = aO
		bZ = ad
		aN = b1
		goto ae
	}
	aP = aO
	ae = ad
	af = b1
w:
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ae)
	if ae&255 == 0 {
		goto d
	}
	aQ = aP + 1
	b3 = af
af:
	b4 = 1
	b5 = b3 + b4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(b6)
	if b6 != 0 {
		aQ = aQ + b4
		b3 = b5
		goto af
	}
d:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch ep {
	case 0:
		b9 = 9355702
		goto x
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = b + 224
	return
a:
	return
B:
	by = Fn24043(m, l1, l2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	x = by
	aa = by
	goto C
D:
	ay = ea
	goto E
F:
	az = b + 166
	goto G
H:
	if 1 == ay {
		J = j
		goto f
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(az+2))))
	if bA&64512 != 56320 {
		J = j
		goto f
	}
	aA = j<<10 + bA - 56613888
	goto I
J:
	ed = 2
	*(*uint16)(unsafe.Add(a, uint32(aB)+4)) = uint16(ed)
	goto K
L:
	bD = ee
	goto M
O:
	bG = 1
	goto P
Q:
	aF = eg
	goto R
S:
	aG = b + 166
	goto T
U:
	bI = K + 1
	if bI == aF {
		k = h
		goto c
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aG+bI<<1))))
	if bJ&64512 != 56320 {
		k = h
		goto c
	}
	aH = h<<10 + bJ - 56613888
	goto V
W:
	ej = 2
	*(*uint16)(unsafe.Add(a, uint32(aJ)+4)) = uint16(ej)
	goto X
Y:
	bN = ek
	goto Z
aa:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aP = f
	ae = eo
	af = ab
	goto w
ab:
	l = aK
	y = bQ
	goto g
ac:
	l = aL
	y = bS
	goto g
ad:
	l = aM
	y = bV
	goto g
y:
	L = Fn26784(m, 0, ag, l2)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	i = Fn26786(m, L, 23891345, 0, l2)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < et {
		goto ai
	}
	ca = 0
	if l2 == ca {
		goto aj
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ev <= 0 {
		goto ak
	}
al:
	N = 0
h:
	aR = 0
	cb = Fn25527(m, b+160, N, aR, aR, aR)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = Fn25531(m, l0+1964, cb)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = Fn25523(m, cb)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if l2 == 0 {
		goto am
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eF <= 0 {
		goto an
	}
ao:
	O = 0
i:
	aS = 0
	cc = Fn25527(m, b+160, O, aS, aS, aS)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = Fn25531(m, l0+2000, cc)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = Fn25523(m, cc)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 23891484
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+149)) = at
	eP = Fn27948(m, f, 23891340)
	a = m.M
	if eP != 0 {
		goto ap
	}
	ch = 1
aq:
	if ch&1 != 0 {
		goto v
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+154)))
	if fE == 0 {
		goto v
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if fF == 0 {
		goto v
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if fG != 0 {
		goto ar
	}
v:
	Fn26790(m, L, 23891376, b+120, l2)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fI {
		goto e
	}
ar:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+138)))
	if fJ == 0 {
		goto as
	}
at:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if fN == 0 {
		goto au
	}
av:
	e = -1
	z = l0 + 260
	ci = 0
	cj = 2147483647
	fR = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if ck&2 != 0 {
		goto aw
	}
	cl = fR
ax:
	fS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cm = base.I32_extend16_s(ck)
	if cm < 0 {
		goto ay
	}
	aj = cm >> 5
az:
	if ci < aj {
		goto aA
	}
	aT = aj
aB:
	cn = aj - aT
	if cj < cn {
		goto aC
	}
	co = cn
aD:
	fT = Fn26901(m, cl+aT<<1, co)
	a = m.M
	if fT != 1 {
		d = e
		goto b
	}
	cp = 0
	fU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if aU < cp {
		goto aE
	}
	aV = aU >> 5
aF:
	if uint32(aV) <= uint32(cp) {
		Q = 65535
		goto j
	}
	fV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aU&2 != 0 {
		goto aG
	}
	aW = fV
aH:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(aW+0))))
	if n&63488 != 55296 {
		Q = n
		goto j
	}
	if n&1024 == 0 {
		goto aI
	}
	Q = n
j:
	g = Q
aJ:
	A = l0 + 1156
	cr = 0
	cs = 2147483647
	fW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if ct&2 != 0 {
		goto aK
	}
	cu = fW
aL:
	fX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cv = base.I32_extend16_s(ct)
	if cv < 0 {
		goto aM
	}
	ak = cv >> 5
aN:
	if cr < ak {
		goto aO
	}
	aX = ak
aP:
	cw = ak - aX
	if cs < cw {
		goto aQ
	}
	cx = cw
aR:
	fY = Fn26901(m, cu+aX<<1, cx)
	a = m.M
	if fY != 1 {
		d = e
		goto b
	}
	cy = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if aY < cy {
		goto aS
	}
	aZ = aY >> 5
aT:
	if uint32(aZ) <= uint32(cy) {
		R = 65535
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aY&2 != 0 {
		goto aU
	}
	a0 = f0
aV:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(a0+0))))
	if o&63488 != 55296 {
		R = o
		goto k
	}
	if o&1024 == 0 {
		goto aW
	}
	R = o
k:
	cA = R
aX:
	if cA != g+1 {
		d = e
		goto b
	}
	B = l0 + 1220
	cB = 0
	cC = 2147483647
	f1 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if cD&2 != 0 {
		goto aY
	}
	cE = f1
aZ:
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cF = base.I32_extend16_s(cD)
	if cF < 0 {
		goto a0
	}
	al = cF >> 5
a1:
	if cB < al {
		goto a2
	}
	a1 = al
a3:
	cG = al - a1
	if cC < cG {
		goto a4
	}
	cH = cG
a5:
	f3 = Fn26901(m, cE+a1<<1, cH)
	a = m.M
	if f3 != 1 {
		d = e
		goto b
	}
	cI = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if a2 < cI {
		goto a6
	}
	a3 = a2 >> 5
a7:
	if uint32(a3) <= uint32(cI) {
		S = 65535
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if a2&2 != 0 {
		goto a8
	}
	a4 = f5
a9:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(a4+0))))
	if p&63488 != 55296 {
		S = p
		goto l
	}
	if p&1024 == 0 {
		goto ba
	}
	S = p
l:
	cK = S
bb:
	if cK != g+2 {
		d = e
		goto b
	}
	C = l0 + 1284
	cL = 0
	cM = 2147483647
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if cN&2 != 0 {
		goto bc
	}
	cO = f6
bd:
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cP = base.I32_extend16_s(cN)
	if cP < 0 {
		goto be
	}
	am = cP >> 5
bf:
	if cL < am {
		goto bg
	}
	a5 = am
bh:
	cQ = am - a5
	if cM < cQ {
		goto bi
	}
	cR = cQ
bj:
	f8 = Fn26901(m, cO+a5<<1, cR)
	a = m.M
	if f8 != 1 {
		d = e
		goto b
	}
	cS = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if a6 < cS {
		goto bk
	}
	a7 = a6 >> 5
bl:
	if uint32(a7) <= uint32(cS) {
		T = 65535
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if a6&2 != 0 {
		goto bm
	}
	a8 = ga
bn:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(a8+0))))
	if q&63488 != 55296 {
		T = q
		goto m
	}
	if q&1024 == 0 {
		goto bo
	}
	T = q
m:
	cU = T
bp:
	if cU != g+3 {
		d = e
		goto b
	}
	D = l0 + 1348
	cV = 0
	cW = 2147483647
	gb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if cX&2 != 0 {
		goto bq
	}
	cY = gb
br:
	gc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cZ = base.I32_extend16_s(cX)
	if cZ < 0 {
		goto bs
	}
	an = cZ >> 5
bt:
	if cV < an {
		goto bu
	}
	a9 = an
bv:
	c0 = an - a9
	if cW < c0 {
		goto bw
	}
	c1 = c0
bx:
	gd = Fn26901(m, cY+a9<<1, c1)
	a = m.M
	if gd != 1 {
		d = e
		goto b
	}
	c2 = 0
	ge = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if ba < c2 {
		goto by
	}
	bb = ba >> 5
bz:
	if uint32(bb) <= uint32(c2) {
		U = 65535
		goto n
	}
	gf = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if ba&2 != 0 {
		goto bA
	}
	bc = gf
bB:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(bc+0))))
	if r&63488 != 55296 {
		U = r
		goto n
	}
	if r&1024 == 0 {
		goto bC
	}
	U = r
n:
	c4 = U
bD:
	if c4 != g+4 {
		d = e
		goto b
	}
	E = l0 + 1412
	c5 = 0
	c6 = 2147483647
	gg = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if c7&2 != 0 {
		goto bE
	}
	c8 = gg
bF:
	gh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c9 = base.I32_extend16_s(c7)
	if c9 < 0 {
		goto bG
	}
	ao = c9 >> 5
bH:
	if c5 < ao {
		goto bI
	}
	bd = ao
bJ:
	da = ao - bd
	if c6 < da {
		goto bK
	}
	db = da
bL:
	gi = Fn26901(m, c8+bd<<1, db)
	a = m.M
	if gi != 1 {
		d = e
		goto b
	}
	dc = 0
	gj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if be < dc {
		goto bM
	}
	bf = be >> 5
bN:
	if uint32(bf) <= uint32(dc) {
		V = 65535
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if be&2 != 0 {
		goto bO
	}
	bg = gk
bP:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bg+0))))
	if s&63488 != 55296 {
		V = s
		goto o
	}
	if s&1024 == 0 {
		goto bQ
	}
	V = s
o:
	de = V
bR:
	if de != g+5 {
		d = e
		goto b
	}
	F = l0 + 1476
	df = 0
	dg = 2147483647
	gl = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if dh&2 != 0 {
		goto bS
	}
	di = gl
bT:
	gm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dj = base.I32_extend16_s(dh)
	if dj < 0 {
		goto bU
	}
	ap = dj >> 5
bV:
	if df < ap {
		goto bW
	}
	bh = ap
bX:
	dk = ap - bh
	if dg < dk {
		goto bY
	}
	dl = dk
bZ:
	gn = Fn26901(m, di+bh<<1, dl)
	a = m.M
	if gn != 1 {
		d = e
		goto b
	}
	dm = 0
	gp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	if bi < dm {
		goto b0
	}
	bj = bi >> 5
b1:
	if uint32(bj) <= uint32(dm) {
		W = 65535
		goto p
	}
	gq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bi&2 != 0 {
		goto b2
	}
	bk = gq
b3:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(bk+0))))
	if t&63488 != 55296 {
		W = t
		goto p
	}
	if t&1024 == 0 {
		goto b4
	}
	W = t
p:
	do = W
b5:
	if do != g+6 {
		d = e
		goto b
	}
	G = l0 + 1540
	dp = 0
	dq = 2147483647
	gr = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if dr&2 != 0 {
		goto b6
	}
	ds = gr
b7:
	gs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dt = base.I32_extend16_s(dr)
	if dt < 0 {
		goto b8
	}
	aq = dt >> 5
b9:
	if dp < aq {
		goto ca
	}
	bl = aq
cb:
	du = aq - bl
	if dq < du {
		goto cc
	}
	dv = du
cd:
	gt = Fn26901(m, ds+bl<<1, dv)
	a = m.M
	if gt != 1 {
		d = e
		goto b
	}
	dw = 0
	gu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bm = int32(*(*int16)(unsafe.Add(a, uint32(G)+4)))
	if bm < dw {
		goto ce
	}
	bn = bm >> 5
cf:
	if uint32(bn) <= uint32(dw) {
		X = 65535
		goto q
	}
	gv = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bm&2 != 0 {
		goto cg
	}
	bo = gv
ch:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(bo+0))))
	if u&63488 != 55296 {
		X = u
		goto q
	}
	if u&1024 == 0 {
		goto ci
	}
	X = u
q:
	dy = X
cj:
	if dy != g+7 {
		d = e
		goto b
	}
	H = l0 + 1604
	dz = 0
	dA = 2147483647
	gw = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if dB&2 != 0 {
		goto ck
	}
	dC = gw
cl:
	gx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dD = base.I32_extend16_s(dB)
	if dD < 0 {
		goto cm
	}
	ar = dD >> 5
cn:
	if dz < ar {
		goto co
	}
	bp = ar
cp:
	dE = ar - bp
	if dA < dE {
		goto cq
	}
	dF = dE
cr:
	gy = Fn26901(m, dC+bp<<1, dF)
	a = m.M
	if gy != 1 {
		d = e
		goto b
	}
	dG = 0
	gz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if bq < dG {
		goto cs
	}
	br = bq >> 5
ct:
	if uint32(br) <= uint32(dG) {
		Y = 65535
		goto r
	}
	gA = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bq&2 != 0 {
		goto cu
	}
	bs = gA
cv:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(bs+0))))
	if v&63488 != 55296 {
		Y = v
		goto r
	}
	if v&1024 == 0 {
		goto cw
	}
	Y = v
r:
	dI = Y
cx:
	if dI != g+8 {
		d = e
		goto b
	}
	I = l0 + 1668
	dJ = 0
	dK = 2147483647
	gB = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if dL&2 != 0 {
		goto cy
	}
	dM = gB
cz:
	gC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dN = base.I32_extend16_s(dL)
	if dN < 0 {
		goto cA
	}
	as = dN >> 5
cB:
	if dJ < as {
		goto cC
	}
	bt = as
cD:
	dO = as - bt
	if dK < dO {
		goto cE
	}
	dP = dO
cF:
	gD = Fn26901(m, dM+bt<<1, dP)
	a = m.M
	if gD != 1 {
		d = e
		goto b
	}
	dQ = 0
	gE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if bu < dQ {
		goto cG
	}
	bv = bu >> 5
cH:
	if uint32(bv) <= uint32(dQ) {
		Z = 65535
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bu&2 != 0 {
		goto cI
	}
	bw = gF
cJ:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(bw+0))))
	if w&63488 != 55296 {
		Z = w
		goto s
	}
	if w&1024 == 0 {
		goto cK
	}
	Z = w
s:
	dS = Z
cL:
	if dS != g+9 {
		goto cM
	}
	dT = g
cN:
	d = dT
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gG = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(gG)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24307284
	gH = Fn26324(m, ag, b+84, 4, b+92)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < gJ {
		goto z
	}
	if gH != 3 {
		goto z
	}
	Fn23026(m, l0, b+84, l2)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
z:
	bx = Fn26784(m, 8581621, ag, l2)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(gM)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23891692
	Fn26790(m, bx, 23891408, b+8, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if gO != 0 {
		goto cO
	}
cP:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dU = Fn26638(m, b+160, 9006078, -1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = Fn26653(m, gQ+2232, dU)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = Fn26647(m, dU)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dV = Fn26638(m, gU, 9006068, -1)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = Fn26653(m, gW+2296, dV)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = Fn26647(m, dV)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dW = Fn26638(m, g0, 9298503, -1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = Fn26653(m, g2+2360, dW)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = Fn26647(m, dW)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dX = Fn26638(m, b+160, 9006078, -1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = Fn26653(m, g8+2040, dX)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = Fn26647(m, dX)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = Fn26638(m, hc, 9006068, -1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = Fn26653(m, he+2104, dY)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = Fn26647(m, dY)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dZ = Fn26638(m, hi, 9298503, -1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = Fn26653(m, hk+2168, dZ)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = Fn26647(m, dZ)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
cQ:
	if bx != 0 {
		goto cR
	}
cS:
	hr = Fn26647(m, b+20)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
e:
	if i != 0 {
		goto cT
	}
cU:
	if L != 0 {
		goto cV
	}
A:
	if aa == 0 {
		goto t
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aa)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	m.T0[hz].(func(*base.Module, int32))(m, aa)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto t
x:
	ag = b9
	goto y
ag:
	b9 = l1 + 19
	goto x
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if b7 != 0 {
		goto cW
	}
	b8 = 9355702
cX:
	ag = b8
	goto y
cW:
	b8 = b7
	goto cX
ai:
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	Fn23025(m, l0)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto e
aj:
	N = 0
	goto h
ak:
	if i == 0 {
		goto cY
	}
	switch ca {
	case 0:
		goto cZ
	case 1:
		goto c0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto al
cY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	N = 0
	goto h
c0:
	ey = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	N = ez
	goto h
cZ:
	ew = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	N = ex
	goto h
am:
	O = 0
	goto i
an:
	if i == 0 {
		goto c1
	}
	switch int32(1) {
	case 0:
		goto c2
	case 1:
		goto c3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto ao
c1:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	O = 0
	goto i
c3:
	eI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	O = eJ
	goto i
c2:
	eG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	O = eH
	goto i
c4:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if ht == 0 {
		goto e
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn25407(m, hu)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto e
ap:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 169
	ah = b + 112
	ce = 23891345
	*(*int32)(unsafe.Add(a, uint32(ah))) = ce
	eQ = Fn27955(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	eS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eT = Fn25397(m, b+160, eR, eS, l2)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn25400(m, eT, 47, l2)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	P = b + 104
	*(*int32)(unsafe.Add(a, uint32(P))) = f
	if f == 0 {
		goto c5
	}
	eX = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = eX
c6:
	eY = *(*int32)(unsafe.Add(a, uint32(P)))
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e0 = Fn25397(m, eV, eY, eZ, l2)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = Fn25400(m, e0, 47, l2)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ai = b + 96
	cf = 23891360
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	e4 = Fn27955(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e7 = Fn25397(m, e2, e5, e6, l2)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn26790(m, L, e9, b+120, l2)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cg == 2 {
		goto c7
	}
	if 0 < cg {
		goto c4
	}
c8:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if fb != 0 {
		goto c9
	}
da:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	c = 0
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+150)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+149)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+147)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+146)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+143)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+142)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+141)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+139)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b)+138)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+135)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+134)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+133)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+131)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+130)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	ch = base.B2i32(fe == c) | (base.B2i32(ff == c) | (base.B2i32(fg == c) | (base.B2i32(fh == c) | (base.B2i32(fi == c) | (base.B2i32(fj == c) | (base.B2i32(fk == c) | (base.B2i32(fl == c) | (base.B2i32(fm == c) | (base.B2i32(fn == c) | (base.B2i32(fo == c) | (base.B2i32(fp == c) | (base.B2i32(fq == c) | (base.B2i32(fr == c) | (base.B2i32(fs == c) | (base.B2i32(ft == c) | (base.B2i32(fu == c) | (base.B2i32(fv == c) | (base.B2i32(fw == c) | (base.B2i32(fx == c) | (base.B2i32(fy == c) | (base.B2i32(fz == c) | (base.B2i32(fA == c) | (base.B2i32(fB == c) | (base.B2i32(fC == c) | base.B2i32(fD == c)))))))))))))))))))))))))
	goto aq
c5:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 0
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c8
c9:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn25407(m, fc)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto da
as:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fL = Fn26653(m, fK+644, l0+4)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto at
au:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fP = Fn26653(m, fO+1092, l0+68)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto av
aw:
	cl = l0 + 266
	goto ax
ay:
	aj = fS
	goto az
aA:
	aT = ci
	goto aB
aC:
	co = cj
	goto aD
aE:
	aV = fU
	goto aF
aG:
	aW = l0 + 266
	goto aH
aI:
	if 1 == aV {
		Q = n
		goto j
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aW+2))))
	if cq&64512 != 56320 {
		Q = n
		goto j
	}
	g = n<<10 + cq - 56613888
	goto aJ
aK:
	cu = l0 + 1162
	goto aL
aM:
	ak = fX
	goto aN
aO:
	aX = cr
	goto aP
aQ:
	cx = cs
	goto aR
aS:
	aZ = fZ
	goto aT
aU:
	a0 = l0 + 1162
	goto aV
aW:
	if 1 == aZ {
		R = o
		goto k
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a0+2))))
	if cz&64512 != 56320 {
		R = o
		goto k
	}
	cA = o<<10 + cz - 56613888
	goto aX
aY:
	cE = l0 + 1226
	goto aZ
a0:
	al = f2
	goto a1
a2:
	a1 = cB
	goto a3
a4:
	cH = cC
	goto a5
a6:
	a3 = f4
	goto a7
a8:
	a4 = l0 + 1226
	goto a9
ba:
	if 1 == a3 {
		S = p
		goto l
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(a4+2))))
	if cJ&64512 != 56320 {
		S = p
		goto l
	}
	cK = p<<10 + cJ - 56613888
	goto bb
bc:
	cO = l0 + 1290
	goto bd
be:
	am = f7
	goto bf
bg:
	a5 = cL
	goto bh
bi:
	cR = cM
	goto bj
bk:
	a7 = f9
	goto bl
bm:
	a8 = l0 + 1290
	goto bn
bo:
	if 1 == a7 {
		T = q
		goto m
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(a8+2))))
	if cT&64512 != 56320 {
		T = q
		goto m
	}
	cU = q<<10 + cT - 56613888
	goto bp
bq:
	cY = l0 + 1354
	goto br
bs:
	an = gc
	goto bt
bu:
	a9 = cV
	goto bv
bw:
	c1 = cW
	goto bx
by:
	bb = ge
	goto bz
bA:
	bc = l0 + 1354
	goto bB
bC:
	if 1 == bb {
		U = r
		goto n
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(bc+2))))
	if c3&64512 != 56320 {
		U = r
		goto n
	}
	c4 = r<<10 + c3 - 56613888
	goto bD
bE:
	c8 = l0 + 1418
	goto bF
bG:
	ao = gh
	goto bH
bI:
	bd = c5
	goto bJ
bK:
	db = c6
	goto bL
bM:
	bf = gj
	goto bN
bO:
	bg = l0 + 1418
	goto bP
bQ:
	if 1 == bf {
		V = s
		goto o
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bg+2))))
	if dd&64512 != 56320 {
		V = s
		goto o
	}
	de = s<<10 + dd - 56613888
	goto bR
bS:
	di = l0 + 1482
	goto bT
bU:
	ap = gm
	goto bV
bW:
	bh = df
	goto bX
bY:
	dl = dg
	goto bZ
b0:
	bj = gp
	goto b1
b2:
	bk = l0 + 1482
	goto b3
b4:
	if 1 == bj {
		W = t
		goto p
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bk+2))))
	if dn&64512 != 56320 {
		W = t
		goto p
	}
	do = t<<10 + dn - 56613888
	goto b5
b6:
	ds = l0 + 1546
	goto b7
b8:
	aq = gs
	goto b9
ca:
	bl = dp
	goto cb
cc:
	dv = dq
	goto cd
ce:
	bn = gu
	goto cf
cg:
	bo = l0 + 1546
	goto ch
ci:
	if 1 == bn {
		X = u
		goto q
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bo+2))))
	if dx&64512 != 56320 {
		X = u
		goto q
	}
	dy = u<<10 + dx - 56613888
	goto cj
ck:
	dC = l0 + 1610
	goto cl
cm:
	ar = gx
	goto cn
co:
	bp = dz
	goto cp
cq:
	dF = dA
	goto cr
cs:
	br = gz
	goto ct
cu:
	bs = l0 + 1610
	goto cv
cw:
	if 1 == br {
		Y = v
		goto r
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bs+2))))
	if dH&64512 != 56320 {
		Y = v
		goto r
	}
	dI = v<<10 + dH - 56613888
	goto cx
cy:
	dM = l0 + 1674
	goto cz
cA:
	as = gC
	goto cB
cC:
	bt = dJ
	goto cD
cE:
	dP = dK
	goto cF
cG:
	bv = gE
	goto cH
cI:
	bw = l0 + 1674
	goto cJ
cK:
	if 1 == bv {
		Z = w
		goto s
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bw+2))))
	if dR&64512 != 56320 {
		Z = w
		goto s
	}
	dS = w<<10 + dR - 56613888
	goto cL
cM:
	dT = -1
	goto cN
cO:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if gP != 0 {
		goto cQ
	}
	goto cP
cR:
	Fn26767(m, bx)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto cS
cT:
	Fn26767(m, i)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto cU
cV:
	Fn26767(m, L)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn24369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, av, b, aw, E, g, F, G, ax, ay, H, q, az, I, r, k int32
	var J, K, e, L, N, aA, O, P, Q, s, R, S, aB, aC, aD, aE int32
	var aF, T, aG, t, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, aH, ah, h, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var ai, c, aU, aV, aW, aX, aY, aZ, aj, a0, l, ak, a1, i, u, a2 int32
	var a3, a4, v, j, a5, a6, a7, a8, w, a9, ba, bb, al, am, bc, bd int32
	var an, ao, x, be, bf, y, bg, bh, bi, bj, ap, bk, aq, f, bl, bm int32
	var bn, bo, bp, bq, ar, n, o, as, br, z, bs, bt, bu, A, bv, bw int32
	var bx, by, bz, at, bA, au, bB, bC, bD, bE, B, bF, bG, bH, C, bI int32
	var bJ, bK, d int32
	var p int64
	_, _, _, _, _, _, _, _, _, _ = aK, aN, aP, aR, a9, be, bm, by, bB, bD
	D = 0
	av = m.G0
	b = av - 272
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if D < aw {
		d = D
		goto b
	}
	E = 192
	if l2&E != E {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2&15 - 1 {
	case 0, 1, 3:
		d = l2
		goto b
	default:
	case 4:
		C = l2
		goto c
	case 5:
		B = l2
		goto d
	case 7:
		goto n
	case 8:
		goto o
	case 11:
		ag = l2
		goto e
	case 13:
		T = l2
		goto f
	case 14:
		goto g
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 272
	return d
m:
	d = l2
	goto b
c:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = Fn24373(m, l0, bI+int32(uint32(C)>>11)&2097148, int32(uint32(C)>>8)&31, l4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = bJ
	goto b
d:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = Fn24372(m, l0, bF+int32(uint32(B)>>10)&4194296, int32(uint32(B)>>8)&31, l4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = bG
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 4294967296
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+188)) = uint16(aT)
	ai = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ai
	c = b + 116
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aU)
	aV = 34
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if I&207 == 201 {
		goto r
	}
	aY = Fn24369(m, l0, l1, r, 1, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aj = Fn24367(m, l0, c, aY, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj
	l = aj
s:
	ak = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a1 <= ak {
		goto t
	}
	au = ak
u:
	bB = Fn26647(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn26647(m, b+184)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d = au
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967296
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aH)
	ah = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	h = b + 180
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aI)
	aJ = 34
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	aK = Fn24371(m, l0, h, l1, l2, b+16, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aN = Fn26533(m, l0+84, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn26647(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn26647(m, b+20)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = aM<<13 | 199
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	d = ag
	goto b
f:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = *(*int64)(unsafe.Add(a, uint32(aG+int32(uint32(T)>>10)&4194296)))
	t = base.I32_wrap_i64(p)
	U = 255
	V = (l1-t>>8)*(t&127) + base.I32_wrap_i64(int64(uint64(p)>>40))&U - 2
	W = base.I32_div_s(V, int32(254))
	X = W + base.I32_wrap_i64(int64(uint64(p)>>48))&U
	if t&128 != 0 {
		goto w
	}
	ab = X - 2
	ac = 254
	ad = base.I32_div_s(ab, ac)
	ae = ad
	af = (ab-ad*ac)<<16 + 131072
x:
	d = base.I32_wrap_i64(int64(uint64(p)>>32))&-16777216 + ae<<24 | (af | ((V-W*254)<<8 + 512)) | 193
	goto b
g:
	s = l1 + 1
	R = 18
	S = base.I32_div_s(s, R)
	aB = base.I32_rem_s(S, int32(254))
	aC = base.I32_div_s(s, int32(4572))
	aD = base.I32_rem_s(aC, int32(251))
	aE = Fn24370(m, l0, base.I64_extend_i32_u((s-S*R)*14+2|(aB<<8+512)|(aD<<16+262144)|-33554432)<<32|83887360, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
	goto b
h:
	K = 192
	if k&K != K {
		d = k
		goto b
	}
	e = k
y:
	L = e & 15
	if 2 <= uint32(L-8) {
		goto z
	}
	N = J + int32(uint32(e)>>12)&1048574
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	P = aA<<16 | O
	Q = 192
	if O&Q == Q {
		e = P
		goto y
	}
	d = P
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = H + int32(uint32(l2)>>12)&1048574
	az = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	r = az<<16 | I
	if l3 != 0 {
		goto q
	}
	k = r
	J = H
	goto h
o:
	if l3 != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = F + int32(uint32(l2)>>12)&1048574
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
	k = ax<<16 | ay
	J = F
	goto h
z:
	switch L - 1 {
	case 0, 1, 3:
		d = e
		goto b
	default:
		goto p
	case 4:
		goto A
	case 5:
		goto B
	case 11:
		goto C
	case 13:
	case 14:
		goto g
	}
	T = e
	goto f
C:
	ag = e
	goto e
B:
	B = e
	goto d
A:
	C = e
	goto c
a:
	return 0
w:
	Y = X - 4
	Z = 251
	aa = base.I32_div_s(Y, Z)
	ae = aa
	af = (Y-aa*Z)<<16 + 262144
	goto x
r:
	aW = Fn24371(m, l0, c, l1, r, b+180, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	l = aW
	goto s
t:
	i = l0 + 60
	u = 0
	if l < u {
		v = u
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a2 <= l {
		v = u
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+l<<2)))
	v = a4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 4
	j = Fn26092(m, b+16, b+12, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = Fn26094(m, j, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto D
	}
E:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	by = Fn26533(m, l0+84, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	at = bx<<13 | 199
F:
	Fn26093(m, j)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	au = at
	goto u
D:
	w = v
G:
	a9 = Fn26653(m, c, j+24)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if al < 0 {
		goto H
	}
	am = al >> 5
I:
	Fn26690(m, c, am)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	an = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if an < 0 {
		goto J
	}
	ao = int32(uint32(an) >> 5)
K:
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(ao)
	x = 0
	be = Fn26644(m, c, x, x, b+270, x, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if y&207 == 201 {
		goto L
	}
	bi = Fn24369(m, l0, l1, y, 1, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ap = -1
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bk {
		n = ap
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 524288 <= aq {
		goto M
	}
	f = Fn25405(m, 88)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if f != 0 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bo {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
k:
	Fn27005(m, i, f, l4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bq {
		goto O
	}
	ar = aq
P:
	n = ar
j:
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = n
	o = n
Q:
	as = 0
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	if as < br {
		at = as
		goto F
	}
	z = 0
	if o < z {
		A = z
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bs <= o {
		A = z
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+o<<2)))
	A = bu
l:
	bv = Fn26094(m, j, l4)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		w = A
		goto G
	}
	goto E
H:
	am = bb
	goto I
J:
	ao = bd
	goto K
L:
	bg = Fn24371(m, l0, c, l1, y, w, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	o = bg
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	n = ap
	goto j
N:
	bm = Fn26640(m, f+4, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bi
	goto k
O:
	ar = -1
	goto P
}
func Fn24371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, J, b, K, L, N, l, O, P, Q, R, w, S, g, d, T int32
	var U, V, W, X, x, n, y, z, o, Y, Z, aa, p, A, B, ab int32
	var C, c, ac, ad, ae, af, e, q, r, D, ag, E, F, ah, ai, aj int32
	var ak, al, am, h, f, an, ao, ap, aq, ar, G, s, H, t, as, at int32
	var au, u, i, av, aw, ax, I, ay, az, aA, aB, j, aC, k int32
	_, _, _ = U, ah, ao
	v = 0
	J = m.G0
	b = J - 112
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	if v < K {
		k = v
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = N + int32(uint32(l3)>>12)&1048574
	if l3&256 == 0 {
		goto j
	}
	A = l4
	B = -1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	c = Fn26092(m, b+12, b+8, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = Fn26094(m, c, l5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		j = B
		goto d
	}
	if C < 0 {
		goto l
	}
	e = C >> 5
m:
	q = l0 + 60
	r = A
n:
	D = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+32))
	E = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if E < D {
		goto o
	}
	F = E >> 5
p:
	ah = Fn26686(m, l1, c+24, D, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ak = Fn24369(m, l0, l2, aj, 1, l5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l5)))
	if am <= 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = -1
	j = 0
d:
	Fn26093(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = j
c:
	m.G0 = b + 112
	return k
j:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	Q = Fn24369(m, l0, l2, O|P<<16, 1, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	if S <= w {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+84)) = -1
	k = w
	goto c
a:
	return 0
u:
	d = Fn25405(m, 88)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < W {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
e:
	Fn27005(m, l0+60, d, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < x {
		goto w
	}
	n = g
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+84)) = n
	y = 0
	if y < x {
		k = y
		goto c
	}
	z = l0 + 60
	o = 0
	if g < o {
		p = o
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Y <= g {
		p = o
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	p = aa
f:
	A = p
	B = n
	goto k
s:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g < 524288 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	goto t
v:
	U = Fn26640(m, d+4, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Q
	goto e
w:
	n = -1
	goto x
l:
	e = ab
	goto m
y:
	j = s
	goto d
o:
	F = ag
	goto p
z:
	f = Fn25405(m, 88)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f != 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aq {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
g:
	Fn27005(m, q, f, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < G {
		goto B
	}
	s = h
C:
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = s
	H = 0
	if H < G {
		j = H
		goto d
	}
	t = 0
	if h < t {
		u = t
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if as <= h {
		u = t
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at+h<<2)))
	u = au
h:
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e != 0 {
		goto i
	}
	if i&1 == 0 {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if av&1 != 0 {
		goto D
	}
b:
	aA = Fn26094(m, c, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		r = u
		goto n
	}
	goto y
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h < 524288 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	goto r
A:
	ao = Fn26640(m, f+4, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ak
	goto g
B:
	s = -1
	goto C
i:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < 0 {
		goto E
	}
	I = i >> 5
F:
	if uint32(I) <= uint32(e) {
		goto b
	}
	if base.B2i32(1023 < e) == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	az = i | 65504
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(az)
	goto b
D:
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aw)
	goto b
E:
	I = ax
	goto F
G:
	ay = i&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ay)
	goto b
}
func Fn24738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, f5, f6, b, c, f7, X, f8, ck, f, g, f9, cl, e, cm, ga int32
	var gb, cn, co, cp, cq, gc, gd, bk, ge, gf, gg, gh, gi, gj, gk, gl int32
	var ay, gm, cr, cs, bl, ct, cu, bm, cv, cw, cx, bn, cy, K, Y, aK int32
	var cz, cA, cB, bo, cC, cD, bp, aL, cE, bq, aM, aN, br, cF, cG, cH int32
	var cI, gn, gp, gq, cJ, gr, gs, gt, cK, cL, cM, cN, cO, gu, aO, gv int32
	var cP, gw, gx, gy, gz, gA, gB, cQ, gC, gD, cR, gE, gF, gG, gH, gI int32
	var cS, cT, bs, L, cU, cV, cW, aP, cX, aQ, cY, d, gJ, bt, gK, aR int32
	var cZ, c0, gL, A, gM, gN, c1, aS, aT, bu, aU, gO, bv, gP, aV, c2 int32
	var c3, bw, c4, c5, c6, c7, c8, c9, Z, gQ, gR, bx, gS, aa, gT, da int32
	var by, aW, bz, db, dc, dd, bA, de, bB, bC, gU, gV, gW, gX, gY, bD int32
	var df, gZ, ab, g0, dg, bE, aX, dh, di, bF, dj, bG, dk, bH, bI, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, dl, dm, dn, do, bJ, dp, dq, aY, dr int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, ac, hv, hw, hx, hy, hz, bK, ds, dt, hA int32
	var du, dv, hB, dw, aZ, bL, dx, dy, hC, bM, dz, hD, bN, bO, hE, bP int32
	var N, dA, az, dB, ad, bQ, hF, dC, dD, ae, dE, hG, a0, B, dF, hH int32
	var dG, dH, aA, hI, dI, a1, dJ, dK, h, hJ, bR, bS, hK, bT, dL, i int32
	var dM, dN, dO, O, dP, af, hL, dQ, dR, ag, dS, dT, dU, hM, a2, C int32
	var dV, hN, dW, dX, aB, hO, dY, a3, dZ, d0, j, hP, bU, bV, hQ, bW int32
	var d1, k, d2, d3, d4, P, d5, ah, hR, d6, d7, ai, d8, d9, ea, hS int32
	var a4, D, eb, hT, ec, ed, aC, hU, ee, a5, ef, eg, l, hV, bX, bY int32
	var hW, bZ, eh, n, ei, ej, ek, Q, el, aj, hX, em, en, ak, eo, ep int32
	var eq, hY, a6, E, er, hZ, es, et, aD, h0, eu, a7, ev, ew, o, h1 int32
	var b0, b1, h2, b2, ex, p, ey, ez, eA, R, eB, al, h3, eC, eD, am int32
	var eE, eF, eG, h4, a8, F, eH, h5, eI, eJ, aE, h6, eK, a9, eL, eM int32
	var q, h7, b3, b4, h8, b5, eN, r, eO, eP, eQ, S, eR, an, h9, eS int32
	var eT, ao, eU, eV, eW, ia, ba, G, eX, ib, eY, eZ, aF, ic, e0, bb int32
	var e1, e2, s, id, b6, b7, ie, b8, e3, t, e4, e5, e6, T, e7, ap int32
	var ig, e8, e9, aq, fa, fb, fc, ih, bc, H, fd, ii, fe, ff, aG, ij int32
	var fg, bd, fh, fi, u, ik, b9, ca, il, cb, fj, v, fk, fl, fm, U int32
	var fn, ar, im, fo, fp, as, fq, fr, fs, in, be, I, ft, io, fu, fv int32
	var aH, ip, fw, bf, fx, fy, w, iq, cc, cd, ir, ce, fz, x, fA, fB int32
	var fC, V, fD, at, is, fE, fF, au, fG, fH, fI, it, bg, J, fJ, iu int32
	var fK, fL, aI, iv, fM, bh, fN, fO, y, iw, cf, cg, ix, ch, fP, z int32
	var fQ, fR, fS, W, fT, ci, iy, fU, fV, av, fW, fX, fY, iz, bi, aw int32
	var fZ, iA, f0, f1, aJ, iB, f2, cj, f3, f4, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM int32
	var bj, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	_, _, _, _, _, _, _, _ = gQ, gU, gX, g1, g4, g6, iC, iE
	ax = Fn25405(m, 840)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if ax != 0 {
		goto U
	}
V:
	return 0
a:
	return 0
U:
	f6 = m.G0
	b = f6 - 160
	m.G0 = b
	c = Fn23197(m, ax)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23938732
	X = Fn25528(m, c+76, l0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(c)+836)) = ck
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+748)) = uint16(f)
	g = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+684)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = ck
	*(*uint16)(unsafe.Add(a, uint32(c)+616)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+512)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+448)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+384)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+256)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+192)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+824)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+816)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+808)) = bj
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	switch f9 {
	case 0:
		cl = 9355702
		goto p
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gp = Fn24802(m, l0, l1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = gp
	cJ = 0
	gr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cJ < gr {
		goto o
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch gs {
	case 0:
		cM = 9355702
		goto q
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cm = Fn27955(m, e)
	a = m.M
	if cm == 0 {
		goto aa
	}
	ay = c + 112
	if cm <= 3 {
		goto ab
	}
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(gn)
	goto l
p:
	e = cl
	goto r
W:
	cl = X + 14
	goto p
X:
	e = X + 23
	goto r
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	switch ga {
	case 0:
		cp = 9355702
		goto s
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn25569(m, b+88, cq, b+156)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = c + 112
	ge = Fn26439(m, gd, bk, 4, b+156)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gg <= 0 {
		goto ae
	}
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(gi)
af:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if gj == 0 {
		goto l
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn25407(m, gk)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto l
s:
	cq = cp
	goto t
ac:
	cp = X + 19
	goto s
ad:
	gb = *(*int32)(unsafe.Add(a, uint32(X)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if cn != 0 {
		goto ag
	}
	co = 9355702
ah:
	cq = co
	goto t
ag:
	co = cn
	goto ah
ae:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(ge+bk))) = uint8(gh)
	goto af
ab:
	if (e^ay)&3 != 0 {
		goto ai
	}
	if e&3 == 0 {
		K = e
		Y = ay
		goto m
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(cr)
	if cr == 0 {
		goto k
	}
	cs = c + 113
	bl = e + 1
	if bl&3 == 0 {
		goto aj
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ct)
	if ct == 0 {
		goto k
	}
	cu = c + 114
	bm = e + 2
	if bm&3 == 0 {
		goto ak
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(cv)
	if cv == 0 {
		goto k
	}
	cw = 3
	cx = c + 115
	bn = e + cw
	if bn&cw == 0 {
		goto al
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(cy)
	if cy == 0 {
		goto k
	}
	K = e + 4
	Y = c + 116
m:
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	cz = -2139062144
	if (16843008-aK|aK)&cz != cz {
		bq = K
		aM = aK
		aN = Y
		goto u
	}
	cA = K
	cB = aK
	bo = Y
am:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cB
	cC = 4
	cD = bo + cC
	bp = cA + cC
	aL = *(*int32)(unsafe.Add(a, uint32(bp)))
	cE = -2139062144
	if (16843008-aL|aL)&cE == cE {
		cA = bp
		cB = aL
		bo = cD
		goto am
	}
	bq = bp
	aM = aL
	aN = cD
u:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aM)
	if aM&255 == 0 {
		goto k
	}
	br = bq + 1
	cF = aN
an:
	cG = 1
	cH = cF + cG
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(cI)
	if cI != 0 {
		br = br + cG
		cF = cH
		goto an
	}
k:
	goto l
ai:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bq = e
	aM = gm
	aN = ay
	goto u
aj:
	K = bl
	Y = cs
	goto m
ak:
	K = bm
	Y = cu
	goto m
al:
	K = bn
	Y = cx
	goto m
o:
	m.G0 = b + 160
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iJ <= 0 {
		goto ao
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ax)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	m.T0[iL].(func(*base.Module, int32))(m, ax)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto V
v:
	cO = Fn26784(m, 8816862, cN, l1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aO = Fn26786(m, cO, 23938772, 0, l1)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	cP = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gw <= cP {
		goto ap
	}
	bs = cP
	L = cJ
aq:
	cU = c + 508
	cV = c + 444
	cW = c + 380
	aP = c + 316
	cX = c + 252
	aQ = c + 188
	if bs != 0 {
		goto ar
	}
	cY = 23938820
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	d = b + 88
	gJ = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(gJ)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	bt = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if bt == 0 {
		goto at
	}
	aR = Fn26892(m, bt)
	a = m.M
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aR <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	c0 = cZ | -32
av:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bt
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR + 1
aw:
	gL = m.G0
	A = gL + -64
	m.G0 = A
	gM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gM {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if c1 < 0 {
		goto ax
	}
	aS = c1 >> 5
ay:
	aT = aS & (aS >> 31)
	bu = aS - aT
	aU = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aU&1 != 0 {
		Z = -1
		goto az
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aU&2 != 0 {
		goto aA
	}
	bv = gO
aB:
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU < 0 {
		goto aC
	}
	aV = aU >> 5
aD:
	if aT < aV {
		goto aE
	}
	c2 = aV
aF:
	c3 = 0
	if c3 <= aT {
		goto aG
	}
	bw = c3
aH:
	c4 = aV - bw
	if bu < c4 {
		goto aI
	}
	c5 = c4
aJ:
	c6 = 0
	if c6 <= bu {
		goto aK
	}
	c7 = c6
aL:
	c8 = Fn26890(m, bv+bw<<1, c7, 23939132, 3)
	a = m.M
	if c8 != 0 {
		goto aM
	}
	c9 = -1
aN:
	Z = c9
az:
	if Z < 0 {
		goto aO
	}
	gQ = Fn26641(m, c+124, d, 0)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	bx = 0
	gS = m.G0
	aa = gS - 16
	m.G0 = aa
	gT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	by = base.I32_extend16_s(da)
	if by < bx {
		goto aP
	}
	aW = by >> 5
aQ:
	if bx < aW {
		goto aR
	}
	bz = aW
aS:
	if da&17 == 0 {
		goto aT
	}
aU:
	bB = -2
	bC = b + 94
x:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bC + bz<<1
	gU = Fn26636(m, A, 0, aa+12, bB)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = gV
	m.G0 = aa + 16
	Fn24731(m, A, c+680)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = Fn26647(m, A)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	bD = Z + 3
	df = 2147483647
	gZ = m.G0
	ab = gZ - 16
	m.G0 = ab
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bE = base.I32_extend16_s(dg)
	if bE < 0 {
		goto aV
	}
	aX = bE >> 5
aW:
	if bD < aX {
		goto aX
	}
	dh = aX
aY:
	di = 0
	if di <= bD {
		goto aZ
	}
	bF = di
a0:
	if dg&17 == 0 {
		goto a1
	}
a2:
	bH = -2
	bI = b + 94
y:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bI + bF<<1
	g1 = Fn26636(m, A, 0, ab+12, bH)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = g2
	m.G0 = ab + 16
	Fn24731(m, A, c+744)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = Fn26647(m, A)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
w:
	m.G0 = A - -64
	g6 = Fn26647(m, d)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g8
	if L == 0 {
		goto z
	}
	dl = 59
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if dm == dl {
		dq = L
		goto a3
	}
	dn = L
	do = dm
a4:
	if do == 0 {
		goto a5
	}
	bJ = dn + 2
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if dp != dl {
		dn = bJ
		do = dp
		goto a4
	}
	dq = bJ
a3:
	aY = dq
a6:
	if aY == 0 {
		goto z
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	Fn26639(m, aQ, dr, b+80, (aY-L)>>1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY + 2
	Fn26639(m, aP, 1, b+76, -1)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hc
	Fn24728(m, aQ, cX, b+88)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	Fn24728(m, aP, cW, b+88)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn24729(m, aQ, cV, b+88)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	Fn24729(m, aP, cU, b+88)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hh <= 0 {
		goto a7
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23938834
	Fn26639(m, cV, 1, b+72, -1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 23938840
	Fn26639(m, aQ, 1, b+68, -1)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23938864
	Fn26639(m, cX, 1, b - -64, -1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 23938882
	Fn26639(m, cU, 1, b+60, -1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 23938888
	Fn26639(m, aP, 1, b+56, -1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 23938912
	Fn26639(m, cW, 1, b+52, -1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ht
a7:
	Fn24730(m, c, l1)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ac = Fn24043(m, l0, l1)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if ac != 0 {
		goto a8
	}
	iS = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(c)+604)) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(c)+596)) = iT
	iU = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(c)+588)) = iU
	iV = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(c)+580)) = iV
	iW = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(c)+572)) = iW
	goto o
q:
	cN = cM
	goto v
Y:
	cM = l0 + 19
	goto q
Z:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	if cK != 0 {
		goto a9
	}
	cL = 9355702
ba:
	cN = cL
	goto v
a9:
	cL = cK
	goto ba
ap:
	gx = Fn26785(m, aO, 23938784, b+88, l1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gA = Fn26785(m, aO, 23938794, b+88, l1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < cQ {
		goto bb
	}
bc:
	if 0 < gz {
		goto bd
	}
	cR = 0
be:
	gE = Fn26785(m, aO, 23938808, b+88, l1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn26767(m, aO)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	Fn26767(m, cO)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	cS = 0
	if cS < gG {
		goto bf
	}
	cT = cS
bg:
	bs = cR
	L = cT
	goto aq
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gA
	Fn26639(m, c+612, 1, b+152, cQ)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	goto bc
bd:
	cR = gx
	goto be
bf:
	cT = gE
	goto bg
ar:
	cY = bs
	goto as
at:
	gK = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(gK)
	goto aw
au:
	c0 = cZ&31 | aR<<5
	goto av
ax:
	aS = gN
	goto ay
aA:
	bv = b + 94
	goto aB
aC:
	aV = gP
	goto aD
aE:
	c2 = aT
	goto aF
aG:
	bw = c2
	goto aH
aI:
	c5 = bu
	goto aJ
aK:
	c7 = c5
	goto aL
aM:
	c9 = (c8 - bv) >> 1
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto w
aP:
	aW = gT
	goto aQ
aR:
	bz = bx
	goto aS
aT:
	db = aW - bz
	if Z < db {
		goto bh
	}
	dc = db
bi:
	dd = 0
	if dd <= Z {
		goto bj
	}
	bA = dd
bk:
	if by&2 != 0 {
		goto bl
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if de != 0 {
		bB = bA
		bC = de
		goto x
	}
	goto aU
bh:
	dc = Z
	goto bi
bj:
	bA = dc
	goto bk
bl:
	bB = bA
	bC = b + 94
	goto x
aV:
	aX = g0
	goto aW
aX:
	dh = bD
	goto aY
aZ:
	bF = dh
	goto a0
a1:
	dj = aX - bF
	if df < dj {
		goto bm
	}
	bG = dj
bn:
	if bE&2 != 0 {
		goto bo
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dk != 0 {
		bH = bG
		bI = dk
		goto y
	}
	goto a2
bm:
	bG = df
	goto bn
bo:
	bH = bG
	bI = b + 94
	goto y
a5:
	aY = 0
	goto a6
a8:
	hw = int32(*(*int8)(unsafe.Add(a, uint32(ac)+72)))
	if hw == 0 {
		goto bp
	}
bq:
	iN = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(c)+604)) = iN
	iO = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(c)+596)) = iO
	iP = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(c)+588)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(c)+580)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(c)+572)) = iR
br:
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	m.T0[iH].(func(*base.Module, int32))(m, ac)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto o
bp:
	hx = *(*int32)(unsafe.Add(a, uint32(ac)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	m.T0[hy].(func(*base.Module, int32, int32))(m, b+88, ac)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	bK = b + 88
	ds = 0
	dt = 2147483647
	hA = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+4)))
	if du&2 != 0 {
		goto bs
	}
	dv = hA
bt:
	hB = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	dw = base.I32_extend16_s(du)
	if dw < 0 {
		goto bu
	}
	aZ = dw >> 5
bv:
	if ds < aZ {
		goto bw
	}
	bL = aZ
bx:
	dx = aZ - bL
	if dt < dx {
		goto by
	}
	dy = dx
bz:
	hC = Fn26901(m, dv+bL<<1, dy)
	a = m.M
	if hC == 10 {
		goto bA
	}
	iE = Fn26647(m, b+88)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto bq
bs:
	dv = b + 94
	goto bt
bu:
	aZ = hB
	goto bv
bw:
	bL = ds
	goto bx
by:
	dy = dt
	goto bz
bA:
	bM = b + 88
	dz = 0
	hD = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(bM)+4)))
	if bN < dz {
		goto bB
	}
	bO = bN >> 5
bC:
	if uint32(bO) <= uint32(dz) {
		az = 65535
		goto n
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if bN&2 != 0 {
		goto bD
	}
	bP = hE
bE:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bP+0))))
	if N&63488 != 55296 {
		az = N
		goto n
	}
	if N&1024 == 0 {
		goto bF
	}
	az = N
n:
	dB = az
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = dB
	ad = b + 88
	bQ = 0
	hF = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	dD = base.I32_extend16_s(dC)
	if dD < bQ {
		goto bH
	}
	ae = dD >> 5
bI:
	if bQ < ae {
		goto bJ
	}
	dE = ae
bK:
	hG = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if dC&2 != 0 {
		goto bL
	}
	a0 = hG
bM:
	B = dE
	dF = 2
bN:
	if B < ae {
		goto bO
	}
	if 0 <= ae {
		h = B
		goto A
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(a0+B<<1))))
	if dG == 0 {
		h = B
		goto A
	}
	dH = dG
bP:
	aA = B + 1
	if dH&64512 != 55296 {
		a1 = aA
		goto B
	}
	if aA == ae {
		a1 = aA
		goto B
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(a0+aA<<1))))
	if hI&64512 == 56320 {
		goto bQ
	}
	dI = aA
bR:
	a1 = dI
B:
	dJ = 1
	dK = dF - dJ
	if dJ < dK {
		B = a1
		dF = dK
		goto bN
	}
	h = a1
A:
	hJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(ad)+4)))
	if bR < 0 {
		goto bS
	}
	bS = bR >> 5
bT:
	if uint32(bS) <= uint32(h) {
		O = 65535
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bR&2 != 0 {
		goto bU
	}
	bT = hK
bV:
	dL = bT + h<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if i&63488 != 55296 {
		O = i
		goto b
	}
	if i&1024 == 0 {
		goto bW
	}
	if h <= 0 {
		O = i
		goto b
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dL-2))))
	if dO&64512 != 55296 {
		O = i
		goto b
	}
	O = i + dO<<10 - 56613888
b:
	dP = O
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = dP
	af = b + 88
	hL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	dR = base.I32_extend16_s(dQ)
	if dR < 0 {
		goto bY
	}
	ag = dR >> 5
bZ:
	if h < ag {
		goto b0
	}
	dS = ag
b1:
	dT = 0
	if dT <= h {
		goto b2
	}
	dU = dT
b3:
	hM = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dQ&2 != 0 {
		goto b4
	}
	a2 = hM
b5:
	C = dU
	dV = 2
b6:
	if C < ag {
		goto b7
	}
	if 0 <= ag {
		j = C
		goto C
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(a2+C<<1))))
	if dW == 0 {
		j = C
		goto C
	}
	dX = dW
b8:
	aB = C + 1
	if dX&64512 != 55296 {
		a3 = aB
		goto D
	}
	if aB == ag {
		a3 = aB
		goto D
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(a2+aB<<1))))
	if hO&64512 == 56320 {
		goto b9
	}
	dY = aB
ca:
	a3 = dY
D:
	dZ = 1
	d0 = dV - dZ
	if dZ < d0 {
		C = a3
		dV = d0
		goto b6
	}
	j = a3
C:
	hP = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(af)+4)))
	if bU < 0 {
		goto cb
	}
	bV = bU >> 5
cc:
	if uint32(bV) <= uint32(j) {
		P = 65535
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if bU&2 != 0 {
		goto cd
	}
	bW = hQ
ce:
	d1 = bW + j<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	if k&63488 != 55296 {
		P = k
		goto c
	}
	if k&1024 == 0 {
		goto cf
	}
	if j <= 0 {
		P = k
		goto c
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d1-2))))
	if d4&64512 != 55296 {
		P = k
		goto c
	}
	P = k + d4<<10 - 56613888
c:
	d5 = P
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = d5
	ah = b + 88
	hR = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+4)))
	d7 = base.I32_extend16_s(d6)
	if d7 < 0 {
		goto ch
	}
	ai = d7 >> 5
ci:
	if j < ai {
		goto cj
	}
	d8 = ai
ck:
	d9 = 0
	if d9 <= j {
		goto cl
	}
	ea = d9
cm:
	hS = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if d6&2 != 0 {
		goto cn
	}
	a4 = hS
co:
	D = ea
	eb = 2
cp:
	if D < ai {
		goto cq
	}
	if 0 <= ai {
		l = D
		goto E
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(a4+D<<1))))
	if ec == 0 {
		l = D
		goto E
	}
	ed = ec
cr:
	aC = D + 1
	if ed&64512 != 55296 {
		a5 = aC
		goto F
	}
	if aC == ai {
		a5 = aC
		goto F
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(a4+aC<<1))))
	if hU&64512 == 56320 {
		goto cs
	}
	ee = aC
ct:
	a5 = ee
F:
	ef = 1
	eg = eb - ef
	if ef < eg {
		D = a5
		eb = eg
		goto cp
	}
	l = a5
E:
	hV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(ah)+4)))
	if bX < 0 {
		goto cu
	}
	bY = bX >> 5
cv:
	if uint32(bY) <= uint32(l) {
		Q = 65535
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if bX&2 != 0 {
		goto cw
	}
	bZ = hW
cx:
	eh = bZ + l<<1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	if n&63488 != 55296 {
		Q = n
		goto d
	}
	if n&1024 == 0 {
		goto cy
	}
	if l <= 0 {
		Q = n
		goto d
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(eh-2))))
	if ek&64512 != 55296 {
		Q = n
		goto d
	}
	Q = n + ek<<10 - 56613888
d:
	el = Q
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = el
	aj = b + 88
	hX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	en = base.I32_extend16_s(em)
	if en < 0 {
		goto cA
	}
	ak = en >> 5
cB:
	if l < ak {
		goto cC
	}
	eo = ak
cD:
	ep = 0
	if ep <= l {
		goto cE
	}
	eq = ep
cF:
	hY = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if em&2 != 0 {
		goto cG
	}
	a6 = hY
cH:
	E = eq
	er = 2
cI:
	if E < ak {
		goto cJ
	}
	if 0 <= ak {
		o = E
		goto G
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(a6+E<<1))))
	if es == 0 {
		o = E
		goto G
	}
	et = es
cK:
	aD = E + 1
	if et&64512 != 55296 {
		a7 = aD
		goto H
	}
	if aD == ak {
		a7 = aD
		goto H
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+aD<<1))))
	if h0&64512 == 56320 {
		goto cL
	}
	eu = aD
cM:
	a7 = eu
H:
	ev = 1
	ew = er - ev
	if ev < ew {
		E = a7
		er = ew
		goto cI
	}
	o = a7
G:
	h1 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(aj)+4)))
	if b0 < 0 {
		goto cN
	}
	b1 = b0 >> 5
cO:
	if uint32(b1) <= uint32(o) {
		R = 65535
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if b0&2 != 0 {
		goto cP
	}
	b2 = h2
cQ:
	ex = b2 + o<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	if p&63488 != 55296 {
		R = p
		goto e
	}
	if p&1024 == 0 {
		goto cR
	}
	if o <= 0 {
		R = p
		goto e
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ex-2))))
	if eA&64512 != 55296 {
		R = p
		goto e
	}
	R = p + eA<<10 - 56613888
e:
	eB = R
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = eB
	al = b + 88
	h3 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	eD = base.I32_extend16_s(eC)
	if eD < 0 {
		goto cT
	}
	am = eD >> 5
cU:
	if o < am {
		goto cV
	}
	eE = am
cW:
	eF = 0
	if eF <= o {
		goto cX
	}
	eG = eF
cY:
	h4 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if eC&2 != 0 {
		goto cZ
	}
	a8 = h4
c0:
	F = eG
	eH = 2
c1:
	if F < am {
		goto c2
	}
	if 0 <= am {
		q = F
		goto I
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(a8+F<<1))))
	if eI == 0 {
		q = F
		goto I
	}
	eJ = eI
c3:
	aE = F + 1
	if eJ&64512 != 55296 {
		a9 = aE
		goto J
	}
	if aE == am {
		a9 = aE
		goto J
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+aE<<1))))
	if h6&64512 == 56320 {
		goto c4
	}
	eK = aE
c5:
	a9 = eK
J:
	eL = 1
	eM = eH - eL
	if eL < eM {
		F = a9
		eH = eM
		goto c1
	}
	q = a9
I:
	h7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(al)+4)))
	if b3 < 0 {
		goto c6
	}
	b4 = b3 >> 5
c7:
	if uint32(b4) <= uint32(q) {
		S = 65535
		goto f
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if b3&2 != 0 {
		goto c8
	}
	b5 = h8
c9:
	eN = b5 + q<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(eN))))
	if r&63488 != 55296 {
		S = r
		goto f
	}
	if r&1024 == 0 {
		goto da
	}
	if q <= 0 {
		S = r
		goto f
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(eN-2))))
	if eQ&64512 != 55296 {
		S = r
		goto f
	}
	S = r + eQ<<10 - 56613888
f:
	eR = S
db:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = eR
	an = b + 88
	h9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	eT = base.I32_extend16_s(eS)
	if eT < 0 {
		goto dc
	}
	ao = eT >> 5
dd:
	if q < ao {
		goto de
	}
	eU = ao
df:
	eV = 0
	if eV <= q {
		goto dg
	}
	eW = eV
dh:
	ia = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if eS&2 != 0 {
		goto di
	}
	ba = ia
dj:
	G = eW
	eX = 2
dk:
	if G < ao {
		goto dl
	}
	if 0 <= ao {
		s = G
		goto K
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(ba+G<<1))))
	if eY == 0 {
		s = G
		goto K
	}
	eZ = eY
dm:
	aF = G + 1
	if eZ&64512 != 55296 {
		bb = aF
		goto L
	}
	if aF == ao {
		bb = aF
		goto L
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ba+aF<<1))))
	if ic&64512 == 56320 {
		goto dn
	}
	e0 = aF
do:
	bb = e0
L:
	e1 = 1
	e2 = eX - e1
	if e1 < e2 {
		G = bb
		eX = e2
		goto dk
	}
	s = bb
K:
	id = *(*int32)(unsafe.Add(a, uint32(an)+8))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	if b6 < 0 {
		goto dp
	}
	b7 = b6 >> 5
dq:
	if uint32(b7) <= uint32(s) {
		T = 65535
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if b6&2 != 0 {
		goto dr
	}
	b8 = ie
ds:
	e3 = b8 + s<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if t&63488 != 55296 {
		T = t
		goto g
	}
	if t&1024 == 0 {
		goto dt
	}
	if s <= 0 {
		T = t
		goto g
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e3-2))))
	if e6&64512 != 55296 {
		T = t
		goto g
	}
	T = t + e6<<10 - 56613888
g:
	e7 = T
du:
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = e7
	ap = b + 88
	ig = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+4)))
	e9 = base.I32_extend16_s(e8)
	if e9 < 0 {
		goto dv
	}
	aq = e9 >> 5
dw:
	if s < aq {
		goto dx
	}
	fa = aq
dy:
	fb = 0
	if fb <= s {
		goto dz
	}
	fc = fb
dA:
	ih = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if e8&2 != 0 {
		goto dB
	}
	bc = ih
dC:
	H = fc
	fd = 2
dD:
	if H < aq {
		goto dE
	}
	if 0 <= aq {
		u = H
		goto M
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(bc+H<<1))))
	if fe == 0 {
		u = H
		goto M
	}
	ff = fe
dF:
	aG = H + 1
	if ff&64512 != 55296 {
		bd = aG
		goto N
	}
	if aG == aq {
		bd = aG
		goto N
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(bc+aG<<1))))
	if ij&64512 == 56320 {
		goto dG
	}
	fg = aG
dH:
	bd = fg
N:
	fh = 1
	fi = fd - fh
	if fh < fi {
		H = bd
		fd = fi
		goto dD
	}
	u = bd
M:
	ik = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(ap)+4)))
	if b9 < 0 {
		goto dI
	}
	ca = b9 >> 5
dJ:
	if uint32(ca) <= uint32(u) {
		U = 65535
		goto h
	}
	il = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if b9&2 != 0 {
		goto dK
	}
	cb = il
dL:
	fj = cb + u<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(fj))))
	if v&63488 != 55296 {
		U = v
		goto h
	}
	if v&1024 == 0 {
		goto dM
	}
	if u <= 0 {
		U = v
		goto h
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(fj-2))))
	if fm&64512 != 55296 {
		U = v
		goto h
	}
	U = v + fm<<10 - 56613888
h:
	fn = U
dN:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = fn
	ar = b + 88
	im = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+4)))
	fp = base.I32_extend16_s(fo)
	if fp < 0 {
		goto dO
	}
	as = fp >> 5
dP:
	if u < as {
		goto dQ
	}
	fq = as
dR:
	fr = 0
	if fr <= u {
		goto dS
	}
	fs = fr
dT:
	in = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if fo&2 != 0 {
		goto dU
	}
	be = in
dV:
	I = fs
	ft = 2
dW:
	if I < as {
		goto dX
	}
	if 0 <= as {
		w = I
		goto O
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(be+I<<1))))
	if fu == 0 {
		w = I
		goto O
	}
	fv = fu
dY:
	aH = I + 1
	if fv&64512 != 55296 {
		bf = aH
		goto P
	}
	if aH == as {
		bf = aH
		goto P
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(be+aH<<1))))
	if ip&64512 == 56320 {
		goto dZ
	}
	fw = aH
d0:
	bf = fw
P:
	fx = 1
	fy = ft - fx
	if fx < fy {
		I = bf
		ft = fy
		goto dW
	}
	w = bf
O:
	iq = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(ar)+4)))
	if cc < 0 {
		goto d1
	}
	cd = cc >> 5
d2:
	if uint32(cd) <= uint32(w) {
		V = 65535
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if cc&2 != 0 {
		goto d3
	}
	ce = ir
d4:
	fz = ce + w<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	if x&63488 != 55296 {
		V = x
		goto i
	}
	if x&1024 == 0 {
		goto d5
	}
	if w <= 0 {
		V = x
		goto i
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(fz-2))))
	if fC&64512 != 55296 {
		V = x
		goto i
	}
	V = x + fC<<10 - 56613888
i:
	fD = V
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = fD
	at = b + 88
	is = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(at)+4)))
	fF = base.I32_extend16_s(fE)
	if fF < 0 {
		goto d7
	}
	au = fF >> 5
d8:
	if w < au {
		goto d9
	}
	fG = au
ea:
	fH = 0
	if fH <= w {
		goto eb
	}
	fI = fH
ec:
	it = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if fE&2 != 0 {
		goto ed
	}
	bg = it
ee:
	J = fI
	fJ = 2
ef:
	if J < au {
		goto eg
	}
	if 0 <= au {
		y = J
		goto Q
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(bg+J<<1))))
	if fK == 0 {
		y = J
		goto Q
	}
	fL = fK
eh:
	aI = J + 1
	if fL&64512 != 55296 {
		bh = aI
		goto R
	}
	if aI == au {
		bh = aI
		goto R
	}
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(bg+aI<<1))))
	if iv&64512 == 56320 {
		goto ei
	}
	fM = aI
ej:
	bh = fM
R:
	fN = 1
	fO = fJ - fN
	if fN < fO {
		J = bh
		fJ = fO
		goto ef
	}
	y = bh
Q:
	iw = *(*int32)(unsafe.Add(a, uint32(at)+8))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(at)+4)))
	if cf < 0 {
		goto ek
	}
	cg = cf >> 5
el:
	if uint32(cg) <= uint32(y) {
		W = 65535
		goto j
	}
	ix = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if cf&2 != 0 {
		goto em
	}
	ch = ix
en:
	fP = ch + y<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if z&63488 != 55296 {
		W = z
		goto j
	}
	if z&1024 == 0 {
		goto eo
	}
	if y <= 0 {
		W = z
		goto j
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(fP-2))))
	if fS&64512 != 55296 {
		W = z
		goto j
	}
	W = z + fS<<10 - 56613888
j:
	fT = W
ep:
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = fT
	ci = b + 88
	iy = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(ci)+4)))
	fV = base.I32_extend16_s(fU)
	if fV < 0 {
		goto eq
	}
	av = fV >> 5
er:
	if y < av {
		goto es
	}
	fW = av
et:
	fX = 0
	if fX <= y {
		goto eu
	}
	fY = fX
ev:
	iz = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if fU&2 != 0 {
		goto ew
	}
	bi = iz
ex:
	aw = fY
	fZ = 2
ey:
	if aw < av {
		goto ez
	}
	if 0 <= av {
		goto S
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(bi+aw<<1))))
	if f0 == 0 {
		goto S
	}
	f1 = f0
eA:
	aJ = aw + 1
	if f1&64512 != 55296 {
		cj = aJ
		goto T
	}
	if aJ == av {
		cj = aJ
		goto T
	}
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(bi+aJ<<1))))
	if iB&64512 == 56320 {
		goto eB
	}
	f2 = aJ
eC:
	cj = f2
T:
	f3 = 1
	f4 = fZ - f3
	if f3 < f4 {
		aw = cj
		fZ = f4
		goto ey
	}
S:
	iC = Fn26647(m, b+88)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto br
bB:
	bO = hD
	goto bC
bD:
	bP = b + 94
	goto bE
bF:
	if 1 == bO {
		az = N
		goto n
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bP+2))))
	if dA&64512 != 56320 {
		az = N
		goto n
	}
	dB = N<<10 + dA - 56613888
	goto bG
bH:
	ae = hF
	goto bI
bJ:
	dE = bQ
	goto bK
bL:
	a0 = b + 94
	goto bM
bO:
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(a0+B<<1))))
	dH = hH
	goto bP
bQ:
	dI = B + 2
	goto bR
bS:
	bS = hJ
	goto bT
bU:
	bT = b + 94
	goto bV
bW:
	dM = h + 1
	if dM == bS {
		O = i
		goto b
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bT+dM<<1))))
	if dN&64512 != 56320 {
		O = i
		goto b
	}
	dP = i<<10 + dN - 56613888
	goto bX
bY:
	ag = hL
	goto bZ
b0:
	dS = h
	goto b1
b2:
	dU = dS
	goto b3
b4:
	a2 = b + 94
	goto b5
b7:
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(a2+C<<1))))
	dX = hN
	goto b8
b9:
	dY = C + 2
	goto ca
cb:
	bV = hP
	goto cc
cd:
	bW = b + 94
	goto ce
cf:
	d2 = j + 1
	if d2 == bV {
		P = k
		goto c
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bW+d2<<1))))
	if d3&64512 != 56320 {
		P = k
		goto c
	}
	d5 = k<<10 + d3 - 56613888
	goto cg
ch:
	ai = hR
	goto ci
cj:
	d8 = j
	goto ck
cl:
	ea = d8
	goto cm
cn:
	a4 = b + 94
	goto co
cq:
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(a4+D<<1))))
	ed = hT
	goto cr
cs:
	ee = D + 2
	goto ct
cu:
	bY = hV
	goto cv
cw:
	bZ = b + 94
	goto cx
cy:
	ei = l + 1
	if ei == bY {
		Q = n
		goto d
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+ei<<1))))
	if ej&64512 != 56320 {
		Q = n
		goto d
	}
	el = n<<10 + ej - 56613888
	goto cz
cA:
	ak = hX
	goto cB
cC:
	eo = l
	goto cD
cE:
	eq = eo
	goto cF
cG:
	a6 = b + 94
	goto cH
cJ:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(a6+E<<1))))
	et = hZ
	goto cK
cL:
	eu = E + 2
	goto cM
cN:
	b1 = h1
	goto cO
cP:
	b2 = b + 94
	goto cQ
cR:
	ey = o + 1
	if ey == b1 {
		R = p
		goto e
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(b2+ey<<1))))
	if ez&64512 != 56320 {
		R = p
		goto e
	}
	eB = p<<10 + ez - 56613888
	goto cS
cT:
	am = h3
	goto cU
cV:
	eE = o
	goto cW
cX:
	eG = eE
	goto cY
cZ:
	a8 = b + 94
	goto c0
c2:
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+F<<1))))
	eJ = h5
	goto c3
c4:
	eK = F + 2
	goto c5
c6:
	b4 = h7
	goto c7
c8:
	b5 = b + 94
	goto c9
da:
	eO = q + 1
	if eO == b4 {
		S = r
		goto f
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(b5+eO<<1))))
	if eP&64512 != 56320 {
		S = r
		goto f
	}
	eR = r<<10 + eP - 56613888
	goto db
dc:
	ao = h9
	goto dd
de:
	eU = q
	goto df
dg:
	eW = eU
	goto dh
di:
	ba = b + 94
	goto dj
dl:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(ba+G<<1))))
	eZ = ib
	goto dm
dn:
	e0 = G + 2
	goto do
dp:
	b7 = id
	goto dq
dr:
	b8 = b + 94
	goto ds
dt:
	e4 = s + 1
	if e4 == b7 {
		T = t
		goto g
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+e4<<1))))
	if e5&64512 != 56320 {
		T = t
		goto g
	}
	e7 = t<<10 + e5 - 56613888
	goto du
dv:
	aq = ig
	goto dw
dx:
	fa = s
	goto dy
dz:
	fc = fa
	goto dA
dB:
	bc = b + 94
	goto dC
dE:
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(bc+H<<1))))
	ff = ii
	goto dF
dG:
	fg = H + 2
	goto dH
dI:
	ca = ik
	goto dJ
dK:
	cb = b + 94
	goto dL
dM:
	fk = u + 1
	if fk == ca {
		U = v
		goto h
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(cb+fk<<1))))
	if fl&64512 != 56320 {
		U = v
		goto h
	}
	fn = v<<10 + fl - 56613888
	goto dN
dO:
	as = im
	goto dP
dQ:
	fq = u
	goto dR
dS:
	fs = fq
	goto dT
dU:
	be = b + 94
	goto dV
dX:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(be+I<<1))))
	fv = io
	goto dY
dZ:
	fw = I + 2
	goto d0
d1:
	cd = iq
	goto d2
d3:
	ce = b + 94
	goto d4
d5:
	fA = w + 1
	if fA == cd {
		V = x
		goto i
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(ce+fA<<1))))
	if fB&64512 != 56320 {
		V = x
		goto i
	}
	fD = x<<10 + fB - 56613888
	goto d6
d7:
	au = is
	goto d8
d9:
	fG = w
	goto ea
eb:
	fI = fG
	goto ec
ed:
	bg = b + 94
	goto ee
eg:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(bg+J<<1))))
	fL = iu
	goto eh
ei:
	fM = J + 2
	goto ej
ek:
	cg = iw
	goto el
em:
	ch = b + 94
	goto en
eo:
	fQ = y + 1
	if fQ == cg {
		W = z
		goto j
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(ch+fQ<<1))))
	if fR&64512 != 56320 {
		W = z
		goto j
	}
	fT = z<<10 + fR - 56613888
	goto ep
eq:
	av = iy
	goto er
es:
	fW = y
	goto et
eu:
	fY = fW
	goto ev
ew:
	bi = b + 94
	goto ex
ez:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(bi+aw<<1))))
	f1 = iA
	goto eA
eB:
	f2 = aw + 2
	goto eC
ao:
	return ax
}
func Fn25805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, c, bo, ac, n, p, b, bp, bq, y, br, bs, bt, bu, bv, z int32
	var ad, bw, bx, by, A, bz, ae, af, bA, ag, bB, d, ah, bC, h, bD int32
	var bE, bF, bG, bH, q, bI, ai, bJ, aj, ak, B, al, am, bK, C, an int32
	var ao, bL, ap, bM, aq, bN, r, bO, ar, bP, D, bQ, as, bR, bS, E int32
	var at, bT, bU, bV, bW, bX, F, bY, bZ, b0, b1, b2, G, au, b3, b4 int32
	var b5, H, b6, av, aw, b7, ax, b8, e, ay, b9, i, ca, cb, cc, cd int32
	var ce, s, cf, az, cg, aA, aB, I, aC, aD, ch, J, aE, aF, ci, aG int32
	var cj, aH, ck, t, cl, aI, cm, K, cn, aJ, co, cp, L, aK, cq, cr int32
	var cs, ct, cu, N, cv, cw, cx, cy, cz, O, aL, cA, cB, cC, P, cD int32
	var aM, aN, cE, aO, cF, f, aP, cG, j, cH, cI, cJ, cK, cL, u, cM int32
	var aQ, cN, aR, aS, Q, aT, aU, cO, R, aV, aW, cP, aX, cQ, aY, cR int32
	var v, cS, aZ, cT, S, cU, a0, cV, cW, T, a1, cX, cY, cZ, c0, c1 int32
	var U, c2, c3, c4, c5, c6, V, a2, c7, c8, c9, W, da, a3, a4, db int32
	var a5, dc, g, a6, dd, k, de, df, dg, dh, di, w, dj, a7, dk, a8 int32
	var a9, X, ba, bb, dl, Y, bc, bd, dm, be, dn, bf, do, x, bg, dp int32
	var bh, dq, Z, dr, bi, ds, dt, aa, bj, du, dv, dw, dx int32
	var o, dy, l, dz, dA, bk, dB, dC, dD, dE, bl, dF, dG, dH, dI, bm int64
	var dJ, dK, dL, dM, bn, dN, dO int64
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	c = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(bo)+23)))
	o = base.I64_extend_i32_s(l1)
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	l = o - dy
	n = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	p = base.B2i32(0 <= l) & base.B2i32(l < base.I64_extend_i32_s(n))
	b = l0 + 112
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bp&4 != 0 {
		goto v
	}
	if ac == 2 {
		goto w
	}
	if p == 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	U = base.I32_wrap_i64(l)
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1+U<<1))))
	if 56319 < uint32(c2) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = U
	V = U
	a2 = n
x:
	if V <= a2 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+40))
	dM = m.T0[c8].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bn = dM
z:
	if bn == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if W <= 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(da+W<<1-2))))
	if 55295 < uint32(a3) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = W - 1
	a5 = a3
B:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = a5
	a6 = dc
C:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	k = *(*int32)(unsafe.Add(a, uint32(dd)+24))
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(g) <= 65535 {
		goto D
	}
	if uint32(g) <= 1114111 {
		goto E
	}
	do = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = do - 1
b:
	bg = 1
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(de+x<<(uint(bg)%32)))))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+a6+dp<<(uint(bg)%32))+26)))
	if bh == 0 {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if Z <= 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(dr+Z<<1-2))))
	if 55295 < uint32(bi) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = Z - 1
	aa = bi
F:
	if aa != -1 {
		g = aa
		a6 = bh * dq
		goto C
	}
h:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bj <= du {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+40))
	dO = m.T0[dw].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	return base.I32_wrap_i64(dO)
v:
	if ac == 2 {
		goto H
	}
	if p == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	F = base.I32_wrap_i64(l)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX+F<<1))))
	if 56319 < uint32(bY) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = F
	G = F
	au = n
I:
	if G <= au {
		goto J
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+40))
	dE = m.T0[b4].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bl = dE
K:
	if bl == 0 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if H <= 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b6+H<<1-2))))
	if 55295 < uint32(av) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = H - 1
	ax = av
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ax
	ay = b8
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	i = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(e) <= 65535 {
		goto O
	}
	if uint32(e) <= 1114111 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ck - 1
c:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ca+t<<1))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(cl+(c+ay))+23)))
	if aI == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if K <= 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(cn+K<<1-2))))
	if 55295 < uint32(aJ) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = K - 1
	L = aJ
Q:
	if L != -1 {
		e = L
		ay = aI * cm
		goto N
	}
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aK <= cq {
		goto R
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	dG = m.T0[cs].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	return base.I32_wrap_i64(dG)
H:
	if p == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	y = base.I32_wrap_i64(l)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+y<<1))))
	if 56319 < uint32(br) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = y
	z = y
	ad = n
S:
	if z <= ad {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	dA = m.T0[bx].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bk = dA
U:
	if bk == 0 {
		goto V
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if A <= 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(bz+A<<1-2))))
	if 55295 < uint32(ae) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = A - 1
	ag = ae
W:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ag
	ah = bB
X:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	h = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(d) <= 65535 {
		goto Y
	}
	if uint32(d) <= 1114111 {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = bN - 1
d:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r+bD))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bO+(c+ah))+23)))
	if ar == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if D <= 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+D<<1-2))))
	if 55295 < uint32(as) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = D - 1
	E = as
aa:
	if E != -1 {
		d = E
		ah = ar * bP
		goto X
	}
p:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if at <= bT {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	dC = m.T0[bV].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	return base.I32_wrap_i64(dC)
n:
	Fn26919(m, b, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bt == 0 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	z = bv
	ad = bu
	goto S
a:
	return 0
ac:
	return -1
T:
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bk = dz + base.I64_extend_i32_s(z)
	goto U
V:
	return -1
o:
	af = Fn26916(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if af == -1 {
		goto p
	}
	ag = af
	goto W
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE+int32(uint32(d)>>5)&134217726))))
	r = bF + d&63
	goto d
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bG <= d {
		goto ad
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	if bI != 0 {
		goto ae
	}
	ai = 2040
af:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(q+d>>14<<1+ai))))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(q+int32(uint32(d)>>8)&62+bJ<<1))))
	ak = aj & 65535
	B = int32(uint32(d) >> 4)
	al = B & 31
	if 0 <= aj {
		goto ag
	}
	C = 1
	an = 2
	ao = q + ak&32767<<(uint(C)%32) + B&24<<(uint(C)%32) + int32(uint32(al)>>(uint(an)%32))&6
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	ap = B & 7 << (uint(C) % 32)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ao+ap)+2)))
	aq = bL<<(uint(ap+an)%32)&196608 | bM
ah:
	r = aq + d&15
	goto d
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = bH - 2
	goto d
ae:
	ai = 128
	goto af
ag:
	am = 1
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(q+al<<(uint(am)%32)+ak<<(uint(am)%32)))))
	aq = bK
	goto ah
q:
	bR = Fn26916(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	E = bR
	goto aa
ab:
	dB = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	return base.I32_wrap_i64(dB + base.I64_extend_i32_u(at))
j:
	Fn26919(m, b, o)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if b0 != 0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		b2 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		G = b2
		au = b1
		goto I
	}
	return -1
J:
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bl = dD + base.I64_extend_i32_s(G)
	goto K
L:
	return -1
k:
	aw = Fn26916(m, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aw == -1 {
		goto l
	}
	ax = aw
	goto M
O:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb+int32(uint32(e)>>5)&134217726))))
	t = cc + e&63
	goto c
P:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cd <= e {
		goto ai
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+22)))
	if cf != 0 {
		goto aj
	}
	az = 2040
ak:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(s+e>>14<<1+az))))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(s+int32(uint32(e)>>8)&62+cg<<1))))
	aB = aA & 65535
	I = int32(uint32(e) >> 4)
	aC = I & 31
	if 0 <= aA {
		goto al
	}
	J = 1
	aE = 2
	aF = s + aB&32767<<(uint(J)%32) + I&24<<(uint(J)%32) + int32(uint32(aC)>>(uint(aE)%32))&6
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	aG = I & 7 << (uint(J) % 32)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aG)+2)))
	aH = ci<<(uint(aG+aE)%32)&196608 | cj
am:
	t = aH + e&15
	goto c
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ce - 2
	goto c
aj:
	az = 128
	goto ak
al:
	aD = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(s+aC<<(uint(aD)%32)+aB<<(uint(aD)%32)))))
	aH = ch
	goto am
m:
	co = Fn26916(m, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	L = co
	goto Q
R:
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	return base.I32_wrap_i64(dF + base.I64_extend_i32_u(aK))
w:
	if p == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	N = base.I32_wrap_i64(l)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu+N<<1))))
	if 56319 < uint32(cv) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = N
	O = N
	aL = n
an:
	if O <= aL {
		goto ao
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+40))
	dI = m.T0[cB].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bm = dI
ap:
	if bm == 0 {
		goto aq
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if P <= 0 {
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(cD+P<<1-2))))
	if 55295 < uint32(aM) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = P - 1
	aO = aM
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aO
	aP = cF
as:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	j = *(*int32)(unsafe.Add(a, uint32(cG)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(f) <= 65535 {
		goto at
	}
	if uint32(f) <= 1114111 {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = cR - 1
e:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(v+cH))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+aP+cS<<1)+26)))
	if aZ == 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if S <= 0 {
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(cU+S<<1-2))))
	if 55295 < uint32(a0) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = S - 1
	T = a0
av:
	if T != -1 {
		f = T
		aP = aZ * cT
		goto as
	}
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if a1 <= cX {
		goto aw
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+40))
	dK = m.T0[cZ].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	return base.I32_wrap_i64(dK)
r:
	Fn26919(m, b, o)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if cx != 0 {
		cy = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		cz = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		O = cz
		aL = cy
		goto an
	}
	return -1
ao:
	dH = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bm = dH + base.I64_extend_i32_s(O)
	goto ap
aq:
	return -1
s:
	aN = Fn26916(m, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aN == -1 {
		goto t
	}
	aO = aN
	goto ar
at:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI+int32(uint32(f)>>5)&134217726))))
	v = cJ + f&63
	goto e
au:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cK <= f {
		goto ax
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if cM != 0 {
		goto ay
	}
	aQ = 2040
az:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(u+f>>14<<1+aQ))))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(u+int32(uint32(f)>>8)&62+cN<<1))))
	aS = aR & 65535
	Q = int32(uint32(f) >> 4)
	aT = Q & 31
	if 0 <= aR {
		goto aA
	}
	R = 1
	aV = 2
	aW = u + aS&32767<<(uint(R)%32) + Q&24<<(uint(R)%32) + int32(uint32(aT)>>(uint(aV)%32))&6
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	aX = Q & 7 << (uint(R) % 32)
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aW+aX)+2)))
	aY = cP<<(uint(aX+aV)%32)&196608 | cQ
aB:
	v = aY + f&15
	goto e
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = cL - 2
	goto e
ay:
	aQ = 128
	goto az
aA:
	aU = 1
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(u+aT<<(uint(aU)%32)+aS<<(uint(aU)%32)))))
	aY = cO
	goto aB
u:
	cV = Fn26916(m, b)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	T = cV
	goto av
aw:
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	return base.I32_wrap_i64(dJ + base.I64_extend_i32_u(a1))
f:
	Fn26919(m, b, o)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if c4 != 0 {
		c5 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		c6 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		V = c6
		a2 = c5
		goto x
	}
	return -1
y:
	dL = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bn = dL + base.I64_extend_i32_s(V)
	goto z
A:
	return -1
g:
	a4 = Fn26916(m, b)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if a4 == -1 {
		goto h
	}
	a5 = a4
	goto B
D:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(df+int32(uint32(g)>>5)&134217726))))
	x = dg + g&63
	goto b
E:
	dh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if dh <= g {
		goto aC
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if dj != 0 {
		goto aD
	}
	a7 = 2040
aE:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(w+g>>14<<1+a7))))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(w+int32(uint32(g)>>8)&62+dk<<1))))
	a9 = a8 & 65535
	X = int32(uint32(g) >> 4)
	ba = X & 31
	if 0 <= a8 {
		goto aF
	}
	Y = 1
	bc = 2
	bd = w + a9&32767<<(uint(Y)%32) + X&24<<(uint(Y)%32) + int32(uint32(ba)>>(uint(bc)%32))&6
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	be = X & 7 << (uint(Y) % 32)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bd+be)+2)))
	bf = dm<<(uint(be+bc)%32)&196608 | dn
aG:
	x = bf + g&15
	goto b
aC:
	di = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = di - 2
	goto b
aD:
	a7 = 128
	goto aE
aF:
	bb = 1
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(w+ba<<(uint(bb)%32)+a9<<(uint(bb)%32)))))
	bf = dl
	goto aG
i:
	ds = Fn26916(m, b)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aa = ds
	goto F
G:
	dN = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	return base.I32_wrap_i64(dN + base.I64_extend_i32_u(bj))
}
func Fn26014(m *base.Module, l0 int32) {
	a := m.M
	var j, bM, bN, bO, bP, d, r, b, ai, aj, ak, K, z, al, am, an int32
	var L, N, O, ao, ap, aq, ar, as, P, at, au, av, aw, ax, A, bQ int32
	var Q, ay, bR, e, bS, bT, az, s, R, c, aA, aB, aC, aD, B, S int32
	var C, T, f, aE, bU, aF, U, t, aG, V, aH, W, aI, aJ, aK, u int32
	var D, E, F, X, aL, aM, Y, aN, aO, aP, aQ, v, aR, bV, bW, g int32
	var aS, aT, aU, Z, aV, h, w, aW, aX, bX, bY, aa, k, bZ, b0, aY int32
	var l, ab, n, o, ac, aZ, b1, b2, a0, a1, a2, a3, a4, a5, b3, b4 int32
	var ad, p, q, ae, a6, b5, b6, a7, a8, a9, G, i, ba, bb, bc, b7 int32
	var bd, b8, be, bf, bg, bh, b9, bi, ca, af, ag, bj, bk, H, bl, cb int32
	var cc, bm, bn, bo, cd, bp, bq, br, ce, I, bs, x, bt, bu, cf, bv int32
	var bw, bx, by, bz, cg, ch, bA, ci, bB, ah, J, bC, bD, bE, cj, y int32
	var bF, bG, ck, bH, bI, bJ, bK, cl, bL int32
	var cm, cn, co, cp int64
	j = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if bM < j {
		goto m
	}
n:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bN != 2 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if b <= 0 {
		Q = j
		goto a
	}
	ai = b & 3
	if uint32(b) < 4 {
		goto p
	}
	aj = j
	ak = 254
	K = j
q:
	z = K + d
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	N = aj + base.B2i32(al != ak&255) + base.B2i32(am != al) + base.B2i32(an != am) + base.B2i32(L != an)
	O = K + 4
	if b&2147483644 != O {
		aj = N
		ak = L
		K = O
		goto q
	}
	if ai == 0 {
		A = N
		goto r
	}
	ao = N
	ap = L
	aq = O
s:
	ar = ao
	as = ap
	P = aq + d
	at = ai
t:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	av = ar + base.B2i32(as&255 != au)
	aw = 1
	ax = at - aw
	if ax != 0 {
		ar = av
		as = au
		P = P + aw
		at = ax
		goto t
	}
	A = av
r:
	if A != 1 {
		Q = A
		goto a
	}
	if b != r {
		Q = A
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l0 + 228
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = bQ << 31
b:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if 0 < bp {
		goto u
	}
v:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if ci <= 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bB <= 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = ah
w:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bC&65532 == 8204 {
		goto g
	}
	switch bC&65535 - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		goto g
	default:
	}
x:
	bL = J + 2
	if uint32(bL) < uint32(ah+bB<<1) {
		J = bL
		goto w
	}
c:
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l0 + 228
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = bP << 31
	goto b
a:
	ay = l0 + 60
	bR = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	e = Q + base.B2i32(b < r)
	bS = Fn25998(m, ay, l0+36, bR, e*12)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto y
	}
	if bS == 0 {
		goto c
	}
	az = 126
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(az) <= uint32(s) {
		goto z
	}
	R = s
A:
	c = *(*int32)(unsafe.Add(a, uint32(ay)))
	if b < 2 {
		goto B
	}
	aB = 0
	aC = s
	aD = 1
	B = aB
	S = s
	C = aB
	T = R
C:
	f = aD
D:
	aE = f + d
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bU != aC&255 {
		goto E
	}
	aF = f + 1
	if aF < b {
		f = aF
		goto D
	}
	u = C
	D = B
	E = S
	F = T
h:
	X = c + D*12
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = u
	aL = u + 1
	if aL < b {
		goto F
	}
	aM = aL
G:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aM - u
	Y = D + 1
	if b < r {
		goto H
	}
	v = F
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	aR = 255
	if uint32(E&aR) <= uint32((v|1)&aR) {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = e - base.B2i32(bV < bW)
	aS = E - 1
	aT = 255
	if uint32(aS&aT) <= uint32(v&aT) {
		goto i
	}
	if g <= 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = aS
J:
	aV = Z & 255
	h = 0
j:
	w = h + 1
	aW = h * 12
	aX = c + aW
	bX = *(*int32)(unsafe.Add(a, uint32(aX)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aU+bX))))
	if uint32(aV) <= uint32(bY) {
		goto K
	}
	if w < g {
		h = w
		goto j
	}
k:
	a4 = Z - 1
	a5 = 255
	if uint32(v&a5) < uint32(a4&a5) {
		Z = a4
		goto J
	}
i:
	if v&1 == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = g - base.B2i32(b3 == b4)
	if ad <= 0 {
		goto d
	}
	p = c + ad*12
	q = c
	ae = 1
	a6 = ad
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b6
	co = *(*int64)(unsafe.Add(a, uint32(q)))
	cp = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cp
	*(*int64)(unsafe.Add(a, uint32(p))) = co
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b5
	a7 = 12
	a8 = 1
	a9 = a6 - a8
	if ae < a9 {
		p = p - a7
		q = q + a7
		ae = ae + a8
		a6 = a9
		goto L
	}
d:
	if e == 0 {
		goto l
	}
	G = 0
	if e != 1 {
		goto M
	}
	bj = G
	bk = G
N:
	H = c + bk*12
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d+bl))))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cc + bj
	*(*int32)(unsafe.Add(a, uint32(H))) = bl | cb<<31
l:
	if uint32(e) <= uint32(Y) {
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	if bm&1 != 0 {
		goto O
	}
	bn = Y
P:
	bo = c + bn*12
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd | bm<<31
	goto b
p:
	ao = j
	ap = 254
	aq = j
	goto s
y:
	return
z:
	R = az
	goto A
B:
	aA = 0
	u = aA
	D = aA
	E = s
	F = R
	goto h
Q:
	u = f
	D = aJ
	E = V
	F = W
	goto h
E:
	U = c + B*12
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = f - C
	*(*int32)(unsafe.Add(a, uint32(U))) = C
	t = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aG = S & 255
	if uint32(aG) < uint32(t) {
		goto R
	}
	V = aG
S:
	aH = T & 255
	if uint32(t) < uint32(aH) {
		goto T
	}
	W = aH
U:
	aI = 1
	aJ = B + aI
	aK = f + aI
	if aK < b {
		aC = t
		aD = aK
		B = aJ
		S = V
		C = f
		T = W
		goto C
	}
	goto Q
R:
	V = t
	goto S
T:
	W = t
	goto U
F:
	aM = b
	goto G
H:
	aN = c + Y*12
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = r - b
	*(*int32)(unsafe.Add(a, uint32(aN))) = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	aP = F & 255
	if uint32(aO) < uint32(aP) {
		goto V
	}
	aQ = aP
W:
	v = aQ
	goto I
V:
	aQ = aO
	goto W
e:
	if h < l {
		goto X
	}
Y:
	if g == ab {
		goto k
	}
	a3 = l + 2
	if a3 < g {
		h = a3
		goto j
	}
	goto k
Z:
	aa = aW + (c + 12)
	k = h
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+bZ))))
	if uint32(aV) <= uint32(b0) {
		goto ab
	}
	l = k
	ab = k + 1
	goto e
K:
	if g <= w {
		l = h
		ab = w
		goto e
	}
	goto Z
ac:
	l = aY
	ab = k + 2
	goto e
ab:
	aY = k + 1
	if k+2 < g {
		aa = aa + 12
		k = aY
		goto aa
	}
	goto ac
X:
	n = aX
	o = c + l*12
	ac = w
	aZ = l
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b2
	cm = *(*int64)(unsafe.Add(a, uint32(n)))
	cn = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cn
	*(*int64)(unsafe.Add(a, uint32(o))) = cm
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b1
	a0 = 12
	a1 = 1
	a2 = aZ - a1
	if ac < a2 {
		n = n + a0
		o = o - a0
		ac = ac + a1
		aZ = a2
		goto ad
	}
	goto Y
M:
	i = c
	ba = G
	bb = G
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bc))))
	bd = i + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = b8 + ba
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = 31
	*(*int32)(unsafe.Add(a, uint32(i))) = bc | b7<<(uint(bf)%32)
	bg = i + 12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bh))))
	bi = i + 16
	ca = *(*int32)(unsafe.Add(a, uint32(bi)))
	af = ca + be
	*(*int32)(unsafe.Add(a, uint32(bi))) = af
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh | b9<<(uint(bf)%32)
	ag = bb + 2
	if e&-2 != ag {
		i = i + 24
		ba = af
		bb = ag
		goto ae
	}
	if e&1 == 0 {
		goto l
	}
	bj = af
	bk = ag
	goto N
O:
	bn = 0
	goto P
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if bq <= 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	I = br
af:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	x = ce
	bt = bq
	bu = 0
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	bv = cf & 2147483647
	bw = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if base.B2i32(bv <= bs)&base.B2i32(bs < bw-bu+bv) == 0 {
		goto ah
	}
	by = 8
	bz = x + by
	cg = *(*int32)(unsafe.Add(a, uint32(bz)))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cg | ch
	bA = I + by
	if uint32(bA) < uint32(br+bp<<3) {
		I = bA
		goto af
	}
	goto v
ah:
	bx = bt - 1
	if bx != 0 {
		x = x + 12
		bt = bx
		bu = bw
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if bD <= 0 {
		goto f
	}
	bE = (J - ah) >> 1
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	y = cj
	bF = bD
	bG = 0
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	bH = ck & 2147483647
	bI = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if base.B2i32(bH <= bE)&base.B2i32(bE < bI-bG+bH) != 0 {
		bK = y + 8
		cl = *(*int32)(unsafe.Add(a, uint32(bK)))
		*(*int32)(unsafe.Add(a, uint32(bK))) = cl - 1
		goto x
	}
	bJ = bF - 1
	if bJ != 0 {
		y = y + 12
		bF = bJ
		bG = bI
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn26284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, be, k, ao, o, ap, p, A, B, aq, h, C, ar, as, D, bf int32
	var bg, bh, bi, at, E, au, q, r, bj, bk, bl, bm, bn, bo, bp, bq int32
	var F, s, av, aw, ax, ay, az, br, t, aA, G, aB, aC, c, H, u int32
	var i, f, aD, bs, bt, bu, bv, aE, aF, I, aG, v, w, x, aH, aI int32
	var bw, bx, by, bz, bA, bB, bC, bD, aJ, J, j, K, y, bE, bF, bG int32
	var aK, bH, L, aL, bI, z, aM, bJ, bK, bL, bM, bN, N, aN, O, P int32
	var Q, R, aO, bO, bP, bQ, bR, aP, S, T, U, V, aQ, bS, bT, bU int32
	var bV, aR, W, X, Y, Z, aS, aT, bW, bX, bY, aU, aa, ab, ac, ad int32
	var aV, aW, bZ, b0, b1, aX, ae, d, aY, aZ, a0, a1, a2, b2, l, e int32
	var af, a3, b3, a4, a5, ag, b4, b5, b6, a6, ah, ai, a7, aj, ak, a8 int32
	var g, al, b7, b, b8, a9, ba, b9, ca, cb, cc, am, an, bb, bc, bd int32
	n = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	if be&1 != 0 {
		goto p
	}
	k = 64
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if ap == 0 {
		goto r
	}
	ay = 2
	az = (ap - ay) & 255
	if uint32(az) <= 7 {
		goto s
	}
	t = ay
t:
	aA = 0
	G = n
	aB = n
u:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(o+aA<<1))))
	if uint32(int32(uint32(k)>>1)) < uint32(aC) {
		goto v
	}
	aZ = G + 1024
w:
	a0 = aB + 1
	a1 = a0 & 65535
	if uint32(a1) < uint32(k) {
		aA = a1
		G = aZ
		aB = a0
		goto u
	}
x:
	a2 = 0
	b2 = m.G0
	l = b2 - 48
	m.G0 = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if e == a2 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if l3 != 2 {
		goto y
	}
	ag = 3
z:
	if af <= 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a6 = e + b6
	ah = 0
	ai = a2
A:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+ai<<1))))
	if af < a7 {
		goto B
	}
	bc = ah + 1024
C:
	bd = ai + 1
	if bd != af {
		ah = bc
		ai = bd
		goto A
	}
g:
	m.G0 = l + 48
	return
p:
	k = 1088
	goto q
r:
	if l2 != 0 {
		goto D
	}
	p = 3840
E:
	A = n
	B = n
F:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(o+B<<1))))
	if uint32(k) < uint32(aq) {
		goto G
	}
	aw = A + 1024
H:
	ax = B + 1
	if ax != k {
		A = aw
		B = ax
		goto F
	}
	goto x
D:
	p = 2048
	goto E
G:
	h = A
	C = 0
I:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(o+aq<<1+C<<1))))
	if ar != 0 {
		goto J
	}
	s = h + 16
h:
	av = C + 1
	if av != 64 {
		h = s
		C = av
		goto I
	}
	aw = s
	goto H
J:
	as = 1
	D = ao + ar<<(uint(as)%32)
	if h&as != 0 {
		goto K
	}
	at = D
	E = h
L:
	au = 15
	if h&au == au {
		s = E
		goto h
	}
	q = E
	r = at
M:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(p) <= uint32(bj) {
		goto N
	}
O:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if uint32(p) <= uint32(bn) {
		goto P
	}
Q:
	F = q + 2
	if F&15 != 0 {
		q = F
		r = r + 4
		goto M
	}
	s = F
	goto h
K:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if uint32(p) <= uint32(bf) {
		goto R
	}
S:
	at = D + 2
	E = h + 1
	goto L
R:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bh].(func(*base.Module, int32, int32))(m, bg, h)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		goto S
	}
b:
	return
N:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bl].(func(*base.Module, int32, int32))(m, bk, q)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto O
P:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bp].(func(*base.Module, int32, int32))(m, bo, q+1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	goto Q
s:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[154]))))
	t = br
	goto t
v:
	c = G
	H = 0
T:
	u = *(*int32)(unsafe.Add(a, uint32(o+aC<<2+H<<2)))
	if u != 0 {
		goto U
	}
	d = c + 16
c:
	aY = H + 1
	if aY != 64 {
		c = d
		H = aY
		goto T
	}
	aZ = d
	goto w
U:
	i = int32(uint32(u) >> 16)
	f = ao + t<<4*(u&65535)
	switch l3 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	return
aa:
	ab = f
	ac = i
	ad = c
ab:
	aV = 1
	if base.B2i32(ac&aV == 0)&base.B2i32(l2 != aV) != 0 {
		goto e
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if 23645 < uint32((aW+24159)&65535) {
		goto e
	}
	if 93 < uint32((aW+95)&254) {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[b0].(func(*base.Module, int32, int32))(m, bZ, ad)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
e:
	aX = 1
	ae = ad + aX
	if ae&15 != 0 {
		ab = ab + 2
		ac = int32(uint32(ac) >> (uint(aX) % 32))
		ad = ae
		goto ab
	}
	d = ae
	goto c
Z:
	X = f
	Y = i
	Z = c
ac:
	aS = 1
	if base.B2i32(Y&aS == 0)&base.B2i32(l2 != aS) != 0 {
		goto f
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if 23901 < uint32((aT+24159)&65535) {
		goto f
	}
	if 93 < uint32((aT+95)&254) {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bX].(func(*base.Module, int32, int32))(m, bW, Z)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
f:
	aU = 1
	aa = Z + aU
	if aa&15 != 0 {
		X = X + 2
		Y = int32(uint32(Y) >> (uint(aU) % 32))
		Z = aa
		goto ac
	}
	d = aa
	goto c
Y:
	T = f
	U = i
	V = c
ad:
	aQ = 1
	if base.B2i32(U&aQ == 0)&base.B2i32(l2 != aQ) != 0 {
		goto i
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if 28348 < uint32((bS+32448)&65535) {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bU].(func(*base.Module, int32, int32))(m, bT, V)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
i:
	aR = 1
	W = V + aR
	if W&15 != 0 {
		T = T + 2
		U = int32(uint32(U) >> (uint(aR) % 32))
		V = W
		goto ad
	}
	d = W
	goto c
X:
	P = f
	Q = i
	R = c
ae:
	aO = 1
	if base.B2i32(Q&aO == 0)&base.B2i32(l2 != aO) != 0 {
		goto j
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 1 < uint32((bO+127)&255) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bQ].(func(*base.Module, int32, int32))(m, bP, R)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
j:
	aP = 1
	S = R + aP
	if S&15 != 0 {
		P = P + 3
		Q = int32(uint32(Q) >> (uint(aP) % 32))
		R = S
		goto ae
	}
	d = S
	goto c
V:
	j = f
	K = i
	y = c
af:
	if K&1 != 0 {
		goto ag
	}
	if l2 != 1 {
		N = j
		goto k
	}
	aK = 0
	switch t - 2 - 1 {
	case 0:
		L = j
		aL = aK
		goto l
	case 1:
		goto ah
	default:
		z = j
		aM = aK
	}
ai:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bJ|(bK|aM&255) != 0 {
		goto aj
	}
ak:
	N = z + 2
k:
	aN = 1
	O = y + aN
	if O&15 != 0 {
		j = N
		K = int32(uint32(K) >> (uint(aN) % 32))
		y = O
		goto af
	}
	d = O
	goto c
W:
	if c&1 != 0 {
		goto al
	}
	aE = f
	aF = i
	I = c
am:
	aG = 15
	if c&aG == aG {
		d = I
		goto c
	}
	v = aE
	w = aF
	x = I
an:
	aH = 1
	aI = base.B2i32(l2 == aH)
	if aI|w&aH == 0 {
		goto m
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(bw) < 256 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[by].(func(*base.Module, int32, int32))(m, bx, x)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
m:
	if aI|w&2 == 0 {
		goto n
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(v+2))))
	if uint32(bA) < 256 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bC].(func(*base.Module, int32, int32))(m, bB, x+1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
n:
	aJ = 2
	J = x + aJ
	if J&15 != 0 {
		v = v + 4
		w = int32(uint32(w) >> (uint(aJ) % 32))
		x = J
		goto an
	}
	d = J
	goto c
al:
	aD = 1
	if base.B2i32(i&aD == 0)&base.B2i32(l2 != aD) != 0 {
		goto o
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(bs) < 256 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bu].(func(*base.Module, int32, int32))(m, bt, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
o:
	aE = f + 2
	aF = int32(uint32(u) >> 17)
	I = c + 1
	goto am
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bF].(func(*base.Module, int32, int32))(m, bE, y)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	N = j + t
	goto k
l:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	z = L + 1
	aM = bI | aL
	goto ai
ah:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	L = j + 1
	aL = bH
	goto l
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bM].(func(*base.Module, int32, int32))(m, bL, y)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto ak
y:
	a3 = 2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if b3 == 219 {
		goto ao
	}
	a4 = 1
ap:
	if l3 != 0 {
		goto aq
	}
	a5 = a4
ar:
	ag = a5
	goto z
ao:
	a4 = a3
	goto ap
aq:
	a5 = a3
	goto ar
B:
	aj = ah
	ak = 0
as:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+a7<<1+ak<<1))))
	if a8 != 0 {
		goto at
	}
	an = aj + 16
au:
	bb = ak + 1
	if bb != 64 {
		aj = an
		ak = bb
		goto as
	}
	bc = an
	goto C
at:
	g = aj
	al = e + b5 + a8<<3
av:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	b = *(*int32)(unsafe.Add(a, uint32(e+b4+b7<<2)))
	if b == 0 {
		goto a
	}
	if uint32(b) <= 16777215 {
		goto aw
	}
	if l2 == 0 {
		goto ax
	}
	if b&536870912 != 0 {
		goto a
	}
ay:
	if uint32(int32(uint32(b)>>24)&31) < uint32(ag) {
		goto a
	}
	switch l3 - 2 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	default:
	}
d:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[cb].(func(*base.Module, int32, int32))(m, ca, g)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
a:
	am = g + 1
	if am&15 != 0 {
		g = am
		al = al + 2
		goto av
	}
	an = am
	goto au
aw:
	if uint32(g) <= 65535 {
		goto aD
	}
	b8 = g&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(b8)
	a9 = 2
	ba = int32(uint32(g)>>10) - 10304
aE:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ba)
	Fn26183(m, e, l1, l2, ag, g, l, a9, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	goto a
aD:
	a9 = 1
	ba = g
	goto aE
ax:
	if b&-1610612736 == -2147483648 {
		goto ay
	}
	goto a
aC:
	if b&520093696 != 33554432 {
		goto a
	}
	if 23645 < uint32((b+24159)&65534) {
		goto a
	}
	if 93 < uint32((b+95)&254) {
		goto a
	}
	goto d
aB:
	if b&520093696 != 33554432 {
		goto a
	}
	if 23901 < uint32((b+24159)&65534) {
		goto a
	}
	if uint32((b+95)&254) < 94 {
		goto d
	}
	goto a
aA:
	if b&520093696 != 33554432 {
		goto a
	}
	if uint32(b&16777215-33088) < 28349 {
		goto d
	}
	goto a
az:
	if b&520093696 != 50331648 {
		goto a
	}
	if uint32(b&16711680) < 8585216 {
		goto d
	}
	goto a
	goto a
}
func Fn27792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, cn, g, aH, r, T, U, b, d, n, z, V, W, X, Y, aI int32
	var G, Z, co, aa, aJ, aK, cp, cq, aL, cr, aM, aN, l, f, aO, aP int32
	var c, aQ, aR, aS, cs, aT, ct, aU, cu, ab, aV, cv, aW, aX, o, p int32
	var aY, aZ, a0, a1, a2, A, a3, ac, a4, a5, ad, ae, a6, a7, a8, cw int32
	var B, af, a9, ba, bb, ag, ah, bc, bd, ai, s, aj, t, ak, cx, cy int32
	var al, be, bf, bg, H, I, cz, cA, cB, bh, cC, cD, bi, bj, bk, am int32
	var an, bl, bm, ao, u, ap, v, aq, cE, cF, ar, bn, bo, bp, J, K int32
	var cG, cH, cI, bq, cJ, br, cK, bs, bt, bu, cL, bv, cM, bw, cN, cO int32
	var bx, cP, by, as, cQ, bz, cR, bA, bB, bC, bD, cS, bE, cT, bF, bG int32
	var bH, cU, bI, cV, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, cW, h int32
	var i, j, k, cX, bT, L, at, bU, cY, bV, bW, au, bX, bY, bZ, av int32
	var b0, w, C, q, D, b1, cZ, E, aw, c0, b2, N, b3, ax, c1, b4 int32
	var ay, b5, b6, b7, az, O, b8, b9, aA, ca, cb, F, cc, cd, ce, aB int32
	var aC, cf, cg, aD, x, aE, y, aF, c2, c3, aG, ch, ci, cj, P, Q int32
	var c4, c5, c6, ck, cl, c7, R, c8, cm, e int32
	_ = co
	S = 0
	cn = m.G0
	g = cn - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = S
	aH = l2 + 16
	r = l2 + 8
	T = l2 + 24
	U = l2 + 20
	b = l0
	d = l1
	n = S
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if z != 0 {
		goto p
	}
	if n == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	if n&2 != 0 {
		goto q
	}
	if 68 < R {
		goto j
	}
	cm = R + 100
r:
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
j:
	e = b
a:
	m.G0 = g + 48
	return e
p:
	if z != 37 {
		goto s
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	co = base.B2i32(Z == 43)
	if Z == 43 {
		goto t
	}
	aa = d + 1
u:
	if Z == 43 {
		goto v
	}
	aJ = 1
w:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d+aJ))))
	if uint32(aK-48) <= 9 {
		goto x
	}
	aM = aa
	aN = aK
	l = -1
y:
	f = aM + 1
	aO = g + 44
	aP = 2
	c = 0
	switch aN&255 - 37 {
	case 0:
		goto z
	default:
		e = c
		goto a
	case 28, 60:
		b9 = 131072
		aA = 7
		ca = T
		goto k
	case 29, 61, 67:
		goto A
	case 30:
		goto B
	case 31:
		goto C
	case 33:
		goto D
	case 34:
		goto E
	case 35:
		goto F
	case 36:
		goto G
	case 40:
		goto H
	case 45:
		goto I
	case 46:
		h = l2
		i = c
		j = 61
		k = c
		goto c
	case 47:
		goto J
	case 48, 50:
		goto K
	case 49:
		goto L
	case 51:
		goto M
	case 52:
		goto N
	case 62:
		goto O
	case 63, 64:
		goto P
	case 66:
		w = aP
		C = c
		q = aO
		D = n
		goto e
	case 69:
		goto Q
	case 72:
		goto R
	case 73, 79:
		goto S
	case 75:
		goto T
	case 77:
		goto U
	case 78:
		goto V
	case 80:
		goto W
	case 82:
		goto X
	case 83:
		goto Y
	case 84:
		goto Z
	case 85:
		goto aa
	}
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z != 32 {
		goto ab
	}
ac:
	if V&255 == 0 {
		G = b
		goto f
	}
	W = b
	X = V
ad:
	if X&255 != 32 {
		goto ae
	}
af:
	Y = W + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aI != 0 {
		W = Y
		X = aI
		goto ad
	}
	G = Y
f:
	b = G
	d = d + 1
	goto b
ag:
	if z != V&255 {
		goto ah
	}
	G = b + 1
	goto f
ab:
	if uint32(base.I32_extend8_s(z)-14) < 4294967291 {
		goto ag
	}
	goto ac
ae:
	if uint32(base.I32_extend8_s(X)-14) < 4294967291 {
		G = W
		goto f
	}
	goto af
ah:
	e = 0
	goto a
t:
	aa = d + 2
	goto u
v:
	aJ = 2
	goto w
x:
	cp = Fn27939(m, aa, g+32, 10)
	a = m.M
	cq = m.ExcPending
	if cq == 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(g)+32))
		cr = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
		aM = aL
		aN = cr
		l = cp
		goto y
	}
d:
	return 0
k:
	cb = 1
	F = aA<<(uint(cb)%32) - cb
ai:
	cc = *(*int32)(unsafe.Add(a, _consts[34]))
	if cc != 0 {
		goto aj
	}
	cd = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = cd
	ce = cd
ak:
	aB = Fn27814(m, F+b9, ce)
	a = m.M
	aC = Fn27955(m, aB)
	a = m.M
	if aC == 0 {
		goto al
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cf != 0 {
		goto am
	}
	cj = aB
an:
	P = cj
	Q = 0
g:
	c4 = Fn27806(m, Q)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	c6 = Fn27806(m, c5)
	a = m.M
	ck = c4 - c6
ao:
	if ck != 0 {
		goto ap
	}
	c7 = base.I32_rem_u_s(F, aA)
	*(*int32)(unsafe.Add(a, uint32(ca))) = c7
	b = b + aC
	d = f
	goto b
A:
	b9 = 131086
	aA = 12
	ca = aH
	goto k
e:
	b1 = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch cZ - 43 {
	case 0:
		goto aq
	default:
		E = b
		aw = b1
	case 2:
		goto ar
	}
l:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if 9 < uint32(c0-48) {
		e = c
		goto a
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if w <= b2 {
		goto as
	}
	N = E
	b3 = w
	ax = 0
at:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	b4 = c1 - 48
	if 9 < uint32(b4) {
		az = N
		O = ax
		goto m
	}
	ay = b4 + ax*10
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	b5 = 1
	b6 = N + b5
	b7 = b3 - b5
	if b7 != 0 {
		N = b6
		b3 = b7
		ax = ay
		goto at
	}
	az = b6
	O = ay
m:
	if aw != 0 {
		goto au
	}
	b8 = 0 - O
av:
	*(*int32)(unsafe.Add(a, uint32(q))) = b8 + C
	b = az
	d = f
	n = D
	goto b
B:
	if l < 0 {
		goto aw
	}
	b0 = l
ax:
	w = b0
	C = c
	q = g + 40
	D = n | 2
	goto e
c:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 9 < uint32(cX-48) {
		e = c
		goto a
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	L = b
	at = bT
	bU = 1
ay:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	bV = cY - 48
	if uint32(bV) <= 9 {
		goto az
	}
	bZ = L
	av = at
aA:
	if uint32(j) <= uint32(av-i) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + k
	b = bZ
	d = f
	goto b
P:
	h = l2 + 12
	i = 1
	j = 31
	k = c
	goto c
z:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cW == 37 {
		b = b + 1
		d = f
		goto b
	}
	e = c
	goto a
aa:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch bL - 43 {
	case 0, 2:
		goto aC
	default:
		e = c
		goto a
	}
N:
	bJ = 0
	if l < bJ {
		goto aD
	}
	bK = l
aE:
	w = bK
	C = -1900
	q = U
	D = bJ
	goto e
Z:
	w = aP
	C = c
	q = g + 36
	D = n | 1
	goto e
M:
	bF = *(*int32)(unsafe.Add(a, _consts[34]))
	if bF != 0 {
		goto aF
	}
	bG = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = bG
	bH = bG
aG:
	cU = Fn27814(m, 131114, bH)
	a = m.M
	bI = Fn27792(m, b, cU, l2)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto d
	}
	if bI != 0 {
		b = bI
		d = f
		goto b
	}
	e = c
	goto a
Y:
	bB = *(*int32)(unsafe.Add(a, _consts[34]))
	if bB != 0 {
		goto aH
	}
	bC = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = bC
	bD = bC
aI:
	cS = Fn27814(m, 131113, bD)
	a = m.M
	bE = Fn27792(m, b, cS, l2)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto d
	}
	if bE != 0 {
		b = bE
		d = f
		goto b
	}
	e = c
	goto a
X:
	h = T
	i = c
	j = 7
	k = c
	goto c
W:
	h = T
	i = 1
	j = 7
	k = c
	goto c
E:
	if l < 0 {
		goto aJ
	}
	bA = l
aK:
	w = bA
	C = c
	q = aO
	D = n
	goto e
L:
	h = g + 44
	i = 1
	j = 53
	k = c
	goto c
K:
	h = g + 44
	i = c
	j = 54
	k = c
	goto c
J:
	bz = Fn27792(m, b, 9051582, l2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto d
	}
	if bz != 0 {
		b = bz
		d = f
		goto b
	}
	e = c
	goto a
V:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bx = b + base.B2i32(cO == 45)
	cP = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	if 9 < uint32(cP-48) {
		goto aL
	}
	by = bx - 1
aM:
	as = by + 1
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if uint32(cQ-48) < 10 {
		by = as
		goto aM
	}
	b = as
	d = f
	goto b
I:
	bw = Fn27792(m, b, 9078040, l2)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto d
	}
	if bw != 0 {
		b = bw
		d = f
		goto b
	}
	e = c
	goto a
U:
	bs = *(*int32)(unsafe.Add(a, _consts[34]))
	if bs != 0 {
		goto aN
	}
	bt = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = bt
	bu = bt
aO:
	cL = Fn27814(m, 131115, bu)
	a = m.M
	bv = Fn27792(m, b, cL, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto d
	}
	if bv != 0 {
		b = bv
		d = f
		goto b
	}
	e = c
	goto a
T:
	a9 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a9 != 0 {
		goto aP
	}
	ba = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = ba
	bb = ba
aQ:
	ag = Fn27814(m, 131110, bb)
	a = m.M
	ah = Fn27955(m, ag)
	a = m.M
	if ah == 0 {
		goto aR
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc != 0 {
		goto aS
	}
	bg = ag
aT:
	H = bg
	I = 0
h:
	cz = Fn27806(m, I)
	a = m.M
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	cB = Fn27806(m, cA)
	a = m.M
	bh = cz - cB
aU:
	if bh == 0 {
		goto aV
	}
	bi = *(*int32)(unsafe.Add(a, _consts[34]))
	if bi != 0 {
		goto aW
	}
	bj = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = bj
	bk = bj
aX:
	am = Fn27814(m, 131111, bk)
	a = m.M
	an = Fn27955(m, am)
	a = m.M
	if an == 0 {
		goto aY
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bl != 0 {
		goto aZ
	}
	bp = am
a0:
	J = bp
	K = 0
i:
	cG = Fn27806(m, K)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cI = Fn27806(m, cH)
	a = m.M
	bq = cG - cI
a1:
	if bq != 0 {
		goto a2
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	br = 12
	cK = base.I32_rem_s(cJ, br)
	*(*int32)(unsafe.Add(a, uint32(r))) = cK + br
	b = b + an
	d = f
	goto b
S:
	B = b
a3:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if af == 0 {
		b = B
		d = f
		goto b
	}
	if af&255 != 32 {
		goto a4
	}
a5:
	B = B + 1
	goto a3
H:
	h = l2 + 4
	i = c
	j = 60
	k = c
	goto c
R:
	h = aH
	i = 1
	j = 12
	k = -1
	goto c
Q:
	h = l2 + 28
	i = 1
	j = 366
	k = -1
	goto c
G:
	h = r
	i = 1
	j = 12
	k = c
	goto c
F:
	h = r
	i = c
	j = 24
	k = c
	goto c
D:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ab - 43 {
	case 0, 2:
		goto a6
	default:
		aW = b
		aX = ab
		o = 0
	}
a7:
	p = aW
	aY = aX
a8:
	if aY&255 != 48 {
		goto a9
	}
	aZ = p + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if uint32(a0-48) < 10 {
		p = aZ
		aY = a0
		goto a8
	}
a9:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a1 == 0 {
		ad = p
		ae = o
		goto n
	}
	if uint32(l) <= uint32(o) {
		ad = p
		ae = o
		goto n
	}
	a2 = a1
	A = 0
ba:
	*(*uint8)(unsafe.Add(a, uint32(A+(g|o)))) = uint8(a2)
	a3 = 1
	ac = A + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+p+a3))))
	if a4 == 0 {
		goto o
	}
	a5 = A + o
	if uint32(l) <= uint32(a5+1) {
		goto o
	}
	if uint32(a5) < 18 {
		a2 = a4
		A = ac
		goto ba
	}
o:
	ad = p + ac
	ae = ac + o
n:
	a6 = 0
	a7 = g + ae
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a6)
	a8 = Fn27792(m, g, 8952598, l2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto d
	}
	if a8 == 0 {
		e = a6
		goto a
	}
	b = ad + (a8 - a7)
	d = f
	goto b
C:
	aU = Fn27792(m, b, 8415587, l2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto d
	}
	if aU != 0 {
		b = aU
		d = f
		goto b
	}
	e = c
	goto a
O:
	aQ = *(*int32)(unsafe.Add(a, _consts[34]))
	if aQ != 0 {
		goto bb
	}
	aR = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = aR
	aS = aR
bc:
	cs = Fn27814(m, 131112, aS)
	a = m.M
	aT = Fn27792(m, b, cs, l2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto d
	}
	if aT != 0 {
		b = aT
		d = f
		goto b
	}
	e = c
	goto a
bb:
	aS = aQ
	goto bc
a6:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ab)
	aV = 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aW = b + aV
	aX = cv
	o = aV
	goto a7
a4:
	if uint32(base.I32_extend8_s(af)-14) < 4294967291 {
		b = B
		d = f
		goto b
	}
	goto a5
aP:
	bb = a9
	goto aQ
aR:
	bh = 0
	goto aU
aS:
	bd = 1
	ai = b + bd
	s = ag
	aj = ah - bd
	t = bc
bd:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ak == 0 {
		H = s
		I = t
		goto h
	}
	if aj == 0 {
		H = s
		I = t
		goto h
	}
	if t != ak {
		goto be
	}
bf:
	al = 1
	be = s + al
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bf != 0 {
		ai = ai + al
		s = be
		aj = aj - al
		t = bf
		goto bd
	}
	bg = be
	goto aT
be:
	cx = Fn27806(m, t)
	a = m.M
	cy = Fn27806(m, ak)
	a = m.M
	if cx != cy {
		H = s
		I = t
		goto h
	}
	goto bf
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	cD = base.I32_rem_s(cC, int32(12))
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	b = b + ah
	d = f
	goto b
aW:
	bk = bi
	goto aX
aY:
	bq = 0
	goto a1
aZ:
	bm = 1
	ao = b + bm
	u = am
	ap = an - bm
	v = bl
bg:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aq == 0 {
		J = u
		K = v
		goto i
	}
	if ap == 0 {
		J = u
		K = v
		goto i
	}
	if v != aq {
		goto bh
	}
bi:
	ar = 1
	bn = u + ar
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bo != 0 {
		ao = ao + ar
		u = bn
		ap = ap - ar
		v = bo
		goto bg
	}
	bp = bn
	goto a0
bh:
	cE = Fn27806(m, v)
	a = m.M
	cF = Fn27806(m, aq)
	a = m.M
	if cE != cF {
		J = u
		K = v
		goto i
	}
	goto bi
a2:
	e = c
	goto a
aN:
	bu = bs
	goto aO
aL:
	e = c
	goto a
aJ:
	bA = 4
	goto aK
aH:
	bD = bB
	goto aI
aF:
	bH = bF
	goto aG
aD:
	bK = 4
	goto aE
aC:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 9 < uint32(bM-48) {
		e = c
		goto a
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32(bN-48) {
		e = c
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if 9 < uint32(bO-48) {
		e = c
		goto a
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if 9 < uint32(bP-48) {
		e = c
		goto a
	}
	bQ = bN*3600 + bM*36000 + bO*600 + bP*60
	bR = 1932480
	if bL == 43 {
		goto bj
	}
	bS = bR - bQ
bk:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bS
	b = b + 5
	d = f
	goto b
bj:
	bS = bQ - bR
	goto bk
az:
	bW = 10
	au = bV + at*bW
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	bX = L + 1
	bY = bU * bW
	if uint32(bY) <= uint32(i+j) {
		L = bX
		at = au
		bU = bY
		goto ay
	}
	bZ = bX
	av = au
	goto aA
aB:
	e = 0
	goto a
aw:
	b0 = 2
	goto ax
ar:
	E = b + 1
	aw = 0
	goto l
aq:
	E = b + 1
	aw = b1
	goto l
as:
	az = E
	O = 0
	goto m
au:
	b8 = O
	goto av
aj:
	ce = cc
	goto ak
al:
	ck = 0
	goto ao
am:
	cg = 1
	aD = b + cg
	x = aB
	aE = aC - cg
	y = cf
bl:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aF == 0 {
		P = x
		Q = y
		goto g
	}
	if aE == 0 {
		P = x
		Q = y
		goto g
	}
	if y != aF {
		goto bm
	}
bn:
	aG = 1
	ch = x + aG
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ci != 0 {
		aD = aD + aG
		x = ch
		aE = aE - aG
		y = ci
		goto bl
	}
	cj = ch
	goto an
bm:
	c2 = Fn27806(m, y)
	a = m.M
	c3 = Fn27806(m, aF)
	a = m.M
	if c2 != c3 {
		P = x
		Q = y
		goto g
	}
	goto bn
ap:
	cl = 1
	if 2 <= F+cl {
		F = F - cl
		goto ai
	}
	e = c
	goto a
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cm = R + c8*100 - 1900
	goto r
}
