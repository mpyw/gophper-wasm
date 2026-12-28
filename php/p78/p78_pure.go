//go:build !arm64 && !amd64

package p78

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p77"
	"math"
	"unsafe"
)

func Fn2119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cp, b, cq, a2, af, w, E, j, h, n, a3, a4, cr, a5, cs, o int32
	var a6, ct, a7, cu, a8, cv, a9, cw, ba, ag, ah, ai, aj, x, v, k int32
	var i, p, bb, bc, cx, bd, cy, q, be, cz, bf, cA, bg, cB, bh, cC int32
	var bi, ak, al, am, f, c, d, g, an, bj, F, y, ao, bk, ap, aq int32
	var cD, bl, ar, as, bm, at, au, cE, bn, av, P, aw, bo, bp, bq, ax int32
	var br, ay, bs, G, z, az, bt, aA, aB, cF, bu, aC, aD, bv, aE, aF int32
	var cG, bw, aG, Q, aH, bx, by, bz, aI, bA, R, bB, bC, A, S, bD int32
	var B, aJ, bE, bF, T, H, U, cH, I, aK, cI, bG, bH, bI, r, cJ int32
	var V, aL, C, aM, bJ, aN, bK, J, bL, bM, bN, bO, W, bP, aO, cK int32
	var bQ, bR, bS, aP, bT, cL, K, aQ, cM, bU, bV, bW, s, cN, X, aR int32
	var D, aS, bX, aT, bY, L, bZ, b0, b1, b2, Y, b3, aU, cO, b4, b5 int32
	var b6, aV, b7, b8, Z, b9, aW, cP, ca, cb, cc, aX, cd, ce, aa, cf int32
	var aY, cQ, cg, ch, ci, aZ, cj int32
	var ck, cl, cm, cn, l, N, cR, cS, cT, O, cU, a0, e, cV, ab, ac float64
	var cW, cX, cY, cZ, t, c0, ad, ae, c1, c2, c3, c4, u float64
	var co, a1 int64
	_, _ = cJ, cN
	cp = m.G0
	b = cp - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	if l5 == -7 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	af = b + 12
	w = b + 8
	E = b + 4
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	if n < j {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	if h < n {
		goto q
	}
	if h < o {
		goto r
	}
	if j <= o {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	ba = a9 - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(a9-cw), base.F64_convert_i32_s(o-n)), base.F64_convert_i32_s(o-j)))
s:
	ag = j
	ah = ba
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(E))) = ag
g:
	ai = 1
k:
	if ai == 0 {
		goto a
	}
	aj = b + 8
	x = b + 12
	v = b + 4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	if p < k {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if i < p {
		goto u
	}
	if i < q {
		goto v
	}
	if k <= q {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = bh - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bh-cC), base.F64_convert_i32_s(q-p)), base.F64_convert_i32_s(q-k)))
w:
	ak = k
	al = bi
l:
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
h:
	am = 1
m:
	if am == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == g {
		goto x
	}
	if c == f {
		goto y
	}
	R = c - f
	bB = 31
	bC = R >> (uint(bB) % 32)
	A = R ^ bC - bC
	l = base.F64_convert_i32_u(A)
	S = d - g
	bD = S >> (uint(bB) % 32)
	B = S ^ bD - bD
	N = base.F64_convert_i32_u(B)
	if base.F64_eq(N, N)&base.F64_eq(l, l) == 0 {
		goto z
	}
	co = base.I64_reinterpret_f64(N)
	aJ = base.I32_wrap_i64(int64(uint64(co) >> 32))
	bE = base.I32_wrap_i64(co)
	if aJ-1072693248|bE == 0 {
		goto A
	}
	bF = int32(uint32(aJ)>>30) & 2
	a1 = base.I64_reinterpret_f64(l)
	T = bF | base.I32_wrap_i64(int64(uint64(a1)>>63))
	H = base.I32_wrap_i64(int64(uint64(a1)>>32)) & 2147483647
	if H|base.I32_wrap_i64(a1) == 0 {
		goto B
	}
	U = aJ & 2147483647
	if U|bE == 0 {
		goto C
	}
	if U != 2146435072 {
		goto D
	}
	if H != 2146435072 {
		goto E
	}
	cS = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[6])))
	e = cS
b:
	if uint32(A) <= uint32(B) {
		goto F
	}
	cL = m.G0
	K = cL - 16
	m.G0 = K
	aQ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aQ) <= 1072243195 {
		goto G
	}
	if 2146435072 <= uint32(aQ) {
		goto H
	}
	cM = Fn27828(m, e, K)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(K)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(K)))
	switch cM&3 - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	c1 = Fn27829(m, ae, ad, 1)
	a = m.M
	u = c1
c:
	m.G0 = K + 16
	if base.F64_ne(u, float64(0)) != 0 {
		goto L
	}
	s = 1
M:
	cN = base.B2i32(c < f)
	if c < f {
		goto N
	}
	X = g
O:
	aR = base.I32_div_s(s, int32(2))
	if f < c {
		goto P
	}
	D = c
Q:
	aS = B << 1
	if 0 < s {
		goto R
	}
S:
	if c < f {
		goto T
	}
	L = c
U:
	bZ = (B - A) << 1
	b0 = aS - A
	if c < f {
		goto V
	}
	b1 = S
W:
	if b1 <= 0 {
		goto X
	}
	if L <= D {
		goto a
	}
	b2 = D
	Y = b0
	b3 = X
Y:
	aU = b2 + 1
	cO = base.B2i32(0 <= Y)
	if 0 <= Y {
		goto Z
	}
	b4 = aS
aa:
	b5 = cO + b3
	if 0 < s {
		goto ab
	}
ac:
	if aU != L {
		b2 = aU
		Y = Y + b4
		b3 = b5
		goto Y
	}
a:
	m.G0 = b + 16
	return
o:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	Fn2120(m, l0, l1, l2, l3, l4, cq)
	a = m.M
	goto a
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 < j {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = base.F64_div(base.F64_convert_i32_s(cr-a4), base.F64_convert_i32_s(a3-n))
	*(*int32)(unsafe.Add(a, uint32(w))) = a4 - base.I32_trunc_sat_f64_s(base.F64_mul(ck, base.F64_convert_i32_s(n-j)))
	*(*int32)(unsafe.Add(a, uint32(af))) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a5 <= h {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = h
	ah = cs + base.I32_trunc_sat_f64_s(base.F64_mul(ck, base.F64_convert_i32_s(h-a5)))
	goto j
ad:
	ai = 0
	goto k
q:
	if h < o {
		goto ae
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	cl = base.F64_div(base.F64_convert_i32_s(ct-a6), base.F64_convert_i32_s(o-n))
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 + base.I32_trunc_sat_f64_s(base.F64_mul(cl, base.F64_convert_i32_s(h-n)))
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if j <= a7 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = cu - base.I32_trunc_sat_f64_s(base.F64_mul(cl, base.F64_convert_i32_s(a7-j)))
	goto s
ae:
	ai = 0
	goto k
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = h
	ah = a8 + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(a8-cv), base.F64_convert_i32_s(o-n)), base.F64_convert_i32_s(h-o)))
	goto j
t:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if bb < k {
		goto af
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = base.F64_div(base.F64_convert_i32_s(cx-bc), base.F64_convert_i32_s(bb-p))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc - base.I32_trunc_sat_f64_s(base.F64_mul(cm, base.F64_convert_i32_s(p-k)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = k
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd <= i {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = i
	al = cy + base.I32_trunc_sat_f64_s(base.F64_mul(cm, base.F64_convert_i32_s(i-bd)))
	goto l
af:
	am = 0
	goto m
u:
	if i < q {
		goto ag
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	cn = base.F64_div(base.F64_convert_i32_s(cz-be), base.F64_convert_i32_s(q-p))
	*(*int32)(unsafe.Add(a, uint32(x))) = be + base.I32_trunc_sat_f64_s(base.F64_mul(cn, base.F64_convert_i32_s(i-p)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = i
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= bf {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	bi = cA - base.I32_trunc_sat_f64_s(base.F64_mul(cn, base.F64_convert_i32_s(bf-k)))
	goto w
ag:
	am = 0
	goto m
v:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	ak = i
	al = bg + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bg-cB), base.F64_convert_i32_s(q-p)), base.F64_convert_i32_s(i-q)))
	goto l
x:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	if 2 <= an {
		goto ah
	}
	if c < f {
		goto ai
	}
	bp = f
aj:
	if f < c {
		goto ak
	}
	bq = f
al:
	ax = bp
am:
	Fn2115(m, l0, d, ax, l5)
	a = m.M
	br = ax + 1
	if bq+1 != br {
		ax = br
		goto am
	}
e:
	goto a
ah:
	bj = int32(uint32(an) >> 1)
	F = d + an + (bj ^ -1)
	y = d - bj
	if f != c {
		goto an
	}
	if y == F {
		Fn2115(m, l0, y, c, l5)
		a = m.M
		goto e
	}
an:
	if f < c {
		goto ao
	}
	ao = c
ap:
	bk = 0
	if bk < ao {
		goto aq
	}
	ap = bk
ar:
	if c < f {
		goto as
	}
	aq = c
at:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = cD - 1
	if aq < bl {
		goto au
	}
	ar = bl
av:
	if ar < ap {
		goto e
	}
	if y < F {
		goto aw
	}
	as = F
ax:
	bm = 0
	if bm < as {
		goto ay
	}
	at = bm
az:
	if F < y {
		goto aA
	}
	au = F
aB:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = cE - 1
	if au < bn {
		goto aC
	}
	av = bn
aD:
	if av < at {
		goto e
	}
	P = ap
aE:
	aw = at
aF:
	Fn2115(m, l0, aw, P, l5)
	a = m.M
	bo = aw + 1
	if av+1 != bo {
		aw = bo
		goto aF
	}
	if P < ar {
		P = P + 1
		goto aE
	}
	goto e
ao:
	ao = f
	goto ap
aq:
	ap = ao
	goto ar
as:
	aq = f
	goto at
au:
	ar = aq
	goto av
aw:
	as = y
	goto ax
ay:
	at = as
	goto az
aA:
	au = y
	goto aB
aC:
	av = au
	goto aD
ai:
	bp = c
	goto aj
ak:
	bq = c
	goto al
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	if 2 <= ay {
		goto aG
	}
	if d < g {
		goto aH
	}
	by = g
aI:
	if g < d {
		goto aJ
	}
	bz = g
aK:
	aI = by
aL:
	Fn2115(m, l0, aI, c, l5)
	a = m.M
	bA = aI + 1
	if bz+1 != bA {
		aI = bA
		goto aL
	}
f:
	goto a
aG:
	bs = int32(uint32(ay) >> 1)
	G = c + ay + (bs ^ -1)
	z = c - bs
	if g != d {
		goto aM
	}
	if z == G {
		Fn2115(m, l0, d, z, l5)
		a = m.M
		goto f
	}
aM:
	if g < d {
		goto aN
	}
	az = d
aO:
	bt = 0
	if bt < az {
		goto aP
	}
	aA = bt
aQ:
	if d < g {
		goto aR
	}
	aB = d
aS:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = cF - 1
	if aB < bu {
		goto aT
	}
	aC = bu
aU:
	if aC < aA {
		goto f
	}
	if z < G {
		goto aV
	}
	aD = G
aW:
	bv = 0
	if bv < aD {
		goto aX
	}
	aE = bv
aY:
	if G < z {
		goto aZ
	}
	aF = G
a0:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = cG - 1
	if aF < bw {
		goto a1
	}
	aG = bw
a2:
	if aG < aE {
		goto f
	}
	Q = aA
a3:
	aH = aE
a4:
	Fn2115(m, l0, Q, aH, l5)
	a = m.M
	bx = aH + 1
	if aG+1 != bx {
		aH = bx
		goto a4
	}
	if Q < aC {
		Q = Q + 1
		goto a3
	}
	goto f
aN:
	az = g
	goto aO
aP:
	aA = az
	goto aQ
aR:
	aB = g
	goto aS
aT:
	aC = aB
	goto aU
aV:
	aD = z
	goto aW
aX:
	aE = aD
	goto aY
aZ:
	aF = z
	goto a0
a1:
	aG = aF
	goto a2
aH:
	by = d
	goto aI
aJ:
	bz = d
	goto aK
z:
	e = base.F64_add(l, N)
	goto b
A:
	cR = Fn27824(m, l)
	a = m.M
	e = cR
	goto b
i:
	e = a0
	goto b
E:
	cU = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[7])))
	a0 = cU
	goto i
D:
	if base.B2i32(H != 2146435072)&base.B2i32(uint32(H) <= uint32(U+67108864)) == 0 {
		goto a5
	}
	if bF != 0 {
		goto a6
	}
a7:
	cT = Fn27824(m, base.F64_abs(base.F64_div(l, N)))
	a = m.M
	O = cT
a8:
	switch T - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
		a0 = O
		goto i
	}
bc:
	e = float64(-3.141592653589793)
	goto b
bd:
	e = float64(3.141592653589793)
	goto b
B:
	switch T - 2 {
	case 0:
		goto bd
	case 1:
		goto bc
	default:
		a0 = l
		goto i
	}
C:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto b
a5:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto b
a6:
	if uint32(H+67108864) < uint32(U) {
		O = float64(0)
		goto a8
	}
	goto a7
bb:
	e = base.F64_add(base.F64_add(O, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
ba:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(O, float64(-1.2246467991473532e-16)))
	goto b
a9:
	e = base.F64_neg(O)
	goto b
be:
	ce = C
	aa = bM
	cf = V
bf:
	aY = ce + 1
	cQ = base.B2i32(0 <= aa)
	if 0 <= aa {
		goto bg
	}
	cg = aM
bh:
	ch = cf - cQ
	if 0 < r {
		goto bi
	}
n:
	if aY != J {
		ce = aY
		aa = aa + cg
		cf = ch
		goto bf
	}
	goto a
F:
	cH = m.G0
	I = cH - 16
	m.G0 = I
	aK = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aK) <= 1072243195 {
		goto bj
	}
	if 2146435072 <= uint32(aK) {
		t = base.F64_sub(e, e)
		goto d
	}
	cI = Fn27828(m, e, I)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(I)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(I)))
	switch cI&3 - 1 {
	case 0:
		goto bk
	case 1:
		goto bl
	case 2:
		goto bm
	default:
	}
	cW = Fn27827(m, ac, ab)
	a = m.M
	t = cW
d:
	m.G0 = I + 16
	if base.F64_ne(t, float64(0)) != 0 {
		goto bn
	}
	r = 1
bo:
	cJ = base.B2i32(d < g)
	if d < g {
		goto bp
	}
	V = f
bq:
	aL = base.I32_div_s(r, int32(2))
	if g < d {
		goto br
	}
	C = d
bs:
	aM = A << 1
	if 0 < r {
		goto bt
	}
bu:
	if d < g {
		goto bv
	}
	J = d
bw:
	bL = (A - B) << 1
	bM = aM - B
	if d < g {
		goto bx
	}
	bN = R
by:
	if bN <= 0 {
		goto bz
	}
	if J <= C {
		goto a
	}
	bO = C
	W = bM
	bP = V
bA:
	aO = bO + 1
	cK = base.B2i32(0 <= W)
	if 0 <= W {
		goto bB
	}
	bQ = aM
bC:
	bR = cK + bP
	if 0 < r {
		goto bD
	}
bE:
	if aO != J {
		bO = aO
		W = W + bQ
		bP = bR
		goto bA
	}
	goto a
bj:
	if uint32(aK) < 1044816030 {
		t = float64(1)
		goto d
	}
	cV = Fn27827(m, e, float64(0))
	a = m.M
	t = cV
	goto d
bm:
	cZ = Fn27829(m, ac, ab, 1)
	a = m.M
	t = cZ
	goto d
bl:
	cY = Fn27827(m, ac, ab)
	a = m.M
	t = base.F64_neg(cY)
	goto d
bk:
	cX = Fn27829(m, ac, ab, 1)
	a = m.M
	t = base.F64_neg(cX)
	goto d
bn:
	bG = 1
	bH = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a2), t))
	if uint32(bH) <= uint32(bG) {
		goto bF
	}
	bI = bH
bG:
	r = bI
	goto bo
bF:
	bI = bG
	goto bG
bp:
	V = c
	goto bq
br:
	C = g
	goto bs
bt:
	bJ = V - aL
	aN = bJ
bH:
	Fn2115(m, l0, C, aN, l5)
	a = m.M
	bK = aN + 1
	if bK < bJ+r {
		aN = bK
		goto bH
	}
	goto bu
bv:
	J = g
	goto bw
bx:
	bN = 0 - R
	goto by
bz:
	if J <= C {
		goto a
	}
	goto be
bB:
	bQ = bL
	goto bC
bD:
	bS = bR - aL
	aP = bS
bI:
	Fn2115(m, l0, aO, aP, l5)
	a = m.M
	bT = aP + 1
	if bT < bS+r {
		aP = bT
		goto bI
	}
	goto bE
G:
	if uint32(aQ) < 1045430272 {
		u = e
		goto c
	}
	c0 = Fn27829(m, e, float64(0), 0)
	a = m.M
	u = c0
	goto c
H:
	u = base.F64_sub(e, e)
	goto c
K:
	c4 = Fn27827(m, ae, ad)
	a = m.M
	u = base.F64_neg(c4)
	goto c
J:
	c3 = Fn27829(m, ae, ad, 1)
	a = m.M
	u = base.F64_neg(c3)
	goto c
I:
	c2 = Fn27827(m, ae, ad)
	a = m.M
	u = c2
	goto c
L:
	bU = 1
	bV = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a2), u))
	if uint32(bV) <= uint32(bU) {
		goto bJ
	}
	bW = bV
bK:
	s = bW
	goto M
bJ:
	bW = bU
	goto bK
N:
	X = d
	goto O
P:
	D = f
	goto Q
R:
	bX = X - aR
	aT = bX
bL:
	Fn2115(m, l0, aT, D, l5)
	a = m.M
	bY = aT + 1
	if bY < bX+s {
		aT = bY
		goto bL
	}
	goto S
T:
	L = f
	goto U
bM:
	b8 = D
	Z = b0
	b9 = X
bN:
	aW = b8 + 1
	cP = base.B2i32(0 <= Z)
	if 0 <= Z {
		goto bO
	}
	ca = aS
bP:
	cb = b9 - cP
	if 0 < s {
		goto bQ
	}
bR:
	if aW != L {
		b8 = aW
		Z = Z + ca
		b9 = cb
		goto bN
	}
	goto a
V:
	b1 = 0 - S
	goto W
X:
	if L <= D {
		goto a
	}
	goto bM
Z:
	b4 = bZ
	goto aa
ab:
	b6 = b5 - aR
	aV = b6
bS:
	Fn2115(m, l0, aV, aU, l5)
	a = m.M
	b7 = aV + 1
	if b7 < b6+s {
		aV = b7
		goto bS
	}
	goto ac
bO:
	ca = bZ
	goto bP
bQ:
	cc = cb - aR
	aX = cc
bT:
	Fn2115(m, l0, aX, aW, l5)
	a = m.M
	cd = aX + 1
	if cd < cc+s {
		aX = cd
		goto bT
	}
	goto bR
bg:
	cg = bL
	goto bh
bi:
	ci = ch - aL
	aZ = ci
bU:
	Fn2115(m, l0, aY, aZ, l5)
	a = m.M
	cj = aZ + 1
	if cj < ci+r {
		aZ = cj
		goto bU
	}
	goto n
	goto n
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cO, b, cP, cQ, as, H, U, l, j, p, bk, bl, cR, bm, cS, q int32
	var bn, cT, bo, cU, bp, cV, bq, cW, br, at, au, av, aw, I, z, n int32
	var k, r, bs, bt, cX, bu, cY, s, bv, cZ, bw, c0, bx, c1, by, c2 int32
	var bz, ax, ay, az, f, d, t, g, e, u, aA, bA, bB, ai, V, aj int32
	var bC, bD, bE, bF, c3, W, aB, c4, c5, X, aC, c6, bG, bH, bI, A int32
	var aD, bJ, Y, J, aE, bK, aF, aG, c7, bL, aH, aI, bM, aJ, aK, c8 int32
	var bN, aL, ak, aM, bO, bP, bQ, aN, bR, aO, bS, Z, K, aP, bT, aQ int32
	var aR, c9, bU, aS, aT, bV, aU, aV, da, bW, aW, al, aX, bX, bY, bZ int32
	var aY, b0, b1, b2, aZ, b3, a0, db, dc, b4, a1, h, aa, b5, b6, ab int32
	var am, B, dd, de, df, dg, dh, di, b7, dj, dk, dl, dm, dn, L, do int32
	var dp, b8, dq, N, b9, ca, v, a2, cb, cc, a3, cd, ce, C, dr, ds int32
	var dt, du, dv, dw, cf, dx, dy, dz, dA, dB, O, dC, dD, cg, dE, P int32
	var ch, ci, w, a4, cj, ck, a5, cl, cm, ac, a6, a7, cn, co, cp, a8 int32
	var a9, dF, dG, cq, ba, ad, i, cr, cs, ae, an, D, dH, dI, dJ, dK int32
	var dL, dM, ct, dN, dO, dP, dQ, dR, Q, dS, dT, cu, dU, R, cv, cw int32
	var x, bb, cx, cy, bc, cz, cA, E, dV, dW, dX, dY, dZ, d0, cB, d1 int32
	var d2, d3, d4, d5, S, d6, d7, cC, d8, T, cD, cE, y, bd, cF, cG int32
	var be, cH, cI, af, bf, bg int32
	var cJ, cK, cL, cM, o, ag, d9, ea, eb, ah, ec, bh, c, ed, ao, ap float64
	var ee, ef, eg, eh, F, ei, aq, ar, ej, ek, el, em, G, bi float64
	var cN, bj int64
	cO = m.G0
	b = cO - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if cP == 0 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	as = b + 12
	H = b + 8
	U = b + 4
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	p = *(*int32)(unsafe.Add(a, uint32(as)))
	if p < l {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	if j < p {
		goto v
	}
	if j < q {
		goto w
	}
	if l <= q {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	br = bq - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bq-cW), base.F64_convert_i32_s(q-p)), base.F64_convert_i32_s(q-l)))
x:
	at = l
	au = br
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	*(*int32)(unsafe.Add(a, uint32(U))) = at
k:
	av = 1
o:
	if av == 0 {
		goto b
	}
	aw = b + 8
	I = b + 12
	z = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	if r < n {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if k < r {
		goto z
	}
	if k < s {
		goto A
	}
	if n <= s {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	c2 = *(*int32)(unsafe.Add(a, uint32(I)))
	bz = by - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(by-c2), base.F64_convert_i32_s(s-r)), base.F64_convert_i32_s(s-n)))
B:
	ax = n
	ay = bz
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
l:
	az = 1
q:
	if az == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = f - d
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = g - e
	if t|u == 0 {
		goto C
	}
	o = base.F64_convert_i32_s(u)
	ag = base.F64_convert_i32_s(t)
	if base.F64_eq(ag, ag)&base.F64_eq(o, o) == 0 {
		goto D
	}
	cN = base.I64_reinterpret_f64(ag)
	aA = base.I32_wrap_i64(int64(uint64(cN) >> 32))
	bA = base.I32_wrap_i64(cN)
	if aA-1072693248|bA == 0 {
		goto E
	}
	bB = int32(uint32(aA)>>30) & 2
	bj = base.I64_reinterpret_f64(o)
	ai = bB | base.I32_wrap_i64(int64(uint64(bj)>>63))
	V = base.I32_wrap_i64(int64(uint64(bj)>>32)) & 2147483647
	if V|base.I32_wrap_i64(bj) == 0 {
		goto F
	}
	aj = aA & 2147483647
	if aj|bA == 0 {
		goto G
	}
	if aj != 2146435072 {
		goto H
	}
	if V != 2146435072 {
		goto I
	}
	ea = *(*float64)(unsafe.Add(a, uint32(ai<<3)+uint32(_consts[6])))
	c = ea
a:
	bC = 31
	bD = u >> (uint(bC) % 32)
	bE = t >> (uint(bC) % 32)
	bF = base.B2i32(uint32(t^bE-bE) <= uint32(u^bD-bD))
	if bF == 0 {
		goto J
	}
	c5 = m.G0
	X = c5 - 16
	m.G0 = X
	aC = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aC) <= 1072243195 {
		goto K
	}
	if 2146435072 <= uint32(aC) {
		goto L
	}
	c6 = Fn27828(m, c, X)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(X)+8))
	ar = *(*float64)(unsafe.Add(a, uint32(X)))
	switch c6&3 - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	ej = Fn27829(m, ar, aq, 1)
	a = m.M
	G = ej
c:
	m.G0 = X + 16
	bi = G
P:
	if base.F64_eq(bi, float64(0)) != 0 {
		goto Q
	}
	bG = 1
	bH = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(cQ), base.F64_abs(bi)))
	if uint32(bH) <= uint32(bG) {
		goto R
	}
	bI = bH
S:
	A = bI
T:
	if t == 0 {
		goto U
	}
	if u == 0 {
		goto V
	}
	if bF == 0 {
		goto W
	}
	if 0 <= u {
		goto X
	}
	cn = e - g
	co = d - f
	cp = f
	a8 = g
	a9 = e
Y:
	dF = base.I32_div_s(co<<16, cn)
	if a9 < a8 {
		goto b
	}
	dG = base.I32_div_s(A, int32(-2))
	cq = 0
	ba = cq
	ad = cp
	i = a8
Z:
	if base.B2i32(A <= cq) == 0 {
		goto aa
	}
ab:
	af = ba + dF
	if 65536 <= af {
		goto ac
	}
	if 0 <= af {
		bf = af
		bg = ad
		goto r
	}
	bf = af + 65536
	bg = ad - 1
r:
	if i != a9 {
		ba = bf
		ad = bg
		i = i + 1
		goto Z
	}
b:
	m.G0 = b + 16
	return
