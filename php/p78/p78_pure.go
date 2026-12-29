//go:build !arm64 && !amd64

package p78

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p77"
	"unsafe"
)

func Fn1961(m *base.Module, l0 int32, l1 int32) {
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
	b5 = Fn9565(m, 1, 9069318, f)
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
	d = Fn2112(m, ca, cb)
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
	Fn2138(m, d, b, p, p, p, p, cd, ce)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p < aO {
		goto h
	}
i:
	Fn2113(m, d)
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
	Fn2120(m, b, k, t, br)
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
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var p, q, ad, ae, af, ag, ah, ai, B, a6, a7, aj, ak, al, am, C int32
	var t, d, e, f, r, a, a8, a9, ba, an, bb, bc, bd, be, ao, bf int32
	var u, D, E, F, G, ap, bg, H, I, aq, bh, bi, bj, g, J, K int32
	var ar, L, as, N, O, bk, h, P, Q, R, at, v, bl, bm, S, T int32
	var bn, w, bo, U, au, bp, bq, br, l, s, bs, V, av, bt, bu, bv int32
	var bw, x, y, aw, ax, ay, az, aA, aB, W, bx, by, aC, aD, z, A int32
	var X, aE, aF, aG, aH, aI, aJ, Y, bz, bA, aK, aL, Z, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, c, aa, aW, aX, aY, aZ, a0, a1, ab int32
	var bB, bC, a2, a3, ac, a4, a5, bD, i, j, k, n, o int32
	p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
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
	d = l2
	e = al
	f = am
n:
	r = t - 1
	a = *(*int32)(unsafe.Add(b, uint32(C)))
	if a == 0 {
		goto o
	}
	if uint32(a) <= 1105 {
		goto p
	}
	if uint32(a+-8192) <= 1602 {
		goto q
	}
	if uint32(a-12288) <= 981 {
		goto r
	}
	if uint32(a-40884) <= 7 {
		goto s
	}
	if uint32(a-19968) <= 20991 {
		goto t
	}
	if uint32(a-63744) <= 302 {
		goto u
	}
	if uint32(a-65072) <= 31 {
		goto v
	}
	if uint32(a-65104) <= 31 {
		goto w
	}
	if uint32(a-65280) <= 254 {
		goto x
	}
	u = a - 57344
	if uint32(u) <= 2148 {
		goto y
	}
	if uint32(a-65040) <= 9 {
		goto z
	}
	if a != 7743 {
		goto g
	}
	c = 43196
a:
	aa = t + 1
	if uint32(f-e) < uint32(aa) {
		goto A
	}
	ac = e
	a4 = f
B:
	a5 = 8
	bD = c<<(uint(a5)%32) | int32(uint32(c&65280)>>(uint(a5)%32))
	*(*uint16)(unsafe.Add(b, uint32(ac))) = uint16(bD)
	i = ac + 2
	j = a4
d:
	if r != 0 {
		C = C + 4
		t = r
		e = i
		f = j
		goto n
	}
	k = d
	n = i
	o = j
c:
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(k))) = n
	return
l:
	ad = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ae = 1
	af = p - ad - 16
	ag = int32(uint32(af) >> (uint(ae) % 32))
	if uint32(l1) < uint32(ag) {
		goto C
	}
	ah = l1
D:
	ai = ah + af
	B = Fn9507(m, ad, ae, ai, 17)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	if B == 0 {
		k = l2
		n = q
		o = p
		goto c
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = B
	aj = 16
	ak = B + aj
	al = ak + (q - a7) - aj
	am = ai + ak
	goto m
C:
	ah = ag
	goto D
e:
	return
o:
	a8 = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(a8)
	i = e + 1
	j = f
	goto d
E:
	if uint32(a) <= 58565 {
		goto F
	}
	aQ = a + 6970
	aR = 65535
	aS = 96
	aT = base.I32_div_u_s(aQ&aR, aS)
	aU = (aQ - aT*aS) & aR
	if 62 < uint32(aU) {
		goto G
	}
	aV = 64
H:
	c = aT<<8 + (aV + aU) + 41216
	goto a
j:
	X = t + 3
	if uint32(f-e) < uint32(X) {
		goto I
	}
	Z = e
	aM = f
J:
	aN = 8
	*(*int32)(unsafe.Add(b, uint32(Z))) = int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(aN)%32)) ^ base.I32_rotr(A, aN)
	i = Z + 4
	j = aM
	goto d
k:
	if uint32(z) < 16777216 {
		c = z
		goto a
	}
	A = z
	goto j
K:
	if 127 < uint32(l) {
		z = l
		goto k
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(l)
	i = e + 1
	j = f
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	Fn3937(m, a, 2763, d)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+4))
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(r) <= uint32(x-y) {
		i = y
		j = x
		goto d
	}
	aw = *(*int32)(unsafe.Add(b, uint32(d)+24))
	ax = 1
	ay = x - aw - 16
	az = int32(uint32(ay) >> (uint(ax) % 32))
	if uint32(r) < uint32(az) {
		goto L
	}
	aA = r
M:
	aB = aA + ay
	W = Fn9507(m, aw, ax, aB, 17)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	if W == 0 {
		k = d
		n = y
		o = x
		goto c
	}
	by = *(*int32)(unsafe.Add(b, uint32(d)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = W
	aC = 16
	aD = W + aC
	i = aD + (y - by) - aC
	j = aB + aD
	goto d
i:
	s = a - 65536
	if uint32(s) <= 1048575 {
		goto N
	}
	if l != 0 {
		goto K
	}
	goto h
f:
	if 65407 < uint32(a-128) {
		l = h
		goto i
	}
	if h != 0 {
		l = h
		goto i
	}
	P = 217
	Q = 0
O:
	R = P + Q
	at = 1
	v = R >> (uint(at) % 32)
	bl = int32(*(*uint16)(unsafe.Add(b, uint32(R&2147483646<<(uint(at)%32))+uint32(_consts[3]))))
	if uint32(a) < uint32(bl) {
		goto P
	}
	bm = int32(*(*uint16)(unsafe.Add(b, uint32(R<<1|2)+uint32(_consts[3]))))
	if uint32(a&65535) <= uint32(bm) {
		goto Q
	}
	S = P
	T = v + 1
R:
	if T <= S {
		P = S
		Q = T
		goto O
	}
	goto h
g:
	if 7981 < uint32(a-11905) {
		h = 0
		goto f
	}
	J = 78
	K = 0
S:
	ar = J + K
	L = int32(uint32(ar) >> 1)
	as = int32(*(*uint16)(unsafe.Add(b, uint32(ar&-2)+uint32(_consts[4]))))
	if a < as {
		goto T
	}
	if uint32(a) <= uint32(as) {
		goto U
	}
	N = J
	O = L + 1
V:
	if O <= N {
		J = N
		K = O
		goto S
	}
	h = 0
	goto f
b:
	if g != 0 {
		l = g
		goto i
	}
	goto g
W:
	bj = int32(*(*uint16)(unsafe.Add(b, uint32(G)+uint32(_consts[5]))))
	g = bj + (a - ap)
	goto b
X:
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(an<<1)+uint32(_consts[6]))))
	c = bi
	goto a
Y:
	bh = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[7]))))
	g = bh
	goto b
p:
	if a != 505 {
		goto Y
	}
	c = 43199
	goto a
q:
	if a != 8364 {
		a9 = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[8]))))
		g = a9
		goto b
	}
	c = 41699
	goto a
r:
	ba = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[9]))))
	g = ba
	goto b
s:
	an = (a + 24652) & 65535
	if uint32(an) < 7 {
		goto X
	}
	c = 65184
	goto a
t:
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[10]))))
	g = bb
	goto b
u:
	if a <= 63974 {
		goto Z
	}
	switch a - 63975 {
	case 0:
		goto aa
	default:
	case 10:
		goto ab
	}
ac:
	if 29 < uint32(a-64012) {
		h = 0
		goto f
	}
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[11]))))
	g = bc
	goto b
ab:
	c = 64928
	goto a
aa:
	c = 64927
	goto a
ad:
	c = 64925
	goto a
Z:
	if a == 63788 {
		goto ae
	}
	if a == 63865 {
		goto ad
	}
	if a != 63893 {
		goto ac
	}
	c = 64926
	goto a
ae:
	c = 64924
	goto a
v:
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[12]))))
	g = bd
	goto b
w:
	be = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[12]))))
	g = be
	goto b
x:
	ao = a & 255
	if ao == 4 {
		goto af
	}
	if ao == 94 {
		goto ag
	}
	if uint32(a-65281) <= 92 {
		goto ah
	}
	if 5 < uint32(a-65504) {
		h = 0
		goto f
	}
	bf = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[13]))))
	g = bf
	goto b
af:
	c = 41447
	goto a
ag:
	c = 41387
	goto a
ah:
	c = a - 23392
	goto a
y:
	if uint32(a) < 59238 {
		goto E
	}
	D = 23
	E = 0
ai:
	F = int32(uint32(D+E) >> 1)
	G = F * 6
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(G)+uint32(_consts[14]))))
	if uint32(a) < uint32(ap) {
		goto aj
	}
	bg = int32(*(*uint16)(unsafe.Add(b, uint32(G)+uint32(_consts[15]))))
	if uint32(a&65535) <= uint32(bg) {
		goto W
	}
	H = D
	I = F + 1
ak:
	if uint32(I) < uint32(H) {
		D = H
		E = I
		goto ai
	}
	goto g
aj:
	H = F
	I = E
	goto ak
z:
	switch a - 65041 {
	case 0:
		c = 42715
		goto a
	case 1:
		goto al
	default:
	}
	if uint32(a) <= 65046 {
		goto am
	}
	if 65049 <= uint32(a) {
		goto an
	}
	aq = a - 22315
ao:
	c = aq
	goto a
al:
	c = 42714
	goto a
am:
	c = a - 22327
	goto a
an:
	aq = 42739
	goto ao
U:
	bk = int32(*(*uint16)(unsafe.Add(b, uint32(L<<1)+uint32(_consts[16]))))
	h = bk
	goto f
T:
	N = L - 1
	O = K
	goto V
Q:
	if v < 0 {
		goto h
	}
	bn = int32(*(*uint16)(unsafe.Add(b, uint32(v<<1)+uint32(_consts[17]))))
	w = a - bn
	bo = base.I32_div_u_s(w, int32(12600))
	U = 10
	au = base.I32_div_u_s(w, U)
	bp = base.I32_rem_u_s(au, int32(126))
	bq = base.I32_div_u_s(w, int32(1260))
	br = base.I32_rem_u_s(bq, U)
	z = bo<<24 + (bp<<8 + (w - au*U) + 33024 | br<<16) - 2127560656
	goto k
P:
	S = v - 1
	T = Q
	goto R
N:
	bs = base.I32_div_u_s(s, int32(12600))
	V = 10
	av = base.I32_div_u_s(s, V)
	bt = base.I32_rem_u_s(av, int32(126))
	bu = base.I32_div_u_s(s, int32(1260))
	bv = base.I32_rem_u_s(bu&65535, V)
	A = bs<<24 - 1879048192 | (bt<<8 + (s - av*V) + 33024 | bv<<16) | 3145776
	goto j
L:
	aA = az
	goto M
I:
	aE = *(*int32)(unsafe.Add(b, uint32(d)+24))
	aF = 1
	aG = f - aE - 16
	aH = int32(uint32(aG) >> (uint(aF) % 32))
	if uint32(X) < uint32(aH) {
		goto ap
	}
	aI = X
aq:
	aJ = aI + aG
	Y = Fn9507(m, aE, aF, aJ, 17)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto e
	}
	if Y == 0 {
		k = d
		n = e
		o = f
		goto c
	}
	bA = *(*int32)(unsafe.Add(b, uint32(d)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = Y
	aK = 16
	aL = Y + aK
	Z = aL + (e - bA) - aK
	aM = aL + aJ
	goto J
ap:
	aI = aH
	goto aq
F:
	aO = base.I32_div_u_s(u&65535, int32(94))
	if uint32(u) < 564 {
		goto ar
	}
	aP = 242
as:
	c = (aO+aP)<<8 | (u-aO*94+161)&65535
	goto a
ar:
	aP = 170
	goto as
G:
	aV = 65
	goto H
A:
	aW = *(*int32)(unsafe.Add(b, uint32(d)+24))
	aX = 1
	aY = f - aW - 16
	aZ = int32(uint32(aY) >> (uint(aX) % 32))
	if uint32(aa) < uint32(aZ) {
		goto at
	}
	a0 = aa
au:
	a1 = a0 + aY
	ab = Fn9507(m, aW, aX, a1, 17)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
	if ab == 0 {
		k = d
		n = e
		o = f
		goto c
	}
	bC = *(*int32)(unsafe.Add(b, uint32(d)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = ab
	a2 = 16
	a3 = ab + a2
	ac = a3 + (e - bC) - a2
	a4 = a3 + a1
	goto B
at:
	a0 = aZ
	goto au
}
func Fn4211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, fy, cd, fz, fA, fB, ce, fC, aY, cf, fD, fE, cg, fF, aZ, fG int32
	var fH, fI, ch, fJ, ci, fK, b, a0, fL, fM, cj, fN, ck, cl, fO, cm int32
	var fP, cn, a1, a2, co, cp, fQ, cq, aA, cr, fR, cs, ct, cu, cv, g int32
	var fS, fT, fU, fV, cw, fW, cx, cy, fX, R, S, fY, cz, aB, cA, cB int32
	var fZ, f0, cC, f1, f2, f3, cD, f4, f5, aC, cE, a3, f6, f7, cF, f8 int32
	var f9, ga, a4, a5, cG, gb, e, h, T, gc, cH, x, cI, a6, y, s int32
	var cJ, cK, gd, ge, cL, gf, gg, gh, cM, gi, a7, a8, cN, cO, cP, U int32
	var a9, cQ, cR, gj, gk, ba, cS, cT, cU, cV, bb, z, V, gl, bc, cW int32
	var cX, W, gm, bd, cY, cZ, be, c0, bf, c1, t, c2, X, Y, l, A int32
	var c3, c4, gn, gp, c5, gq, gr, gs, c6, gt, n, aD, Z, bg, c7, c8 int32
	var bh, gu, c9, aa, gv, gw, gx, aE, B, gy, da, gz, gA, db, gB, dc int32
	var o, bi, gC, bj, dd, de, bk, aF, ab, C, gD, bl, df, dg, ac, gE int32
	var bm, dh, di, bn, dj, dk, aG, D, dl, dm, dn, bo, do, bp, dp, ad int32
	var aH, gF, dq, E, bq, dr, ds, gG, gH, gI, dt, F, gJ, du, gK, gL int32
	var dv, gM, dw, gN, d, dx, dy, gO, dz, gP, dA, dB, aI, dC, gQ, dD int32
	var gR, G, gS, ae, dE, gT, br, af, gU, gV, gW, gX, gY, dF, gZ, dG int32
	var g0, g1, dH, g2, bs, g3, g4, g5, dI, g6, g7, g8, dJ, dK, dL, g9 int32
	var c, bt, ha, hb, dM, hc, dN, dO, hd, dP, he, dQ, bu, bv, dR, dS int32
	var hf, dT, aJ, dU, hg, dV, dW, dX, dY, i, hh, hi, hj, hk, dZ, hl int32
	var d0, d1, hm, ag, ah, hn, d2, aK, d3, d4, ho, hp, d5, hq, hr, hs int32
	var d6, ht, hu, aL, d7, bw, hv, hw, d8, hx, hy, hz, bx, by, d9, hA int32
	var f, j, ai, hB, ea, H, eb, bz, I, u, ec, ed, hC, hD, ee, hE int32
	var hF, hG, ef, hH, bA, bB, eg, eh, ei, aj, bC, ej, ek, hI, hJ, bD int32
	var el, em, en, eo, bE, J, ak, hK, bF, ep, eq, al, hL, bG, er, es int32
	var bH, et, bI, eu, v, ev, am, an, p, K, ew, ex, hM, hN, ey, hO int32
	var hP, hQ, ez, hR, q, aM, ao, bJ, eA, eB, bK, hS, eC, ap, hT, hU int32
	var hV, aN, L, hW, eD, hX, hY, eE, hZ, eF, r, bL, h0, bM, eG, eH int32
	var bN, aO, aq, N, h1, bO, eI, eJ, ar, h2, bP, eK, eL, bQ, eM, eN int32
	var aP, O, eO, eP, eQ, bR, eR, bS, eS, as, aQ, h3, eT, P, bT, eU int32
	var eV, h4, h5, h6, eW, Q, h7, eX, h8, h9, eY, ia, eZ, ib, k, e0 int32
	var e1, ic, e2, id, e3, e4, aR, e5, ie, e6, ig, ih, at, e7, ii, bU int32
	var au, ij, ik, il, im, in, e8, io, e9, ip, iq, fa, ir, bV, is, it int32
	var iu, fb, iv, aS, fc, iw, fd, ix, fe, iy, iz, ff, fg, iA, aT, iB int32
	var bW, bX, iC, fh, aU, fi, fj, iD, fk, iE, iF, iG, fl, iH, iI, fm int32
	var iJ, iK, iL, aV, iM, bY, fn, bZ, fo, b0, iN, b1, w, fp, av, iO int32
	var iP, iQ, iR, b2, iS, fq, iT, iU, fr, iV, b3, iW, iX, iY, iZ, b4 int32
	var i0, aw, b5, ax, i1, i2, i3, i4, b6, i5, fs, i6, i7, ft, i8, b7 int32
	var i9, ja, jb, jc, b8, jd, ay, b9, az, je, jf, jg, jh, ca, ji, fu int32
	var jj, jk, fv, jl, cb, jm, jn, jo, jp, cc, jq, aW, fw, fx, jr int32
	var js, jt, ju, jv int64
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = aX
	*(*int32)(unsafe.Add(a, _consts[18])) = l0
	if l1 == aX {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 320
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, _consts[19]))
	fD = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if uint32(fD) <= uint32(aY) {
		goto P
	}
Q:
	cg = Fn4243(m, aY)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cg != aZ {
		goto R
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	fH = Fn4228(m, aZ, fG+17)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, _consts[18]))
	fJ = *(*int32)(unsafe.Add(a, uint32(ch)+288))
	*(*int32)(unsafe.Add(a, uint32(ch)+288)) = fH + fJ
f:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ci != fK {
		goto S
	}
	d = ci
T:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dx&8 != 0 {
		G = d
		goto d
	}
	if d == 0 {
		goto U
	}
	if dx&4 != 0 {
		goto V
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint32(d) < 9 {
		goto r
	}
	dB = 0 - dA
	if uint32(int32(uint32(dB)>>2)) <= uint32(d) {
		goto r
	}
	aI = dB
W:
	if uint32(d) < uint32(int32(uint32(aI)>>2)) {
		aI = int32(uint32(aI) >> 1)
		goto W
	}
	dC = *(*int32)(unsafe.Add(a, _consts[18]))
	gQ = *(*int32)(unsafe.Add(a, uint32(dC)+288))
	*(*int32)(unsafe.Add(a, uint32(dC)+288)) = gQ + (d*24+aI<<2+4)&-8
	G = d
d:
	if G != 0 {
		goto X
	}
Y:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if dL != g9 {
		goto Z
	}
	k = dL
aa:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if e0&8 != 0 {
		goto e
	}
	if k == 0 {
		goto e
	}
	if e0&4 != 0 {
		goto ab
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(k) < 9 {
		goto s
	}
	e4 = 0 - e3
	if uint32(int32(uint32(e4)>>2)) <= uint32(k) {
		goto s
	}
	aR = e4
ac:
	if uint32(k) < uint32(int32(uint32(aR)>>2)) {
		aR = int32(uint32(aR) >> 1)
		goto ac
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[18]))
	ie = *(*int32)(unsafe.Add(a, uint32(e5)+288))
	*(*int32)(unsafe.Add(a, uint32(e5)+288)) = ie + (k*24+aR<<2+4)&-8
e:
	if k != 0 {
		goto ad
	}
ae:
	Fn4209(m, l0+4)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	iB = *(*int32)(unsafe.Add(a, uint32(aT)+288))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	bX = iB + (bW<<2+4)&-8
	*(*int32)(unsafe.Add(a, uint32(aT)+288)) = bX
	if bW != 0 {
		goto af
	}
	bZ = aT
	fo = bX
ag:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(bZ)+288)) = fo + b0<<4
	if b0 != 0 {
		goto ah
	}
ai:
	fx = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fx
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(fx)
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	return jr
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 320
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(fy)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	fA = Fn4228(m, cd, fz+17)
	a = m.M
	fB = m.ExcPending
	if fB == 0 {
		ce = *(*int32)(unsafe.Add(a, _consts[18]))
		fC = *(*int32)(unsafe.Add(a, uint32(ce)+288))
		*(*int32)(unsafe.Add(a, uint32(ce)+288)) = fA + fC
		goto f
	}
a:
	return 0
P:
	fE = *(*int32)(unsafe.Add(a, uint32(cf)+132))
	if uint32(aY) < uint32(fE) {
		goto f
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg
	goto f
S:
	b = l0 + 204
	a0 = 0
	fL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fL == a0 {
		goto aj
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = fW << 2
	cy = 0 - cx
	if cy != 0 {
		goto ak
	}
al:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == fY {
		goto am
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if f5 == 0 {
		goto an
	}
	aC = 0
	cE = a0
ao:
	a3 = aC + R
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	cF = (f6 | f7) << 2
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(cF+f8)))
	*(*int32)(unsafe.Add(a, uint32(a3+12))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ga+cF))) = aC
	a4 = cE + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(a5) <= uint32(a4) {
		goto ap
	}
	cG = aC + 24
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(a3+32))))
	if gb != 0 {
		aC = cG
		cE = a4
		goto ao
	}
	e = a5
	h = a4
	T = cG + R
aq:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if gc == 0 {
		goto ar
	}
	cP = *(*int32)(unsafe.Add(a, _consts[20]))
	if cP == 0 {
		bf = e
		goto t
	}
	U = *(*int32)(unsafe.Add(a, _consts[21]))
	a9 = 12
	cQ = cP * a9
	cR = cQ - a9
	gj = base.I32_div_u_s(cR, a9)
	if gj&1 == 0 {
		goto as
	}
	cV = U
	bb = e
at:
	if uint32(cR) < 12 {
		bf = bb
		goto t
	}
	z = cV
	V = bb
au:
	gl = *(*int32)(unsafe.Add(a, uint32(z)))
	if b == gl {
		goto av
	}
	W = V
aw:
	gm = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if b == gm {
		goto ax
	}
	be = W
ay:
	c0 = z + 24
	if c0 != U+cQ {
		z = c0
		V = be
		goto au
	}
	bf = be
t:
	c1 = h + 1
	if uint32(e) <= uint32(c1) {
		ad = h
		goto g
	}
	t = T
	c2 = e
	X = c1
	Y = bf
	l = h
	A = T
az:
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if c3 != 0 {
		goto aA
	}
	dn = t
	bo = c2
	do = Y
	bp = l
aB:
	dp = X + 1
	if uint32(dp) < uint32(bo) {
		t = dn
		c2 = bo
		X = dp
		Y = do
		l = bp
		A = A + 24
		goto az
	}
	ad = bp
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	aH = ad
aC:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if gF == 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, _consts[20]))
	if dq == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	bq = 12
	dr = dq * bq
	ds = dr - bq
	gG = base.I32_div_u_s(ds, bq)
	if gG&1 == 0 {
		goto aD
	}
	dt = E
aE:
	if uint32(ds) < 12 {
		goto b
	}
	F = dt
aF:
	gJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if gJ != b {
		goto u
	}
	du = F + 4
	gK = *(*int32)(unsafe.Add(a, uint32(du)))
	if gK != S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = aH
u:
	gL = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if gL != b {
		goto v
	}
	dv = F + 16
	gM = *(*int32)(unsafe.Add(a, uint32(dv)))
	if gM != S {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = aH
v:
	dw = F + 24
	if dw != dr+E {
		F = dw
		goto aF
	}
b:
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	d = gN
	goto T
aj:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if fM&8 != 0 {
		goto b
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj
	fN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ck = fN << 2
	cl = cj - ck
	if cl != 0 {
		goto aG
	}
aH:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if fP == cm {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[20]))
	if cn == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
	a2 = 12
	co = cn * a2
	cp = co - a2
	fQ = base.I32_div_u_s(cp, a2)
	cq = (fQ + 1) & 3
	if cq != 0 {
		goto aI
	}
	cv = a1
aJ:
	if uint32(cp) < 36 {
		goto b
	}
	g = cv
aK:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == fS {
		goto aL
	}
aM:
	fT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b == fT {
		goto aN
	}
aO:
	fU = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if b == fU {
		goto aP
	}
aQ:
	fV = *(*int32)(unsafe.Add(a, uint32(g+36)))
	if b == fV {
		goto aR
	}
aS:
	cw = g + 48
	if cw != co+a1 {
		g = cw
		goto aK
	}
	goto b
aG:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, fO+ck, int32(255), cl)
	goto aH
aI:
	aA = a1
	cr = cq * 12
aT:
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == fR {
		goto aU
	}
aV:
	cs = 12
	ct = aA + cs
	cu = cr - cs
	if cu != 0 {
		aA = ct
		cr = cu
		goto aT
	}
	cv = ct
	goto aJ
aU:
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = 0
	goto aV
aL:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 0
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(g+40))) = 0
	goto aS
ak:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, fX+cx, int32(255), cy)
	goto al
am:
	cz = 0
	aB = cz
	cA = cz
aW:
	cB = aB + R
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(cB+16)))
	cC = (fZ | f0) << 2
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(cC+f1)))
	*(*int32)(unsafe.Add(a, uint32(cB+12))) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f3+cC))) = aB
	cD = cA + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cD) < uint32(f4) {
		aB = aB + 24
		cA = cD
		goto aW
	}
	goto b
ap:
	aH = a5
	goto aC
an:
	e = S
	h = a0
	T = R
	goto aq
ar:
	cH = h + 1
	if uint32(e) <= uint32(cH) {
		ad = h
		goto g
	}
	x = T + 24
	cI = e
	a6 = cH
	y = h
	s = T
aX:
	cJ = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cJ != 0 {
		goto aY
	}
	a7 = cI
	a8 = y
	cN = s
aZ:
	cO = a6 + 1
	if uint32(cO) < uint32(a7) {
		x = x + 24
		cI = a7
		a6 = cO
		y = a8
		s = cN
		goto aX
	}
	ad = a8
	goto g
aY:
	js = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(s))) = js
	cK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cK
	gd = *(*int32)(unsafe.Add(a, uint32(x+20)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = (cK | ge) << 2
	gf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(cL+gf)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(gh+cL))) = y * 24
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(cM) <= uint32(y) {
		goto w
	}
	if uint32(a6) < uint32(cM) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
w:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = gi
	a8 = y + 1
	cN = s + 24
	goto aZ
as:
	gk = *(*int32)(unsafe.Add(a, uint32(U)))
	if b == gk {
		goto a0
	}
	cU = e
a1:
	cV = U + 12
	bb = cU
	goto at
a0:
	ba = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if uint32(ba) < uint32(e) {
		goto a2
	}
	cS = e
a3:
	if uint32(h) < uint32(ba) {
		goto a4
	}
	cT = e
a5:
	cU = cT
	goto a1
a2:
	cS = ba
	goto a3
a4:
	cT = cS
	goto a5
av:
	bc = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if uint32(bc) < uint32(V) {
		goto a6
	}
	cW = V
a7:
	if uint32(h) < uint32(bc) {
		goto a8
	}
	cX = V
a9:
	W = cX
	goto aw
a6:
	cW = bc
	goto a7
a8:
	cX = cW
	goto a9
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if uint32(bd) < uint32(W) {
		goto ba
	}
	cY = W
bb:
	if uint32(h) < uint32(bd) {
		goto bc
	}
	cZ = W
bd:
	be = cZ
	goto ay
ba:
	cY = bd
	goto bb
bc:
	cZ = cY
	goto bd
aA:
	jt = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(t))) = jt
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c4
	gn = *(*int32)(unsafe.Add(a, uint32(A)+44))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c5 = (c4 | gp) << 2
	gq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(c5+gq)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(gs+c5))) = l * 24
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(c6) <= uint32(l) {
		goto x
	}
	if uint32(X) < uint32(c6) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
x:
	if uint32(X) < uint32(Y) {
		goto be
	}
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	aD = 12
	Z = n + aD
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	c7 = bg * aD
	c8 = n + c7
	bh = c7 - aD
	gu = base.I32_div_u_s(bh, aD)
	c9 = gu & 1
	aa = Y
bf:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if gv == 0 {
		goto y
	}
	if bg == 0 {
		goto bg
	}
	if c9 != 0 {
		aE = n
		goto h
	}
	gw = *(*int32)(unsafe.Add(a, uint32(n)))
	if gw != b {
		aE = Z
		goto h
	}
	gx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if gx != aa {
		aE = Z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	aE = Z
h:
	if uint32(bh) < 12 {
		goto y
	}
	B = aE
bh:
	gy = *(*int32)(unsafe.Add(a, uint32(B)))
	if gy != b {
		goto z
	}
	da = B + 4
	gz = *(*int32)(unsafe.Add(a, uint32(da)))
	if gz != aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = l
z:
	gA = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if gA != b {
		goto A
	}
	db = B + 16
	gB = *(*int32)(unsafe.Add(a, uint32(db)))
	if gB != aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = l
A:
	dc = B + 24
	if dc != c8 {
		B = dc
		goto bh
	}
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bg == 0 {
		goto bi
	}
	bi = aa + 1
	if c9 != 0 {
		bk = n
		aF = o
		goto B
	}
	gC = *(*int32)(unsafe.Add(a, uint32(n)))
	if gC != b {
		bk = Z
		aF = o
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(bj) < uint32(o) {
		goto bj
	}
	dd = o
bk:
	if uint32(bj) < uint32(bi) {
		goto bl
	}
	de = dd
bm:
	bk = Z
	aF = de
B:
	if uint32(bh) < 12 {
		aG = o
		D = aF
		goto i
	}
	ab = aF
	C = bk
bn:
	gD = *(*int32)(unsafe.Add(a, uint32(C)))
	if b == gD {
		goto bo
	}
	ac = ab
bp:
	gE = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if b == gE {
		goto bq
	}
	bn = ac
br:
	dj = C + 24
	if dj != c8 {
		ab = bn
		C = dj
		goto bn
	}
	aG = o
	D = bn
i:
	if uint32(D) <= uint32(X) {
		aa = D
		goto bf
	}
	dl = aG
	dm = D
bs:
	dn = t + 24
	bo = dl
	do = dm
	bp = l + 1
	goto aB
be:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dl = gt
	dm = Y
	goto bs
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = dk
	D = dk
	goto i
bi:
	aG = o
	D = o
	goto i
bj:
	dd = bj
	goto bk
bl:
	de = o
	goto bm
bo:
	bl = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if uint32(bl) < uint32(ab) {
		goto bt
	}
	df = ab
bu:
	if uint32(bl) < uint32(bi) {
		goto bv
	}
	dg = df
bw:
	ac = dg
	goto bp
bt:
	df = bl
	goto bu
bv:
	dg = ab
	goto bw
bq:
	bm = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if uint32(bm) < uint32(ac) {
		goto bx
	}
	dh = ac
by:
	if uint32(bm) < uint32(bi) {
		goto bz
	}
	di = dh
bA:
	bn = di
	goto br
bx:
	dh = bm
	goto by
bz:
	di = ac
	goto bA
aD:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH != b {
		goto C
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gI != S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aH
C:
	dt = E + 12
	goto aE
U:
	G = 0
	goto d
V:
	dy = *(*int32)(unsafe.Add(a, _consts[18]))
	gO = *(*int32)(unsafe.Add(a, uint32(dy)+288))
	dz = 4
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(dy)+288)) = gO + (d<<(uint(dz)%32)|dz-gP<<2)&-8
	G = d
	goto d
r:
	dD = *(*int32)(unsafe.Add(a, _consts[18]))
	gR = *(*int32)(unsafe.Add(a, uint32(dD)+288))
	*(*int32)(unsafe.Add(a, uint32(dD)+288)) = gR + (d*24|4-dA<<2)&-8
	G = d
	goto d
X:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	ae = gS
	dE = G * 24
bB:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ae+8))))
	if gT != 0 {
		goto bC
	}
bD:
	dJ = 24
	dK = dE - dJ
	if dK != 0 {
		ae = ae + dJ
		dE = dK
		goto bB
	}
	goto Y
bC:
	br = ae + 20
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	gU = *(*int32)(unsafe.Add(a, _consts[18]))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+264)))
	if gV == 1 {
		goto bE
	}
	dG = *(*int32)(unsafe.Add(a, _consts[19]))
	g0 = *(*int32)(unsafe.Add(a, uint32(dG)+128))
	if uint32(g0) <= uint32(af) {
		goto bF
	}
bG:
	dH = Fn4243(m, af)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if dH != bs {
		goto bH
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	g4 = Fn4228(m, bs, g3+17)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, _consts[18]))
	g6 = *(*int32)(unsafe.Add(a, uint32(dI)+288))
	*(*int32)(unsafe.Add(a, uint32(dI)+288)) = g4 + g6
j:
	g7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn4204(m, g7)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto bD
bE:
	gW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gX = Fn4228(m, af, gW+17)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, _consts[18]))
	gZ = *(*int32)(unsafe.Add(a, uint32(dF)+288))
	*(*int32)(unsafe.Add(a, uint32(dF)+288)) = gX + gZ
	goto j
bF:
	g1 = *(*int32)(unsafe.Add(a, uint32(dG)+132))
	if uint32(af) < uint32(g1) {
		goto j
	}
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(br))) = dH
	goto j
Z:
	c = l0 + 160
	bt = 0
	ha = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ha == bt {
		goto bI
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d0 = hl << 2
	d1 = 0 - d0
	if d1 != 0 {
		goto bJ
	}
bK:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ah == hn {
		goto bL
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if hu == 0 {
		goto bM
	}
	aL = 0
	d7 = bt
bN:
	bw = aL + ag
	hv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	d8 = (hv | hw) << 2
	hx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(d8+hx)))
	*(*int32)(unsafe.Add(a, uint32(bw+12))) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hz+d8))) = aL
	bx = d7 + 1
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(by) <= uint32(bx) {
		goto bO
	}
	d9 = aL + 24
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bw+32))))
	if hA != 0 {
		aL = d9
		d7 = bx
		goto bN
	}
	f = by
	j = bx
	ai = d9 + ag
bP:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if hB == 0 {
		goto bQ
	}
	ei = *(*int32)(unsafe.Add(a, _consts[20]))
	if ei == 0 {
		bI = f
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, _consts[21]))
	bC = 12
	ej = ei * bC
	ek = ej - bC
	hI = base.I32_div_u_s(ek, bC)
	if hI&1 == 0 {
		goto bR
	}
	eo = aj
	bE = f
bS:
	if uint32(ek) < 12 {
		bI = bE
		goto D
	}
	J = eo
	ak = bE
bT:
	hK = *(*int32)(unsafe.Add(a, uint32(J)))
	if c == hK {
		goto bU
	}
	al = ak
bV:
	hL = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if c == hL {
		goto bW
	}
	bH = al
bX:
	et = J + 24
	if et != aj+ej {
		J = et
		ak = bH
		goto bT
	}
	bI = bH
D:
	eu = j + 1
	if uint32(f) <= uint32(eu) {
		as = j
		goto k
	}
	v = ai
	ev = f
	am = eu
	an = bI
	p = j
	K = ai
bY:
	ew = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if ew != 0 {
		goto bZ
	}
	eQ = v
	bR = ev
	eR = an
	bS = p
b0:
	eS = am + 1
	if uint32(eS) < uint32(bR) {
		v = eQ
		ev = bR
		am = eS
		an = eR
		p = bS
		K = K + 24
		goto bY
	}
	as = bS
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	aQ = as
b1:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if h3 == 0 {
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, _consts[20]))
	if eT == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	bT = 12
	eU = eT * bT
	eV = eU - bT
	h4 = base.I32_div_u_s(eV, bT)
	if h4&1 == 0 {
		goto b2
	}
	eW = P
b3:
	if uint32(eV) < 12 {
		goto c
	}
	Q = eW
b4:
	h7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if h7 != c {
		goto E
	}
	eX = Q + 4
	h8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if h8 != ah {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = aQ
E:
	h9 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if h9 != c {
		goto F
	}
	eY = Q + 16
	ia = *(*int32)(unsafe.Add(a, uint32(eY)))
	if ia != ah {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = aQ
F:
	eZ = Q + 24
	if eZ != eU+P {
		Q = eZ
		goto b4
	}
c:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	k = ib
	goto aa
bI:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hb&8 != 0 {
		goto c
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dM
	hc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dN = hc << 2
	dO = dM - dN
	if dO != 0 {
		goto b5
	}
b6:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dP
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if he == dP {
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if dQ == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, _consts[21]))
	bv = 12
	dR = dQ * bv
	dS = dR - bv
	hf = base.I32_div_u_s(dS, bv)
	dT = (hf + 1) & 3
	if dT != 0 {
		goto b7
	}
	dY = bu
b8:
	if uint32(dS) < 36 {
		goto c
	}
	i = dY
b9:
	hh = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == hh {
		goto ca
	}
cb:
	hi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if c == hi {
		goto cc
	}
cd:
	hj = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if c == hj {
		goto ce
	}
cf:
	hk = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if c == hk {
		goto cg
	}
ch:
	dZ = i + 48
	if dZ != dR+bu {
		i = dZ
		goto b9
	}
	goto c
b5:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryFill(m, hd+dN, int32(255), dO)
	goto b6
b7:
	aJ = bu
	dU = dT * 12
ci:
	hg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if c == hg {
		goto cj
	}
ck:
	dV = 12
	dW = aJ + dV
	dX = dU - dV
	if dX != 0 {
		aJ = dW
		dU = dX
		goto ci
	}
	dY = dW
	goto b8
cj:
	*(*int32)(unsafe.Add(a, uint32(aJ+4))) = 0
	goto ck
ca:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = 0
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 0
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(i+40))) = 0
	goto ch
bJ:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryFill(m, hm+d0, int32(255), d1)
	goto bK
bL:
	d2 = 0
	aK = d2
	d3 = d2
cl:
	d4 = aK + ag
	ho = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(d4+16)))
	d5 = (ho | hp) << 2
	hq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hr = *(*int32)(unsafe.Add(a, uint32(d5+hq)))
	*(*int32)(unsafe.Add(a, uint32(d4+12))) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hs+d5))) = aK
	d6 = d3 + 1
	ht = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d6) < uint32(ht) {
		aK = aK + 24
		d3 = d6
		goto cl
	}
	goto c
bO:
	aQ = by
	goto b1
bM:
	f = ah
	j = bt
	ai = ag
	goto bP
bQ:
	ea = j + 1
	if uint32(f) <= uint32(ea) {
		as = j
		goto k
	}
	H = ai + 24
	eb = f
	bz = ea
	I = j
	u = ai
cm:
	ec = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ec != 0 {
		goto cn
	}
	bA = eb
	bB = I
	eg = u
co:
	eh = bz + 1
	if uint32(eh) < uint32(bA) {
		H = H + 24
		eb = bA
		bz = eh
		I = bB
		u = eg
		goto cm
	}
	as = bB
	goto k
cn:
	ju = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ec
	*(*int64)(unsafe.Add(a, uint32(u))) = ju
	ed = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ed
	hC = *(*int32)(unsafe.Add(a, uint32(H+20)))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ee = (ed | hD) << 2
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(ee+hE)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hG+ee))) = I * 24
	ef = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(ef) <= uint32(I) {
		goto G
	}
	if uint32(bz) < uint32(ef) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
G:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bA = hH
	bB = I + 1
	eg = u + 24
	goto co
bR:
	hJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c == hJ {
		goto cp
	}
	en = f
cq:
	eo = aj + 12
	bE = en
	goto bS
cp:
	bD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if uint32(bD) < uint32(f) {
		goto cr
	}
	el = f
cs:
	if uint32(j) < uint32(bD) {
		goto ct
	}
	em = f
cu:
	en = em
	goto cq
cr:
	el = bD
	goto cs
ct:
	em = el
	goto cu
bU:
	bF = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(bF) < uint32(ak) {
		goto cv
	}
	ep = ak
cw:
	if uint32(j) < uint32(bF) {
		goto cx
	}
	eq = ak
cy:
	al = eq
	goto bV
cv:
	ep = bF
	goto cw
cx:
	eq = ep
	goto cy
bW:
	bG = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if uint32(bG) < uint32(al) {
		goto cz
	}
	er = al
cA:
	if uint32(j) < uint32(bG) {
		goto cB
	}
	es = al
cC:
	bH = es
	goto bX
cz:
	er = bG
	goto cA
cB:
	es = er
	goto cC
bZ:
	jv = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(v))) = jv
	ex = *(*int32)(unsafe.Add(a, uint32(K)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ex
	hM = *(*int32)(unsafe.Add(a, uint32(K)+44))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ey = (ex | hN) << 2
	hO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(ey+hO)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hQ+ey))) = p * 24
	ez = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(ez) <= uint32(p) {
		goto H
	}
	if uint32(am) < uint32(ez) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
H:
	if uint32(am) < uint32(an) {
		goto cD
	}
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	aM = 12
	ao = q + aM
	bJ = *(*int32)(unsafe.Add(a, _consts[20]))
	eA = bJ * aM
	eB = q + eA
	bK = eA - aM
	hS = base.I32_div_u_s(bK, aM)
	eC = hS & 1
	ap = an
cE:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if hT == 0 {
		goto I
	}
	if bJ == 0 {
		goto cF
	}
	if eC != 0 {
		aN = q
		goto l
	}
	hU = *(*int32)(unsafe.Add(a, uint32(q)))
	if hU != c {
		aN = ao
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if hV != ap {
		aN = ao
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	aN = ao
l:
	if uint32(bK) < 12 {
		goto I
	}
	L = aN
cG:
	hW = *(*int32)(unsafe.Add(a, uint32(L)))
	if hW != c {
		goto J
	}
	eD = L + 4
	hX = *(*int32)(unsafe.Add(a, uint32(eD)))
	if hX != ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = p
J:
	hY = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if hY != c {
		goto K
	}
	eE = L + 16
	hZ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if hZ != ap {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = p
K:
	eF = L + 24
	if eF != eB {
		L = eF
		goto cG
	}
I:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bJ == 0 {
		goto cH
	}
	bL = ap + 1
	if eC != 0 {
		bN = q
		aO = r
		goto L
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if h0 != c {
		bN = ao
		aO = r
		goto L
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(bM) < uint32(r) {
		goto cI
	}
	eG = r
cJ:
	if uint32(bM) < uint32(bL) {
		goto cK
	}
	eH = eG
cL:
	bN = ao
	aO = eH
L:
	if uint32(bK) < 12 {
		aP = r
		O = aO
		goto m
	}
	aq = aO
	N = bN
cM:
	h1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if c == h1 {
		goto cN
	}
	ar = aq
cO:
	h2 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if c == h2 {
		goto cP
	}
	bQ = ar
cQ:
	eM = N + 24
	if eM != eB {
		aq = bQ
		N = eM
		goto cM
	}
	aP = r
	O = bQ
m:
	if uint32(O) <= uint32(am) {
		ap = O
		goto cE
	}
	eO = aP
	eP = O
cR:
	eQ = v + 24
	bR = eO
	eR = eP
	bS = p + 1
	goto b0
cD:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eO = hR
	eP = an
	goto cR
cF:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = eN
	O = eN
	goto m
cH:
	aP = r
	O = r
	goto m
cI:
	eG = bM
	goto cJ
cK:
	eH = r
	goto cL
cN:
	bO = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if uint32(bO) < uint32(aq) {
		goto cS
	}
	eI = aq
cT:
	if uint32(bO) < uint32(bL) {
		goto cU
	}
	eJ = eI
cV:
	ar = eJ
	goto cO
cS:
	eI = bO
	goto cT
cU:
	eJ = aq
	goto cV
cP:
	bP = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if uint32(bP) < uint32(ar) {
		goto cW
	}
	eK = ar
cX:
	if uint32(bP) < uint32(bL) {
		goto cY
	}
	eL = eK
cZ:
	bQ = eL
	goto cQ
cW:
	eK = bP
	goto cX
cY:
	eL = ar
	goto cZ
b2:
	h5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if h5 != c {
		goto M
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if h6 != ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aQ
M:
	eW = P + 12
	goto b3
ab:
	e1 = *(*int32)(unsafe.Add(a, _consts[18]))
	ic = *(*int32)(unsafe.Add(a, uint32(e1)+288))
	e2 = 4
	id = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(e1)+288)) = ic + (k<<(uint(e2)%32)|e2-id<<2)&-8
	goto e
s:
	e6 = *(*int32)(unsafe.Add(a, _consts[18]))
	ig = *(*int32)(unsafe.Add(a, uint32(e6)+288))
	*(*int32)(unsafe.Add(a, uint32(e6)+288)) = ig + (k*24|4-e3<<2)&-8
	goto e
ad:
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	at = ih
	e7 = k * 24
c0:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	if ii == 0 {
		goto N
	}
	bU = at + 20
	au = *(*int32)(unsafe.Add(a, uint32(bU)))
	ij = *(*int32)(unsafe.Add(a, _consts[18]))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+264)))
	if ik == 1 {
		goto c1
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[19]))
	ip = *(*int32)(unsafe.Add(a, uint32(e9)+128))
	if uint32(ip) <= uint32(au) {
		goto c2
	}
c3:
	fa = Fn4243(m, au)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if fa != bV {
		goto c4
	}
	is = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	it = Fn4228(m, bV, is+17)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, _consts[18]))
	iv = *(*int32)(unsafe.Add(a, uint32(fb)+288))
	*(*int32)(unsafe.Add(a, uint32(fb)+288)) = it + iv
n:
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	fc = Fn11333(m, 25545976, base.I32_rotl(aS, int32(29)))
	a = m.M
	if fc == 0 {
		goto c5
	}
	iw = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = iw
c6:
	if fd != 0 {
		goto N
	}
	Fn4236(m, aS, aS)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, _consts[18]))
	iy = *(*int32)(unsafe.Add(a, uint32(fe)+288))
	*(*int32)(unsafe.Add(a, uint32(fe)+288)) = iy + 160
	Fn4209(m, aS)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
N:
	ff = 24
	fg = e7 - ff
	if fg != 0 {
		at = at + ff
		e7 = fg
		goto c0
	}
	goto ae
c1:
	il = *(*int32)(unsafe.Add(a, uint32(au)+12))
	im = Fn4228(m, au, il+17)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[18]))
	io = *(*int32)(unsafe.Add(a, uint32(e8)+288))
	*(*int32)(unsafe.Add(a, uint32(e8)+288)) = im + io
	goto n
c2:
	iq = *(*int32)(unsafe.Add(a, uint32(e9)+132))
	if uint32(au) < uint32(iq) {
		goto n
	}
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(bU))) = fa
	goto n
c5:
	fd = 0
	goto c6
af:
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	fh = aT
	aU = iC
	fi = bW
	fj = bX
c7:
	*(*int32)(unsafe.Add(a, uint32(fh)+288)) = fj + 16
	iD = *(*int32)(unsafe.Add(a, uint32(aU)))
	fk = *(*int32)(unsafe.Add(a, uint32(iD)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	iF = Fn4228(m, fk, iE+17)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, _consts[18]))
	iH = *(*int32)(unsafe.Add(a, uint32(fl)+288))
	*(*int32)(unsafe.Add(a, uint32(fl)+288)) = iF + iH
	iI = *(*int32)(unsafe.Add(a, uint32(aU)))
	fm = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	iK = Fn4228(m, fm, iJ+17)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[18]))
	iM = *(*int32)(unsafe.Add(a, uint32(aV)+288))
	bY = iK + iM
	*(*int32)(unsafe.Add(a, uint32(aV)+288)) = bY
	fn = fi - 1
	if fn != 0 {
		fh = aV
		aU = aU + 4
		fi = fn
		fj = bY
		goto c7
	}
	bZ = aV
	fo = bY
	goto ag
ah:
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	b1 = bZ
	w = iN
	fp = b0
c8:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+264)))
	if iO == 1 {
		goto c9
	}
	fq = *(*int32)(unsafe.Add(a, _consts[19]))
	iT = *(*int32)(unsafe.Add(a, uint32(fq)+128))
	if uint32(iT) <= uint32(av) {
		goto da
	}
db:
	fr = Fn4243(m, av)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if fr != b3 {
		goto dc
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	iY = Fn4228(m, b3, iX+17)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[18]))
	i0 = *(*int32)(unsafe.Add(a, uint32(b4)+288))
	*(*int32)(unsafe.Add(a, uint32(b4)+288)) = iY + i0
	aw = b4
o:
	b5 = w + 4
	ax = *(*int32)(unsafe.Add(a, uint32(b5)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+264)))
	if i1 == 1 {
		goto dd
	}
	fs = *(*int32)(unsafe.Add(a, _consts[19]))
	i6 = *(*int32)(unsafe.Add(a, uint32(fs)+128))
	if uint32(i6) <= uint32(ax) {
		goto de
	}
df:
	ft = Fn4243(m, ax)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ft != b7 {
		goto dg
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	jb = Fn4228(m, b7, ja+17)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[18]))
	jd = *(*int32)(unsafe.Add(a, uint32(b8)+288))
	*(*int32)(unsafe.Add(a, uint32(b8)+288)) = jb + jd
	ay = b8
p:
	b9 = w + 8
	az = *(*int32)(unsafe.Add(a, uint32(b9)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+264)))
	if je == 1 {
		goto dh
	}
	fu = *(*int32)(unsafe.Add(a, _consts[19]))
	jj = *(*int32)(unsafe.Add(a, uint32(fu)+128))
	if uint32(jj) <= uint32(az) {
		goto di
	}
dj:
	fv = Fn4243(m, az)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if fv != cb {
		goto dk
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	jo = Fn4228(m, cb, jn+17)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[18]))
	jq = *(*int32)(unsafe.Add(a, uint32(cc)+288))
	*(*int32)(unsafe.Add(a, uint32(cc)+288)) = jo + jq
	aW = cc
q:
	fw = fp - 1
	if fw != 0 {
		b1 = aW
		w = w + 16
		fp = fw
		goto c8
	}
	goto ai
c9:
	iP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	iQ = Fn4228(m, av, iP+17)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[18]))
	iS = *(*int32)(unsafe.Add(a, uint32(b2)+288))
	*(*int32)(unsafe.Add(a, uint32(b2)+288)) = iQ + iS
	aw = b2
	goto o
da:
	iU = *(*int32)(unsafe.Add(a, uint32(fq)+132))
	if uint32(av) < uint32(iU) {
		aw = b1
		goto o
	}
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(w))) = fr
	iW = *(*int32)(unsafe.Add(a, _consts[18]))
	aw = iW
	goto o
dd:
	i2 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	i3 = Fn4228(m, ax, i2+17)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[18]))
	i5 = *(*int32)(unsafe.Add(a, uint32(b6)+288))
	*(*int32)(unsafe.Add(a, uint32(b6)+288)) = i3 + i5
	ay = b6
	goto p
de:
	i7 = *(*int32)(unsafe.Add(a, uint32(fs)+132))
	if uint32(ax) < uint32(i7) {
		ay = aw
		goto p
	}
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(b5))) = ft
	i9 = *(*int32)(unsafe.Add(a, _consts[18]))
	ay = i9
	goto p
dh:
	jf = *(*int32)(unsafe.Add(a, uint32(az)+12))
	jg = Fn4228(m, az, jf+17)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[18]))
	ji = *(*int32)(unsafe.Add(a, uint32(ca)+288))
	*(*int32)(unsafe.Add(a, uint32(ca)+288)) = jg + ji
	aW = ca
	goto q
di:
	jk = *(*int32)(unsafe.Add(a, uint32(fu)+132))
	if uint32(az) < uint32(jk) {
		aW = ay
		goto q
	}
	goto dj
dk:
	*(*int32)(unsafe.Add(a, uint32(b9))) = fv
	jm = *(*int32)(unsafe.Add(a, _consts[18]))
	aW = jm
	goto q
}
func Fn4371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b2, b, b3, n, b4, b5, H, aa, b6, aI, b7, b8, v, b9, I int32
	var ca, cb, D, aJ, J, ab, cc, aK, cd, ce, aL, K, aM, cf, w, x int32
	var aN, cg, ac, aO, aP, ch, aQ, ci, aR, aS, aT, L, aU, N, aV, aW int32
	var aX, aY, aZ, a0, i, j, a1, a2, a3, a4, a5, a6, a7, a8, cj, a9 int32
	var ba, bb, ad, O, bc, y, ck, cl, cm, bd, ae, cn, af, co, be, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, ag, bf, cz, cA, cB, cC, cD int32
	var ah, cE, bg, cF, cG, cH, P, cI, cJ, cK, cL, cM, cN, bh, cO, cP int32
	var cQ, cR, cS, bi, bj, E, o, F, cT, cU, cV, cW, cX, bk, cY, cZ int32
	var c0, p, q, r, s, ai, bl, bm, bn, c1, c2, c3, G, z, A, aj int32
	var c4, c5, bo, c6, bp, bq, c7, c8, c9, da, Q, db, ak, R, e, f int32
	var dc, dd, d, br, al, S, de, am, B, bs, an, bt, ao, bu, ap, bv int32
	var bw, bx, aq, df, by, ar, bz, bA, T, dg, t, dh, di, dj, bB, as int32
	var U, dk, at, C, bC, au, bD, av, bE, aw, bF, bG, bH, ax, dl, bI int32
	var ay, bJ, bK, V, dm, u, dn, do, dp, dq, dr, ds, dt, du, dv, bL int32
	var dw, bM, bN, dx, dy, az, aA, dz, bO, aB, bP, W, X, dA, bQ, dB int32
	var dC, bR, aC, bS, aD, g, dD, aE, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var bT, bU, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, bV, dX, dY int32
	var dZ, h, k, bW, d0, Y, bX, d1, d2, d3, bY, d4, Z, d5, d6, aF int32
	var d7, d8, aG, d9, ea, bZ, eb, aH, b0, ec, b1, ed, ee, ef, eg, eh int32
	var ei, ej, ek, l int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	_, _, _, _, _, _, _, _, _ = di, do, dq, dx, dI, dM, dP, dS, dY
	c = 0
	b2 = m.G0
	b = b2 - 32
	m.G0 = b
	if l2 == c {
		goto y
	}
	n = l2
z:
	b4 = Fn4372(m, l0, l3, l4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		l = c
		goto b
	}
	H = n & 15
	switch H - 1 {
	case 0:
		goto A
	default:
	case 5:
		goto B
	case 6:
		goto C
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	ct = cs | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(ct)
	switch H - 1 {
	case 0, 5, 6:
		goto n
	default:
	case 4:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	}
	if l5 == 0 {
		goto H
	}
	cx = Fn11261(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cx
	ai = 0
	bl = c
	bm = c
	bn = c
I:
	Fn4373(m, l0, l5, ai, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if c2 != 6 {
		goto J
	}
K:
	G = ai + 1
	z = bl
	A = bm
	aj = bn
o:
	if n&527 == 520 {
		goto L
	}
	Q = G
M:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q < db {
		goto N
	}
	Y = c
O:
	switch H - 8 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
h:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	ef = ee & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(ef)
	l = 1
b:
	m.G0 = b + 32
	return l
y:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = b3
	goto z
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
C:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if O == -1 {
		goto R
	}
	bc = O
S:
	if n&96 != 0 {
		goto T
	}
	y = O
U:
	if y < 0 {
		goto V
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cl <= y {
		goto W
	}
	bd = n & -16
	if bd != 32 {
		goto p
	}
	if O == -1 {
		ae = 1
		goto q
	}
	if y == 0 {
		goto p
	}
	ae = 0
q:
	Fn4373(m, l0, l1, ae, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	af = 1
	if l5 == 0 {
		l = af
		goto b
	}
	if bd == 32 {
		goto X
	}
Y:
	be = 0
Z:
	Fn4373(m, l0, l5, be, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if cq == 6 {
		l = af
		goto b
	}
	Fn11647(m, l5)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	l = af
	goto b
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aa != 0 {
		goto aa
	}
	aI = *(*int32)(unsafe.Add(a, _consts[22]))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	v = Fn9490(m, (b7-int32(uint32(b8^-1)>>30)&1)<<4+56)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = l0
	I = v + 8
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn11602(m, I, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[22]))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aJ
	J = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if J == aJ {
		goto k
	}
	ab = v + 40
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(D)+19)))
	if cc&2 == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+176))
	if aK == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, _consts[23]))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+aK)))
	aL = ce
ab:
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = K + J<<4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cf != 1 {
		goto ac
	}
	aT = J & 3
	if aT != 0 {
		goto ad
	}
	aZ = ab
	a0 = K
ae:
	if uint32((J-1)&268435455) < 3 {
		goto k
	}
	i = aZ
	j = a0
af:
	en = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = eo
	a1 = 24
	ep = *(*int64)(unsafe.Add(a, uint32(j+a1)))
	*(*int64)(unsafe.Add(a, uint32(i+a1))) = ep
	a2 = 16
	eq = *(*int64)(unsafe.Add(a, uint32(j+a2)))
	*(*int64)(unsafe.Add(a, uint32(i+a2))) = eq
	a3 = 40
	er = *(*int64)(unsafe.Add(a, uint32(j+a3)))
	*(*int64)(unsafe.Add(a, uint32(i+a3))) = er
	a4 = 32
	es = *(*int64)(unsafe.Add(a, uint32(j+a4)))
	*(*int64)(unsafe.Add(a, uint32(i+a4))) = es
	a5 = 48
	et = *(*int64)(unsafe.Add(a, uint32(j+a5)))
	*(*int64)(unsafe.Add(a, uint32(i+a5))) = et
	a6 = 56
	eu = *(*int64)(unsafe.Add(a, uint32(j+a6)))
	*(*int64)(unsafe.Add(a, uint32(i+a6))) = eu
	a7 = -64
	a8 = j - a7
	if a8 != aM {
		i = i - a7
		j = a8
		goto af
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cj + a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ba - a9
	bb = ba
	ad = I
ag:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bb
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	l = 1
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	l = 1
	goto b
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	bb = b6 + 1
	ad = aa
	goto ag
r:
	aL = D + 32
	goto ab
ac:
	w = ab
	x = K
ah:
	aN = 4
	cg = *(*int32)(unsafe.Add(a, uint32(x+aN)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = 8
	aP = *(*int32)(unsafe.Add(a, uint32(x+aO)))
	*(*int32)(unsafe.Add(a, uint32(w+aO))) = aP
	*(*int32)(unsafe.Add(a, uint32(w+aN))) = cg
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	if aP&65280 != 0 {
		goto ai
	}
aj:
	aQ = 12
	ci = *(*int32)(unsafe.Add(a, uint32(x+aQ)))
	*(*int32)(unsafe.Add(a, uint32(w+aQ))) = ci
	aR = 16
	aS = x + aR
	if aS != aM {
		w = w + aR
		x = aS
		goto ah
	}
	goto k
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch + 1
	goto aj
ad:
	L = ab
	aU = aT
	N = K
ak:
	el = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(L))) = em
	aV = 16
	aW = L + aV
	aX = N + aV
	aY = aU - 1
	if aY != 0 {
		L = aW
		aU = aY
		N = aX
		goto ak
	}
	aZ = aW
	a0 = aX
	goto ae
R:
	bc = 1
	goto S
T:
	y = bc
	goto U
V:
	Fn11882(m, 9212438, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	l = c
	goto b
W:
	Fn11882(m, 8418608, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	l = c
	goto b
p:
	ae = y
	goto q
X:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < co {
		be = y
		goto Z
	}
	goto Y
d:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	ek = ej & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(ek)
	l = c
	goto b
l:
	Fn11805(m, l1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto d
e:
	if l5 == 0 {
		G = p
		z = q
		A = r
		aj = s
		goto o
	}
	ai = p
	bl = q
	bm = r
	bn = s
	goto I
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n&512 != 0 {
		goto al
	}
	cW = Fn9574(m, l1, o)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if bk == 0 {
		p = E
		q = o
		r = c
		s = F
		goto e
	}
	if n&256 == 0 {
		p = E
		q = o
		r = c
		s = F
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = Fn4374(m, bk, F, cY)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		goto l
	}
	p = E
	q = o
	r = c
	s = F
	goto e
t:
	p = bi
	q = c
	r = bj
	s = c
	goto e
D:
	cR = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn9576(m, l1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	p = 0
	q = cR
	r = c
	s = c
	goto e
G:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cL == 0 {
		goto am
	}
	bh = 0
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cP = Fn9493(m, 16, cO, bh)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bi = bh
	bj = cP
	goto t
F:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if P == 0 {
		goto an
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	bi = 0
	bj = c
	goto t
E:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n&128 != 0 {
		goto ao
	}
	if ag != 0 {
		E = 0
		o = ag
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4331(m, cG, l0, 9210829, 8931759)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
H:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cv = Fn11264(m, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cv
	G = 0
	z = c
	A = c
	aj = c
	goto o
ao:
	bf = 0
	Fn4373(m, l0, b+16, bf, bf)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cA == 6 {
		goto ap
	}
	ah = ag
aq:
	cE = *(*int32)(unsafe.Add(a, _consts[24]))
	if ah != 0 {
		goto ar
	}
	bg = cE
as:
	Fn11805(m, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	E = 1
	o = bg
	goto s
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cC = Fn10044(m, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ah = cC
	goto aq
ar:
	bg = ah
	goto as
an:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4331(m, cI, l0, 9210829, 9224993)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto d
am:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4331(m, cM, l0, 9210829, 8932121)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto d
al:
	cT = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if cT != 0 {
		p = E
		q = o
		r = c
		s = F
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4331(m, cU, l0, 9210829, 8513547)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto d
J:
	Fn11647(m, l5)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto K
at:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4331(m, eg, l0, 9210829, 8513547)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto l
L:
	Fn4373(m, l0, b+16, G, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c5 == 6 {
		goto au
	}
	bp = 9357320
	bq = 0
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+268))
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, z, bp, bq, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c8 == -1 {
		goto at
	}
	Q = G + 1
	goto M
au:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = bo + 16
	bq = c6
	goto av
N:
	ak = Q * 12
	R = Q
	e = c
	f = c
aw:
	Fn4373(m, l0, b+16, R, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(dd+ak)))
	switch H - 1 {
	case 0, 5, 6:
		goto n
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	case 4, 7, 8:
		goto az
	case 9:
		goto aA
	case 10:
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < as {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as <= 47 {
		goto aC
	}
aD:
	at = d + 16
	C = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = base.B2i32(bC == 45)
	bD = at + au
	av = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	if base.B2i32(av == 48)&base.B2i32(2 <= uint32(U)) != 0 {
		u = C
		goto f
	}
	bE = U - au
	if 10 < bE {
		u = C
		goto f
	}
	if base.B2i32(bE == 10)&base.B2i32(51 <= av) != 0 {
		u = C
		goto f
	}
	aw = av - 48
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if bC == 45 {
		goto aE
	}
	bF = 1
aF:
	if U != bF {
		goto aG
	}
	V = aw
aH:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dm == 45 {
		goto aI
	}
	if V < 0 {
		u = C
		goto f
	}
aJ:
	u = 1
f:
	if u == 0 {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	do = Fn11310(m, bB, dn, b+16)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = Fn11304(m, ds, R, b+16)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		h = e
		k = f
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if dv == 0 {
		h = e
		k = f
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dw + 1
	h = e
	k = f
c:
	bW = R + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bW < d0 {
		ak = ak + 12
		R = bW
		e = h
		f = k
		goto aw
	}
	Y = h
	goto O
j:
	dY = Fn11293(m, br, d, b+16)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	h = e
	k = f
	goto c
aA:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bV = A + e<<4
	dX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = dX
	*(*int64)(unsafe.Add(a, uint32(bV))) = ev
	h = e + 1
	k = f
	goto c
az:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9650(m, z, dU, d, b+16)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	h = e
	k = f
	goto c
ay:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = Fn11309(m, dR, b+16)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	h = e
	k = f
	goto c
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 0 {
		goto aL
	}
	az = bN
aM:
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aA+(dz|az)<<2)))
	if bO == -1 {
		goto aN
	}
	aB = bO + aA
	bP = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if bP == d {
		aD = aB
		goto u
	}
	W = aB
	X = bP
aO:
	dA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if dA != az {
		goto m
	}
	if X == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bQ != dB {
		goto m
	}
	dC = Fn28009(m, X+16, d+16, bQ)
	a = m.M
	if dC == 0 {
		aD = W
		goto u
	}
m:
	bR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bR == -1 {
		goto aP
	}
	aC = bR + aA
	bS = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bS != d {
		W = aC
		X = bS
		goto aO
	}
	aD = aC
u:
	g = aD
v:
	if g != 0 {
		goto aQ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = Fn11293(m, dO, d, b+16)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	h = e
	k = f
	goto c
ax:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < al {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if al <= 47 {
		goto aR
	}
aS:
	am = d + 16
	B = 0
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = base.B2i32(bs == 45)
	bt = am + an
	ao = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	if base.B2i32(ao == 48)&base.B2i32(2 <= uint32(S)) != 0 {
		t = B
		goto g
	}
	bu = S - an
	if 10 < bu {
		t = B
		goto g
	}
	if base.B2i32(bu == 10)&base.B2i32(51 <= ao) != 0 {
		t = B
		goto g
	}
	ap = ao - 48
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if bs == 45 {
		goto aT
	}
	bv = 1
aU:
	if S != bv {
		goto aV
	}
	T = ap
aW:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if dg == 45 {
		goto aX
	}
	if T < 0 {
		t = B
		goto g
	}
aY:
	t = 1
g:
	if t == 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	di = Fn11310(m, br, dh, b+16)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	h = e
	k = f
	goto c
aR:
	if al != 45 {
		goto j
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((de-58)&255) < 246 {
		goto j
	}
	goto aS
aT:
	bv = 2
	goto aU
aV:
	bw = an ^ -1 + S
	bx = ap
	aq = bt + 1
aZ:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	by = (df - 48) & 255
	if 9 < uint32(by) {
		t = B
		goto g
	}
	ar = bx*10 + by
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	bz = 1
	bA = bw - bz
	if bA != 0 {
		bw = bA
		bx = ar
		aq = aq + bz
		goto aZ
	}
	T = ar
	goto aW
aX:
	if T-1 < 0 {
		t = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0 - T
	goto aY
i:
	dq = Fn11293(m, bB, d, b+16)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aK
aC:
	if as != 45 {
		goto i
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((dk-58)&255) < 246 {
		goto i
	}
	goto aD
aE:
	bF = 2
	goto aF
aG:
	bG = au ^ -1 + U
	bH = aw
	ax = bD + 1
a0:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bI = (dl - 48) & 255
	if 9 < uint32(bI) {
		u = C
		goto f
	}
	ay = bH*10 + bI
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	bJ = 1
	bK = bG - bJ
	if bK != 0 {
		bG = bK
		bH = ay
		ax = ax + bJ
		goto a0
	}
	V = ay
	goto aH
aI:
	if V-1 < 0 {
		u = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0 - V
	goto aJ
aL:
	dx = Fn11774(m, d)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = dy
	goto aM
aN:
	g = 0
	goto v
aP:
	g = 0
	goto v
aQ:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dD != 7 {
		goto a1
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = dL
	bU = dK
a2:
	dM = Fn11309(m, bT, b+16)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	h = e
	k = bU
	goto c
a1:
	aE = Fn11261(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = dF
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	dI = Fn11309(m, aE, b)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bT = aE
	bU = f
	goto a2
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+6)))
	if d4&4 == 0 {
		aG = bY
		goto w
	}
	Z = Fn9474(m)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryCopy(m, Z, d6, int32(156))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if d7&64 != 0 {
		aG = Z
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8 + 1
	aG = Z
w:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bZ = 0
	Fn10039(m, aG, d9, ea, l1, Y, A, bZ, bZ)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if Y != 0 {
		goto a3
	}
x:
	Fn9443(m, A)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto h
P:
	bX = *(*int32)(unsafe.Add(a, uint32(z)+188))
	if bX == 0 {
		goto h
	}
	if n&768 != 0 {
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = Fn4374(m, bX, aj, d1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		goto h
	}
	goto l
a3:
	aH = A
	b0 = Y
a4:
	Fn11805(m, aH)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b1 = b0 - 1
	if b1 != 0 {
		aH = aH + 16
		b0 = b1
		goto a4
	}
	goto x
	goto x
}
func Fn5427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, b, r, a2, cR, I, cS, cT, a3, a4, cU, J, z, K, a5, a6 int32
	var a7, L, N, O, P, cV, H, a8, cW, a9, o, i, p, j, ba, k int32
	var n, l, cX, cY, s, bb, bc, bd, Q, be, R, S, bf, cZ, bg, c0 int32
	var bh, T, bi, U, c1, bj, c2, c3, V, bk, bl, W, X, bm, c4, bn int32
	var c5, bo, Y, bp, Z, c6, aa, ab, bq, ac, ad, br, c7, bs, c8, bt int32
	var ae, bu, af, c9, bv, da, A, db, dc, dd, de, df, dg, ag, ah, bw int32
	var ai, aj, bx, dh, by, di, bz, ak, bA, al, dj, bB, bC, bD, am, an int32
	var bE, dk, bF, dl, bG, ao, bH, ap, dm, dn, bI, do, bJ, dp, aq, bK int32
	var bL, bM, ar, as, bN, dq, bO, dr, bP, at, bQ, au, bR, ds, av, aw int32
	var bS, bT, ax, ay, bU, dt, bV, du, bW, az, bX, aA, bY, dv, aB, aC int32
	var bZ, b0, aD, aE, b1, dw, b2, dx, b3, aF, b4, aG, b5, dy, aH, aI int32
	var b6, b7, aJ, aK, b8, dz, b9, dA, ca, aL, cb, aM, cc, dB, aN, aO int32
	var cd, ce, aP, aQ, cf, dC, cg, dD, ch, aR, ci, aS, cj, dE, ck, cl int32
	var cm, cn, aT, aU, co, dF, cp, dG, cq, aV, cr, aW, c, d, e, f int32
	var g, h, cs, dH, ct, dI, B, C, D, E, F, cu, dJ, aX, cv, dK int32
	var cw, dL, aY, cx, cy, cz, cA, t, u, v, w, x, y, cB, aZ, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, a0, cK, d2, d3, G, cL, cM, d4, d5 int32
	var cN, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, cO, eh, cP, ei int32
	var ej, ek, a1 int32
	var el, em, cQ float64
	q = 0
	b = m.G0
	r = b + -64
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2&-2 != 2 {
		goto z
	}
	I = l0 + 48
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cS == 6 {
		goto A
	}
	a3 = 1
	a4 = Fn9547(m, I, a3)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if a4 != 0 {
		J = a4
		goto h
	}
	L = I
	N = a3
	O = 4
	P = 9
i:
	Fn9530(m, P, N, 0, O, L)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a1 = -1
j:
	m.G0 = r - -64
	return a1
c:
	cB = int32(uint32(u) >> 8)
	aZ = 255
	cC = int32(uint32(u) >> 16)
	cD = 0
	if cD < w {
		goto B
	}
	cE = cD
C:
	if t != 0 {
		goto D
	}
	cF = 0
E:
	cG = 0
	if cG < x {
		goto F
	}
	cH = cG
G:
	if y <= 0 {
		goto H
	}
	cI = 3
I:
	cJ = cB&aZ + u&aZ + cC&aZ + cE + cF + cH + cI
	if v&-3 != 1 {
		goto J
	}
	Fn5445(m, b+-16, cJ+2, 9078118, 4)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn5486(m, b+-16, J, l1, l4)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	switch v - 1 {
	case 0:
		goto K
	case 1:
		goto k
	default:
	}
	Fn5446(m, b+-16, 9113931, 3)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn5483(m, b+-16, z, l1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
e:
	if cC&1 != 0 {
		goto L
	}
M:
	if 0 < y {
		goto N
	}
O:
	if 0 < x {
		goto P
	}
Q:
	if t != 0 {
		goto R
	}
S:
	if 0 < w {
		goto T
	}
U:
	if u&1 != 0 {
		goto V
	}
W:
	if cB&1 != 0 {
		goto X
	}
Y:
	if t == 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cO&64 != 0 {
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(t)))
	cP = eh - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto d
	}
	if cO&128 != 0 {
		goto Z
	}
	Fn9443(m, t)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
d:
	ej = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(r)+52))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ek
	a1 = 0
	goto j
f:
	cu = 3
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dJ != 7 {
		t = B
		u = C
		v = cu
		w = D
		x = E
		y = F
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if cv != 0 {
		goto aa
	}
ab:
	t = B
	u = C
	v = 1
	w = D
	x = E
	y = F
	goto c
g:
	B = q
	C = q
	D = -1
	E = K
	F = q
	goto f
ac:
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	if H == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if a8 == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)+16))
	a9 = 0
	o = q
	i = q
	p = q
	j = -1
	ba = a8
	k = K
	n = cW
	l = q
ad:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cX&4 != 0 {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	s = cY
	bb = n + 24
af:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bc == 0 {
		c = o
		d = i
		e = p
		f = j
		g = k
		h = l
		goto b
	}
	if s != 0 {
		goto ag
	}
	if bc != 6 {
		c = o
		d = i
		e = p
		f = j
		g = k
		h = l
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bK == 4 {
		goto ah
	}
	av = bK
	aw = aq
ai:
	if av == 6 {
		goto aj
	}
	aB = av
	aC = aw
ak:
	if aB == 3 {
		goto al
	}
	aH = aB
	aI = aC
am:
	if aH == 8 {
		goto an
	}
	aN = aH
	aO = aI
ao:
	if aN == 5 {
		goto ap
	}
	ck = aO
	cl = aN
aq:
	if cl != 10 {
		c = o
		d = i
		e = p
		f = j
		g = k
		h = l
		goto b
	}
	cm = ck + 16
	cn = 9050932
	if cm == cn {
		goto ar
	}
	aT = cm
	aU = cn
	co = 10
as:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[25]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[25]))))
	if cp == cq {
		goto at
	}
	aW = cp - cq
l:
	if aW != 0 {
		c = o
		d = i
		e = p
		f = j
		g = k
		h = l
		goto b
	}
	c = o
	d = i&-16711681 | 65536
	e = p
	f = j
	g = k
	h = l
b:
	cs = ba - 1
	if cs != 0 {
		a9 = s
		o = c
		i = d
		p = e
		j = f
		ba = cs
		k = g
		n = bb
		l = h
		goto ad
	}
	switch e {
	case 0:
		B = c
		C = d
		D = f
		E = g
		F = h
		goto f
	default:
	case 3:
		t = c
		u = d
		v = e
		w = f
		x = g
		y = h
		goto c
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dH == 7 {
		t = c
		u = d
		v = e
		w = f
		x = g
		y = h
		goto c
	}
	ct = 0
	Fn8929(m, ct, 2, 8855294, ct)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	a1 = -1
	goto j
z:
	Fn9529(m, 2, 3)
	a = m.M
	cR = m.ExcPending
	if cR == 0 {
		L = q
		N = q
		O = 0
		P = 1
		goto i
	}
a:
	return 0
h:
	z = l0 - -64
	K = -1
	if a2 == 2 {
		goto g
	}
	a5 = l0 + 80
	a6 = 7
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a7 == a6 {
		goto ac
	}
	if a7 == 1 {
		B = q
		C = q
		D = -1
		E = K
		F = q
		goto f
	}
	L = a5
	N = 3
	O = a6
	P = 9
	goto i
A:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	J = cT
	goto h
ae:
	s = a9
	bb = n + 16
	goto af
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bd == 2 {
		goto au
	}
	V = bd
av:
	if V == 6 {
		goto aw
	}
	aa = V
ax:
	if aa != 9 {
		ag = aa
		goto m
	}
	ab = s + 16
	bq = 9101696
	if ab == bq {
		goto ay
	}
	ac = ab
	ad = bq
	br = 9
az:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[25]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[25]))))
	if bs == bt {
		goto aA
	}
	af = bs - bt
n:
	if af != 0 {
		goto aB
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if c9 != 4 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if bv <= 0 {
		goto o
	}
	c = o
	d = i
	e = p
	f = bv
	g = k
	h = l
	goto b
au:
	Q = s + 16
	be = 9101703
	if Q == be {
		goto aC
	}
	R = Q
	S = be
	bf = 2
aD:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[25]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[25]))))
	if bg == bh {
		goto aE
	}
	U = bg - bh
p:
	if U == 0 {
		goto aF
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	V = c3
	goto av
aC:
	U = 0
	goto p
aG:
	U = 0
	goto p
aE:
	T = 1
	bi = bf - T
	if bi != 0 {
		R = R + T
		S = S + T
		bf = bi
		goto aD
	}
	goto aG
aF:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if c1 != 4 {
		goto aH
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(bj <= 0) {
		c = o
		d = i
		e = p
		f = j
		g = bj
		h = l
		goto b
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	Fn8929(m, 0, 2, 8961628, r)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c = o
	d = i
	e = p
	f = j
	g = k
	h = l
	goto b
m:
	if ag == 5 {
		goto aI
	}
	bB = ag
aJ:
	if bB != 10 {
		c = o
		d = i
		e = p
		f = j
		g = k
		h = l
		goto b
	}
	bC = s + 16
	bD = 9050932
	if bC == bD {
		goto aK
	}
	am = bC
	an = bD
	bE = 10
aL:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[25]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[25]))))
	if bF == bG {
		goto aM
	}
	ap = bF - bG
q:
	if ap != 0 {
		c = o
		d = i
		e = p
		f = j
		g = k
		h = l
		goto b
	}
	dm = Fn11668(m, n)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		goto aN
	}
	bI = 0
aO:
	c = o
	d = i&-16711681 | bI
	e = p
	f = j
	g = k
	h = l
	goto b
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ag = dg
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ab
	Fn8929(m, 0, 2, 8961628, b+-48)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	c = o
	d = i
	e = p
	f = j
	g = k
	h = l
	goto b
aP:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if da == 6 {
		goto aQ
	}
	dd = Fn11655(m, n)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	c = dd
	d = i
	e = p
	f = j
	g = k
	h = l
	goto b
aw:
	bk = s + 16
	bl = 9060150
	if bk == bl {
		goto aR
	}
	W = bk
	X = bl
	bm = 6
aS:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[25]))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[25]))))
	if bn == bo {
		goto aT
	}
	Z = bn - bo
r:
	if Z == 0 {
		goto aP
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aa = c6
	goto ax
aR:
	Z = 0
	goto r
aU:
	Z = 0
	goto r
aT:
	Y = 1
	bp = bm - Y
	if bp != 0 {
		W = W + Y
		X = X + Y
		bm = bp
		goto aS
	}
	goto aU
ay:
	af = 0
	goto n
aV:
	af = 0
	goto n
aA:
	ae = 1
	bu = br - ae
	if bu != 0 {
		ac = ac + ae
		ad = ad + ae
		br = bu
		goto az
	}
	goto aV
aQ:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if db&64 != 0 {
		c = A
		d = i
		e = p
		f = j
		g = k
		h = l
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dc + 1
	c = A
	d = i
	e = p
	f = j
	g = k
	h = l
	goto b
aW:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if do != 4 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bJ <= 0 {
		goto s
	}
	c = o
	d = i
	e = p
	f = j
	g = k
	h = bJ
	goto b
aI:
	ah = s + 16
	bw = 9024139
	if ah == bw {
		goto aX
	}
	ai = ah
	aj = bw
	bx = 5
aY:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[25]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[25]))))
	if by == bz {
		goto aZ
	}
	al = by - bz
t:
	if al == 0 {
		goto aW
	}
	dj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bB = dj
	goto aJ
aX:
	al = 0
	goto t
a0:
	al = 0
	goto t
aZ:
	ak = 1
	bA = bx - ak
	if bA != 0 {
		ai = ai + ak
		aj = aj + ak
		bx = bA
		goto aY
	}
	goto a0
aK:
	ap = 0
	goto q
a1:
	ap = 0
	goto q
aM:
	ao = 1
	bH = bE - ao
	if bH != 0 {
		am = am + ao
		an = an + ao
		bE = bH
		goto aL
	}
	goto a1
aN:
	bI = 65536
	goto aO
s:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = ah
	Fn8929(m, 0, 2, 8961628, b+-32)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	c = o
	d = i
	e = p
	f = j
	g = k
	h = l
	goto b
ah:
	bL = aq + 16
	bM = 9193273
	if bL == bM {
		goto a2
	}
	ar = bL
	as = bM
	bN = 4
a3:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[25]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[25]))))
	if bO == bP {
		goto a4
	}
	au = bO - bP
u:
	if au == 0 {
		goto a5
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	ds = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	av = ds
	aw = bR
	goto ai
a2:
	au = 0
	goto u
a6:
	au = 0
	goto u
a4:
	at = 1
	bQ = bN - at
	if bQ != 0 {
		ar = ar + at
		as = as + at
		bN = bQ
		goto a3
	}
	goto a6
a5:
	c = o
	d = i
	e = 1
	f = j
	g = k
	h = l
	goto b
aj:
	bS = aw + 16
	bT = 9046972
	if bS == bT {
		goto a7
	}
	ax = bS
	ay = bT
	bU = 6
a8:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[25]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[25]))))
	if bV == bW {
		goto a9
	}
	aA = bV - bW
v:
	if aA == 0 {
		goto ba
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	dv = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aB = dv
	aC = bY
	goto ak
a7:
	aA = 0
	goto v
bb:
	aA = 0
	goto v
a9:
	az = 1
	bX = bU - az
	if bX != 0 {
		ax = ax + az
		ay = ay + az
		bU = bX
		goto a8
	}
	goto bb
ba:
	c = o
	d = i
	e = 2
	f = j
	g = k
	h = l
	goto b
al:
	bZ = aC + 16
	b0 = 9113931
	if bZ == b0 {
		goto bc
	}
	aD = bZ
	aE = b0
	b1 = 3
bd:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[25]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[25]))))
	if b2 == b3 {
		goto be
	}
	aG = b2 - b3
w:
	if aG == 0 {
		goto bf
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	dy = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aH = dy
	aI = b5
	goto am
bc:
	aG = 0
	goto w
bg:
	aG = 0
	goto w
be:
	aF = 1
	b4 = b1 - aF
	if b4 != 0 {
		aD = aD + aF
		aE = aE + aF
		b1 = b4
		goto bd
	}
	goto bg
bf:
	c = o
	d = i
	e = 3
	f = j
	g = k
	h = l
	goto b
bh:
	c = o
	d = i&-256 | 1
	e = p
	f = j
	g = k
	h = l
	goto b
bi:
	c = o
	d = i&-65281 | 256
	e = p
	f = j
	g = k
	h = l
	goto b
an:
	b6 = aI + 16
	b7 = 9126651
	if b6 == b7 {
		goto bj
	}
	aJ = b6
	aK = b7
	b8 = 8
bk:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[25]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+uint32(_consts[25]))))
	if b9 == ca {
		goto bl
	}
	aM = b9 - ca
x:
	if aM == 0 {
		goto bi
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	dB = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aN = dB
	aO = cc
	goto ao
bj:
	aM = 0
	goto x
bm:
	aM = 0
	goto x
bl:
	aL = 1
	cb = b8 - aL
	if cb != 0 {
		aJ = aJ + aL
		aK = aK + aL
		b8 = cb
		goto bk
	}
	goto bm
ap:
	cd = aO + 16
	ce = 9090656
	if cd == ce {
		goto bn
	}
	aP = cd
	aQ = ce
	cf = 5
bo:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[25]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[25]))))
	if cg == ch {
		goto bp
	}
	aS = cg - ch
y:
	if aS == 0 {
		goto bh
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	dE = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = cj
	cl = dE
	goto aq
bn:
	aS = 0
	goto y
bq:
	aS = 0
	goto y
bp:
	aR = 1
	ci = cf - aR
	if ci != 0 {
		aP = aP + aR
		aQ = aQ + aR
		cf = ci
		goto bo
	}
	goto bq
ar:
	aW = 0
	goto l
br:
	aW = 0
	goto l
at:
	aV = 1
	cr = co - aV
	if cr != 0 {
		aT = aT + aV
		aU = aU + aV
		co = cr
		goto as
	}
	goto br
aa:
	dK = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	cw = 8
	dL = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	aY = dL + cw
	cx = cv
bs:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cy != 0 {
		goto bt
	}
	cz = 0
bu:
	if cz != 0 {
		t = B
		u = C
		v = cu
		w = D
		x = E
		y = F
		goto c
	}
	cA = cx - 1
	if cA != 0 {
		aY = aY + (dK<<1&cw ^ 24)
		cx = cA
		goto bs
	}
	goto ab
bt:
	cz = base.B2i32(2 <= uint32(cy-4))
	goto bu
B:
	cE = 2
	goto C
D:
	cF = 2
	goto E
F:
	cH = 2
	goto G
H:
	cI = 1
	goto I
k:
	Fn5446(m, b+-16, 9046972, 6)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(z)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+24))
	Fn5481(m, b+-16, d0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	cK = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if cK == 0 {
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	G = d3
	cL = cK
bv:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if cM != 5 {
		goto bw
	}
	em = *(*float64)(unsafe.Add(a, uint32(G)))
	cQ = em
bx:
	Fn5480(m, b+-16, cQ)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
by:
	cN = cL - 1
	if cN != 0 {
		G = G + (d2<<1&8 ^ 24)
		cL = cN
		goto bv
	}
	goto e
J:
	if v == 2 {
		goto bz
	}
	Fn11874(m, 1, 9291263, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+24))
	Fn5445(m, b+-16, cJ+dN+2, 9078118, 4)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn5486(m, b+-16, J, l1, l4)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto k
K:
	Fn5446(m, b+-16, 9193273, 4)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn5426(m, b+-16, dU)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto e
bw:
	if cM == 0 {
		goto by
	}
	el = Fn11654(m, G)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cQ = el
	goto bx
L:
	Fn5446(m, b+-16, 9050932, 10)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto M
N:
	Fn5446(m, b+-16, 9024139, 5)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn5481(m, b+-16, y)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto O
P:
	Fn5446(m, b+-16, 9101703, 2)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn5481(m, b+-16, x)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto Q
R:
	Fn5446(m, b+-16, 9060150, 6)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn5484(m, b+-16, t)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto S
T:
	Fn5446(m, b+-16, 9101696, 9)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn5481(m, b+-16, w)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto U
V:
	Fn5446(m, b+-16, 9090656, 5)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto W
X:
	Fn5446(m, b+-16, 9126651, 8)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto Y
Z:
	Fn28045(m, t)
	a = m.M
	goto d
}
func Fn6170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, bh, b, bi, d, aj, bj, bk, ak, bl, n, bm, o, bn, F, bo int32
	var al, p, bp, am, bq, G, H, an, ao, ap, q, aq, r, ar, br, I int32
	var as, bs, bt, J, at, au, bu, bv, K, bw, bx, by, bz, bA, bB, bC int32
	var s, bD, av, bE, bF, L, aw, ax, bG, bH, N, bI, ay, bJ, bK, bL int32
	var bM, bN, t, bO, bP, bQ, az, bR, aA, aB, bS, bT, bU, bV, aC, bW int32
	var bX, aD, c, O, P, bY, u, bZ, b0, b1, aE, Q, aF, b2, f, aG int32
	var b3, b4, aH, b5, R, i, b6, b7, b8, aI, b9, v, aJ, ca, S, cb int32
	var cc, cd, w, aK, ce, cf, cg, aL, ch, aM, ci, aN, aO, x, cj, ck int32
	var aP, T, U, cl, cm, aQ, cn, co, cp, cq, y, aR, cr, cs, ct, aS int32
	var cu, aT, cv, aU, aV, z, cw, cx, aW, V, W, X, cy, aX, aY, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, j, aZ, cI, a0, cJ, a1, cK, a2 int32
	var Y, A, a3, Z, a4, cL, aa, cM, k, cN, a5, cO, cP, cQ, cR, B int32
	var C, a6, cS, cT, cU, cV, cW, l, cX, a7, D, a8, ab, ac, a9, ad int32
	var cY, ba, cZ, ae, bb, bc, h, af, bd, e, c0, c1, be, c2, ag, c3 int32
	var ah, c4, bf, c5, ai, c6, c7, c8, c9, g int32
	var da, bg int64
	_, _, _, _, _, _, _ = bW, bZ, cd, co, cq, cT, c8
	E = 0
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(bi-16)))
	if d == E {
		goto x
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(n-3) <= 4294967293 {
		goto z
	}
	av = l0 + 48
	bE = Fn9633(m, av, b+32, b+12, b+4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto A
	}
	Fn9628(m, b+12)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if n == 1 {
		goto j
	}
	N = l0 - -64
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bI == 4 {
		goto B
	}
	bJ = Fn9553(m, N, b+8, 2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9530(m, 9, 2, bL, 0, N)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
x:
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	if aj != 0 {
		goto C
	}
D:
	ak = 0
	Fn11878(m, ak, 8491231, ak)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
C:
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bk = *(*int32)(unsafe.Add(a, _consts[27]))
	if bj == bk {
		goto b
	}
	goto D
a:
	return
k:
	O = b + 40
	P = b + 12
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bY != 0 {
		goto E
	}
	u = 0
	bZ = Fn9632(m, b+40, u, u, u, b+12, u)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = b1
F:
	Q = (aE | l2) & 255
	aF = 0
	b2 = m.G0
	f = b2 - 48
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, _consts[24]))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b3 != 1 {
		goto l
	}
	if d == aG {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	aH = 0
	Fn11878(m, aH, 8717698, f)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	g = aH
c:
	m.G0 = f + 48
	if l3 != 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
G:
	bU = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 0 <= bU {
		aD = aA
		c = I
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, _consts[27]))
	aC = 0
	bW = Fn10008(m, bV, aC, 8389976, aC)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
m:
	bS = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn9541(m, bS, aB, 8537330, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA&-25 == 0 {
		goto G
	}
	aB = 3
	goto m
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = bQ + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	Fn9530(m, 3, 1, az, 0, F)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if n&-2 != 2 {
		goto H
	}
	F = l0 + 48
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bo != 8 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	p = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if d != p {
		goto I
	}
	I = al
J:
	as = l0 - -64
	bs = Fn9633(m, as, b+32, b+12, b+4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto K
	}
	Fn9628(m, b+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if n == 2 {
		goto e
	}
	K = l0 + 80
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bw == 4 {
		goto L
	}
	by = Fn9553(m, K, b+8, 3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9530(m, 9, 3, bA, 0, K)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
H:
	Fn9529(m, 2, 3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	o = 0
	Fn9530(m, 1, o, o, o, o)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
I:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bp&1 != 0 {
		goto M
	}
	ap = p
N:
	q = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(q == d)
	if q == d {
		r = aq
		goto f
	}
	if q != 0 {
		ap = q
		goto N
	}
	r = aq
f:
	ar = r
O:
	if ar == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	I = br
	goto J
M:
	am = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if am == 0 {
		goto P
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)+288))
	G = bq
	H = am - 1
Q:
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = base.B2i32(an == d)
	if an == d {
		r = ao
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto Q
	}
	r = ao
	goto f
P:
	ar = 0
	goto O
K:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J != 0 {
		goto R
	}
	at = 9
S:
	if J != 0 {
		goto T
	}
	au = 12
U:
	Fn9530(m, at, 2, J, au, as)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
R:
	at = 2
	goto S
T:
	au = 0
	goto U
L:
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	goto e
z:
	Fn9529(m, 1, 2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	s = 0
	Fn9530(m, 1, s, s, s, s)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L != 0 {
		goto V
	}
	aw = 9
W:
	if L != 0 {
		goto X
	}
	ax = 12
Y:
	Fn9530(m, aw, 1, L, ax, av)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
V:
	aw = 2
	goto W
X:
	ax = 0
	goto Y
o:
	if t&-25 != 0 {
		aB = 2
		goto m
	}
	if uint32(t) < 16 {
		aD = t
		c = 0
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn9541(m, bO, 2, 9055187, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
j:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = bN
	goto o
B:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	t = ay
	goto o
E:
	aE = aD
	goto F
l:
	R = d
p:
	i = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if i == 0 {
		goto Z
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if b6 != 1 {
		R = i
		goto p
	}
	if i == aG {
		R = i
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b7
	aI = 0
	Fn11878(m, aI, 9034461, f+16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	g = aI
	goto c
Z:
	if c != 0 {
		goto aa
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cS&268435539 != 0 {
		goto ab
	}
	cV = Fn9570(m, d)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto g
	}
	l = Fn11606(m, d)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	D = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if D <= 0 {
		g = l
		goto c
	}
	a8 = 4
	ab = D<<2 - a8
	ac = D<<(uint(a8)%32) + l + 28
	a9 = D + 1
	ad = aF
ac:
	*(*int64)(unsafe.Add(a, uint32(ac-4))) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+184))
	ba = *(*int32)(unsafe.Add(a, uint32(cY+ab)))
	if ba != 0 {
		goto ad
	}
	ae = ad
ae:
	bb = 1
	bc = a9 - bb
	if uint32(bb) < uint32(bc) {
		ab = ab - 4
		ac = ac - 16
		a9 = bc
		ad = ae
		goto ac
	}
	h = l
	af = ae
af:
	if af == 0 {
		g = h
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bd | -2147483648
	if Q&1 != 0 {
		goto ag
	}
ah:
	e = Fn9467(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c1
	da = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = da
	bg = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bg
	if base.I32_wrap_i64(bg) == 25639048 {
		goto ai
	}
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ag != 0 {
		goto ak
	}
al:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ah != 0 {
		goto am
	}
an:
	bf = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bf
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c5
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai
	if bf&65280 != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = af
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(Q)
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	c8 = Fn11307(m, 25638692, c7, f+32)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	g = h
	goto c
g:
	g = 0
	goto c
aa:
	v = c
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aJ == 0 {
		goto q
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+10)))
	if ca == 0 {
		goto q
	}
	S = 0
	Fn11878(m, S, 8660441, S)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = S
	goto c
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aQ) {
		goto as
	}
	cq = 25638692
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = 0
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cr&4 != 0 {
		goto at
	}
	aT = *(*int32)(unsafe.Add(a, _consts[29]))
	cv = *(*int32)(unsafe.Add(a, _consts[30]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+(cv|y)<<2)))
	if aU == -1 {
		V = aR
		goto h
	}
	aV = aU
au:
	z = aV + aT
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if cw != y {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if cx != 0 {
		goto r
	}
	W = z
s:
	if W != 0 {
		goto av
	}
	if 15 < uint32(Q) {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aX&256 != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if cz == 7275 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX | 256
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
	cD = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	m.T0[cD].(func(*base.Module, int32))(m, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cF - 1
	cG = *(*int32)(unsafe.Add(a, _consts[26]))
	if cG != 0 {
		goto g
	}
d:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cH & -257
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != 0 {
		goto ay
	}
az:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a2 <= 0 {
		g = c
		goto c
	}
	Y = 0
	A = aF
	a3 = E
	Z = a2
aA:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(a4)+184))
	aa = *(*int32)(unsafe.Add(a, uint32(cL+Y)))
	if aa == 0 {
		B = A
		C = Z
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = c + 32 + (cM-32)&-16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if cN != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 5
	cR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	B = A + 1
	C = cR
t:
	a6 = a3 + 1
	if a6 < C {
		Y = Y + 4
		A = B
		a3 = a6
		Z = C
		goto aA
	}
	h = c
	af = B
	goto af
q:
	cc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if cc&-1073741824 != 1073741824 {
		goto ar
	}
	cd = 25638692
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aK = 0
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ce&4 != 0 {
		goto aD
	}
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
	ci = *(*int32)(unsafe.Add(a, _consts[30]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+(ci|w)<<2)))
	if aN == -1 {
		T = aK
		goto i
	}
	aO = aN
aE:
	x = aO + aM
	cj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cj != w {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ck != 0 {
		goto u
	}
	U = x
v:
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	v = cm
	goto aq
i:
	U = T
	goto v
aD:
	cf = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(w) < uint32(cf) {
		goto aF
	}
aG:
	U = 0
	goto v
aF:
	cg = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = cg + w<<4
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if ch != 0 {
		T = aL
		goto i
	}
	goto aG
aH:
	T = aK
	goto i
u:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aP != -1 {
		aO = aP
		goto aE
	}
	goto aH
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ & 1073741823
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = Fn11319(m, 25638692, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto d
h:
	W = V
	goto s
at:
	cs = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(y) < uint32(cs) {
		goto aI
	}
aJ:
	W = 0
	goto s
aI:
	ct = *(*int32)(unsafe.Add(a, _consts[29]))
	aS = ct + y<<4
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if cu != 0 {
		V = aS
		goto h
	}
	goto aJ
aK:
	V = aR
	goto h
r:
	aW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aW != -1 {
		aV = aW
		goto au
	}
	goto aK
av:
	X = 0
	Fn11878(m, X, 8895607, X)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	g = X
	goto c
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+192))
	if cB == 0 {
		goto d
	}
	goto ax
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(aZ) {
		goto aL
	}
	a1 = j
aM:
	Fn11327(m, a1, 8531)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto az
aL:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cI&64 == 0 {
		goto aN
	}
aO:
	a0 = Fn11286(m, j)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	a1 = a0
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ - 1
	goto aO
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a5&128 == 0 {
		goto w
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if cO&2 != 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if (cP|a5)&32 != 0 {
		B = A
		C = Z
		goto t
	}
w:
	Fn11603(m, c, k)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	goto aC
ab:
	cT = Fn9574(m, f+32, d)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto g
ad:
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(l+32+(cZ-32)&-16)+12)) = 5
	ae = ad + 1
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bd | -1073741824
	goto ah
ai:
	be = Fn9474(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.MemoryCopy(m, be, int32(25639048), int32(156))
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	goto aj
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3 + 1
	goto al
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4 + 1
	goto an
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c6 + 1
	goto ap
}
func Fn6405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bX, b, j, bY, bZ, X, ay, b0, b1, az, b2, g, aA, Y, aB, b3 int32
	var aC, aD, b4, aE, b5, Z, b6, aF, aG, b7, b8, aH, k, aa, b9, ab int32
	var ac, ad, aI, ca, aJ, t, D, cb, ae, cc, aK, af, E, ag, ah, aL int32
	var cd, aM, u, ce, cf, cg, F, ch, v, l, ci, aN, cj, ck, cl, cm int32
	var G, cn, aO, aP, aQ, aR, aS, aT, co, cp, cq, cr, cs, ct, cu, aU int32
	var aV, aW, ai, cv, aX, aY, aj, aZ, ak, a0, cw, cx, cy, a1, cz, cA int32
	var d, a2, cB, cC, cD, H, cE, w, n, cF, a3, cG, cH, cI, cJ, I int32
	var cK, a4, cL, cM, J, cN, x, al, cO, cP, cQ, cR, cS, cT, cU, a5 int32
	var am, K, y, a6, a7, c, cV, cW, cX, a8, cY, a9, an, cZ, ba, bb int32
	var bc, bd, c0, c1, c2, L, c3, z, o, c4, be, c5, c6, c7, c8, N int32
	var c9, bf, da, db, dc, bg, O, dd, ao, de, bh, ap, P, aq, ar, bi int32
	var df, bj, A, Q, bk, bl, bm, bn, dg, p, B, dh, bo, di, bp, as int32
	var dj, bq, br, dk, dl, R, dm, C, q, dn, bs, do, dp, dq, dr, S int32
	var ds, bt, dt, h, du, dv, i, dw, bu, at, dx, bv, T, au, dy, bw int32
	var dz, dA, bx, U, by, dB, r, s, bz, dC, av, bA, bB, dD, bC, dE int32
	var bD, bE, bF, V, bG, W, bH, bI, bJ, bK, bL, bM, e, f, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, aw, dF, dG, dH, dI, dJ, bV, dK, dL, dM int32
	var dN, dO, bW, dP, dQ, ax, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	_, _, _ = cL, da, dK
	bX = m.G0
	b = bX - 32
	m.G0 = b
	j = l0 - 72
	if l1 != 0 {
		goto v
	}
	X = l0 + -64
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if ay != 0 {
		goto w
	}
	az = Fn11261(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az
	g = az
p:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if aA != 0 {
		goto x
	}
y:
	aB = 0
	Fn11878(m, aB, 8895068, aB)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return g
v:
	bY = Fn11261(m)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		g = bY
		goto p
	}
a:
	return 0
w:
	Fn11323(m, ay)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	g = b1
	goto p
z:
	aC = l0 - 44
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if base.B2i32(l1 == 0)&base.B2i32(aD == 2) != 0 {
		goto e
	}
	if aD == 1 {
		goto A
	}
	Z = Y
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if b6 == 17 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	aG = l0 - 56
	b7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b7 != 0 {
		goto C
	}
	aH = 0
D:
	if aF == 0 {
		goto e
	}
	k = aF
E:
	if aH != 0 {
		goto F
	}
G:
	D = *(*int32)(unsafe.Add(a, uint32(k)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if ae == 0 {
		goto H
	}
	if D == 0 {
		goto j
	}
I:
	if cb != 0 {
		goto J
	}
	aK = 8
K:
	af = *(*int32)(unsafe.Add(a, uint32(D+aK)))
	if ae != 0 {
		goto L
	}
	E = 0
M:
	if af == E {
		goto N
	}
	if af == 0 {
		goto O
	}
	if E == 0 {
		goto P
	}
	ag = af
	ah = E
Q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aL != cd {
		goto R
	}
	aM = 1
	if aL != 0 {
		ag = ag + aM
		ah = ah + aM
		goto Q
	}
	u = 1
f:
	if u == 0 {
		goto j
	}
q:
	ce = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = Fn12489(m, cf, cg, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if F != 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, _consts[33]))
	G = cm
T:
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	cn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cn&64 != 0 {
		goto U
	}
	aO = 262
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aP == 0 {
		goto W
	}
	aQ = Fn28022(m, aP)
	a = m.M
	aR = 0
	if aR < aQ {
		goto X
	}
	aS = aR
Y:
	aT = aS
Z:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if co == 0 {
		goto aa
	}
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn9584(m, b, cs, aT, b+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[34]))
	if cu != 0 {
		goto c
	}
j:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aU != 0 {
		k = aU
		goto E
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV != 0 {
		goto ac
	}
ad:
	ai = 0
	Fn11878(m, ai, 8895068, ai)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aX = ai
ae:
	aY = l0 - 44
	aj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aj != 0 {
		goto af
	}
	d = aX
ag:
	if d == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if a2 == 3 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cB == 2 {
		goto ah
	}
	J = 0
	switch a2 {
	case 0:
		goto ai
	default:
	case 2:
		K = d
		y = J
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if al == 0 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cO == 0 {
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if cP != 0 {
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cQ != 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if cR == cS {
		K = x
		y = J
		goto k
	}
	cT = Fn6408(m, j)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a5 = 1
	am = cT
aj:
	if am == 0 {
		goto b
	}
	K = am
	y = a5
k:
	a6 = l0 - 48
	a7 = l0 - 52
	c = K
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cV != 0 {
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cW != 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cX != 0 {
		goto l
	}
	if c == 0 {
		goto r
	}
	a8 = 1
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(a8) < uint32(cY-3) {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a9 == 0 {
		ba = a8
		goto al
	}
	an = a9
am:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch cZ {
	case 0:
		goto an
	default:
	case 9, 10, 13, 32:
		goto ao
	}
r:
	ba = 0
al:
	bb = ba
ap:
	if bb == 0 {
		goto aq
	}
l:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bc == 3 {
		goto d
	}
	bg = bc
ar:
	if bg != 1 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(a6)))
	ao = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ao == 0 {
		goto as
	}
	if O == 0 {
		goto d
	}
at:
	if dd != 0 {
		goto au
	}
	bh = 8
av:
	ap = *(*int32)(unsafe.Add(a, uint32(O+bh)))
	if ao != 0 {
		goto aw
	}
	P = 0
ax:
	if ap == P {
		goto ay
	}
	if ap == 0 {
		goto az
	}
	if P == 0 {
		goto aA
	}
	aq = ap
	ar = P
aB:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bi != df {
		goto aC
	}
	bj = 1
	if bi != 0 {
		aq = aq + bj
		ar = ar + bj
		goto aB
	}
	A = 1
h:
	if A == 0 {
		goto d
	}
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto d
	}
	if Q == 0 {
		goto aD
	}
	bk = Fn28022(m, Q)
	a = m.M
	bl = 0
	if bl < bk {
		goto aE
	}
	bm = bl
aF:
	bn = bm
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(a6)))
	p = *(*int32)(unsafe.Add(a, uint32(a7)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == 0 {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dh != 3 {
		goto n
	}
	if B == 0 {
		goto s
	}
	bo = 1
	di = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(bo) < uint32(di-3) {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if bp == 0 {
		bq = bo
		goto aH
	}
	as = bp
aI:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	switch dj {
	case 0:
		goto aJ
	default:
	case 9, 10, 13, 32:
		goto aK
	}
s:
	bq = 0
aH:
	br = bq
aL:
	if br != 0 {
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = Fn12489(m, dk, dl, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if R != 0 {
		goto aM
	}
	dr = *(*int32)(unsafe.Add(a, _consts[33]))
	S = dr
aN:
	if S == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if ds&64 != 0 {
		goto aO
	}
	bt = 262
aP:
	bV = bt
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bV
	if y != 0 {
		goto aR
	}
	Fn6407(m, g, Q, bn, b+16)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
aS:
	dN = *(*int32)(unsafe.Add(a, _consts[34]))
	if dN != 0 {
		goto c
	}
d:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dO == 17 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y != 0 {
		goto aT
	}
	ax = bW
aU:
	if ax != 0 {
		c = ax
		goto ak
	}
	goto b
x:
	Y = *(*int32)(unsafe.Add(a, uint32(aA)))
	if Y != 0 {
		goto z
	}
	goto y
c:
	Fn11323(m, g)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aE = Fn6406(m, j, b4, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	Z = aE
	goto B
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aH = base.B2i32(b8 == 3)
	goto D
F:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	ab = b9 + 16
	if aa == ab {
		goto aV
	}
	if aa == 0 {
		goto aW
	}
	if ab == 0 {
		goto aX
	}
	ac = aa
	ad = ab
aY:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aI != ca {
		goto aZ
	}
	aJ = 1
	if aI != 0 {
		ac = ac + aJ
		ad = ad + aJ
		goto aY
	}
	t = 1
i:
	if t == 0 {
		goto j
	}
	goto G
aV:
	t = 1
	goto i
aW:
	t = 0
	goto i
aX:
	t = 0
	goto i
aZ:
	t = 0
	goto i
H:
	if D == 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cc != 0 {
		goto I
	}
	goto q
J:
	aK = 12
	goto K
L:
	E = ae + 16
	goto M
N:
	u = 1
	goto f
O:
	u = 0
	goto f
P:
	u = 0
	goto f
R:
	u = 0
	goto f
S:
	v = Fn28022(m, F)
	a = m.M
	l = Fn9504(m, v, 1, 24)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if l != 0 {
		goto a0
	}
a1:
	ck = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[ck].(func(*base.Module, int32))(m, F)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	G = l
	goto T
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aN = l + 16
	if v != 0 {
		goto a2
	}
a3:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(v+aN))) = uint8(cj)
	goto a1
a2:
	base.MemoryCopy(m, aN, F, v)
	goto a3
U:
	aO = 6
	goto V
W:
	aT = 0
	goto Z
X:
	aS = aQ
	goto Y
aa:
	cp = Fn11261(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	Fn6407(m, g, 8542304, 11, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ab
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 0 {
		aX = aW
		goto ae
	}
	goto ad
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ != 0 {
		goto a4
	}
a5:
	a0 = 0
	Fn11878(m, a0, 8895068, a0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
a6:
	if uint32(aj) <= 3 {
		goto a7
	}
	a1 = ak
a8:
	cz = Fn6406(m, j, a1, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d = cz
	goto ag
a4:
	ak = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ak != 0 {
		goto a6
	}
	goto a5
a7:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[36]))))
	cy = *(*int32)(unsafe.Add(a, uint32(ak+cx)))
	a1 = cy
	goto a8
ah:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = Fn12489(m, cC, cD, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if H != 0 {
		goto a9
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[33]))
	I = cJ
ba:
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	cK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if cK&64 != 0 {
		goto bb
	}
	a4 = 262
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	cL = Fn11308(m, g, b+16)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
a9:
	w = Fn28022(m, H)
	a = m.M
	n = Fn9504(m, w, 1, 24)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if n != 0 {
		goto bd
	}
be:
	cH = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[cH].(func(*base.Module, int32))(m, H)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	I = n
	goto ba
bd:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	a3 = n + 16
	if w != 0 {
		goto bf
	}
bg:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+w))) = uint8(cG)
	goto be
bf:
	base.MemoryCopy(m, a3, H, w)
	goto bg
bb:
	a4 = 6
	goto bc
g:
	K = x
	y = J
	goto k
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = J
	am = cN
	goto aj
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd != 3 {
		bg = bd
		goto ar
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if c1 == 0 {
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = Fn12489(m, c2, c, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if L != 0 {
		goto bh
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[33]))
	N = c8
bi:
	if N == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if c9&64 != 0 {
		goto bj
	}
	bf = 262
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf
	da = Fn11308(m, g, b+16)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, _consts[34]))
	if dc == 0 {
		goto d
	}
	goto c
an:
	bb = 1
	goto ap
ao:
	an = an + 1
	goto am
bh:
	z = Fn28022(m, L)
	a = m.M
	o = Fn9504(m, z, 1, 24)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if o != 0 {
		goto bl
	}
bm:
	c6 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[c6].(func(*base.Module, int32))(m, L)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	N = o
	goto bi
bl:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	be = o + 16
	if z != 0 {
		goto bn
	}
bo:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(z+be))) = uint8(c5)
	goto bm
bn:
	base.MemoryCopy(m, be, L, z)
	goto bo
bj:
	bf = 6
	goto bk
as:
	if O == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if de != 0 {
		goto at
	}
	goto m
au:
	bh = 12
	goto av
aw:
	P = ao + 16
	goto ax
ay:
	A = 1
	goto h
az:
	A = 0
	goto h
aA:
	A = 0
	goto h
aC:
	A = 0
	goto h
aD:
	bn = 0
	goto aG
aE:
	bm = bk
	goto aF
n:
	dt = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	du = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = Fn9490(m, (du-int32(uint32(dv^-1)>>30)&1)<<4+120)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bu = 72
	base.MemoryFill(m, i, int32(0), bu)
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = dt
	at = i + bu
	Fn11602(m, at, h)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = bv
	T = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if T == bv {
		goto o
	}
	au = i + 104
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if dy&2 == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if bw == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, _consts[23]))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bw)))
	bx = dA
bp:
	U = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = U + T<<4
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dB != 1 {
		goto bq
	}
	bF = T & 3
	if bF != 0 {
		goto br
	}
	bL = au
	bM = U
bs:
	if uint32((T-1)&268435455) < 3 {
		goto o
	}
	e = bL
	f = bM
bt:
	dU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dV
	bN = 24
	dW = *(*int64)(unsafe.Add(a, uint32(f+bN)))
	*(*int64)(unsafe.Add(a, uint32(e+bN))) = dW
	bO = 16
	dX = *(*int64)(unsafe.Add(a, uint32(f+bO)))
	*(*int64)(unsafe.Add(a, uint32(e+bO))) = dX
	bP = 40
	dY = *(*int64)(unsafe.Add(a, uint32(f+bP)))
	*(*int64)(unsafe.Add(a, uint32(e+bP))) = dY
	bQ = 32
	dZ = *(*int64)(unsafe.Add(a, uint32(f+bQ)))
	*(*int64)(unsafe.Add(a, uint32(e+bQ))) = dZ
	bR = 48
	d0 = *(*int64)(unsafe.Add(a, uint32(f+bR)))
	*(*int64)(unsafe.Add(a, uint32(e+bR))) = d0
	bS = 56
	d1 = *(*int64)(unsafe.Add(a, uint32(f+bS)))
	*(*int64)(unsafe.Add(a, uint32(e+bS))) = d1
	bT = -64
	bU = f - bT
	if bU != by {
		e = e - bT
		f = bU
		goto bt
	}
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aw
	dF = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = dF + 1
	if p == 0 {
		goto u
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if dG == 0 {
		goto u
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dH&64 == 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
u:
	Fn397(m, i, c, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	bV = 776
	goto aQ
aJ:
	br = 1
	goto aL
aK:
	as = as + 1
	goto aI
aM:
	C = Fn28022(m, R)
	a = m.M
	q = Fn9504(m, C, 1, 24)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if q != 0 {
		goto bw
	}
bx:
	dp = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[dp].(func(*base.Module, int32))(m, R)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	S = q
	goto aN
bw:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	bs = q + 16
	if C != 0 {
		goto by
	}
bz:
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(C+bs))) = uint8(do)
	goto bx
by:
	base.MemoryCopy(m, bs, R, C)
	goto bz
aO:
	bt = 6
	goto aP
t:
	bx = h + 32
	goto bp
bq:
	r = au
	s = U
bA:
	bz = 4
	dC = *(*int32)(unsafe.Add(a, uint32(s+bz)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	bA = 8
	bB = *(*int32)(unsafe.Add(a, uint32(s+bA)))
	*(*int32)(unsafe.Add(a, uint32(r+bA))) = bB
	*(*int32)(unsafe.Add(a, uint32(r+bz))) = dC
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if bB&65280 != 0 {
		goto bB
	}
bC:
	bC = 12
	dE = *(*int32)(unsafe.Add(a, uint32(s+bC)))
	*(*int32)(unsafe.Add(a, uint32(r+bC))) = dE
	bD = 16
	bE = s + bD
	if bE != by {
		r = r + bD
		s = bE
		goto bA
	}
	goto o
bB:
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = dD + 1
	goto bC
br:
	V = au
	bG = bF
	W = U
bD:
	dS = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(V))) = dT
	bH = 16
	bI = V + bH
	bJ = W + bH
	bK = bG - 1
	if bK != 0 {
		V = bI
		bG = bK
		W = bJ
		goto bD
	}
	bL = bI
	bM = bJ
	goto bs
bu:
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dI + 1
	goto bv
aR:
	dK = Fn11308(m, g, b+16)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aS
aT:
	dP = Fn6406(m, j, bW, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ax = dP
	goto aU
}
func Fn6424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, bq, b, o, k, ar, O, as, br, bs, bt, at, bu, bv, y, P int32
	var Q, bw, bx, by, au, av, aw, bz, ax, bA, bB, bC, bD, bE, ay, az int32
	var aA, aB, z, bF, aC, aD, bG, aE, aF, R, A, aG, aH, bH, bI, bJ int32
	var bK, B, bL, bM, p, f, aI, q, l, bN, bO, aJ, aK, bP, C, aL int32
	var aM, aN, g, h, D, E, S, bQ, bR, bS, bT, c, aO, r, aP, bU int32
	var bV, T, U, bW, aQ, bX, i, bY, bZ, aR, aS, b0, b1, b2, aT, b3 int32
	var b4, b5, b6, aU, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, aV, aW, n, s, t, cl, cm, aX, V, cn, co, aY, cp, W int32
	var cq, aZ, a0, cr, cs, a1, F, X, ct, Y, Z, aa, a2, cu, a3, u int32
	var G, cv, ab, a4, cw, a5, ac, H, ad, ae, a6, cx, a7, v, a8, a9 int32
	var ba, af, cy, bb, ag, bc, ah, cz, cA, bd, cB, cC, j, be, bf, ai int32
	var cD, I, cE, w, aj, cF, cG, cH, cI, cJ, cK, bg, ak, bh, cL, J int32
	var K, d, cM, cN, cO, bi, bj, cP, cQ, bk, L, cR, al, cS, bl, am int32
	var N, an, ao, bm, cT, bn, x, cU, bo, cV, cW, ap, e, aq, cX int32
	var cY int64
	bp = m.G0
	m.G0 = bp - 32
	bq = m.G0
	if bq < 0 {
		goto A
	}
	b = l0 - 72
	o = l0 - 44
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	if l2 == 18 {
		goto B
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto C
	}
	if y == 0 {
		goto D
	}
	aF = y
E:
	R = 0
	A = *(*int32)(unsafe.Add(a, uint32(aF)))
	if A == R {
		C = R
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aG != 0 {
		goto F
	}
	B = 1
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(B) < uint32(bL-7) {
		g = R
		h = B
		D = B
		E = B
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)+40))
	p = 0
	f = bM
u:
	if f == 0 {
		goto G
	}
	q = Fn28022(m, f)
	a = m.M
	l = Fn9504(m, q, 1, 24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if l == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aK = l + 16
	if q != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aK))) = uint8(bP)
	g = f
	h = p
	D = aJ
	E = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	switch l2 - 4 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		n = g
		s = h
		t = -1
	case 15:
		goto N
	}
f:
	if s == 0 {
		goto v
	}
	if n == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[cl].(func(*base.Module, int32))(m, n)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
v:
	aq = t
w:
	cX = m.G0
	m.G0 = cX + 32
	return aq
A:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(aX)))
	if V == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if cn == 1 {
		goto O
	}
	W = V
P:
	cq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cq == 17 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+44))
	a0 = l0 - 56
	cr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cr != 0 {
		goto Q
	}
	a1 = 0
R:
	if aZ == 0 {
		goto h
	}
	F = aZ
S:
	if a1 != 0 {
		goto T
	}
U:
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if ab == 0 {
		goto V
	}
	if G == 0 {
		goto p
	}
W:
	if cv != 0 {
		goto X
	}
	a5 = 8
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(G+a5)))
	if ab != 0 {
		goto Z
	}
	H = 0
aa:
	if ac == H {
		goto ab
	}
	if ac == 0 {
		goto ac
	}
	if H == 0 {
		goto ad
	}
	ad = ac
	ae = H
ae:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a6 != cx {
		goto af
	}
	a7 = 1
	if a6 != 0 {
		ad = ad + a7
		ae = ae + a7
		goto ae
	}
	v = 1
i:
	if v == 0 {
		goto p
	}
	e = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	aq = 0
	goto w
B:
	if k == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar != 0 {
		goto ag
	}
ah:
	as = 0
	Fn11878(m, as, 8895068, as)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto o
ai:
	if uint32(k) <= 3 {
		goto aj
	}
	at = O
ak:
	bu = Fn6406(m, b, at, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	aq = 0
	goto w
ag:
	O = *(*int32)(unsafe.Add(a, uint32(ar)))
	if O != 0 {
		goto ai
	}
	goto ah
a:
	return 0
aj:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))))
	bt = *(*int32)(unsafe.Add(a, uint32(O+bs)))
	at = bt
	goto ak
x:
	aN = 1
	g = aL
	h = aN
	D = aM
	E = aN
	goto n
e:
	aL = C
	aM = 1
	goto x
C:
	if y != 0 {
		goto al
	}
am:
	Q = 0
	Fn11878(m, Q, 8895068, Q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	C = Q
	goto e
an:
	if uint32(k) <= 3 {
		goto ao
	}
	au = P
ap:
	av = 0
	aw = Fn6406(m, b, au, av)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aw == 0 {
		C = av
		goto e
	}
	ax = 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bD = Fn12489(m, bB, bC, ax)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	p = ax
	f = bD
	goto u
al:
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P != 0 {
		goto an
	}
	goto am
ao:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))))
	by = *(*int32)(unsafe.Add(a, uint32(P+bx)))
	au = by
	goto ap
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	if ay == 0 {
		goto aq
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if aA == az {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if aB == 0 {
		goto y
	}
	z = aB
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bF == 1 {
		goto as
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if aC != 0 {
		z = aC
		goto ar
	}
y:
	aD = 0
at:
	Fn397(m, b, aD, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE == 0 {
		C = az
		goto e
	}
	aF = aE
	goto E
aq:
	aL = 0
	aM = 1
	goto x
as:
	aD = z
	goto at
F:
	aH = 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn12489(m, bI, aG, aH)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	p = aH
	f = bJ
	goto u
G:
	aI = 1
	g = 0
	h = p
	D = aI
	E = aI
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bO = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bO
	n = f
	s = p
	t = -1
	goto f
I:
	base.MemoryCopy(m, aK, f, q)
	goto J
q:
	n = g
	s = h
	t = 0
	goto f
N:
	bT = m.G0
	c = bT - 32
	m.G0 = c
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aO != 10 {
		goto au
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if aP == 1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aP - 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if aQ&65280 == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
	goto r
L:
	Fn11643(m, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto q
K:
	Fn11641(m, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto q
M:
	S = 0
	if D == S {
		n = g
		s = h
		t = S
		goto f
	}
	Fn11647(m, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	n = g
	s = h
	t = S
	goto f
c:
	m.G0 = c + 32
	goto q
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, aU, c+16, 19)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == -1 {
		goto ax
	}
ay:
	Fn11805(m, l1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ch&254 == 4 {
		goto az
	}
	aV = 1
	aW = 4
aA:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	goto c
aB:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	Fn11805(m, l1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = b5
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto c
aE:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if bY <= 57 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
aH:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b1&64 != 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto c
	}
	Fn9443(m, i)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto c
au:
	switch aO - 1 {
	case 0, 1:
		goto aD
	case 2:
		goto aC
	default:
		goto c
	case 5:
		goto aE
	case 7:
		goto aw
	case 8:
		goto aB
	}
av:
	cY = *(*int64)(unsafe.Add(a, uint32(r)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(l1))) = cY
	Fn9486(m, r)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto r
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = 0
	aS = Fn11638(m, i+16, bZ, l1, l1, 1, aR, aR)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	if aS != 0 {
		goto aH
	}
	goto aG
ax:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ce = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	Fn11872(m, 2, 8565988, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto ay
az:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = cj
	aW = ck
	goto aA
j:
	e = 2
	goto b
k:
	d = K
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cM != 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cN != 0 {
		goto z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cO == 0 {
		goto aJ
	}
z:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bi == 3 {
		goto d
	}
	bk = bi
aK:
	if bk != 1 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	al = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if al == 0 {
		goto aL
	}
	if L == 0 {
		goto d
	}
aM:
	if cR != 0 {
		goto aN
	}
	bl = 8
aO:
	am = *(*int32)(unsafe.Add(a, uint32(L+bl)))
	if al != 0 {
		goto aP
	}
	N = 0
aQ:
	if am == N {
		goto aR
	}
	if am == 0 {
		goto aS
	}
	if N == 0 {
		goto aT
	}
	an = am
	ao = N
aU:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bm != cT {
		goto aV
	}
	bn = 1
	if bm != 0 {
		an = an + bn
		ao = ao + bn
		goto aU
	}
	x = 1
l:
	if x == 0 {
		goto d
	}
s:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cU == 0 {
		goto d
	}
	e = ai
	goto b
t:
	J = I
	K = w
	goto k
g:
	bh = 0
	Fn11878(m, bh, 8895068, bh)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto j
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a9 != 0 {
		goto aW
	}
aX:
	af = 0
	Fn11878(m, af, 8895068, af)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bb = af
aY:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if ag != 0 {
		goto aZ
	}
	j = bb
a0:
	be = 2
	if j == 0 {
		e = be
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 3 {
		e = be
		goto b
	}
	ai = 3
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cD == 2 {
		e = ai
		goto b
	}
	I = 0
	switch bf {
	case 0:
		goto a1
	default:
	case 2:
		J = I
		K = j
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aj == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if cF != 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cG != 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if cH == cI {
		J = I
		K = w
		goto k
	}
	cJ = Fn6408(m, b)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bg = 1
	ak = cJ
a2:
	if ak == 0 {
		goto j
	}
	J = bg
	K = ak
	goto k
O:
	co = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aY = Fn6406(m, b, co, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if aY == 0 {
		goto h
	}
	W = aY
	goto P
Q:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = base.B2i32(cs == 3)
	goto R
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if a8 != 0 {
		F = a8
		goto S
	}
	goto h
T:
	X = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(a0)))
	Y = ct + 16
	if X == Y {
		goto a3
	}
	if X == 0 {
		goto a4
	}
	if Y == 0 {
		goto a5
	}
	Z = X
	aa = Y
a6:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a2 != cu {
		goto a7
	}
	a3 = 1
	if a2 != 0 {
		Z = Z + a3
		aa = aa + a3
		goto a6
	}
	u = 1
m:
	if u == 0 {
		goto p
	}
	goto U
a3:
	u = 1
	goto m
a4:
	u = 0
	goto m
a5:
	u = 0
	goto m
a7:
	u = 0
	goto m
V:
	a4 = 3
	if G == 0 {
		e = a4
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cw != 0 {
		goto W
	}
	e = a4
	goto b
X:
	a5 = 12
	goto Y
Z:
	H = ab + 16
	goto aa
ab:
	v = 1
	goto i
ac:
	v = 0
	goto i
ad:
	v = 0
	goto i
af:
	v = 0
	goto i
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba != 0 {
		bb = ba
		goto aY
	}
	goto aX
aZ:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if bc == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ah == 0 {
		goto g
	}
	if uint32(ag) <= 3 {
		goto a8
	}
	bd = ah
a9:
	cB = Fn6406(m, b, bd, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	j = cB
	goto a0
a8:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[36]))))
	cA = *(*int32)(unsafe.Add(a, uint32(ah+cz)))
	bd = cA
	goto a9
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = I
	ak = cE
	goto a2
d:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J != 0 {
		goto ba
	}
	ap = bo
bb:
	if ap != 0 {
		d = ap
		goto aI
	}
	goto j
aJ:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bj != 3 {
		bk = bj
		goto aK
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if cQ == 0 {
		goto d
	}
	e = ai
	goto b
aL:
	if L == 0 {
		goto s
	}
	cS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cS != 0 {
		goto aM
	}
	goto s
aN:
	bl = 12
	goto aO
aP:
	N = al + 16
	goto aQ
aR:
	x = 1
	goto l
aS:
	x = 0
	goto l
aT:
	x = 0
	goto l
aV:
	x = 0
	goto l
ba:
	cV = Fn6406(m, b, bo, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ap = cV
	goto bb
}
func Fn7677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	al = Fn11258(m, bo, 8738717, 13)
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
	br = *(*int32)(unsafe.Add(a, _consts[38]))
	ap = Fn11258(m, br, 8746679, 8)
	a = m.M
	if ap == ao {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(bs+20)))
	bt = *(*int32)(unsafe.Add(a, _consts[33]))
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
	at = *(*int32)(unsafe.Add(a, _consts[39]))
	if at != 0 {
		l = at
		goto e
	}
	G = 0
	au = *(*int32)(unsafe.Add(a, _consts[40]))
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
	aw = 9007246
J:
	ax = *(*int32)(unsafe.Add(a, _consts[41]))
	if ax != -1 {
		v = ax
		goto f
	}
	J = 0
	ay = *(*int32)(unsafe.Add(a, _consts[40]))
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
	aB = 9357320
O:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	bD = Fn11852(m, b+244, 0, 8570667, b+208)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if l3 == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bF = Fn28017(m, aC, 9352412)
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
	bI = Fn28017(m, w, 9352412)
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
	Fn9056(m, b+176)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
n:
	b6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b6 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if o != 0 {
		goto V
	}
W:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if b8 != 0 {
		goto X
	}
	aI = 9352412
Y:
	h = aI
Z:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if b9 != 1 {
		f = l3
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	if aJ != 0 {
		p = aJ
		goto i
	}
	Q = 0
	aK = *(*int32)(unsafe.Add(a, _consts[40]))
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
	T = 9007246
ae:
	cc = Fn28022(m, T)
	a = m.M
	aM = 0
	j = Fn7859(m, T, cc, aM, aM)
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
	cf = Fn7742(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j + 16
	ch = Fn11852(m, b+248, 0, 8558820, b+160)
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
	Fn9443(m, j)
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
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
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
	bz = *(*int32)(unsafe.Add(a, _consts[26]))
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
	aA = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bQ = Fn27780(m, 0, bm, n+8)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(n)+8))
	dn = base.I64_div_u_s(dm, bm)
	if aF != 0 {
		goto ao
	}
ap:
	m.G0 = n + 16
	do = *(*int64)(unsafe.Add(a, uint32(b)+232))
	x = Fn126(m, 8876750, 13, do, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 9356698
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x + 16
	bS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bS
	bT = Fn11852(m, b+240, 0, 8559571, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aG = 0
	P = Fn9269(m, g+16, 9005980, 1032, aG, aG)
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
	Fn9443(m, x)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn9443(m, b2)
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
	bX = Fn9245(m, P, bV, bT)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn9235(m, P, 3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ar
as:
	Fn28045(m, x)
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
		h = 9356698
		goto Z
	}
	goto W
X:
	aI = 9356698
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
	cj = Fn7742(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j + 16
	cl = Fn11852(m, b+248, 0, 8561940, b+144)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto af
c:
	ak = 0
	Fn8929(m, ak, 2, 8616428, ak)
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
	cv = Fn11852(m, b+252, 0, 8564808, b+128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cy = Fn12057(m, cx, 8425811)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, cA)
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
	Fn8929(m, bk, 2, 9264986, b)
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
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	ct = Fn12057(m, e, 8425811)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	c = ct
	goto aw
ay:
	aj = 0
	Fn8929(m, aj, 2, 8473333, aj)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	d = aj
	goto b
ax:
	cC = *(*int32)(unsafe.Add(a, _consts[46]))
	if cC == 2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	cG = Fn27967(m, c, 8559633, b+112)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	cI = Fn27967(m, c, 8559581, b+96)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if f != 0 {
		goto aA
	}
aB:
	cM = Fn27971(m, h, c)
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
	s = Fn28022(m, l2)
	a = m.M
	if s == 0 {
		goto m
	}
	y = s - 1
	if y != 0 {
		goto aC
	}
aD:
	cW = Fn27971(m, l2, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
m:
	c6 = Fn27971(m, h, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	D = Fn12058(m, c)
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
	Fn8929(m, bj, 2, 8958987, b - -64)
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
	Fn8929(m, aT, 2, 9262671, b+16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn12058(m, c)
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
	cK = Fn27967(m, c, 8559703, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aB
l:
	c4 = Fn27971(m, l2, c)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto m
aG:
	ab = Fn9490(m, s-C+1)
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
	c1 = Fn27971(m, ab, c)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9443(m, ab)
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
	ah = *(*int32)(unsafe.Add(a, _consts[46]))
	a2 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[48]))))
	da = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	db = Fn27883(m, c9+24459168, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	a6 = 0
	Fn8929(m, a6, 2, 9234647, b+32)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	d = a6
	goto b
aT:
	a3 = 25711880
	*(*int32)(unsafe.Add(a, _consts[47])) = a3
	a4 = a3
	goto aU
aV:
	a5 = ah
	goto aW
aF:
	a7 = 23243360
	if 4294967232 <= uint32(E-65) {
		goto aX
	}
	bc = a7
aY:
	bd = *(*int32)(unsafe.Add(a, _consts[47]))
	if bd != 0 {
		goto aZ
	}
	be = 25711880
	*(*int32)(unsafe.Add(a, _consts[47])) = be
	bf = be
a0:
	de = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	df = Fn27883(m, bc, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	bg = 0
	Fn8929(m, bg, 2, 9234613, b+48)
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
	dd = Fn28022(m, ai)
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
	Fn9443(m, bl)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn7922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, I, bi, aj, bj, aD, bk, bl, R, ak, aa, aE, S, c, ab, J int32
	var C, aF, aG, al, aH, bm, am, aI, bn, an, aJ, bo, ao, aK, aL, w int32
	var u, f, b, t, v, ac, T, K, aM, aN, bp, aO, ap, aP, bq, L int32
	var aq, br, ar, aQ, ad, as, bs, U, V, W, y, z, bt, at, bu, aR int32
	var aS, bv, bw, aT, aU, bx, by, bz, aV, aW, aX, aY, aZ, a0, bA, N int32
	var au, d, g, av, x, ae, bB, bC, bD, bE, bF, bG, a1, a2, bH, bI int32
	var bJ, X, aw, bK, bL, bM, a3, p, q, a4, bN, h, O, e, i, j int32
	var H, P, bO, bP, bQ, bR, a5, af, a6, bS, bT, a7, a8, a9, ax, ba int32
	var k, l, n, o, bb, bc, bd, A, ay, be, bU, bf, az, D, E, B int32
	var F, G, bg, ag, ah, aA, ai, aB, aC, bV, Q, Y, bh, r, s, bW int32
	var bX, bY, bZ int32
	Z = 0
	I = Fn9500(m, l0, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	if l2 != 0 {
		goto t
	}
	R = Z
	ak = Z
	aa = 0
u:
	if l1 == 0 {
		goto v
	}
	aE = 1
	S = 0
	c = l0
	ab = aa
	J = aa
	C = Z
	aF = Z
l:
	aG = S + I
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	switch al - 60 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	if al == 0 {
		Q = c
		Y = C
		goto g
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(al)
	Q = c + 1
	Y = C
g:
	bh = S + 1
	if uint32(bh) < uint32(l1) {
		S = bh
		c = Q
		C = Y
		goto l
	}
	r = Q
	s = J
c:
	if uint32(r) < uint32(l0+l1) {
		goto z
	}
A:
	Fn9443(m, I)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto d
	}
	if s != 0 {
		goto B
	}
C:
	if ak != 0 {
		goto D
	}
m:
	return r - l0
d:
	return 0
t:
	aj = Fn11711(m, l2, l3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	if aj != 0 {
		goto E
	}
	aD = l2
F:
	bk = Fn9480(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	R = aD
	ak = aj
	aa = bk
	goto u
E:
	aD = aj
	goto F
v:
	r = l0
	s = aa
	goto c
y:
	if C != 0 {
		goto G
	}
	bV = 62
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bV)
	Q = c + 1
	Y = 0
	goto g
w:
	if l4 != 0 {
		goto H
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	if base.B2i32(aH != 32)&base.B2i32(uint32((aH-14)&255) < 251) == 0 {
		bm = 60
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
		Q = c + 1
		Y = C
		goto g
	}
H:
	if R != 0 {
		goto I
	}
	ao = J
	aK = ab
J:
	aL = S + 1
	if uint32(l1) <= uint32(aL) {
		r = c
		s = ao
		goto c
	}
	w = 60
	u = aL
	f = 0
	b = ao
	t = aK
	v = C
	ac = aF
j:
	T = u + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if K != 33 {
		goto K
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	if bA != 60 {
		A = f
		goto e
	}
	if uint32(l1) <= uint32(u+1) {
		r = c
		s = b
		goto c
	}
	N = u - 1
	au = u
	d = f
	g = v
L:
	av = N + 1
	x = N + I
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	switch ae - 34 {
	case 0, 5:
		goto M
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 29, 30, 31, 32, 33, 34:
		p = d
		q = g
		goto b
	case 11:
		goto N
	case 28:
		goto O
	case 35:
		goto P
	default:
	}
	if ae != 101 {
		p = d
		q = g
		goto b
	}
P:
	if uint32(av) < 6 {
		p = d
		q = g
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if bB|32 != 112 {
		p = d
		q = g
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bC|32 != 121 {
		p = d
		q = g
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	if bD|32 != 116 {
		p = d
		q = g
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(x-2))))
	if bE|32 != 99 {
		p = d
		q = g
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x-3))))
	if bF|32 != 111 {
		p = d
		q = g
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x-4))))
	if bG|32 != 100 {
		p = d
		q = g
		goto b
	}
	a1 = N + 3
	if uint32(a1) < uint32(l1) {
		w = 33
		u = a1
		f = d
		v = g
		goto j
	}
	r = c
	s = b
	goto c
I:
	am = ab - J
	if 1023 <= am {
		goto Q
	}
	an = ab
	aJ = J
R:
	bo = 60
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bo)
	ao = aJ
	aK = an + 1
	goto J
Q:
	aI = Fn9491(m, J, am+1024)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	an = aI + am
	aJ = aI
	goto R
S:
	if uint32(ag) < uint32(l1) {
		S = ag
		c = ah
		ab = aA
		J = ai
		C = aB
		aF = aC
		goto l
	}
	r = ah
	s = ai
	goto c
k:
	goto S
f:
	bg = u + 1
	if uint32(bg) < uint32(l1) {
		w = D
		u = bg
		f = E
		b = B
		t = F
		v = G
		goto j
	}
	r = c
	s = B
	goto c
e:
	if R == 0 {
		D = w
		E = A
		B = b
		F = t
		G = v
		goto f
	}
	ay = t - b
	if 1023 <= ay {
		goto T
	}
	bf = b
	az = t
U:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(K)
	D = w
	E = A
	B = bf
	F = az + 1
	G = v
	goto f
n:
	ag = bc
	ah = c
	aA = b
	ai = b
	aB = bd
	aC = ac
	goto k
V:
	if u <= 0 {
		A = f
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	if bN != 60 {
		A = f
		goto e
	}
	if uint32(l1) <= uint32(u+1) {
		r = c
		s = b
		goto c
	}
	h = w
	O = u
	e = f
	i = v
	j = 0
W:
	H = O + I
	P = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	switch P - 34 {
	case 0, 5:
		goto X
	case 1, 2, 3, 4, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41:
		k = h
		l = e
		n = i
		o = j
		goto a
	case 6:
		goto Y
	case 7:
		goto Z
	case 28:
		goto aa
	case 42:
		goto ab
	default:
	}
	if P != 108 {
		k = h
		l = e
		n = i
		o = j
		goto a
	}
ab:
	if uint32(O) < 4 {
		k = h
		l = e
		n = i
		o = j
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bO|32 != 109 {
		k = h
		l = e
		n = i
		o = j
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(H-1))))
	if bP|32 != 120 {
		k = h
		l = e
		n = i
		o = j
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(H-2))))
	if bQ != 63 {
		k = h
		l = e
		n = i
		o = j
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(H-3))))
	if bR != 60 {
		k = h
		l = e
		n = i
		o = j
		goto a
	}
	a5 = O + 2
	if uint32(a5) < uint32(l1) {
		w = h
		u = a5
		f = e
		v = i
		ac = 1
		goto j
	}
	r = c
	s = b
	goto c
ac:
	if f != K {
		goto ad
	}
	a4 = 0
ae:
	A = a4
	goto e
K:
	switch K - 34 {
	case 0, 5:
		goto af
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27:
		A = f
		goto e
	case 26:
		goto ag
	case 28:
		goto ah
	case 29:
		goto V
	default:
	}
	if K != 0 {
		A = f
		goto e
	}
	D = w
	E = f
	B = b
	F = t
	G = v
	goto f
af:
	if f != 0 {
		goto ac
	}
	A = K
	goto e
ah:
	if v != 0 {
		goto ai
	}
	if f != 0 {
		goto aj
	}
	if ac == 0 {
		goto o
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	if bp != 45 {
		goto o
	}
	aO = 0
	D = 62
	E = aO
	B = b
	F = t
	G = aO
	goto f
ag:
	if f != 0 {
		D = w
		E = f
		B = b
		F = t
		G = v
		goto f
	}
	if l4 == 0 {
		goto ak
	}
al:
	D = w
	E = 0
	B = b
	F = t
	G = v + 1
	goto f
ak:
	aM = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if base.B2i32(aN != 32)&base.B2i32(uint32((aN-14)&255) < 251) == aM {
		A = aM
		goto e
	}
	goto al
ai:
	D = w
	E = f
	B = b
	F = t
	G = v - 1
	goto f
aj:
	D = w
	E = f
	B = b
	F = t
	G = 0
	goto f
o:
	if R == 0 {
		goto am
	}
	ap = t - b
	if ap < 1023 {
		goto an
	}
	aP = Fn9491(m, b, ap+1024)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto d
	}
	L = aP
	aq = aP + ap
ao:
	br = 62
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(br)
	ar = 0
	aQ = aq - L
	ad = aQ + 1
	if ad == ar {
		aV = ar
		goto p
	}
	as = Fn9490(m, aQ+2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	U = ar
	V = L
	W = as
h:
	y = V + 1
	z = W
ap:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y-1))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[25]))))
	if at != 60 {
		goto aq
	}
	bu = 60
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bu)
	aR = 1
	y = y + aR
	z = z + aR
	goto ap
q:
	a0 = 0
	ag = u + 1
	ah = aX
	aA = aY
	ai = aZ
	aB = a0
	aC = a0
	goto k
am:
	aX = c
	aY = t
	aZ = b
	goto q
an:
	L = b
	aq = t
	goto ao
p:
	if aV != 0 {
		goto ar
	}
	aW = c
as:
	aX = aW
	aY = L
	aZ = L
	goto q
at:
	bx = 62
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bx)
	by = Fn28030(m, R, as)
	a = m.M
	Fn9443(m, as)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
	aV = by
	goto p
r:
	goto at
au:
	aU = 0
	if U == aU {
		U = aU
		V = y
		W = z
		goto h
	}
	goto r
s:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(at)
	aT = 1
	U = aT
	V = y
	W = z + aT
	goto h
av:
	aS = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y-2))))
	if bv == 60 {
		U = aS
		V = y
		W = z
		goto h
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bw == 62 {
		U = aS
		V = y
		W = z
		goto h
	}
	goto s
aq:
	switch at - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto au
	default:
		goto s
	case 38:
	case 53:
		goto r
	}
	goto av
ar:
	if ad != 0 {
		goto aw
	}
ax:
	aW = ad + c
	goto as
aw:
	base.MemoryCopy(m, c, L, ad)
	goto ax
ay:
	r = c
	s = b
	goto c
b:
	if av+(aE-l1) != -1 {
		N = av
		au = au + 1
		d = p
		g = q
		goto L
	}
	goto ay
az:
	if d != ae {
		goto aA
	}
	a3 = 0
aB:
	p = a3
	q = g
	goto b
N:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if bI != 45 {
		p = d
		q = g
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ != 33 {
		p = d
		q = g
		goto b
	}
	if uint32(l1) <= uint32(N+3) {
		r = c
		s = b
		goto c
	}
	X = au
aC:
	aw = I + X
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	if bK != 62 {
		goto i
	}
	if d != 0 {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	if bL != 45 {
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bM != 45 {
		goto i
	}
	ag = X + 3
	ah = c
	aA = b
	ai = b
	aB = g
	aC = ac
	goto k
M:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if bH == 92 {
		p = d
		q = g
		goto b
	}
	if d != 0 {
		goto az
	}
	p = ae
	q = g
	goto b
O:
	if g != 0 {
		goto aD
	}
	a2 = 0
	if d != 0 {
		p = d
		q = a2
		goto b
	}
	bc = N + 3
	bd = a2
	goto n
aD:
	p = d
	q = g - 1
	goto b
aE:
	r = c
	s = b
	goto c
i:
	if uint32(X+3) < uint32(l1) {
		X = X + 1
		goto aC
	}
	goto aE
aA:
	a3 = d
	goto aB
ad:
	a4 = f
	goto ae
aF:
	r = c
	s = b
	goto c
a:
	bb = O + 1
	if l1-aE != bb {
		h = k
		O = bb
		e = l
		i = n
		j = o
		goto W
	}
	goto aF
aG:
	k = 40
	l = e
	n = i
	o = j + 1
	goto a
X:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bT == 92 {
		k = h
		l = e
		n = i
		o = j
		goto a
	}
	a7 = 92
	a8 = h & 255
	if a8 == a7 {
		goto aH
	}
	a9 = P
aI:
	if P != a8 {
		goto aJ
	}
	ax = 0
aK:
	if e == 0 {
		goto aL
	}
	if P != e {
		goto aM
	}
	ba = 0
aN:
	k = ax
	l = ba
	n = i
	o = j
	goto a
aa:
	if i != 0 {
		goto aO
	}
	af = 0
	if e|j != 0 {
		k = h
		l = e
		n = af
		o = j
		goto a
	}
	a6 = 0
	if h&255 == 34 {
		goto aP
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bS != 63 {
		k = h
		l = 0
		n = af
		o = a6
		goto a
	}
	bc = O + 2
	bd = af
	goto n
Z:
	switch h&255 - 34 {
	case 0, 5:
		k = h
		l = e
		n = i
		o = j
		goto a
	default:
	}
	k = 41
	l = e
	n = i
	o = j - 1
	goto a
Y:
	switch h&255 - 34 {
	case 0, 5:
		k = h
		l = e
		n = i
		o = j
		goto a
	default:
		goto aG
	}
aO:
	k = h
	l = e
	n = i - 1
	o = j
	goto a
aP:
	k = 34
	l = 0
	n = af
	o = a6
	goto a
aH:
	a9 = a7
	goto aI
aJ:
	ax = a9
	goto aK
aL:
	k = ax
	l = P
	n = i
	o = j
	goto a
aM:
	ba = e
	goto aN
T:
	be = Fn9491(m, b, ay+1024)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto d
	}
	bf = be
	az = be + ay
	goto U
G:
	Q = c
	Y = C - 1
	goto g
z:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bW)
	goto A
B:
	Fn9443(m, s)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	goto C
D:
	Fn9443(m, ak)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto d
	}
	goto m
	goto m
}
func Fn8271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = aW
	r = B
f:
	if uint32(l2) <= uint32(r) {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = r
v:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b6 != 47 {
		goto w
	}
	aY = 0
	E = ab + 1
	v = Fn8267(m, l0, E, l2, l3)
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
	Fn8272(m, cc, l3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	ac = aY
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8243(m, cf, l3)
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
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn8272(m, L, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
u:
	ap = l1 + 2
	C = Fn8274(m, l0, ap, l2, l3)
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
	Fn8272(m, X, l3)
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
	as = Fn8275(m, l0, h, l2, l3)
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
	av = Fn8276(m, l0, au, l2, l3)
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
	Fn8272(m, D, l3)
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
	N = Fn8247(m, n+12, ah, i)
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
	Fn8248(m, ax, s)
	a = m.M
	O = Fn8247(m, ax, N+1, i)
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
	Fn8248(m, ay, s+az)
	a = m.M
	P = Fn8247(m, ay, O+az, i)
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
	Fn8248(m, aA, s+2)
	a = m.M
	bo = Fn8247(m, aA, P+1, i)
	a = m.M
	if bo != i {
		c = f
		goto b
	}
	Fn8248(m, n+12, s+3)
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
	T = Fn8247(m, o+12, aj, k)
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
	Fn8248(m, aL, t)
	a = m.M
	U = Fn8247(m, aL, T+1, k)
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
	Fn8248(m, aM, t+aN)
	a = m.M
	V = Fn8247(m, aM, U+aN, k)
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
	Fn8248(m, aO, t+2)
	a = m.M
	bK = Fn8247(m, aO, V+1, k)
	a = m.M
	if bK != k {
		d = b
		goto c
	}
	Fn8248(m, o+12, t+3)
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
	Fn8272(m, bQ, l3)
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
	bB = Fn8276(m, l0, aJ, l2, l3)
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
	aH = Fn8265(m, l0, j, l2, l3)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aH == 0 {
		al = aG
		goto j
	}
	bz = Fn8279(m, l0, aH, l2, l3)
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
	bv = Fn8279(m, l0, j+1, l2, l3)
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
	Y = Fn8247(m, p+12, am, l)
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
	Fn8248(m, aR, u)
	a = m.M
	Z = Fn8247(m, aR, Y+1, l)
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
	Fn8248(m, aS, u+aT)
	a = m.M
	aa = Fn8247(m, aS, Z+aT, l)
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
	Fn8248(m, aU, u+2)
	a = m.M
	bZ = Fn8247(m, aU, aa+1, l)
	a = m.M
	if bZ != l {
		e = g
		goto d
	}
	Fn8248(m, p+12, u+3)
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
	a1 = Fn8277(m, l0, l1, l2, l3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if a1 == 0 {
		goto e
	}
	x = Fn8267(m, l0, a1, l2, l3)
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
	ad = *(*int32)(unsafe.Add(a, _consts[49]))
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
	z = Fn8267(m, l0, H, l2, l3)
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
	Fn8272(m, cx, l3)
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
func Fn9047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aQ, bV, b, aR, C, D, aS, aT, E, r, ah, T, ai, aU, aV, bW int32
	var aW, aX, aj, ak, aY, al, aZ, a0, bX, s, bY, t, am, U, a1, a2 int32
	var a3, a4, a5, bZ, b0, b1, b2, b3, b4, an, a6, b5, ao, a7, b6, ap int32
	var a8, u, a9, v, aq, V, ba, bb, bc, bd, be, bf, b7, b8, b9, ca int32
	var cb, cc, ar, bg, cd, F, h, j, w, f, k, as, l, e, n, W int32
	var ce, bh, cf, cg, at, G, bi, bj, X, bk, au, av, aw, ax, H, o int32
	var p, g, I, Y, Z, ch, ay, J, ci, bl, cj, K, bm, ck, bn, L int32
	var x, az, aa, bo, cl, cm, cn, bp, bq, ab, N, co, cp, br, bs, bt int32
	var cq, bu, bv, bw, bx, aA, aB, aC, aD, by, bz, bA, cr, y, q, cs int32
	var bB, ct, aE, aF, aG, aH, ac, aI, ad, aJ, O, ae, bC, cu, bD, bE int32
	var bF, cv, P, Q, R, i, cw, cx, cy, cz, cA, cB, cC, aK, bG, aL int32
	var z, aM, bH, bI, A, aN, af, bJ, bK, bL, bM, bN, cD, cE, cF, cG int32
	var cH, bO, cI, cJ, cK, bP, cL, S, B, aO, ag, bQ, bR, bS, bT, bU int32
	var cM, cN, cO, cP, cQ, cR, aP, cS, cT, cU, c, d int32
	_, _ = b6, cC
	aQ = 0
	bV = m.G0
	b = bV - 4240
	m.G0 = b
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if aR != 0 {
		goto z
	}
	z = l1
A:
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aM)
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bH&8192 == aM {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = bI + 1
	if uint32(bI) < 2048 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 47
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	c = -1
	d = b
a:
	m.G0 = d + 4240
	return c
z:
	C = l1
	D = l3
	aS = aR
B:
	aT = 0
	E = aS
	r = aT
	ah = aT
C:
	T = C + r
	ai = E & 65535
	if ai == 0 {
		goto l
	}
	if ai == 47 {
		goto l
	}
	if uint32(l2) < uint32(T+2) {
		goto D
	}
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(E)
	if base.I32_extend16_s(E) < 0 {
		goto E
	}
	aU = ah
F:
	aV = 2
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(D+r+aV))))
	E = bW
	r = r + aV
	ah = aU
	goto C
G:
	z = aK
	goto A
H:
	if ah == 0 {
		goto I
	}
	if uint32(l2) < uint32(C) {
		c = 1
		d = b
		goto a
	}
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(a0)
	*(*int32)(unsafe.Add(a, _consts[46])) = a0
	bX = m.G0
	s = bX - 4096
	m.G0 = s
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if bY != 0 {
		goto J
	}
	bZ = 46
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bZ)
e:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	if b0&64 != 0 {
		goto K
	}
	b4 = m.G0
	an = b4 - 16
	m.G0 = an
	a6 = Fn27799(m, s, an+12, 25711556, 25711560, 1)
	a = m.M
	if a6 == -1 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[50]))
	ao = Fn27792(m, a6, b5, 67117060)
	a = m.M
	if ao == -1 {
		ap = 0
		goto m
	}
	a7 = Fn12049(m, ao)
	a = m.M
	if a7 != 0 {
		ap = a7
		goto m
	}
	b6 = Fn12030(m, ao)
	a = m.M
	ap = 0
m:
	a8 = ap
M:
	m.G0 = an + 16
	u = a8
n:
	m.G0 = s + 4096
	if u == 0 {
		goto N
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	if cb&64 != 0 {
		goto O
	}
	ar = 7162
P:
	bg = m.T0[ar].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if bg != 0 {
		goto Q
	}
	bD = l4
	bE = b
	bF = u
R:
	P = bD
	Q = 0
	R = bE
	i = bF
i:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if cw&64 != 0 {
		goto S
	}
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn28045(m, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Fn28045(m, cB)
	a = m.M
	Fn28045(m, i)
	a = m.M
	cC = Fn12030(m, cz)
	a = m.M
	c = Q
	d = R
	goto a
l:
	goto H
D:
	c = 1
	d = b
	goto a
E:
	aU = 1
	goto F
o:
	if aL&65535 != 0 {
		C = aK
		D = bG
		aS = aL
		goto B
	}
	goto G
I:
	aW = D + r
	if ai != 47 {
		goto T
	}
	aX = aW
	aj = T
U:
	ak = aj + 2
	if uint32(ak) <= uint32(l2) {
		goto V
	}
	c = 1
	d = b
	goto a
T:
	aK = T
	bG = aW
	aL = E
	goto o
V:
	aY = 47
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(aY)
	al = aX + 2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if aZ == aY {
		aX = al
		aj = ak
		goto U
	}
	aK = ak
	bG = al
	aL = aZ
	goto o
J:
	t = l0
	am = aQ
W:
	U = s + am
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(a1)
	if a1 == 0 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	*(*uint8)(unsafe.Add(a, uint32(U+1))) = uint8(a2)
	if a2 == 0 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	*(*uint8)(unsafe.Add(a, uint32(U+2))) = uint8(a3)
	if a3 == 0 {
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	*(*uint8)(unsafe.Add(a, uint32(U+3))) = uint8(a4)
	if a4 == 0 {
		goto e
	}
	a5 = am + 4
	if a5 != 4096 {
		t = t + 8
		am = a5
		goto W
	}
	u = 0
	goto n
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		u = b2
		goto n
	}
b:
	return 0
L:
	*(*int32)(unsafe.Add(a, _consts[46])) = 44
	a8 = 0
	goto M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if a9 != 0 {
		goto X
	}
Y:
	c = 0
	d = b
	goto a
X:
	v = l0
	aq = 0
Z:
	V = b + 144 + aq
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ba)
	if ba == 0 {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	*(*uint8)(unsafe.Add(a, uint32(V+1))) = uint8(bb)
	if bb == 0 {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	*(*uint8)(unsafe.Add(a, uint32(V+2))) = uint8(bc)
	if bc == 0 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	*(*uint8)(unsafe.Add(a, uint32(V+3))) = uint8(bd)
	if bd == 0 {
		goto f
	}
	be = aq + 4
	if be != 4096 {
		v = v + 8
		aq = be
		goto Z
	}
	c = -2
	d = b
	goto a
aa:
	bf = -2
	b7 = *(*int32)(unsafe.Add(a, _consts[46]))
	b8 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b+144, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	if b8 != 0 {
		c = bf
		d = b
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	if ca&4 != 0 {
		c = bf
		d = b
		goto a
	}
	goto Y
f:
	goto aa
O:
	cc = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	ar = cc
	goto P
ab:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cv)
	P = f
	Q = 1
	R = l
	i = n
	goto i
Q:
	F = l0
	h = C
	j = l2
	w = D
	f = l4
	k = l5
	as = bg
	l = b
	e = D + r
	n = u
	W = ar
ac:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if ce&32 == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bh + 1
	if uint32(bh) < 16384 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 47
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	P = f
	Q = -1
	R = l
	i = n
	goto i
ad:
	bD = ac
	bE = ad
	bF = O
	goto R
p:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if cf == 46 {
		goto ae
	}
af:
	at = as + 9
	G = h
ag:
	if uint32(G) < uint32(j) {
		goto ah
	}
	X = G
ai:
	if uint32(j) <= uint32(X) {
		goto ab
	}
	bk = 0
	au = bk
	av = bk
	aw = w
	ax = h
aj:
	if uint32(e) <= uint32(aw) {
		goto ak
	}
	H = aw
	o = au
	p = av
	g = ax
al:
	I = H + 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if Y != 32859 {
		goto am
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if K == 0 {
		y = o
		q = p
		goto c
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	ck = base.B2i32(bm == 32801)
	if bm == 32801 {
		goto an
	}
	bn = I
ao:
	L = bn
	x = 0
q:
	az = L + 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aa != 32826 {
		goto ap
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if uint32(bo) <= 11 {
		goto aq
	}
	bq = x
ar:
	ab = bq
	N = L + 4
as:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if co == 32813 {
		goto at
	}
	if aa == K {
		goto au
	}
	bt = ab
av:
	L = N
	x = bt
	goto q
j:
	bC = m.T0[ae].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if bC != 0 {
		F = aE
		h = aF
		j = aG
		w = aH
		f = ac
		k = aI
		as = bC
		l = ad
		e = aJ
		n = O
		W = ae
		goto ac
	}
	goto ad
ae:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if cg != 46 {
		aE = F
		aF = h
		aG = j
		aH = w
		ac = f
		aI = k
		ad = l
		aJ = e
		O = n
		ae = W
		goto j
	}
	goto af
ah:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(bi)
	bj = G + 2
	if bi != 0 {
		at = at + 1
		G = bj
		goto ag
	}
	X = bj
	goto ai
r:
	bB = Fn9047(m, F, X-2, j, e, f, k)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if bB != 0 {
		P = f
		Q = bB
		R = l
		i = n
		goto i
	}
	aE = F
	aF = h
	aG = j
	aH = w
	ac = f
	aI = k
	ad = l
	aJ = e
	O = n
	ae = W
	goto j
aw:
	cs = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cs)
	aE = F
	aF = h
	aG = j
	aH = w
	ac = f
	aI = k
	ad = l
	aJ = e
	O = n
	ae = W
	goto j
s:
	goto aw
c:
	if q != 0 {
		au = y
		av = q
		aw = y
		ax = q
		goto aj
	}
	goto s
t:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if cr == 0 {
		goto r
	}
	y = by
	q = bz
	goto c
ak:
	by = au
	bz = av
	bA = ax
	goto t
ax:
	by = aB
	bz = aC
	bA = aD
	goto t
u:
	if uint32(aA) < uint32(e) {
		H = aA
		o = aB
		p = aC
		g = aD
		goto al
	}
	goto ax
v:
	aA = bu
	aB = bv
	aC = bw
	aD = bx
	goto u
w:
	bu = I
	bv = o
	bw = p
	bx = g + 2
	goto v
ay:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if cq != Y {
		y = o
		q = p
		goto c
	}
	goto w
am:
	if Y != 32831 {
		goto az
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if cj != 0 {
		goto w
	}
	y = o
	q = p
	goto c
az:
	if Y != 32810 {
		goto ay
	}
	if uint32(e) <= uint32(I) {
		J = I
		goto x
	}
	Z = I
aA:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if ch != 32810 {
		J = Z
		goto x
	}
	ay = Z + 2
	if uint32(ay) < uint32(e) {
		Z = ay
		goto aA
	}
	J = ay
x:
	if J == e {
		goto r
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if ci == 0 {
		goto s
	}
	bl = 2
	bu = J
	bv = J - bl
	bw = g + bl
	bx = g
	goto v
an:
	bn = H + 4
	goto ao
aB:
	if x != ck {
		aA = az
		aB = o
		aC = p
		aD = g + 2
		goto u
	}
	y = o
	q = p
	goto c
ap:
	if aa == 32861 {
		goto aB
	}
	ab = x
	N = az
	goto as
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(bo<<3)+uint32(_consts[51])))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if cm != 0 {
		goto aC
	}
	bp = x
aD:
	bq = bp
	goto ar
aC:
	bp = 1
	goto aD
at:
	if uint32(aa) <= uint32(K) {
		goto aE
	}
	bs = ab
aF:
	L = N + 4
	x = bs
	goto q
aE:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if uint32(K) <= uint32(cp) {
		goto aG
	}
	br = ab
aH:
	bs = br
	goto aF
aG:
	br = 1
	goto aH
au:
	bt = 1
	goto av
S:
	cx = *(*int32)(unsafe.Add(a, uint32(P)+28))
	m.T0[cx].(func(*base.Module, int32))(m, i)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	c = Q
	d = R
	goto a
k:
	A = l0
	aN = aM
aI:
	af = b + 144 + aN
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bJ)
	if bJ == 0 {
		goto g
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	*(*uint8)(unsafe.Add(a, uint32(af+1))) = uint8(bK)
	if bK == 0 {
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	*(*uint8)(unsafe.Add(a, uint32(af+2))) = uint8(bL)
	if bL == 0 {
		goto g
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	*(*uint8)(unsafe.Add(a, uint32(af+3))) = uint8(bM)
	if bM == 0 {
		goto g
	}
	bN = aN + 4
	if bN != 4096 {
		A = A + 8
		aN = bN
		goto aI
	}
	c = 0
	d = b
	goto a
g:
	if bH&64 != 0 {
		goto aJ
	}
	cG = Fn12074(m, b+144, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	bO = cG
aK:
	if bO != 0 {
		goto aL
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	if cI&8 == 0 {
		goto d
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	if cJ == 47 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bP = cK & 61440
	if bP != 16384 {
		goto aM
	}
aN:
	if uint32(l2) < uint32(z+2) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 47
d:
	cT = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cT + 1
	cU = Fn9048(m, l0, l4, l5, b)
	a = m.M
	c = cU
	d = b
	goto a
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	cE = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, b+144, b)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	bO = cE
	goto aK
aL:
	c = 0
	d = b
	goto a
aM:
	if bP != 40960 {
		goto d
	}
	cL = m.G0
	S = cL - 4096
	m.G0 = S
	B = l0
	aO = aQ
aP:
	ag = S + aO
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bQ)
	if bQ == 0 {
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	*(*uint8)(unsafe.Add(a, uint32(ag+1))) = uint8(bR)
	if bR == 0 {
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(B+4))))
	*(*uint8)(unsafe.Add(a, uint32(ag+2))) = uint8(bS)
	if bS == 0 {
		goto h
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(B+6))))
	*(*uint8)(unsafe.Add(a, uint32(ag+3))) = uint8(bT)
	if bT == 0 {
		goto h
	}
	bU = aO + 4
	if bU != 4096 {
		B = B + 8
		aO = bU
		goto aP
	}
	aP = -1
y:
	m.G0 = S + 4096
	if aP != 0 {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cS&61440 != 16384 {
		goto d
	}
	goto aN
h:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	if cM&64 != 0 {
		goto aQ
	}
	cQ = Fn12073(m, S, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	aP = cQ
	goto y
aQ:
	cN = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	cO = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, S, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	aP = cO
	goto y
aO:
	c = 1
	d = b
	goto a
}
func Fn9570(m *base.Module, l0 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[23]))
	U = *(*int32)(unsafe.Add(a, uint32(bQ+p)))
	if U != 0 {
		goto I
	}
	q = *(*int32)(unsafe.Add(a, _consts[52]))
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
	f = Fn9490(m, W)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[52])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + W
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 32
	g = f + 16
M:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(g))) = bN
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bS
	bT = *(*int32)(unsafe.Add(a, _consts[23]))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(bT+bU))) = g
	h = g
	i = T
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == 0 {
		goto r
	}
	bV = Fn9570(m, aC)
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
	cf = Fn9569(m, aP, d, aQ)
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
	Fn11585(m, l0)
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
	cl = *(*int32)(unsafe.Add(a, _consts[23]))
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
	s = *(*int32)(unsafe.Add(a, _consts[52]))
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
	l = Fn9490(m, ai)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[52])) = l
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
	cF = Fn9571(m, bd, an)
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
	bX = Fn9568(m, l0)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[23]))
	aH = *(*int32)(unsafe.Add(a, uint32(b3+aG)))
	if aH != 0 {
		goto af
	}
ag:
	b4 = Fn9568(m, k)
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
	cb = Fn28009(m, B+16, d+16, aM)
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
	b6 = Fn11774(m, d)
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
	ci = *(*int32)(unsafe.Add(a, _consts[23]))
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
	b = Fn9467(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bg = 0
	Fn11260(m, b, bg, 1104, bg)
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
	di = Fn28009(m, R+16, e+16, bD)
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
	dl = Fn11292(m, b, e, N)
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
	cw = Fn9571(m, a9, am)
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
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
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
	cS = Fn9568(m, l0)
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
	cP = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn11320(m, b)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if du&128 != 0 {
		goto aH
	}
	Fn9443(m, b)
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
	dx = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn11878(m, 0, 9037955, c+16)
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
	Fn11878(m, 0, 9037955, c)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto n
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[53])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ<<2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cY
	Fn11880(m, 8567804, c+32)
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
	db = Fn11307(m, b, w, N)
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
	dd = Fn11774(m, e)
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
	Fn28045(m, b)
	a = m.M
	goto o
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	goto aI
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bL
	goto b
}
func Fn9983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cE, b, c, cF, cG, cH, C, h, cI, aW, cJ, al, am, aX, aY, aZ int32
	var D, a0, E, a1, a2, cK, a3, cL, cM, an, cN, cO, w, cP, cQ, cR int32
	var cS, f, F, i, cT, a4, cU, ao, ap, a5, a6, a7, G, a8, H, a9 int32
	var ba, cV, bb, cW, cX, aq, cY, cZ, x, c0, c1, c2, c3, g, I, j int32
	var c4, bc, c5, ar, as, bd, be, bf, J, bg, K, bh, bi, c6, bj, c7 int32
	var c8, at, c9, da, db, dc, dd, au, de, av, df, dg, dh, di, dj, dk int32
	var bk, dl, dm, dn, bl, do, t, dp, bm, dq, aw, ax, bn, bo, bp, L int32
	var bq, N, br, bs, dr, O, ds, dt, bt, y, bu, du, dv, ay, az, bv int32
	var dw, dx, dy, bw, dz, dA, P, k, dB, bx, dC, aA, aB, by, bz, bA int32
	var Q, bB, R, bC, bD, dD, bE, dE, dF, dG, dH, l, u, dI, bF, dJ int32
	var aC, aD, bG, bH, bI, S, bJ, T, bK, v, dK, bL, dL, aE, aF, bM int32
	var bN, bO, U, bP, V, bQ, W, n, dM, bR, dN, aG, aH, bS, bT, bU int32
	var X, bV, Y, bW, bX, dO, bY, dP, dQ, aI, dR, dS, z, dT, dU, dV int32
	var dW, d, Z, o, dX, bZ, dY, aJ, aK, b0, b1, b2, aa, b3, ab, b4 int32
	var b5, dZ, b6, d0, d1, aL, d2, d3, d4, d5, d6, aM, d7, d8, d9, ea int32
	var b7, eb, ec, ed, b8, ee, b9, ef, eg, eh, ei, ac, p, ej, ca, ek int32
	var aN, aO, cb, cc, cd, ad, ce, ae, cf, cg, el, ch, em, en, aP, eo int32
	var ep, A, eq, er, es, et, q, af, r, eu, ci, ev, aQ, aR, cj, ck int32
	var cl, ag, cm, ah, cn, co, ew, cp, ex, ey, aS, ez, eA, B, eB, eC int32
	var eD, eE, e, ai, s, eF, cq, eG, aT, aU, cr, cs, ct, aj, cu, ak int32
	var cv, cw, eH, cx, eI, eJ, aV, eK, eL, eM, eN, eO, cy, eP, cz, cA int32
	var eQ, eR, eS, cB, eT, eU, eV, cC, eW, eX, eY, eZ, cD, e0, e1, e2 int32
	var e3 int64
	cE = m.G0
	b = cE - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11805(m, 25638328)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	cG = *(*int32)(unsafe.Add(a, _consts[55]))
	if cG != c {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, _consts[56]))
	if C != h {
		goto D
	}
	a3 = h
E:
	cL = *(*int32)(unsafe.Add(a, _consts[57]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	an = Fn9659(m, a3, l0, cM, 0, b+96)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if cO == 6 {
		goto F
	}
	cR = Fn11655(m, an)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f = cR
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, _consts[56]))
	if F != i {
		goto G
	}
	bb = i
H:
	cW = *(*int32)(unsafe.Add(a, _consts[57]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aq = Fn9659(m, bb, l0, cX, 1, b+96)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if cZ == 6 {
		goto I
	}
	c2 = Fn11655(m, aq)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	g = c2
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[56]))
	if I != j {
		goto J
	}
	bj = j
K:
	c7 = *(*int32)(unsafe.Add(a, _consts[57]))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	at = Fn9659(m, bj, l0, c8, 1, b+96)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if da == 4 {
		goto L
	}
	dc = Fn11642(m, at, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	au = dc
M:
	de = *(*int32)(unsafe.Add(a, _consts[55]))
	if c == de {
		goto N
	}
	av = 32832
O:
	df = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if df == 1 {
		goto P
	}
Q:
	dh = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[dh].(func(*base.Module, int32, int32, int32, int32))(m, av, g, au, f)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dj&64 != 0 {
		goto t
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = dk - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto t
	}
	Fn9443(m, g)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
t:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dm&64 != 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = dn - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto b
	}
	Fn9443(m, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
b:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cD
	if cD == 0 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e1&-1008 != 0 {
		goto d
	}
	Fn11215(m, l0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
d:
	m.G0 = b + 112
	return -1
a:
	return 0
S:
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	if t != c {
		goto T
	}
U:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(bs)+224))
	O = 0
	Fn10039(m, dr, l0, bs, b+80, O, O, O, O)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, _consts[26]))
	if dt != 0 {
		goto u
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bt == 10 {
		goto V
	}
	bw = bt
W:
	if bw&255 != 6 {
		goto X
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, _consts[56]))
	if P != k {
		goto Y
	}
	bE = k
Z:
	dE = *(*int32)(unsafe.Add(a, _consts[57]))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+120))
	Fn9650(m, bE, l0, dF, b+80)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
u:
	Fn11805(m, b+80)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	if l == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	if c == u {
		goto e
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if dI&1 != 0 {
		goto aa
	}
	bI = c
ab:
	S = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	bJ = base.B2i32(S == u)
	if S == u {
		T = bJ
		goto f
	}
	if S != 0 {
		bI = S
		goto ab
	}
	T = bJ
f:
	bK = T
ac:
	if bK != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[61]))
	if c == v {
		goto e
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if dK&1 != 0 {
		goto ad
	}
	bO = c
ae:
	U = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = base.B2i32(U == v)
	if U == v {
		V = bP
		goto g
	}
	if U != 0 {
		bO = U
		goto ae
	}
	V = bP
g:
	bQ = V
af:
	if bQ == 0 {
		b9 = 0
		goto v
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, _consts[56]))
	if W != n {
		goto ag
	}
	bY = n
ah:
	dP = *(*int32)(unsafe.Add(a, _consts[57]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aI = Fn9659(m, bY, l, dQ, 1, b+96)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if dS == 6 {
		goto ai
	}
	dV = Fn11655(m, aI)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	d = dV
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	if Z != o {
		goto aj
	}
	b6 = o
ak:
	d0 = *(*int32)(unsafe.Add(a, _consts[57]))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	aL = Fn9659(m, b6, l, d1, 1, b+96)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if d3 == 4 {
		goto al
	}
	d5 = Fn11642(m, aL, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aM = d5
am:
	if d == 0 {
		b9 = aM
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d9
	if d7 != 0 {
		goto an
	}
	b7 = 0
ao:
	Fn9984(m, 2, b7, aM, 9256190, b+32)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ec&64 != 0 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = ed - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	if ac != p {
		goto ap
	}
	ch = p
aq:
	em = *(*int32)(unsafe.Add(a, _consts[57]))
	en = *(*int32)(unsafe.Add(a, uint32(em)+120))
	aP = Fn9659(m, ch, l0, en, 1, b+96)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if ep == 6 {
		goto ar
	}
	es = Fn11655(m, aP)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	q = es
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	if af != r {
		goto as
	}
	cp = r
at:
	ex = *(*int32)(unsafe.Add(a, _consts[57]))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aS = Fn9659(m, cp, l0, ey, 1, b+96)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if eA == 6 {
		goto au
	}
	eD = Fn11655(m, aS)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	e = eD
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	if ai != s {
		goto av
	}
	cx = s
aw:
	eI = *(*int32)(unsafe.Add(a, _consts[57]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	aV = Fn9659(m, cx, l0, eJ, 1, b+96)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if eL == 4 {
		goto ax
	}
	eN = Fn11642(m, aV, 0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cy = eN
ay:
	if e != 0 {
		goto az
	}
	cA = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn9984(m, l1|32768, cA, cy, 8641033, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if eR&64 != 0 {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	cB = eS - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto z
	}
	Fn9443(m, q)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
z:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if eU&64 != 0 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = eV - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto b
B:
	cH = *(*int32)(unsafe.Add(a, _consts[62]))
	if c != cH {
		goto S
	}
	goto C
D:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if cI&1 != 0 {
		goto aB
	}
	aZ = C
aC:
	D = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a0 = base.B2i32(D == h)
	if D == h {
		E = a0
		goto h
	}
	if D != 0 {
		aZ = D
		goto aC
	}
	E = a0
h:
	a1 = E
aD:
	if a1&1 != 0 {
		goto aE
	}
	a2 = 25640016
aF:
	cK = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cK
	goto E
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+272))
	if aW == 0 {
		goto aG
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(C)+288))
	al = cJ
	am = aW - 1
aH:
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	aY = base.B2i32(aX == h)
	if aX == h {
		E = aY
		goto h
	}
	if am != 0 {
		al = al + 4
		am = am - 1
		goto aH
	}
	E = aY
	goto h
aG:
	a1 = 0
	goto aD
aE:
	a2 = 25639892
	goto aF
F:
	w = *(*int32)(unsafe.Add(a, uint32(an)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cP&64 != 0 {
		f = w
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ + 1
	f = w
	goto r
G:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if cT&1 != 0 {
		goto aI
	}
	a7 = F
aJ:
	G = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = base.B2i32(G == i)
	if G == i {
		H = a8
		goto i
	}
	if G != 0 {
		a7 = G
		goto aJ
	}
	H = a8
i:
	a9 = H
aK:
	if a9&1 != 0 {
		goto aL
	}
	ba = 25640016
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cV
	goto H
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+272))
	if a4 == 0 {
		goto aN
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)+288))
	ao = cU
	ap = a4 - 1
aO:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = base.B2i32(a5 == i)
	if a5 == i {
		H = a6
		goto i
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap - 1
		goto aO
	}
	H = a6
	goto i
aN:
	a9 = 0
	goto aK
aL:
	ba = 25639892
	goto aM
I:
	x = *(*int32)(unsafe.Add(a, uint32(aq)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if c0&64 != 0 {
		g = x
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c1 + 1
	g = x
	goto s
J:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if c4&1 != 0 {
		goto aP
	}
	bf = I
aQ:
	J = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = base.B2i32(J == j)
	if J == j {
		K = bg
		goto j
	}
	if J != 0 {
		bf = J
		goto aQ
	}
	K = bg
j:
	bh = K
aR:
	if bh&1 != 0 {
		goto aS
	}
	bi = 25640016
aT:
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = c6
	goto K
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(I)+272))
	if bc == 0 {
		goto aU
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+288))
	ar = c5
	as = bc - 1
aV:
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	be = base.B2i32(bd == j)
	if bd == j {
		K = be
		goto j
	}
	if as != 0 {
		ar = ar + 4
		as = as - 1
		goto aV
	}
	K = be
	goto j
aU:
	bh = 0
	goto aR
aS:
	bi = 25639892
	goto aT
L:
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	au = db
	goto M
N:
	av = 32772
	goto O
P:
	Fn11617(m, av, g, au, f)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto Q
aW:
	if c == 25640040 {
		goto b
	}
	if c == 25640372 {
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eX
	Fn11872(m, l1, 9035339, b - -64)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto b
T:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if dp&1 != 0 {
		goto aX
	}
	bp = c
aY:
	L = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	bq = base.B2i32(L == t)
	if L == t {
		N = bq
		goto k
	}
	if L != 0 {
		bp = L
		goto aY
	}
	N = bq
k:
	br = N
aZ:
	if br == 0 {
		goto aW
	}
	goto U
aX:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if bm == 0 {
		goto a0
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+288))
	aw = dq
	ax = bm - 1
a1:
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	bo = base.B2i32(bn == t)
	if bn == t {
		N = bo
		goto k
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax - 1
		goto a1
	}
	N = bo
	goto k
a0:
	br = 0
	goto aZ
V:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if bu == 1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bu - 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	dw = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	if bv&65280 == 0 {
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dx + 1
A:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	bw = dy
	goto W
a2:
	e3 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	du = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	Fn9486(m, y)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto A
X:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	Fn11872(m, 2, 8757998, b+48)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto u
Y:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if dB&1 != 0 {
		goto a3
	}
	bA = P
a4:
	Q = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	bB = base.B2i32(Q == k)
	if Q == k {
		R = bB
		goto l
	}
	if Q != 0 {
		bA = Q
		goto a4
	}
	R = bB
l:
	bC = R
a5:
	if bC&1 != 0 {
		goto a6
	}
	bD = 25640016
a7:
	dD = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dD
	goto Z
a3:
	bx = *(*int32)(unsafe.Add(a, uint32(P)+272))
	if bx == 0 {
		goto a8
	}
	dC = *(*int32)(unsafe.Add(a, uint32(P)+288))
	aA = dC
	aB = bx - 1
a9:
	by = *(*int32)(unsafe.Add(a, uint32(aA)))
	bz = base.B2i32(by == k)
	if by == k {
		R = bz
		goto l
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB - 1
		goto a9
	}
	R = bz
	goto l
a8:
	bC = 0
	goto a5
a6:
	bD = 25639892
	goto a7
v:
	ef = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eg
	Fn9984(m, 2, 0, b9, 9256190, b+16)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto c
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if bF == 0 {
		goto ba
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+288))
	aC = dJ
	aD = bF - 1
bb:
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	bH = base.B2i32(bG == u)
	if bG == u {
		T = bH
		goto f
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD - 1
		goto bb
	}
	T = bH
	goto f
ba:
	bK = 0
	goto ac
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if bL == 0 {
		goto bc
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+288))
	aE = dL
	aF = bL - 1
bd:
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	bN = base.B2i32(bM == v)
	if bM == v {
		V = bN
		goto g
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF - 1
		goto bd
	}
	V = bN
	goto g
bc:
	bQ = 0
	goto af
ag:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if dM&1 != 0 {
		goto be
	}
	bU = W
bf:
	X = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bV = base.B2i32(X == n)
	if X == n {
		Y = bV
		goto m
	}
	if X != 0 {
		bU = X
		goto bf
	}
	Y = bV
m:
	bW = Y
bg:
	if bW&1 != 0 {
		goto bh
	}
	bX = 25640016
bi:
	dO = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = dO
	goto ah
be:
	bR = *(*int32)(unsafe.Add(a, uint32(W)+272))
	if bR == 0 {
		goto bj
	}
	dN = *(*int32)(unsafe.Add(a, uint32(W)+288))
	aG = dN
	aH = bR - 1
bk:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	bT = base.B2i32(bS == n)
	if bS == n {
		Y = bT
		goto m
	}
	if aH != 0 {
		aG = aG + 4
		aH = aH - 1
		goto bk
	}
	Y = bT
	goto m
bj:
	bW = 0
	goto bg
bh:
	bX = 25639892
	goto bi
ai:
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dT&64 != 0 {
		d = z
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = dU + 1
	d = z
	goto w
aj:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if dX&1 != 0 {
		goto bl
	}
	b2 = Z
bm:
	aa = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b3 = base.B2i32(aa == o)
	if aa == o {
		ab = b3
		goto n
	}
	if aa != 0 {
		b2 = aa
		goto bm
	}
	ab = b3
n:
	b4 = ab
bn:
	if b4&1 != 0 {
		goto bo
	}
	b5 = 25640016
bp:
	dZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = dZ
	goto ak
bl:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+272))
	if bZ == 0 {
		goto bq
	}
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	aJ = dY
	aK = bZ - 1
br:
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = base.B2i32(b0 == o)
	if b0 == o {
		ab = b1
		goto n
	}
	if aK != 0 {
		aJ = aJ + 4
		aK = aK - 1
		goto br
	}
	ab = b1
	goto n
bq:
	b4 = 0
	goto bn
bo:
	b5 = 25639892
	goto bp
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = d4
	goto am
an:
	b7 = d
	goto ao
ap:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ej&1 != 0 {
		goto bs
	}
	cd = ac
bt:
	ad = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	ce = base.B2i32(ad == p)
	if ad == p {
		ae = ce
		goto o
	}
	if ad != 0 {
		cd = ad
		goto bt
	}
	ae = ce
o:
	cf = ae
bu:
	if cf&1 != 0 {
		goto bv
	}
	cg = 25640016
bw:
	el = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = el
	goto aq
bs:
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+272))
	if ca == 0 {
		goto bx
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+288))
	aN = ek
	aO = ca - 1
by:
	cb = *(*int32)(unsafe.Add(a, uint32(aN)))
	cc = base.B2i32(cb == p)
	if cb == p {
		ae = cc
		goto o
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO - 1
		goto by
	}
	ae = cc
	goto o
bx:
	cf = 0
	goto bu
bv:
	cg = 25639892
	goto bw
ar:
	A = *(*int32)(unsafe.Add(a, uint32(aP)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if eq&64 != 0 {
		q = A
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = er + 1
	q = A
	goto x
as:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if eu&1 != 0 {
		goto bz
	}
	cl = af
bA:
	ag = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	cm = base.B2i32(ag == r)
	if ag == r {
		ah = cm
		goto p
	}
	if ag != 0 {
		cl = ag
		goto bA
	}
	ah = cm
p:
	cn = ah
bB:
	if cn&1 != 0 {
		goto bC
	}
	co = 25640016
bD:
	ew = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = ew
	goto at
bz:
	ci = *(*int32)(unsafe.Add(a, uint32(af)+272))
	if ci == 0 {
		goto bE
	}
	ev = *(*int32)(unsafe.Add(a, uint32(af)+288))
	aQ = ev
	aR = ci - 1
bF:
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ck = base.B2i32(cj == r)
	if cj == r {
		ah = ck
		goto p
	}
	if aR != 0 {
		aQ = aQ + 4
		aR = aR - 1
		goto bF
	}
	ah = ck
	goto p
bE:
	cn = 0
	goto bB
bC:
	co = 25639892
	goto bD
au:
	B = *(*int32)(unsafe.Add(a, uint32(aS)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if eB&64 != 0 {
		e = B
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eC + 1
	e = B
	goto y
av:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if eF&1 != 0 {
		goto bG
	}
	ct = ai
bH:
	aj = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cu = base.B2i32(aj == s)
	if aj == s {
		ak = cu
		goto q
	}
	if aj != 0 {
		ct = aj
		goto bH
	}
	ak = cu
q:
	cv = ak
bI:
	if cv&1 != 0 {
		goto bJ
	}
	cw = 25640016
bK:
	eH = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = eH
	goto aw
bG:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+272))
	if cq == 0 {
		goto bL
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+288))
	aT = eG
	aU = cq - 1
bM:
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	cs = base.B2i32(cr == s)
	if cr == s {
		ak = cs
		goto q
	}
	if aU != 0 {
		aT = aT + 4
		aU = aU - 1
		goto bM
	}
	ak = cs
	goto q
bL:
	cv = 0
	goto bI
bJ:
	cw = 25639892
	goto bK
ax:
	eM = *(*int32)(unsafe.Add(a, uint32(aV)))
	cy = eM
	goto ay
az:
	eP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eP != 0 {
		goto bN
	}
	cz = 0
bO:
	cA = cz
	goto aA
bN:
	cz = e
	goto bO
R:
	Fn11600(m, l0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, Q, R, aK, S, aL, aM, aN, x, aO, aP, aQ, y, T, U, aR int32
	var aS, aT, z, aU, aV, b, aW, A, V, f, W, aX, X, aY, aZ, a0 int32
	var o, a1, a2, a3, a4, Y, a5, i, Z, aa, a6, B, a7, C, p, a8 int32
	var ab, a9, ba, bb, q, bc, bd, be, bf, ac, bg, D, bh, ad, bi, bj int32
	var bk, E, bl, F, bm, bn, ae, af, ag, ah, bo, bp, G, bq, ai, c int32
	var aj, ak, e, d, al, br, bs, r, j, bt, am, s, g, an, t, bu int32
	var ao, h, ap, bv, aq, bw, bx, by, u, bz, bA, bB, bC, ar, as, bD int32
	var at, bE, bF, bG, H, bH, bI, au, I, av, bJ, bK, k, aw, ax, bL int32
	var bM, ay, bN, bO, bP, J, bQ, bR, az, aA, bS, aB, bT, bU, bV, K int32
	var bW, aC, bX, bY, aD, aE, aF, L, aG, v, bZ, N, b0, b1, aH, O int32
	var b2, aI, b3, b4, b5, P, b6, b7, b8, l, aJ, b9, ca, w int32
	var cb, cc int64
	n = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q == n {
		w = n
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R&2097152 != 0 {
		goto o
	}
	y = Q
	T = R
p:
	if T&4194304 != 0 {
		goto q
	}
	b = y
r:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aW == 1 {
		w = n
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A&1048576 != 0 {
		i = A
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		i = A
		goto h
	}
	f = l0 + 57
	W = V
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aX != 0 {
		goto t
	}
u:
	Y = W - 1
	if Y != 0 {
		f = f + 16
		W = Y
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = a5
h:
	if i&524288 == 0 {
		D = i
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == aa {
		D = i
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = 0
v:
	p = C + (l0 + a6<<(uint(B)%32) + a7<<(uint(B)%32))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+57))))
	if a8 != 0 {
		goto w
	}
x:
	ac = C + 16
	if (Z-aa)<<(uint(B)%32) != ac {
		C = ac
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = bg
i:
	if D&134217728 != 0 {
		goto y
	}
z:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(F)+24)))
	if bm == 149 {
		goto A
	}
	ae = F
B:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ag = ae - af
	ah = base.I32_div_s(ag, int32(28))
	if l1 != 0 {
		goto C
	}
	aD = af
	aE = F
D:
	if aD == aE {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == 0 {
		goto d
	}
	L = 8
	aG = 0
	v = aF
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = bZ + L
	b0 = *(*int32)(unsafe.Add(a, uint32(N-4)))
	if uint32(ah) < uint32(b0) {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(b1) <= uint32(ah) {
		l = v
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(N-8)))
	if aH&6 != 0 {
		l = v
		goto e
	}
	O = l0 + aH&-8
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if b2 == 0 {
		l = v
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aI == b3 {
		goto F
	}
	P = aI
G:
	cc = *(*int64)(unsafe.Add(a, uint32(O)))
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(P))) = cc
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b7 + 16
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = b8
e:
	aJ = aG + 1
	if uint32(aJ) < uint32(l) {
		L = L + 12
		aG = aJ
		v = l
		goto E
	}
d:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if b9&16 == 0 {
		w = n
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = ca
c:
	return w
o:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if S == aL {
		goto H
	}
	x = S
I:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO + 16
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = aP
	T = aQ
	goto p
H:
	Fn11225(m, l2)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(l2)))
		x = aN
		goto I
	}
a:
	return 0
q:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U == aR {
		goto J
	}
	z = U
K:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(z))) = y - 48
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aU + 16
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = aV
	goto r
J:
	Fn11225(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = aT
	goto K
t:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if X == aY {
		goto L
	}
	o = X
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(f-5)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f-9)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f-1)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4 + 16
	goto u
L:
	Fn11225(m, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = a0
	goto M
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ab == a9 {
		goto N
	}
	q = ab
O:
	bc = *(*int32)(unsafe.Add(a, uint32(p+48)))
	bd = *(*int32)(unsafe.Add(a, uint32(p+52)))
	be = *(*int32)(unsafe.Add(a, uint32(p+56)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf + 16
	goto x
N:
	Fn11225(m, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = bb
	goto O
y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ad == bi {
		goto P
	}
	E = ad
Q:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl + 16
	goto z
P:
	Fn11225(m, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = bk
	goto Q
A:
	bn = *(*int32)(unsafe.Add(a, _consts[45]))
	ae = bn
	goto B
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	G = bp + ag
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	switch bq - 59 {
	case 0, 2, 9, 10, 53, 54, 59, 69:
		goto R
	default:
		ai = G
	}
S:
	c = l1
	aj = ai
T:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = aj
	d = 0
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch al - 50 {
	case 0, 15, 16, 17, 56, 66, 67, 70, 135:
		goto U
	default:
		r = d
	case 9, 11, 18, 19, 62, 63, 68, 78:
		goto V
	case 10, 79, 80, 81, 152, 162:
		goto W
	case 69, 115, 149:
		goto X
	}
f:
	e = e - 28
	d = r
	goto j
R:
	ai = G - 28
	goto S
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aD = bY
	aE = bX
	goto D
b:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bt == 0 {
		ao = e
		goto k
	}
	am = al
	s = e - 28
	g = 0
Z:
	an = am & 255
	switch an - 59 {
	case 0, 2, 9, 10, 53, 54, 59, 69:
		goto aa
	case 1, 70, 71, 72:
		goto l
	case 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		t = g
		goto g
	default:
	}
	switch an - 202 {
	case 0, 10:
		goto l
	default:
		t = g
	}
g:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(s+24))))
	am = bu
	s = s - 28
	g = t
	goto Z
ab:
	j = 0
	goto b
W:
	r = d + 1
	goto f
X:
	if d != 0 {
		r = d
		goto f
	}
	j = ak
	goto b
U:
	if d != 0 {
		r = d
		goto f
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	if br == 1 {
		j = ak
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e+8)))
	j = bs
	goto b
V:
	if d == 0 {
		goto ab
	}
	e = e - 28
	d = d - 1
	goto j
k:
	if j != 0 {
		goto ac
	}
ad:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if as&2097152 != 0 {
		goto ae
	}
	au = as
af:
	if au&134217728 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if av == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	k = bK
	aw = av
ag:
	ax = k + 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bL == 0 {
		goto n
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if bM == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ay == bN {
		goto ah
	}
	J = ay
ai:
	cb = *(*int64)(unsafe.Add(a, uint32(k)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(J))) = cb
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR + 16
n:
	az = aw - 1
	if az != 0 {
		k = k + (bJ<<1&8 ^ 24)
		aw = az
		goto ag
	}
m:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+6)))
	if bS&64 != 0 {
		goto aj
	}
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aC != 0 {
		c = aC
		aj = ao
		goto T
	}
	goto Y
aa:
	if g == 0 {
		ao = s
		goto k
	}
	t = g - 1
	goto g
l:
	t = g + 1
	goto g
ac:
	h = c + 57
	ap = j
al:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bv != 0 {
		goto am
	}
an:
	ar = ap - 1
	if ar != 0 {
		h = h + 16
		ap = ar
		goto al
	}
	goto ad
am:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aq == bw {
		goto ao
	}
	u = aq
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(h-5)))
	bA = *(*int32)(unsafe.Add(a, uint32(h-9)))
	bB = *(*int32)(unsafe.Add(a, uint32(h-1)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bC + 16
	goto an
ao:
	Fn11225(m, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = by
	goto ap
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if at == bE {
		goto aq
	}
	H = at
ar:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 16
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = bI
	goto af
aq:
	Fn11225(m, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = bG
	goto ar
ah:
	Fn11225(m, l2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = bP
	goto ai
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aB == bT {
		goto as
	}
	K = aB
at:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(K))) = aA - 48
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 16
	goto ak
as:
	Fn11225(m, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = bV
	goto at
F:
	Fn11225(m, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = b5
	goto G
}
func Fn12765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bE, k, bF, bG, as, at, au, b, v, l, D, e, E, c, F, bH int32
	var q, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, P, av int32
	var W, X, bV, aw, ax, ay, az, aA, bW, bX, aB, bY, bZ, b0, b1, aC int32
	var b2, b3, b4, b5, b6, b7, Y, b8, b9, ca, cb, o, w, G, Q, cc int32
	var R, cd, ce, cf, Z, S, cg, ch, aD, z, ci, H, I, aa, aE, J int32
	var K, ab, aF, aG, ac, ad, cj, i, aH, ae, af, ck, cl, aI, cm, aJ int32
	var aK, aL, aM, ag, aN, ah, ai, cn, co, aO, cp, aP, aQ, aR, aS, aj int32
	var aT, ak, al, cq, cr, aU, cs, aV, aW, aX, aY, aZ, ct, a0, T, L int32
	var cu, cv, a1, p, x, am, cw, cx, cy, cz, cA, A, cB, cC, U, cD int32
	var cE, cF, cG, a2, y, r, a3, an, a4, a5, B, a6, a7, n, g, j int32
	var cH, cI, a8, a9, cJ, cK, cL, cM, cN, cO, cP, ba, ao, cQ, bb, bc int32
	var cR, bd, be, cS, cT, N, bf, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, bg, c7, c8, c9, da, db, dc, dd, de, df, bh, bi int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, bj, dp, bk, bl, dq, dr, ds int32
	var dt, du, dv, bm, dw, dx, bn, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, bo, dK, bp, ap, dL, dM, aq, bq, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, br, ek, el, d int32
	var f, bs, h, O, V, em, en, eo, bt, ep, eq, s, er, C, es, bu int32
	var et, eu, bv, ev, ew, ex, bw, t, u, ey, ez, bx, by, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, bz, bA, bB, eK, eL, eM, bC, ar, bD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bL, bO, bT, bW, b0, b3, cH, cJ, cL, cO, cV, cY, c0, c5, c9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dc, de, dg, di, dl, dn, dr, dt, dz, dB, dE, dI, dO, dS, dV, dX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d0, d3, d6, d9, eb, ed, eg, ei, ek, en, ew, ey, eA, eC, eF, eH
	_ = eL
	bE = m.G0
	k = bE - 32
	m.G0 = k
	Fn12462(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	as = l1
	at = bG
	au = 0
w:
	v = as
	D = at
	E = au
	F = 0
	b = v
	l = D
	e = E
	c = F
k:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bH - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	default:
		d = e
		f = c
	case 6:
		goto C
	case 7:
		goto D
	case 8, 12:
		goto E
	}
b:
	if l1 == b {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bs != 0 {
		v = bs
		E = d
		F = f
		b = v
		e = E
		c = F
		goto k
	}
	h = l
	O = d
F:
	V = *(*int32)(unsafe.Add(a, uint32(h)+20))
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch em - 9 {
	case 0, 4:
		goto G
	default:
	}
	if l3 == 0 {
		goto o
	}
	bt = 0
	ep = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ep != 0 {
		t = bt
		u = bt
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = Fn12739(m, eq)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if s == 0 {
		goto o
	}
	C = 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	if es != 0 {
		t = C
		u = s
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	et = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	switch et - 3 {
	case 0, 2:
		t = C
		u = s
		goto e
	default:
	}
	eu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.B2i32(bu == eu)&base.B2i32(h != O) != 0 {
		t = C
		u = s
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bv == 0 {
		t = C
		u = s
		goto e
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if ev == 112 {
		t = C
		u = s
		goto e
	}
	ew = Fn12653(m, l0, 1, 9356698)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	t = C
	u = s
e:
	ey = Fn12653(m, l0, 2, 9214209)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bx == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if by == 0 {
		goto p
	}
	eA = Fn12685(m, l0, by)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = Fn12653(m, l0, 1, 9159778)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
p:
	eE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eF = Fn12685(m, l0, eE)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = Fn12653(m, l0, 1, 9156401)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if eJ != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bz == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 3 {
		goto d
	}
	if bA == 5 {
		goto d
	}
	if V == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bB == 0 {
		goto d
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eK == 112 {
		goto d
	}
	eL = Fn12653(m, l0, 1, 9356698)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
d:
	if h != O {
		goto H
	}
	bC = 0
I:
	ar = bC
J:
	if l1 == h {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bD == 0 {
		h = V
		O = ar
		goto F
	}
	as = bD
	at = V
	au = ar
	goto w
a:
	return
h:
	m.G0 = k + 32
	return
A:
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if br == 0 {
		d = e
		f = c
		goto b
	}
	ek = Fn12685(m, l0, br)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	d = e
	f = c
	goto b
B:
	ed = Fn12653(m, l0, 1, 9273732)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = Fn12685(m, l0, ef)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = Fn12653(m, l0, 1, 9158226)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	d = e
	f = c
	goto b
C:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dZ == 0 {
		d = e
		f = c
		goto b
	}
	d0 = Fn12653(m, l0, 2, 9139490)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d3 = Fn12685(m, l0, d2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d5 != 0 {
		goto K
	}
L:
	eb = Fn12653(m, l0, 1, 9156401)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	d = e
	f = c
	goto b
D:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dR == 0 {
		d = e
		f = c
		goto b
	}
	dS = Fn12653(m, l0, 4, 9227306)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dV = Fn12685(m, l0, dU)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = Fn12653(m, l0, 3, 9156203)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	d = e
	f = c
	goto b
z:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq == 0 {
		d = e
		f = c
		goto b
	}
	bq = 0
	dN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(c == bq)&base.B2i32(dN != 23249749) == bq {
		goto M
	}
	Fn12652(m, l0, aq, -1, 4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	d = e
	f = 0
	goto b
y:
	Fn12766(m, l0, b)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	d = e
	f = c
	goto b
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if b5 == l {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b6 == 0 {
		goto q
	}
	Fn12765(m, l0, b, l2, l3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = e
	f = c
	goto b
E:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q != 0 {
		goto N
	}
O:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 0 {
		goto P
	}
	b3 = Fn12653(m, l0, 1, 9356698)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = e
	f = c
	goto b
N:
	bI = Fn12653(m, l0, 10, 9296343)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = Fn12685(m, l0, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if bN != 0 {
		goto Q
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if P == 0 {
		goto l
	}
	av = 8493923
	if P != av {
		goto R
	}
S:
	az = 0
T:
	aA = az
U:
	if aA == 0 {
		goto l
	}
	bW = Fn12653(m, l0, 8, 9295663)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aB = q + 56
V:
	bY = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn12686(m, l0, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
l:
	b0 = Fn12653(m, l0, 2, 9338003)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto O
Q:
	bO = Fn12653(m, l0, 8, 9296577)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	Fn12686(m, l0, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if bS == 0 {
		goto l
	}
	bT = Fn12653(m, l0, 1, 9300121)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = q + 56
	goto V
R:
	if P == 0 {
		goto W
	}
	W = P
	X = av
X:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ax = bV - aw
	if ax != 0 {
		az = ax
		goto T
	}
	ay = 1
	if aw != 0 {
		W = W + ay
		X = X + ay
		goto X
	}
	goto S
W:
	aA = -1
	goto U
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if b2 == l {
		v = aC
		D = b
		b = v
		l = D
		goto k
	}
	d = e
	f = c
	goto b
q:
	Y = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b8 == Y {
		goto Y
	}
	o = Y
Z:
	w = 1
	if l2 == 0 {
		n = Y
		g = e
		j = w
		goto c
	}
	G = k + 12
	Q = 0
	cc = m.G0
	R = cc - 16
	m.G0 = R
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cd != 1 {
		i = Q
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = Fn12695(m, ce, 8995615)
	a = m.M
	if cf != 0 {
		i = Q
		goto i
	}
	Z = Fn12763(m, b, R+12)
	a = m.M
	if Z == 0 {
		i = Q
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if S == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if cg != 3 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if ch != 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if aD != 0 {
		z = aD
		goto aa
	}
m:
	z = 9357320
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if ci == 0 {
		goto ab
	}
	cj = Fn12761(m, z, k+20)
	a = m.M
	if cj == 0 {
		i = Q
		goto i
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	i = 1
i:
	m.G0 = R + 16
	aH = 9081882
	if l2 != aH {
		goto ad
	}
ae:
	aL = 0
af:
	aM = aL
ag:
	if aM == 0 {
		n = i
		g = e
		j = w
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = 8949749
	if ag != aN {
		goto ah
	}
ai:
	aR = 0
aj:
	aS = aR
ak:
	if aS != 0 {
		n = i
		g = e
		j = w
		goto c
	}
	if l == 0 {
		n = i
		g = e
		j = w
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = 8709582
	if aj != aT {
		goto al
	}
am:
	aX = 0
an:
	aY = aX
ao:
	if aY != 0 {
		n = i
		g = e
		j = w
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aZ == 0 {
		n = i
		g = e
		j = w
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if ct|e != 0 {
		n = i
		g = e
		j = w
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a0 == 0 {
		goto ap
	}
	T = a0
aq:
	L = 0
	cu = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cv = Fn12695(m, cu, 8995615)
	a = m.M
	if cv != 0 {
		B = L
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+44))
	if a1 == 0 {
		B = L
		goto j
	}
	p = a1
	x = L
	am = L
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if cw != 0 {
		y = x
		r = am
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cy = Fn12695(m, cx, 8480112)
	a = m.M
	if cy == 0 {
		goto as
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cA = Fn12695(m, cz, 8460466)
	a = m.M
	if cA != 0 {
		goto at
	}
	A = p
au:
	cB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cC = Fn12695(m, cB, 8426702)
	a = m.M
	if cC != 0 {
		y = x
		r = A
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if U == 0 {
		y = x
		r = A
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if cD != 3 {
		y = x
		r = A
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if cE != 0 {
		y = x
		r = A
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(U)+40))
	cG = Fn12695(m, cF, 8816243)
	a = m.M
	if cG != 0 {
		goto av
	}
	a2 = 1
aw:
	y = a2
	r = A
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if a3 != 0 {
		p = a3
		x = y
		am = r
		goto ar
	}
	an = 0
	if y == an {
		B = an
		goto j
	}
	if r == 0 {
		B = an
		goto j
	}
	a4 = 1
	a5 = r
ax:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = a4
	B = a5
j:
	a6 = base.B2i32(B != 0)
	if B != 0 {
		n = i
		g = L
		j = a6
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if a7 != 0 {
		T = a7
		goto aq
	}
	n = i
	g = b
	j = a6
c:
	cH = Fn12653(m, l0, 1, 9156972)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a8 == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if a9 == 0 {
		goto r
	}
	cJ = Fn12685(m, l0, a9)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn12653(m, l0, 1, 9159778)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
r:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = Fn12685(m, l0, cN)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ba != 0 {
		goto ay
	}
az:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bc != 0 {
		goto aA
	}
aB:
	if o != 0 {
		goto aC
	}
aD:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c8 != 0 {
		goto aE
	}
	if j == 0 {
		goto aF
	}
	de = Fn12653(m, l0, 3, 9214208)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
aG:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bh == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if bi == 0 {
		goto s
	}
	dg = Fn12685(m, l0, bi)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn12653(m, l0, 1, 9159778)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
s:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dl = Fn12685(m, l0, dk)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
aH:
	dn = Fn12653(m, l0, 1, 9156401)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if l3 == 0 {
		d = g
		f = c
		goto b
	}
	if o == 0 {
		d = g
		f = c
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bj == 0 {
		d = g
		f = c
		goto b
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+10)))
	if dp != 0 {
		d = g
		f = c
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk == 3 {
		d = g
		f = c
		goto b
	}
	if bk == 5 {
		d = g
		f = c
		goto b
	}
	if l == 0 {
		d = g
		f = c
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bl == 0 {
		d = g
		f = c
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dq == 112 {
		d = g
		f = c
		goto b
	}
	dr = Fn12653(m, l0, 1, 9356698)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	d = g
	f = c
	goto b
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ca = Fn12739(m, b9)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	o = ca
	goto Z
ab:
	H = Fn28022(m, z)
	a = m.M
	if H == 0 {
		goto aI
	}
	I = 0
aJ:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(I+z))))
	if aa != 32 {
		goto aK
	}
aL:
	aE = I + 1
	if H != aE {
		I = aE
		goto aJ
	}
	J = H
t:
	K = H
aM:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(K+(z-1)))))
	if ab != 32 {
		goto aN
	}
aO:
	aF = K - 1
	if aF != 0 {
		K = aF
		goto aM
	}
	aG = J
aP:
	ac = aG
	ad = 0
u:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ac
	goto ac
aI:
	aG = 0
	goto aP
aK:
	if aa == 11 {
		J = I
		goto t
	}
	if uint32((aa-14)&255) < 251 {
		J = I
		goto t
	}
	goto aL
aN:
	if ab == 11 {
		ac = J
		ad = K
		goto u
	}
	if uint32((ab-14)&255) < 251 {
		ac = J
		ad = K
		goto u
	}
	goto aO
ad:
	if l2 == 0 {
		goto aQ
	}
	ae = l2
	af = aH
aR:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[63]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[63]))))
	aJ = cl - cm
	if aJ != 0 {
		aL = aJ
		goto af
	}
	aK = 1
	if aI != 0 {
		ae = ae + aK
		af = af + aK
		goto aR
	}
	goto ae
aQ:
	aM = -1
	goto ag
ah:
	if ag == 0 {
		goto aS
	}
	ah = ag
	ai = aN
aT:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[63]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[63]))))
	aP = co - cp
	if aP != 0 {
		aR = aP
		goto aj
	}
	aQ = 1
	if aO != 0 {
		ah = ah + aQ
		ai = ai + aQ
		goto aT
	}
	goto ai
aS:
	aS = -1
	goto ak
al:
	if aj == 0 {
		goto aU
	}
	ak = aj
	al = aT
aV:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[63]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[63]))))
	aV = cr - cs
	if aV != 0 {
		aX = aV
		goto an
	}
	aW = 1
	if aU != 0 {
		ak = ak + aW
		al = al + aW
		goto aV
	}
	goto am
aU:
	aY = -1
	goto ao
ap:
	n = i
	g = b
	j = 0
	goto c
as:
	a4 = 0
	a5 = p
	goto ax
at:
	A = am
	goto au
av:
	a2 = x
	goto aw
ay:
	ao = ba
aW:
	Fn12768(m, l0, ao, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bb != 0 {
		ao = bb
		goto aW
	}
	goto az
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+24))
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = bc
aX:
	if N == cT {
		goto aY
	}
	bf = 0
aZ:
	if bf == 0 {
		goto a0
	}
	cV = Fn12653(m, l0, 1, 9300121)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cY = Fn12685(m, l0, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn12653(m, l0, 2, 9285711)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn12652(m, l0, be, cS, 5)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn12652(m, l0, l2, -1, 5)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn12652(m, l0, be+bd, cR-bd, 5)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn12653(m, l0, 1, 9287909)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
a1:
	bg = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if bg != 0 {
		N = bg
		goto aX
	}
	goto aB
aY:
	bf = n
	goto aZ
a0:
	Fn12766(m, l0, N)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto a1
aE:
	dt = Fn12653(m, l0, 1, 9156401)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if l3 != 0 {
		goto a2
	}
a3:
	if j != 0 {
		goto n
	}
	dB = Fn12653(m, l0, 15, 9285406)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn12652(m, l0, l2, -1, 5)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = Fn12653(m, l0, 2, 9156400)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if l3 == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	switch dH - 3 {
	case 0, 2:
		goto n
	default:
	}
	dI = Fn12653(m, l0, 1, 9356698)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
n:
	if o == 0 {
		ap = c
		goto v
	}
g:
	bo = 1
	dK = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if bo < dK {
		goto a4
	}
	bp = c
a5:
	ap = bp
v:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = dL
	D = b
	E = g
	F = ap
	b = v
	l = D
	e = E
	c = F
	goto k
aC:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	if c7 != 0 {
		goto aH
	}
	goto aD
aF:
	c9 = Fn12653(m, l0, 16, 9285405)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn12652(m, l0, l2, -1, 5)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn12653(m, l0, 4, 9214207)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aG
a2:
	if j != 0 {
		goto a6
	}
a7:
	dz = Fn12653(m, l0, 1, 9356698)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto a3
a6:
	if o == 0 {
		ap = c
		goto v
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+10)))
	if dv != 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	switch dw - 3 {
	case 0, 2:
		goto g
	default:
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bm == dx {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bn == 0 {
		goto g
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if dy == 112 {
		goto g
	}
	goto a7
a4:
	bp = bo
	goto a5
M:
	dO = Fn12685(m, l0, aq)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	d = e
	f = c
	goto b
K:
	d6 = Fn12653(m, l0, 1, 9300121)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d9 = Fn12685(m, l0, d8)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto L
G:
	en = Fn12653(m, l0, 1, 9356698)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ar = O
	goto J
o:
	bw = 0
	t = bw
	u = bw
	goto e
H:
	bC = O
	goto I
}
func Fn13005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, d, K, aZ, a0, g, x, L, y, N, a1, a2, O, a3, a4, a5 int32
	var a6, P, Q, a7, z, R, A, S, a8, h, a9, T, ba, bb, U, bc int32
	var bd, be, bf, V, W, bg, X, bh, i, bi, Y, bj, bk, Z, bl, bm int32
	var bn, B, bo, bp, aa, bq, br, bs, bt, ab, bu, ac, bv, bw, bx, ad int32
	var by, bz, bA, bB, ae, bC, C, bD, j, af, ag, bE, bF, bG, bH, bI int32
	var ah, bJ, bK, bL, ai, bM, aj, bN, k, ak, al, bO, bP, bQ, bR, am int32
	var bS, bT, bU, D, an, bV, bW, ao, bX, bY, bZ, b0, ap, b1, aq, ar int32
	var b2, b3, b4, as, b5, at, b6, b7, b8, au, b9, ca, cb, av, aw, cc int32
	var cd, ax, b, ce, cf, ay, c, az, cg, aA, ch, ci, cj, aB, ck, cl int32
	var cm, aC, cn, co, cp, cq, cr, cs, l, n, ct, aD, o, aE, cu, cv int32
	var cw, cx, cy, cz, aF, cA, cB, cC, cD, cE, cF, E, aG, cG, cH, p int32
	var aH, cI, cJ, cK, cL, F, cM, cN, aI, cO, cP, aJ, cQ, aK, aL, cR int32
	var cS, cT, aM, cU, cV, G, H, aN, aO, cW, cX, cY, aP, cZ, c0, q int32
	var aQ, c1, c2, c3, c4, I, c5, c6, r, e, c7, c8, s, c9, aR, t int32
	var aS, da, db, aT, dc, dd, de, df, dg, aU, dh, di, dj, dk, aV, dl int32
	var aW, dm, dn, u, aX, do, J, dp, dq, dr, v, w, ds, dt, f, du int32
	var dv, dw, dx int32
	_ = cp
	aY = m.G0
	d = aY - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != 0 {
		goto y
	}
z:
	if l1 == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch g - 1 {
	case 0:
		goto A
	case 1, 20:
		goto B
	case 2, 8, 9, 10, 11, 12, 18, 19:
		goto g
	case 3:
		goto C
	case 4:
		goto D
	case 5, 6, 7, 24:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	case 21:
		D = 9272937
		goto h
	case 22:
		goto K
	case 23:
		goto L
	case 25:
		goto M
	default:
	}
	if uint32(g-1000) < 12 {
		goto N
	}
g:
	if l2 == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cr == 2 {
		goto O
	}
	l = l2
P:
	n = Fn12689(m, 9272860)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	aD = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if aD != 0 {
		goto Q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cE = Fn12703(m, n, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	E = cE
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = E
m:
	cM = Fn12703(m, F, 9273729)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cM
	e = 0
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c7 != 2 {
		f = e
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn12703(m, c8, 9272946)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if aR != 0 {
		goto S
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aV = Fn12703(m, s, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	v = aV
	w = e
i:
	ds = Fn12703(m, v, 9273729)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ds
	f = w
e:
	if f == 0 {
		goto l
	}
	du = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[du].(func(*base.Module, int32))(m, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
l:
	dw = Fn12709(m, l0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.G0 = d + 16
	return dw
y:
	aZ = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[aZ].(func(*base.Module, int32))(m, K)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto z
	}
a:
	return 0
j:
	if l2 == 0 {
		f = r
		goto e
	}
	e = r
	goto f
d:
	r = 0
	goto j
k:
	c5 = Fn12703(m, I, 9273729)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c5
	goto d
n:
	aQ = Fn12703(m, C, q)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	if q == 0 {
		I = aQ
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[c2].(func(*base.Module, int32))(m, q)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = c4
	goto k
o:
	cZ = Fn12703(m, aP, 9247502)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	q = cZ
	goto n
p:
	aO = Fn12703(m, aj, aN)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	cX = Fn12703(m, aO, 9273729)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cX
	if l2 != 0 {
		e = H
		goto f
	}
	f = H
	goto e
q:
	H = G
	aN = G
	goto p
r:
	cU = Fn12703(m, aM, 9247502)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	G = cU
	goto q
N:
	aI = Fn12689(m, 9272870)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = cP - 1000
	if uint32(aJ) <= 11 {
		goto T
	}
	aK = 8593507
U:
	aL = Fn12703(m, aI, aK)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	cS = Fn12703(m, aL, 9273729)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS
	goto d
H:
	cp = Fn13038(m, l0, l1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto d
J:
	switch int32(17) {
	case 0, 3:
		ay = 8650675
		goto V
	case 1:
		goto W
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 13:
		goto ac
	case 14:
		goto ad
	case 15:
		goto ae
	case 16:
		goto af
	case 17:
		goto ag
	case 21:
		goto ah
	case 22:
		goto ai
	case 23:
		goto aj
	case 24:
		goto ak
	case 25:
		goto al
	default:
	}
	switch int32(-1982) {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
X:
	ay = 8463366
V:
	c = ay
b:
	az = Fn12689(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = Fn12703(m, az, 9273728)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	ci = Fn13048(m, d+12, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aB = Fn12703(m, aA, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	cl = Fn12703(m, aB, 9273729)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cl
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[cn].(func(*base.Module, int32))(m, aC)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto g
E:
	switch g - 1 {
	case 0, 3:
		ax = 8650675
		goto ao
	case 1:
		goto ap
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto aq
	case 4:
		goto ar
	case 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	case 13:
		goto av
	case 14:
		goto aw
	case 15:
		goto ax
	case 16:
		goto ay
	case 17:
		goto az
	case 21:
		goto aA
	case 22:
		goto aB
	case 23:
		goto aC
	case 24:
		goto aD
	case 25:
		goto aE
	default:
	}
	switch g - 2000 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
aq:
	ax = 8463366
ao:
	b = ax
c:
	ce = Fn12689(m, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ce
	goto d
I:
	as = Fn12689(m, 9221815)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	at = Fn12703(m, as, 9273728)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	b7 = Fn13048(m, d+12, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	au = Fn12703(m, at, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	ca = Fn12703(m, au, 9273729)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av == 0 {
		goto d
	}
	aw = 0
	cc = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[cc].(func(*base.Module, int32))(m, av)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if l2 != 0 {
		e = aw
		goto f
	}
	f = aw
	goto e
B:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = b0 - 1
	if uint32(ap) <= 2 {
		goto aH
	}
	aq = 8502929
aI:
	ar = Fn12689(m, aq)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	b3 = Fn12703(m, ar, 8879375)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3
	goto d
h:
	an = Fn12689(m, D)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = Fn12703(m, an, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	bY = Fn12703(m, ao, 9273729)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	goto d
L:
	D = 9272928
	goto h
K:
	D = 9272854
	goto h
F:
	ai = Fn12689(m, 9220136)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	aj = Fn12703(m, ai, 9273728)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ak == 0 {
		goto aJ
	}
	bO = Fn12689(m, 8389274)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn12703(m, bO, ak)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	am = Fn12703(m, bQ, 8389020)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if k == 0 {
		aM = am
		goto r
	}
	bT = Fn12703(m, am, k)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	G = bT
	goto q
G:
	ae = Fn12689(m, 9220150)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	C = Fn12703(m, ae, 9273728)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if af == 0 {
		goto aK
	}
	bF = Fn12689(m, 8389274)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn12703(m, bF, af)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ah = Fn12703(m, bH, 8389020)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if j == 0 {
		aP = ah
		goto o
	}
	bK = Fn12703(m, ah, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	q = bK
	goto n
M:
	B = Fn12689(m, 9294214)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bp != 0 {
		goto aL
	}
	bA = Fn12703(m, B, 9236288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA
	goto d
D:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bf&8 != 0 {
		goto aM
	}
	V = 9293723
aN:
	W = Fn12689(m, V)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	X = Fn12703(m, W, 8810438)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	i = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if bi&8 == i {
		r = i
		goto j
	}
	Y = Fn12703(m, X, 9273728)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = Fn12703(m, Y, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	bm = Fn12703(m, Z, 9273729)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bm
	if l2 != 0 {
		e = i
		goto f
	}
	f = i
	goto e
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a6&8 != 0 {
		goto aO
	}
	P = 9293723
aP:
	Q = Fn12689(m, P)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if z&256 != 0 {
		A = 8814776
		goto s
	}
	if z&64 != 0 {
		A = 8810539
		goto s
	}
	if z&128 != 0 {
		goto aQ
	}
	R = 8814316
aR:
	A = R
s:
	S = Fn12703(m, Q, A)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	h = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if a9&8 == h {
		r = h
		goto j
	}
	T = Fn12703(m, S, 9273728)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = Fn12703(m, T, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	bd = Fn12703(m, U, 9273729)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	if l2 != 0 {
		e = h
		goto f
	}
	f = h
	goto e
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if x&256 != 0 {
		y = 9158480
		goto t
	}
	if x&64 != 0 {
		y = 9158432
		goto t
	}
	if x&128 != 0 {
		goto aS
	}
	L = 9158463
aT:
	y = L
t:
	N = Fn12689(m, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = Fn12703(m, N, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	a4 = Fn12703(m, O, 9273729)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	goto d
aS:
	L = 9158447
	goto aT
aO:
	P = 9357320
	goto aP
aQ:
	R = 8812399
	goto aR
aM:
	V = 9357320
	goto aN
aL:
	aa = Fn12703(m, B, 9273729)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = Fn13048(m, d+12, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ab = Fn12703(m, aa, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac != 0 {
		goto aU
	}
	ad = ab
aV:
	by = Fn12703(m, ad, 9273729)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = by
	goto d
aU:
	bv = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[bv].(func(*base.Module, int32))(m, ac)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = bx
	goto aV
aK:
	if j == 0 {
		goto aW
	}
	ag = Fn12703(m, C, j)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	I = ag
	goto k
aW:
	aP = 0
	goto o
aJ:
	al = 0
	if k != 0 {
		H = al
		aN = k
		goto p
	}
	aM = al
	goto r
aH:
	b1 = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[64])))
	aq = b1
	goto aI
aG:
	b = 8651692
	goto c
aF:
	b = 8872065
	goto c
ap:
	b = 9228615
	goto c
aC:
	b = 8458368
	goto c
aB:
	b = 8458344
	goto c
aA:
	b = 8458395
	goto c
aD:
	b = 8836371
	goto c
au:
	b = 9237283
	goto c
at:
	b = 9239795
	goto c
as:
	b = 9239772
	goto c
az:
	b = 8661463
	goto c
ax:
	b = 8650280
	goto c
ay:
	b = 8650257
	goto c
aw:
	b = 8661484
	goto c
aE:
	b = 8797997
	goto c
av:
	b = 8661443
	goto c
ar:
	b = 8650389
	goto c
an:
	c = 8651692
	goto b
am:
	c = 8872065
	goto b
W:
	c = 9228615
	goto b
aj:
	c = 8458368
	goto b
ai:
	c = 8458344
	goto b
ah:
	c = 8458395
	goto b
ak:
	c = 8836371
	goto b
ab:
	c = 9237283
	goto b
aa:
	c = 9239795
	goto b
Z:
	c = 9239772
	goto b
ag:
	c = 8661463
	goto b
ae:
	c = 8650280
	goto b
af:
	c = 8650257
	goto b
ad:
	c = 8661484
	goto b
al:
	c = 8797997
	goto b
ac:
	c = 8661443
	goto b
Y:
	c = 8650389
	goto b
O:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	l = cs
	goto P
u:
	aH = Fn12703(m, n, p)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	if p == 0 {
		F = aH
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[cJ].(func(*base.Module, int32))(m, p)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = cL
	goto m
v:
	cG = Fn12703(m, aG, 9247502)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	p = cG
	goto u
Q:
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE == 0 {
		goto aX
	}
	cw = Fn12689(m, 8389274)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn12703(m, cw, aE)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aF = Fn12703(m, cy, 8389020)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if o == 0 {
		aG = aF
		goto v
	}
	cB = Fn12703(m, aF, o)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	p = cB
	goto u
aX:
	if o == 0 {
		goto aY
	}
	cu = Fn12703(m, n, o)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	E = cu
	goto R
aY:
	aG = 0
	goto v
T:
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[65])))
	aK = cQ
	goto U
w:
	aX = Fn12703(m, s, u)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	J = 0
	if u == J {
		v = aX
		w = J
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[dp].(func(*base.Module, int32))(m, u)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = dr
	w = J
	goto i
x:
	dm = Fn12703(m, aW, 9247502)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	u = dm
	goto w
S:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if e != 0 {
		goto aZ
	}
a0:
	if aS == 0 {
		goto a1
	}
	dd = Fn12689(m, 8389274)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = Fn12703(m, dd, aS)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aU = Fn12703(m, df, 8389020)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if t == 0 {
		aW = aU
		goto x
	}
	di = Fn12703(m, aU, t)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	u = di
	goto w
aZ:
	da = *(*int32)(unsafe.Add(a, _consts[35]))
	m.T0[da].(func(*base.Module, int32))(m, e)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto a0
a1:
	if t == 0 {
		goto a2
	}
	aT = Fn12703(m, s, t)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	v = aT
	w = 0
	goto i
a2:
	aW = 0
	goto x
}
func Fn13346(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, z, A, b, B, h, i, C, j, p, k, q, r, s, l, t int32
	var u, v, c, D, e, d, E, w, F, n, x, G, o, H, g, I int32
	var J, K, L int32
	var y int64
	f = -2
	if l0 == 0 {
		e = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A == 0 {
		e = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		e = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != l0 {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch h - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = f
		goto a
	default:
	}
	if h == 666 {
		goto b
	}
	if h != 42 {
		e = f
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j < i {
		goto c
	}
	k = j
d:
	if k == 2 {
		goto e
	}
	q = 42
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if k == 2 {
		goto g
	}
	r = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = 0
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 25498624
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 25498604
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 25498584
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	l = s
i:
	t = b + l
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(t+152))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(t+148))) = uint16(u)
	v = l + 8
	if v != 1144 {
		l = v
		goto i
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 0
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1172)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	e = 0
a:
	if e == 0 {
		goto j
	}
k:
	return e
c:
	p = 0 - j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	k = p
	goto d
e:
	q = 57
	goto f
g:
	r = 0
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = *(*int32)(unsafe.Add(a, uint32(d)+44))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = E << (uint(w) % 32)
	F = *(*int32)(unsafe.Add(a, uint32(d)+76))
	n = F<<(uint(w)%32) - 2
	x = *(*int32)(unsafe.Add(a, uint32(d)+68))
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(n+x))) = uint16(G)
	if n != 0 {
		goto l
	}
m:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = o
	y = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = o
	H = *(*int32)(unsafe.Add(a, uint32(d)+132))
	g = H * 12
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = I
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[74]))))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[75]))))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = K
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[76]))))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = L
	goto k
l:
	base.MemoryFill(m, x, int32(0), n)
	goto m
}
func Fn13790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aB = Fn15180(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto f
	}
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8984129, 203, 8607798)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8984129, 195, 8607798)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	aR = Fn16360(m, aQ, Q, v, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 < aR {
		goto y
	}
	Fn15026(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15027(m, 8984129, 232, 8607798)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8984129, 209, 8607798)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8984129, 258, 8607798)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 406)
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
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8984129, 227, 8607798)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	Fn15026(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15027(m, 8984129, 239, 8607798)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8984129, 246, 8607798)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 186)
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
	bx = Fn15141(m, d, 34, l2, b+80)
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
	bE = Fn15141(m, d, 35, l2, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if 0 < bE {
		goto Z
	}
aa:
	Fn15026(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15027(m, 8984129, 340, 8607798)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 406)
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
	z = Fn15141(m, d, 22, 13, f)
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
	bh = Fn13835(m, l0)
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
	Fn15026(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn15027(m, 8984129, 302, 8607798)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c = 0
	goto b
U:
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8984129, 327, 8607798)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 406)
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
	bO = Fn15141(m, d, 42, an, l0+2452)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 0 < bO {
		goto e
	}
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8984129, 360, 8607798)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	bG = Fn15141(m, d, 36, l2, b+624)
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
	bZ = Fn15131(m, d, bW, b+76, bX, bY)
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
	*(*int32)(unsafe.Add(a, uint32(p))) = 8973645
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
	cc = Fn15142(m, d, b+32)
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
	Fn15026(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn15027(m, 8984129, 367, 8607798)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	Fn15026(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn15027(m, 8984129, 409, 8607798)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c = at
	goto b
}
func Fn13964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, aU, b, aV, R, S, z, aW, aX, r, aY, aZ, A, a0, T, U int32
	var V, W, B, s, i, j, c, X, a1, a2, e, Y, a3, a4, C, a5 int32
	var a6, a7, D, a8, l, n, Z, a9, ba, bb, bc, E, bd, aa, be, bf int32
	var F, bg, bh, f, bi, bj, bk, ab, bl, bm, bn, bo, G, bp, t, bq int32
	var ac, br, bs, bt, ad, ae, o, bu, bv, bw, af, bx, by, bz, ag, bA int32
	var ah, bB, ai, bC, aj, H, bD, bE, bF, ak, bG, bH, bI, al, bJ, bK int32
	var bL, bM, bN, am, bO, bP, bQ, an, bR, bS, bT, bU, ao, bV, I, bW int32
	var g, k, h, bX, bY, ap, bZ, p, b0, b1, aq, b2, b3, b4, ar, b5 int32
	var as, b6, b7, b8, b9, at, ca, au, av, u, v, aw, ax, J, ay, cb int32
	var cc, az, cd, aA, aB, K, ce, cf, w, cg, aC, L, N, aD, aE, x int32
	var ch, ci, aF, cj, aG, aH, aI, ck, cl, aJ, cm, aK, cn, co, cp, cq int32
	var cr, cs, ct, cu, aL, cv, cw, cx, aM, cy, cz, O, cA, d int32
	var cB, cC, cD, cE, aN, cF, aO, cG, aP, y, cH, aQ, aR, aS, P, aT int64
	var Q int64
	q = 0
	aU = m.G0
	b = aU - 544
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = q
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2224)))
	if aV&3 == q {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(R) {
		goto r
	}
s:
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1330, 8720424)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	A = 0
	Fn13998(m, l0, 50, 110, A, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = A
c:
	m.G0 = b + 544
	return d
q:
	d = 1
	goto c
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S - r
	W = z + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + r
	B = r
	s = W
	i = V
	j = q
	c = q
u:
	switch B {
	case 0:
		goto v
	case 1:
		goto h
	default:
	}
	X = B - 2
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	e = a1 | a2<<8
	if uint32(X) < uint32(e) {
		goto h
	}
	Y = X - e
	if 3 < uint32(Y) {
		goto w
	}
h:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1342, 8720424)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	C = 0
	Fn13998(m, l0, 50, 110, C, C)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = C
	goto c
r:
	S = R - 2
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	r = aW<<8 | aX
	if uint32(r) <= uint32(S) {
		goto t
	}
	goto s
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn15027(m, 8979220, aM, 8720424)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	O = 0
	Fn13998(m, l0, 80, 786691, O, O)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d = O
	goto c
b:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+540))
	Fn13655(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d = 0
	goto c
x:
	if ax == 0 {
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = Fn15178(m, J)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if az <= 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aA) < 2 {
		goto j
	}
	aB = aA - 2
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	w = ce<<8 | cf
	if uint32(aB) < uint32(w) {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB - w
	aC = K + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC + w
	L = w
	N = aC
	aD = 0
z:
	if L != 0 {
		goto A
	}
B:
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1536, 8720424)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aF = 0
	Fn13998(m, l0, 50, 110, aF, aF)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
k:
	goto x
e:
	aw = 4
	B = Y - aw
	s = n + aw
	i = i + 1
	j = u
	c = v
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 0
	u = au
	v = av
	goto e
d:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+716))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	ap = bY & 255
	if uint32(ap) <= 14 {
		goto C
	}
	p = 0
D:
	if p == 0 {
		goto E
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+52))
	ar = b4 & 255
	if uint32(ar) <= 14 {
		goto F
	}
	as = 0
G:
	b6 = Fn15176(m, as)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn15168(m, p, b6)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if b8 != 0 {
		ax = at
		J = p
		ay = h
		goto k
	}
	Fn13655(m, at)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = 1
	au = p
	av = h
	goto l
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if bP == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+540))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2011)))
	if bR&1 != 0 {
		I = an
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	bT = Fn13664(m, bS, an)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if bT != 0 {
		I = ao
		goto f
	}
	Fn13655(m, ao)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	au = j
	av = c
	goto l
n:
	Fn15911(m, b+16, f)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1400, 8720424)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	am = 0
	Fn13998(m, l0, 80, 786691, am, am)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
v:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+540))
	ax = bK
	J = j
	ay = c
	goto k
w:
	if e == 0 {
		goto I
	}
	l = s + 2
	n = l + e
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1980))
	if Z == 0 {
		goto o
	}
	a9 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, l, e, b+540)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto o
	}
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1354, 8720424)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 110, E, E)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = E
	goto c
I:
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1348, 8720424)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 50, 110, D, D)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = D
	goto c
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if aa == 0 {
		goto J
	}
	ae = aa
K:
	o = Fn13656(m, ae)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if o == 0 {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+540))
	Fn13655(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = o
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+1860))
	if ag != 0 {
		goto M
	}
N:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+1860))
	*(*int32)(unsafe.Add(a, uint32(o)+620)) = bA
	if i == 0 {
		goto O
	}
P:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = ah
	k = o
	h = ah
	goto d
g:
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	if aN&16384 == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = 1
	if e != 32 {
		u = j
		v = c
		goto e
	}
	ai = Fn13661(m, l0, l, 32)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ai == 0 {
		u = j
		v = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ai
	goto m
J:
	if 256 < uint32(e) {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+1976))
	if be == 0 {
		goto g
	}
	Fn15908(m, 0, 8745505, 516)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	F = Fn15920(m, l, e, 8745505, 519)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if F == 0 {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1976))
	f = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, F, b+16, 512)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15908(m, F, 8979220, 1372)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 512 < uint32(f) {
		goto T
	}
	if f != 0 {
		goto U
	}
V:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if ad == 0 {
		goto g
	}
	ae = ad
	goto K
S:
	aM = 1367
	goto i
T:
	aM = 1374
	goto i
U:
	bk = 275
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bk)
	ab = Fn13508(m, l0, b+14)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ab == 0 {
		goto W
	}
	t = Fn13654(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = t
	if t == 0 {
		goto n
	}
	if uint32(f) <= 512 {
		goto X
	}
	ac = 0
Y:
	if ac == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(br)+716)) = ab
	bs = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 772
	Fn15911(m, b+16, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto V
W:
	Fn15911(m, b+16, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1388, 8720424)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	G = 0
	Fn13998(m, l0, 80, 786691, G, G)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = G
	goto c
X:
	if f != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	ac = 1
	goto Y
Z:
	base.MemoryCopy(m, t+72, b+16, f)
	goto aa
L:
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1413, 8720424)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	af = 0
	Fn13998(m, l0, 80, 786691, af, af)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
M:
	base.MemoryCopy(m, o+624, l0+1864, ag)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 1
	goto P
p:
	aj = 0
	H = Fn13719(m, l0, l, e, aj, aj, b+540)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if H == 3 {
		goto ab
	}
	if uint32(H) <= 1 {
		goto ac
	}
	switch H - 2 {
	case 0, 2:
		u = j
		v = c
		goto e
	default:
		goto m
	}
Q:
	if aN&16777216 != 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if bB == 0 {
		goto p
	}
	goto R
ab:
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1448, 8720424)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ak = 0
	Fn13998(m, l0, 50, 110, ak, ak)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
ac:
	Fn15026(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1454, 8720424)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	al = 0
	Fn13998(m, l0, 80, 786691, al, al)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
f:
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(I)+752)))
	aO = Fn16118(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if i != 0 {
		k = g
		h = c
		goto d
	}
	cG = *(*int64)(unsafe.Add(a, uint32(g)+696))
	aP = aO - cG
	if uint64(aP) <= uint64(aO) {
		goto ad
	}
	y = 0
ae:
	cH = *(*int64)(unsafe.Add(a, uint32(g)+688))
	if uint64(cH) < uint64(y) {
		k = g
		h = c
		goto d
	}
	aQ = 1000000
	aR = (cC<<16 | cB<<24 | cD<<8 | cE) * aQ
	aS = aR - cF*aQ
	if uint64(aS) <= uint64(aR) {
		goto af
	}
	P = 0
ag:
	aT = y + 1000000000
	if uint64(aT) < uint64(y) {
		goto ah
	}
	Q = aT
ai:
	if uint64(Q) < uint64(P) {
		k = g
		h = c
		goto d
	}
	if uint64(P+10000000000) < uint64(Q) {
		k = g
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 1
	k = g
	h = c
	goto d
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+540))
	I = bQ
	goto f
ad:
	y = aP
	goto ae
af:
	P = aS
	goto ag
ah:
	Q = -1
	goto ai
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(U+ap<<2)+840))
	p = bZ
	goto D
E:
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1500, 8720424)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aq = 0
	Fn13998(m, l0, 80, 786691, aq, aq)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(U+ar<<2)+840))
	as = b5
	goto G
y:
	d = 1
	goto c
j:
	Fn15026(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1530, 8720424)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aL = 0
	Fn13998(m, l0, 50, 110, aL, aL)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
aj:
	if x != az {
		goto ak
	}
	aK = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)+540))
	co = Fn13853(m, l0, J, cg, cc-cb, aH, aK, cn, aK, ay)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = i
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13655(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = cs
	d = 1
	goto c
al:
	aG = 1
	aH = N + aG
	aI = aD + aG
	if uint32(aI) <= uint32(i) {
		L = aE - x
		N = aH + x
		aD = aI
		goto z
	}
	goto aj
A:
	aE = L - 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if uint32(x) <= uint32(aE) {
		goto al
	}
	goto B
ak:
	Fn15026(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1542, 8720424)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aJ = 0
	Fn13998(m, l0, 50, 110, aJ, aJ)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, aa, s, ab, b, ac, ad, ae, af, ag, ah, x, ai, K, aj, y int32
	var z, c, d, e, p, f, g, h, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, i, j, k, l, n, o, t int32
	var u, A, B, C, D, L, bn, bo, bp, bq, br, E, F, G, H, N int32
	var bs, bt, bu, bv, bw, bx, by, I, bz, O, P, bA, bB, J, bC, Q int32
	var R, bD, bE, bF, bG, bH, bI, bJ, bK, bL, S, bM, bN, T, bO, bP int32
	var U, bQ, bR, V, bS, q, r, bT, bU, bV, W, bW, X, Y, Z, bX int32
	var bY, bZ, b0, b1, v int32
	w = 0
	aa = m.G0
	s = aa - 16
	m.G0 = s
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15906(m, 148, 8986183, 35)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto p
	}
q:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	Fn15027(m, 8986183, 68, 8696519)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	x = 0
	Fn15028(m, 6, 524294, x, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	v = x
f:
	m.G0 = s + 16
	return v
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	K = Fn15834(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if K != 0 {
		goto s
	}
t:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X - Y
	Z = 0
	if Y < X {
		v = Z
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, bX, 8986183, 464)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	Fn15908(m, b, 8986183, 467)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		v = Z
		goto f
	}
c:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	ad = Fn16045(m, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		goto r
	}
	Fn15908(m, b, 8986183, 43)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	goto q
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = 0
	c = z
	d = z
	e = z
	p = ab
	f = w
	g = w
	h = w
u:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	switch ak {
	case 0:
		goto v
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
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	case 15:
		goto K
	case 16:
		goto L
	case 17:
		goto M
	case 18:
		goto N
	case 19:
		goto O
	case 20:
		goto P
	case 21:
		goto Q
	case 22:
		goto R
	case 23:
		goto S
	case 24:
		goto T
	case 25:
		goto U
	case 26:
		goto V
	case 27:
		goto W
	case 28:
		goto X
	case 29:
		goto Y
	case 30:
		goto Z
	case 31:
		goto aa
	case 32:
		goto ab
	default:
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
	}
a:
	c = i
	d = j
	e = k
	p = p + 8
	f = l
	g = n
	h = o
	goto u
v:
	if e != 2 {
		goto ac
	}
	t = 8561188
	u = 310
	if c&-3 != 0 {
		q = u
		r = t
		goto b
	}
	if f&-3 != 0 {
		q = u
		r = t
		goto b
	}
	if g&-3 != 0 {
		q = u
		r = t
		goto b
	}
	if h&-3 != 0 {
		q = u
		r = t
		goto b
	}
	if d == 0 {
		goto ad
	}
	A = 8561334
	B = 329
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D != 0 {
		goto ae
	}
	L = C
af:
	if L != 0 {
		q = B
		r = A
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bn != 0 {
		goto ag
	}
	if D != 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bq != 0 {
		goto i
	}
	if C != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if br == 0 {
		goto d
	}
ah:
	q = 340
	r = 8560954
b:
	Fn15026(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	Fn15027(m, 8986183, q, 8696519)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 0 {
		goto ai
	}
	W = 9357320
aj:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	Fn15028(m, 6, 193, r, s)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	goto t
V:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bl != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
U:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h + 1
	goto a
T:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h + 1
	goto a
S:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bf != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	i = c
	j = d
	k = e
	l = f
	n = g + 1
	o = h
	goto a
R:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bd != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	i = c
	j = d
	k = e
	l = f
	n = g + 1
	o = h
	goto a
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bb != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	i = c
	j = d
	k = e
	l = f + 1
	n = g
	o = h
	goto a
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	i = c
	j = d
	k = e
	l = f + 1
	n = g
	o = h
	goto a
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	i = c + 1
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	i = c + 1
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a3 != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a1 != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	i = c
	j = d
	k = e + 1
	l = f
	n = g
	o = h
	goto a
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
J:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
I:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aV != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
H:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	i = c
	j = d + 1
	k = e
	l = f
	n = g
	o = h
	goto a
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
F:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aP != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
E:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
D:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	i = c
	j = d + 1
	k = e
	l = f
	n = g
	o = h
	goto a
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
B:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	i = c
	j = d + 1
	k = e
	l = f
	n = g
	o = h
	goto a
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	i = c
	j = d + 1
	k = e
	l = f
	n = g
	o = h
	goto a
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
z:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	i = c
	j = d + 1
	k = e
	l = f
	n = g
	o = h
	goto a
Y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
X:
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if at != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
W:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ar != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	i = c
	j = d + 1
	k = e
	l = f
	n = g
	o = h
	goto a
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto a
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	i = c
	j = d + 1
	k = e
	l = f
	n = g
	o = h
	goto a
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if al != 0 {
		i = c
		j = d
		k = e
		l = f
		n = g
		o = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	i = c
	j = d
	k = e + 1
	l = f
	n = g
	o = h
	goto a
ac:
	q = 296
	r = 8560617
	goto b
ad:
	q = 315
	r = 8560999
	goto b
ae:
	L = 0
	goto af
d:
	E = 8561263
	F = 353
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H != 0 {
		goto ak
	}
	N = G
al:
	if N != 0 {
		q = F
		r = E
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs != 0 {
		goto am
	}
	if H != 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv != 0 {
		goto j
	}
	if G != 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		goto e
	}
an:
	q = 363
	r = 8560881
	goto b
ag:
	if D != 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo == 0 {
		q = B
		r = A
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bp != 0 {
		goto d
	}
	q = B
	r = A
	goto b
i:
	if C == 0 {
		goto ah
	}
	goto d
ak:
	N = 0
	goto al
e:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bx == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if by != 0 {
		goto k
	}
	q = 374
	r = 8561159
	goto b
am:
	if H != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bt == 0 {
		q = F
		r = E
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu != 0 {
		goto e
	}
	q = F
	r = E
	goto b
j:
	if G == 0 {
		goto an
	}
	goto e
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bz != 0 {
		goto l
	}
	O = 8561299
	P = 385
	bA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bA == 0 {
		q = P
		r = O
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bB == 0 {
		q = P
		r = O
		goto b
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bC != 0 {
		goto m
	}
	Q = 8561226
	R = 396
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bD == 0 {
		q = R
		r = Q
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bE == 0 {
		q = R
		r = Q
		goto b
	}
m:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF != 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bG != 0 {
		goto n
	}
	if I != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bH == 0 {
		goto g
	}
ao:
	q = 409
	r = 8560808
	goto b
g:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bI != 0 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bJ != 0 {
		goto o
	}
	if J != 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK == 0 {
		goto h
	}
ap:
	q = 419
	r = 8560693
	goto b
n:
	if I == 0 {
		goto ao
	}
	goto g
h:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(bL == S) == base.B2i32(bM != S) {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = 0
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if base.B2i32(bN == T) == base.B2i32(bO != T) {
		goto ar
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if base.B2i32(bP == U) == base.B2i32(bQ != U) {
		goto as
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if base.B2i32(bR == V)^base.B2i32(bS != V) != 0 {
		goto at
	}
	q = 443
	r = 8561638
	goto b
o:
	if J == 0 {
		goto ap
	}
	goto h
aq:
	q = 425
	r = 8561829
	goto b
ar:
	q = 431
	r = 8561703
	goto b
as:
	q = 437
	r = 8561769
	goto b
at:
	v = b
	goto f
ai:
	W = y
	goto aj
}
func Fn15897(m *base.Module, l0 int32) {
	a := m.M
	var i, aq, ar, as, at, au, av, aw, z, ax, j, ay, A, az, aA, aB int32
	var aC, B, aD, q, aE, C, aF, aG, aH, aI, aJ, D, E, F, aK, G int32
	var H, aL, aM, aN, aO, aP, aQ, aR, b, I, aS, aT, aU, aV, aW, aX int32
	var J, K, aY, aZ, a0, a1, a2, a3, L, N, a4, a5, a6, a7, a8, a9 int32
	var O, P, ba, bb, bc, bd, be, bf, bg, bh, Q, bi, bj, bk, R, h int32
	var bl, k, bm, bn, bo, bp, bq, d, br, bs, bt, bu, S, r, s, T int32
	var bv, bw, bx, e, U, V, by, bz, t, bA, bB, bC, bD, bE, bF, bG int32
	var W, bH, l, X, c, bI, g, bJ, bK, u, v, f, n, bL, bM, bN int32
	var o, p, bO, Y, Z, aa, ab, ac, bP, bQ, bR, ad, ae, bS, af, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ag, ah, ca, cb, cc, cd, ce, cf, ai, aj, ak, cg, ch, ci, al, am int32
	var an, cj, ck, cl, cm, cn, co, w, cp, x, cq, cr, cs, ct, cu, y int32
	var ao, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, ap int32
	var cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7 int64
	_, _, _, _, _, _, _, _, _ = aJ, aX, a3, a9, bf, bq, bQ, cf, ci
	i = 0
	aq = m.G0
	m.G0 = aq - 32
	ar = m.G0
	if ar < i {
		goto p
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if as == 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if at&1 == 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if au&1 != 0 {
		goto f
	}
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, _consts[81]))
	if aw != -1 {
		goto q
	}
r:
	aF = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn16110(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	aH = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn16110(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	aJ = 25699480
	D = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(D) <= 255 {
		goto s
	}
t:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aK != 0 {
		goto u
	}
v:
	bk = m.G0
	R = 16
	h = bk - R
	m.G0 = h
	bl = m.G0
	k = bl - R
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	bm = Fn16111(m, 25698440, 9612)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		l = i
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, _consts[86]))
	if bo == 0 {
		l = i
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, _consts[87]))
	if bp == 0 {
		l = i
		goto g
	}
	bq = 25698448
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	br = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, _consts[88])) = br
	bs = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn16104(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bu
x:
	if 0 < S {
		goto k
	}
y:
	Fn16515(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	l = 1
g:
	m.G0 = k + 16
	if l == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	c = Fn16510(m, X)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	if c == 0 {
		goto l
	}
	g = Fn16511(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if g != 0 {
		goto z
	}
A:
	if c == 0 {
		goto B
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	u = bK
C:
	if 0 < u {
		goto D
	}
E:
	if c == 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bS
G:
	if af == 0 {
		goto H
	}
I:
	bU = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, _consts[89])) = bU
	bV = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn16104(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn16515(m, X)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if g != 0 {
		goto J
	}
K:
	Fn16527(m, g, 9615)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
l:
	m.G0 = h + 16
	bZ = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn16103(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn16515(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn16515(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn15801(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[91]))
	Fn16110(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if b9 != 0 {
		goto L
	}
M:
	Fn15901(m, 0, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = 25510396
	al = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(al) <= 255 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[81])) = -1
	cj = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn16110(m, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	Fn16127(m, 6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn16127(m, 2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn16127(m, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn16127(m, -1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	if w != 0 {
		goto P
	}
Q:
	Fn16527(m, w, 9829)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	x = *(*int32)(unsafe.Add(a, _consts[95]))
	if x != 0 {
		goto R
	}
S:
	Fn16527(m, x, 10243)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn16515(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn16110(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = y
	*(*int32)(unsafe.Add(a, _consts[95])) = y
	*(*int32)(unsafe.Add(a, _consts[97])) = y
	ao = *(*int32)(unsafe.Add(a, _consts[98]))
	if ao != 0 {
		goto T
	}
U:
	cD = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn16110(m, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	cF = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn16110(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	cH = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn15801(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ap
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(ap)
f:
	cJ = m.G0
	m.G0 = cJ + 32
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(z) <= 255 {
		goto V
	}
	j = 0
W:
	ay = *(*int32)(unsafe.Add(a, _consts[81]))
	if ay != -1 {
		goto X
	}
Y:
	Fn15899(m, 0, j)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15900(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15908(m, j, 8987696, 274)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aC == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(B) <= 255 {
		goto Z
	}
	q = 0
aa:
	if q == 0 {
		goto h
	}
	Fn16100(m, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(C) <= 255 {
		goto ab
	}
h:
	goto r
V:
	ax = *(*int32)(unsafe.Add(a, uint32(z<<3)+uint32(_consts[104])))
	j = ax
	goto W
X:
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(A) <= 255 {
		goto ac
	}
ad:
	goto Y
ac:
	*(*int32)(unsafe.Add(a, uint32(A<<3)+uint32(_consts[104]))) = 0
	goto ad
a:
	return
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[104])))
	q = aD
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[104]))) = 0
	goto h
s:
	*(*int32)(unsafe.Add(a, _consts[84])) = 257
	E = D << 3
	F = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104]))) = F
	*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[105]))) = uint8(F)
	goto t
u:
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	if G == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H == 0 {
		goto m
	}
	m.T0[H].(func(*base.Module))(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
m:
	aM = Fn16111(m, 25701788, 10344)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, _consts[107]))
	if aO == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, _consts[108]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ == 1) != 0 {
		*(*int32)(unsafe.Add(a, _consts[106])) = 0
	}
n:
	aR = m.G0
	b = aR - 144
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, _consts[109]))
	if I == -1 {
		goto b
	}
	aS = Fn12044(m, I, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto b
	}
	cK = *(*int64)(unsafe.Add(a, _consts[110]))
	cL = *(*int64)(unsafe.Add(a, uint32(b)))
	if cK != cL {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, _consts[111]))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cM != cN {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = *(*int32)(unsafe.Add(a, _consts[112]))
	if 512 <= uint32(aU^aV) {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, _consts[113]))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cO != cP {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[109]))
	aX = Fn12030(m, aW)
	a = m.M
b:
	J = -1
	*(*int32)(unsafe.Add(a, _consts[109])) = J
	K = *(*int32)(unsafe.Add(a, _consts[114]))
	if K == J {
		goto c
	}
	aY = Fn12044(m, K, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, _consts[115]))
	cR = *(*int64)(unsafe.Add(a, uint32(b)))
	if cQ != cR {
		goto c
	}
	cS = *(*int64)(unsafe.Add(a, _consts[116]))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cS != cT {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = *(*int32)(unsafe.Add(a, _consts[117]))
	if 511 < uint32(a0^a1) {
		goto c
	}
	cU = *(*int64)(unsafe.Add(a, _consts[118]))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cU != cV {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[114]))
	a3 = Fn12030(m, a2)
	a = m.M
c:
	L = -1
	*(*int32)(unsafe.Add(a, _consts[114])) = L
	N = *(*int32)(unsafe.Add(a, _consts[119]))
	if N == L {
		goto d
	}
	a4 = Fn12044(m, N, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == -1 {
		goto d
	}
	cW = *(*int64)(unsafe.Add(a, _consts[120]))
	cX = *(*int64)(unsafe.Add(a, uint32(b)))
	if cW != cX {
		goto d
	}
	cY = *(*int64)(unsafe.Add(a, _consts[121]))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cY != cZ {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, _consts[122]))
	if 511 < uint32(a6^a7) {
		goto d
	}
	c0 = *(*int64)(unsafe.Add(a, _consts[123]))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c0 != c1 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[119]))
	a9 = Fn12030(m, a8)
	a = m.M
d:
	O = -1
	*(*int32)(unsafe.Add(a, _consts[119])) = O
	P = *(*int32)(unsafe.Add(a, _consts[124]))
	if P == O {
		goto e
	}
	ba = Fn12044(m, P, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == -1 {
		goto e
	}
	c2 = *(*int64)(unsafe.Add(a, _consts[125]))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)))
	if c2 != c3 {
		goto e
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[126]))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if c4 != c5 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, _consts[127]))
	if 511 < uint32(bc^bd) {
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, _consts[128]))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c6 != c7 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[124]))
	bf = Fn12030(m, be)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, _consts[124])) = -1
	m.G0 = b + 144
	bg = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn16110(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[129]))
	if Q != 0 {
		goto ae
	}
af:
	bj = 0
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(bj)
	goto v
ae:
	Fn16363(m, Q)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	goto af
w:
	S = -1
	goto x
k:
	r = 0
	if d == r {
		e = r
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 0 {
		e = r
		goto o
	}
	T = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(bv != 0) | base.B2i32(s < 3)
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+T<<2)))
	e = bx
o:
	if e != 0 {
		goto ag
	}
ah:
	if d == 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	W = bG
aj:
	if 0 < W {
		goto k
	}
	goto y
ag:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V != 0 {
		goto ak
	}
	t = U
al:
	bA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bA - 1
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15908(m, bB, 8987104, 575)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15908(m, bD, 8987104, 576)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15908(m, e, 8987104, 577)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto ah
ak:
	m.T0[V].(func(*base.Module, int32))(m, e)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	t = bz
	goto al
ai:
	W = -1
	goto aj
z:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9614
	goto A
B:
	u = -1
	goto C
D:
	v = u + 1
am:
	f = v - 2
	n = 0
	if c == n {
		o = n
		goto i
	}
	if f < 0 {
		o = n
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL <= f {
		o = n
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+f<<2)))
	o = bN
i:
	if c == 0 {
		goto j
	}
	if f < 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p <= f {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = bO + f<<2
	if p-1 != f {
		goto an
	}
	ab = p
	ac = f
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(bP != 0) | base.B2i32(ab < 3)
j:
	bQ = Fn16524(m, g, o)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ad = 1
	ae = v - ad
	if uint32(ad) < uint32(ae) {
		v = ae
		goto am
	}
	goto E
an:
	Z = (p + (f ^ -1)) << 2
	if Z != 0 {
		goto ap
	}
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = aa
	ac = aa - 1
	goto ao
ap:
	base.MemoryCopy(m, Y, Y+4, Z)
	goto aq
F:
	af = -1
	goto G
H:
	Fn16515(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9614
	goto K
L:
	ag = *(*int32)(unsafe.Add(a, _consts[130]))
	if ag != 0 {
		goto ar
	}
as:
	Fn15903(m, 25698476)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15823(m, 25698476)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15871(m, 25698476)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[131]))
	Fn16110(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 0
	cf = 25698640
	ai = *(*int32)(unsafe.Add(a, _consts[132]))
	if uint32(ai) <= 255 {
		goto at
	}
au:
	cg = 0
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(cg)
	goto M
ar:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ah
	*(*int32)(unsafe.Add(a, _consts[130])) = ah
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[132])) = 257
	aj = ai << 3
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[104]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[105]))) = uint8(ak)
	goto au
N:
	*(*int32)(unsafe.Add(a, _consts[81])) = 257
	am = al << 3
	an = 0
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104]))) = an
	*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[105]))) = uint8(an)
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 9828
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 10242
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(ao)+48)) = 0
	cv = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn15806(m, cv, 10223)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn15806(m, cx, 10224)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn15806(m, cz, 10225)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn15801(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
	goto U
}
func Fn16021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bY = Fn28015(m, 8636847, aG)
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
	Fn15026(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn15027(m, 8986163, 275, 8800960)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn15028(m, 15, 524550, 8932768, 0)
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
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8986163, 251, 8800960)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn15028(m, 15, 524550, 8488690, 0)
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
	Fn15026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn15027(m, 8986163, 124, 8800983)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	X = 0
	Fn15028(m, 15, 786690, X, X)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	at = X
m:
	Fn16567(m, aV)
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
	x = Fn15906(m, 8, 8982869, 148)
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
	k = Fn15906(m, 44, 8988715, 606)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if k != 0 {
		goto U
	}
V:
	Fn15908(m, k, 8988715, 620)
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
	ch = Fn16111(m, 25701836, 10435)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if cj&1 == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, _consts[134]))
	cl = Fn15878(m, d+36, ck, x)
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
	Fn16567(m, W)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15908(m, x, 8982869, 157)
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
	Fn15026(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn15027(m, 8986163, 266, 8800960)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aT = 0
	Fn15028(m, 15, 524328, aT, aT)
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
	aS = 10266
ai:
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	G = d
	goto ag
U:
	aM = Fn15919(m, 8603117, 8988715, 607)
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
	b8 = Fn15876(m, 14, k, k+36)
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
	Fn15026(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15027(m, 8988715, 617, 8880012)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aN = 0
	Fn15028(m, 40, 524303, aN, aN)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	V = ce
o:
	Fn15908(m, V, 8988715, 618)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 10431
	aO = 0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 10432
	aP = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10433
	aQ = 0
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10434
	aR = 0
	goto ae
ah:
	aS = aJ
	goto ai
T:
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	c = Fn16559(m)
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
	cI = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, 8801080, g)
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
	f = Fn15906(m, i, 8986163, 147)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if f == 0 {
		goto an
	}
	bA = Fn16562(m, c, v, 2, f, 0, l1)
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
	S = Fn15906(m, i, 8986163, 162)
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
	Fn15910(m, o, j, 8986163, 196)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn15910(m, n, j, 8986163, 197)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn15908(m, v, 8986163, 198)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn16561(m, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	at = l
	goto m
aj:
	Fn15026(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn15027(m, 8986163, 129, 8800983)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 15, 524328, Y, Y)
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
	cK = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(h)+27)) = cK
	cL = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cL
	cM = int32(*(*uint16)(unsafe.Add(a, _consts[137])))
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(cM)
	cN = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cN
	cO = 58
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(cO)
	a2 = Fn28022(m, 8801080)
	a = m.M
	if g != 0 {
		goto at
	}
	a3 = a2 + 6
au:
	b = a3 + 2
	e = Fn15905(m, b, 8988715, 383)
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
	cP = Fn28022(m, g)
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
	cS = Fn28022(m, a7)
	a = m.M
	K = 8801080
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
	cV = Fn28022(m, ae)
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
	c4 = Fn28022(m, an)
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
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[139]))))
	if bd == 0 {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bd)
	ab = r + 1
	if q^-1+b != ab {
		r = ab
		goto aJ
	}
	ac = r + 8801081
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
	cY = Fn28022(m, ah)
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
	c1 = Fn28022(m, ak)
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
	dj = Fn16565(m, c)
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
	de = Fn16564(m, c, v, 2, S, bF, l1, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if 0 < de {
		A = S
		goto q
	}
	Fn15026(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15027(m, 8986163, 171, 8800983)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bG = 0
	Fn15028(m, 15, 524328, bG, bG)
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
	Fn15026(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn15027(m, 8986163, 142, 8800983)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ao = 0
	Fn15028(m, 15, 524328, ao, ao)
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
	Fn15026(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15027(m, 8986163, 156, 8800983)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bB = 0
	Fn15028(m, 15, 524328, bB, bB)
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
	Fn15026(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn15027(m, 8986163, 181, 8800983)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 15, 524328, aq, aq)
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
	Fn15026(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn15027(m, 8986163, 178, 8800983)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 15, 524553, ap, ap)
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
	Fn15026(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn15027(m, 8988715, 452, 8736049)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bH = 0
	Fn15028(m, 40, 103, bH, bH)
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
	Fn15026(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn15027(m, 8988715, 456, 8736049)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bK = 0
	Fn15028(m, 40, 102, bK, bK)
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
	Fn15026(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn15027(m, 8986163, 186, 8800983)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	as = 0
	Fn15028(m, 15, 524328, as, as)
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
	ax = Fn15909(m, av, bP, bO+1, 8986163, 291)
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
	Fn15911(m, l0, dP)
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
func Fn17412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, a1, ad, p, q, d, C, D, e, a2, E, a3, F, a4, G, r int32
	var a5, ao, a6, ae, H, a7, a8, a9, ba, ap, aq, bb, af, I, bc, bd int32
	var be, bf, ar, bg, ag, J, bh, bi, bj, bk, as, ah, at, ai, au, av int32
	var bl, aw, ax, ay, bm, bn, bo, s, i, t, u, v, az, j, h, bp int32
	var k, b, bq, l, br, n, bs, aA, bt, bu, bv, bw, aB, aC, bx, by int32
	var bz, bA, aD, aj, w, K, g, bB, bC, bD, bE, aE, aF, aG, aH, bF int32
	var aI, aJ, aK, L, bG, bH, bI, bJ, aL, aM, aN, aO, aP, ak, bK, N int32
	var bL, bM, bN, bO, aQ, aR, al, bP, O, bQ, bR, bS, bT, aS, bU, P int32
	var bV, bW, bX, bY, aT, am, aU, an, aV, aW, bZ, aX, aY, aZ, x, b0 int32
	var y, b1, z, b2, A, B, a0, b3, c, b4, b5, b6, Q, R, b7, S int32
	var f, b8, T, U, b9, V, W, ca, o, X, cb, cc, cd, ce, Y, cf int32
	var cg, ch, ci, Z, cj, ck, cl, cm, aa, cn, ab, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy int32
	if l0 == 0 {
	} else {
		if l1 == 0 {
		} else {
			if l2 == 0 {
			} else {
				ac = *(*int32)(unsafe.Add(a, uint32(l2)+272))
				if 16 < uint32(ac) {
				} else {
					if int32(1)<<(uint(ac)%32)&86016 == 0 {
					} else {
						a1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
						ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						p = 16
						q = -16711936
						d = 8
						C = a1 ^ (int32(uint32((ad^base.I32_rotr(ad, p))&q)>>(uint(d)%32)) ^ base.I32_rotr(ad, d))
						D = 14
						e = 1020
						a2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(D)%32))&e)+uint32(_consts[140])))
						E = 22
						a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(E)%32))&e)+uint32(_consts[141])))
						F = 6
						a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(F)%32))&e)+uint32(_consts[142])))
						G = 255
						r = 2
						a5 = *(*int32)(unsafe.Add(a, uint32(C&G<<(uint(r)%32))+uint32(_consts[143])))
						ao = a2 ^ a3 ^ a4 ^ a5
						a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
						ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						H = a6 ^ (int32(uint32((ae^base.I32_rotr(ae, p))&q)>>(uint(d)%32)) ^ base.I32_rotr(ae, d))
						a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(D)%32))&e)+uint32(_consts[140])))
						a8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(E)%32))&e)+uint32(_consts[141])))
						a9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(F)%32))&e)+uint32(_consts[142])))
						ba = *(*int32)(unsafe.Add(a, uint32(H&G<<(uint(r)%32))+uint32(_consts[143])))
						ap = a7 ^ a8 ^ a9 ^ ba
						aq = ao ^ ap
						bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
						af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						I = bb ^ (int32(uint32((af^base.I32_rotr(af, p))&q)>>(uint(d)%32)) ^ base.I32_rotr(af, d))
						bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(D)%32))&e)+uint32(_consts[140])))
						bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(E)%32))&e)+uint32(_consts[141])))
						be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&e)+uint32(_consts[142])))
						bf = *(*int32)(unsafe.Add(a, uint32(I&G<<(uint(r)%32))+uint32(_consts[143])))
						ar = bc ^ bd ^ be ^ bf ^ ap
						bg = *(*int32)(unsafe.Add(a, uint32(l2)))
						ag = *(*int32)(unsafe.Add(a, uint32(l0)))
						J = bg ^ (int32(uint32((ag^base.I32_rotr(ag, p))&q)>>(uint(d)%32)) ^ base.I32_rotr(ag, d))
						bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(D)%32))&e)+uint32(_consts[140])))
						bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(E)%32))&e)+uint32(_consts[141])))
						bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(F)%32))&e)+uint32(_consts[142])))
						bk = *(*int32)(unsafe.Add(a, uint32(J&G<<(uint(r)%32))+uint32(_consts[143])))
						as = bh ^ bi ^ bj ^ bk
						ah = ar ^ as
						at = base.I32_rotl(aq^ah, p)
						ai = ar ^ ao
						au = int32(uint32((ai^base.I32_rotr(ai, p))&q)>>(uint(d)%32)) ^ base.I32_rotr(ai, d)
						av = at ^ au
						bl = *(*int32)(unsafe.Add(a, uint32(l2)+24))
						aw = aq ^ as
						ax = aw<<(uint(d)%32)&q | int32(uint32(aw)>>(uint(d)%32))&16711935 ^ at
						ay = ax ^ ah
						bm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
						bn = *(*int32)(unsafe.Add(a, uint32(l2)+28))
						bo = *(*int32)(unsafe.Add(a, uint32(l2)+20))
						s = av ^ bl ^ ay
						i = l2 + 44
						t = ay ^ bm
						u = bn ^ au ^ ax
						v = bo ^ ah ^ av
						az = ac + r
						for {
							j = 255
							h = 2
							bp = *(*int32)(unsafe.Add(a, uint32(u&j<<(uint(h)%32))+uint32(_consts[140])))
							k = 6
							b = 1020
							bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(k)%32))&b)+uint32(_consts[141])))
							l = 14
							br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(l)%32))&b)+uint32(_consts[143])))
							n = 22
							bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(n)%32))&b)+uint32(_consts[142])))
							aA = bp ^ (bq ^ (br ^ bs))
							bt = *(*int32)(unsafe.Add(a, uint32(s&j<<(uint(h)%32))+uint32(_consts[140])))
							bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(k)%32))&b)+uint32(_consts[141])))
							bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(l)%32))&b)+uint32(_consts[143])))
							bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(n)%32))&b)+uint32(_consts[142])))
							aB = bt ^ (bu ^ (bv ^ bw))
							aC = aA ^ aB
							bx = *(*int32)(unsafe.Add(a, uint32(t&j<<(uint(h)%32))+uint32(_consts[140])))
							by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(k)%32))&b)+uint32(_consts[141])))
							bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(l)%32))&b)+uint32(_consts[143])))
							bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(n)%32))&b)+uint32(_consts[142])))
							aD = bx ^ (by ^ (bz ^ bA))
							aj = aC ^ aD
							w = 16
							K = -16711936
							g = 8
							bB = *(*int32)(unsafe.Add(a, uint32(v&j<<(uint(h)%32))+uint32(_consts[140])))
							bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(k)%32))&b)+uint32(_consts[141])))
							bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(l)%32))&b)+uint32(_consts[143])))
							bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(n)%32))&b)+uint32(_consts[142])))
							aE = bB ^ (bC ^ (bD ^ bE)) ^ aB
							aF = aE ^ aD
							aG = aC ^ aF
							aH = int32(uint32((aj^base.I32_rotr(aj, w))&K)>>(uint(g)%32)) ^ base.I32_rotr(aj, g) ^ aG
							bF = *(*int32)(unsafe.Add(a, uint32(i)))
							aI = aE ^ aA
							aJ = 16711935
							aK = aI<<(uint(g)%32)&K | int32(uint32(aI)>>(uint(g)%32))&aJ
							L = aH ^ bF ^ aK
							bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(l)%32))&b)+uint32(_consts[140])))
							bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(n)%32))&b)+uint32(_consts[141])))
							bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(k)%32))&b)+uint32(_consts[142])))
							bJ = *(*int32)(unsafe.Add(a, uint32(L&j<<(uint(h)%32))+uint32(_consts[143])))
							aL = bG ^ bH ^ bI ^ bJ
							aM = aK ^ aG
							aN = base.I32_rotl(aF, w)
							aO = aH ^ aN
							aP = 12
							ak = i - aP
							bK = *(*int32)(unsafe.Add(a, uint32(ak+g)))
							N = aM ^ (aO ^ bK)
							bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(l)%32))&b)+uint32(_consts[140])))
							bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(n)%32))&b)+uint32(_consts[141])))
							bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(k)%32))&b)+uint32(_consts[142])))
							bO = *(*int32)(unsafe.Add(a, uint32(N&j<<(uint(h)%32))+uint32(_consts[143])))
							aQ = bL ^ bM ^ bN ^ bO
							aR = aL ^ aQ
							al = 4
							bP = *(*int32)(unsafe.Add(a, uint32(ak+al)))
							O = bP ^ aN ^ aM
							bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(l)%32))&b)+uint32(_consts[140])))
							bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(n)%32))&b)+uint32(_consts[141])))
							bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(k)%32))&b)+uint32(_consts[142])))
							bT = *(*int32)(unsafe.Add(a, uint32(O&j<<(uint(h)%32))+uint32(_consts[143])))
							aS = bQ ^ bR ^ bS ^ bT ^ aQ
							bU = *(*int32)(unsafe.Add(a, uint32(ak)))
							P = aO ^ bU
							bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(l)%32))&b)+uint32(_consts[140])))
							bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(n)%32))&b)+uint32(_consts[141])))
							bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(k)%32))&b)+uint32(_consts[142])))
							bY = *(*int32)(unsafe.Add(a, uint32(P&j<<(uint(h)%32))+uint32(_consts[143])))
							aT = bV ^ bW ^ bX ^ bY
							am = aS ^ aT
							aU = base.I32_rotl(aR^am, w)
							an = aS ^ aL
							aV = int32(uint32((an^base.I32_rotr(an, w))&K)>>(uint(g)%32)) ^ base.I32_rotr(an, g)
							aW = aU ^ aV
							bZ = *(*int32)(unsafe.Add(a, uint32(i+aP)))
							aX = aT ^ aR
							aY = aX<<(uint(g)%32)&K | int32(uint32(aX)>>(uint(g)%32))&aJ ^ aU
							aZ = aY ^ am
							x = aW ^ bZ ^ aZ
							b0 = *(*int32)(unsafe.Add(a, uint32(i+al)))
							y = aZ ^ b0
							b1 = *(*int32)(unsafe.Add(a, uint32(i+w)))
							z = b1 ^ aV ^ aY
							b2 = *(*int32)(unsafe.Add(a, uint32(i+g)))
							A = b2 ^ am ^ aW
							B = i + 32
							a0 = az - h
							if uint32(al) < uint32(a0) {
								s = x
								i = B
								t = y
								u = z
								v = A
								az = a0
								continue
							}
							break
							break
						}
						b3 = *(*int32)(unsafe.Add(a, uint32(B-12)))
						c = 8
						b4 = *(*int32)(unsafe.Add(a, uint32(B-c)))
						b5 = *(*int32)(unsafe.Add(a, uint32(B-4)))
						b6 = *(*int32)(unsafe.Add(a, uint32(B)))
						Q = 255
						R = 2
						b7 = int32(*(*uint8)(unsafe.Add(a, uint32(z&Q<<(uint(R)%32))+uint32(_consts[140]))))
						S = 6
						f = 1020
						b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(S)%32))&f)+uint32(_consts[141])))
						T = 65280
						U = 14
						b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(U)%32))&f)+uint32(_consts[143])))
						V = 16711680
						W = 22
						ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(W)%32))&f)+uint32(_consts[142])))
						o = 24
						X = b6 ^ (b7 | (b8<<(uint(c)%32)&T | (b9<<(uint(c)%32)&V | ca<<(uint(o)%32))))
						*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(X)
						cb = int32(*(*uint8)(unsafe.Add(a, uint32(x&Q<<(uint(R)%32))+uint32(_consts[140]))))
						cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(S)%32))&f)+uint32(_consts[141])))
						cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(U)%32))&f)+uint32(_consts[143])))
						ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(W)%32))&f)+uint32(_consts[142])))
						Y = b5 ^ (cb | (cc<<(uint(c)%32)&T | (cd<<(uint(c)%32)&V | ce<<(uint(o)%32))))
						*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(Y)
						cf = int32(*(*uint8)(unsafe.Add(a, uint32(A&Q<<(uint(R)%32))+uint32(_consts[140]))))
						cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(S)%32))&f)+uint32(_consts[141])))
						ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(U)%32))&f)+uint32(_consts[143])))
						ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(W)%32))&f)+uint32(_consts[142])))
						Z = b4 ^ (cf | (cg<<(uint(c)%32)&T | (ch<<(uint(c)%32)&V | ci<<(uint(o)%32))))
						*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(Z)
						cj = int32(*(*uint8)(unsafe.Add(a, uint32(y&Q<<(uint(R)%32))+uint32(_consts[140]))))
						ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(S)%32))&f)+uint32(_consts[141])))
						cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(U)%32))&f)+uint32(_consts[143])))
						cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(W)%32))&f)+uint32(_consts[142])))
						aa = b3 ^ (cj | (ck<<(uint(c)%32)&T | (cl<<(uint(c)%32)&V | cm<<(uint(o)%32))))
						*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(aa)
						cn = int32(uint32(X) >> (uint(c) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(cn)
						ab = 16
						co = int32(uint32(X) >> (uint(ab) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(co)
						cp = int32(uint32(X) >> (uint(o) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(cp)
						cq = int32(uint32(Y) >> (uint(c) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(cq)
						cr = int32(uint32(Y) >> (uint(ab) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(cr)
						cs = int32(uint32(Y) >> (uint(o) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(cs)
						ct = int32(uint32(Z) >> (uint(c) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(ct)
						cu = int32(uint32(Z) >> (uint(ab) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(cu)
						cv = int32(uint32(Z) >> (uint(o) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(cv)
						cw = int32(uint32(aa) >> (uint(c) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(cw)
						cx = int32(uint32(aa) >> (uint(ab) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(cx)
						cy = int32(uint32(aa) >> (uint(o) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cy)
					}
				}
			}
		}
	}
	return
}
func Fn21273(m *base.Module, l0 int32) int32 {
	a := m.M
	var b0, b, aB, b1, aC, aD, z, aE, c, O, aF, aG, P, b2, b3, b4 int32
	var b5, aH, s, aI, b6, b7, b8, b9, aJ, Q, aK, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, aL, aM, aN, A, cn, co, aO, aP int32
	var B, cp, R, C, aQ, aR, S, cq, cr, cs, aS, aT, T, ct, g, D int32
	var cu, U, V, W, X, aU, aV, aW, Y, aX, E, Z, cv, aY, cw, aZ int32
	var cx, cy, aa, cz, cA, a0, a1, cB, F, ab, a2, a3, cC, cD, cE, cF int32
	var h, a4, cG, cH, a5, t, u, cI, d, a6, ac, a7, a8, a9, i, ad int32
	var ba, bb, bc, ae, bd, v, be, G, bf, af, bg, bh, ag, H, bi, bj int32
	var bk, bl, bm, bn, cJ, bo, j, cK, ah, bp, e, cL, cM, cN, k, ai int32
	var bq, br, bs, aj, bt, w, bu, I, bv, ak, bw, bx, al, J, by, bz int32
	var bA, bB, bC, bD, cO, bE, l, bF, cP, am, cQ, x, cR, bG, bH, cS int32
	var bI, cT, cU, cV, bJ, cW, bK, bL, cX, cY, cZ, c0, bM, an, bN, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, bO, ao, p, ap int32
	var K, de, df, bP, bQ, aq, dg, bR, bS, dh, ar, as, at, bT, bU, bV int32
	var au, bW, av, di, n, o, dj, L, dk, aw, ax, ay, az, bX, f int32
	var dl, bY, dm, y, N, aA, q, dn, r, do, dp, bZ, dq, dr, ds int64
	_, _, _, _, _ = b2, cg, ci, c7, c9
	b0 = m.G0
	b = b0 - 32
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(b1)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aC != aD {
		f = 4
		goto a
	}
	if aD != aC {
		goto t
	}
	z = 0
u:
	aE = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	dl = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dl + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)+28))
	switch aF {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if cq != 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(S)+72))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+4)))
	aS = S + cs*104
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+152))
	if aT != 0 {
		goto y
	}
	T = 0
z:
	ct = *(*int32)(unsafe.Add(a, uint32(aS)+156))
	g = ct - 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D < 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g < D {
		goto A
	}
	U = D
B:
	V = 0
	if U == V {
		E = V
		goto m
	}
	W = cu
	X = T
	aU = U
C:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aV == aW {
		goto D
	}
	E = aV - aW
m:
	if 0 <= E {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	f = 0
a:
	m.G0 = b + 32
	return f
t:
	z = 4
	goto u
c:
	if n != 0 {
		f = n
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dj|o != 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c <= L {
		az = L
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aw = L
	ax = dk + L<<3
H:
	ds = *(*int64)(unsafe.Add(a, uint32(ax)))
	if ds != 0 {
		az = aw
		goto n
	}
	ay = aw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay
	if ay != c {
		aw = ay
		ax = ax + 8
		goto H
	}
	az = c
n:
	if az == c {
		goto I
	}
	bX = 0
J:
	f = bX
	goto a
v:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aP + 1
	if B < c {
		goto K
	}
L:
	if B < c {
		goto M
	}
	aR = B
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aR
	goto l
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	b2 = base.B2i32(P == 1)
O:
	if P == 1 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	b5 = Fn21158(m, b3, b4, l0+80, l0+72)
	a = m.M
	if b5 != 0 {
		goto o
	}
	f = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	f = aO
	goto a
o:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aH
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bY
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+28))
	Fn21144(m, aI, s, aH, bY)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	if b7 != 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+72))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+4)))
	aJ = s + b9*104
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+92))
	if Q == 0 {
		goto j
	}
	aK = aJ + 80
	ca = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if cb == 48 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, _consts[144]))
	if cc != 0 {
		goto Q
	}
R:
	ck = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[ck].(func(*base.Module, int32))(m, Q)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 0
j:
	aL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+44)) = aN
	if aM == aN {
		goto S
	}
	aO = aM
T:
	goto P
b:
	return 0
Q:
	cd = *(*int32)(unsafe.Add(a, _consts[146]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	cg = 25704416
	ch = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = ch - ce
	ci = 25704452
	cj = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = cj - 1
	goto R
S:
	A = Fn21272(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if P == 1 {
		f = A
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if co != 0 {
		f = A
		goto a
	}
	if A == 0 {
		goto O
	}
	aO = A
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	if c <= C {
		goto l
	}
	n = z
	o = 0
	goto c
K:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	R = cp + aP<<3 + 8
	C = B
V:
	dm = *(*int64)(unsafe.Add(a, uint32(R)))
	if dm != 0 {
		goto U
	}
	aQ = C + 1
	if aQ < c {
		R = R + 8
		C = aQ
		goto V
	}
	goto L
M:
	aR = c
	goto N
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	n = z
	o = aF
	goto c
y:
	T = aT + 1
	goto z
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	if g != 0 {
		goto W
	}
X:
	F = z
p:
	ab = c << 3
	a2 = 0
	a3 = base.B2i32(ab == a2)
	if a3 == a2 {
		goto Y
	}
Z:
	if a3 == 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	if F != 0 {
		f = F
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = cF
	a4 = cE
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	switch a4 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
f:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn21144(m, bL, h, 0, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bL)+44))
	if cY != 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+72))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+4)))
	bM = h + c0*104
	an = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	if an == 0 {
		goto k
	}
	bN = bM + 80
	c1 = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if c2 == 48 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[144]))
	if c3 != 0 {
		goto af
	}
ag:
	db = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[db].(func(*base.Module, int32))(m, an)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = 0
k:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+44))
	*(*int32)(unsafe.Add(a, uint32(bO)+44)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if p == 2 {
		n = ao
		o = p
		goto c
	}
	if ao != 0 {
		n = ao
		o = p
		goto c
	}
	ap = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	de = *(*int32)(unsafe.Add(a, uint32(K)+72))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de)+4)))
	bP = K + df*104
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+156))
	aq = bQ - 1
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aq != dg {
		n = ap
		o = p
		goto c
	}
	if 2 <= bQ {
		goto ah
	}
ai:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if di == 0 {
		h = K
		a4 = p
		goto ac
	}
	n = ap
	o = p
	goto c
A:
	U = g
	goto B
D:
	Y = 1
	aX = aU - Y
	if aX != 0 {
		W = W + Y
		X = X + Y
		aU = aX
		goto C
	}
	E = V
	goto m
E:
	if E != 0 {
		goto i
	}
	if g <= D {
		goto i
	}
	goto F
W:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(g) <= uint32(Z) {
		goto aj
	}
	if Z != 0 {
		goto ak
	}
	aY = 64
al:
	y = base.I64_extend_i32_s(aY)
am:
	if uint64(y) < uint64(base.I64_extend_i32_u(g)) {
		y = y << 1
		goto am
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aZ = 7
	cx = Fn19928(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if cx != 0 {
		F = aZ
		goto p
	}
	aa = Fn19932(m, cw, y)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	if aa == 0 {
		F = aZ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aa
	*(*uint32)(unsafe.Add(a, uint32(l0)+64)) = uint32(y)
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a0 = aa
	a1 = cA
an:
	if g != 0 {
		goto ao
	}
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cB + g
	goto X
aj:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = cv
	a1 = 0
	goto an
ak:
	aY = Z
	goto al
ao:
	base.MemoryCopy(m, a1+a0, T, g)
	goto ap
Y:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryFill(m, cC, int32(0), ab)
	goto Z
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryFill(m, cD, int32(0), ab)
	goto ab
g:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dr = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = dr + 1
	goto f
ad:
	switch a5 {
	case 0:
		goto aq
	default:
		goto g
	case 2:
		goto ar
	}
ae:
	if a5 != 0 {
		goto g
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if cI&4 == 0 {
		goto g
	}
	if t <= 0 {
		goto g
	}
	N = 0
as:
	d = u + base.I32_wrap_i64(N)
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ac = a6 & 255
	if 0 <= a6 {
		goto at
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	a8 = a7 & 255
	if 0 <= a7 {
		goto au
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= a9 {
		goto av
	}
	i = b + 24
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= ad {
		goto aw
	}
	ba = 255
	bb = ad & ba
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ae = bc & ba
	if 0 <= bc {
		goto ax
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	v = (bd&127 | bb<<14) & 2080895
	if 0 <= bd {
		goto ay
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	G = (ae<<14 | be&127) & 2080895
	if 0 <= be {
		goto az
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	af = bf | v<<14
	bg = base.I32_extend8_s(bf)
	if 0 <= bg {
		goto aA
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	ag = bh&255 | G<<14
	H = G | v<<7
	if 0 <= bh {
		goto aB
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	bj = bi&255 | af<<14
	if 0 <= bi {
		goto aC
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	bm = bl&255 | ag<<14
	bn = bj & 2080895
	if 0 <= bl {
		goto aD
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bo = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bm<<8&532709120|(cJ|bn<<(uint(bo)%32))) | base.I64_extend_i32_u(int32(uint32(bg)>>3)&bo|H<<4)<<32
	j = 9
d:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = base.I64_extend_i32_u(j)
	ah = cK & 2147483647
q:
	bp = ah
	q = N + aA
aE:
	if bp == 1 {
		goto aF
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dn = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = dn + 1
	r = q
h:
	if r < base.I64_extend_i32_s(t) {
		N = r
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	goto g
at:
	bp = ac
	q = N + 1
	goto aE
au:
	aA = 2
	ah = ac<<7&16256 | a8
	goto q
av:
	aA = 3
	ah = a8<<7&16256 | ac<<14&2080768 | a9
	goto q
aw:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ad) & 255
	j = 1
	goto d
ax:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bb<<7&16256 | ae)
	j = 2
	goto d
ay:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(v | ae<<7&16256)
	j = 3
	goto d
az:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(G | v<<7)
	j = 4
	goto d
aA:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(af|G<<7) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
	j = 5
	goto d
aB:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ag|af<<7&266354560) | base.I64_extend_i32_u(int32(uint32(H)>>18))<<32
	j = 6
	goto d
aC:
	bk = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bj&-266354561|ag<<(uint(bk)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(H)>>11))<<32
	j = bk
	goto d
aD:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bm&-266354561|bn<<7) | base.I64_extend_i32_u(int32(uint32(H)>>4))<<32
	j = 8
	goto d
aF:
	e = u + base.I32_wrap_i64(q)
	cL = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= cL {
		goto aG
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 0 <= cM {
		goto aH
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= cN {
		goto aI
	}
	k = b + 24
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= ai {
		goto aJ
	}
	bq = 255
	br = ai & bq
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aj = bs & bq
	if 0 <= bs {
		goto aK
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	w = (bt&127 | br<<14) & 2080895
	if 0 <= bt {
		goto aL
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	I = (aj<<14 | bu&127) & 2080895
	if 0 <= bu {
		goto aM
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ak = bv | w<<14
	bw = base.I32_extend8_s(bv)
	if 0 <= bw {
		goto aN
	}
	bx = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	al = bx&255 | I<<14
	J = I | w<<7
	if 0 <= bx {
		goto aO
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bz = by&255 | ak<<14
	if 0 <= by {
		goto aP
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bC = bB&255 | al<<14
	bD = bz & 2080895
	if 0 <= bB {
		goto aQ
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bE = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bC<<8&532709120|(cO|bD<<(uint(bE)%32))) | base.I64_extend_i32_u(int32(uint32(bw)>>3)&bE|J<<4)<<32
	l = 9
e:
	r = base.I64_extend_i32_u(l) + q
	goto h
aG:
	r = q + 1
	goto h
aH:
	r = q + 2
	goto h
aI:
	r = q + 3
	goto h
aJ:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ai) & 255
	l = 1
	goto e
aK:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(br<<7&16256 | aj)
	l = 2
	goto e
aL:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(w | aj<<7&16256)
	l = 3
	goto e
aM:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(I | w<<7)
	l = 4
	goto e
aN:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ak|I<<7) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	l = 5
	goto e
aO:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(al|ak<<7&266354560) | base.I64_extend_i32_u(int32(uint32(J)>>18))<<32
	l = 6
	goto e
aP:
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bz&-266354561|al<<(uint(bA)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(J)>>11))<<32
	l = bA
	goto e
aQ:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bC&-266354561|bD<<7) | base.I64_extend_i32_u(int32(uint32(J)>>4))<<32
	l = 8
	goto e
r:
	n = 267
	o = 0
	goto c
ar:
	cU = Fn21158(m, u, t, b+12, b+16)
	a = m.M
	if cU != 0 {
		goto f
	}
aR:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.I64_extend_i32_s(c) <= bZ {
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bJ = cV + base.I32_wrap_i64(bZ)<<3
	dq = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = dq + 1
	cW = Fn21158(m, u, t, b+12, b+16)
	a = m.M
	if cW == 0 {
		goto aR
	}
	goto f
aq:
	cP = Fn21158(m, u, t, b+12, b+16)
	a = m.M
	if cP != 0 {
		goto f
	}
	am = -1
aS:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = cQ & 2147483647
	if x != am {
		goto aT
	}
	bH = am
aU:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bI = cS + x<<3
	dp = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(bI))) = dp + 1
	cT = Fn21158(m, u, t, b+12, b+16)
	a = m.M
	if cT == 0 {
		am = bH
		goto aS
	}
	goto f
aT:
	if c <= x {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bG = cR + x<<3
	do = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = do + 1
	bH = x
	goto aU
af:
	c4 = *(*int32)(unsafe.Add(a, _consts[146]))
	c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	c7 = 25704416
	c8 = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = c8 - c5
	c9 = 25704452
	da = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = da - 1
	goto ag
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(bP)+152))
	if bR != 0 {
		goto aV
	}
	bS = 0
aW:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ar = 0
	if aq == ar {
		av = ar
		goto s
	}
	as = bS
	at = dh
	bT = aq
aX:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bU == bV {
		goto aY
	}
	av = bU - bV
s:
	if av != 0 {
		n = ap
		o = p
		goto c
	}
	goto ai
aV:
	bS = bR + 1
	goto aW
aY:
	au = 1
	bW = bT - au
	if bW != 0 {
		as = as + au
		at = at + au
		bT = bW
		goto aX
	}
	av = ar
	goto s
G:
	f = 0
	goto a
I:
	bX = 267
	goto J
}
func Fn22749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bP, l, bQ, b, c, bR, bS, y, bT, bU, z, g, A, h, B, bV int32
	var bW, n, o, C, bX, bY, D, bZ, b0, E, F, i, G, j, H, I int32
	var f, J, b1, b2, K, b3, b4, L, N, O, b5, b6, P, b7, b8, Q int32
	var b9, ca, R, S, T, U, V, W, X, Y, cb, cc, Z, cd, ce, aa int32
	var ab, ac, cf, cg, ad, ch, ci, ae, cj, ck, af, ag, ah, ai, aj, ak int32
	var cl, cm, al, cn, co, am, an, ao, cp, cq, ap, cr, cs, aq, ct, cu int32
	var ar, as, at, au, av, aw, ax, cv, cw, ay, cx, cy, az, aA, aB, cz int32
	var cA, aC, cB, cC, aD, aE, cD, cE, aF, aG, aH, aI, p, q, r, aJ int32
	var aK, aL, aM, d, e, cF, cG, k, aN, aO, cH, cI, s, cJ, cK, t int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, cL, cM, ba, bb, cN, cO, cP, cQ, u, x, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, cR, cS, bn, bo, cT, cU int32
	var cV, cW, v, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cX, cY int32
	var bA, bB, cZ, c0, c1, c2, w, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, c3, c4, bN, bO, c5, c6, c7 int32
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = bP + l4
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	b = bQ + 128
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(l2)+54)))
	y = bR * bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(l2)+22)))
	z = bT * bU
	g = 6810
	A = (y + z) * g
	h = 4209
	B = A + z*h
	bV = int32(*(*int16)(unsafe.Add(a, uint32(l2)+6)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 13
	o = 1024
	C = bV*bW<<(uint(n)%32) | o
	bX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(l2)+38)))
	D = bX * bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+70)))
	E = bZ * b0
	F = D - E
	i = 2896
	G = C + F*i
	j = 6476
	H = (D + E) * j
	I = G + H
	f = 11
	J = (B + I) >> (uint(f) % 32)
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+50)))
	K = b1 * b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+18)))
	L = b3 * b4
	N = (K + L) * g
	O = N + L*h
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = b5*b6<<(uint(n)%32) | o
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	Q = b7 * b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(l2)+66)))
	R = b9 * ca
	S = Q - R
	T = P + S*i
	U = (Q + R) * j
	V = T + U
	W = (O + V) >> (uint(f) % 32)
	X = (J + W) * g
	Y = X + W*h
	cb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(l2)+52)))
	Z = cb * cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	aa = cd * ce
	ab = (Z + aa) * g
	ac = ab + aa*h
	cf = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = cf*cg<<(uint(n)%32) | o
	ch = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(l2)+36)))
	ae = ch * ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(l2)+68)))
	af = cj * ck
	ag = ae - af
	ah = ad + ag*i
	ai = (ae + af) * j
	aj = ah + ai
	ak = (ac + aj) >> (uint(f) % 32)
	cl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(l2)+56)))
	al = cl * cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	co = int32(*(*int16)(unsafe.Add(a, uint32(l2)+24)))
	am = cn * co
	an = (al + am) * g
	ao = an + am*h
	cp = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = cp*cq<<(uint(n)%32) | o
	cr = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cs = int32(*(*int16)(unsafe.Add(a, uint32(l2)+40)))
	aq = cr * cs
	ct = *(*int32)(unsafe.Add(a, uint32(c)+144))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(l2)+72)))
	ar = ct * cu
	as = aq - ar
	at = ap + as*i
	au = (aq + ar) * j
	av = at + au
	aw = (ao + av) >> (uint(f) % 32)
	ax = ak - aw
	cv = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(l2)+48)))
	ay = cv * cw
	cx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cy = int32(*(*int16)(unsafe.Add(a, uint32(l2)+16)))
	az = cx * cy
	aA = (ay + az) * g
	aB = aA + az*h
	cz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	aC = cz * cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(l2)+64)))
	aD = cB * cC
	aE = aC - aD
	cD = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = cD*cE<<(uint(n)%32) | o
	aG = aE*i + aF
	aH = (aC + aD) * j
	aI = aG + aH
	p = 2
	q = -8192
	r = 131072
	aJ = (aB+aI)<<(uint(p)%32)&q + r
	aK = ax*i + aJ
	aL = (ak + aw) * j
	aM = aK + aL
	d = 18
	e = 1023
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(Y+aM)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(aM-Y)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(cG)
	k = -17828
	aN = X + J*k
	aO = aK - aL
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(aN+aO)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(aO-aN)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(cI)
	s = 268423872
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(ax*s+aJ)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = cK + l4
	aP = A + y*k
	aQ = G - H
	aR = (aP + aQ) >> (uint(f) % 32)
	aS = N + K*k
	aT = T - U
	aU = (aS + aT) >> (uint(f) % 32)
	aV = (aR + aU) * g
	aW = aV + aU*h
	aX = ab + Z*k
	aY = ah - ai
	aZ = (aX + aY) >> (uint(f) % 32)
	a0 = an + al*k
	a1 = at - au
	a2 = (a0 + a1) >> (uint(f) % 32)
	a3 = aZ - a2
	a4 = aA + ay*k
	a5 = aG - aH
	a6 = (a4+a5)<<(uint(p)%32)&q + r
	a7 = a3*i + a6
	a8 = (aZ + a2) * j
	a9 = a7 + a8
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(aW+a9)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(a9-aW)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(cM)
	ba = aV + aR*k
	bb = a7 - a8
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(ba+bb)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bb-ba)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(a3*s+a6)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = cQ + l4
	x = -11584
	bc = (F*x + C) >> (uint(f) % 32)
	bd = (S*x + P) >> (uint(f) % 32)
	be = (bc + bd) * g
	bf = be + bd*h
	bg = (aE*1073730240+aF)<<(uint(p)%32)&q + r
	bh = (ag*x + ad) >> (uint(f) % 32)
	bi = (as*x + ap) >> (uint(f) % 32)
	bj = bh - bi
	bk = bg + bj*i
	bl = (bh + bi) * j
	bm = bk + bl
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bf+bm)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bm-bf)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(cS)
	bn = be + bc*k
	bo = bk - bl
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bn+bo)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bo-bn)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bj*s+bg)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	v = cW + l4
	bp = (aQ - aP) >> (uint(f) % 32)
	bq = (aT - aS) >> (uint(f) % 32)
	br = (bp + bq) * g
	bs = br + bq*h
	bt = (a5-a4)<<(uint(p)%32)&q + r
	bu = (aY - aX) >> (uint(f) % 32)
	bv = (a1 - a0) >> (uint(f) % 32)
	bw = bu - bv
	bx = bt + bw*i
	by = (bu + bv) * j
	bz = bx + by
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bs+bz)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bz-bs)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(cY)
	bA = br + bp*k
	bB = bx - by
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bA+bB)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bB-bA)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bw*s+bt)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	w = c2 + l4
	bC = (I - B) >> (uint(f) % 32)
	bD = (V - O) >> (uint(f) % 32)
	bE = (bC + bD) * g
	bF = bE + bD*h
	bG = (aI-aB)<<(uint(p)%32)&q + r
	bH = (aj - ac) >> (uint(f) % 32)
	bI = (av - ao) >> (uint(f) % 32)
	bJ = bH - bI
	bK = bG + bJ*i
	bL = (bH + bI) * j
	bM = bK + bL
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bF+bM)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bM-bF)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(c4)
	bN = bE + bC*k
	bO = bK - bL
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bN+bO)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bO-bN)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(bJ*s+bG)>>(uint(d)%32))&e))))
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(c7)
	return
}
func Fn22911(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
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
func Fn23091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn23092(m, l0)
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
	av = 23893372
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
	Fn26750(m, aB, bB, bD, aA)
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
	Fn26750(m, aJ, bL, bN, aH)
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
	em = Fn26714(m, b+160)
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
		b9 = 9357320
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
	by = Fn24110(m, l1, l2)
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
	L = Fn26851(m, 0, ag, l2)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	i = Fn26853(m, L, 23893377, 0, l2)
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
	cb = Fn25594(m, b+160, N, aR, aR, aR)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = Fn25598(m, l0+1964, cb)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = Fn25590(m, cb)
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
	cc = Fn25594(m, b+160, O, aS, aS, aS)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = Fn25598(m, l0+2000, cc)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = Fn25590(m, cc)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 23893516
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+149)) = at
	eP = Fn28015(m, f, 23893372)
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
	Fn26857(m, L, 23893408, b+120, l2)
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
	fT = Fn26968(m, cl+aT<<1, co)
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
	fY = Fn26968(m, cu+aX<<1, cx)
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
	f3 = Fn26968(m, cE+a1<<1, cH)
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
	f8 = Fn26968(m, cO+a5<<1, cR)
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
	gd = Fn26968(m, cY+a9<<1, c1)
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
	gi = Fn26968(m, c8+bd<<1, db)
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
	gn = Fn26968(m, di+bh<<1, dl)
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
	gt = Fn26968(m, ds+bl<<1, dv)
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
	gy = Fn26968(m, dC+bp<<1, dF)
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
	gD = Fn26968(m, dM+bt<<1, dP)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24309316
	gH = Fn26391(m, ag, b+84, 4, b+92)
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
	Fn23093(m, l0, b+84, l2)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
z:
	bx = Fn26851(m, 8582081, ag, l2)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(gM)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23893724
	Fn26857(m, bx, 23893440, b+8, l2)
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
	dU = Fn26705(m, b+160, 9007630, -1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = Fn26720(m, gQ+2232, dU)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = Fn26714(m, dU)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dV = Fn26705(m, gU, 9007620, -1)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = Fn26720(m, gW+2296, dV)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = Fn26714(m, dV)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dW = Fn26705(m, g0, 9300121, -1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = Fn26720(m, g2+2360, dW)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = Fn26714(m, dW)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dX = Fn26705(m, b+160, 9007630, -1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = Fn26720(m, g8+2040, dX)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = Fn26714(m, dX)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = Fn26705(m, hc, 9007620, -1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = Fn26720(m, he+2104, dY)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = Fn26714(m, dY)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dZ = Fn26705(m, hi, 9300121, -1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = Fn26720(m, hk+2168, dZ)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = Fn26714(m, dZ)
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
	hr = Fn26714(m, b+20)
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
	b8 = 9357320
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
	Fn23092(m, l0)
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
	Fn25474(m, hu)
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
	ce = 23893377
	*(*int32)(unsafe.Add(a, uint32(ah))) = ce
	eQ = Fn28022(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	eS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eT = Fn25464(m, b+160, eR, eS, l2)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn25467(m, eT, 47, l2)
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
	eX = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = eX
c6:
	eY = *(*int32)(unsafe.Add(a, uint32(P)))
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e0 = Fn25464(m, eV, eY, eZ, l2)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = Fn25467(m, e0, 47, l2)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ai = b + 96
	cf = 23893392
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	e4 = Fn28022(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e7 = Fn25464(m, e2, e5, e6, l2)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn26857(m, L, e9, b+120, l2)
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
	Fn25474(m, fc)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto da
as:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fL = Fn26720(m, fK+644, l0+4)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto at
au:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fP = Fn26720(m, fO+1092, l0+68)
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
	Fn26834(m, bx)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto cS
cT:
	Fn26834(m, i)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto cU
cV:
	Fn26834(m, L)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn24436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bJ = Fn24440(m, l0, bI+int32(uint32(C)>>11)&2097148, int32(uint32(C)>>8)&31, l4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = bJ
	goto b
d:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = Fn24439(m, l0, bF+int32(uint32(B)>>10)&4194296, int32(uint32(B)>>8)&31, l4)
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
	ai = 24309316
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
	aY = Fn24436(m, l0, l1, r, 1, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aj = Fn24434(m, l0, c, aY, l4)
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
	bB = Fn26714(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn26714(m, b+184)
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
	ah = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	h = b + 180
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aI)
	aJ = 34
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	aK = Fn24438(m, l0, h, l1, l2, b+16, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aN = Fn26600(m, l0+84, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn26714(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn26714(m, b+20)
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
	aE = Fn24437(m, l0, base.I64_extend_i32_u((s-S*R)*14+2|(aB<<8+512)|(aD<<16+262144)|-33554432)<<32|83887360, l4)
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
	aW = Fn24438(m, l0, c, l1, r, b+180, l4)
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
	j = Fn26159(m, b+16, b+12, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = Fn26161(m, j, l4)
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
	by = Fn26600(m, l0+84, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	at = bx<<13 | 199
F:
	Fn26160(m, j)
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
	a9 = Fn26720(m, c, j+24)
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
	Fn26757(m, c, am)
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
	be = Fn26711(m, c, x, x, b+270, x, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if y&207 == 201 {
		goto L
	}
	bi = Fn24436(m, l0, l1, y, 1, l4)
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
	f = Fn25472(m, 88)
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
	Fn27072(m, i, f, l4)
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
	bv = Fn26161(m, j, l4)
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
	bg = Fn24438(m, l0, c, l1, y, w, l4)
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
	bm = Fn26707(m, f+4, c)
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
func Fn24438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn26159(m, b+12, b+8, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = Fn26161(m, c, l5)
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
	ah = Fn26753(m, l1, c+24, D, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ak = Fn24436(m, l0, l2, aj, 1, l5)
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
	Fn26160(m, c)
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
	Q = Fn24436(m, l0, l2, O|P<<16, 1, l5)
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
	d = Fn25472(m, 88)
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
	Fn27072(m, l0+60, d, l5)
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
	U = Fn26707(m, d+4, l1)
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
	f = Fn25472(m, 88)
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
	Fn27072(m, q, f, l5)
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
	aA = Fn26161(m, c, l5)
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
	ao = Fn26707(m, f+4, l1)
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
func Fn24563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, cm, cn, i, n, aK, co, aL, cp, cq, cr, cs, ct, cu, J, aM int32
	var b, K, cv, aN, cw, cx, cy, cz, cA, cB, L, aO, c, w, N, aP int32
	var aQ, cC, cD, O, aR, aS, cE, aT, P, aU, aV, cF, cG, Q, aW, aX int32
	var R, S, aY, cH, x, T, U, aZ, o, y, a0, a1, V, a2, z, A int32
	var W, a3, B, p, q, a4, a5, X, Y, cI, Z, a6, a7, r, a8, aa int32
	var a9, C, cJ, ab, ac, k, ba, cK, D, ad, bb, ae, af, bc, ag, bd int32
	var be, cL, l, ah, bf, bg, cM, s, bh, cN, ai, bi, aj, bj, bk, t int32
	var u, bl, ak, bm, bn, cO, al, bo, bp, bq, am, E, br, an, bs, cP int32
	var F, ao, bt, ap, bu, bv, bw, aq, bx, by, ar, as, bz, bA, G, at int32
	var bB, bC, au, bD, av, aw, ax, bE, bF, bG, ay, bH, f, az, bI, bJ int32
	var bK, aA, aB, j, v, H, I, bL, bM, aC, aD, bN, aE, bO, bP, e int32
	var aF, bQ, bR, bS, g, cQ, bT, cR, bU, cS, bV, bW, cT, bX, cU, bY int32
	var bZ, b0, b1, h int32
	var aG, b2, b3, b4, b5, b6, b7, aH, b8, aI, b9, ca, cb, cc, cd, ce int64
	var aJ, cf, cV, cg, ch, ci, cj, ck, cl int64
	_, _ = cK, cN
	d = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < cm {
		h = d
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i&12 != 0 {
		goto r
	}
	n = 0
s:
	aK = d
e:
	aG = Fn24266(m, l0, l3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	b2 = int64(uint64(aG) >> 32)
	aL = base.I32_wrap_i64(b2)
	if uint64(aG) < 144115192370823168 {
		goto f
	}
	if uint32(n) <= uint32(aL) {
		goto f
	}
	b3 = aG
t:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int64)(unsafe.Add(a, uint32(cp+cq<<3-8))) = b3 & -4294967296
	b4 = Fn24266(m, l0, l3)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	b5 = int64(uint64(b4) >> 32)
	if b5 == 0 {
		goto g
	}
	aH = b4
	b8 = b5
u:
	J = base.I32_wrap_i64(b8)
	aM = 1
	if uint64(aH) < 144115192370823168 {
		b = J
		K = aM
		goto c
	}
	if uint32(J) < uint32(n) {
		b3 = aH
		goto t
	}
	b = J
	K = aM
c:
	aI = Fn24266(m, l1, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	b9 = int64(uint64(aI) >> 32)
	aN = base.I32_wrap_i64(b9)
	if uint64(aI) < 144115192370823168 {
		goto h
	}
	if uint32(n) <= uint32(aN) {
		goto h
	}
	ca = aI
v:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	*(*int64)(unsafe.Add(a, uint32(cw+cx<<3-8))) = ca & -4294967296
	cb = Fn24266(m, l1, l3)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	cc = int64(uint64(cb) >> 32)
	if cc == 0 {
		goto i
	}
	aJ = cb
	cf = cc
w:
	L = base.I32_wrap_i64(cf)
	aO = 1
	if uint64(aJ) < 144115192370823168 {
		c = L
		w = aO
		goto j
	}
	if uint32(L) < uint32(n) {
		ca = aJ
		goto v
	}
	c = L
	w = aO
j:
	if c != b {
		goto x
	}
	if b != 1 {
		aK = w
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cH {
		h = d
		goto a
	}
	x = i >> 12
	if x <= 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i&2048 != 0 {
		goto y
	}
	bb = 0
	ae = bb
	af = bb
	bc = d
z:
	ag = U + af<<3
	bd = af
A:
	be = bd + 1
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	l = int32(uint32(cL) >> 16)
	if l == 0 {
		ag = ag + 8
		bd = be
		goto A
	}
	ah = T + ae<<3
	bf = ae
B:
	bg = bf + 1
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	s = int32(uint32(cM) >> 16)
	if s == 0 {
		ah = ah + 8
		bf = bg
		goto B
	}
	if uint32(l) < uint32(s) {
		goto C
	}
	bh = 1
D:
	cN = base.B2i32(s == l)
	if s == l {
		goto E
	}
	ai = bh
F:
	if l == 256 {
		goto G
	}
	bi = 0
H:
	if s == l {
		goto I
	}
	aj = 1
J:
	if aj == 0 {
		ae = bg
		af = be
		bc = ai
		goto z
	}
	if aj != 16 {
		h = ai
		goto a
	}
k:
	if i&1024 != 0 {
		goto K
	}
L:
	G = 0
	if x < 2 {
		h = G
		goto a
	}
	if i&1536 == 512 {
		goto M
	}
	at = 16191
N:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	au = 0
	bD = au
	av = au
	aw = au
O:
	ax = bC + av<<3
	bE = bD
	bF = av
P:
	bG = bF + 1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bH = bE | ay
	f = at & ay
	if f == 0 {
		ax = ax + 8
		bE = bH
		bF = bG
		goto P
	}
	az = bB + aw<<3
	bI = bH
	bJ = aw
Q:
	bK = bJ + 1
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = bI | aA
	j = at & aA
	if j == 0 {
		az = az + 8
		bI = aB
		bJ = bK
		goto Q
	}
	if f != j {
		goto R
	}
	if f != 256 {
		bD = aB
		av = bG
		aw = bK
		goto O
	}
	if x == 2 {
		h = G
		goto a
	}
	if w|aB&192 == 0 {
		h = G
		goto a
	}
	bM = 0
	aC = bM
	aD = bM
S:
	bN = aC
	aE = bC + aC<<3
T:
	ck = *(*int64)(unsafe.Add(a, uint32(aE)))
	bO = bN + 1
	bP = base.I32_wrap_i64(ck)
	if uint32(bP&65535) < 257 {
		goto U
	}
	e = bP | -193
V:
	if e == 0 {
		bN = bO
		aE = aE + 8
		goto T
	}
	aF = bB + aD<<3
	bQ = aD
W:
	cl = *(*int64)(unsafe.Add(a, uint32(aF)))
	bR = bQ + 1
	bS = base.I32_wrap_i64(cl)
	if uint32(bS&65535) < 257 {
		goto X
	}
	g = bS | -193
Y:
	if g == 0 {
		aF = aF + 8
		bQ = bR
		goto W
	}
	if e != g {
		goto Z
	}
	if e != 1 {
		aC = bO
		aD = bR
		goto S
	}
	h = G
a:
	return h
r:
	n = cn + 1
	goto s
b:
	return 0
f:
	if b2 == 0 {
		goto e
	}
	b = aL
	K = aK
	goto c
g:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int64)(unsafe.Add(a, uint32(cs+ct<<3-8))) = 0
	b6 = Fn24266(m, l0, l3)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	b7 = int64(uint64(b6) >> 32)
	if b7 == 0 {
		goto g
	}
	aH = b6
	b8 = b7
	goto u
h:
	if b9 == 0 {
		goto c
	}
	c = aN
	w = K
	goto j
i:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	*(*int64)(unsafe.Add(a, uint32(cz+cA<<3-8))) = 0
	cd = Fn24266(m, l1, l3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	ce = int64(uint64(cd) >> 32)
	if ce == 0 {
		goto i
	}
	aJ = cd
	cf = ce
	goto w
x:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if N == 0 {
		R = c
		S = b
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(b)>>24)))))
	aQ = 0
	if base.B2i32(aP == aQ)&base.B2i32(b != 1) == aQ {
		goto aa
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if uint32(b) < uint32(cC) {
		goto ab
	}
	aS = b
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aT = cE
	P = aS
ad:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(c)>>24)))))
	aV = 0
	if base.B2i32(aU == aV)&base.B2i32(2 <= uint32(c)) == aV {
		goto ae
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if uint32(c) < uint32(cF) {
		goto af
	}
	aX = c
ag:
	R = aX
	S = P
l:
	if uint32(S) < uint32(R) {
		goto ah
	}
	aY = 1
ai:
	return aY
aa:
	aT = N
	P = b&16777215 | aP<<24
	goto ad
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	O = cD
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(aR) <= uint32(b|65535) {
		O = O + 4
		goto aj
	}
	aS = aR<<24 + b
	goto ac
ae:
	R = c&16777215 | aU<<24
	S = P
	goto l
af:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	Q = cG
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aW) <= uint32(c|65535) {
		Q = Q + 4
		goto ak
	}
	aX = aW<<24 + c
	goto ag
ah:
	aY = -1
	goto ai
y:
	aZ = 8
	o = d
	y = d
	a0 = d
	a1 = d
al:
	V = U + y<<3
	a2 = a1
am:
	z = a2 + 1
	cV = *(*int64)(unsafe.Add(a, uint32(V)))
	if uint64(cV-144115192370823168) < 18302628885633695744 {
		V = V + 8
		a2 = z
		goto am
	}
	A = T + o<<3
	W = o
m:
	a3 = A + 8
	B = W + 1
	cg = *(*int64)(unsafe.Add(a, uint32(A)))
	ch = int64(uint64(cg) >> 32)
	if 144115192370823167 < uint64(cg) {
		A = a3
		W = B
		goto m
	}
	if ch == 0 {
		A = a3
		W = B
		goto m
	}
	p = z - 1
	q = B - 1
	a4 = a0
an:
	if p <= y {
		goto ao
	}
	a5 = p
	X = U - aZ + p<<3
ap:
	Y = a5 - 1
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = int32(uint32(cI) >> 16)
	if Z != 0 {
		goto aq
	}
	if y < Y {
		a5 = Y
		X = X - 8
		goto ap
	}
aq:
	if Z != 0 {
		goto ar
	}
	a6 = 28
as:
	a7 = Y
	r = Z
	a8 = a6
at:
	if q <= o {
		ac = q
		k = 0
		goto n
	}
	aa = T - aZ + q<<3
	a9 = q
au:
	C = a9 - 1
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = int32(uint32(cJ) >> 16)
	if ab != 0 {
		ac = C
		k = ab
		goto n
	}
	if o < C {
		aa = aa - 8
		a9 = C
		goto au
	}
	ac = C
	k = ab
n:
	if uint32(r) < uint32(k) {
		goto av
	}
	ba = 1
aw:
	cK = base.B2i32(r == k)
	if r == k {
		goto ax
	}
	D = ba
ay:
	if r == k {
		goto az
	}
	ad = 1
aA:
	if ad == 0 {
		p = a7
		q = ac
		a4 = D
		goto an
	}
	if ad != 28 {
		h = D
		goto a
	}
	if ch != 1 {
		o = B
		y = z
		a0 = D
		a1 = z
		goto al
	}
	goto k
ao:
	a7 = p
	r = 0
	a8 = 28
	goto at
ar:
	a6 = 0
	goto as
av:
	ba = -1
	goto aw
ax:
	D = a4
	goto ay
az:
	ad = a8
	goto aA
C:
	bh = -1
	goto D
E:
	ai = bc
	goto F
G:
	bi = 16
	goto H
I:
	aj = bi
	goto J
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bk = 0
	t = bk
	u = bk
aB:
	if x != 0 {
		goto aC
	}
	am = t
	E = bj + t<<3
o:
	br = E + 8
	an = am + 1
	ci = *(*int64)(unsafe.Add(a, uint32(E)))
	bs = base.I32_wrap_i64(ci)
	if uint64(ci) < 4294967296 {
		am = an
		E = br
		goto o
	}
	if bs == 0 {
		am = an
		E = br
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = cP + u<<3
	ao = u
p:
	bt = F + 8
	ap = ao + 1
	cj = *(*int64)(unsafe.Add(a, uint32(F)))
	bu = base.I32_wrap_i64(cj)
	if uint64(cj) < 4294967296 {
		F = bt
		ao = ap
		goto p
	}
	if bu == 0 {
		F = bt
		ao = ap
		goto p
	}
	bv = an
	bw = ap
	aq = bs
	bx = bu
aD:
	by = 49152
	ar = aq & by
	as = bx & by
	if ar != as {
		goto aE
	}
	if aq&-65536 != 16777216 {
		t = bv
		u = bw
		goto aB
	}
	goto L
aC:
	bl = t
	ak = bj + t<<3
aF:
	bm = bl + 1
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(bn) < 65536 {
		bl = bm
		ak = ak + 8
		goto aF
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = cO + u<<3
	bo = u
aG:
	bp = bo + 1
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bq) < 65536 {
		al = al + 8
		bo = bp
		goto aG
	}
	bv = bm
	bw = bp
	aq = bn
	bx = bq
	goto aD
aE:
	if i&256 == 0 {
		goto aH
	}
	if uint32(ar) < uint32(as) {
		goto aI
	}
	bA = -1
aJ:
	return bA
aH:
	if uint32(ar) < uint32(as) {
		goto aK
	}
	bz = 1
aL:
	return bz
aK:
	bz = -1
	goto aL
aI:
	bA = 1
	goto aJ
M:
	at = 65343
	goto N
R:
	if i&1792 != 768 {
		H = f
		I = j
		goto d
	}
	if uint32(f) < 257 {
		v = f
		goto q
	}
	if 65536 <= uint32(ay) {
		goto aM
	}
	v = f + 16384
q:
	if uint32(j) < 257 {
		H = v
		I = j
		goto d
	}
	if 65536 <= uint32(aA) {
		goto aN
	}
	H = v
	I = j + 16384
d:
	if uint32(H) < uint32(I) {
		goto aO
	}
	bL = 1
aP:
	return bL
aM:
	v = f ^ 49152
	goto q
aN:
	H = v
	I = j ^ 49152
	goto d
aO:
	bL = -1
	goto aP
U:
	e = base.I32_wrap_i64(int64(uint64(ck) >> 32))
	goto V
X:
	g = base.I32_wrap_i64(int64(uint64(cl) >> 32))
	goto Y
Z:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cQ != 0 {
		goto aQ
	}
	bZ = e
	b0 = g
aR:
	if uint32(bZ) < uint32(b0) {
		goto aS
	}
	b1 = 1
aT:
	return b1
aQ:
	bT = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(e)>>24)))))
	if base.B2i32(bU == bT)&base.B2i32(2 <= uint32(e)) == bT {
		goto aU
	}
	cS = Fn24353(m, l2, e)
	a = m.M
	bV = cS
aV:
	bW = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(g)>>24)))))
	if base.B2i32(bX == bW)&base.B2i32(2 <= uint32(g)) == bW {
		goto aW
	}
	cU = Fn24353(m, l2, g)
	a = m.M
	bY = cU
aX:
	bZ = bV
	b0 = bY
	goto aR
aU:
	bV = e&16777215 | bU<<24
	goto aV
aW:
	bY = g&16777215 | bX<<24
	goto aX
aS:
	b1 = -1
	goto aT
}
func Fn25055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, cf, b, ax, j, z, e, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, cg, ay, az, ch, o, ci, cj, R, ck int32
	var aA, aB, cl, cm, cn, S, aC, aD, aE, aF, co, aG, p, cp, q, aH int32
	var r, cq, T, l, aI, s, aJ, n, U, k, aK, aL, V, aM, W, cr int32
	var X, aN, aO, Y, aP, aQ, aR, aS, cs, Z, aT, aa, aU, ab, f, ct int32
	var ac, aV, cu, ad, aW, aX, ae, aY, aZ, a0, a1, af, a2, ag, cv, ah int32
	var a3, a4, ai, a5, a6, a7, a8, t, a9, u, cw, ba, v, i, cx, bb int32
	var bc, bd, cy, aj, be, bf, cz, ak, al, bg, bh, bi, bj, cA, bk, bl int32
	var bm, cB, am, bn, an, cC, ao, bo, bp, ap, bq, br, bs, bt, cD, bu int32
	var bv, bw, cE, cF, w, bx, aq, by, bz, d, bA, cG, cH, bB, cI, bC int32
	var cJ, bD, cK, bE, cL, bF, cM, bG, cN, bH, cO, bI, cP, bJ, cQ, bK int32
	var cR, bL, cS, bM, cT, bN, cU, bO, cV, bP, bQ, bR int32
	var g, bS, cW, bT, h, bU, ar, bV, cX, bW, as, bX, bY, bZ, b0 int64
	var b1, b2, b3, at, x, au, b4, cY, cZ, y, b5, c0, c1, c2, c3, b6 float64
	var b7, b8, b9, ca, cb, cc, av, aw, cd, ce float64
	_ = cG
	c = 0
	g = 0
	b1 = float64(0)
	cf = m.G0
	b = cf - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	bS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax <= c {
		goto f
	}
	j = b + 208
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	e = b + 68
	b3 = float64(1)
	at = b3
	x = b1
	A = c
	au = b3
	B = c
	C = c
	D = c
	E = c
	F = c
	G = c
	H = c
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
	P = c
	Q = c
g:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = 2
	az = *(*int32)(unsafe.Add(a, uint32(cg+Q<<(uint(ay)%32))))
	cW = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cW
	ch = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ch
	o = b + 32
	ci = *(*int32)(unsafe.Add(a, _consts[150]))
	cj = *(*int32)(unsafe.Add(a, uint32(b+128)))
	R = *(*int32)(unsafe.Add(a, uint32(ci+cj<<(uint(ay)%32))))
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R == 0 {
		goto h
	}
	ck = Fn28022(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ck
i:
	bT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	aA = b + 24
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	p = 0
l:
	cp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cp {
		goto a
	}
	if p == 0 {
		goto m
	}
	q = b + 152
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aH != 0 {
		goto n
	}
	r = 9357320
o:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto p
	}
	cq = Fn28022(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cq
q:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = h
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	ar = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	l = base.I32_wrap_i64(int64(uint64(ar) >> 32))
	if l <= T {
		goto b
	}
	aI = base.I32_wrap_i64(ar)
	s = l - 1
	if s == 0 {
		goto r
	}
	aJ = 0
	n = aJ
	U = 1
	k = aJ
s:
	aK = n + aI
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	switch aL - 42 {
	case 0, 5:
		goto t
	default:
		Z = k
		aT = aL
	}
u:
	if aT&255 == 47 {
		goto v
	}
	aa = U
w:
	aU = n + 1
	if s != aU {
		n = aU
		U = aa
		k = Z
		goto s
	}
	ab = aa
	f = Z
x:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(s+aI))))
	switch ct - 42 {
	case 0, 5:
		goto y
	default:
	}
	ac = b + 200
	aV = b + 176
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if f < ad {
		goto z
	}
	aW = ad
A:
	aX = 0
	if aX <= f {
		goto B
	}
	ae = aX
C:
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu + ae
	aY = ad - ae
	if l < aY {
		goto D
	}
	aZ = aY
E:
	a0 = 0
	if a0 <= l {
		goto F
	}
	a1 = a0
G:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a1
	cX = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	Fn25057(m, b+40, b, ab, l3)
	a = m.M
b:
	t = b + 144
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != 0 {
		goto H
	}
	u = 9357320
I:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto J
	}
	cw = Fn28022(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cw
K:
	as = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	ba = base.I32_wrap_i64(as)
	v = base.I32_wrap_i64(int64(uint64(as) >> 32))
	if 0 < v {
		goto L
	}
M:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = bX
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bX
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bc
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(bc)
	bd = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bd
	b4 = Fn23590(m, b+200, ba, v, b+184)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cy == v {
		y = b4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	y = b4
c:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cF {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 30 {
		goto d
	}
	if uint32(w+59) < 8 {
		goto N
	}
	bx = -30
O:
	aq = bx + w
	if uint32(w+59) < 8 {
		goto P
	}
	by = 10
Q:
	bz = aq >> 31
	b5 = Fn27915(m, base.F64_convert_i32_s(by), base.F64_convert_i32_u(aq^bz-bz))
	a = m.M
	if 0 <= aq {
		goto R
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_mul(b5, c1)
d:
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+40))
	d = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bA = d >> 31
	b6 = base.F64_convert_i32_u(d ^ bA - bA)
	b7 = Fn27915(m, c3, b6)
	a = m.M
	b8 = Fn27915(m, c2, b6)
	a = m.M
	cG = base.B2i32(d < 0)
	if d < 0 {
		goto S
	}
	b9 = b8
T:
	ca = base.F64_mul(b9, at)
	if d < 0 {
		goto U
	}
	cb = b7
V:
	cc = base.F64_mul(cb, au)
	if base.F64_gt(x, y) != 0 {
		goto W
	}
	av = y
X:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bB = B + d*cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bC = C + d*cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bD = D + d*cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bE = E + d*cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bF = F + d*cL
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bG = G + d*cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bH = H + d*cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = I + d*cO
	cP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bJ = J + d*cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = K + d*cQ
	cR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bL = L + d*cR
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bM = N + d*cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bN = O + d*cT
	cU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bO = P + d*cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bP = A + d*cV
	bQ = Q + 1
	if bQ != ax {
		at = ca
		x = av
		A = bP
		au = cc
		B = bB
		C = bC
		D = bD
		E = bE
		F = bF
		G = bG
		H = bH
		I = bI
		J = bJ
		K = bK
		L = bL
		N = bM
		O = bN
		P = bO
		Q = bQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bO
	aw = ca
	cd = av
	bR = bP
	ce = cc
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bR
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*float64)(unsafe.Add(a, uint32(l0))) = ce
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = cd
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if b0 == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(aw, base.F64_convert_i64_u(b0))
e:
	m.G0 = b + 240
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = x
	goto e
f:
	b2 = float64(1)
	aw = b2
	cd = b1
	bR = c
	ce = b2
	goto Y
h:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	goto i
j:
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aA)))
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = cn
	aC = aB
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE != 0 {
		goto aa
	}
	aF = 9357320
ab:
	co = Fn28025(m, aF, cm, cl)
	a = m.M
	if co == 0 {
		p = aD
		goto l
	}
	aG = aC - 1
	if aG != 0 {
		S = S + 4
		aC = aG
		goto Z
	}
	goto k
aa:
	aF = aE
	goto ab
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto a
n:
	r = aH
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto q
r:
	ab = 1
	f = 0
	goto x
t:
	V = b + 200
	aM = b + 176
	W = n - k
	cr = *(*int32)(unsafe.Add(a, uint32(aM)))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if k < X {
		goto ac
	}
	aN = X
ad:
	aO = 0
	if aO <= k {
		goto ae
	}
	Y = aO
af:
	*(*int32)(unsafe.Add(a, uint32(V))) = cr + Y
	aP = X - Y
	if W < aP {
		goto ag
	}
	aQ = aP
ah:
	aR = 0
	if aR <= W {
		goto ai
	}
	aS = aR
aj:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aS
	bV = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	Fn25057(m, b+40, b+16, U, l3)
	a = m.M
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	Z = n + 1
	aT = cs
	goto u
ac:
	aN = k
	goto ad
ae:
	Y = aN
	goto af
ag:
	aQ = W
	goto ah
ai:
	aS = aQ
	goto aj
v:
	aa = -1
	goto w
y:
	af = b + 200
	a2 = b + 176
	ag = s - f
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if f < ah {
		goto ak
	}
	a3 = ah
al:
	a4 = 0
	if a4 <= f {
		goto am
	}
	ai = a4
an:
	*(*int32)(unsafe.Add(a, uint32(af))) = cv + ai
	a5 = ah - ai
	if ag < a5 {
		goto ao
	}
	a6 = a5
ap:
	a7 = 0
	if a7 <= ag {
		goto aq
	}
	a8 = a7
ar:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a8
	bW = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn25057(m, b+40, b+8, ab, l3)
	a = m.M
	goto b
z:
	aW = f
	goto A
B:
	ae = aW
	goto C
D:
	aZ = l
	goto E
F:
	a1 = aZ
	goto G
ak:
	a3 = f
	goto al
am:
	ai = a3
	goto an
ao:
	a6 = ag
	goto ap
aq:
	a8 = a6
	goto ar
H:
	u = a9
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	goto K
as:
	aj = b + 184
	be = b + 168
	bf = 0
	cz = *(*int32)(unsafe.Add(a, uint32(be)))
	ak = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if bf < ak {
		goto at
	}
	al = ak
au:
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz + al
	bg = ak - al
	if i < bg {
		goto av
	}
	bh = bg
aw:
	bi = 0
	if bi <= i {
		goto ax
	}
	bj = bi
ay:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bj
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = bY
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bY
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bl
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(bl)
	bm = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bm
	cY = Fn23590(m, b+200, cA, bk, b+176)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cB != bk {
		goto az
	}
aA:
	am = b + 176
	bn = b + 168
	an = i + 1
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if an < ao {
		goto aB
	}
	bo = ao
aC:
	bp = 0
	if bp <= an {
		goto aD
	}
	ap = bp
aE:
	*(*int32)(unsafe.Add(a, uint32(am))) = cC + ap
	bq = ao - ap
	if z < bq {
		goto aF
	}
	br = bq
aG:
	bs = 0
	if bs <= z {
		goto aH
	}
	bt = bs
aI:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bt
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = bZ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bZ
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bv
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(bv)
	bw = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bw
	cZ = Fn23590(m, b+200, cD, bu, b+196)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cE != bu {
		goto aJ
	}
aK:
	y = base.F64_div(cY, cZ)
	goto c
L:
	i = 0
aL:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i+ba))))
	if cx == 47 {
		goto as
	}
	bb = i + 1
	if v != bb {
		i = bb
		goto aL
	}
	goto M
at:
	al = bf
	goto au
av:
	bh = i
	goto aw
ax:
	bj = bh
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto aA
aB:
	bo = an
	goto aC
aD:
	ap = bo
	goto aE
aF:
	br = z
	goto aG
aH:
	bt = br
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto aK
N:
	bx = 60
	goto O
P:
	by = 1024
	goto Q
R:
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_mul(b5, c0)
	goto d
S:
	b9 = b7
	goto T
U:
	cb = b8
	goto V
W:
	av = x
	goto X
}
func Fn26351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	br = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[151]))))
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
	Fn26250(m, e, l1, l2, ag, g, l, a9, b)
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
func Fn26373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, G, bK, k, bL, c, l, aB, bM, bN, aC, aX, aq, ar, Z, r int32
	var h, s, b, t, i, K, e, L, d, aa, f, N, as, aD, j, aE int32
	var O, ab, q, at, bO, au, bP, aY, aZ, P, av, g, a0, p, n, bQ int32
	var bR, a1, ac, aF, bS, a2, aG, a3, a4, a5, aH, aI, a6, bT, a7, a8 int32
	var ad, aJ, aK, a9, ba, aL, bb, bU, bV, bc, bd, be, bf, bg, bh, bi int32
	var Q, ae, bj, bk, bl, bm, bW, bX, bY, aw, bZ, bn, bo, b0, b1, bp int32
	var bq, af, ax, H, b2, b3, b4, aM, b5, br, bs, ag, I, J, aN, o int32
	var bt, bu, bv, aO, bw, bx, b6, b7, by, aP, aQ, aR, aS, aT, bz, u int32
	var v, w, x, y, bA, bB, bC, bD, R, ay, bE, b8, b9, bF, bG, aU int32
	var az, aA, ah, ai, aj, ak, S, al, am, an, ao, ap, bH, bI, aV, T int32
	var U, V, W, X, Y, bJ, z, A, B, C, D, E, F int32
	aW = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+68)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+67)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+66)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+65)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+64)))
	if aX != 0 {
		goto v
	}
	if aC&255 != 0 {
		goto w
	}
	aq = aB
	ar = 2
g:
	r = ar
	s = bL
	t = bK
	K = aC
	L = aB
	aa = bM
	N = aX
	aD = aq
	aE = bN
	Z = r
	h = s
	b = t
	i = K
	e = L
	d = aa
	f = N
	as = aD
	j = aE
e:
	switch Z {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	ag = 0
	if uint32(k) <= uint32(h) {
		goto A
	}
	I = h
	J = as
	aN = i
B:
	if uint32(G) <= uint32(b) {
		goto C
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch aN & 255 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		aS = J
		aT = aN
	}
G:
	bz = I + 1
	if bz != k {
		I = bz
		J = aS
		aN = aT
		goto B
	}
	u = I + 1
	v = aT
	w = aS
	x = d
	y = ag
b:
	ak = u
	S = v
	al = w
	am = b
	an = x
	ao = y
	ap = j
f:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bH {
		goto H
	}
j:
	if S&255 != 0 {
		aV = S
		goto k
	}
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bI)
	aV = bI
k:
	*(*uint8)(unsafe.Add(a, uint32(l)+68)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(l)+67)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(l)+66)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(l)+65)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(l)+64)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	return
w:
	aq = aB
	ar = 3
	goto g
I:
	aq = aW
	ar = 1
	goto g
J:
	aq = aW
	ar = 0
	goto g
v:
	if aC&255 == 0 {
		goto J
	}
	goto I
a:
	r = 0
	s = z
	t = A
	K = B
	L = C
	aa = D
	N = E
	aE = F
	Z = r
	h = s
	b = t
	i = K
	e = L
	d = aa
	f = N
	j = aE
	goto e
K:
	bJ = 1
	z = I + bJ
	A = b
	B = i
	C = J
	D = bt
	E = bJ
	F = j
	goto a
c:
	r = 1
	s = T
	t = U
	K = V
	L = W
	aa = X
	N = Y
	Z = r
	h = s
	b = t
	i = K
	e = L
	d = aa
	f = N
	goto e
d:
	ak = p
	S = ah
	al = e
	am = b
	an = ai
	ao = f
	ap = aj
	goto f
z:
	if uint32(k) <= uint32(h+1) {
		az = h
		aA = b
		goto h
	}
	if uint32(G) <= uint32(b) {
		az = h
		aA = b
		goto h
	}
	R = h
	ay = b
L:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 236 < uint32((bE+13)&255) {
		az = R
		aA = ay
		goto h
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	b9 = b8 | bE<<8
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(b9)
	bF = 2
	bG = R + bF
	aU = ay + bF
	if uint32(R+3) < uint32(k) {
		goto M
	}
N:
	az = bG
	aA = aU
h:
	r = 3
	s = az
	t = aA
	K = 0
	aD = e
	Z = r
	h = s
	b = t
	i = K
	as = aD
	goto e
l:
	r = 2
	s = bA
	t = bB
	L = bC
	N = bD
	Z = r
	h = s
	b = t
	e = L
	f = N
	goto e
O:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(bs)
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ak = ab + bs
	S = O
	al = e
	am = aZ
	an = d
	ao = f
	ap = j
	goto f
y:
	if uint32(k) <= uint32(h) {
		u = h
		v = i
		w = e
		x = d
		y = f
		goto b
	}
	g = h
P:
	if uint32(G) <= uint32(b) {
		goto Q
	}
	switch i & 255 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	default:
	}
	br = g + 1
	if br != k {
		g = br
		goto P
	}
	u = g + 1
	v = i
	w = e
	x = d
	y = f
	goto b
x:
	O = 0
	if uint32(k) <= uint32(h) {
		T = h
		U = b
		V = O
		W = e
		X = d
		Y = f
		goto c
	}
	if uint32(G) <= uint32(b) {
		T = h
		U = b
		V = O
		W = e
		X = d
		Y = f
		goto c
	}
	ab = h
	q = b
Y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if uint32(at) < 32 {
		T = ab
		U = q
		V = O
		W = e
		X = d
		Y = f
		goto c
	}
	if 0 <= base.I32_extend8_s(at) {
		goto Z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l+base.I32_extend8_s(d)<<2)))
	au = bO + at&127
	if uint32(au) <= 65535 {
		goto aa
	}
	bP = int32(uint32(au)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bP)
	aY = au&1023 | -9216
	aZ = q + 2
	if uint32(G) <= uint32(aZ) {
		goto O
	}
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aY)
	P = q + 4
m:
	av = ab + 1
	if uint32(k) <= uint32(av) {
		T = av
		U = P
		V = O
		W = e
		X = d
		Y = f
		goto c
	}
	if uint32(P) < uint32(G) {
		ab = av
		q = P
		goto Y
	}
	T = av
	U = P
	V = O
	W = e
	X = d
	Y = f
	goto c
Z:
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(at)
	P = q + 2
	goto m
aa:
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(au)
	P = q + 2
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	u = h
	v = i
	w = e
	x = d
	y = f
	goto b
ab:
	ah = 6
	ai = bp
	aj = j
	goto d
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if H == 0 {
		goto ac
	}
	if uint32(H) <= 103 {
		aM = H << 7
		goto o
	}
	if uint32(H) <= 167 {
		aM = H<<7 + 44032
		goto o
	}
	if uint32(H) < 249 {
		goto ad
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[152])))
	aM = b4
o:
	*(*int32)(unsafe.Add(a, uint32(l+base.I32_extend8_s(af)<<2))) = aM
	z = ax
	A = b
	B = i
	C = e
	D = af
	E = f
	F = j
	goto a
ae:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(n)
	bp = n - 24
	if p == k {
		goto ab
	}
	bq = p
	af = bp
	ax = g + 2
	goto n
af:
	ah = 3
	ai = d
	aj = bh
	goto d
p:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	bk = bj & 255
	bl = base.I32_extend8_s(Q)
	if 0 <= bj {
		goto ag
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+bl<<2)))
	aw = bY + bk&127
	if uint32(aw) <= 65535 {
		goto ah
	}
	bZ = int32(uint32(aw)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bZ)
	bn = aw&1023 | -9216
	bo = b + 2
	if uint32(bo) < uint32(G) {
		goto ai
	}
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(b0)
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ak = ae
	S = 3
	al = e
	am = bo
	an = d
	ao = f
	ap = Q
	goto f
aj:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(n)
	bh = n - bg
	if p == k {
		goto af
	}
	bi = p
	Q = bh
	ae = g + 2
	goto p
q:
	ak = bc
	S = bd
	al = be
	am = b
	an = bf
	ao = f
	ap = j
	goto f
r:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bV = bU | aL<<8
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bV)
	z = bb
	A = b + 2
	B = ba
	C = aL
	D = d
	E = f
	F = j
	goto a
s:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(aJ)
	if ad == k {
		bc = ad
		bd = aK
		be = aJ
		bf = d
		goto q
	}
	a9 = ad
	ba = aK
	aL = aJ
	bb = ad + 1
	goto r
ak:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(n)
	if p == k {
		ah = a7
		ai = d
		aj = j
		goto d
	}
	a8 = p
	ad = g + 2
	goto s
al:
	ah = 4
	ai = d
	aj = j
	goto d
t:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*int32)(unsafe.Add(a, uint32(l+base.I32_extend8_s(aI)<<2))) = aH&255<<15 | bT<<7 + 65536
	z = a6
	A = b
	B = a5
	C = aH
	D = aI
	E = f
	F = j
	goto a
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	bS = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(aF)
	a2 = aF & 31
	aG = 5
	a3 = int32(uint32(aF) >> (uint(aG) % 32))
	if ac == k {
		bc = ac
		bd = aG
		be = a2
		bf = a3
		goto q
	}
	a4 = ac
	a5 = aG
	aH = a2
	aI = a3
	a6 = ac + 1
	goto t
am:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(n)
	if p == k {
		goto al
	}
	a1 = p
	ac = g + 2
	goto u
S:
	a8 = g
	ad = g + 1
	goto s
V:
	a1 = g
	ac = g + 1
	goto u
X:
	bq = g
	af = d
	ax = g + 1
	goto n
W:
	a4 = g
	a5 = i
	aH = e
	aI = d
	a6 = g + 1
	goto t
U:
	bi = g
	Q = j
	ae = g + 1
	goto p
T:
	a9 = g
	ba = i
	aL = e
	bb = g + 1
	goto r
R:
	a0 = 1
	p = g + a0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a0<<(uint(n)%32)&9729 != 0 {
		goto an
	}
	if 16 <= uint32(n) {
		goto ao
	}
	if uint32(n) < 9 {
		goto aj
	}
	switch n - 11 {
	case 0:
		goto am
	default:
	case 3:
		goto ak
	case 4:
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(n)
	ah = 0
	ai = d
	aj = j
	goto d
an:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(n)
	z = p
	A = b + 2
	B = i
	C = e
	D = d
	E = f
	F = j
	goto a
ao:
	if 23 < uint32(n) {
		goto ae
	}
	z = p
	A = b
	B = i
	C = e
	D = n - 16
	E = f
	F = j
	goto a
ap:
	bA = p
	bB = b
	bC = e
	bD = f
	goto l
ag:
	bm = 2
	bW = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(bm)%32))+uint32(_consts[153])))
	bX = bW + bk
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bX)
	z = ae
	A = b + bm
	B = i
	C = e
	D = d
	E = f
	F = Q
	goto a
ah:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aw)
	z = ae
	A = b + 2
	B = i
	C = e
	D = d
	E = f
	F = Q
	goto a
ai:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bn)
	z = ae
	A = b + 4
	B = i
	C = e
	D = d
	E = f
	F = Q
	goto a
ac:
	b2 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(b2)
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(b3)
	u = ax
	v = 6
	w = e
	x = af
	y = f
	goto b
ad:
	b5 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(H)
	u = ax
	v = 6
	w = e
	x = af
	y = f
	goto b
A:
	u = h
	v = i
	w = as
	x = d
	y = ag
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	u = h
	v = i
	w = as
	x = d
	y = ag
	goto b
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aQ)
	aS = aP
	aT = aR
	goto G
aq:
	b7 = 240
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(b7)
	by = 1
	aP = J
	aQ = by
	aR = by
	goto i
F:
	b6 = J<<8 | o
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(b6)
	bA = I + 1
	bB = b + 2
	bC = J
	bD = ag
	goto l
E:
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(o)
	bx = 2
	aP = o
	aQ = bx
	aR = bx
	goto i
D:
	bt = o + 32
	if 19 <= uint32(bt&255) {
		goto ar
	}
	if uint32(o) < 232 {
		goto K
	}
	if uint32(o) <= 239 {
		goto as
	}
	if o == 240 {
		goto aq
	}
	if o != 241 {
		goto at
	}
	bu = d
	bv = 4
au:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(o)
	T = I + aO
	U = b
	V = bv
	W = J
	X = bu
	Y = aO
	goto c
ar:
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(o)
	aP = o
	aQ = 1
	aR = 2
	goto i
at:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(o)
	u = I + bw
	v = 0
	w = J
	x = d
	y = ag
	goto b
as:
	bu = o + 24
	bv = 6
	goto au
M:
	if uint32(aU) < uint32(G) {
		R = bG
		ay = aU
		goto L
	}
	goto N
H:
	if bH != 15 {
		aV = 0
		goto k
	}
	goto j
	goto j
}
func Fn27387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cZ, b, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, v, w, x, y, H, I, J, dg, K, L, c, dh, N, O int32
	var di, P, Q, dj, R, S, T, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, z, A, U, V, W, dA, X, Y, d int32
	var dB, Z, aa, dC, ab, ac, dD, ad, ae, af, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, t, u, ag, ah, ai, dU int32
	var aj, ak, e, dV, al, am, dW, an, ao, dX, ap, aq, ar, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, B, C, as int32
	var at, au, ee, av, aw, f, ef, ax, ay, eg, az, aA, eh, aB, aC, aD int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var D, E, aE, aF, aG, ey, aH, aI, g, ez, aJ, aK, eA, aL, aM, eB int32
	var aN, aO, aP, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, F, G, aQ, aR, aS, eS, aT, aU, h, eT, aV, aW, eU int32
	var aX, aY, eV, aZ, a0, a1, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, a2, a3, a4, fc, a5, a6, i, fd, a7, a8 int32
	var fe, a9, ba, ff, bb, bc, bd, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, be, bf, bg, fw, bh, bi, j, fx, bj int32
	var bk, fy, bl, bm, fz, bn, bo, bp, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bq, fV, fW int32
	var br, fX, bs, bt, bu, fY, bv, bw, k, fZ, bx, by, f0, bz, bA, f1 int32
	var bB, bC, bD, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, bE, bF, bG, gi, bH, bI, l, gj, bJ, bK, gk, bL, bM int32
	var gl, bN, bO, bP, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, bQ, bR, bS, gD, bT, bU, n, gE, bV, bW, gF, bX int32
	var bY, gG, bZ, b0, b1, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, b2, b3, b4, gX, b5, b6, o, gY, b7, b8, gZ int32
	var b9, ca, g0, cb, cc, cd, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, ce, cf, cg, hh, ch, ci, p, hi, cj, ck int32
	var hj, cl, cm, hk, cn, co, cp, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, cq, cr, cs, hB, ct, cu, q, hC, cv int32
	var cw, hD, cx, cy, hE, cz, cA, cB, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, cC, cD, cE, hV, cF, cG, r, hW int32
	var cH, cI, hX, cJ, cK, hY, cL, cM, cN, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, id, ie, cO, cP, ig, cQ, cR, s, ih int32
	var cS, cT, ii, cU, cV, ij, cW, cX, cY, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int32
	var iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int64
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt int64
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, kh, ki, kj int64
	cZ = m.G0
	b = cZ - 544
	m.G0 = b
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	da = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	db = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	de = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = l1 + 120
	iI = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iI
	w = l1 + 112
	iJ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iJ
	x = l1 + 96
	iK = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iK
	y = l1 + 104
	iL = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iN
	H = b + 512
	I = b + 496
	J = b + 480
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(I)+12))
	L = 22
	c = 1020
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(L)%32))&c)+uint32(_consts[154])))
	N = *(*int32)(unsafe.Add(a, uint32(I)+8))
	O = 14
	di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(O)%32))&c)+uint32(_consts[155])))
	P = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Q = 6
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&c)+uint32(_consts[156])))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	S = 255
	T = 2
	dk = *(*int32)(unsafe.Add(a, uint32(R&S<<(uint(T)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(H))) = dg ^ (dh ^ (di ^ (dj ^ dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(L)%32))&c)+uint32(_consts[154])))
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(O)%32))&c)+uint32(_consts[155])))
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(Q)%32))&c)+uint32(_consts[156])))
	dp = *(*int32)(unsafe.Add(a, uint32(P&S<<(uint(T)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dl ^ (dm ^ (dn ^ (do ^ dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(L)%32))&c)+uint32(_consts[154])))
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(O)%32))&c)+uint32(_consts[155])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(Q)%32))&c)+uint32(_consts[156])))
	du = *(*int32)(unsafe.Add(a, uint32(N&S<<(uint(T)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dq ^ (dr ^ (ds ^ (dt ^ du)))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(L)%32))&c)+uint32(_consts[154])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(O)%32))&c)+uint32(_consts[155])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&c)+uint32(_consts[156])))
	dz = *(*int32)(unsafe.Add(a, uint32(K&S<<(uint(T)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dv ^ (dw ^ (dx ^ (dy ^ dz)))
	iO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(v))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(w))) = iP
	z = l1 + 80
	iQ = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iQ
	A = l1 + 88
	iR = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iT
	U = b + 512
	V = b + 464
	W = b + 448
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Y = 22
	d = 1020
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(Y)%32))&d)+uint32(_consts[154])))
	Z = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aa = 14
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(aa)%32))&d)+uint32(_consts[155])))
	ab = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ac = 6
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&d)+uint32(_consts[156])))
	ad = *(*int32)(unsafe.Add(a, uint32(V)))
	ae = 255
	af = 2
	dE = *(*int32)(unsafe.Add(a, uint32(ad&ae<<(uint(af)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(U))) = dA ^ (dB ^ (dC ^ (dD ^ dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Y)%32))&d)+uint32(_consts[154])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(aa)%32))&d)+uint32(_consts[155])))
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(ac)%32))&d)+uint32(_consts[156])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab&ae<<(uint(af)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dF ^ (dG ^ (dH ^ (dI ^ dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(Y)%32))&d)+uint32(_consts[154])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(aa)%32))&d)+uint32(_consts[155])))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(ac)%32))&d)+uint32(_consts[156])))
	dO = *(*int32)(unsafe.Add(a, uint32(Z&ae<<(uint(af)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = dK ^ (dL ^ (dM ^ (dN ^ dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(Y)%32))&d)+uint32(_consts[154])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(aa)%32))&d)+uint32(_consts[155])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&d)+uint32(_consts[156])))
	dT = *(*int32)(unsafe.Add(a, uint32(X&ae<<(uint(af)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dP ^ (dQ ^ (dR ^ (dS ^ dT)))
	iU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(y))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(x))) = iV
	t = l1 - -64
	iW = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iW
	u = l1 + 72
	iX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iZ
	ag = b + 512
	ah = b + 432
	ai = b + 416
	dU = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ak = 22
	e = 1020
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ak)%32))&e)+uint32(_consts[154])))
	al = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	am = 14
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(am)%32))&e)+uint32(_consts[155])))
	an = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ao = 6
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&e)+uint32(_consts[156])))
	ap = *(*int32)(unsafe.Add(a, uint32(ah)))
	aq = 255
	ar = 2
	dY = *(*int32)(unsafe.Add(a, uint32(ap&aq<<(uint(ar)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dU ^ (dV ^ (dW ^ (dX ^ dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ak)%32))&e)+uint32(_consts[154])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(am)%32))&e)+uint32(_consts[155])))
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ao)%32))&e)+uint32(_consts[156])))
	d3 = *(*int32)(unsafe.Add(a, uint32(an&aq<<(uint(ar)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = dZ ^ (d0 ^ (d1 ^ (d2 ^ d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ak)%32))&e)+uint32(_consts[154])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(am)%32))&e)+uint32(_consts[155])))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ao)%32))&e)+uint32(_consts[156])))
	d8 = *(*int32)(unsafe.Add(a, uint32(al&aq<<(uint(ar)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d4 ^ (d5 ^ (d6 ^ (d7 ^ d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ak)%32))&e)+uint32(_consts[154])))
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(am)%32))&e)+uint32(_consts[155])))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&e)+uint32(_consts[156])))
	ed = *(*int32)(unsafe.Add(a, uint32(aj&aq<<(uint(ar)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = d9 ^ (ea ^ (eb ^ (ec ^ ed)))
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(A))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(z))) = i1
	B = l1 + 48
	i2 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i2
	C = l1 + 56
	i3 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i5
	as = b + 512
	at = b + 400
	au = b + 384
	ee = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(at)+12))
	aw = 22
	f = 1020
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aw)%32))&f)+uint32(_consts[154])))
	ax = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ay = 14
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(ay)%32))&f)+uint32(_consts[155])))
	az = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aA = 6
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&f)+uint32(_consts[156])))
	aB = *(*int32)(unsafe.Add(a, uint32(at)))
	aC = 255
	aD = 2
	ei = *(*int32)(unsafe.Add(a, uint32(aB&aC<<(uint(aD)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(as))) = ee ^ (ef ^ (eg ^ (eh ^ ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aw)%32))&f)+uint32(_consts[154])))
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(ay)%32))&f)+uint32(_consts[155])))
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(aA)%32))&f)+uint32(_consts[156])))
	en = *(*int32)(unsafe.Add(a, uint32(az&aC<<(uint(aD)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ej ^ (ek ^ (el ^ (em ^ en)))
	eo = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aw)%32))&f)+uint32(_consts[154])))
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(ay)%32))&f)+uint32(_consts[155])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aA)%32))&f)+uint32(_consts[156])))
	es = *(*int32)(unsafe.Add(a, uint32(ax&aC<<(uint(aD)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = eo ^ (ep ^ (eq ^ (er ^ es)))
	et = *(*int32)(unsafe.Add(a, uint32(au)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(aw)%32))&f)+uint32(_consts[154])))
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(ay)%32))&f)+uint32(_consts[155])))
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&f)+uint32(_consts[156])))
	ex = *(*int32)(unsafe.Add(a, uint32(av&aC<<(uint(aD)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = et ^ (eu ^ (ev ^ (ew ^ ex)))
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(u))) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(t))) = i7
	D = l1 + 32
	i8 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i8
	E = l1 + 40
	i9 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jb
	aE = b + 512
	aF = b + 368
	aG = b + 352
	ey = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aI = 22
	g = 1020
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aI)%32))&g)+uint32(_consts[154])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aK = 14
	eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(aK)%32))&g)+uint32(_consts[155])))
	aL = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aM = 6
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&g)+uint32(_consts[156])))
	aN = *(*int32)(unsafe.Add(a, uint32(aF)))
	aO = 255
	aP = 2
	eC = *(*int32)(unsafe.Add(a, uint32(aN&aO<<(uint(aP)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ey ^ (ez ^ (eA ^ (eB ^ eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aI)%32))&g)+uint32(_consts[154])))
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aK)%32))&g)+uint32(_consts[155])))
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(aM)%32))&g)+uint32(_consts[156])))
	eH = *(*int32)(unsafe.Add(a, uint32(aL&aO<<(uint(aP)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = eD ^ (eE ^ (eF ^ (eG ^ eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aI)%32))&g)+uint32(_consts[154])))
	eK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aK)%32))&g)+uint32(_consts[155])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aM)%32))&g)+uint32(_consts[156])))
	eM = *(*int32)(unsafe.Add(a, uint32(aJ&aO<<(uint(aP)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = eI ^ (eJ ^ (eK ^ (eL ^ eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(aI)%32))&g)+uint32(_consts[154])))
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aK)%32))&g)+uint32(_consts[155])))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&g)+uint32(_consts[156])))
	eR = *(*int32)(unsafe.Add(a, uint32(aH&aO<<(uint(aP)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = eN ^ (eO ^ (eP ^ (eQ ^ eR)))
	jc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(C))) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(B))) = jd
	F = l1 + 16
	je = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = je
	G = l1 + 24
	jf = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jh
	aQ = b + 512
	aR = b + 336
	aS = b + 320
	eS = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aU = 22
	h = 1020
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aU)%32))&h)+uint32(_consts[154])))
	aV = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aW = 14
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aW)%32))&h)+uint32(_consts[155])))
	aX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aY = 6
	eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&h)+uint32(_consts[156])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	a0 = 255
	a1 = 2
	eW = *(*int32)(unsafe.Add(a, uint32(aZ&a0<<(uint(a1)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS ^ (eT ^ (eU ^ (eV ^ eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aU)%32))&h)+uint32(_consts[154])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aW)%32))&h)+uint32(_consts[155])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aY)%32))&h)+uint32(_consts[156])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aX&a0<<(uint(a1)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = eX ^ (eY ^ (eZ ^ (e0 ^ e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aU)%32))&h)+uint32(_consts[154])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aW)%32))&h)+uint32(_consts[155])))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aY)%32))&h)+uint32(_consts[156])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aV&a0<<(uint(a1)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = e2 ^ (e3 ^ (e4 ^ (e5 ^ e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aU)%32))&h)+uint32(_consts[154])))
	e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aW)%32))&h)+uint32(_consts[155])))
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&h)+uint32(_consts[156])))
	fb = *(*int32)(unsafe.Add(a, uint32(aT&a0<<(uint(a1)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = e7 ^ (e8 ^ (e9 ^ (fa ^ fb)))
	ji = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(E))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(D))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jn
	a2 = b + 512
	a3 = b + 304
	a4 = b + 288
	fc = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a6 = 22
	i = 1020
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a6)%32))&i)+uint32(_consts[154])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a8 = 14
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a8)%32))&i)+uint32(_consts[155])))
	a9 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ba = 6
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(ba)%32))&i)+uint32(_consts[156])))
	bb = *(*int32)(unsafe.Add(a, uint32(a3)))
	bc = 255
	bd = 2
	fg = *(*int32)(unsafe.Add(a, uint32(bb&bc<<(uint(bd)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = fc ^ (fd ^ (fe ^ (ff ^ fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(a6)%32))&i)+uint32(_consts[154])))
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a8)%32))&i)+uint32(_consts[155])))
	fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(ba)%32))&i)+uint32(_consts[156])))
	fl = *(*int32)(unsafe.Add(a, uint32(a9&bc<<(uint(bd)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = fh ^ (fi ^ (fj ^ (fk ^ fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(a6)%32))&i)+uint32(_consts[154])))
	fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(a8)%32))&i)+uint32(_consts[155])))
	fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(ba)%32))&i)+uint32(_consts[156])))
	fq = *(*int32)(unsafe.Add(a, uint32(a7&bc<<(uint(bd)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = fm ^ (fn ^ (fo ^ (fp ^ fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a6)%32))&i)+uint32(_consts[154])))
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(a8)%32))&i)+uint32(_consts[155])))
	fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(ba)%32))&i)+uint32(_consts[156])))
	fv = *(*int32)(unsafe.Add(a, uint32(a5&bc<<(uint(bd)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = fr ^ (fs ^ (ft ^ (fu ^ fv)))
	jo = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(G))) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(F))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jt
	be = b + 512
	bf = b + 272
	bg = b + 256
	fw = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bi = 22
	j = 1020
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bi)%32))&j)+uint32(_consts[154])))
	bj = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bk = 14
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(bk)%32))&j)+uint32(_consts[155])))
	bl = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bm = 6
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bm)%32))&j)+uint32(_consts[156])))
	bn = *(*int32)(unsafe.Add(a, uint32(bf)))
	bo = 255
	bp = 2
	fA = *(*int32)(unsafe.Add(a, uint32(bn&bo<<(uint(bp)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(be))) = fw ^ (fx ^ (fy ^ (fz ^ fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bi)%32))&j)+uint32(_consts[154])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bk)%32))&j)+uint32(_consts[155])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(bm)%32))&j)+uint32(_consts[156])))
	fF = *(*int32)(unsafe.Add(a, uint32(bl&bo<<(uint(bp)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = fB ^ (fC ^ (fD ^ (fE ^ fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bi)%32))&j)+uint32(_consts[154])))
	fI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bk)%32))&j)+uint32(_consts[155])))
	fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bm)%32))&j)+uint32(_consts[156])))
	fK = *(*int32)(unsafe.Add(a, uint32(bj&bo<<(uint(bp)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = fG ^ (fH ^ (fI ^ (fJ ^ fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(bi)%32))&j)+uint32(_consts[154])))
	fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bk)%32))&j)+uint32(_consts[155])))
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bm)%32))&j)+uint32(_consts[156])))
	fP = *(*int32)(unsafe.Add(a, uint32(bh&bo<<(uint(bp)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = fL ^ (fM ^ (fN ^ (fO ^ fP)))
	ju = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l1))) = jv
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = de ^ fQ
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dd ^ fR
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dc ^ fS
	fT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = df ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = db ^ fU
	bq = l1 + 68
	fV = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = da ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c9 ^ fW
	br = l1 + 76
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c8 ^ fX
	jw = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jB
	bs = b + 512
	bt = b + 240
	bu = b + 224
	fY = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bw = 22
	k = 1020
	fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(bw)%32))&k)+uint32(_consts[154])))
	bx = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	by = 14
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(by)%32))&k)+uint32(_consts[155])))
	bz = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bA = 6
	f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bA)%32))&k)+uint32(_consts[156])))
	bB = *(*int32)(unsafe.Add(a, uint32(bt)))
	bC = 255
	bD = 2
	f2 = *(*int32)(unsafe.Add(a, uint32(bB&bC<<(uint(bD)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bs))) = fY ^ (fZ ^ (f0 ^ (f1 ^ f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bw)%32))&k)+uint32(_consts[154])))
	f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(by)%32))&k)+uint32(_consts[155])))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bA)%32))&k)+uint32(_consts[156])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bz&bC<<(uint(bD)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = f3 ^ (f4 ^ (f5 ^ (f6 ^ f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bw)%32))&k)+uint32(_consts[154])))
	ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(by)%32))&k)+uint32(_consts[155])))
	gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(bA)%32))&k)+uint32(_consts[156])))
	gc = *(*int32)(unsafe.Add(a, uint32(bx&bC<<(uint(bD)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = f8 ^ (f9 ^ (ga ^ (gb ^ gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bw)%32))&k)+uint32(_consts[154])))
	gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(by)%32))&k)+uint32(_consts[155])))
	gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bA)%32))&k)+uint32(_consts[156])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv&bC<<(uint(bD)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = gd ^ (ge ^ (gf ^ (gg ^ gh)))
	jC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(v))) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(w))) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jH
	bE = b + 512
	bF = b + 208
	bG = b + 192
	gi = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bI = 22
	l = 1020
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(bI)%32))&l)+uint32(_consts[154])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	bK = 14
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bK)%32))&l)+uint32(_consts[155])))
	bL = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bM = 6
	gl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bM)%32))&l)+uint32(_consts[156])))
	bN = *(*int32)(unsafe.Add(a, uint32(bF)))
	bO = 255
	bP = 2
	gm = *(*int32)(unsafe.Add(a, uint32(bN&bO<<(uint(bP)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bE))) = gi ^ (gj ^ (gk ^ (gl ^ gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bI)%32))&l)+uint32(_consts[154])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(bK)%32))&l)+uint32(_consts[155])))
	gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bM)%32))&l)+uint32(_consts[156])))
	gs = *(*int32)(unsafe.Add(a, uint32(bL&bO<<(uint(bP)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = gn ^ (gp ^ (gq ^ (gr ^ gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bI)%32))&l)+uint32(_consts[154])))
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bK)%32))&l)+uint32(_consts[155])))
	gw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(bM)%32))&l)+uint32(_consts[156])))
	gx = *(*int32)(unsafe.Add(a, uint32(bJ&bO<<(uint(bP)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = gt ^ (gu ^ (gv ^ (gw ^ gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bI)%32))&l)+uint32(_consts[154])))
	gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bK)%32))&l)+uint32(_consts[155])))
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bM)%32))&l)+uint32(_consts[156])))
	gC = *(*int32)(unsafe.Add(a, uint32(bH&bO<<(uint(bP)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = gy ^ (gz ^ (gA ^ (gB ^ gC)))
	jI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(y))) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(x))) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jN
	bQ = b + 512
	bR = b + 176
	bS = b + 160
	gD = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bU = 22
	n = 1020
	gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(bU)%32))&n)+uint32(_consts[154])))
	bV = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bW = 14
	gF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(bW)%32))&n)+uint32(_consts[155])))
	bX = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bY = 6
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(bY)%32))&n)+uint32(_consts[156])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	b0 = 255
	b1 = 2
	gH = *(*int32)(unsafe.Add(a, uint32(bZ&b0<<(uint(b1)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gD ^ (gE ^ (gF ^ (gG ^ gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(bU)%32))&n)+uint32(_consts[154])))
	gK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(bW)%32))&n)+uint32(_consts[155])))
	gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(bY)%32))&n)+uint32(_consts[156])))
	gM = *(*int32)(unsafe.Add(a, uint32(bX&b0<<(uint(b1)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(bU)%32))&n)+uint32(_consts[154])))
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(bW)%32))&n)+uint32(_consts[155])))
	gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(bY)%32))&n)+uint32(_consts[156])))
	gR = *(*int32)(unsafe.Add(a, uint32(bV&b0<<(uint(b1)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = gN ^ (gO ^ (gP ^ (gQ ^ gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(bU)%32))&n)+uint32(_consts[154])))
	gU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(bW)%32))&n)+uint32(_consts[155])))
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(bY)%32))&n)+uint32(_consts[156])))
	gW = *(*int32)(unsafe.Add(a, uint32(bT&b0<<(uint(b1)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = gS ^ (gT ^ (gU ^ (gV ^ gW)))
	jO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(A))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(z))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jT
	b2 = b + 512
	b3 = b + 144
	b4 = b + 128
	gX = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b6 = 22
	o = 1020
	gY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(b6)%32))&o)+uint32(_consts[154])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	b8 = 14
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(b8)%32))&o)+uint32(_consts[155])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ca = 6
	g0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ca)%32))&o)+uint32(_consts[156])))
	cb = *(*int32)(unsafe.Add(a, uint32(b3)))
	cc = 255
	cd = 2
	g1 = *(*int32)(unsafe.Add(a, uint32(cb&cc<<(uint(cd)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b2))) = gX ^ (gY ^ (gZ ^ (g0 ^ g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(b6)%32))&o)+uint32(_consts[154])))
	g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(b8)%32))&o)+uint32(_consts[155])))
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ca)%32))&o)+uint32(_consts[156])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b9&cc<<(uint(cd)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(b6)%32))&o)+uint32(_consts[154])))
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(b8)%32))&o)+uint32(_consts[155])))
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ca)%32))&o)+uint32(_consts[156])))
	hb = *(*int32)(unsafe.Add(a, uint32(b7&cc<<(uint(cd)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = g7 ^ (g8 ^ (g9 ^ (ha ^ hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(b6)%32))&o)+uint32(_consts[154])))
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(b8)%32))&o)+uint32(_consts[155])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(ca)%32))&o)+uint32(_consts[156])))
	hg = *(*int32)(unsafe.Add(a, uint32(b5&cc<<(uint(cd)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = hc ^ (hd ^ (he ^ (hf ^ hg)))
	jU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(u))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(t))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jZ
	ce = b + 512
	cf = b + 112
	cg = b + 96
	hh = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	ci = 22
	p = 1020
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(ci)%32))&p)+uint32(_consts[154])))
	cj = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	ck = 14
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(ck)%32))&p)+uint32(_consts[155])))
	cl = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cm = 6
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cl)>>(uint(cm)%32))&p)+uint32(_consts[156])))
	cn = *(*int32)(unsafe.Add(a, uint32(cf)))
	co = 255
	cp = 2
	hl = *(*int32)(unsafe.Add(a, uint32(cn&co<<(uint(cp)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(ce))) = hh ^ (hi ^ (hj ^ (hk ^ hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cn)>>(uint(ci)%32))&p)+uint32(_consts[154])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(ck)%32))&p)+uint32(_consts[155])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(cm)%32))&p)+uint32(_consts[156])))
	hq = *(*int32)(unsafe.Add(a, uint32(cl&co<<(uint(cp)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = hm ^ (hn ^ (ho ^ (hp ^ hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cl)>>(uint(ci)%32))&p)+uint32(_consts[154])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cn)>>(uint(ck)%32))&p)+uint32(_consts[155])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(cm)%32))&p)+uint32(_consts[156])))
	hv = *(*int32)(unsafe.Add(a, uint32(cj&co<<(uint(cp)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = hr ^ (hs ^ (ht ^ (hu ^ hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(ci)%32))&p)+uint32(_consts[154])))
	hy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cl)>>(uint(ck)%32))&p)+uint32(_consts[155])))
	hz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cn)>>(uint(cm)%32))&p)+uint32(_consts[156])))
	hA = *(*int32)(unsafe.Add(a, uint32(ch&co<<(uint(cp)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = hw ^ (hx ^ (hy ^ (hz ^ hA)))
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(C))) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(B))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j5
	cq = b + 512
	cr = b + 80
	cs = b - -64
	hB = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cu = 22
	q = 1020
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ct)>>(uint(cu)%32))&q)+uint32(_consts[154])))
	cv = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cw = 14
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cv)>>(uint(cw)%32))&q)+uint32(_consts[155])))
	cx = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cy = 6
	hE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cx)>>(uint(cy)%32))&q)+uint32(_consts[156])))
	cz = *(*int32)(unsafe.Add(a, uint32(cr)))
	cA = 255
	cB = 2
	hF = *(*int32)(unsafe.Add(a, uint32(cz&cA<<(uint(cB)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cq))) = hB ^ (hC ^ (hD ^ (hE ^ hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cz)>>(uint(cu)%32))&q)+uint32(_consts[154])))
	hI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ct)>>(uint(cw)%32))&q)+uint32(_consts[155])))
	hJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cv)>>(uint(cy)%32))&q)+uint32(_consts[156])))
	hK = *(*int32)(unsafe.Add(a, uint32(cx&cA<<(uint(cB)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = hG ^ (hH ^ (hI ^ (hJ ^ hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cx)>>(uint(cu)%32))&q)+uint32(_consts[154])))
	hN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cz)>>(uint(cw)%32))&q)+uint32(_consts[155])))
	hO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ct)>>(uint(cy)%32))&q)+uint32(_consts[156])))
	hP = *(*int32)(unsafe.Add(a, uint32(cv&cA<<(uint(cB)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = hL ^ (hM ^ (hN ^ (hO ^ hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cv)>>(uint(cu)%32))&q)+uint32(_consts[154])))
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cx)>>(uint(cw)%32))&q)+uint32(_consts[155])))
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cz)>>(uint(cy)%32))&q)+uint32(_consts[156])))
	hU = *(*int32)(unsafe.Add(a, uint32(ct&cA<<(uint(cB)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = hQ ^ (hR ^ (hS ^ (hT ^ hU)))
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(E))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(D))) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kb
	cC = b + 512
	cD = b + 48
	cE = b + 32
	hV = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cG = 22
	r = 1020
	hW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cF)>>(uint(cG)%32))&r)+uint32(_consts[154])))
	cH = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	cI = 14
	hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cH)>>(uint(cI)%32))&r)+uint32(_consts[155])))
	cJ = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cK = 6
	hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cJ)>>(uint(cK)%32))&r)+uint32(_consts[156])))
	cL = *(*int32)(unsafe.Add(a, uint32(cD)))
	cM = 255
	cN = 2
	hZ = *(*int32)(unsafe.Add(a, uint32(cL&cM<<(uint(cN)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cC))) = hV ^ (hW ^ (hX ^ (hY ^ hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cL)>>(uint(cG)%32))&r)+uint32(_consts[154])))
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cF)>>(uint(cI)%32))&r)+uint32(_consts[155])))
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cH)>>(uint(cK)%32))&r)+uint32(_consts[156])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cJ&cM<<(uint(cN)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = h0 ^ (h1 ^ (h2 ^ (h3 ^ h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cJ)>>(uint(cG)%32))&r)+uint32(_consts[154])))
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cL)>>(uint(cI)%32))&r)+uint32(_consts[155])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cF)>>(uint(cK)%32))&r)+uint32(_consts[156])))
	h9 = *(*int32)(unsafe.Add(a, uint32(cH&cM<<(uint(cN)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = h5 ^ (h6 ^ (h7 ^ (h8 ^ h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cH)>>(uint(cG)%32))&r)+uint32(_consts[154])))
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cJ)>>(uint(cI)%32))&r)+uint32(_consts[155])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cL)>>(uint(cK)%32))&r)+uint32(_consts[156])))
	ie = *(*int32)(unsafe.Add(a, uint32(cF&cM<<(uint(cN)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = ia ^ (ib ^ (ic ^ (id ^ ie)))
	kc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(G))) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(F))) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kh
	cO = b + 512
	cP = b + 16
	ig = *(*int32)(unsafe.Add(a, uint32(b)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cR = 22
	s = 1020
	ih = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cR)%32))&s)+uint32(_consts[154])))
	cS = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cT = 14
	ii = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cT)%32))&s)+uint32(_consts[155])))
	cU = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cV = 6
	ij = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cV)%32))&s)+uint32(_consts[156])))
	cW = *(*int32)(unsafe.Add(a, uint32(cP)))
	cX = 255
	cY = 2
	ik = *(*int32)(unsafe.Add(a, uint32(cW&cX<<(uint(cY)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ig ^ (ih ^ (ii ^ (ij ^ ik)))
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	im = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cR)%32))&s)+uint32(_consts[154])))
	in = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cT)%32))&s)+uint32(_consts[155])))
	io = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cV)%32))&s)+uint32(_consts[156])))
	ip = *(*int32)(unsafe.Add(a, uint32(cU&cX<<(uint(cY)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = il ^ (im ^ (in ^ (io ^ ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cR)%32))&s)+uint32(_consts[154])))
	is = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cT)%32))&s)+uint32(_consts[155])))
	it = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cV)%32))&s)+uint32(_consts[156])))
	iu = *(*int32)(unsafe.Add(a, uint32(cS&cX<<(uint(cY)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = iq ^ (ir ^ (is ^ (it ^ iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cR)%32))&s)+uint32(_consts[154])))
	ix = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cT)%32))&s)+uint32(_consts[155])))
	iy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cV)%32))&s)+uint32(_consts[156])))
	iz = *(*int32)(unsafe.Add(a, uint32(cQ&cX<<(uint(cY)%32))+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = iv ^ (iw ^ (ix ^ (iy ^ iz)))
	ki = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l1))) = kj
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c7 ^ iA
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c6 ^ iB
	iC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c5 ^ iC
	iD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c4 ^ iD
	iE = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c3 ^ iE
	iF = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2 ^ iF
	iG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c1 ^ iG
	iH = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c0 ^ iH
	m.G0 = b + 544
	return
}
