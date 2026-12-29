//go:build !arm64 && !amd64

package p73

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p72"
	"unsafe"
)

func Fn534(m *base.Module, l0 int32) int32 {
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
	Fn8929(m, ah, 2, 8956999, d)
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
		l = 9134417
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
	Fn8929(m, O, 2, 8809960, O)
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
	aW = Fn15030(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = Fn14691(m, aV, aU, 9113855)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn15031(m)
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
	c = Fn15918(m, v, 8992232)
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
	bi = Fn27949(m, c)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bi == 0 {
		D = ak
		goto l
	}
	Fn27950(m, c)
	a = m.M
	D = ak
l:
	if D < 0 {
		goto O
	}
	al = D
P:
	bj = Fn12044(m, al, f+48)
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
	o = Fn27972(m, f+192, 1, ap, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bu < 0 {
		goto Y
	}
	bw = Fn27949(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw == 0 {
		R = aq
		goto n
	}
	Fn27950(m, c)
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
	as = Fn16352(m)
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
	Fn15911(m, f+192, 1280)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn27952(m, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn16355(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		S = E
		goto r
	}
	Fn15026(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15027(m, 8986629, 178, 8831768)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	Fn15028(m, 36, 118, 8560526, f+32)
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
	bR = Fn16355(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		T = ax
		goto s
	}
	Fn446(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ay = 0
	Fn8929(m, ay, 2, 9291072, ay)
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
	b = Fn15710(m, bV, l, bW)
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
	cD = Fn15701(m, b)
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
	Fn446(m)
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
	da = Fn12073(m, p, e - -64)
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
	Fn15026(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn15027(m, 8986629, 194, 8831565)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = p
	Fn15028(m, 36, 122, 8560526, e+48)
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
	Fn446(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aN = 0
	Fn8929(m, aN, 2, 8789802, aN)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
u:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15665(m, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn15712(m, j)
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
	l = 9163849
	n = q
	goto c
I:
	k = 1035
	l = 9163828
	n = q
	goto c
H:
	k = 1087
	l = 9160673
	n = q
	goto c
G:
	k = 1034
	l = 9160650
	n = q
	goto c
F:
	k = 408
	l = 9129200
	n = q
	goto c
E:
	k = 28
	l = 9093927
	n = q
	goto c
D:
	k = 6
	l = 9134332
	n = 1
	goto c
K:
	ai = d + 16
	A = 0
	B = Fn27820(m, 9113855)
	a = m.M
	if B != 0 {
		goto al
	}
am:
	C = Fn27820(m, 9110675)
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
	a3 = Fn28022(m, C)
	a = m.M
	if 4096 <= uint32(a3+6) {
		u = A
		goto d
	}
	t = Fn28016(m, ai, C)
	a = m.M
	a4 = Fn28022(m, t)
	a = m.M
	a5 = 47
	*(*uint16)(unsafe.Add(a, uint32(a4+t))) = uint16(a5)
	a6 = Fn28022(m, t)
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
	a9 = Fn28022(m, B)
	a = m.M
	if 4096 <= uint32(a9+1) {
		u = A
		goto d
	}
	ba = Fn28016(m, ai, B)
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
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8986629, 106, 8831768)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	Fn15028(m, 36, 121, 8560526, f)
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
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8986629, 113, 8831768)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	Fn15028(m, 36, 113, 8560526, f+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn27952(m, c)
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
	bz = Fn27949(m, c)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bA & -49
	if bz == 0 {
		goto p
	}
	Fn27950(m, c)
	a = m.M
	goto p
q:
	au = Fn15829(m, 0, 5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if au == 0 {
		goto i
	}
	av = Fn16353(m, 0, au)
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
	bH = Fn16345(m, av, ar, o)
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
	Fn446(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	j = 0
	goto b
w:
	cU = Fn15705(m, J, d+12)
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
	Fn15026(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn15027(m, 8988908, 1277, 8507802)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 6, 147, aH, aH)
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
	Fn446(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	j = b
	goto b
af:
	bY = Fn15699(m, b)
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
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8982509, 22, 8724215)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aB = 0
	Fn15028(m, 6, 147, aB, aB)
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
	Fn446(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	j = b
	goto b
as:
	Fn446(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	j = b
	goto b
g:
	ct = Fn15704(m, b, d+8)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct <= 0 {
		goto aw
	}
	Fn15712(m, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn15713(m, cx, cy, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if H == 0 {
		goto t
	}
	cB = Fn15701(m, H)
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
	co = Fn15725(m, b, aF, 6, 4097, Y, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if 0 < co {
		goto aB
	}
aC:
	Fn446(m)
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
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8982551, 20, 8724233)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 6, 147, aA, aA)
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
	Fn446(m)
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 8507689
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
	b9 = Fn15718(m, b, g+32)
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
	*(*int32)(unsafe.Add(a, uint32(G))) = 8507689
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
	ck = Fn15721(m, b, h+32)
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
	Fn8929(m, aD, 2, 8482093, aD)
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
	cq = Fn15725(m, b, 408, 6, 4098, 1, 0)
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
	Fn446(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	j = b
	goto b
aH:
	cM = Fn15717(m, b, 9134332)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto B
	}
	cO = Fn15717(m, b, 9040261)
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
	*(*int32)(unsafe.Add(a, uint32(I))) = 8507953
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
	cR = Fn15721(m, b, i+32)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aa = cR
	goto x
ap:
	Fn446(m)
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
	L = Fn27820(m, 9113855)
	a = m.M
	if L != 0 {
		goto aI
	}
aJ:
	N = Fn27820(m, 9110675)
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
	c1 = Fn28022(m, N)
	a = m.M
	if 4096 <= uint32(c1+6) {
		x = K
		goto e
	}
	w = Fn28016(m, aI, N)
	a = m.M
	c2 = Fn28022(m, w)
	a = m.M
	c3 = 47
	*(*uint16)(unsafe.Add(a, uint32(c2+w))) = uint16(c3)
	c4 = Fn28022(m, w)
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
	c7 = Fn28022(m, L)
	a = m.M
	if 4096 <= uint32(c7+1) {
		x = K
		goto e
	}
	c8 = Fn28016(m, aI, L)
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
	dg = Fn16356(m, aK, e+208, 1024, aK)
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
	ac = Fn12042(m, p, 268439552, e+32)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if ac != -1 {
		goto aM
	}
	aM = Fn15918(m, p, 8990974)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if aM != 0 {
		ad = aM
		goto C
	}
	Fn15026(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn15027(m, 8986629, 251, 8831565)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	Fn15028(m, 36, 121, 8560526, e)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	y = -1
	goto f
C:
	ds = Fn12076(m, p, 384)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = Fn27978(m, e+208, 1, 1024, ad)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn27952(m, ad)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn15911(m, e+208, 1024)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	y = du
	goto f
aM:
	aL = Fn27944(m, ac, 8990974)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if aL != 0 {
		ad = aL
		goto C
	}
	dk = Fn12030(m, ac)
	a = m.M
	Fn15026(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn15027(m, 8986629, 219, 8831565)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	Fn15028(m, 36, 121, 8560526, e+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	y = -1
	goto f
}
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12516(m, l0)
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
	Fn12516(m, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn12505(m, l0, l2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	Fn1360(m, bX+8, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ar = l0
	bK = l1
K:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	Fn1153(m, ar, bL)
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
	Fn1153(m, A, bL)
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
	Fn11878(m, bP, 9225340, bP)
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
	dc = Fn12506(m, l0, l2)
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
	c1 = Fn12505(m, l0, l2)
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
	b7 = Fn12506(m, b, i)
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
	bh = Fn12527(m, i)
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
	aG = Fn12559(m, i, cE, cF)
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
	c7 = Fn12527(m, l2)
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
	da = Fn12559(m, l2, c9, z)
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
func Fn1873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b3, b, b4, aL, b5, w, b6, x, d, b7, b8, y, b9, aM, ca, ad int32
	var ae, aN, aO, aP, z, aQ, A, aR, aS, af, cb, e, j, cc, cd, B int32
	var ce, aT, cf, ag, ah, aU, aV, aW, C, aX, D, aY, cg, ai, aZ, ch int32
	var a0, a1, ci, cj, ck, E, aj, cl, cm, cn, co, a2, cp, cq, cr, ak int32
	var cs, ct, cu, cv, a3, cw, al, cx, cy, cz, cA, a4, cB, am, cC, cD int32
	var cE, cF, a5, cG, an, cH, cI, cJ, cK, a6, cL, ao, cM, cN, cO, cP int32
	var a7, cQ, ap, cR, cS, cT, cU, a8, a9, cV, aq, cW, ba, cX, cY, bb int32
	var cZ, c0, k, c1, bc, c, l, n, ar, as, f, o, t, c2, u, c3 int32
	var c4, F, G, bd, be, bf, bg, c5, c6, at, g, H, bh, bi, bj, au int32
	var p, I, bk, bl, c7, J, bm, bn, c8, K, bo, L, bp, N, av, bq int32
	var c9, O, da, P, db, dc, dd, br, de, df, dg, dh, di, bs, Q, dj int32
	var dk, bt, aw, dl, dm, dn, q, bu, bv, ax, bw int32
	var bx, by, bz, bA, R, ay, bB, bC, S, az, bD, bE, h, r, bF, bG float32
	var bH, bI, bJ, bK, bL, aA, bM, bN, T, aB, s, bO, bP, bQ, bR, bS float32
	var bT, bU, aC, bV, bW, U, aD, V, W, X, Y, Z, i, aa, ab, v float32
	var bX, bY, aE, aF, aG, aH, ac, aI, aJ, aK, bZ, b0, b1, b2 float32
	b3 = m.G0
	b = b3 - 32
	m.G0 = b
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b4 != 10 {
		goto t
	}
	x = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b7 == 8 {
		goto u
	}
	af = d
v:
	if af != 0 {
		goto w
	}
	Fn9530(m, 9, 1, 0, 18, x)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
t:
	aL = 10
	Fn9529(m, aL, aL)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	w = 0
	Fn9530(m, 1, w, w, w, w)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		goto b
	}
a:
	return
h:
	ak = l0 + 96
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cs == 4 {
		goto x
	}
	cu = Fn9553(m, ak, b+8, 4)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto i
	}
	a3 = 0
	Fn9530(m, 9, 4, a3, a3, ak)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
w:
	cq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Fn9530(m, 3, 1, cq+16, 0, x)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
d:
	aj = l0 + 80
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cl == 4 {
		goto y
	}
	cn = Fn9553(m, aj, b+12, 3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto h
	}
	a2 = 0
	Fn9530(m, 9, 3, a2, a2, aj)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
z:
	cj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Fn9530(m, 3, 2, cj+16, 0, j)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
j:
	Fn9530(m, 9, 2, 0, a1, a0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
A:
	aZ = l0 - -64
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ch == 8 {
		E = aZ
		goto d
	}
	a0 = aZ
	a1 = 18
	goto j
k:
	j = l0 - -64
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cc == 8 {
		goto B
	}
	ai = e
C:
	if ai != 0 {
		goto z
	}
	a0 = j
	a1 = 18
	goto j
u:
	if d == 0 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if y == d {
		e = d
		goto k
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if b9&1 != 0 {
		goto D
	}
	aP = y
E:
	z = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = base.B2i32(z == d)
	if z == d {
		A = aQ
		goto f
	}
	if z != 0 {
		aP = z
		goto E
	}
	A = aQ
f:
	aR = A
F:
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	if aR != 0 {
		e = aS
		goto k
	}
	af = aS
	goto v
D:
	aM = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if aM == 0 {
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(y)+288))
	ad = ca
	ae = aM - 1
H:
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	aO = base.B2i32(aN == d)
	if aN == d {
		A = aO
		goto f
	}
	if ae != 0 {
		ad = ad + 4
		ae = ae - 1
		goto H
	}
	A = aO
	goto f
G:
	aR = 0
	goto F
B:
	if e == 0 {
		E = j
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if B == e {
		E = j
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ce&1 != 0 {
		goto I
	}
	aW = B
J:
	C = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = base.B2i32(C == e)
	if C == e {
		D = aX
		goto g
	}
	if C != 0 {
		aW = C
		goto J
	}
	D = aX
g:
	aY = D
K:
	if aY != 0 {
		E = j
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = cg
	goto C
I:
	aT = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if aT == 0 {
		goto L
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)+288))
	ag = cf
	ah = aT - 1
M:
	aU = *(*int32)(unsafe.Add(a, uint32(ag)))
	aV = base.B2i32(aU == e)
	if aU == e {
		D = aV
		goto g
	}
	if ah != 0 {
		ag = ag + 4
		ah = ah - 1
		goto M
	}
	D = aV
	goto g
L:
	aY = 0
	goto K
y:
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	goto h
i:
	al = l0 + 112
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cx == 4 {
		goto N
	}
	cz = Fn9553(m, al, b+28, 5)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto l
	}
	a4 = 0
	Fn9530(m, 9, 5, a4, a4, al)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
x:
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	goto i
l:
	am = l0 + 128
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cC == 4 {
		goto O
	}
	cE = Fn9553(m, am, b+24, 6)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto m
	}
	a5 = 0
	Fn9530(m, 9, 6, a5, a5, am)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
N:
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cy
	goto l
m:
	an = l0 + 144
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if cH == 4 {
		goto P
	}
	cJ = Fn9553(m, an, b+4, 7)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto n
	}
	a6 = 0
	Fn9530(m, 9, 7, a6, a6, an)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
O:
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	goto m
n:
	ao = l0 + 160
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if cM == 4 {
		goto Q
	}
	cO = Fn9553(m, ao, b, 8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto o
	}
	a7 = 0
	Fn9530(m, 9, 8, a7, a7, ao)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
P:
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	goto n
o:
	ap = l0 + 176
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if cR == 4 {
		goto R
	}
	cT = Fn9553(m, ap, b+20, 9)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != 0 {
		goto p
	}
	a8 = 9
	a9 = 0
	Fn9530(m, a8, a8, a9, a9, ap)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
Q:
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	goto o
p:
	aq = l0 + 192
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if cW == 4 {
		goto S
	}
	cX = Fn9553(m, aq, b+16, 10)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto T
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = c0
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	bc = 8
	c = *(*int32)(unsafe.Add(a, uint32(c1-bc)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	u = *(*int32)(unsafe.Add(a, uint32(c2-bc)))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if c3 == 0 {
		goto V
	}
	if f <= 0 {
		goto c
	}
	if o <= 0 {
		goto c
	}
	if t <= 0 {
		goto c
	}
	if k <= 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if F <= l {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if G <= n {
		goto c
	}
	bd = f + l
	if bd <= 0 {
		goto c
	}
	be = o + n
	if be <= 0 {
		goto c
	}
	if 0 <= l {
		goto W
	}
	bf = 0
	bg = bf - l*t
	c5 = base.I32_div_s(bg, f)
	c6 = base.I32_div_u_s(bg, f)
	at = bd
	g = bf
	H = t - c5
	bh = c6 + ar
X:
	if 0 <= n {
		goto Y
	}
	bi = 0
	bj = base.I32_div_s(bi-n*k, o)
	au = be
	p = bi
	I = k - bj
	bk = bj + as
Z:
	bl = at + g
	if F < bl {
		goto aa
	}
	J = at
	bm = H
ab:
	bn = au + p
	if G < bn {
		goto ac
	}
	K = au
	bo = I
ad:
	if J <= 0 {
		goto c
	}
	if K <= 0 {
		goto c
	}
	bx = base.F32_convert_i32_u(J)
	by = base.F32_convert_i32_s(bm)
	bz = base.F32_convert_i32_u(K)
	bA = base.F32_convert_i32_s(bo)
	L = p
ae:
	bp = L - p
	R = base.F32_div(base.F32_mul(bA, base.F32_convert_i32_s(bp+1)), bz)
	ay = base.F32_div(base.F32_mul(bA, base.F32_convert_i32_u(bp)), bz)
	bB = base.F32_sub(R, ay)
	bC = base.F32_floor(R)
	N = g
af:
	av = N + 1
	S = base.F32_div(base.F32_mul(by, base.F32_convert_i32_s(av-g)), bx)
	az = base.F32_div(base.F32_mul(by, base.F32_convert_i32_u(N-g)), bx)
	bD = base.F32_sub(S, az)
	bE = base.F32_floor(S)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	h = float32(0)
	r = ay
	bF = h
	bG = h
	bH = h
	bI = h
	bJ = h
	bK = h
	bL = h
ag:
	aA = base.F32_floor(r)
	if base.F32_eq(base.F32_floor(ay), aA) != 0 {
		goto ah
	}
	if base.F32_ne(r, bC) != 0 {
		goto ai
	}
	T = r
	aB = base.F32_sub(R, bC)
q:
	O = bk + base.I32_trunc_sat_f32_s(T)
	s = az
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
aj:
	aC = base.F32_floor(s)
	if base.F32_eq(base.F32_floor(az), aC) != 0 {
		goto ak
	}
	if base.F32_ne(s, bE) != 0 {
		goto al
	}
	U = s
	aD = base.F32_sub(S, bE)
r:
	V = base.F32_mul(aB, aD)
	if O < c9 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if da < O {
		goto e
	}
	P = bh + base.I32_trunc_sat_f32_s(U)
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if P < db {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if dc < P {
		goto e
	}
	if bq != 0 {
		goto am
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+O<<2)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+P))))
	Q = di
an:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if Q != dj {
		goto ao
	}
	bt = 2130706432
ap:
	aw = Q << 2
	dl = *(*int32)(unsafe.Add(a, uint32(c+16+aw)))
	dm = *(*int32)(unsafe.Add(a, uint32(aw+(c+1040))))
	dn = *(*int32)(unsafe.Add(a, uint32(aw+(c+2064))))
	q = bt + dl<<16 + dm<<8 + dn
s:
	bu = 127
	bv = int32(uint32(q)>>24) & bu
	W = base.F32_mul(V, base.F32_convert_i32_u(bv^bu))
	ax = 255
	X = base.F32_add(bQ, base.F32_mul(W, base.F32_convert_i32_u(q&ax)))
	Y = base.F32_add(bO, base.F32_mul(W, base.F32_convert_i32_u(int32(uint32(q)>>8)&ax)))
	Z = base.F32_add(bP, base.F32_mul(W, base.F32_convert_i32_u(int32(uint32(q)>>16)&ax)))
	i = base.F32_add(bR, V)
	aa = base.F32_add(bU, V)
	ab = base.F32_add(bS, base.F32_mul(V, base.F32_convert_i32_u(bv)))
	v = base.F32_add(bT, W)
	bX = base.F32_add(U, float32(1))
	if base.F32_lt(bX, S) != 0 {
		s = bX
		bO = Y
		bP = Z
		bQ = X
		bR = i
		bS = ab
		bT = v
		bU = aa
		goto aj
	}
	bY = base.F32_add(T, float32(1))
	if base.F32_lt(bY, R) != 0 {
		r = bY
		bF = Y
		bG = Z
		bH = X
		bI = i
		bJ = ab
		bK = v
		bL = aa
		goto ag
	}
	if base.F32_ne(i, float32(0)) != 0 {
		goto aq
	}
	aE = Y
	aF = Z
	aG = X
	aH = ab
ar:
	if base.F32_ne(v, float32(0)) != 0 {
		goto as
	}
	aI = aE
	aJ = aF
	aK = aG
at:
	if base.F32_ge(aK, float32(255.5)) != 0 {
		goto au
	}
	bZ = base.F32_add(aK, float32(0.5))
av:
	if base.F32_ge(aJ, float32(255.5)) != 0 {
		goto aw
	}
	b0 = base.F32_add(aJ, float32(0.5))
ax:
	if base.F32_ge(aH, float32(127.5)) != 0 {
		goto ay
	}
	b1 = base.F32_add(aH, float32(0.5))
az:
	if base.F32_ge(aI, float32(255.5)) != 0 {
		goto aA
	}
	b2 = base.F32_add(aI, float32(0.5))
aB:
	Fn2120(m, u, N, L, base.I32_trunc_sat_f32_s(bZ)+(base.I32_trunc_sat_f32_s(b0)<<16+base.I32_trunc_sat_f32_s(b1)<<24+base.I32_trunc_sat_f32_s(b2)<<8))
	a = m.M
	if av < J+g {
		N = av
		goto af
	}
	bw = L + 1
	if bw < K+p {
		L = bw
		goto ae
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
R:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	goto p
S:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	k = ba
	goto U
T:
	bb = 0
	Fn9530(m, 9, 10, bb, bb, aq)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
V:
	Fn2139(m, u, c, l, n, ar, as, f, o, t, k)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
W:
	at = f
	g = l
	H = t
	bh = ar
	goto X
Y:
	au = o
	p = n
	I = k
	bk = as
	goto Z
aa:
	c7 = base.I32_div_s((bl-F)*H, f)
	J = F - g
	bm = H - c7
	goto ab
ac:
	c8 = base.I32_div_s((bn-G)*I, o)
	K = G - p
	bo = I - c8
	goto ad
ah:
	bM = base.F32_add(base.F32_sub(aA, r), float32(1))
	if base.F32_gt(bM, bB) != 0 {
		goto aC
	}
	bN = bM
aD:
	T = aA
	aB = bN
	goto q
aC:
	bN = bB
	goto aD
ai:
	T = r
	aB = float32(1)
	goto q
ak:
	bV = base.F32_add(base.F32_sub(aC, s), float32(1))
	if base.F32_gt(bV, bD) != 0 {
		goto aE
	}
	bW = bV
aF:
	U = aC
	aD = bW
	goto r
aE:
	bW = bD
	goto aF
al:
	U = s
	aD = float32(1)
	goto r
e:
	bs = 0
	if bq != 0 {
		q = bs
		goto s
	}
	Q = bs
	goto an
am:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	br = 2
	de = *(*int32)(unsafe.Add(a, uint32(dd+O<<(uint(br)%32))))
	df = *(*int32)(unsafe.Add(a, uint32(de+P<<(uint(br)%32))))
	q = df
	goto s
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(c+6200+Q<<2)))
	bt = dk << 24
	goto ap
aq:
	aE = base.F32_div(Y, i)
	aF = base.F32_div(Z, i)
	aG = base.F32_div(X, i)
	aH = base.F32_div(ab, i)
	goto ar
as:
	if base.F32_ne(aa, float32(0)) != 0 {
		goto aG
	}
	ac = v
aH:
	aI = base.F32_div(aE, ac)
	aJ = base.F32_div(aF, ac)
	aK = base.F32_div(aG, ac)
	goto at
aG:
	ac = base.F32_div(v, aa)
	goto aH
au:
	bZ = float32(255)
	goto av
aw:
	b0 = float32(255)
	goto ax
ay:
	b1 = float32(127)
	goto az
aA:
	b2 = float32(255)
	goto aB
}
func Fn1946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bQ, b, bR, aD, bS, D, bT, E, f, bU, bV, F, bW, aE, bX, W int32
	var X, aF, aG, aH, G, aI, H, aJ, aK, Y, bY, g, u, bZ, b0, I int32
	var b1, aL, b2, Z, aa, aM, aN, aO, J, aP, K, aQ, b3, ab, aR, b4 int32
	var aS, aT, b5, b6, b7, L, ac, b8, b9, ca, cb, aU, cc, cd, ce, ad int32
	var cf, cg, ch, ci, aV, cj, ae, ck, cl, cm, cn, aW, co, af, cp, cq int32
	var cr, cs, aX, ct, ag, cu, cv, cw, cx, aY, cy, ah, cz, cA, cB, cC int32
	var aZ, cD, ai, cE, a0, cF, cG, a1, a2, cH, cI, N, cJ, a3, h, cK int32
	var y, i, j, cL, cM, O, P, aj, ak, a4, a5, a6, a7, a8, Q, al int32
	var am, a9, R, an, ao, ba, bb, bc, bd, be, bf, bg, cN, cO, c, k int32
	var ap, v, p, cP, cQ, bh, bi, bj, bk, cR, cS, cT, cU, cV, cW, w int32
	var q, S, cX, cY, cZ, c0, c1, c2, bl, c3, c4, c5, c6, c7, e, c8 int32
	var T, c9, da, db, dc, dd, de, bm, df, dg, dh, di, dj, l, bn, aq int32
	var ar, dk, dl, dm, bo, dn, as, at, do, dp, dq, bp, z, A, B, x int32
	var r, au, dr, ds, dt, du, dv, bq, av, aw, dw, br, U, C, bs, bt int32
	var dx, bu, bv, bw, ax, s, ay, V, az, dy, dz, bx, dA, by, dB, bz int32
	var bA, bB, bC, bD, bE, aA, bF, bG, bH, t, bI, bJ, bK, bL, n, o int32
	var d int32
	var bM, aB, dC, bN, aC, bO, bP float64
	bQ = m.G0
	b = bQ - 32
	m.G0 = b
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bR != 9 {
		goto s
	}
	E = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bU == 8 {
		goto t
	}
	Y = f
u:
	if Y != 0 {
		goto v
	}
	Fn9530(m, 9, 1, 0, 18, E)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d = b
b:
	m.G0 = d + 32
	return
s:
	aD = 9
	Fn9529(m, aD, aD)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	D = 0
	Fn9530(m, 1, D, D, D, D)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		d = b
		goto b
	}
a:
	return
k:
	ad = l0 + 96
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cf == 4 {
		goto w
	}
	ch = Fn9553(m, ad, b+8, 4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto l
	}
	aV = 0
	Fn9530(m, 9, 4, aV, aV, ad)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d = b
	goto b
v:
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Fn9530(m, 3, 1, cd+16, 0, E)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = b
	goto b
h:
	ac = l0 + 80
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b8 == 4 {
		goto x
	}
	ca = Fn9553(m, ac, b+12, 3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto k
	}
	aU = 0
	Fn9530(m, 9, 3, aU, aU, ac)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d = b
	goto b
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Fn9530(m, 3, 2, b6+16, 0, u)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = b
	goto b
m:
	Fn9530(m, 9, 2, 0, aT, aS)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = b
	goto b
z:
	aR = l0 - -64
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if b4 == 8 {
		L = aR
		goto h
	}
	aS = aR
	aT = 18
	goto m
n:
	u = l0 - -64
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bZ == 8 {
		goto A
	}
	ab = g
B:
	if ab != 0 {
		goto y
	}
	aS = u
	aT = 18
	goto m
t:
	if f == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if F == f {
		g = f
		goto n
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bW&1 != 0 {
		goto C
	}
	aH = F
D:
	G = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(G == f)
	if G == f {
		H = aI
		goto i
	}
	if G != 0 {
		aH = G
		goto D
	}
	H = aI
i:
	aJ = H
E:
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	if aJ != 0 {
		g = aK
		goto n
	}
	Y = aK
	goto u
C:
	aE = *(*int32)(unsafe.Add(a, uint32(F)+272))
	if aE == 0 {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)+288))
	W = bX
	X = aE - 1
G:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	aG = base.B2i32(aF == f)
	if aF == f {
		H = aG
		goto i
	}
	if X != 0 {
		W = W + 4
		X = X - 1
		goto G
	}
	H = aG
	goto i
F:
	aJ = 0
	goto E
A:
	if g == 0 {
		L = u
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if I == g {
		L = u
		goto h
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if b1&1 != 0 {
		goto H
	}
	aO = I
I:
	J = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = base.B2i32(J == g)
	if J == g {
		K = aP
		goto j
	}
	if J != 0 {
		aO = J
		goto I
	}
	K = aP
j:
	aQ = K
J:
	if aQ != 0 {
		L = u
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = b3
	goto B
H:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+272))
	if aL == 0 {
		goto K
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+288))
	Z = b2
	aa = aL - 1
L:
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	aN = base.B2i32(aM == g)
	if aM == g {
		K = aN
		goto j
	}
	if aa != 0 {
		Z = Z + 4
		aa = aa - 1
		goto L
	}
	K = aN
	goto j
K:
	aQ = 0
	goto J
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	goto k
l:
	ae = l0 + 112
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ck == 4 {
		goto M
	}
	cm = Fn9553(m, ae, b+28, 5)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto o
	}
	aW = 0
	Fn9530(m, 9, 5, aW, aW, ae)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d = b
	goto b
w:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	goto l
o:
	af = l0 + 128
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cp == 4 {
		goto N
	}
	cr = Fn9553(m, af, b+24, 6)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto p
	}
	aX = 0
	Fn9530(m, 9, 6, aX, aX, af)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d = b
	goto b
M:
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cl
	goto o
p:
	ag = l0 + 144
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if cu == 4 {
		goto O
	}
	cw = Fn9553(m, ag, b+20, 7)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto q
	}
	aY = 0
	Fn9530(m, 9, 7, aY, aY, ag)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d = b
	goto b
N:
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	goto p
q:
	ah = l0 + 160
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if cz == 4 {
		goto P
	}
	cB = Fn9553(m, ah, b+16, 8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto r
	}
	aZ = 0
	Fn9530(m, 9, 8, aZ, aZ, ah)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	d = b
	goto b
O:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	goto q
r:
	ai = l0 + 176
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if cE == 4 {
		goto Q
	}
	cF = Fn9553(m, ai, b+4, 9)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto R
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = cI
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = 8
	h = *(*int32)(unsafe.Add(a, uint32(cJ-a3)))
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	y = *(*int32)(unsafe.Add(a, uint32(cK-a3)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if P <= 0 {
		n = l1
		o = b
		goto c
	}
	if O <= 0 {
		n = l1
		o = b
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj <= i {
		n = l1
		o = b
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak <= j {
		n = l1
		o = b
		goto c
	}
	a4 = 0
	a5 = i + P
	if (base.B2i32(i <= a4)|base.B2i32(uint32(P) <= uint32(i^2147483647)))&base.B2i32(a5 <= a4) != 0 {
		n = l1
		o = b
		goto c
	}
	a6 = 0
	a7 = O + j
	if (base.B2i32(j <= a6)|base.B2i32(uint32(O) <= uint32(j^2147483647)))&base.B2i32(a7 <= a6) != 0 {
		n = l1
		o = b
		goto c
	}
	a8 = 0
	if a8 < i {
		goto T
	}
	Q = a8
U:
	if i < 0 {
		goto V
	}
	al = P
W:
	if aj < al+Q {
		goto X
	}
	am = al
Y:
	if am <= 0 {
		n = l1
		o = b
		goto c
	}
	a9 = 0
	if a9 < j {
		goto Z
	}
	R = a9
aa:
	if j < 0 {
		goto ab
	}
	an = O
ac:
	if ak < an+R {
		goto ad
	}
	ao = an
ae:
	if ao <= 0 {
		n = l1
		o = b
		goto c
	}
	ba = 100
	bb = 2064
	bc = 1040
	bd = 16
	be = 31
	bf = cL - i&(i>>(uint(be)%32))
	bM = float64(100)
	bg = cM - j&(j>>(uint(be)%32))
	cN = l1
	cO = b
	c = h
	k = y
	ap = h + 6200
	v = bg
	p = R
	cP = am + bf
	aB = base.F64_div(base.F64_convert_i32_s(N), bM)
	cQ = Q
	bh = h + 3088
	bi = h + bb
	bj = h + bc
	bk = h + bd
	cR = base.B2i32(h == y) & base.B2i32(N == ba)
	cS = y + bb
	cT = y + bc
	cU = y + bd
	cV = bf
	dC = base.F64_div(base.F64_convert_i32_s(ba-N), bM)
	cW = ao + bg
af:
	w = cV
	q = cQ
ag:
	S = 0
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if v < cX {
		e = S
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	if cY < v {
		e = S
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if w < cZ {
		e = S
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	if c0 < w {
		e = S
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	if c1 != 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+v<<2)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+w))))
	e = c7
e:
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	if e != c8 {
		goto ai
	}
aj:
	bI = 1
	bJ = w + bI
	if bJ < cP {
		w = bJ
		q = q + bI
		goto ag
	}
	bK = 1
	bL = v + bK
	if bL < cW {
		v = bL
		p = p + bK
		goto af
	}
	n = cN
	o = cO
c:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 3
	d = o
	goto b
P:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA
	goto r
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	N = a0
	goto S
R:
	a1 = 9
	a2 = 0
	Fn9530(m, a1, a1, a2, a2, ai)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d = b
	goto b
T:
	Q = i
	goto U
V:
	al = a5
	goto W
X:
	am = aj - Q
	goto Y
Z:
	R = j
	goto aa
ab:
	an = a7
	goto ac
ad:
	ao = ak - R
	goto ae
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	bl = 2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+v<<(uint(bl)%32))))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+w<<(uint(bl)%32))))
	e = c4
	goto e
ai:
	if cR != 0 {
		t = e
		goto d
	}
	T = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if p < c9 {
		l = T
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if da < p {
		l = T
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if q < db {
		l = T
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if dc < q {
		l = T
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if dd != 0 {
		goto ak
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+p<<2)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+q))))
	l = dj
f:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if bn != 0 {
		goto al
	}
	ar = l << 2
	dk = *(*int32)(unsafe.Add(a, uint32(bk+ar)))
	dl = *(*int32)(unsafe.Add(a, uint32(ar+bj)))
	dm = *(*int32)(unsafe.Add(a, uint32(ar+bi)))
	bN = base.F64_add(base.F64_mul(base.F64_convert_i32_s(dk), float64(0.299)), base.F64_mul(base.F64_convert_i32_s(dl), float64(0.587)))
	bo = dm
am:
	aC = base.F64_mul(dC, base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bN, base.F64_mul(base.F64_convert_i32_s(bo), float64(0.114))))))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	if dn != 0 {
		goto an
	}
	at = e << 2
	do = *(*int32)(unsafe.Add(a, uint32(cS+at)))
	dp = *(*int32)(unsafe.Add(a, uint32(at+cU)))
	dq = *(*int32)(unsafe.Add(a, uint32(at+cT)))
	bp = do
	bO = base.F64_convert_i32_s(dp)
	bP = base.F64_convert_i32_s(dq)
ao:
	z = base.I32_trunc_sat_f64_s(base.F64_add(aC, base.F64_mul(aB, bP)))
	A = base.I32_trunc_sat_f64_s(base.F64_add(aC, base.F64_mul(aB, bO)))
	B = base.I32_trunc_sat_f64_s(base.F64_add(aC, base.F64_mul(aB, base.F64_convert_i32_s(bp))))
	if bn == 0 {
		goto ap
	}
	bt = z<<8 + A<<16 + B
	if bt != -1 {
		t = bt
		goto d
	}
aq:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if dx != 0 {
		goto ar
	}
as:
	bu = -1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bv <= 0 {
		t = bu
		goto d
	}
	bw = 0
	ax = bu
	s = ap
	ay = bw
	V = bw
	az = 1
at:
	dy = *(*int32)(unsafe.Add(a, uint32(s-3112)))
	if dy == 0 {
		goto au
	}
	aA = ax
	bF = V
	bG = az
av:
	bH = ay + 1
	if bv != bH {
		ax = aA
		s = s + 4
		ay = bH
		V = bF
		az = bG
		goto at
	}
	t = aA
d:
	Fn2120(m, c, q, p, t)
	a = m.M
	goto aj
ak:
	de = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	bm = 2
	df = *(*int32)(unsafe.Add(a, uint32(de+p<<(uint(bm)%32))))
	dg = *(*int32)(unsafe.Add(a, uint32(df+q<<(uint(bm)%32))))
	l = dg
	goto f
al:
	aq = 255
	bN = base.F64_add(base.F64_mul(base.F64_convert_i32_u(int32(uint32(l)>>16)&aq), float64(0.299)), base.F64_mul(base.F64_convert_i32_u(int32(uint32(l)>>8)&aq), float64(0.587)))
	bo = l & aq
	goto am
an:
	as = 255
	bp = e & as
	bO = base.F64_convert_i32_u(int32(uint32(e)>>16) & as)
	bP = base.F64_convert_i32_u(int32(uint32(e)>>8) & as)
	goto ao
ar:
	t = z<<8 + A<<16 + B
	goto d
ap:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < x {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 1
	U = x
ay:
	C = U << 2
	*(*int32)(unsafe.Add(a, uint32(bj+C))) = z
	*(*int32)(unsafe.Add(a, uint32(C+bk))) = A
	*(*int32)(unsafe.Add(a, uint32(C+bi))) = B
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(C+ap))) = bs
	*(*int32)(unsafe.Add(a, uint32(C+bh))) = bs
	if U != -1 {
		t = U
		goto d
	}
	goto aq
aw:
	r = ap
	au = 0
az:
	dr = *(*int32)(unsafe.Add(a, uint32(r-3112)))
	if dr != 0 {
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r-6184)))
	if ds != A {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(r-5160)))
	if dt != z {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(r-4136)))
	if du != B {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if dv != 0 {
		goto g
	}
	t = au
	goto d
aA:
	av = bh
	aw = 0
aB:
	dw = *(*int32)(unsafe.Add(a, uint32(av)))
	if dw != 0 {
		goto aC
	}
	br = aw + 1
	if x != br {
		av = av + 4
		aw = br
		goto aB
	}
	if x == 256 {
		goto as
	}
	goto ax
g:
	bq = au + 1
	if x != bq {
		r = r + 4
		au = bq
		goto az
	}
	goto aA
aC:
	U = aw
	goto ay
au:
	dz = *(*int32)(unsafe.Add(a, uint32(s-5160)))
	bx = dz - z
	dA = *(*int32)(unsafe.Add(a, uint32(s-6184)))
	by = dA - A
	dB = *(*int32)(unsafe.Add(a, uint32(s-4136)))
	bz = dB - B
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	bB = bx*bx + by*by + bz*bz + bA*bA
	bC = az | base.B2i32(bB < V)
	if bC != 0 {
		goto aD
	}
	bD = V
aE:
	if bC != 0 {
		goto aF
	}
	bE = ax
aG:
	aA = bE
	bF = bD
	bG = 0
	goto av
aD:
	bD = bB
	goto aE
aF:
	bE = ay
	goto aG
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, aQ, r, s, aR, t, u, aS, v, aT, aU, aV, w, x, y int32
	var z, aW, aX, A, B, C, i, j, k, l, D, E, F, aY, b, d int32
	var e, G, H, aZ, I, J, a0, a1, K, L, a2, N, a3, a4, a5, O int32
	var a6, h, P, Q, a7, a8, a9, R, S, ba, bb, T, bc, U, bd, be int32
	var V, W, X, bf, Y, bg, bh, bi, Z, bj, aa, bk, ab, ac, bl, bm int32
	var ad, ae, bn, af, bo, bp, bq, ag, br, bs, bt, bu, ah, ai, bv, aj int32
	var bw, bx, by, ak, bz, al, am, an, bA, ao, bB, bC, bD, ap, bE, bF int32
	var aq, n, ar, bG, bH, as, at, au, av, bI, bJ, bK, aw, bL, bM, bN int32
	var ax, bO, ay, az, aA, aB, bP, bQ, bR, aC, aD, aE, bS, bT, aF, aG int32
	var bU, bV, aH, bW, bX, bY, o, aI, aJ, bZ, b0, g, b1, aK, b2, aL int32
	var aM, b3, aN, b4, b5, b6, aO, b7, b8, b9, c, aP, f int32
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	q = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aQ == q {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if x != 0 {
		goto m
	}
	if uint32(l2) <= uint32(w) {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = aX
	B = p
	C = 0
o:
	i = C
	j = A
	k = x
	l = B
e:
	if i == 0 {
		goto p
	}
	b = j
	d = k
	e = l
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G != 6 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	switch aD - 36 {
	case 0:
		goto s
	default:
	case 4:
		goto t
	}
f:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(aE)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bT - 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == aE {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(aG+b) {
		goto v
	}
	aH = aG << 2
	if aH != 0 {
		goto w
	}
x:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = bX + bY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aJ) <= uint32(o) {
		goto y
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b0)
	b = o
	d = aI
	e = aJ
	goto q
c:
	return f
k:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == r {
		f = q
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aR) < uint32(t+u) {
		goto z
	}
	v = t << 2
	if v != 0 {
		goto A
	}
B:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU + aV
	goto l
z:
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aS)
	return 15
A:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aT+u<<2, s, v)
	goto B
b:
	aP = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP
	f = aP
	goto c
C:
	A = y
	B = z
	C = 1
	goto o
m:
	if uint32(l2) <= uint32(w) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(z) <= uint32(y)) {
		aW = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aW)
		goto C
	}
	return 15