t:
	Fn2119(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	goto b
u:
	bk = *(*int32)(unsafe.Add(a, uint32(U)))
	if bk < l {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = base.F64_div(base.F64_convert_i32_s(cR-bl), base.F64_convert_i32_s(bk-p))
	*(*int32)(unsafe.Add(a, uint32(H))) = bl - base.I32_trunc_sat_f64_s(base.F64_mul(cJ, base.F64_convert_i32_s(p-l)))
	*(*int32)(unsafe.Add(a, uint32(as))) = l
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm <= j {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	at = j
	au = cS + base.I32_trunc_sat_f64_s(base.F64_mul(cJ, base.F64_convert_i32_s(j-bm)))
	goto n
ad:
	av = 0
	goto o
v:
	if j < q {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	cK = base.F64_div(base.F64_convert_i32_s(cT-bn), base.F64_convert_i32_s(q-p))
	*(*int32)(unsafe.Add(a, uint32(H))) = bn + base.I32_trunc_sat_f64_s(base.F64_mul(cK, base.F64_convert_i32_s(j-p)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if l <= bo {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	br = cU - base.I32_trunc_sat_f64_s(base.F64_mul(cK, base.F64_convert_i32_s(bo-l)))
	goto x
ae:
	av = 0
	goto o
w:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	at = j
	au = bp + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bp-cV), base.F64_convert_i32_s(q-p)), base.F64_convert_i32_s(j-q)))
	goto n
y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if bs < n {
		goto af
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	cL = base.F64_div(base.F64_convert_i32_s(cX-bt), base.F64_convert_i32_s(bs-r))
	*(*int32)(unsafe.Add(a, uint32(I))) = bt - base.I32_trunc_sat_f64_s(base.F64_mul(cL, base.F64_convert_i32_s(r-n)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = n
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if bu <= k {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = k
	ay = cY + base.I32_trunc_sat_f64_s(base.F64_mul(cL, base.F64_convert_i32_s(k-bu)))
	goto p
af:
	az = 0
	goto q
z:
	if k < s {
		goto ag
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	cM = base.F64_div(base.F64_convert_i32_s(cZ-bv), base.F64_convert_i32_s(s-r))
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + base.I32_trunc_sat_f64_s(base.F64_mul(cM, base.F64_convert_i32_s(k-r)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = k
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if n <= bw {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = c0 - base.I32_trunc_sat_f64_s(base.F64_mul(cM, base.F64_convert_i32_s(bw-n)))
	goto B
ag:
	az = 0
	goto q
A:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	ax = k
	ay = bx + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bx-c1), base.F64_convert_i32_s(s-r)), base.F64_convert_i32_s(k-s)))
	goto p
C:
	Fn2115(m, l0, d, e, l5)
	a = m.M
	goto b
D:
	c = base.F64_add(o, ag)
	goto a
E:
	d9 = Fn27824(m, o)
	a = m.M
	c = d9
	goto a
m:
	c = bh
	goto a
I:
	ec = *(*float64)(unsafe.Add(a, uint32(ai<<3)+uint32(_consts[7])))
	bh = ec
	goto m
H:
	if base.B2i32(V != 2146435072)&base.B2i32(uint32(V) <= uint32(aj+67108864)) == 0 {
		goto ah
	}
	if bB != 0 {
		goto ai
	}
aj:
	eb = Fn27824(m, base.F64_abs(base.F64_div(o, ag)))
	a = m.M
	ah = eb
ak:
	switch ai - 1 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
		bh = ah
		goto m
	}
ao:
	c = float64(-3.141592653589793)
	goto a
ap:
	c = float64(3.141592653589793)
	goto a
F:
	switch ai - 2 {
	case 0:
		goto ap
	case 1:
		goto ao
	default:
		bh = o
		goto m
	}
G:
	c = base.F64_copysign(float64(1.5707963267948966), o)
	goto a
ah:
	c = base.F64_copysign(float64(1.5707963267948966), o)
	goto a
ai:
	if uint32(V+67108864) < uint32(aj) {
		ah = float64(0)
		goto ak
	}
	goto aj
an:
	c = base.F64_add(base.F64_add(ah, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
am:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(ah, float64(-1.2246467991473532e-16)))
	goto a
al:
	c = base.F64_neg(ah)
	goto a
J:
	c3 = m.G0
	W = c3 - 16
	m.G0 = W
	aB = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aB) <= 1072243195 {
		goto aq
	}
	if 2146435072 <= uint32(aB) {
		F = base.F64_sub(c, c)
		goto d
	}
	c4 = Fn27828(m, c, W)
	a = m.M
	ao = *(*float64)(unsafe.Add(a, uint32(W)+8))
	ap = *(*float64)(unsafe.Add(a, uint32(W)))
	switch c4&3 - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	ee = Fn27827(m, ap, ao)
	a = m.M
	F = ee
d:
	m.G0 = W + 16
	bi = F
	goto P
aq:
	if uint32(aB) < 1044816030 {
		F = float64(1)
		goto d
	}
	ed = Fn27827(m, c, float64(0))
	a = m.M
	F = ed
	goto d
at:
	eh = Fn27829(m, ap, ao, 1)
	a = m.M
	F = eh
	goto d
as:
	eg = Fn27827(m, ap, ao)
	a = m.M
	F = base.F64_neg(eg)
	goto d
ar:
	ef = Fn27829(m, ap, ao, 1)
	a = m.M
	F = base.F64_neg(ef)
	goto d
K:
	if uint32(aC) < 1045430272 {
		G = c
		goto c
	}
	ei = Fn27829(m, c, float64(0), 0)
	a = m.M
	G = ei
	goto c
L:
	G = base.F64_sub(c, c)
	goto c
O:
	em = Fn27827(m, ar, aq)
	a = m.M
	G = base.F64_neg(em)
	goto c
N:
	el = Fn27829(m, ar, aq, 1)
	a = m.M
	G = base.F64_neg(el)
	goto c
M:
	ek = Fn27827(m, ar, aq)
	a = m.M
	G = ek
	goto c
Q:
	A = 1
	goto T
R:
	bI = bG
	goto S
U:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	if 2 <= aD {
		goto au
	}
	if g < e {
		goto av
	}
	bP = e
aw:
	if e < g {
		goto ax
	}
	bQ = e
ay:
	aN = bP
az:
	Fn2115(m, l0, d, aN, l5)
	a = m.M
	bR = aN + 1
	if bQ+1 != bR {
		aN = bR
		goto az
	}
i:
	goto b
au:
	bJ = int32(uint32(aD) >> 1)
	Y = d + aD + (bJ ^ -1)
	J = d - bJ
	if e != g {
		goto aA
	}
	if J == Y {
		Fn2115(m, l0, J, g, l5)
		a = m.M
		goto i
	}
aA:
	if e < g {
		goto aB
	}
	aE = g
aC:
	bK = 0
	if bK < aE {
		goto aD
	}
	aF = bK
aE:
	if g < e {
		goto aF
	}
	aG = g
aG:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bL = c7 - 1
	if aG < bL {
		goto aH
	}
	aH = bL
aI:
	if aH < aF {
		goto i
	}
	if J < Y {
		goto aJ
	}
	aI = Y
aK:
	bM = 0
	if bM < aI {
		goto aL
	}
	aJ = bM
aM:
	if Y < J {
		goto aN
	}
	aK = Y
aO:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = c8 - 1
	if aK < bN {
		goto aP
	}
	aL = bN
aQ:
	if aL < aJ {
		goto i
	}
	ak = aF
aR:
	aM = aJ
aS:
	Fn2115(m, l0, aM, ak, l5)
	a = m.M
	bO = aM + 1
	if aL+1 != bO {
		aM = bO
		goto aS
	}
	if ak < aH {
		ak = ak + 1
		goto aR
	}
	goto i
aB:
	aE = e
	goto aC
aD:
	aF = aE
	goto aE
aF:
	aG = e
	goto aG
aH:
	aH = aG
	goto aI
aJ:
	aI = J
	goto aK
aL:
	aJ = aI
	goto aM
aN:
	aK = J
	goto aO
aP:
	aL = aK
	goto aQ
av:
	bP = g
	goto aw
ax:
	bQ = g
	goto ay
V:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	if 2 <= aO {
		goto aT
	}
	if f < d {
		goto aU
	}
	bY = d
aV:
	if d < f {
		goto aW
	}
	bZ = d
aX:
	aY = bY
aY:
	Fn2115(m, l0, aY, e, l5)
	a = m.M
	b0 = aY + 1
	if bZ+1 != b0 {
		aY = b0
		goto aY
	}
j:
	goto b
aT:
	bS = int32(uint32(aO) >> 1)
	Z = e + aO + (bS ^ -1)
	K = e - bS
	if d != f {
		goto aZ
	}
	if K == Z {
		Fn2115(m, l0, f, K, l5)
		a = m.M
		goto j
	}
aZ:
	if d < f {
		goto a0
	}
	aP = f
a1:
	bT = 0
	if bT < aP {
		goto a2
	}
	aQ = bT
a3:
	if f < d {
		goto a4
	}
	aR = f
a5:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = c9 - 1
	if aR < bU {
		goto a6
	}
	aS = bU
a7:
	if aS < aQ {
		goto j
	}
	if K < Z {
		goto a8
	}
	aT = Z
a9:
	bV = 0
	if bV < aT {
		goto ba
	}
	aU = bV
bb:
	if Z < K {
		goto bc
	}
	aV = Z
bd:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bW = da - 1
	if aV < bW {
		goto be
	}
	aW = bW
bf:
	if aW < aU {
		goto j
	}
	al = aQ
bg:
	aX = aU
bh:
	Fn2115(m, l0, al, aX, l5)
	a = m.M
	bX = aX + 1
	if aW+1 != bX {
		aX = bX
		goto bh
	}
	if al < aS {
		al = al + 1
		goto bg
	}
	goto j
a0:
	aP = d
	goto a1
a2:
	aQ = aP
	goto a3
a4:
	aR = d
	goto a5
a6:
	aS = aR
	goto a7
a8:
	aT = K
	goto a9
ba:
	aU = aT
	goto bb
bc:
	aV = K
	goto bd
be:
	aW = aV
	goto bf
aU:
	bY = f
	goto aV
aW:
	bZ = f
	goto aX
W:
	if 0 <= t {
		goto bi
	}
	b1 = e - g
	b2 = d - f
	aZ = f
	b3 = g
	a0 = d
bj:
	db = base.I32_div_s(b1<<16, b2)
	if a0 < aZ {
		goto b
	}
	dc = base.I32_div_s(A, int32(-2))
	b4 = 0
	a1 = b4
	h = aZ
	aa = b3
bk:
	if base.B2i32(A <= b4) == 0 {
		goto bl
	}
bm:
	ac = a1 + db
	if 65536 <= ac {
		goto bn
	}
	if 0 <= ac {
		a6 = ac
		a7 = aa
		goto s
	}
	a6 = ac + 65536
	a7 = aa - 1
s:
	if h != a0 {
		a1 = a6
		h = h + 1
		aa = a7
		goto bk
	}
	goto b
bi:
	b1 = u
	b2 = t
	aZ = d
	b3 = e
	a0 = f
	goto bj
bl:
	b5 = aa + dc
	b6 = 255
	ab = int32(uint32(a1)>>8) & b6
	am = ab ^ b6
	B = b5
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if B < dd {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if de < B {
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if h < df {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if dg < h {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if dh != 0 {
		goto bp
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+B<<2)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+h))))
	L = dn
bq:
	if L == l5 {
		goto e
	}
	if ab != 0 {
		goto br
	}
bs:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	b8 = 2
	dq = *(*int32)(unsafe.Add(a, uint32(dp+B<<(uint(b8)%32))))
	N = 255
	b9 = l5 & N
	ca = (L&N - b9) * ab
	v = 8
	a2 = 128
	cb = int32(uint32(l5)>>(uint(v)%32)) & N
	cc = (int32(uint32(L)>>(uint(v)%32))&N - cb) * ab
	a3 = 16
	cd = int32(uint32(l5)>>(uint(a3)%32)) & N
	ce = (int32(uint32(L)>>(uint(a3)%32))&N - cd) * ab
	*(*int32)(unsafe.Add(a, uint32(dq+h<<(uint(b8)%32)))) = (ca+ca>>(uint(v)%32)+a2)>>(uint(v)%32) + b9 + (cc+cb<<(uint(v)%32)+cc>>(uint(v)%32)+a2)&-256 + (int32(uint32(ce+int32(uint32(ce)>>(uint(v)%32))+a2)>>(uint(v)%32))+cd)<<(uint(a3)%32)
e:
	C = B + 1
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if C < dr {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if ds < C {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if h < dt {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if du < h {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if dv != 0 {
		goto bt
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+C<<2)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+h))))
	O = dB
bu:
	if O == l5 {
		goto f
	}
	if am != 0 {
		goto bv
	}
bw:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cg = 2
	dE = *(*int32)(unsafe.Add(a, uint32(dD+C<<(uint(cg)%32))))
	P = 255
	ch = l5 & P
	ci = (O&P - ch) * am
	w = 8
	a4 = 128
	cj = int32(uint32(l5)>>(uint(w)%32)) & P
	ck = (int32(uint32(O)>>(uint(w)%32))&P - cj) * am
	a5 = 16
	cl = int32(uint32(l5)>>(uint(a5)%32)) & P
	cm = (int32(uint32(O)>>(uint(a5)%32))&P - cl) * am
	*(*int32)(unsafe.Add(a, uint32(dE+h<<(uint(cg)%32)))) = (ci+ci>>(uint(w)%32)+a4)>>(uint(w)%32) + ch + (ck+cj<<(uint(w)%32)+ck>>(uint(w)%32)+a4)&-256 + (int32(uint32(cm+int32(uint32(cm)>>(uint(w)%32))+a4)>>(uint(w)%32))+cl)<<(uint(a5)%32)
f:
	if C < b5+A {
		B = C
		goto bo
	}
	goto bm
bp:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	b7 = 2
	dj = *(*int32)(unsafe.Add(a, uint32(di+B<<(uint(b7)%32))))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+h<<(uint(b7)%32))))
	L = dk
	goto bq
br:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if L == do {
		goto e
	}
	goto bs
bt:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cf = 2
	dx = *(*int32)(unsafe.Add(a, uint32(dw+C<<(uint(cf)%32))))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+h<<(uint(cf)%32))))
	O = dy
	goto bu
bv:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if O == dC {
		goto f
	}
	goto bw
bn:
	a6 = ac - 65536
	a7 = aa + 1
	goto s
X:
	cn = u
	co = t
	cp = d
	a8 = e
	a9 = g
	goto Y
aa:
	cr = ad + dG
	cs = 255
	ae = int32(uint32(ba)>>8) & cs
	an = ae ^ cs
	D = cr
bx:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if i < dH {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if dI < i {
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if D < dJ {
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if dK < D {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if dL != 0 {
		goto by
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+i<<2)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+D))))
	Q = dR
bz:
	if Q == l5 {
		goto g
	}
	if ae != 0 {
		goto bA
	}
bB:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cu = 2
	dU = *(*int32)(unsafe.Add(a, uint32(dT+i<<(uint(cu)%32))))
	R = 255
	cv = l5 & R
	cw = (Q&R - cv) * ae
	x = 8
	bb = 128
	cx = int32(uint32(l5)>>(uint(x)%32)) & R
	cy = (int32(uint32(Q)>>(uint(x)%32))&R - cx) * ae
	bc = 16
	cz = int32(uint32(l5)>>(uint(bc)%32)) & R
	cA = (int32(uint32(Q)>>(uint(bc)%32))&R - cz) * ae
	*(*int32)(unsafe.Add(a, uint32(dU+D<<(uint(cu)%32)))) = (cw+cw>>(uint(x)%32)+bb)>>(uint(x)%32) + cv + (cy+cx<<(uint(x)%32)+cy>>(uint(x)%32)+bb)&-256 + (int32(uint32(cA+int32(uint32(cA)>>(uint(x)%32))+bb)>>(uint(x)%32))+cz)<<(uint(bc)%32)
g:
	E = D + 1
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if i < dV {
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if dW < i {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if E < dX {
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if dY < E {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if dZ != 0 {
		goto bC
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+i<<2)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+E))))
	S = d5
bD:
	if S == l5 {
		goto h
	}
	if an != 0 {
		goto bE
	}
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cC = 2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+i<<(uint(cC)%32))))
	T = 255
	cD = l5 & T
	cE = (S&T - cD) * an
	y = 8
	bd = 128
	cF = int32(uint32(l5)>>(uint(y)%32)) & T
	cG = (int32(uint32(S)>>(uint(y)%32))&T - cF) * an
	be = 16
	cH = int32(uint32(l5)>>(uint(be)%32)) & T
	cI = (int32(uint32(S)>>(uint(be)%32))&T - cH) * an
	*(*int32)(unsafe.Add(a, uint32(d8+E<<(uint(cC)%32)))) = (cE+cE>>(uint(y)%32)+bd)>>(uint(y)%32) + cD + (cG+cF<<(uint(y)%32)+cG>>(uint(y)%32)+bd)&-256 + (int32(uint32(cI+int32(uint32(cI)>>(uint(y)%32))+bd)>>(uint(y)%32))+cH)<<(uint(be)%32)
h:
	if E < cr+A {
		D = E
		goto bx
	}
	goto ab
by:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	ct = 2
	dN = *(*int32)(unsafe.Add(a, uint32(dM+i<<(uint(ct)%32))))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+D<<(uint(ct)%32))))
	Q = dO
	goto bz
bA:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if Q == dS {
		goto g
	}
	goto bB
bC:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cB = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+i<<(uint(cB)%32))))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+E<<(uint(cB)%32))))
	S = d2
	goto bD
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if S == d6 {
		goto h
	}
	goto bF
ac:
	bf = af - 65536
	bg = ad + 1
	goto r
}
func Fn2318(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, f, d, a5, a6, a7, a8, b, a9, ba, bb, bc, bd, be, G, bf int32
	var X, Y, bg, Z, q, aa, bh, ab, ac, ad, bi, bj, c, H, bk, bl int32
	var bm, e, bn, r, ae, af, I, ag, bo, s, ah, bp, bq, br, bs, bt int32
	var bu, t, ai, aj, J, k, bv, u, bw, ak, bx, by, al, bz, bA, am int32
	var bB, bC, K, an, v, ao, bD, bE, ap, aq, bF, g, bG, ar, bH, L int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, w, as, N, l, bR, x, bS int32
	var at, bT, bU, au, bV, bW, av, bX, bY, O, aw, y, ax, bZ, b0, ay int32
	var az, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aA, aB, h, cb, cc int32
	var i, cd, ce, aC, aD, cf, P, n, j, aE, cg, ch, ci, cj, ck, cl int32
	var cm, z, aF, aG, Q, o, cn, A, co, aH, cp, cq, aI, cr, cs, aJ int32
	var ct, cu, R, aK, B, aL, cv, cw, aM, aN, cx, cy, cz, cA, cB, cC int32
	var cD, cE, S, aO, cF, cG, cH, cI, cJ, cK, C, aP, aQ, T, p, cL int32
	var D, cM, aR, cN, cO, aS, cP, cQ, aT, cR, cS, U, aU, E, aV, cT int32
	var cU, aW, aX, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, V, aY int32
	var W, aZ, a0, a1, a2, c6, c7, c8, a3, c9, da, db, dc, dd, de, a4 int32
	F = 0
	f = m.G0
	d = f + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = F
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f+-32))) = f + -16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f + -4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f + -20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f + -12
	a6 = Fn9560(m, a5, 9038549, f+-48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == -1 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	b = Fn11251(m, 25536168, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	Fn9533(m, 1, 8696641, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	return
a:
	return
n:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if G < 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G == 0 {
		goto q
	}
	Y = X * 255
	if G <= Y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Fn9533(m, 3, 8875598, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
l:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ba&1 != 0 {
		goto n
	}
	goto m
o:
	Fn9538(m, 2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
p:
	Fn9533(m, 3, 9211118, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 0 {
		goto r
	}
	bi = Fn9493(m, 1, Z)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
s:
	H = 0
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[bk].(func(*base.Module, int32, int32))(m, c, H)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = Fn9485(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ae = r + 16
	if r == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ag != 0 {
		goto u
	}
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bo) < uint32(I) {
		goto w
	}
	s = I
d:
	if s == 0 {
		goto e
	}
	if r != 0 {
		goto x
	}
	ah = 9355702
y:
	base.MemoryCopy(m, e, ah, s)
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto f
	}
	ai = t & 3
	aj = 0
	if 4 <= uint32(t) {
		goto z
	}
	an = aj
A:
	v = an + e
	ao = ai
B:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bE = bD ^ 54
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bE)
	ap = 1
	aq = ao - ap
	if aq != 0 {
		v = v + ap
		ao = aq
		goto B
	}
f:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = Fn9485(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	L = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[bI].(func(*base.Module, int32, int32))(m, c, L)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[bL].(func(*base.Module, int32, int32, int32))(m, c, e, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[bN].(func(*base.Module, int32, int32, int32))(m, c, ar+16, bH)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[bP].(func(*base.Module, int32, int32))(m, g, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto g
	}
	as = w & 3
	if 4 <= uint32(w) {
		goto C
	}
	aw = L
D:
	y = aw + e
	ax = as
E:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	b0 = bZ ^ 106
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b0)
	ay = 1
	az = ax - ay
	if az != 0 {
		y = y + ay
		ax = az
		goto E
	}
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[b2].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[b5].(func(*base.Module, int32, int32, int32))(m, c, e, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[b7].(func(*base.Module, int32, int32, int32))(m, c, g, b1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[b9].(func(*base.Module, int32, int32))(m, g, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA != 0 {
		goto F
	}
G:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = Fn9485(m, aB&-8+24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = Fn9485(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aC = 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cf = base.I32_div_u_s(ce-aC, aD)
	P = cf + aC
	if P != 0 {
		goto H
	}
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a0 != 0 {
		goto J
	}
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a1 != 0 {
		goto L
	}
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a2 != 0 {
		goto N
	}
O:
	Fn9438(m, e)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c7 != 0 {
		goto P
	}
	a3 = c
Q:
	Fn9438(m, a3)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(h+dc+16))) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	de = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if de&64 != 0 {
		goto R
	}
	a4 = 262
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = X
	goto c
r:
	aa = Fn9493(m, 1, q+Z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ab = 1
	ac = q - aa&(q-ab)
	ad = aa + ac
	*(*uint8)(unsafe.Add(a, uint32(ad-ab))) = uint8(ac)
	c = ad
	goto s
w:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[bp].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[br].(func(*base.Module, int32, int32, int32))(m, c, ae, I)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[bt].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if af == 0 {
		s = H
		goto d
	}
	base.MemoryFill(m, e, int32(0), af)
	s = H
	goto d
u:
	base.MemoryFill(m, e, int32(0), ag)
	goto v
x:
	ah = ae
	goto y
z:
	J = aj
T:
	k = J + e
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = 54
	bw = bv ^ u
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bw)
	ak = k + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	by = bx ^ u
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(by)
	al = k + 2
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bA = bz ^ u
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bA)
	am = k + 3
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bC = bB ^ u
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bC)
	K = J + 4
	if t&-4 != K {
		J = K
		goto T
	}
	if ai == 0 {
		goto f
	}
	an = K
	goto A
C:
	N = L
U:
	l = N + e
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = 106
	bS = bR ^ x
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bS)
	at = l + 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bU = bT ^ x
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bU)
	au = l + 2
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bW = bV ^ x
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bW)
	av = l + 3
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bY = bX ^ x
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bY)
	O = N + 4
	if w&-4 != O {
		N = O
		goto U
	}
	if as == 0 {
		goto g
	}
	aw = O
	goto D
F:
	base.MemoryFill(m, e, int32(0), aA)
	goto G
H:
	n = aD
	j = 1
V:
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(j)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aE != 0 {
		goto W
	}
X:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(cg) < uint32(n) {
		goto Y
	}
	if n == 0 {
		goto h
	}
	base.MemoryCopy(m, e, g, n)
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == 0 {
		goto i
	}
	aF = z & 3
	aG = 0
	if 4 <= uint32(z) {
		goto Z
	}
	aK = aG
aa:
	B = aK + e
	aL = aF
ab:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cw = cv ^ 54
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cw)
	aM = 1
	aN = aL - aM
	if aN != 0 {
		B = B + aM
		aL = aN
		goto ab
	}
i:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[cx].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cA].(func(*base.Module, int32, int32, int32))(m, c, e, cz)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if 2 <= uint32(j) {
		goto ac
	}
ad:
	S = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if S == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aO == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cF].(func(*base.Module, int32, int32, int32))(m, c, S+16, aO)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
j:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cH].(func(*base.Module, int32, int32, int32))(m, c, f+-21, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[cJ].(func(*base.Module, int32, int32))(m, i, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C == 0 {
		goto k
	}
	aP = C & 3
	aQ = 0
	if 4 <= uint32(C) {
		goto ae
	}
	aU = aQ
af:
	E = aU + e
	aV = aP
ag:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cU = cT ^ 106
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cU)
	aW = 1
	aX = aV - aW
	if aX != 0 {
		E = E + aW
		aV = aX
		goto ag
	}
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[cW].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cZ].(func(*base.Module, int32, int32, int32))(m, c, e, cY)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[c1].(func(*base.Module, int32, int32, int32))(m, c, i, cV)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[c3].(func(*base.Module, int32, int32))(m, i, c)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aY = V * (j - 1)
	if j == P {
		goto ah
	}
	W = V
ai:
	if W != 0 {
		goto aj
	}
ak:
	aZ = j + 1
	if uint32(aZ) <= uint32(P) {
		n = V
		j = aZ
		goto V
	}
	goto I
W:
	base.MemoryFill(m, e, int32(0), aE)
	goto X
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[ch].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cj].(func(*base.Module, int32, int32, int32))(m, c, g, n)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[cl].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto h
Z:
	Q = aG
al:
	o = Q + e
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = 54
	co = cn ^ A
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(co)
	aH = o + 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cq = cp ^ A
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cq)
	aI = o + 2
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cs = cr ^ A
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(cs)
	aJ = o + 3
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cu = ct ^ A
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cu)
	R = Q + 4
	if z&-4 != R {
		Q = R
		goto al
	}
	if aF == 0 {
		goto i
	}
	aK = R
	goto aa
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cD].(func(*base.Module, int32, int32, int32))(m, c, i, cC)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ad
ae:
	T = aQ
am:
	p = T + e
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = 106
	cM = cL ^ D
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cM)
	aR = p + 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cO = cN ^ D
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cO)
	aS = p + 2
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cQ = cP ^ D
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cQ)
	aT = p + 3
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cS = cR ^ D
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cS)
	U = T + 4
	if C&-4 != U {
		T = U
		goto am
	}
	if aP == 0 {
		goto k
	}
	aU = U
	goto af
ah:
	W = c5 - aY
	goto ai
aj:
	base.MemoryCopy(m, aY+(h+16), i, W)
	goto ak
J:
	base.MemoryFill(m, e, int32(0), a0)
	goto K
L:
	base.MemoryFill(m, i, int32(0), a1)
	goto M
N:
	base.MemoryFill(m, g, int32(0), a2)
	goto O
P:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	a3 = c - c8
	goto Q
R:
	a4 = 6
	goto S
}
func Fn2319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, a2, b, a3, a4, a5, a6, c, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, aa, q, ab, bg, ac, ad, ae, bh, bi, d, bj, bk, bl, bm, e int32
	var bn, bo, h, bp, bq, f, br, bs, k, bt, af, r, ag, bu, bv, bw int32
	var bx, by, bz, bA, s, ah, ai, I, l, bB, t, bC, aj, bD, bE, ak int32
	var bF, bG, al, bH, bI, J, am, u, an, bJ, bK, ao, ap, v, aq, ar int32
	var w, x, y, bL, z, bM, as, bN, bO, at, bP, bQ, au, bR, bS, K int32
	var L, N, O, av, bT, bU, P, aw, ax, Q, R, ay, S, az, n, aA int32
	var aB, aC, aD, A, bV, bW, o, bX, aE, bY, g, aF, aG, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var aH, ci, aI, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, B, aJ, aK, C, p, D, cD, cE, cF int32
	var aL, aM, cG, cH, cI, aN, aO, cJ, cK, cL, aP, aQ, cM, cN, cO, T int32
	var U, E, V, aR, cP, cQ, cR, W, aS, aT, cS, X, aU, aV, cT, aW int32
	var cU, cV, cW, cX, cY, aX, cZ, c0, c1, aY, i, c2, aZ, c3, F, G int32
	var H, a0, c4, c5, Y, c6, c7, a1, c8, Z, c9, da int32
	j = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 51
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 72
	a4 = Fn9560(m, a3, 8744501, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == -1 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = Fn11251(m, 25536168, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	Fn9533(m, 1, 8696641, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
k:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2147483644 <= uint32(ba) {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bc <= 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if be < 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if q != 0 {
		goto o
	}
	bh = Fn9493(m, 1, aa)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = bh
p:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[bk].(func(*base.Module, int32, int32))(m, d, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = Fn9485(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = Fn9485(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = Fn9485(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k = Fn9485(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ag != 0 {
		goto q
	}
r:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(bu) < uint32(r) {
		goto s
	}
	if r == 0 {
		goto d
	}
	base.MemoryCopy(m, e, af, r)
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s == 0 {
		goto c
	}
	ah = s & 3
	ai = 0
	if 4 <= uint32(s) {
		goto t
	}
	am = ai
u:
	u = am + e
	an = ah
v:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bK = bJ ^ 54
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bK)
	ao = 1
	ap = an - ao
	if ap != 0 {
		u = u + ao
		an = ap
		goto v
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if v == 0 {
		goto c
	}
	aq = v & 3
	ar = 0
	if 4 <= uint32(v) {
		goto x
	}
	L = ar
y:
	N = L + e
	O = L + h
	av = aq
z:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bU = bT ^ 106
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bU)
	P = 1
	aw = av - P
	if aw != 0 {
		N = N + P
		O = O + P
		av = aw
		goto z
	}
c:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto A
	}
	if ax&1 != 0 {
		n = Q
		goto e
	}
	S = Q
B:
	az = base.I32_div_s(S, int32(2))
	n = az + (S - az<<1)
e:
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = base.I32_div_u_s(n-aA, aB)
	aD = aC + aA
	A = Fn9488(m, aD, aB, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o = Fn9488(m, bW, 1, 4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE != 0 {
		goto C
	}
D:
	if uint32(aC) <= 2147483646 {
		goto E
	}
F:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aU != 0 {
		goto G
	}
H:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aV != 0 {
		goto I
	}
J:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aW = cT + 4
	if aW != 0 {
		goto K
	}
L:
	Fn9438(m, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn9438(m, h)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn9438(m, o)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cX != 0 {
		goto M
	}
	aX = d
N:
	Fn9438(m, aX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn9438(m, k)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = Fn9485(m, aY&-8+24)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aZ = i + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if c3 == 1 {
		goto O
	}
	if n != 0 {
		goto P
	}
f:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Z = c8
g:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Z+16))) = uint8(c9)
	Fn9438(m, A)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
i:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if a8&1 != 0 {
		goto k
	}
	goto j
l:
	Fn9533(m, 3, 8541851, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
m:
	Fn9533(m, 4, 9211844, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
n:
	Fn9533(m, 5, 9211118, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
o:
	ab = Fn9493(m, 1, q+aa)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 1
	ad = q - ab&(q-ac)
	ae = ab + ad
	*(*uint8)(unsafe.Add(a, uint32(ae-ac))) = uint8(ad)
	d = ae
	goto p
q:
	base.MemoryFill(m, e, int32(0), ag)
	goto r
s:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[bv].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bx].(func(*base.Module, int32, int32, int32))(m, d, af, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[bz].(func(*base.Module, int32, int32))(m, e, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
t:
	I = ai
Q:
	l = I + e
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	t = 54
	bC = bB ^ t
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bC)
	aj = l + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bE = bD ^ t
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bE)
	ak = l + 2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bG = bF ^ t
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bG)
	al = l + 3
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bI = bH ^ t
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bI)
	J = I + 4
	if s&-4 != J {
		I = J
		goto Q
	}
	if ah == 0 {
		goto w
	}
	am = J
	goto u
x:
	w = ar
R:
	x = w + h
	y = w + e
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 106
	bM = bL ^ z
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bM)
	as = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(y+as))))
	bO = bN ^ z
	*(*uint8)(unsafe.Add(a, uint32(x+as))) = uint8(bO)
	at = 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(y+at))))
	bQ = bP ^ z
	*(*uint8)(unsafe.Add(a, uint32(x+at))) = uint8(bQ)
	au = 3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(y+au))))
	bS = bR ^ z
	*(*uint8)(unsafe.Add(a, uint32(x+au))) = uint8(bS)
	K = w + 4
	if v&-4 != K {
		w = K
		goto R
	}
	if aq == 0 {
		goto c
	}
	L = K
	goto y
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	if ax&1 != 0 {
		n = R
		goto e
	}
	ay = R << 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	S = ay
	goto B
C:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	base.MemoryCopy(m, o, bY, aE)
	goto D
E:
	g = 1
S:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = 8
	*(*int32)(unsafe.Add(a, uint32(o+aF))) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(aG)%32)) ^ base.I32_rotr(g, aG)
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[bZ].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[b2].(func(*base.Module, int32, int32, int32))(m, d, e, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[b4].(func(*base.Module, int32, int32, int32))(m, d, o, aF+4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[b6].(func(*base.Module, int32, int32))(m, f, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[b9].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cc].(func(*base.Module, int32, int32, int32))(m, d, h, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[ce].(func(*base.Module, int32, int32, int32))(m, d, f, b8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[cg].(func(*base.Module, int32, int32))(m, f, d)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aH != 0 {
		goto T
	}
U:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 2 <= ci {
		goto V
	}
W:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if X != 0 {
		goto X
	}
Y:
	if g < aD {
		g = g + 1
		goto S
	}
	goto F
T:
	base.MemoryCopy(m, k, f, aH)
	goto U
V:
	aI = 1
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[ck].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cn].(func(*base.Module, int32, int32, int32))(m, d, e, cm)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cp].(func(*base.Module, int32, int32, int32))(m, d, f, cj)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[cr].(func(*base.Module, int32, int32))(m, f, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[cu].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cx].(func(*base.Module, int32, int32, int32))(m, d, h, cw)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cz].(func(*base.Module, int32, int32, int32))(m, d, f, ct)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[cB].(func(*base.Module, int32, int32))(m, f, d)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if B == 0 {
		goto h
	}
	aJ = B & 3
	aK = 0
	if 4 <= uint32(B) {
		goto aa
	}
	U = aK
ab:
	E = U + k
	V = U + f
	aR = aJ
ac:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cR = cP ^ cQ
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cR)
	W = 1
	aS = aR - W
	if aS != 0 {
		E = E + W
		V = V + W
		aR = aS
		goto ac
	}
h:
	aT = aI + 1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT < cS {
		aI = aT
		goto Z
	}
	goto W
aa:
	C = aK
ad:
	p = C + k
	D = C + f
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cF = cD ^ cE
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cF)
	aL = 1
	aM = p + aL
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(D+aL))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cI = cG ^ cH
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cI)
	aN = 2
	aO = p + aN
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+aN))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cL = cJ ^ cK
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cL)
	aP = 3
	aQ = p + aP
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(D+aP))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cO = cM ^ cN
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cO)
	T = C + 4
	if B&-4 != T {
		C = T
		goto ad
	}
	if aJ == 0 {
		goto h
	}
	U = T
	goto ab
X:
	base.MemoryCopy(m, A+X*(g-1), k, X)
	goto Y
G:
	base.MemoryFill(m, e, int32(0), aU)
	goto H
I:
	base.MemoryFill(m, h, int32(0), aV)
	goto J
K:
	base.MemoryFill(m, o, int32(0), aW)
	goto L
M:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	aX = d - cY
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, aZ, A, F)
	Z = F
	goto g
P:
	G = aZ
	H = A
	a0 = n
ae:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c4)>>4))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(c5)
	Y = 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6&15)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(G+Y))) = uint8(c7)
	a1 = a0 - Y
	if a1 != 0 {
		G = G + 2
		H = H + Y
		a0 = a1
		goto ae
	}
	goto f
	goto f
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var y, C, v, w, k, b, j, h, z, d, Q, D, R, S, a, p int32
	var q, T, E, F, G, H, I, J, K, l, n, U, L, N, O, e int32
	var x, P, A, B, i, s, t, u, V, W, X, Y, Z, f, g, r int32
	var o int32
	y = *(*int32)(unsafe.Add(c, uint32(l0)))
	C = *(*int32)(unsafe.Add(c, uint32(l1)))
	v = y + C
	if C == 0 {
		goto y
	}
	w = l2 + l3<<2
	k = y
	b = l2
z:
	j = k + 1
	h = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if base.B2i32(129 <= uint32(h))&base.B2i32(h != 160) == 0 {
		goto A
	}
	if uint32((h+95)&255) <= 62 {
		goto B
	}
	if uint32(h) <= 237 {
		goto C
	}
	switch h - 253 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		O = j
	}
G:
	*(*int32)(unsafe.Add(c, uint32(b))) = -1
	e = O
a:
	f = e
	g = b + 4
b:
	if uint32(v) <= uint32(f) {
		r = g
		o = f
		goto f
	}
	if uint32(g) < uint32(w) {
		k = f
		b = g
		goto z
	}
	r = g
	o = f
f:
	*(*int32)(unsafe.Add(c, uint32(l0))) = o
	*(*int32)(unsafe.Add(c, uint32(l1))) = v - o
	return (r - l2) >> 2
y:
	r = l2
	o = y
	goto f
A:
	z = b + 4
	if h != 128 {
		goto H
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = 92
	f = j
	g = z
	goto b
I:
	*(*int32)(unsafe.Add(c, uint32(b))) = h
	f = j
	g = z
	goto b
H:
	if h != 92 {
		goto I
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = 165
	f = j
	g = z
	goto b
g:
	if (w-b)>>2 < s {
		goto J
	}
	V = int32(*(*uint16)(unsafe.Add(c, uint32(i)+2)))
	*(*int32)(unsafe.Add(c, uint32(b))) = V
	W = int32(*(*uint16)(unsafe.Add(c, uint32(i)+4)))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = W
	X = int32(*(*uint16)(unsafe.Add(c, uint32(i)+6)))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = X
	if u != 0 {
		f = d
		g = b + 12
		goto b
	}
	Y = int32(*(*uint16)(unsafe.Add(c, uint32(i)+8)))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = Y
	if t != 0 {
		f = d
		g = b + 16
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(c, uint32(i)+10)))
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = Z
	f = d
	g = b + 20
	goto b
K:
	i = 22483388
	s = F
	t = G
	u = H
	goto g
j:
	i = B
	s = 3
	t = 0
	u = 1
	goto g
u:
	B = 22483400
	goto j
v:
	B = 22483412
	goto j
k:
	i = A
	s = 4
	t = 1
	u = 0
	goto g
l:
	A = 22483436
	goto k
m:
	A = 22483448
	goto k
n:
	A = 22483460
	goto k
i:
	P = 0
	i = x
	s = 5
	t = P
	u = P
	goto g
o:
	x = 22483472
	goto i
p:
	x = 22483484
	goto i
q:
	x = 22483496
	goto i
r:
	x = 22483508
	goto i
s:
	B = 22483424
	goto j
B:
	*(*int32)(unsafe.Add(c, uint32(b))) = h + 65216
	e = j
	goto a
d:
	U = *(*int32)(unsafe.Add(c, uint32(n<<2)+uint32(_consts[12])))
	L = 1
	N = int32(*(*uint16)(unsafe.Add(c, uint32(U+l<<(uint(L)%32)+a<<(uint(L)%32)))))
	if N == 0 {
		O = d
		goto G
	}
	if w-b < 5 {
		goto L
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = N
	if uint32(a-1086) <= 3 {
		goto M
	}
	switch a - 945 {
	case 0, 6:
		goto N
	default:
	}
	if base.B2i32(a != 1220)&base.B2i32(a&16382 != 1208) == 0 {
		goto O
	}
	switch a - 7897 {
	case 0, 1, 15, 26, 28, 29, 30, 31, 32, 33, 34, 44, 45, 63:
		goto P
	default:
	}
	if uint32(a) < 8178 {
		e = d
		goto a
	}
P:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 63614
	f = d
	g = b + 8
	goto b
C:
	if j == v {
		goto Q
	}
	d = k + 2
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(k)+1)))
	D = 1
	R = int32(*(*uint16)(unsafe.Add(c, uint32(Q<<(uint(D)%32))+uint32(_consts[13]))))
	S = int32(*(*uint16)(unsafe.Add(c, uint32(h<<(uint(D)%32))+uint32(_consts[14]))))
	a = R + S
	if uint32(a) <= 137 {
		goto R
	}
	if 179 < uint32(a-752) {
		goto w
	}
	if uint32(a) < 772 {
		goto S
	}
	if uint32(a) < 782 {
		goto c
	}
	if uint32(a) < 802 {
		goto T
	}
	if uint32(a) < 812 {
		goto c
	}
	if uint32(a) < 821 {
		goto U
	}
	if uint32(a) < 833 {
		goto w
	}
	if uint32(a) < 842 {
		goto V
	}
	if uint32(a) < 846 {
		goto c
	}
	if uint32(a) < 858 {
		goto W
	}
	if uint32(a) < 866 {
		goto X
	}
	if uint32(a) < 878 {
		goto Y
	}
	if uint32(a) < 906 {
		goto Z
	}
	p = 22483364
	q = -906
h:
	T = int32(*(*uint16)(unsafe.Add(c, uint32(p)+4)))
	*(*int32)(unsafe.Add(c, uint32(b))) = T + (a + q)
	e = d
	goto a
Q:
	*(*int32)(unsafe.Add(c, uint32(b))) = -1
	r = b + 4
	o = v
	goto f
x:
	*(*int32)(unsafe.Add(c, uint32(b))) = K
	e = d
	goto a
c:
	I = int32(*(*uint16)(unsafe.Add(c, uint32(a<<1)+uint32(_consts[15]))))
	if I != 0 {
		goto aa
	}
	J = -1
ab:
	K = J
	goto x
R:
	switch a - 28 {
	case 0:
		goto ac
	case 1, 2, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		goto c
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 32:
		goto ag
	case 52:
		goto ah
	case 53:
		goto ai
	default:
	}
	if a != 137 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = 172
	e = d
	goto a
ai:
	*(*int32)(unsafe.Add(c, uint32(b))) = 163
	e = d
	goto a
ah:
	*(*int32)(unsafe.Add(c, uint32(b))) = 162
	e = d
	goto a
ag:
	*(*int32)(unsafe.Add(c, uint32(b))) = 8722
	e = d
	goto a
af:
	*(*int32)(unsafe.Add(c, uint32(b))) = 8214
	e = d
	goto a
ae:
	*(*int32)(unsafe.Add(c, uint32(b))) = 12316
	e = d
	goto a
ad:
	*(*int32)(unsafe.Add(c, uint32(b))) = 65340
	e = d
	goto a
ac:
	*(*int32)(unsafe.Add(c, uint32(b))) = 8212
	e = d
	goto a
e:
	if 7417 < uint32(a-940) {
		goto t
	}
	if uint32(a) <= 969 {
		goto aj
	}
	if uint32(a) < 1030 {
		goto c
	}
	if uint32(a) < 1057 {
		goto ak
	}
	if uint32(a) < 1074 {
		goto c
	}
	if uint32(a) < 1090 {
		goto al
	}
	if uint32(a) < 1128 {
		goto c
	}
	if uint32(a) < 1153 {
		goto am
	}
	if uint32(a) < 1208 {
		goto c
	}
	if uint32(a) < 1257 {
		goto an
	}
	if uint32(a) < 1292 {
		goto c
	}
	if uint32(a) < 1362 {
		goto ao
	}
	if uint32(a) < 7897 {
		goto t
	}
	if uint32(a) < 7961 {
		goto ap
	}
	if uint32(a) <= 8177 {
		goto t
	}
	l = -8178
	n = 7
	goto d
aq:
	if a == 969 {
		goto K
	}
	goto e
Z:
	if a <= 1032 {
		goto ar
	}
	switch a - 1314 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if a == 1033 {
		goto l
	}
	if a == 1081 {
		goto s
	}
	goto e
X:
	if a <= 1032 {
		goto as
	}
	switch a - 1314 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if a == 1033 {
		goto l
	}
	if a != 1081 {
		goto e
	}
	goto s
w:
	E = a - 832
	if 483 < uint32(E) {
		goto e
	}
	if a <= 1032 {
		goto at
	}
	switch a - 1314 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if a == 1033 {
		goto l
	}
	if a == 1081 {
		goto s
	}
	goto e
S:
	p = 22483328
	q = -752
	goto h
T:
	p = 22483334
	q = -782
	goto h
U:
	p = 22483340
	q = -812
	goto h
V:
	p = 22483346
	q = -833
	goto h
W:
	p = 22483352
	q = -846
	goto h
Y:
	p = 22483358
	q = -866
	goto h
at:
	F = 3
	G = 0
	H = 1
	switch E {
	case 0:
		i = 22483376
		s = F
		t = G
		u = H
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45:
		goto e
	case 26:
		goto o
	case 27:
		goto m
	case 28:
		goto u
	case 46:
		goto p
	case 47:
		goto n
	case 48:
		goto v
	default:
		goto aq
	}
as:
	switch a - 858 {
	case 0:
		goto o
	case 1:
		goto m
	case 2:
		goto u
	default:
		goto e
	case 20:
		goto p
	case 21:
		goto n
	case 22:
		i = 22483412
		s = 3
		t = 0
		u = 1
		goto g
	}
ar:
	switch a - 858 {
	case 0:
		goto o
	case 1:
		goto m
	default:
		goto e
	case 20:
		goto p
	case 21:
		goto n
	case 22:
		goto v
	}
t:
	if 7807 < uint32(a) {
		K = -1
		goto x
	}
	goto c
aj:
	l = -940
	n = 0
	goto d
ak:
	l = -1030
	n = 1
	goto d
al:
	l = -1074
	n = 2
	goto d
am:
	l = -1128
	n = 3
	goto d
an:
	l = -1208
	n = 4
	goto d
ao:
	l = -1292
	n = 5
	goto d
ap:
	l = -7897
	n = 6
	goto d
aa:
	J = I
	goto ab
F:
	if w-b < 5 {
		goto au
	}
	*(*int64)(unsafe.Add(c, uint32(b))) = 273224344543270
	f = j
	g = b + 8
	goto b
E:
	*(*int32)(unsafe.Add(c, uint32(b))) = 8482
	e = j
	goto a
D:
	*(*int32)(unsafe.Add(c, uint32(b))) = 169
	e = j
	goto a
au:
	r = b
	o = k
	goto f
L:
	r = b
	o = k
	goto f
M:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 63610
	f = d
	g = b + 8
	goto b
N:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 63615
	f = d
	g = b + 8
	goto b
O:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8413
	f = d
	g = b + 8
	goto b
J:
	r = b
	o = k
	goto f
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	B = Fn9502(m, ad, ae, ai, 17)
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
	Fn3932(m, a, 2763, d)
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
	W = Fn9502(m, aw, ax, aB, 17)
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
	bl = int32(*(*uint16)(unsafe.Add(b, uint32(R&2147483646<<(uint(at)%32))+uint32(_consts[16]))))
	if uint32(a) < uint32(bl) {
		goto P
	}
	bm = int32(*(*uint16)(unsafe.Add(b, uint32(R<<1|2)+uint32(_consts[16]))))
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
	as = int32(*(*uint16)(unsafe.Add(b, uint32(ar&-2)+uint32(_consts[17]))))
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
	bj = int32(*(*uint16)(unsafe.Add(b, uint32(G)+uint32(_consts[18]))))
	g = bj + (a - ap)
	goto b
X:
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(an<<1)+uint32(_consts[19]))))
	c = bi
	goto a
Y:
	bh = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[20]))))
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
		a9 = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[21]))))
		g = a9
		goto b
	}
	c = 41699
	goto a
r:
	ba = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[22]))))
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
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[23]))))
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
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[24]))))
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
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[25]))))
	g = bd
	goto b
w:
	be = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[25]))))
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
	bf = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[26]))))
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
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(G)+uint32(_consts[27]))))
	if uint32(a) < uint32(ap) {
		goto aj
	}
	bg = int32(*(*uint16)(unsafe.Add(b, uint32(G)+uint32(_consts[28]))))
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
	bk = int32(*(*uint16)(unsafe.Add(b, uint32(L<<1)+uint32(_consts[29]))))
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
	bn = int32(*(*uint16)(unsafe.Add(b, uint32(v<<1)+uint32(_consts[30]))))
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
	Y = Fn9502(m, aE, aF, aJ, 17)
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
	ab = Fn9502(m, aW, aX, a1, 17)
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
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[31])) = l0
	if l1 == aX {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 320
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, _consts[32]))
	fD = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if uint32(fD) <= uint32(aY) {
		goto P
	}
Q:
	cg = Fn4238(m, aY)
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
	fH = Fn4223(m, aZ, fG+17)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, _consts[31]))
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
	dC = *(*int32)(unsafe.Add(a, _consts[31]))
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
	e5 = *(*int32)(unsafe.Add(a, _consts[31]))
	ie = *(*int32)(unsafe.Add(a, uint32(e5)+288))
	*(*int32)(unsafe.Add(a, uint32(e5)+288)) = ie + (k*24+aR<<2+4)&-8
e:
	if k != 0 {
		goto ad
	}
ae:
	Fn4204(m, l0+4)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[31]))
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
	*(*int32)(unsafe.Add(a, _consts[31])) = fx
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(fx)
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	return jr
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 320
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(fy)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	fA = Fn4223(m, cd, fz+17)
	a = m.M
	fB = m.ExcPending
	if fB == 0 {
		ce = *(*int32)(unsafe.Add(a, _consts[31]))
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
	cP = *(*int32)(unsafe.Add(a, _consts[33]))
	if cP == 0 {
		bf = e
		goto t
	}
	U = *(*int32)(unsafe.Add(a, _consts[34]))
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
	dq = *(*int32)(unsafe.Add(a, _consts[33]))
	if dq == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[34]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[33]))
	if cn == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	aD = 12
	Z = n + aD
	bg = *(*int32)(unsafe.Add(a, _consts[33]))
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
	dy = *(*int32)(unsafe.Add(a, _consts[31]))
	gO = *(*int32)(unsafe.Add(a, uint32(dy)+288))
	dz = 4
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(dy)+288)) = gO + (d<<(uint(dz)%32)|dz-gP<<2)&-8
	G = d
	goto d
r:
	dD = *(*int32)(unsafe.Add(a, _consts[31]))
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
	gU = *(*int32)(unsafe.Add(a, _consts[31]))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+264)))
	if gV == 1 {
		goto bE
	}
	dG = *(*int32)(unsafe.Add(a, _consts[32]))
	g0 = *(*int32)(unsafe.Add(a, uint32(dG)+128))
	if uint32(g0) <= uint32(af) {
		goto bF
	}
bG:
	dH = Fn4238(m, af)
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
	g4 = Fn4223(m, bs, g3+17)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, _consts[31]))
	g6 = *(*int32)(unsafe.Add(a, uint32(dI)+288))
	*(*int32)(unsafe.Add(a, uint32(dI)+288)) = g4 + g6
j:
	g7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn4199(m, g7)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto bD
bE:
	gW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gX = Fn4223(m, af, gW+17)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ei = *(*int32)(unsafe.Add(a, _consts[33]))
	if ei == 0 {
		bI = f
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, _consts[34]))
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
	eT = *(*int32)(unsafe.Add(a, _consts[33]))
	if eT == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[34]))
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
	dQ = *(*int32)(unsafe.Add(a, _consts[33]))
	if dQ == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, _consts[34]))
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
	q = *(*int32)(unsafe.Add(a, _consts[34]))
	aM = 12
	ao = q + aM
	bJ = *(*int32)(unsafe.Add(a, _consts[33]))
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
	e1 = *(*int32)(unsafe.Add(a, _consts[31]))
	ic = *(*int32)(unsafe.Add(a, uint32(e1)+288))
	e2 = 4
	id = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(e1)+288)) = ic + (k<<(uint(e2)%32)|e2-id<<2)&-8
	goto e
s:
	e6 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ij = *(*int32)(unsafe.Add(a, _consts[31]))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+264)))
	if ik == 1 {
		goto c1
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[32]))
	ip = *(*int32)(unsafe.Add(a, uint32(e9)+128))
	if uint32(ip) <= uint32(au) {
		goto c2
	}
c3:
	fa = Fn4238(m, au)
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
	it = Fn4223(m, bV, is+17)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, _consts[31]))
	iv = *(*int32)(unsafe.Add(a, uint32(fb)+288))
	*(*int32)(unsafe.Add(a, uint32(fb)+288)) = it + iv
n:
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	fc = Fn11325(m, 25543944, base.I32_rotl(aS, int32(29)))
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
	Fn4231(m, aS, aS)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, _consts[31]))
	iy = *(*int32)(unsafe.Add(a, uint32(fe)+288))
	*(*int32)(unsafe.Add(a, uint32(fe)+288)) = iy + 160
	Fn4204(m, aS)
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
	im = Fn4223(m, au, il+17)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	iF = Fn4223(m, fk, iE+17)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, _consts[31]))
	iH = *(*int32)(unsafe.Add(a, uint32(fl)+288))
	*(*int32)(unsafe.Add(a, uint32(fl)+288)) = iF + iH
	iI = *(*int32)(unsafe.Add(a, uint32(aU)))
	fm = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	iK = Fn4223(m, fm, iJ+17)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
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
	fq = *(*int32)(unsafe.Add(a, _consts[32]))
	iT = *(*int32)(unsafe.Add(a, uint32(fq)+128))
	if uint32(iT) <= uint32(av) {
		goto da
	}
db:
	fr = Fn4238(m, av)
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
	iY = Fn4223(m, b3, iX+17)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	fs = *(*int32)(unsafe.Add(a, _consts[32]))
	i6 = *(*int32)(unsafe.Add(a, uint32(fs)+128))
	if uint32(i6) <= uint32(ax) {
		goto de
	}
df:
	ft = Fn4238(m, ax)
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
	jb = Fn4223(m, b7, ja+17)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	fu = *(*int32)(unsafe.Add(a, _consts[32]))
	jj = *(*int32)(unsafe.Add(a, uint32(fu)+128))
	if uint32(jj) <= uint32(az) {
		goto di
	}
dj:
	fv = Fn4238(m, az)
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
	jo = Fn4223(m, cb, jn+17)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[31]))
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
	iQ = Fn4223(m, av, iP+17)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	iW = *(*int32)(unsafe.Add(a, _consts[31]))
	aw = iW
	goto o
dd:
	i2 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	i3 = Fn4223(m, ax, i2+17)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	i9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ay = i9
	goto p
dh:
	jf = *(*int32)(unsafe.Add(a, uint32(az)+12))
	jg = Fn4223(m, az, jf+17)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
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
	jm = *(*int32)(unsafe.Add(a, _consts[31]))
	aW = jm
	goto q
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	b4 = Fn4367(m, l0, l3, l4)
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
	cx = Fn11253(m)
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
	Fn4368(m, l0, l5, ai, 0)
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
	Fn4368(m, l0, l1, ae, 0)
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
	Fn4368(m, l0, l5, be, 0)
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
	Fn11638(m, l5)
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
	aI = *(*int32)(unsafe.Add(a, _consts[35]))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	v = Fn9485(m, (b7-int32(uint32(b8^-1)>>30)&1)<<4+56)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = l0
	I = v + 8
	ca = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn11593(m, I, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[35]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn11873(m, 9210886, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	l = c
	goto b
W:
	Fn11873(m, 8418547, 0)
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
	Fn11796(m, l1)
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
	cW = Fn9569(m, l1, o)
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
	cZ = Fn4369(m, bk, F, cY)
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
	cR = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn9571(m, l1)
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
	cP = Fn9488(m, 16, cO, bh)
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
	Fn4326(m, cG, l0, 9209277, 8930274)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
H:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cv = Fn11256(m, cu)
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
	Fn4368(m, l0, b+16, bf, bf)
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
	cE = *(*int32)(unsafe.Add(a, _consts[37]))
	if ah != 0 {
		goto ar
	}
	bg = cE
as:
	Fn11796(m, b+16)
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
	cC = Fn10037(m, cB)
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
	Fn4326(m, cI, l0, 9209277, 9223441)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto d
am:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4326(m, cM, l0, 9209277, 8930636)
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
	Fn4326(m, cU, l0, 9209277, 8513389)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto d
J:
	Fn11638(m, l5)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto K
at:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4326(m, eg, l0, 9209277, 8513389)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto l
L:
	Fn4368(m, l0, b+16, G, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c5 == 6 {
		goto au
	}
	bp = 9355702
	bq = 0
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+268))
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, z, bp, bq, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn11796(m, b+16)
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
	Fn4368(m, l0, b+16, R, 0)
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
	do = Fn11302(m, bB, dn, b+16)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = Fn11296(m, ds, R, b+16)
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
	dY = Fn11285(m, br, d, b+16)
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
	Fn9644(m, z, dU, d, b+16)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn11796(m, b+16)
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
	dS = Fn11301(m, dR, b+16)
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
	dC = Fn27942(m, X+16, d+16, bQ)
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
	dP = Fn11285(m, dO, d, b+16)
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
	di = Fn11302(m, br, dh, b+16)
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
	dq = Fn11285(m, bB, d, b+16)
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
	dx = Fn11765(m, d)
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
	dM = Fn11301(m, bT, b+16)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	h = e
	k = bU
	goto c
a1:
	aE = Fn11253(m)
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
	dI = Fn11301(m, aE, b)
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
	Z = Fn9469(m)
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
	Fn10032(m, aG, d9, ea, l1, Y, A, bZ, bZ)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if Y != 0 {
		goto a3
	}
x:
	Fn9438(m, A)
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
	d2 = Fn4369(m, bX, aj, d1)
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
	Fn11796(m, aH)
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
func Fn4854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, ax, b, c, ay, s, az, aA, aB, aC, aD, E, F, t, u, G int32
	var aE, H, aF, I, v, J, w, aG, aH, aI, K, aJ, d, aK, aL, aM int32
	var aN, aO, L, aP, h, aQ, x, aR, N, aS, aT, aU, aV, aW, O, aX int32
	var aY, aZ, a0, a1, P, Q, a2, R, a3, a4, l, S, T, U, V, y int32
	var a5, a6, z, a7, W, a8, n, a9, X, ba, i, bb, bc, bd, Y, Z int32
	var aa, be, A, ab, bf, o, ac, ad, bg, ae, bh, bi, af, bj, bk, bl int32
	var bm, bn, bo, B, ag, bp, bq, C, e, br, bs, bt, ah, bu, ai, bv int32
	var bw, bx, by, p, bz, bA, bB, bC, bD, aj, ak, al, bE, bF, bG, am int32
	var f, bH, bI, an, bJ, bK, q, bL, bM, bN, bO, bP, r, bQ, bR, bS int32
	var ao, bT, bU, bV, ap, bW, bX, bY, bZ, b0, b1, b2, b3, aq, ar, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, as, ch, D, j int32
	var ci, cj, ck, cl, cm, at, au, cn, co, av, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, g int32
	var aw, cB, cC, cD, cE, cF int64
	_ = aQ
	k = 0
	ax = m.G0
	b = ax - 176
	m.G0 = b
	c = Fn4853(m, l0, l5, l1, l2, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		g = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aA != 0 {
		goto r
	}
j:
	Fn7980(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9217(m, l0, l5, l3, 61, 9278729, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = k
b:
	m.G0 = b + 176
	return g
a:
	return 0
r:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aD == 4 {
		goto s
	}
t:
	Fn7980(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1
	Fn9217(m, l0, l5, l3, 44, 9278550, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = k
	goto b
u:
	Fn4829(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d = Fn9495(m, K+17, aJ-1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch aL - 114 {
	case 0:
		goto v
	default:
	case 5:
		goto k
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = l3 & 128
	if ag == 0 {
		goto l
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bp != 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = 0
	e = Fn4877(m, B+16, bq, C, C, C)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	if ah&96 != 0 {
		goto y
	}
	if ah&256 != 0 {
		goto z
	}
	aj = e + 180
A:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		am = ak
		goto m
	}
	al = Fn4872(m, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if al != 0 {
		am = al
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	Fn9217(m, l0, l5, l3, 21, 9283466, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
h:
	Fn9438(m, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = 0
	goto b
s:
	E = s + 16
	F = 8620901
	if E == F {
		goto B
	}
	t = E
	u = F
	G = 4
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[38]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[38]))))
	if H == I {
		goto D
	}
	w = H - I
n:
	if w == 0 {
		goto u
	}
	goto t
B:
	w = 0
	goto n
E:
	w = 0
	goto n
D:
	v = 1
	J = G - v
	if J != 0 {
		t = t + v
		u = u + v
		G = J
		goto C
	}
	goto E
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = Fn27955(m, d)
	a = m.M
	L = 0
	aP = m.G0
	h = aP - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	aw = 1000000000
	aQ = Fn27713(m, L, aw, h+8)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cC = base.I64_div_u_s(cB, aw)
	m.G0 = h + 16
	x = Fn4886(m, aN, d, aO, l2, L, b+168, base.I32_wrap_i64(cC))
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	if x == 0 {
		goto F
	}
	O = Fn9228(m, 22784568, x, 0, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l5 == 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if a0 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	P = Fn11250(m, a1, 8620901, 4)
	a = m.M
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a3 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if a4 != 0 {
		goto c
	}
	l = Fn11250(m, Q, 8510128, 8)
	a = m.M
	if l == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S == 12 {
		goto G
	}
	V = S
	y = l
H:
	if V != 4 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a5&-61441 != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	z = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	W = a7 & -61441
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = W
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a8 | W
c:
	n = Fn11250(m, Q, 8994915, 8)
	a = m.M
	if n == 0 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a9 == 12 {
		goto I
	}
	i = n
J:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	Fn4812(m, bc+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Y&65280 == 0 {
		o = i
		goto o
	}
	if Y&255 == 10 {
		goto K
	}
	A = i
L:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
	o = A
o:
	cD = *(*int64)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = cD
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+228)))
	bi = bh | 2
	*(*uint16)(unsafe.Add(a, uint32(ae)+228)) = uint16(bi)
d:
	if l4 == 0 {
		g = O
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	bn = Fn11845(m, 4096, 9030753, b+144)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn
	g = O
	goto b
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if aM != 43 {
		goto w
	}
	goto k
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if N != 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	Fn9217(m, l0, l5, l3, 22, 9283283, b+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	Fn9217(m, l0, l5, l3, 22, 8580213, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9438(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto h
G:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if U == 0 {
		goto c
	}
	V = U
	y = T
	goto H
I:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if ba == 0 {
		goto d
	}
	i = X
	goto J
K:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = Z + 8
	be = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if be == 0 {
		o = aa
		goto o
	}
	A = aa
	goto L
p:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cx = Fn9228(m, 22784568, cw, 0, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	g = cx
	goto b
e:
	Fn9438(m, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto p
N:
	Fn7980(m, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+106)))
	if b4&1 != 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	b6 = Fn4838(m, aq, b5, b+168, 2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	Fn9217(m, l0, l5, l3, 68, 8580213, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9438(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4816(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	g = 0
	goto b
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ap != 0 {
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn9217(m, l0, l5, l3, 16, 9283238, b+48)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
P:
	Fn9438(m, d)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	g = k
	goto b
l:
	bS = Fn27955(m, d)
	a = m.M
	ao = 0
	bT = Fn4878(m, b+172, B, d, bS, 8622652, ao, b+168, ao)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == -1 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bV != 0 {
		goto N
	}
	goto f
x:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	Fn9217(m, l0, l5, l3, 71, 8778926, b+80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto h
y:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = 0
	bv = Fn4878(m, b+172, bu, 8629342, 14, 8622652, ai, b+168, ai)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == -1 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bx == 0 {
		goto f
	}
	Fn9438(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if l4 != 0 {
		goto Q
	}
R:
	Fn7980(m, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto p
Q:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bz&64 == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	goto R
S:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
	goto T
m:
	f = Fn9493(m, 1, 112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bI
	an = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+106)))
	bK = bJ | 33
	*(*uint16)(unsafe.Add(a, uint32(f)+106)) = uint16(bK)
	q = Fn9493(m, 1, 20)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if bM&1 == 0 {
		goto U
	}
V:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bO + 1
	Fn7980(m, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if l4 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bQ&64 == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto e
z:
	bC = *(*int32)(unsafe.Add(a, _consts[40]))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+224))
	aj = bC + bD*12
	goto A
U:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = bN + 1
	goto V
W:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bR + 1
	goto X
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn9217(m, l0, l5, l3, 16, 8580213, b - -64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9438(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto P
q:
	if ag == 0 {
		goto g
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if cf&1 != 0 {
		goto g
	}
	cg = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(cg)
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ch = *(*int32)(unsafe.Add(a, uint32(as)+16))
	D = *(*int32)(unsafe.Add(a, uint32(ch)+48))
	j = D + 16
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+228)))
	if cj&96 == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ck != 14 {
		goto i
	}
	cE = *(*int64)(unsafe.Add(a, uint32(j)))
	cF = *(*int64)(unsafe.Add(a, uint32(D+22)))
	if cE^8391102699028377646|(cF^8099847274348508275) != 0 {
		goto i
	}
	cl = 0
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(cl)
g:
	if l4 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cp = *(*int32)(unsafe.Add(a, uint32(av)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(av)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	ct = Fn11845(m, 4096, 9030753, b+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ct
	goto e
i:
	cm = Fn27955(m, j)
	a = m.M
	at = Fn27943(m, j, 47, cm+1)
	a = m.M
	if at == 0 {
		*(*int64)(unsafe.Add(a, _consts[42])) = 0
		goto g
	}
	au = at - j
	*(*int32)(unsafe.Add(a, _consts[43])) = au
	cn = Fn9495(m, j, au)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = cn
	goto g
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	a4 = Fn9542(m, I, a3)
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
	Fn9525(m, P, N, 0, O, L)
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
	Fn5440(m, b+-16, cJ+2, 9076566, 4)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn5481(m, b+-16, J, l1, l4)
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
	Fn5441(m, b+-16, 9112379, 3)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn5478(m, b+-16, z, l1)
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
	Fn9438(m, t)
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
	cn = 9049380
	if cm == cn {
		goto ar
	}
	aT = cm
	aU = cn
	co = 10
as:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[38]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[38]))))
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
	Fn8924(m, ct, 2, 8854128, ct)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	a1 = -1
	goto j
z:
	Fn9524(m, 2, 3)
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
	bq = 9100144
	if ab == bq {
		goto ay
	}
	ac = ab
	ad = bq
	br = 9
az:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[38]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[38]))))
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
	be = 9100151
	if Q == be {
		goto aC
	}
	R = Q
	S = be
	bf = 2
aD:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[38]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[38]))))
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
	Fn8924(m, 0, 2, 8960102, r)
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
	bD = 9049380
	if bC == bD {
		goto aK
	}
	am = bC
	an = bD
	bE = 10
aL:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[38]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[38]))))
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
	dm = Fn11659(m, n)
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
	Fn8924(m, 0, 2, 8960102, b+-48)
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
	dd = Fn11646(m, n)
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
	bl = 9058598
	if bk == bl {
		goto aR
	}
	W = bk
	X = bl
	bm = 6
aS:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[38]))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[38]))))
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
	bw = 9022587
	if ah == bw {
		goto aX
	}
	ai = ah
	aj = bw
	bx = 5
