//go:build !arm64 && !amd64

package p71

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p70"
	"unsafe"
)

func Fn492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, bE, d, au, ad, bF, E, bG, av, aw, bH, ax, bI, F, ay, az int32
	var bJ, aA, aB, G, aC, bK, aD, aE, bL, aF, bM, H, aG, bN, aH, aI int32
	var bO, I, ae, bP, bQ, aJ, bR, bS, J, K, L, af, ag, ah, ai, bT int32
	var u, aK, aL, b, bU, aj, bV, aM, aN, aO, c, bW, v, bX, aP, bY int32
	var g, bZ, aQ, aR, h, b0, b1, b2, b3, b4, b5, b6, b7, b8, f, aS int32
	var b9, aT, aU, ca, w, aV, cb, N, cc, cd, aW, ce, cf, aX, cg, ch int32
	var ci, aY, cj, aZ, ck, cl, cm, cn, a0, co, a1, cp, a2, ak, cq, a3 int32
	var cr, a4, a5, cs, ct, a6, cu, cv, cw, cx, cy, i, y, cz, cA, cB int32
	var cC, cD, z, al, cE, cF, a7, a8, A, O, cG, cH, cI, e, am, cJ int32
	var P, a9, ba, cK, cL, cM, bb, cN, an, bc, cO, cP, cQ, bd, cR, cS int32
	var cT, n, cU, be, B, Q, cV, cW, cX, C, ao, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, bf, bg, bh, bi, c6, bj, c7, R, c8, o, bk, c9, da int32
	var db, dc, dd, de, df, dg, S, dh, di, dj, dk, dl, dm, ap, T, dn int32
	var do, dp, dq, dr, bl, ds, dt, du, dv, dw, dx, bm, dy, aq, dz, dA int32
	var dB, dC, dD, bn, dE, dF, dG, dH, dI, bo, bp, bq, dJ, br, dK, dL int32
	var dM, dN, bs, dO, bt, j, bu, dP, bv, U, dQ, dR, ar, dS, D, dT int32
	var dU, bw, dV, dW, t, bx, as, dX, dY, dZ, d0, at, V, W, X, Y int32
	var Z, aa, ab, by, d1, bz, bA, d2, x, bB, d3, ac, d4, d5, bC, d6 int32
	var d7, p, q, r, k, l, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var bD int32
	_, _, _ = d9, eb, ed
	s = 0
	bE = m.G0
	d = bE - 16
	m.G0 = d
	au = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ad-6) <= 4294967292 {
		goto C
	}
	E = l0 + 48
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bG != 6 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	if ax != 0 {
		F = ax
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, 12))
	aA = 0
	aB = bI
E:
	G = l0 - -64
	aC = 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bK != 6 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if aF != 0 {
		H = aF
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, 12))
	aH = bM
	aI = 0
G:
	if ad == 3 {
		u = 0
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bO != 1 {
		goto H
	}
	I = 0
I:
	if ad != 5 {
		u = I
		goto e
	}
	ae = l0 + 112
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bP == 4 {
		goto J
	}
	aJ = 5
	bR = Fn9553(m, ae, d+8, aJ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		u = I
		goto e
	}
	J = 0
	K = ae
	L = aJ
g:
	af = J
	ag = K
	ah = L
	ai = 9
o:
	Fn9530(m, ai, ah, 0, af, ag)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bD = d
K:
	m.G0 = bD + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aK = l0 + 80
	aL = 0
	b = Fn522(m, aK, d+15, 3, aL, aL)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if b == 0 {
		goto L
	}
	if u != 0 {
		goto M
	}
	aM = aK
N:
	aN = 0
	if u != 0 {
		goto O
	}
	aO = 3
P:
	c = Fn531(m, aM, aN, 9357320, aN, aO)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if c == 0 {
		goto Q
	}
	g = Fn536(m, aA+16, aB, 1, 8623239)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if g != 0 {
		goto R
	}
	aQ = c
S:
	aR = 0
	p = aQ
	q = aR
	r = aR
	k = d
	l = b
b:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d9 = Fn14297(m, d8)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = Fn14297(m, q)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = Fn14297(m, r)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if l == 0 {
		goto p
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if ef&1 == 0 {
		goto p
	}
	Fn17095(m, l)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
p:
	Fn15665(m, p)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bD = k
	goto K
C:
	Fn9529(m, 3, 5)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		af = s
		ag = s
		ah = s
		ai = au
		goto o
	}
a:
	return
m:
	ay = 16
	az = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bJ = Fn28022(m, F+ay)
	a = m.M
	if az == bJ {
		aA = F
		aB = az
		goto E
	}
	J = ay
	K = E
	L = 1
	goto g
D:
	av = 1
	aw = Fn9547(m, E, av)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aw != 0 {
		F = aw
		goto m
	}
	J = 16
	K = E
	L = av
	goto g
n:
	aG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bN = Fn28022(m, H+16)
	a = m.M
	if aG == bN {
		aH = aG
		aI = H
		goto G
	}
	af = aC
	ag = G
	ah = 2
	ai = 9
	goto o
F:
	aD = 2
	aE = Fn9547(m, G, aD)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aE == 0 {
		J = aC
		K = G
		L = aD
		goto g
	}
	H = aE
	goto n
H:
	I = l0 + 96
	goto I
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bQ
	u = I
	goto e
R:
	h = Fn536(m, aI+16, aH, 2, 8425811)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if h == 0 {
		goto T
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch b1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	Fn9538(m, 5, 8470364, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	p = c
	q = g
	r = h
	k = d
	l = b
	goto b
L:
	aj = 0
	Fn8929(m, aj, 2, 8898850, aj)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aQ = aj
	goto S
M:
	aM = u
	goto N
O:
	aO = 4
	goto P
Q:
	v = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if bX != 0 {
		p = v
		q = v
		r = v
		k = d
		l = b
		goto b
	}
	aP = 0
	Fn8929(m, aP, 2, 8408334, aP)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	p = v
	q = v
	r = v
	k = d
	l = b
	goto b
T:
	p = c
	q = g
	r = 0
	k = d
	l = b
	goto b
h:
	if f == 0 {
		goto X
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = Fn16144(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aX == 23 {
		goto q
	}
	if aX == 1059 {
		goto q
	}
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8986514, 921, 8452612)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aY = 0
	Fn15028(m, 46, 146, aY, aY)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	V = c
	W = g
	X = f
	Y = h
	Z = d
	aa = b
	ab = 0
i:
	if ab != 0 {
		goto Y
	}
	by = Fn15016(m)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if by == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	if bz == 0 {
		goto Z
	}
	x = bz
aa:
	bB = by
ab:
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+64))
	ac = base.I32_rem_s(d3+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = ac
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if d4 == ac {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(x+ac<<2))) = bB
	bC = Fn15016(m)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if bC != 0 {
		bB = bC
		goto ab
	}
r:
	Fn14619(m, X)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	p = V
	q = W
	r = Y
	k = Z
	l = aa
	goto b
U:
	b7 = Fn559(m, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	f = b7
	goto h
V:
	b4 = Fn560(m, g, d+4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f = b4
	goto h
W:
	b2 = Fn558(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	f = b2
	goto h
X:
	aS = Fn15016(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aS == 0 {
		p = c
		q = g
		r = h
		k = d
		l = b
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if aT == 0 {
		goto ae
	}
	w = aT
af:
	aV = aS
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(w)+64))
	N = base.I32_rem_s(cb+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = N
	cc = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if cc == N {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(w+N<<2))) = aV
	aW = Fn15016(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aW != 0 {
		aV = aW
		goto ag
	}
	p = c
	q = g
	r = h
	k = d
	l = b
	goto b
ae:
	aU = Fn9519(m, 1, 72)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aU
	w = aU
	goto af
ah:
	cd = base.I32_rem_s(base.I32_extend8_s(N+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = cd
	goto ai
q:
	aZ = Fn14624(m, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aZ != 0 {
		goto aj
	}
ak:
	Fn15026(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15027(m, 8986514, 122, 8460295)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a0 = 0
	Fn15028(m, 46, 127, a0, a0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	V = c
	W = g
	X = f
	Y = h
	Z = d
	aa = b
	ab = 0
	goto i
al:
	a1 = Fn14610(m, f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = base.B2i32(b == a2)
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = a2
	if b != 0 {
		goto s
	}
	if c != 0 {
		goto s
	}
	if h == 0 {
		at = 1
		goto t
	}
s:
	if c != 0 {
		goto am
	}
an:
	bx = 0
	as = Fn14626(m, f, bx)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if as == 0 {
		V = c
		W = g
		X = f
		Y = h
		Z = d
		aa = b
		ab = bx
		goto i
	}
	dY = Fn14664(m, h, as, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn14323(m, as)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	at = dY
t:
	V = c
	W = g
	X = f
	Y = h
	Z = d
	aa = b
	ab = at
	goto i
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cl != 0 {
		goto al
	}
	goto ak
am:
	ak = 0
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = Fn16144(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if a3 == 1059 {
		goto ao
	}
	a4 = ak
ap:
	if a3 == 23 {
		goto aq
	}
	a5 = a4
ar:
	switch a5 - 1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	Fn15026(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn15027(m, 8976183, 57, 8809455)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a6 = 0
	Fn15028(m, 46, 107, a6, a6)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	i = 0
u:
	y = Fn14610(m, f)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if y == 0 {
		z = s
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	Fn15910(m, cA, cB, 8986514, 760)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	if i == 0 {
		z = s
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(y)+32))
	z = base.B2i32(cD != 0)
v:
	al = Fn14612(m, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if al != -1 {
		goto au
	}
	Fn15026(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn15027(m, 8986514, 770, 8610344)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bw = 0
	Fn15028(m, 46, 125, bw, bw)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	t = 0
d:
	if t == 0 {
		at = ak
		goto t
	}
	goto an
at:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	i = cy
	goto u
as:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	i = cw
	goto u
ao:
	a4 = 2
	goto ap
aq:
	a5 = 1
	goto ar
w:
	Fn15013(m)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	t = 1
	goto d
au:
	if i == 0 {
		goto av
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = cF
aw:
	if 0 < a7 {
		goto ax
	}
ay:
	Fn15026(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn15027(m, 8986514, 837, 8610344)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 46, 132, ar, ar)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	D = ar
f:
	t = D
	goto d
av:
	a7 = -1
	goto aw
ax:
	a8 = ak
	A = s
az:
	O = 0
	if i == O {
		e = O
		goto j
	}
	if A < 0 {
		e = O
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if cG <= A {
		e = O
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+A<<2)))
	e = cI
j:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cJ = m.G0
	P = cJ - 16
	m.G0 = P
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	if ba == 0 {
		goto k
	}
	cK = m.T0[ba].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 11, am, P+12)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK <= 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	an = cM
x:
	m.G0 = P + 16
	if an == 0 {
		j = a8
		goto c
	}
	switch am - 1 {
	case 0:
		goto aA
	default:
	case 4:
		goto aB
	}
	if b == 0 {
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dB != 0 {
		goto aC
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dH = Fn14654(m, dG, b)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bo = dH
aD:
	if bo == 0 {
		goto y
	}
	j = 1
c:
	bu = A + 1
	if i == 0 {
		goto aE
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = dP
aF:
	if bu < bv {
		a8 = j
		A = bu
		goto az
	}
	U = 0
	if z|(base.B2i32(j == U)|base.B2i32(b|al != U)) == U {
		goto w
	}
	if j != 0 {
		D = U
		goto f
	}
	goto ay
k:
	bb = Fn14612(m, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if bb < 0 {
		an = 0
		goto x
	}
	an = base.B2i32(bb == am)
	goto x
aB:
	if b == 0 {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp != 5 {
		goto aG
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	dw = Fn14654(m, dv, b)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bm = dw
aH:
	if bm == 0 {
		goto z
	}
	j = 1
	goto c
aA:
	bc = 1
	cO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cO != bc {
		goto aI
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	n = cT
aJ:
	if n == 0 {
		goto aK
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	be = cU
aL:
	if be <= 0 {
		j = bc
		goto c
	}
	B = 0
aM:
	Q = 0
	if n == Q {
		C = Q
		goto l
	}
	if B < 0 {
		C = Q
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if cV <= B {
		C = Q
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+B<<2)))
	C = cX
l:
	if b == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	switch cY {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
		bf = -1
	}
aP:
	bg = bf
aQ:
	if bg == 0 {
		goto A
	}
	bh = 1
	bi = B + bh
	if n == 0 {
		goto aR
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = c6
aS:
	if bi < bj {
		B = bi
		goto aM
	}
	j = bh
	goto c
aI:
	Fn15026(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn15027(m, 8983455, 43, 8533936)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bd = 0
	Fn15028(m, 46, 181, bd, bd)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	n = 0
	goto aJ
aK:
	be = -1
	goto aL
aT:
	Fn14604(m, e, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	R = 0
	c8 = m.G0
	o = c8 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	bk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	db = Fn14609(m, e, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		ap = R
		T = R
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = Fn14606(m, o+12, o+8, c9, da, dd, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		goto aU
	}
	S = Fn14610(m, f)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+20))
	Fn15910(m, di, dj, 8983455, 275)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = dm
	ap = R
	T = 1
B:
	Fn15908(m, ap, 8983455, 281)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.G0 = o + 16
	Fn14604(m, e, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if T <= 0 {
		goto aV
	}
aW:
	t = base.B2i32(0 < T)
	goto d
A:
	goto aT
aO:
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = Fn14636(m, c3, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bf = c4
	goto aP
aN:
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c0 = Fn14635(m, cZ, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bg = c0
	goto aQ
aR:
	bj = -1
	goto aS
aU:
	dg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ap = dg
	T = 0
	goto B
aV:
	if b == 0 {
		j = 1
		goto c
	}
	goto aW
z:
	Fn14599(m, e, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aq = Fn14615(m, f, e)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn14599(m, e, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if b != 0 {
		D = aq
		goto f
	}
	if 0 < aq {
		D = aq
		goto f
	}
	j = 1
	goto c
aG:
	Fn15026(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn15027(m, 8983432, 43, 8627647)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bl = 0
	Fn15028(m, 46, 197, bl, bl)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bm = -2
	goto aH
y:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq + 1
	if base.B2i32(bp < bq) == 0 {
		t = bp
		goto d
	}
	Fn14614(m, e, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	br = Fn14615(m, f, e)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn14614(m, e, 0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if b != 0 {
		goto aX
	}
	bt = 1
	if base.B2i32(0 < br)&(z|base.B2i32(al != 0)) != 0 {
		D = bt
		goto f
	}
	j = bt
	goto c
aC:
	Fn15026(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn15027(m, 8976183, 511, 8627615)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bn = 0
	Fn15028(m, 46, 124, bn, bn)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bo = -2
	goto aD
aX:
	if z == 0 {
		goto w
	}
	if 0 < br {
		t = 1
		goto d
	}
	Fn15026(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn15027(m, 8986514, 815, 8610344)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bs = 0
	Fn15028(m, 46, 112, bs, bs)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	t = 0
	goto d
aE:
	bv = -1
	goto aF
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto r
Z:
	bA = Fn9519(m, 1, 72)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bA
	x = bA
	goto aa
ac:
	d5 = base.I32_rem_s(base.I32_extend8_s(ac+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = d5
	goto ad
}
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, I, x, y, am, an, ao, ap, aq, ar, J, bB, bC, as, at, bD int32
	var K, au, av, aw, d, c, L, b, g, f, ax, bE, ay, bF, z, az int32
	var N, aA, aB, aC, aD, v, A, B, bG, bH, aE, p, q, bI, bJ, bK int32
	var bL, aF, w, aG, aH, aI, aJ, e, bM, aK, O, aL, aM, aN, bN, bO int32
	var bP, h, i, aO, aP, aQ, bQ, C, D, aR, aS, aT, aU, aV, aW, P int32
	var bR, bS, aX, aY, Q, R, aZ, S, a0, T, U, a1, a2, a3, a4, V int32
	var W, a5, X, a6, Y, Z, a7, a8, a9, ba, aa, ab, bb, ac, bc, ad int32
	var ae, bd, E, af, ag, bT, F, G, be, bf, bg, bh, bi, bj, ah, bU int32
	var bV, bk, bl, bm, bn, bo, l, k, j, bp, bq, bW, ai, br, aj, bs int32
	var bt, bu, bv, bw, bx, ak, bX, bY, by, bz, bA, H, r, s, t, u int32
	var n, o int32
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = l1 + base.B2i32(al != 0)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x-y) < uint32(I) {
		goto q
	}
	K = al
	au = x
	av = y
r:
	if K != 0 {
		goto s
	}
	aw = 0
t:
	d = l0
	c = l1
	L = aw
	b = K
	g = au
	f = av
k:
	if L == 0 {
		goto u
	}
	if uint32(b) <= 1119 {
		z = b<<1 + 22086816
		goto i
	}
	if uint32(b+-8192) <= 4351 {
		z = b<<1 + 22072672
		goto i
	}
	if uint32(b-19968) <= 20991 {
		z = b<<1 + 22057824
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b) < uint32(ay) {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bF) <= uint32(b) {
		goto l
	}
	z = (b-ay)<<1 + 22139744
i:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if az == 0 {
		goto m
	}
	v = az
n:
	if b != 0 {
		goto v
	}
	e = v
a:
	if base.B2i32(b != 35)&base.B2i32(9 < uint32(b-48)) == 0 {
		goto w
	}
	if uint32(b-127464) <= 18 {
		goto x
	}
	switch b - 169 {
	case 0:
		l = d
		k = c
		j = 36181
		goto f
	default:
	case 5:
		goto y
	}
	if uint32(b-8194) <= 4759 {
		goto z
	}
	if uint32(b-126980) <= 1724 {
		goto A
	}
	if 1565 < uint32(b-1042477) {
		goto g
	}
	ba = b - 983040
	aa = 13
	ab = 0
B:
	bb = aa + ab
	ac = int32(uint32(bb) >> 1)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb&-2)+uint32(_consts[4]))))
	if ba < bc {
		goto C
	}
	if uint32(ba) <= uint32(bc) {
		goto D
	}
	ad = aa
	ae = ac + 1
E:
	if ae <= ad {
		aa = ad
		ab = ae
		goto B
	}
g:
	if e != 0 {
		goto F
	}
	bd = b
G:
	if bd != 0 {
		goto H
	}
	E = e
	af = d
	ag = c
I:
	if uint32(E) <= 255 {
		goto J
	}
	l = af
	k = ag
	j = E
f:
	bp = int32(uint32(j)>>8) & 255
	if uint32(bp) < 95 {
		goto K
	}
	bq = 177
L:
	bW = int32(uint32(bp+511)>>1) + bq
	ai = j & 255
	if j&256 != 0 {
		goto M
	}
	br = ai + 126
N:
	aj = k + 2
	if uint32(g-f) < uint32(aj) {
		goto O
	}
	bA = g
	H = f
P:
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bW)
	r = l
	s = k
	t = bA
	u = H + 2
h:
	d = r
	c = s
	L = 0
	g = t
	f = u
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
q:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	an = 1
	ao = x - am - 16
	ap = int32(uint32(ao) >> (uint(an) % 32))
	if uint32(I) < uint32(ap) {
		goto Q
	}
	aq = I
R:
	ar = aq + ao
	J = Fn9507(m, am, an, ar, 17)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
	if J == 0 {
		n = x
		o = y
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	as = 16
	at = J + as
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = bD
	au = ar + at
	av = at + (y - bC) - as
	goto r
Q:
	aq = ap
	goto R
e:
	return
S:
	aw = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	n = g
	o = f
	goto d
u:
	if c == 0 {
		n = g
		o = f
		goto d
	}
	ax = 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	d = d + 4
	c = c - ax
	L = ax
	b = bE
	goto k
v:
	if 4294934400 < uint32(v-32896) {
		e = v
		goto a
	}
	A = 22140208
	B = 1
U:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if bG == b {
		goto V
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if b == bH {
		aJ = B
		goto o
	}
	aE = B + 2
	if aE != 95 {
		A = A + 4
		B = aE
		goto U
	}
	p = 22140736
	q = 3
W:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bI == b {
		goto X
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if b == bJ {
		goto Y
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if bK != b {
		goto Z
	}
	w = q - 1
j:
	aG = 65535
	aH = 94
	aI = base.I32_div_u_s(w&aG, aH)
	e = (w - aI*aH + aI<<8 + 31009) & aG
	goto a
aa:
	e = 8780
	goto a
ab:
	e = 8562
	goto a
ac:
	e = 8561
	goto a
ad:
	e = 8514
	goto a
ae:
	e = 8512
	goto a
m:
	aD = 0
	if b <= 65339 {
		goto af
	}
	switch b - 65504 {
	case 0:
		goto ac
	case 1:
		goto ab
	case 2:
		goto aa
	default:
	}
	if b == 65340 {
		goto ae
	}
	v = aD
	goto n
l:
	N = b - 57344
	if 1879 < uint32(N) {
		goto m
	}
	aA = 65535
	aB = 94
	aC = base.I32_div_u_s(N&aA, aB)
	e = (aC<<8 | (N - aC*aB) + 32545) & aA
	goto a
af:
	if b == 165 {
		e = 8559
		goto a
	}
	if b == 8741 {
		goto ad
	}
	if b != 65293 {
		v = aD
		goto n
	}
	e = 8541
	goto a
o:
	e = aJ + 11553
	goto a
V:
	aJ = B - 1
	goto o
Y:
	w = q - 2
	goto j
X:
	w = q - 3
	goto j
Z:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	if b == bL {
		w = q
		goto j
	}
	aF = q + 4
	if aF != 379 {
		p = p + 8
		q = aF
		goto W
	}
	e = 0
	goto a
p:
	goto T
D:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[5]))))
	bn = 94
	bo = base.I32_div_u_s(bm, bn)
	l = d
	k = c
	j = bo<<8 + (bm-bo*bn+33)&65535 + 8448
	goto f
y:
	l = d
	k = c
	j = 36182
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, b, 2751, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(F-G) {
		r = d
		s = c
		t = F
		u = G
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bf = 1
	bg = F - be - 16
	bh = int32(uint32(bg) >> (uint(bf) % 32))
	if uint32(c) < uint32(bh) {
		goto ag
	}
	bi = c
ah:
	bj = bi + bg
	ah = Fn9507(m, be, bf, bj, 17)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	if ah == 0 {
		n = F
		o = G
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ah
	bk = 16
	bl = ah + bk
	r = d
	s = c
	t = bl + bj
	u = bl + (G - bV) - bk
	goto h
w:
	if c == 0 {
		goto ai
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM != 8419 {
		goto g
	}
	if b == 48 {
		goto aj
	}
	aK = b + 10101
ak:
	if b == 35 {
		goto al
	}
	O = aK
am:
	aL = 65535
	aM = 94
	aN = base.I32_div_u_s(O&aL, aM)
	l = d + 4
	k = c - 1
	j = (O - aN*aM + aN<<8 + 8481) & aL
	goto f
ai:
	if l3 != 0 {
		goto g
	}
	goto p
aj:
	aK = 10288
	goto ak
al:
	O = 9660
	goto am
x:
	if c == 0 {
		goto an
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 19 < uint32(h-127463) {
		goto b
	}
	switch b - 127464 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	default:
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 15:
		goto aw
	case 18:
		goto ax
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, b, 2751, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(C-D) {
		r = d
		s = c
		t = C
		u = D
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = C - aR - 16
	aU = int32(uint32(aT) >> (uint(aS) % 32))
	if uint32(c) < uint32(aU) {
		goto ay
	}
	aV = c
az:
	aW = aV + aT
	P = Fn9507(m, aR, aS, aW, 17)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto e
	}
	if P == 0 {
		n = C
		o = D
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aX = 16
	aY = P + aX
	r = d
	s = c
	t = aY + aW
	u = aY + (D - bS) - aX
	goto h
an:
	if l3 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, b, 2751, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = bO
	o = bP
	goto d
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[6])))
	aP = 94
	aQ = base.I32_div_u_s(aO, aP)
	E = aQ<<8 | (aO - aQ*aP) + 8481
	af = d + 4
	ag = c - 1
	goto I
ao:
	if h != 127475 {
		goto b
	}
	i = 0
	goto c
ax:
	if h != 127480 {
		goto b
	}
	i = 9
	goto c
aw:
	if h == 127482 {
		i = 8
		goto c
	}
	goto b
av:
	if h == 127479 {
		i = 7
		goto c
	}
	goto b
au:
	if h == 127477 {
		i = 6
		goto c
	}
	goto b
at:
	if h == 127481 {
		i = 5
		goto c
	}
	goto b
as:
	if h == 127463 {
		i = 4
		goto c
	}
	goto b
ar:
	if h == 127479 {
		i = 3
		goto c
	}
	goto b
aq:
	if h == 127480 {
		i = 2
		goto c
	}
	goto b
ap:
	if h == 127466 {
		i = 1
		goto c
	}
	goto b
ay:
	aV = aU
	goto az
z:
	Q = 111
	R = 0
aA:
	aZ = Q + R
	S = int32(uint32(aZ) >> 1)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ&-2)+uint32(_consts[7]))))
	if b < a0 {
		goto aB
	}
	if uint32(b) <= uint32(a0) {
		goto aC
	}
	T = Q
	U = S + 1
aD:
	if U <= T {
		Q = T
		R = U
		goto aA
	}
	goto g
aC:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[8]))))
	a2 = 94
	a3 = base.I32_div_u_s(a1, a2)
	l = d
	k = c
	j = a3<<8 + (a1-a3*a2+33)&65535 + 8448
	goto f
aB:
	T = S - 1
	U = R
	goto aD
A:
	a4 = b - 65536
	V = 507
	W = 0
aE:
	a5 = V + W
	X = int32(uint32(a5) >> 1)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5&-2)+uint32(_consts[9]))))
	if a4 < a6 {
		goto aF
	}
	if uint32(a4) <= uint32(a6) {
		goto aG
	}
	Y = V
	Z = X + 1
aH:
	if Z <= Y {
		V = Y
		W = Z
		goto aE
	}
	goto g
aG:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[10]))))
	a8 = 94
	a9 = base.I32_div_u_s(a7, a8)
	l = d
	k = c
	j = a9<<8 + (a7-a9*a8+33)&65535 + 8448
	goto f
aF:
	Y = X - 1
	Z = W
	goto aH
C:
	ad = ac - 1
	ae = ab
	goto E
F:
	bd = 0
	goto G
J:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	r = af
	s = ag
	t = g
	u = f + 1
	goto h
ag:
	bi = bh
	goto ah
K:
	bq = 113
	goto L
M:
	br = ai - base.B2i32(uint32(ai) < 96) + 32
	goto N
O:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bt = 1
	bu = g - bs - 16
	bv = int32(uint32(bu) >> (uint(bt) % 32))
	if uint32(aj) < uint32(bv) {
		goto aI
	}
	bw = aj
aJ:
	bx = bw + bu
	ak = Fn9507(m, bs, bt, bx, 17)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	if ak == 0 {
		n = g
		o = f
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ak
	by = 16
	bz = ak + by
	bA = bz + bx
	H = bz + (f - bY) - by
	goto P
aI:
	bw = bv
	goto aJ
}
func Fn3744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, I, x, y, am, an, ao, ap, aq, ar, J, bB, bC, as, at, bD int32
	var K, au, av, aw, d, c, L, b, g, f, ax, bE, ay, bF, z, az int32
	var N, aA, aB, aC, aD, v, A, B, bG, bH, aE, p, q, bI, bJ, bK int32
	var bL, aF, w, aG, aH, aI, aJ, e, bM, aK, O, aL, aM, aN, bN, bO int32
	var bP, h, i, aO, aP, aQ, bQ, C, D, aR, aS, aT, aU, aV, aW, P int32
	var bR, bS, aX, aY, Q, R, aZ, S, a0, T, U, a1, a2, a3, a4, V int32
	var W, a5, X, a6, Y, Z, a7, a8, a9, ba, aa, ab, bb, ac, bc, ad int32
	var ae, bd, E, af, ag, bT, F, G, be, bf, bg, bh, bi, bj, ah, bU int32
	var bV, bk, bl, bm, bn, bo, l, k, j, bp, bq, bW, ai, br, aj, bs int32
	var bt, bu, bv, bw, bx, ak, bX, bY, by, bz, bA, H, r, s, t, u int32
	var n, o int32
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = l1 + base.B2i32(al != 0)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x-y) < uint32(I) {
		goto q
	}
	K = al
	au = x
	av = y
r:
	if K != 0 {
		goto s
	}
	aw = 0
t:
	d = l0
	c = l1
	L = aw
	b = K
	g = au
	f = av
k:
	if L == 0 {
		goto u
	}
	if uint32(b) <= 1119 {
		z = b<<1 + 22086816
		goto i
	}
	if uint32(b+-8192) <= 4351 {
		z = b<<1 + 22072672
		goto i
	}
	if uint32(b-19968) <= 20991 {
		z = b<<1 + 22057824
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b) < uint32(ay) {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bF) <= uint32(b) {
		goto l
	}
	z = (b-ay)<<1 + 22139744
i:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if az == 0 {
		goto m
	}
	v = az
n:
	if b != 0 {
		goto v
	}
	e = v
a:
	if base.B2i32(b != 35)&base.B2i32(9 < uint32(b-48)) == 0 {
		goto w
	}
	if uint32(b-127464) <= 18 {
		goto x
	}
	switch b - 169 {
	case 0:
		l = d
		k = c
		j = 36464
		goto f
	default:
	case 5:
		goto y
	}
	if uint32(b-8482) <= 4471 {
		goto z
	}
	if uint32(b-126980) <= 1724 {
		goto A
	}
	if 2488 < uint32(b-1041605) {
		goto g
	}
	ba = b - 983040
	aa = 14
	ab = 0
B:
	bb = aa + ab
	ac = int32(uint32(bb) >> 1)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb&-2)+uint32(_consts[11]))))
	if ba < bc {
		goto C
	}
	if uint32(ba) <= uint32(bc) {
		goto D
	}
	ad = aa
	ae = ac + 1
E:
	if ae <= ad {
		aa = ad
		ab = ae
		goto B
	}
g:
	if e != 0 {
		goto F
	}
	bd = b
G:
	if bd != 0 {
		goto H
	}
	E = e
	af = d
	ag = c
I:
	if uint32(E) <= 255 {
		goto J
	}
	l = af
	k = ag
	j = E
f:
	bp = int32(uint32(j)>>8) & 255
	if uint32(bp) < 95 {
		goto K
	}
	bq = 177
L:
	bW = int32(uint32(bp+511)>>1) + bq
	ai = j & 255
	if j&256 != 0 {
		goto M
	}
	br = ai + 126
N:
	aj = k + 2
	if uint32(g-f) < uint32(aj) {
		goto O
	}
	bA = g
	H = f
P:
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bW)
	r = l
	s = k
	t = bA
	u = H + 2
h:
	d = r
	c = s
	L = 0
	g = t
	f = u
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
q:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	an = 1
	ao = x - am - 16
	ap = int32(uint32(ao) >> (uint(an) % 32))
	if uint32(I) < uint32(ap) {
		goto Q
	}
	aq = I
R:
	ar = aq + ao
	J = Fn9507(m, am, an, ar, 17)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
	if J == 0 {
		n = x
		o = y
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	as = 16
	at = J + as
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = bD
	au = ar + at
	av = at + (y - bC) - as
	goto r
Q:
	aq = ap
	goto R
e:
	return
S:
	aw = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	n = g
	o = f
	goto d
u:
	if c == 0 {
		n = g
		o = f
		goto d
	}
	ax = 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	d = d + 4
	c = c - ax
	L = ax
	b = bE
	goto k
v:
	if 4294934400 < uint32(v-32896) {
		e = v
		goto a
	}
	A = 22140208
	B = 1
U:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if bG == b {
		goto V
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if b == bH {
		aJ = B
		goto o
	}
	aE = B + 2
	if aE != 95 {
		A = A + 4
		B = aE
		goto U
	}
	p = 22140736
	q = 3
W:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bI == b {
		goto X
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if b == bJ {
		goto Y
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if bK != b {
		goto Z
	}
	w = q - 1
j:
	aG = 65535
	aH = 94
	aI = base.I32_div_u_s(w&aG, aH)
	e = (w - aI*aH + aI<<8 + 31009) & aG
	goto a
aa:
	e = 8780
	goto a
ab:
	e = 8562
	goto a
ac:
	e = 8561
	goto a
ad:
	e = 8514
	goto a
ae:
	e = 8512
	goto a
m:
	aD = 0
	if b <= 65339 {
		goto af
	}
	switch b - 65504 {
	case 0:
		goto ac
	case 1:
		goto ab
	case 2:
		goto aa
	default:
	}
	if b == 65340 {
		goto ae
	}
	v = aD
	goto n
l:
	N = b - 57344
	if 1879 < uint32(N) {
		goto m
	}
	aA = 65535
	aB = 94
	aC = base.I32_div_u_s(N&aA, aB)
	e = (aC<<8 | (N - aC*aB) + 32545) & aA
	goto a
af:
	if b == 165 {
		e = 8559
		goto a
	}
	if b == 8741 {
		goto ad
	}
	if b != 65293 {
		v = aD
		goto n
	}
	e = 8541
	goto a
o:
	e = aJ + 11553
	goto a
V:
	aJ = B - 1
	goto o
Y:
	w = q - 2
	goto j
X:
	w = q - 3
	goto j
Z:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	if b == bL {
		w = q
		goto j
	}
	aF = q + 4
	if aF != 379 {
		p = p + 8
		q = aF
		goto W
	}
	e = 0
	goto a
p:
	goto T
D:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[12]))))
	bn = 94
	bo = base.I32_div_u_s(bm, bn)
	l = d
	k = c
	j = bo<<8 + (bm-bo*bn+33)&65535 + 8448
	goto f
y:
	l = d
	k = c
	j = 36465
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, b, 2752, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(F-G) {
		r = d
		s = c
		t = F
		u = G
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bf = 1
	bg = F - be - 16
	bh = int32(uint32(bg) >> (uint(bf) % 32))
	if uint32(c) < uint32(bh) {
		goto ag
	}
	bi = c
ah:
	bj = bi + bg
	ah = Fn9507(m, be, bf, bj, 17)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	if ah == 0 {
		n = F
		o = G
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ah
	bk = 16
	bl = ah + bk
	r = d
	s = c
	t = bl + bj
	u = bl + (G - bV) - bk
	goto h
w:
	if c == 0 {
		goto ai
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM != 8419 {
		goto g
	}
	if b == 48 {
		goto aj
	}
	aK = b + 10226
ak:
	if b == 35 {
		goto al
	}
	O = aK
am:
	aL = 65535
	aM = 94
	aN = base.I32_div_u_s(O&aL, aM)
	l = d + 4
	k = c - 1
	j = (aN<<8 | (O - aN*aM) + 8481) & aL
	goto f
ai:
	if l3 != 0 {
		goto g
	}
	goto p
aj:
	aK = 10284
	goto ak
al:
	O = 10263
	goto am
x:
	if c == 0 {
		goto an
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 19 < uint32(h-127463) {
		goto b
	}
	switch b - 127464 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	default:
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 15:
		goto aw
	case 18:
		goto ax
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, b, 2752, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(C-D) {
		r = d
		s = c
		t = C
		u = D
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = C - aR - 16
	aU = int32(uint32(aT) >> (uint(aS) % 32))
	if uint32(c) < uint32(aU) {
		goto ay
	}
	aV = c
az:
	aW = aV + aT
	P = Fn9507(m, aR, aS, aW, 17)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto e
	}
	if P == 0 {
		n = C
		o = D
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aX = 16
	aY = P + aX
	r = d
	s = c
	t = aY + aW
	u = aY + (D - bS) - aX
	goto h
an:
	if l3 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, b, 2752, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = bO
	o = bP
	goto d
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[13])))
	aP = 94
	aQ = base.I32_div_u_s(aO, aP)
	E = aQ<<8 | (aO - aQ*aP) + 8481
	af = d + 4
	ag = c - 1
	goto I
ao:
	if h != 127475 {
		goto b
	}
	i = 0
	goto c
ax:
	if h != 127480 {
		goto b
	}
	i = 9
	goto c
aw:
	if h == 127482 {
		i = 8
		goto c
	}
	goto b
av:
	if h == 127479 {
		i = 7
		goto c
	}
	goto b
au:
	if h == 127477 {
		i = 6
		goto c
	}
	goto b
at:
	if h == 127481 {
		i = 5
		goto c
	}
	goto b
as:
	if h == 127463 {
		i = 4
		goto c
	}
	goto b
ar:
	if h == 127479 {
		i = 3
		goto c
	}
	goto b
aq:
	if h == 127480 {
		i = 2
		goto c
	}
	goto b
ap:
	if h == 127466 {
		i = 1
		goto c
	}
	goto b
ay:
	aV = aU
	goto az
z:
	Q = 69
	R = 0
aA:
	aZ = Q + R
	S = int32(uint32(aZ) >> 1)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ&-2)+uint32(_consts[14]))))
	if b < a0 {
		goto aB
	}
	if uint32(b) <= uint32(a0) {
		goto aC
	}
	T = Q
	U = S + 1
aD:
	if U <= T {
		Q = T
		R = U
		goto aA
	}
	goto g
aC:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[15]))))
	a2 = 94
	a3 = base.I32_div_u_s(a1, a2)
	l = d
	k = c
	j = a3<<8 + (a1-a3*a2+33)&65535 + 8448
	goto f
aB:
	T = S - 1
	U = R
	goto aD
A:
	a4 = b - 65536
	V = 386
	W = 0
aE:
	a5 = V + W
	X = int32(uint32(a5) >> 1)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5&-2)+uint32(_consts[16]))))
	if a4 < a6 {
		goto aF
	}
	if uint32(a4) <= uint32(a6) {
		goto aG
	}
	Y = V
	Z = X + 1
aH:
	if Z <= Y {
		V = Y
		W = Z
		goto aE
	}
	goto g
aG:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[17]))))
	a8 = 94
	a9 = base.I32_div_u_s(a7, a8)
	l = d
	k = c
	j = a9<<8 + (a7-a9*a8+33)&65535 + 8448
	goto f
aF:
	Y = X - 1
	Z = W
	goto aH
C:
	ad = ac - 1
	ae = ab
	goto E
F:
	bd = 0
	goto G
J:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	r = af
	s = ag
	t = g
	u = f + 1
	goto h
ag:
	bi = bh
	goto ah
K:
	bq = 113
	goto L
M:
	br = ai - base.B2i32(uint32(ai) < 96) + 32
	goto N
O:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bt = 1
	bu = g - bs - 16
	bv = int32(uint32(bu) >> (uint(bt) % 32))
	if uint32(aj) < uint32(bv) {
		goto aI
	}
	bw = aj
aJ:
	bx = bw + bu
	ak = Fn9507(m, bs, bt, bx, 17)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	if ak == 0 {
		n = g
		o = f
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ak
	by = 16
	bz = ak + by
	bA = bz + bx
	H = bz + (f - bY) - by
	goto P
aI:
	bw = bv
	goto aJ
}
func Fn3891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bD, c, aL, aq, ar, aM, i, aN, b, aO, g, X, k, aP, as, aQ int32
	var aR, C, bE, bF, at, aS, aT, aU, D, au, n, aV, aW, aX, E, Y int32
	var o, aY, aZ, a0, a1, a2, F, av, Z, G, aw, a3, a4, a5, a6, bG int32
	var H, h, aa, ax, ay, v, l, a7, az, a8, a9, I, bH, aA, ba, bb int32
	var bc, J, aB, p, bd, be, bf, K, ab, q, bg, bh, bi, ac, bj, bk int32
	var L, bl, bm, ad, ae, af, aC, bn, bo, bI, bp, bJ, w, j, aD, aE int32
	var bK, ag, r, bq, aF, bL, bM, br, x, t, bN, bO, ah, bs, aG, s int32
	var bt, aH, bP, bQ, bu, y, u, bR, bv, ai, aj, aI, bw, bx, bS, by int32
	var bT, z, ak, N, aJ, bz, bU, bA, O, bB, aK, bC, d, f, e, al int32
	var am, an, bV, ao, ap, P, Q, A, R, S, T, U, V, B, W int32
	bD = m.G0
	c = bD - 16
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	aM = int32(uint32(ar) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aM)
	i = aL + aq
	if aL == 0 {
		goto B
	}
	aN = l2 + l3<<2
	b = l2
	aO = ar
	g = aq
C:
	if aO&1 != 0 {
		goto D
	}
	N = g + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aJ == 43 {
		goto E
	}
	if 0 <= base.I32_extend8_s(aJ) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
G:
	d = b + 4
	f = 0
	e = N
a:
	if uint32(i) <= uint32(e) {
		al = d
		am = f
		an = e
		goto t
	}
	if uint32(d) < uint32(aN) {
		b = d
		aO = f
		g = e
		goto C
	}
	al = d
	am = f
	an = e
t:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	ao = al
	ap = am
	P = an
	Q = bV
H:
	if P != i {
		goto I
	}
	if Q&65535 == 0 {
		U = ao
		V = ap
		B = P
		W = Q
		goto j
	}
	A = ao
	R = ap
	S = P
	T = Q
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	U = A + 4
	V = R
	B = S
	W = T
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - B
	*(*int32)(unsafe.Add(a, uint32(l4))) = W&65535<<1 | V
	m.G0 = c + 16
	return (U - l2) >> 2
B:
	ao = l2
	ap = ar & 1
	P = aq
	Q = aM
	goto H
x:
	*(*int32)(unsafe.Add(a, uint32(aK))) = -1
	d = aK + 4
	f = 0
	e = bC
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(O))) = -1
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bB)
	al = O + 4
	am = bB
	an = i
	goto t
y:
	O = h
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bA)
	d = b + 4
	f = bA
	e = X
	goto a
D:
	if aN-b < 17 {
		goto J
	}
	X = g + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aP = k - 65
	if uint32(aP&255) < 26 {
		D = aP
		goto b
	}
	if uint32((k-97)&255) <= 25 {
		goto K
	}
	if uint32((k-48)&255) <= 9 {
		goto L
	}
	switch k - 43 {
	case 0:
		D = 62
		goto b
	default:
	case 2:
		C = 252
		goto m
	case 4:
		goto M
	}
	as = 253
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(k))%64)))&base.B2i32(uint32(k) < 64) != 0 {
		C = as
		goto m
	}
	switch k - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		aQ = 1
		goto N
	default:
	}
	aQ = 0
N:
	if k == 0 {
		C = as
		goto m
	}
	if aQ != 0 {
		C = as
		goto m
	}
	if 0 <= base.I32_extend8_s(k) {
		goto O
	}
	aR = -1
P:
	C = aR
m:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if bE != 0 {
		goto Q
	}
	at = b
R:
	aS = 255
	aT = C & aS
	if aT == aS {
		aK = at
		bC = X
		goto x
	}
	if aT == 252 {
		goto S
	}
	aU = g
T:
	d = at
	f = 0
	e = aU
	goto a
J:
	al = b
	am = 1
	an = g
	goto t
b:
	if X == i {
		O = b
		goto l
	}
	au = g + 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aV = n - 65
	if uint32(aV&255) < 26 {
		E = aV
		goto c
	}
	if uint32((n-97)&255) <= 25 {
		goto U
	}
	if uint32((n-48)&255) <= 9 {
		goto V
	}
	switch n - 43 {
	case 0:
		E = 62
		goto c
	default:
	case 2:
		goto n
	case 4:
		goto W
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(n))%64)))&base.B2i32(uint32(n) < 64) != 0 {
		goto u
	}
	switch n - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		aW = 1
		goto X
	default:
	}
	aW = 0
X:
	if 0 <= base.I32_extend8_s(n) {
		goto u
	}
	if aW != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = -1
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aX)
	d = b + 8
	f = aX
	e = au
	goto a
K:
	D = k - 71
	goto b
L:
	D = k + 4
	goto b
M:
	D = 63
	goto b
O:
	aR = -2
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bF)
	at = b + 4
	goto R
S:
	aU = X
	goto T
d:
	av = 255
	Z = F & av
	G = E&av<<4 | D&av<<10 | int32(uint32(Z)>>2)
	aw = G & 64512
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if a3 == 0 {
		goto Y
	}
	a4 = b + 4
	if aw == 56320 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bG)
	H = a4
aa:
	if aw != 56320 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = -1
ac:
	h = H + 4
	aa = 0
z:
	if i == Y {
		goto ad
	}
	v = g + 4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	a7 = l - 65
	if uint32(a7&255) < 26 {
		J = a7
		goto e
	}
	if uint32((l-97)&255) <= 25 {
		goto ae
	}
	if uint32((l-48)&255) <= 9 {
		goto af
	}
	switch l - 43 {
	case 0:
		J = 62
		goto e
	default:
	case 2:
		I = 252
		goto o
	case 4:
		goto ag
	}
	az = 253
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(l))%64)))&base.B2i32(uint32(l) < 64) != 0 {
		I = az
		goto o
	}
	switch l - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		a8 = 1
		goto ah
	default:
	}
	a8 = 0
ah:
	if l == 0 {
		I = az
		goto o
	}
	if a8 != 0 {
		I = az
		goto o
	}
	if 0 <= base.I32_extend8_s(l) {
		goto ai
	}
	a9 = -1
aj:
	I = a9
o:
	if Z&3 != 0 {
		goto A
	}
	if aa&65535 != 0 {
		goto A
	}
	aA = h
ak:
	ba = 255
	bb = I & ba
	if bb == ba {
		aK = aA
		bC = v
		goto x
	}
	if bb == 252 {
		goto al
	}
	bc = Y
am:
	d = aA
	f = 0
	e = bc
	goto a
an:
	F = 63
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	a2 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a2)
	d = b + 4
	f = a2
	e = au
	goto a
c:
	if au == i {
		O = b
		goto l
	}
	Y = g + 3
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aY = o - 65
	if uint32(aY&255) < 26 {
		F = aY
		goto d
	}
	if uint32((o-97)&255) <= 25 {
		goto ao
	}
	if uint32((o-48)&255) <= 9 {
		goto ap
	}
	switch o - 43 {
	case 0:
		F = 62
		goto d
	default:
	case 2:
		goto aq
	case 4:
		goto an
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(o))%64)))&base.B2i32(uint32(o) < 64) != 0 {
		goto n
	}
	switch o - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		aZ = 1
		goto ar
	default:
	}
	aZ = 0
ar:
	if 0 <= base.I32_extend8_s(o) {
		goto n
	}
	if aZ != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = -1
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a0)
	d = b + 8
	f = a0
	e = Y
	goto a
U:
	E = n - 71
	goto c
V:
	E = n + 4
	goto c
W:
	E = 63
	goto c
ao:
	F = o - 71
	goto d
ap:
	F = o + 4
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a1)
	d = b + 4
	f = a1
	e = Y
	goto a
Y:
	H = b
	goto aa
Z:
	a5 = 1023
	*(*int32)(unsafe.Add(a, uint32(b))) = G&a5 | a3&a5<<10 + 65536
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a6)
	h = a4
	aa = a6
	goto z
as:
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	goto ac
ab:
	if aw != 55296 {
		goto as
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(G)
	h = H
	aa = G
	goto z
ad:
	ax = 0
	ay = 1
	if Z&3 != 0 {
		goto at
	}
	if aa&65535 != 0 {
		A = h
		R = ay
		S = i
		T = ax
		goto k
	}
	U = h
	V = ay
	B = i
	W = ax
	goto j
at:
	A = h
	R = ay
	S = i
	T = ax
	goto k
e:
	if v == i {
		goto y
	}
	aB = g + 5
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bd = p - 65
	if uint32(bd&255) < 26 {
		K = bd
		goto f
	}
	if uint32((p-97)&255) <= 25 {
		goto au
	}
	if uint32((p-48)&255) <= 9 {
		goto av
	}
	switch p - 43 {
	case 0:
		K = 62
		goto f
	default:
	case 2:
		goto p
	case 4:
		goto aw
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(p))%64)))&base.B2i32(uint32(p) < 64) != 0 {
		ac = v
		goto q
	}
	switch p - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		be = 1
		goto ax
	default:
	}
	be = 0
ax:
	if 0 <= base.I32_extend8_s(p) {
		ac = v
		goto q
	}
	if be != 0 {
		ac = v
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = -1
	bf = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bf)
	d = h + 8
	f = bf
	e = aB
	goto a
ae:
	J = l - 71
	goto e
af:
	J = l + 4
	goto e
ag:
	J = 63
	goto e
ai:
	a9 = -2
	goto aj
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bH = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bH)
	aA = h + 4
	goto ak
al:
	bc = v
	goto am
g:
	bl = 14
	bm = 255
	ad = L & bm
	ae = (J<<8 | Z<<(uint(bl)%32) | K&bm<<2 | int32(uint32(ad)>>4)) & 65535
	af = c + bl
	aC = ae & 64512
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bn == 0 {
		goto ay
	}
	bo = h + 4
	if aC == 56320 {
		goto az
	}
	bJ = 0
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	w = bo
aA:
	if aC != 56320 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = -1
	j = w + 4
v:
	if ab == i {
		goto aC
	}
	ag = g + 7
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	bq = r - 65
	if uint32(bq&255) < 26 {
		x = bq
		goto h
	}
	if uint32((r-97)&255) <= 25 {
		goto aD
	}
	if uint32((r-48)&255) <= 9 {
		goto aE
	}
	switch r - 43 {
	case 0:
		x = 62
		goto h
	default:
	case 2:
		goto aF
	case 4:
		goto aG
	}
	aF = 253
	bL = Fn3892(m, r)
	a = m.M
	if bL != 0 {
		x = aF
		goto h
	}
	bM = Fn3893(m, r)
	a = m.M
	if r == 0 {
		x = aF
		goto h
	}
	if bM != 0 {
		x = aF
		goto h
	}
	if 0 <= base.I32_extend8_s(r) {
		goto aH
	}
	br = -1
aI:
	x = br
h:
	t = x & 255
r:
	if 252 <= uint32(t) {
		goto aJ
	}
	if ag == i {
		O = j
		goto l
	}
	aG = g + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	bt = s - 65
	if uint32(bt&255) < 26 {
		y = bt
		goto i
	}
	if uint32((s-97)&255) <= 25 {
		goto aK
	}
	if uint32((s-48)&255) <= 9 {
		goto aL
	}
	switch s - 43 {
	case 0:
		y = 62
		goto i
	default:
	case 2:
		goto aM
	case 4:
		goto aN
	}
	aH = 253
	bP = Fn3892(m, s)
	a = m.M
	if bP != 0 {
		y = aH
		goto i
	}
	bQ = Fn3893(m, s)
	a = m.M
	if s == 0 {
		y = aH
		goto i
	}
	if bQ != 0 {
		y = aH
		goto i
	}
	if 0 <= base.I32_extend8_s(s) {
		goto aO
	}
	bu = -1
aP:
	y = bu
i:
	u = y & 255
s:
	if 252 <= uint32(u) {
		goto aQ
	}
	ai = (t<<6 | ad<<12 | u) & 65535
	aj = c + 14
	aI = ai & 64512
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bw == 0 {
		goto aR
	}
	bx = j + 4
	if aI == 56320 {
		goto aS
	}
	bT = 0
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	z = bx
aT:
	if aI != 56320 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	ak = z + 4
w:
	d = ak
	f = 1
	e = aG
	goto a
aV:
	L = 63
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bk)
	d = h + 4
	f = bk
	e = aB
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bj)
	d = h + 4
	f = bj
	e = ac
	goto a
f:
	if i == aB {
		goto y
	}
	ab = g + 6
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	bg = q - 65
	if uint32(bg&255) < 26 {
		L = bg
		goto g
	}
	if uint32((q-97)&255) <= 25 {
		goto aW
	}
	if uint32((q-48)&255) <= 9 {
		goto aX
	}
	switch q - 43 {
	case 0:
		L = 62
		goto g
	default:
	case 2:
		ac = ab
		goto q
	case 4:
		goto aV
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(q))%64)))&base.B2i32(uint32(q) < 64) != 0 {
		goto p
	}
	switch q - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		bh = 1
		goto aY
	default:
	}
	bh = 0
aY:
	if 0 <= base.I32_extend8_s(q) {
		goto p
	}
	if bh != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = -1
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bi)
	d = h + 8
	f = bi
	e = ab
	goto a
au:
	K = p - 71
	goto f
av:
	K = p + 4
	goto f
aw:
	K = 63
	goto f
aW:
	L = q - 71
	goto g
aX:
	L = q + 4
	goto g
ay:
	w = h
	goto aA
az:
	bI = 0
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bI)
	bp = 1023
	*(*int32)(unsafe.Add(a, uint32(h))) = ae&bp | bn&bp<<10 + 65536
	j = bo
	goto v
aZ:
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	j = w + 4
	goto v
aB:
	if aC != 55296 {
		goto aZ
	}
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(ae)
	j = w
	goto v
aC:
	aD = 0
	aE = 1
	if ad&15 != 0 {
		goto a0
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if bK != 0 {
		A = j
		R = aE
		S = i
		T = aD
		goto k
	}
	U = j
	V = aE
	B = i
	W = aD
	goto j
a0:
	A = j
	R = aE
	S = i
	T = aD
	goto k
aD:
	t = (r - 71) & 255
	goto r
aE:
	t = (r + 4) & 255
	goto r
aF:
	t = 252
	goto r
aG:
	t = 63
	goto r
aH:
	br = -2
	goto aI
aJ:
	if ad&15 == 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bO)
	ah = j + 4
a3:
	if t == 255 {
		goto a4
	}
	if t == 252 {
		goto a5
	}
	bs = ab
a6:
	d = ah
	f = 0
	e = bs
	goto a
a1:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if bN == 0 {
		ah = j
		goto a3
	}
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(ah))) = -1
	d = ah + 4
	f = 0
	e = ag
	goto a
a5:
	bs = ag
	goto a6
aK:
	u = (s - 71) & 255
	goto s
aL:
	u = (s + 4) & 255
	goto s
aM:
	u = 252
	goto s
aN:
	u = 63
	goto s
aO:
	bu = -2
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	bR = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bR)
	if u == 255 {
		goto a7
	}
	if u == 252 {
		goto a8
	}
	bv = ag
a9:
	d = j + 4
	f = 0
	e = bv
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	d = j + 8
	f = 0
	e = aG
	goto a
a8:
	bv = aG
	goto a9
aR:
	z = j
	goto aT
aS:
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bS)
	by = 1023
	*(*int32)(unsafe.Add(a, uint32(j))) = ai&by | bw&by<<10 + 65536
	ak = bx
	goto w
ba:
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	ak = z + 4
	goto w
aU:
	if aI != 55296 {
		goto ba
	}
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(ai)
	ak = z
	goto w
E:
	bz = 0
	if uint32(i) <= uint32(N) {
		d = b
		f = bz
		e = N
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bU == 45 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 43
		d = b + 4
		f = bz
		e = g + 2
		goto a
	}
	d = b
	f = 1
	e = N
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	goto G
I:
	U = ao
	V = ap
	B = P
	W = Q
	goto j
}
func Fn4157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, b, aB, aC, aD, aE, i, aF, l, n, aG, o, p, q, C, D int32
	var E, r, F, s, aH, aI, aJ, aK, aL, aM, G, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, H, bi, bj, bk, bl, I int32
	var bm, bn, J, bo, bp, K, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, L, N, b0, b1, b2, O int32
	var b3, b4, b5, b6, t, b7, b8, P, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, Q, R, co, cp, cq, cr, S, T, cs int32
	var j, U, ct, cu, cv, cw, V, W, cx, X, cy, Y, Z, cz, cA, cB int32
	var cC, aa, ab, cD, e, ac, cE, cF, ad, cG, cH, ae, af, cI, cJ, ag int32
	var u, cK, cL, ah, ai, v, cM, cN, aj, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, ak, cW, w, x, cX, al, f, cY, d, cZ, c0, k, c1, g, h int32
	var c2, am, c3, an, c4, c5, c6, c7, c8, ao, c9, y, da, z, db, ap int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aq, do, A, ar int32
	var dp, B, c, dq, dr, ds, dt, as, at, au, av, aw, du, dv, dw, dx int32
	var dy, dz int32
	var ax, ay float64
	var az int64
	_ = dm
	aA = m.G0
	b = aA - 80
	m.G0 = b
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	aD = Fn9565(m, aC, 8990918, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	if i == 0 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aF == 0 {
		goto c
	}
	l = Fn28022(m, i)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	if n == 0 {
		goto d
	}
	aG = Fn28022(m, n)
	a = m.M
	if uint32(aG) < uint32(l) {
		goto d
	}
	o = 0
	if l == o {
		s = o
		goto e
	}
	p = n
	q = i
	C = l
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D == E {
		goto i
	}
	s = D - E
e:
	if s == 0 {
		goto c
	}
d:
	Fn11872(m, 2, 8776255, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
a:
	return
c:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if aI == 0 {
		goto j
	}
	aJ = Fn11261(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	Fn9579(m, l1, 8929684, 15, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	if G != 0 {
		goto k
	}
l:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if aO == 1 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	Fn9579(m, l1, 8710987, 10, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[25]))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+81)))
	Fn9579(m, l1, 8764718, 15, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[25]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+89)))
	Fn9579(m, l1, 8510376, 19, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn11261(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	a1 = *(*int32)(unsafe.Add(a, _consts[26]))
	a2 = *(*int32)(unsafe.Add(a, _consts[24]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a4 = *(*int32)(unsafe.Add(a, _consts[24]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn9577(m, b+48, 8397072, 11, a1-(a3+a5))
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[24]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	Fn9577(m, b+48, 8397046, 11, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[24]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn9577(m, b+48, 8397058, 13, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[24]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn9580(m, b+48, 8848018, 25, base.F64_mul(base.F64_div(base.F64_convert_i32_u(be), base.F64_convert_i32_s(bf)), float64(100)))
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn9584(m, l1, 8848081, 12, b+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if bi == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)+136))
	if bj == 0 {
		goto f
	}
	bk = Fn11261(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	bm = *(*int32)(unsafe.Add(a, uint32(I)+136))
	Fn9577(m, b - -64, 8773538, 11, bm-I-144)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	bo = *(*int32)(unsafe.Add(a, uint32(J)+132))
	Fn9577(m, b - -64, 8397072, 11, bo-J-144)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	bq = *(*int32)(unsafe.Add(a, uint32(K)+136))
	br = *(*int32)(unsafe.Add(a, uint32(K)+132))
	Fn9577(m, b - -64, 8397046, 11, bq-br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[25]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+124))
	Fn9577(m, b - -64, 8536077, 17, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9584(m, l1, 8848111, 22, b - -64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
f:
	bx = Fn11261(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bx
	bz = *(*int32)(unsafe.Add(a, _consts[25]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+40))
	Fn9577(m, b+32, 8502038, 18, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[25]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+32))
	Fn9577(m, b+32, 8496490, 15, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[25]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+36))
	Fn9577(m, b+32, 8496474, 15, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[25]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	Fn9577(m, b+32, 8507447, 4, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[25]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+56))
	Fn9577(m, b+32, 8820498, 10, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+64))
	Fn9577(m, b+32, 8820491, 17, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[25]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	Fn9577(m, b+32, 8501751, 12, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[25]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	Fn9577(m, b+32, 8501780, 13, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, _consts[25]))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	Fn9577(m, b+32, 8501764, 15, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b0 = *(*int32)(unsafe.Add(a, _consts[24]))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+16)))
	if b1 != 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = N - b2
o:
	Fn9577(m, b+32, 8543674, 6, O)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	Fn9577(m, b+32, 8543651, 16, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	P = b7 + b8
	if P != 0 {
		goto p
	}
	Fn9580(m, b+32, 8634900, 20, float64(0))
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ay = float64(0)
q:
	Fn9580(m, b+32, 8790335, 16, ay)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn9584(m, l1, 8554576, 18, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[25]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+92))
	if ch != 0 {
		goto r
	}
s:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if cQ != 1 {
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cR != 1 {
		goto b
	}
	cS = Fn4250(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto b
	}
	cU = Fn11261(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cU
	ak = *(*int32)(unsafe.Add(a, _consts[25]))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if cW != 0 {
		goto t
	}
u:
	B = m.G0
	c = B + -64
	m.G0 = c
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if dq != 0 {
		goto g
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B + -32
	dr = *(*int32)(unsafe.Add(a, _consts[28]))
	ds = Fn12031(m, dr, 8, B+-48)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds != -1 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	at = *(*int32)(unsafe.Add(a, _consts[30]))
	if at == 0 {
		goto v
	}
	av = at
w:
	if uint32(as) <= 76 {
		goto x
	}
	aw = 0
y:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[31]))))
	dv = *(*int32)(unsafe.Add(a, uint32(av)+20))
	dw = Fn27883(m, du+24459168, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	dx = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dx
	Fn4144(m, 4, 9243409, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
g:
	m.G0 = c - -64
	Fn9584(m, l1, 8502064, 7, b+16)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto b
i:
	r = 1
	F = C - r
	if F != 0 {
		p = p + r
		q = q + r
		C = F
		goto h
	}
	s = o
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	Fn9582(m, l1, 8843948, 10, G)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto l
m:
	Fn9579(m, l1, 8401940, 15, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
n:
	O = N
	goto o
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ax = base.F64_convert_i32_s(P)
	Fn9580(m, b+32, 8634900, 20, base.F64_mul(base.F64_div(base.F64_convert_i32_u(b9), ax), float64(100)))
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[25]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ay = base.F64_mul(base.F64_div(base.F64_convert_i32_u(cc), ax), float64(100))
	goto q
r:
	ci = Fn11261(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ci
	ck = *(*int32)(unsafe.Add(a, _consts[25]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+308))
	Fn9577(m, b+32, 8647031, 18, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[25]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	co = *(*int32)(unsafe.Add(a, uint32(R)+184))
	if co != 0 {
		goto z
	}
	Y = Q
	Z = R
A:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+228))
	if cz != 0 {
		goto B
	}
	ag = Y
C:
	u = *(*int32)(unsafe.Add(a, uint32(ag)+96))
	if u != 0 {
		goto D
	}
E:
	Fn9584(m, l1, 8554595, 18, b+32)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto s
z:
	cp = Fn11261(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	cr = *(*int32)(unsafe.Add(a, _consts[25]))
	S = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	T = *(*int32)(unsafe.Add(a, uint32(S)+180))
	if T != 0 {
		goto F
	}
G:
	Fn9584(m, b+32, 8525255, 9, b+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[25]))
	cy = *(*int32)(unsafe.Add(a, uint32(X)+92))
	Y = X
	Z = cy
	goto A
F:
	cs = *(*int32)(unsafe.Add(a, uint32(S)+176))
	j = cs
	U = T * 24
H:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if ct != 0 {
		goto I
	}
J:
	V = 24
	W = U - V
	if W != 0 {
		j = j + V
		U = W
		goto H
	}
	goto G
I:
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	Fn9596(m, b+16, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto J
B:
	cA = Fn11261(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA
	cC = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = *(*int32)(unsafe.Add(a, uint32(cC)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+224))
	if ab != 0 {
		goto K
	}
L:
	Fn9584(m, b+32, 8544180, 7, b+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = cJ
	goto C
K:
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+220))
	e = cD
	ac = ab * 24
M:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	switch cE {
	case 0:
		goto N
	default:
	case 14:
		goto O
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = cF + 4
P:
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	Fn9596(m, b+16, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
N:
	ae = 24
	af = ac - ae
	if af != 0 {
		e = e + ae
		ac = af
		goto M
	}
	goto L
O:
	ad = e + 20
	goto P
D:
	cK = Fn11261(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah != 0 {
		goto Q
	}
R:
	Fn9584(m, b+32, 8502064, 7, b+16)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto E
Q:
	ai = ah
	v = u + 4
S:
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn9596(m, b+16, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if aj != 0 {
		ai = aj
		v = v + 4
		goto S
	}
	goto R
t:
	w = ak
	x = 0
T:
	cX = *(*int32)(unsafe.Add(a, uint32(w)+24))
	al = *(*int32)(unsafe.Add(a, uint32(cX+x<<2)))
	if al != 0 {
		goto U
	}
	A = w
V:
	ar = x + 1
	dp = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if uint32(ar) < uint32(dp) {
		w = A
		x = ar
		goto T
	}
	goto u
U:
	f = al
W:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cY == 0 {
		goto X
	}
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aq != 0 {
		f = aq
		goto W
	}
	do = *(*int32)(unsafe.Add(a, _consts[25]))
	A = do
	goto V
X:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cZ = Fn11261(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if c1&64 != 0 {
		goto Z
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = Fn9490(m, g&-8+24)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	am = h + 16
	if g != 0 {
		goto aa
	}
ab:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g+am))) = uint8(c3)
	an = h
ac:
	Fn9581(m, b - -64, 8738691, 9, an)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+304))
	Fn9577(m, b - -64, 8507447, 4, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+308))
	Fn9577(m, b - -64, 8647031, 18, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ao = d + 296
	c9 = Fn27853(m, ao, 25712092)
	a = m.M
	y = Fn27847(m, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	z = Fn28022(m, y)
	a = m.M
	if z != 0 {
		goto ad
	}
	ap = 0
ae:
	Fn9583(m, b - -64, 8914505, 9, y, ap)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn9577(m, b - -64, 8627881, 19, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if df == 1 {
		goto af
	}
ag:
	di = *(*int32)(unsafe.Add(a, uint32(d)+312))
	Fn9577(m, b - -64, 8793503, 10, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dm = Fn11293(m, dk, dl, b - -64)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto Y
Z:
	an = k
	goto ac
aa:
	base.MemoryCopy(m, am, k+16, g)
	goto ab
ad:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(y+z-1))))
	ap = z - base.B2i32(db == 10)
	goto ae
af:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+256))
	Fn9577(m, b - -64, 8628037, 9, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ag
v:
	au = 25711880
	*(*int32)(unsafe.Add(a, _consts[30])) = au
	av = au
	goto w
x:
	aw = as
	goto y
}
func Fn6351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, bg, bh, ah, bi, bj, ai, bk, bl, b, k, aj, bm, G, bn, bo int32
	var bp, bq, w, br, ak, al, d, am, bs, l, H, I, J, an, ao, ap int32
	var K, aq, L, bt, bu, bv, p, bw, ar, bx, as, by, N, O, P, at int32
	var au, av, Q, aw, R, x, q, bz, bA, ax, bB, ay, az, n, bC, bD int32
	var aA, bE, aB, aC, bF, bG, y, bH, bI, bJ, aD, bK, aE, aF, aG, bL int32
	var bM, bN, aH, bO, bP, aI, bQ, bR, bS, aJ, i, aK, bT, bU, S, T int32
	var bV, aL, U, aM, z, A, bW, aN, bX, bY, aO, V, aP, W, f, bZ int32
	var b0, aQ, aR, aS, b1, X, aT, b2, B, b3, b4, b5, aU, b6, b7, b8 int32
	var aV, j, aW, b9, ca, Y, Z, cb, aX, aa, aY, C, D, cc, aZ, cd int32
	var ce, a0, ab, a1, ac, g, cf, cg, a2, a3, a4, ch, ad, a5, ci, E int32
	var cj, ck, cl, cm, r, ae, cn, co, a6, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, F, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, h, cM, cN, cO, cP, cQ, cR, cS, cT, cU, s, cV, cW, cX, cY int32
	var cZ, c0, c1, a7, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var a8, de, a9, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, t, dt, o, du, ba, dv, dw, dx, dy, af, dz, dA, dB, dC, dD int32
	var dE, dF, bb, u, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, v, dT, dU, bc, dV, dW, e, dX, dY, dZ, d0, d1, bd, d2, c int32
	var d3, be, d4 int32
	var d5, d6, bf, d7, d8 int64
	var d9 float64
	_, _, _, _, _, _, _, _ = bC, bI, bT, b9, cV, cZ, dA, dC
	ag = 0
	bg = m.G0
	m.G0 = bg - 32
	bh = m.G0
	if bh < ag {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, _consts[33]))
	if ah != 0 {
		goto z
	}
	ai = ag
A:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if bk != 1 {
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bl&1 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[36]))
	switch l0 {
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
	default:
	}
	if b == 0 {
		goto c
	}
	c = b
b:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if d3 != 0 {
		be = -1
		goto H
	}
c:
	be = ai
H:
	d4 = m.G0
	m.G0 = d4 + 32
	return be
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		ai = bi
		goto A
	}
a:
	return 0
G:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dl == 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dm == 0 {
		goto h
	}
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if dn == 1 {
		goto I
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dF == 0 {
		goto i
	}
	bb = b + 48
	u = *(*int32)(unsafe.Add(a, uint32(bb)))
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(dG) < 2 {
		goto j
	}
	dH = Fn11286(m, u)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dJ&64 != 0 {
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dK - 1
j:
	Fn9579(m, bb, 8818296, 4, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	Fn6364(m, b, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
i:
	Fn6309(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
h:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dQ != 0 {
		goto J
	}
K:
	Fn11805(m, b)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn9443(m, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
	e = Fn9465(m)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 5642809480346686303
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	Fn10056(m, e)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d0&64 != 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto c
F:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dc == 0 {
		c = b
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dd == 0 {
		c = b
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a8 != 0 {
		goto N
	}
O:
	a9 = b + 88
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9577(m, a9, 8592962, 5, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn9579(m, a9, 8818296, 4, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	Fn6364(m, b, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	c = b
	goto b
E:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c4 == 0 {
		c = b
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c5 == 0 {
		c = b
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7 + c8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	Fn6364(m, b, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	c = b
	goto b
D:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ck == 0 {
		c = b
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cl == 0 {
		c = b
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if cm == 0 {
		goto P
	}
Q:
	cK = Fn11261(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	h = b + 88
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9582(m, h, 8825398, 10, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	Fn9582(m, h, 8827883, 4, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn9578(m, h, 8825092, 8)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn9577(m, h, 8592962, 5, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn9579(m, h, 8818296, 4, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = m.G0
	s = cU - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	bf = 1000000000
	cV = Fn27780(m, 0, bf, s+8)
	a = m.M
	d7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	d8 = base.I64_div_u_s(d7, bf)
	m.G0 = s + 16
	Fn9577(m, h, 8820498, 10, base.I32_wrap_i64(d8))
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn9577(m, h, 8915251, 15, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cZ = Fn11308(m, cY, h)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = Fn11258(m, c1, 8915251, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = c2
	Fn6364(m, b, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c = b
	goto b
C:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bp != 0 {
		goto R
	}
S:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 0 {
		c = b
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if br == 0 {
		c = b
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak != 0 {
		goto T
	}
	al = l1 + 12
U:
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if d == 0 {
		c = b
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	bs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	l = Fn28022(m, w)
	a = m.M
	if bs != l {
		goto k
	}
	H = 0
	if l == H {
		L = H
		goto l
	}
	I = am + 16
	J = w
	an = l
V:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ao == ap {
		goto W
	}
	L = ao - ap
l:
	if L != 0 {
		goto k
	}
	Fn11805(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	p = Fn9490(m, d&-8+24)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ar = p + 16
	if d != 0 {
		goto X
	}
Y:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+d))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = b
	goto b
B:
	k = 0
	*(*uint16)(unsafe.Add(a, _consts[39])) = uint16(k)
	*(*int32)(unsafe.Add(a, _consts[40])) = k
	*(*uint16)(unsafe.Add(a, _consts[41])) = uint16(k)
	*(*int64)(unsafe.Add(a, _consts[42])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[43])) = k
	aj = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(aj)
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(k)
	*(*int32)(unsafe.Add(a, _consts[46])) = k
	*(*int64)(unsafe.Add(a, _consts[47])) = 0
	bm = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[49])) = bm
	G = Fn9498(m, aj, 104)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = G
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = bo
	c = G
	goto b
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bq != 0 {
		c = b
		goto b
	}
	goto S
T:
	al = ak
	goto U
k:
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	by = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if by != l {
		c = b
		goto b
	}
	N = 0
	if l == N {
		R = N
		goto m
	}
	O = as + 16
	P = w
	at = l
Z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if au == av {
		goto aa
	}
	R = au - av
m:
	if R != 0 {
		c = b
		goto b
	}
	x = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 0 {
		goto ab
	}
ac:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[51]))
	n = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bC = Fn11745(m, x, n, ay)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if n != 0 {
		goto ad
	}
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = n
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	y = n + d
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bH) <= uint32(y) {
		goto af
	}
	aE = n
	aF = aC
ag:
	if d != 0 {
		goto ah
	}
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = y
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+y)+16)) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	aH = 1
	bO = bM & (bN ^ aH)
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bP != aH {
		goto d
	}
	aI = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[bQ].(func(*base.Module, int32, int32, int32))(m, 2, aI, aI)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bS == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[57]))
	i = *(*int32)(unsafe.Add(a, _consts[38]))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aK == 0 {
		goto aj
	}
	S = aK
ak:
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(T+(bV|S)<<2)))
	if aL == -1 {
		goto al
	}
	U = aL + T
	aM = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aM == i {
		W = U
		goto n
	}
	z = U
	A = aM
am:
	bW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bW != S {
		goto f
	}
	if A == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aN != bX {
		goto f
	}
	bY = Fn28009(m, A+16, i+16, aN)
	a = m.M
	if bY == 0 {
		W = z
		goto n
	}
f:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aO == -1 {
		goto an
	}
	V = aO + T
	aP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aP != i {
		z = V
		A = aP
		goto am
	}
	W = V
n:
	f = W
o:
	if f == 0 {
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bZ != 6 {
		goto d
	}
	Fn11805(m, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aQ&65280 == 0 {
		B = f
		goto p
	}
	if aQ&255 == 10 {
		goto ao
	}
	X = f
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b2 + 1
	B = X
p:
	d5 = *(*int64)(unsafe.Add(a, uint32(B)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(b))) = d5
aq:
	c = b
	goto b
W:
	K = 1
	aq = an - K
	if aq != 0 {
		I = I + K
		J = J + K
		an = aq
		goto V
	}
	L = H
	goto l
X:
	base.MemoryCopy(m, ar, bv, d)
	goto Y
aa:
	Q = 1
	aw = at - Q
	if aw != 0 {
		O = O + Q
		P = P + Q
		at = aw
		goto Z
	}
	R = N
	goto m
ab:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bz&64 != 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = bA - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto q
	}
	Fn9443(m, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = 16
	base.MemoryCopy(m, aA+bE+aB, az+aB, n)
	goto ae
af:
	bI = Fn11745(m, x, y, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = bK
	aF = aD
	goto ag
ah:
	base.MemoryCopy(m, aE+aF+16, bG, d)
	goto ai
d:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if b5 != 0 {
		goto e
	}
	aU = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[b6].(func(*base.Module, int32, int32, int32))(m, 1, aU, aU)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if b8 == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[59]))
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aW == 0 {
		goto ar
	}
	Y = aW
as:
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(Z+(cb|Y)<<2)))
	if aX == -1 {
		goto at
	}
	aa = aX + Z
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aY == j {
		ac = aa
		goto r
	}
	C = aa
	D = aY
au:
	cc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cc != Y {
		goto g
	}
	if D == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aZ != cd {
		goto g
	}
	ce = Fn28009(m, D+16, j+16, aZ)
	a = m.M
	if ce == 0 {
		ac = C
		goto r
	}
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a0 == -1 {
		goto av
	}
	ab = a0 + Z
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if a1 != j {
		C = ab
		D = a1
		goto au
	}
	ac = ab
r:
	g = ac
s:
	if g == 0 {
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cf != 6 {
		goto e
	}
	Fn11805(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a2&65280 == 0 {
		E = g
		goto t
	}
	if a2&255 == 10 {
		goto aw
	}
	ad = g
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ci = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ci + 1
	E = ad
t:
	d6 = *(*int64)(unsafe.Add(a, uint32(E)))
	cj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(b))) = d6
e:
	goto aq
aj:
	bT = Fn11774(m, i)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = bU
	goto ak
al:
	f = 0
	goto o
an:
	f = 0
	goto o
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = aR + 8
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	if b1 == 0 {
		B = aS
		goto p
	}
	X = aS
	goto ap
ar:
	b9 = Fn11774(m, j)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = ca
	goto as
at:
	g = 0
	goto s
av:
	g = 0
	goto s
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = a3 + 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+17)))
	if ch == 0 {
		E = a4
		goto t
	}
	ad = a4
	goto ax
P:
	r = b + 48
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	if ae < 0 {
		goto ay
	}
	a6 = ae
az:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	cp = Fn11261(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	cr = Fn11261(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	d9 = Fn9109(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn9577(m, r, 8820498, 10, base.I32_trunc_sat_f64_s(d9))
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9577(m, r, 8736034, 14, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9577(m, r, 8915251, 15, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn9579(m, r, 8818296, 4, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn9584(m, r, 8548079, 5, b - -64)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cC = Fn11258(m, cB, 8915251, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	Fn6355(m, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cE&64 == 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[40])) = F
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if cG == 1 {
		goto aC
	}
aD:
	cJ = 0
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(cJ)
	goto Q
ay:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	co = base.I32_div_u_s(0-ae*cn, int32(100))
	a6 = co
	goto az
aA:
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cF + 1
	goto aB
aC:
	cH = 0
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(cH)
	cI = 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(cI)
	goto aD
N:
	Fn9582(m, b+88, 8825092, 8, a8)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto O
I:
	do = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(do)
	dp = Fn6323(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == -1 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, _consts[62]))
	if dr != 2 {
		goto u
	}
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ds != 10 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if dt != 7 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)+8))
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(du) < 2 {
		goto aE
	}
	ba = Fn11286(m, o)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ba
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dw&64 != 0 {
		af = ba
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = dx - 1
	dy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = dy
w:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dA = Fn11316(m, af, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
v:
	dC = Fn6326(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
u:
	dE = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(dE)
	goto i
aE:
	af = o
	goto w
J:
	Fn11805(m, b+48)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto K
L:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dT&64 != 0 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = dU - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto x
	}
	Fn9443(m, v)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto M
}
func Fn8031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, aP, b, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, O, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, c, x, bj, bk, bl, bm, y, P, bn, bo, bp, bq, br, bs, bt int32
	var Q, z, bu, R, S, h, s, bv, bw, bx, p, T, U, V, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, W, A, bM, X int32
	var bN, bO, bP, bQ, bR, bS, k, Y, bT, bU, i, Z, aa, bV, bW, d int32
	var bX, ab, bY, bZ, e, b0, B, ac, ad, C, ae, af, D, b1, ag, b2 int32
	var b3, ah, E, b4, b5, b6, b7, b8, b9, ai, ca, aj, t, cb, g, ak int32
	var al, u, cc, cd, ce, q, am, an, ao, cf, f, l, cg, j, F, ap int32
	var ch, ci, aq, ar, G, cj, ck, cl, as, cm, r, at, cn, co, au, av int32
	var cp, v, cq, cr, aw, ax, ay, cs, w, az, ct, aA, cu, aB, aC, aD int32
	var H, I, cv, n, cw, aE, J, aF, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, K, aG, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, o int32
	var cS, cT, cU, aH, cV, aI, cW, cX, aJ, cY, cZ, aK, c0, c1, c2, c3 int32
	var c4, c5, aL, c6, c7, c8, c9, da, db, dc, dd, de, aM, df, dg, L int32
	var aN, dh, di, aO, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw int32
	var dx float64
	var dy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aT, aV, aX, a0, a3, a7, ba, bf, bh, bj, bq, bs, bA, bC, bE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bH, bJ, bP, bR, bV, b6, cy, cA, cC, cE, cH, cJ, cM, cP, cT, c2
	_, _, _, _, _, _, _ = c7, c9, dj, dn, dr, dt, dv
	N = 0
	aP = m.G0
	b = aP - 432
	m.G0 = b
	if 2 <= l1 {
		goto q
	}
r:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aS - 1 {
	case 0:
		goto s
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
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	default:
	}
	dv = Fn8990(m, 9339570, 10)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
b:
	m.G0 = b + 432
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l1 - 1
	aQ = Fn8926(m, 8990494, b+416)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto r
	}
a:
	return
B:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dm
	dn = Fn8926(m, 9302045, b+400)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8031(m, dp+8, l1+2)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if 2 <= l1 {
		goto C
	}
h:
	dt = Fn8990(m, 9301560, 2)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
A:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	aM = Fn11333(m, 25642860, de)
	a = m.M
	if aM == 0 {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(aM)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	L = dg
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = di
	if L != 0 {
		goto F
	}
	aO = 8641338
G:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dh
	dj = Fn8926(m, 9345121, b+368)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
z:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+19)))
	if bT&64 != 0 {
		goto H
	}
	i = 0
I:
	if i != 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aa&32 == 0 {
		goto K
	}
L:
	bV = Fn8990(m, 9344942, 12)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 == 0 {
		goto M
	}
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bm&4 != 0 {
		goto O
	}
	y = 9357320
P:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bn != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	bs = Fn8926(m, 9301715, b+128)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
R:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != 0 {
		goto S
	}
T:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&64 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A & -97
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	X = bM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X == 0 {
		goto U
	}
	if A&-1008 != 0 {
		goto e
	}
	Fn11215(m, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
e:
	if 2 <= l1 {
		goto V
	}
W:
	bR = Fn8990(m, 9301560, 2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = Fn8926(m, 9287893, b+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ba = Fn8990(m, O+16, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bc != 0 {
		goto X
	}
	bh = Fn8990(m, 9325174, 11)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
w:
	dx = *(*float64)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = dx
	a3 = Fn8926(m, 9346246, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = Fn8926(m, 9346026, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
s:
	aX = Fn8990(m, 9328934, 5)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
u:
	aV = Fn8990(m, 9345711, 11)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
t:
	aT = Fn8990(m, 9345725, 12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
X:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	bf = Fn8926(m, 9345161, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
M:
	if x&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = x | 32
		bl = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
		goto N
	}
	bj = Fn8990(m, 9344942, 12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
O:
	y = 9294801
	goto P
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp - 1
	bq = Fn8926(m, 9301563, b+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto R
S:
	z = l1 + 1
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = 0
	S = Q
	h = bu
	s = N
Y:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv&4 != 0 {
		goto Z
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = bw
	T = s
	U = bx
	V = h + 24
aa:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if by == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(b) <= uint32(bz) {
		goto ab
	}
	if p == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	bE = Fn8926(m, 9284452, b+96)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bH = Fn8990(m, p+16, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn8926(m, 9337577, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
ad:
	Fn8031(m, h, l1+2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
i:
	W = S - 1
	if W != 0 {
		R = p
		S = W
		h = V
		s = T
		goto Y
	}
	goto T
Z:
	p = R
	T = s + 1
	U = s
	V = h + 16
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	bA = Fn8926(m, 8630241, b+112)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	bC = Fn8926(m, 9337566, b+80)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto ad
U:
	Fn11804(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 - 1
	bP = Fn8926(m, 8990494, b - -64)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto W
j:
	d = Fn11596(m, l0, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+68))
	e = m.T0[bZ].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if 1073741824 <= uint32(ac) {
		goto ae
	}
	C = 9357320
af:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if d != 0 {
		goto ag
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b+192))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	c2 = Fn8926(m, 9301590, b+176)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if c4&64 != 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto d
	}
	Fn9443(m, e)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
d:
	if 2 <= l1 {
		goto ah
	}
ai:
	c9 = Fn8990(m, 9301560, 2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if i != 0 {
		goto aj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dc & -33
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aa | 32
	goto j
H:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	i = k + bU<<4 + 44
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z&32 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z | 32
	goto j
ae:
	if ac&1073741824 != 0 {
		goto ak
	}
	ad = 9292332
al:
	C = ad
	goto af
ak:
	ad = 9291735
	goto al
ag:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af&32 != 0 {
		goto am
	}
	ag = 25638224
	if ag == d {
		goto an
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = b3
ao:
	E = ah
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b+352))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e
	b6 = Fn8926(m, 9301590, b+336)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b8&64 != 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto l
	}
	Fn9443(m, e)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aj != 0 {
		goto ap
	}
aq:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cY&64 != 0 {
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto d
	}
	Fn11322(m, d)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto d
am:
	D = Fn11280(m, d)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D != b1 {
		ah = D
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af & -33
	E = D
	goto k
an:
	b2 = Fn11280(m, ag)
	a = m.M
	E = b2
	goto k
ap:
	t = l1 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = cb
	ak = 0
	al = aj
	u = N
ar:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cc&4 != 0 {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = cd
	am = ce
	an = u
	ao = g + 24
at:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch cf {
	case 0:
		goto c
	default:
		n = g
	case 12:
		goto au
	}
f:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if cw == 0 {
		goto c
	}
	aE = n
	J = 0
	aF = n + 8
av:
	cx = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(b) <= uint32(cx) {
		goto aw
	}
	if q == 0 {
		goto ax
	}
	cC = Fn9858(m, q, b+424, b+428, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = t
	cE = Fn8926(m, 9007784, b+304)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if K != 0 {
		goto ay
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = Fn8926(m, 9283532, b+256)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
m:
	cO = *(*int32)(unsafe.Add(a, _consts[66]))
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, 9337578, 4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
az:
	if J == 0 {
		goto n
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cR != 0 {
		goto n
	}
	dy = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	o = Fn9856(m, b+232)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t
	cT = Fn8926(m, 9346088, b+208)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aH&64 != 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = cV - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto c
	}
	if aH&128 != 0 {
		goto aA
	}
	Fn9443(m, o)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
c:
	aJ = al - 1
	if aJ != 0 {
		g = ao
		ak = q
		al = aJ
		u = an
		goto ar
	}
	goto aq
as:
	q = ak
	am = u
	an = u + 1
	ao = g + 16
	goto at
au:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		n = f
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if cg&64 != 0 {
		goto aB
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+184))
	aw = *(*int32)(unsafe.Add(a, uint32(cr+(f-l-32)>>2)))
	if aw != 0 {
		I = aw
		goto aC
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+108))
	if ay != 0 {
		goto aD
	}
aE:
	aD = 0
aF:
	H = aD
aG:
	if H == 0 {
		n = f
		goto f
	}
	I = H
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if cv&33554431 == 0 {
		n = f
		goto f
	}
	aE = f
	J = I
	aF = f + 8
	goto av
aB:
	j = l
aH:
	F = (f - j - 32) >> 4
	if F < 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if ch <= F {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ap)+184))
	aq = *(*int32)(unsafe.Add(a, uint32(ci+F<<2)))
	if aq == 0 {
		av = j
		goto p
	}
	v = aq
g:
	H = v
	goto aG
p:
	cp = Fn11601(m, av, f)
	a = m.M
	v = cp
	goto g
aI:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+184))
	au = *(*int32)(unsafe.Add(a, uint32(co+(f-r-32)>>2)))
	if au != 0 {
		v = au
		goto g
	}
	av = r
	goto p
o:
	ar = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if G < ar {
		v = ar
		goto g
	}
	if 1073741824 <= uint32(G) {
		goto aJ
	}
	r = j
	at = G
aK:
	if at&1073741824 != 0 {
		j = r
		goto aH
	}
	goto aI
aJ:
	cj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ck = Fn11333(m, 25638692, cj)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	as = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(as)+12))
	r = as
	at = cm
	goto aK
aD:
	cs = *(*int32)(unsafe.Add(a, uint32(ax)+104))
	w = cs
	az = ay * 24
aL:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if ct != 0 {
		goto aM
	}
aN:
	aB = 24
	aC = az - aB
	if aC != 0 {
		w = w + aB
		az = aC
		goto aL
	}
	goto aE
aM:
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cu == f-l {
		aD = aA
		goto aF
	}
	goto aN
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t
	cy = Fn8926(m, 8630241, b+320)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = t
	cA = Fn8926(m, 9337566, b+240)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto az
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cG == 42 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aG
	cJ = Fn8926(m, 8788638, b+288)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto m
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aG
	cH = Fn8926(m, 8907107, b+272)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto m
n:
	Fn8031(m, aE, l1+2)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
aA:
	Fn28045(m, o)
	a = m.M
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1 - 1
	c7 = Fn8926(m, 8990494, b+160)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto ai
aj:
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = db & -33
	goto b
D:
	L = 0
	goto E
F:
	aO = L
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l1 - 1
	dr = Fn8926(m, 8990494, b+384)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aR, b, P, j, k, aS, aT, aU, aV, Q, aW, aX, aY, B, aZ, a0 int32
	var a1, a2, a3, R, S, a4, T, U, a5, V, a6, a7, a8, W, a9, ba int32
	var bb, bc, bd, X, be, bf, bg, Y, l, bh, d, n, e, Z, o, bi int32
	var aa, ab, bj, bk, bl, bm, bn, C, ac, bo, bp, bq, ad, br, bs, bt int32
	var bu, bv, bw, ae, af, bx, by, bz, p, bA, bB, bC, bD, bE, D, bF int32
	var ag, ah, bG, ai, bH, bI, aj, bJ, bK, bL, bM, bN, ak, bO, E, al int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, am, bZ, b0, an, b1, b2 int32
	var b3, b4, b5, ao, b6, F, ap, b7, b8, b9, ca, q, G, aq, ar, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, as, g, at, cl, au, av, cm int32
	var cn, co, aw, r, cp, s, cq, ax, ay, cr, cs, ct, t, cu, cv, az int32
	var aA, aB, cw, cx, cy, cz, cA, cB, cC, aC, cD, cE, cF, u, aD, v int32
	var cG, w, cH, aE, cI, cJ, aF, x, cK, y, cL, aG, cM, cN, cO, aH int32
	var cP, cQ, cR, cS, cT, cU, z, cV, cW, aI, cX, f, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, H, i, aJ, db, dc, dd, de int32
	var df, dg, dh, I, di, dj, dk, J, dl, dm, dn, do, dp, K, dq, dr int32
	var ds, aK, A, dt, aL, h, aM, L, du, aN, N, dv, aO, dw, aP, dx int32
	var O, dy, dz, dA, c, dB, aQ, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	_, _, _, _, _ = bk, bv, bX, c4, dz
	aR = m.G0
	b = aR - 1168
	m.G0 = b
	if l1 != 0 {
		goto r
	}
	j = 0
	k = 0
s:
	aS = base.B2i32(k == 0)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+36))
	m.T0[aU].(func(*base.Module, int32))(m, b+560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.T0[aX].(func(*base.Module, int32))(m, Q)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	B = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+568))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l0, b+560)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 1 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if T != 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(bc)+520)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+572))
	switch bd + 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aE != 0 {
		goto x
	}
y:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if aF != 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[68]))
	if x == 0 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if cK == 21 {
		goto e
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(x)+176))
	*(*int64)(unsafe.Add(a, uint32(x)+176)) = dJ + 1
e:
	if aF == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if y == 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if cL == 21 {
		goto f
	}
	dK = *(*int64)(unsafe.Add(a, uint32(y)+176))
	*(*int64)(unsafe.Add(a, uint32(y)+176)) = dK + 1
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cM = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.T0[cN].(func(*base.Module, int32))(m, aG)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cP = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	m.T0[cQ].(func(*base.Module, int32))(m, aH)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = 1
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	m.T0[cT].(func(*base.Module, int32, int32))(m, l0+692, 4)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = z
	if k == 0 {
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z == c2 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	c4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, f, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+188))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c6)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	H = c9
C:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	i = H
D:
	if i != 0 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	db = *(*int32)(unsafe.Add(a, _consts[69]))
	dc = *(*int32)(unsafe.Add(a, uint32(aJ)+556))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	m.T0[dd].(func(*base.Module, int32, int32, int32, int32))(m, aJ, 2008, 9210829, db)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	c = 1
b:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+568))
	aQ = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if aQ != 0 {
		goto F
	}
k:
	m.G0 = b + 1168
	return c
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = P
	k = P
	goto s
a:
	return 0
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	R = *(*int32)(unsafe.Add(a, uint32(a3)+520))
	if R == 2006 {
		c = B
		goto b
	}
	if R == 4031 {
		c = B
		goto b
	}
	S = 0
	Fn8929(m, S, 2, 8616825, S)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = B
	goto b
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a5 & -9
	V = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+556))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32))(m, V, T, b+1121, b+608)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	W = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.T0[ba].(func(*base.Module, int32, int32))(m, l0+692, W)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = W
	goto b
w:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.T0[cs].(func(*base.Module, int32))(m, ay)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+576)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+578)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cv
	dF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dG
	az = *(*int32)(unsafe.Add(a, uint32(b)+604))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+600))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aB != 0 {
		goto G
	}
H:
	if aA != 0 {
		goto I
	}
J:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if cC&8 != 0 {
		goto K
	}
	aC = 1
L:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.T0[cE].(func(*base.Module, int32, int32))(m, l0+692, aC)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	u = 0
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if aD != 1 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	if v == 0 {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if cG == 22 {
		goto g
	}
	dH = *(*int64)(unsafe.Add(a, uint32(v)+184))
	*(*int64)(unsafe.Add(a, uint32(v)+184)) = dH + 1
g:
	if aD == 0 {
		c = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if w == 0 {
		c = u
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if cH == 22 {
		c = u
		goto b
	}
	dI = *(*int64)(unsafe.Add(a, uint32(w)+184))
	*(*int64)(unsafe.Add(a, uint32(w)+184)) = dI + 1
	c = u
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = 2
	X = l0 + 692
	be = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.T0[bf].(func(*base.Module, int32, int32))(m, X, 3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+600))
	l = b + 15
	bh = m.G0
	d = bh - 528
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	o = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bi & 128
	if aa != 0 {
		goto l
	}
	if o != 0 {
		goto l
	}
	C = 9009164
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(ac)+556))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32))(m, ac, 2068, 9210829, C)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ad = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, n, d+524, ad, br, bs)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ae)
	q = ad
	G = ae
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cd = *(*int32)(unsafe.Add(a, uint32(aq)+76))
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, aq, 4, ar, 3, ar, cb, cc, l0+120)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+520))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.T0[ch].(func(*base.Module, int32))(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if q != 0 {
		goto M
	}
N:
	m.G0 = d + 528
	as = 1
	if ce == as {
		goto O
	}
	g = G
P:
	at = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if cl&at != 0 {
		goto Q
	}
	au = 6
R:
	if g != 0 {
		goto S
	}
	av = 1
T:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.T0[cn].(func(*base.Module, int32, int32))(m, X, av)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if aw != 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[68]))
	if r == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if cp == 22 {
		goto h
	}
	dD = *(*int64)(unsafe.Add(a, uint32(r)+184))
	*(*int64)(unsafe.Add(a, uint32(r)+184)) = dD + 1
h:
	if aw == 0 {
		c = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if s == 0 {
		c = g
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if cq == 22 {
		c = g
		goto b
	}
	dE = *(*int64)(unsafe.Add(a, uint32(s)+184))
	*(*int64)(unsafe.Add(a, uint32(s)+184)) = dE + 1
	c = g
	goto b
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
	p = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, 1, 4096)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bB)
	bC = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d+520, Y)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto o
	}
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(d)+520))
	ak = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, bN, d, 513)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	al = *(*int32)(unsafe.Add(a, uint32(E)+556))
	if ak != 0 {
		goto U
	}
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	m.T0[bR].(func(*base.Module, int32))(m, E)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
V:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+52))
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, n, d+524, 0, bT, bU)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
d:
	q = p
	G = 1
	goto n
l:
	if o == 0 {
		goto i
	}
	ab = Fn9267(m, o, 8, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ab == 0 {
		C = 8395579
		goto m
	}
	bk = Fn9235(m, ab, 3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	bm = Fn8911(m, o, Y)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != -1 {
		goto i
	}
	C = 8832996
	goto m
W:
	am = 0
	bZ = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, n, d+524, am, ah, ag)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto X
	}
	if 0 <= D {
		q = p
		G = am
		goto n
	}
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+520))
	ao = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, b5, d, 513)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ap = *(*int32)(unsafe.Add(a, uint32(F)+556))
	if ao != 0 {
		goto Y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.T0[b9].(func(*base.Module, int32))(m, F)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
o:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+520))
	D = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, bE, p+4, 4092)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(bG)+52))
	if D <= 0 {
		goto W
	}
	bH = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, n, p, D, ah, ag)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+556))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	m.T0[bK].(func(*base.Module, int32, int32, int32, int32))(m, aj, 2013, 9210829, 8833099)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
U:
	bP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[bP].(func(*base.Module, int32, int32, int32, int32))(m, E, ak, 9210829, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto V
X:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(an)+556))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	m.T0[b2].(func(*base.Module, int32, int32, int32, int32))(m, an, 2013, 9210829, 8833099)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto d
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m.T0[b7].(func(*base.Module, int32, int32, int32, int32))(m, F, ao, 9210829, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto d
M:
	cj = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[cj].(func(*base.Module, int32))(m, q)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto N
O:
	g = as
	goto P
Q:
	au = at
	goto R
S:
	av = au
	goto T
G:
	cw = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[cw].(func(*base.Module, int32))(m, aB)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto H
I:
	cy = *(*int32)(unsafe.Add(a, _consts[72]))
	cz = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, aA, az, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cz
	goto J
K:
	aC = 5
	goto L
x:
	cI = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[cI].(func(*base.Module, int32))(m, aE)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto y
Z:
	if aS == 0 {
		c = I
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if O == 0 {
		c = I
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(O)+108))
	dz = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, O, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
	c = I
	goto b
p:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	m.T0[dm].(func(*base.Module, int32))(m, b+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	K = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, l0, b+16)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if K == 1 {
		goto aa
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = A
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = dt
	if A&16 != 0 {
		h = 24
		goto q
	}
	if A&32 != 0 {
		h = 23
		goto q
	}
	if A&2048 != 0 {
		goto ab
	}
	aL = 163
ac:
	h = aL
q:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if aM != 1 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	if L == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == du {
		goto j
	}
	aN = L + h<<3
	dL = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = dL + 1
j:
	if aM == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if N == 0 {
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if h == dv {
		goto c
	}
	aO = N + h<<3
	dM = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = dM + 1
c:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if aP == 0 {
		c = K
		goto b
	}
	m.T0[aP].(func(*base.Module, int32))(m, b+16)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	c = K
	goto b
E:
	I = 1
	di = *(*int32)(unsafe.Add(a, uint32(i)+92))
	dj = m.T0[di].(func(*base.Module, int32, int32) int32)(m, i, l0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 1 {
		goto Z
	}
	J = i
	goto p
B:
	df = *(*int32)(unsafe.Add(a, uint32(f)+92))
	dg = m.T0[df].(func(*base.Module, int32, int32) int32)(m, f, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 1 {
		J = f
		goto p
	}
	c = 1
	goto b
z:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+188))
	aI = m.T0[cW].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = aI
	i = aI
	goto D
A:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+188))
	c0 = m.T0[cZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	H = c0
	goto C
aa:
	dr = *(*int32)(unsafe.Add(a, uint32(J)+112))
	m.T0[dr].(func(*base.Module, int32))(m, J)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if k != 0 {
		base.MemoryFill(m, j, int32(0), int32(704))
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
	goto c
ab:
	aL = 25
	goto ac
F:
	m.T0[aQ].(func(*base.Module, int32))(m, b+560)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, bG, b, bH, bI, W, X, f, g, Y, Z, aa, ab, ac, ad, r int32
	var s, aE, bJ, H, I, aF, ae, bK, af, aG, ag, ah, bL, aH, bM, aI int32
	var y, ai, bN, bO, bP, bQ, bR, aJ, bS, aK, k, z, aL, aj, bT, aM int32
	var aN, bU, aO, bV, t, J, ak, aP, aQ, aR, aS, al, bW, K, u, c int32
	var A, l, B, aT, n, bX, aU, C, aV, am, aW, bY, aX, bZ, b0, aY int32
	var b1, L, D, an, E, b2, o, p, ao, F, v, aZ, a0, b3, a1, a2 int32
	var N, ap, aq, ar, a3, a4, b4, a5, a6, b5, a7, b6, b7, b8, O, as int32
	var a8, b9, d, e, q, ca, a9, ba, cb, cc, cd, bb, at, au, bc, bd int32
	var av, be, ce, cf, cg, ch, bf, bg, ci, P, bh, cj, bi, bj, ck, i int32
	var bk, bl, bm, bn, G, h, cl, Q, bo, bp, bq, br, bs, w, R, S int32
	var bt, aw, cm, cn, co, ax, cp, ay, az, bu, bv, cq, cr, cs, bw, bx int32
	var by, bz, x, T, U, bA, ct, aA, cu, aB, cv, cw, aC, aD, bB, bC int32
	var cx, cy, cz, cA, bD, cB, j, cC, cD, cE, cF, cG, cH, bE int32
	var bF int64
	_, _ = bO, bQ
	V = 0
	bG = m.G0
	b = bG - 16416
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = V
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if bH != 126 {
		K = l0
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if bI&8 == 0 {
		K = l0
		goto g
	}
	W = V
	X = V
z:
	f = b + X
	g = l0 + W
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if Y == 0 {
		goto j
	}
	if Y == 47 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if Z == 0 {
		goto k
	}
	if Z == 47 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if aa == 0 {
		goto l
	}
	if aa == 47 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(aa)
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g+8))))
	if ab == 0 {
		goto m
	}
	if ab == 47 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g+10))))
	if ac == 0 {
		goto n
	}
	if ac == 47 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(f+4))) = uint8(ac)
	ad = W + 10
	if ad != 16380 {
		W = ad
		X = X + 5
		goto z
	}
	r = b + 8190
	s = l0 + ad + 2
c:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aE)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bJ == aE {
		goto A
	}
	bQ = Fn12064(m, 2, 0, b, b+8196, b+8224, 4096, b - -8192)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	if aJ == 0 {
		K = l0
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	aK = bS
C:
	k = 0
	z = aK
D:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aL == 0 {
		t = k
		goto h
	}
	aj = k + b
	bT = base.I32_extend8_s(aL)
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bT)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	if aM == 0 {
		goto E
	}
	aN = 2
	bU = base.I32_extend8_s(aM)
	*(*uint16)(unsafe.Add(a, uint32(aj+aN))) = uint16(bU)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z+aN))))
	if aO == 0 {
		goto F
	}
	bV = base.I32_extend8_s(aO)
	*(*uint16)(unsafe.Add(a, uint32(aj+4))) = uint16(bV)
	if uint32(k) < 8184 {
		k = k + 6
		z = z + 3
		goto D
	}
	t = 8190
h:
	if 8189 < uint32(t) {
		al = t + b
		goto o
	}
	J = t
	ak = s
G:
	aP = J + b
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aQ)
	if aQ == 0 {
		goto H
	}
	aR = 2
	aS = J + aR
	if base.B2i32(8187 < uint32(J)) == 0 {
		J = aS
		ak = ak + aR
		goto G
	}
	al = aS + b
o:
	bW = 0
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(bW)
	K = b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = b
	A = K
e:
	l = A + 4
I:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l-4))))
	if B != 42 {
		goto J
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cD | 256
	if c != b {
		goto K
	}
p:
	cF = 32810
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cF)
q:
	bE = 2
	c = c + bE
	A = l - bE
	goto e
j:
	r = f
	s = g + 2
	goto c
k:
	r = f + 1
	s = g + 4
	goto c
l:
	r = f + 2
	s = g + 6
	goto c
m:
	r = f + 3
	s = g + 8
	goto c
n:
	r = f + 4
	s = g + 10
	goto c
A:
	H = 9110675
	I = 0
	Fn27800(m)
	a = m.M
	aF = Fn28014(m, H, 61)
	a = m.M
	if H == aF {
		goto L
	}
	ae = aF - H
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[74]))))
	if bK != 0 {
		y = I
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[75]))
	if af == 0 {
		y = I
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if aG == 0 {
		y = I
		goto f
	}
	ag = aG
	ah = af + 4
M:
	bL = Fn28025(m, H, ag, ae)
	a = m.M
	if bL == 0 {
		goto N
	}
O:
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aI != 0 {
		ag = aI
		ah = ah + 4
		goto M
	}
	y = I
f:
	ai = y
P:
	if ai != 0 {
		aK = ai
		goto C
	}
	bN = Fn12060(m)
	a = m.M
	bO = Fn12063(m, bN, b+8196, b+8224, 4096, b - -8192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	goto B
L:
	ai = 0
	goto P
Q:
	y = aH + 1
	goto f
N:
	aH = ag + ae
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bM == 61 {
		goto Q
	}
	goto O
d:
	return 0
F:
	t = k + 4
	goto h
E:
	t = k + 2
	goto h
H:
	al = aP + 2
	goto o
R:
	cG = 32831
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cH | 256
	goto q
J:
	if B != 0 {
		goto S
	}
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ch != 0 {
		goto T
	}
U:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bh&16 != 0 {
		goto r
	}
	if bh&768 == 512 {
		goto r
	}
	j = -3
a:
	m.G0 = b + 16416
	return j
V:
	cC = B & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cC)
	goto q
S:
	if B == 63 {
		goto R
	}
	if B != 91 {
		goto V
	}
	aT = l - 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if n != 33 {
		goto W
	}
X:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aU = bX
	C = l
Y:
	if aU&65535 != 0 {
		goto Z
	}
aa:
	bY = 91
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bY)
	if n == 94 {
		goto s
	}
	if n == 33 {
		goto s
	}
	c = c + 2
	A = C
	goto e
W:
	if n != 94 {
		aU = n
		C = aT
		goto Y
	}
	goto X
ab:
	bZ = 32859
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bZ)
	if n == 94 {
		goto t
	}
	if n == 33 {
		goto t
	}
	aY = c + 2
ac:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	L = aY
	D = aV
	an = b1
ad:
	if an&65535 != 91 {
		d = L
		e = D
		q = an
		goto b
	}
	E = 91
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if b2 != 58 {
		d = L
		e = D
		q = E
		goto b
	}
	o = L
	p = D
ae:
	ao = 2
	F = 0
af:
	v = p + F
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(v+2))))
	if aZ != 58 {
		goto ag
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(v+4))))
	if b3 != 93 {
		d = o
		e = p
		q = E
		goto b
	}
	a1 = 2
	a2 = F >> 1
	N = 23127024
	ap = 8691224
ah:
	if F == 0 {
		goto u
	}
	aq = p + a1
	ar = ap
	a3 = a2
ai:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if a4 != b4 {
		goto aj
	}
	if a4 == 0 {
		goto u
	}
	a5 = 1
	a6 = a3 - a5
	if a6 != 0 {
		aq = aq + 2
		ar = ar + a5
		a3 = a6
		goto ai
	}
u:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+a2))))
	if b5 == 0 {
		goto ak
	}
aj:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if a7 != 0 {
		N = N + 8
		ap = a7
		goto ah
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if b6&16 != 0 {
		d = o
		e = p
		q = E
		goto b
	}
	j = -3
	goto a
Z:
	aV = C + 2
	am = aV
al:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if aW == 93 {
		goto ab
	}
	if aW != 0 {
		am = am + 2
		goto al
	}
	goto aa
s:
	aX = 2
	c = c + aX
	A = C - aX
	goto e
t:
	b0 = 32801
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(b0)
	aY = c + 4
	goto ac
am:
	ce = 32861
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cf | 256
	c = av + 2
	A = be
	goto e
v:
	goto am
w:
	bd = bc + 2
	if au&65535 != 93 {
		L = at
		D = bd
		an = au
		goto ad
	}
	av = at
	be = bd
	goto v
x:
	at = d + 2
	au = bb
	bc = e
	goto w
an:
	av = O
	be = v + 8
	goto v
b:
	ca = q & 255
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ca)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if a9 != 45 {
		bb = a9
		goto x
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if ba == 93 {
		bb = 45
		goto x
	}
	cb = 32813
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cb)
	cc = ba & 255
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cc)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	at = d + 6
	au = cd
	bc = e + 4
	goto w
ao:
	d = O
	e = v + 8
	q = E
	goto b
ag:
	a0 = 2
	if aZ != 0 {
		ao = ao + a0
		F = F + a0
		goto af
	}
	d = o
	e = p
	q = E
	goto b
ak:
	b7 = 32826
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(b7)
	b8 = int32(uint32(N-23127024) >> 3)
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(b8)
	O = o + 4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(v+6))))
	if as != 91 {
		goto ap
	}
	a8 = v + 8
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if b9 == 58 {
		o = O
		p = a8
		goto ae
	}
	goto ao
ap:
	if as == 93 {
		goto an
	}
	d = O
	e = p + (ao - a1) + 8
	q = as
	goto b
aq:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bj&32 != 0 {
		j = bi
		goto a
	}
	if bj&16384 != 0 {
		goto ar
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = 2
	Fn27998(m, cz+cA<<(uint(bD)%32)+u<<(uint(bD)%32), P-u, 4, 7161)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
	j = bi
	goto a
T:
	bf = b + 8224
	bg = Fn9047(m, bf, bf, b+16414, b, l1, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto d
	}
	if bg != 0 {
		j = bg
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P != u {
		goto aq
	}
	goto U
r:
	cj = Fn9048(m, l0, l1, l2, 0)
	a = m.M
	j = cj
	goto a
ar:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = P - u
	bk = 8
	bl = 0
	if i == bl {
		G = bl
		goto y
	}
	bF = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(bk)
	bm = base.I32_wrap_i64(bF)
	if uint32(i|bk) < 65536 {
		G = bm
		goto y
	}
	if base.I32_wrap_i64(int64(uint64(bF)>>32)) != 0 {
		goto as
	}
	bn = bm
at:
	G = bn
y:
	h = Fn28044(m, G)
	a = m.M
	if h == 0 {
		goto i
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if cl&3 == 0 {
		goto i
	}
	if G == 0 {
		goto i
	}
	base.MemoryFill(m, h, int32(0), G)
i:
	if h == 0 {
		goto au
	}
	Q = ck + u
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = P + (u ^ -1)
	if bq != 0 {
		goto av
	}
	az = 0
aw:
	bu = h + az<<3
	bv = (az + Q) << 2
	cq = *(*int32)(unsafe.Add(a, uint32(bp+bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(bv+bo)))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cr
ax:
	Fn27998(m, h, i, 8, 7160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bq != 0 {
		goto ay
	}
	aD = 0
az:
	bB = (Q + aD) << 2
	bC = h + aD<<3
	cx = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bx+bB))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(bB+bw))) = cy
aA:
	Fn28045(m, h)
	a = m.M
	j = 0
	goto a
as:
	bn = -1
	goto at
au:
	j = -1
	goto a
av:
	br = Q << 2
	bs = 0
	w = h
	R = bo + br
	S = br + bp
	bt = bs
aB:
	aw = 4
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(w+aw))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(R+aw)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = co
	ax = 8
	cp = *(*int32)(unsafe.Add(a, uint32(S+aw)))
	*(*int32)(unsafe.Add(a, uint32(w+ax))) = cp
	ay = bt - 2
	if bs-i&-2 != ay {
		w = w + 16
		R = R + ax
		S = S + ax
		bt = ay
		goto aB
	}
	if i&1 == 0 {
		goto ax
	}
	az = 0 - ay
	goto aw
ay:
	by = Q << 2
	bz = 0
	x = h
	T = bx + by
	U = by + bw
	bA = bz
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	aA = 4
	cu = *(*int32)(unsafe.Add(a, uint32(x+aA)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	aB = 8
	cv = *(*int32)(unsafe.Add(a, uint32(x+aB)))
	*(*int32)(unsafe.Add(a, uint32(T+aA))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(U+aA))) = cw
	aC = bA - 2
	if bz-i&-2 != aC {
		x = x + 16
		T = T + aB
		U = U + aB
		bA = aC
		goto aC
	}
	if i&1 == 0 {
		goto aA
	}
	aD = 0 - aC
	goto az
K:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c-2))))
	if cE == 32810 {
		l = l + 2
		goto I
	}
	goto p
	goto p
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bK, ep, b, eq, J, v, n, er, bL, f, es, et, eu, bM, ev, bN int32
	var ew, ex, bO, e, g, X, az, ey, ez, bP, bQ, bR, eA, bS, eB, bT int32
	var eC, eD, bU, K, bV, eE, eF, eG, eH, bW, eI, eJ, bX, eK, bY, eL int32
	var eM, bZ, eN, eO, eP, b0, eQ, b1, eR, eS, eT, o, c, k, h, b2 int32
	var eU, eV, b3, eW, b4, eX, eY, aA, aB, b5, aC, b6, eZ, b7, b8, e0 int32
	var Y, e1, Z, b9, aD, e2, e3, e4, e5, e6, aE, aF, aG, e7, e8, ca int32
	var e9, fa, fb, fc, cb, fd, cc, fe, ff, cd, ce, aH, w, aI, L, cf int32
	var aJ, cg, ch, aa, ab, ci, cj, fg, ck, cl, aK, x, aL, N, cm, aM int32
	var cn, co, ac, ad, cp, cq, fh, cr, cs, aN, y, aO, O, ct, aP, cu int32
	var cv, ae, af, cw, cx, fi, cy, cz, aQ, z, aR, P, cA, aS, cB, cC int32
	var ag, ah, cD, cE, fj, fk, cF, fl, cG, fm, fn, aT, fo, aU, A, cH int32
	var aV, cI, aW, cJ, aX, cK, cL, cM, aY, fp, cN, aZ, cO, cP, ai, fq int32
	var p, aj, cQ, fr, fs, ft, cR, fu, cS, fv, cT, cU, ak, fw, fx, cV int32
	var a0, a1, fy, Q, fz, fA, a2, fB, a3, B, cW, a4, cX, a5, cY, a6 int32
	var cZ, c0, c1, a7, fC, c2, a8, c3, c4, al, fD, q, fE, fF, fG, fH int32
	var fI, c5, c6, fJ, i, c7, fK, c8, fL, c9, fM, fN, fO, fP, R, fQ int32
	var fR, fS, fT, fU, r, da, fV, db, dc, fW, dd, fX, de, a9, ba, df int32
	var fY, fZ, f0, dg, f1, dh, f2, f3, j, d, l, di, dj, bb, C, bc int32
	var S, dk, bd, dl, dm, am, an, dn, do, f4, dp, dq, be, D, bf, T int32
	var dr, bg, ds, dt, ao, ap, du, dv, f5, dw, dx, bh, E, bi, U, dy int32
	var bj, dz, dA, aq, ar, dB, dC, f6, dD, dE, bk, F, bl, V, dF, bm int32
	var dG, dH, as, at, dI, dJ, f7, f8, dK, f9, dL, ga, gb, gc, gd, bn int32
	var ge, bo, G, dM, bp, dN, bq, dO, br, dP, dQ, dR, bs, gf, dS, bt int32
	var dT, dU, au, gg, s, av, dV, gh, gi, gj, dW, gk, dX, gl, dY, dZ int32
	var aw, gm, gn, d0, bu, bv, gp, gq, d1, gr, d2, gs, gt, bw, gu, bx int32
	var H, d3, by, d4, bz, d5, bA, d6, d7, d8, bB, gv, d9, bC, ea, eb int32
	var ax, gw, t, gx, gy, gz, gA, W, gB, gC, gD, gE, ec, gF, ed, bD int32
	var gG, bE, I, ee, bF, ef, bG, eg, bH, eh, ei, ej, bI, gH, ek, bJ int32
	var el, em, ay, gI, u, gJ, gK, gL, gM, gN, gO, en, gP, eo, gQ, gR int32
	var gS, gT, gU, gV int32
	_, _, _ = gy, gK, gM
	bK = 0
	ep = m.G0
	b = ep - 48
	m.G0 = b
	if l2 == bK {
		goto s
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if eq != 7 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J == 0 {
		goto s
	}
	v = l0 - 1
aa:
	n = v + 1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if er == 32 {
		v = n
		goto aa
	}
	bL = Fn28022(m, n)
	a = m.M
	f = bL + 1
	if uint32(f) < 32769 {
		goto ab
	}
	es = Fn9490(m, f)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	e = es
ac:
	if f != 0 {
		goto ad
	}
ae:
	g = 0
af:
	X = g + e
	az = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch az - 32 {
	case 0, 14:
		goto ag
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto t
	default:
	}
	if az == 0 {
		goto ah
	}
	if az != 91 {
		goto t
	}
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ey)
	bQ = X
	bR = 1
ai:
	if g == 0 {
		goto aj
	}
	if g != 4 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, _consts[76]))
	if bU == 0 {
		goto f
	}
	K = bU
ak:
	bV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bV == 0 {
		goto H
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eE == 1 {
		goto H
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+26)))
	if eF&16 == 0 {
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if eG != J {
		goto f
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if eH != 1936287860 {
		goto f
	}
	bW = 0
	Fn11878(m, bW, 8534826, bW)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eJ == 0 {
		goto I
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eK - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto I
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, eL)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
I:
	if 32769 <= uint32(f) {
		goto d
	}
b:
	m.G0 = b + 48
	return
ab:
	bO = b - (bL+16)&-16
	m.G0 = bO
	e = bO
	goto ac
s:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eu == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = ev - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, ew)
	a = m.M
	ex = m.ExcPending
	if ex == 0 {
		goto b
	}
a:
	return
ad:
	base.MemoryCopy(m, e, n, f)
	goto ae
ah:
	bP = 0
	bQ = bP
	bR = bP
	goto ai
t:
	g = g + 1
	goto af
ag:
	ez = 95
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ez)
	goto t
d:
	Fn9443(m, e)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto b
aj:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eA == 0 {
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eB = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = eB - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto J
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, eC)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
J:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
f:
	if J != 25638224 {
		goto u
	}
	if g != 7 {
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	eO = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if eN^1112493127|(eO^1397506370) != 0 {
		goto u
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eP == 0 {
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	if b1 != 0 {
		goto K
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, eR)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
K:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if bZ != 0 {
		K = bZ
		goto ak
	}
	goto f
u:
	if bR != 0 {
		goto al
	}
	de = g
	a9 = J
	ba = e
am:
	if ba != 0 {
		j = de
		d = ba
		l = a9
		goto L
	}
	df = a9
an:
	fY = Fn11308(m, df, l1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != 0 {
		goto c
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f0 == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	f1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = f1 - 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	if dh != 0 {
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, f2)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
c:
	if uint32(f) < 32769 {
		goto b
	}
	goto d
M:
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < bD {
		goto l
	}
	if bD <= 47 {
		goto ao
	}
ap:
	bE = b + 8
	I = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bF = base.B2i32(ee == 45)
	ef = e + bF
	bG = int32(*(*int8)(unsafe.Add(a, uint32(ef))))
	if base.B2i32(bG == 48)&base.B2i32(2 <= uint32(g)) != 0 {
		u = I
		goto g
	}
	eg = g - bF
	if 10 < eg {
		u = I
		goto g
	}
	if base.B2i32(eg == 10)&base.B2i32(51 <= bG) != 0 {
		u = I
		goto g
	}
	bH = bG - 48
	*(*int32)(unsafe.Add(a, uint32(bE))) = bH
	if ee == 45 {
		goto aq
	}
	eh = 1
ar:
	if g != eh {
		goto as
	}
	ay = bH
at:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gI == 45 {
		goto au
	}
	if ay < 0 {
		u = I
		goto g
	}
av:
	u = 1
g:
	if u == 0 {
		goto l
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gK = Fn11319(m, ed, gJ)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
aw:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gO == 0 {
		goto N
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	gP = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = gP - 1
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	if eo != 0 {
		goto N
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, gQ)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
N:
	gS = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if gS == 0 {
		goto ax
	}
O:
	if uint32(f) < 32769 {
		goto b
	}
	goto d
L:
	if uint32(j) < 7 {
		goto m
	}
	di = 9226946
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dj == 0 {
		goto ay
	}
	bb = d + 1
	C = di
	bc = 6
	S = dj
az:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if S != dk {
		am = C
		an = S
		goto v
	}
	if dk == 0 {
		am = C
		an = S
		goto v
	}
	if bc == 0 {
		am = C
		an = S
		goto v
	}
	bd = 1
	dl = C + bd
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if dm != 0 {
		bb = bb + bd
		C = dl
		bc = bc - bd
		S = dm
		goto az
	}
	am = dl
	an = 0
v:
	dn = am
	do = an
aA:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do-f4 == 0 {
		goto aB
	}
aC:
	if uint32(j) < 9 {
		goto m
	}
	dw = 9227013
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dx == 0 {
		goto aD
	}
	bh = d + 1
	E = dw
	bi = 8
	U = dx
aE:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if U != dy {
		aq = E
		ar = U
		goto w
	}
	if dy == 0 {
		aq = E
		ar = U
		goto w
	}
	if bi == 0 {
		aq = E
		ar = U
		goto w
	}
	bj = 1
	dz = E + bj
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if dA != 0 {
		bh = bh + bj
		E = dz
		bi = bi - bj
		U = dA
		goto aE
	}
	aq = dz
	ar = 0
w:
	dB = aq
	dC = ar
aF:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if dC-f6 != 0 {
		goto m
	}
	dD = 9227013
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dE == 0 {
		goto aG
	}
	bk = v + 2
	F = dD
	bl = 8
	V = dE
aH:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if V != dF {
		as = F
		at = V
		goto x
	}
	if dF == 0 {
		as = F
		at = V
		goto x
	}
	if bl == 0 {
		as = F
		at = V
		goto x
	}
	bm = 1
	dG = F + bm
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if dH != 0 {
		bk = bk + bm
		F = dG
		bl = bl - bm
		V = dH
		goto aH
	}
	as = dG
	at = 0
x:
	dI = as
	dJ = at
aI:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if dJ-f7 == 0 {
		goto m
	}
aJ:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f8 == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	if dL != 0 {
		goto P
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, ga)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
P:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
al:
	eT = *(*int32)(unsafe.Add(a, _consts[78]))
	if eT <= 0 {
		goto M
	}
	o = bQ
	c = e
	k = J
	h = g
	b2 = bK
aK:
	eU = *(*int32)(unsafe.Add(a, _consts[79]))
	if eU != 0 {
		goto aL
	}
	aA = o + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	b5 = base.B2i32(aB != 32) & base.B2i32(uint32((aB-14)&255) < 251)
	if b5 != 0 {
		goto aM
	}
	aC = o + 2
aN:
	if b5 != 0 {
		goto aO
	}
	b6 = 2
aP:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(o+b6))))
	if eZ == 93 {
		goto aQ
	}
	b7 = 93
	b8 = Fn28014(m, aC, b7)
	a = m.M
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if e0 == b7 {
		goto aR
	}
	Y = 0
aS:
	if Y == 0 {
		goto aT
	}
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(e5)
	e6 = Fn28022(m, aA)
	a = m.M
	aE = Y
	aF = aA
	aG = e6
aU:
	if c == 0 {
		goto aV
	}
	if uint32(h) < 7 {
		goto n
	}
	cd = 9226946
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ce == 0 {
		goto aW
	}
	aH = c + 1
	w = cd
	aI = 6
	L = ce
aX:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if L != cf {
		aa = w
		ab = L
		goto y
	}
	if cf == 0 {
		aa = w
		ab = L
		goto y
	}
	if aI == 0 {
		aa = w
		ab = L
		goto y
	}
	aJ = 1
	cg = w + aJ
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if ch != 0 {
		aH = aH + aJ
		w = cg
		aI = aI - aJ
		L = ch
		goto aX
	}
	aa = cg
	ab = 0
y:
	ci = aa
	cj = ab
aY:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if cj-fg == 0 {
		goto aZ
	}
a0:
	if uint32(h) < 9 {
		goto n
	}
	cr = 9227013
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cs == 0 {
		goto a1
	}
	aN = c + 1
	y = cr
	aO = 8
	O = cs
a2:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if O != ct {
		ae = y
		af = O
		goto z
	}
	if ct == 0 {
		ae = y
		af = O
		goto z
	}
	if aO == 0 {
		ae = y
		af = O
		goto z
	}
	aP = 1
	cu = y + aP
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cv != 0 {
		aN = aN + aP
		y = cu
		aO = aO - aP
		O = cv
		goto a2
	}
	ae = cu
	af = 0
z:
	cw = ae
	cx = af
a3:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx-fi != 0 {
		goto n
	}
	cy = 9227013
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cz == 0 {
		goto a4
	}
	aQ = v + 2
	z = cy
	aR = 8
	P = cz
a5:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P != cA {
		ag = z
		ah = P
		goto A
	}
	if cA == 0 {
		ag = z
		ah = P
		goto A
	}
	if aR == 0 {
		ag = z
		ah = P
		goto A
	}
	aS = 1
	cB = z + aS
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cC != 0 {
		aQ = aQ + aS
		z = cB
		aR = aR - aS
		P = cC
		goto a5
	}
	ag = cB
	ah = 0
A:
	cD = ag
	cE = ah
a6:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if cE-fj == 0 {
		goto n
	}
a7:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if fk == 0 {
		goto Q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = fl - 1
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	if cG != 0 {
		goto Q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, fm)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
Q:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
a8:
	de = aG
	a9 = da
	ba = aF
	goto am
aL:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eV == 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = eW - 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	if b4 != 0 {
		goto R
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
R:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
aM:
	aC = aA
	goto aN
aO:
	b6 = 1
	goto aP
aQ:
	aE = aC
	aF = 0
	aG = 0
	goto aU
aR:
	Y = b8
	goto aS
aT:
	e1 = 95
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(e1)
	Z = o + 2
	b9 = aB
a9:
	aD = b9 & 255
	switch aD - 32 {
	case 0, 14:
		goto S
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto B
	default:
	}
	if aD == 91 {
		goto S
	}
	if aD != 0 {
		goto B
	}
	if c == 0 {
		df = k
		goto an
	}
	e2 = Fn28022(m, c)
	a = m.M
	j = e2
	d = c
	l = k
	goto L
B:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	Z = Z + 1
	b9 = e4
	goto a9
S:
	e3 = 95
	*(*uint8)(unsafe.Add(a, uint32(Z-1))) = uint8(e3)
	goto B
e:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if fV == 91 {
		goto ba
	}
	goto a8
aV:
	e7 = Fn11263(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e7
	ca = Fn11308(m, k, b+24)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if ca != 0 {
		r = ca
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11322(m, fa)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if fc == 0 {
		goto T
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = fd - 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		goto T
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, fe)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
T:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
n:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < aT {
		goto o
	}
	if aT <= 47 {
		goto bb
	}
bc:
	aU = b + 8
	A = 0
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aV = base.B2i32(cH == 45)
	cI = c + aV
	aW = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	if base.B2i32(aW == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		p = A
		goto h
	}
	cJ = h - aV
	if 10 < cJ {
		p = A
		goto h
	}
	if base.B2i32(cJ == 10)&base.B2i32(51 <= aW) != 0 {
		p = A
		goto h
	}
	aX = aW - 48
	*(*int32)(unsafe.Add(a, uint32(aU))) = aX
	if cH == 45 {
		goto bd
	}
	cK = 1
be:
	if h != cK {
		goto bf
	}
	ai = aX
bg:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fq == 45 {
		goto bh
	}
	if ai < 0 {
		p = A
		goto h
	}
bi:
	p = 1
h:
	if p == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = 0
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if fr&4 != 0 {
		goto bj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+(fv|aj)<<2)))
	if cT == -1 {
		a0 = cQ
		goto C
	}
	cU = cT
bk:
	ak = cU + cS
	fw = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if fw != aj {
		goto U
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if fx != 0 {
		goto U
	}
	a1 = ak
V:
	Q = a1
bl:
	if Q == 0 {
		goto bm
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if c5 == 12 {
		goto bn
	}
	i = Q
	c7 = c5
bo:
	if c7&255 != 7 {
		goto bp
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	fQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(fQ) < 2 {
		r = i
		goto e
	}
	fR = Fn11286(m, R)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = fR
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if fT&64 != 0 {
		r = i
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = fU - 1
	r = i
	goto e
aW:
	ci = cd
	cj = 0
	goto aY
aZ:
	ck = 9226946
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cl == 0 {
		goto bq
	}
	aK = v + 2
	x = ck
	aL = 6
	N = cl
br:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if N != cm {
		ac = x
		ad = N
		goto D
	}
	if cm == 0 {
		ac = x
		ad = N
		goto D
	}
	if aL == 0 {
		ac = x
		ad = N
		goto D
	}
	aM = 1
	cn = x + aM
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if co != 0 {
		aK = aK + aM
		x = cn
		aL = aL - aM
		N = co
		goto br
	}
	ac = cn
	ad = 0
D:
	cp = ac
	cq = ad
bs:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if cq-fh != 0 {
		goto a7
	}
	goto a0
bq:
	cp = ck
	cq = 0
	goto bs
a1:
	cw = cr
	cx = 0
	goto a3
a4:
	cD = cy
	cE = 0
	goto a6
o:
	fy = Fn11258(m, k, c, h)
	a = m.M
	Q = fy
	goto bl
bb:
	if aT != 45 {
		goto o
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((fo-58)&255) < 246 {
		goto o
	}
	goto bc
bd:
	cK = 2
	goto be
bf:
	cL = aV ^ -1 + h
	cM = aX
	aY = cI + 1
bt:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cN = (fp - 48) & 255
	if 9 < uint32(cN) {
		p = A
		goto h
	}
	aZ = cM*10 + cN
	*(*int32)(unsafe.Add(a, uint32(aU))) = aZ
	cO = 1
	cP = cL - cO
	if cP != 0 {
		cL = cP
		cM = aZ
		aY = aY + cO
		goto bt
	}
	ai = aZ
	goto bg
bh:
	if ai-1 < 0 {
		p = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0 - ai
	goto bi
C:
	a1 = a0
	goto V
bj:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aj) < uint32(fs) {
		goto bu
	}
bv:
	a1 = 0
	goto V
bu:
	ft = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cR = ft + aj<<4
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+8)))
	if fu != 0 {
		a0 = cR
		goto C
	}
	goto bv
bw:
	a0 = cQ
	goto C
U:
	cV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cV != -1 {
		cU = cV
		goto bk
	}
	goto bw
bm:
	fz = Fn11263(m)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < a2 {
		goto p
	}
	if a2 <= 47 {
		goto bx
	}
by:
	a3 = b + 44
	B = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a4 = base.B2i32(cW == 45)
	cX = c + a4
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	if base.B2i32(a5 == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		q = B
		goto i
	}
	cY = h - a4
	if 10 < cY {
		q = B
		goto i
	}
	if base.B2i32(cY == 10)&base.B2i32(51 <= a5) != 0 {
		q = B
		goto i
	}
	a6 = a5 - 48
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6
	if cW == 45 {
		goto bz
	}
	cZ = 1
bA:
	if h != cZ {
		goto bB
	}
	al = a6
bC:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fD == 45 {
		goto bD
	}
	if al < 0 {
		q = B
		goto i
	}
bE:
	q = 1
i:
	if q == 0 {
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fF = Fn11310(m, k, fE, b+8)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	r = fF
	goto e
p:
	fH = Fn11301(m, k, c, h, b+8)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	r = fH
	goto e
bx:
	if a2 != 45 {
		goto p
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((fB-58)&255) < 246 {
		goto p
	}
	goto by
bz:
	cZ = 2
	goto bA
bB:
	c0 = a4 ^ -1 + h
	c1 = a6
	a7 = cX + 1
bF:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	c2 = (fC - 48) & 255
	if 9 < uint32(c2) {
		q = B
		goto i
	}
	a8 = c1*10 + c2
	*(*int32)(unsafe.Add(a, uint32(a3))) = a8
	c3 = 1
	c4 = c0 - c3
	if c4 != 0 {
		c0 = c4
		c1 = a8
		a7 = a7 + c3
		goto bF
	}
	al = a8
	goto bC
bD:
	if al-1 < 0 {
		q = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0 - al
	goto bE
bn:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	i = c6
	c7 = fJ
	goto bo
bp:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if fK == 0 {
		goto W
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	fL = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = fL - 1
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c9 != 0 {
		goto W
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, fM)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
W:
	fO = Fn11263(m)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = fO
	r = i
	goto e
ba:
	db = 1
	dc = aE + db
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(fW)
	dd = b2 + db
	fX = *(*int32)(unsafe.Add(a, _consts[78]))
	if fX <= dd {
		goto M
	}
	o = dc
	c = aF
	k = da
	h = aG
	b2 = dd
	goto aK
m:
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if gc == 0 {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, _consts[57]))
	if l != gd {
		goto E
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 57 < bn {
		goto q
	}
	if bn <= 47 {
		goto bG
	}
bH:
	bo = b + 8
	G = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bp = base.B2i32(dM == 45)
	dN = d + bp
	bq = int32(*(*int8)(unsafe.Add(a, uint32(dN))))
	if base.B2i32(bq == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		s = G
		goto j
	}
	dO = j - bp
	if 10 < dO {
		s = G
		goto j
	}
	if base.B2i32(dO == 10)&base.B2i32(51 <= bq) != 0 {
		s = G
		goto j
	}
	br = bq - 48
	*(*int32)(unsafe.Add(a, uint32(bo))) = br
	if dM == 45 {
		goto bI
	}
	dP = 1
bJ:
	if j != dP {
		goto bK
	}
	au = br
bL:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gg == 45 {
		goto bM
	}
	if au < 0 {
		s = G
		goto j
	}
bN:
	s = 1
j:
	if s == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dV = 0
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if gh&4 != 0 {
		goto bO
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+(gl|av)<<2)))
	if dY == -1 {
		bu = dV
		goto F
	}
	dZ = dY
bP:
	aw = dZ + dX
	gm = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if gm != av {
		goto X
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if gn != 0 {
		goto X
	}
	bv = aw
Y:
	if bv != 0 {
		goto Z
	}
E:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 57 < bw {
		goto r
	}
	if bw <= 47 {
		goto bQ
	}
bR:
	bx = b + 8
	H = 0
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	by = base.B2i32(d3 == 45)
	d4 = d + by
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d4))))
	if base.B2i32(bz == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		t = H
		goto k
	}
	d5 = j - by
	if 10 < d5 {
		t = H
		goto k
	}
	if base.B2i32(d5 == 10)&base.B2i32(51 <= bz) != 0 {
		t = H
		goto k
	}
	bA = bz - 48
	*(*int32)(unsafe.Add(a, uint32(bx))) = bA
	if d3 == 45 {
		goto bS
	}
	d6 = 1
bT:
	if j != d6 {
		goto bU
	}
	ax = bA
bV:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gw == 45 {
		goto bW
	}
	if ax < 0 {
		t = H
		goto k
	}
bX:
	t = 1
k:
	if t == 0 {
		goto r
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gy = Fn11310(m, l, gx, l1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto c
ay:
	dn = di
	do = 0
	goto aA
aB:
	dp = 9226946
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dq == 0 {
		goto bY
	}
	be = v + 2
	D = dp
	bf = 6
	T = dq
bZ:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if T != dr {
		ao = D
		ap = T
		goto G
	}
	if dr == 0 {
		ao = D
		ap = T
		goto G
	}
	if bf == 0 {
		ao = D
		ap = T
		goto G
	}
	bg = 1
	ds = D + bg
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if dt != 0 {
		be = be + bg
		D = ds
		bf = bf - bg
		T = dt
		goto bZ
	}
	ao = ds
	ap = 0
G:
	du = ao
	dv = ap
b0:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if dv-f5 != 0 {
		goto aJ
	}
	goto aC
bY:
	du = dp
	dv = 0
	goto b0
aD:
	dB = dw
	dC = 0
	goto aF
aG:
	dI = dD
	dJ = 0
	goto aI
Z:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gq == 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gr = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = gr - 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	if d2 != 0 {
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, gs)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto c
q:
	gp = Fn11258(m, l, d, j)
	a = m.M
	if gp == 0 {
		goto E
	}
	goto Z
bG:
	if bn != 45 {
		goto q
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((ge-58)&255) < 246 {
		goto q
	}
	goto bH
bI:
	dP = 2
	goto bJ
bK:
	dQ = bp ^ -1 + j
	dR = br
	bs = dN + 1
b1:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dS = (gf - 48) & 255
	if 9 < uint32(dS) {
		s = G
		goto j
	}
	bt = dR*10 + dS
	*(*int32)(unsafe.Add(a, uint32(bo))) = bt
	dT = 1
	dU = dQ - dT
	if dU != 0 {
		dQ = dU
		dR = bt
		bs = bs + dT
		goto b1
	}
	au = bt
	goto bL
bM:
	if au-1 < 0 {
		s = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0 - au
	goto bN
F:
	bv = bu
	goto Y
bO:
	gi = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(av) < uint32(gi) {
		goto b2
	}
b3:
	bv = 0
	goto Y
b2:
	gj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dW = gj + av<<4
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+8)))
	if gk != 0 {
		bu = dW
		goto F
	}
	goto b3
b4:
	bu = dV
	goto F
X:
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if d0 != -1 {
		dZ = d0
		goto bP
	}
	goto b4
r:
	gA = *(*int32)(unsafe.Add(a, _consts[80]))
	W = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, d, j, 0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	Fn11294(m, l, W, l1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if gD&64 != 0 {
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	ec = gE - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ec
	if ec != 0 {
		goto c
	}
	Fn9443(m, W)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto c
bQ:
	if bw != 45 {
		goto r
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((gu-58)&255) < 246 {
		goto r
	}
	goto bR
bS:
	d6 = 2
	goto bT
bU:
	d7 = by ^ -1 + j
	d8 = bA
	bB = d4 + 1
b5:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	d9 = (gv - 48) & 255
	if 9 < uint32(d9) {
		t = H
		goto k
	}
	bC = d8*10 + d9
	*(*int32)(unsafe.Add(a, uint32(bx))) = bC
	ea = 1
	eb = d7 - ea
	if eb != 0 {
		d7 = eb
		d8 = bC
		bB = bB + ea
		goto b5
	}
	ax = bC
	goto bV
bW:
	if ax-1 < 0 {
		t = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0 - ax
	goto bX
l:
	gM = Fn11318(m, ed, e, g)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto aw
ao:
	if bD != 45 {
		goto l
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((gG-58)&255) < 246 {
		goto l
	}
	goto ap
aq:
	eh = 2
	goto ar
as:
	ei = bF ^ -1 + g
	ej = bH
	bI = ef + 1
b6:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	ek = (gH - 48) & 255
	if 9 < uint32(ek) {
		u = I
		goto g
	}
	bJ = ej*10 + ek
	*(*int32)(unsafe.Add(a, uint32(bE))) = bJ
	el = 1
	em = ei - el
	if em != 0 {
		ei = em
		ej = bJ
		bI = bI + el
		goto b6
	}
	ay = bJ
	goto at
au:
	if ay-1 < 0 {
		u = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0 - ay
	goto av
ax:
	gT = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT
	Fn8929(m, 0, 2, 9220727, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto O
	goto O
}
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b5, e, ab, b6, b7, b8, b9, ca, cb, cc, cd, ac, ce, cf, cg int32
	var ch, ci, cj, ck, cl, ad, cm, D, cn, co, p, j, cp, ae, af, cq int32
	var ag, cr, ah, cs, ct, cu, ai, E, aj, cv, ak, cw, al, am, cx, cy int32
	var an, cz, k, cA, cB, cC, cD, cE, ao, ap, cF, aq, cG, ar, as, at int32
	var cH, cI, au, cJ, cK, q, cL, av, aw, r, cM, cN, ax, ay, cO, cP int32
	var az, cQ, aA, cR, aB, cS, cT, aC, cU, cV, aD, cW, b, aE, aF, F int32
	var s, cX, aG, G, cY, aH, cZ, aI, c0, c1, c2, aJ, aK, aL, aM, t int32
	var l, c3, c4, c5, c6, c7, c8, c9, da, aN, db, dc, dd, de, df, dg int32
	var dh, di, dj, aO, dk, dl, dm, dn, do, dp, dq, dr, aP, aQ, ds, H int32
	var aR, dt, aS, du, aT, aU, dv, dw, aV, aW, dx, dy, dz, aX, aY, dA int32
	var dB, dC, aZ, dD, dE, u, I, v, dF, J, n, a0, K, a1, L, a2 int32
	var N, a3, a4, a5, O, dG, a6, P, a7, a8, w, dH, h, Q, a9, dI int32
	var dJ, ba, dK, bb, bc, bd, dL, be, x, dM, dN, dO, bf, bg, dP, bh int32
	var dQ, bi, bj, bk, dR, dS, dT, dU, R, bl, dV, bm, dW, bn, bo, dX int32
	var dY, dZ, y, S, z, d0, T, o, bp, U, bq, V, br, W, bs, bt int32
	var bu, X, d1, bv, Y, bw, bx, A, d2, i, d3, by, d4, bz, d5, d6 int32
	var d7, Z, bA, d8, bB, d9, bC, bD, ea, eb, bE, ec, ed, bF, ee, ef int32
	var aa, bG, eg, bH, eh, bI, bJ, ei, ej, B, ek, el, bK, em, C, en int32
	var eo, ep, c int32
	var eq, er, es, et, eu, ev, ew, ex, ey, bL, f, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, ez int64
	var eA, eB, eC, eD int64
	d = 0
	b5 = m.G0
	e = b5 - 16
	m.G0 = e
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch ab - 8 {
	case 0, 45, 46, 47, 48:
		goto p
	default:
	case 15, 19, 67, 73, 76, 79, 82, 85, 88, 90, 107, 147:
		goto q
	case 16, 24, 68, 74, 77, 80, 83, 86, 89, 124, 125, 126, 127:
		goto r
	case 17, 21, 25, 30, 31, 32, 33, 165, 166, 167, 168, 169, 170, 171, 172:
		goto s
	case 20:
		goto t
	case 22, 154:
		c = d
		goto c
	case 51:
		goto u
	case 53:
		goto v
	case 63, 64:
		goto w
	case 101, 130:
		goto x
	case 104:
		goto y
	case 105:
		goto z
	case 120:
		goto A
	case 140:
		goto B
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bG = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bG
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bH = Fn9491(m, eg, bG<<4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bH
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	bI = aa << 4
	bJ = bH + bI
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(bJ))) = eD
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(ej+bI)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
b:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(B)
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	el = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = ek + el<<4
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	if em != 6 {
		c = B
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(bK)))
	en = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if en != 0 {
		c = B
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ep = Fn11775(m, C+16, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ep
	c = B
c:
	m.G0 = e + 16
	return c
p:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(bE) {
		c = d
		goto c
	}
	if bE != 6 {
		goto C
	}
	bF = ab
D:
	if bF&255 != 8 {
		goto i
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ee != 1 {
		goto i
	}
	ef = 53
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ef)
	goto i
w:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dZ != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	if 57 < S {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if S <= 47 {
		goto E
	}
F:
	T = y + 16
	o = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = base.B2i32(bp == 45)
	bq = T + U
	V = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	if base.B2i32(V == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		i = o
		goto d
	}
	br = z - U
	if 10 < br {
		i = o
		goto d
	}
	if base.B2i32(br == 10)&base.B2i32(51 <= V) != 0 {
		i = o
		goto d
	}
	W = V - 48
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if bp == 45 {
		goto G
	}
	bs = 1
H:
	if z != bs {
		goto I
	}
	A = W
J:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d2 == 45 {
		goto K
	}
	if A < 0 {
		i = o
		goto d
	}
L:
	i = 1
d:
	if i == 0 {
		goto f
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if d3 == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = d4 - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11804(m, d5)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d7
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bA = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bA
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bB = Fn9491(m, d8, bA<<4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bC = Z << 4
	bD = bB + bC
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(bD))) = eC
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(eb+bC)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto b
q:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dE != 6 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(u)+16)))
	if 57 < I {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I <= 47 {
		goto M
	}
N:
	J = u + 16
	n = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = base.B2i32(a0 == 45)
	a1 = J + K
	L = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		h = n
		goto e
	}
	a2 = v - K
	if 10 < a2 {
		h = n
		goto e
	}
	if base.B2i32(a2 == 10)&base.B2i32(51 <= L) != 0 {
		h = n
		goto e
	}
	N = L - 48
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if a0 == 45 {
		goto O
	}
	a3 = 1
P:
	if v != a3 {
		goto Q
	}
	w = N
R:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dH == 45 {
		goto S
	}
	if w < 0 {
		h = n
		goto e
	}
T:
	h = 1
e:
	if h == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	a9 = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = a9
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ba = Fn9491(m, dJ, a9<<4)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ba
	bb = 4
	bc = Q << (uint(bb) % 32)
	bd = ba + bc
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bd))) = dI
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(dL+bc)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	dM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if dM == be {
		goto U
	}
V:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bg
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bh = Fn9491(m, dP, bg<<4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bh
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	bi = 4
	bj = bf << (uint(bi) % 32)
	bk = bh + bj
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(bk))) = eA
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(dS+bj)+12)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(dT+dU<<(uint(bi)%32))+12)) = 1
	goto b
B:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(aY) {
		c = d
		goto c
	}
	if aY != 6 {
		goto W
	}
X:
	dB = Fn9406(m, l0, l2)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dB
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aZ + 12
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aZ | dD&1
	goto b
t:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(aW) {
		c = d
		goto c
	}
	if aW != 6 {
		goto Y
	}
Z:
	dy = Fn9406(m, l0, l2)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dy
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aX + 12
	goto b
r:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(aQ) {
		c = d
		goto c
	}
	if aQ != 6 {
		goto aa
	}
ab:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aR = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aR
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aS = Fn9491(m, dt, aR<<4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aS
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	aT = H << 4
	aU = aS + aT
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = dv
	*(*int64)(unsafe.Add(a, uint32(aU))) = ez
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(dw+aT)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aV + 12
	goto b
z:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dk != 6 {
		c = d
		goto c
	}
	dl = Fn9406(m, l0, l2)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dl
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	do = Fn11712(m, dn, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn9409(m, l0, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dr == 1 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aP + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aP
	goto b
y:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dd != 6 {
		c = d
		goto c
	}
	de = Fn9406(m, l0, l2)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = de
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	dh = Fn11712(m, dg, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn9409(m, l0, dh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aO + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aO
	goto b
A:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cW == 6 {
		goto ac
	}
	db = Fn9406(m, l0, l2)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = db
	goto b
v:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cK != 6 {
		c = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if cL == 1 {
		goto ad
	}
	ay = Fn11712(m, q, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	cP = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if cP&64 != 0 {
		goto ae
	}
	az = 262
af:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if cQ == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cR - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11804(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
l:
	aC = e
ag:
	cU = Fn9406(m, l0, aC)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cU
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aD + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aD
	goto b
s:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cm != 6 {
		c = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if cn == 92 {
		goto ah
	}
ai:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aj = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aj
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ak = Fn9491(m, cv, aj<<4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ak
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	al = E << 4
	am = ak + al
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(am))) = eq
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(cy+al)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = Fn11712(m, cz, an)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cC == 0 {
		goto aj
	}
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ap
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aq = Fn9491(m, cF, ap<<4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aq
	ar = ao << 4
	as = aq + ar
	if cB&64 != 0 {
		goto al
	}
	at = 262
am:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(as))) = k
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(cH+ar)+12)) = 0
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cI == 1 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = au + 4
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = au | cJ&3
	goto b
u:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ce != 6 {
		c = d
		goto c
	}
	Fn9408(m, l2)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn9406(m, l0, l2)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	cj = Fn11712(m, ci, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn9409(m, l0, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ad + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ad
	goto b
x:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if b6 != 6 {
		c = d
		goto c
	}
	Fn9408(m, l2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn9406(m, l0, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = Fn11712(m, ca, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn9409(m, l0, cb)
	a = m.M
	cd = m.ExcPending
	if cd == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ac
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ac + 4
		goto b
	}
a:
	return 0
ah:
	co = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = co - 1
	j = Fn9490(m, p&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ae = j + 16
	if p != 0 {
		goto an
	}
ao:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ae))) = uint8(af)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if cq == af {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cr - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11804(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cu&64 != 0 {
		goto ap
	}
	ai = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ai
	goto ai
an:
	base.MemoryCopy(m, ae, D+17, p)
	goto ao
ap:
	ai = 6
	goto aq
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cE = Fn11775(m, k+16, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cE
	goto ak
al:
	at = 6
	goto am
ad:
	av = q + 16
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aw != 0 {
		goto ar
	}
as:
	aC = l2
	goto ag
ar:
	r = av
at:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cN)
	ax = r + 1
	if uint32(ax) < uint32(av+aw) {
		r = ax
		goto at
	}
	goto as
ae:
	az = 6
	goto af
ac:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = b + 16
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 0
	if aF == F {
		G = F
		goto n
	}
	s = aF
au:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(s+(aE-1)))))
	if 58 != cX {
		goto av
	}
	G = aE + s - 1
n:
	if G != 0 {
		c = d
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch cY - 7 {
	case 0:
		goto aw
	default:
		t = 0
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 9:
		goto aA
	}
j:
	l = t
h:
	if l != 0 {
		c = d
		goto c
	}
	c3 = 59
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(c3)
	Fn9408(m, l2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn9406(m, l0, l2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c5
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = Fn11712(m, c7, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9409(m, l0, c8)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aN + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aN
	goto b
av:
	aG = s - 1
	if aG != 0 {
		s = aG
		goto au
	}
	G = F
	goto n
o:
	l = 0
	goto h
aB:
	bL = 7382928537225225588
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bM = 56
	bN = 65280
	bO = 40
	bP = 16711680
	bQ = 24
	bR = 4278190080
	bS = 8
	bT = f<<(uint(bM)%64) | f&bN<<(uint(bO)%64) | (f&bP<<(uint(bQ)%64) | f&bR<<(uint(bS)%64)) | (int64(uint64(f)>>(uint(bS)%64))&bR | int64(uint64(f)>>(uint(bQ)%64))&bP | (int64(uint64(f)>>(uint(bO)%64))&bN | int64(uint64(f)>>(uint(bM)%64))))
	if bT == bL {
		goto aC
	}
	b3 = bT
	b4 = bL
aD:
	if uint64(b3) < uint64(b4) {
		goto aE
	}
	aK = 1
aF:
	aL = aK
aG:
	if aL != 0 {
		goto aH
	}
	aM = 4
aI:
	t = aM
	goto j
ay:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(b+24))))
	if ex^8387223540435154278|(ey^1735549279) == 0 {
		goto aJ
	}
	aJ = 0
aK:
	l = aJ
	goto h
az:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ew = *(*int64)(unsafe.Add(a, uint32(b+21)))
	if ev^7887331678378423654|(ew^8315740999501313390) != 0 {
		goto aB
	}
	l = 4
	goto h
ax:
	et = *(*int64)(unsafe.Add(a, uint32(b)+16))
	eu = *(*int64)(unsafe.Add(a, uint32(b+19)))
	l = base.B2i32(et^7162263159186809444|(eu^7310597164893758815) == 0)
	goto h
aA:
	er = *(*int64)(unsafe.Add(a, uint32(b)+16))
	es = *(*int64)(unsafe.Add(a, uint32(b+24)))
	if er^7594869303379518823|(es^8318818622741177710) != 0 {
		goto o
	}
	l = 1
	goto h
aw:
	aH = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aI = b + 19
	c0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cZ^1920235621|(c0^1952670066) == 0 {
		t = aH
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if c1^1886220131|(c2^1952670064) == 0 {
		t = aH
		goto j
	}
	goto o
aJ:
	aJ = 4
	goto aK
aC:
	bU = 7450489111559956339
	g = *(*int64)(unsafe.Add(a, uint32(b+21)))
	bV = 56
	bW = 65280
	bX = 40
	bY = 16711680
	bZ = 24
	b0 = 4278190080
	b1 = 8
	b2 = g<<(uint(bV)%64) | g&bW<<(uint(bX)%64) | (g&bY<<(uint(bZ)%64) | g&b0<<(uint(b1)%64)) | (int64(uint64(g)>>(uint(b1)%64))&b0 | int64(uint64(g)>>(uint(bZ)%64))&bY | (int64(uint64(g)>>(uint(bX)%64))&bW | int64(uint64(g)>>(uint(bV)%64))))
	if b2 == bU {
		aL = 0
		goto aG
	}
	b3 = b2
	b4 = bU
	goto aD
aE:
	aK = -1
	goto aF
aH:
	aM = 0
	goto aI
aa:
	Fn11647(m, l2)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto ab
Y:
	Fn11647(m, l2)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto Z
W:
	Fn11647(m, l2)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto X
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bl = R + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bl
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bm = Fn9491(m, dV, bl<<4)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bm
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	bn = R << 4
	bo = bm + bn
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = dX
	*(*int64)(unsafe.Add(a, uint32(bo))) = eB
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(dY+bn)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto b
M:
	if I != 45 {
		goto g
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if uint32((dF-58)&255) < 246 {
		goto g
	}
	goto N
O:
	a3 = 2
	goto P
Q:
	a4 = K ^ -1 + v
	a5 = N
	O = a1 + 1
aL:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a6 = (dG - 48) & 255
	if 9 < uint32(a6) {
		h = n
		goto e
	}
	P = a5*10 + a6
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	a7 = 1
	a8 = a4 - a7
	if a8 != 0 {
		a4 = a8
		a5 = P
		O = O + a7
		goto aL
	}
	w = P
	goto R
S:
	if w-1 < 0 {
		h = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0 - w
	goto T
U:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dO = Fn11775(m, x+16, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dO
	goto V
E:
	if S != 45 {
		goto f
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if uint32((d0-58)&255) < 246 {
		goto f
	}
	goto F
G:
	bs = 2
	goto H
I:
	bt = U ^ -1 + z
	bu = W
	X = bq + 1
aM:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bv = (d1 - 48) & 255
	if 9 < uint32(bv) {
		i = o
		goto d
	}
	Y = bu*10 + bv
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	bw = 1
	bx = bt - bw
	if bx != 0 {
		bt = bx
		bu = Y
		X = X + bw
		goto aM
	}
	A = Y
	goto J
K:
	if A-1 < 0 {
		i = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0 - A
	goto L
C:
	Fn11647(m, l2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	bF = ed
	goto D
}
func Fn9727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, x, b, o, y, c, z, A, p, d, e, f, B, q, g, h int32
	var i, r, s, t, j, u, k, v, w, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto d
	}
e:
	l = 0
b:
	return l
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = x
	o = n << 4
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if y == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == l1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z != A {
		goto a
	}
	p = 1
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == e {
		l = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != B {
		goto a
	}
	q = 16
	g = 0
	if f == g {
		k = g
		goto c
	}
	h = d + q
	i = e + q
	r = f
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s == t {
		goto h
	}
	k = s - t
c:
	if k == 0 {
		l = p
		goto b
	}
a:
	v = 16
	w = o - v
	if w != 0 {
		b = b + v
		o = w
		goto f
	}
	goto e
h:
	j = 1
	u = r - j
	if u != 0 {
		h = h + j
		i = i + j
		r = u
		goto g
	}
	k = g
	goto c
}
func Fn12448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bQ, b, A, bR, bS, bT, v, bU, bV, bW, bX, B, bY, w, bZ, b0 int32
	var b1, aD, d, b2, b3, b4, b5, b6, C, b7, X, b8, b9, ca, cb, cc int32
	var cd, r, Y, ce, aE, aF, aG, aH, cf, cg, ch, ci, aI, cj, ck, aJ int32
	var Z, cl, D, aa, aK, cm, x, cn, aL, ab, aM, co, E, aN, aO, ac int32
	var aP, ad, aQ, cp, cq, cr, f, cs, ct, aR, cu, cv, cw, ae, aS, cx int32
	var af, cy, aT, cz, cA, cB, ag, aU, cC, ah, aV, aW, cD, aX, cE, cF int32
	var cG, cH, cI, cJ, cK, l, aY, F, ai, aj, ak, aZ, cL, a0, y, a1 int32
	var cM, a2, a3, cN, cO, cP, a4, cQ, al, g, cR, G, a5, am, an, a6 int32
	var cS, a7, H, cT, ao, a8, ap, aq, a9, cU, ba, I, cV, cW, bb, cX int32
	var cY, cZ, ar, bc, c0, J, bd, c1, c2, n, c3, be, K, as, at, au int32
	var bf, c4, bg, z, bh, c5, c6, c7, c8, c9, da, bi, L, db, bj, bk int32
	var dc, N, c, bl, bm, O, s, bn, dd, de, df, dg, dh, di, dj, bo int32
	var bp, dk, dl, dm, dn, do, dp, dq, dr, ds, av, aw, P, dt, du, ax int32
	var dv, dw, dx, Q, R, bq, dy, dz, dA, br, bs, bt, S, t, bu, dB int32
	var dC, dD, dE, dF, dG, bv, bw, dH, dI, bx, dJ, by, dK, bz, dL, dM int32
	var dN, dO, dP, bA, dQ, dR, bB, i, dS, dT, dU, dV, dW, dX, dY, bC int32
	var dZ, u, ay, d0, bD, bE, bF, bG, d1, d2, d3, d4, bH, e, T, bI int32
	var d5, bJ, o, d6, d7, bK, p, d8, bL, d9, ea, bM, eb, ec, U, ed int32
	var az, j, k, ee, q, aA, ef, eg, aB, bN, eh, V, ei, ej, W, ek int32
	var aC, el, em, en, eo, bO, ep, eq, er, es, et, eu, ev, ew, ex, bP int32
	var h int32
	_ = eu
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	if l0 == 0 {
		h = b
		goto b
	}
	if l1 == 0 {
		h = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		h = b
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bR == 0 {
		goto Q
	}
	bB = 0
	i = Fn12496(m, A, bB, l1, bB)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if i == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch dU - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bC != 0 {
		u = bC
		goto q
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = dZ
q:
	ay = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ay == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = i
V:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if d0 == 3 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bD == 0 {
		goto B
	}
	bE = 65535
	bF = *(*int32)(unsafe.Add(a, uint32(bD)+28))
	if uint32(bE) <= uint32(bF) {
		goto W
	}
	bG = bF
X:
	*(*uint16)(unsafe.Add(a, uint32(i)+56)) = uint16(bG)
B:
	d1 = Fn12314(m, l0, i)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 < 0 {
		goto Y
	}
	if l2 == 0 {
		h = b
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH == 0 {
		h = b
		goto b
	}
	e = bH
	T = l2 + 4
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bJ = 0
	o = Fn12492(m, d5, bJ, e, bJ)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if o == 0 {
		goto aa
	}
	bK = 0
	if bI != 0 {
		aB = bK
		bN = bI
		goto C
	}
	p = 0
	if e == p {
		q = p
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch d8 | 32 - 99 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		q = p
	case 6:
		j = 8631141
		k = e
		goto c
	case 10:
		goto ad
	case 11:
		goto ae
	case 15:
		goto af
	case 16:
		goto ag
	}
d:
	if q == 0 {
		goto ah
	}
	aA = Fn12689(m, e)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if aA != 0 {
		aB = aA
		bN = aA
		goto C
	}
	Fn12391(m, l0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
r:
	bP = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if bP != 0 {
		e = bP
		T = T + 8
		goto Z
	}
	h = b
b:
	m.G0 = h + 112
	return
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bS == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if bT != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if v != 0 {
		goto ai
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	B = 0
	Fn12393(m, l0, 4, 94, 2, B, B, B, B, 9291662, b+32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
f:
	w = Fn12467(m, l1, b+44)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if w == 0 {
		goto ak
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = 0
	d = Fn12496(m, b1, aD, w, aD)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if d == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C == 0 {
		goto am
	}
	X = C
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch b8 - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	if C != 0 {
		r = C
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = cd
s:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if Y == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = d
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ce == 3 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aE == 0 {
		goto D
	}
	aF = 65535
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if uint32(aF) <= uint32(aG) {
		goto as
	}
	aH = aG
at:
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(aH)
D:
	cf = Fn12314(m, l0, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf < 0 {
		goto au
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	if Z == 0 {
		goto av
	}
aw:
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = 0
	if Z == aa {
		x = aa
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if aK == 0 {
		x = aa
		goto E
	}
	cm = Fn12299(m, aK, w, D)
	a = m.M
	x = cm
E:
	if x == 0 {
		goto ax
	}
	aN = x
ay:
	aO = l2 + 8
	ac = aN
	aP = base.B2i32(x != 0)
az:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	if cp == 1 {
		goto aA
	}
	al = ad
aB:
	if al != 0 {
		goto aC
	}
aD:
	if aP == 0 {
		c = b
		goto j
	}
	L = 0
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(db)+48))
	if bj == L {
		N = L
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+40))
	if bk == 0 {
		N = L
		goto F
	}
	dc = Fn12299(m, bk, w, D)
	a = m.M
	N = dc
F:
	if N != 0 {
		ac = N
		aP = L
		goto az
	}
	c = b
j:
	if l2 == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bl == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bm == 0 {
		goto k
	}
	O = l2 + 8
	s = bl
	bn = bm
aE:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if dd != 120 {
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if de != 109 {
		goto h
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if df != 108 {
		goto h
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if dg != 110 {
		goto h
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dh != 115 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn12449(m, l0, s, bn, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
h:
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if bo == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if bp != 0 {
		O = O + 8
		s = bo
		bn = bp
		goto aE
	}
k:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dl = Fn12520(m, d, dk, c+48)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl < 0 {
		goto aF
	}
aG:
	do = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if do != 0 {
		goto t
	}
	if X == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dq = Fn12520(m, X, dp, c+48)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if 0 <= dq {
		goto t
	}
	Fn12391(m, l0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aw == 0 {
		Q = av
		goto G
	}
	if av != 0 {
		Q = av
		goto G
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	Fn12393(m, l0, 3, 201, 1, aw, P, P, P, 9325479, c)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = Fn12471(m, d, 0, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax
	if ax != 0 {
		R = ax
		goto aH
	}
	Fn12391(m, l0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = dx
G:
	if Q == 0 {
		goto i
	}
	R = Q
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bq == 0 {
		goto i
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dy == 0 {
		goto aI
	}
aJ:
	if d == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = 1
	if uint32(br) < uint32(dA-br) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
i:
	if l2 == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bt == 0 {
		goto l
	}
	S = l2 + 8
	t = bs
	bu = bt
aK:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dB != 120 {
		goto m
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dC != 109 {
		goto m
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if dD != 108 {
		goto m
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if dE != 110 {
		goto m
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dF == 115 {
		goto aL
	}
m:
	Fn12449(m, l0, t, bu, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if bv == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if bw != 0 {
		S = S + 8
		t = bv
		bu = bw
		goto aK
	}
l:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if dH == 0 {
		goto H
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if dI&1 != 0 {
		goto H
	}
	bx = l0 + 108
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	by = Fn12648(m, bx, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if 0 < by {
		goto I
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bz
	if bz <= by {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
I:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = Fn12644(m, bx, dL)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dM & dO
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dP | 1
H:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bA == 0 {
		h = c
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[dQ].(func(*base.Module, int32))(m, bA)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	h = c
	goto b
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if bU != 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if bV != 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if bW != 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if bX != 0 {
		goto f
	}
	goto aj
a:
	return
ak:
	Fn12391(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	h = b
	goto b
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b4 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[b4].(func(*base.Module, int32))(m, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn12391(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	h = b
	goto b
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = b7
	goto an
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+48))
	r = cc
	goto s
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	r = ca
	goto s
aq:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	goto ar
as:
	aH = aF
	goto at
au:
	Fn12516(m, d)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn12477(m, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI == 0 {
		h = b
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[cj].(func(*base.Module, int32))(m, aI)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	h = b
	goto b
av:
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	if cl == 0 {
		c = b
		goto j
	}
	goto aw
ax:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	ab = 0
	if aL == ab {
		E = ab
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	if aM == 0 {
		E = ab
		goto J
	}
	co = Fn12299(m, aM, w, D)
	a = m.M
	E = co
J:
	if E == 0 {
		c = b
		goto j
	}
	aN = E
	goto ay
aA:
	cq = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	if cq == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cr == 0 {
		goto n
	}
	if ad == 0 {
		goto n
	}
	f = ad
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if cs == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ae = 0
	if aR == ae {
		af = ae
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	if aS == 0 {
		af = ae
		goto K
	}
	cx = Fn12298(m, aS, cv, cw, cu)
	a = m.M
	af = cx
K:
	if af != f {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(cy)+44))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ag = 0
	if aT == ag {
		ah = ag
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	if aU == 0 {
		ah = ag
		goto L
	}
	cC = Fn12298(m, aU, cA, cB, cz)
	a = m.M
	ah = cC
L:
	if ah != 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if aV != 0 {
		goto aN
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = Fn12689(m, cI)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	l = cJ
aO:
	if l == 0 {
		goto v
	}
	if l2 == 0 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aY == 0 {
		goto M
	}
	F = aY
	ai = aO
aP:
	if F == l {
		goto aQ
	}
	if F == 0 {
		goto aR
	}
	if l == 0 {
		goto aS
	}
	aj = F
	ak = l
aT:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aZ != cL {
		goto aU
	}
	a0 = 1
	if aZ != 0 {
		aj = aj + a0
		ak = ak + a0
		goto aT
	}
	y = 1
o:
	if y != 0 {
		goto aV
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a1 != 0 {
		F = a1
		ai = ai + 8
		goto aP
	}
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	a3 = 0
	Fn12393(m, l0, 4, 538, 2, l, a2, a3, a3, 9306391, b+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
aV:
	cO = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[cO].(func(*base.Module, int32))(m, l)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if a4 != 0 {
		f = a4
		goto aM
	}
n:
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	al = cQ
	goto aB
v:
	Fn12391(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto n
aN:
	aW = Fn12689(m, aV)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if aW == 0 {
		goto v
	}
	aX = Fn12703(m, aW, 9159778)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aX == 0 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cG = Fn12703(m, aX, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	l = cG
	goto aO
aQ:
	y = 1
	goto o
aR:
	y = 0
	goto o
aS:
	y = 0
	goto o
aU:
	y = 0
	goto o
aC:
	g = al
aW:
	cR = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if cR == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if G != 0 {
		goto aX
	}
aY:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = 8527647
	if ao == a8 {
		goto aZ
	}
	if ao == 0 {
		goto a0
	}
	ap = ao
	aq = a8
a1:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a9 != cU {
		goto a2
	}
	ba = 1
	if a9 != 0 {
		ap = ap + ba
		aq = aq + ba
		goto a1
	}
	I = 1
w:
	if I != 0 {
		goto N
	}
a3:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cV&4 == 0 {
		goto g
	}
N:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(cW)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+60))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ar = 0
	if bb == ar {
		J = ar
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	if bc == 0 {
		J = ar
		goto O
	}
	c0 = Fn12298(m, bc, cY, cZ, cX)
	a = m.M
	J = c0
O:
	if J != 0 {
		goto a4
	}
	bd = 0
a5:
	if bd != 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	n = Fn12464(m, c1, c2, b+48, 50)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if n != 0 {
		goto a6
	}
	Fn12391(m, l0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c = b
	goto j
g:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bi != 0 {
		g = bi
		goto aW
	}
	goto aD
aX:
	a5 = 8527647
	if G == a5 {
		goto a7
	}
	if G == 0 {
		goto a8
	}
	am = G
	an = a5
a9:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a6 != cS {
		goto ba
	}
	a7 = 1
	if a6 != 0 {
		am = am + a7
		an = an + a7
		goto a9
	}
	H = 1
x:
	if H != 0 {
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if cT != 0 {
		goto a3
	}
	goto aY
a7:
	H = 1
	goto x
a8:
	H = 0
	goto x
ba:
	H = 0
	goto x
aZ:
	I = 1
	goto w
a0:
	I = 0
	goto w
a2:
	I = 0
	goto w
a4:
	bd = base.B2i32(g != J)
	goto a5
P:
	if n == b+48 {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n == c8 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[c9].(func(*base.Module, int32))(m, n)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto g
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	Fn12449(m, l0, n, c6, D)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto P
a6:
	if l2 == 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if be == 0 {
		goto y
	}
	K = be
	as = aO
bb:
	if K == n {
		goto bc
	}
	if K == 0 {
		goto bd
	}
	if n == 0 {
		goto be
	}
	at = K
	au = n
bf:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bf != c4 {
		goto bg
	}
	bg = 1
	if bf != 0 {
		at = at + bg
		au = au + bg
		goto bf
	}
	z = 1
p:
	if z != 0 {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	if bh != 0 {
		K = bh
		as = as + 8
		goto bb
	}
	goto y
bc:
	z = 1
	goto p
bd:
	z = 0
	goto p
be:
	z = 0
	goto p
bg:
	z = 0
	goto p
aF:
	Fn12391(m, l0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aG
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dz == 0 {
		goto i
	}
	goto aJ
R:
	Fn12391(m, l0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	h = b
	goto b
T:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	u = dY
	goto q
S:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	u = dW
	goto q
U:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	goto V
W:
	bG = bE
	goto X
Y:
	Fn12516(m, i)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn12477(m, i)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	h = b
	goto b
aa:
	Fn12391(m, l0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto r
z:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if ek&8 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aC == 0 {
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if el != 3 {
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if em != 0 {
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bO = Fn12621(m, en, eo, o)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if bO < 0 {
		goto bh
	}
	if bO == 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	es = *(*int32)(unsafe.Add(a, uint32(o)+12))
	et = *(*int32)(unsafe.Add(a, uint32(es)+40))
	eu = Fn12619(m, l0+108, er, et, o)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
e:
	if W == 0 {
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[ew].(func(*base.Module, int32))(m, W)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto r
C:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = Fn12486(m, eh, bN)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	if V == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = V
	W = aB
	goto z
c:
	ee = Fn12695(m, k+1, j)
	a = m.M
	q = base.B2i32(ee == 0)
	goto d
A:
	j = az
	k = e
	goto c
ag:
	az = 8908739
	goto A
af:
	az = 8401890
	goto A
ae:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ec&223 != 79 {
		q = p
		goto d
	}
	U = e + 2
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch ed | 32 - 104 {
	case 0:
		j = 8771772
		k = U
		goto c
	default:
		q = p
		goto d
	case 10:
		goto bj
	case 11:
		goto bk
	case 15:
		goto bl
	}
ad:
	az = 8830215
	goto A
ac:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch ea | 32 - 101 {
	case 0:
		goto bm
	default:
		q = p
		goto d
	case 4:
		j = 8929616
		k = e + 1
		goto c
	}
ab:
	bL = e + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch d9 | 32 - 104 {
	case 0:
		j = 8930898
		k = bL
		goto c
	default:
		q = p
		goto d
	case 7:
	}
	j = 8493729
	k = bL
	goto c
bm:
	bM = e + 2
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch eb | 32 - 99 {
	case 0:
		j = 8807883
		k = bM
		goto c
	default:
		q = p
		goto d
	case 3:
	}
	j = 8619674
	k = bM
	goto c
bl:
	j = 8630958
	k = U
	goto c
bk:
	j = 8868947
	k = U
	goto c
bj:
	j = 8773162
	k = U
	goto c
ah:
	W = bK
	goto z
bi:
	Fn12391(m, l0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	W = aB
	goto z
bh:
	Fn12391(m, l0)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aw, ba, bb, c4, ax, c5, l, c6, bc, c7, c8, bd, be, c9, bf int32
	var d, bg, bh, ay, bi, bj, bk, da, p, bl, F, bm, db, bn, G, dc int32
	var az, dd, de, bo, df, bp, aA, bq, br, bs, H, aB, dg, bt, I, ab int32
	var q, dh, J, di, dj, bu, bv, bw, aC, r, dk, bx, by, bz, bA, aD int32
	var dl, K, dm, bB, k, bC, aE, dn, do, ac, aF, v, n, ad, y, dp int32
	var bD, ae, bE, aG, aH, af, dq, ag, dr, bF, aI, z, L, aJ, bG, bH int32
	var ds, dt, N, O, ah, bI, s, du, bJ, dv, P, aK, aL, bK, dw, bL int32
	var bM, dx, c, dy, ai, dz, dA, dB, aM, aN, bN, bO, dC, bP, bQ, dD int32
	var dE, bR, dF, bS, dG, b, dH, bT, dI, dJ, dK, dL, dM, bU, dN, bV int32
	var dO, bW, dP, bX, dQ, bY, dR, bZ, dS, b0, dT, b1, dU, dV, b2, dW int32
	var b3, dX, b4, dY, b5, dZ, b6, d0, b7, d1, b8, d2, b9, d3, ca, d4 int32
	var cb, d5, cc, d6, cd, d7, ce, d8, cf, cg, d9, ch, ea, ci, eb, cj int32
	var ec, ck, ed, cl, ee, cm, ef, cn, eg, co, cp, eh, ei, cq, ej, ek int32
	var cr, el, cs, em, ct, en, cu, eo, ep, cv, eq, cw, er, cx, es, et int32
	var aj, eu, ev, cy, ew, ex, aO, cz, ey, cA, ak, ez, aP, eA, cB, aQ int32
	var eB, Q, aR, cC, w, cD, cE, al, eC, eD, eE, cF, eF, aS, aT, eG int32
	var t, eH, cG, cH, aU, eI, eJ, eK, eL, cI, eM, cJ, am, aV, an, cK int32
	var eN, eO, cL, cM, cN, ao, eP, aW, u, aX, eQ, eR, ap, aY, x, o int32
	var aq, A, eS, cO, ar, cP, aZ, a0, as, eT, at, eU, cQ, a1, B, R int32
	var a2, cR, cS, eV, eW, S, T, au, cT, U, eX, cU, eY, cV, eZ, e0 int32
	var cW, e1, cX, e2, cY, e3, cZ, C, D, E, a3, f, g, h, i, j int32
	var e4, a4, a5, a6, a7, e5, c0, c1, c2, e6, a8, a9, av, c3, V, W int32
	var X, e7, e8, e9, fa int32
	var Y, Z, aa int64
	_ = dB
	e = 0
	aw = 1
	if l2 == e {
		av = aw
		goto k
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
	if l0 == ba {
		av = aw
		goto k
	}
	if l1 == 0 {
		goto V
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ax == 0 {
		goto W
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[83]))
	l = m.T0[c5].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if l == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l))) = Y
	bc = Fn12562(m, l, l0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if bc != 0 {
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c8 == 0 {
		d = l
		goto s
	}
	bd = 0
	be = Fn12689(m, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if be != 0 {
		goto Z
	}
	bf = -1
aa:
	f = 0
	g = bd
	h = bf
	i = be
	j = l
b:
	Fn12563(m, j)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	a4 = f
	a5 = g
	a6 = h
	a7 = i
ab:
	if a4 != 0 {
		goto ac
	}
t:
	if a5 == 0 {
		a8 = a6
		a9 = a7
		goto u
	}
	c0 = a5
	c1 = a6
	c2 = a7
ad:
	Fn12563(m, c0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	a8 = c1
	a9 = c2
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9
	av = a8
k:
	return av
d:
	e7 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[e7].(func(*base.Module, int32))(m, X)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[e9].(func(*base.Module, int32))(m, V)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	return W
v:
	c3 = 0
	V = c3
	W = -1
	X = c3
	goto d
V:
	bb = Fn12689(m, l0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if bb == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	return 0
a:
	return 0
ae:
	return -1
s:
	bg = 9215678
	bh = 0
	if l1 == bh {
		goto l
	}
	ay = Fn28022(m, bg)
	a = m.M
	if ay <= 0 {
		goto af
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bi == 0 {
		goto l
	}
	bj = 0
	if bj < ay {
		goto ag
	}
	bk = bj
ah:
	da = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	p = l1
	bl = bi
ai:
	if bl&255 != da {
		goto w
	}
	if p == bg {
		goto aj
	}
	F = 0
ak:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p+F))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[84]))))
	if bm != db {
		goto w
	}
	if F == bk-1 {
		goto al
	}
	if bm != 0 {
		F = F + 1
		goto ak
	}
	G = p
f:
	if G == 0 {
		goto am
	}
	bM = -1
	dx = *(*int32)(unsafe.Add(a, _consts[83]))
	c = m.T0[dx].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if c == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	ai = Fn12562(m, c, l1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if ai != 0 {
		goto ao
	}
	if ax == 0 {
		goto ap
	}
	dG = *(*int32)(unsafe.Add(a, _consts[83]))
	b = m.T0[dG].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if b == 0 {
		C = c
		D = bM
		E = e
		goto e
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI == bT {
		goto aq
	}
	ce = Fn12576(m, d)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if ce != 0 {
		goto ar
	}
	cf = -1
as:
	f = c
	g = b
	h = cf
	i = ce
	j = d
	goto b
W:
	d = e
	goto s
X:
	a8 = -1
	a9 = e
	goto u
Y:
	c0 = l
	c1 = bc
	c2 = e
	goto ad
Z:
	bf = bd
	goto aa
l:
	G = bh
	goto f
af:
	G = l1
	goto f
ag:
	bk = ay
	goto ah
w:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bn != 0 {
		p = p + 1
		bl = bn
		goto ai
	}
	goto l
aj:
	G = p
	goto f
al:
	G = p
	goto f
am:
	Fn12563(m, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dd == az {
		goto at
	}
	if l0 == 0 {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bp == 0 {
		goto x
	}
	aA = l0
	bq = bp
au:
	if 35 == bq {
		goto av
	}
	br = aA + 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs != 0 {
		aA = br
		bq = bs
		goto au
	}
x:
	H = 0
aw:
	if H != 0 {
		goto ax
	}
	bt = l0
	I = az
ay:
	ab = -1
	q = Fn12571(m, bt, ab)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if q == 0 {
		V = 0
		W = ab
		X = I
		goto d
	}
	J = 0
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if di == J {
		P = J
		goto y
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if dj == 47 {
		P = J
		goto y
	}
	if l1 == 0 {
		goto az
	}
	bu = Fn28022(m, l1)
	a = m.M
	bv = 0
	if bv < bu {
		goto aA
	}
	bw = bv
aB:
	aC = bw
aC:
	if aC <= 0 {
		k = J
		goto m
	}
	r = aC
aD:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r+l1-1))))
	if dk != 47 {
		goto aE
	}
	if q == 0 {
		goto aF
	}
	by = Fn28022(m, q)
	a = m.M
	bz = 0
	if bz < by {
		goto aG
	}
	bA = bz
aH:
	aD = bA
aI:
	dl = *(*int32)(unsafe.Add(a, _consts[83]))
	K = m.T0[dl].(func(*base.Module, int32) int32)(m, aD+r+1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if K == 0 {
		goto aJ
	}
	if r != 0 {
		goto aK
	}
aL:
	bB = aD + 1
	if bB == 0 {
		k = K
		goto m
	}
	base.MemoryCopy(m, r+K, q, bB)
	k = K
m:
	bC = 0
	if k == bC {
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aE != 0 {
		goto aM
	}
z:
	P = k
y:
	if P != 0 {
		goto aN
	}
	aK = 0
aO:
	if P != 0 {
		goto aP
	}
	aL = q
aQ:
	if H != 0 {
		goto aR
	}
	bL = aL
aS:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL
	V = aK
	W = 0
	X = I
	goto d
at:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if de == 0 {
		av = aw
		goto k
	}
	bo = Fn12689(m, l1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if bo == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo
	return 0
av:
	H = aA
	goto aw
ax:
	aB = Fn12688(m, l0, H-l0)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if aB == 0 {
		goto v
	}
	bt = aB
	I = aB
	goto ay
az:
	aC = 0
	goto aC
aA:
	bw = bu
	goto aB
aE:
	bx = 1
	if bx < r {
		r = r - bx
		goto aD
	}
	k = J
	goto m
aF:
	aD = 0
	goto aI
aG:
	bA = by
	goto aH
aJ:
	V = q
	W = ab
	X = I
	goto d
aK:
	base.MemoryCopy(m, K, l1, r)
	goto aL
aM:
	if aE == 47 {
		goto aT
	}
	ac = k
	aF = aE
aU:
	if aF&255 == 0 {
		s = ac
		goto g
	}
	v = ac
	n = ac
	ad = aF
	y = bC
A:
	switch ad&255 - 46 {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
	}
B:
	aI = y + 1
aX:
	z = v
	L = n + 1
	aJ = ad
aY:
	bG = aJ & 255
	if bG != 0 {
		goto aZ
	}
	N = z
	O = L - 1
	ah = aI
n:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bI != 0 {
		v = N
		n = O
		ad = bI
		y = ah
		goto A
	}
	s = N
g:
	if uint32(k) < uint32(s) {
		bJ = s
		goto a0
	}
	du = 46
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(du)
	bJ = s + 1
a0:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dv)
	goto z
aT:
	dn = 47
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	ac = k + 1
	aF = do
	goto aU
aV:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch bD - 46 {
	case 0:
		goto a1
	case 1:
		bF = 2
		goto C
	default:
	}
	if bD == 0 {
		s = v
		goto g
	}
	goto B
aW:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	n = n + 1
	ad = dp
	goto A
C:
	N = v
	O = n + bF
	ah = y
	goto n
a1:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if ae != 0 {
		goto a2
	}
	bE = 0
a3:
	if bE != 0 {
		goto B
	}
	if 0 < y {
		goto a4
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dr != 47 {
		aI = y
		goto aX
	}
	if ae == 0 {
		s = v
		goto g
	}
	bF = 3
	goto C
a2:
	bE = base.B2i32(ae != 47)
	goto a3
a4:
	aG = v - 1
	if uint32(aG) <= uint32(k) {
		ag = aG
		goto D
	}
	aH = aG
a5:
	af = aH - 1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dq == 47 {
		ag = aH
		goto D
	}
	if uint32(k) < uint32(af) {
		aH = af
		goto a5
	}
	ag = af
D:
	if ae == 0 {
		s = ag
		goto g
	}
	N = ag
	O = n + 3
	ah = y - 1
	goto n
a6:
	dt = 47
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(dt)
	N = z + 1
	O = L
	ah = aI
	goto n
aZ:
	if bG == 47 {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aJ)
	bH = 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	z = z + bH
	L = L + bH
	aJ = ds
	goto aY
aN:
	aK = q
	goto aO
aP:
	aL = P
	goto aQ
aR:
	bK = Fn12703(m, aL, H)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bK == 0 {
		V = aK
		W = ab
		X = I
		goto d
	}
	bL = bK
	goto aS
e:
	a3 = 0
	if d == a3 {
		a4 = C
		a5 = a3
		a6 = D
		a7 = E
		goto ab
	}
	f = C
	g = a3
	h = D
	i = E
	j = d
	goto b
an:
	C = 0
	D = bM
	E = e
	goto e
ao:
	Fn12563(m, c)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = base.B2i32(ai < 0)
	if ai < 0 {
		goto a7
	}
	aM = 1
a8:
	if ai < 0 {
		goto a9
	}
	aN = 0
	if ax == aN {
		C = aN
		D = aM
		E = e
		goto e
	}
	bN = 0
	bO = Fn12576(m, d)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if bO != 0 {
		goto ba
	}
	bP = -1
bb:
	f = aN
	g = bN
	h = bP
	i = bO
	j = d
	goto b
a7:
	aM = -1
	goto a8
a9:
	C = 0
	D = aM
	E = e
	goto e
ba:
	bP = bN
	goto bb
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bQ != 0 {
		goto bc
	}
bd:
	bR = Fn12576(m, c)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bR != 0 {
		goto be
	}
	bS = -1
bf:
	C = c
	D = bS
	E = bR
	goto e
bc:
	dD = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[dD].(func(*base.Module, int32))(m, bQ)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto bd
be:
	bS = 0
	goto bf
c:
	cY = Fn12576(m, b)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if cY != 0 {
		goto bg
	}
	cZ = -1
bh:
	f = c
	g = b
	h = cZ
	i = cY
	j = d
	goto b
h:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg == 0 {
		goto E
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[85]))
	ch = m.T0[d9].(func(*base.Module, int32) int32)(m, cg)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	if ch != 0 {
		goto E
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
aq:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dJ != 0 {
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dK != 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dL != 0 {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dM != 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU == 0 {
		goto bi
	}
	dN = *(*int32)(unsafe.Add(a, _consts[85]))
	bV = m.T0[dN].(func(*base.Module, int32) int32)(m, bU)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV == 0 {
		f = c
		g = b
		h = -1
		i = e
		j = d
		goto b
	}
bi:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW != 0 {
		goto bj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bY == 0 {
		goto F
	}
	dR = *(*int32)(unsafe.Add(a, _consts[85]))
	bZ = m.T0[dR].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bZ
	if bZ != 0 {
		goto F
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b2 == 0 {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, _consts[85]))
	b3 = m.T0[dW].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b3
	if b3 != 0 {
		goto H
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bj:
	dP = *(*int32)(unsafe.Add(a, _consts[85]))
	bX = m.T0[dP].(func(*base.Module, int32) int32)(m, bW)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	if bX != 0 {
		goto G
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
F:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b0 == 0 {
		goto bk
	}
	dT = *(*int32)(unsafe.Add(a, _consts[85]))
	b1 = m.T0[dT].(func(*base.Module, int32) int32)(m, b0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1
	if b1 == 0 {
		f = c
		g = b
		h = -1
		i = e
		j = d
		goto b
	}
bk:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dV
	goto G
H:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if b4 != 0 {
		goto bl
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b6 != 0 {
		goto bm
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b8 != 0 {
		goto bn
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ca == 0 {
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[85]))
	cb = m.T0[d4].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	if cb == 0 {
		f = c
		g = b
		h = -1
		i = e
		j = d
		goto b
	}
i:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cc == 0 {
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[85]))
	cd = m.T0[d6].(func(*base.Module, int32) int32)(m, cc)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	if cd != 0 {
		goto c
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bl:
	dY = *(*int32)(unsafe.Add(a, _consts[85]))
	b5 = m.T0[dY].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	if b5 != 0 {
		goto i
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bm:
	d0 = *(*int32)(unsafe.Add(a, _consts[85]))
	b7 = m.T0[d0].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	if b7 != 0 {
		goto i
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bn:
	d2 = *(*int32)(unsafe.Add(a, _consts[85]))
	b9 = m.T0[d2].(func(*base.Module, int32) int32)(m, b8)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b9
	if b9 != 0 {
		goto i
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
ar:
	cf = 0
	goto as
E:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ci != 0 {
		goto bo
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ck == 0 {
		goto I
	}
	ed = *(*int32)(unsafe.Add(a, _consts[85]))
	cl = m.T0[ed].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cl
	if cl == 0 {
		f = c
		g = b
		h = -1
		i = e
		j = d
		goto b
	}
I:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cm == 0 {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, _consts[85]))
	cn = m.T0[ef].(func(*base.Module, int32) int32)(m, cm)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cn
	if cn != 0 {
		goto J
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bo:
	eb = *(*int32)(unsafe.Add(a, _consts[85]))
	cj = m.T0[eb].(func(*base.Module, int32) int32)(m, ci)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	if cj != 0 {
		goto I
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
J:
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co == 0 {
		goto bp
	}
	ei = *(*int32)(unsafe.Add(a, _consts[85]))
	cq = m.T0[ei].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	if cq == 0 {
		f = c
		g = b
		h = -1
		i = e
		j = d
		goto b
	}
bq:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cW == 0 {
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[85]))
	cX = m.T0[e1].(func(*base.Module, int32) int32)(m, cW)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cX
	if cX != 0 {
		goto c
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
K:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cU == 0 {
		goto L
	}
	eY = *(*int32)(unsafe.Add(a, _consts[85]))
	cV = m.T0[eY].(func(*base.Module, int32) int32)(m, cU)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	if cV != 0 {
		goto L
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
br:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs != 0 {
		goto bs
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu == 0 {
		goto bt
	}
	ep = *(*int32)(unsafe.Add(a, _consts[85]))
	cv = m.T0[ep].(func(*base.Module, int32) int32)(m, cu)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	if cv != 0 {
		goto M
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bu:
	ek = *(*int32)(unsafe.Add(a, _consts[85]))
	cr = m.T0[ek].(func(*base.Module, int32) int32)(m, cp)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cr
	if cr != 0 {
		goto K
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bp:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cp != 0 {
		goto bu
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eh == 0 {
		goto br
	}
	goto K
o:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aj != 0 {
		goto bv
	}
	aO = 2
bw:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cz != 0 {
		goto bx
	}
	cA = aO
by:
	ak = 0
	ez = *(*int32)(unsafe.Add(a, _consts[83]))
	aP = m.T0[ez].(func(*base.Module, int32) int32)(m, cA)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	if aP == 0 {
		goto bz
	}
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cB)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aQ == cB {
		t = ak
		goto p
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if eB == 0 {
		t = ak
		goto p
	}
	Q = ak
	aR = aQ
	cC = e
bA:
	w = cC
bB:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(w+aR))))
	if cD == 0 {
		t = Q
		goto p
	}
	if cD != 47 {
		goto bC
	}
	cE = w + 1
	if Q <= w {
		goto bD
	}
	aS = Q
	aT = aR
bE:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(w+aT+1))))
	if eG != 0 {
		Q = aS
		aR = aT
		cC = cE
		goto bA
	}
	t = aS
p:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(eH+t))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cH == cG {
		ao = t
		goto q
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if aU == 0 {
		ao = t
		goto q
	}
	if t != 0 {
		am = t
		aV = aU
		goto N
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eI != 0 {
		goto O
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eJ != 0 {
		goto O
	}
	am = 0
	aV = aU
N:
	an = 0
	cK = aV
bF:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(eN+am+an))) = uint8(cK)
	eO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cL = 1
	cM = an + cL
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(eO+an+cL))))
	if cN != 0 {
		an = cM
		cK = cN
		goto bF
	}
	ao = am + cM
q:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(eP+ao))) = uint8(aW)
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u == aW {
		goto P
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aX != 0 {
		goto bG
	}
P:
	goto c
bs:
	em = *(*int32)(unsafe.Add(a, _consts[85]))
	ct = m.T0[em].(func(*base.Module, int32) int32)(m, cs)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	if ct != 0 {
		goto o
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
M:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cw == 0 {
		goto Q
	}
	er = *(*int32)(unsafe.Add(a, _consts[85]))
	cx = m.T0[er].(func(*base.Module, int32) int32)(m, cw)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	if cx != 0 {
		goto Q
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bt:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eo == 0 {
		goto o
	}
	goto M
Q:
	et = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = et
	goto o
bv:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eu != 47 {
		ex = Fn28022(m, aj)
		a = m.M
		aO = ex + 2
		goto bw
	}
	ev = *(*int32)(unsafe.Add(a, _consts[85]))
	cy = m.T0[ev].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cy
	if cy != 0 {
		goto c
	}
	f = c
	g = b
	h = -1
	i = e
	j = d
	goto b
bx:
	ey = Fn28022(m, cz)
	a = m.M
	cA = ey + aO
	goto by
bz:
	f = c
	g = b
	h = -1
	i = ak
	j = d
	goto b
bC:
	w = w + 1
	goto bB
bD:
	al = Q
bH:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD+al))))
	*(*uint8)(unsafe.Add(a, uint32(eC+al))) = uint8(eE)
	cF = al + 1
	if w+1 != cF {
		al = cF
		goto bH
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = cE
	aT = eF
	goto bE
O:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eL = 47
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(eL)
	cI = 1
	eM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if cJ == 0 {
		ao = cI
		goto q
	}
	am = cI
	aV = cJ
	goto N
bG:
	if aX == 47 {
		goto bI
	}
	ap = u
	aY = aX
bJ:
	if aY&255 == 0 {
		U = ap
		goto j
	}
	x = ap
	o = ap
	aq = aY
	A = aW
R:
	switch aq&255 - 46 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
S:
	a1 = A + 1
bM:
	B = x
	R = o + 1
	a2 = aq
bN:
	cR = a2 & 255
	if cR != 0 {
		goto bO
	}
	S = B
	T = R - 1
	au = a1
r:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cT != 0 {
		x = S
		o = T
		aq = cT
		A = au
		goto R
	}
	U = S
j:
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(eX)
	goto P
bI:
	eQ = 47
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(eQ)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	ap = u + 1
	aY = eR
	goto bJ
bK:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch cO - 46 {
	case 0:
		goto bP
	case 1:
		cQ = 2
		goto T
	default:
	}
	if cO == 0 {
		U = x
		goto j
	}
	goto S
bL:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	o = o + 1
	aq = eS
	goto R
T:
	S = x
	T = o + cQ
	au = A
	goto r
bP:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if ar != 0 {
		goto bQ
	}
	cP = 0
bR:
	if cP != 0 {
		goto S
	}
	if 0 < A {
		goto bS
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if eU != 47 {
		a1 = A
		goto bM
	}
	if ar == 0 {
		U = x
		goto j
	}
	cQ = 3
	goto T
bQ:
	cP = base.B2i32(ar != 47)
	goto bR
bS:
	aZ = x - 1
	if uint32(aZ) <= uint32(u) {
		at = aZ
		goto U
	}
	a0 = aZ
bT:
	as = a0 - 1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eT == 47 {
		at = a0
		goto U
	}
	if uint32(u) < uint32(as) {
		a0 = as
		goto bT
	}
	at = as
U:
	if ar == 0 {
		U = at
		goto j
	}
	S = at
	T = o + 3
	au = A - 1
	goto r
bU:
	eW = 47
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(eW)
	S = B + 1
	T = R
	au = a1
	goto r
bO:
	if cR == 47 {
		goto bU
	}
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(a2)
	cS = 1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	B = B + cS
	R = R + cS
	a2 = eV
	goto bN
L:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	goto bq
bg:
	cZ = 0
	goto bh
ac:
	Fn12563(m, a4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn12969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, bt, bu, b, bv, bw, A, am, B, an, bx, by, i, C, D, E int32
	var ao, bz, ap, j, p, F, aq, bA, bB, bC, bD, bE, bF, ar, bG, bH int32
	var G, as, bI, bJ, g, bK, h, bL, H, I, at, bM, au, k, J, av int32
	var bN, bO, aw, bP, bQ, l, K, L, bR, ax, q, bS, ay, az, aA, bT int32
	var bU, aB, bV, n, N, O, bW, aC, r, bX, aD, aE, s, aF, bY, bZ int32
	var P, Q, b0, b1, aG, b2, aH, R, aI, aJ, b3, t, aK, b4, aL, aM int32
	var b5, b6, aN, b7, b8, aO, b9, S, aP, aQ, aR, ca, aS, aT, cb, aU int32
	var cc, u, f, cd, T, ce, v, cf, aV, aW, w, aX, cg, aY, U, V int32
	var ch, ci, aZ, cj, a0, a1, a2, ck, W, a3, cl, x, cm, cn, a4, a5 int32
	var X, a6, co, a7, cp, Y, cq, a8, cr, cs, ct, cu, cv, cw, a9, Z int32
	var cx, cy, ba, bb, aa, cz, cA, bc, bd, ab, cB, ac, cC, cD, y, be int32
	var ad, cE, bf, o, ae, af, ag, bg, ah, cF, bh, ai, cG, cH, bi, cI int32
	var cJ, aj, bj, bk, ak, bl, bm, cK, z, bn, cL, bo, bp, cM, cN, bq int32
	var cO, cP, br, cQ, al, bs, c, e, cR int32
	d = 0
	bt = m.G0
	m.G0 = bt - 32
	bu = m.G0
	if bu < d {
		goto t
	}
	b = l1
u:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bv {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 3:
		goto d
	case 5:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 10, 18:
		goto A
	case 11, 13:
		goto B
	case 14:
		goto C
	case 15:
		goto g
	case 16:
		goto D
	case 17:
		goto E
	}
l:
	e = -1
c:
	cR = m.G0
	m.G0 = cR + 32
	return e
t:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = c
	goto c
d:
	c = 0
	goto b
g:
	y = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if ad == y {
		c = y
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cE == 0 {
		c = y
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bf | 1
	ae = ad
	ag = be
	ah = y
	o = ae
	af = ag
	bg = ah
F:
	if bg == o {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if o == cF {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bh != 0 {
		goto G
	}
	aj = af
H:
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bj != 0 {
		ae = bj
		ag = aj
		ah = o
		o = ae
		af = ag
		bg = ah
		goto F
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bf
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bk <= 0 {
		goto d
	}
	ak = 20
	bl = bk
	bm = 0
I:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = cK + ak
	bn = z - 16
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cL&1 != 0 {
		goto J
	}
	al = bl
K:
	bs = bm + 1
	if bs < al {
		ak = ak + 24
		bl = al
		bm = bs
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
m:
	Fn12948(m, l0, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e = 0
	goto c
L:
	ac = 0
	Fn12931(m, l0, 6, ac, ac, ac)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e = -1
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = 0
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = 0
	goto d
M:
	ab = 0
	Fn12931(m, l0, 7, ab, ab, ab)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto l
B:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bd != 0 {
		b = bd
		goto u
	}
	goto M
A:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bb == 0 {
		c = d
		goto b
	}
	aa = bb
N:
	cz = Fn12969(m, l0, aa)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto O
	}
	e = -1
	goto c
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a9 == 0 {
		c = d
		goto b
	}
	Z = a9
P:
	cx = Fn12969(m, l0, Z)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto Q
	}
	e = -1
	goto c
C:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Y = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	if Y == 0 {
		c = d
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cq == 0 {
		c = d
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8 | 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = Fn12969(m, l0, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8
	if cs != 0 {
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 0 < cw {
		goto m
	}
	c = d
	goto b
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 == 0 {
		goto g
	}
	X = a5
S:
	a6 = Fn12969(m, l0, X)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if a6 != 0 {
		c = a6
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if a7 != 0 {
		X = a7
		goto S
	}
	goto g
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	aT = Fn12689(m, aS)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aT == 0 {
		goto T
	}
	u = aT
U:
	f = u
i:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch cd {
	case 0:
		goto V
	default:
	case 9, 10, 13, 32:
		goto W
	}
	f = f + 1
	goto i
E:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s | 1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aF == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	P = aF
X:
	Q = Fn12969(m, l0, P)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if Q == 0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = bZ
	aG = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if aG != 0 {
		P = aG
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	if s&1 != 0 {
		c = Q
		goto b
	}
	Fn12934(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = Q
	goto c
x:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = Fn12970(m, l0, bT, b, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aB != 0 {
		c = aB
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if N == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if O == 0 {
		goto n
	}
	bW = Fn28022(m, N)
	a = m.M
	aC = bW + N
	if O != aC {
		goto Y
	}
Z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aE
	e = aE
	goto c
y:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = *(*int32)(unsafe.Add(a, uint32(by)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i == C {
		goto aa
	}
	if i == 0 {
		goto ab
	}
	if C == 0 {
		goto ac
	}
	D = i
	E = C
ad:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao != bz {
		goto ae
	}
	ap = 1
	if ao != 0 {
		D = D + ap
		E = E + ap
		goto ad
	}
	j = 1
e:
	if j != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = Fn12906(m, l0, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	h = Fn12906(m, l0, i)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	if h == 0 {
		goto q
	}
	if g == h {
		goto ag
	}
	if g == 0 {
		goto ah
	}
	if h == 0 {
		goto ai
	}
	H = g
	I = h
aj:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if at != bM {
		goto ak
	}
	au = 1
	if at != 0 {
		H = H + au
		I = I + au
		goto aj
	}
	k = 1
f:
	av = base.B2i32(k != 0)
al:
	bN = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[bN].(func(*base.Module, int32))(m, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aw = av
am:
	if h != 0 {
		goto an
	}
ao:
	if aw != 0 {
		goto j
	}
	e = -1
	goto c
v:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if A == 0 {
		c = d
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if am == 0 {
		c = d
		goto b
	}
	B = A + 1
	an = am
ap:
	switch an & 255 {
	case 0:
		c = d
		goto b
	default:
		goto l
	case 9, 10, 13, 32:
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	B = B + 1
	an = bx
	goto ap
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	K = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if K == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		goto o
	}
	bR = Fn28022(m, K)
	a = m.M
	ax = bR + K
	if L != ax {
		goto aq
	}
ar:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = az
	e = az
	goto c
aa:
	j = 1
	goto e
ab:
	j = 0
	goto e
ac:
	j = 0
	goto e
ae:
	j = 0
	goto e
as:
	if ar != 1 {
		c = -1
		goto b
	}
	goto j
af:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		G = p
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if aq == 0 {
		G = p
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, bA, p, bB, bC, bD, i, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if 0 <= ar {
		goto as
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = bH
r:
	as = 0
	Fn12931(m, l0, 5, G, as, as)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		e = -1
		goto c
	}
a:
	return 0
q:
	J = 0
	if g == J {
		aw = J
		goto am
	}
	av = J
	goto al
ag:
	k = 1
	goto f
ah:
	k = 0
	goto f
ai:
	k = 0
	goto f
ak:
	k = 0
	goto f
an:
	bP = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[bP].(func(*base.Module, int32))(m, h)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ao
at:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	goto d
aq:
	q = ax
au:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bS != 0 {
		goto at
	}
	ay = q + 1
	if ay != L {
		q = ay
		goto au
	}
	goto ar
av:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = r
	goto d
Y:
	r = aC
aw:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bX != 0 {
		goto av
	}
	aD = r + 1
	if aD != O {
		r = aD
		goto aw
	}
	goto Z
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aH <= 0 {
		goto d
	}
	R = 20
	aI = aH
	aJ = 0
ax:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = b3 + R
	aK = t - 16
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if b4&1 != 0 {
		goto ay
	}
	S = aI
az:
	aP = aJ + 1
	if aP < S {
		R = R + 24
		aI = S
		aJ = aP
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
ay:
	aL = t - 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN != 0 {
		goto aC
	}
aD:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = aO
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = b9
	goto az
aA:
	b5 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[b5].(func(*base.Module, int32))(m, aM)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aB
aC:
	b7 = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[b7].(func(*base.Module, int32))(m, aN)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aD
T:
	aU = Fn12689(m, 9357320)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aU == 0 {
		goto L
	}
	u = aU
	goto U
V:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = f
	w = u
aE:
	aX = w + 1
	if f == w {
		goto aF
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cg&255 == 0 {
		w = aX
		goto aE
	}
aF:
	aY = aX - 1
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = aY
	if aQ != 0 {
		goto aG
	}
	W = aY
	a3 = f
aH:
	if a3 == W {
		goto aI
	}
	Fn12931(m, l0, 8, W, 0, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	x = -1
k:
	cm = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[cm].(func(*base.Module, int32))(m, u)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = aS
	e = x
	goto c
W:
	T = f
aJ:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ce)
	v = T + 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aV = cf - 9
	if 23 < uint32(aV) {
		f = v
		goto i
	}
	if int32(1)<<(uint(aV)%32)&8388627 != 0 {
		T = v
		goto aJ
	}
	f = v
	goto i
aG:
	U = aQ
aK:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if ch == ci {
		goto aL
	}
aM:
	aZ = Fn12969(m, l0, U)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aZ != 0 {
		x = aZ
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if a0 != 0 {
		U = a0
		goto aK
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if a2 == 0 {
		goto aN
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	W = a2
	a3 = ck
	goto aH
aL:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 0
	goto aM
aN:
	x = 0
	goto k
aI:
	x = 0
	goto k
R:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(cu)+20)) = Y
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cv <= 0 {
		c = d
		goto b
	}
	goto m
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if ba != 0 {
		Z = ba
		goto P
	}
	c = d
	goto b
O:
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if bc != 0 {
		aa = bc
		goto N
	}
	c = d
	goto b
G:
	ai = bh
aO:
	cG = Fn12969(m, l0, ai)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto aP
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = o
	goto h
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aj = cJ
	goto H
aP:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if bi != 0 {
		ai = bi
		goto aO
	}
	goto aQ
J:
	bo = z - 4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if bq != 0 {
		goto aT
	}
s:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = br
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = cQ
	goto K
aR:
	cM = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[cM].(func(*base.Module, int32))(m, bp)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aS
aT:
	cO = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[cO].(func(*base.Module, int32))(m, bq)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn12970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, y, d, f, b, i, n, z, A, B, C, D, E, F, G, H int32
	var j, I, o, J, p, q, K, L, N, O, P, r, g, Q, s, R int32
	var S, T, U, V, W, X, t, h, u, v, k, Y, Z, aa, e, w int32
	var x, ab, ac, c int32
	var ad int64
	l = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	f = -1
	if l2 == l {
		c = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if b == 0 {
		c = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = 0
	Fn12931(m, l0, 2, I, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		c = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		c = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[q].(func(*base.Module, int32, int32))(m, K, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = f
b:
	m.G0 = d + 16
	return c
h:
	switch j - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12931(m, l0, 3, O, l1, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = f
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		c = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		c = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[x].(func(*base.Module, int32, int32))(m, ab, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = e
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if n == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != 6 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, B, l1, d+12, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = C
k:
	if 0 <= j {
		goto h
	}
	goto g
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, E, F, l1, 0, l3)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		j = G
		goto k
	}
a:
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if r == 0 {
		goto e
	}
	g = r
l:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q != 6 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s != 0 {
		goto m
	}
	h = 0
n:
	if h == 0 {
		goto o
	}
p:
	if h != 0 {
		e = h
		goto c
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if v == 0 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ad = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l1
	Y = Fn12969(m, l0, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = ad
	e = Y
	goto c
j:
	Fn12931(m, l0, 4, l1, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = 2
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, R, S, T, U, l1, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto r
	}
	t = 0
s:
	h = t
	goto n
r:
	t = -1
	goto s
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if u != 0 {
		g = u
		goto l
	}
	goto p
q:
	e = 0
	goto c
}
func Fn13434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aL, h, aM, aN, aO, aP, aQ, aR, aS, P, aT, A, aU, aV, aW int32
	var Q, aX, aY, aZ, a0, a1, a2, R, a3, a4, a5, a6, S, a7, a8, a9 int32
	var ba, bb, T, U, bc, bd, be, B, bf, V, bg, bh, bi, C, bj, bk int32
	var bl, W, bm, bn, bo, bp, q, X, D, bq, br, bs, u, E, bt, bu int32
	var bv, Y, bw, bx, F, by, Z, p, bz, aa, bA, bB, bC, bD, G, bE int32
	var ab, ac, bF, H, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, ad, bW, ae, bX, i, bY, bZ, b0, af, ag, b1, v int32
	var I, b2, r, ah, b3, b4, ai, aj, b5, s, b6, w, ak, J, al, b7 int32
	var K, am, b8, x, an, b9, ao, y, j, ap, d, ca, cb, cc, cd, ce int32
	var aq, cf, cg, ch, ci, cj, k, ck, ar, as, cl, cm, cn, co, cp, g int32
	var cq, at, e, cr, cs, ct, cu, cv, au, cw, cx, cy, cz, cA, l, av int32
	var cB, cC, aw, cD, cE, ax, ay, cF, L, n, az, f, cG, cH, cI, cJ int32
	var cK, aA, cL, cM, cN, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, z, c9, da, aB, aC int32
	var aD, db, t, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aE int32
	var do, aF, dp, aG, dq, aH, dr, ds, N, aI, dt, du, O, aJ, dv, aK int32
	var dw, dx, dy, b int32
	_ = bC
	c = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	if l0 != 0 {
		goto o
	}
p:
	b = c
a:
	m.G0 = h + 16
	return b
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	switch l1 - 3 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		b = c
		goto a
	case 3:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 13:
		goto y
	case 52:
		goto z
	case 54:
		goto A
	case 62:
		goto B
	case 63:
		goto C
	case 64:
		goto D
	case 65:
		goto E
	case 66:
		goto F
	case 67:
		goto G
	case 68:
		goto H
	case 85:
		goto I
	case 86:
		goto J
	case 87:
		goto K
	case 88:
		goto L
	case 89:
		goto M
	case 90:
		goto N
	case 94:
		goto O
	case 95:
		goto P
	case 98:
		goto Q
	case 99:
		goto R
	case 100:
		goto S
	case 101:
		goto T
	case 102:
		goto U
	case 103:
		goto V
	case 104:
		goto W
	case 105:
		goto X
	case 106:
		goto Y
	case 108:
		goto Z
	case 112:
		goto aa
	case 113:
		goto ab
	case 114:
		goto ac
	case 115:
		goto ad
	case 124:
		goto ae
	case 129:
		goto af
	case 130:
		goto ag
	case 131:
		goto ah
	case 132:
		goto ai
	case 134:
		goto aj
	case 135:
		goto ak
	case 137:
		goto al
	case 138:
		goto am
	case 139:
		goto an
	case 140:
		goto ao
	}
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto q
	}
	goto p
c:
	b = 1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+948)) = l3
	goto c
ai:
	if l3 != 0 {
		goto ap
	}
aq:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	b = dy
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	if aK == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aK
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+2148))
	b = dw
	goto a
ag:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if du == 0 {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if O == 0 {
		b = c
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = aJ + 1
	if base.B2i32(0 < aJ) == 0 {
		b = c
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dv
	goto c
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ds == 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if N == 0 {
		b = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aI + 1
	if base.B2i32(0 < aI) == 0 {
		b = c
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dt
	goto c
af:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if aH == 0 {
		b = c
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dr
	goto c
al:
	if l3 == 0 {
		b = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if aG == 0 {
		b = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dq
	goto c
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if aF == 0 {
		b = c
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dp
	goto c
am:
	if l3 == 0 {
		b = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if aE == 0 {
		b = c
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = do
	goto c
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+60)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dn
	b = 1
	goto a
aj:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+64)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dl
	b = 1
	goto a
W:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	di = Fn13487(m, dh, l3, 1, l2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	b = di
	goto a
V:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	df = Fn13487(m, de, l3, 0, l2)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	b = df
	goto a
U:
	dc = Fn13486(m, l0, 0, l2)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	b = dc
	goto a
T:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c8 == 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	Fn15908(m, c9, 8988994, 5049)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = 0
	aB = 1
	if l3 == 0 {
		t = aB
		goto g
	}
	if l2 == 0 {
		t = aB
		goto g
	}
	aC = 0
	if 255 < uint32(l2) {
		t = aC
		goto g
	}
	aD = Fn15922(m, l3, l2, 8988994, 5056)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = aD
	if aD == 0 {
		t = aC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = l2
	t = 1
g:
	b = t
	goto a
S:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c4 != 0 {
		b = c
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if c5 == 0 {
		b = c
		goto a
	}
	if l3 != 0 {
		goto ar
	}
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	b = c7
	goto a
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	c2 = Fn13728(m, c0, c1, l3, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	b = c2
	goto a
Q:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cY = Fn13731(m, cX, l3, l2, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	b = cY
	goto a
P:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cV = Fn13728(m, cT, cU, l3, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	b = cV
	goto a
O:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cR = Fn13731(m, cQ, l3, l2, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	b = cR
	goto a
ah:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+116))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+40)))
	if cC&8 != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw < 772 {
		goto h
	}
	if aw == 65536 {
		goto h
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+929)))
	if cD == 0 {
		goto h
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	L = cE
j:
	n = L & 65535
	az = 0
	if n == az {
		goto at
	}
	f = az
au:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	if n != cG {
		goto av
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	o = cL
d:
	b = o
	goto a
N:
	g = Fn13698(m, l0, l2, 2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if l2 == -1 {
		b = g
		goto a
	}
	at = 0
	if g == at {
		goto aw
	}
	e = at
ax:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))))
	if g != cr {
		goto ay
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	l = cw
e:
	b = l
	goto a
M:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = Fn13700(m, cn, l0+2160, l0+2156, l0+2176, l0+2172, l0+2184, l0+2180, l3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	b = co
	goto a
L:
	cl = Fn13699(m, l0+2160, l0+2156, l0+2176, l0+2172, l0+2184, l0+2180, l3, l2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	b = cl
	goto a
K:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if b5 == 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	if l3 == 0 {
		b = s
		goto a
	}
	if s == 0 {
		b = s
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	w = b6
	ak = s
	J = l3
az:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	K = 0
	am = *(*int32)(unsafe.Add(a, uint32(al)+980))
	if am == K {
		y = K
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(al)+976))
	x = b8
	an = am
aA:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(x+16))))
	if b7 != b9 {
		goto aB
	}
	y = x
k:
	if y != 0 {
		goto aC
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	ar = ck | 16777216
aD:
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	as = ak - 1
	if as != 0 {
		w = w + 2
		ak = as
		J = J + 4
		goto az
	}
	b = s
	goto a
ac:
	if l2 == 3 {
		goto aE
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if i == 0 {
		goto i
	}
	switch l2 - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
i:
	aj = 0
aH:
	b = aj
	goto a
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bT = Fn13472(m, bS, l3)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	b = bT
	goto a
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bR
	goto c
J:
	if l2 != 0 {
		goto aI
	}
	bN = Fn13470(m, l0, 0, l3)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	b = bN
	goto a
I:
	if l2 != 0 {
		goto aJ
	}
	bJ = Fn13468(m, l0, 0, l3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	b = bJ
	goto a
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	if ac != 0 {
		goto aK
	}
aL:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if H != 0 {
		goto aM
	}
aN:
	Fn16527(m, H, 9045)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = l3
	goto c
an:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	if G == 0 {
		goto aO
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = bE
aP:
	b = ab
	goto a
H:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	Fn15908(m, bw, 8988994, 4116)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2120)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if F != 0 {
		goto aQ
	}
aR:
	Fn16527(m, F, 9045)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = Z
	if l3 == Z {
		goto c
	}
	p = Fn16512(m, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if p != 0 {
		goto aS
	}
aT:
	if p != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = p
	if p == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	aa = Fn16165(m, h+12, l2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if aa != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+2124)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+2120)) = l3
	goto c
G:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	X = -1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if D == q {
		u = q
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if bq <= q {
		u = q
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br+0)))
	u = bs
l:
	if u == 0 {
		b = X
		goto a
	}
	E = Fn16166(m, u, h+12)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if E <= 0 {
		b = X
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	Fn15908(m, bu, 8988994, 4099)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+2120)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+2124)) = E
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y
	b = E
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+2112)) = l3
	goto c
E:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bp
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+2116)) = l3
	goto c
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+2116))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bo
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+2096)) = l2
	goto c
ae:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+2096))
	b = bn
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+2088)) = l3
	goto c
z:
	if l2 == 0 {
		goto aY
	}
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	Fn15027(m, 8988994, 4050, 8703821)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	W = 0
	Fn15028(m, 20, 320, W, W)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	b = c
	goto a
s:
	if l3 == 0 {
		goto aZ
	}
	a8 = Fn13757(m, l0+2160, l0+2156, l0+2176, l0+2172, l0+2184, l0+2180, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	b = a8
	goto a
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = l2
	goto c
t:
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	Fn15027(m, 8988994, 4000, 8703821)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	R = 0
	Fn15028(m, 20, 786689, R, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	b = c
	goto a
r:
	if l3 == 0 {
		goto a0
	}
	A = Fn13756(m, l3)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if A == 0 {
		goto a1
	}
	aY = Fn13608(m, l0, A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY != 0 {
		goto c
	}
	Fn15665(m, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	b = c
	goto a
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	b = aQ
	goto a
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	b = aP
	goto a
v:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = 0
	b = aO
	goto a
u:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	b = aN
	goto a
a0:
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	Fn15027(m, 8988994, 3985, 8703821)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	P = 0
	Fn15028(m, 20, 786690, P, P)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		b = c
		goto a
	}
b:
	return 0
a1:
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	Fn15027(m, 8988994, 3990, 8703821)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	Q = 0
	Fn15028(m, 20, 524293, Q, Q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	b = c
	goto a
aZ:
	Fn15026(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	Fn15027(m, 8988994, 4010, 8703821)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	S = 0
	Fn15028(m, 20, 786690, S, S)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	b = c
	goto a
aY:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	Fn15908(m, ba, 8988994, 4034)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2092)) = T
	U = 1
	if l3 == T {
		b = U
		goto a
	}
	bc = Fn28022(m, l3)
	a = m.M
	if uint32(bc-256) <= 4294967040 {
		goto a2
	}
	V = Fn15919(m, l3, 8988994, 4045)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2092)) = V
	if V != 0 {
		b = U
		goto a
	}
	Fn15026(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	Fn15027(m, 8988994, 4046, 8703821)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	C = 0
	Fn15028(m, 20, 786691, C, C)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	b = C
	goto a
a2:
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	Fn15027(m, 8988994, 4042, 8703821)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	B = 0
	Fn15028(m, 20, 319, B, B)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	b = B
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 9044
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 9046
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 9044
	goto aV
aW:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	bC = Fn16524(m, bB, aa)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto aX
aO:
	ab = -1
	goto aP
aK:
	Fn15908(m, ac, 8988994, 4156)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2120)) = 0
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 9044
	goto aN
aJ:
	bH = Fn13469(m, l0, 0, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	b = bH
	goto a
aI:
	bL = Fn13471(m, l0, 0, l3)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	b = bL
	goto a
aE:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bV == 0 {
		b = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if ad == 0 {
		b = c
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+20)))
	if bW&68 != 0 {
		goto a3
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if ae == 0 {
		b = c
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ae
	goto c
a3:
	b = 2
	goto a
m:
	if uint32(I) <= uint32(v) {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = b2 + v*20
	ah = I - v
a4:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b4 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	aj = 1
	goto aH
aF:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	v = 0
	I = b1
	goto m
aG:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b0 = base.I32_div_s(bY-bZ, int32(20))
	af = b0 + 1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(af) < uint32(ag) {
		v = af
		I = ag
		goto m
	}
	goto i
n:
	ai = ah - 1
	if ai != 0 {
		r = r + 20
		ah = ai
		goto a4
	}
	goto i
aB:
	ao = an - 1
	if ao != 0 {
		x = x + 40
		an = ao
		goto aA
	}
	y = K
	goto k
aC:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	ap = 0
	if j == ap {
		goto a5
	}
	d = ap
a6:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	if j != ca {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	k = cf
f:
	ar = k
	goto aD
a5:
	k = 0
	goto f
a8:
	k = j | 16777216
	goto f
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	k = cj
	goto f
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	k = ci
	goto f
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	k = ch
	goto f
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	k = cg
	goto f
a7:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))))
	if cb == j {
		goto a9
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))))
	if cc == j {
		goto ba
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))))
	if cd == j {
		goto bb
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))))
	if ce == j {
		goto bc
	}
	aq = d + 40
	if aq != 360 {
		d = aq
		goto a6
	}
	goto a8
aw:
	l = 0
	goto e
bd:
	l = g | 16777216
	goto e
be:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	l = cA
	goto e
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	l = cz
	goto e
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	l = cy
	goto e
bh:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	l = cx
	goto e
ay:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))))
	if cs == g {
		goto be
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))))
	if ct == g {
		goto bf
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))))
	if cu == g {
		goto bg
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))))
	if cv == g {
		goto bh
	}
	au = e + 40
	if au != 360 {
		e = au
		goto ax
	}
	goto bd
h:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ay == ax {
		L = ax
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ay)+724))
	L = cF
	goto j
at:
	o = 0
	goto d
bi:
	o = n | 16777216
	goto d
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	o = cP
	goto d
bk:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	o = cO
	goto d
bl:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	o = cN
	goto d
bm:
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	o = cM
	goto d
av:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))))
	if cH == n {
		goto bj
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))))
	if cI == n {
		goto bk
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))))
	if cJ == n {
		goto bl
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))))
	if cK == n {
		goto bm
	}
	aA = f + 40
	if aA != 360 {
		f = aA
		goto au
	}
	goto bi
ar:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	*(*int32)(unsafe.Add(a, uint32(l3))) = c6
	goto as
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dx
	goto aq
}
func Fn14393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bD, bE, ab, bF, bG, bH, bI, b, ac, c, ad, bJ, bK, bL, bM, bN int64
	var bO, ae, af, ag, bP, bQ, bR, bS, bT, bU, bV, bW, ah, ai, aj, ak int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, al, am, an, ao, ap, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aq, ar, as, at, au int64
	var av, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aw int64
	var ax, ay, az, aA, aB, aC, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, aD, aE, aF, aG, aH, aI, aJ, aK, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aL, aM, aN, aO int64
	var aP, aQ, aR, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aS int64
	var aT, aU, aV, aW, aX, dd, de, df, dg, dh, di, dj, dk, dl, dm, aY int64
	var aZ, a0, a1, a2, dn, do, dp, dq, dr, ds, dt, du, a3, a4, a5, a6 int64
	var dv, dw, dx, dy, dz, dA, a7, a8, a9, dB, dC, dD, dE, ba, bb, dF int64
	var dG, bc int64
	var bd, be, bf, d, e, bg, bh, f, g, h, bi, bj, i, j, k, l int32
	var bk, bl, n, o, p, q, r, bm, bn, s, t, u, v, w, x, bo int32
	var bp, y, z, A, B, C, D, E, bq, br, F, G, H, I, J, K int32
	var bs, bt, L, N, O, P, Q, bu, bv, R, S, T, U, bw, bx, V int32
	var W, X, by, bz, Y, Z, bA, bB, aa, bC int32
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ab = bD * bE
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(ab)
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 32
	ac = bH*bI + int64(uint64(ab)>>(uint(b)%64))
	c = 4294967295
	ad = bF*bG + ac&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ad)
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bd = base.I32_wrap_i64(int64(uint64(ad) >> (uint(b) % 64)))
	be = bd + base.I32_wrap_i64(int64(uint64(ac)>>(uint(b)%64)))
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ae = base.I64_extend_i32_u(be) + bN*bO
	af = bL*bM + ae&c
	ag = bJ*bK + af&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(ag)
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bf = base.I32_wrap_i64(int64(uint64(ae) >> (uint(b) % 64)))
	d = bf + base.B2i32(uint32(be) < uint32(bd))
	e = d + base.I32_wrap_i64(int64(uint64(af)>>(uint(b)%64)))
	bg = e + base.I32_wrap_i64(int64(uint64(ag)>>(uint(b)%64)))
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ah = base.I64_extend_i32_u(bg) + bV*bW
	ai = bT*bU + ah&c
	aj = bR*bS + ai&c
	ak = bP*bQ + aj&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(ak)
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	bh = base.B2i32(uint32(d) < uint32(bf)) + base.B2i32(uint32(e) < uint32(d)) + base.B2i32(uint32(bg) < uint32(e))
	f = bh + base.I32_wrap_i64(int64(uint64(ah)>>(uint(b)%64)))
	g = f + base.I32_wrap_i64(int64(uint64(ai)>>(uint(b)%64)))
	h = g + base.I32_wrap_i64(int64(uint64(aj)>>(uint(b)%64)))
	bi = h + base.I32_wrap_i64(int64(uint64(ak)>>(uint(b)%64)))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	al = base.I64_extend_i32_u(bi) + b5*b6
	am = b3*b4 + al&c
	an = b1*b2 + am&c
	ao = bZ*b0 + an&c
	ap = bX*bY + ao&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(ap)
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bj = base.B2i32(uint32(f) < uint32(bh)) + base.B2i32(uint32(g) < uint32(f)) + base.B2i32(uint32(h) < uint32(g)) + base.B2i32(uint32(bi) < uint32(h))
	i = bj + base.I32_wrap_i64(int64(uint64(al)>>(uint(b)%64)))
	j = i + base.I32_wrap_i64(int64(uint64(am)>>(uint(b)%64)))
	k = j + base.I32_wrap_i64(int64(uint64(an)>>(uint(b)%64)))
	l = k + base.I32_wrap_i64(int64(uint64(ao)>>(uint(b)%64)))
	bk = l + base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64)))
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aq = base.I64_extend_i32_u(bk) + ch*ci
	ar = cf*cg + aq&c
	as = cd*ce + ar&c
	at = cb*cc + as&c
	au = b9*ca + at&c
	av = b7*b8 + au&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(av)
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	bl = base.B2i32(uint32(i) < uint32(bj)) + base.B2i32(uint32(j) < uint32(i)) + base.B2i32(uint32(k) < uint32(j)) + base.B2i32(uint32(l) < uint32(k)) + base.B2i32(uint32(bk) < uint32(l))
	n = bl + base.I32_wrap_i64(int64(uint64(aq)>>(uint(b)%64)))
	o = n + base.I32_wrap_i64(int64(uint64(ar)>>(uint(b)%64)))
	p = o + base.I32_wrap_i64(int64(uint64(as)>>(uint(b)%64)))
	q = p + base.I32_wrap_i64(int64(uint64(at)>>(uint(b)%64)))
	r = q + base.I32_wrap_i64(int64(uint64(au)>>(uint(b)%64)))
	bm = r + base.I32_wrap_i64(int64(uint64(av)>>(uint(b)%64)))
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	aw = base.I64_extend_i32_u(bm) + cv*cw
	ax = ct*cu + aw&c
	ay = cr*cs + ax&c
	az = cp*cq + ay&c
	aA = cn*co + az&c
	aB = cl*cm + aA&c
	aC = cj*ck + aB&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(aC)
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bn = base.B2i32(uint32(n) < uint32(bl)) + base.B2i32(uint32(o) < uint32(n)) + base.B2i32(uint32(p) < uint32(o)) + base.B2i32(uint32(q) < uint32(p)) + base.B2i32(uint32(r) < uint32(q)) + base.B2i32(uint32(bm) < uint32(r))
	s = bn + base.I32_wrap_i64(int64(uint64(aw)>>(uint(b)%64)))
	t = s + base.I32_wrap_i64(int64(uint64(ax)>>(uint(b)%64)))
	u = t + base.I32_wrap_i64(int64(uint64(ay)>>(uint(b)%64)))
	v = u + base.I32_wrap_i64(int64(uint64(az)>>(uint(b)%64)))
	w = v + base.I32_wrap_i64(int64(uint64(aA)>>(uint(b)%64)))
	x = w + base.I32_wrap_i64(int64(uint64(aB)>>(uint(b)%64)))
	bo = x + base.I32_wrap_i64(int64(uint64(aC)>>(uint(b)%64)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aD = base.I64_extend_i32_u(bo) + cL*cM
	aE = cJ*cK + aD&c
	aF = cH*cI + aE&c
	aG = cF*cG + aF&c
	aH = cD*cE + aG&c
	aI = cB*cC + aH&c
	aJ = cz*cA + aI&c
	aK = cx*cy + aJ&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(aK)
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bp = base.B2i32(uint32(s) < uint32(bn)) + base.B2i32(uint32(t) < uint32(s)) + base.B2i32(uint32(u) < uint32(t)) + base.B2i32(uint32(v) < uint32(u)) + base.B2i32(uint32(w) < uint32(v)) + base.B2i32(uint32(x) < uint32(w)) + base.B2i32(uint32(bo) < uint32(x))
	y = bp + base.I32_wrap_i64(int64(uint64(aD)>>(uint(b)%64)))
	z = y + base.I32_wrap_i64(int64(uint64(aE)>>(uint(b)%64)))
	A = z + base.I32_wrap_i64(int64(uint64(aF)>>(uint(b)%64)))
	B = A + base.I32_wrap_i64(int64(uint64(aG)>>(uint(b)%64)))
	C = B + base.I32_wrap_i64(int64(uint64(aH)>>(uint(b)%64)))
	D = C + base.I32_wrap_i64(int64(uint64(aI)>>(uint(b)%64)))
	E = D + base.I32_wrap_i64(int64(uint64(aJ)>>(uint(b)%64)))
	bq = E + base.I32_wrap_i64(int64(uint64(aK)>>(uint(b)%64)))
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	aL = base.I64_extend_i32_u(bq) + cZ*c0
	aM = cX*cY + aL&c
	aN = cV*cW + aM&c
	aO = cT*cU + aN&c
	aP = cR*cS + aO&c
	aQ = cP*cQ + aP&c
	aR = cN*cO + aQ&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(aR)
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	da = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	br = base.B2i32(uint32(y) < uint32(bp)) + base.B2i32(uint32(z) < uint32(y)) + base.B2i32(uint32(A) < uint32(z)) + base.B2i32(uint32(B) < uint32(A)) + base.B2i32(uint32(C) < uint32(B)) + base.B2i32(uint32(D) < uint32(C)) + base.B2i32(uint32(E) < uint32(D)) + base.B2i32(uint32(bq) < uint32(E))
	F = br + base.I32_wrap_i64(int64(uint64(aL)>>(uint(b)%64)))
	G = F + base.I32_wrap_i64(int64(uint64(aM)>>(uint(b)%64)))
	H = G + base.I32_wrap_i64(int64(uint64(aN)>>(uint(b)%64)))
	I = H + base.I32_wrap_i64(int64(uint64(aO)>>(uint(b)%64)))
	J = I + base.I32_wrap_i64(int64(uint64(aP)>>(uint(b)%64)))
	K = J + base.I32_wrap_i64(int64(uint64(aQ)>>(uint(b)%64)))
	bs = K + base.I32_wrap_i64(int64(uint64(aR)>>(uint(b)%64)))
	db = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aS = base.I64_extend_i32_u(bs) + db*dc
	aT = c9*da + aS&c
	aU = c7*c8 + aT&c
	aV = c5*c6 + aU&c
	aW = c3*c4 + aV&c
	aX = c1*c2 + aW&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(aX)
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	de = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	df = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	di = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bt = base.B2i32(uint32(F) < uint32(br)) + base.B2i32(uint32(G) < uint32(F)) + base.B2i32(uint32(H) < uint32(G)) + base.B2i32(uint32(I) < uint32(H)) + base.B2i32(uint32(J) < uint32(I)) + base.B2i32(uint32(K) < uint32(J)) + base.B2i32(uint32(bs) < uint32(K))
	L = bt + base.I32_wrap_i64(int64(uint64(aS)>>(uint(b)%64)))
	N = L + base.I32_wrap_i64(int64(uint64(aT)>>(uint(b)%64)))
	O = N + base.I32_wrap_i64(int64(uint64(aU)>>(uint(b)%64)))
	P = O + base.I32_wrap_i64(int64(uint64(aV)>>(uint(b)%64)))
	Q = P + base.I32_wrap_i64(int64(uint64(aW)>>(uint(b)%64)))
	bu = Q + base.I32_wrap_i64(int64(uint64(aX)>>(uint(b)%64)))
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	aY = base.I64_extend_i32_u(bu) + dl*dm
	aZ = dj*dk + aY&c
	a0 = dh*di + aZ&c
	a1 = df*dg + a0&c
	a2 = dd*de + a1&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(a2)
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	bv = base.B2i32(uint32(L) < uint32(bt)) + base.B2i32(uint32(N) < uint32(L)) + base.B2i32(uint32(O) < uint32(N)) + base.B2i32(uint32(P) < uint32(O)) + base.B2i32(uint32(Q) < uint32(P)) + base.B2i32(uint32(bu) < uint32(Q))
	R = bv + base.I32_wrap_i64(int64(uint64(aY)>>(uint(b)%64)))
	S = R + base.I32_wrap_i64(int64(uint64(aZ)>>(uint(b)%64)))
	T = S + base.I32_wrap_i64(int64(uint64(a0)>>(uint(b)%64)))
	U = T + base.I32_wrap_i64(int64(uint64(a1)>>(uint(b)%64)))
	bw = U + base.I32_wrap_i64(int64(uint64(a2)>>(uint(b)%64)))
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	du = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	a3 = base.I64_extend_i32_u(bw) + dt*du
	a4 = dr*ds + a3&c
	a5 = dp*dq + a4&c
	a6 = dn*do + a5&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(a6)
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bx = base.B2i32(uint32(R) < uint32(bv)) + base.B2i32(uint32(S) < uint32(R)) + base.B2i32(uint32(T) < uint32(S)) + base.B2i32(uint32(U) < uint32(T)) + base.B2i32(uint32(bw) < uint32(U))
	V = bx + base.I32_wrap_i64(int64(uint64(a3)>>(uint(b)%64)))
	W = V + base.I32_wrap_i64(int64(uint64(a4)>>(uint(b)%64)))
	X = W + base.I32_wrap_i64(int64(uint64(a5)>>(uint(b)%64)))
	by = X + base.I32_wrap_i64(int64(uint64(a6)>>(uint(b)%64)))
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	a7 = base.I64_extend_i32_u(by) + dz*dA
	a8 = dx*dy + a7&c
	a9 = dv*dw + a8&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(a9)
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bz = base.B2i32(uint32(V) < uint32(bx)) + base.B2i32(uint32(W) < uint32(V)) + base.B2i32(uint32(X) < uint32(W)) + base.B2i32(uint32(by) < uint32(X))
	Y = bz + base.I32_wrap_i64(int64(uint64(a7)>>(uint(b)%64)))
	Z = Y + base.I32_wrap_i64(int64(uint64(a8)>>(uint(b)%64)))
	bA = Z + base.I32_wrap_i64(int64(uint64(a9)>>(uint(b)%64)))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	ba = base.I64_extend_i32_u(bA) + dD*dE
	bb = dB*dC + ba&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(bb)
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bB = base.B2i32(uint32(Y) < uint32(bz)) + base.B2i32(uint32(Z) < uint32(Y)) + base.B2i32(uint32(bA) < uint32(Z))
	aa = bB + base.I32_wrap_i64(int64(uint64(ba)>>(uint(b)%64)))
	bC = aa + base.I32_wrap_i64(int64(uint64(bb)>>(uint(b)%64)))
	bc = dF*dG + base.I64_extend_i32_u(bC)
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(bc)>>(uint(b)%64))) + (base.B2i32(uint32(aa) < uint32(bB)) + base.B2i32(uint32(bC) < uint32(aa)))
	return
}
func Fn16771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, w, aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, W, aX, X int32
	var aY, aZ, a0, Y, a1, a2, a3, a4, a5, a6, a7, a8, a9, y, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, z, bj, bk, bl, bm, bn, n, bo, d int32
	var A, B, bp, C, Z, aa, D, e, E, j, ab, F, ac, ad, o, p int32
	var ae, af, bq, q, br, bs, bt, bu, bv, ag, bw, bx, by, G, bz, bA int32
	var bB, bC, bD, ah, ai, bE, bF, bG, bH, aj, ak, bI, H, bJ, bK, al int32
	var bL, bM, bN, am, an, I, f, J, k, ao, K, ap, aq, r, s, ar int32
	var as, bO, g, bP, at, h, bQ, bR, bS, bT, bU, bV, bW, au, bX, bY int32
	var L, bZ, N, b0, b1, av, aw, b2, b3, b4, b5, b6, b7, O, b8, ax int32
	var ay, b9, ca, cb, cc, az, cd, ce, cf, cg, ch, aA, aB, P, i, Q int32
	var l, aC, R, aD, aE, t, u, aF, aG, ci, cj, v, ck, S, cl, T int32
	var cm, cn, U, co, aH, cp, cq, cr, cs, aI, aJ, ct, cu, cv, cw, cx int32
	var cy, aK, cz, cA, cB, cC, cD, cE, cF, V, cG, cH, cI, cJ, cK, cL int32
	var cM, aL, cN, cO, cP, cQ, cR, cS, cT, aM, c int32
	aN = m.G0
	b = aN - 2480
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = Fn28015(m, w, 8847876)
	a = m.M
	if aO == 0 {
		goto h
	}
	a6 = Fn28015(m, w, 8686681)
	a = m.M
	if a6 == 0 {
		goto i
	}
	n = 1
	bo = Fn28015(m, w, 8412419)
	a = m.M
	if bo != 0 {
		c = n
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A == 0 {
		goto j
	}
	C = A
k:
	Z = 9158307
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa == 0 {
		goto l
	}
	D = d + 1
	e = Z
	E = 3
	j = aa
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != ab {
		o = e
		p = j
		goto d
	}
	if ab == 0 {
		o = e
		p = j
		goto d
	}
	if E == 0 {
		o = e
		p = j
		goto d
	}
	F = 1
	ac = e + F
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad != 0 {
		D = D + F
		e = ac
		E = E - F
		j = ad
		goto m
	}
	o = ac
	p = 0
d:
	ae = o
	af = p
n:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af-bq == 0 {
		goto o
	}
	am = 9159327
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an == 0 {
		goto p
	}
	I = d + 1
	f = am
	J = 4
	k = an
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != ao {
		r = f
		s = k
		goto e
	}
	if ao == 0 {
		r = f
		s = k
		goto e
	}
	if J == 0 {
		r = f
		s = k
		goto e
	}
	K = 1
	ap = f + K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aq != 0 {
		I = I + K
		f = ap
		J = J - K
		k = aq
		goto q
	}
	r = ap
	s = 0
e:
	ar = r
	as = s
r:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-bO == 0 {
		goto s
	}
	aA = 9158338
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB == 0 {
		goto t
	}
	P = d + 1
	i = aA
	Q = 4
	l = aB
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l != aC {
		t = i
		u = l
		goto f
	}
	if aC == 0 {
		t = i
		u = l
		goto f
	}
	if Q == 0 {
		t = i
		u = l
		goto f
	}
	R = 1
	aD = i + R
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aE != 0 {
		P = P + R
		i = aD
		Q = Q - R
		l = aE
		goto u
	}
	t = aD
	u = 0
f:
	aF = t
	aG = u
v:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG-ci == 0 {
		goto w
	}
	Fn15026(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn15027(m, 8983644, 226, 8781201)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 34, 152, aK, aK)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+404))) = cC
	*(*int32)(unsafe.Add(a, uint32(b+400))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 9158795
	Fn15024(m, 6, b+384)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
c:
	if A != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn14151(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM
	c = aM
b:
	m.G0 = b + 2480
	return c
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aP != 0 {
		goto y
	}
	W = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = Fn16138(m, aX, W)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	if X != 0 {
		goto z
	}
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8983644, 107, 8781201)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 34, 110, Y, Y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = 9158795
	Fn15024(m, 6, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = W
	goto b
y:
	Fn15026(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15027(m, 8983644, 102, 8781201)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 34, 155, x, x)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9158795
	Fn15024(m, 6, b+32)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		c = x
		goto b
	}
a:
	return 0
z:
	c = 1
	goto b
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a7 != 0 {
		goto A
	}
	bf = Fn16862(m, l0, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto B
	}
	Fn15026(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn15027(m, 8983644, 119, 8781201)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 34, 156, z, z)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bm
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9158795
	Fn15024(m, 6, b - -64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = z
	goto b
A:
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8983644, 114, 8781201)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 34, 157, y, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+116))) = bd
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 9158795
	Fn15024(m, 6, b+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = y
	goto b
B:
	c = 1
	goto b
C:
	Fn15026(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15027(m, 8983644, 171, 8781201)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 34, 524320, aL, aL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+244))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b+240))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 9158795
	Fn15024(m, 6, b+224)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto c
D:
	Fn15026(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15027(m, 8983644, 131, 8781201)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	V = 0
	Fn15028(m, 34, 524301, V, V)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+148))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 9158795
	Fn15024(m, 6, b+128)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	c = V
	goto b
j:
	B = Fn14153(m, 4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	if B == 0 {
		goto D
	}
	C = B
	goto k
l:
	ae = Z
	af = 0
	goto n
o:
	q = Fn15928(m, d+4, b+2476)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if q == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+2476))
	G = Fn15907(m, bw, bx+by+1, 8983644, 146)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if G == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = G
	ak = *(*int32)(unsafe.Add(a, uint32(b)+2476))
	if ak != 0 {
		goto G
	}
H:
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+2476))
	al = bJ + bK
	*(*int32)(unsafe.Add(a, uint32(H))) = al
	bL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(bL+al))) = uint8(bM)
	Fn15908(m, q, 8983644, 165)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = n
	goto b
E:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+180))) = bu
	*(*int32)(unsafe.Add(a, uint32(b+176))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 9158795
	Fn15024(m, 6, b+160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
F:
	Fn15908(m, q, 8983644, 154)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	Fn15908(m, bC, 8983644, 159)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+212))) = bG
	*(*int32)(unsafe.Add(a, uint32(b+208))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 9158795
	Fn15024(m, 6, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto c
G:
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	base.MemoryCopy(m, G+bI, q, ak)
	goto H
p:
	ar = am
	as = 0
	goto r
s:
	g = Fn14348(m, d+5, 8623239)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if g == 0 {
		goto C
	}
	at = 1
g:
	h = Fn14306(m, g, b+416, 2048)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if h <= 0 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	bX = *(*int32)(unsafe.Add(a, uint32(au)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	L = Fn15907(m, bX, h+bY+1, 8983644, 181)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	if h != 0 {
		goto K
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	ax = b8 + h
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	ay = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*uint8)(unsafe.Add(a, uint32(b9+ax))) = uint8(ay)
	at = ay
	goto g
M:
	Fn14323(m, g)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15027(m, 8983644, 200, 8781201)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	az = 0
	Fn15028(m, 34, 524320, az, az)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+340))) = cg
	*(*int32)(unsafe.Add(a, uint32(b+336))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 9158795
	Fn15024(m, 6, b+320)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto c
I:
	if h != 0 {
		goto M
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bR&8 != 0 {
		goto g
	}
	Fn14323(m, g)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if at&1 == 0 {
		c = n
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+308))) = bV
	*(*int32)(unsafe.Add(a, uint32(b+304))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 9158795
	Fn15024(m, 6, b+288)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	Fn15908(m, b0, 8983644, 184)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+276))) = b4
	*(*int32)(unsafe.Add(a, uint32(b+272))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 9158795
	Fn15024(m, 6, b+256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn14323(m, g)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	base.MemoryCopy(m, L+b7, b+416, h)
	goto L
t:
	aF = aA
	aG = 0
	goto v
w:
	cj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	v = Fn28022(m, d+5)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	S = Fn15907(m, cj, v+ck+1, 8983644, 207)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if S != 0 {
		goto N
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	Fn15908(m, cr, 8983644, 219)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+372))) = cv
	*(*int32)(unsafe.Add(a, uint32(b+368))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 9158795
	Fn15024(m, 6, b+352)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	if v != 0 {
		goto O
	}
P:
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	aH = co + v
	*(*int32)(unsafe.Add(a, uint32(U))) = aH
	cp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(cp+aH))) = uint8(cq)
	c = n
	goto b
O:
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, S+cm, cn+5, v)
	goto P
x:
	c = 0
	goto b
}
func Fn17745(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, bd, s, be, A, bf, bg, bh, bi, bj, bk, B, ap, bl, d, bm int32
	var C, c, bn, bo, bp, aq, ar, bq, br, D, as, E, t, F, bs, at int32
	var au, u, bt, bu, i, bv, bw, bx, by, bz, bA, bB, v, av, bC, aw int32
	var bD, e, ax, ay, az, j, G, aA, H, bE, bF, bG, bH, aB, bI, aC int32
	var I, aD, bJ, bK, bL, J, bM, bN, aE, w, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b, x, K, aF, b4, r int32
	var y, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, L, N, aG, cf, cg int32
	var ch, aH, O, aI, ci, cj, ck, aJ, P, aK, Q, cl, cm, k, l, aL int32
	var R, aM, n, o, S, p, aN, T, aO, U, aP, V, aQ, W, aR, X int32
	var aS, Y, aT, Z, aU, aa, aV, ab, aW, ac, aX, ad, aY, ae, aZ, af int32
	var a0, ag, a1, ah, q, a2, a3, a4, cn, a5, co, cp, cq, cr, cs, ct int32
	var cu, cv, ai, f, g, cw, cx, cy, cz, cA, a6, aj, ak, al, a7, a8 int32
	var a9, am, ba, an, cB, cC, cD, cE, cF, cG, ao, cH, cI, cJ, z int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, bb, bc, c4 int64
	_, _ = cr, ct
	h = 0
	bd = m.G0
	s = bd - 16
	m.G0 = s
	be = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if be != 0 {
		goto f
	}
	A = Fn15905(m, 32, 8974479, 479)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = A
	if A == 0 {
		z = h
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = Fn16356(m, bg, A, 32, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 < bh {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn15908(m, bj, 8974479, 482)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	z = h
d:
	m.G0 = s + 16
	return z
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ap
	bl = m.G0
	d = bl - 176
	m.G0 = d
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bm == ap {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn15082(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bo != 0 {
		f = h
		g = c
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	ar = Fn15810(m, aq, 1024, 8745561, 35)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ar
	if ar == 0 {
		f = h
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aq
	br = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if br != 0 {
		f = h
		g = c
		goto b
	}
	D = l0 + 184
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(as)+28))
	t = *(*int32)(unsafe.Add(a, uint32(as)+24))
	F = Fn15814(m, E+t<<1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	if F == 0 {
		f = h
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = t
	at = 10
	au = F + E<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = au + t<<(uint(at)%32)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cK = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(u)+16))
	cM = *(*int64)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(u)))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = cN
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = cM
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = cL
	bu = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*uint8)(unsafe.Add(a, uint32(d)+161)) = uint8(bu)
	i = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = Fn15085(m, c, bv, i)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 1 {
		f = i
		g = c
		goto b
	}
	by = Fn15090(m, c, d+128, 34)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 1 {
		f = i
		g = c
		goto b
	}
	bA = Fn15095(m, c, d, 128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 1 {
		f = i
		g = c
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cR
	v = d + 96
	cS = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = cV
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(C)+32))
	aw = 0
	bD = m.G0
	e = bD - 80
	m.G0 = e
	ax = l0 + 176
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	az = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(aw)
	j = d + 32
	cW = *(*int64)(unsafe.Add(a, uint32(j)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = c3
	if bC == 4 {
		goto k
	}
	G = 11401
l:
	if az != 0 {
		goto m
	}
n:
	if ay == 0 {
		goto o
	}
	I = 0
	aD = ay
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	bK = Fn17733(m, c, av, G, e, bJ+I)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto q
	}
	J = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	bN = bM + J
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bN)
	aE = aD - J
	if aE != 0 {
		I = I + 1024
		aD = aE
		goto p
	}
	w = J
e:
	Fn15911(m, e, 66)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.G0 = e + 80
	if w == 0 {
		f = i
		g = c
		goto b
	}
	bP = Fn17744(m, l0, c, l0+160, l0+168)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		f = i
		g = c
		goto b
	}
	bR = Fn17716(m, l0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		f = i
		g = c
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+52))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bX = Fn15085(m, c, bW, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 1 {
		f = i
		g = c
		goto b
	}
	bZ = Fn15090(m, c, bT, bV)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 1 {
		f = i
		g = c
		goto b
	}
	b1 = Fn15095(m, c, l0+48, 64)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 1 {
		f = i
		g = c
		goto b
	}
	b3 = m.G0
	b = b3 - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(x)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	r = *(*int32)(unsafe.Add(a, uint32(x)+48))
	y = Fn15905(m, r, 8978442, 716)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if y == 0 {
		ai = h
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	b7 = Fn15941(m, b+8, y, r)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		goto c
	}
	b9 = Fn15951(m, b+8, l0+16, 32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto c
	}
	cb = Fn15951(m, b+8, l0+112, 32)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto c
	}
	cd = Fn15951(m, b+8, l0+48, 64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto c
	}
	if b6 == 4 {
		goto r
	}
	L = 11391
s:
	if aF != 0 {
		goto t
	}
u:
	if K != 0 {
		goto v
	}
w:
	a4 = b + 36
	if a4 == 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+8)+12))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cn
	a5 = 1
y:
	if a5 == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if co != r {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Fn15915(m, cp, r, 8978442, 744)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = y
	cr = Fn15947(m, b+8)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ai = 1
h:
	m.G0 = b + 48
	f = ai
	g = c
b:
	Fn15083(m, g)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn15911(m, d+128, 34)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn15911(m, d, 128)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.G0 = d + 176
	if B == 0 {
		goto z
	}
	if f == 0 {
		ao = h
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+48))
	aj = 0
	if a6 == aj {
		an = aj
		goto j
	}
	ak = cz
	al = B
	a7 = a6
A:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a8 == a9 {
		goto B
	}
	an = a8 - a9
j:
	if an == 0 {
		goto C
	}
	Fn17741(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15027(m, 8974479, 497, 8407385)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	Fn15028(m, 57, 158, 8934451, s)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ao = h
i:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+48))
	Fn15915(m, B, cI, 8974479, 501)
	a = m.M
	cJ = m.ExcPending
	if cJ == 0 {
		z = ao
		goto d
	}
a:
	return 0
g:
	f = h
	g = 0
	goto b
k:
	G = 11400
	goto l
m:
	aA = az
	H = aw
D:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = Fn17733(m, c, av, G, e, bE+H)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto E
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	aB = 1
	bI = bH + aB
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bI)
	aC = aA - aB
	if aC != 0 {
		aA = aC
		H = H + 1024
		goto D
	}
	goto n
E:
	w = 0
	goto e
o:
	w = 1
	goto e
q:
	w = 0
	goto e
c:
	ct = Fn15947(m, b+8)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn15915(m, y, r, 8978442, 750)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ai = h
	goto h
r:
	L = 11390
	goto s
t:
	N = 0
	aG = aF
F:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cg = m.T0[L].(func(*base.Module, int32, int32) int32)(m, cf+N, b+8)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto c
	}
	aH = aG - 1
	if aH != 0 {
		N = N + 1024
		aG = aH
		goto F
	}
	goto u
v:
	O = 0
	aI = K
G:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	cj = m.T0[L].(func(*base.Module, int32, int32) int32)(m, ci+O, b+8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto c
	}
	aJ = aI - 1
	if aJ != 0 {
		O = O + 1024
		aI = aJ
		goto G
	}
	P = b4
	aK = h
H:
	Q = -32
I:
	cl = Fn15934(m, b+8, 13, b+40)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto c
	}
	k = 4096
	l = Q + P
	aL = 32
	R = *(*int32)(unsafe.Add(a, uint32(l+aL)))
	aM = k - R
	n = 8384514
	o = 31
	S = aM & (R - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	p = -1
	aN = S ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	T = *(*int32)(unsafe.Add(a, uint32(l+36)))
	aO = k - T
	U = aO & (T - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	aP = U ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	V = *(*int32)(unsafe.Add(a, uint32(l+40)))
	aQ = k - V
	W = aQ & (V - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	aR = W ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	X = *(*int32)(unsafe.Add(a, uint32(l+44)))
	aS = k - X
	Y = aS & (X - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	aT = Y ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	Z = *(*int32)(unsafe.Add(a, uint32(l+48)))
	aU = k - Z
	aa = aU & (Z - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	aV = aa ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	ab = *(*int32)(unsafe.Add(a, uint32(l+52)))
	aW = k - ab
	ac = aW & (ab - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	aX = ac ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	ad = *(*int32)(unsafe.Add(a, uint32(l+56)))
	aY = k - ad
	ae = aY & (ad - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	aZ = ae ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	af = *(*int32)(unsafe.Add(a, uint32(l+60)))
	a0 = k - af
	ag = a0 & (af - n) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	a1 = ag ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = 8384513
	bb = base.I64_extend_i32_u(aU&aV | aa&(q-Z))
	*(*int64)(unsafe.Add(a, uint32(ah))) = base.I64_extend_i32_u(aM&aN|S&(q-R)) | base.I64_extend_i32_u(aO&aP|U&(q-T))<<13 | base.I64_extend_i32_u(aQ&aR|W&(q-V))<<26 | base.I64_extend_i32_u(aS&aT|Y&(q-X))<<39 | bb<<52
	bc = base.I64_extend_i32_u(aW&aX|ac&(q-ab))<<1 | int64(uint64(bb)>>12) | base.I64_extend_i32_u(aY&aZ|ae&(q-ad))<<14 | base.I64_extend_i32_u(a0&a1|ag&(q-af))<<27
	*(*uint32)(unsafe.Add(a, uint32(ah)+8)) = uint32(bc)
	c4 = int64(uint64(bc) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(ah)+12)) = uint8(c4)
	a2 = Q + aL
	if uint32(a2) < 992 {
		Q = a2
		goto I
	}
	a3 = aK + 1
	if a3 != K {
		P = P + 1024
		aK = a3
		goto H
	}
	goto w
x:
	a5 = 0
	goto y
z:
	z = f
	goto d
B:
	am = 1
	ba = a7 - am
	if ba != 0 {
		ak = ak + am
		al = al + am
		a7 = ba
		goto A
	}
	an = aj
	goto j
C:
	ao = 1
	goto i
}
func Fn20443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, bk, bl, bm, bn, N, bo, aH, aR, bp, bq, as, aI, aJ, br, aK int64
	var aS, bs, bt, bu, bv, bw int64
	var eL, b, K, aT, bx, eM, eN, eO, eP, eQ, aU, eR, by, aV, aW, eS int32
	var eT, bz, eU, bA, v, O, bB, at, e, bC, bD, bE, bF, eV, bG, bH int32
	var eW, eX, bI, bJ, eY, eZ, e0, e1, bK, bL, e2, bM, e3, bN, e4, bO int32
	var e5, bP, e6, e7, e8, e9, Y, Z, fa, bQ, bR, w, fb, bS, aX, bT int32
	var bU, fc, fd, fe, ff, fg, fh, fi, fj, aa, au, fk, bV, ab, bW, aY int32
	var fl, bX, P, aZ, bY, bZ, fm, b0, fn, b1, b2, x, aL, aM, aN, y int32
	var Q, b3, av, f, b4, b5, b6, b7, fo, b8, b9, fp, fq, ca, cb, fr int32
	var fs, ft, fu, cc, cd, fv, ce, fw, cf, fx, cg, fy, ch, fz, fA, fB int32
	var fC, ac, ad, fD, ci, cj, z, aO, fE, aw, o, L, fF, a0, A, R int32
	var ck, ax, g, cl, cm, cn, co, fG, cp, cq, fH, fI, cr, cs, fJ, fK int32
	var fL, fM, ct, cu, fN, cv, fO, cw, fP, cx, fQ, cy, fR, fS, fT, fU int32
	var ae, af, fV, cz, cA, p, a1, cB, d, cC, cD, a2, a3, a4, cE, cF int32
	var cG, a5, cH, a6, fW, fX, B, S, cI, ay, h, cJ, cK, cL, cM, fY int32
	var cN, cO, fZ, f0, cP, cQ, f1, f2, f3, f4, cR, cS, f5, cT, f6, cU int32
	var f7, cV, f8, cW, f9, ga, gb, gc, ag, ah, gd, cX, cY, q, ge, a7 int32
	var az, cZ, gf, gg, c0, gh, gi, gj, gk, c1, gl, aP, c2, gm, gn, gp int32
	var c3, gq, gr, gs, gt, gu, c4, gv, c5, gw, gx, gy, gz, gA, gB, gC int32
	var gD, C, T, c6, aA, i, c7, c8, c9, da, gE, db, dc, gF, gG, dd int32
	var de, gH, gI, gJ, gK, df, dg, gL, dh, gM, di, gN, dj, gO, dk, gP int32
	var gQ, gR, gS, ai, aj, gT, dl, dm, D, a8, dn, a9, do, ba, bb, E int32
	var U, dp, aB, j, dq, dr, ds, dt, gU, du, dv, gV, gW, dw, dx, gX int32
	var gY, gZ, g0, dy, dz, g1, dA, g2, dB, g3, dC, g4, dD, g5, g6, g7 int32
	var g8, ak, al, g9, dE, dF, r, bc, ha, dG, dH, I, dI, F, V, dJ int32
	var aC, k, dK, dL, dM, dN, hb, dO, dP, hc, hd, dQ, dR, he, hf, hg int32
	var hh, dS, dT, hi, dU, hj, dV, hk, dW, hl, dX, hm, hn, ho, hp, am int32
	var an, hq, dY, dZ, s, hr, d0, d1, d2, d3, bd, d4, d5, be, d6, d7 int32
	var bf, aD, hs, bg, J, G, W, d8, aE, l, d9, ea, eb, ec, ht, ed int32
	var ee, hu, hv, ef, eg, hw, hx, hy, hz, eh, ei, hA, ej, hB, ek, hC int32
	var el, hD, em, hE, hF, hG, hH, ao, ap, hI, en, eo, t, hJ, aQ, ep int32
	var hK, eq, er, hL, hM, hN, hO, bh, hP, bi, hQ, hR, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, H, X, es, aF, n, et, eu, ev, ew, h0, ex, ey int32
	var h1, h2, ez, eA, h3, h4, h5, h6, eB, eC, h7, eD, h8, eE, h9, eF int32
	var ia, eG, ib, ic, id, ie, aq, ar, ig, eH, eI, u, ih, ii, eJ, eK int32
	var ij, ik, il, im, bj, in, c int32
	aG = 0
	eL = m.G0
	b = eL - 128
	m.G0 = b
	K = -5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aT != 91 {
		goto G
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC+l1))))
	if gD&15 != 11 {
		goto H
	}
	C = b + 124
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) <= uint32(l1) {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aA + l1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c8 = int32(uint32(c7) >> 4)
	if uint32(c7) <= 191 {
		ai = c8
		aj = 1
		goto m
	}
	switch c8 - 12 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	df = l1 + 8
	if uint32(T) <= uint32(df) {
		goto M
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if gL != 0 {
		goto N
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if gM != 0 {
		goto O
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if gN != 0 {
		goto P
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if gO != 0 {
		goto Q
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(df+aA))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	ai = gP | (gQ<<16 | gR<<24 | gS<<8)
	aj = 9
m:
	bo = base.I64_extend_i32_u(aj) + (base.I64_extend_i32_u(ai) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(T)) < uint64(bo) {
		goto R
	}
S:
	dl = ai
	dm = aj
T:
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	D = dm
c:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if 246 <= uint32((a8-58)&255) {
		goto U
	}
	if a8&255 != 35 {
		c = K
		goto a
	}
	E = b + 68
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) <= uint32(l1) {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = aB + l1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	dr = int32(uint32(dq) >> 4)
	if uint32(dq) <= 191 {
		ak = dr
		al = 1
		goto n
	}
	switch dr - 12 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
	dy = l1 + 8
	if uint32(U) <= uint32(dy) {
		goto Z
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if g1 != 0 {
		goto aa
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if g2 != 0 {
		goto ab
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if g3 != 0 {
		goto ac
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if g4 != 0 {
		goto ad
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dy+aB))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	ak = g5 | (g6<<16 | g7<<24 | g8<<8)
	al = 9
n:
	bp = base.I64_extend_i32_u(al) + (base.I64_extend_i32_u(ak) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(U)) < uint64(bp) {
		goto ae
	}
af:
	dE = ak
	dF = al
ag:
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	r = dF
d:
	if r == 0 {
		as = aG
		goto z
	}
	bc = l1 + r
	ha = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dG = bc + ha
	if uint32(dG) <= uint32(bc) {
		as = aG
		goto z
	}
	dH = 0
	I = bc
ah:
	dI = dH + 1
	F = b + 68
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) <= uint32(I) {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = aC + I
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	dL = int32(uint32(dK) >> 4)
	if uint32(dK) <= 191 {
		am = dL
		an = 1
		goto o
	}
	switch dL - 12 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	dS = I + 8
	if uint32(V) <= uint32(dS) {
		goto am
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if hi != 0 {
		goto an
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if hj != 0 {
		goto ao
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if hk != 0 {
		goto ap
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if hl != 0 {
		goto aq
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dS+aC))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	am = hm | (hn<<16 | ho<<24 | hp<<8)
	an = 9
o:
	bq = base.I64_extend_i32_u(an) + (base.I64_extend_i32_u(am) + base.I64_extend_i32_u(I))
	if uint64(base.I64_extend_i32_u(V)) < uint64(bq) {
		goto ar
	}
as:
	dY = am
	dZ = an
at:
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	s = dZ
e:
	if s == 0 {
		goto au
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d0 = hr + (I + s)
	if uint32(d0) < uint32(dG) {
		dH = dI
		I = d0
		goto ah
	}
au:
	as = base.I64_extend_i32_u(dI)
z:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if d1 == 45 {
		goto av
	}
	d6 = d1
	d7 = 2
	br = as
aw:
	if d6&255 != 93 {
		c = K
		goto a
	}
	bf = d7
	aK = br
ax:
	aD = l1 + D
	hs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bg = aD + hs
	if uint32(bg) <= uint32(aD) {
		bh = aD
		bv = aK
		goto A
	}
	if aK != 0 {
		goto ay
	}
	ep = aD
az:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eq = hK + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(eq)
	if 999 < uint32(eq&65535) {
		goto aA
	}
	er = Fn20443(m, l0, ep, l2+bf+1, 0)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto b
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	hN = hM - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(hN)
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hO != 0 {
		bj = er
		goto w
	}
	c = er
a:
	m.G0 = b + 128
	return c
w:
	Fn20460(m, l0, l1)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto b
	}
	c = bj
	goto a
B:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	if 12 < uint32(hZ&15) {
		c = L
		goto a
	}
	H = b + 124
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) <= uint32(d) {
		goto aB
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = aF + d
	et = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	eu = int32(uint32(et) >> 4)
	if uint32(et) <= 191 {
		aq = eu
		ar = 1
		goto p
	}
	switch eu - 12 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
	}
	eB = d + 8
	if uint32(X) <= uint32(eB) {
		goto aF
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if h7 != 0 {
		goto aG
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if h8 != 0 {
		goto aH
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	if h9 != 0 {
		goto aI
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if ia != 0 {
		goto aJ
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(eB+aF))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(n+7))))
	aq = ib | (ic<<16 | id<<24 | ie<<8)
	ar = 9
p:
	bw = base.I64_extend_i32_u(ar) + (base.I64_extend_i32_u(aq) + base.I64_extend_i32_u(d))
	if uint64(base.I64_extend_i32_u(X)) < uint64(bw) {
		goto aK
	}
aL:
	eH = aq
	eI = ar
aM:
	*(*int32)(unsafe.Add(a, uint32(H))) = eH
	u = eI
f:
	if u == 0 {
		c = L
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(aw) < uint32(ih+(u+d)) {
		c = L
		goto a
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eJ = ii + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(eJ)
	if 999 < uint32(eJ&65535) {
		goto aN
	}
	eK = Fn20443(m, l0, d, aa+aM, o)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto b
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	il = ik - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(il)
	im = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if im == 0 {
		c = eK
		goto a
	}
	bj = eK
	goto w
G:
	if aT != 46 {
		goto aO
	}
	aa = l2 + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(au+l1))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if bV != 34 {
		goto aP
	}
	bX = l2 + 2
	P = 1
aQ:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(P+aa))))
	if aZ != 92 {
		goto aR
	}
	b0 = P + 1
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aa+b0))))
	if fn != 0 {
		goto aS
	}
	b1 = P
aT:
	b2 = b1
aU:
	P = b2 + 1
	goto aQ
aO:
	if aT != 0 {
		c = K
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if bx == 0 {
		goto l
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if eM != 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eN == 0 {
		goto aV
	}
	bA = bx
aW:
	v = b + 124
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) <= uint32(l1) {
		goto aX
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = at + l1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bD = int32(uint32(bC) >> 4)
	if uint32(bC) <= 191 {
		Y = bD
		Z = 1
		goto q
	}
	switch bD - 12 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	bK = l1 + 8
	if uint32(O) <= uint32(bK) {
		goto a1
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if e2 != 0 {
		goto a2
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if e3 != 0 {
		goto a3
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if e4 != 0 {
		goto a4
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if e5 != 0 {
		goto a5
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bK+at))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	Y = e6 | (e7<<16 | e8<<24 | e9<<8)
	Z = 9
q:
	bk = base.I64_extend_i32_u(Z) + (base.I64_extend_i32_u(Y) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(O)) < uint64(bk) {
		goto a6
	}
a7:
	bQ = Y
	bR = Z
a8:
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	w = bR
g:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bS = w + fb
	switch bA&255 - 1 {
	case 0:
		goto a9
	default:
	case 2:
		goto l
	case 4:
		goto ba
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20455(m, l0, l1, bS, fh, fi)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	c = l1
	goto a
aV:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = 100
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = eO + eR
	if uint32(by) <= uint32(aU) {
		goto bb
	}
	aV = by + aU
bc:
	aW = Fn19943(m, eQ, base.I64_extend_i32_u(aV))
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	if aW == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bz != 0 {
		goto be
	}
bf:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	bA = eU
	goto aW
bb:
	aV = aU
	goto bc
b:
	return 0
bd:
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(eT)
	goto l
be:
	base.MemoryCopy(m, aW, eP, bz)
	goto bf
aX:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	w = bB
	goto g
a0:
	bI = l1 + 4
	if uint32(O) <= uint32(bI) {
		goto bg
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bI+at))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	Y = eY | (eZ<<16 | e0<<24 | e1<<8)
	Z = 5
	goto q
aZ:
	bG = l1 + 2
	if uint32(O) <= uint32(bG) {
		goto bh
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bG+at))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Y = eW | eX<<8
	Z = 3
	goto q
aY:
	bE = l1 + 1
	if !(uint32(O) <= uint32(bE)) {
		eV = int32(*(*uint8)(unsafe.Add(a, uint32(bE+at))))
		Y = eV
		Z = 2
		goto q
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	w = bF
	goto g
bh:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	w = bH
	goto g
bg:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	w = bJ
	goto g
a1:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	w = bL
	goto g
a2:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	w = bM
	goto g
a3:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	w = bN
	goto g
a4:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	w = bO
	goto g
a5:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	w = bP
	goto g
a6:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(O-fa)) < uint64(bk) {
		bQ = 0
		bR = 0
		goto a8
	}
	goto a7
ba:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l2-1))))
	if fd != 93 {
		goto bi
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20455(m, l0, l1, 0, fe, ff)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	goto l
a9:
	if l3 != 0 {
		goto bj
	}
	aX = l1
bk:
	if l3 != 0 {
		goto bl
	}
	bT = 0
bm:
	bU = 0
	Fn20455(m, l0, aX, bS+bT, bU, bU)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	c = aX
	goto a
bj:
	aX = l3
	goto bk
bl:
	bT = l1 - l3
	goto bm
bi:
	c = -3
	goto a
C:
	if fk&15 != 12 {
		c = -2
		goto a
	}
	y = b + 124
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) <= uint32(l1) {
		goto bn
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = av + l1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b5 = int32(uint32(b4) >> 4)
	if uint32(b4) <= 191 {
		ac = b5
		ad = 1
		goto r
	}
	switch b5 - 12 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	default:
	}
	cc = l1 + 8
	if uint32(Q) <= uint32(cc) {
		goto br
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if fv != 0 {
		goto bs
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if fw != 0 {
		goto bt
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if fx != 0 {
		goto bu
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if fy != 0 {
		goto bv
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cc+av))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	ac = fz | (fA<<16 | fB<<24 | fC<<8)
	ad = 9
r:
	bl = base.I64_extend_i32_u(ad) + (base.I64_extend_i32_u(ac) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(Q)) < uint64(bl) {
		goto bw
	}
bx:
	ci = ac
	cj = ad
by:
	*(*int32)(unsafe.Add(a, uint32(y))) = ci
	z = cj
h:
	aO = z + l1
	fE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aw = aO + fE
	if uint32(aO) < uint32(aw) {
		goto bz
	}
	az = aO
bA:
	if uint32(aw) < uint32(az) {
		goto bB
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if uint32(cZ) < 3 {
		c = -2
		goto a
	}
	if cZ == 5 {
		goto bC
	}
bD:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gg
	if aN != 0 {
		goto bE
	}
	c0 = 9
bF:
	Fn20457(m, b+8, c0, base.I64_extend_i32_u(x), 0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto b
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	gk = gi | gj
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(gk)
	c1 = Fn20458(m, l0, b+68, aa+aM)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto b
	}
	if 4294967290 < uint32(c1) {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c2 = aP + x
	gm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gn = Fn20459(m, l0, c2+gm)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	if gn == 0 {
		goto s
	}
	c3 = 0
	gq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn20455(m, l0, az, c3, c3, gq+c2)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if gs != 0 {
		goto s
	}
	if aP != 0 {
		goto bG
	}
bH:
	c4 = az + aP
	if x != 0 {
		goto bI
	}
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c5 != 0 {
		goto bK
	}
bL:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if gy == 0 {
		goto s
	}
	Fn20460(m, l0, l1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto b
	}
s:
	Fn20442(m, b+68)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
	Fn20442(m, b+8)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
	c = c1
	goto a
x:
	if ab == 0 {
		c = K
		goto a
	}
	x = ab
	aL = aa
	aM = ab
	aN = 1
	goto C
aP:
	ab = 0
	bW = bV
bM:
	aY = bW & 255
	if aY == 0 {
		goto x
	}
	if aY == 46 {
		goto x
	}
	if aY == 91 {
		goto x
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(l2+2)))))
	ab = ab + 1
	bW = fl
	goto bM
aR:
	if aZ == 0 {
		c = K
		goto a
	}
	if aZ != 34 {
		b2 = P
		goto aU
	}
	bY = 1
	bZ = P - bY
	fm = Fn28008(m, bX, 92, bZ)
	a = m.M
	x = bZ
	aL = bX
	aM = P + bY
	aN = base.B2i32(fm == 0)
	goto C
aS:
	b1 = b0
	goto aT
bn:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	z = b3
	goto h
bq:
	ca = l1 + 4
	if uint32(Q) <= uint32(ca) {
		goto bN
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ca+av))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	ac = fr | (fs<<16 | ft<<24 | fu<<8)
	ad = 5
	goto r
bp:
	b8 = l1 + 2
	if uint32(Q) <= uint32(b8) {
		goto bO
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b8+av))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	ac = fp | fq<<8
	ad = 3
	goto r
bo:
	b6 = l1 + 1
	if !(uint32(Q) <= uint32(b6)) {
		fo = int32(*(*uint8)(unsafe.Add(a, uint32(b6+av))))
		ac = fo
		ad = 2
		goto r
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	z = b7
	goto h
bO:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	z = b9
	goto h
bN:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	z = cb
	goto h
br:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	z = cd
	goto h
bs:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	z = ce
	goto h
bt:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	z = cf
	goto h
bu:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	z = cg
	goto h
bv:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	z = ch
	goto h
bw:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(Q-fD)) < uint64(bl) {
		ci = 0
		cj = 0
		goto by
	}
	goto bx
bz:
	o = aO
bP:
	L = -1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(o+au))))
	a0 = fF & 15
	if uint32(a0-11) < 4294967292 {
		c = L
		goto a
	}
	A = b + 124
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) <= uint32(o) {
		goto bQ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ax + o
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cm = int32(uint32(cl) >> 4)
	if uint32(cl) <= 191 {
		ae = cm
		af = 1
		goto t
	}
	switch cm - 12 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
	}
	ct = o + 8
	if uint32(R) <= uint32(ct) {
		goto bU
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if fN != 0 {
		goto bV
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if fO != 0 {
		goto bW
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if fP != 0 {
		goto bX
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if fQ != 0 {
		goto bY
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ct+ax))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	ae = fR | (fS<<16 | fT<<24 | fU<<8)
	af = 9
t:
	bm = base.I64_extend_i32_u(af) + (base.I64_extend_i32_u(ae) + base.I64_extend_i32_u(o))
	if uint64(base.I64_extend_i32_u(R)) < uint64(bm) {
		goto bZ
	}
b0:
	cz = ae
	cA = af
b1:
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	p = cA
i:
	if p == 0 {
		c = L
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cB = o + p
	d = a1 + cB
	if uint32(aw) <= uint32(d) {
		c = L
		goto a
	}
	cC = base.B2i32(a0 == 7) | base.B2i32(a0 == 10)
	cD = au + cB
	if aN == 0 {
		goto D
	}
	if cC == 0 {
		goto D
	}
	if x != a1 {
		goto y
	}
	a2 = 0
	if x == a2 {
		a6 = a2
		goto E
	}
	a3 = aL
	a4 = cD
	cE = x
b2:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cF == cG {
		goto b3
	}
	a6 = cF - cG
E:
	if a6 != 0 {
		goto y
	}
	goto B
b4:
	az = a7
	goto bA
bQ:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	p = ck
	goto i
bT:
	cr = o + 4
	if uint32(R) <= uint32(cr) {
		goto b5
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cr+ax))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	ae = fJ | (fK<<16 | fL<<24 | fM<<8)
	af = 5
	goto t
bS:
	cp = o + 2
	if uint32(R) <= uint32(cp) {
		goto b6
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cp+ax))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	ae = fH | fI<<8
	af = 3
	goto t
bR:
	cn = o + 1
	if !(uint32(R) <= uint32(cn)) {
		fG = int32(*(*uint8)(unsafe.Add(a, uint32(cn+ax))))
		ae = fG
		af = 2
		goto t
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	p = co
	goto i
b6:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	p = cq
	goto i
b5:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	p = cs
	goto i
bU:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	p = cu
	goto i
bV:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cv
	p = cv
	goto i
bW:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	p = cw
	goto i
bX:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	p = cx
	goto i
bY:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	p = cy
	goto i
bZ:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(R-fV)) < uint64(bm) {
		cz = 0
		cA = 0
		goto b1
	}
	goto b0
y:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	if 12 < uint32(fX&15) {
		c = L
		goto a
	}
	B = b + 124
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) <= uint32(d) {
		goto b7
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ay + d
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cK = int32(uint32(cJ) >> 4)
	if uint32(cJ) <= 191 {
		ag = cK
		ah = 1
		goto u
	}
	switch cK - 12 {
	case 0:
		goto b8
	case 1:
		goto b9
	case 2:
		goto ca
	default:
	}
	cR = d + 8
	if uint32(S) <= uint32(cR) {
		goto cb
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if f5 != 0 {
		goto cc
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if f6 != 0 {
		goto cd
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if f7 != 0 {
		goto ce
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if f8 != 0 {
		goto cf
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+ay))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	ag = f9 | (ga<<16 | gb<<24 | gc<<8)
	ah = 9
u:
	bn = base.I64_extend_i32_u(ah) + (base.I64_extend_i32_u(ag) + base.I64_extend_i32_u(d))
	if uint64(base.I64_extend_i32_u(S)) < uint64(bn) {
		goto cg
	}
ch:
	cX = ag
	cY = ah
ci:
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	q = cY
j:
	if q == 0 {
		c = L
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = ge + (q + d)
	if uint32(a7) < uint32(aw) {
		o = a7
		goto bP
	}
	goto b4
D:
	fW = Fn20456(m, aL, x, aN, cD, a1, cC)
	a = m.M
	if fW != 0 {
		goto B
	}
	goto y
b3:
	a5 = 1
	cH = cE - a5
	if cH != 0 {
		a3 = a3 + a5
		a4 = a4 + a5
		cE = cH
		goto b2
	}
	a6 = a2
	goto E
b7:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	q = cI
	goto j
ca:
	cP = d + 4
	if uint32(S) <= uint32(cP) {
		goto cj
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(cP+ay))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	ag = f1 | (f2<<16 | f3<<24 | f4<<8)
	ah = 5
	goto u
b9:
	cN = d + 2
	if uint32(S) <= uint32(cN) {
		goto ck
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cN+ay))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	ag = fZ | f0<<8
	ah = 3
	goto u
b8:
	cL = d + 1
	if !(uint32(S) <= uint32(cL)) {
		fY = int32(*(*uint8)(unsafe.Add(a, uint32(cL+ay))))
		ag = fY
		ah = 2
		goto u
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	q = cM
	goto j
ck:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cO
	q = cO
	goto j
cj:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	q = cQ
	goto j
cb:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	q = cS
	goto j
cc:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	q = cT
	goto j
cd:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	q = cU
	goto j
ce:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cV
	q = cV
	goto j
cf:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	q = cW
	goto j
cg:
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(S-gd)) < uint64(bn) {
		cX = 0
		cY = 0
		goto ci
	}
	goto ch
bB:
	c = -1
	goto a
bC:
	gf = Fn20144(m, 9007662, aa+aM, 23764528, 91)
	a = m.M
	if gf != 0 {
		c = -3
		goto a
	}
	goto bD
bE:
	c0 = 10
	goto bF
bG:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, gt+az, gu, aP)
	goto bH
bI:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, gv+c4, aL, x)
	goto bJ
bK:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	base.MemoryCopy(m, gw+c4+x, gx, c5)
	goto bL
H:
	c = -2
	goto a
I:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	D = c6
	goto c
L:
	dd = l1 + 4
	if uint32(T) <= uint32(dd) {
		goto cl
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dd+aA))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	ai = gH | (gI<<16 | gJ<<24 | gK<<8)
	aj = 5
	goto m
K:
	db = l1 + 2
	if uint32(T) <= uint32(db) {
		goto cm
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(db+aA))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	ai = gF | gG<<8
	aj = 3
	goto m
J:
	c9 = l1 + 1
	if !(uint32(T) <= uint32(c9)) {
		gE = int32(*(*uint8)(unsafe.Add(a, uint32(c9+aA))))
		ai = gE
		aj = 2
		goto m
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	D = da
	goto c
cm:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dc
	D = dc
	goto c
cl:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = de
	D = de
	goto c
M:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dg
	D = dg
	goto c
N:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dh
	D = dh
	goto c
O:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = di
	D = di
	goto c
P:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dj
	D = dj
	goto c
Q:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	D = dk
	goto c
R:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(T-gT)) < uint64(bo) {
		dl = 0
		dm = 0
		goto T
	}
	goto S
U:
	dn = a8
	a9 = 1
	aH = aG
cn:
	if uint64(aH) < 4294967295 {
		goto co
	}
	aR = aH
cp:
	do = 1
	ba = a9 + do
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l2+a9+do))))
	if 245 < uint32((bb-58)&255) {
		dn = bb
		a9 = ba
		aH = aR
		goto cn
	}
	if uint32(ba) < 2 {
		c = K
		goto a
	}
	if bb&255 == 93 {
		bf = ba
		aK = aR
		goto ax
	}
	c = K
	goto a
co:
	aR = aH*10 + base.I64_extend_i32_u(dn)&255 - 48
	goto cp
V:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dp
	r = dp
	goto d
Y:
	dw = l1 + 4
	if uint32(U) <= uint32(dw) {
		goto cq
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dw+aB))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	ak = gX | (gY<<16 | gZ<<24 | g0<<8)
	al = 5
	goto n
X:
	du = l1 + 2
	if uint32(U) <= uint32(du) {
		goto cr
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(du+aB))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ak = gV | gW<<8
	al = 3
	goto n
W:
	ds = l1 + 1
	if !(uint32(U) <= uint32(ds)) {
		gU = int32(*(*uint8)(unsafe.Add(a, uint32(ds+aB))))
		ak = gU
		al = 2
		goto n
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dt
	r = dt
	goto d
cr:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	r = dv
	goto d
cq:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	r = dx
	goto d
Z:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dz
	r = dz
	goto d
aa:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	r = dA
	goto d
ab:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dB
	r = dB
	goto d
ac:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dC
	r = dC
	goto d
ad:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	r = dD
	goto d
ae:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(U-g9)) < uint64(bp) {
		dE = 0
		dF = 0
		goto ag
	}
	goto af
ai:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dJ
	s = dJ
	goto e
al:
	dQ = I + 4
	if uint32(V) <= uint32(dQ) {
		goto cs
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aC))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	am = he | (hf<<16 | hg<<24 | hh<<8)
	an = 5
	goto o
ak:
	dO = I + 2
	if uint32(V) <= uint32(dO) {
		goto ct
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dO+aC))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	am = hc | hd<<8
	an = 3
	goto o
aj:
	dM = I + 1
	if !(uint32(V) <= uint32(dM)) {
		hb = int32(*(*uint8)(unsafe.Add(a, uint32(dM+aC))))
		am = hb
		an = 2
		goto o
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dN
	s = dN
	goto e
ct:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	s = dP
	goto e
cs:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	s = dR
	goto e
am:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	s = dT
	goto e
an:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	s = dU
	goto e
ao:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dV
	s = dV
	goto e
ap:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	s = dW
	goto e
aq:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	s = dX
	goto e
ar:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(V-hq)) < uint64(bq) {
		dY = 0
		dZ = 0
		goto at
	}
	goto as
av:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if uint32((d2-58)&255) < 246 {
		c = K
		goto a
	}
	d3 = d2
	bd = 3
	aI = aG
cu:
	if uint64(aI) < 4294967295 {
		goto cv
	}
	aJ = aI
cw:
	d4 = 1
	d5 = bd + d4
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bd+d4))))
	if 245 < uint32((be-58)&255) {
		d3 = be
		bd = d5
		aI = aJ
		goto cu
	}
	if uint64(as) < uint64(aJ) {
		goto cx
	}
	d6 = be
	d7 = d5
	br = as - aJ
	goto aw
cv:
	aJ = aI*10 + base.I64_extend_i32_u(d3)&255 - 48
	goto cw
cx:
	c = -2
	goto a
A:
	if uint32(bg) < uint32(bh) {
		goto cy
	}
	if bv != 0 {
		goto cz
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if uint32(hP) < 3 {
		c = -2
		goto a
	}
	bi = Fn20458(m, l0, b+68, l2+bf+1)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto b
	}
	if 4294967290 < uint32(bi) {
		goto F
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hS = Fn20459(m, l0, hR)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto b
	}
	if hS == 0 {
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn20455(m, l0, bh, 0, hU, hV)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto b
	}
F:
	Fn20442(m, b+68)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hY == 0 {
		c = bi
		goto a
	}
	bj = bi
	goto w
ay:
	J = aD
	aS = 1 - aK
cA:
	G = b + 124
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) <= uint32(J) {
		goto cB
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = aE + J
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ea = int32(uint32(d9) >> 4)
	if uint32(d9) <= 191 {
		ao = ea
		ap = 1
		goto v
	}
	switch ea - 12 {
	case 0:
		goto cC
	case 1:
		goto cD
	case 2:
		goto cE
	default:
	}
	eh = J + 8
	if uint32(W) <= uint32(eh) {
		goto cF
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if hA != 0 {
		goto cG
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if hB != 0 {
		goto cH
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if hC != 0 {
		goto cI
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if hD != 0 {
		goto cJ
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(eh+aE))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	ao = hE | (hF<<16 | hG<<24 | hH<<8)
	ap = 9
v:
	bs = base.I64_extend_i32_u(ap) + (base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(J))
	if uint64(base.I64_extend_i32_u(W)) < uint64(bs) {
		goto cK
	}
cL:
	en = ao
	eo = ap
cM:
	*(*int32)(unsafe.Add(a, uint32(G))) = en
	t = eo
k:
	if t == 0 {
		goto cN
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aQ = hJ + (J + t)
	if uint32(bg) <= uint32(aQ) {
		goto cO
	}
	bt = 1
	bu = aS + bt
	if bu != bt {
		J = aQ
		aS = bu
		goto cA
	}
	ep = aQ
	goto az
cB:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = d8
	t = d8
	goto k
cE:
	ef = J + 4
	if uint32(W) <= uint32(ef) {
		goto cP
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ef+aE))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ao = hw | (hx<<16 | hy<<24 | hz<<8)
	ap = 5
	goto v
cD:
	ed = J + 2
	if uint32(W) <= uint32(ed) {
		goto cQ
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ed+aE))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	ao = hu | hv<<8
	ap = 3
	goto v
cC:
	eb = J + 1
	if !(uint32(W) <= uint32(eb)) {
		ht = int32(*(*uint8)(unsafe.Add(a, uint32(eb+aE))))
		ao = ht
		ap = 2
		goto v
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ec
	t = ec
	goto k
cQ:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ee
	t = ee
	goto k
cP:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = eg
	t = eg
	goto k
cF:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	t = ei
	goto k
cG:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	t = ej
	goto k
cH:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	t = ek
	goto k
cI:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = el
	t = el
	goto k
cJ:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = em
	t = em
	goto k
cK:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(W-hI)) < uint64(bs) {
		en = 0
		eo = 0
		goto cM
	}
	goto cL
cN:
	c = -1
	goto a
cO:
	bh = aQ
	bv = 0 - aS
	goto A
aA:
	c = -4
	goto a
cy:
	c = -1
	goto a
cz:
	c = -2
	goto a
aB:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	u = es
	goto f
aE:
	ez = d + 4
	if uint32(X) <= uint32(ez) {
		goto cR
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ez+aF))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	aq = h3 | (h4<<16 | h5<<24 | h6<<8)
	ar = 5
	goto p
aD:
	ex = d + 2
	if uint32(X) <= uint32(ex) {
		goto cS
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(ex+aF))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	aq = h1 | h2<<8
	ar = 3
	goto p
aC:
	ev = d + 1
	if !(uint32(X) <= uint32(ev)) {
		h0 = int32(*(*uint8)(unsafe.Add(a, uint32(ev+aF))))
		aq = h0
		ar = 2
		goto p
	}
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ew
	u = ew
	goto f
cS:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	u = ey
	goto f
cR:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eA
	u = eA
	goto f
aF:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eC
	u = eC
	goto f
aG:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	u = eD
	goto f
aH:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	u = eE
	goto f
aI:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eF
	u = eF
	goto f
aJ:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = eG
	u = eG
	goto f
aK:
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(X-ig)) < uint64(bw) {
		eH = 0
		eI = 0
		goto aM
	}
	goto aL
aN:
	c = -4
	goto a
}
func Fn20458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int64
	var g, h, i, j, c, k, l, n, o, p, d, e, q, r, s, t int32
	var u, v, w, f int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if h == 0 {
		goto a
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+39)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	d = p + c
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(k == 46) + 23771192
	if uint32(d&65535) <= 999 {
		goto b
	}
	f = -4
c:
	return f
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	return 0
b:
	e = 0
	q = Fn20443(m, l1, e, l2, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
		t = s - 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(t)
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
		w = u | v
		*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(w)
		f = q
		goto c
	}
	return 0
}
func Fn20789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, c, ai, f, d, C, b, a1, s, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, aj, ak, bf, u, t, bg, bh, n, o, bi int32
	var bj, bk, Q, bl, al, am, an, ao, ap, bm, aq, ar, as, at, au, bn int32
	var p, g, av, bo, bp, bq, br, v, aw, ax, R, bs, bt, bu, bv, w int32
	var ay, S, bw, bx, by, bz, x, bA, az, bB, bC, bD, bE, y, aA, aB int32
	var T, bF, bG, bH, bI, z, U, bJ, V, bK, bL, bM, bN, W, D, X int32
	var Y, bO, bP, bQ, bR, E, bS, bT, Z, F, bU, aC, aa, bV, bW, bX int32
	var bY, G, bZ, b0, e, q, H, b1, b2, aD, b3, b4, b5, I, J, b6 int32
	var b7, i, aE, b8, b9, ca, cb, A, aF, K, cc, ab, cd, ce, aG, aH int32
	var cf, cg, ch, ci, B, aI, ac, ad, cj, aJ, ck, cl, cm, L, aK, cn int32
	var N, co, ae, r, aL, aM, j, aN, aO, cp, aP, aQ, aR, cq, aS, aT int32
	var aU, h, k, cr, cs, ct, af, cu, cv, l, ag, cw, aV, cx, cy, cz int32
	var O, aW, aX, aY, P, cA, cB, cC, cD, cE, aZ int32
	var a0 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bd, bp, bt, bx, bC, bG, bP, bW, b3, b9, cg, ck, cx
	ah = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 2 {
		goto n
	}
o:
	if l2 <= 0 {
		t = ah
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 90 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc <= s {
		goto q
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + aj
	ak = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = s*20 + bf
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(u))) = 61
	t = ak
h:
	if l1 != 1 {
		n = t
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bg != 0 {
		n = t
		goto f
	}
	Fn20786(m, l0, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	n = t
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l2 == 0 {
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bi != bj {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bk != 90 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if Q == 0 {
		goto r
	}
	am = Q - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(am)
	an = c + 136
	ao = am & 255
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	if ao != 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aq = bm
	ar = ap
t:
	as = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	p = as
	g = ar
u:
	if l1 == 2 {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bA == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bB <= o {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = bE + o*20
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(y))) = 137
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bF <= T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T + 1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = bI + T*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(z))) = 58
g:
	if g == 0 {
		goto i
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(U) {
		goto i
	}
	bJ = U + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(c+U<<2)+136)) = g
i:
	if p == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(V) {
		goto d
	}
	bK = V + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(c+V<<2)+136)) = p
d:
	switch l1 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bU != 0 {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn20834(m, l0, d, F, 0, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = F
	q = Z
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != b1 {
		i = H
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 <= H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = b5 + H*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(I))) = 132
D:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J <= 0 {
		i = J
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b7 = 2
	*(*uint16)(unsafe.Add(a, uint32(b6+J*20-18))) = uint16(b7)
	i = J
j:
	if l3 != 0 {
		goto E
	}
	aG = i + 1
	aH = aG + base.B2i32(C != 77)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cf <= i {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	ci = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = ci + i*20
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B))) = 40
G:
	ac = 0
	if C == 77 {
		l = ac
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cj <= ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = cm + ad*20
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(L))) = 9
	r = ac
k:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aL == 0 {
		goto I
	}
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	switch j {
	case 0:
		h = j
		k = j
		goto e
	case 1:
		goto J
	default:
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j <= aS {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU + j
	h = aU + 1
	k = j
e:
	Fn20833(m, l0, e, h)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn20788(m, c, cs, h, q, o)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if k == 1 {
		goto L
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k <= cv {
		l = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	l = r
c:
	if n == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cw <= ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = cz + ag*20
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(O))) = 9
l:
	aX = 0
	aY = aX - ai
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(P)+64))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+68))
	if cA+cB < aX {
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(P)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(cD+aY<<2))) = cE
	aZ = l
O:
	return aZ
n:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if a1 == 91 {
		aZ = ah
		goto O
	}
	goto o
p:
	if l1 == 2 {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn20790(m, l0, 55, a9, l2, ba, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = s
	goto h
P:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if a2 == 87 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn20790(m, l0, 58, a6, l2, a7, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = s
	goto f
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn20790(m, l0, 56, a3, l2, a4, f)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		n = s
		goto f
	}
a:
	return 0
q:
	bd = Fn20127(m, b, 61, l2, f, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = 0
	goto h
s:
	at = 2
	au = Q - at
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(au)
	bn = *(*int32)(unsafe.Add(a, uint32(an+au&255<<(uint(at)%32))))
	p = bn
	g = ap
	goto u
r:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	al = bl + 1
	aq = al
	ar = al
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo <= o {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = br + o*20
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(v))) = 137
S:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bs <= R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = bv + R*20
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(w))) = 137
U:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw <= S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = bz + S*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x))) = 58
	goto g
R:
	bp = Fn20127(m, b, 137, av, g, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto S
T:
	bt = Fn20127(m, b, 137, ax, p, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto U
V:
	bx = Fn20127(m, b, 58, p, f, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto g
w:
	bC = Fn20127(m, b, 137, az, g, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto x
y:
	bG = Fn20127(m, b, 58, aB, f, g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto g
A:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if X != 0 {
		goto W
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn20834(m, l0, d, D, 1, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = D
	q = W
	goto b
z:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn20787(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = bM
	q = bL
	goto b
W:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bO <= Y) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 1
		bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
		E = bR + Y*20
		*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
		*(*int32)(unsafe.Add(a, uint32(E))) = 88
		e = D
		q = W
		goto b
	}
	bP = Fn20127(m, b, 88, X, 1, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = D
	q = W
	goto b
B:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bV <= aa) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
		bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
		G = bY + aa*20
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
		*(*int32)(unsafe.Add(a, uint32(G))) = 88
		e = F
		q = Z
		goto b
	}
	bW = Fn20127(m, b, 88, aC, 1, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = F
	q = Z
	goto b
C:
	aD = 0
	b3 = Fn20127(m, b, 132, e, aD, aD)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto D
m:
	if C == 77 {
		l = ae
		goto c
	}
	r = ae
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K + 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = cn + K*20
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+1)) = a0
	co = 9
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(N)+9)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	ae = K
	goto m
E:
	aE = i + 2
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b8 <= i {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = cb + i*20
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A))) = 40
Z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K < cc {
		goto X
	}
	ab = 0
	cd = Fn20127(m, b, 9, ab, ab, ab)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ae = cd
	goto m
Y:
	b9 = Fn20127(m, b, 40, e, aE, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto Z
F:
	cg = Fn20127(m, b, 40, e, aH, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto G
H:
	aJ = 0
	ck = Fn20127(m, b, 9, aJ, f, aJ)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = ac
	goto k
I:
	aM = 0
	h = aM
	k = aM
	goto e
J:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aN != 0 {
		aQ = 1
		aR = aN - aQ
		*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aR)
		cq = *(*int32)(unsafe.Add(a, uint32(c+aR&255<<2)+136))
		h = cq
		k = aQ
		goto e
	}
	aO = 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = cp + aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	h = aP
	k = aO
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS - j
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT + j
	h = aT
	k = j
	goto e
L:
	if h == 0 {
		l = r
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(af) {
		l = r
		goto c
	}
	cu = af + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(c+af<<2)+136)) = h
	l = r
	goto c
M:
	aV = 0
	cx = Fn20127(m, b, 9, aV, n, aV)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto l
N:
	Fn20684(m, P, b, aY)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	return l
}
func Fn20836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aA, b, j, U, V, W, X, aB, aC, Y, f, aD, q, aE, h int32
	var aF, Z, C, aa, aG, aH, aI, aJ, aK, D, ab, aL, aM, aN, ac, aO int32
	var aP, E, c, g, aQ, n, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, F, ad, bb, bc, bd, ae int32
	var af, t, be, bf, bg, bh, bi, G, bj, u, bk, v, ag, i, d, H int32
	var e, bl, ah, ai, bm, bn, bo, bp, bq, aj, br, bs, bt, bu, bv, bw int32
	var ak, al, bx, by, am, bz, bA, I, bB, J, bC, bD, bE, w, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, K, bU, L int32
	var bV, bW, bX, x, bY, an, bZ, b0, b1, ao, ap, b2, b3, aq, b4, N int32
	var b5, O, b6, b7, b8, y, b9, ca, P, cb, cc, cd, ce, cf, ar, as int32
	var z, cg, ch, ci, cj, ck, Q, cl, R, cm, cn, co, A, cp, cq, cr int32
	var at, cs, k, o, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, au, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, l, p, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, B int32
	var S, T, s, av, aw, ax, ay, az, dd int64
	_, _, _, _, _, _, _, _, _, _, _, _ = a3, a5, bo, bC, bV, b6, cd, cm, cE, cG, c6, c8
	r = 0
	aA = m.G0
	b = aA - 368
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = -1
	V = l0
n:
	W = U + 1
	X = *(*int32)(unsafe.Add(a, uint32(V)+168))
	if X != 0 {
		U = W
		V = X
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if aB <= W {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	f = Fn19943(m, j, 24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(f))) = S
	if Y != 0 {
		goto q
	}
	q = l0
r:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = f
	h = Fn19943(m, j, 28)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if h == 0 {
		goto s
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	T = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+224))
	*(*int32)(unsafe.Add(a, uint32(aa)+224)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aG
	base.MemoryFill(m, b+24, C, int32(132))
	base.MemoryFill(m, b+228, C, int32(76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	aH = *(*int32)(unsafe.Add(a, uint32(j)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+268)) = b + 20
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if aI != 0 {
		goto t
	}
	D = r
u:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ab
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aL)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b + 20
	if D == 0 {
		goto v
	}
	E = ab
	c = D
w:
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	g = Fn20114(m, j, 8569508, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if aR != 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+108))
	F = a9 + ba*20
	ad = F - 19
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bb != 0 {
		goto y
	}
	if g == 0 {
		goto b
	}
	bd = 249
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(F-4))) = g
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ae == 0 {
		goto z
	}
	af = 0
	t = Fn20565(m, j, ae, af, af)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if bf != 0 {
		u = r
		goto g
	}
	bg = Fn20556(m, b+304, t)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		u = r
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = bi - 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	Fn20621(m, b+20, t, G, 16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	u = G
g:
	if t == 0 {
		v = u
		goto h
	}
	Fn19924(m, j, t)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	v = u
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag != 0 {
		goto A
	}
B:
	if v == 0 {
		goto i
	}
	as = v ^ -1
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+64))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if cg+ch < 0 {
		goto C
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)+72))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(cj+as<<2))) = ck
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cl <= Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Q + 1
	co = *(*int32)(unsafe.Add(a, uint32(c)+104))
	A = co + Q*20
	az = 0
	*(*int64)(unsafe.Add(a, uint32(A)+1)) = az
	cp = 72
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(A)+9)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
E:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cq == 0 {
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(ct) <= uint32(k) {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)+348))
	if uint32(cu) <= uint32(k) {
		goto G
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)+352))
	if uint32(k) < uint32(cw) {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)+336))
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	*(*int32)(unsafe.Add(a, uint32(o)+336)) = k
e:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = cK
H:
	if au == 0 {
		goto I
	}
J:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_rotl(dd, int64(32))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cO
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l1
	cP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cP
	Fn19921(m, c)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
d:
	Fn20003(m, b+20)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	B = f
f:
	m.G0 = b + 368
	return B
o:
	Fn19984(m, l0, 8630286, 0)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		B = r
		goto f
	}
a:
	return 0
p:
	B = 0
	goto f
q:
	q = Y
	goto r
s:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	B = Z
	goto f
t:
	Fn19984(m, b+20, 8397351, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = aK
	goto u
K:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cR == 0 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(cV) <= uint32(l) {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)+348))
	if uint32(cW) <= uint32(l) {
		goto M
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)+352))
	if uint32(l) < uint32(cY) {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+336))
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	*(*int32)(unsafe.Add(a, uint32(p)+336)) = l
	goto d
v:
	ac = Fn20115(m, b+20)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ac == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = aP
	c = ac
	goto w
x:
	if g == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+356))
	if uint32(aS) <= uint32(g) {
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+348))
	if uint32(aT) <= uint32(g) {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+352))
	if !(uint32(g) < uint32(aV)) {
		aW = *(*int32)(unsafe.Add(a, uint32(n)+336))
		*(*int32)(unsafe.Add(a, uint32(g))) = aW
		*(*int32)(unsafe.Add(a, uint32(n)+336)) = g
		goto b
	}
N:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+528))
	if aX != 0 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[96]))
	if aZ != 0 {
		goto Q
	}
R:
	a7 = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[a7].(func(*base.Module, int32))(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
O:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+344)) = g
	goto b
P:
	Fn19923(m, n, g)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
Q:
	a0 = *(*int32)(unsafe.Add(a, _consts[98]))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 25704416
	a4 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = a4 - a1
	a5 = 25704452
	a6 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = a6 - 1
	goto R
y:
	Fn20118(m, c, F-20, g, -7)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
z:
	v = r
	goto h
A:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = b + 344
	e = ag
S:
	if l3 != 11 {
		goto T
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = bl
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ai != 0 {
		goto V
	}
W:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch bq - 128 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = Fn20579(m, i, ca, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = ay
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	cc = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+340)) = uint8(cc)
	cd = Fn20496(m, b+20, P, b+340)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	Fn20387(m, i, P, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ar != 0 {
		e = ar
		goto S
	}
	goto B
T:
	ah = l3
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	bm = Fn20114(m, i, 8579195, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn20544(m, d, 186, 2147483647, 1, 0, bm, -7)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto W
Y:
	an = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = Fn20689(m, i, bZ, an)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ao != 0 {
		goto aa
	}
	aq = an
ab:
	Fn20510(m, b+20, b0, aq)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if b5 <= N {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = N + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	y = b8 + N*20
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(y)+1)) = ax
	b9 = 133
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b9)
	*(*int64)(unsafe.Add(a, uint32(y)+9)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	goto c
X:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = Fn20689(m, i, bG, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = Fn20579(m, i, bJ, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = Fn20739(m, i, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bR = Fn20842(m, i, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn20515(m, b+20, bH, bK, bN, bP, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bU <= K {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = K + 1
	bX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	x = bX + K*20
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(x)+1)) = aw
	bY = 133
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(x)+9)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	goto c
Z:
	aj = 0
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bs = Fn20689(m, i, br, aj)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bv = Fn20580(m, i, bu, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ak != 0 {
		goto ae
	}
	am = aj
af:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	Fn20513(m, b+20, bs, bv, am, bz, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bB <= I {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = I + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	w = bE + I*20
	av = 0
	*(*int64)(unsafe.Add(a, uint32(w)+1)) = av
	bF = 133
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(w)+9)) = av
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	goto c
ae:
	al = 0
	bx = Fn20565(m, i, ak, al, al)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = bx
	goto af
ag:
	J = 0
	bC = Fn20127(m, d, 133, J, J, J)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto c
ad:
	L = 0
	bV = Fn20127(m, d, 133, L, L, L)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
aa:
	ap = 0
	b2 = Fn20565(m, i, ao, ap, ap)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aq = b2
	goto ab
ac:
	O = 0
	b6 = Fn20127(m, d, 133, O, O, O)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
C:
	Fn20684(m, z, c, as)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto i
D:
	R = 0
	cm = Fn20127(m, c, 72, R, R, R)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto E
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cr
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = at
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cs
	au = at
	goto H
j:
	cA = *(*int32)(unsafe.Add(a, _consts[96]))
	if cA != 0 {
		goto ah
	}
ai:
	cI = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[cI].(func(*base.Module, int32))(m, k)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto e
k:
	cy = *(*int32)(unsafe.Add(a, uint32(o)+528))
	if cy == 0 {
		goto j
	}
	Fn19923(m, o, k)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto e
G:
	cv = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = k
	goto e
ah:
	cB = *(*int32)(unsafe.Add(a, _consts[98]))
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 25704416
	cF = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = cF - cC
	cG = 25704452
	cH = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = cH - 1
	goto ai
I:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn20132(m, c, q+96)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	cN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cN
	goto J
L:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cU
	goto d
l:
	c2 = *(*int32)(unsafe.Add(a, _consts[96]))
	if c2 != 0 {
		goto aj
	}
ak:
	da = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[da].(func(*base.Module, int32))(m, l)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto d
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+528))
	if c0 == 0 {
		goto l
	}
	Fn19923(m, p, l)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto d
M:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = l
	goto d
aj:
	c3 = *(*int32)(unsafe.Add(a, _consts[98]))
	c4 = m.T0[c3].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = 25704416
	c7 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = c7 - c4
	c8 = 25704452
	c9 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = c9 - 1
	goto ak
}
func Fn21177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, d9, b, cb, cc, cd, f, ce, a0, a1, ea, y, eb, ec, a2, ed int32
	var z, a3, cf, cg, ch, ci, ee, ef, a4, a5, cj, a6, ck, af, cl, d int32
	var a7, cm, a8, a9, eg, A, eh, ei, ba, ej, B, bb, cn, co, cp, cq int32
	var ek, el, bc, bd, cr, be, cs, em, ct, ag, ah, ai, aj, ak, en, bf int32
	var cu, bg, eo, cv, ep, eq, cw, er, q, cx, cy, bh, c, h, cz, es int32
	var et, eu, P, Q, bi, al, ev, bj, bk, ew, ex, cA, cB, C, bl, am int32
	var cC, ey, cD, cE, ez, eA, eB, cF, an, cG, cH, bm, bn, cI, eC, bo int32
	var cJ, bp, r, eD, eE, eF, eG, eH, eI, eJ, eK, cK, bq, s, cL, cM int32
	var g, br, bs, eL, eM, cN, cO, eN, eO, eP, cP, ao, ap, aq, ar, as int32
	var cQ, cR, cS, cT, bt, k, cU, cV, eQ, eR, bu, cW, cX, eS, eT, eU int32
	var cY, eV, eW, v, l, cZ, eX, bv, c0, eY, eZ, e0, at, c1, e1, e2 int32
	var e3, bw, e4, c2, c3, e5, au, c4, e6, e7, e8, bx, e9, fa, fb, fc int32
	var c5, av, aw, ax, ay, fd, R, fe, t, by, n, c6, ff, bz, c7, fg int32
	var fh, fi, az, c8, fj, fk, fl, bA, fm, c9, da, fn, aA, db, fo, fp int32
	var fq, bB, fr, fs, ft, fu, D, dc, aB, aC, aD, aE, fv, S, fw, E int32
	var o, dd, fx, bC, de, fy, fz, fA, aF, df, fB, fC, fD, bD, fE, dg int32
	var dh, fF, aG, di, fG, fH, fI, bE, fJ, aH, fK, fL, T, dj, fM, dk int32
	var fN, fO, i, F, fP, fQ, fR, U, V, bF, aI, fS, bG, bH, fT, fU int32
	var dl, dm, G, bI, aJ, dn, fV, do, dp, fW, fX, fY, dq, aK, dr, ds int32
	var bJ, bK, dt, fZ, bL, du, bM, u, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var dv, bN, dw, f8, bO, f9, ga, dx, aL, e, gb, gc, H, gd, ge, gf int32
	var bP, dy, gg, I, bQ, dz, dA, dB, dC, gh, gi, bR, bS, dD, bT, dE int32
	var gj, dF, aM, aN, aO, aP, aQ, gk, gl, dG, gm, dH, dI, gn, J, gp int32
	var bU, dJ, gq, K, bV, dK, dL, dM, dN, gr, gs, bW, bX, dO, bY, dP int32
	var L, dQ, gt, dR, aR, aS, aT, aU, dS, gu, bZ, b0, w, x, b1, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, b2, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, aV int32
	var aW, gP, gQ, aX, gR, gS, dT, gT, gU, W, dU, gV, j, b3, dV, aY int64
	var gW, gX, dW, b4, gY, gZ, X, Y, b5, dX, dY, Z, dZ, aa, b6, g0 int64
	var g1, N, g2, b7, d0, d1, ab, d2, ac, b8, g3, g4, O, g5, b9, d3 int64
	var d4, ad, d5, ae, p, ca, d6, g6, g7, g8, d7, g9, ha, hb, hc, d8 int64
	var hd, he int64
	_, _, _, _, _, _, _ = eO, fc, fu, gz, gB, gJ, gL
	aZ = 0
	d9 = m.G0
	b = d9 - 944
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	cb = 56
	cc = l2 * cb
	cd = cc + cb
	if cd != 0 {
		goto C
	}
D:
	f = b + 48 + cc
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ce {
		goto E
	}
F:
	if l2 <= 0 {
		aV = b
		goto c
	}
	af = 0
	cl = aZ
G:
	d = b + 48 + af*56
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(d))) = aX
	a7 = l3 + af*12
	cm = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cm <= 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a8
	a9 = cm + a8
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	eg = m.G0
	A = eg - 16
	m.G0 = A
	eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = eh + (a8 + ei)
	if uint32(a9) <= uint32(ba) {
		goto H
	}
	ej = Fn21152(m, ba, A)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	gS = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gR + gS
	B = ej + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cn = base.I32_extend8_s(bb)
	if cn < 0 {
		goto I
	}
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cr
	be = int32(uint32(cn&254) >> (uint(cr) % 32))
J:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = be
	if uint32(be+B) <= uint32(a9) {
		goto K
	}
	cs = 0
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cs
M:
	m.G0 = A + 16
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if em == 0 {
		goto k
	}
	ct = b + 44
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag == 0 {
		goto N
	}
	dT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	gT = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if dT <= gT {
		aj = ag
		ak = ct
		goto d
	}
	ah = ag
O:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if ai != 0 {
		goto P
	}
	aj = 0
	ak = ah + 48
d:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
k:
	en = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	bf = en + cl
	cu = af + 1
	if cu != l2 {
		af = cu
		cl = bf
		goto G
	}
	if bf == 0 {
		aV = b
		goto c
	}
	bg = 0
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = eo + (l2*10 + bf) + 9
	if cv == bg {
		goto Q
	}
	W = 64
R:
	if uint64(W) < uint64(base.I64_extend_i32_u(cv)) {
		W = W << 1
		goto R
	}
	ep = Fn19928(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != 0 {
		goto l
	}
	cw = Fn19932(m, 0, W)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if cw == 0 {
		goto l
	}
	q = cw
	cx = base.I32_wrap_i64(W)
S:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cy == 0 {
		w = bg
		x = b
		goto b
	}
	bh = bg
	c = cy
	dU = 0
T:
	h = bh + q
	gV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = gV - dU
	if uint64(j) <= 127 {
		goto U
	}
	if uint64(j) <= 16383 {
		goto V
	}
	if uint64(j) <= 72057594037927935 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(j)
	bp = base.I32_wrap_i64(j)
	r = 128
	eD = int32(uint32(bp)>>8) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(eD)
	eE = int32(uint32(bp)>>15) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(eE)
	eF = int32(uint32(bp)>>22) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(eF)
	eG = base.I32_wrap_i64(int64(uint64(j)>>29)) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(eG)
	eH = base.I32_wrap_i64(int64(uint64(j)>>36)) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(eH)
	eI = base.I32_wrap_i64(int64(uint64(j)>>43)) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(eI)
	eJ = base.I32_wrap_i64(int64(uint64(j)>>50)) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(eJ)
	eK = base.I32_wrap_i64(int64(uint64(j)>>57)) | r
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(eK)
	cK = 9
X:
	bq = cK
m:
	s = bq + bh
	aY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cL == 0 {
		goto n
	}
	gW = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	if aY != gW {
		goto n
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	g = c
	br = cM
	bs = 8
Y:
	gX = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if gX != aY {
		cS = g
		cT = br
		bt = bs
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dW
	eL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cN = eL + eM
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+48))
	eN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eO = Fn21158(m, cN, eN, g+40, g+32)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b4 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if dW <= b4 {
		goto aa
	}
ab:
	cQ = br + 1
	cR = bs + eP + 10
	if cO != 0 {
		g = cO
		br = cQ
		bs = cR
		goto Y
	}
	cS = 0
	cT = cQ
	bt = cR
Z:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eQ
	Fn21098(m, cV, 9282192, b)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	w = s
	x = b
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b1 != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if b2 != 0 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(w+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aV = x
c:
	m.G0 = aV + 944
	return
C:
	base.MemoryFill(m, b+48, int32(0), cd)
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a0
	a1 = ce + a0
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	ea = m.G0
	y = ea - 16
	m.G0 = y
	eb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a2 = eb + (a0 + ec)
	if uint32(a1) <= uint32(a2) {
		goto ai
	}
	ed = Fn21152(m, a2, y)
	a = m.M
	gP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	gQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gP + gQ
	z = ed + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cf = base.I32_extend8_s(a3)
	if cf < 0 {
		goto aj
	}
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cj
	a6 = int32(uint32(cf&254) >> (uint(cj) % 32))
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a6
	if uint32(a6+z) <= uint32(a1) {
		goto al
	}
	ck = 0
am:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ck
an:
	m.G0 = y + 16
	goto F
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	goto an
aj:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	ch = cg & 255
	if 0 <= cg {
		goto ao
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 0 <= ci {
		goto ap
	}
	ee = Fn21152(m, z, y+8)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a4 = ef & 2147483647
	a5 = ee
o:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a5
	a6 = int32(uint32(a4) >> 1)
	goto ak
ao:
	a4 = a3<<7&16256 | ch
	a5 = 2
	goto o
ap:
	a4 = ch<<7&16256 | a3<<14&2080768 | ci
	a5 = 3
	goto o
al:
	ck = z
	goto am
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto M
I:
	co = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	cp = co & 255
	if 0 <= co {
		goto aq
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if 0 <= cq {
		goto ar
	}
	ek = Fn21152(m, B, A+8)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bc = el & 2147483647
	bd = ek
p:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bd
	be = int32(uint32(bc) >> 1)
	goto J
aq:
	bc = bb<<7&16256 | cp
	bd = 2
	goto p
ar:
	bc = cp<<7&16256 | bb<<14&2080768 | cq
	bd = 3
	goto p
K:
	cs = B
	goto L
N:
	aj = 0
	ak = ct
	goto d
as:
	aj = ai
	ak = ah + 48
	goto d
P:
	gU = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if gU < dT {
		ah = ai
		goto O
	}
	goto as
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	aV = b
	goto c
Q:
	q = aZ
	cx = 0
	goto S
a:
	return
at:
	w = bZ
	x = b
	goto b
U:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j)
	bq = 1
	goto m
V:
	cz = base.I32_wrap_i64(j)
	es = cz & 127
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(es)
	et = int32(uint32(cz)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(et)
	bq = 2
	goto m
W:
	eu = m.G0
	P = eu - 16
	b3 = j
	Q = 1
	bi = P + 3
	al = 0
au:
	ev = base.I32_wrap_i64(b3) | 128
	*(*uint8)(unsafe.Add(a, uint32(al+(P+6)))) = uint8(ev)
	bj = 1
	bk = al + bj
	dV = int64(uint64(b3) >> 7)
	if dV != 0 {
		b3 = dV
		Q = Q + bj
		bi = bi + bj
		al = bk
		goto au
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	ex = ew & 127
	*(*uint8)(unsafe.Add(a, uint32(P)+6)) = uint8(ex)
	cA = Q & 3
	cB = 0
	if 4 <= uint32(Q) {
		goto av
	}
	cG = al
	cH = cB
aw:
	bm = h + cH
	bn = P + 6 + cG
	cI = cA
ax:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(eC)
	bo = 1
	cJ = cI - bo
	if cJ != 0 {
		bm = bm + bo
		bn = bn - bo
		cI = cJ
		goto ax
	}
ay:
	cK = bk
	goto X
av:
	C = bi
	bl = cB
az:
	am = h + bl
	cC = 3
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(C+cC))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ey)
	cD = 1
	cE = 2
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(C+cE))))
	*(*uint8)(unsafe.Add(a, uint32(am+cD))) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(C+cD))))
	*(*uint8)(unsafe.Add(a, uint32(am+cE))) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(am+cC))) = uint8(eB)
	cF = 4
	an = bl + cF
	if Q&-4 != an {
		C = C - cF
		bl = an
		goto az
	}
	if cA == 0 {
		goto ay
	}
	cG = an ^ -1 + bk
	cH = an
	goto aw
q:
	if b0 != 0 {
		bh = bZ
		c = b0
		dU = aY
		goto T
	}
	goto at
r:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bZ = dS
	b0 = gu
	goto q
n:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dG = gk + gl
	if dG != 0 {
		goto aA
	}
aB:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gn = m.G0
	J = gn - 16
	m.G0 = J
	gp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bU = dI + (gp + dH)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dJ) <= uint32(bU) {
		goto aC
	}
	gq = Fn21152(m, bU, J)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hb + hc
	K = gq + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	dK = base.I32_extend8_s(bV)
	if dK < 0 {
		goto aD
	}
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dO
	bY = int32(uint32(dK&254) >> (uint(dO) % 32))
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bY
	if uint32(bY+K) <= uint32(dJ) {
		goto aF
	}
	dP = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dP
aH:
	m.G0 = J + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	dQ = dH + (s + dI)
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gt == 0 {
		bZ = dQ
		b0 = L
		goto q
	}
	dR = b + 44
	if L == 0 {
		goto aI
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if d8 <= hd {
		aT = L
		aU = dR
		goto e
	}
	aR = L
aJ:
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if aS != 0 {
		goto aK
	}
	aT = 0
	aU = aR + 48
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU))) = c
	dS = dQ
	goto r
aa:
	cP = b + 44
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ao == 0 {
		goto aL
	}
	gY = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	if b4 <= gY {
		ar = ao
		as = cP
		goto f
	}
	ap = ao
aM:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if aq != 0 {
		goto aN
	}
	ar = 0
	as = ap + 48
f:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = g
	goto ab
aL:
	ar = 0
	as = cP
	goto f
aO:
	ar = aq
	as = ap + 48
	goto f
aN:
	gZ = *(*int64)(unsafe.Add(a, uint32(aq)+32))
	if gZ < b4 {
		ap = aq
		goto aM
	}
	goto aO
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = cT*10 + bt
	if uint32(bu) < uint32(cW) {
		goto aQ
	}
	v = cU
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	l = b + 32
	cZ = b + 24
	Y = *(*int64)(unsafe.Add(a, uint32(k)+32))
	b5 = *(*int64)(unsafe.Add(a, uint32(cZ)))
	if b5 <= Y {
		goto aS
	}
aT:
	fa = *(*int32)(unsafe.Add(a, uint32(k)+44))
	fb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fc = Fn21158(m, fa, fb, k+40, k+32)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if 0 <= b6 {
		goto aU
	}
	R = v
aV:
	fe = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if fe != 0 {
		goto aW
	}
	E = R
aX:
	O = *(*int64)(unsafe.Add(a, uint32(E)+32))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if O != g5 {
		goto aY
	}
aZ:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+40))
	T = fK - fL
	dj = aH + T
	if bt-8 < dj {
		goto a0
	}
	i = s + q
	F = dj << 1
	if uint32(F) <= 127 {
		goto a1
	}
	if uint32(F) <= 16383 {
		goto a2
	}
	p = base.I64_extend_i32_s(F)
	if uint64(p) <= 72057594037927935 {
		goto a3
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(p)
	bM = base.I32_wrap_i64(p)
	u = 128
	f0 = int32(uint32(bM)>>8) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(f0)
	f1 = int32(uint32(bM)>>15) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(f1)
	f2 = int32(uint32(bM)>>22) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(f2)
	f3 = base.I32_wrap_i64(int64(uint64(p)>>29)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(f3)
	f4 = base.I32_wrap_i64(int64(uint64(p)>>36)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(f4)
	f5 = base.I32_wrap_i64(int64(uint64(p)>>43)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(f5)
	f6 = base.I32_wrap_i64(int64(uint64(p)>>50)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(f6)
	f7 = base.I32_wrap_i64(int64(uint64(p)>>57)) | u
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f7)
	dv = 9
a4:
	bN = dv
s:
	dw = bN + s
	if aH != 0 {
		goto a5
	}
a6:
	bO = aH + dw
	if 0 < T {
		goto a7
	}
	dx = bO
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cS
	aL = 0
a9:
	e = b + 48 + aL*56
	gb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gb == 0 {
		goto g
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if g6 != aY {
		goto g
	}
	gc = m.G0
	H = gc - 16
	m.G0 = H
	gd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = gd + (ge + gf)
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dy) <= uint32(bP) {
		goto ba
	}
	gg = Fn21152(m, bP, H)
	a = m.M
	g7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	g8 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g7 + g8
	I = gg + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	dz = base.I32_extend8_s(bQ)
	if dz < 0 {
		goto bb
	}
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dD
	bT = int32(uint32(dz&254) >> (uint(dD) % 32))
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bT
	if uint32(bT+I) <= uint32(dy) {
		goto bd
	}
	dE = 0
be:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dE
bf:
	m.G0 = H + 16
	gj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gj == 0 {
		goto g
	}
	dF = b + 44
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aM == 0 {
		goto bg
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	g9 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if d7 <= g9 {
		aP = aM
		aQ = dF
		goto h
	}
	aN = aM
bh:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+48))
	if aO != 0 {
		goto bi
	}
	aP = 0
	aQ = aN + 48
h:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e
g:
	if l2 != aL {
		aL = aL + 1
		goto a9
	}
	dS = dx
	goto r
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if cU != 0 {
		goto aP
	}
	goto ad
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	w = s
	x = b
	goto b
aQ:
	if bu != 0 {
		goto bj
	}
	cX = 64
bk:
	X = base.I64_extend_i32_s(cX)
bl:
	if uint64(X) < uint64(base.I64_extend_i32_u(cW)) {
		X = X << 1
		goto bl
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eT = Fn19928(m)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto t
	}
	cY = Fn19932(m, eS, X)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if cY == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(X)
	eW = *(*int32)(unsafe.Add(a, uint32(k)+48))
	v = eW
	goto aR
bj:
	cX = bu
	goto bk
aS:
	dX = 9223372032559808512
	dY = Y & dX
	if dY == b5&dX {
		goto bm
	}
	bv = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c0 + bv
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*uint8)(unsafe.Add(a, uint32(c0+eY))) = uint8(bv)
	eZ = *(*int32)(unsafe.Add(a, uint32(l)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = eZ + e0
	Z = Y >> 32
	if uint64(Z) <= 127 {
		goto bn
	}
	if uint64(Z) <= 16383 {
		goto bo
	}
	e3 = Fn20347(m, at, Z)
	a = m.M
	bw = e3
u:
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c2 = e4 + bw
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c2
	c3 = c2
	dZ = dY
bp:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	au = e5 + c3
	aa = Y - dZ + 2
	if uint64(aa) <= 127 {
		goto bq
	}
	if uint64(aa) <= 16383 {
		goto br
	}
	e8 = Fn20347(m, au, aa)
	a = m.M
	bx = e8
v:
	*(*int64)(unsafe.Add(a, uint32(cZ))) = Y
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e9 + bx
	goto aT
bm:
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c3 = eX
	dZ = b5
	goto bp
bn:
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(Z)
	bw = bv
	goto u
bo:
	c1 = base.I32_wrap_i64(Z)
	e1 = c1 & 127
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(e1)
	e2 = int32(uint32(c1)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(e2)
	bw = 2
	goto u
bq:
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(aa)
	bx = 1
	goto v
br:
	c4 = base.I32_wrap_i64(aa)
	e6 = c4 & 127
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(e6)
	e7 = int32(uint32(c4)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(e7)
	bx = 2
	goto v
aU:
	c5 = b + 44
	if v == 0 {
		goto bs
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(v)+32))
	if b6 <= g0 {
		ax = v
		ay = c5
		goto i
	}
	av = v
bt:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if aw != 0 {
		goto bu
	}
	ax = 0
	ay = av + 48
i:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = k
	fd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = fd
	goto aV
bs:
	ax = 0
	ay = c5
	goto i
bv:
	ax = aw
	ay = av + 48
	goto i
bu:
	g1 = *(*int64)(unsafe.Add(a, uint32(aw)+32))
	if g1 < b6 {
		av = aw
		goto bt
	}
	goto bv
aW:
	t = R
	by = R + 48
bw:
	N = *(*int64)(unsafe.Add(a, uint32(t)+32))
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if N != g2 {
		goto bx
	}
by:
	fs = *(*int32)(unsafe.Add(a, uint32(t)+44))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fu = Fn21158(m, fs, ft, t+40, t+32)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	b8 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	if b8 < 0 {
		goto bz
	}
	dc = b + 44
	if D == 0 {
		goto bA
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(D)+32))
	if b8 <= g3 {
		aD = D
		aE = dc
		goto j
	}
	aB = D
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+48))
	if aC != 0 {
		goto bC
	}
	aD = 0
	aE = aB + 48
j:
	*(*int32)(unsafe.Add(a, uint32(by))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = t
	fv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = fv
bD:
	fw = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if fw != 0 {
		t = S
		by = S + 48
		goto bw
	}
	E = S
	goto aX
bx:
	n = b + 32
	c6 = b + 24
	b7 = *(*int64)(unsafe.Add(a, uint32(c6)))
	if b7 <= N {
		goto bE
	}
bF:
	goto by
bE:
	d0 = 9223372032559808512
	d1 = N & d0
	if d1 == b7&d0 {
		goto bG
	}
	bz = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c7 + bz
	fg = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*uint8)(unsafe.Add(a, uint32(c7+fg))) = uint8(bz)
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	fi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	az = fh + fi
	ab = N >> 32
	if uint64(ab) <= 127 {
		goto bH
	}
	if uint64(ab) <= 16383 {
		goto bI
	}
	fl = Fn20347(m, az, ab)
	a = m.M
	bA = fl
w:
	fm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c9 = fm + bA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c9
	da = c9
	d2 = d1
bJ:
	fn = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = fn + da
	ac = N - d2 + 2
	if uint64(ac) <= 127 {
		goto bK
	}
	if uint64(ac) <= 16383 {
		goto bL
	}
	fq = Fn20347(m, aA, ac)
	a = m.M
	bB = fq
x:
	*(*int64)(unsafe.Add(a, uint32(c6))) = N
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fr + bB
	goto bF
bG:
	ff = *(*int32)(unsafe.Add(a, uint32(n)+4))
	da = ff
	d2 = b7
	goto bJ
bH:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(ab)
	bA = bz
	goto w
bI:
	c8 = base.I32_wrap_i64(ab)
	fj = c8 & 127
	*(*uint8)(unsafe.Add(a, uint32(az)+1)) = uint8(fj)
	fk = int32(uint32(c8)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(fk)
	bA = 2
	goto w
bK:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ac)
	bB = 1
	goto x
bL:
	db = base.I32_wrap_i64(ac)
	fo = db & 127
	*(*uint8)(unsafe.Add(a, uint32(aA)+1)) = uint8(fo)
	fp = int32(uint32(db)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(fp)
	bB = 2
	goto x
bz:
	S = D
	goto bD
bA:
	aD = 0
	aE = dc
	goto j
bM:
	aD = aC
	aE = aB + 48
	goto j
bC:
	g4 = *(*int64)(unsafe.Add(a, uint32(aC)+32))
	if g4 < b8 {
		aB = aC
		goto bB
	}
	goto bM
aY:
	o = b + 32
	dd = b + 24
	b9 = *(*int64)(unsafe.Add(a, uint32(dd)))
	if b9 <= O {
		goto bN
	}
bO:
	goto aZ
bN:
	d3 = 9223372032559808512
	d4 = O & d3
	if d4 == b9&d3 {
		goto bP
	}
	bC = 1
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = de + bC
	fy = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(de+fy))) = uint8(bC)
	fz = *(*int32)(unsafe.Add(a, uint32(o)))
	fA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = fz + fA
	ad = O >> 32
	if uint64(ad) <= 127 {
		goto bQ
	}
	if uint64(ad) <= 16383 {
		goto bR
	}
	fD = Fn20347(m, aF, ad)
	a = m.M
	bD = fD
y:
	fE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dg = fE + bD
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dg
	dh = dg
	d5 = d4
bS:
	fF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = fF + dh
	ae = O - d5 + 2
	if uint64(ae) <= 127 {
		goto bT
	}
	if uint64(ae) <= 16383 {
		goto bU
	}
	fI = Fn20347(m, aG, ae)
	a = m.M
	bE = fI
z:
	*(*int64)(unsafe.Add(a, uint32(dd))) = O
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = fJ + bE
	goto bO
bP:
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dh = fx
	d5 = b9
	goto bS
bQ:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(ad)
	bD = bC
	goto y
bR:
	df = base.I32_wrap_i64(ad)
	fB = df & 127
	*(*uint8)(unsafe.Add(a, uint32(aF)+1)) = uint8(fB)
	fC = int32(uint32(df)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(fC)
	bD = 2
	goto y
bT:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(ae)
	bE = 1
	goto z
bU:
	di = base.I32_wrap_i64(ae)
	fG = di & 127
	*(*uint8)(unsafe.Add(a, uint32(aG)+1)) = uint8(fG)
	fH = int32(uint32(di)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(fH)
	bE = 2
	goto z
a0:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if fM != 0 {
		w = s
		x = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	fN = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fN
	Fn21098(m, dk, 9282192, b+16)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	w = s
	x = b
	goto b
a1:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(F)
	bN = 1
	goto s
a2:
	fP = F & 126
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(fP)
	fQ = int32(uint32(F)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fQ)
	bN = 2
	goto s
a3:
	fR = m.G0
	U = fR - 16
	ca = p
	V = 1
	bF = U + 3
	aI = 0
bV:
	fS = base.I32_wrap_i64(ca) | 128
	*(*uint8)(unsafe.Add(a, uint32(aI+(U+6)))) = uint8(fS)
	bG = 1
	bH = aI + bG
	d6 = int64(uint64(ca) >> 7)
	if d6 != 0 {
		ca = d6
		V = V + bG
		bF = bF + bG
		aI = bH
		goto bV
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	fU = fT & 127
	*(*uint8)(unsafe.Add(a, uint32(U)+6)) = uint8(fU)
	dl = V & 3
	dm = 0
	if 4 <= uint32(V) {
		goto bW
	}
	dr = aI
	ds = dm
bX:
	bJ = i + ds
	bK = U + 6 + dr
	dt = dl
bY:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(fZ)
	bL = 1
	du = dt - bL
	if du != 0 {
		bJ = bJ + bL
		bK = bK - bL
		dt = du
		goto bY
	}
bZ:
	dv = bH
	goto a4
bW:
	G = bF
	bI = dm
b0:
	aJ = i + bI
	dn = 3
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(G+dn))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(fV)
	do = 1
	dp = 2
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(G+dp))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+do))) = uint8(fW)
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(G+do))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dp))) = uint8(fX)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dn))) = uint8(fY)
	dq = 4
	aK = bI + dq
	if V&-4 != aK {
		G = G - dq
		bI = aK
		goto b0
	}
	if dl == 0 {
		goto bZ
	}
	dr = aK ^ -1 + bH
	ds = aK
	goto bX
a5:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, dw+q, f8, aH)
	goto a6
a7:
	if T != 0 {
		goto b1
	}
b2:
	dx = bO + T
	goto a8
b1:
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+44))
	ga = *(*int32)(unsafe.Add(a, uint32(E)+40))
	base.MemoryCopy(m, bO+q, f9+ga, T)
	goto b2
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	goto bf
bb:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(I)+1)))
	dB = dA & 255
	if 0 <= dA {
		goto b3
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if 0 <= dC {
		goto b4
	}
	gh = Fn21152(m, I, H+8)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bR = gi & 2147483647
	bS = gh
A:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bS
	bT = int32(uint32(bR) >> 1)
	goto bc
b3:
	bR = bQ<<7&16256 | dB
	bS = 2
	goto A
b4:
	bR = dB<<7&16256 | bQ<<14&2080768 | dC
	bS = 3
	goto A
bd:
	dE = I
	goto be
bg:
	aP = 0
	aQ = dF
	goto h
b5:
	aP = aO
	aQ = aN + 48
	goto h
bi:
	ha = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if ha < d7 {
		aN = aO
		goto bh
	}
	goto b5
aA:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, s+q, gm, dG)
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto aH
aD:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(K)+1)))
	dM = dL & 255
	if 0 <= dL {
		goto b6
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if 0 <= dN {
		goto b7
	}
	gr = Fn21152(m, K, J+8)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bW = gs & 2147483647
	bX = gr
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bX
	bY = int32(uint32(bW) >> 1)
	goto aE
b6:
	bW = bV<<7&16256 | dM
	bX = 2
	goto B
b7:
	bW = dM<<7&16256 | bV<<14&2080768 | dN
	bX = 3
	goto B
aF:
	dP = K
	goto aG
aI:
	aT = 0
	aU = dR
	goto e
b8:
	aT = aS
	aU = aR + 48
	goto e
aK:
	he = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	if he < d8 {
		aR = aS
		goto aJ
	}
	goto b8
ae:
	gv = *(*int32)(unsafe.Add(a, _consts[96]))
	if gv != 0 {
		goto b9
	}
ca:
	gD = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[gD].(func(*base.Module, int32))(m, b1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto af
b9:
	gw = *(*int32)(unsafe.Add(a, _consts[98]))
	gx = m.T0[gw].(func(*base.Module, int32) int32)(m, b1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = 25704416
	gA = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = gA - gx
	gB = 25704452
	gC = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = gC - 1
	goto ca
ag:
	gF = *(*int32)(unsafe.Add(a, _consts[96]))
	if gF != 0 {
		goto cb
	}
cc:
	gN = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[gN].(func(*base.Module, int32))(m, b2)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto ah
cb:
	gG = *(*int32)(unsafe.Add(a, _consts[98]))
	gH = m.T0[gG].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = 25704416
	gK = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = gK - gH
	gL = 25704452
	gM = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = gM - 1
	goto cc
}
func Fn22162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, a2, c, W, X, Y, Z, h, a3, a4, a5, a6, aa, ab, a7, z int32
	var ac, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, J int32
	var bm, bn, bo, ad, ae, s, bp, t, bq, br, af, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, ag, bH, bI, bJ, bK, ah int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, i, K int32
	var ai, aj, bZ, A, b0, ak, b1, al, b2, B, o, L, am, u, b3, b4 int32
	var b5, an, b6, C, b7, b8, N, ao, b9, O, b, ap, aq, ca, ar, as int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, P, cl, cm, Q, at, au int32
	var cn, co, cp, v, w, cq, av, cr, R, cs, ct, cu, aw, cv, cw, ax int32
	var cx, x, cy, cz, S, ay, az, cA, aA, cB, aB, p, cC, cD, D, cE int32
	var aC, aD, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aE, cP, cQ, d int32
	var cR, aF, aG, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aH, c2, c3 int32
	var j, n, aI, c4, aJ, c5, c6, c7, c8, aK, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, k, dn, f, aL, E, T, aM, do int32
	var aN, dp, dq, e, aO, U, q, aP, dr, aQ, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, g, aR, F, V, aS, dF, aT, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, r, dO, aU, dP, dQ, dR, dS, aV, dT, dU int32
	var dV, dW, aW, dX, l, dY, G int32
	var aX, dZ, y, aY, d0, aZ, H, a0, a1, d1 int64
	_, _ = bq, co
	I = 0
	a2 = m.G0
	c = a2 - 80
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if W != 0 {
		goto u
	}
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Y == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+188))
	if Z == 0 {
		goto h
	}
	h = Z
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 == 922961 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	Fn21514(m, l1, 8931095, c - -64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	z = 0
	if l3 == z {
		G = z
		goto i
	}
	ac = l3 + 36
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a8 != 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	bb = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bb].(func(*base.Module, int32))(m, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	be = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[be].(func(*base.Module, int32))(m, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bh = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bh].(func(*base.Module, int32))(m, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bj].(func(*base.Module, int32))(m, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	G = z
i:
	m.G0 = c + 80
	return G
z:
	Fn22159(m, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	J = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ad = 10
	if bo&ad == ad {
		goto A
	}
	ae = 272
B:
	s = bm + ae
	bp = m.G0
	t = bp - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	aX = 1000000000
	bq = Fn27780(m, 0, aX, t+8)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	y = base.I64_div_u_s(dZ, aX)
	m.G0 = t + 16
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if br == 0 {
		goto C
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aY <= 0 {
		goto D
	}
	H = aY
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bF == 772 {
		goto F
	}
	a0 = 86400
G:
	a1 = a0 + y
	if a1 < H {
		goto H
	}
	if H <= 0 {
		goto j
	}
	if y <= H {
		goto j
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bG&8 == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ag != 0 {
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[102]))
	if bJ <= 0 {
		goto e
	}
J:
	Fn21527(m, l1, 8918791, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
e:
	ah = l3 + 36
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bL != 0 {
		goto K
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	bO = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bO].(func(*base.Module, int32))(m, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bR = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bR].(func(*base.Module, int32))(m, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bU = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bU].(func(*base.Module, int32))(m, bT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bW].(func(*base.Module, int32))(m, l3)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	l = 0
b:
	Fn22160(m, l1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	G = l
	goto i
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aa = 10
	if a6&aa == aa {
		goto L
	}
	ab = 520
M:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ab)+78)))
	if a7&16 != 0 {
		goto z
	}
	goto h
u:
	X = *(*int32)(unsafe.Add(a, uint32(W)+160))
	if X != 0 {
		h = X
		goto w
	}
	goto v
a:
	return 0
L:
	ab = 616
	goto M
y:
	Fn21636(m, ac)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	G = z
	goto i
A:
	ae = 352
	goto B
C:
	if l3 == 0 {
		l = J
		goto b
	}
	af = l3 + 36
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if bs != 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	bv = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bv].(func(*base.Module, int32))(m, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	by = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[by].(func(*base.Module, int32))(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bB = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bB].(func(*base.Module, int32))(m, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[bD].(func(*base.Module, int32))(m, l3)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	l = J
	goto b
N:
	Fn21636(m, af)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	l = J
	goto b
D:
	d0 = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	aZ = y + d0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aZ
	H = aZ
	goto E
j:
	bY = m.G0
	i = bY - 96
	m.G0 = i
	K = c + 76
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = ai
	if l2 != 0 {
		goto O
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b1 == 0 {
		j = I
		goto c
	}
	al = I
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = 0
	o = al
	L = b2
	am = I
Q:
	u = o + L
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b3 == 0 {
		goto R
	}
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if b5 != 0 {
		C = L
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(u+12)+12))
	if b6 != 0 {
		C = an
		goto m
	}
	O = o + an
T:
	if O != 0 {
		b = O
		goto n
	}
	j = 0
c:
	m.G0 = i + 96
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != 0 {
		goto U
	}
	aI = 1
V:
	if aI != 0 {
		goto W
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if dm != 772 {
		goto X
	}
	Fn22163(m, n, y)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	e = n + 12
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO != 0 {
		goto Y
	}
Z:
	g = l3 + 36
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR == 0 {
		goto aa
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = F + 12
	if F != 0 {
		goto ab
	}
	aS = e
ac:
	dF = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dF
	if F != 0 {
		goto ad
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = g
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aR + 1
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if uint32(dH) <= uint32(dI) {
		goto k
	}
ae:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn21636(m, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if uint32(dM) < uint32(dL) {
		goto ae
	}
k:
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	Fn21514(m, l1, 8951970, c+32)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	l = j
	goto b
F:
	a0 = 604800
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a1
	goto j
I:
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bH <= 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < bI {
		goto J
	}
	goto e
K:
	Fn21636(m, ah)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	l = 0
	goto b
O:
	aj = Fn22164(m, l1, h, l2, s, i+92)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if aj != 0 {
		j = aj
		goto c
	}
	A = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b0 == A {
		j = A
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if ak == 0 {
		al = A
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	j = A
	goto c
n:
	ap = 0
	aq = b + 12
	Fn21637(m, aq)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cd].(func(*base.Module, int32))(m, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cg].(func(*base.Module, int32))(m, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cj].(func(*base.Module, int32))(m, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	cm = cl & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = b
	if s == P {
		goto ah
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+48))
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if at != 0 {
		goto ai
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if au == 0 {
		v = ap
		w = Q
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	co = Fn21683(m, i+16, 64, 8632037, i)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	v = i + 16
	w = Q
l:
	if l2 == 0 {
		goto aj
	}
	cq = *(*int32)(unsafe.Add(a, _consts[103]))
	av = m.T0[cq].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	R = 27
	if av == 0 {
		D = R
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	ct = cs & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(ct)
	if v != 0 {
		goto ak
	}
al:
	if w != 0 {
		goto am
	}
an:
	x = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cy != 0 {
		p = x
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cz != 0 {
		p = x
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == 0 {
		goto ao
	}
	ay = Fn28022(m, S)
	a = m.M
	if uint32(ay) < 3 {
		p = x
		goto d
	}
	az = S + ay
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	if cA != 71 {
		p = x
		goto d
	}
	aA = 2
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(az-aA))))
	if cB == 58 {
		goto ap
	}
	aB = 0
aq:
	p = aB
d:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	cD = cC&253 | p
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(K))) = b
	j = x
	goto c
ar:
	b = u
	goto n
R:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+108))))
	if b4&1 == 0 {
		goto ar
	}
	goto S
m:
	if B != 0 {
		goto as
	}
at:
	N = o + C
au:
	ao = am + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(ao) < uint32(b9) {
		B = N
		o = o + 112
		L = C
		am = ao
		goto Q
	}
	O = N
	goto T
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(o+C+104)))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if b8 <= b7 {
		N = B
		goto au
	}
	goto at
af:
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if as != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ag
av:
	m.T0[as].(func(*base.Module, int32))(m, ar)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto aw
ah:
	v = ap
	w = 0
	goto l
ai:
	v = at
	w = Q
	goto l
f:
	Fn21637(m, aq)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aC != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cH = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cH].(func(*base.Module, int32))(m, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cK = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cK].(func(*base.Module, int32))(m, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	cN = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cN].(func(*base.Module, int32))(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	cQ = cP & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(cQ)
	d = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Fn21637(m, d+12)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aF != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cU].(func(*base.Module, int32))(m, cT)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cX = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[cX].(func(*base.Module, int32))(m, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[c0].(func(*base.Module, int32))(m, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+108)))
	c3 = c2 & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(c3)
	j = D
	goto c
aj:
	D = 43
	goto f
ak:
	cu = *(*int32)(unsafe.Add(a, _consts[103]))
	aw = m.T0[cu].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if aw == 0 {
		D = R
		goto f
	}
	goto al
am:
	cw = *(*int32)(unsafe.Add(a, _consts[103]))
	ax = m.T0[cw].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if ax == 0 {
		D = R
		goto f
	}
	goto an
ao:
	p = 2
	goto d
ap:
	aB = aA
	goto aq
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ay
aB:
	m.T0[aD].(func(*base.Module, int32))(m, aC)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aC
az:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aG != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto aA
aD:
	m.T0[aG].(func(*base.Module, int32))(m, aF)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aE
p:
	r = 0
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dO&8 == r {
		l = r
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aU != 0 {
		goto aF
	}
	dR = *(*int32)(unsafe.Add(a, _consts[102]))
	if dR <= 0 {
		l = r
		goto b
	}
aG:
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if dS != 0 {
		goto aH
	}
	aV = 8634369
aI:
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if n != 0 {
		goto aJ
	}
	aW = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aW
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aV
	*(*int32)(unsafe.Add(a, uint32(c+20))) = dT
	*(*int32)(unsafe.Add(a, uint32(c+16))) = dU
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d1 - y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	Fn21527(m, l1, 8423903, c)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	l = r
	goto b
U:
	aI = j
	goto V
W:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if c4&8 == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aJ != 0 {
		goto aL
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[102]))
	if c7 <= 0 {
		goto g
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	Fn21527(m, l1, 8962061, c+48)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
g:
	aK = l3 + 36
	c9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if c9 != 0 {
		goto aN
	}
	db = *(*int32)(unsafe.Add(a, uint32(l3)))
	dc = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[dc].(func(*base.Module, int32))(m, db)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	df = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[df].(func(*base.Module, int32))(m, de)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	di = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[di].(func(*base.Module, int32))(m, dh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[dk].(func(*base.Module, int32))(m, l3)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto k
aL:
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if c5 <= 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < c6 {
		goto aM
	}
	goto g
aN:
	Fn21636(m, aK)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto k
X:
	k = n + 12
	Fn21637(m, k)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	f = l3 + 36
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aL == 0 {
		goto aO
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = E + 12
	if E != 0 {
		goto aP
	}
	aM = k
aQ:
	do = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = do
	if E != 0 {
		goto aR
	}
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k))) = f
q:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aL + 1
	goto p
aO:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	goto q
aP:
	aM = T
	goto aQ
r:
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	goto q
aS:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	goto r
aR:
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if aN == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = f
	goto r
Y:
	U = aO
aT:
	q = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if dr == 772 {
		goto s
	}
	aQ = q + 36
	ds = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ds != 0 {
		goto aU
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	dv = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[dv].(func(*base.Module, int32))(m, du)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dy = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[dy].(func(*base.Module, int32))(m, dx)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dB = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[dB].(func(*base.Module, int32))(m, dA)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[dD].(func(*base.Module, int32))(m, q)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
s:
	if aP != 0 {
		U = aP
		goto aT
	}
	goto Z
aU:
	Fn21636(m, aQ)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto s
aa:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	goto o
ab:
	aS = V
	goto ac
t:
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	goto o
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	goto t
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if aT == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = g
	goto t
aF:
	dP = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if dP <= 0 {
		l = r
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < dQ {
		goto aG
	}
	l = r
	goto b
aH:
	aV = 8537989
	goto aI
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(n+12)+12))
	aW = dW
	goto aK
}
func Fn23197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, bG, c, az, bH, Q, aA, aB, aC, aD, bI, aE, aF, E, aG, bJ int32
	var aH, bK, bL, aI, aJ, bM, aK, aL, F, aM, bN, aN, bO, bP, aO, aP int32
	var bQ, n, bR, R, aQ, bS, aR, S, aS, aT, o, T, aU, U, bT, G int32
	var bU, V, W, bV, v, aV, X, aW, bW, Y, H, Z, aX, aY, aZ, s int32
	var bX, a0, aa, bY, w, bZ, ab, ac, a1, a2, ad, a3, ae, a4, a5, a6 int32
	var a7, a8, x, a9, ba, b0, bb, af, ag, b1, b2, b3, bc, f, I, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, g int32
	var bd, ah, be, bf, y, l, ck, bg, z, cl, cm, cn, co, A, b, bh int32
	var ai, k, cp, aj, bi, cq, bj, t, bk, J, i, cr, cs, ct, cu, cv int32
	var cw, bl, cx, d, cy, cz, cA, cB, cC, ak, cD, cE, cF, p, al, bm int32
	var am, cG, K, cH, an, ao, cI, B, bn, ap, bo, cJ, aq, L, ar, bp int32
	var bq, br, u, cK, bs, as, cL, C, cM, at, au, bt, bu, av, bv, aw int32
	var bw, bx, by, bz, bA, D, bB, bC, h, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, bD, N, O, bE, j, dj, dk int32
	var dl, dm, dn, do, bF, dp, e, dq, dr, ds, dt, du, ax, dv, dw, dx int32
	var dy, dz, dA, dB, ay, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var q, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, r, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez int64
	_, _, _, _, _, _, _, _, _, _ = bK, bO, b2, cl, ct, cv, dl, dn, dz, dM
	P = 0
	bG = m.G0
	c = bG - 352
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
	if P < az {
		goto q
	}
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+292)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 23896092
	Q = 0
	aA = 65
	base.MemoryFill(m, c+220, Q, aA)
	base.MemoryFill(m, c+84, Q, aA)
	aB = c + 132
	aC = c + 116
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l2 == Q {
		goto r
	}
	Fn23200(m, c+12, l2, aD, c+152)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+292)))
	if aK&1 != 0 {
		goto s
	}
	aL = aK & 30
t:
	*(*uint16)(unsafe.Add(a, uint32(c)+292)) = uint16(aL)
	F = P
u:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(F+aB))))
	if 0 < aM {
		goto v
	}
w:
	aP = F + 1
	if aP != 16 {
		F = aP
		goto u
	}
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = c + 288
	bR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if R < 0 {
		goto y
	}
	aQ = R >> 5
z:
	if aQ == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if R&2 != 0 {
		goto A
	}
	aR = bS
B:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if uint32((S-65)&65535) < 26 {
		goto C
	}
	if 25 < uint32((S-97)&65535) {
		goto j
	}
	aS = -280
D:
	aT = *(*int32)(unsafe.Add(a, uint32(aS+bQ+S<<2)))
	if aT == 0 {
		goto j
	}
	o = aT
E:
	T = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	if aU&1 != 0 {
		goto F
	}
	U = 0
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if T < U {
		goto G
	}
	G = T >> 5
H:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	V = base.I32_extend16_s(aU)
	if V&2 != 0 {
		goto I
	}
	W = bU
J:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V < 0 {
		goto K
	}
	v = V >> 5
L:
	aV = 0
	if aV < v {
		goto M
	}
	X = aV
N:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if aW&1 != 0 {
		x = 255
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = base.I32_extend16_s(aW)
	if Y < 0 {
		goto O
	}
	H = Y >> 5
P:
	if U < H {
		goto Q
	}
	Z = H
R:
	aX = H - Z
	if G < aX {
		goto S
	}
	aY = aX
T:
	aZ = 0
	if aZ <= G {
		goto U
	}
	s = aZ
V:
	if W == 0 {
		goto W
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a0 = v & (v >> 31) << 1
	aa = W + a0
	if X < 0 {
		goto X
	}
	w = X
Y:
	bZ = base.B2i32(s < w)
	ab = base.B2i32(w < s) - bZ
	if s < w {
		goto Z
	}
	ac = w
aa:
	if ac <= 0 {
		x = ab
		goto e
	}
	if Y&2 != 0 {
		goto ab
	}
	a1 = bX
ac:
	a2 = Z<<1 + a1
	if a2 == aa {
		x = ab
		goto e
	}
	ad = a2
	a3 = ac + 1
	ae = aa
ad:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if a4 == a5 {
		goto ae
	}
	x = int32(uint32(a4-a5)>>15) | 1
e:
	a9 = base.I32_extend8_s(x)
af:
	ba = a9
ag:
	if ba == 0 {
		goto ah
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if bb != 0 {
		o = bb
		goto E
	}
j:
	af = 0
ai:
	if af == 0 {
		goto l
	}
	ag = 0
	if base.B2i32(l3 == ag)&base.B2i32(l2 != ag) == ag {
		goto aj
	}
ak:
	b2 = Fn26720(m, l4, af)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = c + 152
	I = c + 4
	if I != 0 {
		goto al
	}
am:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+116)))
	if b4 != 0 {
		g = 0
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+117)))
	if b5 != 0 {
		g = 1
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+118)))
	if b6 != 0 {
		g = 2
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+119)))
	if b7 != 0 {
		g = 3
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	if b8 != 0 {
		g = 4
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+121)))
	if b9 != 0 {
		g = 5
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+122)))
	if ca != 0 {
		g = 6
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+123)))
	if cb != 0 {
		g = 7
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if cc != 0 {
		g = 8
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+125)))
	if cd != 0 {
		g = 9
		goto c
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+126)))
	if ce != 0 {
		g = 10
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+127)))
	if cf != 0 {
		g = 11
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	if cg != 0 {
		g = 12
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+129)))
	if ch != 0 {
		g = 13
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f)+130)))
	if ci != 0 {
		g = 14
		goto c
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+131)))
	if cj == 0 {
		goto an
	}
	g = 15
c:
	bd = c + 252
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g+bd))))
	if uint32(ah-65) < 26 {
		goto ao
	}
	if 25 < uint32(ah-97) {
		goto ap
	}
	be = -280
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(be+bc+ah&65535<<2)))
	if bf != 0 {
		goto ar
	}
as:
	z = 0
k:
	if z != 0 {
		goto at
	}
	A = bc
au:
	b = c + 152
	bh = 0
	ai = base.B2i32(l2 != bh)
	k = c + 288
	cp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if aj < bh {
		goto av
	}
	bi = aj >> 5
aw:
	if bi == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if aj&2 != 0 {
		goto ax
	}
	bj = cq
ay:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if uint32((t-65)&65535) < 26 {
		goto az
	}
	if 26 <= uint32((t-97)&65535) {
		goto m
	}
	bk = -280
aA:
	J = *(*int32)(unsafe.Add(a, uint32(bk+A+t<<2)))
	if J == 0 {
		goto aB
	}
	if J != 0 {
		goto aC
	}
aD:
	N = 0
aE:
	if N == 0 {
		goto aF
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+212)))
	if dy == 0 {
		goto d
	}
	dz = Fn26720(m, N+72, l1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(N)+136)) = uint8(ai)
d:
	dM = Fn26714(m, c+288)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
aG:
	m.G0 = c + 352
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = az
	goto aG
r:
	Fn23200(m, c+12, l1, aD, c+152)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+292)))
	if aE&1 != 0 {
		goto aH
	}
	aF = aE & 30
aI:
	*(*uint16)(unsafe.Add(a, uint32(c)+292)) = uint16(aF)
	E = P
aJ:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(E+aB))))
	if 0 < aG {
		goto aK
	}
aL:
	aJ = E + 1
	if aJ != 16 {
		E = aJ
		goto aJ
	}
	goto x
a:
	return
aH:
	aF = 2
	goto aI
aK:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aC+E))))
	aH = aG
aM:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bJ)
	bK = Fn26695(m, c+288, c+4, 0, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aI = aH - 1
	if aI != 0 {
		aH = aI
		goto aM
	}
	goto aL
s:
	aL = 2
	goto t
v:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(aC+F))))
	aN = aM
aN:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bN)
	bO = Fn26695(m, c+288, c+4, 0, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aO = aN - 1
	if aO != 0 {
		aN = aO
		goto aN
	}
	goto w
y:
	aQ = bR
	goto z
A:
	aR = c + 294
	goto B
C:
	aS = -256
	goto D
F:
	ba = (T ^ -1) & 1
	goto ag
G:
	G = bT
	goto H
I:
	W = o + 10
	goto J
K:
	v = bV
	goto L
M:
	X = v
	goto N
O:
	H = bW
	goto P
Q:
	Z = U
	goto R
S:
	aY = G
	goto T
U:
	s = aY
	goto V
W:
	a9 = base.I32_extend8_s(base.B2i32(s != 0))
	goto af
X:
	bY = Fn26959(m, aa+a0)
	a = m.M
	w = bY
	goto Y
Z:
	ac = s
	goto aa
ab:
	a1 = c + 294
	goto ac
ae:
	a6 = 2
	a7 = 1
	a8 = a3 - a7
	if a7 < a8 {
		ad = ad + a6
		a3 = a8
		ae = ae + a6
		goto ad
	}
	x = ab
	goto e
ah:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+136)))
	*(*uint8)(unsafe.Add(a, uint32(c+11))) = uint8(b0)
	af = o + 72
	goto ai
aj:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if b1 != 0 {
		goto l
	}
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto am
an:
	z = 0
	goto k
ao:
	be = -256
	goto aq
ap:
	z = 0
	goto k
ar:
	y = bf
aO:
	l = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if I != 0 {
		goto aP
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l)+100))
	dX = *(*int64)(unsafe.Add(a, uint32(bd)))
	dY = *(*int64)(unsafe.Add(a, uint32(l+108)))
	dZ = *(*int64)(unsafe.Add(a, uint32(c+260)))
	if dW^dX|(dY^dZ) != 0 {
		goto f
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l)+116))
	d1 = *(*int64)(unsafe.Add(a, uint32(f)+116))
	d2 = *(*int64)(unsafe.Add(a, uint32(l+124)))
	d3 = *(*int64)(unsafe.Add(a, uint32(c+276)))
	if d0^d1|(d2^d3) != 0 {
		goto f
	}
n:
	z = y + 72
	goto k
f:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+140))
	if bg != 0 {
		y = bg
		goto aO
	}
	goto as
aP:
	dO = *(*int64)(unsafe.Add(a, uint32(l)+68))
	dP = *(*int64)(unsafe.Add(a, uint32(f)+68))
	dQ = *(*int64)(unsafe.Add(a, uint32(l+76)))
	dR = *(*int64)(unsafe.Add(a, uint32(c+228)))
	if dO^dP|(dQ^dR) != 0 {
		goto f
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l)+84))
	dT = *(*int64)(unsafe.Add(a, uint32(f)+84))
	dU = *(*int64)(unsafe.Add(a, uint32(l+92)))
	dV = *(*int64)(unsafe.Add(a, uint32(c+244)))
	if dS^dT|(dU^dV) != 0 {
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(y)+136)))
	if ck == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	goto n
at:
	cl = Fn26720(m, l4, z)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	if l2 != 0 {
		goto aQ
	}
aR:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = co
	goto au
aQ:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cn != 0 {
		goto d
	}
	goto aR
aS:
	*(*uint8)(unsafe.Add(a, uint32(i)+136)) = uint8(ai)
	if 97 <= uint32(t) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(A+t<<2-256))) = i
	goto d
g:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	m.T0[dK].(func(*base.Module, int32))(m, i)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto d
o:
	dI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if dI <= 0 {
		goto aS
	}
	goto g
h:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	m.T0[dG].(func(*base.Module, int32))(m, j)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto d
p:
	dB = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dB {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+136)) = uint8(ai)
	ay = *(*int32)(unsafe.Add(a, uint32(O)+140))
	if ay != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(O)+140)) = j
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65567
	goto d
av:
	bi = cp
	goto aw
ax:
	bj = c + 294
	goto ay
az:
	bk = -256
	goto aA
aB:
	i = Fn25472(m, 144)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if i == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 23896108
	ct = Fn26707(m, i+4, k)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = 0
	cv = Fn26707(m, i+72, l1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = bl
	cx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bl < cx {
		goto g
	}
	d = Fn25472(m, 136)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if d != 0 {
		goto aX
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cC {
		goto g
	}
aY:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ak != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = d
	if d != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto g
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cs {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto d
aX:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 23896092
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = q
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = ej
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	*(*uint8)(unsafe.Add(a, uint32(d)+132)) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cA <= 0 {
		goto aY
	}
	Fn24939(m, d)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto o
aZ:
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.T0[cE].(func(*base.Module, int32))(m, ak)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto a0
aC:
	p = J
a1:
	al = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if bm&1 != 0 {
		goto a2
	}
	am = 0
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if al < am {
		goto a3
	}
	K = al >> 5
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	an = base.I32_extend16_s(bm)
	if an&2 != 0 {
		goto a5
	}
	ao = cH
a6:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if an < 0 {
		goto a7
	}
	B = an >> 5
a8:
	bn = 0
	if bn < B {
		goto a9
	}
	ap = bn
ba:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bo&1 != 0 {
		D = 255
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = base.I32_extend16_s(bo)
	if aq < 0 {
		goto bb
	}
	L = aq >> 5
bc:
	if am < L {
		goto bd
	}
	ar = L
be:
	bp = L - ar
	if K < bp {
		goto bf
	}
	bq = bp
bg:
	br = 0
	if br <= K {
		goto bh
	}
	u = br
bi:
	if ao == 0 {
		goto bj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bs = B & (B >> 31) << 1
	as = ao + bs
	if ap < 0 {
		goto bk
	}
	C = ap
bl:
	cM = base.B2i32(u < C)
	at = base.B2i32(C < u) - cM
	if u < C {
		goto bm
	}
	au = C
bn:
	if au <= 0 {
		D = at
		goto i
	}
	if aq&2 != 0 {
		goto bo
	}
	bt = cK
bp:
	bu = ar<<1 + bt
	if bu == as {
		D = at
		goto i
	}
	av = bu
	bv = au + 1
	aw = as
bq:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bw == bx {
		goto br
	}
	D = int32(uint32(bw-bx)>>15) | 1
i:
	bB = base.I32_extend8_s(D)
bs:
	bC = bB
bt:
	if bC != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+68))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cN != cO {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cP != cQ {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cR != cS {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cT != cU {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cV != cW {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cX != cY {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cZ != c0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c1 != c2 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c3 != c4 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c5 != c6 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c7 != c8 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	da = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c9 != da {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if db != dc {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+56))
	de = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dd != de {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if df != dg {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)+64))
	di = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dh == di {
		N = p
		goto aE
	}
b:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+140))
	if bD != 0 {
		p = bD
		goto a1
	}
	goto aD
a2:
	bC = (al ^ -1) & 1
	goto bt
a3:
	K = cG
	goto a4
a5:
	ao = p + 10
	goto a6
a7:
	B = cI
	goto a8
a9:
	ap = B
	goto ba
bb:
	L = cJ
	goto bc
bd:
	ar = am
	goto be
bf:
	bq = K
	goto bg
bh:
	u = bq
	goto bi
bj:
	bB = base.I32_extend8_s(base.B2i32(u != 0))
	goto bs
bk:
	cL = Fn26959(m, as+bs)
	a = m.M
	C = cL
	goto bl
bm:
	au = u
	goto bn
bo:
	bt = c + 294
	goto bp
br:
	by = 2
	bz = 1
	bA = bv - bz
	if bz < bA {
		av = av + by
		bv = bA
		aw = aw + by
		goto bq
	}
	D = at
	goto i
aF:
	O = J
bu:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+140))
	if bE != 0 {
		O = bE
		goto bu
	}
	j = Fn25472(m, 144)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if j == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 23896108
	dl = Fn26707(m, j+4, k)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = 0
	dn = Fn26707(m, j+72, l1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = bF
	dp = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bF < dp {
		goto h
	}
	e = Fn25472(m, 136)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if e != 0 {
		goto bw
	}
	du = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < du {
		goto h
	}
bx:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ax != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = e
	if e != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto h
bv:
	dk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dk {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto d
bw:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 23896092
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = r
	ek = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = ez
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	*(*uint8)(unsafe.Add(a, uint32(e)+132)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ds <= 0 {
		goto bx
	}
	Fn24939(m, e)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto p
by:
	dv = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	m.T0[dw].(func(*base.Module, int32))(m, ax)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto bz
aU:
	dC = *(*int32)(unsafe.Add(a, uint32(ay)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	m.T0[dD].(func(*base.Module, int32))(m, ay)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto aV
aT:
	*(*int32)(unsafe.Add(a, uint32(A+t<<2-280))) = i
	goto d
}
func Fn24667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, dE, b, dF, dG, dH, dI, dJ, A, bu, dK, bv, B, bw, av, dL int32
	var dM, aa, dN, bx, aw, dO, dP, C, ab, by, ax, bz, dQ, bA, dR, dS int32
	var bB, bC, e, bD, bE, g, ay, dT, i, dU, dV, bF, bG, ac, az, bH int32
	var dW, aA, ad, bI, bJ, aB, bK, ae, dX, bL, bM, bN, bO, dY, aC, aD int32
	var dZ, d0, d1, d2, aE, q, d3, r, aF, d4, bP, aG, bQ, bR, d5, d6 int32
	var d7, d8, d9, s, ea, bS, eb, aH, bT, bU, bV, ec, ed, bW, ee, t int32
	var ef, eg, eh, aI, ei, ej, ek, el, em, en, aJ, eo, ep, eq, er, es int32
	var f, et, o, eu, af, ev, ew, ex, ey, ez, u, ag, bX, eA, eB, eC int32
	var aK, eD, eE, eF, eG, eH, eI, bY, eJ, eK, eL, bZ, eM, b0, b1, eN int32
	var eO, b2, aL, b3, eP, aM, ah, aN, b4, ai, eQ, b5, b6, b7, b8, eR int32
	var aO, aP, d, eS, b9, ca, cb, v, cc, eT, aQ, aj, aR, cd, D, eU int32
	var ce, eV, aS, aT, cf, cg, aU, ch, aV, ci, cj, ck, cl, cm, E, cn int32
	var w, co, eW, aW, ak, aX, cp, F, eX, cq, eY, aY, aZ, cr, cs, a0 int32
	var ct, a1, cu, cv, cw, cx, cy, G, cz, x, cA, eZ, a2, al, a3, cB int32
	var H, e0, cC, e1, a4, a5, cD, cE, a6, cF, a7, cG, cH, cI, cJ, cK int32
	var I, j, cL, a8, cM, cN, y, cO, e2, a9, am, cP, cQ, ba, cR, J int32
	var e3, cS, e4, bb, bc, cT, cU, bd, cV, be, cW, cX, cY, cZ, c0, K int32
	var c1, e5, c2, c3, c4, c5, an, c6, z, c7, e6, bf, ao, c8, c9, bg int32
	var da, L, e7, db, e8, bh, bi, dc, dd, bj, de, bk, df, dg, dh, di int32
	var dj, N, O, e9, fa, P, fb, fc, fd, dk, fe, Q, ff, fg, fh, R int32
	var fi, fj, fk, fl, fm, fn, fo, fp, S, fq, fr, T, fs, ft, fu, dl int32
	var fv, U, fw, fx, fy, V, fz, fA, fB, fC, fD, dm, fE, fF, fG, fH int32
	var fI, fJ, dn, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, k int32
	var do, dp, bl, fW, W, dq, ap, dr, fX, ds, dt, du, c, l, n, dv int32
	var aq, fY, bm, fZ, f0, f1, f2, f3, f4, f5, bn, f6, f7, f8, f9, ga int32
	var ar, dw, dx, bo, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, h int32
	var gm, gn, X, p, bp, gp, dy, Y, dz, bq, gq, gr, as, gs, br, gt int32
	var gu, Z, at, dA, bs, dB, gv, dC, gw, gx, dD, bt, gy, gz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, ej, eE, eN, fb, ff, fi, fs, fw, fz, f1, f7, gm, gy
	au = 0
	dE = m.G0
	b = dE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	dF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if au < dF {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l3)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
	m.T0[dH].(func(*base.Module, int32, int32, int32))(m, b+100, l3, l4)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dJ {
		goto d
	}
	A = b + 100
	bu = 0
	dK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if dK <= bu {
		bC = bu
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if bv != 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = 0
	aw = *(*int32)(unsafe.Add(a, uint32(dN+bx)))
	if bx <= aw {
		goto J
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = aa
	ab = dP + aw&2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = ab
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if by != 0 {
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+0)))
	bB = dS
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bB
	bC = 1
H:
	if bC == 0 {
		goto d
	}
	e = l0 + 172
	bD = l0 + 220
	bE = l0 + 4
	g = au
	ay = au
M:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	i = Fn26705(m, b+36, dT, -1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bF = int32(*(*int16)(unsafe.Add(a, uint32(b)+40)))
	if bF < 0 {
		goto N
	}
	bG = bF >> 5
O:
	ac = 8
	az = bG - ac
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bH&1 != 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = base.I32_extend16_s(bH)
	if aA < 0 {
		goto Q
	}
	ad = aA >> 5
R:
	if az < ad {
		goto S
	}
	bI = ad
T:
	bJ = 0
	if bJ <= az {
		goto U
	}
	aB = bJ
V:
	bK = ad - aB
	if ac < bK {
		goto W
	}
	ae = bK
X:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bL = 23938560
	if ac != ae {
		goto Y
	}
	bM = 1
	if ae == 0 {
		aC = bM
		goto o
	}
	if aA&2 != 0 {
		goto Z
	}
	bN = dX
aa:
	bO = aB<<1 + bN
	if bO == bL {
		aC = bM
		goto o
	}
	dY = Fn26970(m, bO, bL, ae)
	a = m.M
	aC = base.B2i32(dY == 0)
o:
	aD = aC
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23938560
	if aD != 0 {
		h = g
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		goto ab
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	eJ = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eJ)
	eK = Fn26695(m, l1, b+16, 0, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bZ = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+40)))
	if b0 < bZ {
		goto ac
	}
	b1 = b0 >> 5
ad:
	eN = Fn26753(m, eK, i, bZ, b1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b2 = 0
	aL = 14
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if b3&1 != 0 {
		goto ae
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = base.I32_extend16_s(b3)
	if aM < 0 {
		goto af
	}
	ah = aM >> 5
ag:
	if b2 < ah {
		goto ah
	}
	aN = ah
ai:
	b4 = ah - aN
	if aL < b4 {
		goto aj
	}
	ai = b4
ak:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b5 = 23938576
	if aL != ai {
		goto al
	}
	b6 = 1
	if ai == 0 {
		aO = b6
		goto q
	}
	if aM&2 != 0 {
		goto am
	}
	b7 = eQ
an:
	b8 = aN<<1 + b7
	if b8 == b5 {
		aO = b6
		goto q
	}
	eR = Fn26970(m, b8, b5, ai)
	a = m.M
	aO = base.B2i32(eR == 0)
q:
	aP = aO
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23938576
	if bY < 0 {
		goto ao
	}
	d = bY >> 5
ap:
	if aP == 0 {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if b9 < 0 {
		goto aq
	}
	ca = b9 >> 5
ar:
	if ca == 14 {
		j = 14
		goto l
	}
	cb = 14
	v = 8
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if cc&1 != 0 {
		E = 255
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = base.I32_extend16_s(cc)
	if aQ < 0 {
		goto as
	}
	aj = aQ >> 5
at:
	if cb < aj {
		goto au
	}
	aR = aj
av:
	cd = aj - aR
	if v < cd {
		goto aw
	}
	D = cd
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = 23938608
	eV = base.B2i32(D < v)
	aS = base.B2i32(v < D) - eV
	if D < v {
		goto ay
	}
	aT = v
az:
	if aT <= 0 {
		E = aS
		goto e
	}
	if aQ&2 != 0 {
		goto aA
	}
	cf = eU
aB:
	cg = aR<<1 + cf
	if cg == ce {
		E = aS
		goto e
	}
	aU = cg
	ch = aT + 1
	aV = ce
aC:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if ci == cj {
		goto aD
	}
	E = int32(uint32(ci-cj)>>15) | 1
e:
	if base.I32_extend8_s(E) == 0 {
		j = 22
		goto l
	}
	cn = 14
	w = 6
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if co&1 != 0 {
		G = 255
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = base.I32_extend16_s(co)
	if aW < 0 {
		goto aE
	}
	ak = aW >> 5
aF:
	if cn < ak {
		goto aG
	}
	aX = ak
aH:
	cp = ak - aX
	if w < cp {
		goto aI
	}
	F = cp
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cq = 23938624
	eY = base.B2i32(F < w)
	aY = base.B2i32(w < F) - eY
	if F < w {
		goto aK
	}
	aZ = w
aL:
	if aZ <= 0 {
		G = aY
		goto f
	}
	if aW&2 != 0 {
		goto aM
	}
	cr = eX
aN:
	cs = aX<<1 + cr
	if cs == cq {
		G = aY
		goto f
	}
	a0 = cs
	ct = aZ + 1
	a1 = cq
aO:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if cu == cv {
		goto aP
	}
	G = int32(uint32(cu-cv)>>15) | 1
f:
	if base.I32_extend8_s(G) == 0 {
		j = 20
		goto l
	}
	cz = 14
	x = 9
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if cA&1 != 0 {
		I = 255
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = base.I32_extend16_s(cA)
	if a2 < 0 {
		goto aQ
	}
	al = a2 >> 5
aR:
	if cz < al {
		goto aS
	}
	a3 = al
aT:
	cB = al - a3
	if x < cB {
		goto aU
	}
	H = cB
aV:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cC = 23938640
	e1 = base.B2i32(H < x)
	a4 = base.B2i32(x < H) - e1
	if H < x {
		goto aW
	}
	a5 = x
aX:
	if a5 <= 0 {
		I = a4
		goto g
	}
	if a2&2 != 0 {
		goto aY
	}
	cD = e0
aZ:
	cE = a3<<1 + cD
	if cE == cC {
		I = a4
		goto g
	}
	a6 = cE
	cF = a5 + 1
	a7 = cC
a0:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if cG == cH {
		goto a1
	}
	I = int32(uint32(cG-cH)>>15) | 1
g:
	if base.I32_extend8_s(I) != 0 {
		goto s
	}
	j = 23
l:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	cM = a8 >> 5
	if a8 < 0 {
		goto a2
	}
	cN = cM
a3:
	if j != cN {
		goto a4
	}
	c2 = cL
	c3 = a8
	c4 = cM
	c5 = 0
a5:
	an = c5 + j
	if c3 < 0 {
		goto a6
	}
	c6 = c4
a7:
	if an == c6 {
		goto k
	}
	z = 12
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if c7&1 != 0 {
		N = 255
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = base.I32_extend16_s(c7)
	if bf < 0 {
		goto a8
	}
	ao = bf >> 5
a9:
	if an < ao {
		goto ba
	}
	c8 = ao
bb:
	c9 = 0
	if c9 <= an {
		goto bc
	}
	bg = c9
bd:
	da = ao - bg
	if z < da {
		goto be
	}
	L = da
bf:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = 23938672
	e8 = base.B2i32(L < z)
	bh = base.B2i32(z < L) - e8
	if L < z {
		goto bg
	}
	bi = z
bh:
	if bi <= 0 {
		N = bh
		goto h
	}
	if bf&2 != 0 {
		goto bi
	}
	dc = e7
bj:
	dd = bg<<1 + dc
	if dd == db {
		N = bh
		goto h
	}
	bj = dd
	de = bi + 1
	bk = db
bk:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if df == dg {
		goto bl
	}
	N = int32(uint32(df-dg)>>15) | 1
h:
	if base.I32_extend8_s(N) == 0 {
		goto k
	}
s:
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d != 0 {
		goto t
	}
	if O&1 == 0 {
		goto t
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if e9&1 != 0 {
		goto bm
	}
bn:
	P = 0
	fb = Fn26711(m, l1, P, P, P, P, P)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	h = g
b:
	gm = Fn26714(m, i)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	X = b + 100
	p = ay + 1
	bp = 0
	if p < bp {
		bt = bp
		goto u
	}
	gp = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if gp <= p {
		bt = bp
		goto u
	}
	dy = *(*int32)(unsafe.Add(a, uint32(X)))
	if dy != 0 {
		goto bo
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gs+p<<2)))
	if 0 <= br {
		goto bp
	}
	gu = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Z = as
	at = gu + br&2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = at
	dA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if dA != 0 {
		goto bq
	}
	gw = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+p<<2)))
	dD = gx
br:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = dD
	bt = 1
u:
	if bt != 0 {
		g = h
		ay = p
		goto M
	}
d:
	m.G0 = b + 128
	return
a:
	return
I:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+20))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv+0))))
	if !(av < bw) {
		dM = *(*int32)(unsafe.Add(a, uint32(B)+12))
		C = B
		ab = dM + av - bw
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = B
	ab = dL + av
	goto j
J:
	dO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	C = aa
	ab = dO + aw
	goto j
K:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(by+0))))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if bz <= ax {
		goto bs
	}
	bA = ax
bt:
	bB = bA | 1610612736
	goto L
bs:
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bA = dQ + (ax - bz)
	goto bt
bu:
	gy = Fn26714(m, i)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto d
c:
	goto bu
N:
	bG = dV
	goto O
P:
	aD = 0
	goto p
Q:
	ad = dW
	goto R
S:
	bI = az
	goto T
U:
	aB = bI
	goto V
W:
	ae = ac
	goto X
Y:
	aD = 0
	goto p
Z:
	bN = i + 6
	goto aa
ab:
	if ay == 0 {
		goto bv
	}
	aJ = g
bw:
	eo = *(*int32)(unsafe.Add(a, uint32(l3)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, l3, b+16, l4)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < es {
		goto c
	}
	f = Fn25472(m, 64)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if f != 0 {
		goto bx
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eB {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
v:
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = Fn25472(m, 64)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if aK != 0 {
		goto by
	}
bz:
	Fn26445(m, eC, aK, f, l4)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eH {
		goto c
	}
	h = aJ
	goto b
bv:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aE)
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == d3 {
		goto bA
	}
bB:
	s = Fn25472(m, 56)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if s == 0 {
		goto w
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	eb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bS < eb {
		goto w
	}
	aH = s + 4
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if bT != 0 {
		goto bC
	}
	bU = 15835
bD:
	if bT != 0 {
		goto bE
	}
	bV = 15836
bF:
	Fn26436(m, aH, bU, bV, 0, l4)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l4)))
	if !(0 < ed) {
		*(*int32)(unsafe.Add(a, uint32(s))) = aH
		*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 15819
	}
w:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ee+bW<<2))) = s
	t = s
x:
	if t == 0 {
		goto bG
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aI = Fn25472(m, 64)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if aI != 0 {
		goto bH
	}
bI:
	Fn26445(m, eh, aI, t, l4)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < em {
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(en)+20)) = 15819
	aJ = t
	goto bw
bA:
	if q == 8 {
		goto bJ
	}
	r = q << 1
bK:
	if r <= 0 {
		t = aE
		goto x
	}
	aF = Fn25472(m, r<<2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if aF == 0 {
		t = aE
		goto x
	}
	if q <= 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q < bP {
		goto bL
	}
	aG = bP
bM:
	if aG < r {
		goto bN
	}
	bQ = r
bO:
	bR = bQ << 2
	if bR == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, aF, d5, bR)
y:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if d6 != 0 {
		goto bP
	}
bQ:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	goto bB
bJ:
	r = 32
	goto bK
bL:
	aG = q
	goto bM
bN:
	bQ = aG
	goto bO
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn25474(m, d7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto bQ
bC:
	bU = 15817
	goto bD
bE:
	bV = 15818
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	ef = Fn26714(m, i)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto d
bH:
	ej = Fn26707(m, aI, l1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto bI
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eq
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eu = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(eu)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	af = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if af == 0 {
		goto bR
	}
	if o < -1 {
		goto n
	}
	if 0&base.B2i32(o == -1) != 0 {
		goto n
	}
	if o == -1 {
		goto bS
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(af+o<<1))))
	if ew != 0 {
		goto n
	}
	u = o
	ag = 8
z:
	if u <= 1023 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	bX = ag | -32
bU:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 1
A:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	goto v
bR:
	ev = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ev)
	goto A
bS:
	if o != -1 {
		u = o
		ag = 8
		goto z
	}
	ey = Fn26959(m, af)
	a = m.M
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	u = ey
	ag = ez
	goto z
n:
	ex = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ex)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto A
bT:
	bX = ag&31 | u<<5
	goto bU
by:
	eE = Fn26707(m, aK, i)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bz
ac:
	b1 = eM
	goto ad
ae:
	aP = 0
	goto r
af:
	ah = eP
	goto ag
ah:
	aN = b2
	goto ai
aj:
	ai = aL
	goto ak
al:
	aP = 0
	goto r
am:
	b7 = l1 + 6
	goto an
ao:
	d = eI
	goto ap
k:
	fk = *(*int32)(unsafe.Add(a, uint32(bE)))
	fl = Fn26443(m, fk, l1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl == 0 {
		goto bV
	}
bW:
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d != 0 {
		goto B
	}
	if S&1 == 0 {
		goto B
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if fq&1 != 0 {
		goto bX
	}
bY:
	T = 0
	fs = Fn26711(m, l1, T, T, T, T, T)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	h = g
	goto b
aq:
	ca = eS
	goto ar
as:
	aj = eT
	goto at
au:
	aR = cb
	goto av
aw:
	D = v
	goto ax
ay:
	aT = D
	goto az
aA:
	cf = l1 + 6
	goto aB
aD:
	ck = 2
	cl = 1
	cm = ch - cl
	if cl < cm {
		aU = aU + ck
		ch = cm
		aV = aV + ck
		goto aC
	}
	E = aS
	goto e
aE:
	ak = eW
	goto aF
aG:
	aX = cn
	goto aH
aI:
	F = w
	goto aJ
aK:
	aZ = F
	goto aL
aM:
	cr = l1 + 6
	goto aN
aP:
	cw = 2
	cx = 1
	cy = ct - cx
	if cx < cy {
		a0 = a0 + cw
		ct = cy
		a1 = a1 + cw
		goto aO
	}
	G = aY
	goto f
aQ:
	al = eZ
	goto aR
aS:
	a3 = cz
	goto aT
aU:
	H = x
	goto aV
aW:
	a5 = H
	goto aX
aY:
	cD = l1 + 6
	goto aZ
a1:
	cI = 2
	cJ = 1
	cK = cF - cJ
	if cJ < cK {
		a6 = a6 + cI
		cF = cK
		a7 = a7 + cI
		goto a0
	}
	I = a4
	goto g
a2:
	cN = cL
	goto a3
a4:
	y = 7
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if cO&1 != 0 {
		K = 255
		goto i
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = base.I32_extend16_s(cO)
	if a9 < 0 {
		goto bZ
	}
	am = a9 >> 5
b0:
	if j < am {
		goto b1
	}
	cP = am
b2:
	cQ = 0
	if cQ <= j {
		goto b3
	}
	ba = cQ
b4:
	cR = am - ba
	if y < cR {
		goto b5
	}
	J = cR
b6:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cS = 23938658
	e4 = base.B2i32(J < y)
	bb = base.B2i32(y < J) - e4
	if J < y {
		goto b7
	}
	bc = y
b8:
	if bc <= 0 {
		K = bb
		goto i
	}
	if a9&2 != 0 {
		goto b9
	}
	cT = e3
ca:
	cU = ba<<1 + cT
	if cU == cS {
		K = bb
		goto i
	}
	bd = cU
	cV = bc + 1
	be = cS
cb:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if cW == cX {
		goto cc
	}
	K = int32(uint32(cW-cX)>>15) | 1
i:
	if base.I32_extend8_s(K) != 0 {
		goto s
	}
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = e5
	c3 = c1
	c4 = c1 >> 5
	c5 = 7
	goto a5
bZ:
	am = e2
	goto b0
b1:
	cP = j
	goto b2
b3:
	ba = cP
	goto b4
b5:
	J = y
	goto b6
b7:
	bc = J
	goto b8
b9:
	cT = l1 + 6
	goto ca
cc:
	cY = 2
	cZ = 1
	c0 = cV - cZ
	if cZ < c0 {
		bd = bd + cY
		cV = c0
		be = be + cY
		goto cb
	}
	K = bb
	goto i
a6:
	c6 = c2
	goto a7
a8:
	ao = e6
	goto a9
ba:
	c8 = an
	goto bb
bc:
	bg = c8
	goto bd
be:
	L = z
	goto bf
bg:
	bi = L
	goto bh
bi:
	dc = l1 + 6
	goto bj
bl:
	dh = 2
	di = 1
	dj = de - di
	if di < dj {
		bj = bj + dh
		de = dj
		bk = bk + dh
		goto bk
	}
	N = bh
	goto h
t:
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O < 0 {
		goto cd
	}
	dk = O >> 5
ce:
	if uint32(d) < uint32(dk) {
		goto cf
	}
cg:
	R = 0
	fi = Fn26711(m, l1, R, R, R, R, R)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	h = g
	goto b
bm:
	fa = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fa)
	goto bn
cd:
	dk = fd
	goto ce
cf:
	if !(d <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
		fh = O | 65504
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fh)
		goto cg
	}
	fe = O&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fe)
	Q = 0
	ff = Fn26711(m, l1, Q, Q, Q, Q, Q)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	h = g
	goto b
ch:
	fB = Fn24666(m, l0, l1, l3, l4)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fD {
		goto c
	}
	if fB == 0 {
		goto ci
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l3)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if fR == 8 {
		goto cj
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l3)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	gg = m.T0[gf].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg != 2 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn24667(m, l0, l1, gi, l3, l4)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gk {
		goto c
	}
C:
	Fn24668(m, l1, d)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	h = g
	goto b
bV:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	fo = Fn26443(m, fn, l1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == 0 {
		goto ch
	}
	goto bW
B:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S < 0 {
		goto ck
	}
	dl = S >> 5
cl:
	if uint32(d) < uint32(dl) {
		goto cm
	}
cn:
	V = 0
	fz = Fn26711(m, l1, V, V, V, V, V)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	h = g
	goto b
bX:
	fr = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fr)
	goto bY
ck:
	dl = fu
	goto cl
cm:
	if !(d <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
		fy = S | 65504
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fy)
		goto cn
	}
	fv = S&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fv)
	U = 0
	fw = Fn26711(m, l1, U, U, U, U, U)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	h = g
	goto b
ci:
	dm = Fn26713(m, l0+376)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if dm != 0 {
		goto D
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fF {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
D:
	Fn27072(m, bD, dm, l4)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fH {
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+28))
	dn = m.T0[fJ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if dn != 0 {
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fL {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
E:
	Fn27072(m, bD, dn, l4)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fN {
		goto c
	}
	Fn24668(m, l1, d)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	h = g
	goto b
cj:
	fT = *(*int32)(unsafe.Add(a, uint32(l3)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+40))
	m.T0[fU].(func(*base.Module, int32, int32, int32))(m, b+16, l3, l4)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	do = k << 6
	if 67108863 < uint32(k) {
		goto co
	}
	dp = do | 4
cp:
	bl = Fn25472(m, dp)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if bl != 0 {
		goto cq
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	fY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aq < fY {
		bm = aq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	bm = aq
F:
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+52))
	f1 = m.T0[f0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, bm, k, l4)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23109(m, bE, l1, f3, l4)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bn = Fn25472(m, 64)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if bn != 0 {
		goto cr
	}
cs:
	Fn26449(m, f5, bn, k, l4)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l4)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ar != 0 {
		goto ct
	}
cu:
	if ga <= 0 {
		goto C
	}
	goto c
co:
	dp = -1
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(bl))) = k
	W = bl + 4
	if k == 0 {
		goto G
	}
	dq = k & 7
	if dq != 0 {
		goto cv
	}
	du = W
cw:
	if uint32((k-1)&67108863) < 7 {
		goto G
	}
	c = du
cx:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(l)
	n = 24309316
	*(*int32)(unsafe.Add(a, uint32(c+448))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	dv = c + 512
	if dv != W+do {
		c = dv
		goto cx
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	bm = W
	goto F
cv:
	ap = W
	dr = dq
cy:
	fX = 2
	*(*uint16)(unsafe.Add(a, uint32(ap+4))) = uint16(fX)
	*(*int32)(unsafe.Add(a, uint32(ap))) = 24309316
	ds = ap - -64
	dt = dr - 1
	if dt != 0 {
		ap = ds
		dr = dt
		goto cy
	}
	du = ds
	goto cw
cr:
	f7 = Fn26707(m, bn, l1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto cs
ct:
	dw = ar - 4
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx != 0 {
		goto cz
	}
cA:
	Fn24939(m, dw)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto cu
cz:
	bo = dx<<6 + ar + -64
cB:
	gb = Fn26714(m, bo)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if ar != gb {
		bo = bo + -64
		goto cB
	}
	goto cA
bo:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(dy+p<<1))))
	if !(bq < dz) {
		gr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		Z = Y
		at = gr + bq - dz
		goto m
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = Y
	at = gq + bq
	goto m
bp:
	gt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Z = as
	at = gt + br
	goto m
bq:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(dA+p<<1))))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if dB <= bs {
		goto cC
	}
	dC = bs
cD:
	dD = dC | 1610612736
	goto br
cC:
	gv = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	dC = gv + (bs - dB)
	goto cD
}
func Fn27491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fb, b, bm, bn, bo, x, bp, bq, br, bs, bt, aD, bu, bv, aE, bw int32
	var bx, by, bz, bA, bB, aF, bC, aG, aH, bD, bE, y, bF, bG, aI, bH int32
	var aJ, bI, bJ, bK, bL, aK, aL, aM, bM, bN, bO, c, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, aN, U, bX, bY, at, aO, bZ, b0, b1, aP, fc, b2 int32
	var fd, fe, b3, ff, fg, b4, fh, fi, b5, fj, fk, b6, fl, fm, b7, fn int32
	var fo, b8, fp, fq, b9, fr, fs, ft, ca, aQ, fu, fv, aR, aS, cb, aT int32
	var aU, aV, aW, aX, cc, aY, cd, ce, cf, aZ, cg, a0, ch, ci, a1, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, df, fH, dg, fI, dh, fJ, di, fK, dj, fL, dk, fM int32
	var dl, fN, dm, fO, dn, fP int32
	var z, a2, A, V, W, k, H, l, I, au, n, a3, av, ad, ae, a4 int64
	var do, J, dp, K, dq, af, dr, ag, ds, dt, ah, fQ, du, a5, a6, dv int64
	var dw, dx, dy, dz, dA, dB, fR, dC, dD, ai, fS, dE, dF, fT, dG, dH int64
	var dI, fU, dJ, dK, dL, fV, fW, dM, dN, fX, dO, dP, fY, fZ, B, a7 int64
	var C, X, Y, o, L, p, N, aw, q, a8, ax, aj, ak, a9, dQ, O int64
	var dR, P, dS, al, dT, am, dU, dV, an, f0, dW, ba, bb, dX, dY, dZ int64
	var d0, d1, d2, d3, f1, d4, d5, ao, f2, d6, d7, f3, d8, d9, ea, f4 int64
	var eb, ec, ed, f5, f6, ee, ef, f7, eg, eh, f8, f9, D, r, ap, E int64
	var s, aq, bc, Q, t, Z, f, ei, d, ej, e, aa, bd, ay, be, R int64
	var ek, g, el, h, az, em, en, i, ga, eo, bf, bg, ep, eq, er, es int64
	var et, eu, ev, gb, ew, ex, j, gc, ey, ez, gd, eA, eB, eC, ge, aA int64
	var eD, eE, gf, gg, eF, eG, gh, eH, eI, eJ, gi, gj, F, bh, G, ab int64
	var ac, u, S, v, T, aB, w, bi, aC, ar, as, bj, eK, eL, eM, eN int64
	var eO, eP, gk, eQ, bk, bl, eR, eS, eT, eU, eV, eW, eX, gl, eY, eZ int64
	var gm, e0, e1, gn, e2, e3, e4, gp, e5, e6, gq, gr, e7, e8, gs, e9 int64
	var fa, gt, gu int64
	fb = m.G0
	b = fb - 48
	m.G0 = b
	bm = 24
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(l1+bn)))
	x = 1
	z = base.I64_extend_i32_s(bo << (uint(x) % 32))
	a2 = base.I64_extend_i32_s(bo)
	bp = 16
	bq = *(*int32)(unsafe.Add(a, uint32(l1+bp)))
	A = base.I64_extend_i32_s(bq)
	br = 8
	bs = *(*int32)(unsafe.Add(a, uint32(l1+br)))
	V = base.I64_extend_i32_s(bs << (uint(x) % 32))
	bt = 20
	aD = *(*int32)(unsafe.Add(a, uint32(l1+bt)))
	W = base.I64_extend_i32_s(aD << (uint(x) % 32))
	bu = 4
	bv = *(*int32)(unsafe.Add(a, uint32(l1+bu)))
	k = base.I64_extend_i32_s(bv << (uint(x) % 32))
	aE = *(*int32)(unsafe.Add(a, uint32(l1+bm)))
	H = base.I64_extend_i32_s(aE)
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = base.I64_extend_i32_s(bw << (uint(x) % 32))
	bx = 32
	by = *(*int32)(unsafe.Add(a, uint32(l1+bx)))
	bz = 19
	I = base.I64_extend_i32_s(by * bz)
	au = base.I64_extend_i32_s(by)
	bA = 36
	bB = *(*int32)(unsafe.Add(a, uint32(l1+bA)))
	aF = 38
	n = base.I64_extend_i32_s(bB * aF)
	bC = 28
	aG = *(*int32)(unsafe.Add(a, uint32(l1+bC)))
	a3 = base.I64_extend_i32_s(aG << (uint(x) % 32))
	av = base.I64_extend_i32_s(aD)
	ad = base.I64_extend_i32_s(bs)
	ae = base.I64_extend_i32_s(aG * aF)
	a4 = base.I64_extend_i32_s(aG)
	do = k*z + ad*ad + l*A + ae*a4 + I*base.I64_extend_i32_s(aE<<(uint(x)%32)) + n*W
	J = 33554432
	dp = do + J
	K = 26
	dq = k*A + V*a2 + av*l + I*a3 + n*H + dp>>(uint(K)%64)
	af = 16777216
	dr = dq + af
	ag = 25
	ds = z*a2 + A*V + W*k + H*l + I*au + n*a3 + dr>>(uint(ag)%64)
	dt = ds + J
	ah = 4227858432
	fQ = ds - dt&ah
	*(*uint32)(unsafe.Add(a, uint32(l0+bm))) = uint32(fQ)
	du = base.I64_extend_i32_s(bv)
	a5 = base.I64_extend_i32_s(aE * bz)
	a6 = base.I64_extend_i32_s(bq << (uint(x) % 32))
	dv = base.I64_extend_i32_s(bw)
	dw = base.I64_extend_i32_s(aD*aF)*av + dv*dv + a5*a6 + z*ae + I*V + k*n
	dx = dw + J
	dy = W*a5 + l*du + A*ae + I*z + n*ad + dx>>(uint(K)%64)
	dz = dy + af
	dA = l*ad + k*du + a5*H + W*ae + I*a6 + n*z + dz>>(uint(ag)%64)
	dB = dA + J
	fR = dA - dB&ah
	*(*uint32)(unsafe.Add(a, uint32(l0+br))) = uint32(fR)
	dC = V*av + A*z + k*H + l*a4 + n*au + dt>>(uint(K)%64)
	dD = dC + af
	ai = 4261412864
	fS = dC - dD&ai
	*(*uint32)(unsafe.Add(a, uint32(l0+bC))) = uint32(fS)
	dE = l*a2 + k*ad + H*ae + I*W + n*A + dB>>(uint(K)%64)
	dF = dE + af
	fT = dE - dF&ai
	*(*uint32)(unsafe.Add(a, uint32(l0+bn))) = uint32(fT)
	dG = base.I64_extend_i32_s(bB)
	dH = H*V + A*A + z*W + k*a3 + l*au + n*dG + dD>>(uint(ag)%64)
	dI = dH + J
	fU = dH - dI&ah
	*(*uint32)(unsafe.Add(a, uint32(l0+bx))) = uint32(fU)
	dJ = -67108864
	dK = do - dp&dJ + dF>>(uint(ag)%64)
	dL = dK + J
	fV = dq - dr&ai + int64(uint64(dL)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+bt))) = uint32(fV)
	fW = dK - dL&ah
	*(*uint32)(unsafe.Add(a, uint32(l0+bp))) = uint32(fW)
	dM = z*H + av*a6 + V*a4 + k*au + l*dG + dI>>(uint(K)%64)
	dN = dM + af
	fX = dM - dN&ai
	*(*uint32)(unsafe.Add(a, uint32(l0+bA))) = uint32(fX)
	dO = dw - dx&dJ + dN>>(uint(ag)%64)*19
	dP = dO + J
	fY = dy - dz&ai + int64(uint64(dP)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+bu))) = uint32(fY)
	fZ = dO - dP&ah
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(fZ)
	aH = l0 + 80
	bD = l1 + 40
	bE = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	y = 1
	B = base.I64_extend_i32_s(bE << (uint(y) % 32))
	a7 = base.I64_extend_i32_s(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	C = base.I64_extend_i32_s(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	X = base.I64_extend_i32_s(bG << (uint(y) % 32))
	aI = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	Y = base.I64_extend_i32_s(aI << (uint(y) % 32))
	bH = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	o = base.I64_extend_i32_s(bH << (uint(y) % 32))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	L = base.I64_extend_i32_s(aJ)
	bI = *(*int32)(unsafe.Add(a, uint32(bD)))
	p = base.I64_extend_i32_s(bI << (uint(y) % 32))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	bK = 19
	N = base.I64_extend_i32_s(bJ * bK)
	aw = base.I64_extend_i32_s(bJ)
	bL = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	aK = 38
	q = base.I64_extend_i32_s(bL * aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l1+68)))
	a8 = base.I64_extend_i32_s(aL << (uint(y) % 32))
	ax = base.I64_extend_i32_s(aI)
	aj = base.I64_extend_i32_s(bG)
	ak = base.I64_extend_i32_s(aL * aK)
	a9 = base.I64_extend_i32_s(aL)
	dQ = o*B + aj*aj + p*C + ak*a9 + N*base.I64_extend_i32_s(aJ<<(uint(y)%32)) + q*Y
	O = 33554432
	dR = dQ + O
	P = 26
	dS = o*C + X*a7 + ax*p + N*a8 + q*L + dR>>(uint(P)%64)
	al = 16777216
	dT = dS + al
	am = 25
	dU = B*a7 + C*X + Y*o + L*p + N*aw + q*a8 + dT>>(uint(am)%64)
	dV = dU + O
	an = 4227858432
	f0 = dU - dV&an
	*(*uint32)(unsafe.Add(a, uint32(l0+104))) = uint32(f0)
	dW = base.I64_extend_i32_s(bH)
	ba = base.I64_extend_i32_s(aJ * bK)
	bb = base.I64_extend_i32_s(bF << (uint(y) % 32))
	dX = base.I64_extend_i32_s(bI)
	dY = base.I64_extend_i32_s(aI*aK)*ax + dX*dX + ba*bb + B*ak + N*X + o*q
	dZ = dY + O
	d0 = Y*ba + p*dW + C*ak + N*B + q*aj + dZ>>(uint(P)%64)
	d1 = d0 + al
	d2 = p*aj + o*dW + ba*L + Y*ak + N*bb + q*B + d1>>(uint(am)%64)
	d3 = d2 + O
	f1 = d2 - d3&an
	*(*uint32)(unsafe.Add(a, uint32(l0+88))) = uint32(f1)
	d4 = X*ax + C*B + o*L + p*a9 + q*aw + dV>>(uint(P)%64)
	d5 = d4 + al
	ao = 4261412864
	f2 = d4 - d5&ao
	*(*uint32)(unsafe.Add(a, uint32(l0+108))) = uint32(f2)
	d6 = p*a7 + o*aj + L*ak + N*Y + q*C + d3>>(uint(P)%64)
	d7 = d6 + al
	f3 = d6 - d7&ao
	*(*uint32)(unsafe.Add(a, uint32(l0+92))) = uint32(f3)
	d8 = base.I64_extend_i32_s(bL)
	d9 = L*X + C*C + B*Y + o*a8 + p*aw + q*d8 + d5>>(uint(am)%64)
	ea = d9 + O
	f4 = d9 - ea&an
	*(*uint32)(unsafe.Add(a, uint32(l0+112))) = uint32(f4)
	eb = -67108864
	ec = dQ - dR&eb + d7>>(uint(am)%64)
	ed = ec + O
	f5 = dS - dT&ao + int64(uint64(ed)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+100))) = uint32(f5)
	f6 = ec - ed&an
	*(*uint32)(unsafe.Add(a, uint32(l0+96))) = uint32(f6)
	ee = B*L + ax*bb + X*a9 + o*aw + p*d8 + ea>>(uint(P)%64)
	ef = ee + al
	f7 = ee - ef&ao
	*(*uint32)(unsafe.Add(a, uint32(l0+116))) = uint32(f7)
	eg = dY - dZ&eb + ef>>(uint(am)%64)*19
	eh = eg + O
	f8 = d0 - d1&ao + int64(uint64(eh)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+84))) = uint32(f8)
	f9 = eg - eh&an
	*(*uint32)(unsafe.Add(a, uint32(aH))) = uint32(f9)
	aM = l0 + 120
	bM = 24
	bN = 12
	bO = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	c = 1
	D = base.I64_extend_i32_s(bO << (uint(c) % 32))
	bP = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	r = base.I64_extend_i32_s(bQ << (uint(c) % 32))
	bR = 8
	bS = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	ap = base.I64_extend_i32_s(bS)
	bT = 16
	bU = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	E = base.I64_extend_i32_s(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	s = base.I64_extend_i32_s(bV << (uint(c) % 32))
	bW = 28
	aN = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	U = 38
	aq = base.I64_extend_i32_s(aN * U)
	bc = base.I64_extend_i32_s(aN)
	bX = 32
	bY = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	at = 19
	Q = base.I64_extend_i32_s(bY * at)
	aO = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	bZ = 36
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	t = base.I64_extend_i32_s(b0 * U)
	b1 = 20
	aP = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	Z = base.I64_extend_i32_s(aP << (uint(c) % 32))
	f = 1
	ei = (D*r + ap*ap + E*s + aq*bc + Q*base.I64_extend_i32_s(aO<<(uint(c)%32)) + t*Z) << (uint(f) % 64)
	d = 33554432
	ej = ei + d
	e = 26
	aa = base.I64_extend_i32_s(bS << (uint(c) % 32))
	bd = base.I64_extend_i32_s(bO)
	ay = base.I64_extend_i32_s(aP)
	be = base.I64_extend_i32_s(aN << (uint(c) % 32))
	R = base.I64_extend_i32_s(aO)
	ek = ej>>(uint(e)%64) + (r*E+aa*bd+ay*s+Q*be+t*R)<<(uint(f)%64)
	g = 16777216
	el = ek + g
	h = 25
	az = base.I64_extend_i32_s(bY)
	em = el>>(uint(h)%64) + (D*bd+E*aa+r*Z+s*R+Q*az+t*be)<<(uint(f)%64)
	en = em + d
	i = 4227858432
	ga = em - en&i
	*(*uint32)(unsafe.Add(a, uint32(l0+144))) = uint32(ga)
	eo = base.I64_extend_i32_s(bV)
	bf = base.I64_extend_i32_s(aO * at)
	bg = base.I64_extend_i32_s(bU << (uint(c) % 32))
	ep = (base.I64_extend_i32_s(aP*U)*ay + eo*eo + bf*bg + D*aq + Q*aa + r*t) << (uint(f) % 64)
	eq = ep + d
	er = base.I64_extend_i32_s(bQ)
	es = eq>>(uint(e)%64) + (bf*Z+s*er+E*aq+Q*D+t*ap)<<(uint(f)%64)
	et = es + g
	eu = et>>(uint(h)%64) + (s*ap+r*er+bf*R+Z*aq+Q*bg+t*D)<<(uint(f)%64)
	ev = eu + d
	gb = eu - ev&i
	*(*uint32)(unsafe.Add(a, uint32(l0+128))) = uint32(gb)
	ew = (aa*ay+E*D+r*R+s*bc+t*az)<<(uint(f)%64) + en>>(uint(e)%64)
	ex = ew + g
	j = 4261412864
	gc = ew - ex&j
	*(*uint32)(unsafe.Add(a, uint32(l0+148))) = uint32(gc)
	ey = (s*bd+r*ap+R*aq+Q*Z+t*E)<<(uint(f)%64) + ev>>(uint(e)%64)
	ez = ey + g
	gd = ey - ez&j
	*(*uint32)(unsafe.Add(a, uint32(l0+132))) = uint32(gd)
	eA = base.I64_extend_i32_s(b0)
	eB = (R*aa+E*E+D*Z+r*be+s*az+t*eA)<<(uint(f)%64) + ex>>(uint(h)%64)
	eC = eB + d
	ge = eB - eC&i
	*(*uint32)(unsafe.Add(a, uint32(l0+152))) = uint32(ge)
	aA = -67108864
	eD = ei - ej&aA + ez>>(uint(h)%64)
	eE = eD + d
	gf = ek - el&j + int64(uint64(eE)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+140))) = uint32(gf)
	gg = eD - eE&i
	*(*uint32)(unsafe.Add(a, uint32(l0+136))) = uint32(gg)
	eF = (D*R+ay*bg+aa*bc+r*az+s*eA)<<(uint(f)%64) + eC>>(uint(e)%64)
	eG = eF + g
	gh = eF - eG&j
	*(*uint32)(unsafe.Add(a, uint32(l0+156))) = uint32(gh)
	eH = 19
	eI = ep - eq&aA + eG>>(uint(h)%64)*eH
	eJ = eI + d
	gi = es - et&j + int64(uint64(eJ)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+124))) = uint32(gi)
	gj = eI - eJ&i
	*(*uint32)(unsafe.Add(a, uint32(aM))) = uint32(gj)
	fc = *(*int32)(unsafe.Add(a, uint32(bD)))
	b2 = 44
	fd = *(*int32)(unsafe.Add(a, uint32(l1+b2)))
	fe = *(*int32)(unsafe.Add(a, uint32(l1+bP)))
	b3 = 48
	ff = *(*int32)(unsafe.Add(a, uint32(l1+b3)))
	fg = *(*int32)(unsafe.Add(a, uint32(l1+bR)))
	b4 = 52
	fh = *(*int32)(unsafe.Add(a, uint32(l1+b4)))
	fi = *(*int32)(unsafe.Add(a, uint32(l1+bN)))
	b5 = 56
	fj = *(*int32)(unsafe.Add(a, uint32(l1+b5)))
	fk = *(*int32)(unsafe.Add(a, uint32(l1+bT)))
	b6 = 60
	fl = *(*int32)(unsafe.Add(a, uint32(l1+b6)))
	fm = *(*int32)(unsafe.Add(a, uint32(l1+b1)))
	b7 = -64
	fn = *(*int32)(unsafe.Add(a, uint32(l1-b7)))
	fo = *(*int32)(unsafe.Add(a, uint32(l1+bM)))
	b8 = 68
	fp = *(*int32)(unsafe.Add(a, uint32(l1+b8)))
	fq = *(*int32)(unsafe.Add(a, uint32(l1+bW)))
	b9 = 72
	fr = *(*int32)(unsafe.Add(a, uint32(l1+b9)))
	fs = *(*int32)(unsafe.Add(a, uint32(l1+bX)))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = 76
	aQ = l0 + ca
	fu = *(*int32)(unsafe.Add(a, uint32(l1+ca)))
	fv = *(*int32)(unsafe.Add(a, uint32(l1+bZ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fu + fv
	aR = l0 + b9
	*(*int32)(unsafe.Add(a, uint32(aR))) = fr + fs
	aS = l0 + b8
	*(*int32)(unsafe.Add(a, uint32(aS))) = fp + fq
	cb = l0 - b7
	*(*int32)(unsafe.Add(a, uint32(cb))) = fn + fo
	aT = l0 + b6
	*(*int32)(unsafe.Add(a, uint32(aT))) = fl + fm
	aU = l0 + b5
	*(*int32)(unsafe.Add(a, uint32(aU))) = fj + fk
	aV = l0 + b4
	*(*int32)(unsafe.Add(a, uint32(aV))) = fh + fi
	aW = l0 + b3
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff + fg
	aX = l0 + b2
	*(*int32)(unsafe.Add(a, uint32(aX))) = fd + fe
	cc = l0 + 40
	aY = fc + ft
	*(*int32)(unsafe.Add(a, uint32(cc))) = aY
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	F = base.I64_extend_i32_s(cd << (uint(c) % 32))
	bh = base.I64_extend_i32_s(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(aU)))
	G = base.I64_extend_i32_s(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(aW)))
	ab = base.I64_extend_i32_s(cf << (uint(c) % 32))
	aZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	ac = base.I64_extend_i32_s(aZ << (uint(c) % 32))
	cg = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = base.I64_extend_i32_s(cg << (uint(c) % 32))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	S = base.I64_extend_i32_s(a0)
	v = base.I64_extend_i32_s(aY << (uint(c) % 32))
	ch = *(*int32)(unsafe.Add(a, uint32(aR)))
	T = base.I64_extend_i32_s(ch * at)
	aB = base.I64_extend_i32_s(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = base.I64_extend_i32_s(ci * U)
	a1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	bi = base.I64_extend_i32_s(a1 << (uint(c) % 32))
	aC = base.I64_extend_i32_s(aZ)
	ar = base.I64_extend_i32_s(cf)
	as = base.I64_extend_i32_s(a1 * U)
	bj = base.I64_extend_i32_s(a1)
	eK = u*F + ar*ar + v*G + as*bj + T*base.I64_extend_i32_s(a0<<(uint(c)%32)) + w*ac
	eL = eK + d
	eM = u*G + ab*bh + aC*v + T*bi + w*S + eL>>(uint(e)%64)
	eN = eM + g
	eO = F*bh + G*ab + ac*u + S*v + T*aB + w*bi + eN>>(uint(h)%64)
	eP = eO + d
	gk = eO - eP&i
	*(*uint32)(unsafe.Add(a, uint32(b+bM))) = uint32(gk)
	eQ = base.I64_extend_i32_s(cg)
	bk = base.I64_extend_i32_s(a0 * at)
	bl = base.I64_extend_i32_s(ce << (uint(c) % 32))
	eR = base.I64_extend_i32_s(aY)
	eS = base.I64_extend_i32_s(aZ*U)*aC + eR*eR + bk*bl + F*as + T*ab + u*w
	eT = eS + d
	eU = ac*bk + v*eQ + G*as + T*F + w*ar + eT>>(uint(e)%64)
	eV = eU + g
	eW = v*ar + u*eQ + bk*S + ac*as + T*bl + w*F + eV>>(uint(h)%64)
	eX = eW + d
	gl = eW - eX&i
	*(*uint32)(unsafe.Add(a, uint32(b+bR))) = uint32(gl)
	eY = ab*aC + G*F + u*S + v*bj + w*aB + eP>>(uint(e)%64)
	eZ = eY + g
	gm = eY - eZ&j
	*(*uint32)(unsafe.Add(a, uint32(b+bW))) = uint32(gm)
	e0 = v*bh + u*ar + S*as + T*ac + w*G + eX>>(uint(e)%64)
	e1 = e0 + g
	gn = e0 - e1&j
	*(*uint32)(unsafe.Add(a, uint32(b+bN))) = uint32(gn)
	e2 = base.I64_extend_i32_s(ci)
	e3 = S*ab + G*G + F*ac + u*bi + v*aB + w*e2 + eZ>>(uint(h)%64)
	e4 = e3 + d
	gp = e3 - e4&i
	*(*uint32)(unsafe.Add(a, uint32(b+bX))) = uint32(gp)
	e5 = eK - eL&aA + e1>>(uint(h)%64)
	e6 = e5 + d
	gq = eM - eN&j + int64(uint64(e6)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+b1))) = uint32(gq)
	gr = e5 - e6&i
	*(*uint32)(unsafe.Add(a, uint32(b+bT))) = uint32(gr)
	e7 = F*S + aC*bl + ab*bj + u*aB + v*e2 + e4>>(uint(e)%64)
	e8 = e7 + g
	gs = e7 - e8&j
	*(*uint32)(unsafe.Add(a, uint32(b+bZ))) = uint32(gs)
	e9 = eS - eT&aA + e8>>(uint(h)%64)*eH
	fa = e9 + d
	gt = eU - eV&j + int64(uint64(fa)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+bP))) = uint32(gt)
	gu = e9 - fa&i
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(gu)
	cj = *(*int32)(unsafe.Add(a, uint32(aH)))
	ck = l0 + 4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = l0 + 84
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = l0 + 8
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = l0 + 88
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = l0 + 12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = l0 + 92
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = l0 + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = l0 + 96
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = l0 + 20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = l0 + 100
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = l0 + 24
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = l0 + 104
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = l0 + 28
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = l0 + 108
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = l0 + 32
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = l0 + 112
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = l0 + 116
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = l0 + 36
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = cS - cU
	*(*int32)(unsafe.Add(a, uint32(cR))) = cV
	cW = cP - cN
	*(*int32)(unsafe.Add(a, uint32(cO))) = cW
	cX = cL - cJ
	*(*int32)(unsafe.Add(a, uint32(cK))) = cX
	cY = cH - cF
	*(*int32)(unsafe.Add(a, uint32(cG))) = cY
	cZ = cD - cB
	*(*int32)(unsafe.Add(a, uint32(cC))) = cZ
	c0 = cz - cx
	*(*int32)(unsafe.Add(a, uint32(cy))) = c0
	c1 = cv - ct
	*(*int32)(unsafe.Add(a, uint32(cu))) = c1
	c2 = cr - cp
	*(*int32)(unsafe.Add(a, uint32(cq))) = c2
	c3 = cn - cl
	*(*int32)(unsafe.Add(a, uint32(cm))) = c3
	c4 = cj - cQ
	*(*int32)(unsafe.Add(a, uint32(aH))) = c4
	c5 = cS + cU
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c5
	c6 = cN + cP
	*(*int32)(unsafe.Add(a, uint32(aR))) = c6
	c7 = cJ + cL
	*(*int32)(unsafe.Add(a, uint32(aS))) = c7
	c8 = cF + cH
	*(*int32)(unsafe.Add(a, uint32(cb))) = c8
	c9 = cB + cD
	*(*int32)(unsafe.Add(a, uint32(aT))) = c9
	da = cx + cz
	*(*int32)(unsafe.Add(a, uint32(aU))) = da
	db = ct + cv
	*(*int32)(unsafe.Add(a, uint32(aV))) = db
	dc = cp + cr
	*(*int32)(unsafe.Add(a, uint32(aW))) = dc
	dd = cl + cn
	*(*int32)(unsafe.Add(a, uint32(aX))) = dd
	de = cj + cQ
	*(*int32)(unsafe.Add(a, uint32(cc))) = de
	fw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cM))) = fw - c6
	fx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cI))) = fx - c7
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cE))) = fy - c8
	fz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cA))) = fz - c9
	fA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cw))) = fA - da
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fB - db
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(co))) = fC - dc
	fD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ck))) = fD - dd
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = fE - de
	fF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cT))) = fF - c5
	fG = *(*int32)(unsafe.Add(a, uint32(aM)))
	df = l0 + 124
	fH = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = l0 + 128
	fI = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = l0 + 132
	fJ = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = l0 + 136
	fK = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = l0 + 140
	fL = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = l0 + 144
	fM = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = l0 + 148
	fN = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = l0 + 152
	fO = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = l0 + 156
	fP = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = fP - cV
	*(*int32)(unsafe.Add(a, uint32(dm))) = fO - cW
	*(*int32)(unsafe.Add(a, uint32(dl))) = fN - cX
	*(*int32)(unsafe.Add(a, uint32(dk))) = fM - cY
	*(*int32)(unsafe.Add(a, uint32(dj))) = fL - cZ
	*(*int32)(unsafe.Add(a, uint32(di))) = fK - c0
	*(*int32)(unsafe.Add(a, uint32(dh))) = fJ - c1
	*(*int32)(unsafe.Add(a, uint32(dg))) = fI - c2
	*(*int32)(unsafe.Add(a, uint32(df))) = fH - c3
	*(*int32)(unsafe.Add(a, uint32(aM))) = fG - c4
	m.G0 = b + 48
	return
}
func Fn27548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, c, b, cB, cC, T, cD, cE, a7, a8, cF, U, E, V, au, a9 int32
	var ba, cG, av, W, aw, ax, cH, bb, X, bc, ay, g, h, bd, be, cI int32
	var cJ, bf, bg, cK, cL, bh, bi, F, cM, cN, bj, G, Y, H, az, Z int32
	var bk, bl, cO, aA, aa, aB, aC, cP, bm, ab, bn, aD, i, j, bo, cQ int32
	var bp, bq, cR, cS, br, cT, bs, bt, I, cU, cV, bu, J, ac, K, aE int32
	var ad, bv, bw, cW, aF, ae, aG, aH, cX, bx, af, by, aI, k, l, bz int32
	var cY, bA, bB, cZ, c0, bC, c1, bD, bE, L, c2, c3, bF, N, ag, O int32
	var aJ, ah, bG, bH, c4, aK, ai, aL, aM, c5, bI, aj, bJ, aN, n, o int32
	var bK, c6, bL, bM, c7, c8, bN, c9, bO, bP, aO, aP, bQ, bR, aQ, p int32
	var ak, q, da, db, dc, bS, bT, bU, r, aR, s, al, dd, de, df, bV int32
	var bW, bX, t, aS, u, am, dg, dh, di, bY, bZ, b0, v, aT, w, an int32
	var dj, dk, dl, b1, b2, b3, x, aU, y, ao, dm, dn, do, b4, b5, b6 int32
	var z, aV, A, ap, dp, dq, dr, b7, b8, b9, P, ca, Q, cb, ds, cc int32
	var aW, aq, cd, e, f, dt, du, d, aX, ce, B, ar, aY, cf, cg, ch int32
	var aZ, ci, cj, ck, cl, R, S, cm, cn, a0, a1, co, dv, a2, cp, cq int32
	var cr, a3, cs, C, D, ct, dw, cu, cv, dx, dy, cw, dz, cx, cy, as int32
	var a4, cz, a5, a6, cA, dA int32
	var dB, dC int64
	_, _, _, _, _, _, _ = dc, df, di, dl, do, dr, ds
	at = 0
	c = m.G0
	b = c + -64
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if dB|(dC^4294901760) != 0 {
		goto j
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	U = cF
	E = at
	V = b
	au = 1
k:
	a9 = 10
	ba = base.I32_div_u_s(U, a9)
	cG = U - ba*a9 | 48
	*(*uint8)(unsafe.Add(a, uint32(E+(c+-4)))) = uint8(cG)
	av = 1
	W = E + av
	if 9 < uint32(U) {
		U = ba
		E = W
		V = V + av
		au = au + av
		goto k
	}
	if 2147483646 < uint32(E) {
		F = b
		goto b
	}
	if (V+1)&3 != 0 {
		goto l
	}
	bc = W
	ay = b
m:
	if uint32(E) < 3 {
		F = ay
		goto b
	}
	g = bc + b + 56
	h = ay
n:
	bd = 3
	be = h + bd
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+bd))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cJ)
	bf = 1
	bg = 2
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(g+bg))))
	*(*uint8)(unsafe.Add(a, uint32(h+bf))) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g+bf))))
	*(*uint8)(unsafe.Add(a, uint32(h+bg))) = uint8(cL)
	bh = 4
	bi = h + bh
	if be != V {
		g = g - bh
		h = bi
		goto n
	}
	F = bi
b:
	cM = 46
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	bj = 1
	G = F + bj
	Y = cN
	H = 0
	az = bj
	Z = G
o:
	bk = 10
	bl = base.I32_div_u_s(Y, bk)
	cO = Y - bl*bk | 48
	*(*uint8)(unsafe.Add(a, uint32(H+(c+-4)))) = uint8(cO)
	aA = 1
	aa = H + aA
	if 9 < uint32(Y) {
		Y = bl
		H = aa
		az = az + aA
		Z = Z + aA
		goto o
	}
	if 2147483646 < uint32(H) {
		I = G
		goto c
	}
	if (Z-F)&3 != 0 {
		goto p
	}
	bn = aa
	aD = G
q:
	if uint32(H) < 3 {
		I = aD
		goto c
	}
	i = bn + b + 56
	j = aD
r:
	bo = 3
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+bo))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cQ)
	bp = 1
	bq = 2
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i+bq))))
	*(*uint8)(unsafe.Add(a, uint32(j+bp))) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(i+bp))))
	*(*uint8)(unsafe.Add(a, uint32(j+bq))) = uint8(cS)
	br = j + bo
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(cT)
	bs = 4
	bt = j + bs
	if br != Z {
		i = i - bs
		j = bt
		goto r
	}
	I = bt
c:
	cU = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	bu = 1
	J = I + bu
	ac = cV
	K = 0
	aE = bu
	ad = J
s:
	bv = 10
	bw = base.I32_div_u_s(ac, bv)
	cW = ac - bw*bv | 48
	*(*uint8)(unsafe.Add(a, uint32(K+(c+-4)))) = uint8(cW)
	aF = 1
	ae = K + aF
	if 9 < uint32(ac) {
		ac = bw
		K = ae
		aE = aE + aF
		ad = ad + aF
		goto s
	}
	if 2147483646 < uint32(K) {
		L = J
		goto d
	}
	if (ad-I)&3 != 0 {
		goto t
	}
	by = ae
	aI = J
u:
	if uint32(K) < 3 {
		L = aI
		goto d
	}
	k = by + b + 56
	l = aI
v:
	bz = 3
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k+bz))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cY)
	bA = 1
	bB = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bB))))
	*(*uint8)(unsafe.Add(a, uint32(l+bA))) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bA))))
	*(*uint8)(unsafe.Add(a, uint32(l+bB))) = uint8(c0)
	bC = l + bz
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(c1)
	bD = 4
	bE = l + bD
	if bC != ad {
		k = k - bD
		l = bE
		goto v
	}
	L = bE
d:
	c2 = 46
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	bF = 1
	N = L + bF
	ag = c3
	O = 0
	aJ = bF
	ah = N
w:
	bG = 10
	bH = base.I32_div_u_s(ag, bG)
	c4 = ag - bH*bG | 48
	*(*uint8)(unsafe.Add(a, uint32(O+(c+-4)))) = uint8(c4)
	aK = 1
	ai = O + aK
	if 9 < uint32(ag) {
		ag = bH
		O = ai
		aJ = aJ + aK
		ah = ah + aK
		goto w
	}
	if 2147483646 < uint32(O) {
		aO = N
		goto e
	}
	if (ah-L)&3 != 0 {
		goto x
	}
	bJ = ai
	aN = N
y:
	if uint32(O) < 3 {
		aO = aN
		goto e
	}
	n = bJ + b + 56
	o = aN
z:
	bK = 3
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bK))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(c6)
	bL = 1
	bM = 2
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bM))))
	*(*uint8)(unsafe.Add(a, uint32(o+bL))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bL))))
	*(*uint8)(unsafe.Add(a, uint32(o+bM))) = uint8(c8)
	bN = o + bK
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(c9)
	bO = 4
	bP = o + bO
	if ah != bN {
		n = n - bO
		o = bP
		goto z
	}
	aO = bP
e:
	aP = aO - b
	if uint32(aP) < 46 {
		goto A
	}
	return 0
f:
	if a6 != 0 {
		goto B
	}
C:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+cA))) = uint8(dA)
	return l0
A:
	a6 = aP + 1
	cA = aP
	goto f
g:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if da|db != 0 {
		goto D
	}
	if ak < 0 {
		goto E
	}
	bU = ak
F:
	r = q
	aR = aQ
	s = p + 1
	al = bU
G:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	if dd|de != 0 {
		goto H
	}
	if al < 0 {
		goto I
	}
	bX = al
J:
	t = r
	aS = aR
	u = s + 1
	am = bX
K:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if dg|dh != 0 {
		goto L
	}
	if am < 0 {
		goto M
	}
	b0 = am
N:
	v = t
	aT = aS
	w = u + 1
	an = b0
O:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
	if dj|dk != 0 {
		goto P
	}
	if an < 0 {
		goto Q
	}
	b3 = an
R:
	x = v
	aU = aT
	y = w + 1
	ao = b3
S:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if dm|dn != 0 {
		goto T
	}
	if ao < 0 {
		goto U
	}
	b6 = ao
V:
	z = x
	aV = aU
	A = y + 1
	ap = b6
W:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	if dp|dq != 0 {
		goto X
	}
	if ap < 0 {
		goto Y
	}
	b9 = ap
Z:
	P = z
	ca = aV
	Q = A + 1
	cb = b9
aa:
	ds = base.B2i32(uint32(P) < uint32(Q))
	if uint32(P) < uint32(Q) {
		goto ab
	}
	cc = ca
ac:
	if uint32(P) < uint32(Q) {
		goto ad
	}
	aW = P
ae:
	if uint32(aW) < 2 {
		goto af
	}
	aq = cc
ag:
	cd = aq + aW
	e = b
	f = at
ah:
	if aq == f {
		goto ai
	}
	if f == 0 {
		d = e
		goto h
	}
	if base.B2i32(f == cd)&base.B2i32(0 <= aq) != 0 {
		d = e
		goto h
	}
	du = 58
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(du)
	d = e + 1
h:
	aX = 1
	ce = l1 + f<<(uint(aX)%32)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ce+aX))))
	aY = ar & 15
	if uint32(aY) < 10 {
		goto aj
	}
	cf = aY + 87
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cf)
	if uint32(ar|B<<8) < 16 {
		R = aX
		S = d
		goto a
	}
	cg = int32(uint32(ar) >> 4)
	if uint32(ar) < 160 {
		goto al
	}
	ch = cg + 87
am:
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(ch)
	if B == 0 {
		goto an
	}
	aZ = B & 15
	if uint32(aZ) < 10 {
		goto ao
	}
	ci = aZ + 87
ap:
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ci)
	if uint32(B) < 16 {
		goto aq
	}
	cj = 4
	ck = int32(uint32(B) >> (uint(cj) % 32))
	if uint32(B) < 160 {
		goto ar
	}
	cl = ck + 87
as:
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(cl)
	R = cj
	S = d + 3
a:
	cm = S - d
	cn = (cm + 1) & 3
	if cn != 0 {
		goto at
	}
	a3 = d
	cs = R
au:
	if uint32(cm) < 3 {
		as = a3
		a4 = f
		goto i
	}
	C = a3
	D = cs + (c + -8)
av:
	ct = 3
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(D+ct))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(dw)
	cu = 1
	cv = 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(D+cv))))
	*(*uint8)(unsafe.Add(a, uint32(C+cu))) = uint8(dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(D+cu))))
	*(*uint8)(unsafe.Add(a, uint32(C+cv))) = uint8(dy)
	cw = C + ct
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(dz)
	cx = 4
	cy = C + cx
	if cw != S {
		C = cy
		D = D - cx
		goto av
	}
	as = cy
	a4 = f
i:
	cz = a4 + 1
	if cz < 8 {
		e = as
		f = cz
		goto ah
	}
	a5 = as - b
	if uint32(a5) < 46 {
		a6 = a5
		cA = a5
		goto f
	}
	return 0
aw:
	if T != 0 {
		goto ax
	}
	bQ = 2
ay:
	bR = 0
	aQ = -1
	p = bQ
	ak = base.B2i32(T != bR)
	q = bR
	goto g
j:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	T = cB | cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if cD|cE == 0 {
		goto aw
	}
	a7 = -1
	if T != 0 {
		goto az
	}
	a8 = 0
aA:
	aQ = a8
	p = at
	ak = a7
	q = base.B2i32(T == 0)
	goto g
az:
	a8 = a7
	goto aA
l:
	aw = 0
	ax = c + -5
aB:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(W+ax))))
	*(*uint8)(unsafe.Add(a, uint32(aw+b))) = uint8(cH)
	bb = 1
	X = aw + bb
	if au&3 != X {
		aw = X
		ax = ax - bb
		goto aB
	}
	bc = W - X
	ay = X + b
	goto m
p:
	aB = 0
	aC = c + -5
aC:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+G))) = uint8(cP)
	bm = 1
	ab = aB + bm
	if az&3 != ab {
		aB = ab
		aC = aC - bm
		goto aC
	}
	bn = aa - ab
	aD = ab + G
	goto q
t:
	aG = 0
	aH = c + -5
aD:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+J))) = uint8(cX)
	bx = 1
	af = aG + bx
	if aE&3 != af {
		aG = af
		aH = aH - bx
		goto aD
	}
	by = ae - af
	aI = af + J
	goto u
x:
	aL = 0
	aM = c + -5
aE:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+N))) = uint8(c5)
	bI = 1
	aj = aL + bI
	if aJ&3 != aj {
		aL = aj
		aM = aM - bI
		goto aE
	}
	bJ = ai - aj
	aN = aj + N
	goto y
ax:
	bQ = 1
	goto ay
D:
	dc = base.B2i32(uint32(q) < uint32(p))
	if uint32(q) < uint32(p) {
		goto aF
	}
	bS = q
aG:
	if uint32(q) < uint32(p) {
		goto aH
	}
	bT = aQ
aI:
	r = bS
	aR = bT
	s = 0
	al = -1
	goto G
aF:
	bS = p
	goto aG
aH:
	bT = ak
	goto aI
E:
	bU = 2
	goto F
H:
	df = base.B2i32(uint32(r) < uint32(s))
	if uint32(r) < uint32(s) {
		goto aJ
	}
	bV = r
aK:
	if uint32(r) < uint32(s) {
		goto aL
	}
	bW = aR
aM:
	t = bV
	aS = bW
	u = 0
	am = -1
	goto K
aJ:
	bV = s
	goto aK
aL:
	bW = al
	goto aM
I:
	bX = 3
	goto J
L:
	di = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aN
	}
	bY = t
aO:
	if uint32(t) < uint32(u) {
		goto aP
	}
	bZ = aS
aQ:
	v = bY
	aT = bZ
	w = 0
	an = -1
	goto O
aN:
	bY = u
	goto aO
aP:
	bZ = am
	goto aQ
M:
	b0 = 4
	goto N
P:
	dl = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aR
	}
	b1 = v
aS:
	if uint32(v) < uint32(w) {
		goto aT
	}
	b2 = aT
aU:
	x = b1
	aU = b2
	y = 0
	ao = -1
	goto S
aR:
	b1 = w
	goto aS
aT:
	b2 = an
	goto aU
Q:
	b3 = 5
	goto R
T:
	do = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto aV
	}
	b4 = x
aW:
	if uint32(x) < uint32(y) {
		goto aX
	}
	b5 = aU
aY:
	z = b4
	aV = b5
	A = 0
	ap = -1
	goto W
aV:
	b4 = y
	goto aW
aX:
	b5 = ao
	goto aY
U:
	b6 = 6
	goto V
X:
	dr = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto aZ
	}
	b7 = z
a0:
	if uint32(z) < uint32(A) {
		goto a1
	}
	b8 = aV
a2:
	P = b7
	ca = b8
	Q = 0
	cb = -1
	goto aa
aZ:
	b7 = A
	goto a0
a1:
	b8 = ap
	goto a2
Y:
	b9 = 7
	goto Z
ab:
	cc = cb
	goto ac
ad:
	aW = Q
	goto ae
af:
	aq = -1
	goto ag
ai:
	dt = 14906
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dt)
	as = e + 2
	a4 = cd - 1
	goto i
aj:
	cf = aY | 48
	goto ak
al:
	ch = cg | 48
	goto am
an:
	R = 2
	S = d + 1
	goto a
ao:
	ci = aZ | 48
	goto ap
aq:
	R = 3
	S = d + 2
	goto a
ar:
	cl = ck | 48
	goto as
at:
	a0 = d
	a1 = R
	co = cn
a3:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(a1+(c+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dv)
	a2 = 1
	cp = a0 + a2
	cq = a1 - a2
	cr = co - a2
	if cr != 0 {
		a0 = cp
		a1 = cq
		co = cr
		goto a3
	}
	a3 = cp
	cs = cq
	goto au
B:
	base.MemoryCopy(m, l0, b, a6)
	goto C
}
func Fn27606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int64 {
	a := m.M
	var af, aG, ag, f7, cv, f8, b, f9, cw, cx, aH, ga, cy, gb, gc, gd int32
	var Y, ge, cz, cA, cB, gf, aI, cC, gg, cD, cE, cF, gh, aJ, gi, gj int32
	var cG, cH, cI, gk, aK, gl, gm, cJ, cK, cL, gn, aL, gp, cM, cN, cO int32
	var gq, aM, gr, gs, cP, cQ, cR, gt, aN, gu, gv, cS, cT, gw, aO, gx int32
	var cU, cV, gy, aP, gz, cW, cX, gA, aQ, gB, cY, cZ, c0, gC, aR, aS int32
	var gD, c1, c2, c3, gE, aT, ah, aU, gF, c4, c5, c6, gG, aV, gH, c7 int32
	var c8, c9, gI, aW, gJ, da, db, dc, gK, aX, gL, gM, dd, de, gN, aY int32
	var gO, df, dg, gP, aZ, ai, gQ, gR, gS, dh, di, dj, dk, gT, dl, gU int32
	var gV, gW, dm, gX, d, w, gY, gZ, g0, g1, g2, a0, dn, a1, g3, I int32
	var aj, h, ak, l, do, J, a2, g4, a3, a4, al, g5, g6, dp, g7, K int32
	var x, y, dq, dr, ds, r, s, z, dt, du, dv, dw, dx, dy, dz, A int32
	var dA, dB, g8, g9, am, a5, ha, hb, hc, dC, hd, he, hf, hg, B, hh int32
	var hi, hj, hk, a6, dD, a7, hl, L, an, i, ao, n, dE, N, a8, hm int32
	var a9, ba, ap, hn, ho, dF, hp, O, C, D, dG, dH, dI, t, u, E int32
	var dJ, dK, dL, dM, dN, dO, dP, F, dQ, dR, hq, hr, j, dS, hs, aq int32
	var ht, bb, dT, hu, P, hv, hw, hx, hy, dU, o, hz, bc, hA, dV, hB int32
	var bd, be, dW, dX, dY, dZ, ar, as, at, bf, Q, hC, hD, hE, k, d0 int32
	var hF, au, hG, bg, d1, hH, R, hI, hJ, hK, hL, d2, p, hM, bh, hN int32
	var d3, hO, bi, bj, d4, d5, d6, d7, av, aw, ax, bk, S, hP, hQ, hR int32
	var d8, bl, d9, ea, eb, T, Z, hS, hT, bm, ec, ed, ee, hU, U, bn int32
	var bo, ef, eg, G, eh, hV, ay, c, hW, hX, ei, ej, bp, hY, hZ, ek int32
	var h0, h1, el, h2, h3, em, en, h4, bq, h5, eo, h6, h7, h8, h9, ep int32
	var eq, ia, br, er, ib, ic, id, ie, es, ig, ih, et, ii, ij, eu, ik int32
	var il, im, in, bs, io, ip, bt, iq, ir, is, it, iu, iv, iw, ix, e int32
	var iy, iz, ev, iA, ew, iB, ex, bu, iC, ey, ez, iD, az, iE, iF, eA int32
	var iG, iH, eB, iI, eC, eD, iJ, bv, iK, eE, eF, iL, bw, iM, iN, iO int32
	var iP, iQ, eG, eH, eI, iR, aa, iS, bx, eJ, eK, V, ab, iT, iU, by int32
	var eL, eM, eN, iV, W, eO, bz, bA, eP, eQ, H, eR, iW, aA, f, eS int32
	var iX, eT, eU, eV, iY, bB, eW, iZ, i0, eX, i1, eY, eZ, bC, i2, e0 int32
	var i3, i4, i5, e1, e2, e3, i6, bD, e4, e5, i7, i8, i9, ja, jb, jc int32
	var jd, e6, e7, e8, je, bE, jf, jg, v, bF, e9, q, ac, aB, aC, ad int32
	var jh, bG, ae, aD, fa int32
	var ji, jj, fb, bH, bI, jk, fc, X, bJ, fd, jl, bK, fe, jm, bL, ff int64
	var jn, bM, fg, jo, bN, fh, jp, bO, fi, jq, bP, fj, jr, bQ, fk, js int64
	var bR, fl, jt, bS, fm, ju, bT, fn, jv, bU, fo, jw, bV, fp, jx, bW int64
	var fq, jy, bX, fr, jz, bY, fs, jA, ft, fu, fv, jB, jC, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, jD, jE, jF, aE, jG, bZ, fH, jH int64
	var jI, b0, fI, b1, jJ, jK, b2, fJ, jL, jM, b3, jN, b4, fK, jO, jP int64
	var b5, b6, fL, jQ, jR, jS, fM, fN, jT, b7, fO, jU, fP, jV, jW, b8 int64
	var fQ, jX, jY, b9, jZ, ca, fR, j0, j1, cb, j2, cc, fS, j3, j4, cd int64
	var fT, aF, ce, fU, j5, fV, cf, j6, cg, fW, j7, ch, fX, j8, j9, ci int64
	var cj, fY, ka, kb, ck, cl, fZ, kc, cm, f0, kd, cn, co, f1, f2, f3 int64
	var ke, cp, cq, f4, kf, cr, cs, kg, f5, ct, kh, cu, f6, ki, g int64
	_, _, _, _ = g4, hm, hv, hI
	af = m.G0
	aG = af + -64
	m.G0 = aG
	if l3 != 0 {
		goto bb
	}
	ag = 46
bc:
	if l2 != 0 {
		goto bd
	}
	cv = Fn27584(m, l1, base.I64_extend_i32_u(ag), af+-48, l6)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto b
	}
	if cv == 0 {
		goto j
	}
	b = cv
be:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f9 != 1 {
		goto z
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bI = bH + 4
	if uint64(bI) < uint64(bH) {
		goto z
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bI) <= uint64(jk) {
		goto bf
	}
z:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cw)
	aH = cw
A:
	ga = *(*int32)(unsafe.Add(a, uint32(aH)))
	if l3 != 0 {
		goto bg
	}
	cy = 9357300
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(cy)))
	if ga != gb {
		goto bi
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(l0))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = X
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Y
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -2118778880
	if l3 != 0 {
		goto bj
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ge != 1 {
		goto B
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bJ) {
		goto B
	}
	fd = bJ + 2
	jl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fd) <= uint64(jl) {
		goto bk
	}
B:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cz)
	aI = cz
C:
	cC = aI & 65535
bl:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(cC)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gg != 1 {
		goto D
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bK) {
		goto D
	}
	fe = bK + 2
	jm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fe) <= uint64(jm) {
		goto bm
	}
D:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cD)
	aJ = cD
E:
	gi = aJ & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(gi)
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gj != 1 {
		goto F
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bL) {
		goto F
	}
	ff = bL + 2
	jn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ff) <= uint64(jn) {
		goto bn
	}
F:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cG)
	aK = cG
G:
	gl = aK & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(gl)
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gm != 1 {
		goto H
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bM) {
		goto H
	}
	fg = bM + 2
	jo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fg) <= uint64(jo) {
		goto bo
	}
H:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cJ)
	aL = cJ
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL & 65535
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gp != 1 {
		goto J
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bN) {
		goto J
	}
	fh = bN + 2
	jp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fh) <= uint64(jp) {
		goto bp
	}
J:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cM)
	aM = cM
K:
	gr = aM & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(gr)
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gs != 1 {
		goto L
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bO) {
		goto L
	}
	fi = bO + 2
	jq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fi) <= uint64(jq) {
		goto bq
	}
L:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cP)
	aN = cP
M:
	gu = aN & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(gu)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gv != 1 {
		goto N
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bP) {
		goto N
	}
	fj = bP + 4
	jr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fj) <= uint64(jr) {
		goto br
	}
N:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cS)
	aO = cS
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aO
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gx != 1 {
		goto P
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bQ) {
		goto P
	}
	fk = bQ + 4
	js = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fk) <= uint64(js) {
		goto bs
	}
P:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cU)
	aP = cU
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_u(aP)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gz != 1 {
		goto R
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bR) {
		goto R
	}
	fl = bR + 4
	jt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fl) <= uint64(jt) {
		goto bt
	}
R:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cW)
	aQ = cW
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(aQ)
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gB != 1 {
		goto T
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bS) {
		goto T
	}
	fm = bS + 2
	ju = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fm) <= uint64(ju) {
		goto bu
	}
T:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cY)
	aR = cY
U:
	aS = aR & 65535
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gD != 1 {
		goto V
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bT) {
		goto V
	}
	fn = bT + 2
	jv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fn) <= uint64(jv) {
		goto bv
	}
V:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c1)
	aT = c1
W:
	ah = aT & 65535
	if l3 != 0 {
		goto bw
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gF != 1 {
		goto X
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bU) {
		goto X
	}
	fo = bU + 2
	jw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fo) <= uint64(jw) {
		goto bx
	}
X:
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c4)
	aV = c4
Y:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gH != 1 {
		goto Z
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bV) {
		goto Z
	}
	fp = bV + 2
	jx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fp) <= uint64(jx) {
		goto by
	}
Z:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c7)
	aW = c7
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aW & 65535
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gJ != 1 {
		goto ab
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bW) {
		goto ab
	}
	fq = bW + 2
	jy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fq) <= uint64(jy) {
		goto bz
	}
ab:
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(da)
	aX = da
ac:
	gL = aX & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(gL)
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gM != 1 {
		goto ad
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bX) {
		goto ad
	}
	fr = bX + 4
	jz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fr) <= uint64(jz) {
		goto bA
	}
ad:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dd)
	aY = dd
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aY
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gO != 1 {
		goto af
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bY) {
		goto af
	}
	fs = bY + 4
	jA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fs) <= uint64(jA) {
		goto bB
	}
af:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(df)
	aZ = df
ag:
	ai = aV & 65535
	ft = base.I64_extend_i32_u(aZ)
bC:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ft
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gQ == 0 {
		goto bD
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dh
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	dj = 1
	if di&64 != 0 {
		goto bE
	}
	dk = dj
bF:
	gT = (dh - di&dj) & dk
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(gT)
	dl = ah + aS + ai
	fv = base.I64_extend_i32_u(dl)
	if l2 != 0 {
		goto bG
	}
	if b != 0 {
		goto bH
	}
bI:
	dm = Fn27584(m, l1, fv, 0, l6)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto b
	}
	if dm == 0 {
		goto j
	}
	d = dm
bJ:
	if aS == 0 {
		goto o
	}
	w = Fn27657(m, d, l1, aS, 1, l6)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	if w == 0 {
		goto bK
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if g2&8 == 0 {
		goto o
	}
	a0 = 0
	if w == a0 {
		goto bL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dn == 0 {
		goto bM
	}
	dA = dn
bN:
	dB = dA
bO:
	if dB != 5 {
		goto o
	}
	if l6 != 0 {
		goto bP
	}
bQ:
	fy = -1
	if l2 != 0 {
		g = fy
		goto a
	}
	if d != 0 {
		goto bR
	}
bS:
	g = fy
a:
	m.G0 = aG - -64
	return g
bb:
	ag = 30
	goto bc
p:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if iq == 0 {
		goto bT
	}
	if l2 == 0 {
		goto bU
	}
bV:
	if l3 == 0 {
		goto q
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if iv&8 == 0 {
		goto q
	}
	aF = -1
	iw = Fn27720(m, l1, l4, 1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto b
	}
	if iw != 0 {
		g = aF
		goto a
	}
	e = Fn27584(m, l1, 24, af+-48, l6)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto b
	}
	if e == 0 {
		g = aF
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iz != 1 {
		goto ah
	}
	ce = *(*int64)(unsafe.Add(a, uint32(e)+16))
	fU = ce + 4
	if uint64(fU) < uint64(ce) {
		goto ah
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fU) <= uint64(j5) {
		goto bW
	}
ah:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ev)
	ew = ev
bX:
	iB = *(*int32)(unsafe.Add(a, uint32(ew)))
	if iB == 134695760 {
		goto bY
	}
bZ:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iC != 1 {
		goto ai
	}
	cg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551611 < uint64(cg) {
		goto ai
	}
	fW = cg + 4
	j7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fW) <= uint64(j7) {
		goto b0
	}
ai:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ey)
	az = ey
aj:
	if bt != 0 {
		goto b1
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iI != 1 {
		goto ak
	}
	cl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551611 < uint64(cl) {
		goto ak
	}
	fZ = cl + 4
	kc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fZ) <= uint64(kc) {
		goto b2
	}
ak:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eC)
	bv = eC
al:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iK != 1 {
		goto am
	}
	cm = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551611 < uint64(cm) {
		goto am
	}
	f0 = cm + 4
	kd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(f0) <= uint64(kd) {
		goto b3
	}
am:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eE)
	bw = eE
an:
	cn = base.I64_extend_i32_u(bv)
	co = base.I64_extend_i32_u(bw)
b4:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iM == 0 {
		goto b5
	}
	if e != 0 {
		goto b6
	}
b7:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if az != eG {
		goto b8
	}
	eH = 0
b9:
	if eH != 0 {
		goto ao
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(d8)))
	if base.B2i32(f1 != 0)&base.B2i32(cn != f1) != 0 {
		goto ao
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if f2 == 0 {
		goto ap
	}
	if co == f2 {
		goto ap
	}
ao:
	eI = 21
	if l6 != 0 {
		goto ca
	}
cb:
	g = aF
	goto a
j:
	g = -1
	goto a
bd:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if f7 == 1 {
		goto cc
	}
	fb = 0
cd:
	if uint64(base.I64_extend_i32_u(ag)) <= uint64(fb) {
		b = l2
		goto be
	}
	if l6 != 0 {
		goto ce
	}
cf:
	g = -1
	goto a
cc:
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	fb = ji - jj
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 19
	goto cf
b:
	return 0
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cx != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
		aH = cx + base.I32_wrap_i64(bH)
		goto A
	}
	aH = 0
	goto A
bg:
	cy = 9357295
	goto bh
bi:
	if l6 != 0 {
		goto cg
	}
ch:
	fc = -1
	if l2 != 0 {
		g = fc
		goto a
	}
	if b != 0 {
		goto ci
	}
cj:
	g = fc
	goto a
cg:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 19
	goto ch
ci:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gc == 1 {
		goto ck
	}
cl:
	Fn28045(m, b)
	a = m.M
	goto cj
ck:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, gd)
	a = m.M
	goto cl
bj:
	cC = 0
	goto bl
bk:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cB == cA {
		aI = cA
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fd
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cB+base.I32_wrap_i64(bJ)))))
	aI = gf
	goto C
bm:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cF == cE {
		aJ = cE
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(cF+base.I32_wrap_i64(bK)))))
	aJ = gh
	goto E
bn:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cI == cH {
		aK = cH
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ff
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(cI+base.I32_wrap_i64(bL)))))
	aK = gk
	goto G
bo:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cL == cK {
		aL = cK
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fg
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(cL+base.I32_wrap_i64(bM)))))
	aL = gn
	goto I
bp:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cO == cN {
		aM = cN
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fh
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(cO+base.I32_wrap_i64(bN)))))
	aM = gq
	goto K
bq:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cR == cQ {
		aN = cQ
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fi
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(cR+base.I32_wrap_i64(bO)))))
	aN = gt
	goto M
br:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cT != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fj
		gw = *(*int32)(unsafe.Add(a, uint32(cT+base.I32_wrap_i64(bP))))
		aO = gw
		goto O
	}
	aO = 0
	goto O
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cV != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk
		gy = *(*int32)(unsafe.Add(a, uint32(cV+base.I32_wrap_i64(bQ))))
		aP = gy
		goto Q
	}
	aP = 0
	goto Q
bt:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cX != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fl
		gA = *(*int32)(unsafe.Add(a, uint32(cX+base.I32_wrap_i64(bR))))
		aQ = gA
		goto S
	}
	aQ = 0
	goto S
bu:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c0 == cZ {
		aR = cZ
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fm
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(c0+base.I32_wrap_i64(bS)))))
	aR = gC
	goto U
bv:
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c3 == c2 {
		aT = c2
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(c3+base.I32_wrap_i64(bT)))))
	aT = gE
	goto W
bw:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aU
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aU
	ai = 0
	ft = 0
	goto bC
bx:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c6 == c5 {
		aV = c5
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(c6+base.I32_wrap_i64(bU)))))
	aV = gG
	goto Y
by:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c9 == c8 {
		aW = c8
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c9+base.I32_wrap_i64(bV)))))
	aW = gI
	goto aa
bz:
	db = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dc == db {
		aX = db
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fq
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(dc+base.I32_wrap_i64(bW)))))
	aX = gK
	goto ac
bA:
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if de != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fr
		gN = *(*int32)(unsafe.Add(a, uint32(de+base.I32_wrap_i64(bX))))
		aY = gN
		goto ae
	}
	aY = 0
	goto ae
bB:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dg != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fs
		gP = *(*int32)(unsafe.Add(a, uint32(dg+base.I32_wrap_i64(bY))))
		aZ = gP
		goto ag
	}
	aZ = 0
	goto ag
bD:
	if l6 != 0 {
		goto cm
	}
cn:
	fu = -1
	if l2 != 0 {
		g = fu
		goto a
	}
	if b != 0 {
		goto co
	}
cp:
	g = fu
	goto a
cm:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 20
	goto cn
co:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gR == 1 {
		goto cq
	}
cr:
	Fn28045(m, b)
	a = m.M
	goto cp
cq:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, gS)
	a = m.M
	goto cr
bE:
	dk = -1
	goto bF
bG:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gU == 1 {
		goto cs
	}
	fw = 0
ct:
	if uint64(fv) <= uint64(fw) {
		d = b
		goto bJ
	}
	if l6 != 0 {
		goto cu
	}
cv:
	g = -1
	goto a
cs:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fw = jB - jC
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto cv
bH:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gV == 1 {
		goto cw
	}
cx:
	Fn28045(m, b)
	a = m.M
	goto bI
cw:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, gW)
	a = m.M
	goto cx
o:
	am = l0 + 52
	if ah == 0 {
		goto aq
	}
	a5 = Fn27656(m, d, l1, ah, 0, l6)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto b
	}
	if a5 == 0 {
		goto cy
	}
	if l3 != 0 {
		goto cz
	}
	dC = 512
cA:
	hd = Fn27628(m, a5, ah, dC, am, l6)
	a = m.M
	Fn28045(m, a5)
	a = m.M
	if hd == 0 {
		goto cB
	}
	if l3 == 0 {
		goto aq
	}
	hg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(hg)
aq:
	if ai == 0 {
		goto r
	}
	B = Fn27657(m, d, l1, ai, 0, l6)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = B
	if B == 0 {
		goto cC
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if hk&8 == 0 {
		goto r
	}
	a6 = 0
	if B == a6 {
		goto cD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dD == 0 {
		goto cE
	}
	dQ = dD
cF:
	dR = dQ
cG:
	if dR != 5 {
		goto r
	}
	if l6 != 0 {
		goto cH
	}
cI:
	fC = -1
	if l2 != 0 {
		g = fC
		goto a
	}
	if d != 0 {
		goto cJ
	}
cK:
	g = fC
	goto a
bK:
	gZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if gZ == 17 {
		goto cL
	}
cM:
	fx = -1
	if l2 != 0 {
		g = fx
		goto a
	}
	if d != 0 {
		goto cN
	}
cO:
	g = fx
	goto a
cL:
	if l6 != 0 {
		goto cP
	}
cQ:
	goto cM
cP:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto cQ
cN:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g0 == 1 {
		goto cR
	}
cS:
	Fn28045(m, d)
	a = m.M
	goto cO
cR:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, g1)
	a = m.M
	goto cS
bL:
	dB = 1
	goto bO
bM:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if a1 == 0 {
		goto cT
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(w)))
	I = 0
	aj = 1
	h = a0
cU:
	ak = I + g3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 0 <= base.I32_extend8_s(l) {
		goto cV
	}
	J = 1
	a2 = 0
	g4 = base.B2i32(l&224 == 192)
	if l&224 == 192 {
		a3 = a2
		a4 = J
		goto ar
	}
	if l&240 == 224 {
		goto cW
	}
	if l&248 != 240 {
		goto cX
	}
	a3 = a2
	a4 = 3
ar:
	al = a4 + I
	if uint32(a1) <= uint32(al) {
		goto cY
	}
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(ak)+1)))
	if -64 <= g5 {
		goto cZ
	}
	if l&224 == 192 {
		goto c0
	}
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(ak)+2)))
	if -65 < g6 {
		goto c1
	}
	if a3 != 0 {
		goto c2
	}
	dp = 0
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(ak)+3)))
	if -64 <= g7 {
		r = dp
		s = h
		z = J
		goto d
	}
	K = al
	x = dp
	y = h
e:
	dq = K + 1
	if uint32(dq) < uint32(a1) {
		I = dq
		aj = x
		h = y
		goto cU
	}
	dr = x
	ds = y
c3:
	r = dr
	s = ds
	z = 0
d:
	switch int32(2) {
	case 0:
		goto c4
	case 1:
		goto c5
	case 2, 3:
		goto c6
	default:
		A = 4
	case 5:
		goto c7
	}
f:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = A
	dA = A
	goto bN
cT:
	dr = 1
	ds = a0
	goto c3
cV:
	if 31 < uint32(l) {
		K = I
		x = aj
		y = h
		goto e
	}
	if int32(1)<<(uint(l)%32)&9728 != 0 {
		goto c8
	}
	do = 0
c9:
	if do != 0 {
		K = I
		x = aj
		y = h
		goto e
	}
	K = I
	x = aj
	y = 1
	goto e
c8:
	do = base.B2i32(uint32(l) <= 13)
	goto c9
cW:
	a3 = 1
	a4 = 2
	goto ar
cX:
	r = a2
	s = h
	z = J
	goto d
cY:
	r = 0
	s = h
	z = J
	goto d
cZ:
	r = 0
	s = h
	z = J
	goto d
c0:
	K = al
	x = 0
	y = h
	goto e
c1:
	r = 0
	s = h
	z = J
	goto d
c2:
	K = al
	x = 0
	y = h
	goto e
c7:
	A = 5
	goto f
c4:
	dw = 1
	if (r^-1|s)&dw == 0 {
		A = dw
		goto f
	}
	dx = 4
	if r&s != 0 {
		goto da
	}
	dy = 3
db:
	if z != 0 {
		goto dc
	}
	dz = dy
dd:
	A = dz
	goto f
c5:
	if s != 0 {
		goto de
	}
	du = 1
df:
	if r != 0 {
		goto dg
	}
	dv = 5
dh:
	A = dv
	goto f
c6:
	if z != 0 {
		goto di
	}
	dt = 2
dj:
	A = dt
	goto f
di:
	dt = 5
	goto dj
de:
	du = 5
	goto df
dg:
	dv = du
	goto dh
da:
	dy = dx
	goto db
dc:
	dz = dx
	goto dd
bP:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto bQ
bR:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g8 == 1 {
		goto dk
	}
dl:
	Fn28045(m, d)
	a = m.M
	goto bS
dk:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, g9)
	a = m.M
	goto dl
cy:
	fz = -1
	if l2 != 0 {
		g = fz
		goto a
	}
	if d != 0 {
		goto dm
	}
dn:
	g = fz
	goto a
dm:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hb == 1 {
		goto do
	}
dp:
	Fn28045(m, d)
	a = m.M
	goto dn
do:
	hc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, hc)
	a = m.M
	goto dp
cz:
	dC = 256
	goto cA
cB:
	fA = -1
	if l2 != 0 {
		g = fA
		goto a
	}
	if d != 0 {
		goto dq
	}
dr:
	g = fA
	goto a
dq:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if he == 1 {
		goto ds
	}
dt:
	Fn28045(m, d)
	a = m.M
	goto dr
ds:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, hf)
	a = m.M
	goto dt
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dS = 0
	hs = m.G0
	aq = hs - 16
	m.G0 = aq
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bb = Fn27626(m, ht, aq+14, 28789, 768, dS)
	a = m.M
	if bb == dS {
		goto du
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+14)))
	if uint32(dT) < 5 {
		goto dv
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if hu != 1 {
		goto dw
	}
	P = Fn27583(m, bb, base.I64_extend_i32_u(dT)&65535)
	a = m.M
	if P == 0 {
		goto dx
	}
	hv = Fn27580(m, P)
	a = m.M
	hw = Fn27578(m, P)
	a = m.M
	hx = Fn27735(m, j)
	a = m.M
	if hw != hx {
		goto dy
	}
	fD = Fn27581(m, P)
	a = m.M
	hy = Fn27576(m, P, fD&65535)
	a = m.M
	dU = 0
	o = Fn27740(m, hy, base.I32_wrap_i64(fD)&65535, 2048, dU)
	a = m.M
	if o == dU {
		goto dz
	}
	if l5 == 0 {
		as = o
		at = j
		goto s
	}
	hz = Fn27736(m, j, o)
	a = m.M
	if hz != 0 {
		as = o
		at = j
		goto s
	}
	bc = 1
	hA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hA == bc {
		ar = bc
		goto t
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if dV == 0 {
		ar = bc
		goto t
	}
	hB = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = hB
	be = dV - 1
dA:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	dX = 0
	dY = base.B2i32(dX <= dW)
	if dW < dX {
		ar = dY
		goto t
	}
	dZ = 1
	if be != 0 {
		bd = bd + dZ
		be = be - dZ
		goto dA
	}
	ar = dY
t:
	if ar == 0 {
		as = o
		at = j
		goto s
	}
	as = 0
	at = o
s:
	Fn27737(m, at)
	a = m.M
	bf = as
as:
	Fn27574(m, P)
	a = m.M
	Q = bf
k:
	m.G0 = aq + 16
	if Q != 0 {
		goto at
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if hC == 0 {
		goto at
	}
	if l6 != 0 {
		goto dB
	}
dC:
	fE = -1
	if l2 != 0 {
		g = fE
		goto a
	}
	if d != 0 {
		goto dD
	}
dE:
	g = fE
	goto a
cC:
	fB = -1
	if l2 != 0 {
		g = fB
		goto a
	}
	if d != 0 {
		goto dF
	}
dG:
	g = fB
	goto a
dF:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hi == 1 {
		goto dH
	}
dI:
	Fn28045(m, d)
	a = m.M
	goto dG
dH:
	hj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, hj)
	a = m.M
	goto dI
cD:
	dR = 1
	goto cG
cE:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if a7 == 0 {
		goto dJ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(B)))
	L = 0
	an = 1
	i = a6
dK:
	ao = L + hl
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 0 <= base.I32_extend8_s(n) {
		goto dL
	}
	N = 1
	a8 = 0
	hm = base.B2i32(n&224 == 192)
	if n&224 == 192 {
		a9 = a8
		ba = N
		goto au
	}
	if n&240 == 224 {
		goto dM
	}
	if n&248 != 240 {
		goto dN
	}
	a9 = a8
	ba = 3
au:
	ap = ba + L
	if uint32(a7) <= uint32(ap) {
		goto dO
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(ao)+1)))
	if -64 <= hn {
		goto dP
	}
	if n&224 == 192 {
		goto dQ
	}
	ho = int32(*(*int8)(unsafe.Add(a, uint32(ao)+2)))
	if -65 < ho {
		goto dR
	}
	if a9 != 0 {
		goto dS
	}
	dF = 0
	hp = int32(*(*int8)(unsafe.Add(a, uint32(ao)+3)))
	if -64 <= hp {
		t = dF
		u = i
		E = N
		goto g
	}
	O = ap
	C = dF
	D = i
h:
	dG = O + 1
	if uint32(dG) < uint32(a7) {
		L = dG
		an = C
		i = D
		goto dK
	}
	dH = C
	dI = D
dT:
	t = dH
	u = dI
	E = 0
g:
	switch int32(2) {
	case 0:
		goto dU
	case 1:
		goto dV
	case 2, 3:
		goto dW
	default:
		F = 4
	case 5:
		goto dX
	}
i:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = F
	dQ = F
	goto cF
dJ:
	dH = 1
	dI = a6
	goto dT
dL:
	if 31 < uint32(n) {
		O = L
		C = an
		D = i
		goto h
	}
	if int32(1)<<(uint(n)%32)&9728 != 0 {
		goto dY
	}
	dE = 0
dZ:
	if dE != 0 {
		O = L
		C = an
		D = i
		goto h
	}
	O = L
	C = an
	D = 1
	goto h
dY:
	dE = base.B2i32(uint32(n) <= 13)
	goto dZ
dM:
	a9 = 1
	ba = 2
	goto au
dN:
	t = a8
	u = i
	E = N
	goto g
dO:
	t = 0
	u = i
	E = N
	goto g
dP:
	t = 0
	u = i
	E = N
	goto g
dQ:
	O = ap
	C = 0
	D = i
	goto h
dR:
	t = 0
	u = i
	E = N
	goto g
dS:
	O = ap
	C = 0
	D = i
	goto h
dX:
	F = 5
	goto i
dU:
	dM = 1
	if (t^-1|u)&dM == 0 {
		F = dM
		goto i
	}
	dN = 4
	if t&u != 0 {
		goto d0
	}
	dO = 3
d1:
	if E != 0 {
		goto d2
	}
	dP = dO
d3:
	F = dP
	goto i
dV:
	if u != 0 {
		goto d4
	}
	dK = 1
d5:
	if t != 0 {
		goto d6
	}
	dL = 5
d7:
	F = dL
	goto i
dW:
	if E != 0 {
		goto d8
	}
	dJ = 2
d9:
	F = dJ
	goto i
d8:
	dJ = 5
	goto d9
d4:
	dK = 5
	goto d5
d6:
	dL = dK
	goto d7
d0:
	dO = dN
	goto d1
d2:
	dP = dN
	goto d3
cH:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto cI
cJ:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hq == 1 {
		goto ea
	}
eb:
	Fn28045(m, d)
	a = m.M
	goto cK
ea:
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, hr)
	a = m.M
	goto eb
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Q
	if l3 == 0 {
		goto ec
	}
ed:
	d8 = l0 + 32
	jD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if jD == 4294967295 {
		goto av
	}
	jE = *(*int64)(unsafe.Add(a, uint32(d8)))
	if jE == 4294967295 {
		goto av
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if jF != 4294967295 {
		bt = 0
		goto p
	}
av:
	bl = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(am)))
	ea = af + -50
	if l3 != 0 {
		goto ee
	}
	eb = 512
ef:
	if d9 != 0 {
		goto eg
	}
eh:
	ed = 0
	Fn27619(m, l6, 9, ed)
	a = m.M
	U = ed
aw:
	if U == 0 {
		bt = bl
		goto p
	}
	aE = int64(*(*uint16)(unsafe.Add(a, uint32(aG)+14)))
	bn = 0
	if 4294967295 < uint64(aE) {
		ay = bn
		goto u
	}
	if U == 0 {
		goto ei
	}
	eg = Fn28044(m, 24)
	a = m.M
	if eg == 0 {
		ay = bn
		goto u
	}
	G = eg
	eh = U
ej:
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = eh
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(hV)
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(base.B2i32(U == 0))
	ay = G
u:
	c = ay
ek:
	if c == 0 {
		goto el
	}
	jG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if jG == 4294967295 {
		goto em
	}
	if l3 == 0 {
		goto ax
	}
	ej = 0
	fI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	b1 = fI + 8
	if uint64(b1) < uint64(fI) {
		bp = ej
		goto ay
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(jJ) < uint64(b1) {
		bp = ej
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b1
	bp = 1
ay:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bp)
ax:
	jK = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if jK == 4294967295 {
		goto en
	}
eo:
	if l3 != 0 {
		goto az
	}
	jN = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if jN == 4294967295 {
		goto ep
	}
eq:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h2 != 65535 {
		goto az
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h3 != 1 {
		goto aA
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(b6) {
		goto aA
	}
	fL = b6 + 4
	jQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fL) <= uint64(jQ) {
		goto er
	}
aA:
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(em)
	bq = em
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bq
az:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h5 == 1 {
		goto es
	}
	eo = 0
et:
	if eo != 0 {
		goto aC
	}
	fM = aE - 24
	if 4 < uint64(fM) {
		goto l
	}
	switch base.I32_wrap_i64(fM) - 1 {
	case 0, 1, 2:
		goto l
	case 3:
		goto eu
	default:
		er = 0
	}
ev:
	fP = 0
	jV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(jV) < uint64(fP) {
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fP
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ic)
ex:
	jW = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if id != 1 {
		goto aD
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(b8) {
		goto aD
	}
	fQ = b8 + 8
	jX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fQ) <= uint64(jX) {
		goto ey
	}
aD:
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ie)
	b9 = 0
aE:
	if jW != b9 {
		goto l
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ig != 1 {
		goto aF
	}
	ca = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(ca) {
		goto aF
	}
	fR = ca + 8
	j0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fR) <= uint64(j0) {
		goto ez
	}
aF:
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ih)
	cb = 0
aG:
	if jZ != cb {
		goto l
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ii != 1 {
		goto aH
	}
	cc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(cc) {
		goto aH
	}
	fS = cc + 8
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fS) <= uint64(j3) {
		goto eA
	}
aH:
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ij)
	cd = 0
aI:
	if (base.B2i32(j2 != cd)|er)&1 == 0 {
		goto aC
	}
l:
	if l6 != 0 {
		goto eB
	}
eC:
	if c != 0 {
		goto eD
	}
eE:
	bs = 0
aJ:
	if bs != 0 {
		bt = bl
		goto p
	}
	if l2 != 0 {
		goto j
	}
	if d != 0 {
		goto eF
	}
eG:
	goto j
du:
	Q = j
	goto k
dv:
	Q = j
	goto k
dw:
	Q = j
	goto k
dx:
	Q = j
	goto k
dy:
	bf = j
	goto as
dz:
	bf = j
	goto as
dB:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 23
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto dC
dD:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hD == 1 {
		goto eH
	}
eI:
	Fn28045(m, d)
	a = m.M
	goto dE
eH:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, hE)
	a = m.M
	goto eI
ec:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d0 = 0
	hF = m.G0
	au = hF - 16
	m.G0 = au
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bg = Fn27626(m, hG, au+14, 25461, 768, d0)
	a = m.M
	if bg == d0 {
		goto eJ
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(au)+14)))
	if uint32(d1) < 5 {
		goto eK
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if hH != 1 {
		goto eL
	}
	R = Fn27583(m, bg, base.I64_extend_i32_u(d1)&65535)
	a = m.M
	if R == 0 {
		goto eM
	}
	hI = Fn27580(m, R)
	a = m.M
	hJ = Fn27578(m, R)
	a = m.M
	hK = Fn27735(m, k)
	a = m.M
	if hJ != hK {
		goto eN
	}
	fF = Fn27581(m, R)
	a = m.M
	hL = Fn27576(m, R, fF&65535)
	a = m.M
	d2 = 0
	p = Fn27740(m, hL, base.I32_wrap_i64(fF)&65535, 2048, d2)
	a = m.M
	if p == d2 {
		goto eO
	}
	if l5 == 0 {
		aw = p
		ax = k
		goto v
	}
	hM = Fn27736(m, k, p)
	a = m.M
	if hM != 0 {
		aw = p
		ax = k
		goto v
	}
	bh = 1
	hN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hN == bh {
		av = bh
		goto w
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if d3 == 0 {
		av = bh
		goto w
	}
	hO = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = hO
	bj = d3 - 1
eP:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	d5 = 0
	d6 = base.B2i32(d5 <= d4)
	if d4 < d5 {
		av = d6
		goto w
	}
	d7 = 1
	if bj != 0 {
		bi = bi + d7
		bj = bj - d7
		goto eP
	}
	av = d6
w:
	if av == 0 {
		aw = p
		ax = k
		goto v
	}
	aw = 0
	ax = p
v:
	Fn27737(m, ax)
	a = m.M
	bk = aw
aK:
	Fn27574(m, R)
	a = m.M
	S = bk
m:
	m.G0 = au + 16
	if S != 0 {
		goto aL
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if hP == 0 {
		goto aL
	}
	if l6 != 0 {
		goto eQ
	}
eR:
	fG = -1
	if l2 != 0 {
		g = fG
		goto a
	}
	if d != 0 {
		goto eS
	}
eT:
	g = fG
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = S
	goto ed
eJ:
	S = k
	goto m
eK:
	S = k
	goto m
eL:
	S = k
	goto m
eM:
	S = k
	goto m
eN:
	bk = k
	goto aK
eO:
	bk = k
	goto aK
eQ:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto eR
eS:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hQ == 1 {
		goto eU
	}
eV:
	Fn28045(m, d)
	a = m.M
	goto eT
eU:
	hR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, hR)
	a = m.M
	goto eV
ee:
	eb = 256
	goto ef
eW:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(T)+10)))
	if ea != 0 {
		goto eX
	}
eY:
	if ee&65535 == 0 {
		goto eZ
	}
	hU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = hU
	goto aw
eg:
	T = d9
	Z = 0
e0:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(T)+8)))
	if hS != bl {
		bm = Z
		goto aM
	}
	hT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eb&768&hT == 0 {
		bm = Z
		goto aM
	}
	if 0 <= Z {
		goto eW
	}
	bm = Z + 1
aM:
	ec = *(*int32)(unsafe.Add(a, uint32(T)))
	if ec != 0 {
		T = ec
		Z = bm
		goto e0
	}
	goto eh
eX:
	*(*uint16)(unsafe.Add(a, uint32(ea))) = uint16(ee)
	goto eY
eZ:
	U = 24458080
	goto aw
ei:
	bo = Fn28044(m, base.I32_wrap_i64(aE))
	a = m.M
	if bo == 0 {
		ay = bn
		goto u
	}
	ef = Fn28044(m, 24)
	a = m.M
	if ef != 0 {
		G = ef
		eh = bo
		goto ej
	}
	Fn28045(m, bo)
	a = m.M
	c = 0
	goto ek
el:
	if l6 != 0 {
		goto e1
	}
e2:
	bs = 0
	goto aJ
e1:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 14
	goto e2
em:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hW != 1 {
		goto aN
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bZ) {
		goto aN
	}
	fH = bZ + 8
	jH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fH) <= uint64(jH) {
		goto e3
	}
aN:
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hX)
	b0 = 0
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b0
	goto ax
e3:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ei != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fH
		jI = *(*int64)(unsafe.Add(a, uint32(ei+base.I32_wrap_i64(bZ))))
		b0 = jI
		goto aO
	}
	b0 = 0
	goto aO
en:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hY != 1 {
		goto aP
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(b2) {
		goto aP
	}
	fJ = b2 + 8
	jL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fJ) <= uint64(jL) {
		goto e4
	}
aP:
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hZ)
	b3 = 0
aQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	goto eo
e4:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ek != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fJ
		jM = *(*int64)(unsafe.Add(a, uint32(ek+base.I32_wrap_i64(b2))))
		b3 = jM
		goto aQ
	}
	b3 = 0
	goto aQ
ep:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h0 != 1 {
		goto aR
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(b4) {
		goto aR
	}
	fK = b4 + 8
	jO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fK) <= uint64(jO) {
		goto e5
	}
aR:
	h1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h1)
	b5 = 0
aS:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b5
	goto eq
e5:
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if el != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fK
		jP = *(*int64)(unsafe.Add(a, uint32(el+base.I32_wrap_i64(b4))))
		b5 = jP
		goto aS
	}
	b5 = 0
	goto aS
er:
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if en != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fL
		h4 = *(*int32)(unsafe.Add(a, uint32(en+base.I32_wrap_i64(b6))))
		bq = h4
		goto aB
	}
	bq = 0
	goto aB
aC:
	if c != 0 {
		goto e6
	}
e7:
	bs = 1
	goto aJ
es:
	jR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	jS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	eo = base.B2i32(jR == jS)
	goto et
eu:
	fN = 24
	jT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(jT) < uint64(fN) {
		goto e8
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fN
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h7)
e9:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h9 != 1 {
		goto aT
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(b7) {
		goto aT
	}
	fO = b7 + 4
	jU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fO) <= uint64(jU) {
		goto fa
	}
aT:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ep)
	br = ep
aU:
	er = base.B2i32(h8 != br)
	goto ev
e8:
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h6)
	goto e9
fa:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eq != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fO
		ia = *(*int32)(unsafe.Add(a, uint32(eq+base.I32_wrap_i64(b7))))
		br = ia
		goto aU
	}
	br = 0
	goto aU
ew:
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ib)
	goto ex
ey:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if es != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fQ
		jY = *(*int64)(unsafe.Add(a, uint32(es+base.I32_wrap_i64(b8))))
		b9 = jY
		goto aE
	}
	b9 = 0
	goto aE
ez:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if et != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fR
		j1 = *(*int64)(unsafe.Add(a, uint32(et+base.I32_wrap_i64(ca))))
		cb = j1
		goto aG
	}
	cb = 0
	goto aG
eA:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eu != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fS
		j4 = *(*int64)(unsafe.Add(a, uint32(eu+base.I32_wrap_i64(cc))))
		cd = j4
		goto aI
	}
	cd = 0
	goto aI
eB:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto eC
eD:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ik == 1 {
		goto fb
	}
fc:
	Fn28045(m, c)
	a = m.M
	goto eE
fb:
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn28045(m, il)
	a = m.M
	goto fc
e6:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if im == 1 {
		goto fd
	}
fe:
	Fn28045(m, c)
	a = m.M
	goto e7
fd:
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn28045(m, in)
	a = m.M
	goto fe
eF:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if io == 1 {
		goto ff
	}
fg:
	Fn28045(m, d)
	a = m.M
	goto eG
ff:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, ip)
	a = m.M
	goto fg
bT:
	if l6 != 0 {
		goto fh
	}
fi:
	fT = -1
	if l2 != 0 {
		g = fT
		goto a
	}
	if d != 0 {
		goto fj
	}
fk:
	g = fT
	goto a
fh:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 20
	goto fi
fj:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ir == 1 {
		goto fl
	}
fm:
	Fn28045(m, d)
	a = m.M
	goto fk
fl:
	is = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, is)
	a = m.M
	goto fm
bU:
	if d != 0 {
		goto fn
	}
fo:
	goto bV
fn:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if it == 1 {
		goto fp
	}
fq:
	Fn28045(m, d)
	a = m.M
	goto fo
fp:
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, iu)
	a = m.M
	goto fq
q:
	f3 = -1
	ke = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if ke < 0 {
		goto fr
	}
	iR = m.G0
	aa = iR - 16
	m.G0 = aa
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if iS != 99 {
		v = 1
		goto c
	}
	bx = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eK = aa + 14
	if eJ != 0 {
		goto fs
	}
ft:
	eM = 0
	Fn27619(m, bx, 9, eM)
	a = m.M
	W = eM
aV:
	if W != 0 {
		goto fu
	}
fv:
	if l6 != 0 {
		goto fw
	}
fx:
	v = bx
c:
	m.G0 = aa + 16
	if v == 0 {
		g = f3
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(am)))
	e9 = 0
	if bF == e9 {
		goto fy
	}
	q = bF
	ac = bF
	aB = e9
fz:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	if uint32(ad) <= 28788 {
		goto fA
	}
	if ad == 39169 {
		goto n
	}
	if ad == 28789 {
		goto n
	}
	ae = ac
	aD = q
x:
	if aC != 0 {
		q = aC
		ac = ae
		aB = aD
		goto fz
	}
	fa = ae
fB:
	*(*int32)(unsafe.Add(a, uint32(am))) = fa
	g = base.I64_extend_i32_u(ag + dl)
	goto a
bW:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = iA + base.I32_wrap_i64(ce)
	goto bX
bY:
	ex = 0
	fV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cf = fV + 4
	if uint64(cf) < uint64(fV) {
		bu = ex
		goto aW
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(j6) < uint64(cf) {
		bu = ex
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cf
	bu = 1
aW:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bu)
	goto bZ
b0:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ez != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fW
		iD = *(*int32)(unsafe.Add(a, uint32(ez+base.I32_wrap_i64(cg))))
		az = iD
		goto aj
	}
	az = 0
	goto aj
b1:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iE != 1 {
		goto aX
	}
	ch = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(ch) {
		goto aX
	}
	fX = ch + 8
	j8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fX) <= uint64(j8) {
		goto fC
	}
aX:
	iF = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iF)
	ci = 0
aY:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iG != 1 {
		goto aZ
	}
	cj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(cj) {
		goto aZ
	}
	fY = cj + 8
	ka = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fY) <= uint64(ka) {
		goto fD
	}
aZ:
	iH = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iH)
	ck = 0
a0:
	cn = ci
	co = ck
	goto b4
fC:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eA != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fX
		j9 = *(*int64)(unsafe.Add(a, uint32(eA+base.I32_wrap_i64(ch))))
		ci = j9
		goto aY
	}
	ci = 0
	goto aY
fD:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eB != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fY
		kb = *(*int64)(unsafe.Add(a, uint32(eB+base.I32_wrap_i64(cj))))
		ck = kb
		goto a0
	}
	ck = 0
	goto a0
b2:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eD != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fZ
		iJ = *(*int32)(unsafe.Add(a, uint32(eD+base.I32_wrap_i64(cl))))
		bv = iJ
		goto al
	}
	bv = 0
	goto al
b3:
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eF != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = f0
		iL = *(*int32)(unsafe.Add(a, uint32(eF+base.I32_wrap_i64(cm))))
		bw = iL
		goto an
	}
	bw = 0
	goto an
b5:
	if l6 != 0 {
		goto fE
	}
fF:
	if e != 0 {
		goto fG
	}
fH:
	g = aF
	goto a
fE:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 20
	goto fF
fG:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iN == 1 {
		goto fI
	}
fJ:
	Fn28045(m, e)
	a = m.M
	goto fH
fI:
	iO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn28045(m, iO)
	a = m.M
	goto fJ
b6:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iP == 1 {
		goto fK
	}
fL:
	Fn28045(m, e)
	a = m.M
	goto b7
fK:
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn28045(m, iQ)
	a = m.M
	goto fL
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = co
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az
	goto q
b8:
	eH = eG
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(l6))) = eI
	goto cb
fr:
	if l6 != 0 {
		goto fM
	}
fN:
	g = f3
	goto a
fM:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(l6))) = 4
	goto fN
fO:
	cp = base.I64_extend_i32_u(eO) & 65535
	bz = 0
	if 4294967295 < uint64(cp) {
		aA = bz
		goto y
	}
	if W == 0 {
		goto fP
	}
	eQ = Fn28044(m, 24)
	a = m.M
	if eQ == 0 {
		aA = bz
		goto y
	}
	H = eQ
	eR = W
fQ:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = eR
	iW = 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(iW)
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(base.B2i32(W == 0))
	aA = H
y:
	f = aA
fR:
	if f == 0 {
		goto fS
	}
	eS = 1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if iX != eS {
		goto a1
	}
	cq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551613 < uint64(cq) {
		goto a1
	}
	f4 = cq + 2
	kf = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(f4) <= uint64(kf) {
		goto fT
	}
a1:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eT)
	bB = eT
a2:
	switch bB&65535 - 1 {
	case 0:
		eX = eS
		goto a3
	case 1:
		goto fU
	default:
	}
	eW = 0
	if l6 != 0 {
		goto fV
	}
fW:
	if f != 0 {
		goto fX
	}
fY:
	v = eW
	goto c
fZ:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(V)+10)))
	if eK != 0 {
		goto f0
	}
f1:
	if eN&65535 == 0 {
		goto f2
	}
	iV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = iV
	goto aV
fs:
	V = eJ
	ab = 0
f3:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(V)+8)))
	if iT != 39169 {
		by = ab
		goto a4
	}
	iU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 768&iU == 0 {
		by = ab
		goto a4
	}
	if 0 <= ab {
		goto fZ
	}
	by = ab + 1
a4:
	eL = *(*int32)(unsafe.Add(a, uint32(V)))
	if eL != 0 {
		V = eL
		ab = by
		goto f3
	}
	goto ft
f0:
	*(*uint16)(unsafe.Add(a, uint32(eK))) = uint16(eN)
	goto f1
f2:
	W = 24458080
	goto aV
fu:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+14)))
	if 6 < uint32(eO) {
		goto fO
	}
	goto fv
fw:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto fx
fP:
	bA = Fn28044(m, base.I32_wrap_i64(cp))
	a = m.M
	if bA == 0 {
		aA = bz
		goto y
	}
	eP = Fn28044(m, 24)
	a = m.M
	if eP != 0 {
		H = eP
		eR = bA
		goto fQ
	}
	Fn28045(m, bA)
	a = m.M
	f = 0
	goto fR
fS:
	if l6 != 0 {
		goto f4
	}
f5:
	v = bx
	goto c
f4:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 20
	goto f5
a3:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i1 != 1 {
		goto a5
	}
	cr = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cs = cr + 2
	if uint64(cs) < uint64(cr) {
		goto a5
	}
	kg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(cs) <= uint64(kg) {
		goto f6
	}
a5:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eY)
	bC = eY
a6:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if i2 != 17729 {
		goto f7
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i5 != 1 {
		goto a7
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	ct = f5 + 1
	if ct == 0 {
		goto a7
	}
	kh = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(ct) <= uint64(kh) {
		goto f8
	}
a7:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e1)
	bD = e1
a8:
	e4 = bD&255 - 1
	if 3 <= uint32(e4&255) {
		goto f9
	}
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+14)))
	if i9 != 7 {
		goto ga
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(eX)
	jc = e4&255 + 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(jc)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if jd != 1 {
		goto a9
	}
	cu = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551613 < uint64(cu) {
		goto a9
	}
	f6 = cu + 2
	ki = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(f6) <= uint64(ki) {
		goto gb
	}
a9:
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e6)
	bE = e6
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bE & 65535
	if f != 0 {
		goto gc
	}
gd:
	v = 1
	goto c
fU:
	eX = 0
	goto a3
fT:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eV == eU {
		bB = eU
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = f4
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(eV+base.I32_wrap_i64(cq)))))
	bB = iY
	goto a2
fV:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(l6))) = 24
	goto fW
fX:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if iZ == 1 {
		goto ge
	}
gf:
	Fn28045(m, f)
	a = m.M
	goto fY
ge:
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn28045(m, i0)
	a = m.M
	goto gf
f6:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eZ != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = cs
		bC = eZ + base.I32_wrap_i64(cr)
		goto a6
	}
	bC = 0
	goto a6
f7:
	e0 = 0
	if l6 != 0 {
		goto gg
	}
gh:
	if f != 0 {
		goto gi
	}
gj:
	v = e0
	goto c
gg:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 24
	goto gh
gi:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if i3 == 1 {
		goto gk
	}
gl:
	Fn28045(m, f)
	a = m.M
	goto gj
gk:
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn28045(m, i4)
	a = m.M
	goto gl
f8:
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e3 == e2 {
		bD = e2
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ct
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+base.I32_wrap_i64(f5)))))
	bD = i6
	goto a8
f9:
	e5 = 0
	if l6 != 0 {
		goto gm
	}
gn:
	if f != 0 {
		goto gp
	}
gq:
	v = e5
	goto c
gm:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(l6))) = 24
	goto gn
gp:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if i7 == 1 {
		goto gr
	}
gs:
	Fn28045(m, f)
	a = m.M
	goto gq
gr:
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn28045(m, i8)
	a = m.M
	goto gs
ga:
	if l6 != 0 {
		goto gt
	}
gu:
	if f != 0 {
		goto gv
	}
gw:
	v = 0
	goto c
gt:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto gu
gv:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ja == 1 {
		goto gx
	}
gy:
	Fn28045(m, f)
	a = m.M
	goto gw
gx:
	jb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn28045(m, jb)
	a = m.M
	goto gy
gb:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e8 == e7 {
		bE = e7
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = f6
	je = int32(*(*uint16)(unsafe.Add(a, uint32(e8+base.I32_wrap_i64(cu)))))
	bE = je
	goto ba
gc:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jf == 1 {
		goto gz
	}
gA:
	Fn28045(m, f)
	a = m.M
	goto gd
gz:
	jg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn28045(m, jg)
	a = m.M
	goto gA
fy:
	fa = 0
	goto fB
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	jh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn28045(m, jh)
	a = m.M
	Fn28045(m, q)
	a = m.M
	if q == ac {
		goto gB
	}
	bG = ac
gC:
	if aB == 0 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	ae = bG
	aD = aB
	goto x
fA:
	if ad == 1 {
		goto n
	}
	if ad == 25461 {
		goto n
	}
	ae = ac
	aD = q
	goto x
gB:
	bG = aC
	goto gC
gD:
	ae = bG
	aD = 0
	goto x
}
