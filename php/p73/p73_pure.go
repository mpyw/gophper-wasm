//go:build !arm64 && !amd64

package p73

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p72"
	"unsafe"
)

func Fn529(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, aR, d, af, ag, ah, aS, O, aT, k, l, n, aU, aV, aW, aX int32
	var z, aY, aZ, a0, ai, A, B, a1, C, a2, a3, t, a4, a5, a6, aj int32
	var a7, a8, a9, ba, u, P, v, bb, f, c, bc, bd, be, bf, bg, bh int32
	var bi, ak, D, al, bj, bk, bl, bm, bn, bo, bp, bq, br, am, bs, an int32
	var s, ao, ap, Q, o, bt, bu, bv, bw, aq, R, bx, by, bz, bA, bB int32
	var ar, as, bC, at, bD, bE, au, bF, av, bG, bH, bI, r, aw, E, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, S, ax, bR, bS, bT, ay, bU, T, az int32
	var bV, bW, b, bX, bY, bZ, b0, b1, b2, g, b3, b4, b5, aA, b6, b7 int32
	var F, U, b8, b9, ca, V, cb, cc, cd, h, ce, cf, cg, aB, ch, ci int32
	var aC, G, W, cj, ck, cl, X, cm, Y, aD, cn, aE, aF, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, H, cA, cB, cC, cD, cE, aG int32
	var cF, cG, cH, i, cI, cJ, cK, aH, cL, cM, cN, cO, cP, I, Z, cQ int32
	var cR, cS, aa, cT, J, cU, cV, cW, cX, cY, j, aI, K, L, cZ, N int32
	var c0, c1, w, c2, c3, c4, aJ, c5, c6, c7, c8, x, ab, p, c9, e int32
	var da, db, dc, dd, de, df, aK, dg, dh, ac, di, aL, dj, dk, dl, dm int32
	var dn, aM, do, dp, dq, dr, ad, ds, dt, du, dv, dw, dx, dy, y, dz int32
	var aN, dA, dB, dC, dD, dE, ae int32
	var aO, dF, dG, aP, dH, dI, aQ, dJ, dK int64
	_, _, _, _, _, _, _, _, _ = aW, aZ, bo, bD, bH, bK, dk, ds, dw
	q = 0
	aR = m.G0
	d = aR - 4112
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 2 < uint32(af) {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 383 < ag {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = 384
	ah = 0
	Fn8924(m, ah, 2, 8955473, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = ah
k:
	m.G0 = d + 4112
	return ae
j:
	switch af {
	case 0:
		goto D
	case 1:
		k = 116
		l = 9132865
		n = q
		goto c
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
	default:
	}
	O = 0
	Fn8924(m, O, 2, 8809039, O)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		ae = O
		goto k
	}
a:
	return 0
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = Fn14963(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = Fn14624(m, aV, aU, 9112303)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn14964(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if z == 0 {
		goto K
	}
	v = z
L:
	bb = m.G0
	f = bb - 1472
	m.G0 = f
	c = Fn15851(m, v, 8990680)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if c == 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bg < 0 {
		goto N
	}
	bi = Fn27882(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bi == 0 {
		D = ak
		goto l
	}
	Fn27883(m, c)
	a = m.M
	D = ak
l:
	if D < 0 {
		goto O
	}
	al = D
P:
	bj = Fn12035(m, al, f+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj < 0 {
		goto Q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bq&61440 != 32768 {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+96))
	am = br
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bs | 64
	an = 0
	s = am
T:
	if 1281 <= s {
		goto U
	}
	ao = s
V:
	if s <= 0 {
		goto W
	}
	ap = ao
X:
	Q = an
m:
	o = Fn27905(m, f+192, 1, ap, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bu < 0 {
		goto Y
	}
	bw = Fn27882(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw == 0 {
		R = aq
		goto n
	}
	Fn27883(m, c)
	a = m.M
	R = aq
n:
	if int32(uint32(R)>>5)&1 == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	if bx != 27 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 0 <= by {
		goto Z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bB & -49
p:
	if o == 0 {
		goto m
	}
aa:
	ar = f + 192
	as = Fn16285(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if as == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if at == 0 {
		goto q
	}
	bD = m.T0[at].(func(*base.Module, int32, int32, float64) int32)(m, ar, o, base.F64_convert_i32_s(o))
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
ab:
	r = o + Q
	if 0 < s {
		goto ac
	}
	if r < 2147482368 {
		Q = r
		goto m
	}
	E = r
h:
	Fn15844(m, f+192, 1280)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn27885(m, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn16288(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		S = E
		goto r
	}
	Fn14959(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn14960(m, 8985077, 178, 8830638)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	Fn14961(m, 36, 118, 8560330, f+32)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
ad:
	S = -1
r:
	m.G0 = f + 1472
	if 0 <= S {
		T = 0
		goto s
	}
ae:
	ax = 1
	bR = Fn16288(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		T = ax
		goto s
	}
	Fn441(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ay = 0
	Fn8924(m, ay, 2, 9289454, ay)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	T = ax
s:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	b = Fn15643(m, bV, l, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if b == 0 {
		goto t
	}
	if n == 0 {
		goto af
	}
	cD = Fn15634(m, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if 0 < cD {
		goto ag
	}
	aG = b
ah:
	Fn441(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	j = aG
b:
	if T != 0 {
		goto u
	}
	if z == 0 {
		goto ai
	}
	p = z
aj:
	c9 = m.G0
	e = c9 - 1232
	m.G0 = e
	da = Fn12064(m, p, e - -64)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da < 0 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if dc&61440 == 32768 {
		goto v
	}
	Fn14959(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn14960(m, 8985077, 194, 8830435)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = p
	Fn14961(m, 36, 122, 8560330, e+48)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	y = -1
f:
	m.G0 = e + 1232
	if 0 <= y {
		goto u
	}
ak:
	Fn441(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aN = 0
	Fn8924(m, aN, 2, 8788881, aN)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
u:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15598(m, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn15645(m, j)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = dE
	goto k
J:
	k = 1088
	l = 9162297
	n = q
	goto c
I:
	k = 1035
	l = 9162276
	n = q
	goto c
H:
	k = 1087
	l = 9159121
	n = q
	goto c
G:
	k = 1034
	l = 9159098
	n = q
	goto c
F:
	k = 408
	l = 9127648
	n = q
	goto c
E:
	k = 28
	l = 9092375
	n = q
	goto c
D:
	k = 6
	l = 9132780
	n = 1
	goto c
K:
	ai = d + 16
	A = 0
	B = Fn27753(m, 9112303)
	a = m.M
	if B != 0 {
		goto al
	}
am:
	C = Fn27753(m, 9109123)
	a = m.M
	if C == 0 {
		u = A
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a2 == 0 {
		u = A
		goto d
	}
	a3 = Fn27955(m, C)
	a = m.M
	if 4096 <= uint32(a3+6) {
		u = A
		goto d
	}
	t = Fn27949(m, ai, C)
	a = m.M
	a4 = Fn27955(m, t)
	a = m.M
	a5 = 47
	*(*uint16)(unsafe.Add(a, uint32(a4+t))) = uint16(a5)
	a6 = Fn27955(m, t)
	a = m.M
	aj = a6 + t
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(aj)+4)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8
	P = t
an:
	if P == 0 {
		goto ae
	}
	v = P
	goto L
d:
	P = u
	goto an
ao:
	a9 = Fn27955(m, B)
	a = m.M
	if 4096 <= uint32(a9+1) {
		u = A
		goto d
	}
	ba = Fn27949(m, ai, B)
	a = m.M
	u = ba
	goto d
al:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a1 != 0 {
		goto ao
	}
	goto am
M:
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8985077, 106, 8830638)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	Fn14961(m, 36, 121, 8560330, f)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto ad
N:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	D = bh
	goto l
O:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8
	al = -1
	goto P
Q:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8985077, 113, 8830638)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	Fn14961(m, 36, 113, 8560330, f+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn27885(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	S = -1
	goto r
R:
	am = 256
	goto S
U:
	ao = 1024
	goto V
W:
	ap = 1280
	goto X
o:
	if o == 0 {
		E = Q
		goto h
	}
	goto aa
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bv
	goto n
Z:
	bz = Fn27882(m, c)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bA & -49
	if bz == 0 {
		goto p
	}
	Fn27883(m, c)
	a = m.M
	goto p
q:
	au = Fn15762(m, 0, 5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if au == 0 {
		goto i
	}
	av = Fn16286(m, 0, au)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if o <= 0 {
		goto i
	}
	if av == 0 {
		goto i
	}
	bH = Fn16278(m, av, ar, o)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
i:
	goto ab
ac:
	aw = s - o
	if aw <= 0 {
		E = r
		goto h
	}
	if r <= 2147482367 {
		an = r
		s = aw
		goto T
	}
	E = r
	goto h
t:
	Fn441(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	j = 0
	goto b
w:
	cU = Fn15638(m, J, d+12)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU <= 0 {
		goto ap
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cX
	j = J
	goto b
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cH = m.G0
	i = cH - 80
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cG
	if b != 0 {
		goto aq
	}
ar:
	Fn14959(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn14960(m, 8987356, 1277, 8507644)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 6, 147, aH, aH)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aa = -2
x:
	m.G0 = i + 80
	if 0 < aa {
		J = b
		goto w
	}
	Fn441(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	j = b
	goto b
af:
	bY = Fn15632(m, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY <= 0 {
		goto as
	}
	if 1033 < k {
		goto g
	}
	if k != 28 {
		goto at
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cd = m.G0
	h = cd - 80
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cc
	if b != 0 {
		goto au
	}
av:
	Fn14959(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14960(m, 8980983, 22, 8723294)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aB = 0
	Fn14961(m, 6, 147, aB, aB)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	X = -2
y:
	m.G0 = h + 80
	if 0 < X {
		goto g
	}
	Fn441(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	j = b
	goto b
as:
	Fn441(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	j = b
	goto b
g:
	ct = Fn15637(m, b, d+8)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct <= 0 {
		goto aw
	}
	Fn15645(m, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn15646(m, cx, cy, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if H == 0 {
		goto t
	}
	cB = Fn15634(m, H)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB <= 0 {
		aG = H
		goto ah
	}
	J = H
	goto w
ax:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Y == 0 {
		goto ay
	}
	aE = 1172
	if Y == aE {
		goto az
	}
	aF = 408
aA:
	co = Fn15658(m, b, aF, 6, 4097, Y, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if 0 < co {
		goto aB
	}
aC:
	Fn441(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	j = b
	goto b
at:
	if k != 116 {
		goto ax
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b2 = m.G0
	g = b2 - 80
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b1
	if b != 0 {
		goto aD
	}
aE:
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8981025, 20, 8723312)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aA = 0
	Fn14961(m, 6, 147, aA, aA)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	V = -2
z:
	m.G0 = g + 80
	if 0 < V {
		goto g
	}
	Fn441(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	j = b
	goto b
aF:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b7 != 116 {
		V = -1
		goto z
	}
	F = g + 32
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g + 28
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(F))) = 8507531
	U = g + 8
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 0
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(U))) = aO
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = b8
	dF = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = dG
	b9 = Fn15651(m, b, g+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	V = b9
	goto z
aD:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b3&6 != 0 {
		goto aF
	}
	goto aE
aG:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ci != 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC == 920 {
		goto A
	}
	if aC != 28 {
		X = -1
		goto y
	}
A:
	G = h + 32
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h + 28
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(G))) = 8507531
	W = h + 8
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 0
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(W))) = aP
	cj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cj
	dH = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+60)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = dI
	ck = Fn15654(m, b, h+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	X = ck
	goto y
au:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ce&6 != 0 {
		goto aG
	}
	goto av
ay:
	aD = 0
	Fn8924(m, aD, 2, 8481935, aD)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	j = b
	goto b
az:
	aF = aE
	goto aA
aB:
	cq = Fn15658(m, b, 408, 6, 4098, 1, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if 0 < cq {
		goto g
	}
	goto aC
aw:
	Fn441(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	j = b
	goto b
aH:
	cM = Fn15650(m, b, 9132780)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto B
	}
	cO = Fn15650(m, b, 9038709)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto B
	}
	aa = -1
	goto x
aq:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cI&6 != 0 {
		goto aH
	}
	goto ar
B:
	I = i + 32
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i + 28
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(I))) = 8507795
	Z = i + 8
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(Z))) = aQ
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = cQ
	dJ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+60)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = dK
	cR = Fn15654(m, b, i+32)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aa = cR
	goto x
ap:
	Fn441(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	j = J
	goto b
ai:
	aI = d + 16
	K = 0
	L = Fn27753(m, 9112303)
	a = m.M
	if L != 0 {
		goto aI
	}
aJ:
	N = Fn27753(m, 9109123)
	a = m.M
	if N == 0 {
		x = K
		goto e
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c0 == 0 {
		x = K
		goto e
	}
	c1 = Fn27955(m, N)
	a = m.M
	if 4096 <= uint32(c1+6) {
		x = K
		goto e
	}
	w = Fn27949(m, aI, N)
	a = m.M
	c2 = Fn27955(m, w)
	a = m.M
	c3 = 47
	*(*uint16)(unsafe.Add(a, uint32(c2+w))) = uint16(c3)
	c4 = Fn27955(m, w)
	a = m.M
	aJ = c4 + w
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+4)) = uint8(c5)
	c6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c6
	ab = w
aK:
	if ab == 0 {
		goto ak
	}
	p = ab
	goto aj
e:
	ab = x
	goto aK
aL:
	c7 = Fn27955(m, L)
	a = m.M
	if 4096 <= uint32(c7+1) {
		x = K
		goto e
	}
	c8 = Fn27949(m, aI, L)
	a = m.M
	x = c8
	goto e
aI:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cZ != 0 {
		goto aL
	}
	goto aJ
v:
	aK = 0
	dg = Fn16289(m, aK, e+208, 1024, aK)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 1 {
		y = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 384
	ac = Fn12033(m, p, 268439552, e+32)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if ac != -1 {
		goto aM
	}
	aM = Fn15851(m, p, 8989422)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if aM != 0 {
		ad = aM
		goto C
	}
	Fn14959(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn14960(m, 8985077, 251, 8830435)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	Fn14961(m, 36, 121, 8560330, e)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	y = -1
	goto f
C:
	ds = Fn12067(m, p, 384)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = Fn27911(m, e+208, 1, 1024, ad)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn27885(m, ad)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn15844(m, e+208, 1024)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	y = du
	goto f
aM:
	aL = Fn27877(m, ac, 8989422)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if aL != 0 {
		ad = aL
		goto C
	}
	dk = Fn12021(m, ac)
	a = m.M
	Fn14959(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn14960(m, 8985077, 219, 8830435)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	Fn14961(m, 36, 121, 8560330, e+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	y = -1
	goto f
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, aW, aX, as, bQ, aY, aa, bR, aZ, bS, bT, bU, bV, bW, bX, bY int32
	var B, C, s, a0, a1, j, bZ, b0, b1, b2, b3, b4, at, au, av, b5 int32
	var ab, D, E, t, b, h, F, e, i, b6, b7, b8, a2, G, a3, b9 int32
	var H, a4, ca, I, a5, J, a6, u, cb, cc, ac, cd, ad, aw, ax, a7 int32
	var ce, a8, K, a9, cf, ae, cg, g, ay, ch, ci, ba, cj, d, ck, bb int32
	var L, N, bc, cl, az, cm, cn, aA, aB, bd, af, be, O, co, cp, cq int32
	var cr, bf, P, ag, aC, cs, l, bg, Q, ct, cu, cv, cw, bh, cx, bi int32
	var bj, bk, n, cy, cz, aD, v, cA, cB, ah, aE, aF, bl, cC, bm, R int32
	var cD, bn, bo, cE, cF, aG, cG, bp, cH, S, cI, k, aH, cJ, cK, bq int32
	var cL, f, cM, br, T, bs, bt, cN, bu, bv, U, V, cO, bw, ai, aj int32
	var bx, o, W, X, aI, Y, w, ak, c, p, al, aJ, by, aK, cP, x int32
	var y, cQ, cR, cS, bz, bA, am, cT, bB, Z, bC, aL, bD, bE, aM, bF int32
	var cU, cV, bG, aN, bH, cW, cX, cY, cZ, c0, c1, c2, aO, aP, z, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, aQ, bI, bJ, dc, dd, q, an, ao int32
	var ap, aq, ar, bK, bL, de, bM, A, df, dg, bN, aR, bO, aS, bP, dh int32
	var di, aT int32
	var aU, aV int64
	_ = bU
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if aW == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if aX == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if as == 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aY = bQ + 1
	if aY == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aY
d:
	if l2 != r {
		goto G
	}
	Fn12449(m, l0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
H:
	aT = 1
r:
	return aT
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aZ = bR + 1
	if aZ != 0 {
		goto I
	}
J:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+24)))
	if bS != 2 {
		goto s
	}
	Fn12449(m, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn12438(m, l0, l2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	Fn1355(m, bX+8, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ar = l0
	bK = l1
K:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	Fn1148(m, ar, bL)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bM == 0 {
		goto H
	}
	A = bM
t:
	Fn1148(m, A, bL)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dg == 1 {
		goto L
	}
u:
	aR = A
M:
	bO = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	if bO != 0 {
		A = bO
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if aS == ar {
		aT = 1
		goto r
	}
	if aS != 0 {
		aR = aS
		goto M
	}
	bP = 0
	Fn11869(m, bP, 9223788, bP)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	return 1
s:
	B = 0
	C = -1
	if l0 == B {
		q = C
		goto b
	}
	if l2 == 0 {
		q = C
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 18 {
		q = C
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto N
	}
	if a0 != r {
		q = C
		goto b
	}
	a1 = r
O:
	if l2 == a1 {
		q = C
		goto b
	}
	if uint32(s) <= 11 {
		goto P
	}
Q:
	an = l0
	ao = l1
	ap = B
	aq = 1
k:
	if aq != 0 {
		aT = ap
		goto r
	}
	ar = an
	bK = ao
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aZ
	goto J
a:
	return 0
b:
	an = l0
	ao = l1
	ap = B
	aq = q
	goto k
N:
	a1 = a0
	goto O
R:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto v
	}
	if j == 0 {
		goto v
	}
	if s == 2 {
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l0 == b1 {
		goto T
	}
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b3 != l0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b4
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au != 0 {
		goto V
	}
W:
	if at != 0 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
v:
	switch s - 1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	dc = Fn12439(m, l0, l2)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	q = dc
	goto b
P:
	if int32(1)<<(uint(s)%32)&446 != 0 {
		goto R
	}
	if s == 11 {
		q = 2
		goto b
	}
	goto Q
S:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if bZ != l0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = b0
	goto l
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b2
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = at
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = au
	goto Y
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l2 == c0 {
		goto ab
	}
	c1 = Fn12438(m, l0, l2)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aO = c1
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aP != 0 {
		goto ad
	}
	bJ = aO
ae:
	an = l0
	ao = l1
	ap = B
	aq = bJ
	goto k
Z:
	av = 0
	b5 = m.G0
	ab = b5 - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = av
	D = l0
	E = l1
	t = av
	b = l0
	h = -1
	F = B
	e = ab
	i = l2
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i == b6 {
		goto af
	}
	b7 = Fn12439(m, b, i)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 < 0 {
		goto ag
	}
	a2 = t
ah:
	G = a2
ai:
	a3 = -1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch b9 - 1 {
	case 0:
		goto aj
	case 1:
		az = h
		goto w
	case 2, 3, 4, 6, 7:
		goto ak
	default:
		ai = a3
		aj = h
	case 18, 19:
		o = D
		W = E
		X = a3
		aI = h
		Y = F
		w = e
		ak = i
		goto x
	}
y:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bx != 0 {
		t = ai
		b = bx
		h = aj
		goto h
	}
	o = D
	W = E
	X = ai
	aI = aj
	Y = F
	w = e
	ak = i
x:
	c = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if o != b {
		goto al
	}
am:
	if c != 0 {
		goto an
	}
ao:
	m.G0 = w + 16
	an = o
	ao = W
	ap = Y
	aq = X
	goto k
af:
	G = t
	goto ai
ag:
	a2 = -1
	goto ah
m:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cO != 1 {
		ai = U
		aj = V
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bw != 0 {
		t = U
		b = bw
		h = V
		goto h
	}
	ai = U
	aj = V
	goto y
z:
	if aB == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	if be == 0 {
		goto n
	}
	O = be
ap:
	co = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if co != -1 {
		goto A
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	cq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if cp != cq {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bu = aA
	bv = cr
aq:
	*(*int32)(unsafe.Add(a, uint32(af))) = bv
	U = bu
	V = bd
	goto m
w:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cm == 0 {
		goto ar
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = G
	aB = cn
	bd = az
	af = b + 36
	goto z
ak:
	o = D
	W = E
	X = G
	aI = h
	Y = F
	w = e
	ak = i
	goto x
aj:
	H = h + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a4 == 0 {
		az = H
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = ca
	a5 = G
	J = a4
as:
	if I != 0 {
		goto at
	}
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = m.T0[cf].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if ae == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	g = ae
B:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ay != 0 {
		goto av
	}
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = m.T0[ci].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ba != 0 {
		d = ba
		goto C
	}
	L = g
	N = -1
D:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if bc != 0 {
		I = L
		a5 = N
		J = bc
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl != 0 {
		goto aw
	}
	U = N
	V = H
	goto m
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a6 == 0 {
		g = I
		goto B
	}
	u = a6
ax:
	cb = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if cb < -1 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cc != -1 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if ac != ad {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = H
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a9 != 0 {
		u = a9
		goto ax
	}
	g = I
	goto B
ay:
	if ac == ad {
		goto aA
	}
	if ac == 0 {
		goto aB
	}
	if ad == 0 {
		goto aC
	}
	aw = ac
	ax = ad
aD:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if a7 != ce {
		goto aE
	}
	a8 = 1
	if a7 != 0 {
		aw = aw + a8
		ax = ax + a8
		goto aD
	}
	K = 1
i:
	if K == 0 {
		goto o
	}
	goto az
aA:
	K = 1
	goto i
aB:
	K = 0
	goto i
aC:
	K = 0
	goto i
aE:
	K = 0
	goto i
au:
	L = 0
	N = -1
	goto D
C:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if ck == 0 {
		goto aF
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	L = g
	N = a5
	goto D
av:
	ch = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ch
	d = ay
	goto C
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto aG
aw:
	aA = N
	aB = L
	bd = H
	af = b + 36
	goto z
ar:
	U = G
	V = az
	goto m
n:
	P = -1
	ag = e + 8
	aC = e + 12
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	if l == 0 {
		T = P
		goto e
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Q == bg {
		goto f
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ct != 120 {
		goto f
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cu != 109 {
		goto f
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if cv != 108 {
		goto f
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	if cw != 0 {
		goto f
	}
	bh = Fn12460(m, i)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh
	if bh != 0 {
		goto aH
	}
	bi = -1
aI:
	bs = bi
aJ:
	if bs == -1 {
		goto aK
	}
	bt = aA
aL:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = bt
	bv = cN
	goto aq
A:
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf != 0 {
		O = bf
		goto ap
	}
	goto n
e:
	bs = T
	goto aJ
f:
	bj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bj == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == 0 {
		goto p
	}
	n = bk
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cy < -1 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cz != -1 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	v = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if v == 0 {
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cA == 0 {
		goto c
	}
	if cs == 2 {
		goto aN
	}
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ah != v {
		goto aP
	}
	bn = aD
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ag))) = bn
aR:
	T = 0
	goto e
aH:
	bi = 0
	goto aI
p:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = Fn12492(m, i, cE, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if aG == 0 {
		T = P
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bp == 0 {
		goto aS
	}
	k = bp
aT:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aH != 0 {
		goto aU
	}
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	bq = m.T0[cK].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if bq == 0 {
		T = P
		goto e
	}
	f = bq
aV:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(f))) = aV
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if cM == 0 {
		goto aW
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(br))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -8589934593
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG
	goto aR
c:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if bo != 0 {
		n = bo
		goto aM
	}
	goto p
aN:
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cB == 0 {
		goto c
	}
	goto aO
aP:
	if v == ah {
		goto aY
	}
	if v == 0 {
		goto aZ
	}
	if ah == 0 {
		goto a0
	}
	aE = v
	aF = ah
a1:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bl != cC {
		goto a2
	}
	bm = 1
	if bl != 0 {
		aE = aE + bm
		aF = aF + bm
		goto a1
	}
	R = 1
j:
	if R == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = cD
	goto aQ
aY:
	R = 1
	goto j
aZ:
	R = 0
	goto j
a0:
	R = 0
	goto j
a2:
	R = 0
	goto j
aS:
	cH = *(*int32)(unsafe.Add(a, _consts[5]))
	S = m.T0[cH].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if S == 0 {
		T = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = S
	k = S
	goto aT
aU:
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cJ
	f = aH
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto aX
aK:
	bt = P
	goto aL
al:
	p = aI
	al = b
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if 20 < uint32(aJ) {
		Z = p
		goto E
	}
	if int32(1)<<(uint(aJ)%32)&1572866 == 0 {
		Z = p
		goto E
	}
	if c == 0 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK != 0 {
		goto a4
	}
	bA = by
a5:
	am = bA
a6:
	cT = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if p <= cT {
		goto a7
	}
a8:
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if bB != 0 {
		am = bB
		goto a6
	}
q:
	Z = p - 1
E:
	bC = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if bC != 0 {
		D = o
		E = W
		t = X
		b = bC
		h = Z
		F = Y
		e = w
		i = ak
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if aJ == 2 {
		goto a9
	}
ba:
	if o != aL {
		p = Z
		al = aL
		goto a3
	}
	goto am
a4:
	cP = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if cP < p {
		goto F
	}
	x = aK
bb:
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if p <= cS {
		x = y
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
F:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz == 0 {
		goto q
	}
	bA = bz
	goto a5
bc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(x))) = cQ
	goto F
a7:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = -1
	goto a8
a9:
	bD = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if bD != 0 {
		D = o
		E = W
		t = X
		b = bD
		h = Z
		F = Y
		e = w
		i = ak
		goto h
	}
	goto ba
an:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE != 0 {
		goto bd
	}
be:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG != 0 {
		goto bf
	}
bg:
	cY = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[cY].(func(*base.Module, int32))(m, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ao
bd:
	aM = bE
bh:
	bF = *(*int32)(unsafe.Add(a, uint32(aM)))
	cU = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[cU].(func(*base.Module, int32))(m, aM)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if bF != 0 {
		aM = bF
		goto bh
	}
	goto be
bf:
	aN = bG
bi:
	bH = *(*int32)(unsafe.Add(a, uint32(aN)))
	cW = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[cW].(func(*base.Module, int32))(m, aN)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if bH != 0 {
		aN = bH
		goto bi
	}
	goto bg
ab:
	aO = 0
	goto ac
ad:
	z = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if z == 0 {
		goto g
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if c3 != 120 {
		goto g
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if c4 != 109 {
		goto g
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if c5 != 108 {
		goto g
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	if c6 != 0 {
		goto g
	}
	c7 = Fn12460(m, l2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aQ = c7
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	if aQ != 0 {
		goto bk
	}
	bI = -1
bl:
	bJ = bI
	goto ae
g:
	c9 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	da = Fn12492(m, l2, c9, z)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aQ = da
	goto bj
bk:
	bI = aO
	goto bl
L:
	bN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bN != 0 {
		A = bN
		goto t
	}
	goto u
	goto u
}
func Fn2381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b8, b, h, b9, ca, c, cb, ay, cc, cd, ce, cf, cg, az, ch, aA int32
	var aB, A, aC, B, aD, i, C, aE, aF, ci, D, cj, ck, j, aG, E int32
	var aH, aI, cl, F, G, aJ, H, cm, cn, co, aK, cp, aL, aM, k, cq int32
	var aN, I, cr, cs, ct, aO, cu, aP, aQ, cv, cw, cx, cy, cz, cA, aR int32
	var cB, aS, cC, cD, l, cE, aT, aU, cF, cG, cH, aV, cI, aW, aX, aY int32
	var cJ, cK, n, aZ, a0, J, cL, cM, cN, a1, cO, a2, a3, a4, cP, cQ int32
	var K, a5, L, a6, o, N, a7, a8, cR, O, cS, cT, p, a9, P, ba int32
	var bb, cU, Q, R, bc, S, cV, cW, cX, bd, cY, be, bf, bg, q, cZ int32
	var bh, r, c0, c1, c2, bi, c3, bj, bk, c4, bl, bm, T, bn, U, c5 int32
	var c6, c7, bo, c8, bp, bq, br, c9, da, db, d, dc, V, bs, W, dd int32
	var X, de, df, bt, dg, s, Y, bu, e, t, Z, bv, aa, dh, ab, di int32
	var dj, bw, dk, bx, by, bz, bA, ac, dl, dm, bB, dn, bC, u, do, bD int32
	var ad, ae, dp, af, dq, dr, bE, ds, bF, bG, bH, dt, bI, v, ag, du int32
	var w, dv, dw, dx, bJ, dy, bK, bL, dz, bM, bN, ah, bO, ai, dA, dB int32
	var dC, bP, dD, aj, bQ, bR, f, dE, ak, bS, al, dF, am, dG, dH, bT int32
	var dI, x, bU, an, g, y, ao, bV, ap, dJ, aq, dK, dL, bW, dM, bX int32
	var bY, bZ, b0, ar, dN, dO, b1, dP, b2, z, dQ, b3, as, at, dR, au int32
	var dS, dT, b4, dU, b5, av, b6, dV, b7, aw, ax, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b9, cf, cn, cs, cC, cG, cM, cW, c1, c6, de, di, dq, dw, dB, dG
	_, _ = dK, dS
	b8 = m.G0
	b = b8 - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	h = 12
	b9 = Fn11736(m, l0, h, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = c + cb
	cc = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = cc
	dX = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 12
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cd {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cw < 0 {
		goto i
	}
	aU = 15
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cF) <= uint32(aU) {
		goto j
	}
	aW = c
	aX = h
k:
	aY = aX + aW
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(aY)+18)) = uint8(cJ)
	cK = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(cK)
	n = aU
	aZ = l1 + 4
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = n
	J = n + 7
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cL) <= uint32(J) {
		goto m
	}
	a2 = a0
	a3 = n
n:
	a4 = a2 + a3
	cP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(a4)+19)) = cP
	cQ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = cQ
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
	a5 = b + 31
	L = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if L < 0 {
		goto o
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(cT)
	p = L
	a9 = a5
p:
	P = a9 - 1
	ba = 10
	bb = base.I32_div_u_s(p, ba)
	cU = p - bb*ba | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cU)
	if 9 < uint32(p) {
		p = bb
		a9 = P
		goto p
	}
	Q = P
q:
	R = a5 - Q
	bc = *(*int32)(unsafe.Add(a, uint32(K)+12))
	S = R + bc
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cV) <= uint32(S) {
		goto r
	}
	be = bc
	bf = K
s:
	if R != 0 {
		goto t
	}
u:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = S
	q = bg
v:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if cZ == 0 {
		v = q
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bh + 2
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c0) <= uint32(r) {
		goto x
	}
	bj = q
	bk = bh
y:
	c4 = 8236
	*(*uint16)(unsafe.Add(a, uint32(bk+bj)+16)) = uint16(c4)
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = r
	bm = bl
	T = r
	bn = l1 + 8
z:
	U = T + 7
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c5) <= uint32(U) {
		goto A
	}
	bp = bm
	bq = T
B:
	br = bp + bq
	c9 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(br)+19)) = c9
	da = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = U
	d = Fn2365(m, bn, -1, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if d == 0 {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto D
	}
	ab = t
E:
	di = Fn11736(m, l0, ab, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = ab
	by = bw
	bz = dk
F:
	if t != 0 {
		goto G
	}
H:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bx
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dl&64 != 0 {
		u = ac
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = dm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		u = ac
		goto b
	}
	Fn9438(m, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bC != 0 {
		u = bC
		goto b
	}
	af = 1
I:
	dq = Fn11736(m, l0, af, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = bE
	bG = ds
	bH = af
J:
	dt = 34
	*(*uint8)(unsafe.Add(a, uint32(bF+bG)+16)) = uint8(dt)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bH
	v = bI
w:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+12))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+40)))
	if du == 0 {
		aw = v
		ax = ag
		goto d
	}
	w = ag + 2
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dv) <= uint32(w) {
		goto K
	}
	bK = v
	bL = ag
L:
	dz = 8236
	*(*uint16)(unsafe.Add(a, uint32(bK+bL)+16)) = uint16(dz)
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = w
	bN = bM
	ah = w
	bO = l1 + 40
M:
	ai = ah + 14
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dA) <= uint32(ai) {
		goto N
	}
	aj = bN
	bQ = ah
O:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	bR = aj + bQ
	d7 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(bR)+22)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(bR)+16)) = d8
	f = Fn2365(m, bO, -1, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if f == 0 {
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		goto Q
	}
	aq = y
R:
	dK = Fn11736(m, l0, aq, 0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = dM
	bY = aq
	bZ = bW
S:
	if y != 0 {
		goto T
	}
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bY
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dN&64 != 0 {
		z = ar
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = dO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		z = ar
		goto c
	}
	Fn9438(m, f)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b2 != 0 {
		z = b2
		goto c
	}
	au = 1
V:
	dS = Fn11736(m, l0, au, 0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = b4
	av = au
	b6 = dU
W:
	dV = 34
	*(*uint8)(unsafe.Add(a, uint32(b5+b6)+16)) = uint8(dV)
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = av
	aw = b7
	ax = av
d:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ax)+16)) = uint8(dW)
	m.G0 = b + 32
	return
a:
	return
h:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ce) <= 20 {
		goto X
	}
	aA = c
	aB = h
Y:
	*(*int64)(unsafe.Add(a, uint32(aB+aA)+16)) = 2334393380926156399
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 20
	aC = b + 31
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B < 0 {
		goto Z
	}
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ck)
	j = B
	aG = aC
aa:
	E = aG - 1
	aH = 10
	aI = base.I32_div_u_s(j, aH)
	cl = j - aI*aH | 48
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cl)
	if 9 < uint32(j) {
		j = aI
		aG = E
		goto aa
	}
	F = E
ab:
	G = aC - F
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	H = G + aJ
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cm) <= uint32(H) {
		goto ac
	}
	aL = aJ
	aM = A
ad:
	if G != 0 {
		goto ae
	}
af:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cq < 0 {
		q = k
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = aN + 2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cr) <= uint32(I) {
		goto ag
	}
	aP = k
	aQ = aN
ah:
	cv = 8236
	*(*uint16)(unsafe.Add(a, uint32(aQ+aP)+16)) = uint16(cv)
	n = I
	aZ = l1 + 4
	goto l
X:
	cf = Fn11736(m, l0, 20, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = az
	aB = ch
	goto Y
Z:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	i = aD - B
	C = b + 30
ai:
	aE = 10
	aF = base.I32_div_u_s(i, aE)
	ci = i - aF*aE | 48
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ci)
	D = C - 1
	if 9 < uint32(i) {
		i = aF
		C = D
		goto ai
	}
	cj = 45
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cj)
	F = D
	goto ab
ac:
	cn = Fn11736(m, l0, H, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cp
	aM = aK
	goto ad
ae:
	base.MemoryCopy(m, aL+aM+16, F, G)
	goto af
ag:
	cs = Fn11736(m, l0, I, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = aO
	aQ = cu
	goto ah
i:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if cx != 0 {
		goto aj
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+40)))
	if cy != 0 {
		goto ak
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cz&64 != 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = cA - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aS = 14
	cC = Fn11736(m, l0, aS, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 14
	aT = l + cE
	dY = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(aT)+22)) = dZ
	aw = l
	ax = aS
	goto d
aj:
	bm = c
	T = 12
	bn = l1 + 8
	goto z
ak:
	bN = c
	ah = h
	bO = l1 + 40
	goto M
j:
	cG = Fn11736(m, l0, 15, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = aV
	aX = cI
	goto k
m:
	cM = Fn11736(m, l0, J, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = cO
	goto n
o:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(a6)
	o = a6 - L
	N = b + 30
al:
	a7 = 10
	a8 = base.I32_div_u_s(o, a7)
	cR = o - a8*a7 | 48
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cR)
	O = N - 1
	if 9 < uint32(o) {
		o = a8
		N = O
		goto al
	}
	cS = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cS)
	Q = O
	goto q
r:
	cW = Fn11736(m, l0, S, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = cY
	bf = bd
	goto s
t:
	base.MemoryCopy(m, be+bf+16, Q, R)
	goto u
x:
	c1 = Fn11736(m, l0, r, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = bi
	bk = c3
	goto y
A:
	c6 = Fn11736(m, l0, U, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = bo
	bq = c8
	goto B
f:
	ae = ad + 1
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(dp) {
		bF = bD
		bG = ad
		bH = ae
		goto J
	}
	af = ae
	goto I
C:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == 0 {
		goto am
	}
	bs = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bs + 53
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(dd) {
		s = V
		Y = W
		bu = bs
		goto an
	}
	X = W
ao:
	de = Fn11736(m, l0, X, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	s = bt
	Y = X
	bu = dg
an:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Y
	e = s + bu
	d0 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(e)+61)) = d0
	d1 = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d2
	d3 = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d6
	bD = s
	ad = Y
	goto f
am:
	X = 53
	goto ao
D:
	bv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = bv + t
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(dh) {
		bx = aa
		by = Z
		bz = bv
		goto F
	}
	ab = aa
	goto E
G:
	bA = 16
	base.MemoryCopy(m, by+bz+bA, d+bA, t)
	goto H
b:
	do = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = u
	ad = do
	goto f
K:
	dw = Fn11736(m, l0, w, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = bJ
	bL = dy
	goto L
N:
	dB = Fn11736(m, l0, ai, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aj = bP
	bQ = dD
	goto O
g:
	at = as + 1
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(dR) {
		b5 = b3
		av = at
		b6 = as
		goto W
	}
	au = at
	goto V
P:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto ap
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bS + 54
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(dF) {
		x = ak
		bU = bS
		an = al
		goto aq
	}
	am = al
ar:
	dG = Fn11736(m, l0, am, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	x = bT
	bU = dI
	an = am
aq:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = an
	g = x + bU
	d9 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(g)+62)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eb
	ec = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ef
	b3 = x
	as = an
	goto g
ap:
	am = 54
	goto ar
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = bV + y
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(dJ) {
		bX = bV
		bY = ap
		bZ = ao
		goto S
	}
	aq = ap
	goto R
T:
	b0 = 16
	base.MemoryCopy(m, bX+bZ+b0, f+b0, y)
	goto U
c:
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b3 = z
	as = dQ
	goto g
}
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aA, b, aB, n, aC, O, aD, o, aE, P, Q, aF, R, p, S int32
	var aG, aH, aI, q, aJ, T, U, aK, V, aL, r, W, X, aM, B, Y int32
	var s, Z, aN, aa, ab, aO, ac, t, aP, aQ, ad, C, u, ae, af, ag int32
	var aR, ah, D, aS, ai, aT, e, f, g, h, aU, k, aV, aW, aX, E int32
	var aj, ak, v, F, G, al, am, an, aY, ao, H, aZ, ap, a0, aq, I int32
	var J, K, ar, as, at, au, a1, w, x, a2, a3, a4, a5, j, L, y int32
	var l, i, av, d, a6, a7, aw, z, a8, a9, ba, ax, N, bb, bc, A int32
	var ay, bd, az, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv int32
	_, _ = bg, bn
	c = 0
	aA = m.G0
	b = aA - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn2371(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = Fn27948(m, l0, 8876635)
	a = m.M
	if aC == 0 {
		goto p
	}
	if n&-2 != 2 {
		goto q
	}
	q = l1 + 48
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aJ != 6 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V != 0 {
		r = V
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, 12))
	B = aL
	Y = 0
s:
	s = l1 - -64
	Z = 16
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if aN != 6 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac != 0 {
		t = ac
		goto i
	}
	ad = 0
u:
	C = 0
	if n == 2 {
		k = C
		goto d
	}
	u = l1 + 80
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if ae != 6 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		k = C
		goto d
	}
	D = ah
w:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ai = D + 16
	aT = Fn27955(m, ai)
	a = m.M
	if aS == aT {
		k = ai
		goto d
	}
	e = u
	f = 17
	g = 3
	h = 9
b:
	Fn9525(m, h, g, 0, f, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
f:
	i = 512
	av = 0
x:
	d = Fn9486(m, av, i<<1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn27948(m, l0, 8876635)
	a = m.M
	if a7 == 0 {
		goto y
	}
	bb = Fn25491(m, L, l, j, d, i, b+28)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	A = bb
z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < ay {
		goto A
	}
B:
	if i < A {
		i = A
		av = d
		goto x
	}
	if y != 0 {
		goto C
	}
D:
	az = Fn2365(m, d, A, b+28)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if az != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bg = Fn11843(m, b+24, 0, 9163895, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2376(m, bi, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9438(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
e:
	a2 = Fn2382(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9494(m, a2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = a4
	L = w
	y = 1
	l = x
	goto f
j:
	Fn9525(m, ar, au, 0, at, as)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto c
g:
	ar = 9
	as = I
	at = J
	au = K
	goto j
k:
	v = ak + 16
	F = 0
	if n == 1 {
		w = F
		x = v
		goto e
	}
	G = l1 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if al != 6 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if ao == 0 {
		w = F
		x = v
		goto e
	}
	H = ao
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = H + 16
	a0 = Fn27955(m, ap)
	a = m.M
	if aZ == a0 {
		j = ap
		L = 0
		y = c
		l = v
		goto f
	}
	aq = 2
H:
	I = G
	J = 17
	K = aq
	goto g
p:
	if uint32(n-3) <= 4294967293 {
		goto I
	}
	o = l1 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aE != 6 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != 0 {
		p = R
		goto l
	}
	ak = 0
	goto k
I:
	O = 1
	Fn9524(m, O, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ar = O
	as = c
	at = c
	au = c
	goto j
l:
	S = 16
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aH = Fn27955(m, p+S)
	a = m.M
	if aG == aH {
		ak = p
		goto k
	}
	I = o
	J = S
	K = 1
	goto g
J:
	P = 1
	Q = Fn9542(m, o, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if Q != 0 {
		p = Q
		goto l
	}
	I = o
	J = 16
	K = P
	goto g
d:
	if 158 <= uint32(B) {
		goto K
	}
	if B != 0 {
		goto L
	}
	aW = Fn2382(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = aW
M:
	aj = ad + 16
	if k != 0 {
		j = k
		L = E
		y = 0
		l = aj
		goto f
	}
	w = E
	x = aj
	goto e
q:
	Fn9524(m, 2, 3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = c
	f = c
	g = c
	h = 1
	goto b
h:
	W = 16
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = Fn27955(m, r+W)
	a = m.M
	if X == aM {
		B = X
		Y = r
		goto s
	}
	e = q
	f = W
	g = 1
	h = 9
	goto b
r:
	T = 1
	U = Fn9542(m, q, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if U != 0 {
		r = U
		goto h
	}
	e = q
	f = 16
	g = T
	h = 9
	goto b
i:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aQ = Fn27955(m, t+16)
	a = m.M
	if aP == aQ {
		ad = t
		goto u
	}
	e = s
	f = Z
	g = 2
	h = 9
	goto b
t:
	aa = 2
	ab = Fn9542(m, s, aa)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		t = ab
		goto i
	}
	e = s
	f = Z
	g = aa
	h = 9
	goto b
v:
	if ae == 1 {
		k = C
		goto d
	}
	af = 3
	ag = Fn9542(m, u, af)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ag != 0 {
		D = ag
		goto w
	}
	e = u
	f = 17
	g = af
	h = 9
	goto b
K:
	Fn2376(m, 1, 8750858)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
L:
	E = Y + 16
	goto M
F:
	if al == 1 {
		w = F
		x = v
		goto e
	}
	am = 2
	an = Fn9542(m, G, am)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if an != 0 {
		H = an
		goto G
	}
	aq = am
	goto H
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bn = Fn11843(m, b+24, 0, 8568289, b+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2376(m, bp, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9438(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if d != 0 {
		goto O
	}
P:
	if y != 0 {
		goto Q
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
y:
	aw = 0
	z = b + 28
	if z == aw {
		N = aw
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a8 <= 0 {
		goto R
	}
	ax = 0
S:
	N = ax
n:
	A = N
	goto z
R:
	if 0 <= i {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	N = 0
	goto n
o:
	a9 = Fn25487(m, 8764595, j, 23949991, 0, l, l, d, i, z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ax = a9
	goto S
T:
	if d != 0 {
		goto o
	}
	if i == 0 {
		goto o
	}
	goto U
A:
	if ay != 15 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto B
C:
	Fn9438(m, j)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
O:
	Fn9438(m, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto P
Q:
	Fn9438(m, j)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn3671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, bl, b, bm, am, H, bn, S, bo, bp, an, ao, bq, e, T, br int32
	var bs, ap, bt, bu, U, bv, bw, aq, ar, bx, s, V, by, bz, as, bA int32
	var bB, W, at, au, av, bC, bD, t, f, g, bE, bF, aw, bG, bH, bI int32
	var bJ, X, ax, ay, Y, bK, az, aA, aB, I, aC, bL, bM, bN, aD, bO int32
	var u, aE, aF, bP, bQ, w, bR, bS, bT, bU, aG, bV, bW, bX, aH, aI int32
	var Z, bY, aJ, aK, aL, aM, bZ, b0, b1, aN, b2, o, b3, b4, J, aO int32
	var b5, aP, x, y, aa, ab, v, aQ, ac, h, ad, b6, b7, aR, ae, p int32
	var z, b8, aS, b9, ca, cb, cc, cd, ce, d, k, A, cf, cg, aT, ch int32
	var af, q, B, ci, aU, cj, ck, cl, cm, cn, co, c, aV, l, aW, aX int32
	var aY, ag, ah, r, cp, cq, cr, aZ, cs, ct, cu, a0, cv, a1, i, C int32
	var cw, a2, a3, D, a4, a5, K, ai, E, aj, a6, ak, n, F, cx, a7 int32
	var a8, G, a9, ba, L, al, N, bb, cy, cz, cA, cB, bc, cC, cD, cE int32
	var bd, cF, cG, cH, be, cI, cJ, cK, bf, cL, bg, cM, bh, bi, bj, bk int32
	var O, P, Q, R, cN int32
	j = 0
	bl = m.G0
	b = bl - 544
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-6) <= 4294967291 {
		goto w
	}
	S = l0 + 48
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bo == 6 {
		goto x
	}
	an = 1
	ao = Fn9542(m, S, an)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ao == 0 {
		bj = S
		bk = an
		goto m
	}
	e = ao
y:
	T = l0 - -64
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if br == 4 {
		goto z
	}
	ap = 2
	bt = Fn9548(m, T, b+16, ap)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		bh = T
		bi = ap
		goto n
	}
A:
	if H == 2 {
		t = j
		f = bm
		goto c
	}
	U = l0 + 80
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bv == 6 {
		goto B
	}
	aq = 3
	ar = Fn9542(m, U, aq)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ar == 0 {
		bj = U
		bk = aq
		goto m
	}
	s = ar
C:
	if uint32(H) < 4 {
		t = j
		f = s
		goto c
	}
	V = l0 + 96
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if by == 4 {
		goto D
	}
	as = 4
	bA = Fn9548(m, V, b+12, as)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		bh = V
		bi = as
		goto n
	}
E:
	if H != 5 {
		t = j
		f = s
		goto c
	}
	W = l0 + 112
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if at != 6 {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	t = bD
	f = s
c:
	g = Fn3616(m, t, 5)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = bF & 7
	if aw != 0 {
		goto G
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 4 < uint32(bI-21) {
		goto o
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bJ&2 == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X == 0 {
		goto H
	}
	ax = e + 16
	ay = X
	Y = ax
I:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	az = ay - base.B2i32(bK < -64)
	aA = Y + 1
	if uint32(aA) < uint32(ax+X) {
		ay = az
		Y = aA
		goto I
	}
	u = az
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = 0
	if base.B2i32(aF <= aE)&base.B2i32(uint32(u) < uint32(aE)) == aF {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == 0 {
		goto K
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 3 <= uint32(bS) {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = bU & 7
	if aG != 0 {
		goto M
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 4 < uint32(bW-21) {
		goto p
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bX&2 == 0 {
		goto p
	}
	aH = f + 16
	aI = w
	Z = aH
N:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aJ = aI - base.B2i32(bY < -64)
	aK = Z + 1
	if uint32(aK) < uint32(aH+w) {
		aI = aJ
		Z = aK
		goto N
	}
	o = aJ
q:
	if o == 0 {
		goto O
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = b4 - u
	aO = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch b5 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
		x = aO
		y = j
	}
j:
	aa = base.I32_div_u_s(x, o)
	ab = base.I32_div_u_s(y, o)
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = base.I32_div_u_s(int32(-1), v)
	if uint32(aQ) < uint32(ab) {
		goto d
	}
	if uint32(aQ) < uint32(aa) {
		goto d
	}
	ac = x - o*aa
	h = f + 16
	ad = y - o*ab
	if ad == 0 {
		goto S
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = b7 & 7
	if aR != 0 {
		goto T
	}
	cd = Fn3626(m, h, v, 0, ad, g)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = cd
g:
	k = v * ab
	if ac != 0 {
		goto U
	}
V:
	cf = *(*int32)(unsafe.Add(a, _consts[34]))
	c = cf
e:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(-25-aV) < uint32(k) {
		goto h
	}
	l = v * aa
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(-25-aW) < uint32(l) {
		goto h
	}
	aX = k + aV
	aY = aW + l
	if uint32(-25-aY) < uint32(aX) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = aX + aY
	if uint32(-25-ah) < uint32(ag) {
		goto h
	}
	r = Fn9499(m, 1, ag, ah&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if r == 0 {
		goto W
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ag + ah
	i = r + 16
	if k == a1 {
		E = i
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == 1 {
		goto X
	}
	if C != 0 {
		goto Y
	}
Z:
	a2 = i + C
	if k <= C {
		E = a2
		goto k
	}
	a3 = k + i
	D = a2
aa:
	a4 = D - i
	a5 = a3 - D
	if a4 < a5 {
		goto ab
	}
	K = a5
ac:
	if K != 0 {
		goto ad
	}
ae:
	ai = D + K
	if uint32(ai) < uint32(a3) {
		D = ai
		goto aa
	}
	E = ai
k:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != 0 {
		goto af
	}
ag:
	a6 = E + aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != 0 {
		goto ah
	}
ai:
	n = a6 + ak
	if l == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F == 1 {
		goto ak
	}
	if F != 0 {
		goto al
	}
am:
	a7 = F + n
	if l <= F {
		N = a7
		goto l
	}
	a8 = n + l
	G = a7
an:
	a9 = G - n
	ba = a8 - G
	if a9 < ba {
		goto ao
	}
	L = ba
ap:
	if L != 0 {
		goto aq
	}
ar:
	al = G + L
	if uint32(al) < uint32(a8) {
		G = al
		goto an
	}
	N = al
l:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb != 0 {
		goto as
	}
at:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(i+cy))) = uint8(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cA&64 != 0 {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = cB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto r
	}
	Fn9438(m, d)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
r:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cD&64 != 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = cE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
b:
	m.G0 = b + 544
	return
i:
	Fn9525(m, Q, P, 0, R, O)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
w:
	Fn9524(m, 2, 5)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		O = j
		P = j
		Q = am
		R = 0
		goto i
	}
a:
	return
m:
	O = bj
	P = bk
	Q = 9
	R = 4
	goto i
x:
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	e = bp
	goto y
n:
	O = bh
	P = bi
	Q = 9
	R = 0
	goto i
z:
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	goto A
B:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	s = bw
	goto C
D:
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	goto E
F:
	if at == 1 {
		t = j
		f = s
		goto c
	}
	au = 5
	av = Fn9542(m, W, au)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if av != 0 {
		t = av
		f = s
		goto c
	}
	O = W
	P = au
	Q = 9
	R = 5
	goto i
G:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = base.I32_div_u_s(bG, aw)
	u = bH
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 16
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	if aB == I {
		u = I
		goto f
	}
	aC = I
au:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+28, b+24, b+32, 128, b+20)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aD = bM + aC
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bO != 0 {
		aC = aD
		goto au
	}
	u = aD
	goto f
H:
	u = 0
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bP&64 == 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
K:
	Fn9538(m, 3)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
L:
	Fn9533(m, 4, 9089637, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
M:
	bV = base.I32_div_u_s(w, aG)
	o = bV
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	aM = aL
av:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+28, b+24, b+32, 128, b+20)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aN = b0 + aM
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b2 != 0 {
		aM = aN
		goto av
	}
	o = aN
	goto q
O:
	Fn9538(m, 3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
R:
	aP = int32(uint32(J) >> 1)
	x = J - aP
	y = aP
	goto j
P:
	x = aO
	y = J
	goto j
Q:
	x = J
	y = j
	goto j
d:
	bg = 0
	Fn11869(m, bg, 8424226, bg)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
S:
	b6 = *(*int32)(unsafe.Add(a, _consts[34]))
	d = b6
	goto g
T:
	ae = ad * aR
	if uint32(ae) < uint32(v) {
		goto aw
	}
	p = v
ax:
	if 2 <= uint32(p) {
		goto ay
	}
	if ae == 0 {
		goto az
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cc = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[35])))
	d = cc
	goto g
aw:
	p = ae
	goto ax
ay:
	z = Fn9488(m, p, 1, 24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	aS = z + 16
	if p != 0 {
		goto aA
	}
aB:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aS))) = uint8(b9)
	d = z
	goto g
aA:
	base.MemoryCopy(m, aS, h, p)
	goto aB
az:
	ca = *(*int32)(unsafe.Add(a, _consts[34]))
	d = ca
	goto g
t:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aT = cg & 7
	if aT != 0 {
		goto aC
	}
	cn = Fn3626(m, h, A, 0, ac, g)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	c = cn
	goto e
U:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 22404112 {
		goto t
	}
	if A != 0 {
		goto t
	}
	goto V
aC:
	if A == 0 {
		goto aD
	}
	af = aT * ac
	if uint32(af) < uint32(A) {
		goto aE
	}
	q = A
aF:
	if 2 <= uint32(q) {
		goto aG
	}
	if af == 0 {
		goto aH
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cm = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[35])))
	c = cm
	goto e
aD:
	ch = *(*int32)(unsafe.Add(a, _consts[34]))
	c = ch
	goto e
aE:
	q = af
	goto aF
aG:
	B = Fn9488(m, q, 1, 24)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	aU = B + 16
	if q != 0 {
		goto aI
	}
aJ:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aU))) = uint8(cj)
	c = B
	goto e
aI:
	base.MemoryCopy(m, aU, h, q)
	goto aJ
aH:
	ck = *(*int32)(unsafe.Add(a, _consts[34]))
	c = ck
	goto e
h:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cG&64 != 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	be = cH - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto u
	}
	Fn9438(m, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
u:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cJ&64 != 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = cK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto d
W:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cq&64 != 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = cr - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto v
	}
	Fn9438(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
v:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ct&64 != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = cu - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
X:
	if k != 0 {
		goto aK
	}
aL:
	E = k + i
	goto k
aK:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, i, cw, k)
	goto aL
Y:
	base.MemoryCopy(m, i, h, C)
	goto Z
ab:
	K = a4
	goto ac
ad:
	base.MemoryCopy(m, D, i, K)
	goto ae
af:
	base.MemoryCopy(m, E, d+16, aj)
	goto ag
ah:
	base.MemoryCopy(m, a6, e+16, ak)
	goto ai
aj:
	N = n
	goto l
ak:
	if l != 0 {
		goto aM
	}
aN:
	N = n + l
	goto l
aM:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, n, cx, l)
	goto aN
al:
	base.MemoryCopy(m, n, h, F)
	goto am
ao:
	L = a9
	goto ap
aq:
	base.MemoryCopy(m, G, n, L)
	goto ar
as:
	base.MemoryCopy(m, N, c+16, bb)
	goto at
}
func Fn4984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, R, S, r, T, U, V, W, s, X, Y, Z, aa, ab int32
	var ac, t, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, j, at, au, u, av, aw, ax, ay, k, az, aA, v, aB, aC int32
	var aD, aE, l, aF, aG, w, aH, aI, aJ, aK, n, aL, aM, x, y, aN int32
	var aO, aP, o, aQ, d, aR, aS, aT, aU, f, aV, z, aW, aX, aY, aZ int32
	var A, B, p, i, a0, a1, a2, a3, a4, a5, a6, C, a7, a8, a9, D int32
	var ba, bb, E, bc, F, g, bd, G, H, be, I, bf, e, bg, q, bh int32
	var J, bi, bj, bk, h, bl, K, L, bm, N, bn, c, bo, O, bp, bq int32
	var br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	_, _ = aW, a5
	P = m.G0
	b = P - 448
	m.G0 = b
	base.MemoryFill(m, b+116, int32(0), int32(332))
	Q = *(*int32)(unsafe.Add(a, _consts[36]))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, 8818518, 13, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22788864
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	r = Fn9619(m, b+116)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = r
	base.MemoryFill(m, b+116, int32(0), int32(332))
	U = *(*int32)(unsafe.Add(a, _consts[36]))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, 8818494, 23, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	s = Fn9619(m, b+116)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	Fn9618(m, s, 1, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = s
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aa = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, 8592531, 18, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	t = Fn9617(m, b+116, Z, 8192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = t
	base.MemoryFill(m, b+116, int32(0), int32(332))
	ae = *(*int32)(unsafe.Add(a, _consts[36]))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, 8592651, 30, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	ah = Fn9617(m, b+116, t, 8192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = ah
	aj = *(*int32)(unsafe.Add(a, _consts[42]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	ak = *(*int32)(unsafe.Add(a, _consts[36]))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, 8647465, 22, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	an = Fn9617(m, b+116, aj, 8192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = an
	ap = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aq = *(*int32)(unsafe.Add(a, _consts[36]))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, 9165363, 21, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22788944
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	j = Fn9617(m, b+116, 0, 8224)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn9618(m, j, 1, b - -64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = 3773
	u = 25548272
	*(*int32)(unsafe.Add(a, uint32(j)+240)) = u
	base.MemoryCopy(m, u, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[45])) = 3774
	*(*int32)(unsafe.Add(a, _consts[46])) = 3775
	*(*int32)(unsafe.Add(a, _consts[47])) = 8
	av = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, 9180609, 33, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22789232
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	k = Fn9617(m, b+116, 0, 8224)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	Fn9618(m, k, 1, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+252)) = 3776
	v = 25548380
	*(*int32)(unsafe.Add(a, uint32(k)+240)) = v
	base.MemoryCopy(m, v, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[49])) = 3774
	*(*int32)(unsafe.Add(a, _consts[50])) = 3775
	*(*int32)(unsafe.Add(a, _consts[51])) = 8
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aC = *(*int32)(unsafe.Add(a, _consts[36]))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, 8620004, 32, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22789520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	l = Fn9617(m, b+116, 0, 8224)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn9618(m, l, 1, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+252)) = 3777
	w = 25548488
	*(*int32)(unsafe.Add(a, uint32(l)+240)) = w
	base.MemoryCopy(m, w, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[53])) = 3774
	*(*int32)(unsafe.Add(a, _consts[54])) = 3775
	*(*int32)(unsafe.Add(a, _consts[55])) = 8
	aH = *(*int32)(unsafe.Add(a, _consts[38]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aI = *(*int32)(unsafe.Add(a, _consts[36]))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, 8805252, 20, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22789792
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	n = Fn9617(m, b+116, 0, 536879136)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	Fn9618(m, n, 1, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+252)) = 3778
	x = 25548596
	*(*int32)(unsafe.Add(a, uint32(n)+240)) = x
	base.MemoryCopy(m, x, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[57])) = 3775
	*(*int32)(unsafe.Add(a, _consts[58])) = 8
	y = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = y
	base.MemoryFill(m, b+116, y, int32(332))
	aN = *(*int32)(unsafe.Add(a, _consts[36]))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, 8595236, 17, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22789856
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	o = Fn9617(m, b+116, 0, 8224)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = Fn9436(m, 24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	aU = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aU)
	f = Fn9436(m, 32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(z)
	bs = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(f)+21)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	aW = Fn9629(m, o, d, b+96, 129, z, b+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	Fn27978(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, _consts[64])) = o
	*(*int32)(unsafe.Add(a, uint32(o)+252)) = 3779
	B = 25548704
	*(*int32)(unsafe.Add(a, uint32(o)+240)) = B
	base.MemoryCopy(m, B, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[65])) = 3780
	*(*int32)(unsafe.Add(a, _consts[66])) = 16
	p = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = p
	i = Fn9968(m, 8400332, p, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9969(m, i, 8685348, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn9969(m, i, 8915708, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn9969(m, i, 8915697, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn9969(m, i, 8685314, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = i
	a5 = Fn9949(m, 9165437, 15, 0, 1, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	C = Fn9949(m, 9065046, 11, 1, 5, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[69]))
	a9 = Fn11250(m, a8, 8780298, 9)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, _consts[70]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+336))
	E = 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = 0
	g = Fn9722(m, D+32, bb, E, base.B2i32(bc != E), F, F)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[70]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+372))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H
	be = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if be&64 != 0 {
		goto c
	}
	I = 262
d:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = I
	bf = *(*int32)(unsafe.Add(a, uint32(G)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bf
	e = Fn9436(m, 64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 180388626432
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+58)) = uint8(q)
	bh = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(bh)
	bv = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = e
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	bi = *(*int32)(unsafe.Add(a, uint32(J)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(J)+336))
	bk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = Fn9722(m, C+24, bj, 2, base.B2i32(bk&-256 != 2147483392), q, q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+368))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = L
	bm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bm&64 != 0 {
		goto e
	}
	N = 262
f:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = N
	bn = *(*int32)(unsafe.Add(a, uint32(K)+340))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bn
	c = Fn9436(m, 72)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 219043332096
		*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
		O = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(O)
		bp = *(*int32)(unsafe.Add(a, _consts[77]))
		*(*int32)(unsafe.Add(a, uint32(c)+63)) = bp
		bA = *(*int64)(unsafe.Add(a, _consts[78]))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = bA
		bB = *(*int64)(unsafe.Add(a, _consts[79]))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = bB
		bC = *(*int64)(unsafe.Add(a, _consts[80]))
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bC
		bD = *(*int64)(unsafe.Add(a, _consts[81]))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bD
		bE = *(*int64)(unsafe.Add(a, _consts[82]))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE
		bF = *(*int64)(unsafe.Add(a, _consts[83]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bF
		*(*int32)(unsafe.Add(a, uint32(h)+72)) = 262
		*(*int32)(unsafe.Add(a, uint32(h)+64)) = c
		bq = *(*int32)(unsafe.Add(a, _consts[70]))
		br = *(*int32)(unsafe.Add(a, uint32(bq)+112))
		*(*int32)(unsafe.Add(a, uint32(h)+56)) = br
		m.G0 = b + 448
		return O
	}
a:
	return 0
c:
	I = 6
	goto d
e:
	N = 6
	goto f
}
func Fn5420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, d, u, bC, dU, ae, dV, dW, bD, bE, dX, bF, bG, dY, I, bH int32
	var bI, bJ, Q, R, S, T, dZ, d0, J, d1, bK, d2, bL, af, bM, ag int32
	var d3, bN, A, bO, C, t, L, e, l, f, n, o, d4, d5, D, E int32
	var bP, ah, bQ, bR, bS, ai, aj, bT, d6, bU, d7, bV, ak, bW, al, bX int32
	var d8, am, an, bY, bZ, ao, ap, b0, d9, b1, ea, b2, aq, b3, ar, b4 int32
	var B, F, eb, ec, G, H, b5, as, b6, b7, b8, at, au, b9, ed, ca int32
	var ee, cb, av, cc, aw, cd, ef, ax, ay, ce, cf, az, aA, cg, eg, ch int32
	var eh, ci, aB, cj, aC, ck, cl, cm, cn, aD, co, cp, cq, cr, cs, ei int32
	var U, V, W, X, Y, Z, aa, ct, cu, aE, aF, cv, ej, cw, ek, cx int32
	var aG, cy, aH, cz, el, aI, aJ, cA, cB, aK, aL, cC, em, cD, en, cE int32
	var aM, cF, aN, cG, eo, cH, cI, cJ, cK, cL, aO, aP, cM, ep, cN, eq int32
	var cO, aQ, cP, aR, cQ, aS, z, v, b, w, x, cR, aT, cS, aU, aV int32
	var cT, er, cU, es, cV, aW, cW, aX, et, cX, eu, ev, aY, aZ, cY, a0 int32
	var a1, cZ, ew, c0, ex, c1, a2, c2, a3, ey, a4, a5, c3, a6, a7, c4 int32
	var ez, c5, eA, c6, a8, c7, a9, eB, c8, eC, c9, eD, eE, eF, ba, da int32
	var db, bb, bc, dc, eG, dd, eH, de, bd, df, be, eI, bf, dg, dh, bg int32
	var bh, di, eJ, dj, eK, dk, bi, dl, bj, eL, eM, eN, dm, dn, do, bk int32
	var bl, dp, eO, dq, eP, dr, bm, ds, bn, eQ, N, eR, eS, eT, eU, bo int32
	var eV, eW, eX, q, r, s, g, p, c, h, i, j, k, dt, du, bp int32
	var dv, eY, bq, br, bs, O, bt, ab, bu, ac, ad, dw, dx, dy, bv, dz int32
	var dA, dB, dC, dD, dE, dF, dG, bw, dH, dI, dJ, K, dK, bx, by, bz int32
	var bA, dL, dM, eZ, e0, e1, e2, e3, e4, e5, dN, e6, e7, P, dO, dP int32
	var e8, e9, dQ, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var dR, fn, dS, fo, fp, fq, bB int32
	var fr, fs, dT float64
	y = 0
	d = m.G0
	u = d + -64
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bC-5) <= 4294967293 {
		goto F
	}
	ae = l0 + 48
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dV == 6 {
		goto G
	}
	bD = 1
	bE = Fn9542(m, ae, bD)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bE != 0 {
		bF = bE
		goto h
	}
	Q = ae
	R = 4
	S = 9
	T = bD
d:
	Fn9525(m, S, T, 0, R, Q)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bB = -1
i:
	m.G0 = u - -64
	return bB
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if d1 == 0 {
		goto H
	}
	bL = -1
	if J == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if bM == 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bN = -1
	A = d3
	bO = 0
	C = bM
	t = y
	L = y
	e = bN
	l = bN
	f = y
	n = bL
	o = y
K:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if d4&4 != 0 {
		goto L
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	D = d5
	E = A + 24
M:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bP == 0 {
		goto N
	}
	if D != 0 {
		goto O
	}
	if bP != 6 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bQ == 6 {
		goto Q
	}
	am = bQ
	an = ah
R:
	if am != 4 {
		goto S
	}
	bY = an + 16
	bZ = 9191721
	if bY == bZ {
		goto T
	}
	ao = bY
	ap = bZ
	b0 = 4
U:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[84]))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[84]))))
	if b1 == b2 {
		goto V
	}
	ar = b1 - b2
j:
	if ar != 0 {
		goto W
	}
	b4 = C - 1
	if b4 != 0 {
		goto X
	}
Y:
	cl = 0
	cm = 2
	if e < cl {
		goto Z
	}
	cn = 4
aa:
	bq = cm
	br = cl
	bs = cn
	O = t
	bt = e
	ab = l
	bu = f
	ac = n
	ad = o
k:
	if O != 0 {
		goto ab
	}
	dw = 0
ac:
	dx = 0
	if dx < ac {
		goto ad
	}
	dy = dx
ae:
	bv = 0
	if bv < ab {
		goto af
	}
	dz = bv
ag:
	dF = bq
	dG = br
	bw = base.B2i32(O == bv)
	dH = dy
	dI = dw
	dJ = bs
	K = O
	dK = ad & 255
	bx = bt
	by = ab
	bz = bu
	bA = ac
	dL = ad
	dM = dz
ah:
	Fn5440(m, d+-24, dI+dJ+dH+dK+dM+dF+base.B2i32(bz != 0), 9124704, 4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	Fn5481(m, d+-24, bF, l1, l4)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if 0 <= bx {
		goto ai
	}
aj:
	if dG != 0 {
		goto ak
	}
	Fn5441(m, d+-24, 9191721, 4)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	Fn5421(m, d+-24, I)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
l:
	Fn5478(m, d+-24, l0+80, l1)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if dL&1 != 0 {
		goto al
	}
am:
	switch bz {
	case 0:
		goto f
	default:
	case 2:
		goto an
	case 3:
		goto ao
	}
	Fn5441(m, d+-24, 9024522, 7)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
f:
	if 0 <= by {
		goto ap
	}
aq:
	if bw == 0 {
		goto ar
	}
as:
	if 0 <= bA {
		goto at
	}
au:
	if bw != 0 {
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if dR&64 != 0 {
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(K)))
	dS = fn - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = dS
	if dS != 0 {
		goto c
	}
	if dR&128 != 0 {
		goto av
	}
	Fn9438(m, K)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
c:
	fp = *(*int32)(unsafe.Add(a, uint32(u)+40))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(u)+44))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fq
	bB = 0
	goto i
aw:
	d0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	J = d0
	goto e
F:
	Fn9524(m, 3, 4)
	a = m.M
	dU = m.ExcPending
	if dU == 0 {
		Q = y
		R = 0
		S = 1
		T = y
		goto d
	}
a:
	return 0
h:
	bG = 9
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dY != 7 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bC == 3 {
		J = y
		goto e
	}
	bH = l0 + 96
	bI = 7
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bJ == bI {
		goto aw
	}
	if bJ == 1 {
		J = y
		goto e
	}
	Q = bH
	R = bI
	S = bG
	T = 4
	goto d
G:
	dW = *(*int32)(unsafe.Add(a, uint32(ae)))
	bF = dW
	goto h
ax:
	Q = l0 - -64
	R = 6
	S = bG
	T = 2
	goto d
H:
	bK = 0
	Fn8924(m, bK, 2, 8916541, bK)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bB = -1
	goto i
m:
	dD = -1
	dE = 0
	dF = 2
	dG = dE
	bw = 1
	dH = dA
	dI = dB
	dJ = 2
	K = y
	dK = dC
	bx = dD
	by = dD
	bz = y
	bA = bL
	dL = y
	dM = dE
	goto ah
I:
	af = 0
	dA = af
	dB = af
	dC = af
	goto m
J:
	ag = 0
	dA = ag
	dB = ag
	dC = ag
	goto m
ay:
	du = 2
	if c < 0 {
		goto az
	}
	bp = 4
aA:
	dv = 1
	if p&dv == 0 {
		goto aB
	}
	eY = *(*int32)(unsafe.Add(a, uint32(I)+24))
	bq = eY + 2
	br = dv
	bs = bp
	O = g
	bt = c
	ab = h
	bu = i
	ac = j
	ad = k
	goto k
L:
	D = bO
	E = A + 16
	goto M
b:
	dt = s - 1
	if dt != 0 {
		A = q
		bO = r
		C = dt
		t = g
		L = p
		e = c
		l = h
		f = i
		n = j
		o = k
		goto K
	}
	goto ay
N:
	q = E
	r = D
	s = C
	g = t
	p = L
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
n:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cR == 6 {
		goto aC
	}
	aY = cR
aD:
	if aY == 1 {
		goto aE
	}
	a4 = aY
aF:
	if a4 != 2 {
		ba = a4
		goto o
	}
	a5 = b + 16
	c3 = 9100151
	if a5 == c3 {
		goto aG
	}
	a6 = a5
	a7 = c3
	c4 = 2
aH:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[84]))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[84]))))
	if c5 == c6 {
		goto aI
	}
	a9 = c5 - c6
p:
	if a9 != 0 {
		goto aJ
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if eB != 4 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if c8 <= 0 {
		goto q
	}
	q = v
	r = b
	s = w
	g = t
	p = x
	c = e
	h = c8
	i = f
	j = n
	k = o
	goto b
O:
	z = A
	v = E
	b = D
	w = C
	x = L
	goto n
P:
	q = E
	r = D
	s = C
	g = t
	p = L
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
Q:
	bR = ah + 16
	bS = 9045420
	if bR == bS {
		goto aK
	}
	ai = bR
	aj = bS
	bT = 6
aL:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[84]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[84]))))
	if bU == bV {
		goto aM
	}
	al = bU - bV
r:
	if al == 0 {
		goto aN
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	am = d8
	an = bX
	goto R
aK:
	al = 0
	goto r
aO:
	al = 0
	goto r
aM:
	ak = 1
	bW = bT - ak
	if bW != 0 {
		ai = ai + ak
		aj = aj + ak
		bT = bW
		goto aL
	}
	goto aO
aN:
	q = E
	r = D
	s = C
	g = t
	p = 1
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
g:
	if V == 7 {
		goto aP
	}
	aI = V
	aJ = Y
aQ:
	if aI == 2 {
		goto aR
	}
	cH = aJ
	cI = aI
aS:
	if cI != 3 {
		aS = f
		goto s
	}
	cJ = 3
	cK = cH + 16
	cL = 9073185
	if cK == cL {
		goto aT
	}
	aO = cK
	aP = cL
	cM = cJ
aU:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[84]))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[84]))))
	if cN == cO {
		goto aV
	}
	aR = cN - cO
t:
	if aR != 0 {
		goto aW
	}
	cQ = cJ
aX:
	aS = cQ
s:
	q = aa
	r = W
	s = X
	g = t
	p = Z
	c = e
	h = l
	i = aS
	j = n
	k = o
	goto b
S:
	U = A
	V = am
	W = D
	X = C
	Y = an
	Z = L
	aa = E
	goto g
u:
	cs = *(*int32)(unsafe.Add(a, uint32(aD)))
	ei = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	U = aD
	V = ei
	W = co
	X = cp
	Y = cs
	Z = cq
	aa = cr
	goto g
T:
	ar = 0
	goto j
aY:
	ar = 0
	goto j
V:
	aq = 1
	b3 = b0 - aq
	if b3 != 0 {
		ao = ao + aq
		ap = ap + aq
		b0 = b3
		goto U
	}
	goto aY
W:
	aD = A
	co = D
	cp = C
	cq = L
	cr = E
	goto u
X:
	B = E
	F = b4
aZ:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if eb&4 != 0 {
		goto a0
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)+20))
	G = ec
	H = B + 24
a1:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if b5 == 0 {
		goto a2
	}
	if G != 0 {
		goto a3
	}
	if b5 != 6 {
		goto a4
	}
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if b6 == 6 {
		goto a5
	}
	ax = b6
	ay = as
a6:
	if ax != 4 {
		goto a7
	}
	ce = ay + 16
	cf = 9191721
	if ce == cf {
		goto a8
	}
	az = ce
	aA = cf
	cg = 4
a9:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[84]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[84]))))
	if ch == ci {
		goto ba
	}
	aC = ch - ci
v:
	if aC != 0 {
		goto bb
	}
	ck = F - 1
	if ck != 0 {
		B = H
		F = ck
		goto aZ
	}
	goto Y
a0:
	G = 0
	H = B + 16
	goto a1
a2:
	q = H
	r = G
	s = F
	g = t
	p = 0
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
a3:
	z = B
	v = H
	b = G
	w = F
	x = 0
	goto n
a4:
	q = H
	r = G
	s = F
	g = t
	p = 0
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
a5:
	b7 = as + 16
	b8 = 9045420
	if b7 == b8 {
		goto bc
	}
	at = b7
	au = b8
	b9 = 6
bd:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[84]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[84]))))
	if ca == cb {
		goto be
	}
	aw = ca - cb
w:
	if aw == 0 {
		goto bf
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	ef = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ax = ef
	ay = cd
	goto a6
bc:
	aw = 0
	goto w
bg:
	aw = 0
	goto w
be:
	av = 1
	cc = b9 - av
	if cc != 0 {
		at = at + av
		au = au + av
		b9 = cc
		goto bd
	}
	goto bg
bf:
	q = H
	r = G
	s = F
	g = t
	p = 1
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
a7:
	U = B
	V = ax
	W = G
	X = F
	Y = ay
	Z = 0
	aa = H
	goto g
a8:
	aC = 0
	goto v
bh:
	aC = 0
	goto v
ba:
	aB = 1
	cj = cg - aB
	if cj != 0 {
		az = az + aB
		aA = aA + aB
		cg = cj
		goto a9
	}
	goto bh
bb:
	aD = B
	co = G
	cp = F
	cq = 0
	cr = H
	goto u
Z:
	cn = cm
	goto aa
aP:
	ct = Y + 16
	cu = 9024522
	if ct == cu {
		goto bi
	}
	aE = ct
	aF = cu
	cv = 7
bj:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[84]))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[84]))))
	if cw == cx {
		goto bk
	}
	aH = cw - cx
x:
	if aH == 0 {
		goto bl
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	el = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aI = el
	aJ = cz
	goto aQ
bi:
	aH = 0
	goto x
bm:
	aH = 0
	goto x
bk:
	aG = 1
	cy = cv - aG
	if cy != 0 {
		aE = aE + aG
		aF = aF + aG
		cv = cy
		goto bj
	}
	goto bm
bl:
	aS = 1
	goto s
aR:
	cA = aJ + 16
	cB = 9161321
	if cA == cB {
		goto bn
	}
	aK = cA
	aL = cB
	cC = 2
bo:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[84]))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[84]))))
	if cD == cE {
		goto bp
	}
	aN = cD - cE
y:
	if aN == 0 {
		goto bq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	eo = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = cG
	cI = eo
	goto aS
bn:
	aN = 0
	goto y
br:
	aN = 0
	goto y
bp:
	aM = 1
	cF = cC - aM
	if cF != 0 {
		aK = aK + aM
		aL = aL + aM
		cC = cF
		goto bo
	}
	goto br
bq:
	q = aa
	r = W
	s = X
	g = t
	p = Z
	c = e
	h = l
	i = 2
	j = n
	k = o
	goto b
aT:
	aR = 0
	goto t
bs:
	aR = 0
	goto t
aV:
	aQ = 1
	cP = cM - aQ
	if cP != 0 {
		aO = aO + aQ
		aP = aP + aQ
		cM = cP
		goto aU
	}
	goto bs
aW:
	cQ = f
	goto aX
aC:
	aT = b + 16
	cS = 9116069
	if aT == cS {
		goto bt
	}
	aU = aT
	aV = cS
	cT = 6
bu:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[84]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[84]))))
	if cU == cV {
		goto bv
	}
	aX = cU - cV
z:
	if aX == 0 {
		goto bw
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = ev
	goto aD
bt:
	aX = 0
	goto z
bx:
	aX = 0
	goto z
bv:
	aW = 1
	cW = cT - aW
	if cW != 0 {
		aU = aU + aW
		aV = aV + aW
		cT = cW
		goto bu
	}
	goto bx
bw:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if et != 4 {
		goto by
	}
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(cX <= 0) {
		q = v
		r = b
		s = w
		g = t
		p = x
		c = cX
		h = l
		i = f
		j = n
		k = o
		goto b
	}
by:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	Fn8924(m, 0, 2, 8960102, u)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	q = v
	r = b
	s = w
	g = t
	p = x
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
o:
	if ba == 3 {
		goto bz
	}
	bf = ba
bA:
	if bf == 6 {
		goto bB
	}
	dm = bf
bC:
	if dm != 7 {
		goto bD
	}
	dn = b + 16
	do = 9052284
	if dn == do {
		goto bE
	}
	bk = dn
	bl = do
	dp = 7
bF:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[84]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[84]))))
	if dq == dr {
		goto bG
	}
	bn = dq - dr
A:
	if bn != 0 {
		goto bH
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	switch eQ - 6 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	bo = 0
	Fn8924(m, bo, 2, 8413853, bo)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	q = v
	r = b
	s = w
	g = bo
	p = x
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
aJ:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = eF
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = a5
	Fn8924(m, 0, 2, 8960102, d+-32)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	q = v
	r = b
	s = w
	g = t
	p = x
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
bK:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if eC != 4 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if c9 <= 0 {
		goto B
	}
	q = v
	r = b
	s = w
	g = t
	p = x
	c = e
	h = l
	i = f
	j = c9
	k = o
	goto b
aE:
	aZ = b + 16
	cY = 9078044
	if aZ == cY {
		goto bL
	}
	a0 = aZ
	a1 = cY
	cZ = 1
bM:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+uint32(_consts[84]))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[84]))))
	if c0 == c1 {
		goto bN
	}
	a3 = c0 - c1
C:
	if a3 == 0 {
		goto bK
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = ey
	goto aF
bL:
	a3 = 0
	goto C
bO:
	a3 = 0
	goto C
bN:
	a2 = 1
	c2 = cZ - a2
	if c2 != 0 {
		a0 = a0 + a2
		a1 = a1 + a2
		cZ = c2
		goto bM
	}
	goto bO
aG:
	a9 = 0
	goto p
bP:
	a9 = 0
	goto p
aI:
	a8 = 1
	c7 = c4 - a8
	if c7 != 0 {
		a6 = a6 + a8
		a7 = a7 + a8
		c4 = c7
		goto aH
	}
	goto bP
B:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aZ
	Fn8924(m, 0, 2, 8960102, d+-48)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	q = v
	r = b
	s = w
	g = t
	p = x
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
bQ:
	eW = Fn11659(m, z)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	q = v
	r = b
	s = w
	g = t
	p = x
	c = e
	h = l
	i = f
	j = n
	k = eW
	goto b
bz:
	da = b + 16
	db = 9051553
	if da == db {
		goto bR
	}
	bb = da
	bc = db
	dc = 3
bS:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[84]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[84]))))
	if dd == de {
		goto bT
	}
	be = dd - de
D:
	if be == 0 {
		goto bQ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = eI
	goto bA
bR:
	be = 0
	goto D
bU:
	be = 0
	goto D
bT:
	bd = 1
	df = dc - bd
	if df != 0 {
		bb = bb + bd
		bc = bc + bd
		dc = df
		goto bS
	}
	goto bU
bB:
	dg = b + 16
	dh = 9045420
	if dg == dh {
		goto bV
	}
	bg = dg
	bh = dh
	di = 6
bW:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[84]))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[84]))))
	if dj == dk {
		goto bX
	}
	bj = dj - dk
E:
	if bj == 0 {
		goto bY
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dm = eN
	goto bC
bV:
	bj = 0
	goto E
bZ:
	bj = 0
	goto E
bX:
	bi = 1
	dl = di - bi
	if dl != 0 {
		bg = bg + bi
		bh = bh + bi
		di = dl
		goto bW
	}
	goto bZ
bY:
	eL = Fn11659(m, z)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	q = v
	r = b
	s = w
	g = t
	p = eL
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
bD:
	q = v
	r = b
	s = w
	g = t
	p = x
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
bE:
	bn = 0
	goto A
b0:
	bn = 0
	goto A
bG:
	bm = 1
	ds = dp - bm
	if ds != 0 {
		bk = bk + bm
		bl = bl + bm
		dp = ds
		goto bF
	}
	goto b0
bH:
	q = v
	r = b
	s = w
	g = t
	p = x
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
bJ:
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = 0
	Fn2929(m, d+-8, z)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(u)+56))
	q = v
	r = b
	s = w
	g = eU
	p = x
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
bI:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if eR&64 == 0 {
		eS = *(*int32)(unsafe.Add(a, uint32(N)))
		*(*int32)(unsafe.Add(a, uint32(N))) = eS + 1
		q = v
		r = b
		s = w
		g = N
		p = x
		c = e
		h = l
		i = f
		j = n
		k = o
		goto b
	}
	q = v
	r = b
	s = w
	g = N
	p = x
	c = e
	h = l
	i = f
	j = n
	k = o
	goto b
az:
	bp = du
	goto aA
aB:
	bq = du
	br = 0
	bs = bp
	O = g
	bt = c
	ab = h
	bu = i
	ac = j
	ad = k
	goto k
ab:
	dw = 2
	goto ac
ad:
	dy = 2
	goto ae
af:
	dz = 2
	goto ag
ai:
	Fn5441(m, d+-24, 9116069, 6)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn5476(m, d+-24, bx)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto aj
ak:
	Fn5441(m, d+-24, 9045420, 6)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	Fn5476(m, d+-24, e4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if dN == 0 {
		goto l
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	P = e7
	dO = dN
b1:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	if dP != 5 {
		goto b2
	}
	fs = *(*float64)(unsafe.Add(a, uint32(P)))
	dT = fs
b3:
	Fn5475(m, d+-24, dT)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
b4:
	dQ = dO - 1
	if dQ != 0 {
		P = P + (e6<<1&8 ^ 24)
		dO = dQ
		goto b1
	}
	goto l
b2:
	if dP == 0 {
		goto b4
	}
	fr = Fn11645(m, P)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dT = fr
	goto b3
al:
	Fn5441(m, d+-24, 9051553, 3)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto am
ao:
	Fn5441(m, d+-24, 9073185, 3)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto f
an:
	Fn5441(m, d+-24, 9161321, 2)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto f
ap:
	Fn5441(m, d+-24, 9100151, 2)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Fn5476(m, d+-24, by)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto aq
ar:
	Fn5441(m, d+-24, 9052284, 7)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn5479(m, d+-24, K)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto as
at:
	Fn5441(m, d+-24, 9078044, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	Fn5476(m, d+-24, bA)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto au
av:
	Fn27978(m, K)
	a = m.M
	goto c
}
func Fn5577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, d, b, bt, bu, bv, bw, bx, by, bz, I, bA, ac, J, bB, ad int32
	var ae, bC, af, bD, bE, bF, h, bG, bH, bI, ag, bJ, bK, ah, ai, bL int32
	var aj, bM, bN, bO, bP, bQ, ak, C, al, am, an, K, L, ao, bR, ap int32
	var bS, aq, N, ar, O, as, bT, at, au, av, aw, P, Q, ax, bU, ay int32
	var bV, az, R, aA, S, aB, D, A, bW, aC, bX, i, aD, bY, aE, bZ int32
	var j, aF, b0, aG, b1, k, aH, b2, aI, b3, l, aJ, b4, aK, b5, b6 int32
	var b7, b8, aL, aM, b9, aN, ca, cb, cc, c, cd, E, ce, T, cf, aO int32
	var cg, aP, ch, aQ, ci, aR, cj, n, ck, cl, f, cm, cn, co, U, cp int32
	var cq, aS, cr, cs, V, B, ct, aT, aU, W, o, X, p, Y, cu, cv int32
	var Z, aV, aW, aX, F, G, cw, cx, cy, aY, cz, cA, cB, cC, aZ, cD int32
	var cE, cF, aa, cG, a0, ab, cH, cI, cJ, cK, cL, H, cM, a1, cN, e int32
	var cO, cP, cQ, cR, cS, cT, cU, q, a2, cV, a3, cW, r, a4, cX, a5 int32
	var cY, s, a6, cZ, a7, c0, t, a8, c1, a9, c2, u, ba, c3, bb, c4 int32
	var c5, c6, c7, bc, c8, bd, c9, da, be, db, bf, dc, v, bg, dd, bh int32
	var de, w, bi, df, bj, dg, x, bk, dh, bl, di, y, bm, dj, bn, dk int32
	var dl, dm, dn, bo, do, bp, dp, dq, dr, g int32
	var bq, ds, dt, du int64
	var dv, dw, dx, dy, br, bs float64
	z = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	bt = Fn11253(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	bv = *(*int32)(unsafe.Add(a, _consts[85]))
	bw = Fn9494(m, l1+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.T0[bv].(func(*base.Module, int32, int32, int32))(m, 3, bw, d+-16)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	I = Fn11250(m, bz, 8933146, 4)
	a = m.M
	if I == 0 {
		goto z
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bA == 7 {
		goto A
	}
	ac = 0
B:
	J = ac
C:
	if J == 0 {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5557(m, h, 8437660, 7, d+-24)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn5557(m, h, 8437348, 12, d+-32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn5558(m, h, 8459962, 10, d+-36)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.F64_lt(dv, float64(0)) == 0 {
		goto E
	}
F:
	ag = 0
	Fn8924(m, ag, 2, 8659418, ag)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bK == 0 {
		goto d
	}
	ah = -1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bL = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bL - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		g = ah
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	g = ah
b:
	m.G0 = b - -64
	return g
a:
	return 0
d:
	g = -1
	goto b
z:
	J = 0
	goto C
A:
	ac = I
	goto B
D:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bB == 0 {
		goto d
	}
	ad = -1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bC - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		g = ad
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	g = ad
	goto b
G:
	Fn5559(m, h, 8417330, 6, d+-40)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn5563(m, h, 8733714, 4, d+-44, d+-48)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn5559(m, h, 8596458, 8, d+-52)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ak = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C == ak {
		D = ak
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if al == 5 {
		goto H
	}
	at = C
	au = al
I:
	if au != 10 {
		D = 0
		goto r
	}
	av = at + 16
	aw = 8786158
	if av == aw {
		goto J
	}
	P = av
	Q = aw
	ax = 10
K:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[84]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[84]))))
	if ay == az {
		goto L
	}
	S = ay - az
u:
	if S != 0 {
		goto M
	}
	aB = 2
N:
	D = aB
r:
	dx = *(*float64)(unsafe.Add(a, uint32(b)+40))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+32))
	A = Fn5983(m, dx, dy, bF, d+-56, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if A == 0 {
		goto O
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+40))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn9493(m, 1, 83360)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	E = Fn9493(m, 1, 176)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+68)) = uint8(base.B2i32(cc != T))
	*(*float64)(unsafe.Add(a, uint32(E)+32)) = bs
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	cf = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = uint16(cf)
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = T
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(br, bs), float64(1000)))
	aO = Fn9462(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	aP = 0
	Fn11252(m, aO, aP, 4522, aP)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aQ = Fn9462(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = aQ
	aR = 0
	Fn11252(m, aQ, aR, 4523, aR)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		goto P
	}
	f = Fn9462(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 107374182400
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+41)) = uint8(cn)
	ds = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = du
	co = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(co)
	U = f
v:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cp)+108)) = U
	cq = *(*int32)(unsafe.Add(a, _consts[94]))
	aS = Fn11250(m, cq, 8666842, 25)
	a = m.M
	if aS != 0 {
		goto Q
	}
	V = 0
R:
	if V != 0 {
		goto S
	}
	B = 0
T:
	if B == 0 {
		goto s
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ct == 0 {
		goto s
	}
	aT = 8817096
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aU != 0 {
		goto U
	}
	aX = aT
V:
	F = aX
	G = 0
t:
	cw = Fn27806(m, G)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cy = Fn27806(m, cx)
	a = m.M
	if cw-cy == 0 {
		goto s
	}
	aY = 0
	Fn8924(m, aY, 8, 8760295, aY)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
s:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cA)+96)) = 0
	cB = Fn11410(m, 8713390, 31)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+100)) = cB
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5436(m, aZ, cD, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aa = Fn11250(m, h, 8701267, 6)
	a = m.M
	if aa == 0 {
		goto W
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if cG == 7 {
		goto X
	}
	a0 = 0
Y:
	ab = a0
Z:
	if ab != 0 {
		goto aa
	}
ab:
	cJ = Fn11410(m, 8501928, 26)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 1 {
		goto ac
	}
	e = 0
ad:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5923(m, c, A, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn5924(m, c)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		goto ae
	}
	if e == 0 {
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	Fn5988(m, e, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	q = e
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a2&64 != 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = cV - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto c
	}
	if a2&128 != 0 {
		goto ag
	}
	Fn9438(m, q)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a4&64 != 0 {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = cX - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto e
	}
	if a4&128 != 0 {
		goto ah
	}
	Fn9438(m, r)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a6&64 != 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto f
	}
	if a6&128 != 0 {
		goto ai
	}
	Fn9438(m, s)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a8&64 != 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = c1 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto g
	}
	if a8&128 != 0 {
		goto aj
	}
	Fn9438(m, t)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ba&64 != 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto h
	}
	if ba&128 != 0 {
		goto ak
	}
	Fn9438(m, u)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5982(m, A, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if c7 == 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = 0
	goto b
E:
	dw = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_lt(dw, float64(0)) == 0 {
		goto G
	}
	goto F
H:
	am = C + 16
	an = 8592375
	if am == an {
		goto al
	}
	K = am
	L = an
	ao = 5
am:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[84]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[84]))))
	if ap == aq {
		goto an
	}
	O = ap - aq
x:
	if O == 0 {
		D = 1
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = as
	au = bT
	goto I
al:
	O = 0
	goto x
ao:
	O = 0
	goto x
an:
	N = 1
	ar = ao - N
	if ar != 0 {
		K = K + N
		L = L + N
		ao = ar
		goto am
	}
	goto ao
J:
	S = 0
	goto u
ap:
	S = 0
	goto u
L:
	R = 1
	aA = ax - R
	if aA != 0 {
		P = P + R
		Q = Q + R
		ax = aA
		goto K
	}
	goto ap
M:
	aB = 0
	goto N
O:
	aC = 0
	Fn8924(m, aC, 2, 8905878, aC)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aD&64 != 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = bY - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto i
	}
	if aD&128 != 0 {
		goto aq
	}
	Fn9438(m, i)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aF&64 != 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto j
	}
	if aF&128 != 0 {
		goto ar
	}
	Fn9438(m, j)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&64 != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	if aH&128 != 0 {
		goto as
	}
	Fn9438(m, k)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aJ&64 != 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto l
	}
	if aJ&128 != 0 {
		goto at
	}
	Fn9438(m, l)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
l:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5982(m, 0, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if b8 == 0 {
		goto d
	}
	aL = -1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		g = aL
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = aL
	goto b
aq:
	Fn27978(m, i)
	a = m.M
	goto i
ar:
	Fn27978(m, j)
	a = m.M
	goto j
as:
	Fn27978(m, k)
	a = m.M
	goto k
at:
	Fn27978(m, l)
	a = m.M
	goto l
P:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ck&64 != 0 {
		U = n
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cl + 1
	U = n
	goto v
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(aS)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	V = cs
	goto R
S:
	B = V + 16
	goto T
U:
	W = B + 1
	o = aT
	X = 3
	p = aU
au:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Y == 0 {
		F = o
		G = p
		goto t
	}
	if X == 0 {
		F = o
		G = p
		goto t
	}
	if p != Y {
		goto av
	}
aw:
	Z = 1
	aV = o + Z
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aW != 0 {
		W = W + Z
		o = aV
		X = X - Z
		p = aW
		goto au
	}
	aX = aV
	goto V
av:
	cu = Fn27806(m, p)
	a = m.M
	cv = Fn27806(m, Y)
	a = m.M
	if cu != cv {
		F = o
		G = p
		goto t
	}
	goto aw
W:
	ab = 0
	goto Z
X:
	a0 = aa
	goto Y
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn5543(m, cH, ab)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ab
ae:
	if e == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if be&64 != 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = db - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto m
	}
	if be&128 != 0 {
		goto ax
	}
	Fn9438(m, e)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bg&64 != 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = dd - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto n
	}
	if bg&128 != 0 {
		goto ay
	}
	Fn9438(m, v)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bi&64 != 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	bj = df - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto o
	}
	if bi&128 != 0 {
		goto az
	}
	Fn9438(m, w)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bk&64 != 0 {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = dh - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto p
	}
	if bk&128 != 0 {
		goto aA
	}
	Fn9438(m, x)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bm&64 != 0 {
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = dj - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		goto q
	}
	if bm&128 != 0 {
		goto aB
	}
	Fn9438(m, y)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
q:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5982(m, A, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if dn == 0 {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = do - 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
y:
	Fn5920(m, c, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto d
aC:
	Fn5922(m, c, a1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	q = H
	goto af
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = Fn5984(m, A, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a1 = Fn5987(m, H)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if a1 != 0 {
		goto aC
	}
	e = H
	goto ad
ag:
	Fn27978(m, q)
	a = m.M
	goto c
ah:
	Fn27978(m, r)
	a = m.M
	goto e
ai:
	Fn27978(m, s)
	a = m.M
	goto f
aj:
	Fn27978(m, t)
	a = m.M
	goto g
ak:
	Fn27978(m, u)
	a = m.M
	goto h
ax:
	Fn27978(m, e)
	a = m.M
	goto m
ay:
	Fn27978(m, v)
	a = m.M
	goto n
az:
	Fn27978(m, w)
	a = m.M
	goto o
aA:
	Fn27978(m, x)
	a = m.M
	goto p
aB:
	Fn27978(m, y)
	a = m.M
	goto q
}
func Fn5611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, a3, b, a4, I, a5, c, a6, a7, a8, a9, ba, n, bb, bc, Z int32
	var J, bd, z, o, be, bf, aa, ab, ac, bg, K, bh, bi, bj, ad, bk int32
	var bl, bm, ae, bn, bo, bp, bq, br, bs, A, e, B, bt, C, bu, i int32
	var bv, bw, D, bx, af, by, ag, g, E, j, ah, bz, bA, bB, d, ai int32
	var aj, ak, bC, bD, al, bE, bF, L, h, N, am, bG, bH, O, an, p int32
	var ao, bI, ap, bJ, aq, bK, bL, bM, bN, bO, ar, bP, bQ, bR, q, bS int32
	var as, bT, P, at, au, r, bU, av, bV, s, bW, bX, bY, Q, R, S int32
	var aw, T, bZ, t, k, b0, b1, ax, b2, U, ay, b3, b4, az, b5, b6 int32
	var V, W, aA, b7, aB, b8, aC, F, b9, aD, ca, cb, cc, cd, ce, cf int32
	var cg, f, aE, ch, ci, u, cj, X, aF, ck, G, aG, l, aH, cl, cm int32
	var cn, aI, aJ, v, aK, co, w, x, cp, aL, cq, aM, aN, cr, cs, aO int32
	var ct, cu, aP, cv, cw, aQ, cx, cy, cz, cA, aR, cB, aS, cC, cD, cE int32
	var aT, cF, aU, aV, cG, cH, aW, cI, cJ, aX, cK, aY, cL, cM, Y, aZ int32
	var y, a0, cN, a1, cO, a2, cP, cQ, cR, cS int32
	_, _, _, _ = bi, cd, cr, cy
	H = 0
	a3 = m.G0
	b = a3 - 144
	m.G0 = b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a4 == 8 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 144
	return
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a6 != 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bp = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 136
	bq = Fn9561(m, bo, I, 9004321, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	A = *(*int32)(unsafe.Add(a, uint32(bs)))
	e = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if e == 0 {
		goto p
	}
	B = Fn9493(m, e, 4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	C = Fn9493(m, e, 4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	i = Fn9493(m, e, 4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	D = Fn9493(m, bw, 4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if af != 0 {
		goto q
	}
r:
	r = Fn9459(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1413829453
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if av < bV {
		goto s
	}
t:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cK - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11795(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
g:
	if 0 < e {
		goto u
	}
v:
	Fn9438(m, i)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn9438(m, B)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn9438(m, C)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn9438(m, D)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	I = l0 + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	c = *(*int32)(unsafe.Add(a, uint32(a5-8)))
	if c != 0 {
		goto m
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 104
	a9 = Fn9561(m, a7, I, 9226148, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto w
	}
	n = Fn11253(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if 0 < bc {
		goto x
	}
y:
	Fn5590(m, l0, l1, c, 9027515, 4, b+48, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = bm - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto b
	}
	Fn11795(m, n)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		goto b
	}
a:
	return
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	Z = H
	J = 8
z:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	z = bd + J
	o = *(*int32)(unsafe.Add(a, uint32(z-8)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if be != 10 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	bg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	if ac&65280 == 0 {
		goto h
	}
	K = ab
B:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
h:
	bi = Fn11300(m, n, b+120)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ad = Z + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad < bk {
		Z = ad
		J = J + 16
		goto z
	}
	goto y
A:
	bf = *(*int32)(unsafe.Add(a, uint32(z-4)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	if aa&65280 != 0 {
		K = o
		goto B
	}
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	by = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ag = 0
	g = by
	E = H
	j = H
	ah = af
C:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bz&4 != 0 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = bA
	ai = bB
	aj = E
	ak = g + 24
E:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bC != 0 {
		goto F
	}
	at = j
G:
	au = ah - 1
	if au != 0 {
		ag = d
		g = ak
		E = aj
		j = at
		ah = au
		goto C
	}
	goto r
D:
	d = ag
	ai = E
	aj = E + 1
	ak = g + 16
	goto E
F:
	if d != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	al = b + 48
	bE = Fn9111(m, al, 40, 8433155, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	L = al
	h = bE
I:
	N = j << 2
	am = C + N
	bG = Fn5626(m, c, L, h, am)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	ar = D + bO<<2
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bP + 1
	if d != 0 {
		goto K
	}
	q = Fn9485(m, h&-8+24)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	as = q + 16
	if h != 0 {
		goto L
	}
M:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(h+as))) = uint8(bT)
	P = q
i:
	*(*int32)(unsafe.Add(a, uint32(N+B))) = g
	*(*int32)(unsafe.Add(a, uint32(N+i))) = P
	at = j + 1
	goto G
H:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = d + 16
	h = bD
	goto I
J:
	if 0 < j {
		goto N
	}
O:
	Fn9438(m, i)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn9438(m, B)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn9438(m, C)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn9438(m, D)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
N:
	O = i
	an = j
P:
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ao&64 != 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = bI - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto e
	}
	if ao&128 != 0 {
		goto Q
	}
	Fn9438(m, p)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
e:
	aq = an - 1
	if aq != 0 {
		O = O + 4
		an = aq
		goto P
	}
	goto O
Q:
	Fn27978(m, p)
	a = m.M
	goto e
K:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bQ&64 != 0 {
		P = d
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
	P = d
	goto i
L:
	base.MemoryCopy(m, as, L, h)
	goto M
s:
	s = 0
R:
	bW = *(*int32)(unsafe.Add(a, uint32(D+s<<2)))
	if bW == 0 {
		goto c
	}
	bX = Fn11253(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	if 0 < e {
		goto S
	}
T:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if b7 == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto c
	}
	aV = b + 120
U:
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	Fn11795(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
c:
	aW = s + 1
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW < cI {
		s = aW
		goto R
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if cJ == 0 {
		goto g
	}
	goto t
V:
	F = s << 4
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = F + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ca == 1 {
		goto W
	}
	cy = Fn10029(m, aD, b+104, b+88, 1, b+120)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
X:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if cA == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cB = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cB - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11795(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
j:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if cE == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cF - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto c
	}
	aV = b + 88
	goto U
S:
	Q = 0
	R = C
	S = B
	aw = e
	T = i
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if s == bZ {
		goto Z
	}
	V = Q
aa:
	W = 4
	aA = aw - 1
	if aA != 0 {
		Q = V
		R = R + W
		S = S + W
		aw = aA
		T = T + W
		goto Y
	}
	if V != 0 {
		goto V
	}
	goto T
Z:
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	if t == 0 {
		goto ab
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if b0 != 10 {
		goto ac
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	if ay&65280 == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
d:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	b5 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Fn9579(m, b+120, az+16, b5, b+88)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	V = Q + 1
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1
	if ax&65280 == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b2 + 1
	goto d
W:
	Fn5628(m, aD, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cd = Fn10029(m, cc+F, b+104, b+88, 1, b+120)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = m.G0
	f = cg - 32
	m.G0 = f
	aE = b + 120
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+24))
	u = Fn11256(m, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	X = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aF != 0 {
		goto ad
	}
ae:
	Fn5629(m, 9124709, f+16, cf+F)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = cu - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP == 0 {
		goto af
	}
ag:
	m.G0 = f + 32
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = 0
	Fn5631(m, cw+F, aQ, aQ)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto X
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(X)+16))
	G = 0
	aG = aF
	l = ck
	aH = 0
ah:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if cl&4 != 0 {
		goto ai
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aI = G
	aJ = cn
	v = cm
	aK = l + 24
aj:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if co != 0 {
		goto ak
	}
al:
	aO = aG - 1
	if aO != 0 {
		G = aI
		aG = aO
		l = aK
		aH = v
		goto ah
	}
	goto ae
ai:
	aI = G + 1
	aJ = G
	v = aH
	aK = l + 16
	goto aj
ak:
	if v != 0 {
		goto am
	}
	aM = aJ
	aN = 4
an:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	cr = Fn11300(m, u, f)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto al
am:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = Fn9485(m, w&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aL = x + 16
	if w != 0 {
		goto ao
	}
ap:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+w))) = uint8(cq)
	aM = x
	aN = 262
	goto an
ao:
	base.MemoryCopy(m, aL, v+16, w)
	goto ap
af:
	Fn11795(m, u)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto ag
u:
	Y = i
	aZ = e
aq:
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if a0&64 != 0 {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto f
	}
	if a0&128 != 0 {
		goto ar
	}
	Fn9438(m, y)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
f:
	a2 = aZ - 1
	if a2 != 0 {
		Y = Y + 4
		aZ = a2
		goto aq
	}
	goto v
ar:
	Fn27978(m, y)
	a = m.M
	goto f
}
func Fn7267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, bc, b, r, bd, z, be, N, bf, O, bg, bh, P, ag, ah, bi int32
	var bj, bk, bl, bm, s, ai, i, l, Q, R, bn, aj, ak, bo, al, am int32
	var bp, bq, br, an, d, bs, bt, ao, n, ap, A, bu, aq, bv, bw, bx int32
	var by, ar, bz, as, bA, bB, bC, B, S, o, at, C, D, bD, bE, T int32
	var t, au, bF, bG, U, av, bH, aw, bI, V, u, ax, bJ, bK, W, ay int32
	var bL, az, bM, bN, bO, aA, bP, bQ, bR, aB, bS, aC, v, bT, aD, g int32
	var aE, j, X, aF, Y, aG, aH, aI, Z, aJ, aK, k, p, E, F, bU int32
	var bV, aa, G, aL, bW, bX, aM, bY, ab, H, aN, bZ, b0, aO, aP, b1 int32
	var b2, b3, b4, b5, b6, aQ, b7, b8, b9, h, ca, aR, cb, aS, cc, cd int32
	var ce, c, cf, cg, w, aT, ch, aU, ci, ac, aV, I, J, K, aW, ad int32
	var cj, ck, cl, cm, cn, aX, aY, co, cp, aZ, ae, a0, af, a1, cq, a2 int32
	var L, a3, cr, e, cs, ct, a4, cu, q, a5, cv, f, cw, cx, cy, cz int32
	var a6, a7, cA, x, cB, cC, cD, cE, cF, cG, cH, cI, a8, cJ, a9, cK int32
	var cL, cM, cN, cO, cP, ba, bb int32
	var cQ, cR, cS, cT int64
	_, _, _, _, _, _, _ = bN, bQ, b1, b5, ck, cx, cO
	y = 0
	bc = m.G0
	b = bc - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	if uint32(r) <= 1 {
		goto l
	}
	N = l0 + 48
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bf == 1 {
		goto m
	}
	bg = Fn9627(m, N, b+48, b+28, b+96)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P != 0 {
		goto n
	}
	ag = 9
o:
	if P != 0 {
		goto p
	}
	ah = 13
q:
	Fn9525(m, ag, 1, P, ah, N)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
l:
	Fn9524(m, 2, -1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = 0
	Fn9525(m, 1, z, z, z, z)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto b
	}
a:
	return
f:
	Fn9622(m, b+28)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bk&8 != 0 {
		goto r
	}
	s = l0 - -64
	ai = 1
	i = r - ai
	if i != ai {
		goto s
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if b8 != 7 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ca != 0 {
		goto u
	}
v:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if aS&65280 == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + 1
	goto b
m:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto f
n:
	ag = 11
	goto o
p:
	ah = 0
	goto q
r:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9525(m, 10, r, bl, 0, N)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
s:
	l = s
	Q = 1
	R = y
w:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bn != 7 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	if uint32(R) < uint32(ao) {
		goto y
	}
	n = R
z:
	ap = Q + 1
	if r != ap {
		l = l + 16
		Q = ap
		R = n
		goto w
	}
	A = Fn11257(m, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if A == 0 {
		goto A
	}
	aq = 1
	bv = Fn11261(m, A, aq, aq)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if by == 0 {
		goto C
	}
	aC = i & 7
	v = Fn9488(m, i, 16, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aD = 0
	if 7 <= uint32(r-2) {
		goto D
	}
	aF = aD
E:
	Y = aF<<4 + v + 12
	aG = aC
F:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	aH = aG - 1
	if aH != 0 {
		Y = Y + 16
		aG = aH
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 96
	if n == 0 {
		goto g
	}
	aI = y
H:
	Z = 0
I:
	aJ = 4
	aK = Z << (uint(aJ) % 32)
	k = v + aK
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = *(*int32)(unsafe.Add(a, uint32(aK+s)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bU&aJ != 0 {
		goto J
	}
	if uint32(F) <= uint32(p) {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ab = p
	H = bY + p*24
K:
	aN = H + 8
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bZ != 0 {
		goto L
	}
	aO = ab + 1
	if F != aO {
		ab = aO
		H = H + 24
		goto K
	}
d:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
h:
	aP = Z + 1
	if aP != i {
		Z = aP
		goto I
	}
	b1 = Fn10030(m, b+48, b+28)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if b3 == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = Fn11301(m, b4, b+96)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aQ = aI + 1
	if aQ != n {
		aI = aQ
		goto H
	}
g:
	Fn9438(m, v)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
x:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aj == 10 {
		goto M
	}
	al = l
	am = aj
N:
	switch am&255 - 2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	case 7:
		goto V
	case 8, 9, 13, 15:
		goto W
	case 10:
		goto X
	case 11:
		goto Y
	case 12:
		goto Z
	case 14:
		goto aa
	case 16:
		goto ab
	case 17:
		goto ac
	default:
		an = 8710061
	}
ad:
	d = an
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn9532(m, Q+1, 8677769, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
ab:
	an = 8704188
	goto ad
P:
	d = 8779819
	goto c
O:
	d = 8799752
	goto c
W:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	d = 8493834
	goto c
aa:
	d = 8894789
	goto c
Z:
	d = 8890053
	goto c
T:
	d = 8414624
	goto c
Y:
	d = 8837936
	goto c
X:
	d = 8838188
	goto c
V:
	d = 8868385
	goto c
S:
	d = 8757634
	goto c
R:
	d = 8493975
	goto c
Q:
	d = 8459706
	goto c
U:
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	d = br + 16
	goto c
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	al = ak + 8
	am = bo
	goto N
y:
	n = ao
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
B:
	Fn9438(m, A)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
C:
	ar = Fn9493(m, i, 4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if n == 0 {
		goto i
	}
	as = y
ae:
	bA = *(*int32)(unsafe.Add(a, _consts[96]))
	if bA != 0 {
		goto i
	}
	bB = Fn11256(m, i)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	B = 0
af:
	S = ar + B<<2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	at = 4
	C = *(*int32)(unsafe.Add(a, uint32(s+B<<(uint(at)%32))))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bD&at != 0 {
		goto ag
	}
	if uint32(D) <= uint32(o) {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	V = o
	u = bI + o*24
ah:
	ax = u + 8
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bJ != 0 {
		goto ai
	}
	az = V + 1
	if D != az {
		V = az
		u = u + 24
		goto ah
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
j:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = Fn11301(m, bM, b+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aA = B + 1
	if aA != i {
		B = aA
		goto af
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = Fn11301(m, bP, b+96)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aB = as + 1
	if aB != n {
		as = aB
		goto ae
	}
i:
	Fn9438(m, ar)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ag:
	if uint32(D) <= uint32(o) {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	T = o
	t = bE + o<<4
aj:
	au = t + 8
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bF != 0 {
		goto ak
	}
	aw = T + 1
	if D != aw {
		T = aw
		t = t + 16
		goto aj
	}
	goto e
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if av&65280 != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	goto j
al:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bH + 1
	goto am
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(u+4)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if ay&65280 != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(S))) = V + 1
	goto j
an:
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bL + 1
	goto ao
D:
	g = v
	aE = aD
ap:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(g+124))) = j
	*(*int32)(unsafe.Add(a, uint32(g+108))) = j
	*(*int32)(unsafe.Add(a, uint32(g+92))) = j
	*(*int32)(unsafe.Add(a, uint32(g+76))) = j
	*(*int32)(unsafe.Add(a, uint32(g+60))) = j
	*(*int32)(unsafe.Add(a, uint32(g+44))) = j
	*(*int32)(unsafe.Add(a, uint32(g+28))) = j
	*(*int32)(unsafe.Add(a, uint32(g+12))) = j
	X = aE + 8
	if i&-8 != X {
		g = g + 128
		aE = X
		goto ap
	}
	if aC == 0 {
		goto G
	}
	aF = X
	goto E
J:
	if uint32(F) <= uint32(p) {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aa = p
	G = bV + p<<4
aq:
	aL = G + 8
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bW != 0 {
		goto ar
	}
	aM = aa + 1
	if F != aM {
		aa = aM
		G = G + 16
		goto aq
	}
	goto d
ar:
	bX = *(*int32)(unsafe.Add(a, uint32(aL)))
	cQ = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(k))) = cQ
	goto h
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	cR = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(k))) = cR
	goto h
t:
	Fn9530(m, 2, 6, s)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 96
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cd&4 != 0 {
		goto at
	}
	e = Fn11256(m, aR)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11264(m, e)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if a4 == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = cu
	a5 = a4 * 24
au:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if cv == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	f = *(*int32)(unsafe.Add(a, uint32(q+20)))
	cw = *(*int32)(unsafe.Add(a, uint32(q+16)))
	cx = Fn10030(m, b+48, b+28)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if cz == 0 {
		goto b
	}
	if f != 0 {
		goto av
	}
	cO = Fn11299(m, e, cw, b+96)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
k:
	ba = 24
	bb = a5 - ba
	if bb != 0 {
		q = q + ba
		a5 = bb
		goto au
	}
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aR != 0 {
		goto as
	}
	goto v
at:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = Fn11256(m, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Fn11262(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aT == 0 {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = 4
	aV = aT << (uint(ac) % 32)
	I = ch
	J = ci + w<<(uint(ac)%32)
	K = aU - w
	aW = aV
	ad = aU
ax:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if cj != 0 {
		goto ay
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	ae = ad + 1
	a0 = aZ
az:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(J))) = cS
	*(*int32)(unsafe.Add(a, uint32(J+8))) = a0
	af = 16
	a1 = aW - af
	if a1 != 0 {
		I = I + af
		J = J + af
		K = K - 1
		aW = a1
		ad = ae
		goto ax
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = cq
	L = w + int32(uint32(aV-16)>>(uint(ac)%32)) + 1
	a3 = ae
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L + cr - (a2 + a3)
	goto b
aw:
	a2 = w
	L = w
	a3 = 0
	goto aA
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	ck = Fn10030(m, b+48, b+28)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if cm == 0 {
		aX = 0
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = aX
		aY = aX - K
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = aY
		co = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = aY
		cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = cp - co - K
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = ad
	a0 = cn
	goto az
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a6 + 1
	cT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	a7 = a6 * 24
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = a7 + cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(x))) = cT
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cC&64 != 0 {
		goto aB
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cD & -17
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cE&64 == 0 {
		goto aC
	}
aD:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cG == 0 {
		cH = *(*int32)(unsafe.Add(a, uint32(f)+12))
		cI = Fn11766(m, f+16, cH)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = cI
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = f
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = a8
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = (a8 | cJ) << 2
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(a9+cK)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(cM+a9))) = a7
	cN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cN + 1
	goto k
aC:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cF + 1
	goto aD
}
func Fn9867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, a1, d, b, c, Z, a2, H, I, J, K, B, L, aa, N, a3 int32
	var a4, a5, C, a6, ab, ac, a7, a8, a9, ba, bb, bc, bd, o, ad, O int32
	var ae, af, P, j, be, p, bf, bg, bh, bi, bj, bk, bl, bm, h, bn int32
	var bo, ag, bp, e, ah, ai, aj, Q, ak, bq, br, bs, q, R, al, bt int32
	var am, bu, bv, bw, D, an, ao, bx, ap, by, aq, E, bz, bA, bB, bC int32
	var S, bD, bE, bF, ar, bG, bH, bI, as, bJ, bK, at, bL, f, au, av int32
	var aw, T, ax, bM, bN, bO, r, U, ay, bP, az, bQ, bR, bS, F, aA int32
	var aB, bT, aC, bU, aD, s, aE, bV, aF, bW, bX, aG, bY, bZ, b0, b1 int32
	var k, b2, aH, b3, b4, b5, b6, aI, b7, b8, b9, ca, cb, aJ, cc, aK int32
	var aL, t, aM, V, aN, aO, W, l, cd, n, ce, cf, aP, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aQ, u, cw int32
	var aR, cx, cy, cz, G, v, cA, cB, i, cC, aS, w, cD, X, aT, aU int32
	var cE, cF, x, y, z, A, cG, cH, aV, g, cI, cJ, cK, cL, cM, cN int32
	var aW, cO, cP, aX, cQ, aY, cR, cS, cT, aZ, cU, cV, cW, cX, a0, cY int32
	var cZ, c0, c1, c2, c3, c4, c5 int32
	Y = 0
	a1 = m.G0
	d = a1 - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == Y {
		goto e
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(c) <= 511 {
		goto q
	}
	switch c - 512 {
	case 0, 1, 2, 4, 5, 9, 10, 11, 12, 13, 14, 15, 18, 37:
		goto c
	case 3, 6, 7, 8, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto d
	default:
	}
	if uint32(c-770) < 2 {
		goto c
	}
	if c == 1028 {
		goto c
	}
d:
	Fn11865(m, 64, 8525716, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11865(m, 64, 8666083, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11865(m, 64, 8825810, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11865(m, 64, 8666027, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11865(m, 64, 8525716, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 48
	return
c:
	if c <= 256 {
		goto v
	}
	switch c - 257 {
	case 0:
		goto w
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto b
	case 4:
		goto x
	case 18:
		goto y
	default:
	}
	switch c - 516 {
	case 0:
		goto j
	case 1:
		goto z
	case 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto b
	case 11:
		goto A
	default:
	}
	if c == 770 {
		goto j
	}
b:
	Fn9686(m, b, 7409, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto e
k:
	switch c + -64 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto c
	default:
	}
	if uint32(c-128) < 2 {
		goto c
	}
	goto d
B:
	if int32(1)<<(uint(c)%32)&25 != 0 {
		goto c
	}
	goto k
q:
	if c <= 256 {
		goto C
	}
	Z = c - 257
	if 18 < uint32(Z) {
		goto d
	}
	if int32(1)<<(uint(Z)%32)&266271 == 0 {
		goto d
	}
	goto c
C:
	if uint32(c) <= 4 {
		goto B
	}
	goto k
a:
	return
v:
	if c != 0 {
		goto D
	}
	Fn9684(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn9669(m, 2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bl
	goto b
D:
	if c != 69 {
		goto E
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if a8&16 == 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a9 != 0 {
		goto G
	}
	ba = Fn9877(m, d+24, b, 2, 0, -1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9684(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 16 <= uint32(ad-O) {
		goto H
	}
	ae = 32
	af = ad - o
	if uint32(af) <= uint32(ae) {
		goto I
	}
	P = af
J:
	j = Fn9485(m, P)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[97])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + P
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 32
	p = j + 16
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = 66
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ba
	bf = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto e
G:
	Fn11865(m, 64, 8665925, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11865(m, 64, 8968168, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11865(m, 64, 8869079, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11865(m, 64, 8464208, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if c != 128 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 0 {
		goto b
	}
	I = 0
	J = Y
N:
	K = b + 12 + I<<2
	B = I
	L = 0
O:
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if N != 4 {
		goto P
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	C = base.B2i32(a5 == 1)
Q:
	if (J^1|C)&1 == 0 {
		goto M
	}
	if L&1 != 0 {
		goto R
	}
	ab = B + 1
	if H != ab {
		K = K + 4
		B = ab
		L = C
		goto O
	}
	if J&1 != 0 {
		goto l
	}
	goto b
S:
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(a7)
	goto b
l:
	goto S
T:
	ac = 1
	if B != H-1 {
		I = B + ac
		J = ac
		goto N
	}
	goto l
P:
	if N != 549 {
		goto U
	}
	if L&1 == 0 {
		goto T
	}
	Fn11865(m, 64, 8446099, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if N != 258 {
		C = 0
		goto Q
	}
	Fn11865(m, 64, 8899460, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if C != 0 {
		goto L
	}
	Fn11865(m, 64, 8446099, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 16
	p = O
	goto K
I:
	P = ae
	goto J
j:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if cv != 516 {
		goto V
	}
	aQ = 12
W:
	u = *(*int32)(unsafe.Add(a, uint32(aQ+b)))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if cw != 3 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if cx == 1 {
		goto X
	}
Y:
	G = *(*int32)(unsafe.Add(a, _consts[99]))
	v = *(*int32)(unsafe.Add(a, uint32(G)+104))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cA&64 == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aS = 9355702
	w = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if w == 0 {
		goto ab
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if cD&64 != 0 {
		goto ac
	}
	X = 9256452
	aT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aT == 0 {
		goto ad
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto ae
	}
	cE = *(*int32)(unsafe.Add(a, _consts[70]))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+28))
	x = aU
	y = cF
	z = w
	A = X
f:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = cC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	cG = Fn11845(m, 0, 8388816, d)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cG
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if cI == 516 {
		goto ag
	}
	Fn9879(m, g)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if cY != 64 {
		goto r
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if cZ == 6 {
		goto b
	}
	Fn11865(m, 64, 8826448, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn11865(m, 64, 8433934, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11865(m, 64, 8526284, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn11865(m, 64, 8552065, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ck == 0 {
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9879(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	if cp != 3 {
		goto b
	}
	Fn11865(m, 64, 8665786, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if ch != 8 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ci != 0 {
		goto b
	}
	Fn11865(m, 64, 8433887, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[98])) = bZ
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+2)))
	b1 = *(*int32)(unsafe.Add(a, _consts[100]))
	k = Fn9870(m, bY, b0, d+23, 1, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	b3 = Fn9871(m, d+24, k, aH)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto al
	}
	Fn9684(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aJ = 0
	cc = *(*int32)(unsafe.Add(a, _consts[101]))
	if cc != 0 {
		goto am
	}
	aK = aJ
an:
	if aH != 0 {
		goto ao
	}
	aL = aK
ap:
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if 24 <= uint32(aM-V) {
		goto aq
	}
	aN = 40
	aO = aM - t
	if uint32(aO) <= uint32(aN) {
		goto ar
	}
	W = aO
as:
	l = Fn9485(m, W)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[97])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + W
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 40
	n = l + 16
at:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aL)
	ce = 65
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cf&64 != 0 {
		goto au
	}
	aP = 262
av:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aP
	cg = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if bL != 64 {
		goto ai
	}
	f = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, _consts[70]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+260))
	T = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if au == T {
		goto aw
	}
	r = au
	U = av
ax:
	ay = *(*int32)(unsafe.Add(a, uint32(U)+264))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if bP == r {
		goto ay
	}
	F = r
	aA = U
az:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bT != F {
		goto aA
	}
	aC = 16
	bU = Fn11669(m, f+aC, F, aB+aC, F)
	a = m.M
	if bU != 0 {
		goto aB
	}
	aD = 3
aC:
	s = aD
h:
	if s != 3 {
		goto aD
	}
	Fn11865(m, 64, 8644488, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bn != 64 {
		goto ak
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bo != 6 {
		goto aE
	}
aF:
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, _consts[70]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+260))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if ah == Q {
		goto aG
	}
	q = ah
	R = ai
aH:
	al = *(*int32)(unsafe.Add(a, uint32(R)+264))
	bt = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if bt == q {
		goto aI
	}
	D = q
	an = R
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(an)+84))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bx != D {
		goto aK
	}
	ap = 16
	by = Fn11669(m, e+ap, D, ao+ap, D)
	a = m.M
	if by != 0 {
		goto aL
	}
	aq = 3
aM:
	E = aq
i:
	switch E {
	case 0:
		goto aN
	default:
	case 3:
		goto aO
	}
m:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	bK = bJ | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bK)
	goto b
aE:
	ag = 0
	Fn11869(m, ag, 8756948, ag)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto aF
aN:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bA != 6 {
		goto aj
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	S = Fn9878(m, bB, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bE&64 != 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bF - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto n
	}
	Fn9438(m, e)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
n:
	if e == S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	bH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bI = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(bI)
	if bH&64 != 0 {
		goto aP
	}
	as = 262
aQ:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	goto m
aO:
	Fn11865(m, 64, 8505653, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ak = 16
	bq = Fn11669(m, e+ak, Q, aj+ak, Q)
	a = m.M
	if bq != 0 {
		br = *(*int32)(unsafe.Add(a, _consts[70]))
		bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
		q = bs
		R = br
		goto aH
	}
	E = 1
	goto i
aI:
	am = 16
	bu = Fn11669(m, e+am, q, al+am, q)
	a = m.M
	if bu != 0 {
		bv = *(*int32)(unsafe.Add(a, _consts[70]))
		bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
		D = bw
		an = bv
		goto aJ
	}
	E = 2
	goto i
aK:
	E = 0
	goto i
aL:
	aq = 0
	goto aM
aP:
	as = 6
	goto aQ
g:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
aR:
	Fn9438(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto g
aw:
	ax = 16
	bM = Fn11669(m, f+ax, T, aw+ax, T)
	a = m.M
	if bM != 0 {
		bN = *(*int32)(unsafe.Add(a, _consts[70]))
		bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
		r = bO
		U = bN
		goto ax
	}
	s = 1
	goto h
ay:
	az = 16
	bQ = Fn11669(m, f+az, r, ay+az, r)
	a = m.M
	if bQ != 0 {
		bR = *(*int32)(unsafe.Add(a, _consts[70]))
		bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
		F = bS
		aA = bR
		goto az
	}
	s = 2
	goto h
aA:
	s = 0
	goto h
aB:
	aD = 0
	goto aC
aD:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aE&64 != 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bV - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto g
	}
	if aE&128 == 0 {
		goto aR
	}
	Fn27978(m, f)
	a = m.M
	goto g
al:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if b5&64 != 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto o
	}
	Fn9438(m, k)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
o:
	Fn9684(m, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn9662(m, d+24)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b9
	goto b
am:
	aK = 2048
	goto an
ao:
	aL = aJ
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 24
	n = V
	goto at
ar:
	W = aN
	goto as
au:
	aP = 6
	goto av
V:
	aQ = 16
	goto W
X:
	cy = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+2)))
	if cz == 1 {
		goto af
	}
	goto Y
Z:
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cB + 1
	goto aa
ab:
	x = i
	y = i
	z = v
	A = aS
	goto f
ac:
	x = i
	y = i
	z = w
	A = aS
	goto f
ad:
	x = i
	y = i
	z = w
	A = X
	goto f
ae:
	x = i
	y = i
	z = w
	A = X
	goto f
ag:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if cJ != 64 {
		goto t
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cK != 6 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	cN = *(*int32)(unsafe.Add(a, _consts[102]))
	aW = Fn9870(m, cL, cM, d+24, 0, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if cP == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn11795(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aW
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cT&64 != 0 {
		goto aS
	}
	aZ = 262
aT:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aZ
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if cU != 1 {
		goto b
	}
	cV = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(cV)
	goto b
aS:
	aZ = 6
	goto aT
}
func Fn10483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aX, aY, D, o, E, aZ, e, a0, F, a1, G, a2, H, a3, I int32
	var J, a4, K, l, a5, L, a6, a7, a8, N, p, a9, O, ba, bb, bc int32
	var P, q, bd, be, Q, R, bf, bg, S, r, T, bh, f, bi, U, bj int32
	var V, bk, W, bl, X, Y, bm, Z, bn, bo, bp, bq, z, br, aa, bs int32
	var bt, bu, s, ab, bv, g, bw, ac, bx, ad, by, ae, bz, af, ag, bA int32
	var ah, n, bB, ai, bC, bD, bE, aj, t, bF, ak, bG, bH, bI, al, bJ int32
	var c, am, bK, an, ao, bL, bM, bN, ap, bO, bP, bQ, bR, u, bS, bT int32
	var aq, ar, as, bU, bV, bW, A, at, bX, bY, bZ, b0, b1, h, b2, d int32
	var au, b3, av, aw, b4, b5, b6, ax, b7, b8, b9, ca, cb, cc, cd, ce int32
	var v, cf, cg, ay, az, ch, ci, aA, w, aB, cj, i, ck, aC, cl, aD int32
	var cm, aE, cn, aF, aG, co, aH, cp, cq, B, cr, aI, cs, ct, cu, x int32
	var aJ, cv, j, cw, aK, cx, aL, cy, aM, cz, aN, aO, cA, aP, cB, cC int32
	var aQ, aR, y, cD, aS, cE, cF, cG, cH, cI, cJ, cK, aT, k, aU, aV int32
	var cL, cM, cN, aW, cO, C int32
	var cP, cQ int64
	_, _, _, _, _, _ = bJ, bL, bP, b2, b4, b8
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b&136249344 == 0 {
		goto r
	}
	if b&196608 == 0 {
		goto s
	}
	if b&131072 == 0 {
		goto t
	}
	if b&65536 == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+60))
	if 0 < cJ {
		goto v
	}
	if b&1073741824 == 0 {
		goto b
	}
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aT == 0 {
		goto b
	}
	k = aT
x:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aU == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aV&1048576 == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cL != cH {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aU)+60))
	if 0 < cM {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aV | 1073741824
b:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[103])) = cO
	C = 1
m:
	return C
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[103])) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aY)+60))
	if D != 0 {
		goto z
	}
A:
	if b&2097152 != 0 {
		goto B
	}
	if b&4194304 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = N - 48
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	O = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O == 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N-44)))
	if bb&-1008 != 0 {
		goto c
	}
	Fn11207(m, p)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[104])) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	bd = *(*int32)(unsafe.Add(a, _consts[105]))
	if bd != 0 {
		goto D
	}
	return q + 28 | 1
z:
	o = l0 + 57
	E = D
E:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aZ == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(o-9)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	F = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F == 0 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 26 {
		goto G
	}
	I = e
	J = G
H:
	if J&-1008 != 0 {
		goto e
	}
	Fn11207(m, I)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	K = E - 1
	if K != 0 {
		o = o + 16
		E = K
		goto E
	}
	goto A
F:
	Fn11795(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto e
	}
a:
	return 0
G:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a2&2 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = a3
	goto H
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	L = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L == 0 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a7&-1008 != 0 {
		goto c
	}
	Fn11207(m, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto c
I:
	Fn11591(m, l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
C:
	Fn11591(m, p)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
D:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if be != 149 {
		goto J
	}
	R = q
K:
	return R | 1
J:
	*(*int32)(unsafe.Add(a, _consts[106])) = q
	Q = 25636712
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = Q
	goto K
s:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[103])) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bg)+60))
	if S != 0 {
		goto L
	}
M:
	if b&1048576 != 0 {
		goto N
	}
O:
	if b&134217728 != 0 {
		goto P
	}
Q:
	if b&524288 != 0 {
		goto R
	}
S:
	if b&2097152 != 0 {
		goto T
	}
	if b&4194304 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = aj - 48
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = bF - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak == 0 {
		goto U
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aj-44)))
	if bH&-1008 != 0 {
		goto d
	}
	Fn11207(m, t)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b&262144 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = l0
f:
	u = *(*int32)(unsafe.Add(a, uint32(al)))
	bS = *(*int32)(unsafe.Add(a, _consts[105]))
	if bS != 0 {
		goto W
	}
	return u + 28 | 1
L:
	r = l0 + 57
	T = S
X:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bh == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(r-9)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	U = bi - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U == 0 {
		goto Y
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V == 26 {
		goto Z
	}
	X = f
	Y = V
aa:
	if Y&-1008 != 0 {
		goto g
	}
	Fn11207(m, X)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
g:
	Z = T - 1
	if Z != 0 {
		r = r + 16
		T = Z
		goto X
	}
	goto M
Y:
	Fn11795(m, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto g
Z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bk&2 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = W
	Y = bl
	goto aa
N:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn10105(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto O
P:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn10114(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto Q
R:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(z)+60))
	aa = 4
	bs = *(*int32)(unsafe.Add(a, uint32(z)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = l0 + br<<(uint(aa)%32) + bs<<(uint(aa)%32) + 48
	ab = bt - bu
ab:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(s+9))))
	if bv == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = bw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac == 0 {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ad == 26 {
		goto ad
	}
	af = g
	ag = ad
ae:
	if ag&-1008 != 0 {
		goto h
	}
	Fn11207(m, af)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
h:
	ah = ab + 1
	if ah != 0 {
		s = s + 16
		ab = ah
		goto ab
	}
	goto S
ac:
	Fn11795(m, g)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto h
ad:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if by&2 == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ae
	ag = bz
	goto ae
T:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = bB - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai == 0 {
		goto af
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bD&-1008 != 0 {
		goto d
	}
	Fn11207(m, n)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto d
af:
	Fn11591(m, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto d
U:
	Fn11591(m, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto d
V:
	bJ = 25636336
	c = *(*int32)(unsafe.Add(a, _consts[107]))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[107])) = am
	cP = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, _consts[104])) = cP
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = bK - c
	if an == 16384 {
		goto ag
	}
	ap = *(*int32)(unsafe.Add(a, _consts[108]))
	if 31 < uint32(ap) {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, _consts[109]))
	if an != bO {
		goto n
	}
	bP = 25637460
	bQ = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, _consts[108])) = ap + 1
	*(*int32)(unsafe.Add(a, _consts[110])) = c
	goto f
ag:
	ao = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(ao) <= 31 {
		goto ah
	}
	Fn9438(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto f
ah:
	bL = 25637468
	bM = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM
	*(*int32)(unsafe.Add(a, _consts[111])) = ao + 1
	*(*int32)(unsafe.Add(a, _consts[112])) = c
	goto f
n:
	Fn9438(m, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto f
W:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if bT != 149 {
		goto ai
	}
	ar = u
aj:
	return ar | 1
ai:
	*(*int32)(unsafe.Add(a, _consts[106])) = u
	aq = 25636712
	*(*int32)(unsafe.Add(a, uint32(al))) = aq
	ar = aq
	goto aj
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(as)+60))
	if 0 < bU {
		goto ak
	}
	A = b
	at = as
al:
	Fn11617(m, at)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11612(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9483(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[103])) = h
	if A&262144 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = l0
i:
	if A&1073741824 == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+60))
	if 0 < cc {
		goto an
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ce | 1073741824
o:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	cf = *(*int32)(unsafe.Add(a, _consts[105]))
	if cf != 0 {
		goto ao
	}
	return v + 28 | 1
ak:
	Fn10052(m, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = b | 1073741824
	at = bW
	goto al
am:
	b2 = 25636336
	d = *(*int32)(unsafe.Add(a, _consts[107]))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[107])) = au
	cQ = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, _consts[104])) = cQ
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = b3 - d
	if av == 16384 {
		goto ap
	}
	ax = *(*int32)(unsafe.Add(a, _consts[108]))
	if 31 < uint32(ax) {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[109]))
	if av != b7 {
		goto p
	}
	b8 = 25637460
	b9 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b9
	*(*int32)(unsafe.Add(a, _consts[108])) = ax + 1
	*(*int32)(unsafe.Add(a, _consts[110])) = d
	goto i
ap:
	aw = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(aw) <= 31 {
		goto aq
	}
	Fn9438(m, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto i
aq:
	b4 = 25637468
	b5 = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	*(*int32)(unsafe.Add(a, _consts[111])) = aw + 1
	*(*int32)(unsafe.Add(a, _consts[112])) = d
	goto i
p:
	Fn9438(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto i
an:
	Fn10051(m, h)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto o
ao:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if cg != 149 {
		goto ar
	}
	az = v
as:
	return az | 1
ar:
	*(*int32)(unsafe.Add(a, _consts[106])) = v
	ay = 25636712
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = ay
	goto as
u:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[103])) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ci)+60))
	if aA != 0 {
		goto at
	}
au:
	if b&135790592 == 0 {
		goto q
	}
	if b&1048576 != 0 {
		goto av
	}
aw:
	if b&524288 != 0 {
		goto ax
	}
ay:
	if b&134217728 == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn10114(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
q:
	aQ = 1
	if b&4194304 == 0 {
		C = aQ
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = aR - 48
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	aS = cD - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS == 0 {
		goto az
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aR-44)))
	if cF&-1008 != 0 {
		C = aQ
		goto m
	}
	Fn11207(m, y)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	return 1
at:
	w = l0 + 57
	aB = aA
aA:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cj == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(w-9)))
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = ck - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC == 0 {
		goto aB
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aD == 26 {
		goto aC
	}
	aF = i
	aG = aD
aD:
	if aG&-1008 != 0 {
		goto j
	}
	Fn11207(m, aF)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
j:
	aH = aB - 1
	if aH != 0 {
		w = w + 16
		aB = aH
		goto aA
	}
	goto au
aB:
	Fn11795(m, i)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto j
aC:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if cm&2 == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = aE
	aG = cn
	goto aD
av:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn10105(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto aw
ax:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+60))
	aI = 4
	cs = *(*int32)(unsafe.Add(a, uint32(B)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(B)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = l0 + cr<<(uint(aI)%32) + cs<<(uint(aI)%32) + 48
	aJ = ct - cu
aE:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	if cv == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = cw - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK == 0 {
		goto aF
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aL == 26 {
		goto aG
	}
	aN = j
	aO = aL
aH:
	if aO&-1008 != 0 {
		goto k
	}
	Fn11207(m, aN)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
k:
	aP = aJ + 1
	if aP != 0 {
		x = x + 16
		aJ = aP
		goto aE
	}
	goto ay
aF:
	Fn11795(m, j)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto k
aG:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if cy&2 == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = aM
	aO = cz
	goto aH
az:
	Fn11591(m, y)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	return 1
v:
	Fn10052(m, l0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto w
l:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if aW != 0 {
		k = aW
		goto x
	}
	goto b
y:
	Fn10051(m, k)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, a5, q, V, a6, W, X, Y, h, a7, a8, r, a9, ba, Z, bb int32
	var aa, bc, bd, ab, F, be, ac, bf, bg, ad, G, bh, ae, af, bi, ag int32
	var bj, bk, ah, H, bl, ai, aj, bm, bn, ak, I, bo, al, am, bp, bq int32
	var an, J, br, ao, ap, bs, aq, bt, j, bu, bv, bw, b, bx, s, by int32
	var ar, bz, as, bA, bB, k, at, bC, i, bD, bE, bF, bG, bH, d, bI int32
	var t, bJ, au, av, bK, u, bL, aw, bM, bN, bO, bP, bQ, K, bR, bS int32
	var v, bT, bU, e, ax, ay, bV, bW, bX, bY, az, w, bZ, b0, aA, b1 int32
	var aB, b2, aC, L, b3, aD, b4, b5, x, b6, b7, aE, b8, aF, b9, ca int32
	var cb, cc, aG, N, cd, aH, ce, cf, aI, cg, aJ, ch, aK, l, ci, aL int32
	var O, cj, ck, P, cl, y, cm, cn, z, aM, co, cp, cq, aN, cr, Q int32
	var aO, cs, ct, aP, cu, A, aQ, R, cv, aR, cw, cx, f, aS, S, cy int32
	var aT, aU, aV, n, aW, cz, cA, aX, cB, aY, cC, aZ, cD, a0, cE, a1 int32
	var cF, a2, o, cG, a3, T, cH, cI, U, cJ, B, cK, cL, C, a4, D int32
	var cM, E, cN, c int32
	var g, cO, cP int64
	p = 0
	a5 = m.G0
	q = a5 - 16
	m.G0 = q
	if l3 == p {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ba == 4 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if co != 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if cp != 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cq != 8 {
		goto g
	}
	if l2 != 0 {
		Q = l2
		goto i
	}
	aN = Fn12782(m, l0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aN != 0 {
		Q = aN
		goto i
	}
	c = -1
b:
	m.G0 = q + 16
	return c
p:
	V = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 9081003
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	Y = -1
	h = 0
	a7 = Fn12213(m, h, h, h, h, h, 14, V, 3, h, X, W, h, a6-W, 9312576, q)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 <= a7 {
		c = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	r = 0
	Fn12202(m, r, r, r, 14, r)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		c = Y
		goto b
	}
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	E = 0
	Fn12202(m, E, E, E, 14, E)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	c = -1
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	D = 0
	Fn12202(m, D, D, D, 14, D)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	c = -1
	goto b
j:
	c = 0
	goto b
q:
	if l2 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if Z == l2 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb == 8 {
		goto h
	}
	aa = -1
	Fn12788(m, l0, Z, 0, l2, aa, aa)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
h:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch bd - 3 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	case 5:
		goto w
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+36)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aK < l {
		goto x
	}
	if l <= 0 {
		goto y
	}
	if 536870911 < uint32(l) {
		goto s
	}
	aL = 1
	O = int32(uint32(l+aL)>>(uint(aL)%32)) + l
z:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ck = *(*int32)(unsafe.Add(a, _consts[113]))
	P = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, cj, O<<2)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if P == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = cn
	aM = P
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(aM+z<<2))) = l3
	goto j
w:
	if l2 != 0 {
		j = l2
		goto k
	}
	aq = Fn12782(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aq != 0 {
		j = aq
		goto k
	}
	c = -1
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	an = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if an == 0 {
		goto C
	}
	ao = an
D:
	ap = -1
	Fn12788(m, l0, bq, 0, ao, ap, ap)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if ah == 0 {
		goto E
	}
	ai = ah
F:
	aj = -1
	Fn12788(m, l0, bk, 0, ai, aj, aj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
G:
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if ak == 0 {
		goto H
	}
	al = ak
I:
	am = -1
	Fn12788(m, l0, bn, 0, al, am, am)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if l2 == 0 {
		goto J
	}
	ag = -1
	Fn12788(m, l0, ab, 0, l2, ag, ag)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
J:
	F = Fn12782(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if F != 0 {
		goto K
	}
L:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad == 0 {
		goto M
	}
	ae = ad
N:
	af = -1
	Fn12788(m, l0, bg, 0, ae, af, af)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	ac = -1
	Fn12788(m, l0, ab, 0, F, ac, ac)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto L
M:
	G = Fn12782(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	ae = G
	goto N
E:
	H = Fn12782(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	ai = H
	goto F
H:
	I = Fn12782(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	al = I
	goto I
C:
	J = Fn12782(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	ao = J
	goto D
k:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bu != 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if bv != 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	b = m.T0[bw].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if b == 0 {
		goto O
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cP
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if ar <= 0 {
		e = b
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	as = m.T0[bz].(func(*base.Module, int32) int32)(m, ar<<2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	if as != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	v = 0
	Fn12202(m, v, v, v, 14, v)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
Q:
	Fn12792(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	e = 0
e:
	if e == 0 {
		goto R
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	ay = -1
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	bW = Fn12806(m, l0, bV, ax, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW < 0 {
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = Fn12807(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if w < 0 {
		c = ay
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aA = b0 + w<<3
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1 - aB
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = b2 - aB
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if aC == 0 {
		goto T
	}
	aD = aC
U:
	Fn12788(m, l0, az, 0, aD, w, -1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
V:
	Fn12788(m, l0, az, 0, j, -1, w)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aI = l3 + 36
W:
	cg = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = -1
	Fn12788(m, l0, cg, 0, j, aJ, aJ)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	goto c
l:
	x = Fn12807(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if x < 0 {
		goto Y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aE = b7 + x<<3
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b8 - aF
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = b9 - aF
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	Fn12788(m, l0, ca, 0, j, -1, x)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if aG == 0 {
		goto Z
	}
	aH = aG
aa:
	Fn12788(m, l0, cc, 0, aH, x, -1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cf != 0 {
		goto X
	}
	aI = l3 + 40
	goto W
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	s = 0
	Fn12202(m, s, s, s, 14, s)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	e = 0
	goto e
P:
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if bB <= 0 {
		e = b
		goto e
	}
	k = p
	at = p
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	i = *(*int32)(unsafe.Add(a, uint32(bC+k)))
	if i == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	d = m.T0[bH].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if d == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if au == 0 {
		goto n
	}
	av = Fn12622(m, au)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	if av != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	u = 0
	Fn12202(m, u, u, u, 14, u)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aw != 0 {
		goto ae
	}
af:
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[bO].(func(*base.Module, int32))(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bQ+k))) = 0
	goto Q
ag:
	e = b
	goto e
n:
	K = at + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bR+k))) = d
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if K < bS {
		k = k + 4
		at = K
		goto ac
	}
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	t = 0
	Fn12202(m, t, t, t, 14, t)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto m
ae:
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[bM].(func(*base.Module, int32))(m, aw)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto af
R:
	c = -1
	goto b
S:
	Fn12792(m, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	c = ay
	goto b
T:
	L = Fn12782(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if L == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L
	aD = L
	goto U
Y:
	c = -1
	goto b
Z:
	N = Fn12782(m, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if N == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N
	aH = N
	goto aa
x:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = aK
	aM = ci
	goto B
y:
	O = 4
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	y = 0
	Fn12202(m, y, y, y, 14, y)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = -1
	goto b
g:
	if l2 != 0 {
		A = l2
		goto o
	}
	aP = Fn12782(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aP != 0 {
		A = aP
		goto o
	}
	c = -1
	goto b
i:
	aO = -1
	Fn12788(m, l0, l1, 0, Q, aO, aO)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	Fn12792(m, l3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c = p
	goto b
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ&-2 == 4 {
		goto ah
	}
	f = A
	aS = aQ
ai:
	S = 1
	if aS != 8 {
		n = S
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cy != 0 {
		n = S
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aT <= 0 {
		n = S
		goto f
	}
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aU
	aV = 0
	if aT != aU {
		n = aV
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 3
	n = aV
f:
	aW = -1
	Fn12788(m, l0, l1, l3, f, aW, aW)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch cA - 3 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	case 5:
		goto am
	}
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if a2 < o {
		goto an
	}
	if o <= 0 {
		goto ao
	}
	if 536870911 < uint32(o) {
		goto r
	}
	a3 = 1
	T = int32(uint32(o+a3)>>(uint(a3)%32)) + o
ap:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cI = *(*int32)(unsafe.Add(a, _consts[113]))
	U = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, cH, T<<2)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if U == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = U
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = cL
	a4 = U
ar:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C + 1
	*(*int32)(unsafe.Add(a, uint32(a4+C<<2))) = l3
	goto j
ah:
	R = Fn12782(m, l0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if R == 0 {
		goto as
	}
	aR = -1
	Fn12788(m, l0, R, 0, A, aR, aR)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = R
	aS = cx
	goto ai
as:
	c = -1
	goto b
am:
	if n != 0 {
		goto d
	}
	a1 = -1
	Fn12788(m, l0, l1, 0, f, a1, a1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	a0 = -1
	Fn12788(m, l0, f, l3, f, a0, a0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	aY = -1
	Fn12788(m, l0, l1, 0, f, aY, aY)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aZ = -1
	Fn12788(m, l0, f, l3, f, aZ, aZ)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	aX = -1
	Fn12788(m, l0, l1, 0, f, aX, aX)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto d
an:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	C = a2
	a4 = cG
	goto ar
ao:
	T = 4
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	Fn12202(m, B, B, B, 14, B)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn13735(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, ba, e, bb, bc, bd, S, T, i, z, c, q, be, bf, bg, U int32
	var bh, bi, V, bj, r, bk, bl, bm, j, W, X, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, Y, Z, aa, ab, bx, by, ac, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, ad, ae, af, s, bI, bJ, ag, bK, bL, ah, ai int32
	var bM, aj, ak, al, bN, bO, A, B, bP, C, bQ, am, an, ao, bR, D int32
	var bS, bT, bU, t, bV, bW, bX, bY, ap, bZ, b0, b1, b2, aq, b3, b4 int32
	var ar, b5, as, b6, b7, b8, E, F, b9, G, at, ca, cb, cc, cd, f int32
	var k, ce, cf, l, au, av, aw, cg, ch, ci, ax, cj, ck, cl, cm, cn int32
	var ay, n, u, az, aA, co, aB, cp, aC, cq, cr, H, I, J, aD, cs int32
	var ct, aE, aF, cu, cv, cw, aG, aH, aI, aJ, cx, cy, cz, cA, g, h int32
	var cB, cC, cD, cE, aK, cF, cG, cH, cI, aL, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, aM, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aN, c0, aO, v int32
	var K, aP, aQ, c1, c2, c3, c4, L, o, w, aR, aS, c5, aT, c6, aU int32
	var c7, c8, N, O, P, aV, c9, da, aW, aX, aY, db, Q, aZ, a0, p int32
	var x, dc, dd, de, df, a1, a2, dg, dh, di, a3, dj, a4, dk, dl, dm int32
	var a5, dn, do, dp, dq, dr, a6, ds, dt, du, dv, d, y, a7, dw, dx int32
	var dy, a8, dz, b int32
	var a9 int64
	_, _, _, _, _ = cB, cH, cM, cR, cW
	R = 0
	ba = m.G0
	e = ba - 80
	m.G0 = e
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if bb != 0 {
		goto l
	}
	bc = Fn13733(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto l
	}
	b = -2
b:
	m.G0 = e + 80
	return b
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	T = S - base.B2i32(S != 0)
	i = R
	z = R
u:
	c = l0 + z
	q = c + 1020
	be = *(*int32)(unsafe.Add(a, uint32(l0)+2440))
	if be == 241 {
		goto v
	}
w:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	U = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	V = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 5, bg, U, base.B2i32(i == U), e+76)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if V <= 0 {
		b = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2440)) = 241
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	if r < 0 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	if r == 0 {
		goto m
	}
	if uint32(r) < 3 {
		goto m
	}
	if 4 < uint32(r) {
		goto y
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if W != 0 {
		goto z
	}
A:
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8979225, 602, 8552908)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn13731(m, l0, 50, 786691)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		b = -2
		goto b
	}
a:
	return 0
f:
	if t != 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+1024)))
	if bV != 20 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bW != 772 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+2496))
	if bX == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+1028)))
	if bY == 1 {
		goto B
	}
C:
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8979225, 698, 8552908)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 260)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b = -2
	goto b
D:
	t = i
	goto f
n:
	ad = c + 1028
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == 2 {
		goto E
	}
	s = ae
F:
	if s != 0 {
		goto G
	}
	ah = af
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+2440)) = 240
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2608)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = ai
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	aj = 2
	if ah == aj {
		goto I
	}
	ak = 5
J:
	al = bM + ak
	*(*int32)(unsafe.Add(a, uint32(c+1044))) = al
	*(*int32)(unsafe.Add(a, uint32(c+1040))) = al
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c+1032))) = bN
	if i == T {
		goto K
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+1024)))
	if bO != 23 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(A-770) < 2 {
		goto o
	}
	switch A - 65277 {
	case 0, 2:
		goto o
	case 1:
		t = i
		goto f
	default:
	}
	if A != 256 {
		goto d
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if B == 0 {
		goto d
	}
	if B == 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	C = bP
M:
	if C == 0 {
		goto N
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	am = bQ
O:
	if am&8388608 == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if an == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if uint32(ao) < 5 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	D = an + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bS != 23 {
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	if uint32(bT|bU<<8+5) <= uint32(ao) {
		i = i + 1
		z = z + 44
		goto u
	}
d:
	goto D
v:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	if 4 < uint32(bf) {
		goto n
	}
	goto w
x:
	Fn14959(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn14960(m, 8979225, 592, 8552908)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = -2
	goto b
y:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	Y = 8
	Z = bv | bw<<(uint(Y)%32)
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+1024))) = bs
	aa = c + 1028
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt | bu<<(uint(Y)%32)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if ab != 0 {
		goto P
	}
Q:
	ac = -2
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		b = ac
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if uint32(bD) <= uint32(bE-5) {
		goto n
	}
	Fn14959(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn14960(m, 8979225, 618, 8552908)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 198)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	b = ac
	goto b
z:
	X = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, X, X, 256, j, 5, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto A
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, Z, 256, j, 5, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto Q
E:
	s = ae - 3
	goto F
G:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	ag = m.T0[bJ].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, s, s, 1, 0, e+76)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if ag <= 0 {
		b = ag
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = bL
	goto H
I:
	ak = aj
	goto J
K:
	t = T
	goto f
L:
	C = 0
	goto M
N:
	am = 0
	goto O
e:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if F == E {
		f = E
		goto g
	}
	if F == 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = b9
S:
	if G == 0 {
		f = E
		goto g
	}
	at = Fn15111(m, G)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if uint32(at-1) < 64 {
		f = at
		goto g
	}
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8979225, 727, 8552908)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 524294)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	b = -2
	goto b
T:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if aq != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c+1024))) = 22
	ar = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+2468))
	as = b5 + ar
	*(*int32)(unsafe.Add(a, uint32(l0)+2468)) = as
	if 33 <= uint32(as) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2436)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2428)) = 0
	b = ar
	goto b
B:
	ap = *(*int32)(unsafe.Add(a, uint32(c+1040)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bZ == 1 {
		goto T
	}
	goto C
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, 772, 20, ap, 1, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto V
W:
	Fn14959(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn14960(m, 8979225, 711, 8552908)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 262)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b = -2
	goto b
g:
	k = i + 1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if ce == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if cf == 0 {
		goto p
	}
	l = l0 + 1040
	au = k
X:
	av = l - 12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(aw) < uint32(f) {
		goto Y
	}
	ax = aw - f
	*(*int32)(unsafe.Add(a, uint32(av))) = ax
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l-20, e, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto Z
	}
aa:
	Fn14959(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn14960(m, 8979225, 753, 8552908)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn13731(m, l0, 20, 281)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	b = -2
	goto b
R:
	G = 0
	goto S
h:
	cB = Fn14963(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aK = m.T0[cE].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l0+1020, k, 0, h, g)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if aK == 0 {
		goto ab
	}
	cW = Fn14966(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if cY == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if cZ != 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if aN == 0 {
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = c0
ad:
	if aO == 0 {
		goto i
	}
	v = l0 + 1028
	K = h
	aP = aK
	aQ = k
ae:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v-8, e, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	if c3 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto j
	}
	o = 0
	if g == o {
		goto af
	}
	if g != 1 {
		goto ag
	}
	P = o
	aV = o
ah:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+P))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(L+P))))
	aW = aV | (c9 ^ da)
ai:
	aX = aW
aj:
	if aX == 0 {
		aY = aP
		goto ak
	}
j:
	aY = 0
ak:
	db = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(db) <= uint32(g+17408) {
		goto al
	}
	Q = 0
am:
	aZ = aQ - 1
	if aZ != 0 {
		v = v + 44
		K = K + 8
		aP = Q
		aQ = aZ
		goto ae
	}
	if Q == 0 {
		goto an
	}
i:
	a0 = k
	p = l0 + 1036
ao:
	x = -2
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+28))
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, l0, p-16)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		d = x
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p-8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	if a2 == 16384 {
		goto q
	}
	if uint32(a1) <= uint32(a2) {
		goto q
	}
	Fn14959(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn14960(m, 8979225, 892, 8552908)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 146)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	d = x
c:
	if h == 0 {
		b = d
		goto b
	}
	y = h
	a7 = k
ap:
	dw = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dw != 0 {
		goto aq
	}
r:
	a8 = a7 - 1
	if a8 != 0 {
		y = y + 8
		a7 = a8
		goto ap
	}
	Fn15841(m, h, 8979225, 936)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	b = d
	goto b
p:
	if f == 0 {
		goto ar
	}
	aJ = Fn15744(m, k, 8, 8979225, 765)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aJ != 0 {
		g = f
		h = aJ
		goto h
	}
	Fn14959(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn14960(m, 8979225, 767, 8552908)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 524303)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	b = -2
	goto b
as:
	aH = 0
	g = aH
	h = aH
	goto h
Y:
	Fn14959(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn14960(m, 8979225, 745, 8552908)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn13731(m, l0, 50, 160)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	b = -2
	goto b
at:
	aG = au - 1
	if aG != 0 {
		l = l + 44
		au = aG
		goto X
	}
	goto as
Z:
	ay = ax + cj
	n = 0
	if f == n {
		goto au
	}
	if f != 1 {
		goto av
	}
	J = n
	aD = n
aw:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e+J))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ay+J))))
	aE = aD | (cs ^ ct)
ax:
	aF = aE
ay:
	if aF == 0 {
		goto at
	}
	goto aa
au:
	aF = 0
	goto ay
av:
	u = n
	az = n
az:
	aA = e + u
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = ay + u
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aC))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aC))))
	H = az | (co ^ cp) | (cq ^ cr)
	I = u + 2
	if f&-2 != I {
		u = I
		az = H
		goto az
	}
	if f&1 == 0 {
		aE = H
		goto ax
	}
	J = I
	aD = H
	goto aw
ar:
	aI = 0
	g = aI
	h = aI
	goto h
an:
	a6 = -2
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if ds != -1 {
		d = a6
		goto c
	}
	Fn14959(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn14960(m, 8979225, 868, 8552908)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn13731(m, l0, 20, 281)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	d = a6
	goto c
s:
	d = 1
	goto c
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if cG != -1 {
		goto aA
	}
	if t != 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+2664))
	if aL == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	cK = m.T0[aL].(func(*base.Module, int32) int32)(m, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto k
	}
	cM = Fn14964(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	cP = Fn13736(m, l0, cO, 104)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto aB
	}
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2452)) = a9
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2436)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0)+2428)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = aM
	goto s
aA:
	cH = Fn14966(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	d = -2
	goto c
k:
	cR = Fn14966(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn14960(m, 8979225, 820, 8552908)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn13731(m, l0, 20, 281)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	d = -2
	goto c
aB:
	d = -2
	goto c
ac:
	aO = 0
	goto ad
af:
	aX = 0
	goto aj
ag:
	w = o
	aR = o
aC:
	aS = e + w
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = L + w
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aU))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aT+aU))))
	N = aR | (c5 ^ c6) | (c7 ^ c8)
	O = w + 2
	if g&-2 != O {
		w = O
		aR = N
		goto aC
	}
	if g&1 == 0 {
		aW = N
		goto ai
	}
	P = O
	aV = N
	goto ah
al:
	Q = aY
	goto am
aD:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dn != 1 {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
	if do != 23 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	dq = Fn13736(m, l0, dp, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		d = x
		goto c
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+2432)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2428)) = k
	goto s
q:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a1 == a3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2468)) = 0
aF:
	a5 = a0 - 1
	if a5 != 0 {
		a0 = a5
		p = p + 44
		goto ao
	}
	goto aD
aE:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+2468))
	a4 = dj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2468)) = a4
	if uint32(a4) < 33 {
		goto aF
	}
	Fn14959(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn14960(m, 8979225, 909, 8552908)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 298)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	d = x
	goto c
aq:
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn15841(m, dx, 8979225, 934)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn14935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aa, aT, b, n, aU, aV, aW, ab, aX, s, ac, aY, ad, aZ, y, t int32
	var ae, a0, af, a1, a2, a3, a4, a5, F, a6, a7, ag, a8, c, a9, ba int32
	var bb, G, bc, bd, be, bf, bg, bh, bi, ah, bj, bk, bl, bm, ai, bn int32
	var H, f, bo, bp, aj, bq, u, br, bs, bt, I, bu, ak, bv, bw, bx int32
	var j, al, by, J, K, bz, bA, g, z, bB, v, bC, bD, bE, L, am int32
	var bF, N, bG, bH, bI, bJ, bK, bL, bM, k, l, O, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, an, bW, bX, ao, bY, bZ, ap, P, aq, b0, A int32
	var B, w, Q, C, b1, b2, b3, o, b4, ar, b5, R, as, b6, b7, at int32
	var D, au, av, S, h, b8, aw, b9, ax, ca, ay, cb, az, cc, cd, ce int32
	var cf, aA, cg, ch, ci, cj, ck, cl, aB, cm, cn, T, co, x, cp, aC int32
	var cq, cr, aD, aE, i, d, cs, ct, cu, U, cv, cw, cx, cy, cz, cA int32
	var cB, aF, cC, cD, aG, aH, cE, cF, cG, aI, cH, cI, aJ, cJ, cK, cL int32
	var cM, aK, cN, cO, q, e, cP, cQ, cR, aL, cS, aM, aN, cT, aO, aP int32
	var cU, cV, cW, cX, cY, cZ, aQ, c0, c1, c2, c3, aR, c4, c5, V, W int32
	var c6, c7, aS, c8, X, c9, da, db, dc, dd, de, df, Y, dg, dh, Z int32
	var di, dj, r int32
	var p, dk, dl, dm, dn, E int64
	_ = ci
	aa = 0
	aT = m.G0
	b = aT - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	n = Fn15762(m, l5, 20)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if n == 0 {
		goto t
	}
	if l2 == 0 {
		goto u
	}
	s = b + 104
	ac = 0
	if l2 == ac {
		ad = ac
		goto v
	}
	aY = Fn27955(m, l2)
	a = m.M
	ad = aY
v:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(s))) = 8802118
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	dk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dl
	y = b + 52
w:
	if l6 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(a3 == 1) == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = Fn15738(m, a7, b+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ag == 0 {
		goto A
	}
	aD = ag
B:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if aE == 0 {
		goto C
	}
	i = aE
D:
	d = Fn14921(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if d == 0 {
		goto E
	}
	cw = Fn14898(m, d, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto F
	}
G:
	Fn14959(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn14960(m, 8972736, 602, 8624718)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aF = 0
	Fn14961(m, 60, 524348, aF, aF)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
d:
	Fn14922(m, d)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
C:
	Y = 0
i:
	r = Y
e:
	m.G0 = b + 144
	return r
a:
	return 0
t:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8972736, 849, 8405863)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 60, 524348, ab, ab)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	r = aa
	goto e
u:
	y = b + 32
	goto w
x:
	t = b + 104
	ae = 0
	if l6 == ae {
		af = ae
		goto H
	}
	a0 = Fn27955(m, l6)
	a = m.M
	af = a0
H:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(t))) = 8549431
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = a1
	dm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(y))) = dn
	goto y
z:
	Fn14959(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn14960(m, 8972736, 867, 8405863)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 60, 524303, F, F)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = F
	goto e
c:
	Fn14959(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn14960(m, 8972736, 912, 8405863)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 60, 524348, Z, Z)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn14922(m, c)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	r = Z
	goto e
A:
	c = Fn14921(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if c == 0 {
		goto I
	}
	bd = Fn14898(m, c, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bf = Fn14899(m, c, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto c
	}
	if c == 0 {
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bk != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	H = 1
j:
	if H == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	f = Fn15839(m, 28, 8972736, 470)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if f == 0 {
		goto L
	}
	if l6 != 0 {
		goto M
	}
N:
	u = Fn16444(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if u != 0 {
		goto O
	}
P:
	if u == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l5
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bv
	if l6 != 0 {
		goto R
	}
	j = ak
S:
	al = Fn16224(m, l5)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if al == 0 {
		goto T
	}
	J = *(*int32)(unsafe.Add(a, uint32(al)))
	if J == 0 {
		goto U
	}
	if j == 0 {
		goto V
	}
	K = Fn16257(m, j, J)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn16256(m, j)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	g = K
	z = K
g:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l3
	Fn15085(m, l5, 10, 9742, b+104, 9983, 9984, 9985)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	v = 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if bC != 0 {
		k = g
		l = v
		goto b
	}
	Fn14919(m, l5, 9743, b+104)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if bE != 0 {
		k = g
		l = v
		goto b
	}
	L = 0
	if c == L {
		N = L
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am == 0 {
		N = L
		goto l
	}
	bF = Fn16461(m, am)
	a = m.M
	N = bF
l:
	if N == 0 {
		goto W
	}
	bG = Fn14907(m, c, 9744)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		k = g
		l = v
		goto b
	}
	bI = Fn14908(m, c, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		k = g
		l = v
		goto b
	}
	bK = Fn14909(m, c, 9745)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		k = g
		l = v
		goto b
	}
	Fn16256(m, g)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
X:
	bU = Fn14904(m, c, l5, l6)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto c
	}
	if l6 != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	h = Fn15839(m, 24, 8972736, 917)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if h != 0 {
		goto aa
	}
	aC = c
ab:
	Fn14922(m, aC)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	r = 0
	goto e
I:
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8972736, 883, 8405863)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 60, 524348, G, G)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	r = G
	goto e
J:
	Fn14959(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn14960(m, 8986853, 171, 8654583)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 60, 786690, ah, ah)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	H = 0
	goto j
K:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8986853, 176, 8654583)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 60, 786689, ai, ai)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	H = 0
	goto j
L:
	Fn16256(m, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != 0 {
		goto ac
	}
ad:
	Fn16460(m, O, 9746)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn15841(m, bO, 8972736, 210)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn15841(m, bQ, 8972736, 211)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn15841(m, f, 8972736, 212)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn16256(m, k)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	goto X
k:
	k = 0
	l = 1
	goto b
M:
	aj = Fn15852(m, l6, 8972736, 473)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	if aj == 0 {
		goto k
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 9741
	goto P
Q:
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8972736, 479, 8405925)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 60, 524303, I, I)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	k = I
	l = 1
	goto b
R:
	bw = Fn16254(m, l5, l6, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	j = bw
	goto S
T:
	g = j
	z = j
	goto g
U:
	g = j
	z = j
	goto g
V:
	g = 0
	z = J
	goto g
W:
	k = g
	l = 0
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 9741
	goto ad
Y:
	an = 0
	if c == an {
		goto ae
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bZ == 0 {
		S = 1
		goto m
	}
	ap = 1
	P = 0
	if c == P {
		A = P
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq == 0 {
		A = P
		goto n
	}
	b0 = Fn16461(m, aq)
	a = m.M
	A = b0
n:
	if 0 < A {
		goto af
	}
	av = ap
ag:
	S = av
m:
	if S == 0 {
		goto c
	}
	goto Z
ae:
	Fn14959(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14960(m, 8982417, 644, 8530921)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 60, 786690, ao, ao)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	S = 0
	goto m
af:
	B = ap
	w = an
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = 0
	if Q == C {
		o = C
		goto h
	}
	if w < 0 {
		o = C
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b1 <= w {
		o = C
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+w<<2)))
	o = b3
h:
	if o == 0 {
		goto ai
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = b4
aj:
	if o == 0 {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = b5
al:
	if R == 0 {
		D = B
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if as == 0 {
		D = B
		goto o
	}
	b6 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, R, b+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto am
	}
	at = 0
an:
	D = at
o:
	au = w + 1
	if A != au {
		B = D
		w = au
		goto ah
	}
	av = D
	goto ag
ai:
	ar = 0
	goto aj
ak:
	R = 0
	goto al
am:
	at = B
	goto an
ao:
	Fn14933(m, h)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aD = aA
	goto B
aa:
	if l1 != 0 {
		goto ap
	}
aq:
	if l2 != 0 {
		goto ar
	}
as:
	if l3 != 0 {
		goto at
	}
au:
	if l6 != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l4
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce == 1 {
		goto ax
	}
	aB = 948
ay:
	Fn14959(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn14960(m, 8972736, aB, 8405863)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 60, 524303, T, T)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	x = T
f:
	Fn14933(m, h)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aC = x
	goto ab
ap:
	aw = Fn15852(m, l1, 8972736, 924)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw == 0 {
		x = c
		goto f
	}
	goto aq
ar:
	ax = Fn15852(m, l2, 8972736, 929)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ax
	if ax == 0 {
		x = c
		goto f
	}
	goto as
at:
	ay = Fn15852(m, l3, 8972736, 934)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ay
	if ay == 0 {
		x = c
		goto f
	}
	goto au
av:
	az = Fn15852(m, l6, 8972736, 939)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	if az == 0 {
		x = c
		goto f
	}
	goto aw
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = Fn15738(m, cf, b+8)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aA != 0 {
		goto ao
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = Fn15736(m, ch, h)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+56))
	if cl == 0 {
		i = c
		goto D
	}
	aB = 957
	goto ay
E:
	Fn14959(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn14960(m, 8972736, 596, 8624718)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 60, 524348, U, U)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Y = U
	goto i
az:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cD
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aG == 0 {
		goto p
	}
	aH = Fn16442(m, aG, 9747, 9724)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	if aH != 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn14960(m, 8972736, 613, 8624718)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aI = 0
	Fn14961(m, 60, 524348, aI, aI)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
F:
	cy = Fn14899(m, d, l2)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto az
	}
	goto G
p:
	if i == 0 {
		goto aA
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aJ = cI
aB:
	cJ = Fn14907(m, d, aJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto aC
	}
	if i == 0 {
		goto aD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	q = cO
aE:
	if q == 0 {
		goto q
	}
	e = Fn15839(m, 28, 8972736, 626)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if e == 0 {
		goto aF
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aM == 0 {
		goto r
	}
	aN = Fn15852(m, aM, 8972736, 632)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aN
	if aN != 0 {
		goto r
	}
	V = 634
	W = 524303
s:
	Fn14959(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn14960(m, 8972736, V, 8624718)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aS = 0
	Fn14961(m, 60, W, aS, aS)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto aG
	}
aH:
	Fn16460(m, X, 9746)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15841(m, da, 8972736, 210)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn15841(m, dc, 8972736, 211)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn15841(m, e, 8972736, 212)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto d
aA:
	aJ = 0
	goto aB
aC:
	Fn14959(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn14960(m, 8972736, 620, 8624718)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 60, 524348, aK, aK)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto d
q:
	if i == 0 {
		goto aI
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aQ = cZ
aJ:
	c0 = Fn14909(m, d, aQ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto aK
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c5
	Y = d
	goto i
aD:
	q = 0
	goto aE
aF:
	Fn14959(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn14960(m, 8972736, 628, 8624718)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 60, 524303, aL, aL)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto d
r:
	aO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aO == 0 {
		goto aL
	}
	aP = Fn16442(m, aO, 9748, 9746)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aP
	if aP == 0 {
		V = 645
		W = 524294
		goto s
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cW
	cX = Fn14908(m, d, e)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != 0 {
		goto q
	}
	V = 655
	W = 524348
	goto s
aI:
	aQ = 0
	goto aJ
aK:
	Fn14959(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn14960(m, 8972736, 663, 8624718)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aR = 0
	Fn14961(m, 60, 524348, aR, aR)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto d
aG:
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 9741
	goto aH
}
func Fn15361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, l, b, g, h, i, j, f, n int32
	var aY, aZ, e, o, c, a0, a1, p, d, a2, a3, q, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, r, bc, bd, s, t, u, v, k, w, be, bf, x int64
	var bg, bh, y, bi, bj, z, A, bk, bl, B, bm, bn, bo, bp, bq, br int64
	var C, bs, bt, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	aX = m.G0
	l = 192
	b = aX - l
	m.G0 = b
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e = 144115188075855870
	o = aY - aZ + e
	c = 72057594037927935
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	p = a0 - a1 + e
	d = 56
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o&c + int64(uint64(p)>>(uint(d)%64))
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	q = a2 - a3 + e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p&c + int64(uint64(q)>>(uint(d)%64))
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	r = ba - bb + e
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s = bc - bd + e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r&c + int64(uint64(s)>>(uint(d)%64))
	t = a9 - a8 + e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s&c + int64(uint64(t)>>(uint(d)%64))
	u = a7 - a6 + e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t&c + int64(uint64(u)>>(uint(d)%64))
	v = int64(uint64(o) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v + u&c
	k = 144115188075855868
	w = a5 - a4 + v + k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w&c + int64(uint64(r)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q&c + int64(uint64(w)>>(uint(d)%64))
	g = 128
	h = b + g
	i = -64
	j = b - i
	Fn15342(m, h, l1, j)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	x = be + bf
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	y = bg + bh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x&c + int64(uint64(y)>>(uint(d)%64))
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	z = bi + bj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y&c + int64(uint64(z)>>(uint(d)%64))
	A = int64(uint64(x) >> (uint(d) % 64))
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	B = A + (bk + bl)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z&c + int64(uint64(B)>>(uint(d)%64))
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)))
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	br = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	C = bq + br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	D = bs + bt
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C&c + int64(uint64(D)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B&c + int64(uint64(C)>>(uint(d)%64))
	E = bo + bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D&c + int64(uint64(E)>>(uint(d)%64))
	F = bm + bn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E&c + int64(uint64(F)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F&c + A
	f = l0 - i
	Fn15342(m, f, l1-i, j)
	a = m.M
	n = l0 + l
	Fn15342(m, l0, l1+g, n)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	I = G + H
	J = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	L = J + K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I&c + int64(uint64(L)>>(uint(d)%64))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	P = N + O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L&c + int64(uint64(P)>>(uint(d)%64))
	Q = int64(uint64(I) >> (uint(d) % 64))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	T = Q + (R + S)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P&c + int64(uint64(T)>>(uint(d)%64))
	U = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aa = Y + Z
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	ad = ab + ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa&c + int64(uint64(ad)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T&c + int64(uint64(aa)>>(uint(d)%64))
	ae = V + X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad&c + int64(uint64(ae)>>(uint(d)%64))
	af = U + W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae&c + int64(uint64(af)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = af&c + Q
	ag = G - H + e
	ah = J - K + e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag&c + int64(uint64(ah)>>(uint(d)%64))
	ai = N - O + e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah&c + int64(uint64(ai)>>(uint(d)%64))
	aj = Y - Z + e
	ak = ab - ac + e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj&c + int64(uint64(ak)>>(uint(d)%64))
	al = V - X + e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak&c + int64(uint64(al)>>(uint(d)%64))
	am = U - W + e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al&c + int64(uint64(am)>>(uint(d)%64))
	an = int64(uint64(ag) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an + am&c
	ao = R - S + an + k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai&c + int64(uint64(ao)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao&c + int64(uint64(aj)>>(uint(d)%64))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aD = aB - aC + e
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aG = aE - aF + e
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = aD&c + int64(uint64(aG)>>(uint(d)%64))
	aH = az - aA + e
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aH&c + int64(uint64(aD)>>(uint(d)%64))
	aI = av - aw + e
	aJ = ax - ay + e
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aI&c + int64(uint64(aJ)>>(uint(d)%64))
	aK = at - au + e
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aJ&c + int64(uint64(aK)>>(uint(d)%64))
	aL = ar - as + e
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aK&c + int64(uint64(aL)>>(uint(d)%64))
	aM = int64(uint64(aH) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aM + aL&c
	aN = ap - aq + aM + k
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aG&c + int64(uint64(aN)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aN&c + int64(uint64(aI)>>(uint(d)%64))
	aO = az + aA
	aP = aB + aC
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO&c + int64(uint64(aP)>>(uint(d)%64))
	aQ = aF + aE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP&c + int64(uint64(aQ)>>(uint(d)%64))
	aR = av + aw
	aS = ax + ay
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR&c + int64(uint64(aS)>>(uint(d)%64))
	aT = at + au
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS&c + int64(uint64(aT)>>(uint(d)%64))
	aU = ar + as
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT&c + int64(uint64(aU)>>(uint(d)%64))
	aV = int64(uint64(aO) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU&c + aV
	aW = ap + aq + aV
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ&c + int64(uint64(aW)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW&c + int64(uint64(aR)>>(uint(d)%64))
	Fn15342(m, l0+g, h, f)
	a = m.M
	Fn15342(m, l0, f, j)
	a = m.M
	Fn15342(m, f, h, b)
	a = m.M
	if l2 == 0 {
		Fn15342(m, n, b - -64, b)
		a = m.M
	} else {
	}
	m.G0 = b + 192
	return
}
func Fn15366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, l, b, g, h, i, j, f, n int32
	var aY, aZ, e, o, c, a0, a1, p, d, a2, a3, q, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, r, bc, bd, s, t, u, v, k, w, be, bf, x int64
	var bg, bh, y, bi, bj, z, A, bk, bl, B, bm, bn, bo, bp, bq, br int64
	var C, bs, bt, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	aX = m.G0
	l = 192
	b = aX - l
	m.G0 = b
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e = 144115188075855870
	o = aY - aZ + e
	c = 72057594037927935
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	p = a0 - a1 + e
	d = 56
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o&c + int64(uint64(p)>>(uint(d)%64))
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	q = a2 - a3 + e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p&c + int64(uint64(q)>>(uint(d)%64))
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	r = ba - bb + e
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s = bc - bd + e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r&c + int64(uint64(s)>>(uint(d)%64))
	t = a9 - a8 + e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s&c + int64(uint64(t)>>(uint(d)%64))
	u = a7 - a6 + e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t&c + int64(uint64(u)>>(uint(d)%64))
	v = int64(uint64(o) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v + u&c
	k = 144115188075855868
	w = a5 - a4 + v + k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w&c + int64(uint64(r)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q&c + int64(uint64(w)>>(uint(d)%64))
	g = 128
	h = b + g
	i = -64
	j = b - i
	Fn15342(m, h, l1-i, j)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	x = be + bf
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	y = bg + bh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x&c + int64(uint64(y)>>(uint(d)%64))
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	z = bi + bj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y&c + int64(uint64(z)>>(uint(d)%64))
	A = int64(uint64(x) >> (uint(d) % 64))
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	B = A + (bk + bl)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z&c + int64(uint64(B)>>(uint(d)%64))
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)))
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	br = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	C = bq + br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	D = bs + bt
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C&c + int64(uint64(D)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B&c + int64(uint64(C)>>(uint(d)%64))
	E = bo + bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D&c + int64(uint64(E)>>(uint(d)%64))
	F = bm + bn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E&c + int64(uint64(F)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F&c + A
	f = l0 - i
	Fn15342(m, f, l1, j)
	a = m.M
	n = l0 + l
	Fn15342(m, l0, l1+g, n)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	I = G + H
	J = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	L = J + K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I&c + int64(uint64(L)>>(uint(d)%64))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	P = N + O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L&c + int64(uint64(P)>>(uint(d)%64))
	Q = int64(uint64(I) >> (uint(d) % 64))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	T = Q + (R + S)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P&c + int64(uint64(T)>>(uint(d)%64))
	U = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aa = Y + Z
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	ad = ab + ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa&c + int64(uint64(ad)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T&c + int64(uint64(aa)>>(uint(d)%64))
	ae = V + X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad&c + int64(uint64(ae)>>(uint(d)%64))
	af = U + W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae&c + int64(uint64(af)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = af&c + Q
	ag = G - H + e
	ah = J - K + e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag&c + int64(uint64(ah)>>(uint(d)%64))
	ai = N - O + e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah&c + int64(uint64(ai)>>(uint(d)%64))
	aj = Y - Z + e
	ak = ab - ac + e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj&c + int64(uint64(ak)>>(uint(d)%64))
	al = V - X + e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak&c + int64(uint64(al)>>(uint(d)%64))
	am = U - W + e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al&c + int64(uint64(am)>>(uint(d)%64))
	an = int64(uint64(ag) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an + am&c
	ao = R - S + an + k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai&c + int64(uint64(ao)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao&c + int64(uint64(aj)>>(uint(d)%64))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	az = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	aD = aB + aC
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	aG = aE + aF
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = aD&c + int64(uint64(aG)>>(uint(d)%64))
	aH = aA + az
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = int64(uint64(aD)>>(uint(d)%64)) + aH&c
	aI = ax + ay
	aJ = av + aw
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aI&c + int64(uint64(aJ)>>(uint(d)%64))
	aK = at + au
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aJ&c + int64(uint64(aK)>>(uint(d)%64))
	aL = ar + as
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aK&c + int64(uint64(aL)>>(uint(d)%64))
	aM = int64(uint64(aH) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aM + aL&c
	aN = ap + aq + aM
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aG&c + int64(uint64(aN)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aN&c + int64(uint64(aI)>>(uint(d)%64))
	aO = az - aA + e
	aP = aC - aB + e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO&c + int64(uint64(aP)>>(uint(d)%64))
	aQ = aF - aE + e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP&c + int64(uint64(aQ)>>(uint(d)%64))
	aR = ax - ay + e
	aS = av - aw + e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR&c + int64(uint64(aS)>>(uint(d)%64))
	aT = at - au + e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS&c + int64(uint64(aT)>>(uint(d)%64))
	aU = ar - as + e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT&c + int64(uint64(aU)>>(uint(d)%64))
	aV = int64(uint64(aO) >> (uint(d) % 64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV + aU&c
	aW = ap - aq + aV + k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ&c + int64(uint64(aW)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW&c + int64(uint64(aR)>>(uint(d)%64))
	Fn15342(m, l0+g, h, f)
	a = m.M
	Fn15342(m, l0, f, j)
	a = m.M
	Fn15342(m, f, h, b)
	a = m.M
	if l2 == 0 {
		Fn15342(m, n, b - -64, b)
		a = m.M
	} else {
	}
	m.G0 = b + 192
	return
}
func Fn16535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, cd, i, k, b, ce, cf, aY, aZ, a0, n, a1, an, O, cg, ch int32
	var ci, P, a2, cj, ck, a3, ao, ap, a4, cl, a5, A, Q, cm, a6, o int32
	var R, cn, co, cp, B, S, T, cq, cr, cs, U, C, a7, D, V, ct int32
	var j, a8, a9, aq, t, ar, E, ba, as, bb, bc, W, X, bd, be, cu int32
	var bf, bg, at, bh, cv, bi, au, c, bj, bk, av, u, aw, F, bl, ax int32
	var bm, bn, Y, Z, bo, bp, cw, bq, br, ay, v, az, G, bs, aA, bt int32
	var bu, aa, ab, bv, bw, cx, bx, by, bz, H, bA, cy, bB, ac, cz, e int32
	var aB, cA, cB, cC, cD, cE, cF, aC, cG, cH, cI, cJ, cK, I, cL, cM int32
	var cN, J, cO, cP, cQ, aD, cR, cS, cT, cU, bC, bD, aE, aF, aG, cV int32
	var cW, cX, w, cY, cZ, p, c0, c1, aH, c2, ad, ae, bE, bF, c3, c4 int32
	var bG, bH, c5, c6, aI, c7, aJ, af, c8, c9, da, ag, d, db, dc, aK int32
	var dd, de, df, dg, dh, di, dj, q, dk, bI, dl, dm, dn, do, dp, bJ int32
	var dq, dr, ds, bK, dt, du, dv, bL, bM, dw, bN, dx, dy, dz, dA, aL int32
	var dB, bO, dC, dD, dE, dF, dG, dH, r, dI, h, bP, dJ, dK, bQ, dL int32
	var dM, dN, aM, dO, dP, aN, dQ, dR, dS, bR, dT, aO, dU, dV, dW, dX int32
	var bS, x, dY, dZ, d0, aP, d1, d2, aQ, d3, d4, d5, bT, d6, bU, d7 int32
	var d8, bV, aR, d9, ea, bW, eb, K, ec, ed, bX, aS, ee, bY, ef, eg int32
	var eh, ei, ej, g, ek, el, em, en, eo, l, ep, f, eq, aT, bZ, aU int32
	var b0, ah, er, es, et, b1, L, s, ai, aj, eu, aV, ev, b2, b3, b4 int32
	var b5, ew, ak, ex, b6, aW, b7, al, ey, ez, eA, b8, N, eB, eC, eD int32
	var eE, b9, eF, ca, aX, cb, eG, cc, eH, eI, y int32
	var am int64
	_ = dW
	z = 0
	cd = m.G0
	i = cd - 32
	m.G0 = i
	if l1 == z {
		goto w
	}
	k = l1
x:
	b = Fn14623(m, l0, l2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if b == 0 {
		y = z
		goto c
	}
	if b == 0 {
		goto y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = cf
z:
	if aY <= 0 {
		goto A
	}
	a0 = -1
	n = 0
	a1 = a0
	an = a0
B:
	O = 0
	if b == O {
		P = O
		goto e
	}
	if n < 0 {
		P = O
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	if cg <= n {
		P = O
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+n<<2)))
	P = ci
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cj = Fn27948(m, a2, 8605511)
	a = m.M
	if cj == 0 {
		goto C
	}
	ck = Fn27948(m, a2, 8605563)
	a = m.M
	if ck != 0 {
		goto D
	}
	a3 = n
E:
	ao = a1
	ap = a3
F:
	a4 = n + 1
	if b == 0 {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = cl
H:
	if a4 < a5 {
		n = a4
		a1 = ao
		an = ap
		goto B
	}
	A = ao
	Q = ap
I:
	if b == 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = cm
K:
	if 0 < a6 {
		goto L
	}
M:
	aX = 1
	if l3 == 0 {
		y = aX
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cb == 0 {
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = eG
O:
	if cc != 0 {
		y = aX
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn16448(m, eH)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	y = aX
c:
	m.G0 = i + 32
	return y
w:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25508832
	k = i
	goto x
a:
	return 0
y:
	aY = -1
	goto z
A:
	aZ = -1
	A = aZ
	Q = aZ
	goto I
C:
	ao = n
	ap = an
	goto F
D:
	a3 = an
	goto E
G:
	a5 = -1
	goto H
J:
	a6 = -1
	goto K
L:
	o = z
P:
	R = 0
	if b == R {
		B = R
		goto f
	}
	if o < 0 {
		B = R
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	if cn <= o {
		B = R
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co+o<<2)))
	B = cp
f:
	if base.B2i32(A < Q)&base.B2i32(0 <= A) == 0 {
		C = B
		goto r
	}
	if A != o {
		goto Q
	}
	S = Q
R:
	T = 0
	if b == T {
		U = T
		goto g
	}
	if S < 0 {
		U = T
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if cq <= S {
		U = T
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+S<<2)))
	U = cs
g:
	C = U
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ct = m.G0
	j = ct - 32
	m.G0 = j
	a8 = 9225805
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a9 == 0 {
		goto S
	}
	aq = V + 1
	t = a8
	ar = 8
	E = a9
T:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E != ba {
		W = t
		X = E
		goto h
	}
	if ba == 0 {
		W = t
		X = E
		goto h
	}
	if ar == 0 {
		W = t
		X = E
		goto h
	}
	as = 1
	bb = t + as
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bc != 0 {
		aq = aq + as
		t = bb
		ar = ar - as
		E = bc
		goto T
	}
	W = bb
	X = 0
h:
	bd = W
	be = X
U:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be-cu == 0 {
		goto V
	}
	au = 0
	c = V
W:
	bj = 9157961
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bk == 0 {
		goto X
	}
	av = c + 1
	u = bj
	aw = 3
	F = bk
Y:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if F != bl {
		Y = u
		Z = F
		goto i
	}
	if bl == 0 {
		Y = u
		Z = F
		goto i
	}
	if aw == 0 {
		Y = u
		Z = F
		goto i
	}
	ax = 1
	bm = u + ax
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bn != 0 {
		av = av + ax
		u = bm
		aw = aw - ax
		F = bn
		goto Y
	}
	Y = bm
	Z = 0
i:
	bo = Y
	bp = Z
Z:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if bp-cw != 0 {
		goto aa
	}
	bx = 4
	by = 1
ab:
	bz = bx + c - 1
ac:
	H = bz + 1
	bA = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if uint32(bA) <= 127 {
		goto ad
	}
	bB = 0
ae:
	if bB != 0 {
		bz = H
		goto ac
	}
	ac = 0
	cz = m.G0
	e = cz - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ac
	aB = Fn16071(m, D, ac)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if aB == 0 {
		goto af
	}
	switch by - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
ai:
	Fn14959(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn14960(m, 8983790, 270, 8671149)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	Fn14961(m, 34, 116, 8560257, e+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bC = 0
aj:
	bD = 0
	aE = bD
	aF = bC
	aG = bD
s:
	Fn14046(m, aB)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn14084(m, aE)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn15841(m, aF, 8983790, 289)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.G0 = e + 32
	l = aG
t:
	m.G0 = j + 32
	if l == 0 {
		y = z
		goto c
	}
	if l3 == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if ep != 2 {
		goto v
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l == 0 {
		goto ak
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = eq
al:
	bZ = 0
	aU = -1
	if f == bZ {
		L = aU
		goto j
	}
	b0 = Fn16461(m, f)
	a = m.M
	if b0 <= 0 {
		L = aU
		goto j
	}
	ah = bZ
am:
	er = Fn16462(m, f, ah)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = Fn16085(m, es, aT)
	a = m.M
	if et != 0 {
		goto an
	}
	L = ah
j:
	if L < 0 {
		goto v
	}
	s = L
ao:
	ai = 0
	if f == ai {
		ak = ai
		goto k
	}
	if s < 0 {
		ak = ai
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj <= s {
		ak = ai
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = eu + s<<2
	ev = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aj-1 != s {
		goto ap
	}
	b4 = aj
	b5 = s
aq:
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	ew = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.B2i32(ew != 0) | base.B2i32(b4 < 3)
	ak = ev
k:
	Fn16980(m, ak)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	b6 = 0
	aW = -1
	if f == b6 {
		N = aW
		goto l
	}
	b7 = Fn16461(m, f)
	a = m.M
	if b7 <= 0 {
		N = aW
		goto l
	}
	al = b6
ar:
	ey = Fn16462(m, f, al)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn16085(m, ez, aT)
	a = m.M
	if eA != 0 {
		goto as
	}
	N = al
l:
	if 0 <= N {
		s = N
		goto ao
	}
v:
	eB = Fn16884(m, l3, l, -1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB != 0 {
		goto u
	}
	Fn16980(m, l)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	y = z
	goto c
Q:
	if Q != o {
		C = B
		goto r
	}
	S = A
	goto R
S:
	bd = a8
	be = 0
	goto U
V:
	bf = V + 8
at:
	bg = 1
	at = bf + bg
	bh = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if uint32(bh) <= 127 {
		goto au
	}
	bi = 0
av:
	if bi != 0 {
		bf = at
		goto at
	}
	au = bg
	c = at
	goto W
au:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[114]))))
	bi = base.B2i32(8&cv != 0)
	goto av
aw:
	w = Fn16072(m, D)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = m.G0
	p = cZ - 32
	m.G0 = p
	if w == 0 {
		goto ax
	}
	ad = m.G0
	ae = ad + -64
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ad + -56
	bE = 0
	if w < bE {
		d = bE
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = w
	bF = Fn16079(m, ad+-60, 23558016, 73, 4, 10588)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if bF != 0 {
		goto ay
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[115]))
	if bH == bG {
		d = bG
		goto m
	}
	Fn16464(m, bH)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[115]))
	aI = Fn16455(m, c6, ad+-56)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[115]))
	af = 0
	if aJ == af {
		ag = af
		goto n
	}
	if aI < 0 {
		ag = af
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if c8 <= aI {
		ag = af
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9+aI<<2)))
	ag = da
n:
	d = ag
m:
	m.G0 = ae - -64
	if d == 0 {
		goto az
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if de != 0 {
		goto aA
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bL != 0 {
		goto aB
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bN != 0 {
		goto aC
	}
	Fn14959(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn14960(m, 8983790, 137, 8768945)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = Fn16069(m, w)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	Fn14961(m, 34, 103, 8560351, p)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = p + 32
	if g != 0 {
		l = g
		goto t
	}
	Fn14959(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if a7 != 0 {
		goto aD
	}
	Fn14960(m, 8983790, 52, 8459074)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	Fn14961(m, 34, 128, 8560212, j)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
aE:
	l = 0
	goto t
X:
	bo = bj
	bp = 0
	goto Z
aa:
	bq = 9158140
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if br == 0 {
		goto aF
	}
	ay = c + 1
	v = bq
	az = 4
	G = br
aG:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if G != bs {
		aa = v
		ab = G
		goto o
	}
	if bs == 0 {
		aa = v
		ab = G
		goto o
	}
	if az == 0 {
		aa = v
		ab = G
		goto o
	}
	aA = 1
	bt = v + aA
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bu != 0 {
		ay = ay + aA
		v = bt
		az = az - aA
		G = bu
		goto aG
	}
	aa = bt
	ab = 0
o:
	bv = aa
	bw = ab
aH:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if bw-cx != 0 {
		goto aw
	}
	bx = 5
	by = 2
	goto ab
aF:
	bv = bq
	bw = 0
	goto aH
ad:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[114]))))
	bB = base.B2i32(8&cy != 0)
	goto ae
af:
	Fn14959(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn14960(m, 8983790, 259, 8671149)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	Fn14961(m, 34, 115, 8560351, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bC = ac
	goto aj
aI:
	J = Fn14086(m, 4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if J == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	cS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(J))) = cS
	cT = Fn16885(m, aB, au, J)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aE = J
	aF = 0
	aG = cT
	goto s
p:
	if I != 0 {
		goto aI
	}
	goto ai
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	aC = Fn14632(m, H, k)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if aC == 0 {
		I = ac
		goto p
	}
	cH = Fn14155(m, aC, e+28)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cH
	Fn14156(m, aC)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	I = cK
	goto p
ag:
	cE = Fn15861(m, H, e+24)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	I = cE
	goto p
aJ:
	Fn14959(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn14960(m, 8983790, 276, 8671149)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aD = 0
	Fn14961(m, 34, 524301, aD, aD)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aE = aD
	aF = I
	aG = 0
	goto s
ax:
	Fn14959(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn14960(m, 8983790, 101, 8768945)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 34, 130, aH, aH)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	g = aH
	goto b
ay:
	c4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	d = c4
	goto m
az:
	Fn14959(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn14960(m, 8983790, 105, 8768945)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 34, 129, aK, aK)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	g = aK
	goto b
q:
	dI = m.G0
	h = dI - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bP != 0 {
		goto aK
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if aN <= 0 {
		goto aL
	}
	aO = Fn15838(m, aN, 8983790, 174)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	if aO == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
	dV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dW = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, r, h+8)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bS = aN
aN:
	x = Fn14086(m, 4)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if x == 0 {
		goto aO
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(x))) = bS
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	aQ = Fn16067(m, w)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if aQ == 0 {
		goto aP
	}
	bU = Fn16885(m, aQ, au, x)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if bU != 0 {
		goto aQ
	}
	Fn14046(m, aQ)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bV = 0
aR:
	aR = bV
aS:
	if aR != 0 {
		bX = x
		aS = aR
		goto aT
	}
	Fn14959(m)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn14960(m, 8983790, 189, 8949131)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bW = 0
	Fn14961(m, 34, 524322, bW, bW)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	K = x
d:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn15841(m, ec, 8983790, 197)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bX = K
	aS = 0
aT:
	Fn14084(m, bX)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.G0 = h + 16
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY != 0 {
		goto aU
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.T0[ei].(func(*base.Module, int32))(m, r)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	g = aS
	goto b
aA:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if df == 64 {
		goto aV
	}
	di = Fn16796(m, c)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	q = di
aW:
	if q != 0 {
		goto aX
	}
aY:
	Fn14959(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn14960(m, 8983790, 115, 8768945)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = Fn16069(m, w)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c
	Fn14961(m, 34, 105, 8560084, p+16)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bJ = 0
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dq == 64 {
		g = bJ
		goto b
	}
	Fn16460(m, q, 9587)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	g = bJ
	goto b
aZ:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bK = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, d, k, q)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if du != 64 {
		goto a0
	}
a1:
	if bK != 0 {
		r = bK
		goto q
	}
	g = 0
	goto b
aV:
	dg = Fn14623(m, l0, c+1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	q = dg
	goto aW
aX:
	if q == 0 {
		goto a2
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = dk
a3:
	if 0 < bI {
		goto aZ
	}
	goto aY
a2:
	bI = -1
	goto a3
a0:
	Fn16460(m, q, 9587)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto a1
aB:
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, d, k, c)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bM != 0 {
		r = bM
		goto q
	}
	g = 0
	goto b
aC:
	dx = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if dx != 0 {
		goto a4
	}
a5:
	Fn14959(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn14960(m, 8983790, 131, 8768945)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 34, 136, aL, aL)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	g = aL
	goto b
a6:
	bO = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, d, k, c)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if bO != 0 {
		r = bO
		goto q
	}
	g = 0
	goto b
a4:
	dy = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dy != 0 {
		goto a6
	}
	goto a5
aK:
	dJ = m.T0[bP].(func(*base.Module) int32)(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bQ = Fn14121(m, r, h+12, dJ)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if 0 <= bQ {
		bS = bQ
		goto aN
	}
	Fn14959(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn14960(m, 8983790, 163, 8949131)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aM = 0
	Fn14961(m, 34, 524301, aM, aM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	K = aM
	goto d
aL:
	Fn14959(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn14960(m, 8983790, 171, 8949131)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bR = 0
	Fn14961(m, 34, 524301, bR, bR)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	K = 0
	goto d
aM:
	K = 0
	goto d
aO:
	Fn14959(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn14960(m, 8983790, 180, 8949131)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aP = 0
	Fn14961(m, 34, 524301, aP, aP)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	K = aP
	goto d
aP:
	Fn14959(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn14960(m, 8988315, 201, 9120622)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bT = 0
	Fn14961(m, 11, 109, bT, bT)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aR = 0
	goto aS
aQ:
	bV = bU
	goto aR
aU:
	ef = m.T0[bY].(func(*base.Module) int32)(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn14126(m, r, ef)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	g = aS
	goto b
aD:
	Fn14960(m, 8983790, 48, 8459074)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a7
	Fn14961(m, 34, 128, 8560200, j+16)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aE
u:
	Fn16980(m, l)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	b9 = o + 1
	if b == 0 {
		goto a7
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = eF
a8:
	if b9 < ca {
		o = b9
		goto P
	}
	goto M
ak:
	aT = 0
	goto al
an:
	b1 = ah + 1
	if b1 < b0 {
		ah = b1
		goto am
	}
	L = aU
	goto j
ap:
	b2 = (aj + (s ^ -1)) << 2
	if b2 != 0 {
		goto a9
	}
ba:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	b4 = b3
	b5 = b3 - 1
	goto aq
a9:
	base.MemoryCopy(m, aV, aV+4, b2)
	goto ba
as:
	b8 = al + 1
	if b8 < b7 {
		al = b8
		goto ar
	}
	N = aW
	goto l
a7:
	ca = -1
	goto a8
N:
	cc = -1
	goto O
}
func Fn17684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var c, ej, b, ek, el, p, em, en, eo, bJ, ep, eq, bK, bL, T, i int32
	var er, es, et, bM, eu, ev, q, d, bN, bO, B, am, U, r, ew, h int32
	var ex, C, V, bP, an, ao, bQ, bR, l, bS, ey, e, ez, D, eA, bT int32
	var eB, bU, bV, bW, ap, eC, eD, eE, bX, eF, eG, aq, s, bY, E, W int32
	var ar, bZ, b0, j, as, at, n, au, av, b1, b2, aw, ax, b3, ay, b4 int32
	var az, b5, aA, eH, b6, b7, eI, g, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var t, aB, F, G, b8, b9, X, aC, aD, H, ca, cb, cc, aE, aF, cd int32
	var u, aG, aH, ce, cf, aI, cg, aJ, ch, aK, ci, aL, cj, ck, cl, cm int32
	var cn, co, eR, cp, aM, aN, Y, Z, cq, aa, eS, ab, eT, eU, eV, cr int32
	var cs, ct, aO, aP, cu, eW, v, aQ, I, J, cv, cw, ac, aR, aS, K int32
	var cx, cy, cz, aT, aU, cA, w, aV, aW, cB, cC, aX, cD, aY, cE, aZ int32
	var cF, a0, cG, cH, cI, cJ, cK, a1, cL, eX, cM, ad, cN, a2, cO, cP int32
	var a3, cQ, cR, cS, cT, cU, eY, cV, cW, a4, L, a5, ae, cX, a6, cY int32
	var cZ, af, a7, c0, a8, c1, c2, c3, c4, a9, eZ, e0, x, ba, N, O int32
	var c5, c6, ag, bb, bc, P, c7, c8, c9, bd, be, da, y, bf, bg, db int32
	var dc, bh, dd, bi, de, bj, df, bk, dg, dh, di, dj, dk, e1, dl, e2 int32
	var dm, e3, bl, bm, dn, ah, do, e4, e5, bn, dp, dq, bo, dr, ds, dt int32
	var du, dv, dw, bp, e6, dx, e7, z, bq, A, br, dy, bs, bt, e8, Q int32
	var dz, dA, dB, dC, bu, bv, dD, ai, dE, bw, dF, bx, dG, by, dH, dI int32
	var dJ, bz, bA, dK, bB, dL, dM, bC, dN, dO, dP, dQ, dR, dS, aj, e9 int32
	var fa, ak, dT, fb, dU, dV, dW, dX, k, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, bD, d6, d7, fc, fd, o, fe, ff, fg, fh, fi, fj, fk, d8, fl int32
	var fm, fn, fo, fp, fq, fr, bE, bF, bG, d9, ea, eb, bH, ec, bI, f int32
	var fs, ft, R, S, fu, fv, al int32
	var fw, fx, ed, fy, fz, ee, fA, fB, ef, fC, fD, eg, eh, ei int64
	c = 0
	ej = m.G0
	b = ej - 240
	m.G0 = b
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if ek == c {
		al = c
		goto e
	}
	if l1 == 0 {
		goto k
	}
	bK = l2
	bL = l3
	T = c
l:
	if bL == 64 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn14960(m, 8979595, 349, 8716223)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bM = 0
	Fn14961(m, 57, 142, bM, bM)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	R = c
	S = T
d:
	Fn15016(m, S)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	Fn15844(m, b, 64)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	al = R
e:
	m.G0 = b + 240
	return al
k:
	if l0 == 0 {
		al = c
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn17681(m, el, l0+48, l6, 0, l4, l5)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if p == 0 {
		al = c
		goto e
	}
	en = Fn15023(m, p, l2, l3)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		R = c
		S = p
		goto d
	}
	bJ = 64
	ep = Fn15028(m, p, b, bJ)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		R = c
		S = p
		goto d
	}
	bK = b
	bL = bJ
	T = p
	goto l
a:
	return 0
o:
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+28))
	d = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bN = q * d
	bO = q + d
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if B == 95232 {
		goto p
	}
	am = 128
q:
	U = am * d
	r = Fn15838(m, (q+d<<1+bN+bO)<<10+U+1024, 8979595, 356)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if r == 0 {
		R = c
		S = T
		goto d
	}
	h = Fn15015(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if h == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	C = ev >> 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	V = r + U
	bP = V + 1024
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bP
	an = 10
	ao = bP + bN<<(uint(an)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ao
	bQ = d << (uint(an) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ao + bQ
	bR = ao + bO<<(uint(an)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b - -64
	l = b + 196
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = m.G0
	e = ey - 16
	m.G0 = e
	if l8 < 0 {
		g = c
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l7
	D = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(l8) < uint32(D) {
		g = c
		goto c
	}
	if D != 0 {
		goto r
	}
s:
	bT = l8 - D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l7 + D
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eB != 0 {
		goto t
	}
	aq = bT
u:
	s = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	if uint32(aq) < uint32(s) {
		g = c
		goto c
	}
	bY = aq - s
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(bY) < uint32(E) {
		g = c
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bY - E
	bZ = s + ar
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bZ + E
	if W == 0 {
		goto f
	}
	b0 = E << 10
	if b0 == 0 {
		goto f
	}
	base.MemoryFill(m, W, int32(0), b0)
f:
	j = 0
	as = W
	at = bZ
v:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if uint32(n) < uint32(j) {
		goto w
	}
	if uint32(s) < uint32(n) {
		goto x
	}
	if uint32(j) < uint32(n) {
		goto y
	}
	ay = j
z:
	b4 = as + 1024
	if uint32(b4) < uint32(W+E<<10) {
		j = ay
		as = b4
		at = at + 1
		goto v
	}
	if uint32(s) <= uint32(ay) {
		goto g
	}
	if uint32(n) < uint32(j) {
		goto A
	}
	az = n
B:
	b5 = s - az
	aA = ar + az
C:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if eH == 0 {
		goto D
	}
	g = 0
c:
	m.G0 = e + 16
	if g == 0 {
		f = c
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = Fn17663(m, h, eJ, l0+16, b+228)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		f = c
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eO = Fn17667(m, V, b - -64, C, h, eM, eN)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO == 0 {
		f = c
		goto b
	}
	eQ = m.G0
	t = eQ - 16
	aB = 256
	F = 1
E:
	G = int32(uint32(aB) >> 1)
	if 0 < F {
		goto F
	}
G:
	cm = F << 1
	if cm < 256 {
		aB = G
		F = cm
		goto E
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if cn != 0 {
		goto H
	}
I:
	aO = bQ + bR
	if d != 0 {
		goto J
	}
K:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cT == 0 {
		goto L
	}
	cU = 0
	eY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cV = cU
	cW = cU
	a4 = eY
M:
	L = cV
	a5 = 0
N:
	ae = *(*int32)(unsafe.Add(a, uint32(a5+a4)))
	cX = 31
	a6 = (4190208 - ae | ae) >> (uint(cX) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	cY = -1
	cZ = a6 ^ cY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cZ
	af = ae&cZ | a6&(8380417-ae)
	a7 = (L - af ^ af | (L ^ af) ^ L) >> (uint(cX) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	c0 = a7 ^ cY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	a8 = c0&L | a7&af
	c1 = a5 + 4
	if c1 != 1024 {
		L = a8
		a5 = c1
		goto N
	}
	c2 = cW + 1
	if c2 != cT {
		cV = a8
		cW = c2
		a4 = a4 + 1024
		goto M
	}
	c3 = 0
	c4 = c3
	a9 = c3
O:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	e0 = m.G0
	x = e0 - 16
	ba = 256
	N = 1
P:
	O = int32(uint32(ba) >> 1)
	if 0 < N {
		goto Q
	}
R:
	dj = N << 1
	if dj < 256 {
		ba = O
		N = dj
		goto P
	}
	dk = c4 + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if uint32(dk) < uint32(e1) {
		c4 = dk
		a9 = a9 + 1024
		goto O
	}
	dl = a8
S:
	Fn17671(m, b+228, b+196, b+220)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dm == 0 {
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bl = aO
	bm = e3
	dn = 0
T:
	ah = 0
U:
	do = ah + bm
	e4 = *(*int32)(unsafe.Add(a, uint32(do)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bl+ah)))
	bn = e4 - e5
	dp = bn + 8380417
	dq = -1
	bo = bn & (dp ^ dq) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	dr = bo ^ dq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dr
	*(*int32)(unsafe.Add(a, uint32(do))) = dr&bn | bo&dp
	ds = ah + 4
	if ds != 1024 {
		ah = ds
		goto U
	}
	dt = 1024
	du = dn + 1
	if du != dm {
		bl = bl + dt
		bm = bm + dt
		dn = du
		goto T
	}
	dv = 0
	dw = dv
	bp = dv
V:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dx = e6 + bp
	e7 = m.G0
	z = e7 - 16
	bq = 256
	A = 1
W:
	br = int32(uint32(bq) >> 1)
	if br != 0 {
		goto X
	}
	bz = A << 1
Y:
	if bz < 256 {
		bq = br
		A = bz
		goto W
	}
	bA = 0
Z:
	dK = dx + bA
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(dK))))
	bB = base.I32_wrap_i64(int64(uint64(ei*8395782&4294967294*8380417+ei*41978) >> 32))
	dL = bB - 8380417
	dM = -1
	bC = dL & (bB ^ dM) >> 31
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bC
	dN = bC ^ dM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL&dN | bB&bC
	dO = bA + 4
	if dO != 1024 {
		bA = dO
		goto Z
	}
	dP = dw + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(dP) < uint32(dQ) {
		dw = dP
		bp = bp + 1024
		goto V
	}
	if dQ == 0 {
		goto h
	}
	dR = 0
	dS = dR
	aj = dR
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ak = 0
ab:
	dT = fa + aj + ak
	fb = *(*int32)(unsafe.Add(a, uint32(e9+aj+ak)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = dU + 127
	dW = int32(uint32(dV) >> 7)
	if B == 261888 {
		goto ac
	}
	if uint32(dV) <= 8285311 {
		goto ad
	}
	dX = 0
ae:
	k = dX
af:
	if fb != 0 {
		goto ag
	}
	d5 = k
ah:
	bD = d5
i:
	*(*int32)(unsafe.Add(a, uint32(dT))) = bD
	d6 = ak + 4
	if d6 != 1024 {
		ak = d6
		goto ab
	}
	d7 = dS + 1
	fc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(d7) < uint32(fc) {
		dS = d7
		aj = aj + 1024
		goto aa
	}
h:
	Fn17660(m, b+220, B, r, U)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	o = 0
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ff = Fn15018(m, h, fe, o)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		f = o
		goto b
	}
	fh = Fn15023(m, h, bK, 64)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		f = o
		goto b
	}
	fj = Fn15023(m, h, r, U)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		f = o
		goto b
	}
	d8 = 0
	fl = Fn15023(m, h, d8, d8)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl == 0 {
		f = o
		goto b
	}
	fn = Fn15028(m, h, b+128, C)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn == 0 {
		f = o
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if uint32(fp-fq) <= uint32(dl) {
		f = o
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bE = 0
	if C == bE {
		bI = bE
		goto j
	}
	bF = b + 128
	bG = fr
	d9 = C
ai:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if ea == eb {
		goto aj
	}
	bI = ea - eb
j:
	f = base.B2i32(bI == 0)
b:
	Fn15841(m, r, 8979595, 410)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn15016(m, h)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	R = f
	S = T
	goto d
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if l8 == er {
		goto o
	}
	goto n
p:
	am = 192
	goto q
r:
	eA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	base.MemoryCopy(m, eA, l7, D)
	goto s
t:
	if ez == 524288 {
		goto ak
	}
	bU = 11374
al:
	bV = 0
	bW = bV
	ap = bV
am:
	eC = *(*int32)(unsafe.Add(a, uint32(l)))
	eD = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, eC+ap, e+4)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		goto an
	}
	g = c
	goto c
ak:
	bU = 11373
	goto al
ao:
	eG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = eG
	goto u
an:
	bX = bW + 1
	eF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(bX) < uint32(eF) {
		bW = bX
		ap = ap + 1024
		goto am
	}
	goto ao
w:
	g = 0
	goto c
x:
	g = 0
	goto c
y:
	au = j + ar
	av = -1
	b1 = n - j
ap:
	b2 = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if base.B2i32(aw <= av)&base.B2i32(b2 <= av) != 0 {
		g = b2
		goto c
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(as+aw<<2))) = ax
	b3 = b1 - ax
	if b3 != 0 {
		au = au + ax
		av = aw
		b1 = b3
		goto ap
	}
	ay = n
	goto z
g:
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = base.B2i32(eI == 0)
	goto c
A:
	az = j
	goto B
D:
	b6 = 1
	b7 = b5 - b6
	if b7 != 0 {
		b5 = b7
		aA = aA + b6
		goto C
	}
	goto g
F:
	b8 = 2
	b9 = 0
	X = b9
	aC = V
	aD = b9
aq:
	if G != 0 {
		goto ar
	}
as:
	cl = aD + 1
	if cl != F {
		X = X + aB&510
		aC = aC + G<<3
		aD = cl
		goto aq
	}
	goto G
ar:
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(F<<(uint(b8)%32)+23641312+aD<<2))))
	H = aC
	ca = X
at:
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	cc = H + G<<(uint(b8)%32)
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(cc))))
	ed = fx * fw
	aE = base.I32_wrap_i64(int64(uint64(ed*4236238847&4294967295*8380417+ed) >> 32))
	aF = 8380417
	cd = aE - aF
	u = -1
	aG = 31
	aH = cd & (aE ^ u) >> (uint(aG) % 32)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	ce = aH ^ u
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ce
	cf = cd&ce | aE&aH
	aI = cb + cf
	cg = aI - aF
	aJ = cg & (aI ^ u) >> (uint(aG) % 32)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aJ
	ch = aJ ^ u
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(H))) = ch&cg | aI&aJ
	aK = cb - cf
	ci = aK + aF
	aL = aK & (ci ^ u) >> (uint(aG) % 32)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aL
	cj = aL ^ u
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(cc))) = cj&aK | ci&aL
	ck = ca + 1
	if uint32(ck) < uint32(G+X) {
		H = H + 4
		ca = ck
		goto at
	}
	goto as
H:
	co = q << 10
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cp = 0
	aM = eR
	aN = r + (d*(am|co+2048) + co)
au:
	Y = 0
av:
	Z = Y + aN
	cq = 1024
	aa = Y + aM
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = 13
	*(*int32)(unsafe.Add(a, uint32(Z+cq))) = eS << (uint(ab) % 32)
	eT = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	*(*int32)(unsafe.Add(a, uint32(Z+1028))) = eT << (uint(ab) % 32)
	eU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	*(*int32)(unsafe.Add(a, uint32(Z+1032))) = eU << (uint(ab) % 32)
	eV = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(Z+1036))) = eV << (uint(ab) % 32)
	cr = Y + 16
	if cr != cq {
		Y = cr
		goto av
	}
	cs = 1024
	ct = cp + 1
	if ct != cn {
		cp = ct
		aM = aM + cs
		aN = aN + cs
		goto au
	}
	goto I
J:
	aP = aO
	cu = d
aw:
	eW = m.G0
	v = eW - 16
	aQ = 256
	I = 1
ax:
	J = int32(uint32(aQ) >> 1)
	if 0 < I {
		goto ay
	}
az:
	cJ = I << 1
	if cJ < 256 {
		aQ = J
		I = cJ
		goto ax
	}
	cK = cu - 1
	if cK != 0 {
		aP = aP + 1024
		cu = cK
		goto aw
	}
	a1 = aO
	cL = d
aA:
	eX = m.G0
	cM = eX - 16
	ad = 0
aB:
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(V+ad))))
	cN = a1 + ad
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(cN))))
	ef = fA * fB
	a2 = base.I32_wrap_i64(int64(uint64(ef*4236238847&4294967295*8380417+ef) >> 32))
	cO = a2 - 8380417
	cP = -1
	a3 = cO & (a2 ^ cP) >> 31
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = a3
	cQ = a3 ^ cP
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO&cQ | a2&a3
	cR = ad + 4
	if cR != 1024 {
		ad = cR
		goto aB
	}
	cS = cL - 1
	if cS != 0 {
		a1 = a1 + 1024
		cL = cS
		goto aA
	}
	goto K
ay:
	cv = 2
	cw = 0
	ac = cw
	aR = aP
	aS = cw
aC:
	if J != 0 {
		goto aD
	}
aE:
	cI = aS + 1
	if cI != I {
		ac = ac + aQ&510
		aR = aR + J<<3
		aS = cI
		goto aC
	}
	goto az
aD:
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(I<<(uint(cv)%32)+23641312+aS<<2))))
	K = aR
	cx = ac
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(K)))
	cz = K + J<<(uint(cv)%32)
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(cz))))
	ee = fz * fy
	aT = base.I32_wrap_i64(int64(uint64(ee*4236238847&4294967295*8380417+ee) >> 32))
	aU = 8380417
	cA = aT - aU
	w = -1
	aV = 31
	aW = cA & (aT ^ w) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aW
	cB = aW ^ w
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cB
	cC = cA&cB | aT&aW
	aX = cy + cC
	cD = aX - aU
	aY = cD & (aX ^ w) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aY
	cE = aY ^ w
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(K))) = cE&cD | aX&aY
	aZ = cy - cC
	cF = aZ + aU
	a0 = aZ & (cF ^ w) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a0
	cG = a0 ^ w
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(cz))) = cG&aZ | cF&a0
	cH = cx + 1
	if uint32(cH) < uint32(J+ac) {
		K = K + 4
		cx = cH
		goto aF
	}
	goto aE
L:
	dl = 0
	goto S
Q:
	c5 = 2
	c6 = 0
	ag = c6
	bb = eZ + a9
	bc = c6
aG:
	if O != 0 {
		goto aH
	}
aI:
	di = bc + 1
	if di != N {
		ag = ag + ba&510
		bb = bb + O<<3
		bc = di
		goto aG
	}
	goto R
aH:
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(N<<(uint(c5)%32)+23641312+bc<<2))))
	P = bb
	c7 = ag
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = P + O<<(uint(c5)%32)
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(c9))))
	eg = fD * fC
	bd = base.I32_wrap_i64(int64(uint64(eg*4236238847&4294967295*8380417+eg) >> 32))
	be = 8380417
	da = bd - be
	y = -1
	bf = 31
	bg = da & (bd ^ y) >> (uint(bf) % 32)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bg
	db = bg ^ y
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = db
	dc = da&db | bd&bg
	bh = c8 + dc
	dd = bh - be
	bi = dd & (bh ^ y) >> (uint(bf) % 32)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bi
	de = bi ^ y
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(P))) = de&dd | bh&bi
	bj = c8 - dc
	df = bj + be
	bk = bj & (df ^ y) >> (uint(bf) % 32)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bk
	dg = bk ^ y
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(c9))) = dg&bj | df&bk
	dh = c7 + 1
	if uint32(dh) < uint32(O+ag) {
		P = P + 4
		c7 = dh
		goto aJ
	}
	goto aI
X:
	dy = 2
	bs = 0
	bt = dx
aK:
	e8 = *(*int32)(unsafe.Add(a, uint32(bq&510<<(uint(dy)%32)+23641312+(bs^-1)<<2)))
	Q = bt
	dz = A
aL:
	dA = Q + A<<(uint(dy)%32)
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)))
	bu = dB + dC
	bv = 8380417
	dD = bu - bv
	ai = -1
	dE = 31
	bw = dD & (bu ^ ai) >> (uint(dE) % 32)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bw
	dF = bw ^ ai
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(Q))) = dF&dD | bu&bw
	eh = base.I64_extend_i32_u(dC-dB+bv) * base.I64_extend_i32_u(8380417-e8)
	bx = base.I32_wrap_i64(int64(uint64(eh*4236238847&4294967295*8380417+eh) >> 32))
	dG = bx - bv
	by = dG & (bx ^ ai) >> (uint(dE) % 32)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = by
	dH = by ^ ai
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(dA))) = dH&dG | bx&by
	dI = dz - 1
	if dI != 0 {
		Q = Q + 4
		dz = dI
		goto aL
	}
	dJ = bs + 1
	if dJ != br {
		bs = dJ
		bt = bt + A<<3
		goto aK
	}
	bz = A << 1
	goto Y
ac:
	k = int32(uint32(dW*1025+2097152)>>22) & 15
	goto af
ad:
	dX = int32(uint32(dW*11275+8388608) >> 24)
	goto ae
ag:
	dY = 1
	dZ = dU - k*B<<(uint(dY)%32)
	if 4190208 < dZ {
		goto aM
	}
	d0 = 0
aN:
	d1 = d0 + dZ
	if d1 <= 0 {
		goto aO
	}
	d2 = dY
aP:
	if B == 261888 {
		bD = (d2 + k) & 15
		goto i
	}
	if k != 43 {
		goto aQ
	}
	d3 = 0
aR:
	if 0 < d1 {
		bD = d3
		goto i
	}
	if k != 0 {
		goto aS
	}
	d4 = 43
aT:
	d5 = d4
	goto ah
aM:
	d0 = -8380417
	goto aN
aO:
	d2 = 15
	goto aP
aQ:
	d3 = k + 1
	goto aR
aS:
	d4 = k - 1
	goto aT
aj:
	bH = 1
	ec = d9 - bH
	if ec != 0 {
		bF = bF + bH
		bG = bG + bH
		d9 = ec
		goto ai
	}
	bI = bE
	goto j
}
func Fn19832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var I, b3, b4, b, ay, J, b5, d, l, r, K, b6, L, g, az, aA int32
	var N, aB, aC, aD, O, s, b7, aE, b8, aF, b9, P, aG, aH, aI, aJ int32
	var t, aK, aL, ca, cb, aM, aN, aO, Q, cc, cd, h, ce, aP, cf, aQ int32
	var aR, aS, aT, cg, aU, aV, aW, ch, aX, aY, aZ, ci, a0, a1, cj, a2 int32
	var a3, ck, a4, a5, cl, a6, a7, cm, cn, a8, f, R, n, a9, ba, bb int32
	var u, v, bc, co, w, cp, cq, bd, cr, cs, ct, be, cu, cv, cw, bf int32
	var cx, cy, cz, S, T, x, U, bg, cA, cB, cC, V, bh, cD, cE, bi int32
	var o, bj, bk, cF, bl, cG, cH, W, cI, cJ, cK, X, y, cL, cM, cN int32
	var bm, cO, Y, cP, c, i, j, Z, cQ, aa, k, bn, bo, ab, bp, bq int32
	var br, ac, z, cR, bs, cS, bt, cT, ad, bu, bv, bw, bx, A, by, bz int32
	var cU, cV, bA, bB, bC, ae, cW, cX, bD, B, bE, C, cY, cZ, c0, af int32
	var c1, ag, c2, ah, c3, ai, c4, aj, c5, ak, c6, al, c7, c8, am, bF int32
	var bG, an, ao, e, p, bH, bI, bJ, D, E, bK, c9, F, da, db, bL int32
	var dc, dd, de, bM, df, dg, dh, bN, di, dj, dk, ap, aq, G, ar, bO int32
	var dl, dm, dn, as, bP, do, dp, bQ, q, bR, bS, dq, bT, dr, ds, at int32
	var dt, du, dv, au, H, dw, dx, dy, bU, dz, av, aw, bV, bW, dA, bX int32
	var bY, ax, dB int32
	var dC, dD, bZ, dE, dF, dG, dH, dI, dJ, b0, b1, b2, dK, dL, dM, dN int64
	var dO, dP, dQ, dR int64
	I = 0
	b3 = m.G0
	m.G0 = b3 - 32
	b4 = m.G0
	if b4 < I {
		goto k
	}
	b = l0 + 56
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ay != 0 {
		goto l
	}
	cP = m.G0
	c = cP - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z&64 == 0 {
		goto m
	}
n:
	aa = Z & 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aa)
	k = aa ^ 15
	if aa == 0 {
		ae = I
		goto e
	}
	bn = 14
	bo = bn - k
	if uint32(bo) <= uint32(bn) {
		goto o
	}
	ab = 0
p:
	bp = ab + 1
	bq = 3
	br = bp & bq
	if uint32(bq) <= uint32(ab) {
		goto q
	}
	bw = I
	bx = k
r:
	A = bx + b
	by = bw
	bz = br
s:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cV)
	bA = 1
	bB = (by | cU) << 8
	bC = bz - bA
	if bC != 0 {
		A = A + bA
		by = bB
		bz = bC
		goto s
	}
	ae = bB
e:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(cX)
	if l3 != cW|ae {
		goto t
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	b0 = dJ + base.I64_extend_i32_u(int32(uint32(l3+15)>>3)|1)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	if 2305843009213693952 < uint64(b0) {
		goto u
	}
	if 16 <= uint32(l3) {
		goto v
	}
	ao = l2
	e = l3
	p = l1
w:
	if e == 0 {
		goto f
	}
	bH = e & 3
	bI = l0 + 72
	bJ = 0
	if 4 <= uint32(e) {
		goto x
	}
	aq = bJ
y:
	G = aq + b + 16
	ar = aq + p
	bO = bH
z:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	dn = dl ^ dm
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(dn)
	as = 1
	bP = bO - as
	if bP != 0 {
		G = G + as
		ar = ar + as
		bO = bP
		goto z
	}
A:
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, bI, bI, i)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, c, i)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bQ = 0
	if e != 1 {
		goto B
	}
	H = bQ
C:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(H+p))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(H+c))))
	dy = dw ^ dx
	*(*uint8)(unsafe.Add(a, uint32(H+ao))) = uint8(dy)
f:
	bU = 16 - k
	if bU != 0 {
		goto D
	}
E:
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, c, i)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	dO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dO ^ dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ ^ dR
	av = 0
g:
	m.G0 = c + 16
	aw = av
F:
	bV = 0
	bW = base.B2i32(aw == bV)
	if l4 == bV {
		ax = bW
		goto h
	}
	if aw != 0 {
		ax = bW
		goto h
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	bX = 2
	if int32(uint32(dA)>>(uint(bX)%32))&14+bX == l5 {
		goto G
	}
	bY = 0
H:
	ax = base.B2i32(bY != 0)
h:
	dB = m.G0
	m.G0 = dB + 32
	return ax
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = 0
	b5 = m.G0
	d = b5 - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if K&64 == J {
		goto I
	}
J:
	L = K & 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	g = L ^ 15
	if L == 0 {
		Q = J
		goto i
	}
	az = 14
	aA = az - g
	if uint32(aA) <= uint32(az) {
		goto K
	}
	N = 0
L:
	aB = N + 1
	aC = 3
	aD = aB & aC
	if uint32(aC) <= uint32(N) {
		goto M
	}
	aI = J
	aJ = g
N:
	t = aJ + b
	aK = aI
	aL = aD
O:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cb)
	aM = 1
	aN = (aK | ca) << 8
	aO = aL - aM
	if aO != 0 {
		t = t + aM
		aK = aN
		aL = aO
		goto O
	}
	Q = aN
i:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(cd)
	if l3 != cc|Q {
		goto P
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bZ = dD + base.I64_extend_i32_u(int32(uint32(l3+15)>>3)|1)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	if 2305843009213693952 < uint64(bZ) {
		goto Q
	}
	h = int32(uint32(l3) >> 4)
	if h != 0 {
		goto R
	}
	if l3 == 0 {
		goto d
	}
	f = l3
	R = l2
	n = l1
S:
	a9 = f & 3
	ba = l0 + 72
	bb = 0
	if 4 <= uint32(f) {
		goto T
	}
	T = bb
U:
	x = T + b + 16
	U = T + n
	bg = a9
V:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cC = cA ^ cB
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cC)
	V = 1
	bh = bg - V
	if bh != 0 {
		x = x + V
		U = U + V
		bg = bh
		goto V
	}
W:
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, ba, ba, l)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, b, d, l)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bi = 0
	if f != 1 {
		goto X
	}
	y = bi
Y:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(y+n))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(y+d))))
	cN = cL ^ cM
	*(*uint8)(unsafe.Add(a, uint32(y+R))) = uint8(cN)
d:
	bm = 16 - g
	if bm != 0 {
		goto Z
	}
aa:
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, b, d, l)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	dE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dE ^ dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG ^ dH
	Y = 0
j:
	m.G0 = d + 16
	aw = Y
	goto F
I:
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, b, l0+72, l)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		dC = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = dC + 1
		goto J
	}
a:
	return 0
K:
	N = aA
	goto L
M:
	O = 0
ab:
	s = g + b + O
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aE)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	aF = s + 2
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(aE)
	P = O + 4
	if aB&-4 != P {
		O = P
		goto ab
	}
	aG = 8
	aH = (b7<<16 | b9<<(uint(aG)%32) | b8) << (uint(aG) % 32)
	if aD == 0 {
		Q = aH
		goto i
	}
	aI = aH
	aJ = P + g
	goto N
P:
	Y = -1
	goto j
Q:
	Y = -2
	goto j
R:
	m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l1, l2, h, l, b, l0+72)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aP = l3 & 15
	if aP == 0 {
		goto d
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aQ = cf + h&255
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aQ)
	aR = 8
	aS = int32(uint32(h) >> (uint(aR) % 32))
	aT = int32(uint32(aQ) >> (uint(aR) % 32))
	if aS|aT == 0 {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	aU = cg + (aT + aS&255)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aU)
	aV = int32(uint32(h) >> 16)
	aW = int32(uint32(aU) >> 8)
	if aV|aW == 0 {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aX = ch + (aW + aV&255)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aX)
	aY = int32(uint32(h) >> 24)
	aZ = int32(uint32(aX) >> 8)
	if aY|aZ == 0 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	a0 = ci + (aY + aZ)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a0)
	a1 = int32(uint32(a0) >> 8)
	if a1 == 0 {
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	a2 = a1 + cj
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(a2)
	a3 = int32(uint32(a2) >> 8)
	if a3 == 0 {
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	a4 = a3 + ck
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(a4)
	a5 = int32(uint32(a4) >> 8)
	if a5 == 0 {
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	a6 = a5 + cl
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(a6)
	a7 = int32(uint32(a6) >> 8)
	if a7 == 0 {
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cn = cm + a7
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cn)
b:
	a8 = l3 & -16
	f = aP
	R = a8 + l2
	n = l1 + a8
	goto S
T:
	u = bb
ac:
	v = u + b
	bc = v + 16
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	w = u + n
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cq = co ^ cp
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cq)
	bd = v + 17
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	ct = cr ^ cs
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ct)
	be = v + 18
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	cw = cu ^ cv
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cw)
	bf = v + 19
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	cz = cx ^ cy
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cz)
	S = u + 4
	if f&12 != S {
		u = S
		goto ac
	}
	if a9 == 0 {
		goto W
	}
	T = S
	goto U
X:
	o = bi
ad:
	bj = o + R
	bk = o + n
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	bl = o + d
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cH = cF ^ cG
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(cH)
	W = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bk+W))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bl+W))))
	cK = cI ^ cJ
	*(*uint8)(unsafe.Add(a, uint32(bj+W))) = uint8(cK)
	X = o + 2
	if f&14 != X {
		o = X
		goto ad
	}
	if f&1 == 0 {
		goto d
	}
	y = X
	goto Y
Z:
	base.MemoryFill(m, b+g, int32(0), bm)
	goto aa
m:
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, l0+72, i)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI + 1
	goto n
o:
	ab = bo
	goto p
q:
	ac = 0
ae:
	z = k + b + ac
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bs)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	bt = z + 2
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(bs)
	ad = ac + 4
	if bp&-4 != ad {
		ac = ad
		goto ae
	}
	bu = 8
	bv = (cR<<16 | cT<<(uint(bu)%32) | cS) << (uint(bu) % 32)
	if br == 0 {
		ae = bv
		goto e
	}
	bw = bv
	bx = ad + k
	goto r
t:
	av = -1
	goto g
u:
	av = -2
	goto g
v:
	bD = l0 + 72
	B = l2
	bE = l3
	C = l1
af:
	b1 = *(*int64)(unsafe.Add(a, uint32(C+8)))
	b2 = *(*int64)(unsafe.Add(a, uint32(C)))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2 ^ dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1 ^ dL
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, bD, bD, i)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, c, i)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	af = c0 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(af)
	if af&255 == af {
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ag = c1 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(ag)
	if ag&255 == ag {
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ah = c2 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ah)
	if ah&255 == ah {
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ai = c3 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ai)
	if ai&255 == ai {
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aj = c4 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aj)
	if aj&255 == aj {
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ak = c5 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ak)
	if ak&255 == ak {
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	al = c6 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(al)
	if al&255 == al {
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	c8 = c7 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c8)
c:
	dM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = dM ^ b1
	dN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(B))) = dN ^ b2
	am = 16
	bF = B + am
	bG = C + am
	an = bE - am
	if 15 < uint32(an) {
		B = bF
		bE = an
		C = bG
		goto af
	}
	ao = bF
	e = an
	p = bG
	goto w
x:
	D = bJ
ag:
	E = D + b
	bK = E + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	F = D + p
	da = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	db = c9 ^ da
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(db)
	bL = E + 17
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	de = dc ^ dd
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(de)
	bM = E + 18
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	dh = df ^ dg
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dh)
	bN = E + 19
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	dk = di ^ dj
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(dk)
	ap = D + 4
	if e&12 != ap {
		D = ap
		goto ag
	}
	if bH == 0 {
		goto A
	}
	aq = ap
	goto y
B:
	q = bQ
ah:
	bR = q + ao
	bS = q + p
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	bT = q + c
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	ds = dq ^ dr
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(ds)
	at = 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bS+at))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bT+at))))
	dv = dt ^ du
	*(*uint8)(unsafe.Add(a, uint32(bR+at))) = uint8(dv)
	au = q + 2
	if e&14 != au {
		q = au
		goto ah
	}
	if e&1 == 0 {
		goto f
	}
	H = au
	goto C
D:
	base.MemoryFill(m, b+k, int32(0), bU)
	goto E
G:
	if l5 != 0 {
		goto ai
	}
aj:
	bY = l5
	goto H
ai:
	base.MemoryCopy(m, l4, l0+72, l5)
	goto aj
}
func Fn20164(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, a8, b, W, a9, u, ba, X, bb, bc, v, bd, be, Y, bf, bg int32
	var bh, bi, bj, h, w, bk, l, bl, bm, x, bn, bo, Z, bp, bq, aa int32
	var br, bs, y, bt, ab, ac, ad, bu, ae, bv, n, bw, af, ag, bx, z int32
	var by, ah, bz, bA, bB, bC, bD, ai, bE, aj, bF, bG, bH, bI, bJ, ak int32
	var bK, al, bL, bM, bN, am, bO, bP, an, bQ, bR, ao, bS, A, ap, bT int32
	var bU, bV, aq, bW, o, B, bX, ar, bY, as, bZ, b0, at, b1, b2, C int32
	var b3, b4, b5, p, b6, b7, D, b8, E, b9, ca, cb, au, cc, av, cd int32
	var F, ce, G, aw, cf, cg, ch, q, ci, H, I, cj, ck, ax, cl, cm int32
	var ay, cn, az, co, cp, cq, cr, J, cs, ct, cu, cv, K, cw, cx, r int32
	var j, cy, cz, cA, aA, aB, cB, cC, L, cD, cE, aC, N, aD, cF, cG int32
	var cH, f, cI, aE, cJ, cK, aF, cL, cM, O, cN, aG, aH, aI, cO, aJ int32
	var cP, s, cQ, aK, aL, cR, cS, cT, aM, cU, cV, P, cW, cX, cY, aN int32
	var cZ, c0, Q, aO, c1, c2, c3, aP, c4, aQ, c5, d, aR, c, aS, c6 int32
	var c7, c8, aT, c9, da, db, dc, R, dd, aU, de, df, dg, dh, di, dj int32
	var dk, aV, t, dl, dm, dn, aW, S, aX, do, dp, g, dq, dr, T, ds int32
	var aY, aZ, a0, dt, a1, du, k, dv, U, i, e, dw, a2, a3 int32
	var a4, dx, dy, a5, dz, dA, dB, dC, a6, dD, dE, a7, dF, dG int64
	_, _, _, _, _, _ = bG, bU, cg, c2, db, dh
	V = 0
	a8 = m.G0
	b = a8 - 48
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if W == V {
		goto z
	}
	c = W
A:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+40)))
	if aS <= c6 {
		goto B
	}
	aV = c
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
D:
	t = Fn20171(m, aV, b+44, 0, b+16)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if t == -1 {
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t|dm == 0 {
		g = t
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dn + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aW != 0 {
		goto E
	}
F:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20118(m, do, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	g = t
f:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if dq != 0 {
		i = g
		goto d
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if dr != 0 {
		i = g
		goto d
	}
	if g != 0 {
		i = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if T == 0 {
		goto k
	}
	ds = int32(*(*int16)(unsafe.Add(a, uint32(T)+40)))
	if ds < 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if aY != 0 {
		k = aY
		goto G
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	a1 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aZ, b+16)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if a1 != 0 {
		e = a1
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dG = base.I64_div_s(a7+dF-1, a7)
	k = base.I32_wrap_i64(dG)
G:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(k) <= uint32(dv) {
		U = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = k
	U = k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U
I:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(a2)
	a3 = 0
J:
	m.G0 = b + 48
	return a3
c:
	Fn20172(m, l0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a3 = e
	goto J
d:
	if i == 0 {
		goto I
	}
	e = i
	goto c
z:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if a9 != 0 {
		g = V
		goto f
	}
K:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	switch u {
	case 0, 5:
		goto L
	default:
	}
	if 1 < uint32(u) {
		goto g
	}
M:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	if l == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+36))
	aa = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, Z, b+40)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aa|bs != 0 {
		o = aa
		B = w
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if y == 0 {
		goto n
	}
	bt = int32(*(*int16)(unsafe.Add(a, uint32(y)+40)))
	if bt < 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if ab != 0 {
		n = ab
		goto P
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	ae = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ac, b+16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ae != 0 {
		e = ae
		goto c
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dy = base.I64_div_s(a4+dx-1, a4)
	n = base.I32_wrap_i64(dy)
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(n) <= uint32(bw) {
		af = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = n
p:
	if l != 0 {
		goto q
	}
	al = 2049
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	am = m.T0[bN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, bL, bM, al, b+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	switch am {
	case 0:
		goto q
	default:
		o = am
		B = w
	case 14:
		goto g
	}
m:
	if o != 0 {
		e = o
		goto c
	}
	if B != 0 {
		goto e
	}
g:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if bX != 0 {
		goto R
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if base.B2i32(ar != 5)&base.B2i32(4 <= uint32(ar)) == 0 {
		goto S
	}
T:
	C = 0
U:
	if C != 0 {
		e = C
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 == 0 {
		goto V
	}
W:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ck == 0 {
		goto X
	}
Y:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	co = *(*int32)(unsafe.Add(a, uint32(az)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+24))
	cq = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, az, l0+88)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	J = cq
Z:
	if J != 0 {
		j = J
		goto aa
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	ct = Fn20170(m, l0, base.B2i32(cs == 0))
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(cv)
	r = ct
r:
	if r == 0 {
		goto e
	}
	j = r
aa:
	switch j&255 - 10 {
	case 0, 3:
		goto ab
	default:
		e = j
		goto c
	}
e:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cz != 0 {
		goto h
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cA == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = 16
	cB = *(*int32)(unsafe.Add(a, uint32(aA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	L = m.T0[cC].(func(*base.Module, int32, int32, int32, int64) int32)(m, aA, b+aB, aB, 24)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if L != 0 {
		goto ac
	}
ad:
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dB = *(*int64)(unsafe.Add(a, uint32(l0+120)))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if dz^dA|(dB^dC) == 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cE + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aC != 0 {
		goto ae
	}
af:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20118(m, cF, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
h:
	cH = m.G0
	f = cH - 16
	m.G0 = f
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cI != 0 {
		d = 0
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	cK = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	aF = m.T0[cK].(func(*base.Module, int32, int32, int32, int32) int32)(m, aE, cJ, 0, f+4)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if aF != 0 {
		d = aF
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cM != 0 {
		goto ag
	}
	aM = 0
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if cU != 5 {
		d = aM
		goto b
	}
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(cV)
	d = aM
b:
	m.G0 = f + 16
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if aR == 0 {
		g = d
		goto f
	}
	c = aR
	goto A
ah:
	e = 5
	goto c
L:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if ba != 0 {
		goto ai
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	v = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, X, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if v == 5 {
		goto aj
	}
	if v != 0 {
		i = v
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	Y = be
ak:
	if Y&255 == 5 {
		goto g
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(bf)
	goto M
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto K
	}
	goto ah
ai:
	Y = u
	goto ak
a:
	return 0
o:
	if l != 0 {
		goto p
	}
	if af != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, _consts[116]))
	if ag != 0 {
		goto al
	}
am:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if 5 < uint32(z) {
		goto i
	}
	if int32(1)<<(uint(z)%32)&35 == 0 {
		goto i
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if by != 0 {
		goto an
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, ah, 2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto s
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	ai = bD
ao:
	if ai&255 == 5 {
		goto i
	}
	bE = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(bE)
i:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aj != 0 {
		goto ap
	}
aq:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bI != 0 {
		goto s
	}
	Fn20169(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
s:
	ak = *(*int32)(unsafe.Add(a, _consts[117]))
	if ak == 0 {
		goto e
	}
	m.T0[ak].(func(*base.Module))(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto e
t:
	if x != 0 {
		e = x
		goto c
	}
	goto e
N:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+32))
	x = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, bl, 0, b+44)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if x != 0 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bo == 0 {
		goto t
	}
	goto O
Q:
	af = 0
	goto o
al:
	m.T0[ag].(func(*base.Module))(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto am
an:
	ai = z
	goto ao
ap:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bG = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, h, bF, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto aq
q:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bP)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bQ = *(*int32)(unsafe.Add(a, uint32(an)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	ao = m.T0[bR].(func(*base.Module, int32, int32, int32, int64) int32)(m, an, b+16, 1, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if l != 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if ap == 0 {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bU = m.T0[bT].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
u:
	if ao == 522 {
		goto ar
	}
	aq = ao
as:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	o = aq
	B = base.B2i32(bW == 0)
	goto m
ar:
	aq = 0
	goto as
R:
	e = 776
	goto c
S:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if bY != 0 {
		goto at
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bZ = *(*int32)(unsafe.Add(a, uint32(as)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	at = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, as, 4)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if at != 0 {
		C = at
		goto U
	}
at:
	b2 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(b2)
	goto T
v:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cw != 0 {
		r = K
		goto r
	}
	Fn20169(m, l0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	r = K
	goto r
V:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if b5 == 2 {
		K = 0
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	D = m.T0[b7].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, b6, 0, b+16)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D != 0 {
		H = D
		I = E
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b9 == 0 {
		H = D
		I = E
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+24))
	au = m.T0[cb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, ca, E, 2050, b+44)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if au != 0 {
		q = au
		goto j
	}
	av = 0
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cd&1 == av {
		q = av
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 65019
	*(*int32)(unsafe.Add(a, uint32(b))) = 8831612
	F = 14
	Fn19851(m, F, 9005116, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if aw == 0 {
		q = F
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	q = F
j:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	H = q
	I = ci
w:
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	if cj == 0 {
		K = H
		goto v
	}
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cl = *(*int32)(unsafe.Add(a, uint32(ax)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	ay = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, ax, 2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if ay != 0 {
		J = ay
		goto Z
	}
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 14037
	cy = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	e = j
	goto c
ac:
	if L != 522 {
		i = L
		goto d
	}
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	goto ad
ae:
	N = aC
au:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if aD != 0 {
		N = aD
		goto au
	}
	goto af
x:
	P = 14
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if cW != 0 {
		d = P
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cX == 0 {
		goto av
	}
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aO != 0 {
		goto ax
	}
ay:
	aP = Fn20174(m, l0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if aP != 0 {
		d = aP
		goto b
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aQ)
	c5 = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(c5)
	d = aQ
	goto b
ag:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if O == 0 {
		goto y
	}
	cN = int32(*(*int16)(unsafe.Add(a, uint32(O)+40)))
	if cN < 0 {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if aG != 0 {
		s = aG
		goto az
	}
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	aJ = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, aH, f+8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if aJ != 0 {
		d = aJ
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	dD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dE = base.I64_div_s(a6+dD-1, a6)
	s = base.I32_wrap_i64(dE)
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(cQ) < uint32(s) {
		goto aB
	}
	if s != 0 {
		goto x
	}
aA:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if aL == 0 {
		goto aC
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	cS = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aK, cR, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	d = cS
	goto b
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = s
	goto x
aC:
	d = 0
	goto b
av:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cZ < 2 {
		d = P
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if c0 == 0 {
		d = P
		goto b
	}
	goto aw
ax:
	c1 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	goto ay
B:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if c7 != 0 {
		goto aD
	}
aE:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if dd == 0 {
		goto aF
	}
aG:
	dj = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aV = dk
	goto C
aD:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if c8 == 0 {
		goto aH
	}
aI:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(R)
	goto aE
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+56))
	db = m.T0[da].(func(*base.Module, int32, int32, int32, int32) int32)(m, aT, 0, 1, 9)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aI
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = int32(*(*int16)(unsafe.Add(a, uint32(c)+40)))
	df = *(*int32)(unsafe.Add(a, uint32(aU)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+56))
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32, int32) int32)(m, aU, de+3, 1, 5)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aG
E:
	S = aW
aJ:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = 1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if aX != 0 {
		S = aX
		goto aJ
	}
	goto F
H:
	U = 0
	goto l
}
func Fn20171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, i, p, ag, ah, ai, aj, bI, bJ, bK, bL, ak, bM, t, bN, bO int32
	var bP, al, bQ, bR, z, bS, bT, am, bU, bV, bW, bX, an, bY, bZ, ao int32
	var b0, b1, A, b2, ap, B, aq, b3, b4, C, b5, b6, k, ar, b7, b8 int32
	var as, b9, at, au, av, ca, cb, aw, cc, cd, ax, ce, cf, ay, c, cg int32
	var ch, ci, cj, az, ck, cl, aA, cm, q, D, aB, aC, aD, aE, aF, cn int32
	var aG, E, aH, aI, u, F, co, cp, aJ, aK, aL, cq, G, aM, cr, H int32
	var aN, I, aO, l, cs, v, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var J, cD, aP, aQ, aR, cE, cF, aS, aT, cG, cH, cI, cJ, cK, w, aU int32
	var aV, cL, cM, cN, cO, n, aW, cP, aX, cQ, cR, cS, cT, aY, cU, cV int32
	var f, K, L, g, cW, N, O, aZ, P, Q, a0, R, S, a1, x, a2 int32
	var a3, r, a4, cX, a5, cY, a6, a7, a8, cZ, c0, a9, c1, ba, c2, bb int32
	var bc, c3, c4, bd, c5, be, c6, bf, bg, c7, c8, bh, c9, bi, da, bj int32
	var bk, db, dc, T, dd, bl, bm, d, h, de, bn, df, dg, dh, di, s int32
	var U, bo, dj, bp, dk, dl, V, dm, bq, dn, do, br, dp, dq, dr, ds int32
	var dt, o, bs, du, bt, dv, dw, dx, dy, e, bu, dz, bv, bw, y, W int32
	var bx, X, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, Y, Z int32
	var by, bz, dM, aa, dN, bA, dO, dP, dQ, dR, dS, bB, ab, bC, bD, dT int32
	var dU, dV, dW, dX, dY, b int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, ac, d8, bE, bF, d9, ad, ae int64
	var bG, af, ea, eb, bH, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	_, _, _, _, _, _, _, _, _, _, _ = bJ, bW, cx, cz, cS, dh, dx, dE, dG, dQ, dW
	j = m.G0
	i = j + -64
	m.G0 = i
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + 1
	if 5 <= p {
		goto n
	}
o:
	if l2 == 0 {
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	f = cV + 96
	K = 0
i:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cW = base.B2i32(uint32(L) <= uint32(g))
	if uint32(L) <= uint32(g) {
		goto q
	}
	N = 0
r:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = base.B2i32(uint32(O) < uint32(N)) | base.B2i32(uint32(g) < uint32(O))
	if aZ != 0 {
		goto s
	}
	P = O
t:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a0 = base.B2i32(uint32(Q) < uint32(P)) | base.B2i32(uint32(g) < uint32(Q))
	if a0 != 0 {
		goto u
	}
	R = Q
v:
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a1 = base.B2i32(uint32(S) < uint32(R)) | base.B2i32(uint32(g) < uint32(S))
	if a1 != 0 {
		goto w
	}
	x = S
x:
	if aZ != 0 {
		goto y
	}
	a2 = 2
z:
	if a0 != 0 {
		goto A
	}
	a3 = 3
B:
	if a1 != 0 {
		goto C
	}
	r = 4
D:
	a4 = f + 4
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	if cX&2 != 0 {
		bl = K
		goto j
	}
	if r != 0 {
		goto E
	}
	a5 = 0
F:
	if a5 != 0 {
		s = r
		U = x
		goto f
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if cY != 0 {
		goto G
	}
	a6 = 1
	a7 = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+56))
	a9 = m.T0[c0].(func(*base.Module, int32, int32, int32, int32) int32)(m, a8, a7, a6, 10)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	switch a9 {
	case 0:
		d = a6
		h = a7
		goto d
	default:
		b = a9
	case 5:
		goto H
	}
b:
	m.G0 = i - -64
	return b
n:
	if 99 < uint32(p) {
		b = 15
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = 8
	ai = p - ah
	if uint32(p) <= uint32(ah) {
		goto I
	}
	aj = ai * ai * 39
J:
	bI = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, ag, aj)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto o
I:
	aj = 1
	goto J
a:
	return 0
c:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 0 < bu {
		goto K
	}
L:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(bz)
	dM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+40)))
	if bz <= dM {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = e
	goto b
g:
	b = 0
	goto b
p:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if bL == 0 {
		goto O
	}
P:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if bZ != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	A = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, ao, 3, 1, 6)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if A == 0 {
		goto k
	}
	if A == 5 {
		goto Q
	}
	ap = A
R:
	e = ap
	goto c
S:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(cD)))
	aQ = aP + 96
	aR = 0
	cE = *(*int32)(unsafe.Add(a, uint32(aP)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cE != cF {
		f = aQ
		K = aR
		goto i
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if aS != 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aT)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+56))
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32, int32) int32)(m, aT, 3, 1, 6)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	w = cI
	aU = cK
U:
	if aU&255 != 2 {
		goto V
	}
W:
	switch w {
	case 0:
		goto X
	default:
		b = w
		goto b
	case 5:
		f = aQ
		K = w
		goto i
	}
O:
	ak = Fn20191(m, l0, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	switch ak {
	case 0:
	default:
		b = ak
		goto b
	case 5:
		goto Y
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if bY == 0 {
		goto S
	}
	goto P
Y:
	t = -1
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO == 0 {
		b = t
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if bP != 0 {
		b = t
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+56))
	z = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, al, 2, 1, 6)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if z == 0 {
		goto Z
	}
	if z == 5 {
		goto aa
	}
	an = z
ab:
	b = an
	goto b
Z:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if bT != 0 {
		b = t
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(am)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+56))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32, int32) int32)(m, am, 2, 1, 5)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	b = t
	goto b
aa:
	an = 261
	goto ab
k:
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(B)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+52))
	C = m.T0[b4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aq, B, 32768, B, j+-52)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if C == 8 {
		goto ac
	}
	if C == 1288 {
		goto ad
	}
	J = C
ae:
	if J != 0 {
		e = J
		goto c
	}
	goto g
Q:
	ap = -1
	goto R
ac:
	e = -1
	goto c
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	dZ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = d4
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	as = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, ar, j+-8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if as != 0 {
		e = as
		goto c
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(i)+56))
	if d5 <= 31 {
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(av)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aw = m.T0[cb].(func(*base.Module, int32, int32, int32, int64) int32)(m, av, j+-48, 32, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aw != 0 {
		e = aw
		goto c
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	d7 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if d6 != d7 {
		e = -1
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ax = 7
	ce = Fn19861(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		e = ax
		goto c
	}
	ay = cd + 24
	ac = base.I64_extend_i32_s(ay)
	c = Fn19863(m, ac)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if c == 0 {
		e = ax
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+68)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bE = d8*base.I64_extend_i32_u(cj+24) + 32
	bF = bE + ac
	d9 = *(*int64)(unsafe.Add(a, uint32(i)+56))
	if d9 < bF {
		v = 0
		goto h
	}
	ae = bF
	af = bE
	ad = ae
	bG = af
ag:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	aA = m.T0[cl].(func(*base.Module, int32, int32, int32, int64) int32)(m, az, c, ay, bG)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aA != 0 {
		v = aA
		goto h
	}
	q = 0
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	eb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ea != eb {
		l = q
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 8
	aC = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(aB)%32)) ^ base.I32_rotr(D, aB)
	if aC == 0 {
		l = q
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aD == 0 {
		l = q
		goto e
	}
	aE = l0 + 76
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if aG != 0 {
		goto ah
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = co
	aK = cp
ai:
	aL = aJ + (aF + cn)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aK + aF + aL
	Fn20194(m, base.B2i32(aG == 0), c+24, aD, aE, aE)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = 8
	if cq != int32(uint32((G^base.I32_rotr(G, int32(16)))&-16711936)>>(uint(aM)%32))^base.I32_rotr(G, aM) {
		l = q
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = 8
	if cr != int32(uint32((H^base.I32_rotr(H, int32(16)))&-16711936)>>(uint(aN)%32))^base.I32_rotr(H, aN) {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j+-56))) = aC
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(j+-60))) = int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(aO)%32)) ^ base.I32_rotr(I, aO)
	l = 1
e:
	if l != 0 {
		goto aj
	}
ak:
	v = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ci
	ct = *(*int32)(unsafe.Add(a, _consts[118]))
	if ct != 0 {
		goto al
	}
am:
	cB = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[cB].(func(*base.Module, int32))(m, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	J = v
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if at != 0 {
		goto an
	}
	au = 0
ao:
	if at != 0 {
		e = au
		goto c
	}
	goto g
an:
	au = -1
	goto ao
ah:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 16
	aI = -16711936
	u = 8
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = int32(uint32((E^base.I32_rotr(E, aH))&aI)>>(uint(u)%32)) ^ base.I32_rotr(E, u)
	aK = int32(uint32((F^base.I32_rotr(F, aH))&aI)>>(uint(u)%32)) ^ base.I32_rotr(F, u)
	goto ai
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cs != 0 {
		goto ap
	}
	bH = ad + ac
	ec = *(*int64)(unsafe.Add(a, uint32(i)+56))
	if bH <= ec {
		ae = bH
		af = ad
		ad = ae
		bG = af
		goto ag
	}
	goto ak
ap:
	v = -1
	goto h
al:
	cu = *(*int32)(unsafe.Add(a, _consts[120]))
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = 25702016
	cy = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = cy - cv
	cz = 25702052
	cA = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = cA - 1
	goto am
T:
	w = aR
	aU = aS
	goto U
V:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aV)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+60))
	m.T0[cM].(func(*base.Module, int32))(m, aV)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto W
X:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(cO)))
	ed = *(*int64)(unsafe.Add(a, uint32(n)))
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	ef = *(*int64)(unsafe.Add(a, uint32(n+8)))
	eg = *(*int64)(unsafe.Add(a, uint32(l0+60)))
	eh = *(*int64)(unsafe.Add(a, uint32(n+16)))
	ei = *(*int64)(unsafe.Add(a, uint32(l0+68)))
	ej = *(*int64)(unsafe.Add(a, uint32(n+24)))
	ek = *(*int64)(unsafe.Add(a, uint32(l0+76)))
	el = *(*int64)(unsafe.Add(a, uint32(n+32)))
	em = *(*int64)(unsafe.Add(a, uint32(l0+84)))
	en = *(*int64)(unsafe.Add(a, uint32(n+40)))
	eo = *(*int64)(unsafe.Add(a, uint32(l0+92)))
	if ed^ee|(ef^eg)|(eh^ei|(ej^ek))|(el^em|(en^eo)) == 0 {
		aY = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(aY)
		b = aY
		goto b
	}
	aW = -1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if cP != 0 {
		b = aW
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32, int32) int32)(m, aX, 3, 1, 5)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	b = aW
	goto b
q:
	N = L
	goto r
s:
	P = N
	goto t
u:
	R = P
	goto v
w:
	x = R
	goto x
y:
	a2 = cW
	goto z
A:
	a3 = a2
	goto B
C:
	r = a3
	goto D
f:
	bo = s + 3
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if dj != 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bp)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	V = m.T0[dl].(func(*base.Module, int32, int32, int32, int32) int32)(m, bp, bo, 1, 6)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if V == 0 {
		goto l
	}
	if V&255 == 5 {
		goto aq
	}
	bq = V
ar:
	b = bq
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(a4+d<<2))) = g
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if de == 0 {
		goto as
	}
at:
	s = d
	U = g
	goto f
j:
	if r != 0 {
		s = r
		U = x
		goto f
	}
	if bl == 5 {
		goto au
	}
	bm = 1288
av:
	b = bm
	goto b
E:
	a5 = base.B2i32(uint32(g) <= uint32(x))
	goto F
G:
	d = 1
	h = 4
	goto d
H:
	ba = 2
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if c2 != 0 {
		goto aw
	}
	bb = 5
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+56))
	bd = m.T0[c4].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, bb, 1, 10)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	switch bd {
	case 0:
		d = ba
		h = bb
		goto d
	default:
		b = bd
		goto b
	case 5:
		goto ax
	}
aw:
	d = ba
	h = 5
	goto d
ax:
	be = 3
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if c6 != 0 {
		goto ay
	}
	bf = 6
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	bh = m.T0[c8].(func(*base.Module, int32, int32, int32, int32) int32)(m, bg, bf, 1, 10)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	switch bh {
	case 0:
		d = be
		h = bf
		goto d
	default:
		b = bh
		goto b
	case 5:
		goto az
	}
ay:
	d = be
	h = 6
	goto d
az:
	bi = 4
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if da != 0 {
		goto aA
	}
	bj = 7
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+56))
	T = m.T0[dc].(func(*base.Module, int32, int32, int32, int32) int32)(m, bk, bj, 1, 10)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	switch T {
	case 0:
		d = bi
		h = bj
		goto d
	default:
		b = T
		goto b
	case 5:
		bl = T
		goto j
	}
aA:
	d = bi
	h = 7
	goto d
au:
	bm = -1
	goto av
as:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bn)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+56))
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32, int32) int32)(m, bn, h, 1, 9)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto at
l:
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dn + 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if do != 2 {
		goto aB
	}
aC:
	ds = *(*int32)(unsafe.Add(a, uint32(a4+s<<2)))
	if U == ds {
		goto aD
	}
aE:
	bs = -1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if du != 0 {
		b = bs
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32, int32) int32)(m, bt, bo, 1, 5)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	b = bs
	goto b
aq:
	bq = -1
	goto ar
aB:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(br)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+60))
	m.T0[dq].(func(*base.Module, int32))(m, br)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aC
aF:
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(s)
	goto g
aD:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(dt)))
	ep = *(*int64)(unsafe.Add(a, uint32(o)))
	eq = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	er = *(*int64)(unsafe.Add(a, uint32(o+8)))
	es = *(*int64)(unsafe.Add(a, uint32(l0+60)))
	et = *(*int64)(unsafe.Add(a, uint32(o+16)))
	eu = *(*int64)(unsafe.Add(a, uint32(l0+68)))
	ev = *(*int64)(unsafe.Add(a, uint32(o+24)))
	ew = *(*int64)(unsafe.Add(a, uint32(l0+76)))
	ex = *(*int64)(unsafe.Add(a, uint32(o+32)))
	ey = *(*int64)(unsafe.Add(a, uint32(l0+84)))
	ez = *(*int64)(unsafe.Add(a, uint32(o+40)))
	eA = *(*int64)(unsafe.Add(a, uint32(l0+92)))
	if ep^eq|(er^es)|(et^eu|(ev^ew))|(ex^ey|(ez^eA)) == 0 {
		goto aF
	}
	goto aE
K:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bv = 0
	bw = bv
	y = bv
	W = dz
	bx = bu
aG:
	X = *(*int32)(unsafe.Add(a, uint32(y+W)))
	if X != 0 {
		goto aH
	}
	Y = W
	Z = bx
aI:
	*(*int32)(unsafe.Add(a, uint32(y+Y))) = 0
	by = bw + 1
	if by < Z {
		bw = by
		y = y + 4
		W = Y
		bx = Z
		goto aG
	}
	goto L
aH:
	dA = *(*int32)(unsafe.Add(a, _consts[118]))
	if dA != 0 {
		goto aJ
	}
aK:
	dI = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[dI].(func(*base.Module, int32))(m, X)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = dL
	Z = dK
	goto aI
aJ:
	dB = *(*int32)(unsafe.Add(a, _consts[120]))
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = 25702016
	dF = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = dF - dC
	dG = 25702052
	dH = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = dH - 1
	goto aK
M:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if dN != 0 {
		goto aL
	}
	bC = aa
aM:
	if bC&255 == 0 {
		goto aN
	}
m:
	dY = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(dY)
	goto N
aL:
	if aa&255 == 0 {
		goto aO
	}
	bB = aa
aP:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ab
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(ab)
	bC = bB
	goto aM
aO:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+56))
	dQ = m.T0[dP].(func(*base.Module, int32, int32, int32, int32) int32)(m, bA, 0, 1, 9)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	bB = dS
	goto aP
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+40)))
	dU = *(*int32)(unsafe.Add(a, uint32(bD)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+56))
	dW = m.T0[dV].(func(*base.Module, int32, int32, int32, int32) int32)(m, bD, dT+3, 1, 5)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn21371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aC, d, aD, aE, b, H, t, I, J, aF, aG, K, aH, aI, aJ int32
	var aK, c, L, aL, u, aM, aN, N, aO, aP, O, v, k, aQ, aR, P int32
	var aS, aT, Q, w, l, aU, aV, R, aW, aX, S, x, T, aY, aZ, a0 int32
	var y, U, a1, a2, a3, a4, V, o, W, a5, a6, a7, a8, X, p, Y int32
	var a9, ba, bb, bc, f, bd, be, bf, bg, bh, Z, bi, z, bj, aa, bk int32
	var bl, ab, ac, ad, ae, af, bm, ag, bn, bo, bp, bq, br, bs, bt, q int32
	var bu, bv, bw, bx, by, bz, ah, bA, bB, ai, aj, bC, A, bD, bE, ak int32
	var bF, bG, bH, al, am, bI, an, bJ, ao, bK, bL, B, C, e, bM, bN int32
	var bO, bP, ap, bQ, bR, bS, bT, bU, bV, aq, bW, bX, bY, bZ, ar, b0 int32
	var b1, b2, b3, b4, b5, D, b6, b7, b8, b9, ca, cb, cc, as, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, E, co, cp, at, cq, cr, cs int32
	var au, av, ct, aw, cu, ax, cv, cw, F, n, cx, cy, cz, cA, ay, cB int32
	var cC, cD, cE, cF, h, az, g, i, cG, aA, cH, cI, cJ, cK, cL, j int32
	var cM, cN, cO, cP, cQ, G, r, aB, cR, cS int64
	_ = b9
	s = 0
	aC = m.G0
	d = aC - 112
	m.G0 = d
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aD&1 != 0 {
		goto C
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(H)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if t&1 == H {
		goto D
	}
	J = t
E:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aF {
	case 0:
		goto F
	case 1:
		goto q
	case 2:
		aj = J
		goto r
	case 3:
		goto G
	case 4:
		goto H
	default:
		g = s
	}
d:
	if l1 == 0 {
		j = g
		goto e
	}
	i = g
I:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cG&8 == 0 {
		j = i
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aA != 0 {
		goto J
	}
s:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if cJ <= 0 {
		j = i
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	Fn21452(m, l1, l0, 8950832, d)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	j = i
e:
	m.G0 = d + 112
	return j
C:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aE)
	j = s
	goto e
D:
	I = t | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(I)
	J = I
	goto E
r:
	if aj&4 == 0 {
		goto K
	}
L:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if A == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bD != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	ak = Fn21305(m, A, l1, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	if ak != 0 {
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bH != 1 {
		goto f
	}
	al = b + 32
	am = 2
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bI != 0 {
		B = am
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if an == 0 {
		B = am
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	bL = bK | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bL)
	Fn21449(m, l1)
	a = m.M
	B = ao
t:
	g = B
	goto d
k:
	Fn21372(m, l0, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = l1 + 1056
	Fn22133(m, q)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	bw = Fn21369(m, l0, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(bz) <= 1 {
		goto M
	}
N:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	Fn21655(m, l1, 10, cO, q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	ai = bB
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	aj = ai
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bm&8 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ag != 0 {
		goto P
	}
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if bp <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ae
	Fn21452(m, l1, l0, 8566753, d+96)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
l:
	if af == 0 {
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2065)))
	bs = br & 253
	*(*uint8)(unsafe.Add(a, uint32(l1)+2065)) = uint8(bs)
	goto k
v:
	ad = ab
	ae = ac
	af = 0
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 32
	bj = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bj)
	aa = 9185628
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	bl = bk & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bl)
	ab = z
	ac = aa
	goto v
G:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	Z = 1
	bi = bh | Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(Z)
	g = s
	goto d
H:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	bf = be & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bf)
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bg)
	g = bd
	goto d
q:
	if l1 == 0 {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aG&8 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if K != 0 {
		goto R
	}
S:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if aJ <= 0 {
		goto g
	}
	Fn21452(m, l1, l0, 8475043, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2067)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2066)))
	if L&aL == 0 {
		goto w
	}
	u = 8669580
	switch L - 1 {
	case 0:
		y = u
		goto n
	case 1:
		x = u
		goto o
	default:
	case 3:
		goto T
	}
w:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2065)))
	if v&4 == 0 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+113)))
	if aQ&2 != 0 {
		goto U
	}
	P = 4
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = P
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+113)))
	aT = aS | 2
	*(*uint8)(unsafe.Add(a, uint32(k)+113)) = uint8(aT)
	Q = P
V:
	if Q != 0 {
		goto x
	}
	z = 8526504
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto q
R:
	aH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aH <= 0 {
		goto g
	}
	goto S
a:
	return 0
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	V = a4 & 134217728
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o != 0 {
		goto X
	}
	p = 2
	if V == 0 {
		f = p
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if Y != 0 {
		goto Y
	}
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bb <= 0 {
		f = p
		goto c
	}
	Fn21452(m, l1, l0, 8669960, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	f = p
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = f
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	U = 9200380
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	a3 = a2 & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(a3)
	ad = y
	ae = U
	af = 1
	goto u
aa:
	if w&1 == 0 {
		goto W
	}
	y = 8526487
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	T = 9189308
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	a0 = aZ & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(a0)
	ab = x
	ac = T
	goto v
T:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+113)))
	if aM&2 != 0 {
		goto ab
	}
	N = 4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+113)))
	aP = aO | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+113)) = uint8(aP)
	O = N
ac:
	if O != 0 {
		goto w
	}
	z = u
	goto m
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = aN
	goto ac
x:
	if v&2 != 0 {
		goto ad
	}
	if v&1 != 0 {
		goto ae
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2066)))
	if w&4 == 0 {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+113)))
	if aU&2 != 0 {
		goto af
	}
	R = 4
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = R
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+113)))
	aX = aW | 2
	*(*uint8)(unsafe.Add(a, uint32(l)+113)) = uint8(aX)
	S = R
ag:
	if S != 0 {
		goto y
	}
	z = 8526487
	goto m
U:
	aR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Q = aR
	goto V
ad:
	x = 8526504
	goto o
ae:
	y = 8526504
	goto n
y:
	if w&2 == 0 {
		goto aa
	}
	x = 8526487
	goto o
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	S = aV
	goto ag
X:
	if V == 0 {
		f = o
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if W != 0 {
		goto ah
	}
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if a7 <= 0 {
		f = o
		goto c
	}
	Fn21452(m, l1, l0, 9187215, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if X == 0 {
		goto k
	}
	f = X
	goto c
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a5 <= 0 {
		f = o
		goto c
	}
	goto ai
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if a9 <= 0 {
		f = p
		goto c
	}
	goto Z
P:
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bn <= 0 {
		goto l
	}
	goto Q
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if ah&4 != 0 {
		ai = ah
		goto O
	}
	goto N
K:
	Fn21372(m, l0, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto L
f:
	C = l1 + 1056
	Fn22133(m, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if uint32(bM) < 2 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if bN != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bO != 0 {
		goto aj
	}
	aq = e + 8
	cP = *(*int64)(unsafe.Add(a, uint32(C)))
	cQ = *(*int64)(unsafe.Add(a, uint32(aq)))
	G = cP - cQ
	if 9223372036854774 < G {
		goto ak
	}
	if G < -9223372036854774 {
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bY = base.I32_div_s(bW-bX, int32(1000))
	r = base.I64_extend_i32_s(bY) + G*1000
z:
	aB = *(*int64)(unsafe.Add(a, uint32(e)+104))
	if aB <= r {
		goto am
	}
	cR = *(*int64)(unsafe.Add(a, uint32(e)+96))
	if r < cR {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if D == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if 0 <= b6 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+52))
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, D, l1, 2, e+44, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
A:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if 0 <= cb {
		goto h
	}
	if l1 == 0 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cc&8 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if as != 0 {
		goto an
	}
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if cf <= 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int64)(unsafe.Add(a, uint32(e)+96))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = ch
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cS
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cg
	Fn21452(m, l1, l0, 8566871, d+16)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
b:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	cl = Fn21369(m, l0, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if co != 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	at = Fn21305(m, E, l1, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	if at != 0 {
		goto i
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cs != 1 {
		goto i
	}
	au = b + 60
	av = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ct != 0 {
		F = av
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if aw == 0 {
		F = av
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(cu))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	cw = cv | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(cw)
	Fn21449(m, l1)
	a = m.M
	F = ax
B:
	g = F
	goto d
aj:
	if l1 == 0 {
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bP&8 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ap != 0 {
		goto ap
	}
aq:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if bS <= 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bT
	Fn21452(m, l1, l0, 8566962, d+80)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bQ <= 0 {
		goto b
	}
	goto aq
ak:
	r = 9223372036854775807
	goto z
al:
	r = int64(-9223372036854775807 - 1)
	goto z
am:
	if l1 == 0 {
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bZ&8 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ar != 0 {
		goto ar
	}
as:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if b2 <= 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = b4
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b3
	Fn21452(m, l1, l0, 8566922, d+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
ar:
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if b0 <= 0 {
		goto b
	}
	goto as
an:
	cd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if cd <= 0 {
		goto b
	}
	goto ao
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n == 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cx == 0 {
		goto at
	}
au:
	if l1 == 0 {
		h = n
		goto j
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cA&8 == 0 {
		h = n
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ay != 0 {
		goto av
	}
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if cD <= 0 {
		h = n
		goto j
	}
	Fn21452(m, l1, l0, 8922996, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = cF
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	g = h
	goto d
p:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	g = az
	goto d
at:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if cy&4 == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint32(cz) {
		goto p
	}
	goto au
av:
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if cB <= 0 {
		h = n
		goto j
	}
	goto aw
J:
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if cH <= 0 {
		j = i
		goto e
	}
	goto s
	goto s
}
func Fn21950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, bI, b, ad, ae, af, bJ, ag, bK, ah, ai, bL, bM, bN, bO, bP int32
	var bQ, E, aj, ak, bR, bS, bT, bU, al, am, an, s, ao, bV, ap, aq int32
	var bW, bX, bY, ar, as, F, at, bZ, b0, au, av, G, b1, t, aw, H int32
	var I, ax, b2, b3, b4, ay, az, aA, aB, b5, J, aC, b6, aD, aE, aF int32
	var aG, b7, b8, aH, aI, K, b9, ca, cb, cc, o, u, cd, aJ, ce, cf int32
	var cg, ch, ci, aK, aL, L, cj, v, p, e, ck, cl, cm, N, cn, co int32
	var cp, aM, cq, aN, aO, O, P, aP, aQ, aR, aS, w, Q, aT, aU, R int32
	var S, aV, aW, aX, aY, x, j, cr, cs, ct, cu, aZ, y, a0, T, a1 int32
	var a2, cv, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, cw, cx int32
	var cy, q, r, cz, U, V, z, f, d, g, k, n, cA, bf, bg, l int32
	var bh, cB, cC, bi, cD, cE, bj, cF, cG, bk, cH, cI, bl, bm, bn, bo int32
	var bp, A, cJ, cK, bq, br, cL, cM, cN, cO, cP, cQ, h, bs, W, bt int32
	var bu, cR, cS, cT, cU, bv, X, bw, bx, Y, Z, by, bz, bA, bB, B int32
	var cV, cW, aa, bC, bD, ab, ac, bE, bF, bG, bH, C, cX, cY, D, c int32
	var cZ int64
	_, _, _, _, _ = bP, bT, cb, cf, cs
	i = 0
	bI = m.G0
	b = bI - 272
	m.G0 = b
	if l0 == i {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	switch l1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		q = 11
		r = 4
		goto d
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
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
		c = 9
	}
a:
	m.G0 = b + 272
	return c
s:
	c = 1
	goto a
t:
	c = 2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	c = 0
	goto a
E:
	c = 6
	goto a
e:
	c = 30
	goto a
c:
	k = Fn27955(m, f)
	a = m.M
	n = Fn22113(m, f, k)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf
	if n == bf {
		goto F
	}
	if base.B2i32(k == 0)|(g^1) != 0 {
		goto n
	}
	bg = k & 3
	if 4 <= uint32(k) {
		goto G
	}
	bo = n
H:
	bp = bg
	A = bo
I:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cJ == 43 {
		goto J
	}
K:
	bq = 1
	br = bp - bq
	if br != 0 {
		bp = br
		A = A + bq
		goto I
	}
n:
	if d&64 != 0 {
		goto L
	}
	h = n
	bs = k
M:
	if d&128 != 0 {
		goto N
	}
	bv = base.B2i32(l1 == 5)
	if bv&int32(uint32(d&4096)>>12) != 0 {
		goto O
	}
	if bv&int32(uint32(d&8192)>>13) == 0 {
		D = h
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = 1
	if aa == 0 {
		C = bC
		goto h
	}
	bD = Fn27955(m, aa)
	a = m.M
	if bD == 0 {
		C = bC
		goto h
	}
	ab = aa
	ac = bD - 1
P:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bF = 0
	bG = base.B2i32(bF <= bE)
	if bE < bF {
		C = bG
		goto h
	}
	bH = 1
	if ac != 0 {
		ab = ab + bH
		ac = ac - bH
		goto P
	}
	C = bG
h:
	if C == 0 {
		D = h
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[cX].(func(*base.Module, int32))(m, h)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	goto e
i:
	if z == 0 {
		c = V
		goto a
	}
	f = z
	d = U
	g = i
	goto c
d:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	U = l3
	V = q
	z = cz
	goto i
w:
	q = 12
	r = 8
	goto d
u:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bX == 0 {
		goto Q
	}
	F = 9272416
R:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at != 0 {
		goto S
	}
T:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if int32(uint32(b0&2)>>1) != 0 {
		goto U
	}
	au = 9355702
V:
	if int32(uint32(l3&16384)>>14) != 0 {
		goto W
	}
	av = 9355702
X:
	G = av
Y:
	b1 = 8833270
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto Z
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if aw != 0 {
		goto aa
	}
	aB = t
ab:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	J = base.B2i32(b5 == 0)
o:
	if J != 0 {
		goto ac
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aI != 0 {
		K = aI
		goto p
	}
	if l3&4 != 0 {
		K = 8522692
		goto p
	}
	c = 10
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ap != 0 {
		goto ae
	}
	aq = 17
	if l3&16384 == 0 {
		c = aq
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if bW&4 != 0 {
		f = 9355702
		d = l3
		g = i
		goto c
	}
	c = aq
	goto a
B:
	an = 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		c = an
		goto a
	}
	ao = int32(uint32(l3&64) >> 6)
	if l3&16384 != 0 {
		goto af
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bV != 0 {
		f = s
		d = l3
		g = ao
		goto c
	}
	c = an
	goto a
A:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al != 0 {
		goto ag
	}
	am = 9215187
ah:
	f = am
	d = l3
	g = i
	goto c
z:
	ag = l3 & -65
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if bK&1 != 0 {
		goto ai
	}
	E = 15
	if l3&1 == 0 {
		c = E
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		c = E
		goto a
	}
	ak = Fn21766(m, aj)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if ak == 0 {
		c = E
		goto a
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+28)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = Fn21616(m, b+192, 7, 8433155, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	f = b + 192
	d = ag
	g = i
	goto c
D:
	q = 18
	r = 20
	goto d
y:
	q = 14
	r = 16
	goto d
x:
	q = 13
	r = 12
	goto d
v:
	ad = l3 & -65
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = 10
	if l3&32768 == 0 {
		goto aj
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if bJ&8 == 0 {
		U = ad
		V = af
		z = ae
		goto i
	}
	c = 10
	goto a
aj:
	U = ad
	V = af
	z = ae
	goto i
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah == 0 {
		goto j
	}
	ai = Fn21766(m, ah)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if ai == 0 {
		goto j
	}
	if l3&2 == 0 {
		goto j
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+28)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	if bM == bN {
		c = 15
		goto a
	}
j:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = Fn21616(m, b+192, 7, 8433155, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		f = b + 192
		d = ag
		g = i
		goto c
	}
b:
	return 0
ag:
	am = al
	goto ah
af:
	f = s
	d = l3
	g = ao
	goto c
ae:
	f = ap
	d = l3
	g = i
	goto c
Q:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if int32(uint32(bY&4)>>2) != 0 {
		goto ak
	}
	ar = 9355702
al:
	if int32(uint32(l3&16384)>>14) != 0 {
		goto am
	}
	as = 9355702
an:
	F = as
	goto R
ak:
	ar = 9272416
	goto al
am:
	as = ar
	goto an
S:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bZ != 0 {
		G = 9138219
		goto Y
	}
	goto T
U:
	au = 9138219
	goto V
W:
	av = au
	goto X
Z:
	J = base.B2i32(b1|t == 0)
	goto o
aa:
	H = 8833271
	I = t
	ax = aw
ao:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[125]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[125]))))
	if b2 != b4 {
		goto ap
	}
	ay = 1
	az = I + ay
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aA != 0 {
		H = H + ay
		I = az
		ax = aA
		goto ao
	}
	aB = az
	goto ab
ap:
	J = 0
	goto o
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aD != 0 {
		goto aq
	}
	aE = 9355702
ar:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	if aC != 0 {
		goto as
	}
	aF = 9355702
at:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = Fn21620(m, 8558466, b+160)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if aG == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	c = 0
	goto a
aq:
	aE = aD
	goto ar
as:
	aF = aC
	goto at
au:
	c = 7
	goto a
ad:
	c = 14
	goto a
p:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if b9&1 != 0 {
		goto av
	}
	o = 0
aw:
	u = Fn21766(m, K)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if u != 0 {
		goto ax
	}
	v = o
	p = aH
ay:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ck == 91 {
		goto az
	}
	if l3&128 != 0 {
		goto aA
	}
	if l3&4096 == 0 {
		goto aB
	}
	aN = 1
	if e == 0 {
		w = aN
		goto k
	}
	aO = Fn27955(m, e)
	a = m.M
	if aO == 0 {
		w = aN
		goto k
	}
	O = e
	P = aO - 1
aC:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aQ = 0
	aR = base.B2i32(aQ <= aP)
	if aP < aQ {
		w = aR
		goto k
	}
	aS = 1
	if P != 0 {
		O = O + aS
		P = P - aS
		goto aC
	}
	w = aR
k:
	if w == 0 {
		goto e
	}
aD:
	j = 0
g:
	if l3&32768 != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	cs = Fn21616(m, b+208, 45, 9214029, b+96)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
aG:
	if p != 0 {
		goto aH
	}
	aZ = 9355702
aI:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto aJ
	}
	a0 = 9355702
aK:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T|y|p != 0 {
		goto aL
	}
	a1 = 9355702
aM:
	if T != 0 {
		goto aN
	}
	a2 = 9355702
aO:
	if j == 0 {
		goto aP
	}
	a3 = j
aQ:
	if p != 0 {
		goto aR
	}
	a4 = 9355702
aS:
	if y != 0 {
		goto aT
	}
	a5 = 9355702
aU:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = F
	*(*int32)(unsafe.Add(a, uint32(b+76))) = G
	if v != 0 {
		goto aV
	}
	a9 = 9355702
aW:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = a9
	if v != 0 {
		goto aX
	}
	ba = 9355702
aY:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = ba
	*(*int32)(unsafe.Add(a, uint32(b+60))) = a3
	*(*int32)(unsafe.Add(a, uint32(b+56))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	if a8 != 0 {
		goto aZ
	}
	bb = 9355702
a0:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = bb
	if a7 != 0 {
		goto a1
	}
	bc = 9355702
a2:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bc
	if a6 != 0 {
		goto a3
	}
	bd = 9215187
a4:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 208
	be = Fn21620(m, 8558357, b+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[cx].(func(*base.Module, int32))(m, j)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if be != 0 {
		goto a5
	}
a6:
	c = 7
	goto a
av:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = Fn21616(m, b+264, 7, 8433155, b+144)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	o = b + 264
	goto aw
ax:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if l3&1 == 0 {
		goto q
	}
	if aJ&1 != 0 {
		goto q
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(u)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = Fn21616(m, b+264, 7, 8433155, b+128)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	L = b + 264
r:
	cj = *(*int32)(unsafe.Add(a, uint32(u)+24))
	v = L
	p = cj << 21 >> 31 & aH
	goto ay
q:
	if aJ&1 == 0 {
		L = o
		goto r
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(u)+28)))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	if ch != ci {
		goto a7
	}
	aK = 0
a8:
	if l3&2 != 0 {
		goto a9
	}
	aL = o
ba:
	L = aL
	goto r
a7:
	aK = o
	goto a8
a9:
	aL = aK
	goto ba
a5:
	*(*int32)(unsafe.Add(a, uint32(l2))) = be
	c = 0
	goto a
aB:
	Q = 0
	if l3&8192 == Q {
		j = Q
		goto g
	}
	aT = 1
	if e == 0 {
		x = aT
		goto l
	}
	aU = Fn27955(m, e)
	a = m.M
	if aU == 0 {
		x = aT
		goto l
	}
	R = e
	S = aU - 1
bb:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aW = 0
	aX = base.B2i32(aW <= aV)
	if aV < aW {
		x = aX
		goto l
	}
	aY = 1
	if S != 0 {
		R = R + aY
		S = S - aY
		goto bb
	}
	x = aX
l:
	if x != 0 {
		goto e
	}
	j = Q
	goto g
az:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cl == 0 {
		goto aD
	}
	cm = Fn27955(m, e)
	a = m.M
	N = b + 192
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm - 1
	cn = Fn22104(m, b+192, 9005487, b+112)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if cn != 0 {
		goto a6
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+192)))
	j = cp
	goto g
aA:
	aM = Fn21475(m, e, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if aM != 0 {
		j = aM
		goto g
	}
	c = 7
	goto a
bc:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(cu)
	goto aG
aE:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if cr&8 != 0 {
		goto bc
	}
	goto aF
aH:
	aZ = 9156674
	goto aI
aJ:
	a0 = 9158226
	goto aK
aL:
	a1 = 9136402
	goto aM
aN:
	a2 = T
	goto aO
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = cv
	goto aQ
aR:
	a4 = p
	goto aS
aT:
	a5 = y
	goto aU
aV:
	a9 = v
	goto aW
aX:
	ba = 9158226
	goto aY
aZ:
	bb = a8
	goto a0
a1:
	bc = a7
	goto a2
a3:
	bd = a6
	goto a4
F:
	c = 7
	goto a
G:
	l = n
	bh = k & -4
bd:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cB == 43 {
		goto be
	}
bf:
	bi = l + 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cD == 43 {
		goto bg
	}
bh:
	bj = l + 2
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cF == 43 {
		goto bi
	}
bj:
	bk = l + 3
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if cH == 43 {
		goto bk
	}
bl:
	bl = 4
	bm = l + bl
	bn = bh - bl
	if bn != 0 {
		l = bm
		bh = bn
		goto bd
	}
	if bg == 0 {
		goto n
	}
	bo = bm
	goto H
be:
	cC = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cC)
	goto bf
bg:
	cE = 32
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(cE)
	goto bh
bi:
	cG = 32
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(cG)
	goto bj
bk:
	cI = 32
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(cI)
	goto bl
J:
	cK = 32
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cK)
	goto K
L:
	cL = Fn21476(m, n, k, b+208, b+264, 3)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[cN].(func(*base.Module, int32))(m, n)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	if cL != 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	h = cQ
	bs = cP
	goto M
N:
	W = b + 208
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	if l1 == 8 {
		goto bm
	}
	bt = 2
bn:
	bu = Fn21951(m, b+208, h, bs, 1, bt)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[cS].(func(*base.Module, int32))(m, h)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	if bu != 0 {
		c = bu
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+208)))
	D = cU
	goto f
bm:
	bt = 4
	goto bn
O:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = 1
	if X == 0 {
		B = bw
		goto m
	}
	bx = Fn27955(m, X)
	a = m.M
	if bx == 0 {
		B = bw
		goto m
	}
	Y = X
	Z = bx - 1
bo:
	by = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	bz = 0
	bA = base.B2i32(bz <= by)
	if by < bz {
		B = bA
		goto m
	}
	bB = 1
	if Z != 0 {
		Y = Y + bB
		Z = Z - bB
		goto bo
	}
	B = bA
m:
	if B != 0 {
		D = h
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[cV].(func(*base.Module, int32))(m, h)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn22109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, bc, d, ad, aG, C, aH, ae, D, p, q, y, aI, aJ, E, aK int32
	var af, ag, ah, ai, F, aj, aL, bd, G, be, aM, c, ak, j, e, aN int32
	var aO, g, f, bf, al, H, aP, bg, am, I, aQ, bh, an, J, aR, bi int32
	var aS, ao, ap, aT, K, z, bj, aq, L, bk, ar, N, bl, as, O, bm int32
	var aU, at, aV, P, Q, r, s, t, bn, aW, aX, h, i, k, A, bo int32
	var au, aY, av, aZ, u, v, R, S, T, a0, U, a1, V, aw, ax, W int32
	var ay, az, a2, bp, l, X, w, B, bq, n, x, aA, a3, aB, Y, Z int32
	var aa, a4, a5, br, ab, a6, bs, a7, bt, a8, bu, aC, aD, aE, a9, ac int32
	var bv, bw, aF, ba, b int32
	var bb, bx, by int64
	o = 0
	bc = m.G0
	d = bc - 16
	m.G0 = d
	switch l0 - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		b = -1
	}
a:
	m.G0 = d + 16
	return b
r:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 0 {
		b = G
		goto a
	}
	if G == 58 {
		goto s
	}
	aM = l1
t:
	c = aM
	ak = G
	j = o
	e = o
u:
	aN = 255
	aO = ak & aN
	g = j + d
	if uint32((ak-48)&aN) < 10 {
		goto k
	}
	f = 0
	switch aO - 46 {
	case 0:
		h = f
		i = c
		k = e
		goto b
	default:
		b = f
		goto a
	case 12:
		goto v
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto k
	}
q:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aG == ad {
		b = ad
		goto a
	}
	C = aG
	aH = o
	ae = l1 + 1
	D = o
	p = d
	q = o
w:
	if uint32((C-48)&255) <= 9 {
		goto x
	}
	af = 0
	if C&255 != 46 {
		b = af
		goto a
	}
	if D == 0 {
		b = af
		goto a
	}
	if q == 4 {
		b = af
		goto a
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(ag)
	ah = ag
	ai = p + 1
	F = q
	aj = ag
l:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aL != 0 {
		C = aL
		aH = ah
		ae = ae + 1
		D = aj
		p = ai
		q = F
		goto w
	}
	if F < 4 {
		b = 0
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd
	b = 1
	goto a
x:
	y = 0
	aI = aH & 255
	if base.B2i32(aI == y)&base.B2i32(D != y) != 0 {
		b = y
		goto a
	}
	aJ = 255
	E = aI*10 + C&aJ - 48
	if uint32(aJ) < uint32(E) {
		b = y
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(E)
	if D != 0 {
		ah = E
		ai = p
		F = q
		aj = 1
		goto l
	}
	if 3 < q {
		b = y
		goto a
	}
	aK = 1
	ah = E
	ai = p
	F = q + aK
	aj = aK
	goto l
g:
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = by
	b = 1
	goto a
d:
	b = 0
	goto a
s:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if be != 58 {
		goto d
	}
	aM = l1 + 1
	goto t
h:
	if x != 0 {
		goto y
	}
	if n == 16 {
		goto g
	}
	goto d
z:
	n = j
	x = j + d
	goto h
e:
	if 14 < uint32(j) {
		goto d
	}
	bq = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(w)
	n = j + 2
	x = B
	goto h
i:
	w = X
	B = g
	goto e
b:
	if 12 < uint32(j) {
		b = h
		goto a
	}
	A = 0
	bo = m.G0
	au = bo - 16
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(A)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aY == A {
		l = A
		goto c
	}
	av = i + 1
	aZ = A
	u = A
	v = au + 12
	R = o
	S = aY
A:
	if uint32((S-48)&255) <= 9 {
		goto B
	}
	V = 0
	if R == V {
		l = V
		goto c
	}
	if S != 46 {
		l = V
		goto c
	}
	if u == 4 {
		l = V
		goto c
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(aw)
	ax = aw
	W = u
	ay = v + 1
	az = aw
m:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if a2 != 0 {
		av = av + 1
		aZ = ax
		u = W
		v = ay
		R = az
		S = a2
		goto A
	}
	if W < 4 {
		l = 0
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	l = 1
c:
	if l == 0 {
		b = h
		goto a
	}
	n = j + 4
	x = k
	goto h
C:
	if aV != 46 {
		b = f
		goto a
	}
	h = f
	i = z
	k = g
	goto b
f:
	if 14 < uint32(j) {
		goto d
	}
	bn = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(r)
	aW = j + 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX != 0 {
		c = s
		ak = aX
		j = aW
		e = t
		goto u
	}
	n = aW
	x = t
	goto h
v:
	if e != 0 {
		b = f
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if K == 0 {
		goto z
	}
	z = c + 1
	if uint32((K-48)&255) < 10 {
		goto n
	}
	switch K&255 - 46 {
	case 0:
		h = f
		i = z
		k = g
		goto b
	default:
		b = f
		goto a
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto n
	}
k:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[126]))))
	al = bf & 15
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if H == 0 {
		w = al
		B = e
		goto e
	}
	if uint32((H-48)&255) < 10 {
		goto D
	}
	aP = 0
	switch H&255 - 46 {
	case 0:
		h = aP
		i = c
		k = e
		goto b
	default:
		b = aP
		goto a
	case 12:
		r = al
		s = c + 2
		t = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
D:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[126]))))
	am = bg&15 | al<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if I == 0 {
		w = am
		B = e
		goto e
	}
	if uint32((I-48)&255) < 10 {
		goto E
	}
	aQ = 0
	switch I&255 - 46 {
	case 0:
		h = aQ
		i = c
		k = e
		goto b
	default:
		b = aQ
		goto a
	case 12:
		r = am
		s = c + 3
		t = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
E:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[126]))))
	an = bh&15 | am<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if J == 0 {
		w = an
		B = e
		goto e
	}
	if uint32((J-48)&255) < 10 {
		goto F
	}
	aR = 0
	switch J&255 - 46 {
	case 0:
		h = aR
		i = c
		k = e
		goto b
	default:
		b = aR
		goto a
	case 12:
		r = an
		s = c + 4
		t = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
F:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[126]))))
	aS = bi&15 | an<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao == 0 {
		w = aS
		B = e
		goto e
	}
	ap = 0
	if uint32((ao-48)&255) < 10 {
		b = ap
		goto a
	}
	aT = ao & 255
	if aT == 58 {
		goto G
	}
	if aT == 46 {
		h = ap
		i = c
		k = e
		goto b
	}
	b = ap
	goto a
G:
	r = aS
	s = c + 5
	t = e
	goto f
n:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[126]))))
	aq = bj & 15
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if L == 0 {
		X = aq
		goto i
	}
	if uint32((L-48)&255) < 10 {
		goto o
	}
	switch L&255 - 46 {
	case 0:
		h = f
		i = z
		k = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto H
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto o
	}
j:
	r = P
	s = Q
	t = g
	goto f
H:
	P = aq
	Q = c + 3
	goto j
o:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[126]))))
	ar = bk&15 | aq<<4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if N == 0 {
		X = ar
		goto i
	}
	if uint32((N-48)&255) < 10 {
		goto I
	}
	switch N&255 - 46 {
	case 0:
		h = f
		i = z
		k = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto J
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[126]))))
	as = bl&15 | ar<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O == 0 {
		X = as
		goto i
	}
	if uint32((O-48)&255) < 10 {
		goto p
	}
	switch O&255 - 46 {
	case 0:
		h = f
		i = z
		k = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto K
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto p
	}
J:
	P = ar
	Q = c + 4
	goto j
p:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[126]))))
	aU = bm&15 | as<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if at == 0 {
		X = aU
		goto i
	}
	if uint32((at-48)&255) < 10 {
		b = f
		goto a
	}
	aV = at & 255
	if aV != 58 {
		goto C
	}
	P = aU
	Q = c + 6
	goto j
K:
	P = as
	Q = c + 5
	goto j
B:
	T = 0
	a0 = aZ & 255
	if R&base.B2i32(a0 == T) != 0 {
		l = T
		goto c
	}
	U = S + a0*10 - 48
	if 255 < uint32(U) {
		l = T
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(U)
	if R != 0 {
		ax = U
		W = u
		ay = v
		az = 1
		goto m
	}
	if 3 < u {
		l = T
		goto c
	}
	a1 = 1
	ax = U
	W = u + a1
	ay = v
	az = a1
	goto m
y:
	if n == 16 {
		goto d
	}
	aA = n + d - x
	if aA <= 0 {
		goto g
	}
	a3 = aA & 3
	aB = n + d
	if uint32(x-aB) <= 4294967292 {
		goto L
	}
	aD = 1
M:
	aE = d - aD + 16
	a9 = a3
	ac = aB - aD
N:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bv)
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bw)
	aF = 1
	ba = a9 - aF
	if ba != 0 {
		aE = aE - aF
		a9 = ba
		ac = ac - aF
		goto N
	}
	goto g
L:
	Y = -1
O:
	Z = Y + d
	aa = Y + (aB - 4)
	a4 = 4
	a5 = aa + a4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(Z+16))) = uint8(br)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(ab)
	a6 = aa + 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(Z+15))) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(ab)
	a7 = aa + 2
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(Z+14))) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(ab)
	a8 = aa + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(Z+13))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(ab)
	aC = Y - a4
	if aA&2147483644+aC != -1 {
		Y = aC
		goto O
	}
	if a3 == 0 {
		goto g
	}
	aD = 0 - aC
	goto M
}
func Fn23543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, eH, J, eI, K, aS, L, t, eJ, eK, b, d, e, eL, N, c int32
	var eM, f, ak, O, P, bX, Q, eN, aT, eO, bY, bZ, b0, i, R, b1 int32
	var u, eP, eQ, al, b2, eR, b3, aU, aV, eS, b4, b5, v, eT, b6, aW int32
	var aX, eU, b7, b8, aY, S, w, eV, aZ, a0, b9, eW, eX, eY, ca, x int32
	var eZ, a1, y, e0, e1, e2, e3, e4, cb, e5, e6, e7, e8, z, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, a2, fi, fj, fk, fl, fm, am, cc, fn int32
	var cd, a3, a4, fo, ce, cf, fp, fq, cg, fr, ch, ci, a5, a6, fs, ft int32
	var fu, cj, ck, an, a7, cl, cm, ao, fv, ap, T, a8, fw, fx, g, U int32
	var a9, ba, fy, aq, cn, co, ar, cp, cq, as, cr, cs, ct, bb, cu, bc int32
	var fz, p, cv, V, cw, fA, cx, bd, be, cy, cz, fB, bf, bg, cA, cB int32
	var fC, bh, fD, fE, cC, cD, cE, cF, A, cG, at, cH, au, av, aw, cI int32
	var j, ax, W, B, bi, ay, cJ, cK, cL, cM, cN, s, C, bj, az, aA int32
	var fF, X, aB, fG, cO, fH, cP, Y, aC, cQ, bk, cR, cS, fI, aD, cT int32
	var cU, cV, bl, bm, bn, fJ, aE, cW, cX, fK, o, k, cY, fL, cZ, c0 int32
	var bo, fM, c1, bp, c2, Z, aa, fN, ab, c3, bq, br, ac, bs, c4, fO int32
	var fP, D, c5, fQ, c6, c7, fR, aF, bt, c8, c9, bu, da, aG, db, bv int32
	var aH, ad, ae, dc, fS, fT, dd, de, df, E, dg, fU, dh, di, fV, aI int32
	var bw, dj, af, dk, dl, aJ, fW, bx, by, dm, dn, bz, do, dp, dq, fX int32
	var h, aK, F, bA, dr, bB, bC, ds, fY, bD, dt, du, dv, dw, dx, dy int32
	var l, n, dz, fZ, dA, f0, dB, f1, dC, f2, dD, f3, dE, f4, dF, f5 int32
	var dG, f6, aL, dH, f7, f8, f9, ga, dI, aM, aN, dJ, dK, dL, bE, dM int32
	var gb, bF, dN, gc, gd, G, dO, dP, ge, dQ, dR, gf, dS, dT, gg, dU int32
	var dV, gh, dW, aO, dX, dY, dZ, d0, d1, d2, bG, d3, gi, d4, bH, d5 int32
	var d6, d7, d8, ag, bI, d9, ah, ai, bJ, ea, eb, ec, H, ed, ee, ef int32
	var bK, eg, bL, bM, gj, eh, ei, ej, ek, el, em, aP, q, r, en, gk int32
	var eo, gl, ep, gm, eq, gn, er, gp, es, gq, et, gr, aQ, gs, eu, ev int32
	var gt, bN, gu, ew, bO, gv, aR, ex, ey, ez, gw, eA, gx, gy, bP, bQ int32
	var bR, eB, eC, bS, gz, bT, eD, eE, gA, gB, gC, gD, gE, eF, gF, gG int32
	var gH, I, gI, bU, gJ, eG, gK, gL, gM, gN, gO, bV, gP, gQ, gR, gS int32
	var gT, bW int64
	_, _ = fG, fN
	aj = 0
	eH = m.G0
	J = eH - 96
	m.G0 = J
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eI == aj {
		goto o
	}
	K = J + 8
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 20
	L = J + 68
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(L))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = aS
	t = Fn23542(m, l0, K, l2)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eK {
		goto p
	}
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t + 60
	eL = m.G0
	N = eL - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	c = N + 12
	eM = m.G0
	f = eM - 144
	m.G0 = f
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	P = (ak ^ O) & 128
	bX = ak | O
	if bX&112 != 0 {
		goto I
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if e9 != 0 {
		goto h
	}
	if ak&112 != 0 {
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	if fa != 1 {
		goto h
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if fb != 0 {
		goto i
	}
	if O&112 != 0 {
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)))
	if fc != 1 {
		goto i
	}
	fd = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(fd)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fe | 8
b:
	m.G0 = f + 144
	I = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if I != 0 {
		goto J
	}
K:
	m.G0 = N + 16
	eG = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if eG == 0 {
		goto q
	}
	if eG&32 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
q:
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gK {
		goto p
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gL == 1 {
		goto L
	}
M:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bV)
	Fn23548(m, l0, t, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
p:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if gQ == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn25407(m, gR)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
o:
	m.G0 = J + 96
	return
a:
	return
I:
	if bX&48 != 0 {
		goto N
	}
	if O&64 != 0 {
		goto O
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(P)
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5 - e6 + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 | 1024
	Fn23877(m, b, e, f+12, c)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
N:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q&16 != 0 {
		goto P
	}
	if d == 0 {
		i = b
		R = Q
		goto j
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aT&16 != 0 {
		goto Q
	}
	bY = Q & 32
	if bY != 0 {
		goto R
	}
	bZ = aT
S:
	if bY != 0 {
		goto T
	}
	b0 = d
U:
	i = b0
	R = bZ
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if b1 <= u {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(R)
	v = b + 9
	if u <= 49 {
		goto W
	}
	b6 = u
X:
	aW = v
	aX = i + 9
Y:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(eU)
	b7 = 1
	b8 = aW + b7
	if uint32(b8) < uint32(v+b6) {
		aW = b8
		aX = aX + b7
		goto Y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 49 < aY {
		y = aY
		goto c
	}
	S = aY
Z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[127]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w <= S {
		goto e
	}
	if S <= 0 {
		goto aa
	}
	aZ = 1
	a0 = w + v - aZ
	b9 = S - w + aZ
	if b9 != aZ {
		goto ab
	}
ac:
	if uint32(a0) < uint32(v) {
		goto ad
	}
	ca = b + 8
	x = w
ae:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(x+ca))))
	if eZ != 0 {
		y = x
		goto c
	}
	if x == 1 {
		y = x
		goto c
	}
	a1 = x - 1
	if uint32(v) <= uint32(ca+a1) {
		x = a1
		goto ae
	}
	y = a1
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	e1 = e0&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(e1)
	goto b
P:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eN | 1073741952
	i = b
	R = Q
	goto j
Q:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eO | 1073741952
	i = d
	R = aT
	goto j
R:
	bZ = Q
	goto S
T:
	b0 = b
	goto U
V:
	if b == i {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	eP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(eQ)
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al < 2 {
		goto e
	}
	b2 = 10
	if uint32(al) <= 49 {
		goto af
	}
	b3 = al
ag:
	aU = i + b2
	aV = b + b2
ah:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(eS)
	b4 = 1
	b5 = aU + b4
	if uint32(b5) < uint32(b3+(i+9)) {
		aU = b5
		aV = aV + b4
		goto ah
	}
	goto e
af:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[127]))))
	b3 = eR
	goto ag
W:
	if u == 0 {
		S = u
		goto Z
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[127]))))
	b6 = eT
	goto X
aa:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eV)
	y = 1
	goto c
ab:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	eX = *(*int32)(unsafe.Add(a, uint32(b9<<2)+uint32(_consts[128])))
	eY = base.I32_rem_u_s(eW, eX)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(eY)
	goto ac
ad:
	y = w
	goto c
O:
	if ak&64 == 0 {
		e3 = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(e3)
		*(*int64)(unsafe.Add(a, uint32(b))) = 1
		e4 = P | 64
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(e4)
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 | 128
	goto b
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if fi != 0 {
		goto k
	}
	if O&112 != 0 {
		goto k
	}
	if a2 != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b == b {
		goto r
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fl)
	gT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gT
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(fm)
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am < 2 {
		goto r
	}
	cc = b + 10
	if uint32(am) <= 49 {
		goto ai
	}
	cd = am
aj:
	a3 = cc
	a4 = cc
ak:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(fo)
	ce = 1
	cf = a3 + ce
	if uint32(cf) < uint32(cd+(b+9)) {
		a3 = cf
		a4 = a4 + ce
		goto ak
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fk - fj
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(P)
	Fn23877(m, b, e, f+12, c)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b
i:
	ff = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ff)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = P | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(c))) = fg | 2
	goto b
k:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = a2 + fq - (cg + fr)
	if 48 < z {
		goto al
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[129]))))
	if 47 <= z {
		a5 = ci
		goto s
	}
	cj = cg
	ck = ci
	an = a2
	a7 = aj
	cl = f + 96
am:
	cm = cj + z
	if an < cm {
		goto an
	}
	ao = an
ao:
	if ao <= 49 {
		goto ap
	}
	ap = ao
aq:
	T = ap + 2
	if uint32(T) < 73 {
		goto ar
	}
	a8 = Fn25405(m, ap+3)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if a8 == 0 {
		goto as
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)))
	g = a8
	U = fx
	a9 = a8
at:
	ba = g + T - 1
	if U <= 49 {
		goto au
	}
	aq = U
av:
	cn = 10
	co = aq + 9
	if cn <= co {
		goto aw
	}
	ar = co
ax:
	cp = T + ar - aq + g
	cq = aq - ar + 10
	if cq != 0 {
		goto ay
	}
az:
	as = cp - 11
aA:
	if uint32(as) < uint32(g) {
		goto t
	}
	cr = 1
	cs = as - cr
	ct = g - cr
	if uint32(cs) < uint32(ct) {
		goto aB
	}
	bb = ct
aC:
	cu = as - bb
	if cu == 0 {
		goto t
	}
	base.MemoryFill(m, bb+1, int32(0), cu)
t:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= 49 {
		goto aD
	}
	p = bc
aE:
	cv = p + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+cv))))
	cw = V * 10
	if 2 <= uint32(p) {
		goto aF
	}
	cx = cw
aG:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 10 <= uint32(bd) {
		goto aH
	}
	bf = ch
aI:
	if 10 <= uint32(V) {
		goto aJ
	}
	bh = bf
aK:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(V) <= uint32(bd) {
		cD = bh
		cE = T
		goto aL
	}
	cC = 1
	cD = bh - cC
	cE = ap + cC
aL:
	cF = d + 9
	A = cE
	cG = T
	at = cD
	cH = ba
	au = ck + cl - 1
	av = aj
	aw = aj
aM:
	cI = A - p
	j = g + cI
	ax = cG
	W = 0
	B = cH
aN:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(B) <= uint32(g) {
		s = ax
		C = B
		bj = bi
		goto u
	}
	if bi != 0 {
		s = ax
		C = B
		bj = bi
		goto u
	}
	ay = B - 1
	cJ = ax
aO:
	cK = 1
	cL = ay - cK
	cM = cJ - cK
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32(ay) <= uint32(g) {
		goto aP
	}
	if cN == 0 {
		ay = cL
		cJ = cM
		goto aO
	}
aP:
	s = cM
	C = cL + 1
	bj = cN
u:
	if s < A {
		Y = s
		aC = W
		goto l
	}
	if A != s {
		cZ = base.B2i32(1 < uint32(p)) + V
		goto v
	}
	az = cv
	aA = C
aQ:
	if 9 <= az {
		goto aR
	}
	X = 0
aS:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	fG = base.B2i32(X != aB)
	if X != aB {
		goto w
	}
	if aA == g {
		goto w
	}
	cO = 1
	az = az - cO
	aA = aA - cO
	goto aQ
ai:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[127]))))
	cd = fn
	goto aj
m:
	if a7 == 0 {
		goto b
	}
	Fn25407(m, a7)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto b
aT:
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gG | 16
	goto b
s:
	a6 = Fn25405(m, a5)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if a6 == 0 {
		goto aT
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)))
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = fu
	ck = a5
	an = ft
	a7 = a6
	cl = a6
	goto am
al:
	a5 = z + 1
	goto s
as:
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gF | 16
	goto m
an:
	ao = cm - 1
	goto ao
ap:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[127]))))
	ap = fv
	goto aq
ar:
	g = f + 16
	U = an
	a9 = 0
	goto at
au:
	if U == 0 {
		as = ba
		goto aA
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[127]))))
	aq = fy
	goto av
aw:
	ar = cn
	goto ax
ay:
	base.MemoryCopy(m, cp-10, ar+b-1, cq)
	goto az
aB:
	bb = cs
	goto aC
aD:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[127]))))
	p = fz
	goto aE
aF:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(d+p)+7)))
	cx = fA + (cw | base.B2i32(p != 2))
	goto aG
aH:
	be = 23915128
	cy = ch
aU:
	cz = cy - 1
	fB = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(fB) <= uint32(bd) {
		be = be + 4
		cy = cz
		goto aU
	}
	bf = cz
	goto aI
aJ:
	bg = 23915128
	cA = bf
aV:
	cB = cA + 1
	fC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(fC) <= uint32(V) {
		bg = bg + 4
		cA = cB
		goto aV
	}
	bh = cB
	goto aK
x:
	eF = 1
	A = A - eF
	cG = Y
	at = at - eF
	cH = C
	au = bl
	av = bm
	aw = bn
	goto aM
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	fX = P & 128
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fX)
	h = f + 12
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	F = k - aK
	if F <= 0 {
		goto aX
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f9 + F
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ga | 2048
	dI = 1
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM <= dI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	if aK < 0 {
		goto f
	}
	aN = dI
aZ:
	if F == 1 {
		ag = o
		bI = aN
		d9 = 0
		goto a0
	}
	dJ = k + (aK ^ -1)
	dK = 3
	dL = dJ & dK
	if uint32(dK) <= uint32(F-2) {
		goto a1
	}
	d0 = o
	d1 = aN
a2:
	d2 = dL
	bG = d0
	d3 = d1
a3:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if gi != 0 {
		goto a4
	}
	bH = d3
a5:
	d5 = 1
	d6 = d2 - d5
	if d6 != 0 {
		d2 = d6
		bG = bG + d5
		d3 = bH
		goto a3
	}
	d7 = bH
a6:
	d8 = F - 1
	ag = o + d8
	bI = d7
	d9 = d8
a0:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ai = F - d9
	bJ = ai - 1
	if bJ == 0 {
		goto a7
	}
	ev = bJ << 2
	gt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[130])))
	bN = int32(uint32(gt*int32(uint32(ah)>>(uint(bJ)%32))) >> 17)
	gu = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[128])))
	if bN*gu != ah {
		goto a8
	}
	ew = bI
a9:
	bO = int32(uint32(bN*6554) >> 16)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bO*-10+bN)+uint32(_consts[131]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = ew + gv
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	ex = 1 - ai
	if aR-ex <= 0 {
		goto d
	}
	ey = 1
	ez = 2
	gw = *(*int32)(unsafe.Add(a, uint32(ex<<(uint(ez)%32))+uint32(_consts[128])))
	eA = ai << (uint(ez) % 32)
	gx = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[128])))
	gy = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[130])))
	bP = ag + ey
	bQ = b + 9
	bR = aR - ey
	eB = bO
ba:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	bS = int32(uint32(int32(uint32(eC)>>(uint(ai)%32))*gy) >> 17)
	gz = (eC-bS*gx)*gw + eB
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(gz)
	if bR <= 0 {
		goto d
	}
	bT = 1
	eD = bQ + bT
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(bS)
	eE = bR - bT
	if 0 < ai+eE {
		bP = bP + bT
		bQ = eD
		bR = eE
		eB = bS
		goto ba
	}
d:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	if gB == 0 {
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gC | 32
g:
	Fn23877(m, b, e, f+12, c)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if a9 == 0 {
		goto m
	}
	Fn25407(m, a9)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto m
z:
	goto aW
v:
	c0 = s - cI
	bo = 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(C-bo))))
	c1 = base.I32_div_u_s(fM+bj*10, cZ)
	if uint32(c1) <= uint32(bo) {
		goto bb
	}
	bp = c1
bc:
	c2 = 0 - bp
	Z = p + j
	aa = c0 + j
	fN = base.B2i32(uint32(aa) < uint32(Z))
	if uint32(aa) < uint32(Z) {
		goto bd
	}
	ab = aa
be:
	c3 = 0
	if uint32(aa) < uint32(Z) {
		goto bf
	}
	bq = Z
bg:
	if uint32(j) < uint32(bq) {
		goto bh
	}
	da = cF
	aG = j
	db = j
	bv = c3
bi:
	if uint32(aG) < uint32(ab) {
		goto bj
	}
	dj = aG
	af = bv
bk:
	if af != 0 {
		goto bl
	}
n:
	ax = s
	W = bp + W
	B = C
	goto aN
l:
	cQ = aC & 255
	if aw != 0 {
		goto A
	}
	if cQ != 0 {
		goto A
	}
	bl = au
	bm = av
	bn = 0
bm:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fJ != 0 {
		goto B
	}
	if Y != 1 {
		goto B
	}
	if at <= fD-fE {
		aE = bl
		cW = bm
		cX = bn
		goto C
	}
	goto x
bn:
	if uint32(aB) < uint32(X) {
		goto bo
	}
	if X != aB {
		cZ = cx
		goto v
	}
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fH)
	cP = 1
	Y = cP
	aC = W + cP
	goto l
aR:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(az+d))))
	X = fF
	goto aS
w:
	goto bn
bo:
	Y = A
	aC = W
	goto l
C:
	if cX == 0 {
		goto bp
	}
	o = aE + 1
	k = cW
bq:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cY
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(fL == cY)&base.B2i32(Y < 2) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(aC)
	if aw == 0 {
		goto br
	}
	aD = av + 1
bs:
	cT = 1
	cU = au - cT
	cV = aw + cT
	if z < aD {
		aE = cU
		cW = aD
		cX = cV
		goto C
	}
	bl = cU
	bm = aD
	bn = cV
	goto bm
br:
	bk = 23915124
	cR = av
bt:
	cS = cR + 1
	fI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(fI) <= uint32(cQ) {
		bk = bk + 4
		cR = cS
		goto bt
	}
	aD = cS
	goto bs
B:
	goto x
bp:
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(fK)
	o = aE
	k = 1
	goto bq
bb:
	bp = bo
	goto bc
bd:
	ab = Z
	goto be
bf:
	bq = aa
	goto bg
bh:
	br = cF
	ac = j
	bs = j
	c4 = c3
bu:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	D = c4 + fO + c2*fP
	if uint32(D) <= 9 {
		goto bv
	}
	if 0 <= D {
		goto bw
	}
	c6 = D + 100
	c7 = int32(uint32(int32(uint32(c6)>>1)*26215) >> 17)
	fR = c7*246 + c6
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fR)
	aF = c7 - 10
D:
	bt = 1
	c8 = br + bt
	c9 = bs + bt
	bu = ac + bt
	if uint32(bu) < uint32(bq) {
		br = c8
		ac = bu
		bs = c9
		c4 = aF
		goto bu
	}
	da = c8
	aG = bu
	db = c9
	bv = aF
	goto bi
bv:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(D)
	aF = 0
	goto D
bw:
	c5 = int32(uint32(int32(uint32(D)>>1)*26215) >> 17)
	fQ = c5*246 + D
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fQ)
	aF = c5
	goto D
bj:
	aH = da
	ad = aG
	ae = db
	dc = bv
bx:
	if uint32(ae) < uint32(j+c0) {
		goto by
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dd = aH + 1
	de = ae
	df = c2 * fT
bz:
	E = dc + df
	if uint32(E) <= 9 {
		goto bA
	}
	if 0 <= E {
		goto bB
	}
	dh = E + 100
	di = int32(uint32(int32(uint32(dh)>>1)*26215) >> 17)
	fV = di*246 + dh
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(fV)
	aI = di - 10
E:
	bw = ad + 1
	if uint32(bw) < uint32(ab) {
		aH = dd
		ad = bw
		ae = de
		dc = aI
		goto bx
	}
	dj = bw
	af = aI
	goto bk
by:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	dd = aH
	de = ae + 1
	df = fS
	goto bz
bA:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(E)
	aI = 0
	goto E
bB:
	dg = int32(uint32(int32(uint32(E)>>1)*26215) >> 17)
	fU = dg*246 + E
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(fU)
	aI = dg
	goto E
bC:
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(af)
	goto n
bl:
	if 0 < af {
		goto bC
	}
	dk = 1
	if uint32(j) < uint32(ab) {
		goto bD
	}
	do = dk
	dp = j
bE:
	dq = do + (af ^ -1)
	if dq == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(dq)
	goto n
bD:
	dl = dk
	aJ = j
bF:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bx = 9
	by = dl - fW + bx
	dm = base.B2i32(bx < by)
	if bx < by {
		goto bG
	}
	dn = by
bH:
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dn)
	bz = aJ + 1
	if uint32(bz) < uint32(ab) {
		dl = dm
		aJ = bz
		goto bF
	}
	do = dm
	dp = bz
	goto bE
bG:
	dn = 0
	goto bH
aX:
	bA = b + 9
	if o != bA {
		goto bI
	}
bJ:
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f7 == 0 {
		goto g
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f8 | 2080
	goto g
bI:
	if k <= 0 {
		goto F
	}
	dr = k & 7
	if dr == 0 {
		goto bK
	}
	bB = o
	bC = bA
	ds = dr
bL:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(fY)
	bD = 1
	dt = bB + bD
	du = bC + bD
	dv = ds - bD
	if dv != 0 {
		bB = dt
		bC = du
		ds = dv
		goto bL
	}
	dw = dt
	dx = du
	dy = k & -8
bM:
	if uint32(k) < 8 {
		goto F
	}
	l = dw
	n = dx
	dz = dy + 8
bN:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(fZ)
	dA = 1
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dA))))
	*(*uint8)(unsafe.Add(a, uint32(n+dA))) = uint8(f0)
	dB = 2
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dB))))
	*(*uint8)(unsafe.Add(a, uint32(n+dB))) = uint8(f1)
	dC = 3
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dC))))
	*(*uint8)(unsafe.Add(a, uint32(n+dC))) = uint8(f2)
	dD = 4
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dD))))
	*(*uint8)(unsafe.Add(a, uint32(n+dD))) = uint8(f3)
	dE = 5
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dE))))
	*(*uint8)(unsafe.Add(a, uint32(n+dE))) = uint8(f4)
	dF = 6
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dF))))
	*(*uint8)(unsafe.Add(a, uint32(n+dF))) = uint8(f5)
	dG = 7
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dG))))
	*(*uint8)(unsafe.Add(a, uint32(n+dG))) = uint8(f6)
	aL = 8
	dH = dz - aL
	if aL < dH {
		l = l + aL
		n = n + aL
		dz = dH
		goto bN
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	goto bJ
bK:
	dw = o
	dx = bA
	dy = k
	goto bM
a1:
	G = o
	dO = aN
	dP = dJ & -4
bO:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ge != 0 {
		goto bP
	}
	dR = dO
bQ:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if gf != 0 {
		goto bR
	}
	dT = dR
bS:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	if gg != 0 {
		goto bT
	}
	dV = dT
bU:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	if gh != 0 {
		goto bV
	}
	aO = dV
bW:
	dX = 4
	dY = G + dX
	dZ = dP - dX
	if dZ != 0 {
		G = dY
		dO = aO
		dP = dZ
		goto bO
	}
	if dL == 0 {
		d7 = aO
		goto a6
	}
	d0 = dY
	d1 = aO
	goto a2
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(gd)
	goto g
f:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gc | 32
	goto G
bX:
	if aM == 1 {
		goto f
	}
	if 0 < k {
		goto bY
	}
bZ:
	if aM == 0 {
		goto G
	}
	goto f
aY:
	if aK < 0 {
		goto bX
	}
	aN = aM
	goto aZ
bY:
	bE = o
	dM = k + 1
b0:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if gb != 0 {
		goto b1
	}
	bF = 1
	dN = dM - bF
	if bF < dN {
		bE = bE + bF
		dM = dN
		goto b0
	}
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto f
bP:
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ
	dR = dQ
	goto bQ
bR:
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	dT = dS
	goto bS
bT:
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dU
	dV = dU
	goto bU
bV:
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	aO = dW
	goto bW
a4:
	d4 = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = d4
	bH = d4
	goto a5
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(gA)
	goto d
a7:
	if 5 <= uint32(ah) {
		goto b2
	}
	if ah == 0 {
		goto b3
	}
	ec = 3
b4:
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
b3:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ed = b + 9
	ee = H & 7
	if ee == 0 {
		goto b5
	}
	ef = ag
	bK = ed
	eg = ee
b6:
	bL = 1
	bM = ef + bL
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(gj)
	eh = bK + bL
	ei = eg - bL
	if ei != 0 {
		ef = bM
		bK = eh
		eg = ei
		goto b6
	}
	ej = bM
	ek = eh
	el = H & -8
b7:
	if uint32(H) < 8 {
		goto d
	}
	em = el + 8
	aP = 0
b8:
	q = ek + aP
	r = ej + aP
	en = 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(r+en))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(gk)
	eo = 2
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(r+eo))))
	*(*uint8)(unsafe.Add(a, uint32(q+en))) = uint8(gl)
	ep = 3
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(r+ep))))
	*(*uint8)(unsafe.Add(a, uint32(q+eo))) = uint8(gm)
	eq = 4
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(r+eq))))
	*(*uint8)(unsafe.Add(a, uint32(q+ep))) = uint8(gn)
	er = 5
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(r+er))))
	*(*uint8)(unsafe.Add(a, uint32(q+eq))) = uint8(gp)
	es = 6
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(r+es))))
	*(*uint8)(unsafe.Add(a, uint32(q+er))) = uint8(gq)
	et = 7
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(r+et))))
	*(*uint8)(unsafe.Add(a, uint32(q+es))) = uint8(gr)
	aQ = 8
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(r+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(q+et))) = uint8(gs)
	eu = em - aQ
	if aQ < eu {
		em = eu
		aP = aP + aQ
		goto b8
	}
	goto d
b2:
	ea = 5
	if ah != ea {
		goto b9
	}
	eb = bI + ea
ca:
	ec = eb
	goto b4
b9:
	eb = 7
	goto ca
b5:
	ej = ag
	ek = ed
	el = H
	goto b7
a8:
	ew = 1
	goto a9
J:
	if I&221 == 0 {
		bU = I
		goto H
	}
	if I&1073741824 != 0 {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	gI = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(gI)
	bU = I
H:
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = gJ | bU
	goto K
cb:
	bU = I & -1073741825
	goto H
L:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25407(m, gM)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(gO)
	goto M
}
func Fn24187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cF, cG, V, cH, y, cI, cJ, z, a2, cK, cL, cM, cN, a3, A, W int32
	var cO, X, cP, cQ, B, a4, cR, cS, cT, cU, a5, Y, a6, cV, c, C int32
	var q, cW, cX, r, cY, cZ, a7, a8, k, c0, c1, Z, aa, ab, c2, c3 int32
	var a9, f, c4, c5, D, l, ac, ba, ad, c6, E, c7, ae, af, c8, s int32
	var bb, ag, bc, c9, ah, F, ai, bd, be, bf, o, da, bg, aj, db, t int32
	var dc, ak, al, bh, bi, am, bj, an, bk, bl, bm, bn, bo, u, ao, dd int32
	var de, df, dg, dh, di, dj, bp, dk, dl, dm, dn, do, bq, dp, br, bs int32
	var dq, dr, ds, dt, bt, bu, du, dv, ap, dw, aq, dx, dy, G, bv, dz int32
	var dA, dB, dC, bw, ar, dD, dE, n, h, as, dF, H, dG, dH, I, bx int32
	var dI, dJ, dK, dL, by, at, au, av, dM, aw, dN, dO, J, bz, dP, dQ int32
	var dR, dS, bA, ax, bB, bC, dT, b, K, L, dU, dV, N, dW, dX, j int32
	var dY, dZ, d0, d1, d2, bD, bE, ay, az, aA, d3, d4, bF, d, d5, d6 int32
	var O, i, aB, bG, aC, d7, P, d8, aD, aE, d9, v, bH, aF, bI, ea int32
	var aG, Q, aH, bJ, bK, bL, p, eb, bM, aI, ec, w, ed, aJ, aK, bN int32
	var bO, aL, bP, aM, bQ, bR, bS, bT, bU, x, aN, ee, bV, ef, eg, eh int32
	var bW, ei, bX, bY, ej, ek, el, em, en, eo, ep, eq, er, bZ, es, b0 int32
	var et, eu, ev, b1, ew, b2, b3, ex, ey, ez, eA, eB, eC, eD, eE, b4 int32
	var eF, aO, eG, aP, eH, eI, R, b5, eJ, eK, eL, eM, b6, aQ, eN, e int32
	var g, b7, b8, eO, eP, aR, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, aS, cl, aT, cm, cn, aU, eQ, eR, co, cp, eS, eT, aV, aW int32
	var cq, eU, eV, cr, cs, ct, cu, aX, eW, eX, cv, cw, eY, eZ, aY, aZ int32
	var cx, cy, cz, a0, cA, e0, e1, e2, e3, e4, e5, e6, e7, cB, e8, e9 int32
	var fa, fb, a1, fc, fd, fe, ff, fg, S, fh, fi, fj, T, cC, fk, cD int32
	var cE, fl, fm, fn, fo, fp, fq, fr int32
	var U, fs, ft int64
	_, _, _, _, _, _, _, _, _, _ = dg, dn, d1, em, eo, eA, ff, fi, fl, fp
	cF = m.G0
	m.G0 = cF - 32
	cG = m.G0
	if cG < 0 {
		goto v
	}
	if l2&207 == 200 {
		goto w
	}
	if l3&207 != 200 {
		n = l2
		h = l3
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = dw + int32(uint32(l3)>>12)&1048574
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	G = dx<<16 | dy
	bv = 192
	if G&bv != bv {
		goto x
	}
	switch G&15 - 10 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 3:
		bw = -1
		goto A
	}
x:
	bw = G
A:
	ar = bw
h:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24188(m, l0, dD, l1, aq+4)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	n = l2
	h = ar
f:
	if n&207 == 201 {
		goto B
	}
	if h&207 != 201 {
		e = n
		g = h
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = eG + int32(uint32(h)>>12)&1048574
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+2)))
	R = eH<<16 | eI
	b5 = 192
	if R&b5 != b5 {
		goto C
	}
	switch R&15 - 10 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	case 3:
		b6 = -1
		goto F
	}
C:
	b6 = R
F:
	aQ = b6
i:
	Fn24189(m, l0, l1, aP+4)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	e = n
	g = aQ
g:
	b7 = 192
	if g&b7 != b7 {
		aS = -1
		goto j
	}
	b8 = g & 15
	if b8 != 14 {
		aS = b8
		goto j
	}
	if e&207 != 193 {
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	U = *(*int64)(unsafe.Add(a, uint32(eP+int32(uint32(g)>>10)&4194296)))
	aR = base.I32_wrap_i64(U)
	b9 = 255
	ca = (l1-aR>>8)*(aR&127) + base.I32_wrap_i64(int64(uint64(U)>>40))&b9 - 2
	cb = base.I32_div_s(ca, int32(254))
	cc = cb + base.I32_wrap_i64(int64(uint64(U)>>48))&b9
	if aR&128 != 0 {
		goto G
	}
	cg = cc - 2
	ch = 254
	ci = base.I32_div_s(cg, ch)
	cj = ci
	ck = (cg-ci*ch)<<16 + 131072
H:
	if base.I32_wrap_i64(int64(uint64(U)>>32))&-16777216+cj<<24|(ck|((ca-cb*254)<<8+512)) != e&-256 {
		goto b
	}
	aS = 14
j:
	cl = 192
	if e&cl != cl {
		goto I
	}
	aT = e & 15
J:
	if aT != aS {
		goto b
	}
	switch aT - 5 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	case 7:
		goto M
	}
	if e == g {
		goto c
	}
b:
	fb = m.G0
	a1 = fb + -64
	m.G0 = a1
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 31 < uint32(fc) {
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if fd != 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ff = Fn26533(m, fe, l1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
N:
	m.G0 = a1 - -64
c:
	fr = m.G0
	m.G0 = fr + 32
	return
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = cH + int32(uint32(l2)>>12)&1048574
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	z = cI<<16 | cJ
	a2 = 192
	if z&a2 != a2 {
		goto O
	}
	switch z&15 - 10 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	case 3:
		a3 = -1
		goto R
	}
O:
	a3 = z
R:
	A = a3
l:
	if l3&207 == 200 {
		goto S
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn24188(m, l0, du, l1, y+4)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	n = A
	h = l3
	goto f
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	A = cN
	goto l
P:
	cK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+int32(uint32(z)>>11)&2097148)))
	A = cL
	goto l
S:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = cO + int32(uint32(l3)>>12)&1048574
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	B = cP<<16 | cQ
	a4 = 192
	if B&a4 != a4 {
		goto T
	}
	switch B&15 - 10 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	case 3:
		a5 = -1
		goto W
	}
T:
	a5 = B
W:
	Y = a5
m:
	a6 = 4
	cV = m.G0
	c = cV - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = y + a6
	C = l0 + 80
	q = Fn26092(m, c+188, c+184, C)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = X + a6
	r = Fn26092(m, c+84, c+80, C)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cZ
	a7 = l0 + 12
	a8 = 24
	k = c + 16
	c0 = 65535
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(c0)
	c1 = 34
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24307284
	Z = 0
n:
	aa = Z
	ab = 0
X:
	if ab == 0 {
		goto Y
	}
	f = ab
Z:
	if aa == 0 {
		goto aa
	}
	D = aa
ab:
	if k != f {
		goto ac
	}
	if D == k {
		goto ad
	}
	l = D
o:
	ac = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if ba&1 != 0 {
		goto ae
	}
	ad = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac < ad {
		goto af
	}
	E = ac >> 5
ag:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = base.I32_extend16_s(ba)
	if ae&2 != 0 {
		goto ah
	}
	af = c7
ai:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ae < 0 {
		goto aj
	}
	s = ae >> 5
ak:
	bb = 0
	if bb < s {
		goto al
	}
	ag = bb
am:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bc&1 != 0 {
		u = 255
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = base.I32_extend16_s(bc)
	if ah < 0 {
		goto an
	}
	F = ah >> 5
ao:
	if ad < F {
		goto ap
	}
	ai = F
aq:
	bd = F - ai
	if E < bd {
		goto ar
	}
	be = bd
as:
	bf = 0
	if bf <= E {
		goto at
	}
	o = bf
au:
	if af == 0 {
		goto av
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = s & (s >> 31) << 1
	aj = af + bg
	if ag < 0 {
		goto aw
	}
	t = ag
ax:
	dc = base.B2i32(o < t)
	ak = base.B2i32(t < o) - dc
	if o < t {
		goto ay
	}
	al = t
az:
	if al <= 0 {
		u = ak
		goto d
	}
	if ah&2 != 0 {
		goto aA
	}
	bh = da
aB:
	bi = ai<<1 + bh
	if bi == aj {
		u = ak
		goto d
	}
	am = bi
	bj = al + 1
	an = aj
aC:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bk == bl {
		goto aD
	}
	u = int32(uint32(bk-bl)>>15) | 1
d:
	ao = base.I32_extend8_s(u)
aE:
	if 0 <= ao {
		bp = ao
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(q)+92))
	Fn24190(m, l0, dd, f, l1, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Z = l
	goto n
V:
	cT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	Y = cU
	goto m
U:
	cR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+int32(uint32(B)>>11)&2097148)))
	Y = cS
	goto m
a:
	return
aF:
	n = A
	h = Y
	goto f
aG:
	dn = Fn26653(m, a7, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bq = 0
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	br = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if br < bq {
		goto aH
	}
	bs = br >> 5
aI:
	Fn26690(m, a7, bs)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(q)+92))
	ds = *(*int32)(unsafe.Add(a, uint32(r)+92))
	Fn24187(m, l0, l1, dr, ds)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if bt&1 != 0 {
		goto aJ
	}
	bu = bt & 30
aK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bu)
	Z = bq
	goto n
Y:
	c2 = Fn26094(m, q, C)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		goto aL
	}
	a9 = k
aM:
	f = a9
	goto Z
aL:
	a9 = q + a8
	goto aM
p:
	if bp != 0 {
		goto aN
	}
	goto aG
ad:
	dg = Fn26647(m, k)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn26093(m, r)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn26093(m, q)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.G0 = c + 288
	goto aF
aa:
	c4 = Fn26094(m, r, C)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != 0 {
		l = r + a8
		goto o
	}
	D = k
	goto ab
ac:
	l = D
	goto o
ae:
	bp = (ac ^ -1) & 1
	goto p
af:
	E = c6
	goto ag
ah:
	af = l + 6
	goto ai
aj:
	s = c8
	goto ak
al:
	ag = s
	goto am
an:
	F = c9
	goto ao
ap:
	ai = ad
	goto aq
ar:
	be = E
	goto as
at:
	o = be
	goto au
av:
	ao = base.I32_extend8_s(base.B2i32(o != 0))
	goto aE
aw:
	db = Fn26892(m, aj+bg)
	a = m.M
	t = db
	goto ax
ay:
	al = o
	goto az
aA:
	bh = f + 6
	goto aB
aD:
	bm = 2
	bn = 1
	bo = bj - bn
	if bn < bo {
		am = am + bm
		bj = bo
		an = an + bm
		goto aC
	}
	u = ak
	goto d
aN:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+92))
	Fn24190(m, l0, dk, l, l1, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aa = 0
	ab = f
	goto X
aH:
	bs = dp
	goto aI
aJ:
	bu = 2
	goto aK
z:
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ar = dC
	goto h
y:
	dz = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+int32(uint32(G)>>11)&2097148)))
	ar = dA
	goto h
B:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(as)+12))
	H = dF + int32(uint32(n)>>12)&1048574
	if n&256 == 0 {
		goto aO
	}
	au = 1
aP:
	if h&207 == 201 {
		goto aQ
	}
	Fn24189(m, l0, l1, H+4)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	e = au
	g = h
	goto g
aO:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	I = dG | dH<<16
	bx = 192
	if I&bx != bx {
		goto aR
	}
	switch I&15 - 10 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	case 3:
		by = -1
		goto aU
	}
aR:
	by = I
aU:
	at = by
q:
	au = at
	goto aP
aT:
	dK = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	at = dL
	goto q
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+int32(uint32(I)>>11)&2097148)))
	at = dJ
	goto q
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = dM + int32(uint32(h)>>12)&1048574
	if h&256 == 0 {
		goto aV
	}
	bB = 1
aW:
	bC = 4
	dT = m.G0
	b = dT - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H + bC
	K = l0 + 80
	L = Fn26092(m, b+188, b+184, K)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + bC
	N = Fn26092(m, b+84, b+80, K)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dX
	j = b + 16
	dY = 65535
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(dY)
	dZ = 34
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(dZ)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	d0 = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(d0)
	d1 = Fn26628(m, j, b+288, 0, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bD = l0 + 12
	bE = 24
	ay = 0
r:
	az = ay
	aA = 0
aX:
	if aA == 0 {
		goto aY
	}
	d = aA
aZ:
	if az == 0 {
		goto a0
	}
	O = az
a1:
	if j != d {
		goto a2
	}
	if O == j {
		goto a3
	}
	i = O
s:
	aB = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bG&1 != 0 {
		goto a4
	}
	aC = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB < aC {
		goto a5
	}
	P = aB >> 5
a6:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aD = base.I32_extend16_s(bG)
	if aD&2 != 0 {
		goto a7
	}
	aE = d8
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aD < 0 {
		goto a9
	}
	v = aD >> 5
ba:
	bH = 0
	if bH < v {
		goto bb
	}
	aF = bH
bc:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if bI&1 != 0 {
		x = 255
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = base.I32_extend16_s(bI)
	if aG < 0 {
		goto bd
	}
	Q = aG >> 5
be:
	if aC < Q {
		goto bf
	}
	aH = Q
bg:
	bJ = Q - aH
	if P < bJ {
		goto bh
	}
	bK = bJ
bi:
	bL = 0
	if bL <= P {
		goto bj
	}
	p = bL
bk:
	if aE == 0 {
		goto bl
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = v & (v >> 31) << 1
	aI = aE + bM
	if aF < 0 {
		goto bm
	}
	w = aF
bn:
	ed = base.B2i32(p < w)
	aJ = base.B2i32(w < p) - ed
	if p < w {
		goto bo
	}
	aK = w
bp:
	if aK <= 0 {
		x = aJ
		goto e
	}
	if aG&2 != 0 {
		goto bq
	}
	bN = eb
br:
	bO = aH<<1 + bN
	if bO == aI {
		x = aJ
		goto e
	}
	aL = bO
	bP = aK + 1
	aM = aI
bs:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bQ == bR {
		goto bt
	}
	x = int32(uint32(bQ-bR)>>15) | 1
e:
	aN = base.I32_extend8_s(x)
bu:
	if 0 <= aN {
		bZ = aN
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = Fn26640(m, b+288, bD)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn26658(m, bV, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bW = 0
	ei = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bX < bW {
		goto bv
	}
	bY = bX >> 5
bw:
	ej = Fn26686(m, eg, d, bW, bY)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn26566(m, ee, ej)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn26647(m, bV)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ay = i
	goto r
aV:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	J = dN | dO<<16
	bz = 192
	if J&bz != bz {
		goto bx
	}
	switch J&15 - 10 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	case 3:
		bA = -1
		goto bA
	}
bx:
	bA = J
bA:
	ax = bA
u:
	bB = ax
	goto aW
bz:
	dR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ax = dS
	goto u
by:
	dP = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+int32(uint32(J)>>11)&2097148)))
	ax = dQ
	goto u
bB:
	e = au
	g = bB
	goto g
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	eC = *(*int32)(unsafe.Add(a, uint32(L)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(N)+92))
	Fn24187(m, l0, l1, eC, eD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b4
	ay = b4
	goto r
aY:
	d3 = Fn26094(m, L, K)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		goto bD
	}
	bF = j
bE:
	d = bF
	goto aZ
bD:
	bF = L + bE
	goto bE
t:
	if bZ != 0 {
		goto bF
	}
	goto bC
a3:
	eo = Fn26647(m, j)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn26093(m, N)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn26093(m, L)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.G0 = b + 352
	goto bB
a0:
	d5 = Fn26094(m, N, K)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		i = N + bE
		goto s
	}
	O = j
	goto a1
a2:
	i = O
	goto s
a4:
	bZ = (aB ^ -1) & 1
	goto t
a5:
	P = d7
	goto a6
a7:
	aE = i + 6
	goto a8
a9:
	v = d9
	goto ba
bb:
	aF = v
	goto bc
bd:
	Q = ea
	goto be
bf:
	aH = aC
	goto bg
bh:
	bK = P
	goto bi
bj:
	p = bK
	goto bk
bl:
	aN = base.I32_extend8_s(base.B2i32(p != 0))
	goto bu
bm:
	ec = Fn26892(m, aI+bM)
	a = m.M
	w = ec
	goto bn
bo:
	aK = p
	goto bp
bq:
	bN = d + 6
	goto br
bt:
	bS = 2
	bT = 1
	bU = bP - bT
	if bT < bU {
		aL = aL + bS
		bP = bU
		aM = aM + bS
		goto bs
	}
	x = aJ
	goto e
bv:
	bY = ei
	goto bw
bF:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = Fn26640(m, b+288, bD)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = Fn26658(m, b0, l1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b1 = 0
	ew = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if b2 < b1 {
		goto bG
	}
	b3 = b2 >> 5
bH:
	ex = Fn26686(m, eu, i, b1, b3)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn26566(m, es, ex)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn26647(m, b0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	az = 0
	aA = d
	goto aX
bG:
	b3 = ew
	goto bH
E:
	eL = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aQ = eM
	goto i
D:
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+int32(uint32(R)>>11)&2097148)))
	aQ = eK
	goto i
G:
	cd = cc - 4
	ce = 251
	cf = base.I32_div_s(cd, ce)
	cj = cf
	ck = (cd-cf*ce)<<16 + 262144
	goto H
I:
	aT = -1
	goto J
M:
	a0 = l1 - 44032
	cA = base.I32_div_s(a0, int32(28))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e1 = base.I32_div_s(a0, int32(588))
	e2 = Fn26551(m, e0, (e1+4352)&65535)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e5 = base.I32_rem_s(cA, int32(21))
	e6 = Fn26551(m, e4, e5+4449)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 != 0 {
		goto b
	}
	cB = a0 - cA*28
	if cB == 0 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e9 = Fn26551(m, e8, cB+4519)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		goto b
	}
	goto c
L:
	ct = 8
	cu = 31
	aX = int32(uint32(e)>>(uint(ct)%32)) & cu
	if aX != int32(uint32(g)>>(uint(ct)%32))&cu {
		goto b
	}
	if aX == 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	cv = 10
	cw = 4194296
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	aY = eZ + int32(uint32(e)>>(uint(cv)%32))&cw
	aZ = eX + int32(uint32(g)>>(uint(cv)%32))&cw
	cx = aX
bI:
	fs = *(*int64)(unsafe.Add(a, uint32(aY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if fs != ft {
		goto b
	}
	cy = 8
	cz = cx - 1
	if cz != 0 {
		aY = aY + cy
		aZ = aZ + cy
		cx = cz
		goto bI
	}
	goto c
K:
	cm = 8
	cn = 31
	aU = int32(uint32(e)>>(uint(cm)%32)) & cn
	if aU != int32(uint32(g)>>(uint(cm)%32))&cn {
		goto b
	}
	if aU == 0 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	co = 11
	cp = 2097148
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	aV = eT + int32(uint32(e)>>(uint(co)%32))&cp
	aW = eR + int32(uint32(g)>>(uint(co)%32))&cp
	cq = aU
bJ:
	eU = *(*int32)(unsafe.Add(a, uint32(aV)))
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eU != eV {
		goto b
	}
	cr = 4
	cs = cq - 1
	if cs != 0 {
		aV = aV + cr
		aW = aW + cr
		cq = cs
		goto bJ
	}
	goto c
k:
	S = Fn26640(m, a1, l0+12)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = Fn26658(m, S, l1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if T != 0 {
		goto bK
	}
bL:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn26566(m, fn, S)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = Fn26647(m, S)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto N
bK:
	cC = 0
	fk = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cD = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	if cD < cC {
		goto bM
	}
	cE = cD >> 5
bN:
	fl = Fn26686(m, S, T, cC, cE)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto bL
bM:
	cE = fk
	goto bN
}
func Fn24698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, bU, f, bV, F, bW, bX, av, bY, bZ, e, c, b0, k, aw, ax int32
	var d, b1, b2, ay, az, b3, b4, aA, aB, b5, G, b6, aC, H, aD, I int32
	var aE, b7, aF, J, aG, b8, b9, aH, aI, ca, cb, aJ, aK, cc, K, cd int32
	var aL, L, aM, N, aN, aO, O, aP, ce, cf, aQ, aR, cg, ch, aS, aT int32
	var ci, P, cj, aU, Q, aV, R, aW, ck, aX, S, aY, cl, cm, aZ, a0 int32
	var cn, co, a1, a2, cp, T, cq, a3, U, a4, V, W, cr, a5, X, a6 int32
	var cs, ct, cu, cv, cw, cx, a7, a8, cy, cz, a9, ba, cA, Y, cB, Z int32
	var bb, bc, aa, bd, cC, cD, cE, cF, cG, cH, cI, cJ, be, cK, bf, bg int32
	var ab, ac, cL, cM, bh, cN, bi, bj, ad, i, bk, g, j, cO, t, cP int32
	var cQ, cR, cS, cT, l, u, bl, cU, cV, n, bm, v, cW, w, cX, ae int32
	var x, af, bn, y, cY, bo, cZ, bp, c0, z, c1, bq, br, c2, c3, bs int32
	var bt, c4, ag, c5, bu, ah, bv, h, c6, c7, c8, bw, c9, A, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, bx, b, dl, ai, dm, o, by int32
	var bz, dn, bA, do, dp, q, bB, aj, bC, ak, B, al, dq, bD, bE, dr int32
	var ds, dt, C, bF, du, bG, bH, D, bI, dv, dw, r, bJ, am, dx, an int32
	var ao, dy, bK, dz, bL, dA, dB, ap, dC, bM, dD, dE, dF, bN, aq, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, E, dP, p, dQ, dR, ar, dS, dT int32
	var dU, as, dV, bO int32
	var at, bP, au, bQ, bR, bS, dW, bT int64
	_, _, _, _, _, _, _, _, _, _ = b1, b8, ce, cl, cw, cI, cL, cZ, dG, dJ
	s = 0
	bU = m.G0
	f = bU - 112
	m.G0 = f
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bV <= s {
		goto H
	}
	bO = s
I:
	m.G0 = f + 112
	return bO
H:
	base.MemoryFill(m, f, int32(0), int32(112))
	F = Fn24712(m, l0, f, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bX {
		p = s
		goto h
	}
	av = Fn25405(m, 160)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if av != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	p = s
h:
	Fn26767(m, F)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dR <= 0 {
		goto K
	}
	ar = 0
	if p == ar {
		as = ar
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	m.T0[dT].(func(*base.Module, int32))(m, p)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	as = ar
i:
	Fn26767(m, f)
	a = m.M
	dV = m.ExcPending
	if dV == 0 {
		bO = as
		goto I
	}
a:
	return 0
J:
	bZ = m.G0
	e = bZ - 256
	m.G0 = e
	c = Fn24054(m, av, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = at
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 23919800
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(k)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto L
	}
	ax = k
M:
	if ax == 0 {
		goto N
	}
	if 0 < aw {
		goto f
	}
	d = e + 140
	base.MemoryFill(m, d, int32(0), int32(112))
	b1 = Fn26792(m, f, 9191634, d, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ay = e + 252
	az = 0
	if l1 != 0 {
		goto O
	}
P:
	I = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	aE = *(*int32)(unsafe.Add(a, uint32(e)+252))
	b7 = int32(uint32(aE) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(b7)
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF == 2 {
		goto Q
	}
	if 0 < aF {
		goto k
	}
	if aE&-32767 == 0 {
		goto k
	}
	aG = 3
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
k:
	b8 = Fn26792(m, f, 8527733, d, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aH = e + 252
	aI = 0
	if l1 != 0 {
		goto S
	}
T:
	N = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	aN = *(*int32)(unsafe.Add(a, uint32(e)+252))
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO == 2 {
		goto U
	}
	if 0 < aO {
		goto m
	}
	if uint32(aN) < 32768 {
		goto m
	}
	aP = 3
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
m:
	ce = Fn26792(m, f, 9191494, d, l1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aQ = e + 252
	aR = 0
	if l1 != 0 {
		goto W
	}
X:
	R = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = R
	aW = *(*int32)(unsafe.Add(a, uint32(e)+252))
	ck = int32(uint32(aW) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(ck)
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aX == 2 {
		goto Y
	}
	if 0 < aX {
		goto o
	}
	if aW&-32767 == 0 {
		goto o
	}
	aY = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
o:
	cl = Fn26792(m, f, 8508167, d, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aZ = e + 252
	a0 = 0
	if l1 != 0 {
		goto aa
	}
ab:
	V = 0
p:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+252))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cr {
		X = 1
		goto q
	}
	if uint32(W-2) <= 32764 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	X = 1
q:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a6
	cs = W << 16 >> 17
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(cs)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c)+72)))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if a6 < base.I32_extend16_s(ct+(cu+cv)) {
		goto ae
	}
	if X != 0 {
		goto c
	}
af:
	cG = Fn26794(m, f, 8828790, e+252, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn26792(m, f, 8425676, d, l1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	be = -1
	if l1 == 0 {
		ab = be
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cK {
		ab = be
		goto r
	}
	if d == 0 {
		goto ag
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bf&-268435456 != 1879048192 {
		goto ah
	}
	bg = 4
	ab = bf << (uint(bg) % 32) >> (uint(bg) % 32)
r:
	ac = ab
s:
	cL = Fn26792(m, f, 8621436, d, l1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bh = -1
	if l1 == 0 {
		ad = bh
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cN {
		ad = bh
		goto t
	}
	if d == 0 {
		goto ai
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bi&-268435456 != 1879048192 {
		goto aj
	}
	bj = 4
	ad = bi << (uint(bj) % 32) >> (uint(bj) % 32)
t:
	i = ad
u:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bk <= 0 {
		goto ak
	}
	if bk != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
c:
	dL = Fn25321(m, l0, l1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dL
	Fn26767(m, d)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dO <= 0 {
		goto al
	}
f:
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bT
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 23919784
	dP = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(dP)
al:
	m.G0 = e + 256
	p = c
	goto h
L:
	ax = F
	goto M
N:
	if 0 < aw {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto f
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b3 {
		I = az
		goto j
	}
	if d != 0 {
		goto am
	}
	aD = 1
an:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	goto P
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if aA&-268435456 == -536870912 {
		goto ao
	}
	aC = 0
	H = az
ap:
	if ay != 0 {
		goto aq
	}
ar:
	if H != 0 {
		I = H
		goto j
	}
	aD = 17
	goto an
ao:
	aB = aA & 268435455
	if aB != 0 {
		goto as
	}
	G = 24325656
at:
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	aC = b6
	H = G + 4
	goto ap
as:
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+20)+4))
	G = b5 + aB<<2
	goto at
aq:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aC
	goto ar
Q:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = J
	aG = J
	goto R
S:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ca {
		N = aI
		goto l
	}
	if d != 0 {
		goto au
	}
	aM = 1
av:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	goto T
au:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if aJ&-268435456 == -536870912 {
		goto aw
	}
	aL = 0
	L = aI
ax:
	if aH != 0 {
		goto ay
	}
az:
	if L != 0 {
		N = L
		goto l
	}
	aM = 17
	goto av
aw:
	aK = aJ & 268435455
	if aK != 0 {
		goto aA
	}
	K = 24325656
aB:
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = cd
	L = K + 4
	goto ax
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(cb+20)+4))
	K = cc + aK<<2
	goto aB
ay:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aL
	goto az
U:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O
	aP = O
	goto V
W:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cg {
		R = aR
		goto n
	}
	if d != 0 {
		goto aC
	}
	aV = 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	goto X
aC:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if aS&-268435456 == -536870912 {
		goto aE
	}
	aU = 0
	Q = aR
aF:
	if aQ != 0 {
		goto aG
	}
aH:
	if Q != 0 {
		R = Q
		goto n
	}
	aV = 17
	goto aD
aE:
	aT = aS & 268435455
	if aT != 0 {
		goto aI
	}
	P = 24325656
aJ:
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	aU = cj
	Q = P + 4
	goto aF
aI:
	ci = *(*int32)(unsafe.Add(a, uint32(ch+20)+4))
	P = ci + aT<<2
	goto aJ
aG:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aU
	goto aH
Y:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = S
	aY = S
	goto Z
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cn {
		V = a0
		goto p
	}
	if d != 0 {
		goto aK
	}
	a4 = 1
aL:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	goto ab
aK:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if a1&-268435456 == -536870912 {
		goto aM
	}
	a3 = 0
	U = a0
aN:
	if aZ != 0 {
		goto aO
	}
aP:
	if U != 0 {
		V = U
		goto p
	}
	a4 = 17
	goto aL
aM:
	a2 = a1 & 268435455
	if a2 != 0 {
		goto aQ
	}
	T = 24325656
aR:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	a3 = cq
	U = T + 4
	goto aN
aQ:
	cp = *(*int32)(unsafe.Add(a, uint32(co+20)+4))
	T = cp + a2<<2
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a3
	goto aP
ac:
	a5 = 0
	if W&1 == a5 {
		X = a5
		goto q
	}
	goto ad
ae:
	cw = Fn26792(m, f, 8631225, d, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a7 = e + 252
	a8 = 0
	if l1 != 0 {
		goto aS
	}
aT:
	aa = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aa
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bd == 2 {
		goto aU
	}
	if 0 < bd {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+252))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+72)))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if cC == base.I32_extend16_s(cD+(cE+cF)) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto c
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cy {
		aa = a8
		goto v
	}
	if d != 0 {
		goto aV
	}
	bc = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	goto aT
aV:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if a9&-268435456 == 268435456 {
		goto aX
	}
	Z = 0
	bb = a8
aY:
	if a7 != 0 {
		goto aZ
	}
a0:
	if Z != 0 {
		aa = Z
		goto v
	}
	bc = 17
	goto aW
aX:
	ba = a9 & 268435455
	if ba != 0 {
		goto a1
	}
	Y = 24325656
a2:
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Y + 4
	bb = cB
	goto aY
a1:
	cA = *(*int32)(unsafe.Add(a, uint32(cz+20)+4))
	Y = cA + ba<<2
	goto a2
aZ:
	*(*int32)(unsafe.Add(a, uint32(a7))) = bb
	goto a0
aU:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ac = -1
	goto s
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	ac = -1
	goto s
ai:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = -1
	goto u
aj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	i = -1
	goto u
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cG
	g = e + 76
	j = *(*int32)(unsafe.Add(a, uint32(e)+252))
	cO = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	t = *(*int32)(unsafe.Add(a, uint32(e+72)))
	if t == 0 {
		goto a3
	}
	if j < -1 {
		goto g
	}
	if 0&base.B2i32(j == -1) != 0 {
		goto g
	}
	if j == -1 {
		goto a4
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(t+j<<1))))
	if cQ != 0 {
		goto g
	}
	l = j
	u = 8
w:
	if l <= 1023 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	bl = u | -32
a6:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l + 1
x:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cU
	cV = m.G0
	n = cV + -64
	m.G0 = n
	bm = 0
	v = 63
	cW = m.G0
	w = cW - 16
	m.G0 = w
	if n == 0 {
		goto a7
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ae < 0 {
		goto a8
	}
	x = ae >> 5
a9:
	if bm < x {
		goto ba
	}
	af = x
bb:
	bn = x - af
	if v < bn {
		goto bc
	}
	y = bn
bd:
	if y <= v {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	cZ = Fn26907(m, n, v, y, w+12)
	a = m.M
a7:
	m.G0 = w + 16
	bp = Fn26792(m, F, 8547379, 0, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	z = Fn26792(m, bp, n, bp, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.G0 = n - -64
	bq = e + 252
	br = 0
	if l1 != 0 {
		goto bg
	}
bh:
	h = 0
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < c6 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+252))
	if c7 != 11 {
		goto z
	}
	c8 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(c8)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 24307284
	bw = Fn25405(m, 136)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bw == 0 {
		goto bi
	}
	A = 1000
	da = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	db = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	dc = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	df = int32(*(*int8)(unsafe.Add(a, uint32(h)+20)))
	dg = int32(*(*int8)(unsafe.Add(a, uint32(h)+24)))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(h)+28)))
	di = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bx = dk * A
	b = Fn24054(m, bw, e+8)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23935296
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac * A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di * A
	*(*uint8)(unsafe.Add(a, uint32(b)+86)) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint32(b)+85)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd * A
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai < dm {
		goto b
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(b)+69)))
	if o != 0 {
		goto bj
	}
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(dq)
b:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ds {
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if dt != 0 {
		goto bk
	}
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if bH == bG {
		goto e
	}
	D = bH
A:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if 11 < uint32(bI) {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 86400000 < uint32(dv) {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if 2 < uint32(dw) {
		goto d
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(b)+86)))
	if r == 0 {
		goto bl
	}
	if 0 < r {
		goto bm
	}
	bJ = 0
	am = bJ - r
	*(*uint8)(unsafe.Add(a, uint32(b)+86)) = uint8(am)
	if bJ < base.I32_extend8_s(D) {
		an = am
		ao = 3
		goto B
	}
	dx = 0 - D
	*(*uint8)(unsafe.Add(a, uint32(b)+85)) = uint8(dx)
	an = am
	ao = 4
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if 7 < base.I32_extend8_s(an) {
		goto d
	}
	if r <= 0 {
		goto C
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if 245 <= uint32((dy-6)&255) {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
e:
	if bx == 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b
	au = base.I64_extend_i32_s(i) - 1
	bQ = au * 365
	if 0 < i {
		goto bp
	}
	ap = 0 - i
	dC = base.I32_div_u_s(ap, int32(400))
	bM = -1
	dD = base.I32_div_u_s(ap, int32(100))
	bR = base.I64_extend_i32_s(1721422-int32(uint32(ap)>>2)) + base.I64_extend_i32_s(dC^bM) + bQ
	bS = base.I64_extend_i32_s(dD ^ bM)
bq:
	if i&3 != 0 {
		aq = 0
		goto D
	}
	dE = base.I32_rem_s(i, int32(100))
	if dE != 0 {
		aq = 12
		goto D
	}
	dF = base.I32_rem_s(i, int32(400))
	if dF != 0 {
		goto br
	}
	bN = 12
bs:
	aq = bN
D:
	dW = int64(*(*int16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[132]))))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i64_s((dW + (base.I64_extend_i32_s(int32(1)) + bR - bS) - 2440586) * 86400000)
bt:
	dG = Fn26647(m, e+8)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
bu:
	Fn26767(m, z)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = Fn26647(m, g)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto c
a3:
	cP = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cP)
	goto x
a4:
	if j != -1 {
		l = j
		u = 8
		goto w
	}
	cS = Fn26892(m, t)
	a = m.M
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	l = cS
	u = cT
	goto w
g:
	cR = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cR)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto x
a5:
	bl = u&31 | l<<5
	goto a6
a8:
	x = cX
	goto a9
ba:
	af = bm
	goto bb
bc:
	y = v
	goto bd
be:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ae&2 != 0 {
		goto bv
	}
	bo = cY
bw:
	Fn26399(m, af<<1+bo, n, y)
	a = m.M
	goto bf
bv:
	bo = e + 82
	goto bw
bg:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < c2 {
		h = br
		goto y
	}
	if z != 0 {
		goto bx
	}
	bv = 1
by:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bv
	goto bh
bx:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+88))
	if bs&-268435456 == -536870912 {
		goto bz
	}
	bu = 0
	ah = br
bA:
	if bq != 0 {
		goto bB
	}
bC:
	if ah != 0 {
		h = ah
		goto y
	}
	bv = 17
	goto by
bz:
	bt = bs & 268435455
	if bt != 0 {
		goto bD
	}
	ag = 24325656
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bu = c5
	ah = ag + 4
	goto bA
bD:
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+20)+4))
	ag = c4 + bt<<2
	goto bE
bB:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bu
	goto bC
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto bu
bi:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	goto bt
E:
	bE = base.I32_extend8_s(bD)
	if 0 < bE {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
bj:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(base.B2i32(by != bz))
	if by == bz {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dn != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3600000
F:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if 12 <= uint32(bA) {
		goto bH
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(do) <= 86400000 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
bK:
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+70)))
	if q == 0 {
		goto bL
	}
	if 0 < q {
		goto bM
	}
	bB = 0
	aj = bB - q
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(aj)
	if bB < o {
		ak = aj
		B = o
		al = 3
		goto G
	}
	bC = 0 - o
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(bC)
	ak = aj
	B = bC
	al = 4
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if 8 <= base.I32_extend8_s(ak) {
		goto bN
	}
	if q <= 0 {
		bD = B
		goto E
	}
	if 244 < uint32((B-6)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
bI:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(dp) < 3 {
		goto bK
	}
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bD = o
	goto E
bM:
	ak = q
	B = o
	al = 2
	goto G
bN:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
bF:
	dr = int32(*(*int8)(unsafe.Add(a, uint32(bA)+uint32(_consts[133]))))
	if bE <= dr {
		goto b
	}
	goto bG
bk:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(base.B2i32(C != bF))
	if C == bF {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if du != 0 {
		D = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3600000
	D = C
	goto A
C:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(b)+85)))
	if bK <= 0 {
		goto d
	}
	dz = int32(*(*int8)(unsafe.Add(a, uint32(bI)+uint32(_consts[133]))))
	if bK <= dz {
		goto e
	}
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	goto C
bm:
	an = r
	ao = 2
	goto B
bn:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto bo
bp:
	bL = base.I32_wrap_i64(au)
	dA = base.I32_div_u_s(bL, int32(400))
	dB = base.I32_div_u_s(bL, int32(100))
	bR = base.I64_extend_i32_u(dA) + (bQ + int64(uint64(au)>>2)&1073741823) + 1721423
	bS = base.I64_extend_i32_u(dB)
	goto bq
br:
	bN = 0
	goto bs
K:
	as = p
	goto i
}
func Fn26126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, c, q, r, d, s, t, u, b, v, w, g, x, y, z int32
	var i, e, A, B, h, C, j, D, E, F, G, f, k, H, l, n int32
	var I, J, K int64
	if l1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o <= 0 {
		goto d
	}
	n = 0
e:
	return n
c:
	return 0
d:
	p = m.G0
	c = p - 256
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	I = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= 0 {
		goto f
	}
g:
	l = 0
h:
	m.G0 = c + 256
	n = l
	goto e
f:
	d = Fn26159(m, l0, c+32, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		goto i
	}
	b = Fn25405(m, 260)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	g = 0
	base.MemoryFill(m, b, g, int32(260))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(g)
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y == g {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if j == 0 {
		f = b
		goto b
	}
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, c, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 0 {
		f = b
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 0 {
		f = b
		goto b
	}
	Fn26128(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
m:
	f = 0
b:
	k = f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H <= 0 {
		l = k
		goto h
	}
	goto g
a:
	return 0
i:
	Fn26157(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	goto n
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn26157(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17867
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 17868
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	i = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(B)
	h = int32(*(*int8)(unsafe.Add(a, uint32(e)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(h)
	if h != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	goto l
o:
	base.MemoryCopy(m, i, e+72, h)
	goto p
}
func Fn26159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, a3, b, a4, a5, ae, af, ag, e, c, ah, s, B, a6, ai, a7 int32
	var aj, a8, a9, ba, bb, bc, bd, be, bf, ak, bg, f, w, i, bh, bi int32
	var bj, bk, C, al, am, bl, bm, D, an, bn, bo, bp, p, ao, ap, aq int32
	var bq, br, E, bs, ar, F, bt, bu, bv, as, G, H, at, I, bw, bx int32
	var by, bz, bA, x, bB, bC, J, au, av, bD, bE, K, aw, bF, bG, bH int32
	var q, ax, ay, az, bI, bJ, L, bK, aA, N, bL, bM, bN, aB, O, P int32
	var aC, Q, bO, aD, bP, bQ, aE, bR, g, t, aF, aG, aH, R, bS, S int32
	var aI, aJ, aK, aL, aM, aN, T, j, aO, u, k, aP, aQ, bT, U, V int32
	var bU, aR, W, r, y, X, aS, Y, bV, aT, bW, Z, aa, h, l, n int32
	var aU, aV, z, bX, aW, v, aX, aY, bY, aZ, bZ, b0, ab, ac, a0, A int32
	var b1, b2, b3, b4, a1, b5, a2, o int32
	var ad int64
	d = 0
	a3 = m.G0
	b = a3 - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < a5 {
		o = d
		goto c
	}
	if l1 == 0 {
		goto u
	}
	ae = l1 + 60
	if l2 != 0 {
		e = l1
		c = l2
		ah = ae
		goto v
	}
	af = l1
	ag = ae
w:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 28
	e = af
	c = b + 20
	ah = ag
v:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if l0 == s {
		goto x
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aj != 117 {
		goto y
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ba != 116 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bb != 102 {
		goto a
	}
z:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	switch bc - 45 {
	case 0:
		goto A
	default:
	case 11:
		goto B
	}
a:
	Fn26161(m, l0, e, c, l3)
	a = m.M
	ak = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ak < bg {
		o = ak
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = b + 15
	i = b + 16
	bh = Fn26186(m, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto e
	}
	if bh == 0 {
		g = d
		goto b
	}
	if f == 0 {
		goto C
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bj == 0 {
		g = d
		goto b
	}
	bk = m.G0
	C = bk + -64
	m.G0 = C
	al = *(*int32)(unsafe.Add(a, _consts[138]))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if am != 0 {
		goto D
	}
	D = f
E:
	an = *(*int32)(unsafe.Add(a, _consts[139]))
	bn = *(*int32)(unsafe.Add(a, _consts[140]))
	bo = *(*int32)(unsafe.Add(a, _consts[141]))
	bp = *(*int32)(unsafe.Add(a, _consts[142]))
	p = int32(uint32(an) >> 1)
	ao = an
	ap = 0
F:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bo+p<<1))))
	if am == 0 {
		goto G
	}
	br = Fn27948(m, D, bp+aq<<1)
	a = m.M
	E = br
H:
	if E < 0 {
		G = p
		H = ap
		goto h
	}
	if E != 0 {
		G = ao
		H = p
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, _consts[143]))
	ar = bs + p<<1
	F = int32(*(*int16)(unsafe.Add(a, uint32(ar))))
	if F < 0 {
		goto I
	}
J:
	if w != 0 {
		goto K
	}
	as = F
L:
	I = as & 4095
M:
	m.G0 = C - -64
	bw = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(bw) <= uint32(I) {
		goto N
	}
	aD = I
O:
	bP = *(*int32)(unsafe.Add(a, _consts[140]))
	bQ = *(*int32)(unsafe.Add(a, _consts[145]))
	aE = 1
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+aD<<(uint(aE)%32)))))
	g = bP + bR<<(uint(aE)%32)
b:
	t = g
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = 0
	if t != 0 {
		goto Q
	}
	aH = aG
R:
	if aH == 0 {
		goto S
	}
	if aF != -122 {
		R = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = -122
	R = t
i:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	S = R
	aI = bS
	aJ = 0
T:
	if aI&255 == 0 {
		goto j
	}
	if e == S {
		goto j
	}
	Fn26161(m, S, e, c, l3)
	a = m.M
j:
	if l0 == 0 {
		A = aJ
		goto k
	}
	aK = b + 272
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aN == aM {
		z = aK
		goto f
	}
	T = aL
	j = aN
	aO = aM
	u = aK
U:
	k = T + 1
	if base.I32_extend8_s(j) < 0 {
		goto l
	}
	aP = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255)+uint32(_consts[146]))))
	switch aQ {
	case 0:
		goto l
	case 1:
		goto V
	case 2:
		h = k
		l = j
		n = aP
		goto d
	default:
	}
	h = k
	l = aQ
	n = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(l)
	aU = u + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aV != 0 {
		T = h
		j = aV
		aO = n
		u = aU
		goto U
	}
	z = aU
f:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bX)
	aW = 34
	v = 17
	aX = 0
W:
	aY = v << 3
	bY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[147])))
	aZ = Fn27948(m, b+272, bY)
	a = m.M
	if aZ < 0 {
		ab = v
		ac = aX
		goto m
	}
	if aZ != 0 {
		ab = aW
		ac = v
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[148])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[149])))
	A = b0
k:
	if A != 0 {
		o = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	Fn26494(m, 25707048)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto e
	}
	b2 = Fn26153(m, c, l3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn27779(m, b4)
	a = m.M
	a1 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b5 <= a1 {
		goto X
	}
	a2 = a1
Y:
	o = a2
c:
	m.G0 = b + 336
	return o
u:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 5
		o = d
		goto c
	}
	af = b + 48
	ag = b + 108
	goto w
x:
	B = Fn26160(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	if B == 0 {
		goto Z
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ai)
	a7 = *(*int32)(unsafe.Add(a, _consts[152]))
	S = B
	aI = ai
	aJ = a7
	goto T
e:
	return 0
Z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	o = 0
	goto c
y:
	if aj != 85 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a8 != 84 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if a9 == 70 {
		goto z
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9164328
	o = 24292156
	goto c
B:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bf != 0 {
		goto a
	}
	goto n
A:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bd != 56 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if be != 0 {
		goto a
	}
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	t = 0
	goto P
o:
	I = -1
	goto M
D:
	bl = Fn27955(m, f)
	a = m.M
	if !(60 <= uint32(bl)) {
		bm = Fn26184(m, C, f)
		a = m.M
		D = bm
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 15
	goto o
G:
	bq = Fn26185(m, D, bn+aq<<1)
	a = m.M
	E = bq
	goto H
h:
	at = int32(uint32(G+H) >> 1)
	if p != at {
		p = at
		ao = G
		ap = H
		goto F
	}
	goto o
I:
	*(*int32)(unsafe.Add(a, uint32(i))) = -122
	goto J
K:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	bu = base.B2i32(bt == 0) | int32(uint32(F&16384)>>14)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bu)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	as = bv
	goto L
N:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bx != 120 {
		g = d
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if by != 45 {
		g = d
		goto b
	}
	bz = Fn26186(m, i)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	if bz == 0 {
		g = d
		goto b
	}
	x = f + 2
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bB == 0 {
		g = d
		goto b
	}
	bC = m.G0
	J = bC + -64
	m.G0 = J
	au = *(*int32)(unsafe.Add(a, _consts[138]))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if av != 0 {
		goto aa
	}
	K = x
ab:
	aw = *(*int32)(unsafe.Add(a, _consts[139]))
	bF = *(*int32)(unsafe.Add(a, _consts[140]))
	bG = *(*int32)(unsafe.Add(a, _consts[141]))
	bH = *(*int32)(unsafe.Add(a, _consts[142]))
	q = int32(uint32(aw) >> 1)
	ax = aw
	ay = 0
ac:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(bG+q<<1))))
	if av == 0 {
		goto ad
	}
	bJ = Fn27948(m, K, bH+az<<1)
	a = m.M
	L = bJ
ae:
	if L < 0 {
		O = q
		P = ay
		goto p
	}
	if L != 0 {
		O = ax
		P = q
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, _consts[143]))
	aA = bK + q<<1
	N = int32(*(*int16)(unsafe.Add(a, uint32(aA))))
	if N < 0 {
		goto af
	}
ag:
	if w != 0 {
		goto ah
	}
	aB = N
ai:
	Q = aB & 4095
aj:
	m.G0 = J - -64
	bO = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(bO) <= uint32(Q) {
		g = d
		goto b
	}
	aD = Q
	goto O
q:
	Q = -1
	goto aj
aa:
	bD = Fn27955(m, x)
	a = m.M
	if !(60 <= uint32(bD)) {
		bE = Fn26184(m, J, x)
		a = m.M
		K = bE
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 15
	goto q
ad:
	bI = Fn26185(m, K, bF+az<<1)
	a = m.M
	L = bI
	goto ae
p:
	aC = int32(uint32(O+P) >> 1)
	if q != aC {
		q = aC
		ax = O
		ay = P
		goto ac
	}
	goto q
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = -122
	goto ag
ah:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	bM = base.B2i32(bL == 0) | int32(uint32(N&16384)>>14)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	aB = bN
	goto ai
Q:
	aH = base.B2i32(aF <= aG)
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	R = e
	goto i
g:
	h = r
	l = y
	n = aa
	goto d
ak:
	aa = 1
	goto g
r:
	if W&255 == 0 {
		z = u
		goto f
	}
	r = T + 2
	y = W
al:
	if base.I32_extend8_s(y) < 0 {
		goto s
	}
	X = 0
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y&255)+uint32(_consts[146]))))
	switch aS {
	case 0:
		goto s
	case 1:
		goto am
	case 2:
		goto ak
	default:
		h = r
		l = aS
		n = X
		goto d
	}
V:
	if aO&255 != 0 {
		h = k
		l = j
		n = aP
		goto d
	}
	U = 0
	V = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if V < U {
		h = k
		l = j
		n = U
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[146]))))
	aR = 1
	if uint32(aR) < uint32((bU-aR)&255) {
		h = k
		l = j
		n = U
		goto d
	}
	W = V
	goto r
l:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	W = bT
	goto r
an:
	z = u
	goto f
t:
	if Z&255 != 0 {
		r = r + 1
		y = Z
		goto al
	}
	goto an
s:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = bW
	goto t
am:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if Y < 0 {
		aa = X
		goto g
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[146]))))
	aT = 1
	if uint32((bV-aT)&255) <= uint32(aT) {
		Z = Y
		goto t
	}
	aa = X
	goto g
ao:
	A = 0
	goto k
m:
	a0 = int32(uint32(ab+ac) >> 1)
	if v != a0 {
		aW = ab
		v = a0
		aX = ac
		goto W
	}
	goto ao
X:
	a2 = b2
	goto Y
}
func Fn26160(m *base.Module) int32 {
	a := m.M
	var aQ, cb, e, cc, aR, cd, aS, A, ce, cf, aT, aU, B, aV, cg, aW int32
	var ch, aX, aY, aZ, o, a0, ci, a1, cj, Z, aa, a2, a3, a4, d, ck int32
	var I, ab, a5, a6, a7, ac, a8, a9, ba, ad, bb, bc, bd, be, ae, bf int32
	var f, g, p, C, cl, af, J, K, ag, bg, ah, bh, bi, ai, L, N int32
	var aj, bj, bk, bl, ak, O, al, bm, am, bn, bo, an, h, q, cm, bp int32
	var bq, br, cn, r, P, D, ao, bs, bt, bu, ap, bv, bw, bx, aq, by int32
	var bz, bA, ar, bB, i, j, s, E, co, as, Q, R, at, bC, au, bD int32
	var bE, av, S, T, aw, bF, bG, bH, ax, U, ay, bI, az, bJ, bK, aA int32
	var k, t, bL, bM, bN, cp, aB, cq, cr, cs, ct, V, l, cu, cv, bO int32
	var cw, F, cx, cy, cz, bP, c, y, bQ, cA, b, cB, aC, bR, bS, cC int32
	var aD, W, cD, cE, aE, aF, bT, bU, aG, u, bV, G, v, bW, bX, cF int32
	var aH, aI, cG, bY, aJ, z, X, aK, bZ, aL, cH, b0, cI, aM, aN, n int32
	var w, x, b1, b2, Y, cJ, b3, H, b4, b5, cK, b6, cL, cM, aO, aP int32
	var b7, b8, cN, cO, cP, cQ, cR, b9, ca int32
	var cS, cT, cU, cV int64
	aQ = 0
	cb = m.G0
	e = cb - 16
	m.G0 = e
	Fn26494(m, 25707048)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[153]))
	cd = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn27779(m, cd)
	a = m.M
	if aR == 0 {
		goto z
	}
	b9 = aR
A:
	m.G0 = e + 16
	return b9
a:
	return 0
z:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aS
	A = 9088657
	Fn26494(m, aS)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, _consts[154]))
	if cf == 0 {
		goto B
	}
C:
	ct = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn27779(m, ct)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[154]))
	if V == 0 {
		c = A
		y = aQ
		goto e
	}
	l = Fn26126(m, V, e+12)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < cv {
		F = V
		goto k
	}
	if l == 0 {
		F = V
		goto k
	}
	bO = Fn26134(m, l, e+12)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if bO == 0 {
		c = A
		y = l
		goto e
	}
	F = bO
k:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cx == 0 {
		c = A
		y = l
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < cy {
		c = A
		y = l
		goto e
	}
	if l == 0 {
		c = A
		y = l
		goto e
	}
	cz = Fn27955(m, F)
	a = m.M
	if 60 < uint32(cz) {
		goto D
	}
	bP = F
E:
	c = bP
	y = l
e:
	bQ = e + 12
	cA = m.G0
	b = cA - 320
	m.G0 = b
	cB = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	cT = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	aC = Fn27955(m, c)
	a = m.M
	bR = 44
	bS = Fn27947(m, c, bR)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if cC == bR {
		goto F
	}
	aD = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if aD != 0 {
		goto H
	}
	aE = c
I:
	aF = 0
	bT = b + 256
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bU == aF {
		Y = bT
		goto h
	}
	aG = aE
	u = bU
	bV = aF
	G = bT
J:
	v = aG + 1
	if base.I32_extend8_s(u) < 0 {
		goto l
	}
	bW = 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u&255)+uint32(_consts[146]))))
	switch bX {
	case 0:
		goto l
	case 1:
		goto K
	case 2:
		n = v
		w = u
		x = bW
		goto b
	default:
	}
	n = v
	w = bX
	x = 0
b:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(w)
	b1 = G + 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if b2 != 0 {
		aG = n
		u = b2
		bV = x
		G = b1
		goto J
	}
	Y = b1
h:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cJ)
	b3 = 34
	H = 17
	b4 = aQ
L:
	b5 = H << 3
	cK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[147])))
	b6 = Fn27948(m, b+256, cK)
	a = m.M
	if b6 < 0 {
		aO = H
		aP = b4
		goto m
	}
	if b6 != 0 {
		aO = b3
		aP = H
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[148])))
	cM = *(*int32)(unsafe.Add(a, uint32(cL<<2)+uint32(_consts[149])))
	b8 = cM
M:
	Fn26494(m, 25707048)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(base.B2i32(aD != aF))
	*(*int32)(unsafe.Add(a, _consts[152])) = b8
	if aC != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[153])) = 25706976
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[156]))) = uint8(cO)
	Fn26125(m, 21, 17882)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn27779(m, cQ)
	a = m.M
P:
	m.G0 = b + 320
	Fn26128(m, y)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	b9 = c
	goto A
B:
	aT = *(*int32)(unsafe.Add(a, _consts[157]))
	if aT == 0 {
		goto Q
	}
	aa = aT
R:
	base.MemoryFill(m, int32(25706144), int32(0), int32(100))
	a2 = *(*int32)(unsafe.Add(a, _consts[158]))
	if a2 != 0 {
		goto S
	}
	a3 = 25709480
	*(*int32)(unsafe.Add(a, _consts[158])) = a3
	a4 = a3
T:
	d = Fn27814(m, 14, a4)
	a = m.M
	if d == 0 {
		goto n
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ck == 0 {
		goto n
	}
	I = 25706144
	ab = 100
	if (I^d)&3 != 0 {
		goto U
	}
	if d&3 == 0 {
		goto V
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(a5)
	if a5 == 0 {
		goto W
	}
	a6 = 25706145
	a7 = 99
	ac = d + 1
	if ac&3 == 0 {
		goto X
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(a8)
	if a8 == 0 {
		h = a7
		q = a6
		goto c
	}
	a9 = 25706146
	ba = 98
	ad = d + 2
	if ad&3 == 0 {
		goto Y
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(bb)
	if bb == 0 {
		h = ba
		q = a9
		goto c
	}
	bc = 3
	bd = 25706147
	be = 97
	ae = d + bc
	if ae&bc == 0 {
		goto Z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, _consts[162])) = uint8(bf)
	if bf == 0 {
		h = be
		q = bd
		goto c
	}
	f = 96
	g = 25706148
	p = d + 4
	C = 1
f:
	if C == 0 {
		an = g
		goto o
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cl == 0 {
		goto aa
	}
	if uint32(f) < 4 {
		L = f
		N = g
		aj = p
		goto p
	}
	af = f
	J = g
	K = p
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	bg = -2139062144
	if (16843008-ag|ag)&bg != bg {
		bj = af
		bk = J
		bl = K
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag
	ah = 4
	bh = J + ah
	bi = K + ah
	ai = af - ah
	if 3 < uint32(ai) {
		af = ai
		J = bh
		K = bi
		goto ab
	}
	L = ai
	N = bh
	aj = bi
p:
	if L == 0 {
		an = N
		goto o
	}
	bj = L
	bk = N
	bl = aj
ac:
	ak = bj
	O = bk
	al = bl
ad:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bm)
	if bm == 0 {
		goto ae
	}
	am = 1
	bn = O + am
	bo = ak - am
	if bo != 0 {
		ak = bo
		O = bn
		al = al + am
		goto ad
	}
	an = bn
o:
	h = 0
	q = an
c:
	if h != 0 {
		goto af
	}
ag:
	cm = 0
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(cm)
q:
	*(*int32)(unsafe.Add(a, _consts[154])) = 25706144
	goto C
Q:
	aU = 0
	B = Fn27818(m, 0, aU)
	a = m.M
	if B == aU {
		goto r
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aV != 67 {
		goto ah
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	aW = 0 - cg
ai:
	if aW == 0 {
		goto r
	}
	ch = Fn27948(m, 9012803, B)
	a = m.M
	if ch != 0 {
		o = B
		goto i
	}
r:
	aX = Fn27753(m, 9081751)
	a = m.M
	if aX != 0 {
		o = aX
		goto i
	}
	aY = Fn27753(m, 9107926)
	a = m.M
	if aY != 0 {
		o = aY
		goto i
	}
	aZ = Fn27753(m, 9097726)
	a = m.M
	if aZ == 0 {
		goto s
	}
	o = aZ
i:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a0 != 67 {
		goto aj
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	a1 = 0 - ci
ak:
	if a1 == 0 {
		goto s
	}
	cj = Fn27948(m, 9012803, o)
	a = m.M
	if cj != 0 {
		Z = o
		goto al
	}
s:
	Z = 9012797
al:
	*(*int32)(unsafe.Add(a, _consts[157])) = Z
	aa = Z
	goto R
ah:
	aW = 67 - aV
	goto ai
aj:
	a1 = 67 - a0
	goto ak
n:
	bp = 0
	base.MemoryFill(m, int32(25706144), bp, int32(100))
	if aa == bp {
		goto t
	}
	bq = 46
	br = Fn27947(m, aa, bq)
	a = m.M
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cn == bq {
		goto am
	}
	r = 0
an:
	if r == 0 {
		goto t
	}
	P = 25706144
	D = r + 1
	ao = 100
	if (P^D)&3 != 0 {
		goto ao
	}
	if D&3 == 0 {
		goto ap
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(bs)
	if bs == 0 {
		goto aq
	}
	bt = 25706145
	bu = 99
	ap = r + 2
	if ap&3 == 0 {
		goto ar
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(bv)
	if bv == 0 {
		k = bu
		t = bt
		goto d
	}
	bw = 25706146
	bx = 98
	ca = 3
	aq = r + ca
	if aq&ca == 0 {
		goto as
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(by)
	if by == 0 {
		k = bx
		t = bw
		goto d
	}
	bz = 25706147
	bA = 97
	ar = r + 4
	if ar&3 == 0 {
		goto at
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, _consts[162])) = uint8(bB)
	if bB == 0 {
		k = bA
		t = bz
		goto d
	}
	i = 96
	j = 25706148
	s = r + 5
	E = 1
g:
	if E == 0 {
		aA = j
		goto u
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if co == 0 {
		goto au
	}
	if uint32(i) < 4 {
		S = i
		T = j
		aw = s
		goto v
	}
	as = i
	Q = j
	R = s
av:
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	bC = -2139062144
	if (16843008-at|at)&bC != bC {
		bF = as
		bG = Q
		bH = R
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at
	au = 4
	bD = Q + au
	bE = R + au
	av = as - au
	if 3 < uint32(av) {
		as = av
		Q = bD
		R = bE
		goto av
	}
	S = av
	T = bD
	aw = bE
v:
	if S == 0 {
		aA = T
		goto u
	}
	bF = S
	bG = T
	bH = aw
aw:
	ax = bF
	U = bG
	ay = bH
ax:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bI)
	if bI == 0 {
		goto ay
	}
	az = 1
	bJ = U + az
	bK = ax - az
	if bK != 0 {
		ax = bK
		U = bJ
		ay = ay + az
		goto ax
	}
	aA = bJ
u:
	k = 0
	t = aA
d:
	if k != 0 {
		goto az
	}
aA:
	bL = 0
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(bL)
	bM = 64
	bN = Fn27947(m, 25706144, bM)
	a = m.M
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if cp == bM {
		goto aB
	}
	aB = bL
aC:
	if aB != 0 {
		goto aD
	}
aE:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if cr != 0 {
		goto q
	}
t:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(cs)
	cS = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, _consts[159])) = cS
	goto q
S:
	a4 = a2
	goto T
U:
	L = ab
	N = I
	aj = d
	goto p
V:
	f = ab
	g = I
	p = d
	C = 1
	goto f
W:
	h = ab
	q = I
	goto c
X:
	f = a7
	g = a6
	p = ac
	C = 1
	goto f
Y:
	f = ba
	g = a9
	p = ad
	C = 1
	goto f
Z:
	f = be
	g = bd
	p = ae
	C = 1
	goto f
aa:
	h = f
	q = g
	goto c
ae:
	h = ak
	q = O
	goto c
af:
	base.MemoryFill(m, q, int32(0), h)
	goto ag
am:
	r = br
	goto an
ao:
	S = ao
	T = P
	aw = D
	goto v
ap:
	i = ao
	j = P
	s = D
	E = 1
	goto g
aq:
	k = ao
	t = P
	goto d
ar:
	i = bu
	j = bt
	s = ap
	E = 1
	goto g
as:
	i = bx
	j = bw
	s = aq
	E = 1
	goto g
at:
	i = bA
	j = bz
	s = ar
	E = 1
	goto g
au:
	k = i
	t = j
	goto d
ay:
	k = ax
	t = U
	goto d
az:
	base.MemoryFill(m, t, int32(0), k)
	goto aA
aB:
	aB = bN
	goto aC
aD:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cq)
	goto aE
D:
	bP = 9088657
	goto E
F:
	aD = bS
	goto G
H:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(W)
	Fn26161(m, c, b+32, b, bQ)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if W < cD {
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = cE
	goto I
j:
	n = z
	w = X
	x = aN
	goto b
aF:
	aN = 1
	goto j
w:
	if aJ&255 == 0 {
		Y = G
		goto h
	}
	z = aG + 2
	X = aJ
aG:
	if base.I32_extend8_s(X) < 0 {
		goto x
	}
	aK = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(X&255)+uint32(_consts[146]))))
	switch bZ {
	case 0:
		goto x
	case 1:
		goto aH
	case 2:
		goto aF
	default:
		n = z
		w = bZ
		x = aK
		goto b
	}
K:
	if bV&255 != 0 {
		n = v
		w = u
		x = bW
		goto b
	}
	aH = 0
	aI = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aI < aH {
		n = v
		w = u
		x = aH
		goto b
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[146]))))
	bY = 1
	if uint32(bY) < uint32((cG-bY)&255) {
		n = v
		w = u
		x = aH
		goto b
	}
	aJ = aI
	goto w
l:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aJ = cF
	goto w
aI:
	Y = G
	goto h
y:
	if aM&255 != 0 {
		z = z + 1
		X = aM
		goto aG
	}
	goto aI
x:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aM = cI
	goto y
aH:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if aL < 0 {
		aN = aK
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[146]))))
	b0 = 1
	if uint32((cH-b0)&255) <= uint32(b0) {
		aM = aL
		goto y
	}
	aN = aK
	goto j
aJ:
	b8 = 0
	goto M
m:
	b7 = int32(uint32(aO+aP) >> 1)
	if H != b7 {
		b3 = aO
		H = b7
		b4 = aP
		goto L
	}
	goto aJ
N:
	base.MemoryCopy(m, int32(25706976), c, aC)
	goto O
}
func Fn26199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bi, c8, b, bj, c9, da, e, bk, as, db, dc, dd, de, g, bl, df int32
	var bm, bn, bo, d, f, bp, aa, bq, dg, dh, h, br, bs, bt, bu, bv int32
	var bw, bx, di, dj, dk, at, ab, dl, B, dm, dn, N, do, by, n, O int32
	var dp, au, dq, dr, bz, av, ds, dt, bA, aw, bB, du, ax, ay, az, ac int32
	var c, i, aA, bC, C, aB, dv, ad, dw, dx, ae, dy, dz, bD, dA, bE int32
	var bF, dB, bG, bH, aC, bI, bJ, bK, bL, bM, w, bN, P, dC, bO, x int32
	var dD, aD, dE, dF, aE, bP, dG, dH, aF, bQ, bR, bS, dI, D, aG, dJ int32
	var af, dK, dL, ag, dM, dN, bT, dO, bU, bV, dP, bW, bX, aH, bY, bZ int32
	var b0, b1, b2, y, dQ, Q, dR, aI, dS, dT, b3, aJ, dU, dV, b4, aK int32
	var b5, b6, dW, dX, b7, u, ah, dY, E, dZ, d0, R, d1, b8, o, S int32
	var d2, aL, d3, d4, b9, aM, d5, d6, ca, aN, cb, d7, ai, aj, j, ak int32
	var d8, F, d9, ea, T, eb, cc, p, U, ec, aO, ed, ee, cd, aP, ef int32
	var eg, ce, aQ, cf, eh, aR, G, k, al, ei, H, ej, ek, V, el, cg int32
	var q, W, em, aS, en, eo, ch, aT, ep, eq, ci, aU, cj, er, aV, am int32
	var ck, an, aW, aX, aY, aZ, es, et, v, ao, eu, I, ev, ew, X, ex int32
	var cl, r, Y, ey, a0, ez, eA, cm, a1, eB, eC, cn, a2, co, eD, a3 int32
	var J, cp, cq, K, a4, eE, ap, eF, eG, aq, eH, eI, cr, eJ, cs, ct int32
	var eK, cu, cv, a5, cw, cx, cy, cz, cA, z, cB, Z, eL, a6, eM, eN int32
	var cC, a7, eO, eP, cD, a8, cE, eQ, L, eR, cF, cG, cH, cI, cJ, l int32
	var eS, cK, eT, ar, a9, ba, eU, bb, cL, eV, bc, cM, bd, A, cN, cO int32
	var cP, be, bf, cQ, eW, bg, cR, cS, cT, cU, cV, cW, s, t, cX, eX int32
	var cY, eY, cZ, eZ, c0, e0, c1, e1, c2, e2, c3, e3, c4, e4, bh, c5 int32
	var c6, e5 int32
	var c7 int64
	bi = 0
	c8 = m.G0
	b = c8 - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c9) <= uint32(bj) {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(da)+8))
	bk = bj
	as = bi
ag:
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < db {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dd) <= uint32(dc) {
		goto ah
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(g)
	if g&65408 == 128 {
		goto ai
	}
	bm = g - 128
	if uint32(bm&65535) < 65440 {
		bn = bm
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(g)
	l = 1
a:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eS + 2
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cK) < uint32(eT) {
		goto aj
	}
	bd = b + 21
	A = l
ak:
	if A <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(cN)+63)) = uint8(A)
	cO = cN + 76
	cP = A & 7
	if cP == 0 {
		goto al
	}
	be = bd
	bf = cO
	cQ = cP
am:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(eW)
	bg = 1
	cR = bf + bg
	cS = be + bg
	cT = cQ - bg
	if cT != 0 {
		be = cS
		bf = cR
		cQ = cT
		goto am
	}
	cU = cS
	cV = cR
	cW = A & -8
an:
	if uint32(A) < 8 {
		goto b
	}
	s = cU
	t = cV
	cX = cW
ao:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(eX)
	cY = 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(s+cY))))
	*(*uint8)(unsafe.Add(a, uint32(t+cY))) = uint8(eY)
	cZ = 2
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+cZ))))
	*(*uint8)(unsafe.Add(a, uint32(t+cZ))) = uint8(eZ)
	c0 = 3
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c0))))
	*(*uint8)(unsafe.Add(a, uint32(t+c0))) = uint8(e0)
	c1 = 4
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c1))))
	*(*uint8)(unsafe.Add(a, uint32(t+c1))) = uint8(e1)
	c2 = 5
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c2))))
	*(*uint8)(unsafe.Add(a, uint32(t+c2))) = uint8(e2)
	c3 = 6
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c3))))
	*(*uint8)(unsafe.Add(a, uint32(t+c3))) = uint8(e3)
	c4 = 7
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c4))))
	*(*uint8)(unsafe.Add(a, uint32(t+c4))) = uint8(e4)
	bh = 8
	c5 = cX - bh
	if c5 != 0 {
		s = s + bh
		t = t + bh
		cX = c5
		goto ao
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(de)
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c6) < uint32(e5) {
		bk = c6
		as = as + 1
		goto ag
	}
l:
	m.G0 = b + 32
	return
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto l
t:
	bo = b + 21
	d = g & 65535
	if 25 < uint32(d) {
		f = bo
		goto u
	}
	if int32(1)<<(uint(d)%32)&33564161 == 0 {
		f = bo
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(g)
	f = b + 22
u:
	if uint32(d) < 26 {
		goto ap
	}
aq:
	aa = 24287082
ar:
	bq = aa + 6
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aa+8))))
	if uint32(dg) < uint32(d) {
		aa = bq
		goto ar
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32(d) < uint32(dh) {
		goto v
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(aa+10))))
	switch h - 15 {
	case 0:
		goto as
	default:
	case 5:
		goto v
	}
	if 19 < uint32(h) {
		c = f
		i = h
		goto at
	}
	ab = 0
	dl = m.G0
	B = dl - 16
	m.G0 = B
	dm = *(*int32)(unsafe.Add(a, uint32(e+h<<2)))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	N = Fn26291(m, dm, dn, B+12, ab)
	a = m.M
	if ab < N {
		goto au
	}
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(du)
	ax = ab
w:
	m.G0 = B + 16
	ay = f
	az = h
	ac = ax
x:
	if ac != 0 {
		l = ac
		goto a
	}
	c = ay
	i = az
at:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if aA == 1 {
		goto m
	}
	if base.B2i32(i == 128)&base.B2i32(uint32(aA) < 16) != 0 {
		goto n
	}
	switch i - 129 {
	case 0:
		goto av
	case 1:
		goto n
	default:
	}
m:
	aj = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if j == aj {
		G = aj
		goto o
	}
	if base.B2i32(i == 128)&base.B2i32(uint32(j) < 16) != 0 {
		goto p
	}
	switch i - 129 {
	case 0:
		goto aw
	case 1:
		goto p
	default:
		G = aj
	}
o:
	if G != 0 {
		am = G
		goto y
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if k == 0 {
		am = G
		goto y
	}
	if base.B2i32(i == 128)&base.B2i32(uint32(k) < 16) != 0 {
		goto z
	}
	if i == 130 {
		goto z
	}
	if base.B2i32(i == 129)&base.B2i32(15 < uint32(k)) == 0 {
		goto ax
	}
z:
	al = 0
	ei = m.G0
	H = ei - 16
	m.G0 = H
	ej = *(*int32)(unsafe.Add(a, uint32(e+k<<2)))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	V = Fn26291(m, ej, ek, H+12, al)
	a = m.M
	if al < V {
		goto ay
	}
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(k+b))) = uint8(er)
	aV = al
A:
	m.G0 = H + 16
	am = aV
y:
	if am != 0 {
		l = am
		goto a
	}
ax:
	if uint32((i+127)&255) < 2 {
		goto az
	}
	ck = 11
aA:
	if i != 129 {
		goto aB
	}
	an = 16
aC:
	aW = e + an<<2
	aX = b + an
	aY = an
aD:
	aZ = 0
	es = *(*int32)(unsafe.Add(a, uint32(aW)))
	if es == aZ {
		J = aZ
		goto B
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if et != 0 {
		J = aZ
		goto B
	}
	v = aY & 255
	ao = 0
	eu = m.G0
	I = eu - 16
	m.G0 = I
	ev = *(*int32)(unsafe.Add(a, uint32(e+v<<2)))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	X = Fn26291(m, ev, ew, I+12, ao)
	a = m.M
	if ao < X {
		goto aE
	}
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(v+b))) = uint8(eD)
	a3 = ao
C:
	m.G0 = I + 16
	J = a3
B:
	if J == 0 {
		goto aF
	}
aG:
	if i == 129 {
		L = J
		goto c
	}
	if J != 0 {
		L = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = b + 28
	if 65536 <= d {
		goto aH
	}
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(K)+52))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+200)))
	switch eF {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
		cA = -1
	}
aL:
	z = cA
q:
	if 0 < z {
		goto aM
	}
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eQ)
	L = 0
c:
	if L != 0 {
		l = L
		goto a
	}
	eR = 20
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eR)
	cF = 255
	cG = int32(uint32(g)>>8) & cF
	cH = g & cF
	if cH != 0 {
		goto aN
	}
	cI = cG
aO:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cI)
	if cH != 0 {
		goto aP
	}
	cJ = -10
aQ:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cJ)
	l = c - b - 18
	goto a
ai:
	bl = g & 255
	switch bl - 167 {
	case 0, 1, 9, 10, 13, 15, 48:
		goto D
	case 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47:
		goto aR
	default:
	}
	if bl == 247 {
		goto D
	}
aR:
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(df)
D:
	bn = g - 128
	goto t
ap:
	bp = 1
	if int32(base.Ui32(int32(33564161))>>(uint(d)%32))&bp != 0 {
		l = bp
		goto a
	}
	goto aq
as:
	if uint32(d) <= 31 {
		goto aS
	}
	if 32 < uint32(bn&65535) {
		at = f
		goto aT
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g)
	dk = 15
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dk)
aU:
	at = f + 2
aT:
	ay = at
	az = 15
	ac = at - (b + 21)
	goto x
v:
	br = 20
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(br)
	bs = 255
	bt = int32(uint32(g)>>8) & bs
	bu = g & bs
	if bu != 0 {
		goto aV
	}
	bv = bt
aW:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bv)
	if bu != 0 {
		goto aX
	}
	bw = -10
aY:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bw)
	bx = f + 3
	ay = bx
	az = br
	ac = bx - (b + 21)
	goto x
aV:
	bv = g
	goto aW
aX:
	bw = bt
	goto aY
aS:
	di = 15
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(di)
	dj = g | 32
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(dj)
	goto aU
au:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(h)
	if h == 0 {
		n = f
		goto d
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if do == h {
		n = f
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(h)
	by = f + 1
	if uint32(h) < 16 {
		n = by
		goto d
	}
	if N != 1 {
		n = by
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(h)
	n = f + 2
d:
	O = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if N == 1 {
		goto aZ
	}
a0:
	switch N - 1 {
	case 0:
		bA = O
		aw = n
		goto E
	case 1:
		bz = O
		av = n
		goto F
	case 2:
		au = n
		goto G
	case 3:
		goto a1
	default:
		bB = n
	}
a2:
	ax = bB - f
	goto w
aZ:
	if O&(int32(224)<<(uint(N<<3-8)%32)) == 0 {
		ax = ab
		goto w
	}
	goto a0
E:
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bA)
	bB = aw + 1
	goto a2
F:
	ds = int32(uint32(bz) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bA = dt
	aw = av + 1
	goto E
G:
	dq = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bz = dr
	av = au + 1
	goto F
a1:
	dp = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dp)
	au = n + 1
	goto G
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if uint32(bC) <= 15 {
		goto a3
	}
	b7 = bC
a4:
	u = b7 & 255
	ah = 0
	dY = m.G0
	E = dY - 16
	m.G0 = E
	dZ = *(*int32)(unsafe.Add(a, uint32(e+u<<2)))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	R = Fn26291(m, dZ, d0, E+12, ah)
	a = m.M
	if ah < R {
		goto a5
	}
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(u+b))) = uint8(d7)
	ai = ah
H:
	m.G0 = E + 16
	if ai != 0 {
		l = ai
		goto a
	}
	goto m
av:
	if uint32(aA) < 16 {
		goto m
	}
	goto n
a3:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = b + 28
	if 65536 <= d {
		goto a6
	}
a7:
	ad = *(*int32)(unsafe.Add(a, uint32(C)+52))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+200)))
	switch dw {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
		bM = -1
	}
ba:
	w = bM
r:
	if 0 < w {
		goto bb
	}
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dI)
I:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = b + 28
	if 65536 <= d {
		goto bc
	}
bd:
	af = *(*int32)(unsafe.Add(a, uint32(D)+52))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+200)))
	switch dK {
	case 0:
		goto be
	case 1:
		goto bf
	default:
		b2 = -1
	}
bg:
	y = b2
s:
	if 0 < y {
		goto bh
	}
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dW)
J:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	b7 = dX
	goto a4
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+224))
	if bJ == 0 {
		goto bi
	}
	bK = Fn26182(m, bJ, d, aB, 0)
	a = m.M
	bL = bK >> 31
	bM = bK ^ bL - bL
	goto ba
a6:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+201)))
	if dv&1 == 0 {
		goto e
	}
	goto a7
a9:
	dA = *(*int32)(unsafe.Add(a, uint32(C)+188))
	bE = 2
	bF = 1
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ad+d>>10<<(uint(bF)%32)))))
	bG = *(*int32)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>(uint(bE)%32))&252+dB<<(uint(bE)%32))))
	bH = d & 15
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(dA+bG<<5&2097120+bH<<(uint(bF)%32)))))
	if int32(uint32(bG)>>(uint(bH)%32))&65536 == 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if uint32(aC) < 256 {
		goto bl
	}
	bI = 2
bm:
	w = bI
	goto r
a8:
	dx = *(*int32)(unsafe.Add(a, uint32(C)+188))
	ae = 1
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ad+d>>10<<(uint(ae)%32)))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>3)&126+dy<<(uint(ae)%32)))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(dx+d&15<<(uint(ae)%32)+dz<<(uint(ae)%32)))))
	if uint32(bD&65535) < 3072 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bD & 255
	w = 1
	goto r
bj:
	if uint32(d-57344) < 6400 {
		goto bn
	}
	if 131071 < uint32(d-983040) {
		goto e
	}
bn:
	if aC == 0 {
		goto e
	}
	goto bk
bl:
	bI = 1
	goto bm
bi:
	w = 0
	goto r
bb:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bN)
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if dC != bN {
		goto bo
	}
	x = c
bp:
	if w == 1 {
		goto bq
	}
br:
	switch w - 1 {
	case 0:
		aF = x
		bQ = P
		goto K
	case 1:
		aE = x
		bP = P
		goto L
	case 2:
		aD = x
		goto M
	case 3:
		goto bs
	default:
		bR = x
	}
bt:
	bS = bR - c
	if bS == 0 {
		goto I
	}
	l = bS
	goto a
bo:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bO)
	x = c + bO
	goto bp
bq:
	if P&(int32(224)<<(uint(w<<3-8)%32)) == 0 {
		goto I
	}
	goto br
K:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bQ)
	bR = aF + 1
	goto bt
L:
	dG = int32(uint32(bP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = aE + 1
	bQ = dH
	goto K
M:
	dE = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aE = aD + 1
	bP = dF
	goto L
bs:
	dD = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(dD)
	aD = x + 1
	goto M
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+224))
	if bZ == 0 {
		goto bu
	}
	b0 = Fn26182(m, bZ, d, aG, 0)
	a = m.M
	b1 = b0 >> 31
	b2 = b0 ^ b1 - b1
	goto bg
bc:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+201)))
	if dJ&1 == 0 {
		goto f
	}
	goto bd
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(D)+188))
	bU = 2
	bV = 1
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(af+d>>10<<(uint(bV)%32)))))
	bW = *(*int32)(unsafe.Add(a, uint32(af+int32(uint32(d)>>(uint(bU)%32))&252+dP<<(uint(bU)%32))))
	bX = d & 15
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(dO+bW<<5&2097120+bX<<(uint(bV)%32)))))
	if int32(uint32(bW)>>(uint(bX)%32))&65536 == 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if uint32(aH) < 256 {
		goto bx
	}
	bY = 2
by:
	y = bY
	goto s
be:
	dL = *(*int32)(unsafe.Add(a, uint32(D)+188))
	ag = 1
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(af+d>>10<<(uint(ag)%32)))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(af+int32(uint32(d)>>3)&126+dM<<(uint(ag)%32)))))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(dL+d&15<<(uint(ag)%32)+dN<<(uint(ag)%32)))))
	if uint32(bT&65535) < 3072 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bT & 255
	y = 1
	goto s
bv:
	if uint32(d-57344) < 6400 {
		goto bz
	}
	if 131071 < uint32(d-983040) {
		goto f
	}
bz:
	if aH == 0 {
		goto f
	}
	goto bw
bx:
	bY = 1
	goto by
bu:
	y = 0
	goto s
bh:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(dQ)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 1 {
		goto bA
	}
bB:
	switch y - 1 {
	case 0:
		b4 = Q
		aK = c
		goto N
	case 1:
		b3 = Q
		aJ = c
		goto O
	case 2:
		aI = c
		goto P
	case 3:
		goto bC
	default:
		b5 = c
	}
bD:
	b6 = b5 - c
	if b6 == 0 {
		goto J
	}
	l = b6
	goto a
bA:
	if Q&(int32(224)<<(uint(y<<3-8)%32)) == 0 {
		goto J
	}
	goto bB
N:
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(b4)
	b5 = aK + 1
	goto bD
O:
	dU = int32(uint32(b3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b4 = dV
	aK = aJ + 1
	goto N
P:
	dS = int32(uint32(Q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b3 = dT
	aJ = aI + 1
	goto O
bC:
	dR = int32(uint32(Q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dR)
	aI = c + 1
	goto P
a5:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(u)
	if u == 0 {
		o = c
		goto g
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if d1 == u {
		o = c
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
	b8 = c + 1
	if uint32(u) < 16 {
		o = b8
		goto g
	}
	if R != 1 {
		o = b8
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(u)
	o = c + 2
g:
	S = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if R == 1 {
		goto bE
	}
bF:
	switch R - 1 {
	case 0:
		ca = S
		aN = o
		goto Q
	case 1:
		b9 = S
		aM = o
		goto R
	case 2:
		aL = o
		goto S
	case 3:
		goto bG
	default:
		cb = o
	}
bH:
	ai = cb - c
	goto H
bE:
	if S&(int32(224)<<(uint(R<<3-8)%32)) == 0 {
		ai = ah
		goto H
	}
	goto bF
Q:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ca)
	cb = aN + 1
	goto bH
R:
	d5 = int32(uint32(b9) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ca = d6
	aN = aM + 1
	goto Q
S:
	d3 = int32(uint32(S) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b9 = d4
	aM = aL + 1
	goto R
bG:
	d2 = int32(uint32(S) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d2)
	aL = o + 1
	goto S
p:
	ak = 0
	d8 = m.G0
	F = d8 - 16
	m.G0 = F
	d9 = *(*int32)(unsafe.Add(a, uint32(e+j<<2)))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	T = Fn26291(m, d9, ea, F+12, ak)
	a = m.M
	if ak < T {
		goto bI
	}
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(j+b))) = uint8(eh)
	aR = ak
T:
	m.G0 = F + 16
	G = aR
	goto o
aw:
	if uint32(j) < 16 {
		G = aj
		goto o
	}
	goto p
bI:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(j)
	if j == 0 {
		p = c
		goto h
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if eb == j {
		p = c
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	cc = c + 1
	if uint32(j) < 16 {
		p = cc
		goto h
	}
	if T != 1 {
		p = cc
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	p = c + 2
h:
	U = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if T == 1 {
		goto bJ
	}
bK:
	switch T - 1 {
	case 0:
		ce = U
		aQ = p
		goto U
	case 1:
		cd = U
		aP = p
		goto V
	case 2:
		aO = p
		goto W
	case 3:
		goto bL
	default:
		cf = p
	}
bM:
	aR = cf - c
	goto T
bJ:
	if U&(int32(224)<<(uint(T<<3-8)%32)) == 0 {
		aR = ak
		goto T
	}
	goto bK
U:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ce)
	cf = aQ + 1
	goto bM
V:
	ef = int32(uint32(cd) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ce = eg
	aQ = aP + 1
	goto U
W:
	ed = int32(uint32(U) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cd = ee
	aP = aO + 1
	goto V
bL:
	ec = int32(uint32(U) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ec)
	aO = p + 1
	goto W
ay:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(k)
	if k == 0 {
		q = c
		goto i
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if el == k {
		q = c
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	cg = c + 1
	if uint32(k) < 16 {
		q = cg
		goto i
	}
	if V != 1 {
		q = cg
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(k)
	q = c + 2
i:
	W = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if V == 1 {
		goto bN
	}
bO:
	switch V - 1 {
	case 0:
		ci = W
		aU = q
		goto X
	case 1:
		ch = W
		aT = q
		goto Y
	case 2:
		aS = q
		goto Z
	case 3:
		goto bP
	default:
		cj = q
	}
bQ:
	aV = cj - c
	goto A
bN:
	if W&(int32(224)<<(uint(V<<3-8)%32)) == 0 {
		aV = al
		goto A
	}
	goto bO
X:
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(ci)
	cj = aU + 1
	goto bQ
Y:
	ep = int32(uint32(ch) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ci = eq
	aU = aT + 1
	goto X
Z:
	en = int32(uint32(W) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ch = eo
	aT = aS + 1
	goto Y
bP:
	em = int32(uint32(W) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(em)
	aS = q + 1
	goto Z
az:
	ck = 19
	goto aA
aB:
	an = 1
	goto aC
aE:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(v)
	if v == 0 {
		r = c
		goto j
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if ex == v {
		r = c
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	cl = c + 1
	if uint32(v) < 16 {
		r = cl
		goto j
	}
	if X != 1 {
		r = cl
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(v)
	r = c + 2
j:
	Y = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if X == 1 {
		goto bR
	}
bS:
	switch X - 1 {
	case 0:
		cn = Y
		a2 = r
		goto aa
	case 1:
		cm = Y
		a1 = r
		goto ab
	case 2:
		a0 = r
		goto ac
	case 3:
		goto bT
	default:
		co = r
	}
bU:
	a3 = co - c
	goto C
bR:
	if Y&(int32(224)<<(uint(X<<3-8)%32)) == 0 {
		a3 = ao
		goto C
	}
	goto bS
aa:
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(cn)
	co = a2 + 1
	goto bU
ab:
	eB = int32(uint32(cm) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cn = eC
	a2 = a1 + 1
	goto aa
ac:
	ez = int32(uint32(Y) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cm = eA
	a1 = a0 + 1
	goto ab
bT:
	ey = int32(uint32(Y) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ey)
	a0 = r + 1
	goto ac
aF:
	cp = 1
	cq = aY + cp
	if uint32(cq&255) <= uint32(ck) {
		aW = aW + 4
		aX = aX + cp
		aY = cq
		goto aD
	}
	goto aG
k:
	cx = *(*int32)(unsafe.Add(a, uint32(K)+224))
	if cx == 0 {
		goto bV
	}
	cy = Fn26182(m, cx, d, a4, 0)
	a = m.M
	cz = cy >> 31
	cA = cy ^ cz - cz
	goto aL
aH:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+201)))
	if eE&1 == 0 {
		goto k
	}
	goto aI
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+188))
	cs = 2
	ct = 1
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ap+d>>10<<(uint(ct)%32)))))
	cu = *(*int32)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>(uint(cs)%32))&252+eK<<(uint(cs)%32))))
	cv = d & 15
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(eJ+cu<<5&2097120+cv<<(uint(ct)%32)))))
	if int32(uint32(cu)>>(uint(cv)%32))&65536 == 0 {
		goto bW
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	if uint32(a5) < 256 {
		goto bY
	}
	cw = 2
bZ:
	z = cw
	goto q
aJ:
	eG = *(*int32)(unsafe.Add(a, uint32(K)+188))
	aq = 1
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(ap+d>>10<<(uint(aq)%32)))))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>3)&126+eH<<(uint(aq)%32)))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(eG+d&15<<(uint(aq)%32)+eI<<(uint(aq)%32)))))
	if uint32(cr&65535) < 3072 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr & 255
	z = 1
	goto q
bW:
	if uint32(d-57344) < 6400 {
		goto b0
	}
	if 131071 < uint32(d-983040) {
		goto k
	}
b0:
	if a5 == 0 {
		goto k
	}
	goto bX
bY:
	cw = 1
	goto bZ
bV:
	z = 0
	goto q
aM:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(cB)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == 1 {
		goto b1
	}
b2:
	switch z - 1 {
	case 0:
		cD = Z
		a8 = c
		goto ad
	case 1:
		cC = Z
		a7 = c
		goto ae
	case 2:
		a6 = c
		goto af
	case 3:
		goto b3
	default:
		cE = c
	}
b4:
	L = cE - c
	goto c
b1:
	if Z&(int32(224)<<(uint(z<<3-8)%32)) == 0 {
		L = cB
		goto c
	}
	goto b2
ad:
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cD)
	cE = a8 + 1
	goto b4
ae:
	eO = int32(uint32(cC) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(eO)
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cD = eP
	a8 = a7 + 1
	goto ad
af:
	eM = int32(uint32(Z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cC = eN
	a7 = a6 + 1
	goto ae
b3:
	eL = int32(uint32(Z) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eL)
	a6 = c + 1
	goto af
aN:
	cI = g
	goto aO
aP:
	cJ = cG
	goto aQ
aj:
	if l == 0 {
		goto b
	}
	ar = b + 21
	a9 = cK
	ba = 1 - l
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9 + 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(eU)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bb != 0 {
		goto b6
	}
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cL) < uint32(eV) {
		goto b8
	}
	bd = ar + 1
	A = 0 - ba
	goto ak
b6:
	*(*int32)(unsafe.Add(a, uint32(bb))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bb + 4
	goto b7
b8:
	bc = 1
	cM = ba + bc
	if cM == bc {
		goto b
	}
	ar = ar + bc
	a9 = cL
	ba = cM
	goto b5
al:
	cU = bd
	cV = cO
	cW = A
	goto an
}