aY:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[38]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[38]))))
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
	Fn8924(m, 0, 2, 8960102, b+-32)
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
	bM = 9191721
	if bL == bM {
		goto a2
	}
	ar = bL
	as = bM
	bN = 4
a3:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[38]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[38]))))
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
	bT = 9045420
	if bS == bT {
		goto a7
	}
	ax = bS
	ay = bT
	bU = 6
a8:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[38]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[38]))))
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
	b0 = 9112379
	if bZ == b0 {
		goto bc
	}
	aD = bZ
	aE = b0
	b1 = 3
bd:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[38]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[38]))))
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
	b7 = 9125099
	if b6 == b7 {
		goto bj
	}
	aJ = b6
	aK = b7
	b8 = 8
bk:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[38]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+uint32(_consts[38]))))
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
	ce = 9089104
	if cd == ce {
		goto bn
	}
	aP = cd
	aQ = ce
	cf = 5
bo:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[38]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[38]))))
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
	Fn5441(m, b+-16, 9045420, 6)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(z)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+24))
	Fn5476(m, b+-16, d0)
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
	Fn5475(m, b+-16, cQ)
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
	Fn11865(m, 1, 9289645, 0)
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
	Fn5440(m, b+-16, cJ+dN+2, 9076566, 4)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn5481(m, b+-16, J, l1, l4)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto k
K:
	Fn5441(m, b+-16, 9191721, 4)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn5421(m, b+-16, dU)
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
	el = Fn11645(m, G)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cQ = el
	goto bx
L:
	Fn5441(m, b+-16, 9049380, 10)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto M
N:
	Fn5441(m, b+-16, 9022587, 5)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn5476(m, b+-16, y)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto O
P:
	Fn5441(m, b+-16, 9100151, 2)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn5476(m, b+-16, x)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto Q
R:
	Fn5441(m, b+-16, 9058598, 6)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn5479(m, b+-16, t)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto S
T:
	Fn5441(m, b+-16, 9100144, 9)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn5476(m, b+-16, w)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto U
V:
	Fn5441(m, b+-16, 9089104, 5)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto W
X:
	Fn5441(m, b+-16, 9125099, 8)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto Y