n:
	return 0
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(D) <= uint32(j)) {
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = E + F
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
		i = F
		k = aY
		l = D
		goto e
	}
	return 15
a:
	i = 0
	j = c
	k = d
	l = e
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	aK = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if b2 == aK {
		goto D
	}
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b9) {
		goto b
	}
	c = b
	goto a
E:
	g = 1
	goto d
F:
	g = 0
	goto d
r:
	switch G {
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
	case 5:
	default:
		c = b
		goto a
	}
	switch d&255 - 36 {
	case 0, 4:
		goto L
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bN - 1
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ax)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bO
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == ax {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(az+b) {
		goto N
	}
	aB = az << 2
	if aB != 0 {
		goto O
	}
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = bQ + bR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	c = aC
	goto a
K:
	al = d & 255
	if al == 27 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	if 93 < uint32((d-33)&255) {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aq = al + bF*94 - 3135
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aq
	n = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n == 2097151 {
		goto g
	}
	ar = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+b<<2))) = n
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bH) < uint32(l2) {
		c = ar
		goto a
	}
	return 0
J:
	if d&255 == 27 {
		goto R
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bt)
	if uint32((d-33)&255) <= 93 {
		goto S
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(ai+b) {
		goto U
	}
	aj = ai << 2
	if aj != 0 {
		goto V
	}
W:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = bx + by
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bz) < uint32(l2) {
		c = ak
		goto a
	}
	return 0