Z:
	Fn27978(m, t)
	a = m.M
	goto d
}
func Fn5610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, a3, b, a4, B, a5, d, a6, a7, a8, a9, ba, k, bb, bc, S int32
	var C, bd, t, l, be, bf, T, U, V, bg, D, bh, bi, bj, W, bk int32
	var bl, bm, X, bn, bo, bp, bq, br, bs, u, e, E, bt, v, bu, bv int32
	var F, bw, Y, bx, by, n, w, Z, G, aa, bz, x, ab, bA, ac, bB int32
	var bC, ad, bD, ae, af, ag, ah, bE, bF, bG, ai, bH, aj, ak, al, c int32
	var bI, o, bJ, am, bK, i, bL, bM, bN, an, ao, H, I, ap, bO, y int32
	var p, bP, bQ, aq, ar, as, bR, J, bS, bT, bU, bV, at, au, bW, bX int32
	var bY, bZ, av, b0, aw, b1, b2, b3, ax, K, L, f, b4, q, ay, b5 int32
	var b6, b7, az, b8, aA, b9, aB, aC, z, ca, cb, aD, N, g, r, cc int32
	var cd, aE, aF, aG, ce, O, cf, cg, ch, aH, aI, ci, aJ, cj, aK, ck int32
	var cl, aL, cm, cn, aM, co, aN, cp, cq, cr, cs, j, aO, ct, cu, cv int32
	var aP, cw, aQ, cx, aR, aS, A, cy, cz, aT, P, h, s, cA, cB, aU int32
	var aV, aW, cC, Q, cD, cE, cF, cG, aX, cH, aY, cI, cJ, aZ, cK, a0 int32
	var cL, cM, cN, a1, cO, a2, cP, cQ, cR, cS int32
	_, _, _, _, _ = bi, bU, bX, cg, cF
	R = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a4 == 8 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 128
	return
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a6 != 0 {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bp = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 120
	bq = Fn9561(m, bo, B, 9004321, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u = *(*int32)(unsafe.Add(a, uint32(bs)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if e == 0 {
		goto z
	}
	E = Fn9493(m, e, 4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	v = Fn9493(m, e, 4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Fn9493(m, bv, 4)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Y != 0 {
		goto A
	}
B:
	c = Fn11253(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	o = Fn9459(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1413826381
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if am < bK {
		goto C
	}
D:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	co = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = co - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11795(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
g:
	cr = Fn11253(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cr
	if 0 < e {
		goto E
	}
F:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = cH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto c
	}
	Fn11795(m, c)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
c:
	Fn9438(m, E)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn9438(m, v)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn9438(m, F)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
u:
	B = l0 + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(a5-8)))
	if d != 0 {
		goto w
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 88
	a9 = Fn9561(m, a7, B, 9226148, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto G
	}
	k = Fn11253(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < bc {
		goto H
	}
I:
	Fn5590(m, l0, l1, d, 9028205, 4, b+48, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	X = bm - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto b
	}
	Fn11795(m, k)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		goto b
	}
a:
	return
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	S = R
	C = 8
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	t = bd + C
	l = *(*int32)(unsafe.Add(a, uint32(t-8)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if be != 10 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if V&65280 == 0 {
		goto h
	}
	D = U
L:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bh + 1
h:
	bi = Fn11300(m, k, b+104)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	W = S + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W < bk {
		S = W
		C = C + 16
		goto J
	}
	goto I
K:
	bf = *(*int32)(unsafe.Add(a, uint32(t-4)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if T&65280 != 0 {
		D = l
		goto L
	}
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
M:
	a2 = 0
	Fn8924(m, a2, 1, 8535542, a2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto i
A:
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	by = *(*int32)(unsafe.Add(a, uint32(u)+16))
	n = by
	w = R
	Z = Y
N:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if G != 0 {
		goto O
	}
	ak = w
P:
	al = Z - 1
	if al != 0 {
		n = n + (bx<<1&8 ^ 24)
		w = ak
		Z = al
		goto N
	}
	goto B
O:
	if G == 10 {
		goto Q
	}
	x = n
	ab = G
R:
	switch ab&255 - 4 {
	case 0:
		goto S
	default:
		goto M
	case 2:
		goto T
	}
j:
	ag = w << 2
	ah = v + ag
	bE = Fn5626(m, d, ae, af, ah)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ag+E))) = x
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = F + bG<<2
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bH + aj
	ak = w + aj
	goto P
T:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	bD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ad + 16
	af = bD
	goto j
S:
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	ac = b + 48
	bB = Fn9111(m, ac, 40, 8961680, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ae = ac
	af = bB
	goto j
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	x = aa + 8
	ab = bz
	goto R
U:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if cJ == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cK - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
k:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		goto V
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
C:
	i = 0
W:
	bL = *(*int32)(unsafe.Add(a, uint32(F+i<<2)))
	if bL == 0 {
		goto d
	}
	bM = Fn11253(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	an = 0
	ao = base.B2i32(e <= an)
	if ao == an {
		goto X
	}
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = Fn10029(m, bW+i<<4, b+104, b+48, 1, b+88)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if bZ == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11795(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
m:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if b3 != 7 {
		goto U
	}
	if ao == 0 {
		goto Z
	}
aa:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if ci == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cj - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
d:
	aL = i + 1
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL < cm {
		i = aL
		goto W
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if cn == 0 {
		goto g
	}
	goto D
X:
	H = v
	I = E
	ap = e
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if i == bO {
		goto ac
	}
ad:
	at = 4
	au = ap - 1
	if au != 0 {
		H = H + at
		I = I + at
		ap = au
		goto ab
	}
	goto Y
ac:
	y = *(*int32)(unsafe.Add(a, uint32(I)))
	p = *(*int32)(unsafe.Add(a, uint32(y)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bP != 10 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	if as&65280 == 0 {
		goto n
	}
	J = ar
af:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bS + 1
n:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bU = Fn11300(m, bT, b+48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	if aq&65280 != 0 {
		J = p
		goto af
	}
	goto n
Z:
	ax = 0
	K = v
	L = ax
	f = ax
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if i == b4 {
		goto ah
	}
	aH = f
ai:
	aI = L + 1
	if e != aI {
		K = K + 4
		L = aI
		f = aH
		goto ag
	}
	goto aa
ah:
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ay = 0
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if b5&4 != 0 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+(b9|f)<<2)))
	if aB == -1 {
		N = ay
		goto e
	}
	aC = aB
ak:
	z = aC + aA
	ca = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ca != f {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if cb != 0 {
		goto o
	}
	g = z
p:
	if g != 0 {
		goto al
	}
am:
	aH = f + 1
	goto ai
e:
	g = N
	goto p
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(f) < uint32(b6) {
		goto an
	}
ao:
	g = 0
	goto p
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	az = b7 + f<<4
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if b8 != 0 {
		N = az
		goto e
	}
	goto ao
ap:
	N = ay
	goto e
o:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aD != -1 {
		aC = aD
		goto ak
	}
	goto ap
al:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cc != 10 {
		goto aq
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	ce = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	if aG&65280 == 0 {
		goto q
	}
	O = aF
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cf + 1
q:
	cg = Fn11302(m, c, L, b+88)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto am
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	if aE&65280 != 0 {
		O = r
		goto ar
	}
	goto q
E:
	j = 0
as:
	aO = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ct&4 != 0 {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+(cx|j)<<2)))
	if aR == -1 {
		P = aO
		goto f
	}
	aS = aR
au:
	A = aS + aQ
	cy = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cy != j {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if cz != 0 {
		goto r
	}
	h = A
s:
	if h != 0 {
		goto av
	}
aw:
	aX = j + 1
	if e != aX {
		j = aX
		goto as
	}
	goto F
f:
	h = P
	goto s
at:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(j) < uint32(cu) {
		goto ax
	}
ay:
	h = 0
	goto s
ax:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = cv + j<<4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if cw != 0 {
		P = aP
		goto f
	}
	goto ay
az:
	P = aO
	goto f
r:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aT != -1 {
		aS = aT
		goto au
	}
	goto az
av:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cA != 10 {
		goto aA
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	if aW&65280 == 0 {
		goto t
	}
	Q = aV
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD + 1
t:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = Fn11300(m, cE, b+88)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aw
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	if aU&65280 != 0 {
		Q = s
		goto aB
	}
	goto t
V:
	Fn11795(m, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bE = Fn9627(m, av, b+32, b+12, b+4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto A
	}
	Fn9622(m, b+12)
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
	bJ = Fn9548(m, N, b+8, 2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9525(m, 9, 2, bL, 0, N)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
x:
	aj = *(*int32)(unsafe.Add(a, _consts[45]))
	if aj != 0 {
		goto C
	}
D:
	ak = 0
	Fn11869(m, ak, 8491073, ak)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
C:
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bk = *(*int32)(unsafe.Add(a, _consts[46]))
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
	bZ = Fn9626(m, b+40, u, u, u, b+12, u)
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
	aG = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn11869(m, aH, 8716777, f)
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
	bV = *(*int32)(unsafe.Add(a, _consts[46]))
	aC = 0
	bW = Fn10001(m, bV, aC, 8389966, aC)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
m:
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn9536(m, bS, aB, 8537134, 0)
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
	Fn9525(m, 3, 1, az, 0, F)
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
	bs = Fn9627(m, as, b+32, b+12, b+4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto K
	}
	Fn9622(m, b+12)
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
	by = Fn9548(m, K, b+8, 3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9525(m, 9, 3, bA, 0, K)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
H:
	Fn9524(m, 2, 3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	o = 0
	Fn9525(m, 1, o, o, o, o)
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
	Fn9525(m, at, 2, J, au, as)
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
	Fn9524(m, 1, 2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	s = 0
	Fn9525(m, 1, s, s, s, s)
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
	Fn9525(m, aw, 1, L, ax, av)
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
	bO = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn9536(m, bO, 2, 9053635, 0)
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
	Fn11869(m, aI, 9032909, f+16)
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
	cV = Fn9565(m, d)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto g
	}
	l = Fn11597(m, d)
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
	e = Fn9462(m)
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
	if base.I32_wrap_i64(bg) == 25637016 {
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
	c8 = Fn11299(m, 25636660, c7, f+32)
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
	Fn11869(m, S, 8659686, S)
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
	cq = 25636660
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = 0
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cr&4 != 0 {
		goto at
	}
	aT = *(*int32)(unsafe.Add(a, _consts[48]))
	cv = *(*int32)(unsafe.Add(a, _consts[49]))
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
	cG = *(*int32)(unsafe.Add(a, _consts[45]))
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
	cd = 25636660
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aK = 0
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ce&4 != 0 {
		goto aD
	}
	aM = *(*int32)(unsafe.Add(a, _consts[48]))
	ci = *(*int32)(unsafe.Add(a, _consts[49]))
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
	cf = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(w) < uint32(cf) {
		goto aF
	}
aG:
	U = 0
	goto v
aF:
	cg = *(*int32)(unsafe.Add(a, _consts[48]))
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
	co = Fn11311(m, 25636660, cn)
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
	cs = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(y) < uint32(cs) {
		goto aI
	}
aJ:
	W = 0
	goto s
aI:
	ct = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Fn11869(m, X, 8894373, X)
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
	Fn11319(m, a1, 8531)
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
	a0 = Fn11278(m, j)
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
	Fn11594(m, c, k)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	goto aC
ab:
	cT = Fn9569(m, f+32, d)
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
	be = Fn9469(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.MemoryCopy(m, be, int32(25637016), int32(156))
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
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
func Fn6400(m *base.Module, l0 int32, l1 int32) int32 {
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
	az = Fn11253(m)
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
	Fn11869(m, aB, 8893834, aB)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return g
v:
	bY = Fn11253(m)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		g = bY
		goto p
	}
a:
	return 0
w:
	Fn11315(m, ay)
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
	F = Fn12422(m, cf, cg, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if F != 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aQ = Fn27955(m, aP)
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
	Fn9579(m, b, cs, aT, b+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn11869(m, ai, 8893834, ai)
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
	cT = Fn6403(m, j)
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
	bk = Fn27955(m, Q)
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
	R = Fn12422(m, dk, dl, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if R != 0 {
		goto aM
	}
	dr = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn6402(m, g, Q, bn, b+16)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
aS:
	dN = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn11315(m, g)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aE = Fn6401(m, j, b4, 0)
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
	v = Fn27955(m, F)
	a = m.M
	l = Fn9499(m, v, 1, 24)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if l != 0 {
		goto a0
	}
a1:
	ck = *(*int32)(unsafe.Add(a, _consts[53]))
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
	cp = Fn11253(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	Fn6402(m, g, 8542108, 11, b)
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
	Fn11869(m, a0, 8893834, a0)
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
	cz = Fn6401(m, j, a1, 0)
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
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[54]))))
	cy = *(*int32)(unsafe.Add(a, uint32(ak+cx)))
	a1 = cy
	goto a8
ah:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = Fn12422(m, cC, cD, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if H != 0 {
		goto a9
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[39]))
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
	cL = Fn11300(m, g, b+16)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
a9:
	w = Fn27955(m, H)
	a = m.M
	n = Fn9499(m, w, 1, 24)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if n != 0 {
		goto bd
	}
be:
	cH = *(*int32)(unsafe.Add(a, _consts[53]))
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
	L = Fn12422(m, c2, c, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if L != 0 {
		goto bh
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	da = Fn11300(m, g, b+16)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, _consts[52]))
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
	z = Fn27955(m, L)
	a = m.M
	o = Fn9499(m, z, 1, 24)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if o != 0 {
		goto bl
	}
bm:
	c6 = *(*int32)(unsafe.Add(a, _consts[53]))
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
	i = Fn9485(m, (du-int32(uint32(dv^-1)>>30)&1)<<4+120)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bu = 72
	base.MemoryFill(m, i, int32(0), bu)
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = dt
	at = i + bu
	Fn11593(m, at, h)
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
	dz = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn392(m, i, c, 0)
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
	C = Fn27955(m, R)
	a = m.M
	q = Fn9499(m, C, 1, 24)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if q != 0 {
		goto bw
	}
bx:
	dp = *(*int32)(unsafe.Add(a, _consts[53]))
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
	dK = Fn11300(m, g, b+16)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aS
aT:
	dP = Fn6401(m, j, bW, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ax = dP
	goto aU
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn27955(m, f)
	a = m.M
	l = Fn9499(m, q, 1, 24)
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
	cl = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn11869(m, as, 8893834, as)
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
	bu = Fn6401(m, b, at, 0)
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
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))))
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
	Fn11869(m, Q, 8893834, Q)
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
	aw = Fn6401(m, b, au, av)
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
	bD = Fn12422(m, bB, bC, ax)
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
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))))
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
	Fn392(m, b, aD, 0)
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
	bJ = Fn12422(m, bI, aG, aH)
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
	bO = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn11634(m, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto q
K:
	Fn11632(m, l1)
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
	Fn11638(m, l1)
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
	Fn11796(m, l1)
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
	Fn11796(m, l1)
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
	Fn9438(m, i)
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
	Fn9481(m, r)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto r
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = 0
	aS = Fn11629(m, i+16, bZ, l1, l1, 1, aR, aR)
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
	ce = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	Fn11863(m, 2, 8565717, c)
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
	Fn11869(m, bh, 8893834, bh)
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
	Fn11869(m, af, 8893834, af)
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
	cJ = Fn6403(m, b)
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
	aY = Fn6401(m, b, co, 0)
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
	cB = Fn6401(m, b, bd, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	j = cB
	goto a0
a8:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[54]))))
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
	cV = Fn6401(m, b, bo, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ap = cV
	goto bb
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	I = Fn9495(m, l0, l1)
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
	Fn9438(m, I)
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
	aj = Fn11702(m, l2, l3)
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
	bk = Fn9475(m)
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
	aI = Fn9486(m, J, am+1024)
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
	aP = Fn9486(m, b, ap+1024)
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
	as = Fn9485(m, aQ+2)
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
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[38]))))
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
	by = Fn27963(m, R, as)
	a = m.M
	Fn9438(m, as)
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
	be = Fn9486(m, b, ay+1024)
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
	Fn9438(m, s)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	goto C
D:
	Fn9438(m, ak)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto d
	}
	goto m
	goto m
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, c1, c, c2, c3, bo, c4, c5, bp, bq, c6, c7, br, c8, aw, bs int32
	var c9, U, da, db, ax, dc, dd, ay, de, df, az, dg, dh, bt, di, bu int32
	var dj, dk, dl, bv, dm, dn, b, do, dp, bw, aA, bx, dq, by, bz, bA int32
	var w, dr, aB, ds, dt, du, bB, bC, dv, r, bD, dw, dx, aC, aD, dy int32
	var bE, aE, bF, V, W, dz, bG, dA, dB, bH, aF, bI, aG, x, dC, X int32
	var f, Y, dD, dE, H, dF, dG, y, dH, aH, bJ, bK, bL, bM, dI, dJ int32
	var I, dK, bN, J, bO, z, A, d, bP, bQ, bR, aI, Z, bS, aJ, bT int32
	var aK, aa, bU, aL, bV, bW, aM, ab, bX, aN, bY, bZ, g, h, l, B int32
	var dL, aO, ac, ad, aP, b0, aQ, b1, b2, aR, ae, af, aS, b3, b4, b5 int32
	var aT, ag, aU, b6, aV, b7, b8, aW, n, s, dM, dN, b9, dO, dP, dQ int32
	var dR, ca, ah, dS, K, dT, dU, dV, dW, dX, cb, aX, aY, dY, aZ, a0 int32
	var dZ, o, cc, cd, ce, d0, d1, cf, d2, a1, d3, a2, d4, d5, d6, C int32
	var d7, cg, d8, d9, ea, eb, ai, ec, t, ch, ed, ee, a3, a4, ef, ci int32
	var a5, cj, aj, ak, eg, ck, eh, ei, cl, a6, cm, a7, L, al, i, am int32
	var ej, ek, N, el, em, D, en, a8, cn, co, cp, cq, eo, ep, O, eq int32
	var cr, P, cs, E, F, e, ct, cu, cv, a9, an, cw, ba, cx, bb, ao int32
	var cy, bc, cz, cA, bd, ap, cB, be, cC, cD, j, k, p, G, er, bf int32
	var aq, ar, bg, cE, bh, cF, cG, bi, as, at, bj, cH, cI, cJ, bk, au int32
	var bl, cK, bm, cL, cM, bn, q, u, es, et, cN, cO, eu, ev, ew, ex int32
	var ey, v, av, ez, eA, cP, eB, Q, R, eC, cQ, eD, S, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, cR, eN, eO, eP, cS, eQ, cT, cU, cV, cW int32
	var cX, cY, cZ, c0 int32
	_, _, _ = dw, ed, eL
	T = 0
	c1 = m.G0
	c = c1 - 32
	m.G0 = c
	if l0 == T {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c2 != 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[52]))
	if c3 != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bo != 0 {
		goto K
	}
	bv = 0
L:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if dm == 0 {
		goto b
	}
	if bv != 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn8306(m, l1, l2, dn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if dp != 1 {
		w = T
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bw == 0 {
		w = T
		goto i
	}
	aA = b + 16
	bx = bw
M:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	by = dq - 9
	if 23 < uint32(by) {
		goto N
	}
	if int32(1)<<(uint(by)%32)&8388611 == 0 {
		goto O
	}
	bz = 1
	bA = bx - bz
	if bA != 0 {
		aA = aA + bz
		bx = bA
		goto M
	}
	w = T
i:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if dr == 1 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if dS == 7 {
		goto Q
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d0&64 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)))
	cf = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	if cf == 0 {
		goto d
	}
b:
	m.G0 = c + 32
	return
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	if l1 == 0 {
		goto R
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 != 0 {
		goto S
	}
	c5 = Fn27955(m, l1)
	a = m.M
	bp = c5
T:
	bq = Fn8306(m, l1, bp, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+4)))
	if c7&64 != 0 {
		goto U
	}
	br = 262
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = c8
	bs = br
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bs
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+6)))
	if c9&4 == 0 {
		ay = aw
		goto m
	}
	U = Fn9469(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, U, db, int32(156))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if dc&64 != 0 {
		ay = U
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = dd + 1
	ay = U
m:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	az = 0
	Fn10032(m, ay, de, df, az, 2, c, az, az)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if dh == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = di - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9438(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
n:
	dl = *(*int32)(unsafe.Add(a, _consts[45]))
	bv = base.B2i32(dl != 0)
	goto L
R:
	aw = bo
	bs = 2
	goto W
S:
	bp = l2
	goto T
a:
	return
U:
	br = 6
	goto V
N:
	w = 1
	goto i
O:
	w = 1
	goto i
d:
	Fn9438(m, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto b
P:
	aB = Fn8309(m, l0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if aB == 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	dv = *(*int32)(unsafe.Add(a, _consts[56]))
	r = *(*int32)(unsafe.Add(a, uint32(dv)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bD == 0 {
		goto Y
	}
	aC = bD
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aD+(dy|aC)<<2)))
	if bE == -1 {
		goto aa
	}
	aE = bE + aD
	bF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bF == r {
		aG = aE
		goto o
	}
	V = aE
	W = bF
ab:
	dz = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dz != aC {
		goto j
	}
	if W == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bG != dA {
		goto j
	}
	dB = Fn27942(m, W+16, r+16, bG)
	a = m.M
	if dB == 0 {
		aG = V
		goto o
	}
j:
	bH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bH == -1 {
		goto ac
	}
	aF = bH + aD
	bI = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if bI != r {
		V = aF
		W = bI
		goto ab
	}
	aG = aF
o:
	x = aG
p:
	if x == 0 {
		goto q
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if dC != 6 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dD&64 != 0 {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if dE != 1 {
		goto r
	}
	H = Fn9490(m, f, 1, Y, X&-8+24)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Y + X
	dG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dG & -513
	I = H
s:
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	dK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = I + dK - bN
	bO = 16
	z = J + bO
	A = b + bO
	d = bN + 1
	if (z^A)&3 != 0 {
		goto ad
	}
	bP = 0
	bQ = base.B2i32(d != bP)
	if A&3 == bP {
		goto ae
	}
	if d == 0 {
		goto af
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bR)
	if bR == 0 {
		goto ag
	}
	cT = 17
	aI = J + cT
	Z = d - 1
	bS = 0
	aJ = b + cT
	if aJ&3 == bS {
		goto t
	}
	if Z == 0 {
		goto t
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bT)
	if bT == 0 {
		n = Z
		s = aI
		goto e
	}
	cU = 18
	aK = J + cU
	aa = d - 2
	bU = 0
	aL = b + cU
	if aL&3 == bU {
		goto u
	}
	if aa == 0 {
		goto u
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bV)
	if bV == 0 {
		n = aa
		s = aK
		goto e
	}
	bW = 3
	cV = 19
	aM = J + cV
	ab = d - bW
	bX = 0
	aN = b + cV
	if aN&bW == bX {
		goto v
	}
	if ab == 0 {
		goto v
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bY)
	if bY == 0 {
		n = ab
		s = aM
		goto e
	}
	cW = 20
	bZ = d - 4
	g = bZ
	h = J + cW
	l = b + cW
	B = base.B2i32(bZ != 0)
g:
	if B == 0 {
		aW = h
		goto w
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dL == 0 {
		goto ah
	}
	if uint32(g) < 4 {
		ae = g
		af = h
		aS = l
		goto x
	}
	aO = g
	ac = h
	ad = l
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	b0 = -2139062144
	if (16843008-aP|aP)&b0 != b0 {
		b3 = aO
		b4 = ac
		b5 = ad
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	aQ = 4
	b1 = ac + aQ
	b2 = ad + aQ
	aR = aO - aQ
	if 3 < uint32(aR) {
		aO = aR
		ac = b1
		ad = b2
		goto ai
	}
	ae = aR
	af = b1
	aS = b2
x:
	if ae == 0 {
		aW = af
		goto w
	}
	b3 = ae
	b4 = af
	b5 = aS
aj:
	aT = b3
	ag = b4
	aU = b5
ak:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(b6)
	if b6 == 0 {
		goto al
	}
	aV = 1
	b7 = ag + aV
	b8 = aT - aV
	if b8 != 0 {
		aT = b8
		ag = b7
		aU = aU + aV
		goto ak
	}
	aW = b7
w:
	n = 0
	s = aW
e:
	if n != 0 {
		goto am
	}
an:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dM&64 != 0 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)))
	b9 = dN - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 == 0 {
		goto d
	}
	goto b
X:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dt&64 != 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = du - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	if bB == 0 {
		goto d
	}
	goto b
q:
	if w == 0 {
		goto ao
	}
ap:
	Fn9576(m, aB, 8783615, 5, b)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
Y:
	dw = Fn11765(m, r)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = dx
	goto Z
aa:
	x = 0
	goto p
ac:
	x = 0
	goto p
r:
	y = Fn9488(m, 1, Y, X&-8+24)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aH = Y + X
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aH
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aH) < uint32(bJ) {
		goto aq
	}
	bK = bJ
ar:
	bL = bK + 1
	if bL != 0 {
		goto as
	}
at:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dI&64 != 0 {
		I = y
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ - 1
	I = y
	goto s
aq:
	bK = aH
	goto ar
as:
	bM = 16
	base.MemoryCopy(m, y+bM, f+bM, bL)
	goto at
ad:
	ae = d
	af = z
	aS = A
	goto x
ae:
	g = d
	h = z
	l = A
	B = bQ
	goto g
af:
	g = d
	h = z
	l = A
	B = bQ
	goto g
ag:
	n = d
	s = z
	goto e
t:
	g = Z
	h = aI
	l = aJ
	B = base.B2i32(Z != bS)
	goto g
u:
	g = aa
	h = aK
	l = aL
	B = base.B2i32(aa != bU)
	goto g
v:
	g = ab
	h = aM
	l = aN
	B = base.B2i32(ab != bX)
	goto g
ah:
	n = g
	s = h
	goto e
al:
	n = aT
	s = ag
	goto e
am:
	base.MemoryFill(m, s, int32(0), n)
	goto an
au:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dQ&64 != 0 {
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = dR - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca == 0 {
		goto d
	}
	goto b
ao:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if dO != 0 {
		goto au
	}
	goto ap
c:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if uint32(cO-1) <= 254 {
		goto av
	}
	if cO != 256 {
		goto y
	}
	cR = 0
	Fn8924(m, cR, 2, 8908431, cR)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto b
aw:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = Fn11250(m, d2, 8814154, 4)
	a = m.M
	if a1 == 0 {
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+8)))
	if d3 != 6 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if d4 != 5 {
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+20))))
	if d5^1952539747|(d6^97) != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	d7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(d7) < 2 {
		goto ax
	}
	cg = Fn11278(m, C)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 775
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if d9&64 != 0 {
		ai = cg
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ea - 1
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = eb
z:
	ec = *(*int32)(unsafe.Add(a, _consts[56]))
	t = *(*int32)(unsafe.Add(a, uint32(ec)+92))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ch == 0 {
		goto ay
	}
	a3 = ch
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a4+(ef|a3)<<2)))
	if ci == -1 {
		goto aA
	}
	a5 = ci + a4
	cj = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if cj == t {
		a7 = a5
		goto A
	}
	aj = a5
	ak = cj
aB:
	eg = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if eg != a3 {
		goto k
	}
	if ak == 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ck != eh {
		goto k
	}
	ei = Fn27942(m, ak+16, t+16, ck)
	a = m.M
	if ei == 0 {
		a7 = aj
		goto A
	}
k:
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cl == -1 {
		goto aC
	}
	a6 = cl + a4
	cm = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if cm != t {
		aj = a6
		ak = cm
		goto aB
	}
	a7 = a6
A:
	L = a7
B:
	if L == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ej&64 != 0 {
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if ek != 1 {
		goto C
	}
	N = Fn9490(m, i, 1, am, al&-8+24)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = al + am
	em = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = em & -513
	O = N
D:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	eq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = O + eq - cr
	cs = 16
	E = P + cs
	F = b + cs
	e = cr + 1
	if (E^F)&3 != 0 {
		goto aD
	}
	ct = 0
	cu = base.B2i32(e != ct)
	if F&3 == ct {
		goto aE
	}
	if e == 0 {
		goto aF
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cv)
	if cv == 0 {
		goto aG
	}
	cX = 17
	a9 = P + cX
	an = e - 1
	cw = 0
	ba = b + cX
	if ba&3 == cw {
		goto E
	}
	if an == 0 {
		goto E
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cx)
	if cx == 0 {
		q = an
		u = a9
		goto f
	}
	cY = 18
	bb = P + cY
	ao = e - 2
	cy = 0
	bc = b + cY
	if bc&3 == cy {
		goto F
	}
	if ao == 0 {
		goto F
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cz)
	if cz == 0 {
		q = ao
		u = bb
		goto f
	}
	cA = 3
	cZ = 19
	bd = P + cZ
	ap = e - cA
	cB = 0
	be = b + cZ
	if be&cA == cB {
		goto G
	}
	if ap == 0 {
		goto G
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cC)
	if cC == 0 {
		q = ap
		u = bd
		goto f
	}
	c0 = 20
	cD = e - 4
	j = cD
	k = P + c0
	p = b + c0
	G = base.B2i32(cD != 0)
h:
	if G == 0 {
		bn = k
		goto H
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if er == 0 {
		goto aH
	}
	if uint32(j) < 4 {
		as = j
		at = k
		bj = p
		goto I
	}
	bf = j
	aq = k
	ar = p
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	cE = -2139062144
	if (16843008-bg|bg)&cE != cE {
		cH = bf
		cI = aq
		cJ = ar
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg
	bh = 4
	cF = aq + bh
	cG = ar + bh
	bi = bf - bh
	if 3 < uint32(bi) {
		bf = bi
		aq = cF
		ar = cG
		goto aI
	}
	as = bi
	at = cF
	bj = cG
I:
	if as == 0 {
		bn = at
		goto H
	}
	cH = as
	cI = at
	cJ = bj
aJ:
	bk = cH
	au = cI
	bl = cJ
aK:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(cK)
	if cK == 0 {
		goto aL
	}
	bm = 1
	cL = au + bm
	cM = bk - bm
	if cM != 0 {
		bk = cM
		au = cL
		bl = bl + bm
		goto aK
	}
	bn = cL
H:
	q = 0
	u = bn
f:
	if q != 0 {
		goto aM
	}
aN:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if es&64 != 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	cN = et - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	if cN == 0 {
		goto d
	}
	goto b
Q:
	K = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(dT) < 2 {
		goto J
	}
	dU = Fn11278(m, K)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dU
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if dW&64 != 0 {
		goto J
	}
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = dX - 1
J:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if aY == 0 {
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aZ = dY << 1 & 8
	a0 = 24
	dZ = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	o = dZ + ((a0-aZ)*aY + aZ) - a0
	cc = aY
aO:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if cd == 7 {
		goto aw
	}
	if cd != 0 {
		goto c
	}
	ce = cc - 1
	if ce != 0 {
		o = o + (aZ - a0)
		cc = ce
		goto aO
	}
	goto c
ax:
	ai = C
	goto z
ay:
	ed = Fn11765(m, t)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a3 = ee
	goto az
aA:
	L = 0
	goto B
aC:
	L = 0
	goto B
C:
	D = Fn9488(m, 1, am, al&-8+24)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a8 = al + am
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a8
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(a8) < uint32(cn) {
		goto aP
	}
	co = cn
aQ:
	cp = co + 1
	if cp != 0 {
		goto aR
	}
aS:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if eo&64 != 0 {
		O = D
		goto D
	}
	ep = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ep - 1
	O = D
	goto D
aP:
	co = a8
	goto aQ
aR:
	cq = 16
	base.MemoryCopy(m, D+cq, i+cq, cp)
	goto aS
aD:
	as = e
	at = E
	bj = F
	goto I
aE:
	j = e
	k = E
	p = F
	G = cu
	goto h
aF:
	j = e
	k = E
	p = F
	G = cu
	goto h
aG:
	q = e
	u = E
	goto f
E:
	j = an
	k = a9
	p = ba
	G = base.B2i32(an != cw)
	goto h
F:
	j = ao
	k = bb
	p = bc
	G = base.B2i32(ao != cy)
	goto h
G:
	j = ap
	k = bd
	p = be
	G = base.B2i32(ap != cB)
	goto h
aH:
	q = j
	u = k
	goto f
aL:
	q = bk
	u = au
	goto f
aM:
	base.MemoryFill(m, u, int32(0), q)
	goto aN
y:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if eO&64 != 0 {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = eP - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	if cS != 0 {
		goto b
	}
	goto d
av:
	if w == 0 {
		goto aT
	}
aU:
	ev = Fn11253(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	v = *(*int32)(unsafe.Add(a, uint32(ex+ey<<2-4)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if av == 0 {
		goto aV
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(cP) <= uint32(av) {
		goto aW
	}
	Q = cP - av
	R = Fn9485(m, Q&-8+24)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	cQ = R + 16
	if Q != 0 {
		goto aX
	}
aY:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+cQ))) = uint8(eD)
	S = R
l:
	Fn8307(m, l0, S)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn9576(m, c, 8766793, 3, S)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn9576(m, c, 8783615, 5, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn9577(m, c, 8814154, 4, 8994622)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn9572(m, c, 8713665, 5, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	eL = Fn11300(m, eK, c)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto b
aT:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if eu != 0 {
		goto y
	}
	goto aU
aV:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ez&64 == 0 {
		eA = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = eA + 1
		S = v
		goto l
	}
	S = v
	goto l
aW:
	eB = *(*int32)(unsafe.Add(a, _consts[39]))
	S = eB
	goto l
aX:
	base.MemoryCopy(m, cQ, v+av+16, Q)
	goto aY
}
func Fn9976(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11796(m, 25636296)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	cG = *(*int32)(unsafe.Add(a, _consts[58]))
	if cG != c {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, _consts[59]))
	if C != h {
		goto D
	}
	a3 = h
E:
	cL = *(*int32)(unsafe.Add(a, _consts[56]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	an = Fn9653(m, a3, l0, cM, 0, b+96)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if cO == 6 {
		goto F
	}
	cR = Fn11646(m, an)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f = cR
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, _consts[59]))
	if F != i {
		goto G
	}
	bb = i
H:
	cW = *(*int32)(unsafe.Add(a, _consts[56]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aq = Fn9653(m, bb, l0, cX, 1, b+96)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if cZ == 6 {
		goto I
	}
	c2 = Fn11646(m, aq)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	g = c2
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	if I != j {
		goto J
	}
	bj = j
K:
	c7 = *(*int32)(unsafe.Add(a, _consts[56]))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	at = Fn9653(m, bj, l0, c8, 1, b+96)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if da == 4 {
		goto L
	}
	dc = Fn11633(m, at, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	au = dc
M:
	de = *(*int32)(unsafe.Add(a, _consts[58]))
	if c == de {
		goto N
	}
	av = 32832
O:
	df = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if df == 1 {
		goto P
	}
Q:
	dh = *(*int32)(unsafe.Add(a, _consts[61]))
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
	Fn9438(m, g)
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
	Fn9438(m, f)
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
	Fn11207(m, l0)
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
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	if t != c {
		goto T
	}
U:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(bs)+224))
	O = 0
	Fn10032(m, dr, l0, bs, b+80, O, O, O, O)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, _consts[45]))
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
	k = *(*int32)(unsafe.Add(a, _consts[59]))
	if P != k {
		goto Y
	}
	bE = k
Z:
	dE = *(*int32)(unsafe.Add(a, _consts[56]))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+120))
	Fn9644(m, bE, l0, dF, b+80)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
u:
	Fn11796(m, b+80)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	if l == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[59]))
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
	v = *(*int32)(unsafe.Add(a, _consts[63]))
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
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	if W != n {
		goto ag
	}
	bY = n
ah:
	dP = *(*int32)(unsafe.Add(a, _consts[56]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aI = Fn9653(m, bY, l, dQ, 1, b+96)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if dS == 6 {
		goto ai
	}
	dV = Fn11646(m, aI)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	d = dV
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	if Z != o {
		goto aj
	}
	b6 = o
ak:
	d0 = *(*int32)(unsafe.Add(a, _consts[56]))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	aL = Fn9653(m, b6, l, d1, 1, b+96)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if d3 == 4 {
		goto al
	}
	d5 = Fn11633(m, aL, 0)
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
	Fn9977(m, 2, b7, aM, 9254572, b+32)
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
	Fn9438(m, d)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	if ac != p {
		goto ap
	}
	ch = p
aq:
	em = *(*int32)(unsafe.Add(a, _consts[56]))
	en = *(*int32)(unsafe.Add(a, uint32(em)+120))
	aP = Fn9653(m, ch, l0, en, 1, b+96)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if ep == 6 {
		goto ar
	}
	es = Fn11646(m, aP)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	q = es
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	if af != r {
		goto as
	}
	cp = r
at:
	ex = *(*int32)(unsafe.Add(a, _consts[56]))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aS = Fn9653(m, cp, l0, ey, 1, b+96)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if eA == 6 {
		goto au
	}
	eD = Fn11646(m, aS)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	e = eD
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, _consts[59]))
	if ai != s {
		goto av
	}
	cx = s
aw:
	eI = *(*int32)(unsafe.Add(a, _consts[56]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	aV = Fn9653(m, cx, l0, eJ, 1, b+96)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if eL == 4 {
		goto ax
	}
	eN = Fn11633(m, aV, 0)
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
	Fn9977(m, l1|32768, cA, cy, 8640328, b)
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
	Fn9438(m, q)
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
	Fn9438(m, e)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto b
B:
	cH = *(*int32)(unsafe.Add(a, _consts[64]))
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
	a2 = 25637984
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
	a2 = 25637860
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
	ba = 25637984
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
	ba = 25637860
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
	bi = 25637984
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
	bi = 25637860
	goto aT
L:
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	au = db
	goto M
N:
	av = 32772
	goto O
P:
	Fn11608(m, av, g, au, f)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto Q
aW:
	if c == 25638008 {
		goto b
	}
	if c == 25638340 {
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eX
	Fn11863(m, l1, 9033787, b - -64)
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
	Fn9481(m, y)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto A
X:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	Fn11863(m, 2, 8757077, b+48)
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
	bD = 25637984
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
	bD = 25637860
	goto a7
v:
	ef = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eg
	Fn9977(m, 2, 0, b9, 9254572, b+16)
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
	bX = 25637984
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
	bX = 25637860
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
	b5 = 25637984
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
	b5 = 25637860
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
	cg = 25637984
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
	cg = 25637860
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
	co = 25637984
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
	co = 25637860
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
	cw = 25637984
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
	cw = 25637860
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
	Fn11591(m, l0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11217(m, l2)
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
	Fn11217(m, l2)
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
	Fn11217(m, l2)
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
	Fn11217(m, l2)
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
	Fn11217(m, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = bk
	goto Q
A:
	bn = *(*int32)(unsafe.Add(a, _consts[65]))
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
	Fn11217(m, l2)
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
	Fn11217(m, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = bG
	goto ar
ah:
	Fn11217(m, l2)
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
	Fn11217(m, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = bV
	goto at
F:
	Fn11217(m, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = b5
	goto G
}
func Fn12698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn12395(m)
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
	s = Fn12672(m, eq)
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
	ew = Fn12586(m, l0, 1, 9355080)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	t = C
	u = s
e:
	ey = Fn12586(m, l0, 2, 9212657)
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
	eA = Fn12618(m, l0, by)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = Fn12586(m, l0, 1, 9158226)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
p:
	eE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eF = Fn12618(m, l0, eE)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = Fn12586(m, l0, 1, 9154849)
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
	eL = Fn12586(m, l0, 1, 9355080)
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
	ek = Fn12618(m, l0, br)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	d = e
	f = c
	goto b
B:
	ed = Fn12586(m, l0, 1, 9272114)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = Fn12618(m, l0, ef)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = Fn12586(m, l0, 1, 9156674)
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
	d0 = Fn12586(m, l0, 2, 9137938)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d3 = Fn12618(m, l0, d2)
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
	eb = Fn12586(m, l0, 1, 9154849)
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
	dS = Fn12586(m, l0, 4, 9225754)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dV = Fn12618(m, l0, dU)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = Fn12586(m, l0, 3, 9154651)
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
	if base.B2i32(c == bq)&base.B2i32(dN != 23247717) == bq {
		goto M
	}
	Fn12585(m, l0, aq, -1, 4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	d = e
	f = 0
	goto b
y:
	Fn12699(m, l0, b)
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
	Fn12698(m, l0, b, l2, l3)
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
	b3 = Fn12586(m, l0, 1, 9355080)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = e
	f = c
	goto b
N:
	bI = Fn12586(m, l0, 10, 9294725)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = Fn12618(m, l0, bK)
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
	av = 8493765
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
	bW = Fn12586(m, l0, 8, 9294045)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aB = q + 56
V:
	bY = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn12619(m, l0, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
l:
	b0 = Fn12586(m, l0, 2, 9336385)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto O
Q:
	bO = Fn12586(m, l0, 8, 9294959)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	Fn12619(m, l0, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if bS == 0 {
		goto l
	}
	bT = Fn12586(m, l0, 1, 9298503)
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
	cf = Fn12628(m, ce, 8994063)
	a = m.M
	if cf != 0 {
		i = Q
		goto i
	}
	Z = Fn12696(m, b, R+12)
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
	z = 9355702
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if ci == 0 {
		goto ab
	}
	cj = Fn12694(m, z, k+20)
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
	aH = 9080330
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
	aN = 8948223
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
	aT = 8708661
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
	cv = Fn12628(m, cu, 8994063)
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
	cy = Fn12628(m, cx, 8479954)
	a = m.M
	if cy == 0 {
		goto as
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cA = Fn12628(m, cz, 8460308)
	a = m.M
	if cA != 0 {
		goto at
	}
	A = p
au:
	cB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cC = Fn12628(m, cB, 8426594)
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
	cG = Fn12628(m, cF, 8815322)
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
	cH = Fn12586(m, l0, 1, 9155420)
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
	cJ = Fn12618(m, l0, a9)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn12586(m, l0, 1, 9158226)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
r:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = Fn12618(m, l0, cN)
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
	de = Fn12586(m, l0, 3, 9212656)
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
	dg = Fn12618(m, l0, bi)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn12586(m, l0, 1, 9158226)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
s:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dl = Fn12618(m, l0, dk)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
aH:
	dn = Fn12586(m, l0, 1, 9154849)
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
	dr = Fn12586(m, l0, 1, 9355080)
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
	ca = Fn12672(m, b9)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	o = ca
	goto Z
ab:
	H = Fn27955(m, z)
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
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[66]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[66]))))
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
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[66]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[66]))))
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
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[66]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[66]))))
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
	Fn12701(m, l0, ao, 0)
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
	cV = Fn12586(m, l0, 1, 9298503)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cY = Fn12618(m, l0, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn12586(m, l0, 2, 9284093)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn12585(m, l0, be, cS, 5)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn12585(m, l0, l2, -1, 5)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn12585(m, l0, be+bd, cR-bd, 5)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn12586(m, l0, 1, 9286291)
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
	Fn12699(m, l0, N)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto a1
aE:
	dt = Fn12586(m, l0, 1, 9154849)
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
	dB = Fn12586(m, l0, 15, 9283788)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn12585(m, l0, l2, -1, 5)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = Fn12586(m, l0, 2, 9154848)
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
	dI = Fn12586(m, l0, 1, 9355080)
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
	c9 = Fn12586(m, l0, 16, 9283787)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn12585(m, l0, l2, -1, 5)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn12586(m, l0, 4, 9212655)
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
	dz = Fn12586(m, l0, 1, 9355080)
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
	dO = Fn12618(m, l0, aq)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	d = e
	f = c
	goto b
K:
	d6 = Fn12586(m, l0, 1, 9298503)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d9 = Fn12618(m, l0, d8)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto L
G:
	en = Fn12586(m, l0, 1, 9355080)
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
func Fn12938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		D = 9271319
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
	n = Fn12622(m, 9271242)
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
	cE = Fn12636(m, n, cD)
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
	cM = Fn12636(m, F, 9272111)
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
	s = Fn12636(m, c8, 9271328)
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
	aV = Fn12636(m, s, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	v = aV
	w = e
i:
	ds = Fn12636(m, v, 9272111)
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
	du = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[du].(func(*base.Module, int32))(m, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
l:
	dw = Fn12642(m, l0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.G0 = d + 16
	return dw
y:
	aZ = *(*int32)(unsafe.Add(a, _consts[53]))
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
	c5 = Fn12636(m, I, 9272111)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c5
	goto d
n:
	aQ = Fn12636(m, C, q)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[53]))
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
	cZ = Fn12636(m, aP, 9245950)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	q = cZ
	goto n
p:
	aO = Fn12636(m, aj, aN)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	cX = Fn12636(m, aO, 9272111)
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
	cU = Fn12636(m, aM, 9245950)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	G = cU
	goto q
N:
	aI = Fn12622(m, 9271252)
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
	aK = 8592920
U:
	aL = Fn12636(m, aI, aK)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	cS = Fn12636(m, aL, 9272111)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS
	goto d
H:
	cp = Fn12971(m, l0, l1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto d
J:
	switch int32(17) {
	case 0, 3:
		ay = 8649970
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
	ay = 8463208
V:
	c = ay
b:
	az = Fn12622(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = Fn12636(m, az, 9272110)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	ci = Fn12981(m, d+12, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aB = Fn12636(m, aA, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	cl = Fn12636(m, aB, 9272111)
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
	cn = *(*int32)(unsafe.Add(a, _consts[53]))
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
		ax = 8649970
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
	ax = 8463208
ao:
	b = ax
c:
	ce = Fn12622(m, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ce
	goto d
I:
	as = Fn12622(m, 9220263)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	at = Fn12636(m, as, 9272110)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	b7 = Fn12981(m, d+12, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	au = Fn12636(m, at, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	ca = Fn12636(m, au, 9272111)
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
	cc = *(*int32)(unsafe.Add(a, _consts[53]))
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
	aq = 8502771
aI:
	ar = Fn12622(m, aq)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	b3 = Fn12636(m, ar, 8878209)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3
	goto d
h:
	an = Fn12622(m, D)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = Fn12636(m, an, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	bY = Fn12636(m, ao, 9272111)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	goto d
L:
	D = 9271310
	goto h
K:
	D = 9271236
	goto h
F:
	ai = Fn12622(m, 9218584)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	aj = Fn12636(m, ai, 9272110)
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
	bO = Fn12622(m, 8389264)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn12636(m, bO, ak)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	am = Fn12636(m, bQ, 8389010)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if k == 0 {
		aM = am
		goto r
	}
	bT = Fn12636(m, am, k)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	G = bT
	goto q
G:
	ae = Fn12622(m, 9218598)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	C = Fn12636(m, ae, 9272110)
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
	bF = Fn12622(m, 8389264)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn12636(m, bF, af)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ah = Fn12636(m, bH, 8389010)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if j == 0 {
		aP = ah
		goto o
	}
	bK = Fn12636(m, ah, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	q = bK
	goto n
M:
	B = Fn12622(m, 9292596)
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
	bA = Fn12636(m, B, 9234736)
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
	V = 9292105
aN:
	W = Fn12622(m, V)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	X = Fn12636(m, W, 8809517)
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
	Y = Fn12636(m, X, 9272110)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = Fn12636(m, Y, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	bm = Fn12636(m, Z, 9272111)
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
	P = 9292105
aP:
	Q = Fn12622(m, P)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if z&256 != 0 {
		A = 8813855
		goto s
	}
	if z&64 != 0 {
		A = 8809618
		goto s
	}
	if z&128 != 0 {
		goto aQ
	}
	R = 8813395
aR:
	A = R
s:
	S = Fn12636(m, Q, A)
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
	T = Fn12636(m, S, 9272110)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = Fn12636(m, T, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	bd = Fn12636(m, U, 9272111)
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
		y = 9156928
		goto t
	}
	if x&64 != 0 {
		y = 9156880
		goto t
	}
	if x&128 != 0 {
		goto aS
	}
	L = 9156911
aT:
	y = L
t:
	N = Fn12622(m, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = Fn12636(m, N, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	a4 = Fn12636(m, O, 9272111)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	goto d
aS:
	L = 9156895
	goto aT
aO:
	P = 9355702
	goto aP
aQ:
	R = 8811478
	goto aR
aM:
	V = 9355702
	goto aN
aL:
	aa = Fn12636(m, B, 9272111)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = Fn12981(m, d+12, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ab = Fn12636(m, aa, bs)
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
	by = Fn12636(m, ad, 9272111)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = by
	goto d
aU:
	bv = *(*int32)(unsafe.Add(a, _consts[53]))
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
	ag = Fn12636(m, C, j)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[67])))
	aq = b1
	goto aI
aG:
	b = 8650987
	goto c
aF:
	b = 8870899
	goto c
ap:
	b = 9227063
	goto c
aC:
	b = 8458210
	goto c
aB:
	b = 8458186
	goto c
aA:
	b = 8458237
	goto c
aD:
	b = 8835241
	goto c
au:
	b = 9235731
	goto c
at:
	b = 9238243
	goto c
as:
	b = 9238220
	goto c
az:
	b = 8660708
	goto c
ax:
	b = 8649575
	goto c
ay:
	b = 8649552
	goto c
aw:
	b = 8660729
	goto c
aE:
	b = 8797076
	goto c
av:
	b = 8660688
	goto c
ar:
	b = 8649684
	goto c
an:
	c = 8650987
	goto b
am:
	c = 8870899
	goto b
W:
	c = 9227063
	goto b
aj:
	c = 8458210
	goto b
ai:
	c = 8458186
	goto b
ah:
	c = 8458237
	goto b
ak:
	c = 8835241
	goto b
ab:
	c = 9235731
	goto b
aa:
	c = 9238243
	goto b
Z:
	c = 9238220
	goto b
ag:
	c = 8660708
	goto b
ae:
	c = 8649575
	goto b
af:
	c = 8649552
	goto b
ad:
	c = 8660729
	goto b
al:
	c = 8797076
	goto b
ac:
	c = 8660688
	goto b
Y:
	c = 8649684
	goto b
O:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	l = cs
	goto P
u:
	aH = Fn12636(m, n, p)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[53]))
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
	cG = Fn12636(m, aG, 9245950)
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
	cw = Fn12622(m, 8389264)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn12636(m, cw, aE)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aF = Fn12636(m, cy, 8389010)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if o == 0 {
		aG = aF
		goto v
	}
	cB = Fn12636(m, aF, o)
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
	cu = Fn12636(m, n, o)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[68])))
	aK = cQ
	goto U
w:
	aX = Fn12636(m, s, u)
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
	dp = *(*int32)(unsafe.Add(a, _consts[53]))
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
	dm = Fn12636(m, aW, 9245950)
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
	dd = Fn12622(m, 8389264)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = Fn12636(m, dd, aS)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aU = Fn12636(m, df, 8389010)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if t == 0 {
		aW = aU
		goto x
	}
	di = Fn12636(m, aU, t)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	u = di
	goto w
aZ:
	da = *(*int32)(unsafe.Add(a, _consts[53]))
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
	aT = Fn12636(m, s, t)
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
func Fn13196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ao, l, z, k, A, n, u, B, C, ap, v, aq, D, E, F int32
	var f, G, ar, H, I, d, J, K, L, w, as, at, x, N, O, au int32
	var av, P, aw, ax, ay, az, aA, aB, o, Q, R, S, aC, T, U, aD int32
	var V, aE, y, W, aF, aG, p, X, Y, Z, aH, aa, ab, aI, q, r int32
	var aJ, ac, s, ad, ae, af, ag, t, ah, ai, aj, ak, b, aK, aL, aM int32
	var aN, h int32
	var e, c, i, g, al, am, an float64
	j = 0
	ao = m.G0
	l = ao - 16
	m.G0 = l
	if l0 == j {
		h = j
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		h = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		w = j
		goto d
	}
	A = 1
	n = k - A
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == A {
		goto n
	}
	v = 2
	aq = *(*int32)(unsafe.Add(a, uint32(u+k<<(uint(v)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aq
	D = k - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	E = n << (uint(v) % 32)
	F = u + E
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 1 {
		goto o
	}
	H = j
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	I = G + D<<2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if f != 0 {
		goto q
	}
	K = J
r:
	if K != 0 {
		goto s
	}
	if d != 0 {
		goto t
	}
	L = f
u:
	w = L
d:
	Fn13168(m, z, w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 8884158
	Fn13163(m, l0, 10, 9313814, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	h = j
c:
	m.G0 = l + 16
	return h
s:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	switch x - 1 {
	case 0, 8:
		goto e
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	switch N - 1 {
	case 0, 8:
		goto v
	default:
	case 2:
		y = d
		W = x
		goto w
	}
	Fn13167(m, l0, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	Fn13195(m, l0, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 0 {
		goto x
	}
	Q = 1
	R = o - Q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != Q {
		goto y
	}
	T = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	U = S + R<<2
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = aD
A:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
	W = aE
w:
	if W == 3 {
		q = f
		goto f
	}
	Fn13167(m, l0, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	Fn13195(m, l0, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p <= 0 {
		goto B
	}
	X = 1
	Y = p - X
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != X {
		goto C
	}
	aa = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = Z + Y<<2
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	q = aI
f:
	r = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ != 0 {
		b = r
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(y)+16))
	if base.F64_ne(e, e) != 0 {
		b = r
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(q)+16))
	if base.F64_ne(c, c) != 0 {
		b = r
		goto a
	}
	i = base.F64_abs(c)
	if base.F64_gt(e, float64(0)) != 0 {
		goto E
	}
	ac = -1
F:
	g = base.F64_abs(e)
	if base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto G
	}
	s = 0
H:
	if l1 == 0 {
		goto g
	}
	if l2 == 0 {
		goto g
	}
	ad = base.F64_ne(i, math.Float64frombits(uint64(0x7ff0000000000000)))
	if s != -1 {
		goto h
	}
	if base.F64_gt(c, float64(0))|ad == 0 {
		goto h
	}
	b = 1
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aK, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aM, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	h = b
	goto c
n:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	C = u + n<<2
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	w = ap
	goto d
o:
	ar = *(*int32)(unsafe.Add(a, uint32(G+E-8)))
	H = ar
	goto p
q:
	K = d
	goto r
t:
	L = d
	goto u
b:
	return 0
i:
	switch P - 1 {
	case 0, 8:
		goto I
	default:
	}
	ay = Fn13198(m, l0, base.B2i32(l1 == 0), l2, f, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	h = ay
	goto c
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	switch O - 1 {
	case 0, 8:
		goto J
	default:
		P = O
		goto i
	}
v:
	if x != 1 {
		P = N
		goto i
	}
	goto e
J:
	au = Fn13197(m, l0, l1, l2, d, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	h = au
	goto c
I:
	aw = Fn13198(m, l0, l1, l2, d, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	h = aw
	goto c
x:
	V = 0
	goto A
y:
	aC = *(*int32)(unsafe.Add(a, uint32(S+o<<2-8)))
	T = aC
	goto z
B:
	q = 0
	goto f
C:
	aH = *(*int32)(unsafe.Add(a, uint32(Z+p<<2-8)))
	aa = aH
	goto D
E:
	ac = 1
	goto F
G:
	s = ac
	goto H
g:
	if l1 == 0 {
		goto j
	}
	if l2 != 0 {
		goto j
	}
	af = 1
	if s == -1 {
		b = af
		goto a
	}
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000)))&base.F64_gt(c, float64(0)) != 0 {
		b = af
		goto a
	}
	al = math.Float64frombits(uint64(0x7ff0000000000000))
	b = base.F64_ne(i, al) & base.F64_ne(g, al) & base.F64_ge(c, e)
	goto a
h:
	ae = 1
	if s == ae {
		goto k
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto k
	}
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		b = ae
		goto a
	}
k:
	b = base.F64_gt(c, e) & ad & base.F64_ne(g, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto K
	}
	ag = -1
L:
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto M
	}
	t = 0
N:
	if l1 != 0 {
		goto l
	}
	if l2 == 0 {
		goto l
	}
	ah = 1
	ai = base.F64_gt(e, float64(0))
	if ai == 0 {
		goto m
	}
	if t == 1 {
		goto m
	}
	if base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		b = ah
		goto a
	}
m:
	aj = -1
	if base.B2i32((ai^aj)&base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000))) == 0)&base.B2i32(t == aj) != 0 {
		b = ah
		goto a
	}
	am = math.Float64frombits(uint64(0x7ff0000000000000))
	b = base.F64_ne(i, am) & base.F64_ne(g, am) & base.F64_lt(c, e)
	goto a
K:
	ag = 1
	goto L
M:
	t = ag
	goto N
l:
	if l1|l2 != 0 {
		goto O
	}
	ak = 1
	if base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000)))&base.F64_gt(e, float64(0)) != 0 {
		b = ak
		goto a
	}
	if t == -1 {
		b = ak
		goto a
	}
	an = math.Float64frombits(uint64(0x7ff0000000000000))
	b = base.F64_ne(i, an) & base.F64_ne(g, an) & base.F64_le(c, e)
	goto a
O:
	b = r
	goto a
}
func Fn13198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, v, d, k, w, x, y, z, A, e, B, l, q, C, D, n int32
	var E, F, G, H, I, J, r, K, L, N, O, P, Q, f, R, S int32
	var T, s, U, g, V, W, X, Y, Z, aa, ab, ac, ad, ae, h, af int32
	var o, t, ag, ah, p, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var i, at, au, av, u, aw, j, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, c int32
	b = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch k - 1 {
	case 0, 8:
		goto g
	default:
		c = b
	}
b:
	m.G0 = d + 16
	return c
g:
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch w - 1 {
	case 0, 8:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aG, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aI, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8813760
	Fn13163(m, l0, 11, 9313814, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = b
	goto b
i:
	Fn13167(m, l0, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn13200(m, l0, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn13167(m, l0, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn13196(m, l0, l1, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = aE
	goto b
k:
	switch k - 1 {
	case 0, 8:
		goto l
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ab, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ad, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = b
	goto b
h:
	Z = Fn13197(m, l0, l1, l2, l3, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto b
j:
	switch k - 1 {
	case 0, 8:
		goto m
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, x, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, z, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = b
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if e == 0 {
		g = b
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B <= 0 {
		g = b
		goto c
	}
	l = 0
	q = b
n:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+l)))
	n = Fn12456(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+132))
	S = *(*int32)(unsafe.Add(a, uint32(f)+128))
	Fn12202(m, R, 0, S, 12, f+136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	s = q + 1
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if s < U {
		l = l + 4
		q = s
		goto n
	}
	g = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, V, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, X, l4)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		c = g
		goto b
	}
a:
	return 0
o:
	F = Fn13194(m, l0, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn13167(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[I].(func(*base.Module, int32))(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 1
	Fn13195(m, l0, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn13199(m, l0, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn13167(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn13196(m, l0, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	g = r
	goto c
l:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if h == 0 {
		j = b
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af <= 0 {
		j = b
		goto d
	}
	o = b
	t = b
p:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+o)))
	p = Fn12456(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+132))
	au = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12202(m, at, 0, au, 12, i+136)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	u = t + 1
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if u < aw {
		o = o + 4
		t = u
		goto p
	}
	j = 0
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ax, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, az, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = j
	goto b
q:
	aj = Fn13194(m, l0, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn13167(m, l0, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[am].(func(*base.Module, int32))(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn13199(m, l0, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn13167(m, l0, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn13196(m, l0, l1, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto f
	}
	j = 1
	goto d
}
func Fn13897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1330, 8719503)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 50, 110, A, A)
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
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1342, 8719503)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 50, 110, C, C)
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
	Fn14959(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn14960(m, 8977694, aM, 8719503)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	O = 0
	Fn13931(m, l0, 80, 786691, O, O)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d = O
	goto c
b:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+540))
	Fn13588(m, cw)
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
	az = Fn15111(m, J)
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
	Fn14959(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1536, 8719503)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aF = 0
	Fn13931(m, l0, 50, 110, aF, aF)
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
	b6 = Fn15109(m, as)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn15101(m, p, b6)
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
	Fn13588(m, at)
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
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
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
	bT = Fn13597(m, bS, an)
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
	Fn13588(m, ao)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	au = j
	av = c
	goto l
n:
	Fn15844(m, b+16, f)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1400, 8719503)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	am = 0
	Fn13931(m, l0, 80, 786691, am, am)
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
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1354, 8719503)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 110, E, E)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = E
	goto c
I:
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1348, 8719503)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 50, 110, D, D)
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
	o = Fn13589(m, ae)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if o == 0 {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+540))
	Fn13588(m, by)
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
	ai = Fn13594(m, l0, l, 32)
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
	Fn15841(m, 0, 8744584, 516)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	F = Fn15853(m, l, e, 8744584, 519)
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
	Fn15841(m, F, 8977694, 1372)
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
	ab = Fn13441(m, l0, b+14)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ab == 0 {
		goto W
	}
	t = Fn13587(m)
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
	Fn15844(m, b+16, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto V
W:
	Fn15844(m, b+16, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1388, 8719503)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	G = 0
	Fn13931(m, l0, 80, 786691, G, G)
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
	Fn14959(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1413, 8719503)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	af = 0
	Fn13931(m, l0, 80, 786691, af, af)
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
	H = Fn13652(m, l0, l, e, aj, aj, b+540)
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
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
	if bB == 0 {
		goto p
	}
	goto R
ab:
	Fn14959(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1448, 8719503)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ak = 0
	Fn13931(m, l0, 50, 110, ak, ak)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
ac:
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1454, 8719503)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	al = 0
	Fn13931(m, l0, 80, 786691, al, al)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
f:
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(I)+752)))
	aO = Fn16051(m)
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
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1500, 8719503)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aq = 0
	Fn13931(m, l0, 80, 786691, aq, aq)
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
	Fn14959(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1530, 8719503)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aL = 0
	Fn13931(m, l0, 50, 110, aL, aL)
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
	co = Fn13786(m, l0, J, cg, cc-cb, aH, aK, cn, aK, ay)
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
	Fn13588(m, cq)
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
	Fn14959(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1542, 8719503)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aJ = 0
	Fn13931(m, l0, 50, 110, aJ, aJ)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, f, w, X, Y, Z, x, aa, ab, ac, ad, ae, af, ag, ah, l int32
	var ai, y, aj, ak, al, am, z, n, an, ao, ap, o, h, aq, ar, as int32
	var at, A, au, B, av, aw, ax, ay, C, az, aA, aB, aC, aD, aE, aF int32
	var D, aG, p, d, aH, aI, aJ, aK, E, aL, aM, aN, aO, F, aP, aQ int32
	var q, r, aR, aS, aT, aU, aV, aW, G, aX, e, aY, b, c, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, H, a7, a8, a9, ba, I, J, bb, bc, bd int32
	var be, K, bf, bg, bh, bi, bj, L, bk, bl, N, O, P, s, bm, bn int32
	var bo, bp, bq, br, Q, bs, bt, bu, bv, bw, R, bx, by, bz, t, bA int32
	var bB, bC, bD, bE, u, g, v, i, bF, bG, bH, j, bI, bJ, S, bK int32
	var bL, T, bM, bN, bO, bP, bQ, bR, bS, U, bT, V, bU, bV, W int32
	var bW, bX int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	w = Fn13995(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if ab == 0 {
		goto p
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if am == 1 {
		z = 2540
		goto r
	}
s:
	z = 260
r:
	n = z + l0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+116))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+40)))
	if ap&8 != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if au != 0 {
		goto c
	}
u:
	B = 0
	av = Fn13383(m, l0, B, n, B)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 < av {
		goto c
	}
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1458, 8415649)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 80, 786691, C, C)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		return 0
	}
a:
	return 0
o:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1413, 8415649)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 0
	Fn13931(m, l0, 80, w, x, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 0
g:
	return W
p:
	if f == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = Fn13992(m, l0, ac, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+664))
	if af != 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+584))
	if ag != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+744))
	l = base.B2i32(ah != 0)
i:
	if l != 0 {
		goto j
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ai != 0 {
		goto j
	}
	y = 0
	aj = Fn13593(m, l0, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		W = y
		goto g
	}
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if al == 0 {
		goto s
	}
	goto q
v:
	l = 0
	goto i
w:
	l = 1
	goto i
c:
	bW = int64(*(*int32)(unsafe.Add(a, uint32(l0)+2036)))
	aA = Fn15882(m, l1, bW, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto x
	}
y:
	Fn14959(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1497, 8415649)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 786691, D, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return 0
t:
	o = 0
z:
	h = o + n
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aq != 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if ar != 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if as != 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if at != 0 {
		goto c
	}
	A = o + 4
	if A != 32 {
		o = A
		goto z
	}
	goto u
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	d = p + 588
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if aH != 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aN == 0 {
		goto C
	}
D:
	F = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aP != 772 {
		b = F
		c = d
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if aQ&16 == 0 {
		b = F
		c = d
		goto b
	}
	q = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+1948)) = q
	r = l0 + 1916
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aR != 0 {
		b = q
		c = r
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = Fn16293(m, aS, r, 32, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 < aT {
		b = q
		c = r
		goto b
	}
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1526, 8415649)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	G = 0
	Fn13931(m, l0, 80, 786691, G, G)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return 0
x:
	aC = Fn15884(m, l1, n, 32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto A
	}
	goto y
b:
	aZ = Fn15871(m, l1, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto k
	}
	if b != 0 {
		goto E
	}
F:
	a3 = Fn15872(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto G
	}
k:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1547, 8415649)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	H = 0
	Fn13931(m, l0, 80, 786691, H, H)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	return 0
B:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aI == 772 {
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+2008))
		b = int32(uint32(aM)>>15) & 32
		c = d
		goto b
	}
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1507, 8415649)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 70, 259, E, E)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return 0
H:
	e = *(*int32)(unsafe.Add(a, uint32(p)+584))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aY != 772 {
		b = e
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1948)) = e
	if e == 0 {
		b = e
		c = d
		goto b
	}
	base.MemoryCopy(m, l0+1916, d, e)
	b = e
	c = d
	goto b
C:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if aO != 772 {
		goto H
	}
	goto D
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+116))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+40)))
	if ba&8 == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	J = *(*int32)(unsafe.Add(a, uint32(I)+256))
	if uint32(J) <= 255 {
		goto I
	}
J:
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1556, 8415649)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	K = 0
	Fn13931(m, l0, 80, 786691, K, K)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return 0
E:
	a1 = Fn15884(m, l1, c, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto k
	}
	goto F
l:
	bg = Fn15871(m, l1, 2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto K
	}
	if l0 == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if N != 0 {
		s = N
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P != 0 {
		s = P
		goto m
	}
e:
	s = 0
m:
	bm = Fn13444(m, l0, s, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto L
	}
	bo = Fn15872(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto M
	}
	bt = Fn15871(m, l1, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto N
	}
	by = Fn13991(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if t == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+116))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+40)))
	if bC&8 == 0 {
		goto O
	}
P:
	if t == 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	u = bE
R:
	if u <= 0 {
		goto d
	}
	g = 0
S:
	v = *(*int32)(unsafe.Add(a, uint32(k)+172))
	i = 0
	if v == i {
		j = i
		goto f
	}
	if g < 0 {
		j = i
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if bF <= g {
		j = i
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+g<<2)))
	j = bH
f:
	bX = int64(*(*int32)(unsafe.Add(a, uint32(j))))
	bI = Fn15882(m, l1, bX, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto T
	}
	Fn14959(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1591, 8415649)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	T = 0
	Fn13931(m, l0, 80, 786691, T, T)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 0
I:
	bb = Fn15885(m, l1, I, J, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto l
	}
	goto J
K:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1563, 8415649)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = 0
	Fn13931(m, l0, 80, 786691, L, L)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	return 0
L:
	return 0
M:
	Fn14959(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1573, 8415649)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Q = 0
	Fn13931(m, l0, 80, 786691, Q, Q)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	return 0
N:
	Fn14959(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1579, 8415649)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	R = 0
	Fn13931(m, l0, 80, 786691, R, R)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	return 0
d:
	bN = Fn15882(m, l1, 0, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto U
	}
n:
	Fn14959(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1599, 8415649)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	U = 0
	Fn13931(m, l0, 80, 786691, U, U)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	return 0
O:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if 771 < bD {
		goto d
	}
	goto P
Q:
	u = -1
	goto R
T:
	S = g + 1
	if S != u {
		g = S
		goto S
	}
	goto d
V:
	V = 0
	bU = Fn13785(m, l0, l1, 128, V, V)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	W = base.B2i32(bU != 0)
	goto g
U:
	bP = Fn15872(m, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto V
	}
	goto n
	goto n
}
func Fn15668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn15839(m, 148, 8984631, 35)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto p
	}
q:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	Fn14960(m, 8984631, 68, 8695661)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	x = 0
	Fn14961(m, 6, 524294, x, x)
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
	K = Fn15767(m, l1)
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
	Fn15841(m, bX, 8984631, 464)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	Fn15841(m, b, 8984631, 467)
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
	ad = Fn15978(m, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		goto r
	}
	Fn15841(m, b, 8984631, 43)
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
	t = 8560992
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
	A = 8561138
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
	r = 8560758
b:
	Fn14959(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	Fn14960(m, 8984631, q, 8695661)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 0 {
		goto ai
	}
	W = 9355702
aj:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	Fn14961(m, 6, 193, r, s)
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
	r = 8560421
	goto b
ad:
	q = 315
	r = 8560803
	goto b
ae:
	L = 0
	goto af
d:
	E = 8561067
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
	r = 8560685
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
	r = 8560963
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
	O = 8561103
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
	Q = 8561030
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
	r = 8560612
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
	r = 8560497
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
	r = 8561442
	goto b
o:
	if J == 0 {
		goto ap
	}
	goto h
aq:
	q = 425
	r = 8561633
	goto b
ar:
	q = 431
	r = 8561507
	goto b
as:
	q = 437
	r = 8561573
	goto b
at:
	v = b
	goto f
ai:
	W = y
	goto aj
}
func Fn15830(m *base.Module, l0 int32) {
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
	as = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if as == 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if at&1 == 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if au&1 != 0 {
		goto f
	}
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, _consts[73]))
	if aw != -1 {
		goto q
	}
r:
	aF = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn16043(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	aH = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn16043(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	aJ = 25697080
	D = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(D) <= 255 {
		goto s
	}
t:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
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
	bm = Fn16044(m, 25696040, 9589)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		l = i
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, _consts[78]))
	if bo == 0 {
		l = i
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, _consts[79]))
	if bp == 0 {
		l = i
		goto g
	}
	bq = 25696048
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	br = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, _consts[80])) = br
	bs = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn16037(m, bs)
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
	Fn16448(m, d)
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
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	c = Fn16443(m, X)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	if c == 0 {
		goto l
	}
	g = Fn16444(m)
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
	*(*int32)(unsafe.Add(a, _consts[81])) = bU
	bV = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn16037(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn16448(m, X)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if g != 0 {
		goto J
	}
K:
	Fn16460(m, g, 9592)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
l:
	m.G0 = h + 16
	bZ = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn16036(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn16448(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn16448(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn15734(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn16043(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if b9 != 0 {
		goto L
	}
M:
	Fn15834(m, 0, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = 25508364
	al = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(al) <= 255 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[73])) = -1
	cj = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn16043(m, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	Fn16060(m, 6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn16060(m, 2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn16060(m, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn16060(m, -1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[86]))
	if w != 0 {
		goto P
	}
Q:
	Fn16460(m, w, 9806)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	if x != 0 {
		goto R
	}
S:
	Fn16460(m, x, 10220)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn16448(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn16043(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = y
	*(*int32)(unsafe.Add(a, _consts[87])) = y
	*(*int32)(unsafe.Add(a, _consts[89])) = y
	ao = *(*int32)(unsafe.Add(a, _consts[90]))
	if ao != 0 {
		goto T
	}
U:
	cD = *(*int32)(unsafe.Add(a, _consts[91]))
	Fn16043(m, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	cF = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn16043(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	cH = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn15734(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = ap
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(ap)
f:
	cJ = m.G0
	m.G0 = cJ + 32
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(z) <= 255 {
		goto V
	}
	j = 0
W:
	ay = *(*int32)(unsafe.Add(a, _consts[73]))
	if ay != -1 {
		goto X
	}
Y:
	Fn15832(m, 0, j)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15833(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15841(m, j, 8986144, 274)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if aC == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(B) <= 255 {
		goto Z
	}
	q = 0
aa:
	if q == 0 {
		goto h
	}
	Fn16033(m, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(C) <= 255 {
		goto ab
	}
h:
	goto r
V:
	ax = *(*int32)(unsafe.Add(a, uint32(z<<3)+uint32(_consts[96])))
	j = ax
	goto W
X:
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(A) <= 255 {
		goto ac
	}
ad:
	goto Y
ac:
	*(*int32)(unsafe.Add(a, uint32(A<<3)+uint32(_consts[96]))) = 0
	goto ad
a:
	return
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[96])))
	q = aD
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[96]))) = 0
	goto h
s:
	*(*int32)(unsafe.Add(a, _consts[76])) = 257
	E = D << 3
	F = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96]))) = F
	*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[97]))) = uint8(F)
	goto t
u:
	G = *(*int32)(unsafe.Add(a, _consts[98]))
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
	aM = Fn16044(m, 25699388, 10321)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, _consts[99]))
	if aO == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, _consts[100]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ == 1) != 0 {
		*(*int32)(unsafe.Add(a, _consts[98])) = 0
	}
n:
	aR = m.G0
	b = aR - 144
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, _consts[101]))
	if I == -1 {
		goto b
	}
	aS = Fn12035(m, I, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto b
	}
	cK = *(*int64)(unsafe.Add(a, _consts[102]))
	cL = *(*int64)(unsafe.Add(a, uint32(b)))
	if cK != cL {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, _consts[103]))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cM != cN {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = *(*int32)(unsafe.Add(a, _consts[104]))
	if 512 <= uint32(aU^aV) {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, _consts[105]))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cO != cP {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[101]))
	aX = Fn12021(m, aW)
	a = m.M
b:
	J = -1
	*(*int32)(unsafe.Add(a, _consts[101])) = J
	K = *(*int32)(unsafe.Add(a, _consts[106]))
	if K == J {
		goto c
	}
	aY = Fn12035(m, K, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, _consts[107]))
	cR = *(*int64)(unsafe.Add(a, uint32(b)))
	if cQ != cR {
		goto c
	}
	cS = *(*int64)(unsafe.Add(a, _consts[108]))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cS != cT {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = *(*int32)(unsafe.Add(a, _consts[109]))
	if 511 < uint32(a0^a1) {
		goto c
	}
	cU = *(*int64)(unsafe.Add(a, _consts[110]))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cU != cV {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[106]))
	a3 = Fn12021(m, a2)
	a = m.M
c:
	L = -1
	*(*int32)(unsafe.Add(a, _consts[106])) = L
	N = *(*int32)(unsafe.Add(a, _consts[111]))
	if N == L {
		goto d
	}
	a4 = Fn12035(m, N, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == -1 {
		goto d
	}
	cW = *(*int64)(unsafe.Add(a, _consts[112]))
	cX = *(*int64)(unsafe.Add(a, uint32(b)))
	if cW != cX {
		goto d
	}
	cY = *(*int64)(unsafe.Add(a, _consts[113]))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cY != cZ {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, _consts[114]))
	if 511 < uint32(a6^a7) {
		goto d
	}
	c0 = *(*int64)(unsafe.Add(a, _consts[115]))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c0 != c1 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[111]))
	a9 = Fn12021(m, a8)
	a = m.M
d:
	O = -1
	*(*int32)(unsafe.Add(a, _consts[111])) = O
	P = *(*int32)(unsafe.Add(a, _consts[116]))
	if P == O {
		goto e
	}
	ba = Fn12035(m, P, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == -1 {
		goto e
	}
	c2 = *(*int64)(unsafe.Add(a, _consts[117]))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)))
	if c2 != c3 {
		goto e
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[118]))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if c4 != c5 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, _consts[119]))
	if 511 < uint32(bc^bd) {
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, _consts[120]))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c6 != c7 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[116]))
	bf = Fn12021(m, be)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, _consts[116])) = -1
	m.G0 = b + 144
	bg = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn16043(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[121]))
	if Q != 0 {
		goto ae
	}
af:
	bj = 0
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(bj)
	goto v
ae:
	Fn16296(m, Q)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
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
	Fn15841(m, bB, 8985552, 575)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15841(m, bD, 8985552, 576)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15841(m, e, 8985552, 577)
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
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9591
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
	bQ = Fn16457(m, g, o)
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
	Fn16448(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9591
	goto K
L:
	ag = *(*int32)(unsafe.Add(a, _consts[122]))
	if ag != 0 {
		goto ar
	}
as:
	Fn15836(m, 25696076)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15756(m, 25696076)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15804(m, 25696076)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn16043(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
	cf = 25696240
	ai = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(ai) <= 255 {
		goto at
	}
au:
	cg = 0
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(cg)
	goto M
ar:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ah
	*(*int32)(unsafe.Add(a, _consts[122])) = ah
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[124])) = 257
	aj = ai << 3
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[96]))) = ak
	*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[97]))) = uint8(ak)
	goto au