I:
	aa = d & 255
	if aa == 27 {
		goto X
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ab)
	if uint32((d-33)&255) <= 62 {
		goto Y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto Z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(ae+b) {
		goto aa
	}
	af = ae << 2
	if af != 0 {
		goto ab
	}
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = bp + bq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(br) < uint32(l2) {
		c = ag
		goto a
	}
	return 0
H:
	h = d & 255
	switch h - 14 {
	case 0, 1:
		goto h
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto i
	case 13:
		goto ad
	default:
	}
	if h == 92 {
		goto ae
	}
	if h != 126 {
		goto i
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(P)
	Q = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a7+b<<2))) = 8254
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a8) < uint32(l2) {
		c = Q
		goto a
	}
	f = P
	goto c
G:
	H = d & 255
	if H == 27 {
		goto af
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(I)
	if base.I32_extend8_s(d) < I {
		goto j
	}
	if 253 < uint32((d-16)&255) {
		goto j
	}
	J = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a0+b<<2))) = H
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a1) < uint32(l2) {
		c = J
		goto a
	}
	return 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aZ) < uint32(l2) {
		c = b
		goto a
	}
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto ag
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(L+b) {
		goto ah
	}
	N = L << 2
	if N != 0 {
		goto ai
	}
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = a4 + a5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a6) < uint32(l2) {
		c = O
		goto a
	}
	return 0
ag:
	return 1
ah:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a2)
	return 15
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a3+b<<2, K, N)
	goto aj
h:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == V {
		goto ak
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(X+b) {
		goto al
	}
	Y = X << 2
	if Y != 0 {
		goto am
	}
an:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = bh + bi
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bj) < uint32(l2) {
		c = Z
		goto a
	}
	return 0
i:
	T = 0
	if base.I32_extend8_s(d) < T {
		goto h
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bc)
	U = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+b<<2))) = h
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(be) < uint32(l2) {
		c = U
		goto a
	}
	f = T
	goto c
ae:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(R)
	S = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+b<<2))) = 165
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bb) < uint32(l2) {
		c = S
		goto a
	}
	f = R
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a9) < uint32(l2) {
		c = b
		goto a
	}
	goto b
ak:
	return 1
al:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bf)
	return 15
am:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bg+b<<2, W, Y)
	goto an
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bk) < uint32(l2) {
		c = b
		goto a
	}
	goto b
Y:
	ac = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bl+b<<2))) = aa + 65344
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bm) < uint32(l2) {
		c = ac
		goto a
	}
	f = ab
	goto c
Z:
	return 1
aa:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bn)
	return 15
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bo+b<<2, ad, af)
	goto ac
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bs) < uint32(l2) {
		c = b
		goto a
	}
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bu) < uint32(l2) {
		c = b
		goto a
	}
	goto b
T:
	return 1
U:
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bv)
	return 15
V:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bw+b<<2, ah, aj)
	goto W
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto ao
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(an+b) {
		goto ap
	}
	ao = an << 2
	if ao != 0 {
		goto aq
	}
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = bC + bD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bE) < uint32(l2) {
		c = ap
		goto a
	}
	return 0
ao:
	return 1
ap:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bA)
	return 15
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bB+b<<2, am, ao)
	goto ar
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto as
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(at+b) {
		goto at
	}
	av = at << 2
	if av != 0 {
		goto au
	}
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = bJ + bK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bL) < uint32(l2) {
		c = aw
		goto a
	}
	return 0
as:
	return 1
at:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(au)
	return 15
au:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bI+b<<2, as, av)
	goto av
L:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 6
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bM) < uint32(l2) {
		c = b
		goto a
	}
	goto b
M:
	return 1
N:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aA)
	return 15
O:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bP+b<<2, ay, aB)
	goto P
s:
	if d&253 != 64 {
		goto f
	}
	g = 3
	goto d
t:
	switch d&255 - 66 {
	case 0:
		goto F
	default:
		goto f
	case 7:
		g = 2
		goto d
	case 8:
		goto E
	}
u:
	return 1
v:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aD)
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bV)
	return 15
w:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bW+b<<2, aF, aH)
	goto x
y:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aI)
	return 15
D:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		f = aK
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(aM+b) {
		goto aw
	}
	aN = aM << 2
	if aN != 0 {
		goto ax
	}
ay:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = b5 + b6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b7) < uint32(l2) {
		c = aO
		goto a
	}
	return 0
aw:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(b3)
	return 15
ax:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b4+b<<2, aL, aN)
	goto ay
}
func Fn4989(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, 8819439, 13, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22790528
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	r = Fn9625(m, b+116)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = r
	base.MemoryFill(m, b+116, int32(0), int32(332))
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, 8819415, 23, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	s = Fn9625(m, b+116)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	Fn9624(m, s, 1, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = s
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, 8593118, 18, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	t = Fn9623(m, b+116, Z, 8192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = t
	base.MemoryFill(m, b+116, int32(0), int32(332))
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, 8593238, 30, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	ah = Fn9623(m, b+116, t, 8192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ah
	aj = *(*int32)(unsafe.Add(a, _consts[22]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, 8648170, 22, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	an = Fn9623(m, b+116, aj, 8192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = an
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, 9166915, 21, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22790608
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	j = Fn9623(m, b+116, 0, 8224)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn9624(m, j, 1, b - -64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = 3773
	u = 25550304
	*(*int32)(unsafe.Add(a, uint32(j)+240)) = u
	base.MemoryCopy(m, u, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[25])) = 3774
	*(*int32)(unsafe.Add(a, _consts[26])) = 3775
	*(*int32)(unsafe.Add(a, _consts[27])) = 8
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, 9182161, 33, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22790896
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	k = Fn9623(m, b+116, 0, 8224)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	Fn9624(m, k, 1, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+252)) = 3776
	v = 25550412
	*(*int32)(unsafe.Add(a, uint32(k)+240)) = v
	base.MemoryCopy(m, v, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[29])) = 3774
	*(*int32)(unsafe.Add(a, _consts[30])) = 3775
	*(*int32)(unsafe.Add(a, _consts[31])) = 8
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, 8620591, 32, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22791184
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	l = Fn9623(m, b+116, 0, 8224)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn9624(m, l, 1, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+252)) = 3777
	w = 25550520
	*(*int32)(unsafe.Add(a, uint32(l)+240)) = w
	base.MemoryCopy(m, w, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[33])) = 3774
	*(*int32)(unsafe.Add(a, _consts[34])) = 3775
	*(*int32)(unsafe.Add(a, _consts[35])) = 8
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	base.MemoryFill(m, b+116, int32(0), int32(332))
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, 8806173, 20, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22791456
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	n = Fn9623(m, b+116, 0, 536879136)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	Fn9624(m, n, 1, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+252)) = 3778
	x = 25550628
	*(*int32)(unsafe.Add(a, uint32(n)+240)) = x
	base.MemoryCopy(m, x, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[37])) = 3775
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	y = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = y
	base.MemoryFill(m, b+116, y, int32(332))
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, 8595823, 17, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 22791520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	o = Fn9623(m, b+116, 0, 8224)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = Fn9441(m, 24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	aU = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aU)
	f = Fn9441(m, 32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(z)
	bs = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(f)+21)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	aW = Fn9635(m, o, d, b+96, 129, z, b+8)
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
	Fn28045(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, _consts[44])) = o
	*(*int32)(unsafe.Add(a, uint32(o)+252)) = 3779
	B = 25550736
	*(*int32)(unsafe.Add(a, uint32(o)+240)) = B
	base.MemoryCopy(m, B, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[45])) = 3780
	*(*int32)(unsafe.Add(a, _consts[46])) = 16
	p = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = p
	i = Fn9974(m, 8400342, p, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9976(m, i, 8686129, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn9976(m, i, 8917066, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn9976(m, i, 8917055, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn9976(m, i, 8686095, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = i
	a5 = Fn9955(m, 9166989, 15, 0, 1, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	C = Fn9955(m, 9066598, 11, 1, 5, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[49]))
	a9 = Fn11258(m, a8, 8781219, 9)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, _consts[50]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+336))
	E = 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = 0
	g = Fn9728(m, D+32, bb, E, base.B2i32(bc != E), F, F)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[50]))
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
	e = Fn9441(m, 64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 180388626432
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+58)) = uint8(q)
	bh = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(bh)
	bv = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = e
	J = *(*int32)(unsafe.Add(a, _consts[50]))
	bi = *(*int32)(unsafe.Add(a, uint32(J)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(J)+336))
	bk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = Fn9728(m, C+24, bj, 2, base.B2i32(bk&-256 != 2147483392), q, q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[50]))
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
	c = Fn9441(m, 72)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 219043332096
		*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
		O = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(O)
		bp = *(*int32)(unsafe.Add(a, _consts[57]))
		*(*int32)(unsafe.Add(a, uint32(c)+63)) = bp
		bA = *(*int64)(unsafe.Add(a, _consts[58]))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = bA
		bB = *(*int64)(unsafe.Add(a, _consts[59]))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = bB
		bC = *(*int64)(unsafe.Add(a, _consts[60]))
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bC
		bD = *(*int64)(unsafe.Add(a, _consts[61]))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bD
		bE = *(*int64)(unsafe.Add(a, _consts[62]))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE
		bF = *(*int64)(unsafe.Add(a, _consts[63]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bF
		*(*int32)(unsafe.Add(a, uint32(h)+72)) = 262
		*(*int32)(unsafe.Add(a, uint32(h)+64)) = c
		bq = *(*int32)(unsafe.Add(a, _consts[50]))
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
func Fn5425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bE = Fn9547(m, ae, bD)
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
	Fn9530(m, S, T, 0, R, Q)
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
	bZ = 9193273
	if bY == bZ {
		goto T
	}
	ao = bY
	ap = bZ
	b0 = 4
U:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[64]))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[64]))))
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
	Fn5445(m, d+-24, dI+dJ+dH+dK+dM+dF+base.B2i32(bz != 0), 9126256, 4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	Fn5486(m, d+-24, bF, l1, l4)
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
	Fn5446(m, d+-24, 9193273, 4)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	Fn5426(m, d+-24, I)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
l:
	Fn5483(m, d+-24, l0+80, l1)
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
	Fn5446(m, d+-24, 9026074, 7)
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
	Fn9443(m, K)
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
	Fn9529(m, 3, 4)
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
	Fn8929(m, bK, 2, 8917899, bK)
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
	c3 = 9101703
	if a5 == c3 {
		goto aG
	}
	a6 = a5
	a7 = c3
	c4 = 2
aH:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[64]))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[64]))))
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
	bS = 9046972
	if bR == bS {
		goto aK
	}
	ai = bR
	aj = bS
	bT = 6
aL:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[64]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[64]))))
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
	cL = 9074737
	if cK == cL {
		goto aT
	}
	aO = cK
	aP = cL
	cM = cJ
aU:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[64]))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[64]))))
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
	cf = 9193273
	if ce == cf {
		goto a8
	}
	az = ce
	aA = cf
	cg = 4
a9:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[64]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[64]))))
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
	b8 = 9046972
	if b7 == b8 {
		goto bc
	}
	at = b7
	au = b8
	b9 = 6
bd:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[64]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[64]))))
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
	cu = 9026074
	if ct == cu {
		goto bi
	}
	aE = ct
	aF = cu
	cv = 7
bj:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[64]))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[64]))))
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
	cB = 9162873
	if cA == cB {
		goto bn
	}
	aK = cA
	aL = cB
	cC = 2
bo:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[64]))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[64]))))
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
	cS = 9117621
	if aT == cS {
		goto bt
	}
	aU = aT
	aV = cS
	cT = 6
bu:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[64]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[64]))))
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
	Fn8929(m, 0, 2, 8961628, u)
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
	do = 9053836
	if dn == do {
		goto bE
	}
	bk = dn
	bl = do
	dp = 7
bF:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[64]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[64]))))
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
	Fn8929(m, bo, 2, 8413914, bo)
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
	Fn8929(m, 0, 2, 8961628, d+-32)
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
	cY = 9079596
	if aZ == cY {
		goto bL
	}
	a0 = aZ
	a1 = cY
	cZ = 1
bM:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+uint32(_consts[64]))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[64]))))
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
	Fn8929(m, 0, 2, 8961628, d+-48)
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
	eW = Fn11668(m, z)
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
	db = 9053105
	if da == db {
		goto bR
	}
	bb = da
	bc = db
	dc = 3
bS:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[64]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[64]))))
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
	dh = 9046972
	if dg == dh {
		goto bV
	}
	bg = dg
	bh = dh
	di = 6
bW:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[64]))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[64]))))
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
	eL = Fn11668(m, z)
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
	Fn2934(m, d+-8, z)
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
	Fn5446(m, d+-24, 9117621, 6)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn5481(m, d+-24, bx)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto aj
ak:
	Fn5446(m, d+-24, 9046972, 6)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	Fn5481(m, d+-24, e4)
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
	Fn5480(m, d+-24, dT)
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
	fr = Fn11654(m, P)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dT = fr
	goto b3
al:
	Fn5446(m, d+-24, 9053105, 3)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto am
ao:
	Fn5446(m, d+-24, 9074737, 3)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto f
an:
	Fn5446(m, d+-24, 9162873, 2)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto f
ap:
	Fn5446(m, d+-24, 9101703, 2)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Fn5481(m, d+-24, by)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto aq
ar:
	Fn5446(m, d+-24, 9053836, 7)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn5484(m, d+-24, K)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto as
at:
	Fn5446(m, d+-24, 9079596, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	Fn5481(m, d+-24, bA)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto au
av:
	Fn28045(m, K)
	a = m.M
	goto c
}
func Fn5582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bt = Fn11261(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	bv = *(*int32)(unsafe.Add(a, _consts[65]))
	bw = Fn9499(m, l1+16)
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
	I = Fn11258(m, bz, 8934631, 4)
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
	Fn5562(m, h, 8437768, 7, d+-24)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn5562(m, h, 8437456, 12, d+-32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn5563(m, h, 8460120, 10, d+-36)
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
	Fn8929(m, ag, 2, 8660173, ag)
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
	Fn11804(m, bM)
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
	Fn11804(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	g = ad
	goto b
G:
	Fn5564(m, h, 8417391, 6, d+-40)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn5568(m, h, 8734635, 4, d+-44, d+-48)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn5564(m, h, 8597045, 8, d+-52)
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
	aw = 8787079
	if av == aw {
		goto J
	}
	P = av
	Q = aw
	ax = 10
K:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[64]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[64]))))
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
	A = Fn5988(m, dx, dy, bF, d+-56, 0)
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
	c = Fn9498(m, 1, 83360)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	E = Fn9498(m, 1, 176)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = uint16(cf)
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = T
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(br, bs), float64(1000)))
	aO = Fn9467(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	aP = 0
	Fn11260(m, aO, aP, 4522, aP)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aQ = Fn9467(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = aQ
	aR = 0
	Fn11260(m, aQ, aR, 4523, aR)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		goto P
	}
	f = Fn9467(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 107374182400
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+41)) = uint8(cn)
	ds = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = du
	co = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(co)
	U = f
v:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cp)+108)) = U
	cq = *(*int32)(unsafe.Add(a, _consts[74]))
	aS = Fn11258(m, cq, 8667623, 25)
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
	aT = 8818017
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aU != 0 {
		goto U
	}
	aX = aT
V:
	F = aX
	G = 0
t:
	cw = Fn27873(m, G)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cy = Fn27873(m, cx)
	a = m.M
	if cw-cy == 0 {
		goto s
	}
	aY = 0
	Fn8929(m, aY, 8, 8761216, aY)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
s:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cA)+96)) = 0
	cB = Fn11418(m, 8714311, 31)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+100)) = cB
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5441(m, aZ, cD, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aa = Fn11258(m, h, 8702188, 6)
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
	cJ = Fn11418(m, 8502086, 26)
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
	Fn5928(m, c, A, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn5929(m, c)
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
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	Fn5993(m, e, cS)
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
	Fn9443(m, q)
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
	Fn9443(m, r)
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
	Fn9443(m, s)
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
	Fn9443(m, t)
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
	Fn9443(m, u)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5987(m, A, c5)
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
	Fn11804(m, c9)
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
	an = 8592962
	if am == an {
		goto al
	}
	K = am
	L = an
	ao = 5
am:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[64]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[64]))))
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
	Fn8929(m, aC, 2, 8907174, aC)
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
	Fn9443(m, i)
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
	Fn9443(m, j)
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
	Fn9443(m, k)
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
	Fn9443(m, l)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
l:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5987(m, 0, b6)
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
	Fn11804(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = aL
	goto b
aq:
	Fn28045(m, i)
	a = m.M
	goto i
ar:
	Fn28045(m, j)
	a = m.M
	goto j
as:
	Fn28045(m, k)
	a = m.M
	goto k
at:
	Fn28045(m, l)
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
	cu = Fn27873(m, p)
	a = m.M
	cv = Fn27873(m, Y)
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
	Fn5548(m, cH, ab)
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
	Fn9443(m, e)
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
	Fn9443(m, v)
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
	Fn9443(m, w)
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
	Fn9443(m, x)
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
	Fn9443(m, y)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
q:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5987(m, A, dl)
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
	Fn11804(m, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
y:
	Fn5925(m, c, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto d
aC:
	Fn5927(m, c, a1)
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
	H = Fn5989(m, A, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a1 = Fn5992(m, H)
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
	Fn28045(m, q)
	a = m.M
	goto c
ah:
	Fn28045(m, r)
	a = m.M
	goto e
ai:
	Fn28045(m, s)
	a = m.M
	goto f
aj:
	Fn28045(m, t)
	a = m.M
	goto g
ak:
	Fn28045(m, u)
	a = m.M
	goto h
ax:
	Fn28045(m, e)
	a = m.M
	goto m
ay:
	Fn28045(m, v)
	a = m.M
	goto n
az:
	Fn28045(m, w)
	a = m.M
	goto o
aA:
	Fn28045(m, x)
	a = m.M
	goto p
aB:
	Fn28045(m, y)
	a = m.M
	goto q
}
func Fn6634(m *base.Module, l0 int32) {
	a := m.M
	var z, d, A, B, b, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, n, bA, o, bB, e, f, p, bC, bD, bE, bF, bG int32
	var bH, i, q, r, j, bI, s, bJ, bK, c, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, t, dy, u, dz, g, h, v int32
	var dA, dB, dC, dD, dE, dF, k, w, x, l, dG, y, dH, dI, dJ int32
	_, _ = bE, dC
	z = m.G0
	d = z - 80
	m.G0 = d
	Fn7601(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8447173
	Fn7603(m, 2, d - -64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn6625(m, b, D, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn6625(m, b, F, 0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn6625(m, b, H, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn6625(m, b, J, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn6625(m, b, L, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn6625(m, b, O, 0, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn6625(m, b, Q, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn6625(m, b, S, 0, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn6625(m, b, U, 0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn6625(m, b, W, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn6625(m, b, Y, 0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn6625(m, b, aa, 0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn6625(m, b, ac, 0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn6625(m, b, ae, 0, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn6625(m, b, ag, 0, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn6625(m, b, ai, 0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[91]))
	Fn6625(m, b, ak, 0, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn6625(m, b, am, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn6625(m, b, ao, 0, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn6625(m, b, aq, 0, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn6625(m, b, as, 0, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn6625(m, b, au, 0, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn6625(m, b, aw, 0, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn6625(m, b, ay, 0, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn6625(m, b, aA, 0, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn6625(m, b, aC, 0, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn6625(m, b, aE, 0, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn6625(m, b, aG, 0, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn6625(m, b, aI, 0, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn6625(m, b, aK, 0, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn6625(m, b, aM, 0, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn6625(m, b, aO, 0, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn6625(m, b, aQ, 0, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn6625(m, b, aS, 0, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn6625(m, b, aU, 0, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn6625(m, b, aW, 0, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn6625(m, b, aY, 0, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn6625(m, b, a0, 0, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn6625(m, b, a2, 0, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[114]))
	Fn6625(m, b, a4, 0, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[115]))
	Fn6625(m, b, a6, 0, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn6625(m, b, a8, 0, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn6625(m, b, ba, 0, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[118]))
	Fn6625(m, b, bc, 0, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[119]))
	Fn6625(m, b, be, 0, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn6625(m, b, bg, 0, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn6625(m, b, bi, 0, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn6625(m, b, bk, 0, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn6625(m, b, bm, 0, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn6625(m, b, bo, 0, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn6625(m, b, bq, 0, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn6625(m, b, bs, 0, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn6625(m, b, bu, 0, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn6625(m, b, bw, 0, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn6625(m, b, by, 0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	n = Fn9499(m, 9357320)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o != 0 {
		goto b
	}
	j = n
c:
	Fn11322(m, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	s = 2
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j + s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8552928
	Fn7603(m, s, d+32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = Fn11261(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn6625(m, c, bM, 1, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn6625(m, c, bO, 1, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn6625(m, c, bQ, 1, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn6625(m, c, bS, 1, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn6625(m, c, bU, 1, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn6625(m, c, bW, 1, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn6625(m, c, bY, 1, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn6625(m, c, b0, 1, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn6625(m, c, b2, 1, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn6625(m, c, b4, 1, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn6625(m, c, b6, 1, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn6625(m, c, b8, 1, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn6625(m, c, ca, 1, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn6625(m, c, cc, 1, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn6625(m, c, ce, 1, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn6625(m, c, cg, 1, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[91]))
	Fn6625(m, c, ci, 1, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn6625(m, c, ck, 1, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[93]))
	Fn6625(m, c, cm, 1, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn6625(m, c, co, 1, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn6625(m, c, cq, 1, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn6625(m, c, cs, 1, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn6625(m, c, cu, 1, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn6625(m, c, cw, 1, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn6625(m, c, cy, 1, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn6625(m, c, cA, 1, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn6625(m, c, cC, 1, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn6625(m, c, cE, 1, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn6625(m, c, cG, 1, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn6625(m, c, cI, 1, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn6625(m, c, cK, 1, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn6625(m, c, cM, 1, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn6625(m, c, cO, 1, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn6625(m, c, cQ, 1, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn6625(m, c, cS, 1, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn6625(m, c, cU, 1, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn6625(m, c, cW, 1, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn6625(m, c, cY, 1, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn6625(m, c, c0, 1, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[114]))
	Fn6625(m, c, c2, 1, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[115]))
	Fn6625(m, c, c4, 1, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn6625(m, c, c6, 1, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn6625(m, c, c8, 1, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, _consts[118]))
	Fn6625(m, c, da, 1, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, _consts[119]))
	Fn6625(m, c, dc, 1, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn6625(m, c, de, 1, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn6625(m, c, dg, 1, 0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn6625(m, c, di, 1, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn6625(m, c, dk, 1, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn6625(m, c, dm, 1, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn6625(m, c, do, 1, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn6625(m, c, dq, 1, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn6625(m, c, ds, 1, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn6625(m, c, du, 1, 0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn6625(m, c, dw, 1, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	t = Fn9499(m, 9357320)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != 0 {
		goto d
	}
	l = t
e:
	Fn11322(m, c)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	y = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l + y
	*(*int32)(unsafe.Add(a, uint32(d))) = 8544232
	Fn7603(m, y, d)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn9443(m, l)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	dJ = m.ExcPending
	if dJ == 0 {
		m.G0 = d + 80
		return
	}
a:
	return
b:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = n
	f = bB
	p = o * 24
f:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if bC != 0 {
		goto g
	}
	i = e
h:
	q = 24
	r = p - q
	if r != 0 {
		e = i
		f = f + q
		p = r
		goto f
	}
	j = i
	goto c
g:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	bE = Fn11852(m, d+76, 0, 9038145, d+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i = bH
	goto h
d:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = t
	h = dz
	v = u * 24
i:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if dA != 0 {
		goto j
	}
	k = g
k:
	w = 24
	x = v - w
	if x != 0 {
		g = k
		h = h + w
		v = x
		goto i
	}
	l = k
	goto e
j:
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	dC = Fn11852(m, d+76, 0, 9038145, d+16)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+76))
	k = dF
	goto k
}
func Fn7272(m *base.Module, l0 int32, l1 int32) {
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
	bg = Fn9633(m, N, b+48, b+28, b+96)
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
	Fn9530(m, ag, 1, P, ah, N)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
l:
	Fn9529(m, 2, -1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = 0
	Fn9530(m, 1, z, z, z, z)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto b
	}
a:
	return
f:
	Fn9628(m, b+28)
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
	Fn9530(m, 10, r, bl, 0, N)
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
	A = Fn11265(m, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if A == 0 {
		goto A
	}
	aq = 1
	bv = Fn11269(m, A, aq, aq)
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
	v = Fn9493(m, i, 16, 0)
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
	b1 = Fn10037(m, b+48, b+28)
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
	b5 = Fn11309(m, b4, b+96)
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
	Fn9443(m, v)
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
		an = 8710982
	}
ad:
	d = an
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn9537(m, Q+1, 8678550, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
ab:
	an = 8705109
	goto ad
P:
	d = 8780740
	goto c
O:
	d = 8800673
	goto c
W:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	d = 8493992
	goto c
aa:
	d = 8896023
	goto c
Z:
	d = 8891287
	goto c
T:
	d = 8414685
	goto c
Y:
	d = 8839066
	goto c
X:
	d = 8839331
	goto c
V:
	d = 8869551
	goto c
S:
	d = 8758555
	goto c
R:
	d = 8494133
	goto c
Q:
	d = 8459864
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
	Fn9443(m, A)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
C:
	ar = Fn9498(m, i, 4)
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
	bA = *(*int32)(unsafe.Add(a, _consts[130]))
	if bA != 0 {
		goto i
	}
	bB = Fn11264(m, i)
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
	bN = Fn11309(m, bM, b+8)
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
	bQ = Fn11309(m, bP, b+96)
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
	Fn9443(m, ar)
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
	Fn9535(m, 2, 6, s)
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
	e = Fn11264(m, aR)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11272(m, e)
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
	cx = Fn10037(m, b+48, b+28)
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
	cO = Fn11307(m, e, cw, b+96)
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
	c = Fn11264(m, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Fn11270(m, c)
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
	ck = Fn10037(m, b+48, b+28)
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
		cI = Fn11775(m, f+16, cH)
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
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bP, b, J, as, at, au, i, c, K, L, av, N, O, aw, bQ, bR int32
	var bS, ax, bT, ay, az, aA, bU, j, bV, u, bW, bX, aB, bY, aC, bZ int32
	var aD, b0, k, b1, v, P, aE, Q, b2, R, b3, b4, aF, b5, aG, aH int32
	var aI, aJ, b6, aK, b7, S, l, b8, w, T, aL, U, b9, V, ca, cb int32
	var aM, cc, aN, aO, aP, aQ, cd, aR, ce, W, n, cf, x, X, aS, Y int32
	var cg, Z, ch, ci, aT, cj, aU, aV, aW, aX, ck, aY, cl, aa, o, ab int32
	var aZ, ac, a0, cm, ad, cn, co, a1, cp, a2, ae, a3, a4, a5, af, cq int32
	var a6, a7, a8, ag, a9, cr, ah, cs, ct, cu, p, ba, cv, bb, ai, y int32
	var aj, bc, cw, cx, cy, bd, cz, be, bf, bg, cA, g, d, ak, bh, al int32
	var bi, cB, am, cC, cD, bj, cE, bk, bl, h, z, cF, A, an, B, C int32
	var bm, cG, cH, cI, bn, cJ, bo, bp, bq, br, ao, D, e, bs, cK, cL int32
	var cM, bt, cN, bu, bv, bw, cO, E, ap, F, G, bx, cP, cQ, cR, by int32
	var cS, bz, bA, bB, bC, aq, H, ar, bD, cT, cU, cV, bE, cW, bF, bG int32
	var cX, q, cY, cZ, bH, c0, r, c1, c2, bI, c3, s, c4, c5, bJ, c6 int32
	var t, c7, c8, bK, c9, bL, bM, f, da, bN, bO, db, dc, dd, de, df int32
	var I, dg, dh, di, dj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bW, b3, ca, ch, cn, cs, cx, cC, cH, cL, cQ, cU
	bP = m.G0
	b = bP - 32
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	if l4 != 0 {
		goto q
	}
	J = 25554896
r:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if as == 0 {
		goto s
	}
t:
	if l4 != 0 {
		goto u
	}
	i = 25554888
v:
	if l4 != 0 {
		goto w
	}
	c = 960
x:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[132]))
	N = *(*int32)(unsafe.Add(a, uint32(av)+12))
	O = N + L
	if l4&1 != 0 {
		goto y
	}
	aw = 964
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[131])))
	if uint32(bQ) <= uint32(O) {
		goto A
	}
	ay = K
	az = L
B:
	if N != 0 {
		goto C
	}
D:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = O
b:
	j = Fn7993(m, l0, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bW = Fn11745(m, b+24, u, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if u != 0 {
		goto E
	}
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = u
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aD&64 != 0 {
		goto c
	}
	if aD&128 != 0 {
		goto G
	}
	Fn9443(m, j)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
c:
	k = Fn7993(m, l2, l3)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P != 0 {
		goto H
	}
	R = v
I:
	b3 = Fn11745(m, b+16, R, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = R
	aH = aF
	aI = b5
J:
	if v != 0 {
		goto K
	}
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = aG
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aK&64 != 0 {
		goto d
	}
	if aK&128 != 0 {
		goto M
	}
	Fn9443(m, k)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
d:
	S = 0
	l = Fn7553(m, l0, l1, S, 11, S, S, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 0 {
		goto N
	}
	V = w
O:
	ca = Fn11745(m, b+8, V, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = V
	aO = aM
	aP = cc
P:
	if w != 0 {
		goto Q
	}
R:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aN
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aR&64 != 0 {
		goto e
	}
	if aR&128 != 0 {
		goto S
	}
	Fn9443(m, l)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
e:
	W = 0
	n = Fn7553(m, l2, l3, W, 11, W, W, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != 0 {
		goto T
	}
	Z = x
U:
	ch = Fn11745(m, b, Z, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = aT
	aV = Z
	aW = cj
V:
	if x != 0 {
		goto W
	}
X:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aV
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aY&64 != 0 {
		goto f
	}
	if aY&128 != 0 {
		goto Y
	}
	Fn9443(m, n)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if o == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	if ab != 0 {
		goto Z
	}
	ad = o
aa:
	cn = Fn11745(m, i, ad, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	cp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	ae = ad
	a3 = cp
ab:
	if o != 0 {
		goto ac
	}
ad:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ae
	a6 = ae
	a7 = a5
ae:
	a8 = 1
	ag = a6 + a8
	if l4&a8 != 0 {
		goto af
	}
	a9 = 964
ag:
	cr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[131])))
	if uint32(ag) < uint32(cr) {
		p = ag
		ba = a7
		goto ah
	}
	ah = ag
ai:
	cs = Fn11745(m, i, ah, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	p = ah
	ba = cu
ah:
	cv = 61
	*(*uint8)(unsafe.Add(a, uint32(p+ba+15))) = uint8(cv)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if y == 0 {
		goto h
	}
	aj = p + y
	if l4&1 != 0 {
		goto aj
	}
	bc = 964
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[131])))
	if uint32(cw) <= uint32(aj) {
		goto al
	}
	be = bb
	bf = p
am:
	if y != 0 {
		goto an
	}
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = aj
h:
	if l4 != 0 {
		goto ap
	}
	g = 25554880
aq:
	if l4 != 0 {
		goto ar
	}
	d = 952
as:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	if ak == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bh + 27
	if l4&1 != 0 {
		goto au
	}
	bi = 956
av:
	cB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[131])))
	if uint32(al) < uint32(cB) {
		bk = bh
		bl = ak
		h = al
		goto aw
	}
	am = al
ax:
	cC = Fn11745(m, g, am, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	cE = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = cE
	bl = bj
	h = am
aw:
	z = bk + bl
	cF = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(z)+39)) = cF
	dg = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = di
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an == 0 {
		goto ay
	}
	B = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if B == 0 {
		goto az
	}
	C = B + h
	if l4&1 != 0 {
		goto aA
	}
	bm = 956
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[131])))
	if uint32(cG) <= uint32(C) {
		goto aC
	}
	bo = A
	bp = h
aD:
	if B != 0 {
		goto aE
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = C
	ao = br
	D = C
i:
	e = D + 9
	if l4&1 != 0 {
		goto aG
	}
	bs = 956
aH:
	cK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[131])))
	if uint32(cK) <= uint32(e) {
		goto aI
	}
	bu = ao
	bv = D
aJ:
	bw = bu + bv
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	*(*uint8)(unsafe.Add(a, uint32(bw)+24)) = uint8(cO)
	dj = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(bw)+16)) = dj
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap == 0 {
		goto aK
	}
	F = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if F == 0 {
		goto aL
	}
	G = F + e
	if l4&1 != 0 {
		goto aM
	}
	bx = 956
aN:
	cP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[131])))
	if uint32(cP) <= uint32(G) {
		goto aO
	}
	bz = E
	bA = e
aP:
	if F != 0 {
		goto aQ
	}
aR:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = G
	aq = bC
	H = G
j:
	ar = H + 4
	if l4&1 != 0 {
		goto aS
	}
	bD = 956
aT:
	cT = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[131])))
	if uint32(cT) <= uint32(ar) {
		goto aU
	}
	bF = aq
	bG = H
aV:
	*(*int32)(unsafe.Add(a, uint32(bF+bG)+16)) = 1043275810
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = ar
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 0 {
		goto a2
	}
a3:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if as == bL {
		goto a4
	}
a5:
	m.G0 = b + 32
	return
q:
	J = 25554760
	goto r
s:
	if l4 != 0 {
		goto a6
	}
	at = 25554840
a7:
	base.MemoryFill(m, at, int32(0), int32(88))
	if l4 != 0 {
		goto a8
	}
	au = 25554908
a9:
	*(*int32)(unsafe.Add(a, uint32(au))) = l4
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	goto t
a6:
	at = 25554704
	goto a7
a8:
	au = 25554772
	goto a9
u:
	i = 25554752
	goto v
w:
	c = 824
	goto x
y:
	aw = 828
	goto z
A:
	bR = Fn11745(m, i, O, 0)
	a = m.M
	bS = m.ExcPending
	if bS == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
		bT = *(*int32)(unsafe.Add(a, uint32(ax)+12))
		ay = ax
		az = bT
		goto B
	}
a:
	return
C:
	aA = 16
	base.MemoryCopy(m, ay+az+aA, av+aA, N)
	goto D
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = 16
	base.MemoryCopy(m, aB+bY+aC, j+aC, u)
	goto F
G:
	Fn28045(m, j)
	a = m.M
	goto c
H:
	aE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = aE + v
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(Q) < uint32(b2) {
		aG = Q
		aH = P
		aI = aE
		goto J
	}
	R = Q
	goto I
K:
	aJ = 16
	base.MemoryCopy(m, aH+aI+aJ, k+aJ, v)
	goto L
M:
	Fn28045(m, k)
	a = m.M
	goto d
N:
	aL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aL + w
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(U) < uint32(b9) {
		aN = U
		aO = T
		aP = aL
		goto P
	}
	V = U
	goto O
Q:
	aQ = 16
	base.MemoryCopy(m, aO+aP+aQ, l+aQ, w)
	goto R
S:
	Fn28045(m, l)
	a = m.M
	goto e
T:
	aS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = aS + x
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(Y) < uint32(cg) {
		aU = X
		aV = Y
		aW = aS
		goto V
	}
	Z = Y
	goto U
W:
	aX = 16
	base.MemoryCopy(m, aU+aW+aX, n+aX, x)
	goto X
Y:
	Fn28045(m, n)
	a = m.M
	goto f
g:
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	if af == 0 {
		goto ba
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)+12))
	a6 = cq
	a7 = af
	goto ae
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = aZ + o
	if l4&1 != 0 {
		goto bb
	}
	a0 = 964
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[131])))
	if uint32(ac) < uint32(cm) {
		a2 = ab
		ae = ac
		a3 = aZ
		goto ab
	}
	ad = ac
	goto aa
bb:
	a0 = 828
	goto bc
ac:
	a4 = 16
	base.MemoryCopy(m, a2+a3+a4, aa+a4, o)
	goto ad
ba:
	ah = 1
	goto ai
af:
	a9 = 828
	goto ag
aj:
	bc = 828
	goto ak
al:
	cx = Fn11745(m, i, aj, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	cz = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = bd
	bf = cz
	goto am
an:
	bg = 16
	base.MemoryCopy(m, be+bf+bg, ai+bg, y)
	goto ao
ap:
	g = 25554744
	goto aq
ar:
	d = 816
	goto as
at:
	am = 27
	goto ax
au:
	bi = 820
	goto av
ay:
	ao = A
	D = h
	goto i
az:
	ao = A
	D = h
	goto i
aA:
	bm = 820
	goto aB
aC:
	cH = Fn11745(m, g, C, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = bn
	bp = cJ
	goto aD
aE:
	bq = 16
	base.MemoryCopy(m, bo+bp+bq, an+bq, B)
	goto aF
aG:
	bs = 820
	goto aH
aI:
	cL = Fn11745(m, g, e, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	cN = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = bt
	bv = cN
	goto aJ
aK:
	aq = E
	H = e
	goto j
aL:
	aq = E
	H = e
	goto j
aM:
	bx = 820
	goto aN
aO:
	cQ = Fn11745(m, g, G, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	cS = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = by
	bA = cS
	goto aP
aQ:
	bB = 16
	base.MemoryCopy(m, bz+bA+bB, ap+bB, F)
	goto aR
aS:
	bD = 820
	goto aT
aU:
	cU = Fn11745(m, g, ar, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	cW = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = bE
	bG = cW
	goto aV
aW:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cY&64 != 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	bH = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto k
	}
	Fn9443(m, q)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto aX
aY:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c1&64 != 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto l
	}
	Fn9443(m, r)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto aZ
a0:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if c4&64 != 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto m
	}
	Fn9443(m, s)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a1
a2:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if c7&64 != 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto n
	}
	Fn9443(m, t)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a3
a4:
	if l4 != 0 {
		goto bd
	}
	bM = 6340
be:
	f = Fn9002(m, 8600148, 12, 7148, 0, 112)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bN == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bO == 0 {
		goto o
	}
	m.T0[bN].(func(*base.Module, int32))(m, bO)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	dc = Fn9003(m, f)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto bf
	}
p:
	goto a5
bd:
	bM = 6339
	goto be
bf:
	Fn8986(m, f)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn9873(m *base.Module, l0 int32, l1 int32) {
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
	Fn11874(m, 64, 8525912, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11874(m, 64, 8666838, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11874(m, 64, 8826940, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11874(m, 64, 8666782, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11874(m, 64, 8525912, 0)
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
	Fn9692(m, b, 7409, l1)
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
	Fn9690(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn9675(m, 2)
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
	ba = Fn9883(m, d+24, b, 2, 0, -1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9690(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[139]))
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
	j = Fn9490(m, P)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[139])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + P
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 32
	p = j + 16
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = 66
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ba
	bf = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto e
G:
	Fn11874(m, 64, 8666680, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11874(m, 64, 8969694, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11874(m, 64, 8870245, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11874(m, 64, 8464366, 0)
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
	Fn11874(m, 64, 8446257, 0)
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
	Fn11874(m, 64, 8900694, 0)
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
	Fn11874(m, 64, 8446257, 0)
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
	G = *(*int32)(unsafe.Add(a, _consts[141]))
	v = *(*int32)(unsafe.Add(a, uint32(G)+104))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cA&64 == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	i = *(*int32)(unsafe.Add(a, _consts[142]))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aS = 9357320
	w = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if w == 0 {
		goto ab
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if cD&64 != 0 {
		goto ac
	}
	X = 9258070
	aT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aT == 0 {
		goto ad
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto ae
	}
	cE = *(*int32)(unsafe.Add(a, _consts[50]))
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
	cG = Fn11854(m, 0, 8388816, d)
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
	Fn9885(m, g)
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
	Fn11874(m, 64, 8827578, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn11874(m, 64, 8434042, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11874(m, 64, 8526480, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn11874(m, 64, 8552261, 0)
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
	Fn9885(m, cl)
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
	Fn11874(m, 64, 8666541, 0)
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
	Fn11874(m, 64, 8433995, 0)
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
	*(*int32)(unsafe.Add(a, _consts[140])) = bZ
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+2)))
	b1 = *(*int32)(unsafe.Add(a, _consts[143]))
	k = Fn9876(m, bY, b0, d+23, 1, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	b3 = Fn9877(m, d+24, k, aH)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto al
	}
	Fn9690(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aJ = 0
	cc = *(*int32)(unsafe.Add(a, _consts[144]))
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
	t = *(*int32)(unsafe.Add(a, _consts[139]))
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
	l = Fn9490(m, W)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, _consts[139])) = l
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
	cg = *(*int32)(unsafe.Add(a, _consts[140]))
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
	av = *(*int32)(unsafe.Add(a, _consts[50]))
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
	bU = Fn11678(m, f+aC, F, aB+aC, F)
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
	Fn11874(m, 64, 8645193, 0)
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
	ai = *(*int32)(unsafe.Add(a, _consts[50]))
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
	by = Fn11678(m, e+ap, D, ao+ap, D)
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
	Fn11878(m, ag, 8757869, ag)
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
	S = Fn9884(m, bB, bC)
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
	Fn9443(m, e)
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
	Fn11874(m, 64, 8505811, 0)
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
	bq = Fn11678(m, e+ak, Q, aj+ak, Q)
	a = m.M
	if bq != 0 {
		br = *(*int32)(unsafe.Add(a, _consts[50]))
		bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
		q = bs
		R = br
		goto aH
	}
	E = 1
	goto i
aI:
	am = 16
	bu = Fn11678(m, e+am, q, al+am, q)
	a = m.M
	if bu != 0 {
		bv = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn9443(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto g
aw:
	ax = 16
	bM = Fn11678(m, f+ax, T, aw+ax, T)
	a = m.M
	if bM != 0 {
		bN = *(*int32)(unsafe.Add(a, _consts[50]))
		bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
		r = bO
		U = bN
		goto ax
	}
	s = 1
	goto h
ay:
	az = 16
	bQ = Fn11678(m, f+az, r, ay+az, r)
	a = m.M
	if bQ != 0 {
		bR = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn28045(m, f)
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
	Fn9443(m, k)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
o:
	Fn9690(m, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn9668(m, d+24)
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
	cN = *(*int32)(unsafe.Add(a, _consts[145]))
	aW = Fn9876(m, cL, cM, d+24, 0, cN)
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
	Fn11804(m, cR)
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
func Fn10491(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[146])) = cO
	C = 1
m:
	return C
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[146])) = aX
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
	Fn11215(m, p)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[147])) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	bd = *(*int32)(unsafe.Add(a, _consts[148]))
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
	Fn11215(m, I)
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
	Fn11804(m, e)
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
	Fn11215(m, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto c
I:
	Fn11600(m, l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
C:
	Fn11600(m, p)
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
	*(*int32)(unsafe.Add(a, _consts[149])) = q
	Q = 25638744
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = Q
	goto K
s:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[146])) = bf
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
	Fn11215(m, t)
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
	*(*int32)(unsafe.Add(a, _consts[147])) = l0
f:
	u = *(*int32)(unsafe.Add(a, uint32(al)))
	bS = *(*int32)(unsafe.Add(a, _consts[148]))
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
	Fn11215(m, X)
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
	Fn11804(m, f)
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
	Fn10113(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto O
P:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn10122(m, bp)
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
	Fn11215(m, af)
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
	Fn11804(m, g)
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
	Fn11215(m, n)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto d
af:
	Fn11600(m, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto d
U:
	Fn11600(m, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto d
V:
	bJ = 25638368
	c = *(*int32)(unsafe.Add(a, _consts[150]))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[150])) = am
	cP = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, _consts[147])) = cP
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = bK - c
	if an == 16384 {
		goto ag
	}
	ap = *(*int32)(unsafe.Add(a, _consts[151]))
	if 31 < uint32(ap) {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, _consts[152]))
	if an != bO {
		goto n
	}
	bP = 25639492
	bQ = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, _consts[151])) = ap + 1
	*(*int32)(unsafe.Add(a, _consts[153])) = c
	goto f
ag:
	ao = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(ao) <= 31 {
		goto ah
	}
	Fn9443(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto f
ah:
	bL = 25639500
	bM = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM
	*(*int32)(unsafe.Add(a, _consts[154])) = ao + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = c
	goto f
n:
	Fn9443(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[149])) = u
	aq = 25638744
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
	Fn11626(m, at)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11621(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9488(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[146])) = h
	if A&262144 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = l0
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
	cf = *(*int32)(unsafe.Add(a, _consts[148]))
	if cf != 0 {
		goto ao
	}
	return v + 28 | 1
ak:
	Fn10059(m, l0)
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
	b2 = 25638368
	d = *(*int32)(unsafe.Add(a, _consts[150]))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[150])) = au
	cQ = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, _consts[147])) = cQ
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = b3 - d
	if av == 16384 {
		goto ap
	}
	ax = *(*int32)(unsafe.Add(a, _consts[151]))
	if 31 < uint32(ax) {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[152]))
	if av != b7 {
		goto p
	}
	b8 = 25639492
	b9 = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b9
	*(*int32)(unsafe.Add(a, _consts[151])) = ax + 1
	*(*int32)(unsafe.Add(a, _consts[153])) = d
	goto i
ap:
	aw = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(aw) <= 31 {
		goto aq
	}
	Fn9443(m, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto i
aq:
	b4 = 25639500
	b5 = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	*(*int32)(unsafe.Add(a, _consts[154])) = aw + 1
	*(*int32)(unsafe.Add(a, _consts[155])) = d
	goto i
p:
	Fn9443(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto i
an:
	Fn10058(m, h)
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
	*(*int32)(unsafe.Add(a, _consts[149])) = v
	ay = 25638744
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = ay
	goto as
u:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[146])) = ch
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
	Fn10122(m, cB)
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
	Fn11215(m, y)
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
	Fn11215(m, aF)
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
	Fn11804(m, i)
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
	Fn10113(m, cp)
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
	Fn11215(m, aN)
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
	Fn11804(m, j)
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
	Fn11600(m, y)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	return 1
v:
	Fn10059(m, l0)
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
	Fn10058(m, k)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = Fn12849(m, l0)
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
	X = 9082555
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	Y = -1
	h = 0
	a7 = Fn12280(m, h, h, h, h, h, 14, V, 3, h, X, W, h, a6-W, 9314194, q)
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
	Fn12269(m, r, r, r, 14, r)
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
	Fn12269(m, E, E, E, 14, E)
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
	Fn12269(m, D, D, D, 14, D)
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
	Fn12855(m, l0, Z, 0, l2, aa, aa)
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
	ck = *(*int32)(unsafe.Add(a, _consts[156]))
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
	aq = Fn12849(m, l0)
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
	Fn12855(m, l0, bq, 0, ao, ap, ap)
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
	Fn12855(m, l0, bk, 0, ai, aj, aj)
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
	Fn12855(m, l0, bn, 0, al, am, am)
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
	Fn12855(m, l0, ab, 0, l2, ag, ag)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
J:
	F = Fn12849(m, l0)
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
	Fn12855(m, l0, bg, 0, ae, af, af)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	ac = -1
	Fn12855(m, l0, ab, 0, F, ac, ac)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto L
M:
	G = Fn12849(m, l0)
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
	H = Fn12849(m, l0)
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
	I = Fn12849(m, l0)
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
	J = Fn12849(m, l0)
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
	Fn12269(m, v, v, v, 14, v)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
Q:
	Fn12859(m, b)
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
	bW = Fn12873(m, l0, bV, ax, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW < 0 {
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = Fn12874(m, l0)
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
	Fn12855(m, l0, az, 0, aD, w, -1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
V:
	Fn12855(m, l0, az, 0, j, -1, w)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aI = l3 + 36
W:
	cg = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = -1
	Fn12855(m, l0, cg, 0, j, aJ, aJ)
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
	x = Fn12874(m, l0)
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
	Fn12855(m, l0, ca, 0, j, -1, x)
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
	Fn12855(m, l0, cc, 0, aH, x, -1)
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
	Fn12269(m, s, s, s, 14, s)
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
	av = Fn12689(m, au)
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
	Fn12269(m, u, u, u, 14, u)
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
	Fn12269(m, t, t, t, 14, t)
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
	Fn12859(m, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	c = ay
	goto b
T:
	L = Fn12849(m, l0)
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
	N = Fn12849(m, l0)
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
	Fn12269(m, y, y, y, 14, y)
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
	aP = Fn12849(m, l0)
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
	Fn12855(m, l0, l1, 0, Q, aO, aO)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	Fn12859(m, l3)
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
	Fn12855(m, l0, l1, l3, f, aW, aW)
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
	cI = *(*int32)(unsafe.Add(a, _consts[156]))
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
	R = Fn12849(m, l0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if R == 0 {
		goto as
	}
	aR = -1
	Fn12855(m, l0, R, 0, A, aR, aR)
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
	Fn12855(m, l0, l1, 0, f, a1, a1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	a0 = -1
	Fn12855(m, l0, f, l3, f, a0, a0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	aY = -1
	Fn12855(m, l0, l1, 0, f, aY, aY)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aZ = -1
	Fn12855(m, l0, f, l3, f, aZ, aZ)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	aX = -1
	Fn12855(m, l0, l1, 0, f, aX, aX)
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
	Fn12269(m, B, B, B, 14, B)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn12922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, aK, aL, b, f, am, aM, aN, aO, y, h, j, aP, aQ, aR, aS int32
	var aT, aU, r, C, D, E, aV, aW, aX, aY, aZ, a0, s, F, G, H int32
	var a1, an, i, k, a2, a3, a4, a5, a6, a7, t, I, J, K, a8, a9 int32
	var ba, bb, bc, bd, u, L, N, O, be, ao, bf, ap, aq, ar, as, P int32
	var bg, l, o, Q, at, R, S, au, T, av, U, V, bh, bi, bj, bk int32
	var bl, z, aw, bm, n, ax, ay, p, W, az, X, Y, aA, Z, aB, aa int32
	var bn, bo, A, aC, q, bp, bq, br, aD, bs, aE, aF, aG, e, bt, aH int32
	var bu, bv, bw, bx, by, bz, v, ab, ac, ad, bA, ae, bB, bC, bD, bE int32
	var bF, w, af, ag, ah, bG, bH, bI, B, g, aI, bJ, bK, bL, bM, bN int32
	var x, ai, aj, ak, bO, bP, c, d, aJ, bQ int32
	al = 0
	aK = m.G0
	m.G0 = aK - 32
	aL = m.G0
	if aL < al {
		goto r
	}
	if l1 != 0 {
		goto s
	}
b:
	bQ = m.G0
	m.G0 = bQ + 32
	return
r:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
s:
	b = l1
	f = al
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	switch am {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 11, 13:
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 0 {
		goto x
	}
	ap = am
y:
	if ap == 7 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aq == 0 {
		goto h
	}
	Fn12922(m, l0, aq, b)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ar != 0 {
		goto z
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as != 4 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = P
C:
	if bg != 0 {
		goto D
	}
	o = l
i:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	at = 10
	if uint32(at) <= uint32(Q-at) {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if R == 0 {
		goto d
	}
	S = R
F:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = o
	au = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if au != 0 {
		S = au
		goto F
	}
	o = R
	goto i
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aJ != 0 {
		b = aJ
		f = d
		goto t
	}
	goto b
c:
	if as&-2 != 18 {
		e = b
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		goto G
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if bp != 0 {
		e = b
		goto e
	}
	if l2|f == 0 {
		B = b
		goto j
	}
	if f == 0 {
		goto H
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bs
	aE = q
	aF = f
	aG = q
I:
	*(*int32)(unsafe.Add(a, uint32(aF)+32)) = aE
	e = aG
e:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bt {
	case 0:
		g = e
		goto k
	case 1:
		goto J
	case 2:
		goto K
	default:
		c = e
		d = e
		goto a
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if aw == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = aw
	ax = z
	ay = z + 32
L:
	if bm != 0 {
		goto m
	}
	p = n
n:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	az = 10
	if uint32(az) <= uint32(W-az) {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if X == 0 {
		goto f
	}
	Y = X
N:
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = p
	aA = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if aA != 0 {
		Y = aA
		goto N
	}
	p = X
	goto n
O:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bl
	c = b
	d = r
	goto a
P:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bk
	c = b
	d = s
	goto a
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bj
	c = b
	d = t
	goto a
R:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bi
	c = b
	d = u
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(an-15) < 2 {
		goto T
	}
	switch an - 10 {
	case 0:
		goto U
	default:
		c = b
		d = b
		goto a
	case 8, 9:
		goto V
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 19 < uint32(y) {
		goto X
	}
	if y != 10 {
		goto Y
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto Z
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if j == 0 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP == 17 {
		goto ab
	}
	c = b
	d = b
	goto a
w:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if aM != 65533 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
		aN = 65533
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aN)
		aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn12922(m, l0, aO, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		c = b
		d = f
		goto a
	}
	c = b
	d = f
	goto a
W:
	c = b
	d = b
	goto a
X:
	c = b
	d = b
	goto a
ab:
	if f != 0 {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if h == aX {
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if h == aZ {
		goto ae
	}
	s = 0
	F = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if F == s {
		c = b
		d = s
		goto a
	}
	if h == F {
		goto P
	}
	G = F
af:
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if H == 0 {
		c = b
		d = s
		goto a
	}
	if h != H {
		G = H
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = a1
	c = b
	d = s
	goto a
ag:
	if f != 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b == aR {
		goto ai
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b == aT {
		goto aj
	}
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if C == r {
		c = b
		d = r
		goto a
	}
	if b == C {
		goto O
	}
	D = C
ak:
	E = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if E == 0 {
		c = b
		d = r
		goto a
	}
	if b != E {
		D = E
		goto ak
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = aV
	c = b
	d = r
	goto a
Y:
	if y == 17 {
		goto ag
	}
	if int32(1)<<(uint(y)%32)&885504 == 0 {
		c = b
		d = b
		goto a
	}
	goto g
Z:
	c = b
	d = b
	goto a
aa:
	c = b
	d = b
	goto a
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aQ
	c = b
	d = f
	goto a
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aS
	c = b
	d = 0
	goto a
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aU
	c = b
	d = 0
	goto a
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aW
	c = b
	d = f
	goto a
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aY
	c = b
	d = 0
	goto a
ae:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = a0
	c = b
	d = 0
	goto a
S:
	c = b
	d = b
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto b
al:
	if f != 0 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if i == ba {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if i == bc {
		goto ao
	}
	u = 0
	L = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if L == u {
		c = b
		d = u
		goto a
	}
	if i == L {
		goto R
	}
	N = L
ap:
	O = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if O == 0 {
		c = b
		d = u
		goto a
	}
	if i != O {
		N = O
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = be
	c = b
	d = u
	goto a
V:
	if f != 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b == a4 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b == a6 {
		goto as
	}
	t = 0
	I = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if I == t {
		c = b
		d = t
		goto a
	}
	if b == I {
		goto Q
	}
	J = I
at:
	K = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if K == 0 {
		c = b
		d = t
		goto a
	}
	if b != K {
		J = K
		goto at
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = a8
	c = b
	d = t
	goto a
U:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == 0 {
		goto au
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if k == 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a2&-2 == 18 {
		goto al
	}
	c = b
	d = b
	goto a
au:
	c = b
	d = b
	goto a
av:
	c = b
	d = b
	goto a
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a3
	c = b
	d = f
	goto a
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = a5
	c = b
	d = 0
	goto a
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = a7
	c = b
	d = 0
	goto a
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a9
	c = b
	d = f
	goto a
an:
	bb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bb
	c = b
	d = 0
	goto a
ao:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = bd
	c = b
	d = 0
	goto a
x:
	Fn12922(m, l0, ao, b)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bf
	goto y
z:
	Fn12922(m, l0, ar, b)
	a = m.M
	goto A
B:
	c = b
	d = b
	goto a
D:
	z = P
	goto l
aw:
	V = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bh
	if V != 0 {
		l = V
		goto C
	}
	goto c
d:
	if o == l {
		goto o
	}
	T = o
ax:
	av = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if av != 0 {
		o = av
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if U == 0 {
		goto o
	}
	if U != l {
		T = U
		goto ax
	}
o:
	goto aw
E:
	if 8 < uint32(Q) {
		goto d
	}
	if int32(1)<<(uint(Q)%32)&505 != 0 {
		z = l
		goto l
	}
	goto d
p:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if aC != 0 {
		n = aC
		ax = A
		ay = A + 32
		goto L
	}
	goto c
m:
	A = n
	goto p
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bo
	A = ax
	goto p
f:
	if p == n {
		goto q
	}
	Z = p
az:
	aB = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if aB != 0 {
		p = aB
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if aa == 0 {
		goto q
	}
	if aa != n {
		Z = aa
		goto az
	}
q:
	goto ay
M:
	if 8 < uint32(W) {
		goto f
	}
	if int32(1)<<(uint(W)%32)&505 != 0 {
		goto m
	}
	goto f
k:
	if l2 == 0 {
		goto aA
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aI-15) < 2 {
		goto aB
	}
	if 2 < uint32(aI-17) {
		goto aC
	}
	if f != 0 {
		goto aD
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if g == bK {
		goto aE
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if g == bM {
		goto aF
	}
	x = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ai == x {
		c = g
		d = x
		goto a
	}
	if g != ai {
		goto aG
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bP
	c = g
	d = x
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	c = B
	d = B
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	g = b
	goto k
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bq == q {
		e = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = br
	aF = aD
	aG = aD
	goto I
aH:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bI
	c = e
	d = w
	goto a
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bH
	c = e
	d = v
	goto a
J:
	if l2 == 0 {
		goto aJ
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 19 < uint32(ae) {
		goto aK
	}
	if ae != 17 {
		goto aL
	}
	if f != 0 {
		goto aM
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if e == bC {
		goto aN
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if e == bE {
		goto aO
	}
	w = 0
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if af == w {
		c = e
		d = w
		goto a
	}
	if e == af {
		goto aH
	}
	ag = af
aP:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if ah == 0 {
		c = e
		d = w
		goto a
	}
	if e != ah {
		ag = ah
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = bG
	c = e
	d = w
	goto a
K:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aH == 0 {
		goto aQ
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bu != 1 {
		goto aR
	}
	if f != 0 {
		goto aS
	}
	if l2 == 0 {
		B = e
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if e == bw {
		goto aT
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if e == by {
		goto aU
	}
	v = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ab == v {
		c = e
		d = v
		goto a
	}
	if e == ab {
		goto aI
	}
	ac = ab
aV:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if ad == 0 {
		c = e
		d = v
		goto a
	}
	if e != ad {
		ac = ad
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = bA
	c = e
	d = v
	goto a
aQ:
	c = e
	d = e
	goto a
aR:
	c = e
	d = e
	goto a
aS:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bv
	c = e
	d = f
	goto a
aT:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bx
	c = e
	d = 0
	goto a
aU:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bz
	c = e
	d = 0
	goto a
aJ:
	c = e
	d = e
	goto a
aK:
	c = e
	d = e
	goto a
aL:
	if int32(1)<<(uint(ae)%32)&885504 != 0 {
		goto g
	}
	c = e
	d = e
	goto a
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bB
	c = e
	d = f
	goto a
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bD
	c = e
	d = 0
	goto a
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bF
	c = e
	d = 0
	goto a
aA:
	c = g
	d = g
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto b
aC:
	c = g
	d = g
	goto a
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bJ
	c = g
	d = f
	goto a
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bL
	c = g
	d = 0
	goto a
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bN
	c = g
	d = 0
	goto a
aG:
	aj = ai
aW:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	if ak == 0 {
		c = g
		d = x
		goto a
	}
	if g != ak {
		aj = ak
		goto aW
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = bO
	c = g
	d = x
	goto a
}
func Fn13802(m *base.Module, l0 int32) int32 {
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
	bc = Fn13800(m, l0)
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
	Fn15026(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15027(m, 8980751, 602, 8553104)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn13798(m, l0, 50, 786691)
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
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8980751, 698, 8553104)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn13798(m, l0, 10, 260)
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
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15027(m, 8980751, 592, 8553104)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15027(m, 8980751, 618, 8553104)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 198)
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
	at = Fn15178(m, G)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if uint32(at-1) < 64 {
		f = at
		goto g
	}
	Fn15026(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15027(m, 8980751, 727, 8553104)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 524294)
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
	Fn15026(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15027(m, 8980751, 711, 8553104)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn13798(m, l0, 10, 262)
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
	Fn15026(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn15027(m, 8980751, 753, 8553104)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn13798(m, l0, 20, 281)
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
	cB = Fn15030(m)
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
	cW = Fn15033(m)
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
	Fn15026(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15027(m, 8980751, 892, 8553104)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 146)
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
	Fn15908(m, h, 8980751, 936)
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
	aJ = Fn15811(m, k, 8, 8980751, 765)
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
	Fn15026(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn15027(m, 8980751, 767, 8553104)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 524303)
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
	Fn15026(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15027(m, 8980751, 745, 8553104)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn13798(m, l0, 50, 160)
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
	Fn15026(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn15027(m, 8980751, 868, 8553104)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn13798(m, l0, 20, 281)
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
	cM = Fn15031(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	cP = Fn13803(m, l0, cO, 104)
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
	cH = Fn15033(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	d = -2
	goto c
k:
	cR = Fn15033(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn15027(m, 8980751, 820, 8553104)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn13798(m, l0, 20, 281)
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
	dq = Fn13803(m, l0, dp, 0)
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
	Fn15026(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn15027(m, 8980751, 909, 8553104)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn13798(m, l0, 10, 298)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	d = x
	goto c
aq:
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn15908(m, dx, 8980751, 934)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn15002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	n = Fn15829(m, l5, 20)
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
	aY = Fn28022(m, l2)
	a = m.M
	ad = aY
v:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(s))) = 8803039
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
	ag = Fn15805(m, a7, b+8)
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
	d = Fn14988(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if d == 0 {
		goto E
	}
	cw = Fn14965(m, d, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto F
	}
G:
	Fn15026(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15027(m, 8974262, 602, 8625305)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aF = 0
	Fn15028(m, 60, 524348, aF, aF)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
d:
	Fn14989(m, d)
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
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8974262, 849, 8405873)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 60, 524348, ab, ab)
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
	a0 = Fn28022(m, l6)
	a = m.M
	af = a0
H:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(t))) = 8549627
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = a1
	dm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(y))) = dn
	goto y
z:
	Fn15026(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15027(m, 8974262, 867, 8405873)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 60, 524303, F, F)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = F
	goto e
c:
	Fn15026(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15027(m, 8974262, 912, 8405873)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 60, 524348, Z, Z)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn14989(m, c)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	r = Z
	goto e
A:
	c = Fn14988(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if c == 0 {
		goto I
	}
	bd = Fn14965(m, c, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bf = Fn14966(m, c, l2)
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
	f = Fn15906(m, 28, 8974262, 470)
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
	u = Fn16511(m)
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
	al = Fn16291(m, l5)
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
	K = Fn16324(m, j, J)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn16323(m, j)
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
	Fn15152(m, l5, 10, 9765, b+104, 10006, 10007, 10008)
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
	Fn14986(m, l5, 9766, b+104)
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
	bF = Fn16528(m, am)
	a = m.M
	N = bF
l:
	if N == 0 {
		goto W
	}
	bG = Fn14974(m, c, 9767)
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
	bI = Fn14975(m, c, f)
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
	bK = Fn14976(m, c, 9768)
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
	Fn16323(m, g)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
X:
	bU = Fn14971(m, c, l5, l6)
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
	h = Fn15906(m, 24, 8974262, 917)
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
	Fn14989(m, aC)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	r = 0
	goto e
I:
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8974262, 883, 8405873)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 60, 524348, G, G)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	r = G
	goto e
J:
	Fn15026(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn15027(m, 8988405, 171, 8655338)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 60, 786690, ah, ah)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	H = 0
	goto j
K:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8988405, 176, 8655338)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 60, 786689, ai, ai)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	H = 0
	goto j
L:
	Fn16323(m, 0)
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
	Fn16527(m, O, 9769)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn15908(m, bO, 8974262, 210)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn15908(m, bQ, 8974262, 211)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn15908(m, f, 8974262, 212)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn16323(m, k)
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
	aj = Fn15919(m, l6, 8974262, 473)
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
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 9764
	goto P
Q:
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8974262, 479, 8405935)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 60, 524303, I, I)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	k = I
	l = 1
	goto b
R:
	bw = Fn16321(m, l5, l6, 1)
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
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 9764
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
	b0 = Fn16528(m, aq)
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
	Fn15026(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15027(m, 8983969, 644, 8531117)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ao = 0
	Fn15028(m, 60, 786690, ao, ao)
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
	Fn15000(m, h)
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
	Fn15026(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15027(m, 8974262, aB, 8405873)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 60, 524303, T, T)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	x = T
f:
	Fn15000(m, h)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aC = x
	goto ab
ap:
	aw = Fn15919(m, l1, 8974262, 924)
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
	ax = Fn15919(m, l2, 8974262, 929)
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
	ay = Fn15919(m, l3, 8974262, 934)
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
	az = Fn15919(m, l6, 8974262, 939)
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
	aA = Fn15805(m, cf, b+8)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aA != 0 {
		goto ao
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = Fn15803(m, ch, h)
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
	Fn15026(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn15027(m, 8974262, 596, 8625305)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 60, 524348, U, U)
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
	aH = Fn16509(m, aG, 9770, 9747)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	if aH != 0 {
		goto p
	}
	Fn15026(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn15027(m, 8974262, 613, 8625305)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aI = 0
	Fn15028(m, 60, 524348, aI, aI)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
F:
	cy = Fn14966(m, d, l2)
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
	cJ = Fn14974(m, d, aJ)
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
	e = Fn15906(m, 28, 8974262, 626)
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
	aN = Fn15919(m, aM, 8974262, 632)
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
	Fn15026(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn15027(m, 8974262, V, 8625305)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aS = 0
	Fn15028(m, 60, W, aS, aS)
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
	Fn16527(m, X, 9769)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15908(m, da, 8974262, 210)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn15908(m, dc, 8974262, 211)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn15908(m, e, 8974262, 212)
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
	Fn15026(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15027(m, 8974262, 620, 8625305)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 60, 524348, aK, aK)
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
	c0 = Fn14976(m, d, aQ)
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
	Fn15026(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn15027(m, 8974262, 628, 8625305)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 60, 524303, aL, aL)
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
	aP = Fn16509(m, aO, 9771, 9769)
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
	cX = Fn14975(m, d, e)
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
	Fn15026(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn15027(m, 8974262, 663, 8625305)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aR = 0
	Fn15028(m, 60, 524348, aR, aR)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto d
aG:
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 9764
	goto aH
}
func Fn15428(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn15409(m, h, l1, j)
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
	Fn15409(m, f, l1-i, j)
	a = m.M
	n = l0 + l
	Fn15409(m, l0, l1+g, n)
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
	Fn15409(m, l0+g, h, f)
	a = m.M
	Fn15409(m, l0, f, j)
	a = m.M
	Fn15409(m, f, h, b)
	a = m.M
	if l2 == 0 {
		Fn15409(m, n, b - -64, b)
		a = m.M
	} else {
	}
	m.G0 = b + 192
	return
}
func Fn15433(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn15409(m, h, l1-i, j)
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
	Fn15409(m, f, l1, j)
	a = m.M
	n = l0 + l
	Fn15409(m, l0, l1+g, n)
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
	Fn15409(m, l0+g, h, f)
	a = m.M
	Fn15409(m, l0, f, j)
	a = m.M
	Fn15409(m, f, h, b)
	a = m.M
	if l2 == 0 {
		Fn15409(m, n, b - -64, b)
		a = m.M
	} else {
	}
	m.G0 = b + 192
	return
}
func Fn16602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn14690(m, l0, l2)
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
	cj = Fn28015(m, a2, 8606098)
	a = m.M
	if cj == 0 {
		goto C
	}
	ck = Fn28015(m, a2, 8606150)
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
	Fn16515(m, eH)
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
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25510864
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
	a8 = 9227357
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
	bj = 9159513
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
	aB = Fn16138(m, D, ac)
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
	Fn15026(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15027(m, 8985342, 270, 8671930)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	Fn15028(m, 34, 116, 8560453, e+16)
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
	Fn14113(m, aB)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn14151(m, aE)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn15908(m, aF, 8985342, 289)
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
	b0 = Fn16528(m, f)
	a = m.M
	if b0 <= 0 {
		L = aU
		goto j
	}
	ah = bZ
am:
	er = Fn16529(m, f, ah)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = Fn16152(m, es, aT)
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
	Fn17047(m, ak)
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
	b7 = Fn16528(m, f)
	a = m.M
	if b7 <= 0 {
		N = aW
		goto l
	}
	al = b6
ar:
	ey = Fn16529(m, f, al)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn16152(m, ez, aT)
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
	eB = Fn16951(m, l3, l, -1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB != 0 {
		goto u
	}
	Fn17047(m, l)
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
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[157]))))
	bi = base.B2i32(8&cv != 0)
	goto av
aw:
	w = Fn16139(m, D)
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
	bF = Fn16146(m, ad+-60, 23560048, 73, 4, 10611)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if bF != 0 {
		goto ay
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[158]))
	if bH == bG {
		d = bG
		goto m
	}
	Fn16531(m, bH)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[158]))
	aI = Fn16522(m, c6, ad+-56)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[158]))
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
	Fn15026(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn15027(m, 8985342, 137, 8769866)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = Fn16136(m, w)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	Fn15028(m, 34, 103, 8560547, p)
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
	Fn15026(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if a7 != 0 {
		goto aD
	}
	Fn15027(m, 8985342, 52, 8459232)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	Fn15028(m, 34, 128, 8560408, j)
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
	bq = 9159692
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
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[157]))))
	bB = base.B2i32(8&cy != 0)
	goto ae
af:
	Fn15026(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15027(m, 8985342, 259, 8671930)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	Fn15028(m, 34, 115, 8560547, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bC = ac
	goto aj
aI:
	J = Fn14153(m, 4)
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
	cT = Fn16952(m, aB, au, J)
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
	aC = Fn14699(m, H, k)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if aC == 0 {
		I = ac
		goto p
	}
	cH = Fn14222(m, aC, e+28)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cH
	Fn14223(m, aC)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	I = cK
	goto p
ag:
	cE = Fn15928(m, H, e+24)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	I = cE
	goto p
aJ:
	Fn15026(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn15027(m, 8985342, 276, 8671930)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aD = 0
	Fn15028(m, 34, 524301, aD, aD)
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
	Fn15026(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn15027(m, 8985342, 101, 8769866)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 34, 130, aH, aH)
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
	Fn15026(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn15027(m, 8985342, 105, 8769866)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 34, 129, aK, aK)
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
	aO = Fn15905(m, aN, 8985342, 174)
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
	x = Fn14153(m, 4)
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
	aQ = Fn16134(m, w)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if aQ == 0 {
		goto aP
	}
	bU = Fn16952(m, aQ, au, x)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if bU != 0 {
		goto aQ
	}
	Fn14113(m, aQ)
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
	Fn15026(m)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn15027(m, 8985342, 189, 8950657)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bW = 0
	Fn15028(m, 34, 524322, bW, bW)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	K = x
d:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn15908(m, ec, 8985342, 197)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bX = K
	aS = 0
aT:
	Fn14151(m, bX)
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
	di = Fn16863(m, c)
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
	Fn15026(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn15027(m, 8985342, 115, 8769866)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = Fn16136(m, w)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c
	Fn15028(m, 34, 105, 8560280, p+16)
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
	Fn16527(m, q, 9610)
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
	dg = Fn14690(m, l0, c+1)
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
	Fn16527(m, q, 9610)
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
	Fn15026(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn15027(m, 8985342, 131, 8769866)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 34, 136, aL, aL)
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
	bQ = Fn14188(m, r, h+12, dJ)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if 0 <= bQ {
		bS = bQ
		goto aN
	}
	Fn15026(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn15027(m, 8985342, 163, 8950657)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aM = 0
	Fn15028(m, 34, 524301, aM, aM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	K = aM
	goto d
aL:
	Fn15026(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn15027(m, 8985342, 171, 8950657)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bR = 0
	Fn15028(m, 34, 524301, bR, bR)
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
	Fn15026(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn15027(m, 8985342, 180, 8950657)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aP = 0
	Fn15028(m, 34, 524301, aP, aP)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	K = aP
	goto d
aP:
	Fn15026(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn15027(m, 8989867, 201, 9122174)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bT = 0
	Fn15028(m, 11, 109, bT, bT)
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
	Fn14193(m, r, ef)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	g = aS
	goto b
aD:
	Fn15027(m, 8985342, 48, 8459232)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a7
	Fn15028(m, 34, 128, 8560396, j+16)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aE
u:
	Fn17047(m, l)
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
func Fn17751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	Fn15026(m)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn15027(m, 8981121, 349, 8717144)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bM = 0
	Fn15028(m, 57, 142, bM, bM)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	R = c
	S = T
d:
	Fn15083(m, S)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	Fn15911(m, b, 64)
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
	p = Fn17748(m, el, l0+48, l6, 0, l4, l5)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if p == 0 {
		al = c
		goto e
	}
	en = Fn15090(m, p, l2, l3)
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
	ep = Fn15095(m, p, b, bJ)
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
	r = Fn15905(m, (q+d<<1+bN+bO)<<10+U+1024, 8981121, 356)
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
	h = Fn15082(m)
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
	eK = Fn17730(m, h, eJ, l0+16, b+228)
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
	eO = Fn17734(m, V, b - -64, C, h, eM, eN)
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
	Fn17738(m, b+228, b+196, b+220)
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
	Fn17727(m, b+220, B, r, U)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	o = 0
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ff = Fn15085(m, h, fe, o)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		f = o
		goto b
	}
	fh = Fn15090(m, h, bK, 64)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		f = o
		goto b
	}
	fj = Fn15090(m, h, r, U)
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
	fl = Fn15090(m, h, d8, d8)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl == 0 {
		f = o
		goto b
	}
	fn = Fn15095(m, h, b+128, C)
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
	Fn15908(m, r, 8981121, 410)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn15083(m, h)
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
	bU = 11397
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
	bU = 11396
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
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(F<<(uint(b8)%32)+23643344+aD<<2))))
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
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(I<<(uint(cv)%32)+23643344+aS<<2))))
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
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(N<<(uint(c5)%32)+23643344+bc<<2))))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(bq&510<<(uint(dy)%32)+23643344+(bs^-1)<<2)))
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
func Fn19899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn20231(m *base.Module, l0 int32) int32 {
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
	t = Fn20238(m, aV, b+44, 0, b+16)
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
	Fn20185(m, do, 0)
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
	Fn20239(m, l0)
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
	ct = Fn20237(m, l0, base.B2i32(cs == 0))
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
	Fn20185(m, cF, 0)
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
	ag = *(*int32)(unsafe.Add(a, _consts[159]))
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
	Fn20236(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
s:
	ak = *(*int32)(unsafe.Add(a, _consts[160]))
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
	Fn20236(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 65019
	*(*int32)(unsafe.Add(a, uint32(b))) = 8832742
	F = 14
	Fn19918(m, F, 9006668, b)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 14060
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
	aP = Fn20241(m, l0)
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
func Fn20238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = Fn20258(m, l0, l1)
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
	ce = Fn19928(m)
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
	c = Fn19930(m, ac)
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
	Fn20261(m, base.B2i32(aG == 0), c+24, aD, aE, aE)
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
	ct = *(*int32)(unsafe.Add(a, _consts[161]))
	if ct != 0 {
		goto al
	}
am:
	cB = *(*int32)(unsafe.Add(a, _consts[162]))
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
	cu = *(*int32)(unsafe.Add(a, _consts[163]))
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = 25704416
	cy = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = cy - cv
	cz = 25704452
	cA = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = cA - 1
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
	dA = *(*int32)(unsafe.Add(a, _consts[161]))
	if dA != 0 {
		goto aJ
	}
aK:
	dI = *(*int32)(unsafe.Add(a, _consts[162]))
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
	dB = *(*int32)(unsafe.Add(a, _consts[163]))
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = 25704416
	dF = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = dF - dC
	dG = 25704452
	dH = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = dH - 1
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
func Fn20766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, K, b, r, L, N, O, s, n, o, P, Q, R, h, t, u int32
	var S, T, U, V, i, p, W, e, j, k, v, w, x, X, Y, Z int32
	var aa, c, f, y, ab, ac, ad, z, ae, g, A, af, ag, ah, ai, B int32
	var aj, C, ak, al, am, D, an, E, ao, ap, aq, ar, as, F, at, G int32
	var au, av, aw, ax, ay, az, aA, l, H, I, q, aB, aC, aD, aE, J int32
	var aF, aG int32
	_ = aD
	d = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	L = *(*int32)(unsafe.Add(a, uint32(r)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if N == d {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	Fn19939(m, b+8, 9266911, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D+an))) = uint8(E)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == E {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if ap&4 != 0 {
		goto d
	}
	aq = Fn19946(m, b+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = aq
i:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+55)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		goto j
	}
	l = G
k:
	if at&3 == 2 {
		goto l
	}
	H = 2067
m:
	if l1 == 2 {
		goto n
	}
o:
	aD = Fn20544(m, l, 72, H, l1, 0, F, -7)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if 0 < J {
		goto p
	}
q:
	m.G0 = b + 32
	return
h:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	if O == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = d
	o = d
r:
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = int32(*(*int16)(unsafe.Add(a, uint32(Q+n))))
	h = *(*int32)(unsafe.Add(a, uint32(P+R*12)))
	if o == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = t + 2
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(S) <= uint32(u) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = 8236
	*(*uint16)(unsafe.Add(a, uint32(U+t))) = uint16(V)
f:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i != 0 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(v) < uint32(w) {
		c = v
		f = w
		goto b
	}
	x = 0
u:
	Fn19934(m, b+8, i, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Z
	f = Y
b:
	y = c + 1
	if uint32(f) <= uint32(y) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = 46
	*(*uint8)(unsafe.Add(a, uint32(ac+c))) = uint8(ad)
w:
	if h != 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(ah) < uint32(ai) {
		goto c
	}
	B = 0
y:
	Fn19934(m, b+8, h, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	C = o + 1
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	if uint32(C) < uint32(ak) {
		n = n + 2
		o = C
		goto r
	}
	goto e
s:
	Fn19934(m, b+8, 9299655, 2)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto f
	}
a:
	return
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == 0 {
		c = j
		f = k
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, aa+p, i, e)
	c = j
	f = k
	goto b
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = Fn28022(m, i)
	a = m.M
	e = W & 1073741823
	j = p + e
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(k) <= uint32(j) {
		x = e
		goto u
	}
	if e != 0 {
		goto z
	}
	c = p
	f = k
	goto b
v:
	Fn19934(m, b+8, 9226930, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto w
x:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = Fn28022(m, h)
	a = m.M
	g = ae & 1073741823
	A = z + g
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(af) <= uint32(A) {
		B = g
		goto y
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if g == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, ag+z, h, g)
	goto c
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = as
	goto i
j:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if au != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+80)))
	if aw&8 != 0 {
		goto g
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ay = ax | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ay)
g:
	az = Fn20115(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = az
	goto k
l:
	H = 1555
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if I != 0 {
		goto A
	}
	q = l0
B:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q)+27)))
	aC = aB | 2
	*(*uint16)(unsafe.Add(a, uint32(q)+27)) = uint16(aC)
	goto o
A:
	q = I
	goto B
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+104))
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(aF+J*20-18))) = uint16(aG)
	goto q
}
func Fn21304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, t, d, a6, U, a7, v, as, at, w, a8, F, G, V, H, W int32
	var a9, I, X, ba, au, av, bb, bc, J, K, Y, h, Z, bd, be, aw int32
	var x, bf, bg, bh, bi, ax, i, aa, bj, bk, ay, y, bl, bm, bn, bo int32
	var az, aA, aB, bp, bq, j, L, br, bs, aC, z, bt, bu, bv, bw, k int32
	var N, bx, by, aD, A, bz, bA, bB, bC, aE, bD, bE, O, bF, bG, bH int32
	var bI, bJ, bK, e, ab, bL, aF, bM, ac, bN, bO, bP, bQ, bR, ad, aG int32
	var bS, bT, bU, bV, bW, B, C, l, P, bX, bY, aH, D, bZ, b0, b1 int32
	var b2, b3, b4, Q, b5, b6, b7, b8, b9, ca, cb, cc, cd, f, ae, ce int32
	var aI, cf, aJ, cg, ch, ci, cj, ck, cl, aK, cm, cn, aL, co, aM, aN int32
	var cp, cq, cr, af, cs, b, ct, cu, R, cv, cw, cx, cy, ag, ah, aO int32
	var cz, cA, cB, cC, aP, cD, cE, cF, ai, cG, aQ, cH, aj, cI, cJ, cK int32
	var cL, cM, g, cN, aR int32
	var ak, u, cO, cP, cQ, aS, cR, n, cS, aT, cT, o, S, cU, cV, c int64
	var cW, cX, p, cY, aU, E, cZ, aV, c0, q, c1, aW, aX, aY, aZ, a0 int64
	var c2, a1 int64
	var c3, c4, r, a2, c5, c6, s, a3, al, am, an, ao, ap float64
	var a4, aq, a5, ar float32
	_, _, _, _, _, _, _, _, _, _ = bi, bo, bw, bC, b2, b6, b9, cc, cB, cE
	T = 0
	ak = 0
	t = m.G0
	d = t + -64
	m.G0 = d
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a6 == T {
		goto s
	}
	aR = 518
t:
	m.G0 = d - -64
	return aR
s:
	U = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a7 + U
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = u
	v = 0
	if l1 < 2 {
		goto u
	}
	as = l1 - 4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if as < at {
		goto v
	}
	w = at
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if a8 != 0 {
		goto x
	}
	if w <= 0 {
		goto i
	}
	F = l2 + 16
	G = t + -40
	V = T
y:
	H = *(*int32)(unsafe.Add(a, uint32(F-4)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	if W&8 != 0 {
		goto z
	}
	if W&36 != 0 {
		goto A
	}
	if W&18 == 0 {
		r = float64(0)
		goto j
	}
	c4 = Fn19936(m, H)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	r = c4
j:
	if base.F64_lt(r, float64(0)) != 0 {
		goto B
	}
	a2 = float64(0.9999998807907104)
C:
	a4 = base.F32_demote_f64(r)
	if base.F64_lt(r, base.F64_promote_f32(a4)) != 0 {
		goto D
	}
	aq = a4
E:
	*(*float32)(unsafe.Add(a, uint32(G))) = aq
	I = *(*int32)(unsafe.Add(a, uint32(F)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(I)+16)))
	if X&8 != 0 {
		goto F
	}
	if X&36 != 0 {
		goto G
	}
	if X&18 == 0 {
		s = float64(0)
		goto k
	}
	c6 = Fn19936(m, I)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	s = c6
k:
	if base.F64_lt(s, float64(0)) != 0 {
		goto H
	}
	a3 = float64(1.0000001192092896)
I:
	a5 = base.F32_demote_f64(s)
	if base.F64_gt(s, base.F64_promote_f32(a5)) != 0 {
		goto J
	}
	ar = a5
K:
	*(*float32)(unsafe.Add(a, uint32(G+4))) = ar
	if base.F32_gt(aq, ar) == 0 {
		goto L
	}
	bb = Fn21305(m, l0, V+1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = bb
b:
	Fn21288(m, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aR = g
	goto t
l:
	aL = Fn21307(m, l0, t+-48, 0, t+-52)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aL != 0 {
		g = aL
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = Fn21308(m, l0, aM, t+-48, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn21298(m, l0, aM)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aN != 0 {
		goto M
	}
	af = cq
N:
	if af != 0 {
		g = af
		goto b
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if cs == 0 {
		goto O
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ct = Fn20092(m, b, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if cv&144 != 0 {
		goto P
	}
	cx = 4
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(cx)
	*(*int64)(unsafe.Add(a, uint32(R))) = a0
m:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if cy != 0 {
		goto Q
	}
R:
	cE = Fn19972(m, b)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if b == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < c2 {
		goto T
	}
U:
	aQ = Fn19982(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(cI)
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	cJ = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(cJ)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	if aQ == aj {
		goto V
	}
n:
	cL = Fn19983(m, ai, aQ)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	g = cL
	goto b
o:
	aK = Fn19983(m, ae, aI)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int64)(unsafe.Add(a, uint32(cn)+40))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ
	if aK != 0 {
		g = aK
		goto b
	}
	goto l
W:
	ck = Fn21305(m, l0, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	g = ck
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(P))%64)&-6148914691236517206 == 0 {
		goto X
	}
	Q = B
Y:
	if l1 < 2 {
		g = Q
		goto b
	}
	if Q != 0 {
		g = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if C != 0 {
		goto Z
	}
	aY = E
aa:
	*(*int64)(unsafe.Add(a, uint32(l3))) = aY
	goto l
u:
	E = ak
	B = v
	C = U
	goto h
v:
	w = as
	goto w
i:
	S = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(L))%64)&-6148914691236517206 != S {
		E = S
		B = v
		C = U
		goto h
	}
	if L&36 != 0 {
		goto ab
	}
	if L&8 != 0 {
		goto ac
	}
	if L&18 == 0 {
		c = S
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if br == 0 {
		c = S
		goto c
	}
	bs = m.G0
	aC = 16
	z = bs - aC
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	bw = Fn20109(m, bt, z+8, bu, bv)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + aC
	c = cV
c:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(N))%64)&-6148914691236517206 != 0 {
		goto p
	}
	if N&36 != 0 {
		goto ad
	}
	if N&8 != 0 {
		goto ae
	}
	if N&18 == 0 {
		p = ak
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bx == 0 {
		p = ak
		goto d
	}
	by = m.G0
	aD = 16
	A = by - aD
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	bC = Fn20109(m, bz, A+8, bA, bB)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(A)+8))
	m.G0 = A + aD
	p = cX
d:
	if c != p {
		goto p
	}
	E = c
	B = v
	C = 0
	goto h
af:
	J = l2 + 16
	K = t + -40
	Y = T
ag:
	h = *(*int32)(unsafe.Add(a, uint32(J-4)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if Z&36 != 0 {
		goto ah
	}
	if Z&8 != 0 {
		goto ai
	}
	aS = 0
	if Z&18 == 0 {
		n = aS
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bd == 0 {
		n = aS
		goto e
	}
	be = m.G0
	aw = 16
	x = be - aw
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	bi = Fn20109(m, bf, x+8, bg, bh)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(x)+8))
	m.G0 = x + aw
	n = cR
e:
	ax = base.I32_wrap_i64(n)
	*(*int32)(unsafe.Add(a, uint32(K))) = ax
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if aa&36 != 0 {
		goto aj
	}
	if aa&8 != 0 {
		goto ak
	}
	aT = 0
	if aa&18 == 0 {
		o = aT
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bj == 0 {
		o = aT
		goto f
	}
	bk = m.G0
	ay = 16
	y = bk - ay
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	bo = Fn20109(m, bl, y+8, bm, bn)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(y)+8))
	m.G0 = y + ay
	o = cT
f:
	az = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(K+4))) = az
	if ax <= az {
		goto al
	}
	bp = Fn21305(m, l0, Y+1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = bp
	goto b
x:
	if w <= 0 {
		goto i
	}
	goto af
z:
	c3 = *(*float64)(unsafe.Add(a, uint32(H)))
	r = c3
	goto j
A:
	cO = *(*int64)(unsafe.Add(a, uint32(H)))
	r = base.F64_convert_i64_s(cO)
	goto j
a:
	return 0
B:
	a2 = float64(1.0000001192092896)
	goto C
D:
	aq = base.F32_demote_f64(base.F64_mul(r, a2))
	goto E
F:
	c5 = *(*float64)(unsafe.Add(a, uint32(I)))
	s = c5
	goto k
G:
	cP = *(*int64)(unsafe.Add(a, uint32(I)))
	s = base.F64_convert_i64_s(cP)
	goto k
H:
	a3 = float64(0.9999998807907104)
	goto I
J:
	ar = base.F32_demote_f64(base.F64_mul(s, a3))
	goto K
L:
	au = 8
	av = V + 2
	if w <= av {
		goto i
	}
	F = F + au
	G = G + au
	V = av
	goto y
ah:
	cQ = *(*int64)(unsafe.Add(a, uint32(h)))
	n = cQ
	goto e
ai:
	al = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(al, float64(-9.223372036854775e+18)) != 0 {
		goto am
	}
	if base.F64_gt(al, float64(9.223372036854775e+18)) != 0 {
		goto an
	}
	n = base.I64_trunc_sat_f64_s(al)
	goto e
am:
	n = int64(-9223372036854775807 - 1)
	goto e
an:
	n = 9223372036854775807
	goto e
aj:
	cS = *(*int64)(unsafe.Add(a, uint32(i)))
	o = cS
	goto f
ak:
	am = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(am, float64(-9.223372036854775e+18)) != 0 {
		goto ao
	}
	if base.F64_gt(am, float64(9.223372036854775e+18)) != 0 {
		goto ap
	}
	o = base.I64_trunc_sat_f64_s(am)
	goto f
ao:
	o = int64(-9223372036854775807 - 1)
	goto f
ap:
	o = 9223372036854775807
	goto f
al:
	aA = 8
	aB = Y + 2
	if w <= aB {
		goto i
	}
	J = J + aA
	K = K + aA
	Y = aB
	goto ag
ab:
	cU = *(*int64)(unsafe.Add(a, uint32(j)))
	c = cU
	goto c
ac:
	an = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(an, float64(-9.223372036854775e+18)) != 0 {
		goto aq
	}
	if base.F64_gt(an, float64(9.223372036854775e+18)) != 0 {
		goto ar
	}
	c = base.I64_trunc_sat_f64_s(an)
	goto c
aq:
	c = int64(-9223372036854775807 - 1)
	goto c
ar:
	c = 9223372036854775807
	goto c
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bD = Fn20092(m, aE, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(aE)+100))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if bF&144 != 0 {
		goto as
	}
	bH = 4
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(O))) = c
q:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bJ = Fn19972(m, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e == 0 {
		ad = v
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	cY = *(*int64)(unsafe.Add(a, uint32(e)+136))
	if 0 < cY {
		goto at
	}
au:
	aF = Fn19982(m, e)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ac
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+151)) = uint8(bN)
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aU
	bO = 65282
	*(*uint16)(unsafe.Add(a, uint32(e)+148)) = uint16(bO)
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ac
	if aF == ac {
		goto av
	}
aw:
	bQ = Fn19983(m, ab, aF)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ad = bQ
r:
	aG = 0
	if bJ != 100 {
		E = c
		B = ad
		C = aG
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+92)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[166]))))
	if bU != 5 {
		goto W
	}
	bV = Fn21306(m, l0, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = c
	B = bV
	C = aG
	goto h
ad:
	cW = *(*int64)(unsafe.Add(a, uint32(k)))
	p = cW
	goto d
ae:
	ao = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(ao, float64(-9.223372036854775e+18)) != 0 {
		goto ax
	}
	if base.F64_gt(ao, float64(9.223372036854775e+18)) != 0 {
		goto ay
	}
	p = base.I64_trunc_sat_f64_s(ao)
	goto d
ax:
	p = int64(-9223372036854775807 - 1)
	goto d
ay:
	p = 9223372036854775807
	goto d
as:
	Fn19987(m, O, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto q
at:
	Fn19981(m, ab, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto au
av:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if bP == 0 {
		ad = v
		goto r
	}
	goto aw
X:
	if P&36 != 0 {
		goto az
	}
	if P&8 != 0 {
		goto aA
	}
	aV = 0
	if P&18 == 0 {
		q = aV
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bX == 0 {
		q = aV
		goto g
	}
	bY = m.G0
	aH = 16
	D = bY - aH
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	b2 = Fn20109(m, bZ, D+8, b0, b1)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	m.G0 = D + aH
	q = c0
g:
	b3 = Fn21306(m, l0, q)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Q = b3
	goto Y
az:
	cZ = *(*int64)(unsafe.Add(a, uint32(l)))
	q = cZ
	goto g
aA:
	ap = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(ap, float64(-9.223372036854775e+18)) != 0 {
		goto aB
	}
	if base.F64_gt(ap, float64(9.223372036854775e+18)) != 0 {
		goto aC
	}
	q = base.I64_trunc_sat_f64_s(ap)
	goto g
aB:
	q = int64(-9223372036854775807 - 1)
	goto g
aC:
	q = 9223372036854775807
	goto g
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b6 = Fn20092(m, b5, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b9 = Fn20092(m, b8, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = Fn19972(m, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f != 0 {
		goto aD
	}
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int64)(unsafe.Add(a, uint32(cj)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	aY = aX
	goto aa
aD:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+136))
	if 0 < c1 {
		goto aF
	}
aG:
	aI = Fn19982(m, f)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aJ
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+151)) = uint8(cg)
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aW
	ch = 65282
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	if aI != 0 {
		goto o
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if ci != 0 {
		goto o
	}
	goto aE
aF:
	Fn19981(m, ae, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto aG
M:
	af = aN
	goto N
O:
	g = 0
	goto b
P:
	Fn19987(m, R, a0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto m
Q:
	ag = l2 + 12
	ah = 0
aH:
	aO = 2
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	cA = *(*int32)(unsafe.Add(a, uint32(ag+cz<<(uint(aO)%32))))
	cB = Fn20098(m, b, ah+aO, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aP = ah + 1
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(aP) < uint32(cD) {
		ag = ag + 4
		ah = aP
		goto aH
	}
	goto R
S:
	g = 0
	goto b
T:
	Fn19981(m, ai, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto U
V:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if cK == 0 {
		g = 0
		goto b
	}
	goto n
	goto n
}
func Fn22017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn28022(m, f)
	a = m.M
	n = Fn22180(m, f, k)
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
	bD = Fn28022(m, aa)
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
	cX = *(*int32)(unsafe.Add(a, _consts[167]))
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
	F = 9274034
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
	au = 9357320
V:
	if int32(uint32(l3&16384)>>14) != 0 {
		goto W
	}
	av = 9357320
X:
	G = av
Y:
	b1 = 8834400
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto Z
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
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
		K = 8522850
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
		f = 9357320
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
	am = 9216739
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
	ak = Fn21833(m, aj)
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
	bT = Fn21683(m, b+192, 7, 8433263, b)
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
	ai = Fn21833(m, ah)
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
	bP = Fn21683(m, b+192, 7, 8433263, b+16)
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
	ar = 9357320
al:
	if int32(uint32(l3&16384)>>14) != 0 {
		goto am
	}
	as = 9357320
an:
	F = as
	goto R
ak:
	ar = 9274034
	goto al
am:
	as = ar
	goto an
S:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bZ != 0 {
		G = 9139771
		goto Y
	}
	goto T
U:
	au = 9139771
	goto V
W:
	av = au
	goto X
Z:
	J = base.B2i32(b1|t == 0)
	goto o
aa:
	H = 8834401
	I = t
	ax = aw
ao:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[169]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[169]))))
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
	aE = 9357320
ar:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	if aC != 0 {
		goto as
	}
	aF = 9357320
at:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = Fn21687(m, 8558662, b+160)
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
	u = Fn21833(m, K)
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
	aO = Fn28022(m, e)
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
	cs = Fn21683(m, b+208, 45, 9215581, b+96)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
aG:
	if p != 0 {
		goto aH
	}
	aZ = 9357320
aI:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto aJ
	}
	a0 = 9357320
aK:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T|y|p != 0 {
		goto aL
	}
	a1 = 9357320
aM:
	if T != 0 {
		goto aN
	}
	a2 = 9357320
aO:
	if j == 0 {
		goto aP
	}
	a3 = j
aQ:
	if p != 0 {
		goto aR
	}
	a4 = 9357320
aS:
	if y != 0 {
		goto aT
	}
	a5 = 9357320
aU:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = F
	*(*int32)(unsafe.Add(a, uint32(b+76))) = G
	if v != 0 {
		goto aV
	}
	a9 = 9357320
aW:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = a9
	if v != 0 {
		goto aX
	}
	ba = 9357320
aY:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = ba
	*(*int32)(unsafe.Add(a, uint32(b+60))) = a3
	*(*int32)(unsafe.Add(a, uint32(b+56))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	if a8 != 0 {
		goto aZ
	}
	bb = 9357320
a0:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = bb
	if a7 != 0 {
		goto a1
	}
	bc = 9357320
a2:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bc
	if a6 != 0 {
		goto a3
	}
	bd = 9216739
a4:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 208
	be = Fn21687(m, 8558553, b+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[167]))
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
	cb = Fn21683(m, b+264, 7, 8433263, b+144)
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
	cf = Fn21683(m, b+264, 7, 8433263, b+128)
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
	aU = Fn28022(m, e)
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
	cm = Fn28022(m, e)
	a = m.M
	N = b + 192
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm - 1
	cn = Fn22171(m, b+192, 9007039, b+112)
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
	aM = Fn21542(m, e, 0)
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
	aZ = 9158226
	goto aI
aJ:
	a0 = 9159778
	goto aK
aL:
	a1 = 9137954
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
	ba = 9159778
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
	cL = Fn21543(m, n, k, b+208, b+264, 3)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, _consts[167]))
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
	bu = Fn22018(m, b+208, h, bs, 1, bt)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, _consts[167]))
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
	bx = Fn28022(m, X)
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
	cV = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[cV].(func(*base.Module, int32))(m, h)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn24105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, bB, b, bC, ak, bD, bE, bF, bG, J, bH, bI, bJ, bK, q, al int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, am, bY, bZ int32
	var b0, b1, an, j, k, l, K, d, e, ao, v, b2, T, ap, aq, U int32
	var b3, V, ar, b4, as, at, L, au, b5, b6, av, b7, w, N, W, X int32
	var x, aw, ax, ay, b8, az, aA, Y, aB, aC, aD, b9, ca, aE, cb, y int32
	var O, Z, aF, aG, aH, aa, cc, aI, cd, P, aJ, ce, cf, aK, aL, aM int32
	var cg, ch, ci, aN, cj, ck, cl, cm, ab, aO, cn, co, cp, cq, ac, Q int32
	var aP, cr, cs, ct, cu, cv, cw, aQ, cx, aR, cy, z, ad, cz, ae, aS int32
	var cA, cB, cC, A, cD, cE, cF, aT, cG, aU, B, af, cH, ag, aV, cI int32
	var cJ, cK, f, cL, R, cM, C, cN, cO, cP, aW, cQ, S, cR, r, aX int32
	var g, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aY, c1, aZ, a0, c2, D int32
	var a1, c3, c4, a2, c5, ah, a3, c6, c7, c8, c9, da, n, a4, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, a5, dr int32
	var ds, dt, du, a6, dv, a7, a8, dw, dx, dy, dz, dA, E, F, s, a9 int32
	var h, dB, dC, dD, dE, dF, dG, dH, dI, dJ, ba, dK, bb, bc, dL, G int32
	var bd, dM, dN, be, dO, ai, bf, dP, dQ, dR, dS, dT, o, bg, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, bh, ea int32
	var eb, ec, ed, bi, ee, bj, bk, ef, eg, eh, ei, ej, t, H, u, bl int32
	var i, ek, el, em, en, eo, ep, eq, er, es, bm, et, bn, bo, eu, I int32
	var bp, ev, ew, bq, ex, aj, br, ey, ez, eA, eB, eC, p, bs, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, bt, eT int32
	var eU, eV, eW, bu, bv, bw, eX, bx, eY, eZ, e0, e1, e2, by, bz, bA int32
	var e3, e4, e5, e6, e7 int32
	_, _, _, _ = b5, b9, ce, cO
	c = 0
	bB = m.G0
	b = bB - 160
	m.G0 = b
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < bC {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if 3 < uint32(ak) {
		j = c
		k = c
		l = c
		goto b
	}
	if ak == 1 {
		j = c
		k = c
		l = c
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	bF = Fn23777(m, bD, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		j = c
		k = c
		l = c
		goto b
	}
	J = 1
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	bJ = Fn23777(m, bH, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		j = c
		k = c
		l = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	switch al {
	case 0:
		goto p
	default:
		am = al
	case 2:
		goto q
	}
r:
	if am == 3 {
		goto s
	}
	an = c
t:
	j = an
	k = 1
	l = J
b:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	d = l1 + 4
	e = l0 + 948
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	v = base.I32_extend16_s(ao)
	if ao&17 != 0 {
		T = K
		goto f
	}
	if v&2 != 0 {
		T = l0 + 958
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = b2
f:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = v >> 5
	if v < 0 {
		goto u
	}
	U = aq
v:
	if U != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	aM = 0
y:
	cg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cg {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if j == 0 {
		goto z
	}
	ab = K
A:
	if k == 0 {
		goto B
	}
	ac = ab
C:
	Q = aM - (ci + ch)
	if l == 0 {
		goto D
	}
	if ac == 0 {
		f = Q
		goto c
	}
E:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = l1 + 8
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cx != 0 {
		goto F
	}
	aR = aQ
G:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1+aR+cy<<1))))
	ad = 0
	if z < ad {
		ae = ad
		goto g
	}
	if uint32(z) <= 255 {
		goto H
	}
	if 27 < uint32(z-8206) {
		ae = ad
		goto g
	}
	ae = base.B2i32(uint32(z-8232) < 4294967272)
g:
	aS = ae
I:
	if aS == 0 {
		goto J
	}
	A = Q
K:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cF != 0 {
		goto L
	}
	aT = aQ
M:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aU = 1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1+aT+cG<<(uint(aU)%32)+A<<(uint(aU)%32)-2))))
	af = 0
	if B < af {
		ag = af
		goto h
	}
	if uint32(B) <= 255 {
		goto N
	}
	if 27 < uint32(B-8206) {
		ag = af
		goto h
	}
	ag = base.B2i32(uint32(B-8232) < 4294967272)
h:
	aV = ag
O:
	if aV != 0 {
		f = A
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cJ = Fn23279(m, d, cI+A, 32, 0, l4)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	f = cJ + A
c:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	R = Fn23698(m, l2+4, l1+288, d, cL, l4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	C = b + 8
	*(*int64)(unsafe.Add(a, uint32(C)+124)) = 20
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cN)
	cO = Fn23698(m, l3+4, l1+352, C, 0, l4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aW = f + R
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	S = Fn23284(m, d, aW+cQ, C, l4)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	if j != 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	dt = m.T0[ds].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, d, a5, a5+R, l4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a7 = dt + R
	a8 = dv + (a7 + f)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	dz = m.T0[dy].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a6, d, a8, a8+(dw+S), l4)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	E = a7
	F = dz + S
Q:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if k != 0 {
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, s, d, bh, bh+E, l4)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bj = ec + E
	bk = ee + (bj + f)
	ef = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eg = *(*int32)(unsafe.Add(a, uint32(bi)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	ei = m.T0[eh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bi, d, bk, bk+(ef+F), l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	t = bj
	H = ei + F
S:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if l != 0 {
		goto T
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, d, bt, bt+t, l4)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	bv = eV + t
	bw = bv + f
	eX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bx = bw + eX
	eY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bu, d, bx, bx+(eY+H), l4)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	by = bw
	bz = bv
	bA = e1 + H
U:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn23300(m, l1, 4098, 0, e3, bz, l4)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn23300(m, l1, 4098, 1, by+e5, bA, l4)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	Fn23273(m, C)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
e:
	m.G0 = b + 160
	return
a:
	return
d:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	am = bX
	goto r
p:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 2 <= bV {
		goto d
	}
	j = c
	k = c
	l = J
	goto b
q:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, q, 39)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+24))
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, 40)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto d
	}
	j = c
	k = c
	l = J
	goto b
s:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	b0 = Fn23777(m, bY, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	an = b0
	goto t
V:
	V = l0 + 952
	if U != 1 {
		goto W
	}
	L = 65535
X:
	au = 0
	b5 = Fn23282(m, d, au, V, 2, L-254, au, l4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	av = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = L - 253
	N = av
	W = b7
	X = av >> 5
	x = L - 256
Y:
	if N < 0 {
		goto Z
	}
	aw = X
aa:
	if uint32(aw) <= uint32(w) {
		goto ab
	}
	ax = 1
	ay = w + ax
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if N&2 != 0 {
		goto ac
	}
	az = b8
ad:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(ax)%32)+az))))
	if uint32(aA) < 256 {
		y = ay
		O = x
		Z = N
		aF = W
		aG = X
		goto ae
	}
	Y = ay
	aB = aA
af:
	aC = aB - 256
	aD = aC + Y
	b9 = Fn23282(m, d, x, V, Y, aD, 0, l4)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aE = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = aD + 1
	O = x + aC
	Z = aE
	aF = cb
	aG = aE >> 5
ae:
	aH = 0
	if Z < aH {
		goto ag
	}
	aa = aG
ah:
	if aa != y {
		goto ai
	}
	aK = O
	aL = aH
aj:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = x
	*(*int32)(unsafe.Add(a, uint32(b+140))) = aL
	aM = aK
	goto y
u:
	U = ap
	goto v
w:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if b3 == 2 {
		goto V
	}
	goto x
W:
	ar = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v&ar != 0 {
		goto ak
	}
	as = b4
al:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if uint32(at) < 256 {
		w = ar
		N = v
		W = ap
		X = aq
		x = 0
		goto Y
	}
	L = at
	goto X
ak:
	as = l0 + 958
	goto al
Z:
	aw = W
	goto aa
ab:
	Y = w + 1
	aB = 65535
	goto af
ac:
	az = l0 + 958
	goto ad
ag:
	aa = aF
	goto ah
ai:
	if uint32(y) < uint32(aa) {
		goto am
	}
	P = 65279
an:
	aJ = y + 1
	ce = Fn23282(m, d, O, V, aJ, aJ+P, 0, l4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aK = O + P
	aL = P
	goto aj
am:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Z&2 != 0 {
		goto ao
	}
	aI = cc
ap:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+aI))))
	P = cd - 256
	goto an
ao:
	aI = l0 + 958
	goto ap
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, aN)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ab = base.B2i32(0 < cl)
	goto A
B:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	cn = *(*int32)(unsafe.Add(a, uint32(aO)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ac = ab | base.B2i32(0 < cp)
	goto C
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	cr = *(*int32)(unsafe.Add(a, uint32(aP)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, aP)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ac|base.B2i32(0 < ct) != 0 {
		goto E
	}
	f = Q
	goto c
F:
	aR = cw
	goto G
H:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[170]))))
	aS = int32(uint32(cz)>>2) & 1
	goto I
J:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cB = Fn23279(m, d, cA, 32, 0, l4)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	A = cB + Q
	goto K
L:
	aT = cE
	goto M
N:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[170]))))
	aV = int32(uint32(cH)>>2) & 1
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	g = b + 148
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+28))
	m.T0[cT].(func(*base.Module, int32, int32))(m, r, g)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if cV == 0 {
		n = r
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aX)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+28))
	m.T0[cY].(func(*base.Module, int32, int32))(m, aX, g)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c0 == 0 {
		n = r
		goto i
	}
	aY = l0 + 1480
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = 5
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if a0 <= 0 {
		ah = aZ
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	D = c2
	a1 = a0
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if cW == c3 {
		goto ar
	}
as:
	a2 = a1 - 1
	if a2 != 0 {
		D = D + 12
		a1 = a2
		goto aq
	}
	ah = aZ
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, a3, c6, ah)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	n = c9
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	db = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	de = m.T0[dd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, d, a4, db+(a4+(S+aW)), l4)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = de + dg
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dj + dl
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq - do
	E = R
	F = S
	goto Q
at:
	c5 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ah = c5
	goto j
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if c4 == c1 {
		goto at
	}
	goto as
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	h = b + 148
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(s)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+28))
	m.T0[dC].(func(*base.Module, int32, int32))(m, s, h)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if dE == 0 {
		o = s
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(a9)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+28))
	m.T0[dH].(func(*base.Module, int32, int32))(m, a9, h)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if dJ == 0 {
		o = s
		goto k
	}
	ba = l0 + 1480
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = 5
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	if bc <= 0 {
		ai = bb
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ba)))
	G = dL
	bd = bc
au:
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	if dF == dM {
		goto av
	}
aw:
	be = bd - 1
	if be != 0 {
		G = G + 12
		bd = be
		goto au
	}
	ai = bb
l:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, bf, dP, ai)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	o = dS
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, d, bg, dU+(bg+(f+F+E)), l4)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX + dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2 + d4
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9 - d7
	t = E
	H = F
	goto S
ax:
	dO = *(*int32)(unsafe.Add(a, uint32(G+8)))
	ai = dO
	goto l
av:
	dN = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dN == dK {
		goto ax
	}
	goto aw
T:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	i = b + 148
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+28))
	m.T0[el].(func(*base.Module, int32, int32))(m, u, i)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if en == 0 {
		p = u
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+28))
	m.T0[eq].(func(*base.Module, int32, int32))(m, bl, i)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if es == 0 {
		p = u
		goto m
	}
	bm = l0 + 1480
	et = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = 5
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+48))
	if bo <= 0 {
		aj = bn
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bm)))
	I = eu
	bp = bo
ay:
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if eo == ev {
		goto az
	}
o:
	bq = bp - 1
	if bq != 0 {
		I = I + 12
		bp = bq
		goto ay
	}
	aj = bn
n:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, br, ey, aj)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	p = eB
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eE = *(*int32)(unsafe.Add(a, uint32(p)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, d, bs, eD+(bs+(f+H+t)), l4)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eG + eI
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eL + eN
	eO = *(*int32)(unsafe.Add(a, uint32(p)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	eQ = m.T0[eP].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS - eQ
	by = f + t
	bz = t
	bA = H
	goto U
aA:
	ex = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aj = ex
	goto n
az:
	ew = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ew == et {
		goto aA
	}
	goto o
	goto o
}
func Fn24765(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn24779(m, l0, f, l1)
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
	av = Fn25472(m, 160)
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
	Fn26834(m, F)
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
	Fn26834(m, f)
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
	c = Fn24121(m, av, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23921832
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
	b1 = Fn26859(m, f, 9193186, d, l1)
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
	b8 = Fn26859(m, f, 8527929, d, l1)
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
	ce = Fn26859(m, f, 9193046, d, l1)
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
	cl = Fn26859(m, f, 8508325, d, l1)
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
	cG = Fn26861(m, f, 8829920, e+252, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn26859(m, f, 8425784, d, l1)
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
	cL = Fn26859(m, f, 8622023, d, l1)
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
	dL = Fn25388(m, l0, l1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dL
	Fn26834(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 23921816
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
	G = 24327688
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
	K = 24327688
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
	P = 24327688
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
	T = 24327688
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
	cw = Fn26859(m, f, 8631812, d, l1)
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
	Y = 24327688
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309316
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
	cZ = Fn26974(m, n, v, y, w+12)
	a = m.M
a7:
	m.G0 = w + 16
	bp = Fn26859(m, F, 8547575, 0, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	z = Fn26859(m, bp, n, bp, l1)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 24309316
	bw = Fn25472(m, 136)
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
	b = Fn24121(m, bw, e+8)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23937328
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
	dW = int64(*(*int16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[171]))))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i64_s((dW + (base.I64_extend_i32_s(int32(1)) + bR - bS) - 2440586) * 86400000)
bt:
	dG = Fn26714(m, e+8)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
bu:
	Fn26834(m, z)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = Fn26714(m, g)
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
	cS = Fn26959(m, t)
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
	Fn26466(m, af<<1+bo, n, y)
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
	ag = 24327688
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
	dr = int32(*(*int8)(unsafe.Add(a, uint32(bA)+uint32(_consts[172]))))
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
	dz = int32(*(*int8)(unsafe.Add(a, uint32(bI)+uint32(_consts[172]))))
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
func Fn26193(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	I = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, _consts[176]))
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
	d = Fn26226(m, l0, c+32, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		goto i
	}
	b = Fn25472(m, 260)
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
	Fn26195(m, b)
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
	Fn26224(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	goto n
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn26224(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17890
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 17891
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
func Fn26226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn26228(m, l0, e, c, l3)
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
	bh = Fn26253(m, i)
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
	al = *(*int32)(unsafe.Add(a, _consts[177]))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if am != 0 {
		goto D
	}
	D = f
E:
	an = *(*int32)(unsafe.Add(a, _consts[178]))
	bn = *(*int32)(unsafe.Add(a, _consts[179]))
	bo = *(*int32)(unsafe.Add(a, _consts[180]))
	bp = *(*int32)(unsafe.Add(a, _consts[181]))
	p = int32(uint32(an) >> 1)
	ao = an
	ap = 0
F:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bo+p<<1))))
	if am == 0 {
		goto G
	}
	br = Fn28015(m, D, bp+aq<<1)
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
	bs = *(*int32)(unsafe.Add(a, _consts[182]))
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
	bw = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(bw) <= uint32(I) {
		goto N
	}
	aD = I
O:
	bP = *(*int32)(unsafe.Add(a, _consts[179]))
	bQ = *(*int32)(unsafe.Add(a, _consts[184]))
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
	Fn26228(m, S, e, c, l3)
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
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255)+uint32(_consts[185]))))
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
	bY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[186])))
	aZ = Fn28015(m, b+272, bY)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[187])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[188])))
	A = b0
k:
	if A != 0 {
		o = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	Fn26561(m, 25709448)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto e
	}
	b2 = Fn26220(m, c, l3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn27846(m, b4)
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
	B = Fn26227(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	if B == 0 {
		goto Z
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ai)
	a7 = *(*int32)(unsafe.Add(a, _consts[191]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9165880
	o = 24294188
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
	bl = Fn28022(m, f)
	a = m.M
	if !(60 <= uint32(bl)) {
		bm = Fn26251(m, C, f)
		a = m.M
		D = bm
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 15
	goto o
G:
	bq = Fn26252(m, D, bn+aq<<1)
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
	bz = Fn26253(m, i)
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
	au = *(*int32)(unsafe.Add(a, _consts[177]))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if av != 0 {
		goto aa
	}
	K = x
ab:
	aw = *(*int32)(unsafe.Add(a, _consts[178]))
	bF = *(*int32)(unsafe.Add(a, _consts[179]))
	bG = *(*int32)(unsafe.Add(a, _consts[180]))
	bH = *(*int32)(unsafe.Add(a, _consts[181]))
	q = int32(uint32(aw) >> 1)
	ax = aw
	ay = 0
ac:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(bG+q<<1))))
	if av == 0 {
		goto ad
	}
	bJ = Fn28015(m, K, bH+az<<1)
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
	bK = *(*int32)(unsafe.Add(a, _consts[182]))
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
	bO = *(*int32)(unsafe.Add(a, _consts[183]))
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
	bD = Fn28022(m, x)
	a = m.M
	if !(60 <= uint32(bD)) {
		bE = Fn26251(m, J, x)
		a = m.M
		K = bE
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 15
	goto q
ad:
	bI = Fn26252(m, K, bF+az<<1)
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
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y&255)+uint32(_consts[185]))))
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
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[185]))))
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
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[185]))))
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
func Fn26227(m *base.Module) int32 {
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
	Fn26561(m, 25709448)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[192]))
	cd = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn27846(m, cd)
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
	A = 9090209
	Fn26561(m, aS)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, _consts[193]))
	if cf == 0 {
		goto B
	}
C:
	ct = *(*int32)(unsafe.Add(a, _consts[194]))
	Fn27846(m, ct)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[193]))
	if V == 0 {
		c = A
		y = aQ
		goto e
	}
	l = Fn26193(m, V, e+12)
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
	bO = Fn26201(m, l, e+12)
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
	cz = Fn28022(m, F)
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
	cB = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	cT = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	aC = Fn28022(m, c)
	a = m.M
	bR = 44
	bS = Fn28014(m, c, bR)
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
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u&255)+uint32(_consts[185]))))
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
	cK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[186])))
	b6 = Fn28015(m, b+256, cK)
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
	cL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[187])))
	cM = *(*int32)(unsafe.Add(a, uint32(cL<<2)+uint32(_consts[188])))
	b8 = cM
M:
	Fn26561(m, 25709448)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[190])) = uint8(base.B2i32(aD != aF))
	*(*int32)(unsafe.Add(a, _consts[191])) = b8
	if aC != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[192])) = 25709376
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[195]))) = uint8(cO)
	Fn26192(m, 21, 17905)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn27846(m, cQ)
	a = m.M
P:
	m.G0 = b + 320
	Fn26195(m, y)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	b9 = c
	goto A
B:
	aT = *(*int32)(unsafe.Add(a, _consts[196]))
	if aT == 0 {
		goto Q
	}
	aa = aT
R:
	base.MemoryFill(m, int32(25708544), int32(0), int32(100))
	a2 = *(*int32)(unsafe.Add(a, _consts[197]))
	if a2 != 0 {
		goto S
	}
	a3 = 25711880
	*(*int32)(unsafe.Add(a, _consts[197])) = a3
	a4 = a3
T:
	d = Fn27881(m, 14, a4)
	a = m.M
	if d == 0 {
		goto n
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ck == 0 {
		goto n
	}
	I = 25708544
	ab = 100
	if (I^d)&3 != 0 {
		goto U
	}
	if d&3 == 0 {
		goto V
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(a5)
	if a5 == 0 {
		goto W
	}
	a6 = 25708545
	a7 = 99
	ac = d + 1
	if ac&3 == 0 {
		goto X
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, _consts[199])) = uint8(a8)
	if a8 == 0 {
		h = a7
		q = a6
		goto c
	}
	a9 = 25708546
	ba = 98
	ad = d + 2
	if ad&3 == 0 {
		goto Y
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, _consts[200])) = uint8(bb)
	if bb == 0 {
		h = ba
		q = a9
		goto c
	}
	bc = 3
	bd = 25708547
	be = 97
	ae = d + bc
	if ae&bc == 0 {
		goto Z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(bf)
	if bf == 0 {
		h = be
		q = bd
		goto c
	}
	f = 96
	g = 25708548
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
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(cm)
q:
	*(*int32)(unsafe.Add(a, _consts[193])) = 25708544
	goto C
Q:
	aU = 0
	B = Fn27885(m, 0, aU)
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
	ch = Fn28015(m, 9014355, B)
	a = m.M
	if ch != 0 {
		o = B
		goto i
	}
r:
	aX = Fn27820(m, 9083303)
	a = m.M
	if aX != 0 {
		o = aX
		goto i
	}
	aY = Fn27820(m, 9109478)
	a = m.M
	if aY != 0 {
		o = aY
		goto i
	}
	aZ = Fn27820(m, 9099278)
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
	cj = Fn28015(m, 9014355, o)
	a = m.M
	if cj != 0 {
		Z = o
		goto al
	}
s:
	Z = 9014349
al:
	*(*int32)(unsafe.Add(a, _consts[196])) = Z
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
	base.MemoryFill(m, int32(25708544), bp, int32(100))
	if aa == bp {
		goto t
	}
	bq = 46
	br = Fn28014(m, aa, bq)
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
	P = 25708544
	D = r + 1
	ao = 100
	if (P^D)&3 != 0 {
		goto ao
	}
	if D&3 == 0 {
		goto ap
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(bs)
	if bs == 0 {
		goto aq
	}
	bt = 25708545
	bu = 99
	ap = r + 2
	if ap&3 == 0 {
		goto ar
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, _consts[199])) = uint8(bv)
	if bv == 0 {
		k = bu
		t = bt
		goto d
	}
	bw = 25708546
	bx = 98
	ca = 3
	aq = r + ca
	if aq&ca == 0 {
		goto as
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, _consts[200])) = uint8(by)
	if by == 0 {
		k = bx
		t = bw
		goto d
	}
	bz = 25708547
	bA = 97
	ar = r + 4
	if ar&3 == 0 {
		goto at
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(bB)
	if bB == 0 {
		k = bA
		t = bz
		goto d
	}
	i = 96
	j = 25708548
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
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(bL)
	bM = 64
	bN = Fn28014(m, 25708544, bM)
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
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	if cr != 0 {
		goto q
	}
t:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	*(*uint8)(unsafe.Add(a, _consts[204])) = uint8(cs)
	cS = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, _consts[198])) = cS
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
	bP = 9090209
	goto E
F:
	aD = bS
	goto G
H:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(W)
	Fn26228(m, c, b+32, b, bQ)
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
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(X&255)+uint32(_consts[185]))))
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
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[185]))))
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
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[185]))))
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
	base.MemoryCopy(m, int32(25709376), c, aC)
	goto O
}