N:
	*(*int32)(unsafe.Add(a, _consts[73])) = 257
	am = al << 3
	an = 0
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[96]))) = an
	*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[97]))) = uint8(an)
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 9805
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 10219
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(ao)+48)) = 0
	cv = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn15739(m, cv, 10200)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn15739(m, cx, 10201)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn15739(m, cz, 10202)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn15734(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	goto U
}
func Fn17345(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
						a2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(D)%32))&e)+uint32(_consts[125])))
						E = 22
						a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(E)%32))&e)+uint32(_consts[126])))
						F = 6
						a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(F)%32))&e)+uint32(_consts[127])))
						G = 255
						r = 2
						a5 = *(*int32)(unsafe.Add(a, uint32(C&G<<(uint(r)%32))+uint32(_consts[128])))
						ao = a2 ^ a3 ^ a4 ^ a5
						a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
						ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						H = a6 ^ (int32(uint32((ae^base.I32_rotr(ae, p))&q)>>(uint(d)%32)) ^ base.I32_rotr(ae, d))
						a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(D)%32))&e)+uint32(_consts[125])))
						a8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(E)%32))&e)+uint32(_consts[126])))
						a9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(F)%32))&e)+uint32(_consts[127])))
						ba = *(*int32)(unsafe.Add(a, uint32(H&G<<(uint(r)%32))+uint32(_consts[128])))
						ap = a7 ^ a8 ^ a9 ^ ba
						aq = ao ^ ap
						bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
						af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						I = bb ^ (int32(uint32((af^base.I32_rotr(af, p))&q)>>(uint(d)%32)) ^ base.I32_rotr(af, d))
						bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(D)%32))&e)+uint32(_consts[125])))
						bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(E)%32))&e)+uint32(_consts[126])))
						be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&e)+uint32(_consts[127])))
						bf = *(*int32)(unsafe.Add(a, uint32(I&G<<(uint(r)%32))+uint32(_consts[128])))
						ar = bc ^ bd ^ be ^ bf ^ ap
						bg = *(*int32)(unsafe.Add(a, uint32(l2)))
						ag = *(*int32)(unsafe.Add(a, uint32(l0)))
						J = bg ^ (int32(uint32((ag^base.I32_rotr(ag, p))&q)>>(uint(d)%32)) ^ base.I32_rotr(ag, d))
						bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(D)%32))&e)+uint32(_consts[125])))
						bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(E)%32))&e)+uint32(_consts[126])))
						bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(F)%32))&e)+uint32(_consts[127])))
						bk = *(*int32)(unsafe.Add(a, uint32(J&G<<(uint(r)%32))+uint32(_consts[128])))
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
							bp = *(*int32)(unsafe.Add(a, uint32(u&j<<(uint(h)%32))+uint32(_consts[125])))
							k = 6
							b = 1020
							bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(k)%32))&b)+uint32(_consts[126])))
							l = 14
							br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(l)%32))&b)+uint32(_consts[128])))
							n = 22
							bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(n)%32))&b)+uint32(_consts[127])))
							aA = bp ^ (bq ^ (br ^ bs))
							bt = *(*int32)(unsafe.Add(a, uint32(s&j<<(uint(h)%32))+uint32(_consts[125])))
							bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(k)%32))&b)+uint32(_consts[126])))
							bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(l)%32))&b)+uint32(_consts[128])))
							bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(n)%32))&b)+uint32(_consts[127])))
							aB = bt ^ (bu ^ (bv ^ bw))
							aC = aA ^ aB
							bx = *(*int32)(unsafe.Add(a, uint32(t&j<<(uint(h)%32))+uint32(_consts[125])))
							by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(k)%32))&b)+uint32(_consts[126])))
							bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(l)%32))&b)+uint32(_consts[128])))
							bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(n)%32))&b)+uint32(_consts[127])))
							aD = bx ^ (by ^ (bz ^ bA))
							aj = aC ^ aD
							w = 16
							K = -16711936
							g = 8
							bB = *(*int32)(unsafe.Add(a, uint32(v&j<<(uint(h)%32))+uint32(_consts[125])))
							bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(k)%32))&b)+uint32(_consts[126])))
							bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(l)%32))&b)+uint32(_consts[128])))
							bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(n)%32))&b)+uint32(_consts[127])))
							aE = bB ^ (bC ^ (bD ^ bE)) ^ aB
							aF = aE ^ aD
							aG = aC ^ aF
							aH = int32(uint32((aj^base.I32_rotr(aj, w))&K)>>(uint(g)%32)) ^ base.I32_rotr(aj, g) ^ aG
							bF = *(*int32)(unsafe.Add(a, uint32(i)))
							aI = aE ^ aA
							aJ = 16711935
							aK = aI<<(uint(g)%32)&K | int32(uint32(aI)>>(uint(g)%32))&aJ
							L = aH ^ bF ^ aK
							bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(l)%32))&b)+uint32(_consts[125])))
							bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(n)%32))&b)+uint32(_consts[126])))
							bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(k)%32))&b)+uint32(_consts[127])))
							bJ = *(*int32)(unsafe.Add(a, uint32(L&j<<(uint(h)%32))+uint32(_consts[128])))
							aL = bG ^ bH ^ bI ^ bJ
							aM = aK ^ aG
							aN = base.I32_rotl(aF, w)
							aO = aH ^ aN
							aP = 12
							ak = i - aP
							bK = *(*int32)(unsafe.Add(a, uint32(ak+g)))
							N = aM ^ (aO ^ bK)
							bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(l)%32))&b)+uint32(_consts[125])))
							bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(n)%32))&b)+uint32(_consts[126])))
							bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(k)%32))&b)+uint32(_consts[127])))
							bO = *(*int32)(unsafe.Add(a, uint32(N&j<<(uint(h)%32))+uint32(_consts[128])))
							aQ = bL ^ bM ^ bN ^ bO
							aR = aL ^ aQ
							al = 4
							bP = *(*int32)(unsafe.Add(a, uint32(ak+al)))
							O = bP ^ aN ^ aM
							bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(l)%32))&b)+uint32(_consts[125])))
							bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(n)%32))&b)+uint32(_consts[126])))
							bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(k)%32))&b)+uint32(_consts[127])))
							bT = *(*int32)(unsafe.Add(a, uint32(O&j<<(uint(h)%32))+uint32(_consts[128])))
							aS = bQ ^ bR ^ bS ^ bT ^ aQ
							bU = *(*int32)(unsafe.Add(a, uint32(ak)))
							P = aO ^ bU
							bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(l)%32))&b)+uint32(_consts[125])))
							bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(n)%32))&b)+uint32(_consts[126])))
							bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(k)%32))&b)+uint32(_consts[127])))
							bY = *(*int32)(unsafe.Add(a, uint32(P&j<<(uint(h)%32))+uint32(_consts[128])))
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
						b7 = int32(*(*uint8)(unsafe.Add(a, uint32(z&Q<<(uint(R)%32))+uint32(_consts[125]))))
						S = 6
						f = 1020
						b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(S)%32))&f)+uint32(_consts[126])))
						T = 65280
						U = 14
						b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(U)%32))&f)+uint32(_consts[128])))
						V = 16711680
						W = 22
						ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(W)%32))&f)+uint32(_consts[127])))
						o = 24
						X = b6 ^ (b7 | (b8<<(uint(c)%32)&T | (b9<<(uint(c)%32)&V | ca<<(uint(o)%32))))
						*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(X)
						cb = int32(*(*uint8)(unsafe.Add(a, uint32(x&Q<<(uint(R)%32))+uint32(_consts[125]))))
						cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(S)%32))&f)+uint32(_consts[126])))
						cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(U)%32))&f)+uint32(_consts[128])))
						ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(W)%32))&f)+uint32(_consts[127])))
						Y = b5 ^ (cb | (cc<<(uint(c)%32)&T | (cd<<(uint(c)%32)&V | ce<<(uint(o)%32))))
						*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(Y)
						cf = int32(*(*uint8)(unsafe.Add(a, uint32(A&Q<<(uint(R)%32))+uint32(_consts[125]))))
						cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(S)%32))&f)+uint32(_consts[126])))
						ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(U)%32))&f)+uint32(_consts[128])))
						ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(W)%32))&f)+uint32(_consts[127])))
						Z = b4 ^ (cf | (cg<<(uint(c)%32)&T | (ch<<(uint(c)%32)&V | ci<<(uint(o)%32))))
						*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(Z)
						cj = int32(*(*uint8)(unsafe.Add(a, uint32(y&Q<<(uint(R)%32))+uint32(_consts[125]))))
						ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(S)%32))&f)+uint32(_consts[126])))
						cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(U)%32))&f)+uint32(_consts[128])))
						cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(W)%32))&f)+uint32(_consts[127])))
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
func Fn17463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, bj, bk, ae, af, ag, bl, bm, ah, bn, c, p, ai, q, bo, aj int32
	var bp, bq, ak, br, b, al, bs, bt, bu, am, r, E, s, t, bv, bw int32
	var bx, F, an, ao, G, f, j, k, ap, l, aq, by, ar, H, bz, I int32
	var bA, as, bB, J, u, bC, at, bD, bE, bF, bG, au, av, v, aw, ax int32
	var bH, bI, bJ, ay, n, az, aA, bK, aB, K, bL, aC, bM, aD, bN, L int32
	var N, aE, bO, aF, bP, bQ, bR, bS, O, aG, aH, bT, g, aI, bU int32
	var aJ, bV, bW, bX, bY, aK, aL, bZ, b0, h, b1, P, d, b2, Q, aM int64
	var aN, w, aO, aP, x, aQ, y, aR, aS, z, aT, aU, aV, aW, aX, R int64
	var A, aY, aZ, B, C, S, T, a0, a1, U, a2, a3, a4, a5, a6, b3 int64
	var b4, a7, a8, b5, b6, b7, b8, b9, ca, a9, cb, D, cc, V, cd, ce int64
	var cf, cg, W, ba, ch, bb, o, ci, cj, ck, cl, cm, cn, bc, i, X int64
	var Y, Z, aa, ab, ac, ad, bd, co, be, cp, cq, bf, cr, bg, cs, ct int64
	var bh, bi, cu, cv, cw, cx, cy, cz, cA, cB int64
	e = 0
	aJ = 0
	bj = m.G0
	m.G0 = bj - 32
	bk = m.G0
	if bk < e {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ae == 0 {
		g = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if af == 0 {
		g = e
		goto b
	}
	if uint32(l5) < 16 {
		g = e
		goto b
	}
	if l4 == 0 {
		g = e
		goto b
	}
	if l1 == 0 {
		g = e
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ag&4 == 0 {
		g = e
		goto b
	}
	if 16777217 <= uint32(l5) {
		goto f
	}
	c = l0 + 388
	p = l0 + 32
	ai = 1
	q = int32(uint32(ag)>>(uint(ai)%32)) & ai
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if bo != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if ak != 0 {
		aH = ak
		goto d
	}
	br = m.G0
	b = br - 32
	m.G0 = b
	if uint32(l5) < 16 {
		goto h
	}
	bV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	al = b + 16
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[bt].(func(*base.Module, int32, int32, int32))(m, al, al, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l5&15 != 0 {
		goto i
	}
	am = l5
j:
	if q != 0 {
		goto k
	}
	r = am
l:
	if 16 <= uint32(r) {
		goto m
	}
	f = r
	j = l1
	k = l4
	a5 = aJ
	a6 = aJ
n:
	if q != 0 {
		goto o
	}
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	D = 16
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	V = 24
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	W = 8
	ba = 32
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	bb = 1
	o = a9<<63 | int64(uint64(base.I64_extend_i32_u(au)|(cb<<(uint(D)%64)|cc<<(uint(V)%64)|(cd|(ce<<(uint(D)%64)|cf<<(uint(V)%64)|cg<<(uint(W)%64)))<<(uint(ba)%64)|ch<<(uint(W)%64)))>>(uint(bb)%64))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	bc = int64(uint64(ci<<40|(cj|(base.I64_extend_i32_u(av<<24)|ck<<(uint(D)%64)))<<(uint(ba)%64)|cl<<(uint(V)%64)|cm<<(uint(D)%64)|cn<<(uint(W)%64)|a9) >> (uint(bb) % 64))
	if au&1 != 0 {
		goto p
	}
	i = bc
q:
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	bd = i<<(uint(X)%64) | i&Y<<(uint(Z)%64) | (i&aa<<(uint(ab)%64) | i&ac<<(uint(ad)%64)) | (int64(uint64(i)>>(uint(ad)%64))&ac | int64(uint64(i)>>(uint(ab)%64))&aa | (int64(uint64(i)>>(uint(Z)%64))&Y | int64(uint64(i)>>(uint(X)%64))))
	co = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd ^ co
	v = base.I32_wrap_i64(o)
	aw = 8
	ax = 24
	be = int64(uint64(o)>>(uint(Z)%64))&Y | (int64(uint64(o)>>(uint(ad)%64))&ac | (int64(uint64(o)>>(uint(ab)%64))&aa | int64(uint64(o)>>(uint(X)%64)))) | base.I64_extend_i32_u(v<<(uint(aw)%32)&16711680|v<<(uint(ax)%32)|int32(uint32(v)>>(uint(aw)%32))&65280|int32(uint32(v)>>(uint(ax)%32)))<<32
	cp = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be ^ cp
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bI].(func(*base.Module, int32, int32, int32))(m, b, b, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	bf = cq ^ bd
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	cr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bg = cr ^ be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	if f != 0 {
		goto r
	}
	bh = bf
	bi = bg
s:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh ^ cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi ^ cv
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bR].(func(*base.Module, int32, int32, int32))(m, b, b, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw ^ cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy ^ cz
	O = j
t:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(O))) = cB
u:
	aG = 0
v:
	m.G0 = b + 32
	if aG == 0 {
		goto c
	}
	g = e
b:
	aI = g
w:
	bU = m.G0
	m.G0 = bU + 32
	return aI
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8976684, 142, 8607021)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 57, 148, ah, ah)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		aI = 0
		goto w
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	g = 1
	goto b
d:
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l4, l1, l5, ae, af, p, q)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aj != 0 {
		aH = aj
		goto d
	}
	bp = Fn17301(m, c, p, l4, l1, l5, q)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto c
	}
	g = e
	goto b
h:
	aG = -1
	goto v
i:
	am = l5 - 16
	goto j
k:
	r = l5
	goto l
m:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	E = r
	s = l1
	t = l4
	aK = bX
	aL = bY
x:
	bZ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ ^ aL
	b0 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0 ^ aK
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bw].(func(*base.Module, int32, int32, int32))(m, b, b, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)))
	P = h ^ b1
	*(*int64)(unsafe.Add(a, uint32(s))) = P
	d = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Q = d ^ b2
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	if E == 16 {
		goto u
	}
	aM = 56
	aN = h << (uint(aM) % 64)
	w = 65280
	aO = 40
	aP = aN | h&w<<(uint(aO)%64)
	x = 16711680
	aQ = 24
	y = 4278190080
	aR = 8
	aS = int64(uint64(h) >> (uint(aM) % 64))
	z = aP | (h&x<<(uint(aQ)%64) | h&y<<(uint(aR)%64)) | (int64(uint64(h)>>(uint(aR)%64))&y | int64(uint64(h)>>(uint(aQ)%64))&x | (aS | int64(uint64(h)>>(uint(aO)%64))&w))
	aT = int64(uint64(z) >> 25)
	aU = int64(uint64(z) >> 9)
	aV = int64(uint64(aN) >> 57)
	if d&72057594037927936 == 0 {
		goto y
	}
	aW = aV ^ 225
z:
	aX = aT&x | aU&y | (aT&255|(aU&w|(z<<7&x|z<<23&y)))<<32 | int64(uint64(aP)>>41)&w | aW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	R = 56
	A = 65280
	aY = 40
	aZ = d<<(uint(R)%64) | d&A<<(uint(aY)%64)
	B = 16711680
	C = 24
	S = 4278190080
	T = 8
	a0 = aZ | (d&B<<(uint(C)%64) | d&S<<(uint(T)%64)) | (int64(uint64(d)>>(uint(T)%64))&S | int64(uint64(d)>>(uint(C)%64))&B | (int64(uint64(d)>>(uint(aY)%64))&A | int64(uint64(d)>>(uint(R)%64))))
	a1 = int64(uint64(a0) >> 1)
	U = aS<<63 | a1
	a2 = int64(uint64(U) >> (uint(C) % 64))
	a3 = int64(uint64(U) >> (uint(T) % 64))
	a4 = a2&B | a3&S | (a2&255|(a3&A|(a0<<7&B|a1<<(uint(C)%64))))<<32 | int64(uint64(aZ)>>41)&A | int64(uint64(U)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	F = 16
	an = t + F
	ao = s + F
	G = E - F
	if 15 < uint32(G) {
		E = G
		s = ao
		t = an
		aK = a4
		aL = aX
		goto x
	}
	f = G
	j = ao
	k = an
	a5 = P
	a6 = Q
	goto n
y:
	aW = aV
	goto z
o:
	if f != 0 {
		goto A
	}
	a7 = a5
	a8 = a6
B:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7 ^ b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8 ^ b6
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bF].(func(*base.Module, int32, int32, int32))(m, b, b, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7 ^ b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9 ^ ca
	O = j - 16
	goto t
A:
	ap = 0
	if f != 1 {
		goto C
	}
	u = ap
D:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
	at = b + u
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(j+u))) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bC)
E:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)))
	a7 = b4
	a8 = b3
	goto B
C:
	l = ap
F:
	aq = k + l
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ar = j + l
	H = b + l
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(by)
	I = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	as = H + I
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(ar+I))) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bA)
	J = l + 2
	if f&14 != J {
		l = J
		goto F
	}
	if f&1 == 0 {
		goto E
	}
	u = J
	goto D
p:
	i = bc&72057594037927935 | base.I64_extend_i32_u(int32(uint32(av&254)>>1)^225)<<56
	goto q
r:
	ay = 0
	if f != 1 {
		goto G
	}
	N = ay
H:
	aE = N + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(k+aE))))
	aF = b + N
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE+j))) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bO)
I:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = ct
	bi = cs
	goto s
G:
	n = ay
J:
	az = k + n
	aA = 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(az+aA))))
	aB = j + n
	K = b + n
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(aB+aA))) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bK)
	aC = 17
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az+aC))))
	aD = K + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aB+aC))) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bM)
	L = n + 2
	if f&14 != L {
		n = L
		goto J
	}
	if f&1 == 0 {
		goto I
	}
	N = L
	goto H
}
func Fn17653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, a0, b, y, V, z, a1, a2, W, X, Y, a3, a4, a5, a6, Z int32
	var A, r, B, a7, aa, ab, C, a8, D, ac, E, ad, a9, ba, bb, ae int32
	var F, af, bc, bd, be, ag, bf, bg, ah, G, bh, e, H, I, s, J int32
	var t, K, bi, ai, u, h, aj, l, ak, al, i, L, j, am, k, an int32
	var ao, N, ap, aq, ar, O, as, at, au, P, av, aw, ax, Q, ay, az int32
	var aA, R, aB, aC, aD, S, aE, aF, aG, T, aH, aI, aJ, bj, bk, U int32
	var bl, f, bm, p, bn, n, q, bo, o, bp, bq, br, aK, aL, bs, bt int32
	var bu, bv, aM, v, bw, aN, w, aO, aP, bx, aQ, by, aR, bz, bA, aS int32
	var aT, aU, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, g, aV int32
	var bN, bO, aW, aX, aY, aZ, bP, bQ, bR, bS, bT, bU, d int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var x, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq int64
	c = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(y)+28))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn15848(m, a1, 32, 8976916, 773)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l1 != X {
		goto h
	}
	Y = W
i:
	if Y != 0 {
		d = c
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if a3 != 0 {
		d = c
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	if l2 != a5 {
		d = c
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if a6 != 0 {
		C = c
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	r = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	B = Fn15747(m, A+r<<1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = B
	if B == 0 {
		C = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = r
	aa = 10
	ab = B + A<<(uint(aa)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ab + r<<(uint(aa)%32)
	C = 1
e:
	if C == 0 {
		d = c
		goto b
	}
	if l2 < 0 {
		d = c
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if uint32(l2) < 32 {
		d = c
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	if l2 < 64 {
		d = c
		goto b
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b2
	if l2 < 128 {
		d = c
		goto b
	}
	if a8 == 4 {
		goto j
	}
	D = 11370
k:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	ac = 128
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 - ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + ac
	if V != 0 {
		goto l
	}
m:
	if z != 0 {
		goto n
	}
o:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bj != 0 {
		d = c
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if bk != 0 {
		goto f
	}
	U = Fn15838(m, l2, 8976916, 809)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = U
	if U == 0 {
		d = c
		goto b
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, U, l1, l2)
f:
	f = 0
	bm = m.G0
	p = bm - 16
	m.G0 = p
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	q = Fn15743(m, n, 1024, 8744640, 35)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	if q != 0 {
		goto p
	}
	aW = f
q:
	m.G0 = p + 16
	if aW == 0 {
		goto g
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aX = 56
	ce = *(*int64)(unsafe.Add(a, uint32(l0+aX)))
	cf = *(*int64)(unsafe.Add(a, uint32(b+32)))
	aY = -64
	cg = *(*int64)(unsafe.Add(a, uint32(l0-aY)))
	ch = *(*int64)(unsafe.Add(a, uint32(b+40)))
	aZ = 72
	ci = *(*int64)(unsafe.Add(a, uint32(l0+aZ)))
	cj = *(*int64)(unsafe.Add(a, uint32(b+48)))
	ck = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	cl = *(*int64)(unsafe.Add(a, uint32(b+aX)))
	cm = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	cn = *(*int64)(unsafe.Add(a, uint32(b-aY)))
	co = *(*int64)(unsafe.Add(a, uint32(l0+96)))
	cp = *(*int64)(unsafe.Add(a, uint32(b+aZ)))
	cq = *(*int64)(unsafe.Add(a, uint32(l0+104)))
	if cb^cc|(cd^ce)|(cf^cg|(ch^ci))|(cj^ck|(cl^cm)|(cn^co|(cp^cq))) != 0 {
		goto g
	}
	d = 1
b:
	m.G0 = b + 96
	return d
a:
	return 0
h:
	Y = X
	goto i
j:
	D = 11369
	goto k
d:
	d = c
	goto b
l:
	E = 0
	ad = V
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ba = m.T0[D].(func(*base.Module, int32, int32) int32)(m, a9+E, b+4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto d
	}
	ae = ad - 1
	if ae != 0 {
		E = E + 1024
		ad = ae
		goto r
	}
	goto m
n:
	F = 0
	af = z
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	bd = m.T0[D].(func(*base.Module, int32, int32) int32)(m, bc+F, b+4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto d
	}
	ag = af - 1
	if ag != 0 {
		F = F + 1024
		af = ag
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = bg
	G = c
t:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = bf + G<<10
	H = ah
	I = 0
u:
	if uint32(H) < 13 {
		d = c
		goto b
	}
	s = 13
	J = H - s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	t = I + bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + s
	K = 12
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t+K))))
	ai = 8
	u = *(*int32)(unsafe.Add(a, uint32(t+ai)))
	h = 4096
	x = *(*int64)(unsafe.Add(a, uint32(t)))
	aj = base.I32_wrap_i64(x)
	l = 8191
	ak = aj & l
	al = h - ak
	i = 31
	L = al >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	j = -1
	am = L ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	k = 8384513
	*(*int32)(unsafe.Add(a, uint32(e))) = am&al | L&(k-ak)
	an = int32(uint32(aj)>>(uint(s)%32)) & l
	ao = h - an
	N = ao >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	ap = N ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ap&ao | N&(k-an)
	aq = base.I32_wrap_i64(int64(uint64(x)>>26)) & l
	ar = h - aq
	O = ar >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	as = O ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(e+ai))) = as&ar | O&(k-aq)
	at = base.I32_wrap_i64(int64(uint64(x)>>39)) & l
	au = h - at
	P = au >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	av = P ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	*(*int32)(unsafe.Add(a, uint32(e+K))) = av&au | P&(k-at)
	aw = base.I32_wrap_i64(int64(uint64(x)>>52)) | u<<(uint(K)%32)&h
	ax = h - aw
	Q = ax >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	ay = Q ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ay&ax | Q&(k-aw)
	az = int32(uint32(u)>>1) & l
	aA = h - az
	R = aA >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	aB = R ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aB&aA | R&(k-az)
	aC = int32(uint32(u)>>14) & l
	aD = h - aC
	S = aD >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	aE = S ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aE&aD | S&(k-aC)
	aF = bi<<5 | int32(uint32(u)>>27)
	aG = h - aF
	T = aG >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	aH = T ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(e+28))) = aH&aG | T&(k-aF)
	aI = I + s
	if aI != 416 {
		e = e + 32
		H = J
		I = aI
		goto u
	}
	aJ = G + 1
	if aJ != z {
		ah = J
		G = aJ
		goto t
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	o = Fn15015(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if o == 0 {
		g = f
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bq != 0 {
		g = f
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(br)+24))
	aL = Fn15743(m, aK, 1024, 8744640, 35)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aL
	if aL == 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aK
	bt = Fn17677(m, l0, o, l0+160, p+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		g = f
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n != bv {
		g = f
		goto c
	}
	if n != 0 {
		goto v
	}
w:
	bB = Fn17649(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		g = f
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = Fn15018(m, o, bG, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		g = f
		goto c
	}
	bJ = Fn15023(m, o, bD, bF)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 1 {
		g = f
		goto c
	}
	bL = Fn15028(m, o, l0+48, 64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = base.B2i32(bL == 1)
c:
	aV = n << 10
	if aV != 0 {
		goto x
	}
y:
	Fn15841(m, q, 8744640, 53)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15016(m, o)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aW = g
	goto q
v:
	aM = n
	v = 0
z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aN = 0
	w = aN
	aO = aN
A:
	aP = q + v + w
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = bw + v + w
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aR))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR))))
	aS = aO | (bx ^ by) | (bz ^ bA)
	aT = w + 2
	if 1024 != aT {
		w = aT
		aO = aS
		goto A
	}
	if aS != 0 {
		g = f
		goto c
	}
	aU = aM - 1
	if aU != 0 {
		aM = aU
		v = v + 1024
		goto z
	}
	goto w
x:
	base.MemoryFill(m, q, int32(0), aV)
	goto y
g:
	Fn14959(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14960(m, 8976916, 820, 8864920)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	Fn14961(m, 57, 158, 8450479, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn17674(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn17920(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, a1, b, a2, a3, A, a4, o, q, a5, a6, a7, a8, a9, e, ba int32
	var bb, r, bc, bd, s, be, ac, t, bf, ad, bg, c, bh, f, u, bi int32
	var bj, v, bk, bl, bm, B, ae, bn, bo, bp, bq, br, C, af, ag, ah int32
	var D, w, E, F, l, G, H, I, ai, bs, aj, ak, al, am, an, ao int32
	var ap, aq, J, ar, as, bt, bu, bv, at, au, K, av, aw, ax, ay, L int32
	var az, aA, bw, N, O, P, n, Q, R, aB, aC, bx, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, S, aL, aM, by, bz, bA, aN, aO, T, aP, aQ, aR int32
	var aS, U, aT, aU, bB, V, aV, bC, bD, bE, bF, bG, bH, W, aW, k int32
	var x, y, aX, aY, X, Y, bI, bJ, aZ, bK, bL, bM, a0, bN, bO, bP int32
	var z, p, g, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, i int32
	var b3, b4, b5, b6, b7, b8, b9, ca, j, cb, cc, cd, ce, cf, cg, ch int64
	var ci, Z, aa, ab, cj, ck, cl, cm, cn, co, cp, cq int64
	d = 0
	a1 = m.G0
	b = a1 + -64
	m.G0 = b
	if l0 == d {
		i = d
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a2 != 0 {
		i = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a3 != 0 {
		i = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a4 != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+52))
	a8 = Fn16289(m, a6, b, 64, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 <= 0 {
		i = d
		goto b
	}
j:
	e = Fn15015(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if e == 0 {
		i = d
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)+16))
	r = Fn15838(m, bb, 8980122, 1944)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	s = Fn15838(m, bd, 8980122, 1945)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	if s == 0 {
		goto d
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l0 + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 56
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+40))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = j
	ad = bf << 9
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad + r
	bg = m.G0
	c = bg - 528
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(t)+32))
	f = *(*int32)(unsafe.Add(a, uint32(t)+40))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ac)
	cb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ce
	u = 1
	bi = Fn17921(m, c - -64, c+16, 33, e, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		g = u
		h = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cf = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(v))) = ci
	bk = Fn17918(m, e, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		g = u
		h = d
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bh == 1454 {
		goto k
	}
	B = 11581
l:
	ae = c + 96
	bn = Fn17924(m, bm, B, c+15, ae, f, e, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		g = u
		h = d
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = Fn17924(m, bp, B, c+15, ae, f, e, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		g = u
		h = d
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < f {
		goto m
	}
n:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = Fn15022(m, e, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto e
	}
	W = C
o:
	aW = 0
	k = aW
	x = c + 128
	y = aW
	Z = 0
p:
	aX = k + 12
	aa = int64(*(*uint16)(unsafe.Add(a, uint32(W+y))))
	if k <= 51 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = aa<<(uint(base.I64_extend_i32_u(k))%64) | Z
	aY = x + 8
	if aX == 64 {
		goto r
	}
	X = aY
	ab = int64(uint64(aa) >> (uint(base.I64_extend_i32_u(64-k)) % 64))
	Y = k - 52
f:
	if uint32(y) < 510 {
		k = Y
		x = X
		y = y + 2
		Z = ab
		goto p
	}
	bI = Fn15023(m, e, c+128, 384)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto e
	}
	aZ = W + 512
	if uint32(aZ) < uint32(C+bD<<9) {
		W = aZ
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bL = Fn15023(m, e, bK, 32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto s
	}
e:
	g = 1
	h = d
c:
	Fn15844(m, c+16, 33)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15844(m, c - -64, 64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
g:
	m.G0 = c + 528
	Fn15844(m, b, 64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15016(m, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	i = 1
b:
	m.G0 = b - -64
	return i
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		i = d
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b7 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn17908(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		goto j
	}
a:
	return 0
h:
	Fn17908(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	i = 0
	goto b
d:
	Fn15841(m, r, 8980122, 1587)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn15841(m, s, 8980122, 1588)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15844(m, b, 64)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15016(m, e)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto h
k:
	B = 11580
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = f << 9
	D = f
	w = C
	E = ag
	F = ag + ah
u:
	l = 0
	G = 23647792
v:
	H = l + w
	I = 2
	ai = H + I
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aj = l + af
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+I))))
	al = l + E
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(al+I))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	ap = bs + (ak*am + an*ao)
	aq = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ap)*5039)>>24))*62207 + ap
	J = base.I32_extend16_s(aq - 3329)
	ar = 0
	if ar < J {
		goto w
	}
	as = ar
x:
	bt = int32(uint32(J)>>15)&aq | as
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(bt)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	at = an * ak
	au = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(at)*5039)>>24))*62207 + at
	K = base.I32_extend16_s(au - 3329)
	av = 0
	if av < K {
		goto y
	}
	aw = av
z:
	ax = bu + ao*am + bv*((int32(uint32(K)>>15)&au|aw)&65535)
	ay = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ax)*5039)>>24))*62207 + ax
	L = base.I32_extend16_s(ay - 3329)
	az = 0
	if az < L {
		goto A
	}
	aA = az
B:
	bw = int32(uint32(L)>>15)&ay | aA
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bw)
	if uint32(l) < 508 {
		l = l + 4
		G = G + 2
		goto v
	}
	if base.B2i32(f == 1) == 0 {
		goto C
	}
D:
	V = 512
	aV = 1
	if aV < D {
		D = D - aV
		w = w + V
		E = E + V
		F = F + V
		goto u
	}
	goto n
w:
	as = J
	goto x
y:
	aw = K
	goto z
A:
	aA = L
	goto B
C:
	N = af
	O = F
	P = f
E:
	n = 0
	Q = 23647792
F:
	R = n + w
	aB = 2
	aC = R + aB
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	aD = n + N
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD+514))))
	aF = n + O
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aB))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aD+512))))
	aJ = bx + (aE*aG + aH*aI)
	aK = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aJ)*5039)>>24))*62207 + aJ
	S = base.I32_extend16_s(aK - 3329)
	aL = 0
	if aL < S {
		goto G
	}
	aM = aL
H:
	by = int32(uint32(S)>>15)&aK | aM
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(by)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aN = aH * aE
	aO = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aN)*5039)>>24))*62207 + aN
	T = base.I32_extend16_s(aO - 3329)
	aP = 0
	if aP < T {
		goto I
	}
	aQ = aP
J:
	aR = bz + aI*aG + bA*((int32(uint32(T)>>15)&aO|aQ)&65535)
	aS = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aR)*5039)>>24))*62207 + aR
	U = base.I32_extend16_s(aS - 3329)
	aT = 0
	if aT < U {
		goto K
	}
	aU = aT
L:
	bB = int32(uint32(U)>>15)&aS | aU
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bB)
	if uint32(n) < 508 {
		n = n + 4
		Q = Q + 2
		goto F
	}
	if 2 < P {
		N = N + 512
		O = O + ah
		P = P - 1
		goto E
	}
	goto D
G:
	aM = S
	goto H
I:
	aQ = T
	goto J
K:
	aU = U
	goto L
s:
	a0 = 1
	bN = Fn15025(m, e, bE, c+524)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		g = a0
		h = d
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if bP != 32 {
		g = a0
		h = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(z))) = cm
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p + 32
	cn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = cq
	g = 0
	h = 1
	goto c
q:
	X = x
	ab = aa<<(uint(base.I64_extend_i32_u(k))%64) | Z
	Y = aX
	goto f
r:
	X = aY
	ab = 0
	Y = 0
	goto f
t:
	Fn14959(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1445, 8406105)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	Fn14961(m, 15, 786691, 8408435, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn21206(m *base.Module, l0 int32) int32 {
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
	b5 = Fn21091(m, b3, b4, l0+80, l0+72)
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
	Fn21077(m, aI, s, aH, bY)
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
	cc = *(*int32)(unsafe.Add(a, _consts[129]))
	if cc != 0 {
		goto Q
	}
R:
	ck = *(*int32)(unsafe.Add(a, _consts[130]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[131]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	cg = 25702016
	ch = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = ch - ce
	ci = 25702052
	cj = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = cj - 1
	goto R
S:
	A = Fn21205(m, l0)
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
	Fn21077(m, bL, h, 0, 0)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[129]))
	if c3 != 0 {
		goto af
	}
ag:
	db = *(*int32)(unsafe.Add(a, _consts[130]))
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
	cx = Fn19861(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if cx != 0 {
		F = aZ
		goto p
	}
	aa = Fn19865(m, cw, y)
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
	cU = Fn21091(m, u, t, b+12, b+16)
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
	cW = Fn21091(m, u, t, b+12, b+16)
	a = m.M
	if cW == 0 {
		goto aR
	}
	goto f
aq:
	cP = Fn21091(m, u, t, b+12, b+16)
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
	cT = Fn21091(m, u, t, b+12, b+16)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[131]))
	c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	c7 = 25702016
	c8 = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = c8 - c5
	c9 = 25702052
	da = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = da - 1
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
func Fn22682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn24496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = Fn24199(m, l0, l3)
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
	b4 = Fn24199(m, l0, l3)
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
	aI = Fn24199(m, l1, l3)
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
	cb = Fn24199(m, l1, l3)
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
	b6 = Fn24199(m, l0, l3)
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
	cd = Fn24199(m, l1, l3)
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
	cS = Fn24286(m, l2, e)
	a = m.M
	bV = cS
aV:
	bW = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(g)>>24)))))
	if base.B2i32(bX == bW)&base.B2i32(2 <= uint32(g)) == bW {
		goto aW
	}
	cU = Fn24286(m, l2, g)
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
func Fn24988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[134]))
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
	ci = *(*int32)(unsafe.Add(a, _consts[135]))
	cj = *(*int32)(unsafe.Add(a, uint32(b+128)))
	R = *(*int32)(unsafe.Add(a, uint32(ci+cj<<(uint(ay)%32))))
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R == 0 {
		goto h
	}
	ck = Fn27955(m, R)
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
	r = 9355702
o:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto p
	}
	cq = Fn27955(m, r)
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
	Fn24990(m, b+40, b, ab, l3)
	a = m.M
b:
	t = b + 144
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a9 != 0 {
		goto H
	}
	u = 9355702
I:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto J
	}
	cw = Fn27955(m, u)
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
	bd = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bd
	b4 = Fn23523(m, b+200, ba, v, b+184)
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
	b5 = Fn27848(m, base.F64_convert_i32_s(by), base.F64_convert_i32_u(aq^bz-bz))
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
	b7 = Fn27848(m, c3, b6)
	a = m.M
	b8 = Fn27848(m, c2, b6)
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
	aF = 9355702
ab:
	co = Fn27958(m, aF, cm, cl)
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
	Fn24990(m, b+40, b+16, U, l3)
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
	Fn24990(m, b+40, b+8, ab, l3)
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
	bm = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bm
	cY = Fn23523(m, b+200, cA, bk, b+176)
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
	bw = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bw
	cZ = Fn23523(m, b+200, cD, bu, b+196)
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
func Fn26306(m *base.Module, l0 int32, l1 int32) {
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
	b4 = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[136])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(bm)%32))+uint32(_consts[137])))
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
func Fn27320(m *base.Module, l0 int32, l1 int32) {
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
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(L)%32))&c)+uint32(_consts[138])))
	N = *(*int32)(unsafe.Add(a, uint32(I)+8))
	O = 14
	di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(O)%32))&c)+uint32(_consts[139])))
	P = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Q = 6
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&c)+uint32(_consts[140])))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	S = 255
	T = 2
	dk = *(*int32)(unsafe.Add(a, uint32(R&S<<(uint(T)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(H))) = dg ^ (dh ^ (di ^ (dj ^ dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(L)%32))&c)+uint32(_consts[138])))
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(O)%32))&c)+uint32(_consts[139])))
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(Q)%32))&c)+uint32(_consts[140])))
	dp = *(*int32)(unsafe.Add(a, uint32(P&S<<(uint(T)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dl ^ (dm ^ (dn ^ (do ^ dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(L)%32))&c)+uint32(_consts[138])))
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(O)%32))&c)+uint32(_consts[139])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(Q)%32))&c)+uint32(_consts[140])))
	du = *(*int32)(unsafe.Add(a, uint32(N&S<<(uint(T)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dq ^ (dr ^ (ds ^ (dt ^ du)))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(L)%32))&c)+uint32(_consts[138])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(O)%32))&c)+uint32(_consts[139])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&c)+uint32(_consts[140])))
	dz = *(*int32)(unsafe.Add(a, uint32(K&S<<(uint(T)%32))+uint32(_consts[141])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(Y)%32))&d)+uint32(_consts[138])))
	Z = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aa = 14
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(aa)%32))&d)+uint32(_consts[139])))
	ab = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ac = 6
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&d)+uint32(_consts[140])))
	ad = *(*int32)(unsafe.Add(a, uint32(V)))
	ae = 255
	af = 2
	dE = *(*int32)(unsafe.Add(a, uint32(ad&ae<<(uint(af)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(U))) = dA ^ (dB ^ (dC ^ (dD ^ dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Y)%32))&d)+uint32(_consts[138])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(aa)%32))&d)+uint32(_consts[139])))
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(ac)%32))&d)+uint32(_consts[140])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab&ae<<(uint(af)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dF ^ (dG ^ (dH ^ (dI ^ dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(Y)%32))&d)+uint32(_consts[138])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(aa)%32))&d)+uint32(_consts[139])))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(ac)%32))&d)+uint32(_consts[140])))
	dO = *(*int32)(unsafe.Add(a, uint32(Z&ae<<(uint(af)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = dK ^ (dL ^ (dM ^ (dN ^ dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(Y)%32))&d)+uint32(_consts[138])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(aa)%32))&d)+uint32(_consts[139])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&d)+uint32(_consts[140])))
	dT = *(*int32)(unsafe.Add(a, uint32(X&ae<<(uint(af)%32))+uint32(_consts[141])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ak)%32))&e)+uint32(_consts[138])))
	al = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	am = 14
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(am)%32))&e)+uint32(_consts[139])))
	an = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ao = 6
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&e)+uint32(_consts[140])))
	ap = *(*int32)(unsafe.Add(a, uint32(ah)))
	aq = 255
	ar = 2
	dY = *(*int32)(unsafe.Add(a, uint32(ap&aq<<(uint(ar)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dU ^ (dV ^ (dW ^ (dX ^ dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ak)%32))&e)+uint32(_consts[138])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(am)%32))&e)+uint32(_consts[139])))
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ao)%32))&e)+uint32(_consts[140])))
	d3 = *(*int32)(unsafe.Add(a, uint32(an&aq<<(uint(ar)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = dZ ^ (d0 ^ (d1 ^ (d2 ^ d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ak)%32))&e)+uint32(_consts[138])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(am)%32))&e)+uint32(_consts[139])))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ao)%32))&e)+uint32(_consts[140])))
	d8 = *(*int32)(unsafe.Add(a, uint32(al&aq<<(uint(ar)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d4 ^ (d5 ^ (d6 ^ (d7 ^ d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ak)%32))&e)+uint32(_consts[138])))
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(am)%32))&e)+uint32(_consts[139])))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&e)+uint32(_consts[140])))
	ed = *(*int32)(unsafe.Add(a, uint32(aj&aq<<(uint(ar)%32))+uint32(_consts[141])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aw)%32))&f)+uint32(_consts[138])))
	ax = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ay = 14
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(ay)%32))&f)+uint32(_consts[139])))
	az = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aA = 6
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&f)+uint32(_consts[140])))
	aB = *(*int32)(unsafe.Add(a, uint32(at)))
	aC = 255
	aD = 2
	ei = *(*int32)(unsafe.Add(a, uint32(aB&aC<<(uint(aD)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(as))) = ee ^ (ef ^ (eg ^ (eh ^ ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aw)%32))&f)+uint32(_consts[138])))
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(ay)%32))&f)+uint32(_consts[139])))
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(aA)%32))&f)+uint32(_consts[140])))
	en = *(*int32)(unsafe.Add(a, uint32(az&aC<<(uint(aD)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ej ^ (ek ^ (el ^ (em ^ en)))
	eo = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aw)%32))&f)+uint32(_consts[138])))
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(ay)%32))&f)+uint32(_consts[139])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aA)%32))&f)+uint32(_consts[140])))
	es = *(*int32)(unsafe.Add(a, uint32(ax&aC<<(uint(aD)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = eo ^ (ep ^ (eq ^ (er ^ es)))
	et = *(*int32)(unsafe.Add(a, uint32(au)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(aw)%32))&f)+uint32(_consts[138])))
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(ay)%32))&f)+uint32(_consts[139])))
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&f)+uint32(_consts[140])))
	ex = *(*int32)(unsafe.Add(a, uint32(av&aC<<(uint(aD)%32))+uint32(_consts[141])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aI)%32))&g)+uint32(_consts[138])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aK = 14
	eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(aK)%32))&g)+uint32(_consts[139])))
	aL = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aM = 6
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&g)+uint32(_consts[140])))
	aN = *(*int32)(unsafe.Add(a, uint32(aF)))
	aO = 255
	aP = 2
	eC = *(*int32)(unsafe.Add(a, uint32(aN&aO<<(uint(aP)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ey ^ (ez ^ (eA ^ (eB ^ eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aI)%32))&g)+uint32(_consts[138])))
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aK)%32))&g)+uint32(_consts[139])))
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(aM)%32))&g)+uint32(_consts[140])))
	eH = *(*int32)(unsafe.Add(a, uint32(aL&aO<<(uint(aP)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = eD ^ (eE ^ (eF ^ (eG ^ eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aI)%32))&g)+uint32(_consts[138])))
	eK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aK)%32))&g)+uint32(_consts[139])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aM)%32))&g)+uint32(_consts[140])))
	eM = *(*int32)(unsafe.Add(a, uint32(aJ&aO<<(uint(aP)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = eI ^ (eJ ^ (eK ^ (eL ^ eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(aI)%32))&g)+uint32(_consts[138])))
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aK)%32))&g)+uint32(_consts[139])))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&g)+uint32(_consts[140])))
	eR = *(*int32)(unsafe.Add(a, uint32(aH&aO<<(uint(aP)%32))+uint32(_consts[141])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aU)%32))&h)+uint32(_consts[138])))
	aV = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aW = 14
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aW)%32))&h)+uint32(_consts[139])))
	aX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aY = 6
	eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&h)+uint32(_consts[140])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	a0 = 255
	a1 = 2
	eW = *(*int32)(unsafe.Add(a, uint32(aZ&a0<<(uint(a1)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS ^ (eT ^ (eU ^ (eV ^ eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aU)%32))&h)+uint32(_consts[138])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aW)%32))&h)+uint32(_consts[139])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aY)%32))&h)+uint32(_consts[140])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aX&a0<<(uint(a1)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = eX ^ (eY ^ (eZ ^ (e0 ^ e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aU)%32))&h)+uint32(_consts[138])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aW)%32))&h)+uint32(_consts[139])))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aY)%32))&h)+uint32(_consts[140])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aV&a0<<(uint(a1)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = e2 ^ (e3 ^ (e4 ^ (e5 ^ e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aU)%32))&h)+uint32(_consts[138])))
	e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aW)%32))&h)+uint32(_consts[139])))
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&h)+uint32(_consts[140])))
	fb = *(*int32)(unsafe.Add(a, uint32(aT&a0<<(uint(a1)%32))+uint32(_consts[141])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a6)%32))&i)+uint32(_consts[138])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a8 = 14
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a8)%32))&i)+uint32(_consts[139])))
	a9 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ba = 6
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(ba)%32))&i)+uint32(_consts[140])))
	bb = *(*int32)(unsafe.Add(a, uint32(a3)))
	bc = 255
	bd = 2
	fg = *(*int32)(unsafe.Add(a, uint32(bb&bc<<(uint(bd)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = fc ^ (fd ^ (fe ^ (ff ^ fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(a6)%32))&i)+uint32(_consts[138])))
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a8)%32))&i)+uint32(_consts[139])))
	fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(ba)%32))&i)+uint32(_consts[140])))
	fl = *(*int32)(unsafe.Add(a, uint32(a9&bc<<(uint(bd)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = fh ^ (fi ^ (fj ^ (fk ^ fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(a6)%32))&i)+uint32(_consts[138])))
	fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(a8)%32))&i)+uint32(_consts[139])))
	fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(ba)%32))&i)+uint32(_consts[140])))
	fq = *(*int32)(unsafe.Add(a, uint32(a7&bc<<(uint(bd)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = fm ^ (fn ^ (fo ^ (fp ^ fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a6)%32))&i)+uint32(_consts[138])))
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(a8)%32))&i)+uint32(_consts[139])))
	fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(ba)%32))&i)+uint32(_consts[140])))
	fv = *(*int32)(unsafe.Add(a, uint32(a5&bc<<(uint(bd)%32))+uint32(_consts[141])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bi)%32))&j)+uint32(_consts[138])))
	bj = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bk = 14
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(bk)%32))&j)+uint32(_consts[139])))
	bl = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bm = 6
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bm)%32))&j)+uint32(_consts[140])))
	bn = *(*int32)(unsafe.Add(a, uint32(bf)))
	bo = 255
	bp = 2
	fA = *(*int32)(unsafe.Add(a, uint32(bn&bo<<(uint(bp)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(be))) = fw ^ (fx ^ (fy ^ (fz ^ fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bi)%32))&j)+uint32(_consts[138])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bk)%32))&j)+uint32(_consts[139])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(bm)%32))&j)+uint32(_consts[140])))
	fF = *(*int32)(unsafe.Add(a, uint32(bl&bo<<(uint(bp)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = fB ^ (fC ^ (fD ^ (fE ^ fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bi)%32))&j)+uint32(_consts[138])))
	fI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bk)%32))&j)+uint32(_consts[139])))
	fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bm)%32))&j)+uint32(_consts[140])))
	fK = *(*int32)(unsafe.Add(a, uint32(bj&bo<<(uint(bp)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = fG ^ (fH ^ (fI ^ (fJ ^ fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(bi)%32))&j)+uint32(_consts[138])))
	fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bk)%32))&j)+uint32(_consts[139])))
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bm)%32))&j)+uint32(_consts[140])))
	fP = *(*int32)(unsafe.Add(a, uint32(bh&bo<<(uint(bp)%32))+uint32(_consts[141])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(bw)%32))&k)+uint32(_consts[138])))
	bx = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	by = 14
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(by)%32))&k)+uint32(_consts[139])))
	bz = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bA = 6
	f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bA)%32))&k)+uint32(_consts[140])))
	bB = *(*int32)(unsafe.Add(a, uint32(bt)))
	bC = 255
	bD = 2
	f2 = *(*int32)(unsafe.Add(a, uint32(bB&bC<<(uint(bD)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bs))) = fY ^ (fZ ^ (f0 ^ (f1 ^ f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bw)%32))&k)+uint32(_consts[138])))
	f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(by)%32))&k)+uint32(_consts[139])))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bA)%32))&k)+uint32(_consts[140])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bz&bC<<(uint(bD)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = f3 ^ (f4 ^ (f5 ^ (f6 ^ f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bw)%32))&k)+uint32(_consts[138])))
	ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(by)%32))&k)+uint32(_consts[139])))
	gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(bA)%32))&k)+uint32(_consts[140])))
	gc = *(*int32)(unsafe.Add(a, uint32(bx&bC<<(uint(bD)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = f8 ^ (f9 ^ (ga ^ (gb ^ gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bw)%32))&k)+uint32(_consts[138])))
	gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(by)%32))&k)+uint32(_consts[139])))
	gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bA)%32))&k)+uint32(_consts[140])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv&bC<<(uint(bD)%32))+uint32(_consts[141])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(bI)%32))&l)+uint32(_consts[138])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	bK = 14
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bK)%32))&l)+uint32(_consts[139])))
	bL = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bM = 6
	gl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bM)%32))&l)+uint32(_consts[140])))
	bN = *(*int32)(unsafe.Add(a, uint32(bF)))
	bO = 255
	bP = 2
	gm = *(*int32)(unsafe.Add(a, uint32(bN&bO<<(uint(bP)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bE))) = gi ^ (gj ^ (gk ^ (gl ^ gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bI)%32))&l)+uint32(_consts[138])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(bK)%32))&l)+uint32(_consts[139])))
	gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bM)%32))&l)+uint32(_consts[140])))
	gs = *(*int32)(unsafe.Add(a, uint32(bL&bO<<(uint(bP)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = gn ^ (gp ^ (gq ^ (gr ^ gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bI)%32))&l)+uint32(_consts[138])))
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bK)%32))&l)+uint32(_consts[139])))
	gw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(bM)%32))&l)+uint32(_consts[140])))
	gx = *(*int32)(unsafe.Add(a, uint32(bJ&bO<<(uint(bP)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = gt ^ (gu ^ (gv ^ (gw ^ gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bI)%32))&l)+uint32(_consts[138])))
	gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bK)%32))&l)+uint32(_consts[139])))
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bM)%32))&l)+uint32(_consts[140])))
	gC = *(*int32)(unsafe.Add(a, uint32(bH&bO<<(uint(bP)%32))+uint32(_consts[141])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(bU)%32))&n)+uint32(_consts[138])))
	bV = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bW = 14
	gF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(bW)%32))&n)+uint32(_consts[139])))
	bX = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bY = 6
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(bY)%32))&n)+uint32(_consts[140])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	b0 = 255
	b1 = 2
	gH = *(*int32)(unsafe.Add(a, uint32(bZ&b0<<(uint(b1)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gD ^ (gE ^ (gF ^ (gG ^ gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(bU)%32))&n)+uint32(_consts[138])))
	gK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(bW)%32))&n)+uint32(_consts[139])))
	gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(bY)%32))&n)+uint32(_consts[140])))
	gM = *(*int32)(unsafe.Add(a, uint32(bX&b0<<(uint(b1)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(bU)%32))&n)+uint32(_consts[138])))
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(bW)%32))&n)+uint32(_consts[139])))
	gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(bY)%32))&n)+uint32(_consts[140])))
	gR = *(*int32)(unsafe.Add(a, uint32(bV&b0<<(uint(b1)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = gN ^ (gO ^ (gP ^ (gQ ^ gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(bU)%32))&n)+uint32(_consts[138])))
	gU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(bW)%32))&n)+uint32(_consts[139])))
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(bY)%32))&n)+uint32(_consts[140])))
	gW = *(*int32)(unsafe.Add(a, uint32(bT&b0<<(uint(b1)%32))+uint32(_consts[141])))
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
	gY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(b6)%32))&o)+uint32(_consts[138])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	b8 = 14
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(b8)%32))&o)+uint32(_consts[139])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ca = 6
	g0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ca)%32))&o)+uint32(_consts[140])))
	cb = *(*int32)(unsafe.Add(a, uint32(b3)))
	cc = 255
	cd = 2
	g1 = *(*int32)(unsafe.Add(a, uint32(cb&cc<<(uint(cd)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b2))) = gX ^ (gY ^ (gZ ^ (g0 ^ g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(b6)%32))&o)+uint32(_consts[138])))
	g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(b8)%32))&o)+uint32(_consts[139])))
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ca)%32))&o)+uint32(_consts[140])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b9&cc<<(uint(cd)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(b6)%32))&o)+uint32(_consts[138])))
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(b8)%32))&o)+uint32(_consts[139])))
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ca)%32))&o)+uint32(_consts[140])))
	hb = *(*int32)(unsafe.Add(a, uint32(b7&cc<<(uint(cd)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = g7 ^ (g8 ^ (g9 ^ (ha ^ hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(b6)%32))&o)+uint32(_consts[138])))
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(b8)%32))&o)+uint32(_consts[139])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(ca)%32))&o)+uint32(_consts[140])))
	hg = *(*int32)(unsafe.Add(a, uint32(b5&cc<<(uint(cd)%32))+uint32(_consts[141])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(ci)%32))&p)+uint32(_consts[138])))
	cj = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	ck = 14
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(ck)%32))&p)+uint32(_consts[139])))
	cl = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cm = 6
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cl)>>(uint(cm)%32))&p)+uint32(_consts[140])))
	cn = *(*int32)(unsafe.Add(a, uint32(cf)))
	co = 255
	cp = 2
	hl = *(*int32)(unsafe.Add(a, uint32(cn&co<<(uint(cp)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(ce))) = hh ^ (hi ^ (hj ^ (hk ^ hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cn)>>(uint(ci)%32))&p)+uint32(_consts[138])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(ck)%32))&p)+uint32(_consts[139])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(cm)%32))&p)+uint32(_consts[140])))
	hq = *(*int32)(unsafe.Add(a, uint32(cl&co<<(uint(cp)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = hm ^ (hn ^ (ho ^ (hp ^ hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cl)>>(uint(ci)%32))&p)+uint32(_consts[138])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cn)>>(uint(ck)%32))&p)+uint32(_consts[139])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(cm)%32))&p)+uint32(_consts[140])))
	hv = *(*int32)(unsafe.Add(a, uint32(cj&co<<(uint(cp)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = hr ^ (hs ^ (ht ^ (hu ^ hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(ci)%32))&p)+uint32(_consts[138])))
	hy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cl)>>(uint(ck)%32))&p)+uint32(_consts[139])))
	hz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cn)>>(uint(cm)%32))&p)+uint32(_consts[140])))
	hA = *(*int32)(unsafe.Add(a, uint32(ch&co<<(uint(cp)%32))+uint32(_consts[141])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ct)>>(uint(cu)%32))&q)+uint32(_consts[138])))
	cv = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cw = 14
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cv)>>(uint(cw)%32))&q)+uint32(_consts[139])))
	cx = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cy = 6
	hE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cx)>>(uint(cy)%32))&q)+uint32(_consts[140])))
	cz = *(*int32)(unsafe.Add(a, uint32(cr)))
	cA = 255
	cB = 2
	hF = *(*int32)(unsafe.Add(a, uint32(cz&cA<<(uint(cB)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cq))) = hB ^ (hC ^ (hD ^ (hE ^ hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cz)>>(uint(cu)%32))&q)+uint32(_consts[138])))
	hI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ct)>>(uint(cw)%32))&q)+uint32(_consts[139])))
	hJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cv)>>(uint(cy)%32))&q)+uint32(_consts[140])))
	hK = *(*int32)(unsafe.Add(a, uint32(cx&cA<<(uint(cB)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = hG ^ (hH ^ (hI ^ (hJ ^ hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cx)>>(uint(cu)%32))&q)+uint32(_consts[138])))
	hN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cz)>>(uint(cw)%32))&q)+uint32(_consts[139])))
	hO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ct)>>(uint(cy)%32))&q)+uint32(_consts[140])))
	hP = *(*int32)(unsafe.Add(a, uint32(cv&cA<<(uint(cB)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = hL ^ (hM ^ (hN ^ (hO ^ hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cv)>>(uint(cu)%32))&q)+uint32(_consts[138])))
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cx)>>(uint(cw)%32))&q)+uint32(_consts[139])))
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cz)>>(uint(cy)%32))&q)+uint32(_consts[140])))
	hU = *(*int32)(unsafe.Add(a, uint32(ct&cA<<(uint(cB)%32))+uint32(_consts[141])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cF)>>(uint(cG)%32))&r)+uint32(_consts[138])))
	cH = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	cI = 14
	hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cH)>>(uint(cI)%32))&r)+uint32(_consts[139])))
	cJ = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cK = 6
	hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cJ)>>(uint(cK)%32))&r)+uint32(_consts[140])))
	cL = *(*int32)(unsafe.Add(a, uint32(cD)))
	cM = 255
	cN = 2
	hZ = *(*int32)(unsafe.Add(a, uint32(cL&cM<<(uint(cN)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cC))) = hV ^ (hW ^ (hX ^ (hY ^ hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cL)>>(uint(cG)%32))&r)+uint32(_consts[138])))
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cF)>>(uint(cI)%32))&r)+uint32(_consts[139])))
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cH)>>(uint(cK)%32))&r)+uint32(_consts[140])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cJ&cM<<(uint(cN)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = h0 ^ (h1 ^ (h2 ^ (h3 ^ h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cJ)>>(uint(cG)%32))&r)+uint32(_consts[138])))
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cL)>>(uint(cI)%32))&r)+uint32(_consts[139])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cF)>>(uint(cK)%32))&r)+uint32(_consts[140])))
	h9 = *(*int32)(unsafe.Add(a, uint32(cH&cM<<(uint(cN)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = h5 ^ (h6 ^ (h7 ^ (h8 ^ h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cH)>>(uint(cG)%32))&r)+uint32(_consts[138])))
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cJ)>>(uint(cI)%32))&r)+uint32(_consts[139])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cL)>>(uint(cK)%32))&r)+uint32(_consts[140])))
	ie = *(*int32)(unsafe.Add(a, uint32(cF&cM<<(uint(cN)%32))+uint32(_consts[141])))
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
	ih = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cR)%32))&s)+uint32(_consts[138])))
	cS = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cT = 14
	ii = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cT)%32))&s)+uint32(_consts[139])))
	cU = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cV = 6
	ij = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cV)%32))&s)+uint32(_consts[140])))
	cW = *(*int32)(unsafe.Add(a, uint32(cP)))
	cX = 255
	cY = 2
	ik = *(*int32)(unsafe.Add(a, uint32(cW&cX<<(uint(cY)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ig ^ (ih ^ (ii ^ (ij ^ ik)))
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	im = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cR)%32))&s)+uint32(_consts[138])))
	in = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cT)%32))&s)+uint32(_consts[139])))
	io = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cV)%32))&s)+uint32(_consts[140])))
	ip = *(*int32)(unsafe.Add(a, uint32(cU&cX<<(uint(cY)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = il ^ (im ^ (in ^ (io ^ ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cR)%32))&s)+uint32(_consts[138])))
	is = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cT)%32))&s)+uint32(_consts[139])))
	it = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cQ)>>(uint(cV)%32))&s)+uint32(_consts[140])))
	iu = *(*int32)(unsafe.Add(a, uint32(cS&cX<<(uint(cY)%32))+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = iq ^ (ir ^ (is ^ (it ^ iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cR)%32))&s)+uint32(_consts[138])))
	ix = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cT)%32))&s)+uint32(_consts[139])))
	iy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cV)%32))&s)+uint32(_consts[140])))
	iz = *(*int32)(unsafe.Add(a, uint32(cQ&cX<<(uint(cY)%32))+uint32(_consts[141])))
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
