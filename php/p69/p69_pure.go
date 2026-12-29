//go:build !arm64 && !amd64

package p69

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p68"
	"unsafe"
)

func Fn459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, bB, b, ai, bC, w, bD, j, aj, O, h, x, bE, ak, bF, P int32
	var Q, al, am, an, y, ao, z, ap, bG, bH, aq, bI, ar, bJ, as, bK int32
	var bL, bM, at, A, k, au, av, aw, ax, bN, ay, bO, l, c, bP, bQ int32
	var bR, az, aA, R, bS, aB, bT, aC, aD, bU, n, aE, bV, B, bW, bX int32
	var aF, bY, bZ, b0, b1, C, b2, D, S, T, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, aG, U, cb, aH, cc, cd, ce, cf, cg, ch, ci, cj, aI, V int32
	var ck, aJ, cl, aK, aL, cm, o, aM, cn, E, co, cp, aN, cq, F, cr int32
	var cs, aO, ct, aP, aQ, cu, p, aR, cv, G, cw, cx, aS, cy, W, cz int32
	var cA, aT, cB, aU, aV, cC, q, aW, cD, H, cE, cF, aX, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, X, aY, aZ, cV int32
	var I, cW, Y, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, a0, c7, a1 int32
	var r, c8, c9, Z, da, db, a2, J, aa, dc, dd, de, a3, df, dg, dh int32
	var di, dj, a4, dk, dl, dm, dn, a5, a6, do, a7, dp, dq, dr, ds, dt int32
	var a8, a9, ba, bb, bc, ab, ac, du, e, dv, bd, ad, dw, dx, dy, dz int32
	var be, dA, dB, i, dC, bf, dD, ae, d, dE, bg, dF, bh, bi, dG, s int32
	var bj, dH, K, dI, dJ, bk, dK, dL, u, bl, af, dM, ag, dN, bm, bn int32
	var dO, dP, dQ, dR, dS, dT, dU, f, dV, dW, L, t, N, dX, dY, dZ int32
	var g, d0, d1, d2, bo, d3, d4, d5, d6, d7, d8, bp, d9, ea, eb, ec int32
	var ed, ee, bq, ef, eg, eh, ei, ej, ek, el, em, br, en, ah, eo, ep int32
	var eq, bs, er, es, et, eu, ev, ew, ex, ey, bt, ez, eA, eB, bu, eC int32
	var eD, eE, bv, bw, bx, by, bz, bA, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ int32
	var eR, eS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cc, dm, dA, d1, d5, d7, eb, ed, eh, ej, el, eD, eK
	v = 0
	bB = m.G0
	b = bB - 320
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ai-3) <= 4294967293 {
		goto q
	}
	j = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 8 {
		goto r
	}
	aq = aj
s:
	if aq&255 == 6 {
		goto t
	}
	ar = Fn9547(m, j, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if ar != 0 {
		at = ar
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if as == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fn9530(m, 5, 1, bL+16, 0, j)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
c:
	m.G0 = b + 320
	return
q:
	Fn9529(m, 1, 2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	w = 0
	Fn9530(m, 1, w, w, w, w)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		goto c
	}
a:
	return
d:
	au = 1
	if ai == au {
		l = au
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 3 {
		l = 1
		goto e
	}
	if av != 2 {
		goto v
	}
	l = 0
e:
	c = Fn521(m, A, k, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	bQ = Fn11261(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bQ
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aA = 0
	R = Fn16937(m, az, aA, aA)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if R == 0 {
		goto x
	}
	Fn9582(m, l1, 8827883, 4, R)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15908(m, R, 8982427, 1424)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn514(m, l1, 8489827, az, l)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	C = 0
	b2 = m.G0
	D = b2 - 32
	m.G0 = D
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = Fn15101(m, C, 9203405, C)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn17053(m, S, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 < 0 {
		U = C
		goto l
	}
	if T == 0 {
		U = C
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	b8 = Fn15099(m, b6, b7, D, 0, T)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if b8 != 0 {
		goto y
	}
	aG = 0
z:
	U = aG
l:
	Fn15079(m, T)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aH = 32
	m.G0 = D + aH
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	cc = Fn9116(m, b+16, aH, 8416890, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn9582(m, l1, 8741141, 4, b+16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn514(m, l1, 8597525, cf, l)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn16944(m, c)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn9577(m, l1, 8670880, 7, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aI = c + 4
	V = Fn14102(m, aI, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if V == 0 {
		goto A
	}
	F = Fn14375(m, V)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn14406(m, V)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if F == 0 {
		goto B
	}
	W = Fn16858(m, 0, aI)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if W == 0 {
		goto C
	}
	Fn9582(m, l1, 8618542, 12, W)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15908(m, W, 8982427, 1463)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn9582(m, l1, 8420740, 15, F)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn15908(m, F, 8982427, 1467)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn515(m, l1, 8695100, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn515(m, l1, 8640802, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eR = Fn516(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn9577(m, l1, 8495946, 16, base.I32_wrap_i64(eR))
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eS = Fn516(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn9577(m, l1, 8495931, 14, base.I32_wrap_i64(eS))
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	X = 0
	aY = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if aY == X {
		I = X
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ == 0 {
		I = X
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	I = cV
m:
	if I != 0 {
		goto D
	}
E:
	Y = Fn17101(m, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn16136(m, Y)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn9582(m, l1, 9069751, 15, cY)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = Fn16137(m, Y)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9582(m, l1, 9074148, 15, c1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn9577(m, l1, 9122077, 16, Y)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn11261(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c5
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a0 == 0 {
		goto F
	}
	c7 = Fn16528(m, a0)
	a = m.M
	a1 = c7 + 10
G:
	if 0 < a1 {
		goto H
	}
I:
	Fn9584(m, l1, 8544288, 8, b+304)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = Fn11261(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dq
	ds = Fn11261(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ds
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a8 != 0 {
		goto J
	}
	bc = 0
K:
	if 0 < bc {
		goto L
	}
	Fn9584(m, l1, 8527068, 10, b+304)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
M:
	Fn11805(m, b+288)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
N:
	if k == 0 {
		goto c
	}
	Fn17095(m, c)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto c
k:
	A = 0
	k = at
	goto d
r:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == 0 {
		A = O
		k = v
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if x == h {
		A = O
		k = v
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bE&1 != 0 {
		goto O
	}
	an = x
P:
	y = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = base.B2i32(y == h)
	if y == h {
		z = ao
		goto f
	}
	if y != 0 {
		an = y
		goto P
	}
	z = ao
f:
	ap = z
Q:
	if ap != 0 {
		goto R
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	aq = bH
	goto s
O:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if ak == 0 {
		goto S
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)+288))
	P = bF
	Q = ak - 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	am = base.B2i32(al == h)
	if al == h {
		z = am
		goto f
	}
	if Q != 0 {
		P = P + 4
		Q = Q - 1
		goto T
	}
	z = am
	goto f
S:
	ap = 0
	goto Q
R:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	A = bG
	k = v
	goto d
t:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	at = bI
	goto k
u:
	Fn9530(m, 9, 1, 0, 34, j)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
v:
	aw = l0 - -64
	ax = Fn9550(m, aw, 2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if ax != 2 {
		l = base.B2i32(ax != 0)
		goto e
	}
	ay = 2
	Fn9530(m, 9, ay, 0, ay, aw)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
b:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, eO)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if k != 0 {
		goto U
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
x:
	aB = Fn15016(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if aC == 0 {
		goto V
	}
	n = aC
W:
	aE = aB
X:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+64))
	B = base.I32_rem_s(bV+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = B
	bW = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if bW == B {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(n+B<<2))) = aE
	aF = Fn15016(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aF != 0 {
		aE = aF
		goto X
	}
	goto b
V:
	aD = Fn9519(m, 1, 72)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = aD
	n = aD
	goto W
Y:
	bX = base.I32_rem_s(base.I32_extend8_s(B+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bX
	goto Z
y:
	aG = ca
	goto z
A:
	aJ = Fn15016(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if aK == 0 {
		goto aa
	}
	o = aK
ab:
	aM = aJ
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(o)+64))
	E = base.I32_rem_s(cn+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = E
	co = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if co == E {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(o+E<<2))) = aM
	aN = Fn15016(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aN != 0 {
		aM = aN
		goto ac
	}
	goto b
aa:
	aL = Fn9519(m, 1, 72)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = aL
	o = aL
	goto ab
ad:
	cp = base.I32_rem_s(base.I32_extend8_s(E+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = cp
	goto ae
B:
	aO = Fn15016(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	if aP == 0 {
		goto af
	}
	p = aP
ag:
	aR = aO
ah:
	cv = *(*int32)(unsafe.Add(a, uint32(p)+64))
	G = base.I32_rem_s(cv+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = G
	cw = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if cw == G {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(p+G<<2))) = aR
	aS = Fn15016(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if aS != 0 {
		aR = aS
		goto ah
	}
	goto b
af:
	aQ = Fn9519(m, 1, 72)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = aQ
	p = aQ
	goto ag
ai:
	cx = base.I32_rem_s(base.I32_extend8_s(G+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = cx
	goto aj
C:
	Fn15908(m, F, 8982427, 1457)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aT = Fn15016(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aT == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU == 0 {
		goto ak
	}
	q = aU
al:
	aW = aT
am:
	cD = *(*int32)(unsafe.Add(a, uint32(q)+64))
	H = base.I32_rem_s(cD+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = H
	cE = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if cE == H {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(q+H<<2))) = aW
	aX = Fn15016(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if aX != 0 {
		aW = aX
		goto am
	}
	goto b
ak:
	aV = Fn9519(m, 1, 72)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = aV
	q = aV
	goto al
an:
	cF = base.I32_rem_s(base.I32_extend8_s(H+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = cF
	goto ao
D:
	Fn9582(m, l1, 8556435, 5, I)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto E
F:
	a1 = 10
	goto G
H:
	r = 0
ap:
	c8 = Fn11261(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	Z = 0
	if Z <= r {
		goto aq
	}
	a2 = Z
ar:
	J = a2
as:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	dc = Fn16787(m, c, aa, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn9587(m, b+16, Z, base.B2i32(dc != 0))
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a3 = 1
	df = Fn16787(m, c, aa, a3)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn9587(m, b+16, a3, base.B2i32(df != 0))
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if l != 0 {
		goto at
	}
	dj = *(*int32)(unsafe.Add(a, uint32(J)+16))
	a4 = dj
au:
	Fn9589(m, b+16, 2, a4)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dm = Fn11310(m, dl, aa, b+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a5 = r + 1
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a6 == 0 {
		goto av
	}
	do = Fn16528(m, a6)
	a = m.M
	a7 = do + 10
aw:
	if a5 < a7 {
		r = a5
		goto ap
	}
	goto I
aq:
	if !(uint32(r) <= 9) {
		da = *(*int32)(unsafe.Add(a, _consts[1]))
		db = Fn16529(m, da, r-10)
		a = m.M
		a2 = db
		goto ar
	}
	J = r*28 + 25511280
	goto as
at:
	di = *(*int32)(unsafe.Add(a, uint32(J)+20))
	a4 = di
	goto au
av:
	a7 = 10
	goto aw
g:
	Fn11805(m, b+304)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn11805(m, b+288)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto b
h:
	eK = Fn14297(m, d)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto g
J:
	a9 = Fn16528(m, a8)
	a = m.M
	ba = 0
	if ba < a9 {
		goto ax
	}
	bb = ba
ay:
	bc = bb
	goto K
ax:
	bb = a9
	goto ay
L:
	ab = 0
	ac = v
az:
	du = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = Fn16950(m, du, ab)
	a = m.M
	if e == 0 {
		goto aA
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = dv
aB:
	ad = Fn16144(m, bd)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if ad != 0 {
		goto aC
	}
	if e == 0 {
		goto aD
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	be = dz
aE:
	dA = Fn16143(m, b+16, 255, be, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	i = b + 16
aF:
	if e == 0 {
		goto aG
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = base.B2i32(0 < dC)
aH:
	if bf != 0 {
		goto aI
	}
	ae = ac
aJ:
	d = Fn14296(m, 23331388)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if d == 0 {
		goto aK
	}
	if ad == 85 {
		goto aL
	}
	eu = Fn16786(m, d, e, 0)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if 0 < eu {
		goto aM
	}
	if e != 0 {
		goto aN
	}
	bu = 0
aO:
	Fn515(m, b+304, i, bu)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
o:
	eD = Fn14297(m, d)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bv = ab + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bw != 0 {
		goto aP
	}
	bA = 0
aQ:
	if bv < bA {
		ab = bv
		ac = ae
		goto az
	}
	Fn9584(m, l1, 8527068, 10, b+304)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if ae <= 0 {
		goto M
	}
	Fn9584(m, l1, 8527121, 18, b+288)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto N
aA:
	bd = 0
	goto aB
aC:
	dx = Fn16136(m, ad)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	i = dx
	goto aF
aD:
	be = 0
	goto aE
aG:
	bf = 0
	goto aH
aI:
	Fn9597(m, b+288, i)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ae = ac + 1
	goto aJ
aK:
	bg = Fn15016(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bg == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	if bh == 0 {
		goto aR
	}
	s = bh
aS:
	bj = bg
aT:
	dH = *(*int32)(unsafe.Add(a, uint32(s)+64))
	K = base.I32_rem_s(dH+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = K
	dI = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if dI == K {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(s+K<<2))) = bj
	bk = Fn15016(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if bk != 0 {
		bj = bk
		goto aT
	}
	goto g
aR:
	bi = Fn9519(m, 1, 72)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = bi
	s = bi
	goto aS
aU:
	dJ = base.I32_rem_s(base.I32_extend8_s(K+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = dJ
	goto aV
aL:
	dL = m.G0
	u = dL - 16
	m.G0 = u
	bl = -1
	af = Fn16753(m, e)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if af == 0 {
		ah = bl
		goto p
	}
	if e != 0 {
		goto aW
	}
	ag = 0
aX:
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = dN
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	bn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if bn != 0 {
		goto aY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(af)+20))
	dT = m.T0[dS].(func(*base.Module, int32, int32, int32) int32)(m, 0, u+12, bm)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	f = dT
aZ:
	if f == 0 {
		goto a0
	}
	if f == 0 {
		goto a1
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	L = dW
a2:
	if 0 < L {
		goto a3
	}
a4:
	Fn16527(m, f, 301)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ah = 0
p:
	m.G0 = u + 16
	if ah != 0 {
		goto h
	}
	eo = Fn14304(m, d, 115, 0, b+284)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo <= 0 {
		goto h
	}
	eq = Fn28022(m, i)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+284))
	er = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bs)))
	Fn9583(m, b+304, i, eq, er, es)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto o
aW:
	ag = e + 8
	goto aX
aY:
	dO = m.T0[bn].(func(*base.Module) int32)(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = Fn14179(m, 0, u+12, bm, dO)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	f = dQ
	goto aZ
a0:
	Fn446(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ah = bl
	goto p
a1:
	L = -1
	goto a2
a3:
	t = 0
a5:
	N = 0
	if f == N {
		g = N
		goto i
	}
	if t < 0 {
		g = N
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if dX <= t {
		g = N
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+t<<2)))
	g = dZ
i:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch d0 - 1 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	case 5:
		goto a8
	}
	ej = Fn16818(m, d, g)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
j:
	if t < L-1 {
		goto a9
	}
ba:
	br = t + 1
	if L != br {
		t = br
		goto a5
	}
	goto a4
a8:
	ed = Fn14312(m, d, 9159577)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(bq)))
	eh = Fn14309(m, d, ef, eg)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto j
a7:
	d7 = Fn14312(m, d, 9159508)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(bp)))
	eb = Fn14309(m, d, d9, ea)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto j
a6:
	d1 = Fn14312(m, d, 9158915)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	d5 = Fn14309(m, d, d3, d4)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto j
a9:
	el = Fn14312(m, d, 9299655)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto ba
aM:
	ew = Fn14304(m, d, 115, 0, b+284)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew <= 0 {
		goto h
	}
	ey = Fn28022(m, i)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ez = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(bt)))
	Fn9583(m, b+304, i, ey, ez, eA)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto o
aN:
	bu = e + 8
	goto aO
aP:
	bx = Fn16528(m, bw)
	a = m.M
	by = 0
	if by < bx {
		goto bb
	}
	bz = by
bc:
	bA = bz
	goto aQ
bb:
	bz = bx
	goto bc
U:
	Fn17095(m, c)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, E, F, al, am, w, G, H, I, J, K, L, b, j, N, g int32
	var an, ao, r, ap, aq, O, ar, as, x, P, at, Q, au, R, S, av int32
	var l, n, T, h, aw, ax, s, ay, az, U, aA, aB, y, V, aC, W int32
	var aD, X, Y, aE, o, d, Z, i, aF, aG, t, aH, aI, aa, aJ, aK int32
	var z, ab, aL, ac, aM, ad, aN, ae, k, p, e, aO, aP, f, aQ, af int32
	var aR, aS, aT, aU, aV, aW, aX, A, aY, aZ, a0, a1, ag, B, ah, a2 int32
	var a3, a4, ai, a5, u, aj, a6, q, C, a7, D, a8, ak, a9, ba, v int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	E = c & 1
	if 255 < uint32(l0) {
		goto i
	}
	F = c & 2
	if c&4 == 0 {
		goto p
	}
	if F == 0 {
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l0)>>3))+1)))
	if int32(uint32(am)>>(uint(l0&7)%32))&1 == 0 {
		goto i
	}
	v = (c ^ -1) & 1
j:
	return v
i:
	w = -6
	G = -10
	H = base.B2i32(uint32(l0-8298) < 4294967292)
	I = base.I32_div_s(l0, int32(128))
	J = 1
	if c&2 != 0 {
		goto q
	}
	K = J
r:
	L = l0 - 9
	b = l1 + K
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch j {
	case 0:
		v = E
		goto j
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	e = base.B2i32(j == 3)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(J)%32))+uint32(_consts[3]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32((l0-I<<7)<<1+9813936+aO<<8))))
	f = aP * 12
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aQ {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7, 8:
		goto B
	case 9:
		goto C
	default:
		v = 0
		goto j
	case 11:
		goto D
	case 12:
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
	}
p:
	if F == 0 {
		v = E
		goto j
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l0)>>3))+1)))
	return int32(uint32(al)>>(uint(l0&7)%32)) & 1
q:
	K = 33
	goto r
K:
	return (c ^ -1) & 1
t:
	T = b + 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h) < 192 {
		o = h
		d = T
		goto c
	}
	if h&32 == 0 {
		goto L
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	s = ax & 63
	if h&16 == 0 {
		goto M
	}
	if h&8 == 0 {
		goto N
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	y = 63
	V = aB & y
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	W = aC & y
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	X = aD & y
	if h&4 == 0 {
		goto O
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	o = aE&63 | (h<<30&1073741824 | s<<24 | X<<18 | W<<12 | V<<6)
	d = b + 7
c:
	Z = d + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(i) < 192 {
		k = Z
		p = i
		goto d
	}
	if i&32 == 0 {
		goto P
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	t = aG & 63
	if i&16 == 0 {
		goto Q
	}
	if i&8 == 0 {
		goto R
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = 63
	ab = aK & z
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ac = aL & z
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ad = aM & z
	if i&4 == 0 {
		goto S
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ae = 6
	k = d + ae
	p = aN&63 | (i<<30&1073741824 | t<<24 | ad<<18 | ac<<12 | ab<<(uint(ae)%32))
d:
	if uint32(l0) < uint32(o) {
		b = k
		goto h
	}
	if uint32(p) < uint32(l0) {
		b = k
		goto h
	}
	return (c ^ -1) & 1
s:
	N = b + 2
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(g) < 192 {
		l = g
		n = N
		goto e
	}
	if g&32 == 0 {
		goto T
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	r = ao & 63
	if g&16 == 0 {
		goto U
	}
	if g&8 == 0 {
		goto V
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	x = 63
	P = as & x
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Q = at & x
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	R = au & x
	if g&4 == 0 {
		goto W
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	l = av&63 | (g<<30&1073741824 | r<<24 | R<<18 | Q<<12 | P<<6)
	n = b + 7
e:
	if l0 != l {
		b = n
		goto h
	}
	return (c ^ -1) & 1
T:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = g<<6&1984 | an&63
	n = b + 3
	goto e
U:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = ap&63 | (g<<12&61440 | r<<6)
	n = b + 4
	goto e
V:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	O = 63
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = aq&O | (g<<18&1835008 | r<<12 | ar&O<<6)
	n = b + 5
	goto e
W:
	S = 6
	l = g<<24&50331648 | r<<18 | R<<12 | Q<<(uint(S)%32) | P
	n = b + S
	goto e
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	o = h<<6&1984 | aw&63
	d = b + 3
	goto c
M:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	o = ay&63 | (h<<12&61440 | s<<6)
	d = b + 4
	goto c
N:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	U = 63
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	o = az&U | (h<<18&1835008 | s<<12 | aA&U<<6)
	d = b + 5
	goto c
O:
	Y = 6
	o = h<<24&50331648 | s<<18 | X<<12 | W<<(uint(Y)%32) | V
	d = b + Y
	goto c
P:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	k = d + 2
	p = i<<6&1984 | aF&63
	goto d
Q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	k = d + 3
	p = aH&63 | (i<<12&61440 | t<<6)
	goto d
R:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aa = 63
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	k = d + 4
	p = aI&aa | (i<<18&1835008 | t<<12 | aJ&aa<<6)
	goto d
S:
	k = d + 5
	p = i<<24&50331648 | t<<18 | ad<<12 | ac<<6 | ab
	goto d
l:
	goto K
a:
	b = b + 3
	goto h
f:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[5])))
	if e == base.B2i32(ba != 6) {
		goto a
	}
	return (c ^ -1) & 1
X:
	if e^base.B2i32(af != 8) != 0 {
		goto l
	}
	goto a
J:
	if e == base.B2i32(uint32(l0-65319) < uint32(w))&base.B2i32(uint32(l0-65351) < uint32(w))&(base.B2i32(uint32(l0-58) < uint32(G))&base.B2i32(uint32(l0&-33-71) < uint32(w))&base.B2i32(uint32(l0-65306) < uint32(G))) {
		goto a
	}
	return (c ^ -1) & 1
I:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	ak = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[5])))
	if base.B2i32(ak != 4)&(base.B2i32(127 < uint32(l0))|base.B2i32(ak != 5)) == e {
		goto a
	}
	return (c ^ -1) & 1
H:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	if 253 < uint32((C-29)&255) {
		D = 0
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[5])))
	if a7 != 0 {
		D = 1
		goto m
	}
	D = base.B2i32(C == 1) & (H & base.B2i32(l0 != 1564))
m:
	if D != e {
		goto a
	}
	return (c ^ -1) & 1
G:
	u = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	a6 = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[5])))
	switch a6 {
	case 0:
		goto Y
	default:
	case 6:
		q = u
		goto g
	}
	q = 1
g:
	if q != e {
		goto a
	}
	return (c ^ -1) & 1
F:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4&4095<<2+9778016+int32(uint32(ai)>>3)&28)))
	if (e^int32(uint32(a5)>>(uint(ai)%32)))&1 != 0 {
		goto a
	}
	return (c ^ -1) & 1
E:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	if e == base.B2i32(a2 != int32(uint32(a3)>>11)) {
		goto a
	}
	return (c ^ -1) & 1
D:
	if base.B2i32(159 < uint32(l0)) == 0 {
		goto Z
	}
	if e == base.B2i32(l0&-2048 == 55296) {
		goto a
	}
	return (c ^ -1) & 1
C:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	ah = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[5])))
	if ah == 1 {
		goto k
	}
	if B == 12 {
		goto k
	}
	if ah == 3 {
		goto k
	}
	if e^base.B2i32(B != 16) != 0 {
		goto n
	}
	goto a
B:
	if base.B2i32(6157 < l0) == 0 {
		goto aa
	}
	switch l0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		goto b
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto f
	default:
	}
	if l0 == 12288 {
		goto b
	}
	if l0 != 6158 {
		goto f
	}
b:
	if j != 3 {
		goto a
	}
	return (c ^ -1) & 1
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	ag = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[5])))
	if ag != 1 {
		goto ab
	}
	if j != 3 {
		goto a
	}
ac:
	return (c ^ -1) & 1
z:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))))
	if A != aY {
		goto ad
	}
	if j != 3 {
		goto a
	}
ae:
	return (c ^ -1) & 1
y:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))))
	if e == base.B2i32(aW != aX) {
		goto a
	}
	return (c ^ -1) & 1
x:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	if e == base.B2i32(aU != aV) {
		goto a
	}
	return (c ^ -1) & 1
w:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[5])))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if e == base.B2i32(aS != aT) {
		goto a
	}
	return (c ^ -1) & 1
v:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	switch af - 5 {
	case 0, 4:
		goto af
	default:
		goto X
	}
u:
	if j != 3 {
		goto a
	}
	return (c ^ -1) & 1
af:
	if j != 3 {
		goto a
	}
	goto l
ad:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ&1023<<2+9777248+int32(uint32(A)>>3)&28)))
	if (e^int32(uint32(a0)>>(uint(A)%32)))&1 == 0 {
		goto ae
	}
	goto a
ab:
	if e^base.B2i32(ag != 3) != 0 {
		goto ac
	}
	goto a
aa:
	if base.B2i32(132 < l0) == 0 {
		goto ag
	}
	if l0 == 133 {
		goto b
	}
	if l0 == 160 {
		goto b
	}
	if base.B2i32(l0 == 5760) == 0 {
		goto f
	}
	goto b
ag:
	if 23 < uint32(L) {
		goto f
	}
	if int32(1)<<(uint(L)%32)&8388639 != 0 {
		goto b
	}
	goto f
n:
	return (c ^ -1) & 1
k:
	if j != 3 {
		goto a
	}
	goto n
Z:
	if l0 == 36 {
		goto o
	}
	if l0 == 64 {
		goto o
	}
	if e^base.B2i32(l0 != 96) == 0 {
		goto a
	}
ah:
	return (c ^ -1) & 1
o:
	if j != 3 {
		goto a
	}
	goto ah
Y:
	if aj&255 != 1 {
		q = u
		goto g
	}
	if l0 == 1564 {
		q = u
		goto g
	}
	if l0 == 6158 {
		q = u
		goto g
	}
	q = H
	goto g
}
func Fn1901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, u, f, bE, db, dc, dd, de, df, dg, ah, dh, v, di, dj, dk int32
	var dl, dm, ai, dn, aj, bF, bG, bH, bI, bJ, A, do, p, bK, dp, dq int32
	var dr, ds, ak, dt, du, w, bL, dv, dw, dx, q, x, bM, dy, dz, dA int32
	var dB, al, dC, a6, B, dD, dE, dF, dG, dH, g, dI, bN, dJ, bO, bP int32
	var dK, a7, dL, dM, bQ, bR, dN, am, dO, bS, bT, dP, dQ, J, dR, dS int32
	var c, dT, b, an, ao, ap, K, bU, bV, dU, aq, ar, dV, bW, P, dW int32
	var dX, bX, dY, dZ, Q, d0, as, d1, at, au, d2, bY, R, d3, d4, bZ int32
	var d5, d6, S, d7, b0, av, d8, aw, ax, d9, b1, T, ea, eb, b2, ec int32
	var ed, U, ee, b3, a8, ef, b4, ay, C, a9, az, aA, aB, ba, bb, b5 int32
	var b6, bc, b7, aC, eg, eh, bd, ei, V, be, b8, b9, bf, L, bg, W int32
	var ca, bh, cb, cc, aD, aE, cd, ce, ej, ek, el, cf, N, cg, em, ch int32
	var bi, ci, cj, d, en, ck, aF, X, j, bj, cl, Y, aG, D, y, eo int32
	var aH, ep, cm, aI, eq, er, cn, es, Z, co, et, eu, ev, ew, ex, aJ int32
	var ey, cp, aK, ez, eA, cq, eB, aa, eC, r, eD, eE, cr, aL, eF, eG int32
	var cs, eH, ab, eI, eJ, eK, eL, eM, eN, z, bk, ct, eO, eP, aM, aN int32
	var eQ, cu, ac, eR, eS, cv, eT, eU, h, E, n, cw, bl, cx, cy, eV int32
	var eW, aO, cz, eX, cA, eY, eZ, e0, aP, e1, e2, cB, bm, e3, cC, e4 int32
	var bn, e5, e6, aQ, aR, e7, cD, ad, e8, e9, cE, fa, fb, F, G, s int32
	var fc, cF, fd, fe, ff, aS, fg, fh, cG, bo, fi, cH, fj, bp, fk, fl int32
	var aT, aU, fm, cI, ae, fn, fo, cJ, fp, fq, i, H, o, cK, bq, cL int32
	var cM, fr, fs, aV, cN, ft, cO, fu, fv, fw, aW, fx, fy, cP, br, fz int32
	var cQ, fA, bs, fB, fC, cR, aX, bt, aY, aZ, a0, bu, bv, cS, cT, bw int32
	var cU, a1, fD, fE, bx, fF, af, by, cV, cW, bz, O, bA, ag, cX, bB int32
	var cY, cZ, a2, a3, c0, c1, fG, I, c2, t, fH, c3, fI, fJ, fK, a4 int32
	var fL, fM, c4, bC, fN, c5, fO, bD, fP, c6, c7, fQ, c8, a5, fR, fS int32
	var fT, fU, fV, e, c9, fW, da, k, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj int64
	_, _ = dv, fY
	l = 0
	u = m.G0
	f = u + -64
	m.G0 = f
	bE = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bE
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bE
	db = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(u+-48))) = u + -12
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l
	dc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + -8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u + -16
	*(*int32)(unsafe.Add(a, uint32(f))) = u + -4
	dd = Fn9565(m, db, 8713319, f)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == -1 {
		goto v
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	ah = *(*int32)(unsafe.Add(a, uint32(dg-8)))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+48))
	v = Fn1898(m, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if v == 0 {
		goto Q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if uint32(dj-10) <= 4294967284 {
		goto R
	}
	ai = u + -36
	if ai != 0 {
		goto S
	}
T:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dn
	aj = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if aj < 0 {
		goto U
	}
	bF = 3
	if aj&16 != 0 {
		goto V
	}
	bG = 1
W:
	bH = int32(uint32(aj)>>(uint(bF)%32))&28 | bG
	if aj&2147483399 != 0 {
		goto X
	}
	bI = bH
Y:
	bJ = bI
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bJ
	A = u + -36
	do = m.G0
	p = do - 32
	m.G0 = p
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bK
	if ah == bK {
		goto e
	}
	if v == 0 {
		goto e
	}
	if A == 0 {
		goto aa
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(dp) < 20 {
		ak = 9319699
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(dq-10) < 4294967285 {
		ak = 9339159
		goto w
	}
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 31 < uint32(dr) {
		ak = 9318435
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(ds) < 5 {
		goto ab
	}
	ak = 9303437
w:
	Fn2108(m, ak, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
e:
	m.G0 = p + 32
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.T0[f1].(func(*base.Module, int32))(m, v)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
v:
	m.G0 = f - -64
	return
a:
	return
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto v
R:
	Fn9538(m, 3, 9161221, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.T0[dl].(func(*base.Module, int32))(m, v)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto v
S:
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai))) = -4294967276
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	goto T
U:
	bJ = 1
	goto Z
V:
	bG = bF
	goto W
X:
	bI = bH | -2147483648
	goto Y
E:
	if bL != 0 {
		goto ac
	}
	dx = m.G0
	q = dx - 32
	m.G0 = q
	x = p + 8
	if x == 0 {
		k = l
		goto c
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if ah == bM {
		k = l
		goto c
	}
	if w == 0 {
		goto ad
	}
	dy = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(dy) < 20 {
		al = 9319699
		goto x
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(dz-10) < 4294967285 {
		al = 9339159
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 31 < uint32(dA) {
		al = 9318435
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(dB) < 5 {
		a6 = w
		goto F
	}
	al = 9303437
x:
	Fn2108(m, al, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	k = l
c:
	m.G0 = q + 32
	if k == 0 {
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fY = Fn2057(m, k, fX, v)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	Fn9443(m, k)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto e
aa:
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = -4294967276
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	w = p + 12
	bL = 1
	goto E
ab:
	du = *(*int32)(unsafe.Add(a, uint32(A)+16))
	w = A
	bL = base.B2i32(du == 0)
	goto E
ac:
	dv = Fn2085(m, ah, v, w)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto e
F:
	B = Fn2032(m, 2048, 0, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if B == 0 {
		k = l
		goto c
	}
	dE = Fn2085(m, ah, B, a6)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 0 {
		goto ae
	}
	g = *(*int32)(unsafe.Add(a, uint32(B)+32))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dI != 0 {
		goto af
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if bT == bS {
		J = l
		goto y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if dP == 0 {
		J = l
		goto y
	}
	Fn9443(m, bT)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	J = l
y:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	dR = *(*int32)(unsafe.Add(a, uint32(B)+24))
	m.T0[dR].(func(*base.Module, int32))(m, B)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if J == 0 {
		k = l
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if c == 0 {
		k = J
		goto c
	}
	dT = m.G0
	b = dT - 32
	m.G0 = b
	an = -6
	ao = q + 8
	if ao == 0 {
		e = an
		goto b
	}
	if x == 0 {
		e = an
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		e = an
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K < 0 {
		e = an
		goto b
	}
	bU = 0
	if c == bU {
		e = bU
		goto b
	}
	bV = -1
	if uint32(K) < 8 {
		e = bV
		goto b
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(ap)))
	if f3 != 727905341920923785 {
		e = bV
		goto b
	}
	dU = 8771050
	aq = b + 28
	ar = 0
	if aq != 0 {
		goto ag
	}
ah:
	if c == 0 {
		Q = ar
		goto g
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if dV == 0 {
		Q = ar
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW == 0 {
		Q = ar
		goto g
	}
	P = bW
ai:
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	dX = Fn28015(m, dW, dU)
	a = m.M
	if dX != 0 {
		goto aj
	}
	if aq != 0 {
		goto ak
	}
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = dZ
g:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != 0 {
		goto am
	}
	as = 0
an:
	d1 = 8972569
	at = b + 28
	au = 0
	if at != 0 {
		goto ao
	}
ap:
	if c == 0 {
		S = au
		goto h
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if d2 == 0 {
		S = au
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bY == 0 {
		S = au
		goto h
	}
	R = bY
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(R)))
	d4 = Fn28015(m, d3, d1)
	a = m.M
	if d4 != 0 {
		goto ar
	}
	if at != 0 {
		goto as
	}
at:
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = d6
h:
	if S != 0 {
		goto au
	}
	av = as
av:
	d8 = 8627148
	aw = b + 28
	ax = 0
	if aw != 0 {
		goto aw
	}
ax:
	if c == 0 {
		U = ax
		goto i
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if d9 == 0 {
		U = ax
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 == 0 {
		U = ax
		goto i
	}
	T = b1
ay:
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	eb = Fn28015(m, ea, d8)
	a = m.M
	if eb != 0 {
		goto az
	}
	if aw != 0 {
		goto aA
	}
aB:
	ed = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = ed
i:
	if U != 0 {
		goto aC
	}
	a8 = av
aD:
	if c == 0 {
		goto aE
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = ef
aF:
	if b4 != 0 {
		goto aG
	}
	bi = a8
aH:
	ci = -4
	if uint32(K^-1) < uint32(bi) {
		e = ci
		goto b
	}
	cj = bi + K
	if cj < 0 {
		e = ci
		goto b
	}
	d = Fn9502(m, cj)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if d == 0 {
		goto aI
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(d))) = f4
	ck = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	aF = 0
	X = ck
aJ:
	if uint32(K) < uint32(X+12) {
		goto G
	}
	j = X + ap
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	cl = 8
	Y = int32(uint32((bj^base.I32_rotr(bj, int32(16)))&-16711936)>>(uint(cl)%32)) ^ base.I32_rotr(bj, cl)
	if uint32(K-12-X) < uint32(Y) {
		goto G
	}
	aG = Y + 12
	D = j + 4
	y = j + 8
	eo = 8771050
	aH = 0
	if c == 0 {
		Z = aH
		goto j
	}
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if ep == 0 {
		Z = aH
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm == 0 {
		Z = aH
		goto j
	}
	aI = cm
aK:
	eq = *(*int32)(unsafe.Add(a, uint32(aI)))
	er = Fn28015(m, eq, eo)
	a = m.M
	if er != 0 {
		goto aL
	}
	es = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Z = es
j:
	if Z == 0 {
		goto f
	}
	co = 1
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if et == 1716082789 {
		z = co
		goto d
	}
	if uint32(Y) < 22 {
		goto f
	}
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if eu != 1951945850 {
		goto f
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(y)))
	f6 = *(*int64)(unsafe.Add(a, uint32(j+16)))
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(j+24))))
	if f5^7381244140190130514|(f6^7309475734889000041)|(f7^32) != 0 {
		goto f
	}
	ev = *(*int32)(unsafe.Add(a, uint32(y)+17))
	if ev != 1718188133 {
		goto f
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	if ew == 0 {
		z = co
		goto d
	}
f:
	ex = 8972569
	aJ = 0
	if c == 0 {
		aa = aJ
		goto k
	}
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ey == 0 {
		aa = aJ
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if cp == 0 {
		aa = aJ
		goto k
	}
	aK = cp
aM:
	ez = *(*int32)(unsafe.Add(a, uint32(aK)))
	eA = Fn28015(m, ez, ex)
	a = m.M
	if eA != 0 {
		goto aN
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aa = eB
k:
	if aa == 0 {
		goto H
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if eC != 1346585449 {
		goto H
	}
	bk = 1
I:
	if bk == 0 {
		goto aO
	}
aP:
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if eO != 1380206665 {
		a5 = aF
		goto l
	}
	if aF != 0 {
		a5 = aF
		goto l
	}
	eP = 8771050
	aM = b + 28
	aN = 0
	if aM != 0 {
		goto aQ
	}
aR:
	if c == 0 {
		h = aN
		goto m
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if eQ == 0 {
		h = aN
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if cu == 0 {
		h = aN
		goto m
	}
	ac = cu
aS:
	eR = *(*int32)(unsafe.Add(a, uint32(ac)))
	eS = Fn28015(m, eR, eP)
	a = m.M
	if eS != 0 {
		goto aT
	}
	if aM != 0 {
		goto aU
	}
aV:
	eU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h = eU
m:
	if h == 0 {
		goto J
	}
	E = b + 24
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cw = 8771050
	bl = 0
	cx = Fn28022(m, cw)
	a = m.M
	cy = cx + 17
	if uint32(n) <= uint32(cy) {
		aO = bl
		goto z
	}
	ge = *(*int64)(unsafe.Add(a, uint32(h)))
	gf = *(*int64)(unsafe.Add(a, uint32(h+8)))
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if ge^7381244140190130514|(gf^7309475734889000041)|(gg^32) != 0 {
		aO = bl
		goto z
	}
	eV = Fn28009(m, h+17, cw, cx)
	a = m.M
	if eV != 0 {
		aO = bl
		goto z
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(h+cy))))
	aO = base.B2i32(eW == 0)
z:
	if aO != 0 {
		goto aW
	}
	cz = 8772515
aX:
	if h == 0 {
		goto aY
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	cA = 8
	*(*int32)(unsafe.Add(a, uint32(d+eX))) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(cA)%32)) ^ base.I32_rotr(n, cA)
	eY = *(*int32)(unsafe.Add(a, uint32(E)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(d+eY)+4)) = eZ
	if n == 0 {
		goto K
	}
	if n == 0 {
		goto K
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(E)))
	base.MemoryCopy(m, d+e0+8, h, n)
K:
	aP = 0
	e1 = Fn13342(m, aP, aP, aP)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(E)))
	cB = 4
	bm = Fn13342(m, e1, d+e2+cB, n+cB)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	cC = 8
	*(*int32)(unsafe.Add(a, uint32(d+e3+n)+8)) = int32(uint32((bm^base.I32_rotr(bm, int32(16)))&-16711936)>>(uint(cC)%32)) ^ base.I32_rotr(bm, cC)
	e4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = n + e4 + 12
	bn = aP
aZ:
	if bn == 0 {
		goto J
	}
	Fn9443(m, d)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e = bn
b:
	m.G0 = b + 32
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		k = c9
		goto c
	}
	Fn9443(m, c9)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	k = da
	goto c
ad:
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -4294967276
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	a6 = q + 12
	goto F
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(B)+24))
	m.T0[dG].(func(*base.Module, int32))(m, B)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	k = l
	goto c
af:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if dJ == 0 {
		am = bN
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bP = Fn9507(m, bN, 1, bO, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if bP != 0 {
		am = bP
		goto A
	}
	a7 = Fn9502(m, bO)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if a7 == 0 {
		goto a0
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bR != 0 {
		goto a1
	}
a2:
	Fn9443(m, bQ)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	am = a7
A:
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(x))) = dO
	J = am
	goto y
a0:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	am = dM
	goto A
a1:
	base.MemoryCopy(m, a7, bQ, bR)
	goto a2
ag:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto ah
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bX != 0 {
		P = bX
		goto ai
	}
	Q = ar
	goto g
ak:
	dY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = dY
	goto al
am:
	as = d0 + 12
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	goto ap
ar:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bZ != 0 {
		R = bZ
		goto aq
	}
	S = au
	goto h
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(at))) = d5
	goto at
au:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b0 = d7 + 12
	if !(uint32(as^-1) < uint32(b0)) {
		av = b0 + as
		goto av
	}
	e = -4
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	goto ax
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if b2 != 0 {
		T = b2
		goto ay
	}
	U = ax
	goto i
aA:
	ec = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ec
	goto aB
aC:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b3 = ee + 12
	if !(uint32(av^-1) < uint32(b3)) {
		a8 = b3 + av
		goto aD
	}
	e = -4
	goto b
a3:
	e = -4
	goto b
aE:
	b4 = 0
	goto aF
aG:
	ay = 0
	C = a8
a4:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	az = b + 24
	aA = b + 20
	aB = b + 16
	if az != 0 {
		goto a5
	}
a6:
	if aA != 0 {
		goto a7
	}
a8:
	if aB != 0 {
		goto a9
	}
ba:
	ba = -6
	if c == 0 {
		V = ba
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb == 0 {
		V = ba
		goto n
	}
	if ay != 0 {
		goto bb
	}
	aC = bb
bc:
	if az != 0 {
		goto bd
	}
be:
	if aA != 0 {
		goto bf
	}
bg:
	bd = 0
	if aB == bd {
		V = bd
		goto n
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ei
	V = bd
n:
	if V != 0 {
		N = C
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if be == 0 {
		N = C
		goto o
	}
	b8 = 9158334
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if b9 == 0 {
		goto bh
	}
	bf = be + 1
	L = b8
	bg = 8
	W = b9
bi:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if W != ca {
		aD = L
		aE = W
		goto B
	}
	if ca == 0 {
		aD = L
		aE = W
		goto B
	}
	if bg == 0 {
		aD = L
		aE = W
		goto B
	}
	bh = 1
	cb = L + bh
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cc != 0 {
		bf = bf + bh
		L = cb
		bg = bg - bh
		W = cc
		goto bi
	}
	aD = cb
	aE = 0
B:
	cd = aD
	ce = aE
bj:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ce-ej != 0 {
		N = C
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ek == 0 {
		N = C
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cf = el + 12
	if uint32(C^-1) < uint32(cf) {
		goto a3
	}
	N = C + cf
o:
	cg = ay + 1
	if c == 0 {
		goto bk
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = em
bl:
	if uint32(cg) < uint32(ch) {
		ay = cg
		C = N
		goto a4
	}
	bi = N
	goto aH
a5:
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	goto ba
bb:
	b5 = bb
	b6 = ay
bm:
	bc = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if bc == 0 {
		V = ba
		goto n
	}
	b7 = b6 - 1
	if b7 != 0 {
		b5 = bc
		b6 = b7
		goto bm
	}
	aC = bc
	goto bc
bd:
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(az))) = eg
	goto be
bf:
	eh = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh
	goto bg
bh:
	cd = b8
	ce = 0
	goto bj
bk:
	ch = 0
	goto bl
aI:
	e = -3
	goto b
G:
	Fn9443(m, d)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	e = -2
	goto b
bn:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn9443(m, fS)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	fU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(x))) = fU
	e = 0
	goto b
d:
	bk = z
	goto I
aL:
	cn = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if cn != 0 {
		aI = cn
		goto aK
	}
	Z = aH
	goto j
H:
	r = 0
	eD = 8627148
	if c == 0 {
		ab = r
		goto p
	}
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if eE == 0 {
		ab = r
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr == 0 {
		ab = r
		goto p
	}
	aL = cr
bo:
	eF = *(*int32)(unsafe.Add(a, uint32(aL)))
	eG = Fn28015(m, eF, eD)
	a = m.M
	if eG != 0 {
		goto bp
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ab = eH
p:
	if ab == 0 {
		z = r
		goto d
	}
	if uint32(Y) < 18 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if eI != 1951945833 {
		goto q
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(y)))
	f9 = *(*int64)(unsafe.Add(a, uint32(j+16)))
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(j+24))))
	if f8^3345452570176671064|(f9^7888105760317465697)|(ga^112) != 0 {
		goto q
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if eJ != 0 {
		goto q
	}
	bk = 1
	goto I
aN:
	cq = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if cq != 0 {
		aK = cq
		goto aM
	}
	aa = aJ
	goto k
bp:
	cs = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if cs != 0 {
		aL = cs
		goto bo
	}
	ab = r
	goto p
q:
	if uint32(Y) < 21 {
		z = r
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if eK != 1951945850 {
		z = r
		goto d
	}
	gb = *(*int64)(unsafe.Add(a, uint32(y)))
	gc = *(*int64)(unsafe.Add(a, uint32(j+16)))
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(j+24))))
	if gb^7381244140190130514|(gc^7309475734889000041)|(gd^32) != 0 {
		z = r
		goto d
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(y)+17)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(j+27))))
	if eL^28024|(eM^112) != 0 {
		z = r
		goto d
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	z = base.B2i32(eN == 0)
	goto d
aO:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aG != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ct + aG
	goto aP
bq:
	base.MemoryCopy(m, d+ct, j, aG)
	goto br
l:
	fR = *(*int32)(unsafe.Add(a, uint32(D)))
	if fR != 1145980233 {
		aF = a5
		X = X + aG
		goto aJ
	}
	goto bn
J:
	e6 = 8972569
	aQ = b + 28
	aR = 0
	if aQ != 0 {
		goto bs
	}
bt:
	if c == 0 {
		F = aR
		goto r
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if e7 == 0 {
		F = aR
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if cD == 0 {
		F = aR
		goto r
	}
	ad = cD
bu:
	e8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	e9 = Fn28015(m, e8, e6)
	a = m.M
	if e9 != 0 {
		goto bv
	}
	if aQ != 0 {
		goto bw
	}
bx:
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	F = fb
r:
	if F == 0 {
		goto L
	}
	G = b + 24
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto by
	}
	fc = *(*int32)(unsafe.Add(a, uint32(G)))
	cF = 8
	*(*int32)(unsafe.Add(a, uint32(d+fc))) = int32(uint32((s^base.I32_rotr(s, int32(16)))&-16711936)>>(uint(cF)%32)) ^ base.I32_rotr(s, cF)
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	fe = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d+fd)+4)) = fe
	if s == 0 {
		goto M
	}
	if s == 0 {
		goto M
	}
	ff = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryCopy(m, d+ff+8, F, s)
M:
	aS = 0
	fg = Fn13342(m, aS, aS, aS)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	cG = 4
	bo = Fn13342(m, fg, d+fh+cG, s+cG)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(G)))
	cH = 8
	*(*int32)(unsafe.Add(a, uint32(d+fi+s)+8)) = int32(uint32((bo^base.I32_rotr(bo, int32(16)))&-16711936)>>(uint(cH)%32)) ^ base.I32_rotr(bo, cH)
	fj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = s + fj + 12
	bp = aS
bz:
	if bp == 0 {
		goto L
	}
	Fn9443(m, d)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	e = bp
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	goto aR
aT:
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if cv != 0 {
		ac = cv
		goto aS
	}
	h = aN
	goto m
aU:
	eT = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = eT
	goto aV
aW:
	cz = 8495990
	goto aX
aY:
	bn = -6
	goto aZ
L:
	fl = 8627148
	aT = b + 28
	aU = 0
	if aT != 0 {
		goto bA
	}
bB:
	if c == 0 {
		i = aU
		goto s
	}
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if fm == 0 {
		i = aU
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if cI == 0 {
		i = aU
		goto s
	}
	ae = cI
bC:
	fn = *(*int32)(unsafe.Add(a, uint32(ae)))
	fo = Fn28015(m, fn, fl)
	a = m.M
	if fo != 0 {
		goto bD
	}
	if aT != 0 {
		goto bE
	}
bF:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	i = fq
s:
	if i == 0 {
		goto N
	}
	H = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cK = 8627148
	bq = 0
	cL = Fn28022(m, cK)
	a = m.M
	cM = cL + 17
	if uint32(o) <= uint32(cM) {
		aV = bq
		goto C
	}
	gh = *(*int64)(unsafe.Add(a, uint32(i)))
	gi = *(*int64)(unsafe.Add(a, uint32(i+8)))
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if gh^7381244140190130514|(gi^7309475734889000041)|(gj^32) != 0 {
		aV = bq
		goto C
	}
	fr = Fn28009(m, i+17, cK, cL)
	a = m.M
	if fr != 0 {
		aV = bq
		goto C
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i+cM))))
	aV = base.B2i32(fs == 0)
C:
	if aV != 0 {
		goto bG
	}
	cN = 8495995
bH:
	if i == 0 {
		goto bI
	}
	ft = *(*int32)(unsafe.Add(a, uint32(H)))
	cO = 8
	*(*int32)(unsafe.Add(a, uint32(d+ft))) = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(cO)%32)) ^ base.I32_rotr(o, cO)
	fu = *(*int32)(unsafe.Add(a, uint32(H)))
	fv = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(d+fu)+4)) = fv
	if o == 0 {
		goto O
	}
	if o == 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(H)))
	base.MemoryCopy(m, d+fw+8, i, o)
O:
	aW = 0
	fx = Fn13342(m, aW, aW, aW)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	cP = 4
	br = Fn13342(m, fx, d+fy+cP, o+cP)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(H)))
	cQ = 8
	*(*int32)(unsafe.Add(a, uint32(d+fz+o)+8)) = int32(uint32((br^base.I32_rotr(br, int32(16)))&-16711936)>>(uint(cQ)%32)) ^ base.I32_rotr(br, cQ)
	fA = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o + fA + 12
	bs = aW
bJ:
	if bs == 0 {
		goto N
	}
	Fn9443(m, d)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	e = bs
	goto b
bs:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	goto bt
bv:
	cE = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if cE != 0 {
		ad = cE
		goto bu
	}
	F = aR
	goto r
bw:
	fa = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fa
	goto bx
by:
	bp = -6
	goto bz
N:
	if c == 0 {
		goto bK
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = fC
bL:
	if cR == 0 {
		goto bM
	}
	aX = 0
bN:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	aY = b + 20
	aZ = b + 16
	a0 = b + 12
	if aY != 0 {
		goto bO
	}
bP:
	if aZ != 0 {
		goto bQ
	}
bR:
	if a0 != 0 {
		goto bS
	}
bT:
	bu = -6
	if c == 0 {
		af = bu
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv == 0 {
		af = bu
		goto t
	}
	if aX != 0 {
		goto bU
	}
	a1 = bv
bV:
	if aY != 0 {
		goto bW
	}
bX:
	if aZ != 0 {
		goto bY
	}
bZ:
	bx = 0
	if a0 == bx {
		af = bx
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = fF
	af = bx
t:
	if af != 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if by == 0 {
		goto u
	}
	cV = 9158334
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if cW == 0 {
		goto b0
	}
	bz = by + 1
	O = cV
	bA = 8
	ag = cW
b1:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ag != cX {
		a2 = O
		a3 = ag
		goto D
	}
	if cX == 0 {
		a2 = O
		a3 = ag
		goto D
	}
	if bA == 0 {
		a2 = O
		a3 = ag
		goto D
	}
	bB = 1
	cY = O + bB
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if cZ != 0 {
		bz = bz + bB
		O = cY
		bA = bA - bB
		ag = cZ
		goto b1
	}
	a2 = cY
	a3 = 0
D:
	c0 = a2
	c1 = a3
b2:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if c1-fG != 0 {
		goto u
	}
	I = b + 24
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c2 == 0 {
		goto b3
	}
	fH = *(*int32)(unsafe.Add(a, uint32(I)))
	c3 = 8
	*(*int32)(unsafe.Add(a, uint32(d+fH))) = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(c3)%32)) ^ base.I32_rotr(t, c3)
	fI = *(*int32)(unsafe.Add(a, uint32(I)))
	fJ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(d+fI)+4)) = fJ
	if t == 0 {
		goto P
	}
	if t == 0 {
		goto P
	}
	fK = *(*int32)(unsafe.Add(a, uint32(I)))
	base.MemoryCopy(m, d+fK+8, c2, t)
P:
	a4 = 0
	fL = Fn13342(m, a4, a4, a4)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	c4 = 4
	bC = Fn13342(m, fL, d+fM+c4, t+c4)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(I)))
	c5 = 8
	*(*int32)(unsafe.Add(a, uint32(d+fN+t)+8)) = int32(uint32((bC^base.I32_rotr(bC, int32(16)))&-16711936)>>(uint(c5)%32)) ^ base.I32_rotr(bC, c5)
	fO = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = t + fO + 12
	bD = a4
b4:
	if bD == 0 {
		goto u
	}
	Fn9443(m, d)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	e = bD
	goto b
bA:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	goto bB
bD:
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cJ != 0 {
		ae = cJ
		goto bC
	}
	i = aU
	goto s
bE:
	fp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(aT))) = fp
	goto bF
bG:
	cN = 8495990
	goto bH
bI:
	bs = -6
	goto bJ
bK:
	cR = 0
	goto bL
bM:
	a5 = 1
	goto l
b5:
	a5 = c6
	goto l
u:
	c6 = 1
	c7 = aX + c6
	if c == 0 {
		goto b6
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = fQ
b7:
	if uint32(c7) < uint32(c8) {
		aX = c7
		goto bN
	}
	goto b5
bO:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	goto bT
bU:
	cS = bv
	cT = aX
b8:
	bw = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	if bw == 0 {
		af = bu
		goto t
	}
	cU = cT - 1
	if cU != 0 {
		cS = bw
		cT = cU
		goto b8
	}
	a1 = bw
	goto bV
bW:
	fD = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = fD
	goto bX
bY:
	fE = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fE
	goto bZ
b0:
	c0 = cV
	c1 = 0
	goto b2
b3:
	bD = -6
	goto b4
b6:
	c8 = 0
	goto b7
}
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, f, ci, p, e, g, af, z, q, aX, ag, aY, A, cj, aZ, a0 int32
	var ck, a1, B, a2, ah, a3, C, cl, a4, ai, cm, cn, co, a5, D, r int32
	var a6, aj, a7, E, cp, a8, a9, cq, ba, F, bb, ak, bc, G, cr, bd int32
	var be, cs, al, ct, bf, j, h, am, bg, bh, H, bi, an, bj, bk, n int32
	var bl, I, bm, bn, bo, bp, ao, ap, aq, b, J, bq, s, br, ar, bs int32
	var K, cu, bt, bu, cv, bv, L, bw, as, bx, N, cw, by, at, cx, cy int32
	var cz, au, O, av, P, bz, aw, bA, Q, cA, bB, bC, cB, bD, R, bE int32
	var ax, bF, S, cC, bG, ay, cD, cE, cF, cG, cH, t, bH, az, aA, bI int32
	var T, cI, bJ, bK, cJ, k, bL, U, cK, aB, bM, aC, aD, bN, V, cL int32
	var bO, aE, cM, cN, cO, w, x, bP, bQ, l, i, aF, bR, bS, W, bT int32
	var aG, bU, bV, o, bW, X, bX, bY, bZ, b0, aH, aI, aJ, c, b1, aK int32
	var aL, b2, Y, cP, b3, aM, cQ, cR, cS, cT, cU, b4, aN, aO, b5, Z int32
	var cV, b6, aP, cW, cX, cY, cZ, c0, c1, aa, ab, u, y, aQ, b7, c2 int32
	var c3, aR, aS, v, c4, b8, aT, aU, b9, ac, c5, ca, cb, c6, cc, ad int32
	var cd, aV, ce, ae, c7, cf, cg, c8, aW, c9, d int32
	ch = m.G0
	f = ch - 16
	m.G0 = f
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 5
	p = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	if uint32(l3) <= uint32(p) {
		goto o
	}
	e = p
	g = p
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch af {
	case 0:
		goto q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11:
		goto r
	case 10, 12, 13:
		goto s
	default:
	}
	if af == 92 {
		goto t
	}
r:
	a5 = base.I32_extend8_s(af)
	if ci&255 == a5&255 {
		goto u
	}
	if 0 <= a5 {
		w = e
		x = g
		goto e
	}
	bf = f + 12
	j = *(*int32)(unsafe.Add(a, uint32(bf)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(h) <= 223 {
		goto v
	}
	if uint32(h) <= 239 {
		goto w
	}
	n = 2097151
	if 244 < uint32(h) {
		b = n
		goto c
	}
	bl = j + 3
	if uint32(l3) <= uint32(bl) {
		b = n
		goto c
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	switch h - 240 {
	case 0:
		goto x
	default:
	case 4:
		goto y
	}
	if -65 < I {
		b = n
		goto c
	}
h:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if -65 < bm {
		b = n
		goto c
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	if -65 < bn {
		b = n
		goto c
	}
	bo = 6
	bp = 63
	ao = bn
	ap = 4
	aq = (h<<(uint(bo)%32)&448|I&bp)<<12 | bm&bp<<(uint(bo)%32)
i:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap + j
	b = aq | ao&63
c:
	if b == 2097151 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b&2095104 != 55296 {
		u = au
		y = g
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = au - g
	if 4 <= av {
		goto A
	}
	R = O
B:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bE-R) <= 3 {
		goto C
	}
	ay = R
D:
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+2)) = uint8(cD)
	cE = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cF + 3
	ab = au
j:
	u = ab
	y = ab
f:
	if uint32(u) < uint32(l3) {
		e = u
		g = y
		goto p
	}
	aQ = u
	b7 = y
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3119(m, c2, aQ, 2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aR = aQ
	aS = b7
F:
	v = aR - aS
	if v <= 0 {
		goto G
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b8-aT) <= uint32(v) {
		goto H
	}
	cb = aT
I:
	if v != 0 {
		goto J
	}
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cc = c6 + v
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cc
	ad = cc
L:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(cd) <= uint32(ad) {
		goto M
	}
	cg = ad
N:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(c8)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aW
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aW
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c9 - aW
	d = aR
b:
	m.G0 = f + 16
	return d
o:
	aQ = p
	b7 = p
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	ab = aa
	goto j
k:
	c0 = Fn3086(m, l0, k, l3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aa = c0
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
S:
	if 0 <= base.I32_extend8_s(bL) {
		goto k
	}
	bQ = f + 12
	l = *(*int32)(unsafe.Add(a, uint32(bQ)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(i) <= 223 {
		goto T
	}
	if uint32(i) <= 239 {
		goto U
	}
	o = 2097151
	if 244 < uint32(i) {
		c = o
		goto d
	}
	bW = l + 3
	if uint32(l3) <= uint32(bW) {
		c = o
		goto d
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	switch i - 240 {
	case 0:
		goto V
	default:
	case 4:
		goto W
	}
	if -65 < X {
		c = o
		goto d
	}
l:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if -65 < bX {
		c = o
		goto d
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	if -65 < bY {
		c = o
		goto d
	}
	bZ = 6
	b0 = 63
	aH = bY
	aI = 4
	aJ = (i<<(uint(bZ)%32)&448|X&b0)<<12 | bX&b0<<(uint(bZ)%32)
m:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aI + l
	c = aJ | aH&63
d:
	if c == 2097151 {
		goto X
	}
	if c&2095104 != 55296 {
		goto Y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b4-aN) <= 3 {
		goto Z
	}
	aP = aN
aa:
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(cW)
	cX = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cY + 3
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = cZ
	goto j
e:
	bP = w + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bP
	u = bP
	y = x
	goto f
t:
	t = e - g
	if 0 < t {
		goto ab
	}
ac:
	k = e + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	if uint32(l3) <= uint32(k) {
		goto k
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bL {
	case 0:
		goto ad
	default:
		goto S
	case 10, 12:
		goto n
	case 13:
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
s:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3119(m, cG, e, 7)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 6
	aR = e
	aS = g
	goto F
q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = e - g
	if 0 < q {
		goto an
	}
	B = z
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a2-B) <= 3 {
		goto ap
	}
	ai = B
aq:
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(ai)+2)) = uint8(cm)
	cn = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(cn)
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = co + 3
	w = e
	x = e + 1
	goto e
an:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aX-z) <= uint32(q) {
		goto ar
	}
	a0 = z
as:
	if q != 0 {
		goto at
	}
au:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a1 = ck + q
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a1
	B = a1
	goto ao
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = q + (aX - ag) + 1024
	A = Fn3535(m, ag, aY)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if A == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A + aY
	aZ = A + (z - ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aZ
	a0 = aZ
	goto as
a:
	return 0
at:
	base.MemoryCopy(m, a0, g, q)
	goto au
ap:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a3 = a2 - ah + 1027
	C = Fn3535(m, ah, a3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if C == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C + a3
	a4 = C + (B - ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a4
	ai = a4
	goto aq
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = e - g
	if 0 < r {
		goto av
	}
	F = D
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bb) <= uint32(F) {
		goto ax
	}
	be = F
ay:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cs)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = al
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ct - al
	d = e + 1
	goto b
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a6-D) <= uint32(r) {
		goto az
	}
	a9 = D
aA:
	if r != 0 {
		goto aB
	}
aC:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ba = cq + r
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ba
	F = ba
	goto aw
az:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = r + (a6 - aj) + 1024
	E = Fn3535(m, aj, a7)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if E == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E + a7
	a8 = E + (D - aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
	a9 = a8
	goto aA
aB:
	base.MemoryCopy(m, a9, g, r)
	goto aC
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bc = bb - ak + 1024
	G = Fn3535(m, ak, bc)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if G == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G + bc
	bd = G + (F - ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	be = bd
	goto ay
v:
	am = 2097151
	if uint32(h) < 194 {
		b = am
		goto c
	}
	bg = j + 1
	if uint32(l3) <= uint32(bg) {
		b = am
		goto c
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if -65 < bh {
		b = am
		goto c
	}
	ao = bh
	ap = 2
	aq = h << 6 & 1984
	goto i
w:
	H = 2097151
	bi = j + 2
	if uint32(l3) <= uint32(bi) {
		b = H
		goto c
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if h == 224 {
		goto aD
	}
	if -65 < an {
		b = H
		goto c
	}
aE:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	if -65 < bj {
		b = H
		goto c
	}
	bk = 6
	ao = bj
	ap = 3
	aq = (h<<(uint(bk)%32)&960 | an&63) << (uint(bk) % 32)
	goto i
aD:
	if 224 <= uint32((an - -64)&255) {
		goto aE
	}
	b = H
	goto c
y:
	if I <= -113 {
		goto h
	}
	b = n
	goto c
x:
	if 208 <= uint32((I - -64)&255) {
		goto h
	}
	b = n
	goto c
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = bq - g
	if 0 < s {
		goto aF
	}
	L = J
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bw-L) <= 3 {
		goto aH
	}
	at = L
aI:
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(at)+2)) = uint8(cx)
	cy = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cz + 3
	aa = bq + 1
	goto g
aF:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(br-J) <= uint32(s) {
		goto aJ
	}
	bu = J
aK:
	if s != 0 {
		goto aL
	}
aM:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bv = cv + s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bv
	L = bv
	goto aG
aJ:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bs = s + (br - ar) + 1024
	K = Fn3535(m, ar, bs)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if K == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = K + bs
	bt = K + (J - ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bt
	bu = bt
	goto aK
aL:
	base.MemoryCopy(m, bu, g, s)
	goto aM
aH:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = bw - as + 1027
	N = Fn3535(m, as, bx)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if N == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N + bx
	by = N + (L - as)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
	at = by
	goto aI
A:
	P = av - 3
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bz-O) <= uint32(P) {
		goto aN
	}
	bC = O
aO:
	if P != 0 {
		goto aP
	}
aQ:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bD = cB + P
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bD
	R = bD
	goto B
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = av + (bz - aw) + 1021
	Q = Fn3535(m, aw, bA)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if Q == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Q + bA
	bB = Q + (O - aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
	bC = bB
	goto aO
aP:
	base.MemoryCopy(m, bC, g, P)
	goto aQ
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bF = bE - ax + 1027
	S = Fn3535(m, ax, bF)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if S == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = S + bF
	bG = S + (R - ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bG
	ay = bG
	goto D
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bH-az) <= uint32(t) {
		goto aR
	}
	bK = az
aS:
	if t != 0 {
		goto aT
	}
aU:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cJ + t
	goto ac
aR:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bI = t + (bH - aA) + 1024
	T = Fn3535(m, aA, bI)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if T == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T + bI
	bJ = T + (az - aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	bK = bJ
	goto aS
aT:
	base.MemoryCopy(m, bK, g, t)
	goto aU
n:
	w = k
	x = e + 2
	goto e
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bM-aC) <= 3 {
		goto aV
	}
	aE = aC
aW:
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(aE)+2)) = uint8(cM)
	cN = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cO + 3
	goto n
ae:
	U = e + 2
	if uint32(l3) <= uint32(U) {
		goto aX
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cK == 10 {
		goto aY
	}
	aB = k
aZ:
	w = aB
	x = aB + 1
	goto e
aX:
	w = k
	x = e + 2
	goto e
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	aB = U
	goto aZ
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bN = bM - aD + 1027
	V = Fn3535(m, aD, bN)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if V == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = V + bN
	bO = V + (aC - aD)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO
	aE = bO
	goto aW
T:
	aF = 2097151
	if uint32(i) < 194 {
		c = aF
		goto d
	}
	bR = l + 1
	if uint32(l3) <= uint32(bR) {
		c = aF
		goto d
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	if -65 < bS {
		c = aF
		goto d
	}
	aH = bS
	aI = 2
	aJ = i << 6 & 1984
	goto m
U:
	W = 2097151
	bT = l + 2
	if uint32(l3) <= uint32(bT) {
		c = W
		goto d
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if i == 224 {
		goto a0
	}
	if -65 < aG {
		c = W
		goto d
	}
a1:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	if -65 < bU {
		c = W
		goto d
	}
	bV = 6
	aH = bU
	aI = 3
	aJ = (i<<(uint(bV)%32)&960 | aG&63) << (uint(bV) % 32)
	goto m
a0:
	if 224 <= uint32((aG - -64)&255) {
		goto a1
	}
	c = W
	goto d
W:
	if X <= -113 {
		goto l
	}
	c = o
	goto d
V:
	if 208 <= uint32((X - -64)&255) {
		goto l
	}
	c = o
	goto d
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b1-aK) <= 3 {
		goto a2
	}
	aM = aK
a3:
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(aM)+2)) = uint8(cQ)
	cR = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cS + 3
	cT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = cT + 1
	goto g
a2:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b2 = b1 - aL + 1027
	Y = Fn3535(m, aL, b2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if Y == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y + b2
	b3 = Y + (aK - aL)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b3
	aM = b3
	goto a3
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = cU
	y = k
	goto f
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b5 = b4 - aO + 1027
	Z = Fn3535(m, aO, b5)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if Z == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z + b5
	b6 = Z + (aN - aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b6
	aP = b6
	goto aa
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ad = c4
	goto L
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = v + (b8 - aU) + 1024
	ac = Fn3535(m, aU, b9)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if ac == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ac + b9
	ca = ac + (aT - aU)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ca
	cb = ca
	goto I
J:
	base.MemoryCopy(m, cb, aS, v)
	goto K
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ce = cd - aV + 1024
	ae = Fn3535(m, aV, ce)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if ae == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ae + ce
	cf = ae + (ad - aV)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cf
	cg = cf
	goto N
}
func Fn6461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, cv, b, cw, bc, cx, bd, be, cy, E, bf, cz, z, cA, F, cB int32
	var cC, ao, ap, aq, cD, cE, bg, cF, G, r, H, cG, bh, cH, Z, cI int32
	var bi, cJ, cK, bj, d, I, u, ar, l, bk, bl, as, cL, A, aa, v int32
	var at, bm, bn, bo, au, cM, cN, cO, cP, bp, cQ, bq, av, br, cR, cS int32
	var bs, cT, cU, w, aw, bt, cV, cW, ax, cX, bu, cY, cZ, bv, c0, c1 int32
	var k, q, c, n, c2, J, c3, c4, bw, c5, c6, c7, c8, c9, da, bx int32
	var db, by, bz, dc, bA, bB, dd, de, df, bC, g, bD, dg, dh, di, e int32
	var bE, bF, bG, ay, dj, bH, dk, s, K, dl, az, dm, aA, aB, aC, bI int32
	var dn, bJ, L, ab, do, aD, dp, bK, aE, ac, aF, aG, bL, dq, bM, N int32
	var dr, O, bN, t, aH, ds, aI, aJ, aK, bO, dt, bP, P, aL, du, aM int32
	var aN, aO, bQ, dv, bR, Q, ad, dw, aP, dx, bS, aQ, ae, aR, aS, bT int32
	var dy, bU, R, bV, bW, dz, dA, aT, dB, dC, bX, dD, bY, dE, S, aU int32
	var aV, dF, x, o, dG, af, dH, aW, dI, bZ, dJ, b0, dK, dL, dM, dN int32
	var dO, y, b1, ag, T, b2, b3, U, b4, b5, V, B, ah, dP, aX, dQ int32
	var aY, aZ, a0, b6, dR, b7, W, ai, dS, a1, dT, b8, a2, aj, a3, a4 int32
	var b9, dU, ca, X, a5, a6, C, Y, cb, i, ak, dV, dW, dX, a7, cc int32
	var al, dY, dZ, d0, d1, d2, d3, d4, d5, D, d6, d7, d8, cd, ce, d9 int32
	var cf, a8, am, an, ea, eb, ec, ed, cg, ee, ef, ch, eg, ci, cj, eh int32
	var ei, a9, ej, ba, ck, ek, el, em, en, eo, ep, cl, eq, er, cm, cn int32
	var co, cp, es, et, eu, ev, cq, cr, ew, ex, f, h, ey, bb, ez, cs int32
	var eA, ct, eB, cu, eC, j int32
	_ = c7
	p = 0
	cv = m.G0
	b = cv - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if l1 == p {
		goto S
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bd == 10 {
		goto T
	}
	E = l1
	bf = bd
U:
	switch bf&255 - 4 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	z = Fn11650(m, E)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if z == 0 {
		goto X
	}
	F = Fn7835(m, z, 3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	cC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cC&64 != 0 {
		goto Y
	}
	ao = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = int32(uint32(ao) >> 8)
	aq = b + 88
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cD&64 != 0 {
		G = aq
		r = F
		H = ap
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	bg = cE - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		G = aq
		r = F
		H = ap
		goto s
	}
	Fn9443(m, z)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	G = aq
	r = F
	H = ap
s:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cG != 0 {
		goto aa
	}
	if l3 != 0 {
		goto ab
	}
	bh = 8468804
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn11882(m, 8826043, b - -64)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Z = 25638072
	if G != b+88 {
		j = Z
		goto d
	}
	if H&255 == 0 {
		j = Z
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	bi = cI - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		j = Z
		goto d
	}
	Fn9443(m, r)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	j = Z
d:
	m.G0 = b + 112
	return j
t:
	l = l0 - 72
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk != 0 {
		goto ad
	}
ae:
	as = 0
	Fn11878(m, as, 8895068, as)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	A = as
af:
	aa = l0 - 56
	v = 1
	at = l0 - 44
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	switch bm {
	case 0:
		w = A
		goto C
	default:
	case 2:
		k = 0
		q = v
		c = A
		n = u
		goto f
	case 3:
		goto ag
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if bq != 0 {
		goto ah
	}
ai:
	br = 0
	Fn11878(m, br, 8895068, br)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
aj:
	if u == 0 {
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if cX != 1 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	bv = Fn12508(m, A, cY, cZ+16, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bv)+44))
	k = c1
	q = v
	c = bv
	n = 1
f:
	if l2 == 0 {
		e = p
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch c2 - 1 {
	case 0, 1, 2, 3, 4:
		goto am
	case 5:
		goto an
	default:
	case 7:
		goto ao
	}
ap:
	if d != b+88 {
		goto u
	}
	if ar&255 == 0 {
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	bx = da - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto u
	}
	Fn9443(m, I)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
u:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if by == 10 {
		goto aq
	}
	bA = l2
	bB = by
ar:
	switch bB&255 - 2 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8, 9, 13, 15:
		goto aA
	case 10:
		goto aB
	case 11:
		goto aC
	case 12:
		goto aD
	case 14:
		goto aE
	case 16:
		goto aF
	case 17:
		goto aG
	default:
		bC = 8710982
	}
aH:
	g = bC
b:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	if n == 1 {
		goto aI
	}
	bD = 8549627
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	Fn11880(m, 8680275, b+48)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	j = 25638072
	goto d
S:
	cw = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if cw != 3 {
		goto aK
	}
	bc = 0
	Fn11878(m, bc, 8442975, bc)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	j = 25638072
	goto d
aK:
	d = 0
	I = p
	u = p
	ar = p
	goto t
a:
	return 0
V:
	cK = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if cK == 3 {
		goto aL
	}
	bj = 0
aM:
	d = E
	I = p
	u = bj
	ar = p
	goto t
W:
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	G = E
	r = cz
	H = p
	goto s
T:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	E = be + 8
	bf = cy
	goto U
X:
	j = 25638072
	goto d
Y:
	ao = 6
	goto Z
aa:
	d = G
	I = r
	u = l3
	ar = H
	goto t
ab:
	bh = 8786714
	goto ac
aL:
	bj = l3
	goto aM
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		A = bl
		goto af
	}
	goto ae
C:
	if w == 0 {
		goto aj
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if d != 0 {
		goto aN
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bt == 0 {
		goto aO
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if cV != 9 {
		k = aw
		q = v
		c = w
		n = u
		goto f
	}
	Fn11882(m, 8442975, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	j = 25638072
	goto d
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if bn != 0 {
		goto aP
	}
aQ:
	au = 0
	Fn11878(m, au, 8895068, au)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bp = au
aR:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = bp
	q = base.B2i32(cQ == 0)
	c = A
	n = 1
	goto f
aS:
	cN = *(*int32)(unsafe.Add(a, uint32(bo)+44))
	cO = Fn6406(m, l, cN, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bp = cO
	goto aR
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 0 {
		goto aS
	}
	goto aQ
aT:
	if bm == 1 {
		goto aU
	}
	bs = av
aV:
	cT = Fn6406(m, l, bs, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	w = cT
	goto C
ah:
	av = *(*int32)(unsafe.Add(a, uint32(bq)))
	if av != 0 {
		goto aT
	}
	goto ai
aU:
	cS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bs = cS
	goto aV
aN:
	k = aw
	q = v
	c = w
	n = u
	goto f
aO:
	k = aw
	q = v
	c = w
	n = u
	goto f
ak:
	ax = 0
	k = ax
	q = v
	c = ax
	n = ax
	goto f
al:
	bu = 0
	k = bu
	q = v
	c = bu
	n = 1
	goto f
g:
	if c == 0 {
		goto aW
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bE == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bF == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if bG == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if ay == 0 {
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bH = dj + 1
	if bH == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bH
h:
	if n == 1 {
		goto aX
	}
	if d != 0 {
		goto aY
	}
aZ:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dA == 2 {
		goto a0
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if dC == 0 {
		goto a1
	}
	if d == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = b + 108
	aV = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if dF != 0 {
		goto a2
	}
	if S != 0 {
		U = 0
		goto v
	}
	if aU != 0 {
		b2 = c
		b3 = aV
		goto D
	}
	U = c
v:
	if U != 0 {
		i = U
		goto e
	}
	a9 = 0
a3:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ej != 4 {
		f = l2
		h = a9
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if base.B2i32(0 <= ba)&base.B2i32(ba <= ck) != 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ek
	Fn8929(m, 0, 2, 8440789, b+16)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= em {
		goto j
	}
	f = 25638072
	h = a9
c:
	if d != b+88 {
		goto w
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if ey == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ez = *(*int32)(unsafe.Add(a, uint32(bb)))
	cs = ez - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cs
	if cs != 0 {
		goto w
	}
	Fn9443(m, bb)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
w:
	if l4 != 0 {
		goto a4
	}
a5:
	if e == 0 {
		j = f
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ct&64 != 0 {
		j = f
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = eB - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		j = f
		goto d
	}
	if ct&128 != 0 {
		goto a6
	}
	Fn9443(m, e)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	j = f
	goto d
am:
	dh = Fn11655(m, l2)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	e = dh
	goto g
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	c6 = *(*int32)(unsafe.Add(a, _consts[17]))
	if c5 != c6 {
		goto ap
	}
	c7 = Fn6424(m, bw, b+72, 6)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = c9
	goto g
an:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if c3&64 != 0 {
		e = J
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c4 + 1
	e = J
	goto g
aF:
	bC = 8705109
	goto aH
at:
	g = 8780740
	goto b
as:
	g = 8800673
	goto b
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	g = 8493992
	goto b
aE:
	g = 8896023
	goto b
aD:
	g = 8891287
	goto b
ax:
	g = 8414685
	goto b
aC:
	g = 8839066
	goto b
aB:
	g = 8839331
	goto b
az:
	g = 8869551
	goto b
aw:
	g = 8758555
	goto b
av:
	g = 8494133
	goto b
au:
	g = 8459864
	goto b
ay:
	dd = *(*int32)(unsafe.Add(a, uint32(bA)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	g = df + 16
	goto b
aq:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	bA = bz + 8
	bB = dc
	goto ar
aI:
	bD = 8542692
	goto aJ
aW:
	f = l2
	h = 0
	goto c
E:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if es == 4 {
		goto a7
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = 16
	if e != 0 {
		goto a8
	}
	cr = 0
a9:
	ew = Fn12490(m, cp, ev+cq, cr)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	f = l2
	h = ew
	goto c
F:
	cm = 0
	cn = cm
	co = cm
	cp = c
	goto E
j:
	en = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto ba
	}
	cl = 0
bb:
	eq = Fn12500(m, en, eo, ep, cl)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	f = l2
	h = eq
	goto c
bc:
	if d == 0 {
		goto j
	}
	a9 = am
	goto a3
bd:
	ch = 0
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = 16
	if e != 0 {
		goto be
	}
	cj = ch
bf:
	eh = Fn12500(m, c, ch, eg+ci, cj)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	f = l2
	h = eh
	goto c
G:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto bg
	}
	cg = 0
bh:
	ee = Fn12500(m, eb, ec, ed, cg)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	f = l2
	h = ee
	goto c
H:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ea != 4 {
		goto bd
	}
	goto G
x:
	if n != 0 {
		goto bi
	}
	if an != 0 {
		goto bc
	}
	if d == 0 {
		goto G
	}
	goto H
I:
	a8 = cf
	am = 0
	an = c
	goto x
bj:
	cd = 0
	if Y < 2 {
		a8 = cd
		am = C
		an = cd
		goto x
	}
	ce = 0
	Fn8929(m, ce, 2, 9240960, ce)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	f = 25638072
	h = C
	goto c
e:
	if e == 0 {
		f = l2
		h = i
		goto c
	}
J:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ak != 0 {
		goto bk
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cc = 0
	al = e + 16
	if al == cc {
		D = cc
		goto y
	}
	if a7 == 0 {
		goto K
	}
	dY = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if dY == 13 {
		goto bl
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a7)+60))
	if d1 == 0 {
		goto K
	}
	d2 = Fn12651(m, al, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	D = d2
y:
	if D == 0 {
		f = l2
		h = i
		goto c
	}
	Fn12540(m, i, D)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.T0[d7].(func(*base.Module, int32))(m, D)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	f = l2
	h = i
	goto c
aX:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dk != 4 {
		goto bm
	}
	if k == 0 {
		goto F
	}
	s = 0
	K = k
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if dl < s {
		cf = s
		goto I
	}
	if q == 0 {
		goto bo
	}
bp:
	ab = *(*int32)(unsafe.Add(a, uint32(K)+36))
	do = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if aD == 0 {
		goto bq
	}
	if ab == 0 {
		O = s
		goto z
	}
br:
	if do != 0 {
		goto bs
	}
	bK = 8
bt:
	aE = *(*int32)(unsafe.Add(a, uint32(ab+bK)))
	if aD != 0 {
		goto bu
	}
	ac = 0
bv:
	if aE == ac {
		goto bw
	}
	if aE == 0 {
		goto bx
	}
	if ac == 0 {
		goto by
	}
	aF = aE
	aG = ac
bz:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bL != dq {
		goto bA
	}
	bM = 1
	if bL != 0 {
		aF = aF + bM
		aG = aG + bM
		goto bz
	}
	N = 1
k:
	if N == 0 {
		O = s
		goto z
	}
L:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == dr {
		i = K
		goto e
	}
	O = s + 1
z:
	bN = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if bN != 0 {
		s = O
		K = bN
		goto bn
	}
	cf = O
	goto I
bB:
	t = k
bC:
	if q == 0 {
		goto bD
	}
bE:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = du + 16
	if aL == aM {
		goto bF
	}
	if aL == 0 {
		goto bG
	}
	if aM == 0 {
		goto bH
	}
	aN = aL
	aO = aM
bI:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bQ != dv {
		goto bJ
	}
	bR = 1
	if bQ != 0 {
		aN = aN + bR
		aO = aO + bR
		goto bI
	}
	Q = 1
l:
	if Q == 0 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if aP == 0 {
		goto bK
	}
	if ad == 0 {
		goto A
	}
bL:
	if dw != 0 {
		goto bM
	}
	bS = 8
bN:
	aQ = *(*int32)(unsafe.Add(a, uint32(ad+bS)))
	if aP != 0 {
		goto bO
	}
	ae = 0
bP:
	if aQ == ae {
		goto bQ
	}
	if aQ == 0 {
		goto bR
	}
	if ae == 0 {
		goto bS
	}
	aR = aQ
	aS = ae
bT:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bT != dy {
		goto bU
	}
	bU = 1
	if bT != 0 {
		aR = aR + bU
		aS = aS + bU
		goto bT
	}
	R = 1
m:
	if R != 0 {
		i = t
		goto e
	}
A:
	bV = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if bV != 0 {
		t = bV
		goto bC
	}
	bW = 0
	a8 = bW
	am = bW
	an = c
	goto x
bm:
	if k != 0 {
		goto bB
	}
	goto F
bo:
	az = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	aA = dm + 16
	if az == aA {
		goto bV
	}
	if az == 0 {
		goto bW
	}
	if aA == 0 {
		goto bX
	}
	aB = az
	aC = aA
bY:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bI != dn {
		goto bZ
	}
	bJ = 1
	if bI != 0 {
		aB = aB + bJ
		aC = aC + bJ
		goto bY
	}
	L = 1
n:
	if L == 0 {
		O = s
		goto z
	}
	goto bp
bV:
	L = 1
	goto n
bW:
	L = 0
	goto n
bX:
	L = 0
	goto n
bZ:
	L = 0
	goto n
bq:
	if ab == 0 {
		goto L
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if dp != 0 {
		goto br
	}
	goto L
bs:
	bK = 12
	goto bt
bu:
	ac = aD + 16
	goto bv
bw:
	N = 1
	goto k
bx:
	N = 0
	goto k
by:
	N = 0
	goto k
bA:
	N = 0
	goto k
bD:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(aa)))
	aI = ds + 16
	if aH == aI {
		goto b0
	}
	if aH == 0 {
		goto b1
	}
	if aI == 0 {
		goto b2
	}
	aJ = aH
	aK = aI
b3:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bO != dt {
		goto b4
	}
	bP = 1
	if bO != 0 {
		aJ = aJ + bP
		aK = aK + bP
		goto b3
	}
	P = 1
o:
	if P == 0 {
		goto A
	}
	goto bE
b0:
	P = 1
	goto o
b1:
	P = 0
	goto o
b2:
	P = 0
	goto o
b4:
	P = 0
	goto o
bF:
	Q = 1
	goto l
bG:
	Q = 0
	goto l
bH:
	Q = 0
	goto l
bJ:
	Q = 0
	goto l
bK:
	if ad == 0 {
		i = t
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if dx != 0 {
		goto bL
	}
	i = t
	goto e
bM:
	bS = 12
	goto bN
bO:
	ae = aP + 16
	goto bP
bQ:
	R = 1
	goto m
bR:
	R = 0
	goto m
bS:
	R = 0
	goto m
bU:
	R = 0
	goto m
b5:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b4 == 0 {
		goto H
	}
	b5 = 0
	V = b5
	B = b4
	ah = b5
b6:
	dP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dP == 3 {
		C = V
		Y = ah
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = dQ + 16
	if aX == aY {
		goto b7
	}
	if aX == 0 {
		goto b8
	}
	if aY == 0 {
		goto b9
	}
	aZ = aX
	a0 = aY
ca:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if b6 != dR {
		goto cb
	}
	b7 = 1
	if b6 != 0 {
		aZ = aZ + b7
		a0 = a0 + b7
		goto ca
	}
	W = 1
p:
	if W == 0 {
		C = V
		Y = ah
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)+36))
	dS = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if a1 == 0 {
		goto cc
	}
	if ai != 0 {
		goto N
	}
	a5 = V
	a6 = 0
O:
	C = a5
	Y = ah + a6
M:
	cb = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if cb != 0 {
		V = C
		B = cb
		ah = Y
		goto b6
	}
	if Y != 1 {
		goto bj
	}
	i = C
	goto e
aY:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dz != 4 {
		goto b5
	}
	goto aZ
a0:
	aT = 0
	Fn11878(m, aT, 8786530, aT)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	f = 25638072
	h = aT
	goto c
a1:
	if d == 0 {
		goto cd
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX == 0 {
		goto ce
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	bY = 0
	Fn8929(m, bY, 2, 8440854, b+32)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f = 25638072
	h = bY
	goto c
cd:
	i = c
	goto e
ce:
	i = c
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(aU))) = b3
	U = b2
	goto v
q:
	if aU == 0 {
		U = T
		goto v
	}
	b2 = T
	b3 = ag
	goto D
cf:
	x = c
	o = aV
cg:
	if S < 0 {
		goto P
	}
	if o <= S {
		goto P
	}
	ag = o
	T = x
	goto q
a2:
	if c != 0 {
		goto cf
	}
	ag = aV
	T = 0
	goto q
ch:
	ag = y
	T = 0
	goto q
P:
	dG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dG != 1 {
		y = o
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aW == 0 {
		goto ci
	}
	if af == 0 {
		y = o
		goto i
	}
cj:
	if dH != 0 {
		goto ck
	}
	bZ = 8
cl:
	dJ = *(*int32)(unsafe.Add(a, uint32(af+bZ)))
	if aW != 0 {
		goto cm
	}
	b0 = 0
cn:
	dK = Fn12692(m, dJ, b0)
	a = m.M
	if dK == 0 {
		y = o
		goto i
	}
Q:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	switch dL - 1 {
	case 0:
		goto co
	case 1:
		goto R
	default:
		y = o
	}
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if b1 != 0 {
		x = b1
		o = y
		goto cg
	}
	goto ch
ci:
	if af == 0 {
		goto Q
	}
	dI = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if dI != 0 {
		goto cj
	}
	goto Q
ck:
	bZ = 12
	goto cl
cm:
	b0 = aW + 16
	goto cn
R:
	if S == o {
		goto cp
	}
	y = o + 1
	goto i
co:
	dM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dO = Fn12692(m, dM, dN+16)
	a = m.M
	if dO == 0 {
		y = o
		goto i
	}
	goto R
cp:
	ag = S
	T = x
	goto q
b7:
	W = 1
	goto p
b8:
	W = 0
	goto p
b9:
	W = 0
	goto p
cb:
	W = 0
	goto p
B:
	a5 = B
	a6 = 1
	goto O
N:
	if dS != 0 {
		goto cq
	}
	b8 = 8
cr:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai+b8)))
	if a1 != 0 {
		goto cs
	}
	aj = 0
ct:
	if a2 == aj {
		goto cu
	}
	if a2 == 0 {
		goto cv
	}
	if aj == 0 {
		goto cw
	}
	a3 = a2
	a4 = aj
cx:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if b9 != dU {
		goto cy
	}
	ca = 1
	if b9 != 0 {
		a3 = a3 + ca
		a4 = a4 + ca
		goto cx
	}
	X = 1
r:
	if X == 0 {
		a5 = V
		a6 = 0
		goto O
	}
	goto B
cc:
	if ai == 0 {
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if dT == 0 {
		goto B
	}
	goto N
cq:
	b8 = 12
	goto cr
cs:
	aj = a1 + 16
	goto ct
cu:
	X = 1
	goto r
cv:
	X = 0
	goto r
cw:
	X = 0
	goto r
cy:
	X = 0
	goto r
bk:
	Fn12516(m, ak)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if dW != 0 {
		goto J
	}
	Fn401(m, ak)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto J
K:
	d4 = Fn12651(m, al, 2)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	D = d4
	goto y
bl:
	dZ = Fn12651(m, al, 4)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	D = dZ
	goto y
bi:
	cn = a8
	co = am
	cp = an
	goto E
bg:
	cg = e + 16
	goto bh
be:
	cj = e + ci
	goto bf
ba:
	cl = e + 16
	goto bb
a7:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	Fn8929(m, 0, 2, 8440966, b)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	f = l2
	h = co
	goto c
a8:
	cr = e + cq
	goto a9
a4:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	goto a5
a6:
	Fn28045(m, e)
	a = m.M
	j = f
	goto d
}
func Fn7847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bX, dT, j, bY, dU, aH, dV, dW, bZ, b0, dX, g, aI, dY, dZ, b1 int32
	var b2, d0, h, aJ, d1, d2, b3, d3, d4, b4, b5, b6, d5, d6, aK, d7 int32
	var ab, d8, d9, ea, eb, ec, aL, ac, k, u, ad, o, c, b7, b8, b9 int32
	var ed, ca, ee, aM, ae, ef, aN, aO, aP, cb, cc, cd, aQ, ce, aR, cf int32
	var eg, eh, aS, ei, q, cg, v, aT, w, ch, ci, cj, K, aU, aw, ej int32
	var L, ck, ek, el, cl, em, cm, aV, aW, aX, aY, cn, en, aZ, co, a0 int32
	var G, af, eo, ep, cp, cq, eq, er, cr, N, a1, es, et, cs, eu, ev int32
	var ew, a2, ex, ey, b, ez, ct, ag, ax, cu, l, a3, eA, eB, eC, eD int32
	var eE, eF, eG, eH, ay, O, ah, eI, cv, eJ, eK, eL, eM, az, eN, cw int32
	var P, cx, d, i, eO, eP, cy, a4, cz, cA, eQ, cB, eR, a5, ai, eS int32
	var a6, a7, a8, cC, cD, cE, a9, cF, ba, cG, bb, eT, r, cH, x, bc int32
	var y, cI, cJ, cK, Q, bd, aA, eU, R, cL, eV, eW, cM, eX, cN, be int32
	var bf, bg, bh, cO, eY, bi, cP, bj, H, aj, eZ, e0, cQ, cR, e1, e2 int32
	var cS, S, ak, e3, e4, e5, e6, e7, bk, T, al, e8, cT, e9, fa, fb int32
	var fc, aB, fd, cU, bl, fe, ff, fg, bm, am, n, z, an, A, e, cV int32
	var cW, cX, fh, cY, fi, bn, ao, fj, bo, bp, bq, cZ, c0, c1, br, c2 int32
	var bs, c3, fk, fl, bt, fm, s, c4, B, bu, C, c5, c6, c7, U, bv int32
	var aC, fn, V, c8, fo, fp, c9, fq, da, bw, bx, by, bz, db, fr, bA int32
	var dc, bB, I, ap, fs, ft, dd, de, fu, fv, df, W, bC, bD, dg, fw int32
	var dh, aq, aD, bE, fx, di, fy, fz, D, dj, f, p, dk, fA, fB, dl int32
	var bF, dm, dn, fC, do, fD, bG, ar, fE, bH, bI, bJ, dp, dq, dr, bK int32
	var ds, bL, dt, bM, fF, t, du, E, bN, F, dv, dw, dx, X, bO, aE int32
	var fG, Y, dy, fH, fI, dz, fJ, dA, bP, bQ, bR, bS, dB, fK, bT, dC int32
	var bU, J, as, fL, fM, dD, dE, fN, fO, dF, Z, at, dG, fP, bV, bW int32
	var dH, fQ, fR, dI, aF, aa, au, fS, dJ, fT, fU, fV, fW, aG, fX, dK int32
	var fY, fZ, f0, f1, av, f2, f3, f4, f5, dL, dM, f6, f7, dN, dO, dP int32
	var dQ, dR, dS, f8 int32
	_, _, _, _ = ea, ev, fZ, f6
	bX = 0
	dT = m.G0
	j = dT - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 2147483647
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bY&-2 != 2 {
		goto B
	}
	aH = l0 + 48
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dV == 6 {
		goto C
	}
	bZ = 1
	b0 = Fn9547(m, aH, bZ)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if b0 == 0 {
		dN = aH
		dO = bZ
		goto q
	}
	g = b0
D:
	aI = l0 - -64
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dY == 6 {
		goto E
	}
	b1 = 2
	b2 = Fn9547(m, aI, b1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if b2 == 0 {
		dN = aI
		dO = b1
		goto q
	}
	h = b2
F:
	if bY == 2 {
		goto l
	}
	aJ = l0 + 80
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if d1 == 4 {
		goto G
	}
	b3 = 3
	d3 = Fn9553(m, aJ, j+28, b3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		goto l
	}
	b4 = aJ
	b5 = b3
	b6 = 9
H:
	dP = b6
	dQ = b4
	dR = b5
	dS = 0
I:
	Fn9530(m, dP, dR, 0, dS, dQ)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
b:
	m.G0 = j + 32
	return
q:
	dP = 9
	dQ = dN
	dR = dO
	dS = 4
	goto I
l:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d5 == 0 {
		goto J
	}
	aK = Fn11261(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	ab = *(*int32)(unsafe.Add(a, uint32(j)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d8 == 0 {
		goto K
	}
	if 2 <= ab {
		goto L
	}
	if ab < 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if f3&64 != 0 {
		goto N
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f4 + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dL = f5
	dM = 262
O:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dM
	f6 = Fn11307(m, dL, 0, j+8)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto b
B:
	Fn9529(m, 2, 3)
	a = m.M
	dU = m.ExcPending
	if dU == 0 {
		b4 = bX
		b5 = bX
		b6 = 1
		goto H
	}
a:
	return
C:
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	g = dW
	goto D
E:
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	h = dZ
	goto F
G:
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d2
	goto l
J:
	Fn9538(m, 1, 8517699, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
K:
	if ab < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 6
	d9 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d9
	ea = Fn11307(m, aK, 0, j+8)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto b
L:
	ec = m.G0
	aL = 16
	ac = ec - aL
	m.G0 = ac
	k = g + aL
	u = h + aL
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = u + ad
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch c {
	case 0:
		a2 = u
		goto m
	case 1:
		goto P
	default:
	}
	if uint32(ad) < uint32(c) {
		goto i
	}
	if base.B2i32(8 < uint32(c))&base.B2i32(1024 <= uint32(ad)) != 0 {
		goto Q
	}
	if ad-c < 0 {
		goto i
	}
	b7 = c - 2
	b8 = o - c
	b9 = 1
	ed = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	ca = c - b9
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(k+ca))))
	aM = u
R:
	ae = Fn28008(m, aM, ed, b8+b9-aM)
	a = m.M
	if ae == 0 {
		goto i
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ca))))
	if ef == ee {
		goto S
	}
T:
	cf = ae + 1
	if uint32(cf) <= uint32(b8) {
		aM = cf
		goto R
	}
i:
	*(*int32)(unsafe.Add(a, uint32(ac))) = h
	es = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if es&64 != 0 {
		goto U
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = et + 1
	cs = 262
V:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cs
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = Fn11309(m, eu, ac)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
r:
	m.G0 = ac + 16
	goto b
m:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11270(m, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = u
	ax = a2
	cu = ez + ct<<4
	l = ct
	a3 = ab
W:
	eA = *(*int32)(unsafe.Add(a, _consts[20]))
	if eA != 0 {
		goto X
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(eD) <= uint32(l) {
		goto Y
	}
	ay = cu
Z:
	O = ax - ag
	if 2 <= uint32(O) {
		goto aa
	}
	if ag == ax {
		goto ab
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	eM = *(*int32)(unsafe.Add(a, uint32(eL<<2)+uint32(_consts[21])))
	az = eM
s:
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	eN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if eN&64 != 0 {
		goto ac
	}
	cw = 262
ad:
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = cw
	P = l + 1
	cx = ay + 16
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = ax + d
	switch d {
	case 0:
		ak = i
		goto n
	case 1:
		goto ae
	default:
	}
	cy = o - i
	if uint32(cy) < uint32(d) {
		goto c
	}
	if base.B2i32(1023 < uint32(cy))&base.B2i32(9 <= uint32(d)) == 0 {
		goto af
	}
	bb = 0
	eT = m.G0
	r = eT - 1024
	m.G0 = r
	cH = d - 1
	if uint32(o-i) <= uint32(cH) {
		goto ag
	}
	x = d + 1
	bc = -1024
ah:
	y = r + bc
	*(*int32)(unsafe.Add(a, uint32(y+1052))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1048))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1044))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1040))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1036))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1032))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1028))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1024))) = x
	cI = bc + 32
	if cI != 0 {
		bc = cI
		goto ah
	}
	cJ = 3
	cK = d & cJ
	if uint32(cJ) <= uint32(cH) {
		goto ai
	}
	bf = bb
aj:
	bg = d - bf
	bh = k + bf
	cO = cK
ak:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*int32)(unsafe.Add(a, uint32(r+eY<<2))) = bg
	bi = 1
	cP = cO - bi
	if cP != 0 {
		bg = bg - bi
		bh = bh + bi
		cO = cP
		goto ak
	}
al:
	bj = o - d
	if uint32(bj) < uint32(i) {
		goto am
	}
	H = i
an:
	aj = 0
ao:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+aj))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(H+aj))))
	if eZ != e0 {
		goto ap
	}
	cQ = aj + 1
	if d != cQ {
		aj = cQ
		goto ao
	}
	S = H
d:
	m.G0 = r + 1024
	ak = S
n:
	if ak == 0 {
		goto c
	}
	if 2 < a3 {
		ag = i
		ax = ak
		cu = cx
		l = P
		a3 = a3 - 1
		goto W
	}
c:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(e3) <= uint32(P) {
		goto aq
	}
	bk = cx
ar:
	T = o - i
	if 2 <= uint32(T) {
		goto as
	}
	if i == o {
		goto at
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fc = *(*int32)(unsafe.Add(a, uint32(fb<<2)+uint32(_consts[21])))
	aB = fc
t:
	*(*int32)(unsafe.Add(a, uint32(bk))) = aB
	fd = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if fd&64 != 0 {
		goto au
	}
	cU = 262
av:
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cU
	bl = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	ff = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ff + (bl - fe)
	goto r
u:
	if a1 != 0 {
		a2 = a1
		goto m
	}
	goto i
Q:
	aS = 0
	ei = m.G0
	q = ei - 1024
	m.G0 = q
	cg = c - 1
	if uint32(o-u) <= uint32(cg) {
		goto aw
	}
	v = c + 1
	aT = -1024
ax:
	w = q + aT
	*(*int32)(unsafe.Add(a, uint32(w+1052))) = v
	*(*int32)(unsafe.Add(a, uint32(w+1048))) = v
	*(*int32)(unsafe.Add(a, uint32(w+1044))) = v
	*(*int32)(unsafe.Add(a, uint32(w+1040))) = v
	*(*int32)(unsafe.Add(a, uint32(w+1036))) = v
	*(*int32)(unsafe.Add(a, uint32(w+1032))) = v
	*(*int32)(unsafe.Add(a, uint32(w+1028))) = v
	*(*int32)(unsafe.Add(a, uint32(w+1024))) = v
	ch = aT + 32
	if ch != 0 {
		aT = ch
		goto ax
	}
	ci = 3
	cj = c & ci
	if uint32(ci) <= uint32(cg) {
		goto ay
	}
	aW = aS
az:
	aX = c - aW
	aY = k + aW
	cn = cj
aA:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	*(*int32)(unsafe.Add(a, uint32(q+en<<2))) = aX
	aZ = 1
	co = cn - aZ
	if co != 0 {
		aX = aX - aZ
		aY = aY + aZ
		cn = co
		goto aA
	}
aB:
	a0 = o - c
	if uint32(a0) < uint32(u) {
		goto aC
	}
	G = u
aD:
	af = 0
aE:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(k+af))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(G+af))))
	if eo != ep {
		goto aF
	}
	cp = af + 1
	if c != cp {
		af = cp
		goto aE
	}
	N = G
e:
	m.G0 = q + 1024
	a1 = N
	goto u
P:
	eg = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	eh = Fn28008(m, u, eg, ad)
	a = m.M
	a1 = eh
	goto u
S:
	aN = 0
	if b7 == aN {
		aR = aN
		goto v
	}
	aO = g + 17
	aP = ae + 1
	cb = b7
aG:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cc == cd {
		goto aH
	}
	aR = cc - cd
v:
	if aR == 0 {
		a2 = ae
		goto m
	}
	goto T
aH:
	aQ = 1
	ce = cb - aQ
	if ce != 0 {
		aO = aO + aQ
		aP = aP + aQ
		cb = ce
		goto aG
	}
	aR = aN
	goto v
aw:
	N = aS
	goto e
ay:
	K = c
	aU = aS
aI:
	aw = k + aU
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	L = 2
	*(*int32)(unsafe.Add(a, uint32(q+ej<<(uint(L)%32)))) = K
	ck = 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ck))))
	*(*int32)(unsafe.Add(a, uint32(q+ek<<(uint(L)%32)))) = K - ck
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aw+L))))
	*(*int32)(unsafe.Add(a, uint32(q+el<<(uint(L)%32)))) = K - L
	cl = 3
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aw+cl))))
	*(*int32)(unsafe.Add(a, uint32(q+em<<(uint(L)%32)))) = K - cl
	cm = 4
	aV = aU + cm
	if c&-4 != aV {
		K = K - cm
		aU = aV
		goto aI
	}
	if cj == 0 {
		goto aB
	}
	aW = aV
	goto az
aC:
	N = 0
	goto e
aJ:
	N = cq
	goto e
aF:
	if c == af {
		goto aK
	}
	cq = 0
	if G == a0 {
		N = cq
		goto e
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(G+c))))
	er = *(*int32)(unsafe.Add(a, uint32(q+eq<<2)))
	cr = G + er
	if uint32(cr) <= uint32(a0) {
		G = cr
		goto aD
	}
	goto aJ
aK:
	N = G
	goto e
U:
	cs = 6
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	eC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eC + (l - eB)
	goto r
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	eE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	eF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eF + (l - eE)
	Fn11268(m, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = eH + l<<4
	goto Z
aa:
	ah = Fn9493(m, O, 1, 24)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ah))) = 94489280513
	cv = ah + 16
	if O != 0 {
		goto aL
	}
aM:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(O+cv))) = uint8(eJ)
	az = ah
	goto s
aL:
	base.MemoryCopy(m, cv, ag, O)
	goto aM
ab:
	eK = *(*int32)(unsafe.Add(a, _consts[19]))
	az = eK
	goto s
ac:
	cw = 6
	goto ad
ae:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	eP = Fn28008(m, i, eO, o-i)
	a = m.M
	ak = eP
	goto n
af:
	a4 = o - d
	if uint32(a4) < uint32(i) {
		goto c
	}
	cz = d - 2
	cA = 1
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	cB = d - cA
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(k+cB))))
	a5 = i
aN:
	ai = Fn28008(m, a5, eQ, a4+cA-a5)
	a = m.M
	if ai == 0 {
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ai+cB))))
	if eS == eR {
		goto aO
	}
aP:
	cG = ai + 1
	if uint32(cG) <= uint32(a4) {
		a5 = cG
		goto aN
	}
	goto c
aO:
	a6 = 0
	if cz == a6 {
		ba = a6
		goto w
	}
	a7 = g + 17
	a8 = ai + 1
	cC = cz
aQ:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cD == cE {
		goto aR
	}
	ba = cD - cE
w:
	if ba == 0 {
		ak = ai
		goto n
	}
	goto aP
aR:
	a9 = 1
	cF = cC - a9
	if cF != 0 {
		a7 = a7 + a9
		a8 = a8 + a9
		cC = cF
		goto aQ
	}
	ba = a6
	goto w
ag:
	S = bb
	goto d
ai:
	Q = d
	bd = bb
aS:
	aA = k + bd
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	R = 2
	*(*int32)(unsafe.Add(a, uint32(r+eU<<(uint(R)%32)))) = Q
	cL = 1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cL))))
	*(*int32)(unsafe.Add(a, uint32(r+eV<<(uint(R)%32)))) = Q - cL
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aA+R))))
	*(*int32)(unsafe.Add(a, uint32(r+eW<<(uint(R)%32)))) = Q - R
	cM = 3
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cM))))
	*(*int32)(unsafe.Add(a, uint32(r+eX<<(uint(R)%32)))) = Q - cM
	cN = 4
	be = bd + cN
	if d&-4 != be {
		Q = Q - cN
		bd = be
		goto aS
	}
	if cK == 0 {
		goto al
	}
	bf = be
	goto aj
am:
	S = 0
	goto d
aT:
	S = cR
	goto d
ap:
	if d == aj {
		goto aU
	}
	cR = 0
	if H == bj {
		S = cR
		goto d
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(H+d))))
	e2 = *(*int32)(unsafe.Add(a, uint32(r+e1<<2)))
	cS = H + e2
	if uint32(cS) <= uint32(bj) {
		H = cS
		goto an
	}
	goto aT
aU:
	S = H
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e5 + (P - e4)
	Fn11268(m, b)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bk = e7 + P<<4
	goto ar
as:
	al = Fn9493(m, T, 1, 24)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 94489280513
	cT = al + 16
	if T != 0 {
		goto aV
	}
aW:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(cT+T))) = uint8(e9)
	aB = al
	goto t
aV:
	base.MemoryCopy(m, cT, i, T)
	goto aW
at:
	fa = *(*int32)(unsafe.Add(a, _consts[19]))
	aB = fa
	goto t
au:
	cU = 6
	goto av
M:
	fg = m.G0
	bm = 16
	am = fg - bm
	m.G0 = am
	n = g + bm
	z = h + bm
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = z + an
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch e {
	case 0:
		bD = z
		goto o
	case 1:
		goto aX
	default:
	}
	if uint32(an) < uint32(e) {
		goto f
	}
	if base.B2i32(8 < uint32(e))&base.B2i32(1024 <= uint32(an)) != 0 {
		goto aY
	}
	if an-e < 0 {
		goto f
	}
	cV = e - 2
	cW = A - e
	cX = 1
	fh = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	cY = e - cX
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(n+cY))))
	bn = z
aZ:
	ao = Fn28008(m, bn, fh, cW+cX-bn)
	a = m.M
	if ao == 0 {
		goto f
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ao+cY))))
	if fj == fi {
		goto a0
	}
a1:
	c3 = ao + 1
	if uint32(c3) <= uint32(cW) {
		bn = c3
		goto aZ
	}
f:
	m.G0 = am + 16
	goto b
o:
	dg = Fn9477(m)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = z
	dh = bD
	aq = 1
	aD = dg
	bE = 64
a2:
	fx = *(*int32)(unsafe.Add(a, _consts[20]))
	if fx != 0 {
		av = aD
		goto j
	}
	if uint32(bE) <= uint32(aq) {
		goto a3
	}
	D = aD
	dj = bE
a4:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = dh + f
	*(*int32)(unsafe.Add(a, uint32(D+aq<<2))) = p
	dk = aq + 1
	switch f {
	case 0:
		at = p
		goto p
	case 1:
		goto a5
	default:
	}
	dl = A - p
	if uint32(dl) < uint32(f) {
		goto k
	}
	if base.B2i32(1023 < uint32(dl))&base.B2i32(9 <= uint32(f)) == 0 {
		goto a6
	}
	bM = 0
	fF = m.G0
	t = fF - 1024
	m.G0 = t
	du = f - 1
	if uint32(A-p) <= uint32(du) {
		goto a7
	}
	E = f + 1
	bN = -1024
a8:
	F = t + bN
	*(*int32)(unsafe.Add(a, uint32(F+1052))) = E
	*(*int32)(unsafe.Add(a, uint32(F+1048))) = E
	*(*int32)(unsafe.Add(a, uint32(F+1044))) = E
	*(*int32)(unsafe.Add(a, uint32(F+1040))) = E
	*(*int32)(unsafe.Add(a, uint32(F+1036))) = E
	*(*int32)(unsafe.Add(a, uint32(F+1032))) = E
	*(*int32)(unsafe.Add(a, uint32(F+1028))) = E
	*(*int32)(unsafe.Add(a, uint32(F+1024))) = E
	dv = bN + 32
	if dv != 0 {
		bN = dv
		goto a8
	}
	dw = 3
	dx = f & dw
	if uint32(dw) <= uint32(du) {
		goto a9
	}
	bQ = bM
ba:
	bR = f - bQ
	bS = n + bQ
	dB = dx
bb:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	*(*int32)(unsafe.Add(a, uint32(t+fK<<2))) = bR
	bT = 1
	dC = dB - bT
	if dC != 0 {
		bR = bR - bT
		bS = bS + bT
		dB = dC
		goto bb
	}
bc:
	bU = A - f
	if uint32(bU) < uint32(p) {
		goto bd
	}
	J = p
be:
	as = 0
bf:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(n+as))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(J+as))))
	if fL != fM {
		goto bg
	}
	dD = as + 1
	if f != dD {
		as = dD
		goto bf
	}
	Z = J
g:
	m.G0 = t + 1024
	at = Z
p:
	if at != 0 {
		dh = at
		aq = dk
		aD = D
		bE = dj
		goto a2
	}
k:
	dG = ab + dk
	if dG <= 0 {
		av = D
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, _consts[20]))
	if fP != 0 {
		av = D
		goto j
	}
	bV = D
	bW = 1
bh:
	dH = bV + 4
	fQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	fR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dI = fQ - fR
	aF = *(*int32)(unsafe.Add(a, uint32(bV)))
	aa = dI - aF
	if 2 <= uint32(aa) {
		goto bi
	}
	if aF == dI {
		goto bj
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	fW = *(*int32)(unsafe.Add(a, uint32(fV<<2)+uint32(_consts[21])))
	aG = fW
x:
	*(*int32)(unsafe.Add(a, uint32(am))) = aG
	fX = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if fX&64 != 0 {
		goto bk
	}
	dK = 262
bl:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = dK
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	fZ = Fn11309(m, fY, am)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if dG <= bW {
		av = D
		goto j
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[20]))
	if f1 == 0 {
		bV = dH
		bW = bW + 1
		goto bh
	}
	av = D
j:
	Fn9443(m, av)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto f
y:
	if bC == 0 {
		goto f
	}
	bD = bC
	goto o
aY:
	bt = 0
	fm = m.G0
	s = fm - 1024
	m.G0 = s
	c4 = e - 1
	if uint32(A-z) <= uint32(c4) {
		goto bm
	}
	B = e + 1
	bu = -1024
bn:
	C = s + bu
	*(*int32)(unsafe.Add(a, uint32(C+1052))) = B
	*(*int32)(unsafe.Add(a, uint32(C+1048))) = B
	*(*int32)(unsafe.Add(a, uint32(C+1044))) = B
	*(*int32)(unsafe.Add(a, uint32(C+1040))) = B
	*(*int32)(unsafe.Add(a, uint32(C+1036))) = B
	*(*int32)(unsafe.Add(a, uint32(C+1032))) = B
	*(*int32)(unsafe.Add(a, uint32(C+1028))) = B
	*(*int32)(unsafe.Add(a, uint32(C+1024))) = B
	c5 = bu + 32
	if c5 != 0 {
		bu = c5
		goto bn
	}
	c6 = 3
	c7 = e & c6
	if uint32(c6) <= uint32(c4) {
		goto bo
	}
	bx = bt
bp:
	by = e - bx
	bz = n + bx
	db = c7
bq:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	*(*int32)(unsafe.Add(a, uint32(s+fr<<2))) = by
	bA = 1
	dc = db - bA
	if dc != 0 {
		by = by - bA
		bz = bz + bA
		db = dc
		goto bq
	}
br:
	bB = A - e
	if uint32(bB) < uint32(z) {
		goto bs
	}
	I = z
bt:
	ap = 0
bu:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(n+ap))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(I+ap))))
	if fs != ft {
		goto bv
	}
	dd = ap + 1
	if e != dd {
		ap = dd
		goto bu
	}
	W = I
h:
	m.G0 = s + 1024
	bC = W
	goto y
aX:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	fl = Fn28008(m, z, fk, an)
	a = m.M
	bC = fl
	goto y
a0:
	bo = 0
	if cV == bo {
		bs = bo
		goto z
	}
	bp = g + 17
	bq = ao + 1
	cZ = cV
bw:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if c0 == c1 {
		goto bx
	}
	bs = c0 - c1
z:
	if bs == 0 {
		bD = ao
		goto o
	}
	goto a1
bx:
	br = 1
	c2 = cZ - br
	if c2 != 0 {
		bp = bp + br
		bq = bq + br
		cZ = c2
		goto bw
	}
	bs = bo
	goto z
bm:
	W = bt
	goto h
bo:
	U = e
	bv = bt
by:
	aC = n + bv
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	V = 2
	*(*int32)(unsafe.Add(a, uint32(s+fn<<(uint(V)%32)))) = U
	c8 = 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aC+c8))))
	*(*int32)(unsafe.Add(a, uint32(s+fo<<(uint(V)%32)))) = U - c8
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aC+V))))
	*(*int32)(unsafe.Add(a, uint32(s+fp<<(uint(V)%32)))) = U - V
	c9 = 3
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aC+c9))))
	*(*int32)(unsafe.Add(a, uint32(s+fq<<(uint(V)%32)))) = U - c9
	da = 4
	bw = bv + da
	if e&-4 != bw {
		U = U - da
		bv = bw
		goto by
	}
	if c7 == 0 {
		goto br
	}
	bx = bw
	goto bp
bs:
	W = 0
	goto h
bz:
	W = de
	goto h
bv:
	if e == ap {
		goto bA
	}
	de = 0
	if I == bB {
		W = de
		goto h
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(I+e))))
	fv = *(*int32)(unsafe.Add(a, uint32(s+fu<<2)))
	df = I + fv
	if uint32(df) <= uint32(bB) {
		I = df
		goto bt
	}
	goto bz
bA:
	W = I
	goto h
a3:
	di = aq - -64
	fy = Fn9491(m, aD, di<<2)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	D = fy
	dj = di
	goto a4
a5:
	fA = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	fB = Fn28008(m, p, fA, A-p)
	a = m.M
	at = fB
	goto p
a6:
	bF = A - f
	if uint32(bF) < uint32(p) {
		goto k
	}
	dm = f - 2
	dn = 1
	fC = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	do = f - dn
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(n+do))))
	bG = p
bB:
	ar = Fn28008(m, bG, fC, bF+dn-bG)
	a = m.M
	if ar == 0 {
		goto k
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ar+do))))
	if fE == fD {
		goto bC
	}
bD:
	dt = ar + 1
	if uint32(dt) <= uint32(bF) {
		bG = dt
		goto bB
	}
	goto k
bC:
	bH = 0
	if dm == bH {
		bL = bH
		goto A
	}
	bI = g + 17
	bJ = ar + 1
	dp = dm
bE:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dq == dr {
		goto bF
	}
	bL = dq - dr
A:
	if bL == 0 {
		at = ar
		goto p
	}
	goto bD
bF:
	bK = 1
	ds = dp - bK
	if ds != 0 {
		bI = bI + bK
		bJ = bJ + bK
		dp = ds
		goto bE
	}
	bL = bH
	goto A
a7:
	Z = bM
	goto g
a9:
	X = f
	bO = bM
bG:
	aE = n + bO
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	Y = 2
	*(*int32)(unsafe.Add(a, uint32(t+fG<<(uint(Y)%32)))) = X
	dy = 1
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(aE+dy))))
	*(*int32)(unsafe.Add(a, uint32(t+fH<<(uint(Y)%32)))) = X - dy
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aE+Y))))
	*(*int32)(unsafe.Add(a, uint32(t+fI<<(uint(Y)%32)))) = X - Y
	dz = 3
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aE+dz))))
	*(*int32)(unsafe.Add(a, uint32(t+fJ<<(uint(Y)%32)))) = X - dz
	dA = 4
	bP = bO + dA
	if f&-4 != bP {
		X = X - dA
		bO = bP
		goto bG
	}
	if dx == 0 {
		goto bc
	}
	bQ = bP
	goto ba
bd:
	Z = 0
	goto g
bH:
	Z = dE
	goto g
bg:
	if f == as {
		goto bI
	}
	dE = 0
	if J == bU {
		Z = dE
		goto g
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(J+f))))
	fO = *(*int32)(unsafe.Add(a, uint32(t+fN<<2)))
	dF = J + fO
	if uint32(dF) <= uint32(bU) {
		J = dF
		goto be
	}
	goto bH
bI:
	Z = J
	goto g
bi:
	au = Fn9493(m, aa, 1, 24)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = 94489280513
	dJ = au + 16
	if aa != 0 {
		goto bJ
	}
bK:
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+dJ))) = uint8(fT)
	aG = au
	goto x
bJ:
	base.MemoryCopy(m, dJ, aF, aa)
	goto bK
bj:
	fU = *(*int32)(unsafe.Add(a, _consts[19]))
	aG = fU
	goto x
bk:
	dK = 6
	goto bl
N:
	dL = aK
	dM = 6
	goto O
}
func Fn7898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, bV, b, au, bW, bX, bY, bZ, av, b0, b1, g, aw, P, ax, b2 int32
	var b3, Q, ay, az, aA, aB, aC, aD, aE, b4, b5, c, R, aF, b6, aG int32
	var b7, d, F, aH, aI, b8, b9, ca, cb, ab, cc, cd, aJ, aK, ce, ac int32
	var cf, cg, aL, ch, ci, cj, aM, ck, cl, cm, aN, cn, co, cp, aO, cq int32
	var cr, cs, aP, ct, t, aQ, G, cu, aR, aS, ad, cv, aT, aU, aV, aW int32
	var aX, aY, n, o, S, H, cw, cx, I, ae, cy, p, aZ, cz, a0, cA int32
	var a1, a2, a3, a4, cB, a5, a6, w, x, a7, a8, af, ag, ah, cC, cD int32
	var a9, ba, cE, bb, h, i, bc, q, T, cF, cG, cH, J, bd, be, bf int32
	var cI, e, cJ, u, cK, cL, bg, cM, cN, cO, bh, cP, bi, bj, bk, bl int32
	var cQ, cR, cS, U, V, cT, cU, bm, bn, bo, cV, j, k, bp, y, K int32
	var z, bq, A, r, cW, L, cX, cY, br, cZ, c0, bs, bt, c1, bu, ai int32
	var B, c2, W, c3, c4, bv, c5, C, aj, X, ak, bw, al, c6, am, c7 int32
	var c8, bx, c9, Y, by, bz, bA, an, ao, da, db, dc, bB, dd, bC, bD int32
	var bE, de, N, Z, df, dg, bF, dh, bG, l, v, bH, ap, bI, aq, aa int32
	var di, dj, dk, bJ, dl, bK, bL, bM, dm, f, s, dn, do, dp, O, dq int32
	var dr, D, ds, bN, bO, bP, bQ, dt, du, ar, as, dv, bR, dw, dx, at int32
	var dy, dz, bS, dA, dB, dC, dD, bT, dE, bU, dF, dG int32
	_, _, _, _, _ = cN, cR, c7, db, dj
	E = 0
	bV = m.G0
	b = bV - 320
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if au == E {
		goto t
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bY&64 == 0 {
		goto u
	}
v:
	if au == 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	aQ = 4
	G = Fn9498(m, int32(uint32(t+aQ)>>2), aQ)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aR = 0
	base.MemoryFill(m, b, aR, int32(256))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aS == aR {
		bS = l2
		goto k
	}
	ad = l1 + 16
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aT = aS
	aU = 131072
	aV = E
	aW = E
	aX = cv
x:
	aY = 0
	n = aU
	o = aV
	S = 1 - aT
	H = aX
y:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cw&4 != 0 {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	I = cx
	ae = H + 24
A:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cy == 0 {
		w = n
		x = o
		goto f
	}
	if I == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if p == 0 {
		goto C
	}
	if uint32(t) < uint32(p) {
		w = n
		x = o
		goto f
	}
	a0 = G + p&-4
	cA = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 1
	a2 = 3
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(int64(cA) | int64(a1<<(uint(p&a2)%32)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	a4 = b + a3&252
	cB = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = int32(int64(cB) | int64(a1<<(uint(a3&a2)%32)))
	if uint32(p) < uint32(n) {
		goto D
	}
	a5 = n
E:
	if uint32(o) < uint32(p) {
		goto F
	}
	a6 = o
G:
	w = a5
	x = a6
f:
	a7 = 1
	a8 = S + a7
	if a8 != a7 {
		aY = I
		n = w
		o = x
		S = a8
		H = ae
		goto y
	}
	if aW&1 == 0 {
		y = w
		K = x
		z = l2
		goto l
	}
	af = w
	ag = x
H:
	ah = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Fn11260(m, b+276, cC, ah, ah)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a9 = b + 276
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if ba == 0 {
		y = af
		K = ag
		z = a9
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bb = 0
	h = af
	i = ag
	bc = ba
	q = cE
	T = ah
I:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cF&4 != 0 {
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	J = cG
	bd = cH
	be = T
	bf = q + 24
K:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if cI == 0 {
		j = h
		k = i
		goto d
	}
	if J == 0 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if uint32(t) < uint32(cM) {
		j = h
		k = i
		goto d
	}
	cN = Fn11291(m, b+276, J, q)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	j = h
	k = i
d:
	bp = bc - 1
	if bp != 0 {
		bb = J
		h = j
		i = k
		bc = bp
		q = bf
		T = be
		goto I
	}
	y = j
	K = k
	z = a9
l:
	if uint32(K) < uint32(y) {
		bS = z
		goto k
	}
	bq = 0
	A = bq
	r = bq
M:
	cW = *(*int32)(unsafe.Add(a, _consts[20]))
	if cW != 0 {
		goto N
	}
	bs = r + ad
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	c1 = *(*int32)(unsafe.Add(a, uint32(b+bt&252)))
	if int32(uint32(c1)>>(uint(bt&3)%32))&1 == 0 {
		l = A
		v = r
		goto e
	}
	bu = t - r
	if uint32(K) < uint32(bu) {
		goto O
	}
	ai = bu
P:
	if uint32(ai) < uint32(y) {
		l = A
		v = r
		goto e
	}
	B = ai
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(G+B&-4)))
	if int32(uint32(c2)>>(uint(B&3)%32))&1 == 0 {
		goto m
	}
	W = Fn11258(m, z, bs, B)
	a = m.M
	if W == 0 {
		goto m
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if c3 == 6 {
		goto R
	}
	bv = Fn11655(m, W)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	C = bv
	aj = bv
S:
	X = r - A
	ak = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ak != 0 {
		goto T
	}
	am = X
U:
	c7 = Fn11745(m, b+264, am, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	c9 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Y = am
	by = bx
	bz = c9
V:
	if X != 0 {
		goto W
	}
X:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = Y
	an = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ao = an + Y
	da = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(da) <= uint32(ao) {
		goto Y
	}
	bC = Y
	bD = bA
Z:
	if an != 0 {
		goto aa
	}
ab:
	de = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = ao
	N = B + r
	Z = N - 1
	if C == 0 {
		l = N
		v = Z
		goto e
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if df&64 != 0 {
		l = N
		v = Z
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)))
	bF = dg - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		l = N
		v = Z
		goto e
	}
	Fn9443(m, C)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	l = N
	v = Z
e:
	bH = v + 1
	if uint32(bH) <= uint32(t-y) {
		A = l
		r = bH
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ap != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dw&64 != 0 {
		at = 6
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dx + 1
	at = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	if z != b+276 {
		goto g
	}
	Fn11320(m, b+276)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
g:
	Fn9443(m, G)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bT&64 != 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	bU = dE - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU
	if bU == 0 {
		goto ad
	}
	if bT&-1008 != 0 {
		goto b
	}
	Fn11215(m, l2)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bW&64 == 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = bX + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto b
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ + 1
	goto v
w:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if av == 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = b1
	aw = E
	P = E
	ax = av
ae:
	if b0&4 != 0 {
		goto af
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = b2
	ay = b3
	az = P
	aA = g + 24
ag:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aB == 0 {
		goto ah
	}
	aD = 0
	if Q == aD {
		goto ai
	}
	c = aD
	R = Q
	aF = aB
aj:
	if aF&255 == 6 {
		goto ak
	}
	aG = Fn11655(m, g)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = aG
	F = aG
al:
	aH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	switch aH {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aK = 16
	ce = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ac = Fn7900(m, l1, R+aK, aH, F+aK, ce, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ac == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cg&64 != 0 {
		goto ao
	}
	aL = 262
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
h:
	if c == 0 {
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ci&64 != 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = cj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
i:
	if d == 0 {
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cl&64 != 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto c
af:
	Q = aw
	ay = P
	az = P + 1
	aA = g + 16
	goto ag
ah:
	aC = ax - 1
	if aC == 0 {
		goto c
	}
	g = aA
	aw = Q
	P = az
	ax = aC
	goto ae
ai:
	aE = Fn11648(m, ay)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		c = aE
		R = aE
		aF = b5
		goto aj
	}
a:
	return
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	F = b6
	goto al
o:
	if c == 0 {
		goto j
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if co&64 != 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = cp - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
j:
	if d == 0 {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cr&64 != 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = cs - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ch + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto h
an:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(R)+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ab = Fn7899(m, l1, ca, F+16, cb, 1, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if ab == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if cd&64 != 0 {
		goto ar
	}
	aJ = 262
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	goto h
am:
	aI = 0
	Fn8929(m, aI, 2, 8756009, aI)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b9&64 == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto h
ar:
	aJ = 6
	goto as
ao:
	aL = 6
	goto ap
k:
	if b+276 == bS {
		goto at
	}
au:
	Fn9443(m, G)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dC&64 != 0 {
		goto av
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
B:
	if S != 0 {
		aT = 0 - S
		aU = n
		aV = o
		aW = 1
		aX = ae
		goto x
	}
	af = n
	ag = o
	goto H
z:
	I = aY
	ae = H + 16
	goto A
C:
	aZ = 0
	Fn8929(m, aZ, 2, 8756009, aZ)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	w = n
	x = o
	goto f
D:
	a5 = p
	goto E
F:
	a6 = p
	goto G
J:
	J = bb
	bd = T
	be = T + 1
	bf = q + 16
	goto K
p:
	Fn9443(m, e)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	j = bn
	k = bo
	goto d
aw:
	bh = G + u&-4
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 1
	bj = 3
	*(*int32)(unsafe.Add(a, uint32(bh))) = int32(int64(cP) | int64(bi<<(uint(u&bj)%32)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bl = b + bk&252
	cQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = int32(int64(cQ) | int64(bi<<(uint(bk&bj)%32)))
	cR = Fn11291(m, b+276, e, q)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if uint32(u) < uint32(h) {
		goto ax
	}
	U = h
ay:
	if uint32(i) < uint32(u) {
		goto az
	}
	V = i
aA:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cT&64 != 0 {
		j = U
		k = V
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = cU - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		j = U
		k = V
		goto d
	}
	bn = U
	bo = V
	goto p
L:
	e = Fn11648(m, bd)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(u) <= uint32(t) {
		goto aw
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cK&64 != 0 {
		j = h
		k = i
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = cL - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg == 0 {
		bn = h
		bo = i
		goto p
	}
	j = h
	k = i
	goto d
ax:
	U = u
	goto ay
az:
	V = u
	goto aA
N:
	L = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if L != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	if z != b+276 {
		goto g
	}
	Fn11320(m, b+276)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto g
aB:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if cX&64 != 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	br = cY - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto q
	}
	Fn9443(m, L)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	goto aC
O:
	ai = K
	goto P
aD:
	l = A
	v = r
	goto e
m:
	bG = B - 1
	if uint32(y) <= uint32(bG) {
		B = bG
		goto Q
	}
	goto aD
R:
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	C = 0
	aj = c4
	goto S
T:
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bw + X
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(al) < uint32(c6) {
		Y = al
		by = ak
		bz = bw
		goto V
	}
	am = al
	goto U
W:
	base.MemoryCopy(m, by+bz+16, A+ad, X)
	goto X
Y:
	db = Fn11745(m, b+264, ao, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dd = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = dd
	bD = bB
	goto Z
aa:
	bE = 16
	base.MemoryCopy(m, bC+bD+bE, aj+bE, an)
	goto ab
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = t - l
	aa = bI + aq
	di = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(di) <= uint32(aa) {
		goto aE
	}
	bK = ap
	bL = bI
aF:
	if aq != 0 {
		goto aG
	}
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+aa)+16)) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aa
	f = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(dn) <= uint32(s) {
		goto aI
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if do&64 != 0 {
		goto r
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if dp != 1 {
		goto r
	}
	O = Fn9495(m, f, 1, s, 24)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = s
	dr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dr & -513
	ar = O
s:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	as = ar
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if dv&64 != 0 {
		goto aK
	}
	bR = 262
aL:
	at = bR
	goto n
aE:
	dj = Fn11745(m, b+264, aa, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dl = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = bJ
	bL = dl
	goto aF
aG:
	base.MemoryCopy(m, bK+bL+16, l+ad, aq)
	goto aH
aI:
	as = f
	goto aJ
r:
	D = Fn9490(m, s&-8+24)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) < uint32(bN) {
		goto aM
	}
	bO = bN
aN:
	bP = bO + 1
	if bP != 0 {
		goto aO
	}
aP:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dt&64 != 0 {
		ar = D
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = du - 1
	ar = D
	goto s
aM:
	bO = s
	goto aN
aO:
	bQ = 16
	base.MemoryCopy(m, D+bQ, f+bQ, bP)
	goto aP
aK:
	bR = 6
	goto aL
at:
	Fn11320(m, b+276)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
ad:
	Fn11804(m, l2)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, a5, b, H, f, I, J, ap, T, g, U, V, aq, d, ar, as int32
	var a6, l, W, K, a7, r, X, a8, a9, ba, at, bb, bc, s, bd, be int32
	var au, bf, Y, av, bg, bh, aw, ax, ay, n, L, Z, az, aa, bi, N int32
	var ab, bj, h, aA, aB, o, bk, t, ac, bl, bm, bn, aC, bo, bp, u int32
	var bq, br, aD, bs, O, ad, i, bt, bu, bv, aE, aF, aG, aH, e, j int32
	var P, Q, aI, aJ, k, R, bw, ae, bx, by, v, af, bz, bA, bB, aK int32
	var bC, bD, w, bE, bF, aL, bG, aM, ag, aN, S, x, p, aO, bH, bI int32
	var ah, bJ, bK, bL, aP, bM, bN, y, bO, bP, aQ, bQ, z, bR, bS, aR int32
	var bT, aS, A, bU, bV, aT, bW, bX, bY, ai, bZ, b0, b1, aj, b2, b3 int32
	var b4, ak, b5, b6, b7, aU, b8, b9, ca, cb, B, cc, cd, aV, ce, C int32
	var cf, cg, aW, ch, aX, D, ci, cj, aY, ck, cl, cm, al, cn, co, cp int32
	var am, cq, cr, cs, an, ct, cu, cv, aZ, cw, cx, cy, cz, E, cA, cB int32
	var a0, cC, F, cD, cE, a1, cF, a2, G, cG, cH, a3, cI, a4, c int32
	var ao int64
	q = 0
	a5 = m.G0
	b = a5 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	f = l0 + 16
	I = H + f
	if H == q {
		g = f
		goto g
	}
	J = f
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(5 <= uint32(ap-9))&base.B2i32(ap != 32) != 0 {
		g = J
		goto g
	}
	T = J + 1
	if uint32(T) < uint32(I) {
		J = T
		goto w
	}
	g = T
g:
	if uint32(I) <= uint32(g) {
		d = I
		goto h
	}
	U = I
x:
	V = U - 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(5 <= uint32(aq-9))&base.B2i32(aq != 32) != 0 {
		d = U
		goto h
	}
	if uint32(g) < uint32(V) {
		U = V
		goto x
	}
	d = g
h:
	if g == d {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch ar - 43 {
	case 0:
		as = q
		goto j
	default:
		l = g
		W = ar
		K = q
	case 2:
		goto y
	}
z:
	if 10 <= uint32((W-48)&255) {
		goto A
	}
	if W&255 != 48 {
		goto k
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if uint32((Y-48)&255) < 10 {
		goto k
	}
	if l+1 == d {
		goto i
	}
	av = 0
	switch Y&255 - 66 {
	case 0, 32:
		goto B
	default:
	case 5, 9, 11, 37, 41, 43:
		O = l
		ad = av
		goto e
	case 13, 45:
		goto C
	case 22, 54:
		ax = 16
		ay = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	bg = Fn11854(m, 0, 8393887, b - -64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bg
	c = av
b:
	m.G0 = b + 144
	return c
i:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
	c = a4
	goto b
j:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	l = g + 1
	W = a6
	K = as
	goto z
y:
	as = 1
	goto j
A:
	Fn11747(m, b+128, f, H)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	r = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if X != 0 {
		goto D
	}
	at = r
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	bb = Fn11854(m, 0, 8393790, b+96)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		c = r
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bd&64 != 0 {
		c = r
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	au = be - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		c = r
		goto b
	}
	Fn9443(m, s)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		c = r
		goto b
	}
a:
	return 0
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+a8)+16)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+128))
	at = ba
	goto E
e:
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	i = Fn28006(m, O, b+140, ad)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	if bu == 68 {
		goto F
	}
	if l1 != 0 {
		goto G
	}
	aG = 0
	if base.B2i32(i == -2147483648)&K != 0 {
		goto H
	}
	if i < 0 {
		goto I
	}
	if K != 0 {
		goto J
	}
	aH = i
K:
	e = aH
	j = aG
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O != P {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11747(m, b+128, f, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	v = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if af != 0 {
		goto M
	}
	aK = v
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	bC = Fn11854(m, 0, 8393790, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bC
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		c = v
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bE&64 != 0 {
		c = v
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	aL = bF - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		c = v
		goto b
	}
	Fn9443(m, w)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c = v
	goto b
k:
	O = l
	ad = 0
	goto e
l:
	n = l + 2
	if d != n {
		goto O
	}
P:
	Fn11747(m, b+128, f, H)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	t = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ac != 0 {
		goto Q
	}
	aC = t
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	bo = Fn11854(m, 0, 8393689, b+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo
	u = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u == 0 {
		c = t
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bq&64 != 0 {
		c = t
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = br - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		c = t
		goto b
	}
	Fn9443(m, u)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c = t
	goto b
m:
	ax = aw
	ay = 2
	goto l
C:
	aw = 8
	goto m
B:
	aw = 2
	goto m
O:
	if uint32(n) < uint32(d) {
		goto S
	}
	aa = n
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	N = aa
	ab = bi
U:
	switch ab - 43 {
	case 0, 2:
		goto V
	default:
		h = N
		aA = ab
	}
W:
	if aA != 48 {
		o = h
		goto d
	}
	if h+1 == d {
		o = h
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((aB-48)&255) < 10 {
		o = h
		goto d
	}
	switch aB - 66 {
	case 0, 32:
		goto X
	default:
		o = h
	case 13, 22, 45, 54:
		goto Y
	}
d:
	if n == o {
		O = n
		ad = ax
		goto e
	}
	goto P
S:
	L = n
Z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(5 <= uint32(Z-9))&base.B2i32(Z != 32) != 0 {
		N = L
		ab = Z
		goto U
	}
	az = L + 1
	if az != d {
		L = az
		goto Z
	}
	aa = d
	goto T
V:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	h = N + 1
	aA = bj
	goto W
X:
	o = h + ay
	goto d
Y:
	o = h + 2
	goto d
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+bl)+16)) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aC = bn
	goto R
F:
	e = i
	j = 1
	goto c
G:
	if K == 0 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aE = base.B2i32(i != 1) | base.B2i32(bv != d)
	if aE != 0 {
		goto ab
	}
	aF = -1
ac:
	e = aF
	j = aE
	goto c
aa:
	e = i
	j = 0
	goto c
ab:
	aF = i
	goto ac
H:
	e = -2147483648
	j = aG
	goto c
I:
	e = i
	j = 1
	goto c
J:
	aH = 0 - i
	goto K
n:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11747(m, b+128, f, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto ad
	}
ae:
	Fn11747(m, b+120, f, k-f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am != 0 {
		goto af
	}
ag:
	Fn11747(m, b+112, R, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an != 0 {
		goto ah
	}
	aZ = 0
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	cx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = Fn11854(m, 0, 8393589, b+48)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cy
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F != 0 {
		goto al
	}
am:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == a2 {
		c = e
		goto b
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cG&64 != 0 {
		c = e
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = cH - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		c = e
		goto b
	}
	Fn9443(m, G)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	c = e
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = p
	goto b
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11747(m, b+128, f, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ai != 0 {
		goto ap
	}
aq:
	Fn11747(m, b+120, f, k-f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aj != 0 {
		goto ar
	}
as:
	Fn11747(m, b+112, R, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		goto at
	}
	aU = 0
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	ca = Fn11854(m, 0, 8393512, b+32)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ca
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C != 0 {
		goto ax
	}
ay:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == aX {
		c = x
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if ci&64 != 0 {
		c = x
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	aY = cj - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		c = x
		goto b
	}
	Fn9443(m, D)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	c = x
	goto b
o:
	if aO == 0 {
		goto an
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11747(m, b+128, f, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah != 0 {
		goto az
	}
	aP = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	bM = Fn11854(m, 0, 8393415, b+16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bM
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z != 0 {
		goto aD
	}
aE:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == aS {
		c = p
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if bU&64 != 0 {
		c = p
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	aT = bV - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		c = p
		goto b
	}
	Fn9443(m, A)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = p
	goto b
aF:
	aM = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(347892351057))>>(uint(base.I64_extend_i32_u(ae))%64)))&aM == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ae&255<<2)+uint32(_consts[23])))
	if j != 0 {
		S = aM
		goto f
	}
	if l1 == 0 {
		goto aG
	}
	S = base.B2i32(uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(ag))%32))) < uint32(e))
f:
	x = ag * e
	if R != k {
		goto ao
	}
	p = x
	aO = S
	goto o
L:
	if uint32(d) <= uint32(P) {
		k = P
		goto p
	}
	Q = P
aH:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(5 <= uint32(aI-9))&base.B2i32(aI != 32) != 0 {
		k = Q
		goto p
	}
	aJ = Q + 1
	if aJ != d {
		Q = aJ
		goto aH
	}
	k = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if d == k {
		p = e
		aO = j
		goto o
	}
	R = d - 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ae = bw - 71
	if uint32(ae&255) < 39 {
		goto aF
	}
	goto n
M:
	bz = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(af+bz)+16)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aK = bB
	goto N
aG:
	aN = base.I32_ctz(ag)
	if !(0 < e) {
		S = base.B2i32(e < 0-int32(base.Ui32(int32(-2147483648))>>(uint(aN)%32)))
		goto f
	}
	S = base.B2i32(uint32(int32(base.Ui32(int32(2147483647))>>(uint(aN)%32))) < uint32(e))
	goto f
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+bJ)+16)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aP = bL
	goto aA
aB:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bO&64 != 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	aQ = bP - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto q
	}
	Fn9443(m, y)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto aC
aD:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bR&64 != 0 {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = bS - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto r
	}
	Fn9443(m, z)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto aE
ap:
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+bZ)+16)) = uint8(b0)
	goto aq
ar:
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+b2)+16)) = uint8(b3)
	goto as
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+b5)+16)) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aU = b7
	goto au
av:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cc&64 != 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	aV = cd - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto s
	}
	Fn9443(m, B)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto aw
ax:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if cf&64 != 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	aW = cg - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto t
	}
	Fn9443(m, C)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(al+cn)+16)) = uint8(co)
	goto ae
af:
	cq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(am+cq)+16)) = uint8(cr)
	goto ag
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(an+ct)+16)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aZ = cv
	goto ai
aj:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if cA&64 != 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	a0 = cB - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto u
	}
	Fn9443(m, E)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto ak
al:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cD&64 != 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto v
	}
	Fn9443(m, F)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto am
}
func Fn12860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, dn, l, bY, do, dp, bZ, dq, aQ, dr, ds, b0, d, F, Y, G int32
	var Z, b, aR, aa, ab, dt, du, dv, dw, b1, dx, b2, dy, dz, dA, c int32
	var P, e, g, n, o, dB, p, dC, bi, b3, dD, b4, b5, b6, f, t int32
	var dE, H, an, aS, aT, dF, dG, dH, b7, dI, bj, dJ, b8, dK, dL, b9 int32
	var dM, ca, dN, bk, q, cb, cc, bl, bm, dO, bn, bo, cd, dP, ao, dQ int32
	var dR, dS, dT, dU, bp, ce, aU, cf, dV, bq, dW, cg, dX, br, ac, dY int32
	var ad, aV, dZ, d0, d1, d2, bs, aW, ch, d3, d4, ci, d5, cj, ap, d6 int32
	var aX, d7, ck, aY, aq, ar, bt, cl, d8, bu, d9, ea, cm, cn, co, cp int32
	var eb, bv, cq, cr, cs, ct, cu, ec, as, B, I, ae, at, bw, ed, ee int32
	var aZ, u, ef, eg, cv, au, eh, a0, ei, cw, a1, av, aw, cx, bx, cy int32
	var ej, by, ek, el, cz, cA, cB, cC, a2, a3, bz, bA, J, ax, a4, a5 int32
	var em, en, eo, cD, ep, bB, eq, cE, er, es, cF, et, cG, eu, bC, r int32
	var cH, cI, cJ, bD, bE, ev, bF, bG, cK, ew, ay, ex, ey, ez, eA, eB int32
	var bH, cL, a6, cM, eC, bI, eD, cN, eE, bJ, af, eF, ag, eG, eH, eI int32
	var eJ, cO, cP, cQ, cR, az, cS, aA, a7, bK, a8, cT, eK, bL, cU, cV int32
	var eL, s, C, D, K, Q, aB, eM, eN, eO, cW, aC, eP, a9, eQ, cX int32
	var aD, ba, aE, bM, cY, eR, bN, eS, eT, cZ, c0, c1, c2, aF, aG, bO int32
	var bP, bQ, c3, c4, c5, eU, v, w, x, y, z, c6, bR, eV, c7, c8 int32
	var c9, eW, eX, eY, da, eZ, e0, aH, bS, aI, bT, bb, bc, bU, bd, e1 int32
	var E, A, ah, L, aJ, be, bf, bg, aK, aL, db, dc, dd, de, R, ai int32
	var S, T, aj, U, ak, al, k, h, i, j, N, V, aM, am, aN, aO int32
	var df, bh, dg, dh, e2, e3, di, e4, e5, bV, dj, dk, e6, e7, e8, e9 int32
	var bW, bX, dl, aP, fa, fb, dm, W, X int32
	O = 0
	dn = m.G0
	l = dn - 16
	m.G0 = l
	bY = -1
	if l0 == O {
		W = bY
		X = l
		goto f
	}
	if l1 == 0 {
		W = bY
		X = l
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bZ <= 0 {
		d = O
		goto z
	}
	dq = *(*int32)(unsafe.Add(a, _consts[24]))
	aQ = m.T0[dq].(func(*base.Module, int32) int32)(m, bZ<<2)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	if aQ == 0 {
		goto Z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b0 = ds << 2
	if b0 == 0 {
		d = aQ
		goto z
	}
	base.MemoryFill(m, aQ, int32(0), b0)
	d = aQ
z:
	F = O
	Y = 0
	G = O
	Z = O
	b = dp
	aR = O
	aa = O
aa:
	ab = 0
	if b == ab {
		goto ab
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aR))))
	if dt != 0 {
		goto ac
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	if du == 2 {
		k = F
		h = G
		i = ab
		j = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1
	if d != 0 {
		goto r
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dv <= Y {
		E = F
		A = G
		ah = Z
		L = aa
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b1 = dw + Y*20
	dx = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if dx < 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	dy = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if dy != 0 {
		E = F
		A = G
		ah = Z
		L = aa
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if dz <= 0 {
		E = F
		A = G
		ah = Z
		L = aa
		goto m
	}
r:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dA <= Y {
		goto ad
	}
	c = F
	P = Y
	e = G
	g = Z
	n = aR
	o = aa
ae:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = dB + P*20
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dC < 0 {
		v = c
		w = e
		x = g
		y = n
		z = o
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 0 <= bi {
		goto af
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
		goto ag
	}
	t = l1 + n
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dE != 0 {
		goto ah
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eI != 0 {
		v = c
		w = e
		x = g
		y = n
		z = o
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 0 < eJ {
		goto A
	}
	v = c
	w = e
	x = g
	y = n
	z = o
e:
	c6 = 1
	bR = P + c6
	eV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bR < eV {
		c = v
		P = bR
		e = w
		g = x
		n = y
		o = z
		goto ae
	}
	aH = v
	bS = bR
	aI = w
	bT = c6
	bb = ab
	bc = x
	bU = y
	bd = z
B:
	if bS == 0 {
		goto ai
	}
aj:
	if bT == 0 {
		k = aH
		h = aI
		i = bb
		j = b
		goto a
	}
	E = aH
	A = aI
	ah = bc
	L = bd
m:
	if ah <= 0 {
		goto ak
	}
	aJ = ah - 1
	be = A + aJ<<4
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(be)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(be)))
	aL = 0
	db = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if db <= aL {
		R = E
		ai = bf
		S = A
		T = aL
		aj = aJ
		U = aK
		ak = bg
		al = L
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if dc == 0 {
		goto al
	}
	if d == 0 {
		R = E
		ai = bf
		S = A
		T = aL
		aj = aJ
		U = aK
		ak = bg
		al = L
		goto i
	}
	dd = db << 2
	if dd == 0 {
		R = E
		ai = bf
		S = A
		T = aL
		aj = aJ
		U = aK
		ak = bg
		al = L
		goto i
	}
	base.MemoryCopy(m, d, dc, dd)
	R = E
	ai = bf
	S = A
	T = aL
	aj = aJ
	U = aK
	ak = bg
	al = L
i:
	if T == 0 {
		F = R
		Y = ai
		G = S
		Z = aj
		b = U
		aR = ak
		aa = al
		goto aa
	}
	k = R
	h = S
	i = T
	j = U
a:
	if h == 0 {
		bW = i
		bX = d
		dl = j
		aP = l
		goto am
	}
	N = k
	V = h
	aM = i
	am = d
	aN = j
	aO = l
n:
	if am == 0 {
		goto o
	}
	if N <= 0 {
		goto o
	}
	df = 0
	if N != 1 {
		goto an
	}
	dj = df
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(V+dj<<4)+12))
	if dk == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.T0[e6].(func(*base.Module, int32))(m, dk)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
o:
	e8 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.T0[e8].(func(*base.Module, int32))(m, V)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
	bW = aM
	bX = am
	dl = aN
	aP = aO
am:
	if dl == 0 {
		goto ap
	}
	if bX != 0 {
		goto aq
	}
ar:
	dm = 1
	switch bW + dm {
	case 0:
		goto as
	case 1:
		W = dm
		X = aP
		goto f
	default:
	}
	W = bW
	X = aP
f:
	m.G0 = X + 16
	return W
b:
	return 0
Z:
	W = -5
	X = l
	goto f
at:
	k = aG
	h = aF
	i = -4
	j = b
	goto a
ab:
	k = F
	h = G
	i = ab
	j = 0
	goto a
C:
	goto at
D:
	R = aG
	ai = da
	S = aF
	T = ab
	aj = bO
	U = eY
	ak = de
	al = bP
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1
	goto r
ad:
	aH = F
	bS = Y
	aI = G
	bT = 1
	bb = ab
	bc = Z
	bU = aR
	bd = aa
	goto B
s:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(eW+eX<<2)))
	da = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if eZ == da {
		de = K
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	de = e0 + K
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d+c9<<2))) = 0
	goto s
au:
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 1193046 <= uint32(c8) {
		goto s
	}
	c9 = c8
	goto E
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 1193046 <= uint32(c7) {
		goto s
	}
	if d != 0 {
		c9 = c7
		goto E
	}
	k = aG
	h = aF
	i = -4
	j = b
	goto a
j:
	eM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if eM != 1 {
		goto aw
	}
ax:
	if 10000000 < Q {
		goto ay
	}
	if D < s {
		goto az
	}
	if s <= 0 {
		goto aA
	}
	if 134217727 < uint32(s) {
		goto aB
	}
	cW = 1
	aC = int32(uint32(s+cW)>>(uint(cW)%32)) + s
aC:
	eP = *(*int32)(unsafe.Add(a, _consts[25]))
	a9 = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, C, aC<<4)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto b
	}
	if a9 == 0 {
		goto aD
	}
	cX = (aC - D) << 4
	if cX == 0 {
		aD = a9
		ba = aC
		goto F
	}
	base.MemoryFill(m, a9+D<<4, int32(0), cX)
	aD = a9
	ba = aC
F:
	aE = aD + D<<4
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = P + 1
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(aE))) = b
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bM <= 0 {
		goto G
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cY != 0 {
		goto aE
	}
	eR = *(*int32)(unsafe.Add(a, _consts[24]))
	bN = m.T0[eR].(func(*base.Module, int32) int32)(m, bM<<2)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bN
	if bN == 0 {
		goto aF
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cZ = bN
	c0 = eT
aG:
	c1 = c0 << 2
	if c1 == 0 {
		goto G
	}
	base.MemoryCopy(m, cZ, d, c1)
G:
	c2 = 1
	aF = aD
	aG = ba
	bO = D + c2
	bP = Q + c2
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bQ < 0 {
		goto av
	}
	if d == 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c3 == 0 {
		goto C
	}
	c4 = d + bQ<<2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	eU = *(*int32)(unsafe.Add(a, uint32(c3+bQ<<3)+4))
	if c5 < eU {
		goto au
	}
	v = aG
	w = aF
	x = bO
	y = K
	z = bP
	goto e
af:
	if d == 0 {
		goto aI
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+bi<<2)))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b4 = dD + bi<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 < b5 {
		v = c
		w = e
		x = g
		y = n
		z = o
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b6 < b3 {
		v = c
		w = e
		x = g
		y = n
		z = o
		goto e
	}
	s = c
	C = e
	D = g
	K = n
	Q = o
	aB = base.B2i32(b6 != b5)
	goto j
aI:
	k = c
	h = e
	i = -4
	j = b
	goto a
H:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eK <= cS {
		goto aJ
	}
	bL = 0
aK:
	if bL <= 0 {
		E = az
		A = aA
		ah = a7
		L = a8
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 <= cU {
		goto aL
	}
aM:
	if bL != 1 {
		v = az
		w = aA
		x = a7
		y = bK
		z = a8
		goto e
	}
	s = az
	C = aA
	D = a7
	K = bK
	Q = a8
	aB = aV
	goto j
I:
	az = B
	cS = as
	aA = ae
	a7 = I
	bK = bw
	a8 = at
	cT = 1
	goto H
J:
	k = B
	h = ae
	i = cR
	j = bs
	goto a
K:
	cR = -5
	goto J
A:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cQ
	s = c
	C = e
	D = g
	K = n
	Q = o
	aB = cQ
	goto j
L:
	aH = c
	bS = P
	aI = e
	bT = cP
	bb = -4
	bc = g
	bU = n
	bd = o
	goto B
ag:
	cP = 0
	goto L
aN:
	cO = 0
	if cO <= ad {
		v = c
		w = e
		x = g
		y = n
		z = o
		goto e
	}
	cP = cO
	goto L
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 4
	H = l + 12
	if t == 0 {
		goto M
	}
	if H == 0 {
		goto M
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aS = an & 255
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 <= an {
		goto aO
	}
	if aT < 2 {
		goto c
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	if -65 < dF {
		goto c
	}
	if uint32(an) <= 4294967263 {
		goto aP
	}
	if aT == 2 {
		goto c
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	if -65 < dH {
		goto c
	}
	if uint32(an) <= 4294967279 {
		goto aQ
	}
	if uint32(aT) < 4 {
		goto c
	}
	dK = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	if -65 < dK {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 4
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	b9 = aS<<18&1835008 | dL&63<<12
	if uint32(b9-1114112) < 4293918720 {
		goto c
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	ca = 63
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	q = dM&ca | dN&ca<<6 | b9
t:
	if q < 0 {
		goto aR
	}
	cb = 0
	if q <= 255 {
		goto aS
	}
	if uint32(q) < 55296 {
		goto k
	}
	if uint32(q-57344) < 8190 {
		goto k
	}
	if uint32(q-65536) <= 1048575 {
		goto k
	}
	ad = -1
p:
	switch ad {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
		goto aN
	}
u:
	q = bk
	goto t
N:
	bk = -1
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto N
M:
	if H == 0 {
		goto N
	}
	goto c
aO:
	if aT <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	q = aS
	goto t
aP:
	if uint32(an) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	q = aS<<6&1984 | dG&63
	goto t
aQ:
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	b7 = aS << 12 & 61440
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	bj = b7 | dI&63<<6
	if uint32(bj) < 2048 {
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	b8 = bj | dJ&63
	if uint32(bj) < 55296 {
		bk = b8
		goto u
	}
	if uint32(b7) < 57344 {
		goto c
	}
	bk = b8
	goto u
aR:
	k = c
	h = e
	i = -7
	j = b
	goto a
aT:
	eG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eG != 0 {
		v = c
		w = e
		x = g
		y = n
		z = o
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if eH <= 0 {
		v = c
		w = e
		x = g
		y = n
		z = o
		goto e
	}
	goto A
aU:
	aV = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dZ < aV {
		s = c
		C = e
		D = g
		K = n
		Q = o
		aB = aV
		goto j
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if d0 <= 0 {
		s = c
		C = e
		D = g
		K = n
		Q = o
		aB = aV
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d1+d2<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 <= aW {
		goto aV
	}
aW:
	ci = P + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d5 <= ci {
		goto aX
	}
	if 10000000 < o {
		goto aY
	}
	if g < c {
		goto aZ
	}
	if c <= 0 {
		goto a0
	}
	if 134217727 < uint32(c) {
		goto a1
	}
	cj = 1
	ap = int32(uint32(c+cj)>>(uint(cj)%32)) + c
a2:
	d6 = *(*int32)(unsafe.Add(a, _consts[25]))
	aX = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, e, ap<<4)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	if aX == 0 {
		goto a3
	}
	ck = (ap - g) << 4
	if ck == 0 {
		aY = ap
		aq = aX
		goto O
	}
	base.MemoryFill(m, aX+g<<4, int32(0), ck)
	aY = ap
	aq = aX
O:
	ar = aq + g<<4
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ar))) = b
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bt <= 0 {
		goto P
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if cl != 0 {
		goto a4
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[24]))
	bu = m.T0[d8].(func(*base.Module, int32) int32)(m, bt<<2)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bu
	if bu == 0 {
		goto a5
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cm = bu
	cn = ea
a6:
	co = cn << 2
	if co == 0 {
		goto P
	}
	base.MemoryCopy(m, cm, d, co)
P:
	cp = 1
	eb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bv = eb
	cq = aY
	cr = g + cp
	cs = aq
	ct = o + cp
a7:
	if 0 <= bv {
		goto a8
	}
a9:
	as = 1
	B = cq
	I = cr
	ae = cs
	at = ct
	bw = n
ba:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if as == ed {
		goto I
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = ee + bw
	u = l1 + aZ
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ef == 0 {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if as < eg {
		goto bb
	}
	if 10000000 < at {
		cR = -6
		goto J
	}
	if I < B {
		goto bc
	}
	if B <= 0 {
		goto bd
	}
	if 134217727 < uint32(B) {
		goto K
	}
	cv = 1
	au = int32(uint32(B+cv)>>(uint(cv)%32)) + B
be:
	eh = *(*int32)(unsafe.Add(a, _consts[25]))
	a0 = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, ae, au<<4)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	if a0 == 0 {
		goto K
	}
	cw = (au - I) << 4
	if cw == 0 {
		a1 = au
		av = a0
		goto Q
	}
	base.MemoryFill(m, a0+I<<4, int32(0), cw)
	a1 = au
	av = a0
Q:
	aw = av + I<<4
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aw))) = bs
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bx <= cx {
		goto R
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cy != 0 {
		goto bf
	}
	ej = *(*int32)(unsafe.Add(a, _consts[24]))
	by = m.T0[ej].(func(*base.Module, int32) int32)(m, bx<<2)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = by
	if by == 0 {
		goto bg
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cz = by
	cA = el
bh:
	cB = cA << 2
	if cB == 0 {
		goto R
	}
	base.MemoryCopy(m, cz, d, cB)
R:
	cC = 1
	a2 = a1
	a3 = av
	bz = I + cC
	bA = at + cC
bi:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 4
	J = l + 12
	if u == 0 {
		goto S
	}
	if J == 0 {
		goto S
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	a4 = ax & 255
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 0 <= ax {
		goto bj
	}
	if a5 < 2 {
		goto d
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if -65 < em {
		goto d
	}
	if uint32(ax) <= 4294967263 {
		goto bk
	}
	if a5 == 2 {
		goto d
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if -65 < eo {
		goto d
	}
	if uint32(ax) <= 4294967279 {
		goto bl
	}
	if uint32(a5) < 4 {
		goto d
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	if -65 < er {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 4
	es = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	cF = a4<<18&1835008 | es&63<<12
	if uint32(cF-1114112) < 4293918720 {
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	cG = 63
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	r = et&cG | eu&cG<<6 | cF
v:
	if r < 0 {
		goto bm
	}
	cH = as + 1
	cI = 0
	if r <= 255 {
		goto bn
	}
	if uint32(r) < 55296 {
		goto l
	}
	if uint32(r-57344) < 8190 {
		goto l
	}
	if uint32(r-65536) <= 1048575 {
		goto l
	}
	ag = -1
q:
	if ag == 1 {
		as = cH
		B = a2
		I = bz
		ae = a3
		at = bA
		bw = aZ
		goto ba
	}
	az = a2
	cS = cH
	aA = a3
	a7 = bz
	bK = aZ
	a8 = bA
	cT = ag
	goto H
bo:
	dY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ad = base.B2i32(q == dY)
	goto p
g:
	ad = ac
	goto p
k:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(bl-100) < 37 {
		goto T
	}
	switch bl - 1 {
	case 0, 3, 4:
		ac = -1
		goto g
	case 1:
		goto bo
	case 2:
		goto bp
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto T
	default:
		br = cb
	}
U:
	ac = br
	goto g
aS:
	if 31 < q {
		goto k
	}
	cc = -1
	if 13 < uint32(q) {
		ac = cc
		goto g
	}
	if int32(1)<<(uint(q)%32)&9728 == 0 {
		ac = cc
		goto g
	}
	goto k
T:
	bq = 0
	dW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cg = Fn12892(m, bl, q, bq, bq, dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if dX == bq {
		br = cg
		goto U
	}
	br = base.B2i32(cg == 0)
	goto U
bp:
	bm = 0
	dO = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if dO <= bm {
		ac = bm
		goto g
	}
	bn = bm
	bo = 0
	cd = cb
bq:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(dP+bo)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bp = Fn12892(m, dR, q, dS, dT, dU)
	a = m.M
	switch dQ {
	case 0:
		goto br
	default:
	case 2:
		goto bs
	}
	if bp == 0 {
		aU = 1
		goto w
	}
	ad = 0
	goto p
bt:
	ac = aU
	goto g
w:
	cf = cd + 1
	dV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if cf < dV {
		bn = aU
		bo = bo + 4
		cd = cf
		goto bq
	}
	goto bt
br:
	if bp != 0 {
		goto bu
	}
	ce = bn
bv:
	aU = ce
	goto w
bs:
	if bp == 0 {
		aU = bn
		goto w
	}
	ad = 0
	goto p
bu:
	ce = 1
	goto bv
aV:
	if d == 0 {
		goto bw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ch == 0 {
		goto bx
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d+aW<<2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(ch+aW<<3)+4))
	if d4 <= d3 {
		v = c
		w = e
		x = g
		y = n
		z = o
		goto e
	}
	goto aW
bw:
	k = c
	h = e
	i = -4
	j = b
	goto a
bx:
	k = c
	h = e
	i = -4
	j = b
	goto a
aX:
	bv = aW
	cq = c
	cr = g
	cs = e
	ct = o
	goto a7
aY:
	k = c
	h = e
	i = -6
	j = b
	goto a
aZ:
	aY = c
	aq = e
	goto O
a0:
	ap = 4
	goto a2
a1:
	k = c
	h = e
	i = -5
	j = b
	goto a
a3:
	k = c
	h = e
	i = -5
	j = b
	goto a
a4:
	cm = cl
	cn = bt
	goto a6
a5:
	N = aY
	V = aq
	aM = -5
	am = d
	aN = b
	aO = l
	goto n
a8:
	cu = d + bv<<2
	ec = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ec + 1
	goto a9
bb:
	a2 = B
	a3 = ae
	bz = I
	bA = at
	goto bi
bc:
	a1 = B
	av = ae
	goto Q
bd:
	au = 4
	goto be
bf:
	cz = cy
	cA = bx
	goto bh
bg:
	N = a1
	V = av
	aM = -5
	am = d
	aN = bs
	aO = l
	goto n
x:
	r = bC
	goto v
V:
	bC = -1
	goto x
d:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	goto V
S:
	if J == 0 {
		goto V
	}
	goto d
bj:
	if a5 <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	r = a4
	goto v
bk:
	if uint32(ax) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	en = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	r = a4<<6&1984 | en&63
	goto v
bl:
	*(*int32)(unsafe.Add(a, uint32(J))) = 3
	cD = a4 << 12 & 61440
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bB = cD | ep&63<<6
	if uint32(bB) < 2048 {
		goto d
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	cE = bB | eq&63
	if uint32(bB) < 55296 {
		bC = cE
		goto x
	}
	if uint32(cD) < 57344 {
		goto d
	}
	bC = cE
	goto x
bm:
	k = a2
	h = a3
	i = -7
	j = b
	goto a
by:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ag = base.B2i32(r == eF)
	goto q
h:
	ag = af
	goto q
l:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(bD-100) < 37 {
		goto W
	}
	switch bD - 1 {
	case 0, 3, 4:
		af = -1
		goto h
	case 1:
		goto by
	case 2:
		goto bz
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto W
	default:
		bJ = cI
	}
X:
	af = bJ
	goto h
bn:
	if 31 < r {
		goto l
	}
	cJ = -1
	if 13 < uint32(r) {
		af = cJ
		goto h
	}
	if int32(1)<<(uint(r)%32)&9728 == 0 {
		af = cJ
		goto h
	}
	goto l
W:
	bI = 0
	eD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cN = Fn12892(m, bD, r, bI, bI, eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if eE == bI {
		bJ = cN
		goto X
	}
	bJ = base.B2i32(cN == 0)
	goto X
bz:
	bE = 0
	ev = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ev <= bE {
		af = bE
		goto h
	}
	bF = bE
	bG = 0
	cK = cI
bA:
	ew = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(ew+bG)))
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	ey = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bH = Fn12892(m, ey, r, ez, eA, eB)
	a = m.M
	switch ex {
	case 0:
		goto bB
	default:
	case 2:
		goto bC
	}
	if bH == 0 {
		a6 = 1
		goto y
	}
	ag = 0
	goto q
bD:
	af = a6
	goto h
y:
	cM = cK + 1
	eC = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if cM < eC {
		bF = a6
		bG = bG + 4
		cK = cM
		goto bA
	}
	goto bD
bB:
	if bH != 0 {
		goto bE
	}
	cL = bF
bF:
	a6 = cL
	goto y
bC:
	if bH == 0 {
		a6 = bF
		goto y
	}
	ag = 0
	goto q
bE:
	cL = 1
	goto bF
aJ:
	bL = cT
	goto aK
aL:
	if d != 0 {
		cV = d + cU<<2
		eL = *(*int32)(unsafe.Add(a, uint32(cV)))
		*(*int32)(unsafe.Add(a, uint32(cV))) = eL - 1
		goto aM
	}
	k = az
	h = aA
	i = -4
	j = b
	goto a
Y:
	aF = C
	aG = s
	bO = D
	bP = Q
	goto aH
aw:
	eN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aB^1|base.B2i32(eN < 0) != 0 {
		goto Y
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eO <= P+1 {
		goto Y
	}
	goto ax
ay:
	k = s
	h = C
	i = -6
	j = b
	goto a
az:
	aD = C
	ba = s
	goto F
aA:
	aC = 4
	goto aC
aB:
	k = s
	h = C
	i = -5
	j = b
	goto a
aD:
	k = s
	h = C
	i = -5
	j = b
	goto a
aE:
	cZ = cY
	c0 = bM
	goto aG
aF:
	N = ba
	V = aD
	aM = -5
	am = d
	aN = b
	aO = l
	goto n
ai:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e1 != 0 {
		R = aH
		ai = 0
		S = aI
		T = bb
		aj = bc
		U = b
		ak = bU
		al = bd
		goto i
	}
	goto aj
ak:
	k = E
	h = A
	i = -1
	j = b
	goto a
al:
	N = E
	V = A
	aM = -4
	am = d
	aN = aK
	aO = l
	goto n
an:
	bh = V + 28
	dg = df
bG:
	dh = *(*int32)(unsafe.Add(a, uint32(bh-16)))
	if dh != 0 {
		goto bH
	}
bI:
	di = *(*int32)(unsafe.Add(a, uint32(bh)))
	if di != 0 {
		goto bJ
	}
bK:
	bV = dg + 2
	if N&2147483646 != bV {
		bh = bh + 32
		dg = bV
		goto bG
	}
	if N&1 == 0 {
		goto o
	}
	dj = bV
	goto ao
bH:
	e2 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.T0[e2].(func(*base.Module, int32))(m, dh)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto b
	}
	goto bI
bJ:
	e4 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.T0[e4].(func(*base.Module, int32))(m, di)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	goto bK
ap:
	W = -4
	X = aP
	goto f
aq:
	fa = *(*int32)(unsafe.Add(a, _consts[18]))
	m.T0[fa].(func(*base.Module, int32))(m, bX)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	goto ar
as:
	W = 0
	X = aP
	goto f
}
func Fn13366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, cJ, rG, f0, rH, a5, a6, rI, rJ, f1, rK, rL, rM, cK, a7, rN int32
	var rO, rP, rQ, f2, a8, ae, cL, rR, g, d, f3, f4, f5, cM, aR, a9 int32
	var f6, rS, rT, f7, rU, rV, ba, f8, cN, f9, ga, gb, af, gc, gd, bb int32
	var ge, rW, bc, gf, gg, rX, rY, rZ, r0, cO, cP, gh, bd, be, ag, D int32
	var cQ, gi, gj, E, gk, bf, gl, bg, gm, gn, gp, gq, r1, r2, F, gr int32
	var gs, cR, gt, r3, r4, gu, gv, bh, gw, r, j, r5, bi, A, gx, gy int32
	var cS, bj, gz, G, gA, bk, gB, bl, gC, gD, gE, gF, r6, r7, H, gG int32
	var gH, cT, gI, r8, r9, gJ, gK, bm, ah, sa, gL, gM, cU, sb, gN, gO int32
	var gP, sc, gQ, sd, se, gR, gS, gT, gU, gV, sf, gW, I, gX, bn, gY int32
	var bo, gZ, g0, g1, g2, sg, sh, J, g3, g4, cV, g5, si, sj, g6, g7 int32
	var bp, g8, g9, sk, ha, cW, sl, bq, hb, sm, ai, hc, hd, br, sn, so int32
	var sp, cX, cY, cZ, he, hf, bs, hg, hh, c0, sq, c1, sr, bt, hi, hj int32
	var ss, st, su, c2, sv, hk, sw, sx, c3, hl, hm, hn, c4, c5, bu, ho int32
	var bv, hp, sy, sz, sA, sB, sC, c6, aj, hq, c7, hr, c8, hs, c9, ht int32
	var da, hu, sD, sE, hv, hw, hx, sF, sG, k, hy, hz, sH, hA, sI, hB int32
	var sJ, hC, sK, hD, sL, hE, sM, hF, sN, hG, sO, hH, sP, hI, sQ, hJ int32
	var sR, hK, sS, hL, sT, sU, bw, hM, aS, hN, hO, db, sV, hP, hQ, hR int32
	var ak, hS, aT, dc, hT, hU, hV, hW, hX, hY, hZ, dd, h0, h1, bx, h2 int32
	var h3, h4, al, de, sW, h, e, h5, h6, h7, df, aU, by, h8, sX, sY int32
	var h9, sZ, s0, bz, ia, dg, ib, ic, id, am, ie, ig, bA, ih, s1, bB int32
	var ii, ij, s2, s3, s4, s5, dh, di, ik, bC, bD, an, K, dj, il, im int32
	var L, in, bE, io, bF, ip, iq, ir, is, s6, s7, N, it, iu, dk, iv int32
	var s8, s9, iw, ix, bG, iy, s, l, ta, bH, B, iz, iA, dl, bI, iB int32
	var O, iC, bJ, iD, bK, iE, iF, iG, iH, tb, tc, P, iI, iJ, dm, iK int32
	var td, te, iL, iM, bL, ao, tf, iN, iO, dn, tg, iP, iQ, iR, th, iS int32
	var ti, tj, iT, iU, iV, iW, iX, tk, iY, Q, iZ, bM, i0, bN, i1, i2 int32
	var i3, i4, tl, tm, R, i5, i6, do, i7, tn, to, i8, i9, bO, ja, jb int32
	var tp, jc, dp, tq, bP, jd, tr, ap, je, jf, bQ, ts, tt, tu, dq, dr int32
	var ds, jg, jh, bR, ji, jj, dt, tv, du, tw, bS, jk, jl, tx, ty, tz int32
	var dv, tA, jm, tB, tC, dw, jn, jo, jp, dx, dy, bT, jq, bU, jr, tD int32
	var tE, tF, tG, tH, dz, aq, js, dA, jt, dB, ju, dC, jv, dD, jw, tI int32
	var tJ, jx, jy, jz, tK, tL, n, jA, jB, tM, jC, tN, jD, tO, jE, tP int32
	var jF, tQ, jG, tR, jH, tS, jI, tT, jJ, tU, jK, tV, jL, tW, jM, tX int32
	var jN, tY, tZ, bV, jO, aV, jP, jQ, dE, t0, jR, jS, jT, ar, jU, aW int32
	var dF, jV, jW, jX, jY, jZ, j0, j1, dG, j2, j3, bW, j4, j5, j6, dH int32
	var S, dI, t1, j7, j8, j9, t, dJ, dK, ka, dL, dM, dN, as, bX, kb int32
	var t2, t3, kc, t4, t5, t6, t7, t8, t9, ua, ub, kd, uc, ke, kf, kg int32
	var kh, ki, kj, kk, kl, km, dO, bY, dP, ud, kn, ko, kp, kq, u, dQ int32
	var dR, kr, dS, dT, dU, at, bZ, ks, ue, uf, kt, ug, uh, ui, uj, uk int32
	var ul, um, un, ku, uo, kv, kw, kx, ky, kz, kA, kB, kC, kD, au, dV int32
	var up, i, f, kE, kF, kG, dW, aX, b0, kH, uq, ur, kI, us, ut, b1 int32
	var kJ, dX, kK, kL, kM, av, kN, kO, b2, kP, uu, b3, kQ, kR, uv, uw int32
	var ux, uy, dY, dZ, kS, b4, b5, aw, T, d0, kT, kU, U, kV, b6, kW int32
	var b7, kX, kY, kZ, k0, uz, uA, V, k1, k2, d1, k3, uB, uC, k4, k5 int32
	var b8, k6, v, o, uD, b9, C, k7, k8, d2, ca, k9, W, la, cb, lb int32
	var cc, lc, ld, le, lf, uE, uF, X, lg, lh, d3, li, uG, uH, lj, lk int32
	var cd, ax, uI, ll, lm, d4, uJ, ln, lo, lp, uK, lq, uL, uM, lr, ls int32
	var lt, lu, lv, uN, lw, Y, lx, ce, ly, cf, lz, lA, lB, lC, uO, uP int32
	var Z, lD, lE, d5, lF, uQ, uR, lG, lH, cg, lI, lJ, uS, lK, d6, uT int32
	var ch, lL, uU, ay, lM, lN, ci, uV, uW, uX, d7, d8, d9, lO, lP, cj int32
	var lQ, lR, ea, uY, eb, uZ, ck, lS, lT, u0, u1, u2, ec, u3, lU, u4 int32
	var u5, ed, lV, lW, lX, ee, ef, cl, lY, cm, lZ, u6, u7, u8, u9, va int32
	var eg, az, l4, eh, l5, ei, l6, ej, l7, ek, l8, vb, vc, l9, ma, mb int32
	var vd, ve, p, mc, md, vf, me, vg, mf, vh, mg, vi, mh, vj, mi, vk int32
	var mj, vl, mk, vm, ml, vn, mm, vo, mn, vp, mo, vq, mp, vr, vs, cn int32
	var mq, aY, mr, ms, el, vt, mt, mu, mv, aA, mw, aZ, em, mx, my, mz int32
	var mA, mB, mC, mD, en, mE, mF, co, mG, mH, mI, vu, vv, vw, vx, vy int32
	var vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, mJ, c, eo, mK int32
	var vL, ep, mL, vM, mM, eq, cp, vN, mN, mO, mP, vO, mQ, vP, vQ, mR int32
	var er, cq, vR, mS, mT, mU, vS, mV, vT, vU, mW, mX, vV, mY, es, cr int32
	var mZ, m0, vW, m1, vX, vY, m2, vZ, et, v0, m3, aB, v1, m4, v2, m5 int32
	var v3, m6, v4, m7, m8, v5, v6, v7, v8, v9, eu, cs, wa, m9, na, nb int32
	var wb, nc, wc, wd, nd, we, wf, wg, ne, wh, nf, wi, wj, ev, wk, ng int32
	var ew, ex, nh, ey, wl, ni, ez, nj, nk, nl, wm, nm, wn, wo, nn, no int32
	var wp, np, ct, eA, wq, nq, eB, eC, nr, ns, wr, nt, ws, wt, nu, nv int32
	var nw, cu, aa, wu, eD, eE, nx, ny, nz, wv, nA, ww, wx, nB, nC, nD int32
	var nE, nF, eF, cv, nG, eG, nH, nI, cw, eH, nJ, eI, nK, nL, wy, nM int32
	var wz, wA, nN, nO, nP, eJ, ab, wB, eK, eL, nQ, nR, nS, wC, nT, wD int32
	var wE, nU, nV, wF, wG, a0, nW, nX, wH, cx, eM, wI, nY, nZ, n0, n1 int32
	var wJ, n2, wK, wL, n3, n4, wM, wN, eN, aC, eO, eP, a1, n5, n6, n7 int32
	var wO, n8, wP, wQ, n9, eQ, aD, oa, ob, oc, wR, od, wS, wT, oe, eR int32
	var aE, eS, of, og, oh, wU, oi, wV, wW, oj, ok, eT, cy, ol, eU, wX int32
	var om, eV, on, oo, wY, op, wZ, w0, oq, or, os, eW, ot, eX, eY, ou int32
	var ov, ow, eZ, aF, e0, e1, w, e2, ox, oy, aG, a2, oz, w1, oA, cz int32
	var w2, oB, oC, e3, oD, oE, w3, oF, w4, w5, oG, oH, w6, e4, oI, x int32
	var w7, oJ, oK, oL, e5, oM, oN, w8, oO, w9, xa, oP, oQ, xb, e6, cA int32
	var oR, xc, oS, e7, e8, oT, oU, xd, oV, xe, xf, oW, oX, aH, e9, fa int32
	var oY, oZ, o0, xg, o1, xh, xi, o2, xj, xk, o3, o4, fb, fc, o5, o6 int32
	var xl, o7, xm, xn, o8, o9, aI, fd, fe, pa, pb, pc, xo, pd, xp, xq int32
	var pe, xr, xs, pf, ff, fg, pg, ph, xt, pi, xu, xv, pj, pk, aJ, fh int32
	var fi, pl, pm, pn, xw, po, xx, xy, pp, xz, xA, aK, pq, xB, pr, ps int32
	var pt, pu, pv, pw, px, py, fj, fk, pz, pA, pB, fl, aL, fm, fn, y int32
	var fo, pC, pD, aM, a3, pE, xC, pF, cB, xD, pG, pH, fp, pI, pJ, xE int32
	var pK, xF, xG, pL, pM, xH, fq, pN, z, xI, pO, pP, pQ, fr, pR, pS int32
	var xJ, pT, xK, xL, pU, pV, xM, fs, cC, pW, xN, pX, ft, fu, pY, pZ int32
	var xO, p0, xP, xQ, p1, p2, aN, fv, fw, p3, p4, p5, xR, p6, xS, xT int32
	var p7, xU, xV, p8, p9, fx, fy, qa, qb, xW, qc, xX, xY, qd, qe, aO int32
	var fz, fA, qf, qg, qh, xZ, qi, x0, x1, qj, x2, x3, qk, fB, fC, ql int32
	var qm, x4, qn, x5, x6, qo, qp, aP, fD, fE, qq, qr, qs, x7, qt, x8 int32
	var x9, qu, ya, yb, aQ, qv, yc, qw, qx, qy, qz, qA, qB, qC, qD, qE int32
	var yd, ye, fF, yf, qF, fG, fH, qG, fI, yg, qH, fJ, qI, qJ, qK, yh int32
	var qL, yi, yj, qM, qN, yk, qO, fK, qP, fL, yl, qQ, fM, fN, qR, qS int32
	var ym, qT, yn, yo, qU, qV, qW, cD, ac, yp, fO, fP, qX, qY, qZ, yq int32
	var q0, yr, ys, q1, q2, q3, q4, q5, fQ, cE, q6, fR, q7, q8, fS, q9 int32
	var fT, ra, fU, rb, rc, yt, rd, yu, yv, re, rf, rg, fV, ad, yw, fW int32
	var fX, rh, ri, rj, yx, rk, yy, yz, rl, rm, yA, yB, a4, rn, ro, yC int32
	var cF, fY, yD, rp, rq, rr, rs, yE, rt, yF, yG, ru, rv, yH, fZ, rw int32
	var rx, ry, b, yI, rz, rA, rB, yJ, yK, rC, yL, yM, rD, yN, yO, rE int32
	var yP, rF int32
	var cG, cH, cI int64
	_, _, _, _, _, _, _, _ = rW, s1, uc, uo, uu, wh, xB, yc
	q = l2
	cJ = 0
	rG = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cJ < rG {
		goto ac
	}
	er = q + 5
E:
	if l1 == 0 {
		goto F
	}
	if uint32(er) < uint32(q+4) {
		goto F
	}
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if 14 <= cq {
		goto ae
	}
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	mY = int32(int64(vV) | int64(l3<<(uint(cq)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(mY)
	es = mY
	cr = cq + 3
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = cr
	if 9 <= cr {
		goto ag
	}
	if cr <= 0 {
		goto G
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m2 + 1
	vZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m2+vZ))) = uint8(es)
G:
	et = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(et)
	v0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = et
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m3 + aB
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28]))) = (v0-aB)&7 + aB
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m3+v1))) = uint8(q)
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m4 + aB
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m5 = 8
	v3 = int32(uint32(q) >> (uint(m5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m4+v2))) = uint8(v3)
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m6 + aB
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m7 = q ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(m6+v4))) = uint8(m7)
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m8 + aB
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v6 = int32(uint32(m7) >> (uint(m5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m8+v5))) = uint8(v6)
	if q == et {
		goto H
	}
	if q == 0 {
		goto H
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, v7+v8, l1, q)
H:
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v9 + q
I:
	fZ = 0
ah:
	rw = l0 + fZ
	rx = 0
	*(*uint16)(unsafe.Add(a, uint32(rw+152))) = uint16(rx)
	*(*uint16)(unsafe.Add(a, uint32(rw+148))) = uint16(rx)
	ry = fZ + 8
	if ry != 1144 {
		fZ = ry
		goto ah
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = 0
	yI = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(yI)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = b
	if l3 != 0 {
		goto ai
	}
aj:
	return
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aC
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	eP = eO + 65280
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	if 12 <= aC {
		goto ak
	}
	eQ = int32(int64(eN) | int64(eP<<(uint(aC)%32)))
	aD = aC + 5
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aD
	if 12 <= aD {
		goto am
	}
	eR = int32(int64(eQ) | int64(a1<<(uint(aD)%32)))
	aE = aD + 5
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aE
	eS = c + 65533
	if 13 <= aE {
		goto ao
	}
	ok = int32(int64(eR) | int64(eS<<(uint(aE)%32)))
	eT = aE + 4
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = eT
	cy = eT
	ol = ok
	eU = -1
aq:
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[32]))))
	om = int32(*(*uint16)(unsafe.Add(a, uint32(l0+wX<<2)+2686)))
	eV = int32(int64(ol) | int64(om<<(uint(cy)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(eV)
	if 14 <= cy {
		goto ar
	}
	os = eV
	eW = cy + 3
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = eW
	ot = eU + 1
	if c != ot {
		cy = eW
		ol = os
		eU = ot
		goto aq
	}
	eX = 0
	if eX <= eO {
		goto at
	}
au:
	fj = 0
	if fj <= a1 {
		goto av
	}
aw:
	qE = 0
	yd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if yd == qE {
		goto ax
	}
	fF = qE
ay:
	yf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	qF = yf + fF
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(qF+2))))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(qF))))
	if fH == 0 {
		goto az
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+uint32(_consts[34]))))
	fK = qO << 2
	qP = S + fK
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(qP)+1030)))
	yl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(qP)+1028)))
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	fN = int32(int64(yl) | int64(qQ<<(uint(fM)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(fN)
	if 16-fL < fM {
		goto aA
	}
	cD = fN
	ac = fL + fM
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = ac
	if 236 <= uint32((qO-28)&255) {
		goto aC
	}
	cE = ac
	q6 = cD
aD:
	fR = fH - 1
	if uint32(fH) < 257 {
		goto aE
	}
	q7 = int32(uint32(fR)>>7) + 23309264
aF:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(q7))))
	fS = q8 << 2
	q9 = bY + fS
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(q9)+2)))
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(q9))))
	fU = int32(int64(q6) | int64(ra<<(uint(cE)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(fU)
	if 16-fT < cE {
		goto aG
	}
	fV = fU
	ad = cE + fT
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = ad
	if uint32(q8) < 4 {
		rn = ad
		goto aI
	}
	yw = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[35])))
	fW = fR - yw
	fX = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[36])))
	if 16-fX < ad {
		goto aJ
	}
	yB = int32(int64(fV) | int64(fW<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(yB)
	a4 = ad + fX
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = a4
	rn = a4
aI:
	ro = fF + 3
	yC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if uint32(ro) < uint32(yC) {
		fF = ro
		goto ay
	}
	cF = rn
aK:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(S)+1026)))
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(S)+1024)))
	rq = int32(int64(yD) | int64(rp<<(uint(cF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(rq)
	if 16-fY < cF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = cF + fY
aM:
	goto I
aN:
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	eN = int32(int64(wN) | int64(eq<<(uint(cp)%32)))
	aC = cp + 3
	goto J
F:
	eu = l3 + 2
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if 14 <= cs {
		goto aO
	}
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	wg = int32(int64(wf) | int64(eu<<(uint(cs)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(wg)
	ne = cs + 3
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = ne
	wh = 23309776
	nf = 0
	wi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if wi == nf {
		goto aQ
	}
	ev = nf
aR:
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	ng = wk + ev
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ng+2))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ng))))
	if ex == 0 {
		goto aS
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+uint32(_consts[34]))))
	ct = np << 2
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+uint32(_consts[37]))))
	wq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+uint32(_consts[38]))))
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	eC = int32(int64(wq) | int64(nq<<(uint(eB)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(eC)
	if 16-eA < eB {
		goto aT
	}
	cu = eC
	aa = eA + eB
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aa
	if 236 <= uint32((np-28)&255) {
		goto aV
	}
	cv = aa
	nG = cu
aW:
	eG = ex - 1
	if uint32(ex) < 257 {
		goto aX
	}
	nH = int32(uint32(eG)>>7) + 23309264
aY:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	cw = nI << 2
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+uint32(_consts[39]))))
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+uint32(_consts[40]))))
	eI = int32(int64(nG) | int64(nJ<<(uint(cv)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(eI)
	if 16-eH < cv {
		goto aZ
	}
	eJ = eI
	ab = cv + eH
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = ab
	if uint32(nI) < 4 {
		nW = ab
		goto a1
	}
	wB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[35])))
	eK = eG - wB
	eL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[36])))
	if 16-eL < ab {
		goto a2
	}
	wG = int32(int64(eJ) | int64(eK<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(wG)
	a0 = ab + eL
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = a0
	nW = a0
a1:
	nX = ev + 3
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if uint32(nX) < uint32(wH) {
		ev = nX
		goto aR
	}
	cx = nW
a3:
	eM = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	nY = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	nZ = int32(int64(wI) | int64(nY<<(uint(cx)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(nZ)
	if 16-eM < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = cx + eM
a5:
	goto I
ac:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rH = *(*int32)(unsafe.Add(a, uint32(f0)+44))
	if rH == 2 {
		goto a6
	}
a7:
	ae = l0 + 2840
	cL = 0
	rR = m.G0
	g = rR - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = 2461016260608
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = -1
	cM = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if cL < cM {
		goto a8
	}
	f9 = cL
	ga = f5
a9:
	gb = f9
	af = ga
ba:
	gc = 1
	gd = gb + gc
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = gd
	bb = 2
	ge = af + gc
	rW = base.B2i32(af < bb)
	if af < bb {
		goto bb
	}
	bc = 0
bc:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+gd<<(uint(bb)%32)))) = bc
	gf = bc << 2
	gg = 1
	*(*uint16)(unsafe.Add(a, uint32(d+gf))) = uint16(gg)
	rX = 0
	*(*uint8)(unsafe.Add(a, uint32(bc+(l0+5208)))) = uint8(rX)
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = rY - gg
	if f4 != 0 {
		goto bd
	}
be:
	if af < bb {
		goto bf
	}
	cO = af
bg:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if cP < 2 {
		gb = cP
		af = cO
		goto ba
	}
	gh = cP
	bd = cO
bh:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bd
	be = l0 + 5208
	ag = l0 + 2908
	D = int32(uint32(gh) >> 1)
bi:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag+D<<2)))
	gi = D << 1
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if gj < gi {
		bh = D
		goto g
	}
	E = gi
	gk = gj
	bf = D
bj:
	if gk <= E {
		F = E
		goto h
	}
	gl = E | 1
	bg = 2
	gm = *(*int32)(unsafe.Add(a, uint32(ag+gl<<(uint(bg)%32))))
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(d+gm<<(uint(bg)%32)))))
	gp = *(*int32)(unsafe.Add(a, uint32(ag+E<<(uint(bg)%32))))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(d+gp<<(uint(bg)%32)))))
	if uint32(gq) <= uint32(gn) {
		goto bk
	}
bl:
	F = gl
h:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(d+cQ<<2))))
	gs = 2
	cR = *(*int32)(unsafe.Add(a, uint32(ag+F<<(uint(gs)%32))))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(d+cR<<(uint(gs)%32)))))
	if uint32(gr) < uint32(gt) {
		goto bm
	}
	if gr != gt {
		goto K
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(be+cQ))))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+be))))
	if uint32(r4) < uint32(r3) {
		goto K
	}
	bh = bf
g:
	*(*int32)(unsafe.Add(a, uint32(ag+bh<<2))) = cQ
	gw = 1
	if gw < D {
		D = D - gw
		goto bi
	}
	r = l0 + 5208
	j = l0 + 2908
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	bi = r5
	A = cM
bn:
	gx = 1
	gy = bi - gx
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = gy
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bj = *(*int32)(unsafe.Add(a, uint32(j+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bj
	if bi < 3 {
		bm = gx
		goto i
	}
	gz = 2
	G = gz
	gA = gy
	bk = 1
bo:
	if gA <= G {
		H = G
		goto j
	}
	gB = G | 1
	bl = 2
	gC = *(*int32)(unsafe.Add(a, uint32(j+gB<<(uint(bl)%32))))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(d+gC<<(uint(bl)%32)))))
	gE = *(*int32)(unsafe.Add(a, uint32(j+G<<(uint(bl)%32))))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(d+gE<<(uint(bl)%32)))))
	if uint32(gF) <= uint32(gD) {
		goto bp
	}
bq:
	H = gB
j:
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(d+bj<<(uint(gz)%32)))))
	gH = 2
	cT = *(*int32)(unsafe.Add(a, uint32(j+H<<(uint(gH)%32))))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(d+cT<<(uint(gH)%32)))))
	if uint32(gG) < uint32(gI) {
		goto br
	}
	if gG != gI {
		goto L
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+bj))))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(cT+r))))
	if uint32(r9) < uint32(r8) {
		goto L
	}
	bm = bk
i:
	ah = 2
	*(*int32)(unsafe.Add(a, uint32(j+bm<<(uint(ah)%32)))) = bj
	sa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	gL = 1
	gM = sa - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = gM
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(j+gM<<(uint(ah)%32)))) = cS
	sb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	gN = sb - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = gN
	*(*int32)(unsafe.Add(a, uint32(j+gN<<(uint(ah)%32)))) = cU
	gO = d + A<<(uint(ah)%32)
	gP = d + cU<<(uint(ah)%32)
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(gP))))
	gQ = d + cS<<(uint(ah)%32)
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(gQ))))
	se = sc + sd
	*(*uint16)(unsafe.Add(a, uint32(gO))) = uint16(se)
	gR = r + A
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(r+cS))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cU+r))))
	if uint32(gT) < uint32(gS) {
		goto bs
	}
	gU = gT
bt:
	gV = 1
	sf = gU + gV
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(sf)
	*(*uint16)(unsafe.Add(a, uint32(gP)+2)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(gQ)+2)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = A
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if gW < 2 {
		bp = gV
		goto k
	}
	I = 2
	gX = gW
	bn = 1
bu:
	if gX <= I {
		J = I
		goto l
	}
	gY = I | 1
	bo = 2
	gZ = *(*int32)(unsafe.Add(a, uint32(j+gY<<(uint(bo)%32))))
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+gZ<<(uint(bo)%32)))))
	g1 = *(*int32)(unsafe.Add(a, uint32(j+I<<(uint(bo)%32))))
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+g1<<(uint(bo)%32)))))
	if uint32(g2) <= uint32(g0) {
		goto bv
	}
bw:
	J = gY
l:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	g4 = 2
	cV = *(*int32)(unsafe.Add(a, uint32(j+J<<(uint(g4)%32))))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+cV<<(uint(g4)%32)))))
	if uint32(g3) < uint32(g5) {
		goto bx
	}
	if g3 != g5 {
		goto M
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(cV+r))))
	if uint32(sj) < uint32(si) {
		goto M
	}
	bp = bn
k:
	g8 = 1
	*(*int32)(unsafe.Add(a, uint32(j+bp<<2))) = A
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if g8 < g9 {
		bi = g9
		A = A + g8
		goto bn
	}
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	ha = sk - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = ha
	cW = 2
	sl = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(j+ha<<(uint(cW)%32)))) = sl
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bq)))
	sm = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cG
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	so = *(*int32)(unsafe.Add(a, uint32(j+sn<<(uint(cW)%32))))
	sp = 0
	*(*uint16)(unsafe.Add(a, uint32(br+so<<(uint(cW)%32))+2)) = uint16(sp)
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	if 571 < cX {
		goto m
	}
	cY = l0 + 2876
	cZ = cX<<2 + l0 + 2912
	he = 0
	hf = cX - 572
by:
	bs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hg = 2
	hh = bs << (uint(hg) % 32)
	c0 = br + hh
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(c0)+2)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(br+sq<<(uint(hg)%32))+2)))
	sr = base.B2i32(ai <= c1)
	if ai <= c1 {
		goto bz
	}
	bt = c1 + 1
bA:
	*(*uint16)(unsafe.Add(a, uint32(c0)+2)) = uint16(bt)
	if hd < bs {
		goto N
	}
	hi = 1
	hj = cY + bt<<(uint(hi)%32)
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(hj))))
	st = ss + hi
	*(*uint16)(unsafe.Add(a, uint32(hj))) = uint16(st)
	if hc <= bs {
		goto bB
	}
	c2 = 0
bC:
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = sv + hk*(c2+bt)
	if hb == 0 {
		goto N
	}
	sw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(hb+hh)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = sw + (c2+sx)*hk
N:
	c3 = he + sr
	hl = hf + 1
	if hl != 0 {
		cZ = cZ + 4
		he = c3
		hf = hl
		goto by
	}
	if c3 == 0 {
		goto m
	}
	hm = ai << 1
	hn = cY + hm
	c4 = c3
bD:
	c5 = l0 + hm + 2878
bE:
	bu = c5 - 2
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(c5-4))))
	if ho == 0 {
		c5 = bu
		goto bE
	}
	bv = 2
	hp = 1
	sy = ho - hp
	*(*uint16)(unsafe.Add(a, uint32(bu-bv))) = uint16(sy)
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	sA = sz + bv
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(sA)
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(hn))))
	sC = sB - hp
	*(*uint16)(unsafe.Add(a, uint32(hn))) = uint16(sC)
	if bv < c4 {
		c4 = c4 - bv
		goto bD
	}
	if ai == 0 {
		goto m
	}
	c6 = 573
	aj = ai
bF:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(cY+aj<<1))))
	if hq != 0 {
		goto bG
	}
	hw = c6
bH:
	hx = aj - 1
	if hx != 0 {
		c6 = hw
		aj = hx
		goto bF
	}
m:
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	k = 1
	hy = sG << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(hy)
	hz = (sF + hy) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(hz)
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	hA = (hz + sH) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(hA)
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	hB = (hA + sI) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(hB)
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	hC = (hB + sJ) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(hC)
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	hD = (hC + sK) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(hD)
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	hE = (hD + sL) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(hE)
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	hF = (hE + sM) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(hF)
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	hG = (hF + sN) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(hG)
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	hH = (hG + sO) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+20)) = uint16(hH)
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	hI = (hH + sP) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+22)) = uint16(hI)
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	hJ = (hI + sQ) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(hJ)
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	hK = (sR + hJ) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(hK)
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	hL = (sS + hK) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(hL)
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	sU = (hL + sT) << (uint(k) % 32)
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(sU)
	if 0 <= bd {
		goto bI
	}
bJ:
	al = l0 + 2852
	de = 0
	sW = m.G0
	h = sW - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = 2461016260608
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	h5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = -1
	df = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if de < df {
		goto bK
	}
	ib = de
	ic = h7
bL:
	id = ib
	am = ic
bM:
	ie = 1
	ig = id + ie
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = ig
	bA = 2
	ih = am + ie
	s1 = base.B2i32(am < bA)
	if am < bA {
		goto bN
	}
	bB = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+ig<<(uint(bA)%32)))) = bB
	ii = bB << 2
	ij = 1
	*(*uint16)(unsafe.Add(a, uint32(e+ii))) = uint16(ij)
	s2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bB+(l0+5208)))) = uint8(s2)
	s3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = s3 - ij
	if h6 != 0 {
		goto bP
	}
bQ:
	if am < bA {
		goto bR
	}
	dh = am
bS:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if di < 2 {
		id = di
		am = dh
		goto bM
	}
	ik = di
	bC = dh
bT:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bC
	bD = l0 + 5208
	an = l0 + 2908
	K = int32(uint32(ik) >> 1)
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(an+K<<2)))
	il = K << 1
	im = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if im < il {
		bG = K
		goto n
	}
	L = il
	in = im
	bE = K
bV:
	if in <= L {
		N = L
		goto o
	}
	io = L | 1
	bF = 2
	ip = *(*int32)(unsafe.Add(a, uint32(an+io<<(uint(bF)%32))))
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(e+ip<<(uint(bF)%32)))))
	ir = *(*int32)(unsafe.Add(a, uint32(an+L<<(uint(bF)%32))))
	is = int32(*(*uint16)(unsafe.Add(a, uint32(e+ir<<(uint(bF)%32)))))
	if uint32(is) <= uint32(iq) {
		goto bW
	}
bX:
	N = io
o:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(e+dj<<2))))
	iu = 2
	dk = *(*int32)(unsafe.Add(a, uint32(an+N<<(uint(iu)%32))))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(e+dk<<(uint(iu)%32)))))
	if uint32(it) < uint32(iv) {
		goto bY
	}
	if it != iv {
		goto O
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(bD+dj))))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(dk+bD))))
	if uint32(s9) < uint32(s8) {
		goto O
	}
	bG = bE
n:
	*(*int32)(unsafe.Add(a, uint32(an+bG<<2))) = dj
	iy = 1
	if iy < K {
		K = K - iy
		goto bU
	}
	s = l0 + 5208
	l = l0 + 2908
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	bH = ta
	B = df
bZ:
	iz = 1
	iA = bH - iz
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = iA
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bI = *(*int32)(unsafe.Add(a, uint32(l+bH<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bI
	if bH < 3 {
		bL = iz
		goto p
	}
	iB = 2
	O = iB
	iC = iA
	bJ = 1
b0:
	if iC <= O {
		P = O
		goto q
	}
	iD = O | 1
	bK = 2
	iE = *(*int32)(unsafe.Add(a, uint32(l+iD<<(uint(bK)%32))))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(e+iE<<(uint(bK)%32)))))
	iG = *(*int32)(unsafe.Add(a, uint32(l+O<<(uint(bK)%32))))
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(e+iG<<(uint(bK)%32)))))
	if uint32(iH) <= uint32(iF) {
		goto b1
	}
b2:
	P = iD
q:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(e+bI<<(uint(iB)%32)))))
	iJ = 2
	dm = *(*int32)(unsafe.Add(a, uint32(l+P<<(uint(iJ)%32))))
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(e+dm<<(uint(iJ)%32)))))
	if uint32(iI) < uint32(iK) {
		goto b3
	}
	if iI != iK {
		goto P
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(s+bI))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(dm+s))))
	if uint32(te) < uint32(td) {
		goto P
	}
	bL = bJ
p:
	ao = 2
	*(*int32)(unsafe.Add(a, uint32(l+bL<<(uint(ao)%32)))) = bI
	tf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	iN = 1
	iO = tf - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = iO
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(l+iO<<(uint(ao)%32)))) = dl
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	iP = tg - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = iP
	*(*int32)(unsafe.Add(a, uint32(l+iP<<(uint(ao)%32)))) = dn
	iQ = e + B<<(uint(ao)%32)
	iR = e + dn<<(uint(ao)%32)
	th = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
	iS = e + dl<<(uint(ao)%32)
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(iS))))
	tj = th + ti
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(tj)
	iT = s + B
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(s+dl))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dn+s))))
	if uint32(iV) < uint32(iU) {
		goto b4
	}
	iW = iV
b5:
	iX = 1
	tk = iW + iX
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(tk)
	*(*uint16)(unsafe.Add(a, uint32(iR)+2)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(iS)+2)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = B
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if iY < 2 {
		bO = iX
		goto r
	}
	Q = 2
	iZ = iY
	bM = 1
b6:
	if iZ <= Q {
		R = Q
		goto s
	}
	i0 = Q | 1
	bN = 2
	i1 = *(*int32)(unsafe.Add(a, uint32(l+i0<<(uint(bN)%32))))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(e+i1<<(uint(bN)%32)))))
	i3 = *(*int32)(unsafe.Add(a, uint32(l+Q<<(uint(bN)%32))))
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(e+i3<<(uint(bN)%32)))))
	if uint32(i4) <= uint32(i2) {
		goto b7
	}
b8:
	R = i0
s:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	i6 = 2
	do = *(*int32)(unsafe.Add(a, uint32(l+R<<(uint(i6)%32))))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(e+do<<(uint(i6)%32)))))
	if uint32(i5) < uint32(i7) {
		goto b9
	}
	if i5 != i7 {
		goto Q
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(do+s))))
	if uint32(to) < uint32(tn) {
		goto Q
	}
	bO = bM
r:
	ja = 1
	*(*int32)(unsafe.Add(a, uint32(l+bO<<2))) = B
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if ja < jb {
		bH = jb
		B = B + ja
		goto bZ
	}
	tp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	jc = tp - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = jc
	dp = 2
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(l+jc<<(uint(dp)%32)))) = tq
	bP = *(*int32)(unsafe.Add(a, uint32(al)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(bP)))
	tr = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	je = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)))
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cH
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	tt = *(*int32)(unsafe.Add(a, uint32(l+ts<<(uint(dp)%32))))
	tu = 0
	*(*uint16)(unsafe.Add(a, uint32(bQ+tt<<(uint(dp)%32))+2)) = uint16(tu)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	if 571 < dq {
		goto t
	}
	dr = l0 + 2876
	ds = dq<<2 + l0 + 2912
	jg = 0
	jh = dq - 572
ca:
	bR = *(*int32)(unsafe.Add(a, uint32(ds)))
	ji = 2
	jj = bR << (uint(ji) % 32)
	dt = bQ + jj
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+2)))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+tv<<(uint(ji)%32))+2)))
	tw = base.B2i32(ap <= du)
	if ap <= du {
		goto cb
	}
	bS = du + 1
cc:
	*(*uint16)(unsafe.Add(a, uint32(dt)+2)) = uint16(bS)
	if jf < bR {
		goto R
	}
	jk = 1
	jl = dr + bS<<(uint(jk)%32)
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	ty = tx + jk
	*(*uint16)(unsafe.Add(a, uint32(jl))) = uint16(ty)
	if je <= bR {
		goto cd
	}
	dv = 0
ce:
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = tA + jm*(dv+bS)
	if jd == 0 {
		goto R
	}
	tB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(jd+jj)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = tB + (dv+tC)*jm
R:
	dw = jg + tw
	jn = jh + 1
	if jn != 0 {
		ds = ds + 4
		jg = dw
		jh = jn
		goto ca
	}
	if dw == 0 {
		goto t
	}
	jo = ap << 1
	jp = dr + jo
	dx = dw
cf:
	dy = l0 + jo + 2878
cg:
	bT = dy - 2
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(dy-4))))
	if jq == 0 {
		dy = bT
		goto cg
	}
	bU = 2
	jr = 1
	tD = jq - jr
	*(*uint16)(unsafe.Add(a, uint32(bT-bU))) = uint16(tD)
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	tF = tE + bU
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(tF)
	tG = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	tH = tG - jr
	*(*uint16)(unsafe.Add(a, uint32(jp))) = uint16(tH)
	if bU < dx {
		dx = dx - bU
		goto cf
	}
	if ap == 0 {
		goto t
	}
	dz = 573
	aq = ap
ch:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(dr+aq<<1))))
	if js != 0 {
		goto ci
	}
	jy = dz
cj:
	jz = aq - 1
	if jz != 0 {
		dz = jy
		aq = jz
		goto ch
	}
t:
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	n = 1
	jA = tL << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(jA)
	jB = (tK + jA) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(jB)
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	jC = (jB + tM) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(jC)
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	jD = (jC + tN) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(jD)
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	jE = (jD + tO) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(jE)
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	jF = (jE + tP) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(jF)
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	jG = (jF + tQ) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(jG)
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	jH = (jG + tR) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(jH)
	tS = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	jI = (jH + tS) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(jI)
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	jJ = (jI + tT) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(jJ)
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	jK = (jJ + tU) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+22)) = uint16(jK)
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	jL = (jK + tV) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(jL)
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	jM = (tW + jL) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+26)) = uint16(jM)
	tX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	jN = (tX + jM) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(jN)
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	tZ = (jN + tY) << (uint(n) % 32)
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(tZ)
	if 0 <= bC {
		goto ck
	}
cl:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+150)))
	S = l0 + 148
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	t1 = 65535
	*(*uint16)(unsafe.Add(a, uint32(S+dI<<2+6))) = uint16(t1)
	if 0 <= dI {
		goto cm
	}
cn:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2442)))
	bY = l0 + 2440
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	ud = 65535
	*(*uint16)(unsafe.Add(a, uint32(bY+dP<<2+6))) = uint16(ud)
	kn = 0
	if kn <= dP {
		goto co
	}
cp:
	au = l0 + 2864
	dV = 0
	up = m.G0
	i = up - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = 2461016260608
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	kE = *(*int32)(unsafe.Add(a, uint32(au)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = -1
	dW = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	if dV < dW {
		goto cq
	}
	kK = dV
	kL = kG
cr:
	kM = kK
	av = kL
cs:
	kN = 1
	kO = kM + kN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = kO
	b2 = 2
	kP = av + kN
	uu = base.B2i32(av < b2)
	if av < b2 {
		goto ct
	}
	b3 = 0
cu:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kO<<(uint(b2)%32)))) = b3
	kQ = b3 << 2
	kR = 1
	*(*uint16)(unsafe.Add(a, uint32(f+kQ))) = uint16(kR)
	uv = 0
	*(*uint8)(unsafe.Add(a, uint32(b3+(l0+5208)))) = uint8(uv)
	uw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = uw - kR
	if kF != 0 {
		goto cv
	}
cw:
	if av < b2 {
		goto cx
	}
	dY = av
cy:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if dZ < 2 {
		kM = dZ
		av = dY
		goto cs
	}
	kS = dZ
	b4 = dY
cz:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = b4
	b5 = l0 + 5208
	aw = l0 + 2908
	T = int32(uint32(kS) >> 1)
cA:
	d0 = *(*int32)(unsafe.Add(a, uint32(aw+T<<2)))
	kT = T << 1
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if kU < kT {
		b8 = T
		goto u
	}
	U = kT
	kV = kU
	b6 = T
cB:
	if kV <= U {
		V = U
		goto v
	}
	kW = U | 1
	b7 = 2
	kX = *(*int32)(unsafe.Add(a, uint32(aw+kW<<(uint(b7)%32))))
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(f+kX<<(uint(b7)%32)))))
	kZ = *(*int32)(unsafe.Add(a, uint32(aw+U<<(uint(b7)%32))))
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(f+kZ<<(uint(b7)%32)))))
	if uint32(k0) <= uint32(kY) {
		goto cC
	}
cD:
	V = kW
v:
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(f+d0<<2))))
	k2 = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(aw+V<<(uint(k2)%32))))
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(f+d1<<(uint(k2)%32)))))
	if uint32(k1) < uint32(k3) {
		goto cE
	}
	if k1 != k3 {
		goto S
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(b5+d0))))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(d1+b5))))
	if uint32(uC) < uint32(uB) {
		goto S
	}
	b8 = b6
u:
	*(*int32)(unsafe.Add(a, uint32(aw+b8<<2))) = d0
	k6 = 1
	if k6 < T {
		T = T - k6
		goto cA
	}
	v = l0 + 5208
	o = l0 + 2908
	uD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	b9 = uD
	C = dW
cF:
	k7 = 1
	k8 = b9 - k7
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = k8
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	ca = *(*int32)(unsafe.Add(a, uint32(o+b9<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = ca
	if b9 < 3 {
		cd = k7
		goto w
	}
	k9 = 2
	W = k9
	la = k8
	cb = 1
cG:
	if la <= W {
		X = W
		goto x
	}
	lb = W | 1
	cc = 2
	lc = *(*int32)(unsafe.Add(a, uint32(o+lb<<(uint(cc)%32))))
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(f+lc<<(uint(cc)%32)))))
	le = *(*int32)(unsafe.Add(a, uint32(o+W<<(uint(cc)%32))))
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(f+le<<(uint(cc)%32)))))
	if uint32(lf) <= uint32(ld) {
		goto cH
	}
cI:
	X = lb
x:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(f+ca<<(uint(k9)%32)))))
	lh = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(o+X<<(uint(lh)%32))))
	li = int32(*(*uint16)(unsafe.Add(a, uint32(f+d3<<(uint(lh)%32)))))
	if uint32(lg) < uint32(li) {
		goto cJ
	}
	if lg != li {
		goto T
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(v+ca))))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(d3+v))))
	if uint32(uH) < uint32(uG) {
		goto T
	}
	cd = cb
w:
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(o+cd<<(uint(ax)%32)))) = ca
	uI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	ll = 1
	lm = uI - ll
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = lm
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(o+lm<<(uint(ax)%32)))) = d2
	uJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	ln = uJ - ll
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = ln
	*(*int32)(unsafe.Add(a, uint32(o+ln<<(uint(ax)%32)))) = d4
	lo = f + C<<(uint(ax)%32)
	lp = f + d4<<(uint(ax)%32)
	uK = int32(*(*uint16)(unsafe.Add(a, uint32(lp))))
	lq = f + d2<<(uint(ax)%32)
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(lq))))
	uM = uK + uL
	*(*uint16)(unsafe.Add(a, uint32(lo))) = uint16(uM)
	lr = v + C
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(v+d2))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d4+v))))
	if uint32(lt) < uint32(ls) {
		goto cK
	}
	lu = lt
cL:
	lv = 1
	uN = lu + lv
	*(*uint8)(unsafe.Add(a, uint32(lr))) = uint8(uN)
	*(*uint16)(unsafe.Add(a, uint32(lp)+2)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(lq)+2)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = C
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if lw < 2 {
		cg = lv
		goto y
	}
	Y = 2
	lx = lw
	ce = 1
cM:
	if lx <= Y {
		Z = Y
		goto z
	}
	ly = Y | 1
	cf = 2
	lz = *(*int32)(unsafe.Add(a, uint32(o+ly<<(uint(cf)%32))))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(f+lz<<(uint(cf)%32)))))
	lB = *(*int32)(unsafe.Add(a, uint32(o+Y<<(uint(cf)%32))))
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(f+lB<<(uint(cf)%32)))))
	if uint32(lC) <= uint32(lA) {
		goto cN
	}
cO:
	Z = ly
z:
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(lo))))
	lE = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(o+Z<<(uint(lE)%32))))
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(f+d5<<(uint(lE)%32)))))
	if uint32(lD) < uint32(lF) {
		goto cP
	}
	if lD != lF {
		goto U
	}
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(lr))))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(d5+v))))
	if uint32(uR) < uint32(uQ) {
		goto U
	}
	cg = ce
y:
	lI = 1
	*(*int32)(unsafe.Add(a, uint32(o+cg<<2))) = C
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if lI < lJ {
		b9 = lJ
		C = C + lI
		goto cF
	}
	uS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	lK = uS - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = lK
	d6 = 2
	uT = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(o+lK<<(uint(d6)%32)))) = uT
	ch = *(*int32)(unsafe.Add(a, uint32(au)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(ch)))
	uU = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	lM = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cI
	uV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	uW = *(*int32)(unsafe.Add(a, uint32(o+uV<<(uint(d6)%32))))
	uX = 0
	*(*uint16)(unsafe.Add(a, uint32(ci+uW<<(uint(d6)%32))+2)) = uint16(uX)
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	if 571 < d7 {
		goto A
	}
	d8 = l0 + 2876
	d9 = d7<<2 + l0 + 2912
	lO = 0
	lP = d7 - 572
cQ:
	cj = *(*int32)(unsafe.Add(a, uint32(d9)))
	lQ = 2
	lR = cj << (uint(lQ) % 32)
	ea = ci + lR
	uY = int32(*(*uint16)(unsafe.Add(a, uint32(ea)+2)))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ci+uY<<(uint(lQ)%32))+2)))
	uZ = base.B2i32(ay <= eb)
	if ay <= eb {
		goto cR
	}
	ck = eb + 1
cS:
	*(*uint16)(unsafe.Add(a, uint32(ea)+2)) = uint16(ck)
	if lN < cj {
		goto V
	}
	lS = 1
	lT = d8 + ck<<(uint(lS)%32)
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(lT))))
	u1 = u0 + lS
	*(*uint16)(unsafe.Add(a, uint32(lT))) = uint16(u1)
	if lM <= cj {
		goto cT
	}
	ec = 0
cU:
	u3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = u3 + lU*(ec+ck)
	if lL == 0 {
		goto V
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(lL+lR)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = u4 + (ec+u5)*lU
V:
	ed = lO + uZ
	lV = lP + 1
	if lV != 0 {
		d9 = d9 + 4
		lO = ed
		lP = lV
		goto cQ
	}
	if ed == 0 {
		goto A
	}
	lW = ay << 1
	lX = d8 + lW
	ee = ed
cV:
	ef = l0 + lW + 2878
cW:
	cl = ef - 2
	lY = int32(*(*uint16)(unsafe.Add(a, uint32(ef-4))))
	if lY == 0 {
		ef = cl
		goto cW
	}
	cm = 2
	lZ = 1
	u6 = lY - lZ
	*(*uint16)(unsafe.Add(a, uint32(cl-cm))) = uint16(u6)
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	u8 = u7 + cm
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(u8)
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(lX))))
	va = u9 - lZ
	*(*uint16)(unsafe.Add(a, uint32(lX))) = uint16(va)
	if cm < ee {
		ee = ee - cm
		goto cV
	}
	if ay == 0 {
		goto A
	}
	eg = 573
	az = ay
cX:
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(d8+az<<1))))
	if l4 != 0 {
		goto cY
	}
	ma = eg
cZ:
	mb = az - 1
	if mb != 0 {
		eg = ma
		az = mb
		goto cX
	}
A:
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	p = 1
	mc = ve << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(mc)
	md = (vd + mc) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(md)
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	me = (md + vf) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(me)
	vg = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	mf = (me + vg) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(mf)
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	mg = (mf + vh) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(mg)
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	mh = (mg + vi) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(mh)
	vj = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	mi = (mh + vj) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(mi)
	vk = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	mj = (mi + vk) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(mj)
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	mk = (mj + vl) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(mk)
	vm = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	ml = (mk + vm) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(ml)
	vn = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	mm = (ml + vn) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+22)) = uint16(mm)
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	mn = (mm + vo) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(mn)
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	mo = (vp + mn) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+26)) = uint16(mo)
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	mp = (vq + mo) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(mp)
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	vs = (mp + vr) << (uint(p) % 32)
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(vs)
	if 0 <= b4 {
		goto c0
	}
c1:
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	vv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2746)))
	if vv != 0 {
		c = 18
		goto a
	}
	vw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2690)))
	if vw != 0 {
		c = 17
		goto a
	}
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2742)))
	if vx != 0 {
		c = 16
		goto a
	}
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2694)))
	if vy != 0 {
		c = 15
		goto a
	}
	vz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2738)))
	if vz != 0 {
		c = 14
		goto a
	}
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2698)))
	if vA != 0 {
		c = 13
		goto a
	}
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2734)))
	if vB != 0 {
		c = 12
		goto a
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2702)))
	if vC != 0 {
		c = 11
		goto a
	}
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2730)))
	if vD != 0 {
		c = 10
		goto a
	}
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2706)))
	if vE != 0 {
		c = 9
		goto a
	}
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2726)))
	if vF != 0 {
		c = 8
		goto a
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2710)))
	if vG != 0 {
		c = 7
		goto a
	}
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2722)))
	if vH != 0 {
		c = 6
		goto a
	}
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2714)))
	if vI != 0 {
		c = 5
		goto a
	}
	vJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2718)))
	if vJ != 0 {
		c = 4
		goto a
	}
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2686)))
	if vK != 0 {
		goto c2
	}
	mJ = 2
c3:
	c = mJ
a:
	eo = 3
	mK = vu + c*eo
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = mK + 17
	vL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	ep = int32(uint32(vL+10) >> (uint(eo) % 32))
	mL = int32(uint32(mK+27) >> (uint(eo) % 32))
	if uint32(ep) <= uint32(mL) {
		er = ep
		goto E
	}
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if vM == 4 {
		er = ep
		goto E
	}
	if uint32(q+4) <= uint32(mL) {
		goto c4
	}
	mM = 0
c5:
	if mM != 0 {
		goto ad
	}
	eq = l3 + 4
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if cp < 14 {
		goto aN
	}
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	mN = int32(int64(vN) | int64(eq<<(uint(cp)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(mN)
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mO + mP
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mO+vO))) = uint8(mN)
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mQ + mP
	vP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(mQ+vP))) = uint8(vQ)
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	eN = int32(uint32(eq&65535) >> (uint(16-mR) % 32))
	aC = mR - 13
	goto J
a6:
	a5 = -201342849
	a6 = cJ
c6:
	if a5&1 == 0 {
		goto W
	}
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a6+148))))
	if rI == 0 {
		goto W
	}
	a8 = 0
B:
	*(*int32)(unsafe.Add(a, uint32(f0)+44)) = a8
	goto a7
c7:
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+184)))
	if rK != 0 {
		goto b
	}
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+188)))
	if rL != 0 {
		goto b
	}
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if rM != 0 {
		goto b
	}
	cK = 0
c8:
	a7 = l0 + cK
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(a7+276))))
	if rN != 0 {
		goto b
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(a7+280))))
	if rO != 0 {
		goto b
	}
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(a7+284))))
	if rP != 0 {
		goto b
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(a7+288))))
	if rQ != 0 {
		goto b
	}
	f2 = cK + 16
	if f2 != 896 {
		cK = f2
		goto c8
	}
	a8 = 0
	goto B
W:
	if a5&2 == 0 {
		goto c9
	}
	rJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+a6+152))))
	if rJ != 0 {
		a8 = 0
		goto B
	}
c9:
	f1 = a6 + 8
	if f1 != 128 {
		a5 = int32(uint32(a5) >> 2)
		a6 = f1
		goto c6
	}
	goto c7
b:
	a8 = 1
	goto B
a8:
	aR = cL
	a9 = d
	f6 = f5
da:
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if rS != 0 {
		goto db
	}
	rV = 0
	*(*uint16)(unsafe.Add(a, uint32(a9+2))) = uint16(rV)
	ba = f6
dc:
	f8 = aR + 1
	if cM != f8 {
		aR = f8
		a9 = a9 + 4
		f6 = ba
		goto da
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if 1 < cN {
		gh = cN
		bd = ba
		goto bh
	}
	f9 = cN
	ga = ba
	goto a9
db:
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	f7 = rT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = f7
	*(*int32)(unsafe.Add(a, uint32(l0+2908+f7<<2))) = aR
	rU = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+(l0+5208)))) = uint8(rU)
	ba = aR
	goto dc
bb:
	bc = ge
	goto bc
bd:
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(f4+gf)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = rZ - r0
	goto be
bf:
	cO = ge
	goto bg
dd:
	bh = F
	goto g
bk:
	if gn != gq {
		F = E
		goto h
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(be+gm))))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(be+gp))))
	if uint32(r2) < uint32(r1) {
		F = E
		goto h
	}
	goto bl
bm:
	bh = bf
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(ag+bf<<2))) = cR
	gu = F << 1
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if gu <= gv {
		E = gu
		gk = gv
		bf = F
		goto bj
	}
	goto dd
de:
	bm = H
	goto i
bp:
	if gD != gF {
		H = G
		goto j
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+gC))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+gE))))
	if uint32(r7) < uint32(r6) {
		H = G
		goto j
	}
	goto bq
br:
	bm = bk
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(j+bk<<2))) = cT
	gJ = H << 1
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if gJ <= gK {
		G = gJ
		gA = gK
		bk = H
		goto bo
	}
	goto de
bs:
	gU = gS
	goto bt
df:
	bp = J
	goto k
bv:
	if g0 != g2 {
		J = I
		goto l
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(r+gZ))))
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(r+g1))))
	if uint32(sh) < uint32(sg) {
		J = I
		goto l
	}
	goto bw
bx:
	bp = bn
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(j+bn<<2))) = cV
	g6 = J << 1
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if g6 <= g7 {
		I = g6
		gX = g7
		bn = J
		goto bu
	}
	goto df
bz:
	bt = ai
	goto bA
bB:
	su = *(*int32)(unsafe.Add(a, uint32(sm+(bs-hc)<<2)))
	c2 = su
	goto bC
bG:
	c7 = c6
	hr = hq
dg:
	c8 = l0 + 2904 + c7<<2
	hs = c7
dh:
	c9 = hs - 1
	ht = *(*int32)(unsafe.Add(a, uint32(c8)))
	if hd < ht {
		c8 = c8 - 4
		hs = c9
		goto dh
	}
	da = br + ht<<2
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(da)+2)))
	if hu != aj {
		goto di
	}
dj:
	hv = hr - 1
	if hv != 0 {
		c7 = c9
		hr = hv
		goto dg
	}
	hw = c9
	goto bH
di:
	sD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = sD + sE*(aj-hu)
	*(*uint16)(unsafe.Add(a, uint32(da)+2)) = uint16(aj)
	goto dj
bI:
	bw = 0
dk:
	hM = d + bw<<2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(hM)+2)))
	if aS != 0 {
		goto dl
	}
dm:
	if bw != bd {
		bw = bw + 1
		goto dk
	}
	goto bJ
dl:
	hN = 1
	hO = g + aS<<(uint(hN)%32)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(hO))))
	sV = db + hN
	*(*uint16)(unsafe.Add(a, uint32(hO))) = uint16(sV)
	hP = aS & 3
	hQ = 0
	if 4 <= uint32(aS) {
		goto dn
	}
	hY = db
	hZ = hQ
do:
	dd = hY
	h0 = hZ
	h1 = hP
dp:
	bx = 1
	h2 = h0 | dd&bx
	h3 = h1 - bx
	if h3 != 0 {
		dd = int32(uint32(dd) >> (uint(bx) % 32))
		h0 = h2 << (uint(bx) % 32)
		h1 = h3
		goto dp
	}
	h4 = h2
dq:
	*(*uint16)(unsafe.Add(a, uint32(hM))) = uint16(h4)
	goto dm
dn:
	hR = aS & 65532
	ak = db
	hS = hQ
dr:
	aT = 1
	dc = 2
	hT = int32(uint32(ak)>>3)&aT | (int32(uint32(ak)>>(uint(dc)%32))&aT|(ak&dc|(hS|ak&aT)<<(uint(dc)%32)))<<(uint(aT)%32)
	hU = hT << (uint(aT) % 32)
	hV = 4
	hW = int32(uint32(ak) >> (uint(hV) % 32))
	hX = hR - hV
	if hX != 0 {
		hR = hX
		ak = hW
		hS = hU
		goto dr
	}
	if hP == 0 {
		h4 = hT
		goto dq
	}
	hY = hW
	hZ = hU
	goto do
bK:
	aU = de
	by = e
	h8 = h7
ds:
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if sX != 0 {
		goto dt
	}
	s0 = 0
	*(*uint16)(unsafe.Add(a, uint32(by+2))) = uint16(s0)
	bz = h8
du:
	ia = aU + 1
	if df != ia {
		aU = ia
		by = by + 4
		h8 = bz
		goto ds
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if 1 < dg {
		ik = dg
		bC = bz
		goto bT
	}
	ib = dg
	ic = bz
	goto bL
dt:
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	h9 = sY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = h9
	*(*int32)(unsafe.Add(a, uint32(l0+2908+h9<<2))) = aU
	sZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+(l0+5208)))) = uint8(sZ)
	bz = aU
	goto du
bN:
	bB = ih
	goto bO
bP:
	s4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(h6+ii)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = s4 - s5
	goto bQ
bR:
	dh = ih
	goto bS
dv:
	bG = N
	goto n
bW:
	if iq != is {
		N = L
		goto o
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(bD+ip))))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(bD+ir))))
	if uint32(s7) < uint32(s6) {
		N = L
		goto o
	}
	goto bX
bY:
	bG = bE
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(an+bE<<2))) = dk
	iw = N << 1
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if iw <= ix {
		L = iw
		in = ix
		bE = N
		goto bV
	}
	goto dv
dw:
	bL = P
	goto p
b1:
	if iF != iH {
		P = O
		goto q
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(s+iE))))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(s+iG))))
	if uint32(tc) < uint32(tb) {
		P = O
		goto q
	}
	goto b2
b3:
	bL = bJ
	goto p
P:
	*(*int32)(unsafe.Add(a, uint32(l+bJ<<2))) = dm
	iL = P << 1
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if iL <= iM {
		O = iL
		iC = iM
		bJ = P
		goto b0
	}
	goto dw
b4:
	iW = iU
	goto b5
dx:
	bO = R
	goto r
b7:
	if i2 != i4 {
		R = Q
		goto s
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(s+i1))))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(s+i3))))
	if uint32(tm) < uint32(tl) {
		R = Q
		goto s
	}
	goto b8
b9:
	bO = bM
	goto r
Q:
	*(*int32)(unsafe.Add(a, uint32(l+bM<<2))) = do
	i8 = R << 1
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if i8 <= i9 {
		Q = i8
		iZ = i9
		bM = R
		goto b6
	}
	goto dx
cb:
	bS = ap
	goto cc
cd:
	tz = *(*int32)(unsafe.Add(a, uint32(tr+(bR-je)<<2)))
	dv = tz
	goto ce
ci:
	dA = dz
	jt = js
dy:
	dB = l0 + 2904 + dA<<2
	ju = dA
dz:
	dC = ju - 1
	jv = *(*int32)(unsafe.Add(a, uint32(dB)))
	if jf < jv {
		dB = dB - 4
		ju = dC
		goto dz
	}
	dD = bQ + jv<<2
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(dD)+2)))
	if jw != aq {
		goto dA
	}
dB:
	jx = jt - 1
	if jx != 0 {
		dA = dC
		jt = jx
		goto dy
	}
	jy = dC
	goto cj
dA:
	tI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = tI + tJ*(aq-jw)
	*(*uint16)(unsafe.Add(a, uint32(dD)+2)) = uint16(aq)
	goto dB
ck:
	bV = 0
dC:
	jO = e + bV<<2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(jO)+2)))
	if aV != 0 {
		goto dD
	}
dE:
	if bV != bC {
		bV = bV + 1
		goto dC
	}
	goto cl
dD:
	jP = 1
	jQ = h + aV<<(uint(jP)%32)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jQ))))
	t0 = dE + jP
	*(*uint16)(unsafe.Add(a, uint32(jQ))) = uint16(t0)
	jR = aV & 3
	jS = 0
	if 4 <= uint32(aV) {
		goto dF
	}
	j0 = dE
	j1 = jS
dG:
	dG = j0
	j2 = j1
	j3 = jR
dH:
	bW = 1
	j4 = j2 | dG&bW
	j5 = j3 - bW
	if j5 != 0 {
		dG = int32(uint32(dG) >> (uint(bW) % 32))
		j2 = j4 << (uint(bW) % 32)
		j3 = j5
		goto dH
	}
	j6 = j4
dI:
	*(*uint16)(unsafe.Add(a, uint32(jO))) = uint16(j6)
	goto dE
dF:
	jT = aV & 65532
	ar = dE
	jU = jS
dJ:
	aW = 1
	dF = 2
	jV = int32(uint32(ar)>>3)&aW | (int32(uint32(ar)>>(uint(dF)%32))&aW|(ar&dF|(jU|ar&aW)<<(uint(dF)%32)))<<(uint(aW)%32)
	jW = jV << (uint(aW) % 32)
	jX = 4
	jY = int32(uint32(ar) >> (uint(jX) % 32))
	jZ = jT - jX
	if jZ != 0 {
		jT = jZ
		ar = jY
		jU = jW
		goto dJ
	}
	if jR == 0 {
		j6 = jV
		goto dI
	}
	j0 = jY
	j1 = jW
	goto dG
cm:
	if dH != 0 {
		goto dK
	}
	j7 = 138
dL:
	if dH != 0 {
		goto dM
	}
	j8 = 3
dN:
	j9 = l0 + 2684
	t = dH
	dJ = l0 + 154
	dK = cJ
	ka = dI + 1
	dL = j7
	dM = j8
	dN = -1
dO:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	bX = dK + 1
	if dL <= bX {
		goto X
	}
	if as != t {
		goto X
	}
	ki = bX
	kj = dL
	kk = dM
	kl = dN
dP:
	km = ka - 1
	if km != 0 {
		t = as
		dJ = dJ + 4
		dK = ki
		ka = km
		dL = kj
		dM = kk
		dN = kl
		goto dO
	}
	goto cn
dK:
	j7 = 7
	goto dL
dM:
	j8 = 4
	goto dN
X:
	if bX < dM {
		goto dQ
	}
	if t != 0 {
		goto dR
	}
	if dK <= 9 {
		goto dS
	}
	ua = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	ub = ua + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(ub)
C:
	kd = 0
	if as == kd {
		goto dT
	}
	uc = base.B2i32(as == t)
	if as == t {
		goto dU
	}
	ke = 4
dV:
	if as == t {
		goto dW
	}
	kf = 7
dX:
	kg = ke
	kh = kf
dY:
	ki = kd
	kj = kh
	kk = kg
	kl = t
	goto dP
dQ:
	kb = j9 + t<<2
	t2 = int32(*(*uint16)(unsafe.Add(a, uint32(kb))))
	t3 = t2 + bX
	*(*uint16)(unsafe.Add(a, uint32(kb))) = uint16(t3)
	goto C
dR:
	if t != dN {
		goto dZ
	}
d0:
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	t7 = t6 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(t7)
	goto C
dZ:
	kc = j9 + t<<2
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(kc))))
	t5 = t4 + 1
	*(*uint16)(unsafe.Add(a, uint32(kc))) = uint16(t5)
	goto d0
dS:
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	t9 = t8 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(t9)
	goto C
dT:
	kg = 3
	kh = 138
	goto dY
dU:
	ke = 3
	goto dV
dW:
	kf = 6
	goto dX
co:
	if dO != 0 {
		goto d1
	}
	ko = 138
d2:
	if dO != 0 {
		goto d3
	}
	kp = 3
d4:
	kq = l0 + 2684
	u = dO
	dQ = l0 + 2446
	dR = kn
	kr = dP + 1
	dS = ko
	dT = kp
	dU = -1
d5:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	bZ = dR + 1
	if dS <= bZ {
		goto Y
	}
	if at != u {
		goto Y
	}
	kz = bZ
	kA = dS
	kB = dT
	kC = dU
d6:
	kD = kr - 1
	if kD != 0 {
		u = at
		dQ = dQ + 4
		dR = kz
		kr = kD
		dS = kA
		dT = kB
		dU = kC
		goto d5
	}
	goto cp
d1:
	ko = 7
	goto d2
d3:
	kp = 4
	goto d4
Y:
	if bZ < dT {
		goto d7
	}
	if u != 0 {
		goto d8
	}
	if dR <= 9 {
		goto d9
	}
	um = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	un = um + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(un)
D:
	ku = 0
	if at == ku {
		goto ea
	}
	uo = base.B2i32(at == u)
	if at == u {
		goto eb
	}
	kv = 4
ec:
	if at == u {
		goto ed
	}
	kw = 7
ee:
	kx = kv
	ky = kw
ef:
	kz = ku
	kA = ky
	kB = kx
	kC = u
	goto d6
d7:
	ks = kq + u<<2
	ue = int32(*(*uint16)(unsafe.Add(a, uint32(ks))))
	uf = ue + bZ
	*(*uint16)(unsafe.Add(a, uint32(ks))) = uint16(uf)
	goto D
d8:
	if u != dU {
		goto eg
	}
eh:
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	uj = ui + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(uj)
	goto D
eg:
	kt = kq + u<<2
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(kt))))
	uh = ug + 1
	*(*uint16)(unsafe.Add(a, uint32(kt))) = uint16(uh)
	goto eh
d9:
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	ul = uk + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(ul)
	goto D
ea:
	kx = 3
	ky = 138
	goto ef
eb:
	kv = 3
	goto ec
ed:
	kw = 6
	goto ee
cq:
	aX = dV
	b0 = f
	kH = kG
ei:
	uq = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if uq != 0 {
		goto ej
	}
	ut = 0
	*(*uint16)(unsafe.Add(a, uint32(b0+2))) = uint16(ut)
	b1 = kH
ek:
	kJ = aX + 1
	if dW != kJ {
		aX = kJ
		b0 = b0 + 4
		kH = b1
		goto ei
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if 1 < dX {
		kS = dX
		b4 = b1
		goto cz
	}
	kK = dX
	kL = b1
	goto cr
ej:
	ur = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	kI = ur + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = kI
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kI<<2))) = aX
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+(l0+5208)))) = uint8(us)
	b1 = aX
	goto ek
ct:
	b3 = kP
	goto cu
cv:
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	uy = int32(*(*uint16)(unsafe.Add(a, uint32(kF+kQ)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = ux - uy
	goto cw
cx:
	dY = kP
	goto cy
el:
	b8 = V
	goto u
cC:
	if kY != k0 {
		V = U
		goto v
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(b5+kX))))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(b5+kZ))))
	if uint32(uA) < uint32(uz) {
		V = U
		goto v
	}
	goto cD
cE:
	b8 = b6
	goto u
S:
	*(*int32)(unsafe.Add(a, uint32(aw+b6<<2))) = d1
	k4 = V << 1
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if k4 <= k5 {
		U = k4
		kV = k5
		b6 = V
		goto cB
	}
	goto el
em:
	cd = X
	goto w
cH:
	if ld != lf {
		X = W
		goto x
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(v+lc))))
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(v+le))))
	if uint32(uF) < uint32(uE) {
		X = W
		goto x
	}
	goto cI
cJ:
	cd = cb
	goto w
T:
	*(*int32)(unsafe.Add(a, uint32(o+cb<<2))) = d3
	lj = X << 1
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if lj <= lk {
		W = lj
		la = lk
		cb = X
		goto cG
	}
	goto em
cK:
	lu = ls
	goto cL
en:
	cg = Z
	goto y
cN:
	if lA != lC {
		Z = Y
		goto z
	}
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(v+lz))))
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(v+lB))))
	if uint32(uP) < uint32(uO) {
		Z = Y
		goto z
	}
	goto cO
cP:
	cg = ce
	goto y
U:
	*(*int32)(unsafe.Add(a, uint32(o+ce<<2))) = d5
	lG = Z << 1
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if lG <= lH {
		Y = lG
		lx = lH
		ce = Z
		goto cM
	}
	goto en
cR:
	ck = ay
	goto cS
cT:
	u2 = *(*int32)(unsafe.Add(a, uint32(uU+(cj-lM)<<2)))
	ec = u2
	goto cU
cY:
	eh = eg
	l5 = l4
eo:
	ei = l0 + 2904 + eh<<2
	l6 = eh
ep:
	ej = l6 - 1
	l7 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if lN < l7 {
		ei = ei - 4
		l6 = ej
		goto ep
	}
	ek = ci + l7<<2
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+2)))
	if l8 != az {
		goto eq
	}
er:
	l9 = l5 - 1
	if l9 != 0 {
		eh = ej
		l5 = l9
		goto eo
	}
	ma = ej
	goto cZ
eq:
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = vb + vc*(az-l8)
	*(*uint16)(unsafe.Add(a, uint32(ek)+2)) = uint16(az)
	goto er
c0:
	cn = 0
es:
	mq = f + cn<<2
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(mq)+2)))
	if aY != 0 {
		goto et
	}
eu:
	if cn != b4 {
		cn = cn + 1
		goto es
	}
	goto c1
et:
	mr = 1
	ms = i + aY<<(uint(mr)%32)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ms))))
	vt = el + mr
	*(*uint16)(unsafe.Add(a, uint32(ms))) = uint16(vt)
	mt = aY & 3
	mu = 0
	if 4 <= uint32(aY) {
		goto ev
	}
	mC = el
	mD = mu
ew:
	en = mC
	mE = mD
	mF = mt
ex:
	co = 1
	mG = mE | en&co
	mH = mF - co
	if mH != 0 {
		en = int32(uint32(en) >> (uint(co) % 32))
		mE = mG << (uint(co) % 32)
		mF = mH
		goto ex
	}
	mI = mG
ey:
	*(*uint16)(unsafe.Add(a, uint32(mq))) = uint16(mI)
	goto eu
ev:
	mv = aY & 65532
	aA = el
	mw = mu
ez:
	aZ = 1
	em = 2
	mx = int32(uint32(aA)>>3)&aZ | (int32(uint32(aA)>>(uint(em)%32))&aZ|(aA&em|(mw|aA&aZ)<<(uint(em)%32)))<<(uint(aZ)%32)
	my = mx << (uint(aZ) % 32)
	mz = 4
	mA = int32(uint32(aA) >> (uint(mz) % 32))
	mB = mv - mz
	if mB != 0 {
		mv = mB
		aA = mA
		mw = my
		goto ez
	}
	if mt == 0 {
		mI = mx
		goto ey
	}
	mC = mA
	mD = my
	goto ew
c2:
	mJ = 3
	goto c3
c4:
	mM = l1
	goto c5
ae:
	vR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	mS = int32(int64(vR) | int64(l3<<(uint(cq)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(mS)
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mT + mU
	vS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mT+vS))) = uint8(mS)
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mV + mU
	vT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(mV+vT))) = uint8(vU)
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	mX = int32(uint32(l3&65535) >> (uint(16-mW) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(mX)
	es = mX
	cr = mW - 13
	goto af
ag:
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mZ + m0
	vW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mZ+vW))) = uint8(es)
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m1 + m0
	vX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(m1+vX))) = uint8(vY)
	goto G
aO:
	wa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	m9 = int32(int64(wa) | int64(eu<<(uint(cs)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(m9)
	na = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = na + nb
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(na+wb))) = uint8(m9)
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nc + nb
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(nc+wc))) = uint8(wd)
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	we = int32(uint32(eu&65535) >> (uint(16-nd) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(we)
	ne = nd - 13
	goto aP
aQ:
	wj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	cx = wj
	goto a3
aS:
	nh = ew << 2
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(nh)+uint32(_consts[46]))))
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(nh)+uint32(_consts[47]))))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	nj = int32(int64(wl) | int64(ni<<(uint(ez)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(nj)
	if !(16-ey < ez) {
		a0 = ey + ez
		goto f
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nk + nl
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nk+wm))) = uint8(nj)
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nm + nl
	wn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(nm+wn))) = uint8(wo)
	nn = 16
	no = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	wp = int32(uint32(ni) >> (uint(nn-no) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(wp)
	a0 = ey + no - nn
	goto f
aT:
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ns = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nr + ns
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nr+wr))) = uint8(eC)
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nt + ns
	ws = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(nt+ws))) = uint8(wt)
	nu = 16
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	nw = int32(uint32(nq) >> (uint(nu-nv) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(nw)
	cu = nw
	aa = eA + nv - nu
	goto aU
aV:
	wu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[48])))
	eD = ew - wu
	eE = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[49])))
	if 16-eE < aa {
		goto eA
	}
	nE = int32(int64(cu) | int64(eD<<(uint(aa)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(nE)
	nF = nE
	eF = aa + eE
eB:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = eF
	cv = eF
	nG = nF
	goto aW
eA:
	nx = int32(int64(cu) | int64(eD<<(uint(aa)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(nx)
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ny + nz
	wv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ny+wv))) = uint8(nx)
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nA + nz
	ww = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(nA+ww))) = uint8(wx)
	nB = 16
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	nD = int32(uint32(eD&65535) >> (uint(nB-nC) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(nD)
	nF = nD
	eF = nC + eE - nB
	goto eB
aX:
	nH = 23309008 + eG
	goto aY
aZ:
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nK + nL
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nK+wy))) = uint8(eI)
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nM + nL
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(nM+wz))) = uint8(wA)
	nN = 16
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	nP = int32(uint32(nJ) >> (uint(nN-nO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(nP)
	eJ = nP
	ab = nO + eH - nN
	goto a0
a2:
	nQ = int32(int64(eJ) | int64(eK<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(nQ)
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nR + nS
	wC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nR+wC))) = uint8(nQ)
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nT + nS
	wD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(nT+wD))) = uint8(wE)
	nU = 16
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	wF = int32(uint32(eK&65535) >> (uint(nU-nV) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(wF)
	a0 = nV + eL - nU
	goto f
a4:
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n0 + n1
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n0+wJ))) = uint8(nZ)
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n2 + n1
	wK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(n2+wK))) = uint8(wL)
	n3 = 16
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	wM = int32(uint32(nY) >> (uint(n3-n4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(wM)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = n4 + eM - n3
	goto a5
ak:
	n5 = int32(int64(eN) | int64(eP<<(uint(aC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(n5)
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n6 + n7
	wO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n6+wO))) = uint8(n5)
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n8 + n7
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(n8+wP))) = uint8(wQ)
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	eQ = int32(uint32(eP&65535) >> (uint(16-n9) % 32))
	aD = n9 - 11
	goto al
am:
	oa = int32(int64(eQ) | int64(a1<<(uint(aD)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(oa)
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ob + oc
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ob+wR))) = uint8(oa)
	od = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = od + oc
	wS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(od+wS))) = uint8(wT)
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	eR = int32(uint32(a1&65535) >> (uint(16-oe) % 32))
	aE = oe - 11
	goto an
ao:
	of = int32(int64(eR) | int64(eS<<(uint(aE)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(of)
	og = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = og + oh
	wU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(og+wU))) = uint8(of)
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oi + oh
	wV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(oi+wV))) = uint8(wW)
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	ok = int32(uint32(eS&65535) >> (uint(16-oj) % 32))
	eT = oj - 12
	goto ap
ar:
	on = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = on + oo
	wY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(on+wY))) = uint8(eV)
	op = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = op + oo
	wZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(op+wZ))) = uint8(w0)
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	or = int32(uint32(om) >> (uint(16-oq) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(or)
	os = or
	eW = oq - 13
	goto as
at:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	if eY != 0 {
		goto eC
	}
	ou = 3
eD:
	if eY != 0 {
		goto eE
	}
	ov = 138
eF:
	ow = l0 + 2684
	eZ = ov
	aF = eX
	e0 = ou
	e1 = -1
	w = eY
	e2 = eX
eG:
	ox = 1
	oy = e2 + ox
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(S+oy<<2)+2)))
	a2 = aF + ox
	if eZ <= a2 {
		goto Z
	}
	if w != aG {
		goto Z
	}
	pv = eZ
	pw = a2
	px = e0
	py = e1
eH:
	if eO != e2 {
		eZ = pv
		aF = pw
		e0 = px
		e1 = py
		w = aG
		e2 = oy
		goto eG
	}
	goto au
eC:
	ou = 4
	goto eD
eE:
	ov = 7
	goto eF
Z:
	if a2 < e0 {
		goto eI
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if w != 0 {
		goto eJ
	}
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	if aF <= 9 {
		goto eK
	}
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	ff = int32(int64(o3) | int64(pf<<(uint(x)%32)))
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-fg < x {
		goto eL
	}
	aJ = fg + x
	fh = ff
eM:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aJ
	fi = aF + 65526
	if 10 <= aJ {
		goto eN
	}
	xA = int32(int64(fh) | int64(fi<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xA)
	aK = aJ + 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aK
eO:
	pq = 0
	if aG == pq {
		goto eP
	}
	xB = base.B2i32(w == aG)
	if w == aG {
		goto eQ
	}
	pr = 7
eR:
	if w == aG {
		goto eS
	}
	ps = 4
eT:
	pt = pr
	pu = ps
eU:
	pv = pt
	pw = pq
	px = pu
	py = w
	goto eH
eI:
	oz = ow + w<<2
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	oA = a2
	cz = w1
eV:
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(oz))))
	oC = int32(int64(w2) | int64(oB<<(uint(cz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(oC)
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(oz)+2)))
	if 16-e3 < cz {
		goto eW
	}
	e4 = cz + e3
eX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = e4
	oI = oA - 1
	if oI != 0 {
		oA = oI
		cz = e4
		goto eV
	}
	goto eO
eW:
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oD + oE
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oD+w3))) = uint8(oC)
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oF + oE
	w4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(oF+w4))) = uint8(w5)
	oG = 16
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	w6 = int32(uint32(oB) >> (uint(oG-oH) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(w6)
	e4 = oH + e3 - oG
	goto eX
eJ:
	if e1 == w {
		goto eY
	}
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	oJ = ow + w<<2
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(oJ))))
	oL = int32(int64(w7) | int64(oK<<(uint(x)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(oL)
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(oJ)+2)))
	if 16-e5 < x {
		goto eZ
	}
	e6 = e5 + x
e0:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = e6
	cA = e6
	oR = aF
e1:
	xc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	e7 = int32(int64(xc) | int64(oS<<(uint(cA)%32)))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-e8 < cA {
		goto e2
	}
	aH = e8 + cA
	e9 = e7
e3:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aH
	fa = oR + 65533
	if 15 <= aH {
		goto e4
	}
	xk = int32(int64(e9) | int64(fa<<(uint(aH)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xk)
	aK = aH + 2
	goto c
eY:
	cA = x
	oR = a2
	goto e1
eZ:
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oM + oN
	w8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oM+w8))) = uint8(oL)
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oO + oN
	w9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(oO+w9))) = uint8(xa)
	oP = 16
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	xb = int32(uint32(oK) >> (uint(oP-oQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xb)
	e6 = e5 + oQ - oP
	goto e0
e2:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(e7)
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oT + oU
	xd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oT+xd))) = uint8(e7)
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oV + oU
	xe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(oV+xe))) = uint8(xf)
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	oX = 16
	aH = e8 + oW - oX
	e9 = int32(uint32(oS) >> (uint(oX-oW) % 32))
	goto e3
e4:
	oY = int32(int64(e9) | int64(fa<<(uint(aH)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(oY)
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oZ + o0
	xg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oZ+xg))) = uint8(oY)
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o1 + o0
	xh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(o1+xh))) = uint8(xi)
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	xj = int32(uint32(fa&65535) >> (uint(16-o2) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xj)
	aK = o2 - 14
	goto c
eK:
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fb = int32(int64(o3) | int64(o4<<(uint(x)%32)))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fc < x {
		goto e5
	}
	aI = fc + x
	fd = fb
e6:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aI
	fe = aF + 65534
	if 14 <= aI {
		goto e7
	}
	xs = int32(int64(fd) | int64(fe<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xs)
	aK = aI + 3
	goto c
e5:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(fb)
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o5 + o6
	xl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o5+xl))) = uint8(fb)
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o7 + o6
	xm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(o7+xm))) = uint8(xn)
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	o9 = 16
	aI = fc + o8 - o9
	fd = int32(uint32(o4) >> (uint(o9-o8) % 32))
	goto e6
e7:
	pa = int32(int64(fd) | int64(fe<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(pa)
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pb + pc
	xo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pb+xo))) = uint8(pa)
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pd + pc
	xp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(pd+xp))) = uint8(xq)
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	xr = int32(uint32(fe&65535) >> (uint(16-pe) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xr)
	aK = pe - 13
	goto c
eL:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(ff)
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ph = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pg + ph
	xt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pg+xt))) = uint8(ff)
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pi + ph
	xu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(pi+xu))) = uint8(xv)
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	pk = 16
	aJ = fg + pj - pk
	fh = int32(uint32(pf) >> (uint(pk-pj) % 32))
	goto eM
eN:
	pl = int32(int64(fh) | int64(fi<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(pl)
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pm + pn
	xw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pm+xw))) = uint8(pl)
	po = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = po + pn
	xx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(po+xx))) = uint8(xy)
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	xz = int32(uint32(fi&65535) >> (uint(16-pp) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xz)
	aK = pp - 9
	goto c
eP:
	pt = 138
	pu = 3
	goto eU
eQ:
	pr = 6
	goto eR
eS:
	ps = 3
	goto eT
av:
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+2)))
	if fk != 0 {
		goto e8
	}
	pz = 3
e9:
	if fk != 0 {
		goto fa
	}
	pA = 138
fb:
	pB = l0 + 2684
	fl = pA
	aL = fj
	fm = pz
	fn = -1
	y = fk
	fo = fj
fc:
	pC = 1
	pD = fo + pC
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(bY+pD<<2)+2)))
	a3 = aL + pC
	if fl <= a3 {
		goto aa
	}
	if y != aM {
		goto aa
	}
	qA = fl
	qB = a3
	qC = fm
	qD = fn
fd:
	if a1 != fo {
		fl = qA
		aL = qB
		fm = qC
		fn = qD
		y = aM
		fo = pD
		goto fc
	}
	goto aw
e8:
	pz = 4
	goto e9
fa:
	pA = 7
	goto fb
aa:
	if a3 < fm {
		goto fe
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if y != 0 {
		goto ff
	}
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	if aL <= 9 {
		goto fg
	}
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fB = int32(int64(p8) | int64(qk<<(uint(z)%32)))
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-fC < z {
		goto fh
	}
	aP = fC + z
	fD = fB
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aP
	fE = aL + 65526
	if 10 <= aP {
		goto fj
	}
	yb = int32(int64(fD) | int64(fE<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(yb)
	aQ = aP + 7
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aQ
fk:
	qv = 0
	if aM == qv {
		goto fl
	}
	yc = base.B2i32(y == aM)
	if y == aM {
		goto fm
	}
	qw = 7
fn:
	if y == aM {
		goto fo
	}
	qx = 4
fp:
	qy = qw
	qz = qx
fq:
	qA = qy
	qB = qv
	qC = qz
	qD = y
	goto fd
fe:
	pE = pB + y<<2
	xC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	pF = a3
	cB = xC
fr:
	xD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(pE))))
	pH = int32(int64(xD) | int64(pG<<(uint(cB)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(pH)
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(pE)+2)))
	if 16-fp < cB {
		goto fs
	}
	fq = cB + fp
ft:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = fq
	pN = pF - 1
	if pN != 0 {
		pF = pN
		cB = fq
		goto fr
	}
	goto fk
fs:
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pI + pJ
	xE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pI+xE))) = uint8(pH)
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pK + pJ
	xF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(pK+xF))) = uint8(xG)
	pL = 16
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	xH = int32(uint32(pG) >> (uint(pL-pM) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xH)
	fq = pM + fp - pL
	goto ft
ff:
	if fn == y {
		goto fu
	}
	xI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	pO = pB + y<<2
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO))))
	pQ = int32(int64(xI) | int64(pP<<(uint(z)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(pQ)
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(pO)+2)))
	if 16-fr < z {
		goto fv
	}
	fs = fr + z
fw:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = fs
	cC = fs
	pW = aL
fx:
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	ft = int32(int64(xN) | int64(pX<<(uint(cC)%32)))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-fu < cC {
		goto fy
	}
	aN = fu + cC
	fv = ft
fz:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aN
	fw = pW + 65533
	if 15 <= aN {
		goto fA
	}
	xV = int32(int64(fv) | int64(fw<<(uint(aN)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xV)
	aQ = aN + 2
	goto d
fu:
	cC = z
	pW = a3
	goto fx
fv:
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pR + pS
	xJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pR+xJ))) = uint8(pQ)
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pT + pS
	xK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(pT+xK))) = uint8(xL)
	pU = 16
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	xM = int32(uint32(pP) >> (uint(pU-pV) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xM)
	fs = fr + pV - pU
	goto fw
fy:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(ft)
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pY + pZ
	xO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pY+xO))) = uint8(ft)
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p0 + pZ
	xP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(p0+xP))) = uint8(xQ)
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	p2 = 16
	aN = fu + p1 - p2
	fv = int32(uint32(pX) >> (uint(p2-p1) % 32))
	goto fz
fA:
	p3 = int32(int64(fv) | int64(fw<<(uint(aN)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(p3)
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p4 + p5
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p4+xR))) = uint8(p3)
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p6 + p5
	xS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(p6+xS))) = uint8(xT)
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	xU = int32(uint32(fw&65535) >> (uint(16-p7) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(xU)
	aQ = p7 - 14
	goto d
fg:
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fx = int32(int64(p8) | int64(p9<<(uint(z)%32)))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fy < z {
		goto fB
	}
	aO = fy + z
	fz = fx
fC:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = aO
	fA = aL + 65534
	if 14 <= aO {
		goto fD
	}
	x3 = int32(int64(fz) | int64(fA<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(x3)
	aQ = aO + 3
	goto d
fB:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(fx)
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qa + qb
	xW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qa+xW))) = uint8(fx)
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qc + qb
	xX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(qc+xX))) = uint8(xY)
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	qe = 16
	aO = fy + qd - qe
	fz = int32(uint32(p9) >> (uint(qe-qd) % 32))
	goto fC
fD:
	qf = int32(int64(fz) | int64(fA<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(qf)
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qg + qh
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qg+xZ))) = uint8(qf)
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qi + qh
	x0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(qi+x0))) = uint8(x1)
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	x2 = int32(uint32(fA&65535) >> (uint(16-qj) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(x2)
	aQ = qj - 13
	goto d
fh:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(fB)
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ql + qm
	x4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ql+x4))) = uint8(fB)
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qn + qm
	x5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(qn+x5))) = uint8(x6)
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	qp = 16
	aP = fC + qo - qp
	fD = int32(uint32(qk) >> (uint(qp-qo) % 32))
	goto fi
fj:
	qq = int32(int64(fD) | int64(fE<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(qq)
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qr + qs
	x7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qr+x7))) = uint8(qq)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qt + qs
	x8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(qt+x8))) = uint8(x9)
	qu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	ya = int32(uint32(fE&65535) >> (uint(16-qu) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(ya)
	aQ = qu - 9
	goto d
fl:
	qy = 138
	qz = 3
	goto fq
fm:
	qw = 6
	goto fn
fo:
	qx = 3
	goto fp
ax:
	ye = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	cF = ye
	goto aK
az:
	qG = S + fG<<2
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(qG)+2)))
	yg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	qH = int32(*(*uint16)(unsafe.Add(a, uint32(qG))))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	qI = int32(int64(yg) | int64(qH<<(uint(fJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(qI)
	if !(16-fI < fJ) {
		a4 = fI + fJ
		goto e
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qJ + qK
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qJ+yh))) = uint8(qI)
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qL + qK
	yi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(qL+yi))) = uint8(yj)
	qM = 16
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	yk = int32(uint32(qH) >> (uint(qM-qN) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(yk)
	a4 = fI + qN - qM
	goto e
aA:
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qR + qS
	ym = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qR+ym))) = uint8(fN)
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qT + qS
	yn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(qT+yn))) = uint8(yo)
	qU = 16
	qV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	qW = int32(uint32(qQ) >> (uint(qU-qV) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(qW)
	cD = qW
	ac = fL + qV - qU
	goto aB
aC:
	yp = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[48])))
	fO = fG - yp
	fP = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[49])))
	if 16-fP < ac {
		goto fE
	}
	q4 = int32(int64(cD) | int64(fO<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(q4)
	q5 = q4
	fQ = ac + fP
fF:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = fQ
	cE = fQ
	q6 = q5
	goto aD
fE:
	qX = int32(int64(cD) | int64(fO<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(qX)
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qY + qZ
	yq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qY+yq))) = uint8(qX)
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q0 + qZ
	yr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(q0+yr))) = uint8(ys)
	q1 = 16
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	q3 = int32(uint32(fO&65535) >> (uint(q1-q2) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(q3)
	q5 = q3
	fQ = q2 + fP - q1
	goto fF
aE:
	q7 = 23309008 + fR
	goto aF
aG:
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rb + rc
	yt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rb+yt))) = uint8(fU)
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rd + rc
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(rd+yu))) = uint8(yv)
	re = 16
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	rg = int32(uint32(ra) >> (uint(re-rf) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(rg)
	fV = rg
	ad = rf + fT - re
	goto aH
aJ:
	rh = int32(int64(fV) | int64(fW<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(rh)
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ri + rj
	yx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ri+yx))) = uint8(rh)
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rk + rj
	yy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(rk+yy))) = uint8(yz)
	rl = 16
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	yA = int32(uint32(fW&65535) >> (uint(rl-rm) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(yA)
	a4 = rm + fX - rl
	goto e
aL:
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rr + rs
	yE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rr+yE))) = uint8(rq)
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rt + rs
	yF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(rt+yF))) = uint8(yG)
	ru = 16
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	yH = int32(uint32(rp) >> (uint(ru-rv) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(yH)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = rv + fY - ru
	goto aM
ai:
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if 9 <= rz {
		goto fG
	}
	if rz <= 0 {
		goto ab
	}
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rD + 1
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(rD+yN))) = uint8(yO)
ab:
	rE = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = uint16(rE)
	yP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = rE
	rF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28]))) = (yP-rF)&7 + rF
	goto aj
fG:
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rA + rB
	yJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(rA+yJ))) = uint8(yK)
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rC + rB
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(rC+yL))) = uint8(yM)
	goto ab
}
func Fn14181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var a5, a6, b, a7, E, a8, a9, ah, ba, F, bb, bc, ai, bd, be, l int32
	var bf, bg, bh, bi, aj, bj, bk, bl, ak, G, H, e, n, bm, al, bn int32
	var am, an, ao, bo, bp, bq, br, bs, I, bt, bu, bv, bw, J, bx, by int32
	var ap, bz, bA, bB, bC, K, bD, bE, bF, bG, L, bH, bI, aq, bJ, ar int32
	var as, bK, bL, at, bM, u, au, av, aw, ax, ay, o, p, q, bN, bO int32
	var N, az, h, bP, bQ, bR, bS, bT, bU, aA, O, aB, P, Q, R, v int32
	var w, bV, bW, S, bX, T, aC, aD, U, V, i, d, aE, aF, aG, bY int32
	var aH, W, bZ, b0, r, b1, b2, x, X, c, b3, b4, aI, b5, b6, b7 int32
	var aJ, b8, b9, s, ca, y, z, cb, Y, cc, aK, Z, cd, g, ce, cf int32
	var cg, ch, aL, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aM, A, aN int32
	var cs, ct, cu, aO, cv, cw, cx, aP, cy, cz, cA, aQ, cB, cC, cD, aR int32
	var cE, aa, ab, cF, cG, cH, aS, cI, B, cJ, cK, cL, cM, cN, cO, aT int32
	var cP, cQ, aU, ac, aV, aW, cR, f, ad, t, aX, cS, aY, C, D, cT int32
	var aZ, cU, cV, a0, a1, cW, ae, af, cX, cY, a2, cZ, ag, c0, c1, a3 int32
	var c2, c3, c4, c5, c6, c7, j, c8, c9, da, k int32
	var a4 int64
	_, _ = bn, cn
	a5 = 0
	a6 = m.G0
	b = a6 - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(a5)
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a7 != 5 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	if l4 != -4 {
		e = l4
		n = -1
		goto x
	}
	F = -1
y:
	if l6 != 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	l = 0
	bf = Fn14182(m, l, b+32, b+44, l, l, b+20, l2, -1, l, l, l7)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto A
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bk == 0 {
		goto B
	}
	ak = -3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	G = F
	H = ak
o:
	e = H
	n = G
x:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	al = 0
	bn = base.B2i32(n == -1)
	if n == -1 {
		goto C
	}
	am = n
D:
	if n == -1 {
		goto E
	}
	an = l5
F:
	ao = Fn14182(m, b+28, al, al, b+26, b+27, b+20, l2, am, an, l6, l7)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	switch ao + 1 {
	case 0:
		k = ao
		goto d
	case 1:
		goto G
	default:
	}
	switch e + 3 {
	case 0:
		goto H
	default:
	case 19, 20:
		goto I
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if bu != 0 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + as
	U = ar
	V = as
p:
	i = U
	d = V
	aE = 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aF != 0 {
		goto L
	}
M:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if bY != -4 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == 0 {
		goto O
	}
	r = aH
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b1 != e {
		goto Q
	}
R:
	x = r
	X = l0
	c = r + 4
S:
	switch e - 1 {
	case 0:
		goto T
	case 1, 9:
		goto U
	case 2:
		goto V
	default:
	case 4:
		goto W
	case 5:
		goto X
	case 27:
		goto Y
	case 29:
		goto Z
	}
	if e != 24 {
		goto q
	}
	if 14 < d {
		goto q
	}
	Fn15026(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn15027(m, 8988075, 962, 8734132)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aQ = 0
	Fn15028(m, 13, 232, aQ, aQ)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
b:
	Fn14223(m, x)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if X == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
h:
	j = 0
e:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if c8 == 0 {
		k = j
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, c9, 8988075, 852)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	k = j
d:
	m.G0 = b + 48
	return k
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if au != 0 {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC + aD
	U = u
	V = aD + (aC - u)
	goto p
f:
	k = 0
	goto d
w:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	if E != -4 {
		G = l4
		H = E
		goto o
	}
	if l4 < 0 {
		F = l4
		goto y
	}
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8988075, 753, 8776214)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 13, 127, ah, ah)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		goto f
	}
a:
	return 0
z:
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8988075, 757, 8776214)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 13, 126, ai, ai)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
A:
	Fn15026(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn15027(m, 8988075, 764, 8776214)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 13, 524554, aj, aj)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
B:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = F
	H = bl
	goto o
G:
	Fn15026(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn15027(m, 8988075, 779, 8776214)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	at = 0
	Fn15028(m, 13, 524554, at, at)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto f
C:
	am = e
	goto D
E:
	an = 0
	goto F
I:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if bq != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15027(m, 8988075, 796, 8776214)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 13, 156, I, I)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	k = I
	goto d
H:
	if l7 == 0 {
		goto i
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(l7))) = uint8(bp)
	goto i
J:
	if 10 < uint32(e) {
		goto r
	}
	if int32(1)<<(uint(e)%32)&1126 == 0 {
		goto r
	}
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8988075, 814, 8776214)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 13, 195, J, J)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	k = J
	goto d
r:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(by)
	ap = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(b)+26)))
	bB = Fn14184(m, b, b+20, bz, bA, ap)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		j = ap
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = Fn14502(m, b, K+1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
		aq = 0
		*(*uint8)(unsafe.Add(a, uint32(bI+K))) = uint8(aq)
		bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = bJ
		d = K
		aE = aq
		goto K
	}
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15027(m, 8988075, 832, 8776214)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 13, 524295, L, L)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	j = L
	goto e
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(au)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	ax = 137
	ay = 1060
	if av <= 0 {
		v = ax
		w = ay
		goto j
	}
	o = av
	p = 1
	q = aw
ab:
	if o == 1 {
		goto k
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bN != 0 {
		goto k
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bO != 0 {
		goto k
	}
	N = q + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	az = p - 1
	if az == 0 {
		T = N
		goto s
	}
	P = o - 2
	Q = az
	R = N
ac:
	if 0 < P {
		o = P
		p = Q
		q = R
		goto ab
	}
	if Q == 0 {
		T = R
		goto s
	}
	v = ax
	w = ay
j:
	Fn15026(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn15027(m, 8988075, w, 8885018)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	S = 0
	Fn15028(m, 13, v, S, S)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	j = S
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = u
	V = T - u
	goto p
k:
	h = 0
	bP = Fn14182(m, b+44, h, h, b+43, h, b+36, o, -1, h, h, h)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto ad
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if bR != 0 {
		goto ae
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aA = bT + bU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	O = aA
	aB = p
af:
	P = o + q - O
	Q = aB
	R = O
	goto ac
ad:
	v = 524554
	w = 1045
	goto j
ae:
	if p != -1 {
		bS = *(*int32)(unsafe.Add(a, uint32(b)+36))
		O = bS
		aB = p + 1
		goto af
	}
	v = 524554
	w = 1050
	goto j
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c7
	j = 1
	goto e
ag:
	c4 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, i, d, e, b+25, l3)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != 0 {
		goto c
	}
	goto h
L:
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if aG != 0 {
		goto ag
	}
	goto M
N:
	x = 0
	X = 0
	c = l0
	goto S
O:
	W = Fn14198(m, 23330376)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if W != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = W
		r = W
		goto P
	}
	Fn14223(m, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto h
Q:
	Fn14135(m, r, e, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto R
X:
	c2 = Fn14112(m, c, b+44, d)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		goto c
	}
	goto b
V:
	aU = b + 44
	ac = 0
	if d <= ac {
		goto ah
	}
	if c != 0 {
		goto ai
	}
aj:
	aW = Fn14153(m, 3)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if aW == 0 {
		goto l
	}
	f = aW
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(aU)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 7 < uint32(t) {
		goto al
	}
	aX = ad + 1
	cS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t&7 | cS&-16 | 8
	aY = 1
	C = d - aY
	if d != aY {
		goto am
	}
	a0 = aX
	a1 = ac
an:
	Fn14152(m, f, a1, C)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3
	if c != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(aU))) = a0
	a3 = f
aq:
	if a3 != 0 {
		goto c
	}
	goto b
t:
	if e != 5 {
		goto c
	}
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto t
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = e
	B = aa
at:
	if aE == 0 {
		goto au
	}
	cL = Fn14148(m, B, i, d)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn15027(m, 8988075, 987, 8734132)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aT = 0
	Fn15028(m, 13, 524301, aT, aT)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn14151(m, B)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto b
Y:
	if d&3 == 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn15027(m, 8988075, 958, 8734132)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aP = 0
	Fn15028(m, 13, 215, aP, aP)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
Z:
	if d&1 == 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn15027(m, 8988075, 954, 8734132)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aO = 0
	Fn15028(m, 13, 214, aO, aO)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
U:
	s = 0
	ca = m.G0
	y = ca - 16
	m.G0 = y
	z = b + 44
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = Fn14095(m, s, s, cb, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if Y == 0 {
		A = s
		goto m
	}
	if c != 0 {
		goto av
	}
aw:
	Z = Fn14153(m, 2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if Z == 0 {
		A = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 2
	g = Z
ax:
	if 0 <= Y {
		goto ay
	}
az:
	Fn15026(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15027(m, 8977032, 320, 9061412)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 13, 524301, aL, aL)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if c != 0 {
		goto aA
	}
aB:
	Fn14151(m, g)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
aC:
	A = s
m:
	m.G0 = y + 16
	if A == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cs&256 | e
	goto t
T:
	if d != 1 {
		goto aD
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	goto c
W:
	if d == 0 {
		goto ar
	}
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8988075, 900, 8734132)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aI = 0
	Fn15028(m, 13, 144, aI, aI)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
aD:
	Fn15026(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15027(m, 8988075, 908, 8734132)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aJ = 0
	Fn15028(m, 13, 106, aJ, aJ)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
av:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK != 0 {
		g = aK
		goto ax
	}
	goto aw
aE:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	cn = Fn14095(m, cl, y+12, cm, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cp + d
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cr != 0 {
		goto aF
	}
	aM = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cq&-257 | aM
	if c != 0 {
		goto aH
	}
aI:
	A = g
	goto m
ay:
	ce = Fn14148(m, g, 0, Y)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto aE
	}
	goto az
aA:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj == g {
		goto aC
	}
	goto aB
aF:
	aM = 256
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto aI
q:
	if e != 23 {
		goto g
	}
	if 12 < d {
		goto g
	}
	Fn15026(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15027(m, 8988075, 966, 8734132)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aR = 0
	Fn15028(m, 13, 233, aR, aR)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
as:
	ab = Fn14153(m, e)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if ab != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = ab
		B = ab
		goto at
	}
	Fn15026(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn15027(m, 8988075, 973, 8734132)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aS = 0
	Fn15028(m, 13, 524301, aS, aS)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
au:
	Fn14152(m, B, i, d)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(cK)
	goto c
l:
	a3 = 0
	goto aq
u:
	if c != 0 {
		goto aJ
	}
v:
	Fn14151(m, ag)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto l
n:
	Fn15026(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn15027(m, 8979298, 134, 9096117)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a2 = 0
	Fn15028(m, 13, af, a2, a2)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ag = ae
	goto u
ah:
	ae = ac
	af = 152
	goto n
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV != 0 {
		f = aV
		goto ak
	}
	goto aj
al:
	ae = f
	af = 220
	goto n
aK:
	if t == 0 {
		ag = f
		goto u
	}
	ae = f
	af = t
	goto n
am:
	D = Fn15905(m, C, 8979298, 116)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if D == 0 {
		goto aK
	}
	if C != 0 {
		goto aL
	}
aM:
	aZ = d + D - 2
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cV = cU & (int32(255) << (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cV)
	a0 = d + ad
	a1 = D
	goto an
aL:
	base.MemoryCopy(m, D, aX, C)
	goto aM
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto ap
aJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0 == ag {
		goto l
	}
	goto v
	goto v
}
func Fn14889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, ds, t, dt, du, dv, dw, bx, dx, dy, by, bz, dz, dA, dB, S int32
	var dC, dD, ac, dE, u, dF, dG, dH, dI, dJ, bA, ad, ae, af, dK, bB int32
	var dL, ag, T, bC, bD, bE, ah, bF, bG, ai, aj, bH, bI, ak, al, bJ int32
	var am, an, bK, ao, ap, bL, bM, bN, bO, bP, bQ, bR, bS, dM, aq, bT int32
	var bU, ar, bV, as, at, bW, au, av, bX, aw, ax, bY, bZ, ay, dN, dO int32
	var az, dP, b0, b1, b2, b3, dQ, dR, aA, dS, aB, b4, b5, b6, b7, x int32
	var aC, s, I, aD, aE, aF, aG, y, d, dT, e, dU, b, dV, c, dW int32
	var D, b8, E, z, J, aH, b9, dX, dY, F, aI, aJ, aK, dZ, ca, d0 int32
	var aL, U, cb, cc, cd, aM, ce, cf, aN, aO, cg, ch, aP, aQ, ci, aR int32
	var aS, cj, aT, aU, ck, cl, cm, cn, co, cp, cq, cr, d1, aV, cs, ct int32
	var aW, cu, aX, aY, cv, aZ, a0, cw, a1, a2, cx, cy, A, cz, B, cA int32
	var d2, cB, cC, cD, d3, cE, cF, cG, a3, cH, C, V, d4, d5, a4, d6 int32
	var cI, d7, d8, cJ, d9, cK, v, ea, W, cL, a5, eb, cM, cN, ec, ed int32
	var ee, cO, ef, eg, K, cP, a6, eh, a7, L, X, a8, a9, ba, bb, cQ int32
	var ei, ej, cR, ek, el, cS, cT, cU, bc, em, en, Y, eo, ep, eq, cV int32
	var er, es, bd, cW, cX, cY, et, G, N, f, eu, cZ, c0, be, bf, c1 int32
	var bg, bh, c2, ev, c3, bi, ew, c4, c5, c6, ex, ey, bj, ez, w, p int32
	var eA, Z, bk, bl, c7, eB, eC, eD, eE, eF, c8, eG, eH, eI, bm, bn int32
	var c9, eJ, eK, eL, eM, da, eN, db, eO, eP, bo, aa, bp, eQ, eR, bq int32
	var H, O, P, dc, eS, eT, ab, eU, eV, br, eW, dd, de, eX, eY, df int32
	var eZ, dg, e0, e1, dh, e2, e3, di, e4, dj, e5, e6, Q, R, dk, bs int32
	var bt, e7, e8, e9, fa, q, r, dl, g, i, j, h, k, l, n, fb int32
	var fc, fd, dm, dn, bu, fe, do, ff, dp, dq, bv, fg, dr, fh, fi, bw int32
	_ = dX
	o = 0
	ds = m.G0
	t = ds - 16
	m.G0 = t
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du == o {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if dw == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l3 != 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	if l2 == bx {
		goto f
	}
	dx = Fn14888(m, l0, l1, l2, 0, l6)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bw = dx
m:
	m.G0 = t + 16
	return bw
b:
	Fn14854(m, i)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn15908(m, l, 8977750, 813)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	Fn15908(m, n, 8977750, 814)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if h != 0 {
		goto t
	}
u:
	if g != 0 {
		goto v
	}
w:
	Fn15908(m, k, 8977750, 829)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bw = j
	goto m
g:
	y = l3 + I
	d = Fn15810(m, y, 4, 8977750, 542)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	e = Fn15810(m, y, 4, 8977750, 543)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b = Fn15810(m, y+1, 4, 8977750, 545)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	c = Fn15810(m, y, 4, 8977750, 546)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	D = 0
	if b == D {
		goto x
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	if d == b8 {
		q = D
		r = b
		goto c
	}
	if e == 0 {
		q = D
		r = b
		goto c
	}
	if c == 0 {
		q = D
		r = b
		goto c
	}
	E = l3 + aG
	if E != 0 {
		goto y
	}
	C = o
	V = o
z:
	if I == 0 {
		G = C
		N = y
		goto h
	}
	if x == 0 {
		goto A
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cI
	if aC == cI {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(d+l3<<2))) = cK
	v = Fn14742(m, l2, cK, t+12)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(W) <= uint32(C) {
		goto C
	}
	if uint32(W) < uint32(s*I) {
		goto D
	}
	K = y
E:
	if uint32(l3) < uint32(K) {
		goto F
	}
	cY = C
G:
	Fn15908(m, v, 8977750, 678)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	G = cY
	N = K
h:
	f = Fn15810(m, V+1, 4, 8977750, 688)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	cZ = 0
	c0 = f + V<<2
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ
	if E != 0 {
		goto H
	}
	c6 = f
I:
	if c6 != c0 {
		goto J
	}
	w = 0
	p = Fn14857(m, l0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if p == 0 {
		goto K
	}
	if E != 0 {
		goto L
	}
M:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if db == 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	eO = m.T0[db].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, V, f, l6)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO == 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	if G < 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	if G != 0 {
		goto N
	}
O:
	e7 = Fn14871(m, l0, l1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 != 0 {
		goto j
	}
	g = f
	i = p
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
n:
	x = o
	aC = b7
	s = o
	I = o
	aD = o
	aE = o
	aF = o
	aG = 0
	goto g
d:
	if l2 == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 0 {
		goto Q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if u == 0 {
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dF == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = Fn14870(m, l0, S, dH, l6)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = ae - 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dK&4 != 0 {
		goto R
	}
	if ae == 0 {
		goto S
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(dM+af<<2)))
	bT = 0
	bU = 16
	ar = int32(uint32(aq) >> (uint(bU) % 32))
	if ar != 0 {
		goto T
	}
	bV = bT
U:
	if ar != 0 {
		goto V
	}
	as = aq
W:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto X
	}
	bW = 0
Y:
	if at != 0 {
		goto Z
	}
	au = as
aa:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto ab
	}
	bX = 0
ac:
	if av != 0 {
		goto ad
	}
	aw = au
ae:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto af
	}
	bY = 0
ag:
	if ax != 0 {
		goto ah
	}
	bZ = aw
ai:
	ay = af<<5 | base.B2i32(aq != bT) | bV | bW | bX | bY + base.B2i32(1 < uint32(bZ))
o:
	dN = base.I32_div_u_s(ay, bA)
	dO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	az = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b0 = dP - 1
	if dO == az<<(uint(b0)%32) {
		goto aj
	}
	Fn15026(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn15027(m, 8977750, 528, 8702896)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 16, 786691, aA, aA)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b5 = aA
ak:
	b6 = 0
	g = b6
	i = b5
	j = o
	h = b6
	k = o
	l = o
	n = o
	goto b
f:
	if l2 != 0 {
		goto d
	}
	by = 1
	if l3 != by {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bx == bz {
		b7 = by
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l4)))
	dA = Fn14888(m, l0, l1, bz, dz, l6)
	a = m.M
	dB = m.ExcPending
	if dB == 0 {
		bw = dA
		goto m
	}
a:
	return 0
P:
	b7 = 1
	goto n
Q:
	Fn15026(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn15027(m, 8977750, 501, 8702896)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 16, 113, ac, ac)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b5 = ac
	goto ak
k:
	aB = 1
	b4 = 0
	x = b4
	aC = b4
	s = o
	I = aB
	aD = aB
	aE = S
	aF = o
	aG = aB
	goto g
R:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bB {
		goto al
	}
	bR = ad
am:
	if ae != 0 {
		goto an
	}
	bS = 0
ao:
	ay = bS
	goto o
al:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = dL
	T = af
	bC = ad
	bD = bB
	bE = ad
ap:
	if T != 0 {
		goto aq
	}
	ah = -1
ar:
	bF = 0
	bG = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = int32(uint32(ai) >> (uint(bG) % 32))
	if aj != 0 {
		goto as
	}
	bH = bF
at:
	bI = 0
	if aj != 0 {
		goto au
	}
	ak = ai
av:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto aw
	}
	bJ = bI
ax:
	if al != 0 {
		goto ay
	}
	am = ak
az:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto aA
	}
	bK = 0
aB:
	if an != 0 {
		goto aC
	}
	ao = am
aD:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto aE
	}
	bL = 0
aF:
	if ap != 0 {
		goto aG
	}
	bM = ao
aH:
	if T != 0 {
		goto aI
	}
	bN = bH | base.B2i32(ai != bI) | bJ | bK | bL + base.B2i32(1 < uint32(bM))
aJ:
	bO = (ah^-1)&32 + bC + bN
	bP = 1
	bQ = bD - bP
	if bQ != 0 {
		ag = ag + 4
		T = T - bP
		bC = bO
		bD = bQ
		bE = ah
		goto ap
	}
	bR = bO
	goto am
aq:
	ah = bE
	goto ar
as:
	bH = bG
	goto at
au:
	ak = aj
	goto av
aw:
	bJ = 8
	goto ax
ay:
	am = al
	goto az
aA:
	bK = 4
	goto aB
aC:
	ao = an
	goto aD
aE:
	bL = 2
	goto aF
aG:
	bM = ap
	goto aH
aI:
	bN = bF
	goto aJ
an:
	bS = bR
	goto ao
S:
	ay = 0
	goto o
T:
	bV = bU
	goto U
V:
	as = ar
	goto W
X:
	bW = 8
	goto Y
Z:
	au = at
	goto aa
ab:
	bX = 4
	goto ac
ad:
	aw = av
	goto ae
af:
	bY = 2
	goto ag
ah:
	bZ = ax
	goto ai
aj:
	b1 = 1
	b2 = dN + b1
	if uint32(b2) < uint32(az) {
		goto aK
	}
	b3 = az
aL:
	x = u
	aC = b1
	s = bA
	I = b3
	aD = o
	aE = S
	aF = int32(1) << (uint(b0) % 32)
	aG = 0
	goto g
aK:
	b3 = b2
	goto aL
c:
	dl = 0
	g = dl
	i = q
	j = dl
	h = r
	k = c
	l = d
	n = e
	goto b
x:
	q = D
	r = 0
	goto c
i:
	q = 0
	r = b
	goto c
y:
	z = D
	J = o
	aH = o
	b9 = o
aM:
	dX = base.B2i32(uint32(l3) <= uint32(J))
	if uint32(l3) <= uint32(J) {
		goto aN
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l5+z)))
	F = dY
aO:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aK = aJ - 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if dZ&4 != 0 {
		goto aP
	}
	if aJ == 0 {
		goto aQ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	aV = *(*int32)(unsafe.Add(a, uint32(d1+aK<<2)))
	cs = 0
	ct = 16
	aW = int32(uint32(aV) >> (uint(ct) % 32))
	if aW != 0 {
		goto aR
	}
	cu = cs
aS:
	if aW != 0 {
		goto aT
	}
	aX = aV
aU:
	aY = int32(uint32(aX) >> 8)
	if aY != 0 {
		goto aV
	}
	cv = 0
aW:
	if aY != 0 {
		goto aX
	}
	aZ = aX
aY:
	a0 = int32(uint32(aZ) >> 4)
	if a0 != 0 {
		goto aZ
	}
	cw = 0
a0:
	if a0 != 0 {
		goto a1
	}
	a1 = aZ
a2:
	a2 = int32(uint32(a1) >> 2)
	if a2 != 0 {
		goto a3
	}
	cx = 0
a4:
	if a2 != 0 {
		goto a5
	}
	cy = a1
a6:
	A = aK<<5 | base.B2i32(aV != cs) | cu | cv | cw | cx + base.B2i32(1 < uint32(cy))
p:
	if 1999 < uint32(A) {
		B = 6
		goto e
	}
	if 799 < uint32(A) {
		B = 5
		goto e
	}
	if 299 < uint32(A) {
		B = 4
		goto e
	}
	if 69 < uint32(A) {
		B = 3
		goto e
	}
	if 19 < uint32(A) {
		goto a7
	}
	cz = 1
a8:
	B = cz
e:
	*(*int32)(unsafe.Add(a, uint32(z+d))) = B
	cA = z + b
	*(*int32)(unsafe.Add(a, uint32(cA+4))) = 0
	if uint32(l3) <= uint32(J) {
		goto a9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l5+z)))
	cB = d2
ba:
	cC = z + e
	cD = Fn14742(m, cB, B, cC)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = cD
	if cD == 0 {
		goto i
	}
	cE = 1
	cF = int32(int64(cE<<(uint(B-cE)%32)) + int64(b9))
	cG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(aH) < uint32(cG) {
		goto bb
	}
	a3 = aH
bc:
	cH = J + 1
	if E != cH {
		z = z + 4
		J = cH
		aH = a3
		b9 = cF
		goto aM
	}
	C = a3
	V = cF
	goto z
aN:
	F = l2
	goto aO
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < ca {
		goto bd
	}
	cq = aI
be:
	if aJ != 0 {
		goto bf
	}
	cr = 0
bg:
	A = cr
	goto p
bd:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	aL = d0
	U = aK
	cb = aI
	cc = ca
	cd = aI
bh:
	if U != 0 {
		goto bi
	}
	aM = -1
bj:
	ce = 0
	cf = 16
	aN = *(*int32)(unsafe.Add(a, uint32(aL)))
	aO = int32(uint32(aN) >> (uint(cf) % 32))
	if aO != 0 {
		goto bk
	}
	cg = ce
bl:
	ch = 0
	if aO != 0 {
		goto bm
	}
	aP = aN
bn:
	aQ = int32(uint32(aP) >> 8)
	if aQ != 0 {
		goto bo
	}
	ci = ch
bp:
	if aQ != 0 {
		goto bq
	}
	aR = aP
br:
	aS = int32(uint32(aR) >> 4)
	if aS != 0 {
		goto bs
	}
	cj = 0
bt:
	if aS != 0 {
		goto bu
	}
	aT = aR
bv:
	aU = int32(uint32(aT) >> 2)
	if aU != 0 {
		goto bw
	}
	ck = 0
bx:
	if aU != 0 {
		goto by
	}
	cl = aT
bz:
	if U != 0 {
		goto bA
	}
	cm = cg | base.B2i32(aN != ch) | ci | cj | ck + base.B2i32(1 < uint32(cl))
bB:
	cn = (aM^-1)&32 + cb + cm
	co = 1
	cp = cc - co
	if cp != 0 {
		aL = aL + 4
		U = U - co
		cb = cn
		cc = cp
		cd = aM
		goto bh
	}
	cq = cn
	goto be
bi:
	aM = cd
	goto bj
bk:
	cg = cf
	goto bl
bm:
	aP = aO
	goto bn
bo:
	ci = 8
	goto bp
bq:
	aR = aQ
	goto br
bs:
	cj = 4
	goto bt
bu:
	aT = aS
	goto bv
bw:
	ck = 2
	goto bx
by:
	cl = aU
	goto bz
bA:
	cm = ce
	goto bB
bf:
	cr = cq
	goto bg
aQ:
	A = 0
	goto p
aR:
	cu = ct
	goto aS
aT:
	aX = aW
	goto aU
aV:
	cv = 8
	goto aW
aX:
	aZ = aY
	goto aY
aZ:
	cw = 4
	goto a0
a1:
	a1 = a0
	goto a2
a3:
	cx = 2
	goto a4
a5:
	cy = a2
	goto a6
a7:
	cz = 2
	goto a8
a9:
	cB = l2
	goto ba
bb:
	a3 = cG
	goto bc
A:
	if aD != 0 {
		G = C
		N = y
		goto h
	}
	Fn15026(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn15027(m, 8977750, 580, 8702896)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a4 = 0
	Fn15028(m, 16, 786691, a4, a4)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	q = a4
	r = b
	goto c
B:
	Fn15026(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn15027(m, 8977750, 589, 8702896)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cJ = 0
	Fn15028(m, 16, 786691, cJ, cJ)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
C:
	cL = 2
	a5 = l3 << (uint(cL) % 32)
	*(*int32)(unsafe.Add(a, uint32(b+a5))) = v
	*(*int32)(unsafe.Add(a, uint32(a5+e))) = W
	eb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(a5+c))) = eb
	cM = l3 + 1
	*(*int32)(unsafe.Add(a, uint32(b+cM<<(uint(cL)%32)))) = 0
	G = C
	N = cM
	goto h
D:
	cN = base.I32_div_u_s(W+s-1, s)
	ec = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if !(uint32(ec) < uint32(cN)) {
		K = l3 + cN
		goto E
	}
	Fn15026(m)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn15027(m, 8977750, 632, 8702896)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cO = 0
	Fn15028(m, 16, 786691, cO, cO)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn15908(m, v, 8977750, 633)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
F:
	cP = 2
	a6 = l3 << (uint(cP) % 32)
	eh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	a7 = b + a6
	L = a6 + e
	X = eh
	a8 = l3
	a9 = a6 + c
	ba = v
	bb = C
bC:
	if uint32(a8) < uint32(K-1) {
		goto bD
	}
	cS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(L))) = cS
	cT = cS
bE:
	cU = a7 + 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	bc = Fn15905(m, cT, 8977750, 660)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bc
	if bc == 0 {
		goto bF
	}
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if Y != 0 {
		goto bG
	}
bH:
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if eo == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = X
	if uint32(bb) < uint32(Y) {
		goto bJ
	}
	bd = bb
bK:
	cW = 4
	cX = a8 + 1
	if K != cX {
		a7 = cU
		L = L + cW
		X = X + aF<<(uint(cP)%32)
		a8 = cX
		a9 = a9 + cW
		ba = ba + s
		bb = bd
		goto bC
	}
	cY = bd
	goto G
bD:
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if !(uint32(cQ) < uint32(s)) {
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = cQ - s
		cT = s
		goto bE
	}
	Fn15026(m)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	Fn15027(m, 8977750, 647, 8702896)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cR = 0
	Fn15028(m, 16, 786691, cR, cR)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn15908(m, v, 8977750, 648)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
bF:
	Fn15908(m, v, 8977750, 662)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
bG:
	base.MemoryCopy(m, bc, ba, Y)
	goto bH
bI:
	Fn15026(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn15027(m, 8977750, 670, 8702896)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cV = 0
	Fn15028(m, 16, 786691, cV, cV)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn15908(m, v, 8977750, 671)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
bJ:
	bd = Y
	goto bK
H:
	be = f
	bf = cZ
bL:
	c1 = bf << 2
	*(*int32)(unsafe.Add(a, uint32(c+c1))) = be
	bg = be
	bh = 1
bM:
	c2 = Fn14857(m, l0)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2
	if c2 == 0 {
		goto bN
	}
	bi = bg + 4
	ew = *(*int32)(unsafe.Add(a, uint32(c1+d)))
	c4 = 1
	if int32(uint32(bh)>>(uint(ew-c4)%32)) == 0 {
		bg = bi
		bh = bh + c4
		goto bM
	}
	c5 = bf + 1
	if c5 != E {
		be = bi
		bf = c5
		goto bL
	}
	c6 = bi
	goto I
bN:
	c3 = 0
	g = f
	i = c3
	j = c3
	h = b
	k = c
	l = d
	n = e
	goto b
J:
	Fn15026(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	Fn15027(m, 8977750, 705, 8702896)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bj = 0
	Fn15028(m, 16, 786691, bj, bj)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	g = f
	i = bj
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
K:
	g = f
	i = 0
	j = w
	h = b
	k = c
	l = d
	n = e
	goto b
L:
	Z = 0
bO:
	bk = Z << 2
	bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(Z) < uint32(l3) {
		goto bP
	}
	eE = Fn14858(m, c7, aE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
bQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(bk+d)))
	if uint32(c8) < 2 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bl)))
	eH = Fn14877(m, l0, p, eG, l6)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	bm = bl
	bn = 2
bR:
	c9 = bm + 4
	eJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	eK = *(*int32)(unsafe.Add(a, uint32(bm)))
	eL = Fn14876(m, l0, eJ, eK, p, l6)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL != 0 {
		goto bS
	}
	g = f
	i = p
	j = w
	h = b
	k = c
	l = d
	n = e
	goto b
bP:
	eB = *(*int32)(unsafe.Add(a, uint32(l4+bk)))
	eC = Fn14858(m, c7, eB)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != 0 {
		goto bQ
	}
	g = f
	i = p
	j = w
	h = b
	k = c
	l = d
	n = e
	goto b
q:
	da = Z + 1
	if da != E {
		Z = da
		goto bO
	}
	goto M
bS:
	if int32(uint32(bn)>>(uint(c8-1)%32)) == 0 {
		bm = c9
		bn = bn + 1
		goto bR
	}
	goto q
j:
	g = f
	i = p
	j = 1
	h = b
	k = c
	l = d
	n = e
	goto b
bT:
	if bs == 0 {
		goto j
	}
	e9 = Fn14878(m, l0, l1, l6)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		goto j
	}
	g = f
	i = p
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
N:
	bo = 0
	aa = 1
	bp = G
bU:
	if aa != 0 {
		goto r
	}
	eQ = Fn14877(m, l0, l1, l1, l6)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ != 0 {
		goto r
	}
	g = f
	i = p
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
bV:
	if bt == 0 {
		goto bT
	}
	goto O
r:
	bq = bp - 1
	if N != 0 {
		goto bW
	}
	bs = bo
	bt = aa
bX:
	if 2 <= bp {
		bo = bs
		aa = bt
		bp = bq
		goto bU
	}
	goto bV
bW:
	H = bo
	O = 0
	P = aa
	dc = N
bY:
	eS = *(*int32)(unsafe.Add(a, uint32(O+e)))
	if uint32(eS) <= uint32(bq) {
		Q = H
		R = P
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(O+b)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(eT+bq))))
	if ab == 0 {
		Q = H
		R = P
		goto l
	}
	if int32(uint32(ab)>>7)&255 != H {
		goto bZ
	}
	br = H
b0:
	eW = *(*int32)(unsafe.Add(a, uint32(O+c)))
	dd = base.I32_extend8_s(ab) >> 7
	de = *(*int32)(unsafe.Add(a, uint32(eW+(ab^dd-dd)&254<<1)))
	if P != 0 {
		goto b1
	}
	dj = 0
	e5 = Fn14876(m, l0, l1, l1, de, l6)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		g = f
		i = p
		j = dj
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	Q = br
	R = dj
l:
	dk = dc - 1
	if dk != 0 {
		H = Q
		O = O + 4
		P = R
		dc = dk
		goto bY
	}
	bs = Q
	bt = R
	goto bX
bZ:
	if P != 0 {
		goto b2
	}
	eU = Fn14878(m, l0, l1, l6)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		g = f
		i = p
		j = 0
		h = b
		k = c
		l = d
		n = e
		goto b
	}
b2:
	br = base.B2i32(H == 0)
	goto b0
b1:
	eX = Fn14858(m, l1, de)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		goto b3
	}
	df = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(eZ)+208))
	if dg != 0 {
		goto b4
	}
	dh = 1
b5:
	if dh != 0 {
		Q = br
		R = df
		goto l
	}
	Fn15026(m)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	Fn15027(m, 8977750, 786, 8702896)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	di = 0
	Fn15028(m, 16, 163, di, di)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	g = f
	i = p
	j = df
	h = b
	k = c
	l = d
	n = e
	goto b
b3:
	g = f
	i = p
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
b4:
	e0 = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l6)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dh = e0
	goto b5
t:
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if dm != 0 {
		goto b6
	}
b7:
	Fn15908(m, h, 8977750, 821)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto u
b6:
	dn = dm
	bu = h + 4
b8:
	Fn15908(m, dn, 8977750, 819)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	if do != 0 {
		dn = do
		bu = bu + 4
		goto b8
	}
	goto b7
v:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if dp != 0 {
		goto b9
	}
s:
	Fn15908(m, g, 8977750, 827)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto w
b9:
	dq = dp
	bv = g + 4
ca:
	Fn14855(m, dq)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dr != 0 {
		dq = dr
		bv = bv + 4
		goto ca
	}
	goto s
	goto s
}
func Fn15392(m *base.Module, l0 int32) {
	a := m.M
	var ab, V, o, bp, ac, p, ad, W, ae, af, ag, ah, ai, aj int32
	var q, f, bq, br, l, X, ak, c, al, b, r, bs, s, d, t, g int64
	var bt, n, bu, u, v, h, bv, bw, w, i, bx, O, x, j, by, bz int64
	var G, y, k, am, an, e, bA, bB, ao, ap, aq, ar, as, at, bC, bD int64
	var H, au, av, aw, ax, z, bE, bF, ay, az, aA, aB, A, aC, aD, aE int64
	var aF, bG, bH, aG, aH, aI, aJ, B, C, aK, aL, aM, aN, bI, bJ, bK int64
	var aO, aP, D, aQ, aR, aS, aT, aU, aV, E, bL, bM, bN, aW, aX, aY int64
	var aZ, bO, bP, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, Y, F, P, bQ, I, bf, bR, bS, bg, Z, bT, Q, bU, bh int64
	var bi, bV, J, bj, bW, bX, bk, bl, bY, K, bZ, bm, b0, bn, b1, R int64
	var b2, b3, L, b4, b5, b6, S, b7, b8, T, b9, ca, N, cb, cc, cd int64
	var U, ce, cf, bo, aa, cg, ch, ci, cj int64
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = 5
	o = 2097151
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = base.I64_extend_i32_u(int32(uint32(bp) >> 3))
	f = -683901
	bq = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+42)))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	l = 16
	X = 2031616
	ak = q*f + (bq | br<<(uint(l)%64)&X)
	c = -1048576
	al = ak - c
	b = 21
	r = base.I64_extend_i32_u(int32(uint32(ab)>>(uint(V)%32))&o) + al>>(uint(b)%64)
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+49)))
	s = 7
	d = 2097151
	t = int64(uint64(bs)>>(uint(s)%64)) & d
	g = -997805
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+23))
	p = 24
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	n = 8
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	u = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = 4
	v = base.I64_extend_i32_u(int32(uint32(ad)>>(uint(W)%32)) & o)
	h = 654183
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	w = int64(uint64(base.I64_extend_i32_u(int32(uint32(ab)>>(uint(p)%32)))|bv<<(uint(n)%64)|bw<<(uint(l)%64))>>(uint(u)%64)) & d
	i = 136657
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+57)))
	O = 6
	x = int64(uint64(bx)>>(uint(O)%64)) & d
	j = 666643
	by = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	G = 1
	y = int64(uint64(base.I64_extend_i32_u(int32(uint32(ad)>>(uint(p)%32)))|by<<(uint(n)%64)|bz<<(uint(l)%64))>>(uint(G)%64)) & d
	k = 470296
	am = t*g + int64(uint64(base.I64_extend_i32_u(int32(uint32(ac)>>(uint(p)%32)))|bt<<(uint(n)%64)|bu<<(uint(l)%64))>>(uint(u)%64))&d + v*h + w*i + x*j + y*k
	an = am - c
	e = -2097152
	bA = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+21)))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	ao = t*k + (bA | bB<<(uint(l)%64)&X) + v*j + w*h
	ap = ao - c
	aq = base.I64_extend_i32_u(int32(uint32(ac)>>(uint(V)%32))&o) + t*h + v*k + w*g + y*j + int64(uint64(ap)>>(uint(b)%64))
	ar = aq - c
	as = r*f + am - an&e + ar>>(uint(b)%64)
	at = as - c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	H = 3
	af = 6
	au = base.I64_extend_i32_u(int32(uint32(ae)>>(uint(af)%32))&o) + q*g + x*i + y*f
	av = au - c
	aw = q*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(ae)>>(uint(p)%32)))|bC<<(uint(n)%64)|bD<<(uint(l)%64))>>(uint(H)%64)) + x*f + av>>(uint(b)%64)
	ax = aw - c
	z = ak - al&e + ax>>(uint(b)%64)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+15))
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ay = base.I64_extend_i32_u(int32(uint32(ag)>>(uint(af)%32))&o) + w*j
	az = ay - c
	aA = t*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ag)>>(uint(p)%32)))|bE<<(uint(n)%64)|bF<<(uint(l)%64))>>(uint(H)%64)) + w*k + int64(uint64(az)>>(uint(b)%64))
	aB = aA - c
	A = aw - ax&e
	aC = ao - ap&17592183947264 + int64(uint64(aB)>>(uint(b)%64)) + r*g + z*i + A*f
	aD = aC - c
	aE = aq + r*i - ar&e + z*f + aD>>(uint(b)%64)
	aF = aE - c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+31))
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	aG = base.I64_extend_i32_u(int32(uint32(ah)>>(uint(W)%32))&o) + t*f + v*i + q*k + x*h + y*g
	aH = aG - c
	aI = v*f + int64(uint64(base.I64_extend_i32_u(int32(uint32(ah)>>(uint(p)%32)))|bG<<(uint(n)%64)|bH<<(uint(l)%64))>>(uint(G)%64))&d + q*h + x*g + y*i + aH>>(uint(b)%64)
	aJ = aI - c
	B = au - av&e + aJ>>(uint(b)%64)
	C = aI - aJ&e
	aK = ay - az&8796090925056 + r*k + z*h + A*g + B*i + C*f
	aL = aK - c
	aM = aA - aB&9223372036852678656 + r*h + z*g + A*i + B*f + aL>>(uint(b)%64)
	aN = aM - c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+10))
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	aO = t*i + int64(uint64(bK)>>(uint(s)%64))&d + v*g + w*f + q*j + x*k + y*h + an>>(uint(b)%64)
	aP = aO - c
	D = aG - aH&e + aP>>(uint(b)%64)
	aQ = base.I64_extend_i32_u(int32(uint32(ai)>>(uint(W)%32))&o) + z*j + A*k + B*h + C*g + D*i
	aR = aQ - c
	aS = r*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ai)>>(uint(p)%32)))|bI<<(uint(n)%64)|bJ<<(uint(l)%64))>>(uint(G)%64))&d + z*k + A*h + B*g + C*i + D*f + aR>>(uint(b)%64)
	aT = aS - c
	aU = aO - aP&e + at>>(uint(b)%64)
	aV = aU - c
	E = aV >> (uint(b) % 64)
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+7)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	aW = B*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(aj)>>(uint(p)%32)))|bM<<(uint(n)%64)|bN<<(uint(l)%64))>>(uint(u)%64))&d + C*k + D*h
	aX = aW - c
	aY = A*j + int64(uint64(bL)>>(uint(s)%64))&d + B*k + C*h + D*g + aX>>(uint(b)%64)
	aZ = aY - c
	bO = int64(*(*uint16)(unsafe.Add(a, uint32(l0))))
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	a0 = D*j + (bO | bP<<(uint(l)%64)&X)
	a1 = a0 - c
	a2 = base.I64_extend_i32_u(int32(uint32(aj)>>(uint(V)%32))&o) + C*j + D*k + a1>>(uint(b)%64)
	a3 = a2 - c
	a4 = a0 - a1&e + E*j
	a5 = E*k + a2 - a3&e + a4>>(uint(b)%64)
	a6 = E*h + aW - aX&e + a3>>(uint(b)%64) + a5>>(uint(b)%64)
	a7 = aY + E*g - aZ&e + a6>>(uint(b)%64)
	a8 = E*i + aQ - aR&e + aZ>>(uint(b)%64) + a7>>(uint(b)%64)
	a9 = aS + E*f - aT&e + a8>>(uint(b)%64)
	ba = aK - aL&e + aT>>(uint(b)%64) + a9>>(uint(b)%64)
	bb = aM - aN&e + ba>>(uint(b)%64)
	bc = aC - aD&e + aN>>(uint(b)%64) + bb>>(uint(b)%64)
	bd = aE - aF&e + bc>>(uint(b)%64)
	be = as - at&e + aF>>(uint(b)%64) + bd>>(uint(b)%64)
	Y = be>>(uint(b)%64) + (aU - aV&e)
	F = Y >> (uint(b) % 64)
	P = F*j + a4&d
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	bQ = int64(uint64(P) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bQ)
	I = F*k + a5&d + P>>(uint(b)%64)
	bf = 11
	bR = int64(uint64(I) >> (uint(bf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bR)
	bS = int64(uint64(I) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(bS)
	bg = 31
	Z = 5
	bT = int64(uint64(P)>>(uint(l)%64))&bg | I<<(uint(Z)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bT)
	Q = F*h + a6&d + I>>(uint(b)%64)
	bU = int64(uint64(Q) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(bU)
	bh = 1572864
	bi = 19
	bV = Q<<(uint(u)%64) | int64(uint64(I&bh)>>(uint(bi)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bV)
	J = F*g + a7&d + Q>>(uint(b)%64)
	bj = 9
	bW = int64(uint64(J) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bW)
	bX = int64(uint64(J) >> (uint(G) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bX)
	bk = 2080768
	bl = 14
	bY = J<<(uint(s)%64) | int64(uint64(Q&bk)>>(uint(bl)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bY)
	K = F*i + a8&d + J>>(uint(b)%64)
	bZ = int64(uint64(K) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bZ)
	bm = 4
	b0 = int64(uint64(K) >> (uint(bm) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(b0)
	bn = 17
	b1 = K<<(uint(bm)%64) | int64(uint64(J&1966080)>>(uint(bn)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(b1)
	R = F*f + a9&d + K>>(uint(b)%64)
	b2 = int64(uint64(R) >> (uint(s) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(b2)
	b3 = R<<(uint(G)%64) | int64(uint64(K&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(b3)
	L = ba&d + R>>(uint(b)%64)
	b4 = int64(uint64(L) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(b4)
	b5 = int64(uint64(L) >> (uint(u) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b5)
	b6 = L<<(uint(O)%64) | int64(uint64(R&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b6)
	S = bb&d + L>>(uint(b)%64)
	b7 = int64(uint64(S) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b7)
	b8 = int64(uint64(S) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(b8)
	T = bc&d + S>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(T)
	b9 = S<<(uint(H)%64) | int64(uint64(L&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(b9)
	ca = int64(uint64(T) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ca)
	N = bd&d + T>>(uint(b)%64)
	cb = int64(uint64(N) >> (uint(bf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(cb)
	cc = int64(uint64(N) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cc)
	cd = int64(uint64(T)>>(uint(l)%64))&bg | N<<(uint(Z)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(cd)
	U = be&d + N>>(uint(b)%64)
	ce = int64(uint64(U) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ce)
	cf = U<<(uint(u)%64) | int64(uint64(N&bh)>>(uint(bi)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cf)
	bo = U >> (uint(b) % 64)
	aa = bo + Y&d
	cg = int64(uint64(aa) >> (uint(bn) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(cg)
	ch = int64(uint64(aa) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(ch)
	ci = aa<<(uint(s)%64) | int64(uint64(U&bk)>>(uint(bl)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ci)
	cj = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bo)+base.I32_wrap_i64(Y)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(cj)
	return
}
func Fn18593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, aT, b, ao, c, e, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, aU, ap int32
	var aV, aq, aW, aX, aY, aZ, a0, ar, as, a1, ah, a2, a3, at, au, a4 int32
	var ai, a5, av, aw, a6, aj, a7, a8, ae, a9, ba, bb, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, g, h, i, j, k, l, n, o int32
	var p, q, r, s, ax, ay, bc, az, bd, be, bf, bg, bh, bi, aA, bj int32
	var bk, bl, bm, aB, bn, bo, bp, bq, br, bs, aC, bt, bu, bv, bw, bx int32
	var by, aD, bz, bA, bB, bC, bD, aE, bE, bF, aF, bG, bH, bI, aG, bJ int32
	var bK, aH, bL, bM, bN, ak, bO, bP, al, bQ, bR, bS, bT, bU, bV, aI int32
	var bW, bX, am, bY, af, bZ, b0, b1, b2, b3, b4, an, aJ, b5, b6, aK int32
	var b7, ag, b8, b9, ca, aL, cb, cc, cd, aM, ce, cf, aN, cg, ch, ci int32
	var aO, aP, cj, aQ, ck, cl, aR, cm, cn, co, cp, cq, aS, f int32
	d = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	if l0 == d {
		goto n
	}
	if l1 == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		goto f
	}
	c = l1
	e = ao
	t = d
	u = d
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
	B = d
	C = d
	D = d
	E = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	O = d
	P = d
	Q = d
	R = d
o:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aU - 97 {
	case 0:
		goto p
	default:
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
	case 4:
		goto q
	case 8:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 15:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 21:
		goto x
	}
c:
	ax = c + 20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		c = ax
		e = ay
		t = S
		u = T
		v = U
		w = V
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		C = ab
		D = ac
		E = ad
		F = g
		G = h
		H = i
		I = j
		J = k
		K = l
		L = n
		N = o
		O = p
		P = q
		Q = r
		R = s
		goto o
	}
	if h != 0 {
		goto y
	}
z:
	if j != 0 {
		goto A
	}
B:
	if k != 0 {
		goto C
	}
D:
	if g != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	if l != 0 {
		goto G
	}
H:
	if o != 0 {
		goto I
	}
J:
	if r != 0 {
		goto K
	}
L:
	if p != 0 {
		goto M
	}
N:
	if q != 0 {
		goto O
	}
P:
	if n != 0 {
		goto Q
	}
R:
	if s != 0 {
		goto S
	}
T:
	if i == 0 {
		goto g
	}
	aP = 0
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cj != 4 {
		f = aP
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn15908(m, ck, 8990050, 1380)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	if aQ != 0 {
		goto U
	}
h:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn15079(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn15565(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aS = 1
V:
	if aS == 0 {
		f = aP
		goto b
	}
g:
	f = 1
b:
	m.G0 = b + 96
	return f
n:
	f = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
d:
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15027(m, 8968881, ae, 8613076)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	Fn15028(m, 57, 252, 8909657, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = 0
	goto b
W:
	if u == 0 {
		S = t
		T = c
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = c
		goto c
	}
	ae = 195
	goto d
e:
	S = t
	T = u
	U = v
	V = w
	W = x
	X = y
	Y = z
	Z = A
	aa = B
	ab = C
	ac = D
	ad = E
	g = F
	h = G
	i = H
	j = I
	k = J
	l = K
	n = L
	o = N
	p = O
	q = P
	r = Q
	s = R
	goto c
x:
	a8 = Fn28015(m, 8671858, e+1)
	a = m.M
	if a8 == 0 {
		goto W
	}
	goto e
w:
	a7 = Fn28015(m, 8554353, e+1)
	a = m.M
	if a7 != 0 {
		goto e
	}
	if v == 0 {
		S = t
		T = u
		U = c
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = c
		s = R
		goto c
	}
	ae = 184
	goto d
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch a3 - 97 {
	case 0:
		goto X
	default:
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	case 4:
		goto Y
	case 8:
		goto Z
	}
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch a0 - 97 {
	case 0:
		goto aa
	default:
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	case 17:
		goto ab
	}
t:
	aZ = Fn28015(m, 8439213, e+1)
	a = m.M
	if aZ != 0 {
		goto e
	}
	if y == 0 {
		S = t
		T = u
		U = v
		V = w
		W = x
		X = c
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = c
		r = Q
		s = R
		goto c
	}
	ae = 108
	goto d
s:
	aY = Fn28015(m, 8546304, e+1)
	a = m.M
	if aY != 0 {
		goto e
	}
	if z == 0 {
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = c
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = c
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 97
	goto d
r:
	aX = Fn28015(m, 8602518, e+1)
	a = m.M
	if aX != 0 {
		goto e
	}
	if A == 0 {
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = c
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = c
		p = O
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 86
	goto d
q:
	aW = Fn28015(m, 8689622, e+1)
	a = m.M
	if aW != 0 {
		goto e
	}
	if B == 0 {
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = c
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = K
		n = c
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 75
	goto d
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ap != 100 {
		goto ac
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aq = aV
ad:
	if aq != 0 {
		goto e
	}
	if t == 0 {
		S = c
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = c
		h = G
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 64
	goto d
ac:
	aq = 100 - ap
	goto ad
ab:
	a2 = Fn28015(m, 8549722, e+2)
	a = m.M
	if a2 != 0 {
		goto e
	}
	if x == 0 {
		S = t
		T = u
		U = v
		V = w
		W = c
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = c
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 134
	goto d
aa:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ar != 115 {
		goto ae
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if as != 115 {
		goto af
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ah = a1
i:
	if ah != 0 {
		goto e
	}
	if E == 0 {
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = c
		g = F
		h = c
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 123
	goto d
ae:
	ah = 115 - ar
	goto i
af:
	ah = 115 - as
	goto i
Z:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if av != 122 {
		goto ag
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if aw != 101 {
		goto ah
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aj = a6
j:
	if aj != 0 {
		goto e
	}
	if C == 0 {
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = c
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = J
		l = c
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 172
	goto d
Y:
	a5 = Fn28015(m, 8483720, e+2)
	a = m.M
	if a5 != 0 {
		goto e
	}
	if w == 0 {
		S = t
		T = u
		U = v
		V = c
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = D
		ad = E
		g = F
		h = G
		i = H
		j = I
		k = c
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 161
	goto d
X:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if at != 108 {
		goto ai
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if au != 116 {
		goto aj
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ai = a4
k:
	if ai != 0 {
		goto e
	}
	if D == 0 {
		S = t
		T = u
		U = v
		V = w
		W = x
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = c
		ad = E
		g = F
		h = G
		i = H
		j = c
		k = J
		l = K
		n = L
		o = N
		p = O
		q = P
		r = Q
		s = R
		goto c
	}
	ae = 150
	goto d
ai:
	ai = 108 - at
	goto k
aj:
	ai = 116 - au
	goto k
ag:
	aj = 122 - av
	goto j
ah:
	aj = 101 - aw
	goto j
a:
	return 0
y:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bc != 0 {
		goto ak
	}
al:
	f = 0
	goto b
am:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
	goto z
ak:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az != 0 {
		goto an
	}
ao:
	bf = Fn15993(m, h, l0+8, 0, b+92)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto am
	}
	goto al
an:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15910(m, az, bd, 8990050, 1270)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto ao
A:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bi == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 0 {
		goto ap
	}
aq:
	bl = Fn15993(m, j, l0+16, 0, b+92)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 7 < uint32(aB) {
		goto ar
	}
	Fn15026(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1311, 8473116)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8
	Fn15028(m, 57, 112, 8433178, b - -64)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, bq, 8990050, 1326)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
l:
	f = 0
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB
	goto B
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, aA, bj, 8990050, 1302)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto aq
C:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bs != 0 {
		goto as
	}
at:
	f = 0
	goto b
au:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bx
	goto D
as:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC != 0 {
		goto av
	}
aw:
	bv = Fn15993(m, k, l0+24, 0, b+92)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto au
	}
	goto at
av:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, aC, bt, 8990050, 1243)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto aw
E:
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if by != 0 {
		goto ax
	}
ay:
	f = 0
	goto b
az:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bD
	goto F
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aD != 0 {
		goto aA
	}
aB:
	bB = Fn15993(m, g, l0+32, 0, b+92)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto az
	}
	goto ay
aA:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15910(m, aD, bz, 8990050, 1340)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto aB
G:
	aE = 0
	bE = Fn15979(m, l, b+92)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		f = aE
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if !(uint32(aF) <= 3) {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
		goto H
	}
	Fn15026(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1226, 8735973)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	Fn15028(m, 57, 217, 8433178, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	f = aE
	goto b
I:
	aG = 0
	bJ = Fn15979(m, o, b+92)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		f = aG
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aH
		goto J
	}
	Fn15026(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1194, 8439249)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	Fn15028(m, 57, 123, 8433178, b+32)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = aG
	goto b
K:
	ak = 0
	bO = Fn15979(m, r, b+92)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		f = ak
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto aC
	}
	if 16777216 <= uint32(al) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = al
	goto L
aC:
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1156, 8554333)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Fn15028(m, 57, 234, 8433153, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	f = ak
	goto b
aD:
	Fn15026(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1162, 8554333)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16777215
	Fn15028(m, 57, 234, 8433137, b+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = ak
	goto b
M:
	aI = 0
	bW = Fn15979(m, p, b+92)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		f = aI
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bY = m.G0
	af = bY - 32
	m.G0 = af
	if 16777216 <= uint32(am) {
		goto aE
	}
	if am == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	an = 1
m:
	m.G0 = af + 32
	if an == 0 {
		f = aI
		goto b
	}
	goto N
aE:
	Fn15026(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1174, 8546203)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 16777215
	Fn15028(m, 57, 104, 8433109, af)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	an = 0
	goto m
aF:
	Fn15026(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1180, 8546203)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 1
	Fn15028(m, 57, 104, 8433123, af+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	an = 0
	goto m
O:
	aJ = 0
	b5 = Fn15979(m, q, b+92)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		f = aJ
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b7 = m.G0
	ag = b7 - 16
	m.G0 = ag
	if uint32(aK) <= 7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aK
	aL = 1
aH:
	m.G0 = ag + 16
	if aL == 0 {
		f = aJ
		goto b
	}
	goto P
aG:
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1208, 8439304)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 8
	Fn15028(m, 57, 235, 8433178, ag)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aL = 0
	goto aH
Q:
	cb = Fn15979(m, n, b+92)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		cd = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.B2i32(cd != 0)
		goto R
	}
	f = 0
	goto b
S:
	aM = 0
	ce = Fn15979(m, s, b+92)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		f = aM
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	switch aN - 16 {
	case 0, 3:
		goto aI
	default:
	}
	Fn15026(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15027(m, 8990050, 1372, 8669076)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15028(m, 57, 125, 8670865, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aO = 0
aJ:
	if aO == 0 {
		f = aM
		goto b
	}
	goto T
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aN
	aO = 1
	goto aJ
U:
	aR = Fn15919(m, aQ, 8990050, 1383)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aR
	if aR == 0 {
		aS = 0
		goto V
	}
	goto h
	goto h
}
func Fn19505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, aZ, b, ax, ay, ai, a0, R, x, i, j, s, k, t, l, n int32
	var o, p, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, q, c, d, g, e, f, h, u, v, az, aA int32
	var bk, bl, aB, bm, bn, bo, bp, S, P, y, z, I, A, J, K, B int32
	var C, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, D, E, F, L int32
	var G, H, N, O, aC, aD, bB, bC, W, T, U, X, bD, bE, bF, Y int32
	var bG, bH, bI, bJ, ac, aE, bK, aF, bL, aj, bM, bN, ak, bO, bP, aG int32
	var bQ, bR, bS, bT, aH, bU, bV, bW, bX, Z, bY, bZ, b0, b1, ad, aa int32
	var al, aI, aJ, aK, b2, aL, aM, aN, aO, aP, am, aQ, aR, aS, aT, b3 int32
	var aU, an, ao, b4, ap, b5, b6, aq, b7, b8, b9, ar, ca, ab, ae, as int32
	var cb, cc, cd, aV, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, aW, cz, cA, cB, at, cC, au int32
	var cD, af, cE, aX, ag, aY, cF, cG, cH, cI, av, cJ, cK, cL, aw, cM int32
	var cN, cO, ah, cP, cQ, cR, V, cS, cT, cU, w int32
	var Q int64
	r = 0
	aZ = m.G0
	b = aZ - 736
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+720)) = uint16(r)
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = r
	ax = 256
	base.MemoryFill(m, b+400, r, ax)
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	base.MemoryFill(m, b - -64, r, ax)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	if l0 == r {
		w = r
		goto c
	}
	ay = 1
	if l1 == 0 {
		w = ay
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai == 0 {
		w = ay
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a0&2 != 0 {
		goto v
	}
	S = l1
	P = ai
	y = 0
	z = r
	I = r
	A = r
	J = r
	K = r
	B = r
	C = r
w:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch bq - 109 {
	case 0:
		goto x
	default:
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
	case 3:
		goto y
	case 6:
		goto z
	}
d:
	aC = S + 20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		S = aC
		P = aD
		y = D
		z = E
		I = F
		A = L
		J = G
		K = H
		B = N
		C = O
		goto w
	}
	if D == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = bC
	W = E
	T = F
	U = G
	X = H
j:
	if T == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if bD != 4 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if Y == 0 {
		goto B
	}
	bG = Fn28015(m, Y, 9201341)
	a = m.M
	if bG == 0 {
		ac = 23718784
		goto l
	}
	bH = Fn28015(m, Y, 8818017)
	a = m.M
	if bH == 0 {
		ac = 23718792
		goto l
	}
	bI = Fn28015(m, Y, 9204488)
	a = m.M
	if bI == 0 {
		ac = 23718800
		goto l
	}
	bJ = Fn28015(m, Y, 8509715)
	a = m.M
	if bJ != 0 {
		goto p
	}
	ac = 23718808
l:
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = aE
	aF = aE
C:
	switch aF - 1 {
	case 0:
		aj = 9040229
		goto m
	default:
	case 2:
		goto D
	case 3:
		ak = 8752079
		goto n
	case 4:
		goto E
	case 5:
		goto F
	}
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1669, 8530094)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 57, 165, ar, ar)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	w = ar
c:
	m.G0 = b + 736
	return w
e:
	Fn15026(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn15027(m, 8967513, V, 8612849)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	Fn15028(m, 57, 252, 8909657, b+48)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	w = 0
	goto c
h:
	Fn15026(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn15027(m, 8967513, ah, 8611078)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn15028(m, 57, 252, 8909657, b+32)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	w = 0
	goto c
g:
	w = 1
	goto c
v:
	R = l1
	x = ai
	i = 0
	j = r
	s = r
	k = r
	t = r
	l = r
	n = r
	o = r
	p = r
G:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch a1 - 100 {
	case 0:
		goto H
	default:
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
	case 9:
		goto I
	case 12:
		goto J
	case 15:
		goto K
	}
b:
	az = R + 20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		R = az
		x = aA
		i = q
		j = c
		s = d
		k = g
		t = e
		l = f
		n = h
		o = u
		p = v
		goto G
	}
	if q == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = bl
	if h == 0 {
		W = c
		T = d
		U = e
		X = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = b + 672
	aB = 0
	bm = Fn15991(m, h, b+668, 50)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		w = aB
		goto c
	}
	if g == 0 {
		W = c
		T = d
		U = e
		X = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b + 400
	bo = Fn15991(m, g, b+396, 256)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		W = c
		T = d
		U = e
		X = f
		goto j
	}
	w = aB
	goto c
K:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bi != 97 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	bj = Fn28015(m, 8686545, x+2)
	a = m.M
	if bj != 0 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	if p != 0 {
		goto L
	}
	q = i + 1
	c = j
	d = s
	g = k
	e = R
	f = l
	h = n
	u = o
	v = R
	goto b
J:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	switch bf - 97 {
	case 0:
		goto M
	default:
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	case 17:
		goto N
	}
I:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if a8 != 103 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if a9 != 102 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if ba != 49 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bb != 45 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	switch bc - 100 {
	case 0:
		goto O
	default:
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	case 12:
		goto P
	}
H:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if a2 != 105 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if a3 != 103 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if a4 != 101 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if a5 != 115 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if a6 != 116 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	if a7 != 0 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	if n == 0 {
		q = i + 1
		c = j
		d = s
		g = k
		e = t
		f = l
		h = R
		u = o
		v = p
		goto b
	}
	V = 250
	goto e
P:
	be = Fn28015(m, 8549721, x+6)
	a = m.M
	if be != 0 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	if l != 0 {
		goto Q
	}
	q = i + 1
	c = j
	d = s
	g = k
	e = t
	f = R
	h = n
	u = o
	v = p
	goto b
O:
	bd = Fn28015(m, 8445725, x+6)
	a = m.M
	if bd != 0 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	if j == 0 {
		q = i + 1
		c = R
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	V = 301
	goto e
Q:
	V = 313
	goto e
N:
	bh = Fn28015(m, 8549722, x+2)
	a = m.M
	if bh != 0 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	if k != 0 {
		goto R
	}
	q = i + 1
	c = j
	d = s
	g = R
	e = t
	f = l
	h = n
	u = o
	v = p
	goto b
M:
	bg = Fn28015(m, 8853729, x+2)
	a = m.M
	if bg != 0 {
		q = i
		c = j
		d = s
		g = k
		e = t
		f = l
		h = n
		u = o
		v = p
		goto b
	}
	if o == 0 {
		q = i + 1
		c = j
		d = R
		g = k
		e = t
		f = l
		h = n
		u = R
		v = p
		goto b
	}
	V = 334
	goto e
R:
	V = 346
	goto e
L:
	V = 377
	goto e
a:
	return 0
z:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if bz != 97 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	bA = Fn28015(m, 8686545, P+2)
	a = m.M
	if bA != 0 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	if B != 0 {
		goto S
	}
	D = y + 1
	E = z
	F = I
	L = A
	G = S
	H = K
	N = S
	O = C
	goto d
y:
	by = Fn28015(m, 8853728, P+1)
	a = m.M
	if by != 0 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	if C != 0 {
		goto T
	}
	D = y + 1
	E = z
	F = S
	L = A
	G = J
	H = K
	N = B
	O = S
	goto d
x:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if br != 103 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if bs != 102 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	if bt != 49 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if bu != 45 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	switch bv - 100 {
	case 0:
		goto U
	default:
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	case 12:
	}
	bx = Fn28015(m, 8549721, P+6)
	a = m.M
	if bx != 0 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	if A != 0 {
		goto V
	}
	D = y + 1
	E = z
	F = I
	L = S
	G = J
	H = S
	N = B
	O = C
	goto d
U:
	bw = Fn28015(m, 8445725, P+6)
	a = m.M
	if bw != 0 {
		D = y
		E = z
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	if z == 0 {
		D = y + 1
		E = S
		F = I
		L = A
		G = J
		H = K
		N = B
		O = C
		goto d
	}
	ah = 518
	goto h
V:
	ah = 530
	goto h
T:
	ah = 547
	goto h
S:
	ah = 577
	goto h
f:
	if W == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b + 336
	cv = Fn15991(m, W, b+332, 50)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto X
	}
	if X == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b - -64
	cx = Fn15991(m, X, b+60, 256)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto q
	}
	w = 0
	goto c
r:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if as == -1 {
		goto f
	}
	switch ae + 4 {
	case 0, 2:
		goto Y
	default:
	case 3:
		goto Z
	}
	if ae < 0 {
		goto f
	}
	if as <= ae {
		goto f
	}
	Fn15026(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1738, 8530094)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	Fn15028(m, 57, 172, 8956762, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	w = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = ab
	ae = ab
	goto r
k:
	if U == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if bR != 6 {
		goto aa
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bV != 4 {
		goto ab
	}
	Z = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bY = Fn28015(m, Z, 8445663)
	a = m.M
	if bY == 0 {
		goto ac
	}
	bZ = Fn28015(m, Z, 8421346)
	a = m.M
	if bZ == 0 {
		goto ad
	}
	b0 = Fn28015(m, Z, 8632298)
	a = m.M
	if b0 == 0 {
		goto ae
	}
	b1 = Fn28015(m, Z, 8421275)
	a = m.M
	if b1 == 0 {
		goto af
	}
	ad = Z
s:
	aa = ad + 1
	al = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	aI = al & 255
	if aI == 32 {
		ad = aa
		goto s
	}
	if 4294967290 < uint32(al-14) {
		ad = aa
		goto s
	}
	aJ = 1
	switch aI - 43 {
	case 0:
		aK = aJ
		goto t
	default:
	case 2:
		goto ag
	}
	aL = aa - 1
	aM = al
	aN = aJ
ah:
	aO = 0
	aP = aM - 48
	if uint32(aP) <= 9 {
		goto ai
	}
	an = aO
aj:
	if aN != 0 {
		goto ak
	}
	ao = an
al:
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = ao
	ap = ao
am:
	if -5 < ap {
		ae = ap
		goto r
	}
	Fn15026(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1709, 8530094)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 57, 112, aq, aq)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	w = aq
	goto c
p:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+732))
	aF = bK
	goto C
A:
	bE = Fn15974(m, T, b+732)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto p
	}
	w = 0
	goto c
B:
	w = 0
	goto c
n:
	Fn15026(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1671, 8530094)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aG = 0
	Fn15028(m, 57, 165, ak, aG)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	w = aG
	goto c
m:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+88))
	if bN&61440 == 0 {
		goto k
	}
	ak = aj
	goto n
E:
	aj = 9040190
	goto m
D:
	aj = 9040154
	goto m
F:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if bL&49200 != 0 {
		goto k
	}
	ak = 8525856
	goto n
aa:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1680, 8530094)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 57, 136, 8438465, aH)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	w = aH
	goto c
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	ap = b4
	goto am
ab:
	bW = Fn15974(m, U, b+728)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto an
	}
	w = 0
	goto c
ac:
	ab = -1
	goto i
ad:
	ab = -3
	goto i
ae:
	ab = -2
	goto i
af:
	ab = -4
	goto i
t:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aL = aa
	aM = b2
	aN = aK
	goto ah
ag:
	aK = 0
	goto t
ai:
	am = aL + 1
	aQ = aP
	aR = aO
ao:
	aS = 10
	aT = aR*aS - aQ
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	aU = b3 - 48
	if uint32(aU) < uint32(aS) {
		am = am + 1
		aQ = aU
		aR = aT
		goto ao
	}
	an = aT
	goto aj
ak:
	ao = 0 - an
	goto al
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = Fn15178(m, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if as <= cg {
		goto f
	}
	Fn15026(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1727, 8530094)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cm = Fn15178(m, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	Fn15028(m, 57, 172, 9243706, b+16)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	w = 0
	goto c
Y:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if cb&32800 != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1720, 8530094)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aV = 0
	Fn15028(m, 57, 112, 8736697, aV)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	w = aV
	goto c
u:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = au
	af = *(*int32)(unsafe.Add(a, uint32(b)+668))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cE != 0 {
		ag = af
		goto o
	}
	if af != 0 {
		ag = af
		goto o
	}
	if au != 6 {
		ag = af
		goto o
	}
	aX = 9203405
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = aX
	ag = aX
o:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if aY != 0 {
		goto ap
	}
	av = ag
aq:
	if av != 0 {
		goto ar
	}
	aw = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cN = Fn19529(m, l0, aw, aw, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		w = aw
		goto c
	}
	goto g
W:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+732))
	au = cu
	goto u
X:
	w = 0
	goto c
q:
	aW = 6
	cz = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if cz == aW {
		au = aW
		goto u
	}
	Fn15026(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1762, 8530094)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	at = 0
	Fn15028(m, 57, 167, at, at)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	w = at
	goto c
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cG = Fn19527(m, l0, aY, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		cI = *(*int32)(unsafe.Add(a, uint32(b)+668))
		av = cI
		goto aq
	}
	w = 0
	goto c
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+396))
	cK = Fn19528(m, l0, av, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto g
	}
	w = 0
	goto c
}
func Fn19509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, r, e, b3, b4, b5, R, aH, aI, b6, aJ, aK, S, b7, b8, b9 int32
	var ca, cb, aL, cc, cd, ce, cf, cg, ch, ci, cj, aM, ck, l, T, aN int32
	var cl, cm, cn, aO, co, cp, aP, cq, aQ, A, cr, cs, ct, aR, cu, aS int32
	var cv, U, cw, cx, aT, cy, cz, cA, aU, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, aV, cQ, cR, aW, aX, B, cS, cT int32
	var cU, cV, cW, cX, V, aY, C, W, cY, o, cZ, aZ, c0, c1, a0, c2 int32
	var c3, X, c4, c5, c6, a1, Y, D, a2, t, c7, c8, c9, da, db, Z int32
	var dc, a3, a4, dd, E, F, G, de, aa, df, dg, dh, a5, di, a6, a7 int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, ab, du, dv, dw, dx int32
	var dy, dz, dA, ac, ad, a8, a9, u, ae, n, dB, dC, dD, ba, dE, v int32
	var p, y, af, ag, ah, dF, bb, dG, ai, H, bc, bd, be, aj, bf, bg int32
	var ak, al, bh, bi, am, an, bj, ao, ap, bk, aq, ar, bl, bm, bn, bo int32
	var bp, bq, br, bs, dH, as, bt, bu, at, bv, au, av, bw, aw, ax, bx int32
	var ay, az, by, bz, aA, dI, dJ, bA, aB, dK, bB, s, w, dL, dM, aC int32
	var dN, I, bC, bD, b, bE, J, dO, bF, dP, dQ, dR, g, f, dS, bG int32
	var q, dT, dU, dV, dW, dX, dY, dZ, d0, bH, bI, d1, d2, bJ, d3, d4 int32
	var bK, bL, d5, d6, bM, aD, K, z, d7, L, d8, d9, bN, bO, ea, eb int32
	var ec, bP, bQ, ed, ee, ef, bR, bS, eg, eh, ei, N, bT, bU, O, aE int32
	var bV, ej, ek, el, aF, bW, em, en, bX, eo, ep, eq, aG, er, bY, P int32
	var Q, bZ, h, i, j, k, es, et, eu, ev, b0, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, x, b1, eN, eO int32
	var b2, eP, c int32
	var eQ int64
	_ = cs
	d = 0
	r = m.G0
	e = r + -64
	m.G0 = e
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	b5 = Fn14403(m, b4)
	a = m.M
	R = base.I32_div_s(b5+7, int32(8))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aH != 0 {
		goto p
	}
	S = d
q:
	if l1 == 0 {
		goto r
	}
	if uint32(l3) < uint32(R) {
		goto s
	}
	if S != 0 {
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eL = Fn16439(m, l5, l4, l1, eJ, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	x = eL
d:
	b1 = 0
	if x <= b1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
v:
	c = 1
b:
	m.G0 = e - -64
	return c
p:
	aI = Fn15178(m, aH)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aJ = 0
	if aJ < aI {
		goto w
	}
	aK = aJ
x:
	S = aK
	goto q
a:
	return 0
w:
	aK = aI
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	goto v
s:
	Fn15026(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn15027(m, 8984821, 704, 8401104)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e))) = l3
	Fn15028(m, 57, 179, 8427741, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	c = d
	goto b
t:
	if l5 != S {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ce = Fn15168(m, cd, 9191881)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch cA - 1 {
	case 0:
		goto A
	default:
	case 4:
		goto B
	case 5:
		goto C
	}
	Fn15026(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn15027(m, 8984821, 816, 8401104)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn15028(m, 57, 168, 8897591, 0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	c = d
	goto b
y:
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8984821, 711, 8401104)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 57, 166, aL, aL)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	c = d
	goto b
z:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if cg != 1 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = m.G0
	l = ck - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 4
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l5
	T = 0
	aN = Fn14206(m, l+16, T)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	cn = Fn14403(m, cm)
	a = m.M
	aO = base.I32_div_s(cn+7, int32(8))
	if aO-11 < aN {
		goto E
	}
	aQ = aO + 1
	A = Fn15905(m, aQ, 8978497, 43)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if A == 0 {
		U = T
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	cs = Fn14206(m, l+16, l+12)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aR = Fn16439(m, aN, A, l1, aM, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aR <= 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r+-4))) = aR
	aS = 1
G:
	Fn15910(m, A, aQ, 8978497, 54)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	U = aS
j:
	m.G0 = l + 32
	if U <= 0 {
		goto H
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+60))
	x = cz
	goto d
D:
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8984821, 720, 8401104)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn15028(m, 57, 168, 9191846, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = d
	goto b
E:
	Fn15026(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15027(m, 8978497, 40, 9096142)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aP = 0
	Fn15028(m, 4, 112, aP, aP)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	U = T
	goto j
F:
	aS = 0
	goto G
H:
	Fn15026(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn15027(m, 8984821, 728, 8401104)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aT = 0
	Fn15028(m, 57, 524292, aT, aT)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	c = d
	goto b
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if a6 == -1 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if a7 == -1 {
		goto I
	}
	ab = a7
J:
	if ab < 0 {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if du <= ab {
		goto f
	}
	Fn15026(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn15027(m, 8984821, 785, 8401104)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+148))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_rotl(eQ, int64(32))
	Fn15028(m, 57, 172, 8956687, r+-16)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	c = d
	goto b
A:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aY = r + -4
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = 0
	cY = m.G0
	o = cY - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(cZ)+44))
	if aZ != 0 {
		goto K
	}
	if V == 114 {
		goto L
	}
	c5 = Fn19500(m, o+8, o+12, V, l4, l5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if c5 == 0 {
		goto M
	}
	D = Y
	a2 = Y
	t = a1
N:
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c8 = Fn14403(m, c7)
	a = m.M
	c9 = base.I32_div_s(c8+7, int32(8))
	if uint32(c9) < uint32(t+11) {
		goto O
	}
	a3 = 1
	a4 = Fn16439(m, t, a2, l1, C, a3)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if a4 <= 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = a4
	E = D
	F = a3
	G = t
g:
	Fn15910(m, E, G, 8981076, 331)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aa = F
k:
	m.G0 = o + 16
	if 0 < aa {
		goto Q
	}
	Fn15026(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15027(m, 8984821, 759, 8401104)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a5 = 0
	Fn15028(m, 57, 524292, a5, a5)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	c = d
	goto b
B:
	aU = l5 + 1
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	cD = Fn14403(m, cC)
	a = m.M
	cE = base.I32_div_s(cD+7, int32(8))
	if uint32(cE) <= uint32(l5) {
		goto R
	}
	cM = Fn19604(m, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto S
	}
	if l5 != 0 {
		goto T
	}
U:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch aW - 672 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	if aW != 64 {
		goto Y
	}
	aX = 51
Z:
	B = aX
h:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*uint8)(unsafe.Add(a, uint32(cS+l5))) = uint8(B)
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = Fn16439(m, aU, cT, l1, cU, 5)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn19605(m, l0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	x = cV
	goto d
R:
	Fn15026(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn15027(m, 8984821, 738, 8401104)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	cJ = Fn14403(m, cI)
	a = m.M
	cK = base.I32_div_s(cJ+7, int32(8))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cK
	Fn15028(m, 57, 171, 8961715, r+-48)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	c = d
	goto b
S:
	Fn15026(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn15027(m, 8984821, 744, 8401104)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aV = 0
	Fn15028(m, 57, 524345, aV, aV)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	c = d
	goto b
T:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	base.MemoryCopy(m, cR, l4, l5)
	goto U
X:
	B = 53
	goto h
W:
	B = 54
	goto h
V:
	B = 52
	goto h
Y:
	aX = -1
	goto Z
K:
	c0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, V, l4, l5, l1, aY, C)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aa = base.B2i32(0 < c0)
	goto k
M:
	E = Y
	F = 0
	G = a1
	goto g
L:
	a0 = 36
	if l5 == a0 {
		D = W
		a2 = l4
		t = a0
		goto N
	}
	Fn15026(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn15027(m, 8981076, 307, 8677436)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	X = 0
	Fn15028(m, 4, 131, X, X)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aa = X
	goto k
O:
	Fn15026(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15027(m, 8981076, 319, 8677436)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 4, 112, Z, Z)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	E = D
	F = Z
	G = t
	goto g
P:
	E = D
	F = 0
	G = t
	goto g
Q:
	df = *(*int32)(unsafe.Add(a, uint32(e)+60))
	x = df
	goto d
f:
	dy = Fn19604(m, l0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		c = d
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dA
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a9 = r + -4
	u = *(*int32)(unsafe.Add(a, uint32(a9)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = Fn15178(m, ae)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if n <= 0 {
		bY = u
		goto l
	}
	switch u + 4 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	case 3:
		v = u
		p = n
		goto e
	}
	if -5 < u {
		goto ac
	}
	Fn15026(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn15027(m, 8978295, 216, 9201997)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ba = 0
	Fn15028(m, 4, 136, ba, ba)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	P = u
	Q = 0
i:
	bZ = 0
	h = P
	i = bZ
	j = Q
	k = bZ
c:
	Fn15083(m, k)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn15910(m, i, h, 8978295, 287)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if j == 0 {
		goto ad
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+16))
	ez = Fn14403(m, ey)
	a = m.M
	eA = base.I32_div_s(ez+7, int32(8))
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eD = Fn16439(m, eA, eB, l1, eC, 3)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn19605(m, l0)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	x = eD
	goto d
I:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dk = Fn15178(m, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if !(dk < a6) {
		dt = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		ab = dt
		goto J
	}
	Fn15026(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn15027(m, 8984821, 773, 8401104)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dq = Fn15178(m, dp)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dq
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = do
	Fn15028(m, 57, 172, 8955867, r+-32)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	c = d
	goto b
l:
	P = bY
	Q = 0
	goto i
e:
	y = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ah = ag - 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if dF&4 != 0 {
		goto ae
	}
	if ag == 0 {
		goto af
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(dH+ah<<2)))
	bt = 0
	bu = 16
	at = int32(uint32(as) >> (uint(bu) % 32))
	if at != 0 {
		goto ag
	}
	bv = bt
ah:
	if at != 0 {
		goto ai
	}
	au = as
aj:
	av = int32(uint32(au) >> 8)
	if av != 0 {
		goto ak
	}
	bw = 0
al:
	if av != 0 {
		goto am
	}
	aw = au
an:
	ax = int32(uint32(aw) >> 4)
	if ax != 0 {
		goto ao
	}
	bx = 0
ap:
	if ax != 0 {
		goto aq
	}
	ay = aw
ar:
	az = int32(uint32(ay) >> 2)
	if az != 0 {
		goto as
	}
	by = 0
at:
	if az != 0 {
		goto au
	}
	bz = ay
av:
	aA = ah<<5 | base.B2i32(as != bt) | bv | bw | bx | by + base.B2i32(1 < uint32(bz))
m:
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dJ = Fn14403(m, dI)
	a = m.M
	bA = base.I32_div_s(dJ+7, int32(8))
	aB = (aA - 1) & 7
	if aB == 0 {
		goto aw
	}
	s = ad
	w = bA
ax:
	if w < n+2 {
		goto ay
	}
	I = w - n - 2
	if p == -3 {
		goto az
	}
	if I < p {
		goto aA
	}
	b = p
aB:
	bE = 0
	if b <= bE {
		g = bE
		goto n
	}
	J = Fn15905(m, b, 8978295, 239)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if J == 0 {
		bY = b
		goto l
	}
	bF = 0
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dQ = Fn16360(m, dP, J, b, bF)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if 0 < dQ {
		g = J
		goto n
	}
	h = b
	i = J
	j = bF
	k = 0
	goto c
ab:
	v = -1
	p = -3
	goto e
aa:
	v = n
	p = -3
	goto e
ac:
	v = -1
	p = u
	goto e
ae:
	bb = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < bb {
		goto aC
	}
	br = af
aD:
	if ag != 0 {
		goto aE
	}
	bs = 0
aF:
	aA = bs
	goto m
aC:
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = dG
	H = ah
	bc = af
	bd = bb
	be = af
aG:
	if H != 0 {
		goto aH
	}
	aj = -1
aI:
	bf = 0
	bg = 16
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	al = int32(uint32(ak) >> (uint(bg) % 32))
	if al != 0 {
		goto aJ
	}
	bh = bf
aK:
	bi = 0
	if al != 0 {
		goto aL
	}
	am = ak
aM:
	an = int32(uint32(am) >> 8)
	if an != 0 {
		goto aN
	}
	bj = bi
aO:
	if an != 0 {
		goto aP
	}
	ao = am
aQ:
	ap = int32(uint32(ao) >> 4)
	if ap != 0 {
		goto aR
	}
	bk = 0
aS:
	if ap != 0 {
		goto aT
	}
	aq = ao
aU:
	ar = int32(uint32(aq) >> 2)
	if ar != 0 {
		goto aV
	}
	bl = 0
aW:
	if ar != 0 {
		goto aX
	}
	bm = aq
aY:
	if H != 0 {
		goto aZ
	}
	bn = bh | base.B2i32(ak != bi) | bj | bk | bl + base.B2i32(1 < uint32(bm))
a0:
	bo = (aj^-1)&32 + bc + bn
	bp = 1
	bq = bd - bp
	if bq != 0 {
		ai = ai + 4
		H = H - bp
		bc = bo
		bd = bq
		be = aj
		goto aG
	}
	br = bo
	goto aD
aH:
	aj = be
	goto aI
aJ:
	bh = bg
	goto aK
aL:
	am = al
	goto aM
aN:
	bj = 8
	goto aO
aP:
	ao = an
	goto aQ
aR:
	bk = 4
	goto aS
aT:
	aq = ap
	goto aU
aV:
	bl = 2
	goto aW
aX:
	bm = ar
	goto aY
aZ:
	bn = bf
	goto a0
aE:
	bs = br
	goto aF
af:
	aA = 0
	goto m
ag:
	bv = bu
	goto ah
ai:
	au = at
	goto aj
ak:
	bw = 8
	goto al
am:
	aw = av
	goto an
ao:
	bx = 4
	goto ap
aq:
	ay = ax
	goto ar
as:
	by = 2
	goto at
au:
	bz = az
	goto av
aw:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(dK)
	bB = 1
	s = ad + bB
	w = bA - bB
	goto ax
ay:
	Fn15026(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn15027(m, 8978295, 227, 9201997)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aC = 0
	Fn15028(m, 4, 110, aC, aC)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	P = p
	Q = aC
	goto i
aA:
	Fn15026(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn15027(m, 8978295, 235, 9201997)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	aG = 0
	Fn15028(m, 4, 110, aG, aG)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	P = p
	Q = aG
	goto i
az:
	if I < v {
		goto a1
	}
	bC = v
a2:
	if v < 0 {
		goto a3
	}
	bD = bC
a4:
	b = bD
	goto aB
a1:
	bC = I
	goto a2
a3:
	bD = I
	goto a4
n:
	f = Fn15082(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if f == 0 {
		goto a5
	}
	q = 0
	dT = Fn15089(m, f, ae)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		h = b
		i = g
		j = q
		k = f
		goto c
	}
	dV = Fn15090(m, f, 23547636, 8)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		h = b
		i = g
		j = q
		k = f
		goto c
	}
	dX = Fn15090(m, f, l4, n)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		h = b
		i = g
		j = q
		k = f
		goto c
	}
	if b != 0 {
		goto a6
	}
a7:
	bH = w + (n ^ -1)
	bI = s + bH
	d1 = Fn15092(m, f, bI, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		h = b
		i = g
		j = q
		k = f
		goto c
	}
	if a8 != 0 {
		goto a8
	}
	bJ = ae
a9:
	d3 = Fn16473(m, s, bH, bI, n, bJ)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		h = b
		i = g
		j = q
		k = f
		goto c
	}
	bK = s + (w - (b + n))
	bL = bK - 2
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	d6 = d5 ^ 1
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(d6)
	if b <= 0 {
		goto o
	}
	bM = b & 3
	aD = bK - 1
	if 4 <= uint32(b) {
		goto ba
	}
	bT = aD
	bU = q
bb:
	O = bT
	aE = g + bU
	bV = bM
bc:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	el = ej ^ ek
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(el)
	aF = 1
	bW = bV - aF
	if bW != 0 {
		O = O + aF
		aE = aE + aF
		bV = bW
		goto bc
	}
o:
	if aB != 0 {
		goto bd
	}
be:
	bX = 1
	eo = 188
	*(*uint8)(unsafe.Add(a, uint32(s+w-bX))) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(a9))) = b
	h = b
	i = g
	j = bX
	k = f
	goto c
a5:
	bG = 0
	h = b
	i = g
	j = bG
	k = bG
	goto c
a6:
	dZ = Fn15090(m, f, g, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		h = b
		i = g
		j = q
		k = f
		goto c
	}
	goto a7
a8:
	bJ = a8
	goto a9
ba:
	K = q
bf:
	z = aD + K
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	L = g + K
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	d9 = d7 ^ d8
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(d9)
	bN = 1
	bO = z + bN
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(L+bN))))
	ec = ea ^ eb
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(ec)
	bP = 2
	bQ = z + bP
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(L+bP))))
	ef = ed ^ ee
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(ef)
	bR = 3
	bS = z + bR
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(L+bR))))
	ei = eg ^ eh
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(ei)
	N = K + 4
	if b&2147483644 != N {
		K = N
		goto bf
	}
	if bM == 0 {
		goto o
	}
	bT = aD + N
	bU = N
	goto bb
bd:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	en = em & int32(base.Ui32(int32(255))>>(uint(8-aB)%32))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(en)
	goto be
ad:
	Fn15026(m)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	Fn15027(m, 8984821, 803, 8401104)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b0 = 0
	Fn15028(m, 57, 524292, b0, b0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	c = d
	goto b
u:
	Fn15026(m)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	Fn15027(m, 8984821, 829, 8401104)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b2 = 0
	Fn15028(m, 57, 524292, b2, b2)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	c = b1
	goto b
}
func Fn20077(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, ac, z, ad, ae, af, A, B, C, ag, ah, c, f, ai, D, aj int32
	var ak, al, E, am, n, an, ao, ap, aq, ar, as, at, au, av, aw, F int32
	var ax, G, ay, o, H, g, p, az, I, aA, J, d, K, aB, aC, aD int32
	var aE, L, aF, N, aG, q, aH, aI, O, P, aJ, aK, Q, aL, R, e int32
	var aM, h, aN, aO, aP, aQ, aR, r, S, aS, aT, aU, aV, i, aW, aX int32
	var aY, aZ, a0, T, a1, s, a2, t, U, a3, a4, a5, u, V, W, a6 int32
	var j, a7, a8, a9, ba, bb, X, bc, v, bd, w, Y, be, b, bf, k int32
	var bg, bh, bi, bj, bk, Z, bl, x, bm, y, aa, bn, l, bo int32
	var bp int64
	_, _ = ar, at
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < 0 {
		goto g
	}
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(z)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	ae = ad & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if af == z {
		goto h
	}
i:
	ah = m.G0
	c = ah - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 0 {
		goto c
	}
	if uint32(f) < 3 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if f == 4 {
		goto j
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ai)
	D = *(*int32)(unsafe.Add(a, _consts[50]))
	if D != 0 {
		goto k
	}
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	E = Fn20363(m, l0, al, bp, 0, c+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if E != 0 {
		b = E
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ay == 0 {
		g = G
		goto d
	}
	o = G
p:
	if o&255 != 0 {
		g = o
		goto d
	}
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	g = H
d:
	switch g&255 - 1 {
	case 0:
		b = 101
		goto a
	case 1:
		goto q
	default:
	}
c:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	J = aA + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(J)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	K = *(*int32)(unsafe.Add(a, _consts[50]))
	if K == 0 {
		goto f
	}
	aB = m.T0[K].(func(*base.Module, int32) int32)(m, 412)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		goto f
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aD)
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79580
	*(*int32)(unsafe.Add(a, uint32(c))) = 8646157
	L = 11
	Fn19918(m, L, 9006668, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	b = L
a:
	m.G0 = c + 16
	l = b
e:
	bo = m.G0
	m.G0 = bo + 32
	return l
g:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bf != 0 {
		goto t
	}
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bg != 0 {
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+56))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(k)+26)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+64))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	Z = bj + bk<<1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	x = 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	y = *(*int32)(unsafe.Add(a, uint32(bh+bi&(bl<<(uint(x)%32)|bm))))
	aa = Fn20355(m, l0, int32(uint32((y^base.I32_rotr(y, int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(y, x))
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if aa == 0 {
		goto u
	}
	l = aa
	goto e
h:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	B = A + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(C)+24)))
	if uint32(B&65535) < uint32(ag) {
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(A)
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I != 0 {
		b = I
		goto a
	}
	goto c
k:
	aj = m.T0[D].(func(*base.Module, int32) int32)(m, 410)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		b = 10
		goto a
	}
	goto l
b:
	return 0
m:
	an = *(*int32)(unsafe.Add(a, _consts[51]))
	if an != 0 {
		goto w
	}
x:
	av = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[av].(func(*base.Module, int32))(m, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto n
w:
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = 25704416
	as = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = as - ap
	at = 25704452
	au = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = au - 1
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	o = ax
	goto p
q:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < az {
		b = p
		goto a
	}
	goto c
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if uint32(aG) <= uint32(J&65535) {
		goto z
	}
	if N&255 != 0 {
		goto A
	}
B:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aW != 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+56))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(i)+26)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+64))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	T = aZ + a0<<1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	s = 8
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	t = *(*int32)(unsafe.Add(a, uint32(aX+aY&(a1<<(uint(s)%32)|a2))))
	U = Fn20355(m, l0, int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(t, s))
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if U == 0 {
		goto B
	}
	b = U
	goto a
f:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aE != 0 {
		goto y
	}
	goto r
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	u = *(*int32)(unsafe.Add(a, uint32(a4+a5)+8))
	V = 8
	W = Fn20355(m, l0, int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(u, V))
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if W != 0 {
		b = W
		goto a
	}
E:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a7 != 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+26)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+64))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	X = ba + bb<<1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	v = 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	w = *(*int32)(unsafe.Add(a, uint32(a8+a9&(bc<<(uint(v)%32)|bd))))
	Y = Fn20355(m, l0, int32(uint32((w^base.I32_rotr(w, int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(w, v))
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if Y == 0 {
		goto E
	}
	b = Y
	goto a
z:
	if N&255 == 0 {
		goto D
	}
G:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if q == 0 {
		goto H
	}
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(aI)
	O = 1
	P = q - O
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(P)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aK = aJ & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aK)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0+70+base.I32_extend8_s(q)<<(uint(O)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(Q)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	R = *(*int32)(unsafe.Add(a, uint32(l0+120+base.I32_extend8_s(P)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = R
	e = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aM&32 != 0 {
		goto I
	}
	Fn19977(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	r = aR
	S = aQ
J:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(r)+24)))
	if uint32(aS) <= uint32(S&65535) {
		goto G
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if aT == 0 {
		goto K
	}
	aU = Fn20077(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	b = aU
	goto a
H:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	b = 101
	goto a
I:
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+144))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = aO - 1
	r = R
	S = Q
	goto J
K:
	b = 0
	goto a
A:
	b = 0
	goto a
C:
	b = 0
	goto a
F:
	b = 0
	goto a
t:
	l = 0
	goto e
v:
	l = 0
	goto e
}
func Fn20325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var bU, b, bV, bW, bX, x, bY, bZ, aE, b0, aF, b1, b2, b3, b4, b5 int32
	var b6, b7, y, b8, b9, aG, ca, aH, aI, cb, k, z, cc, aJ, cd, R int32
	var ce, S, c, cf, cg, aK, ch, ci, aL, cj, ck, cl, aM, aN, cm, cn int32
	var o, aO, e, co, aP, aQ, aR, A, cp, cq, T, cr, U, aS, aT, cs int32
	var ct, cu, cv, aU, h, V, aV, aW, B, aX, W, X, C, i, aY, p int32
	var q, cw, aZ, Y, cx, cy, j, cz, Z, cA, cB, cC, a0, cD, cE, cF int32
	var a1, a2, a3, cG, aa, a4, a5, cH, cI, cJ, cK, cL, ab, a6, a7, cM int32
	var cN, a8, a9, cO, cP, cQ, ac, cR, D, ba, bb, ad, E, ae, bc, bd int32
	var be, bf, bg, bh, l, r, n, af, bi, bj, s, cS, cT, f, bk, F int32
	var bl, cU, cV, ag, cW, cX, cY, cZ, ah, G, bm, bn, ai, H, aj, bo int32
	var bp, bq, br, bs, bt, d, c0, c1, bu, I, J, c2, c3, c4, ak, K int32
	var bv, bw, al, L, am, bx, by, bz, bA, bB, bC, c5, c6, bD, bE, N int32
	var an, ao, ap, bF, c7, aq, ar, c8, c9, as, bG, bH, at, au, bI, av int32
	var bJ, aw, bK, ax, O, ay, bL, bM, da, db, az, bN, bO, t, bP, aA int32
	var bQ, dc, dd, aB, aC, bR, bS, de, g, u, df, P, dg, dh, di, v int32
	var Q int32
	var dj, dk, bT, w, dl, aD, dm, dn int64
	bU = m.G0
	b = bU - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l3
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+296))
	if bY != 0 {
		goto n
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+372))
	if aE == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aF = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aF
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+380))
	b2 = base.I32_rem_u_s(aF, b1)
	if b2 != 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+376))
	b4 = m.T0[aE].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b6 + 1
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 == 0 {
		goto p
	}
	y = 0
	if l1 == y {
		Q = y
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b8) <= uint32(l1-1) {
		goto q
	}
	aG = int32(1) << (uint(l1&7) % 32)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = ca + int32(uint32(l1)>>3)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aG&aI != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cc = int32(int64(aG) | int64(aI))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9296995
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+220))
	R = m.T0[cd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, l1, b+144, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	Fn20324(m, l0, 8952599, b+96)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aM = -1
	if R != 3082 {
		v = aM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	v = aM
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bV
	Q = v + 1
f:
	m.G0 = b + 176
	return Q
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bZ + 1
	goto o
a:
	return 0
p:
	v = -1
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	Fn20324(m, l0, 8431751, b+128)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Q = y
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	Fn20324(m, l0, 8432702, b+112)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Q = y
	goto f
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if df&32 != 0 {
		goto t
	}
	Fn19977(m, u)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	v = g
	goto c
u:
	aN = Fn20366(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aN != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9296969
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	e = o + aO
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aP = 8
	aQ = co << (uint(aP) % 32)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	A = aQ | aR
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T == 0 {
		goto w
	}
x:
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = dj + base.I64_extend_i32_u(A)
y:
	if T == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	h = aU
	V = -1
	aV = 1
A:
	aW = A - 1
	B = (cp | cq<<(uint(aP)%32) - 1) & 65535
	aX = aO - T<<2 + o + 12
	if A == 0 {
		goto B
	}
	W = 1
	X = z - 4
	C = aX + aW<<(uint(W)%32)
	i = V
	aY = aR + aQ
	p = aV
	q = W
C:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cw != 0 {
		goto D
	}
	af = i
	bi = q
E:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dn
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bj
	if bi == bj {
		goto F
	}
	s = af
G:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cS <= 0 {
		g = s
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cT != 0 {
		d = h
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if A == bk {
		d = f
		goto h
	}
	F = aW
H:
	bl = aX + F<<1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	ag = cU<<8 | cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cX = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, o+ag)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = 1
	G = cZ + ah
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f+G<<2))) = ag + cX - ah | ag<<16
	bm = int32(uint32(G) >> (uint(ah) % 32))
	if bm == 0 {
		goto i
	}
	ai = G
	aj = bm
	bn = ai
	H = aj
I:
	bo = 2
	bp = f + H<<(uint(bo)%32)
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = f + bn<<(uint(bo)%32)
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(bq) <= uint32(bs) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bs
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	bt = int32(uint32(H) >> 1)
	if bt != 0 {
		ai = H
		aj = bt
		bn = ai
		H = aj
		goto I
	}
i:
	if 0 < F {
		F = F - 1
		goto H
	}
	d = f
h:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bu = c0 | c1<<8
	if bu != 0 {
		goto J
	}
K:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE == 0 {
		goto L
	}
	N = bE
	an = 0
	ao = B
M:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = d + N<<2
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c7
	aq = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	*(*int32)(unsafe.Add(a, uint32(bF))) = -1
	if uint32(N) < 3 {
		t = aq
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(c9) < uint32(c8) {
		goto N
	}
	as = 2
O:
	bG = d + as<<2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(ar) < uint32(bH) {
		t = aq
		goto g
	}
	au = as
	av = bG
	aw = bH
	ax = 1
	at = au
	bI = av
	bJ = aw
	bK = ax
P:
	*(*int32)(unsafe.Add(a, uint32(d+bK<<2))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bI))) = ar
	O = at << 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ay) < uint32(O) {
		t = ay
		goto g
	}
	bL = O | 1
	bM = 2
	da = *(*int32)(unsafe.Add(a, uint32(d+O<<(uint(bM)%32))))
	db = *(*int32)(unsafe.Add(a, uint32(d+bL<<(uint(bM)%32))))
	if uint32(db) < uint32(da) {
		goto Q
	}
	az = O
R:
	bN = d + az<<2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(bO) <= uint32(ar) {
		au = az
		av = bN
		aw = bO
		ax = at
		at = au
		bI = av
		bJ = aw
		bK = ax
		goto P
	}
	t = ay
g:
	bP = ao & 65535
	aA = int32(uint32(ap) >> 16)
	if uint32(bP) < uint32(aA) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn20324(m, l0, 8432818, b+16)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd != 0 {
		g = s
		goto b
	}
	aB = an
	aC = ao
j:
	bR = z + (aC ^ -1 | -65536) + aB
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if bR == bS {
		g = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	Fn20324(m, l0, 8432727, b)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	g = s
	goto b
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cf != l1 {
		goto T
	}
U:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ci)
	aL = Fn20286(m, c)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aL == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn20324(m, l0, 8959030, b+80)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	g = -1
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cg
	if l1 == 1 {
		goto V
	}
	aK = 0
W:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aK)
	goto U
V:
	aK = 100
	goto W
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn20324(m, l0, 8646177, b - -64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	g = -1
	goto b
w:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cr != 0 {
		goto y
	}
	goto x
z:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = 8
	aT = int32(uint32((U^base.I32_rotr(U, int32(16)))&-16711936)>>(uint(aS)%32)) ^ base.I32_rotr(U, aS)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if cs != 0 {
		goto X
	}
Y:
	cu = Fn20325(m, l0, aT, b+168, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	h = 0
	V = cu
	aV = 0
	goto A
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9298499
	Fn20407(m, l0, aT, 5, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto Y
F:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ch)
	g = af
	goto b
B:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dk
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	s = V
	goto G
D:
	aZ = 1
	Y = aY - aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(C+aZ))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	j = cx | cy<<8
	if base.B2i32(uint32(B) < uint32(j))&base.B2i32(uint32(j) <= uint32(X)) == 0 {
		goto Z
	}
	Z = j + o
	cA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[cA].(func(*base.Module, int32, int32, int32))(m, c, Z, b+144)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+162)))
	if uint32(z) < uint32(j+cC) {
		goto aa
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cE != 0 {
		goto ab
	}
	a1 = p
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+160)))
	if uint32(a3) < uint32(a2) {
		goto ad
	}
ae:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cL == 0 {
		goto af
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+162)))
	ac = 1
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	D = cR + ac
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h+D<<2))) = j + cQ - ac | j<<16
	ba = int32(uint32(D) >> (uint(ac) % 32))
	if ba == 0 {
		goto k
	}
	ad = D
	ae = ba
	bb = ad
	E = ae
ag:
	bc = 2
	bd = h + E<<(uint(bc)%32)
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = h + bb<<(uint(bc)%32)
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(be) <= uint32(bg) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bg
	*(*int32)(unsafe.Add(a, uint32(bf))) = be
	bh = int32(uint32(E) >> 1)
	if bh != 0 {
		ad = E
		ae = bh
		bb = ad
		E = ae
		goto ag
	}
k:
	l = i
	r = a1
	n = q
d:
	if 0 < Y {
		C = C - 2
		i = l
		aY = Y
		p = r
		q = n
		goto C
	}
	af = l
	bi = n
	goto E
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn20324(m, l0, 8431344, b+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	l = i
	r = p
	n = 0
	goto d
aa:
	a0 = 0
	Fn20324(m, l0, 8849889, a0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	l = i
	r = p
	n = a0
	goto d
ab:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if p != 0 {
		goto ah
	}
	if w < bT {
		aD = w
		goto l
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn20324(m, l0, 8610839, b+48)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	aD = dl
l:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	a1 = 0
	goto ac
ah:
	if bT < w {
		goto ai
	}
	aD = w
	goto l
ad:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+162)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+cG-4)))
	a4 = 8
	a5 = int32(uint32((aa^base.I32_rotr(aa, int32(16)))&-16711936)>>(uint(a4)%32)) ^ base.I32_rotr(aa, a4)
	cH = base.I32_div_u_s(a2+(z-5)-a3, X)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if cI != 0 {
		goto aj
	}
ak:
	Fn20323(m, l0, 0, a5, cH)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ae
aj:
	Fn20407(m, l0, a5, 3, l1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto ak
af:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	a6 = 8
	a7 = int32(uint32((ab^base.I32_rotr(ab, int32(16)))&-16711936)>>(uint(a6)%32)) ^ base.I32_rotr(ab, a6)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if cM != 0 {
		goto al
	}
am:
	a8 = 0
	dm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	a9 = Fn20325(m, l0, a7, b+168, dm)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if a9 == i {
		l = i
		r = a8
		n = q
		goto d
	}
	Fn20324(m, l0, 8520503, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	l = a9
	r = a8
	n = q
	goto d
al:
	Fn20407(m, l0, a7, 5, l1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto am
J:
	I = bu
an:
	J = I + o
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = 1
	K = c4 + ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d+K<<2))) = I + (c2 | c3<<8) - ak | I<<16
	bv = int32(uint32(K) >> (uint(ak) % 32))
	if bv == 0 {
		goto m
	}
	al = K
	am = bv
	bw = al
	L = am
ao:
	bx = 2
	by = d + L<<(uint(bx)%32)
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = d + bw<<(uint(bx)%32)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(bz) <= uint32(bB) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = bB
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz
	bC = int32(uint32(L) >> 1)
	if bC != 0 {
		al = L
		am = bC
		bw = al
		L = am
		goto ao
	}
m:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bD = c5 | c6<<8
	if bD != 0 {
		I = bD
		goto an
	}
	goto K
L:
	aB = 0
	aC = B
	goto j
N:
	as = 3
	goto O
Q:
	az = bL
	goto R
S:
	bQ = an + (bP ^ -1) + aA
	if t != 0 {
		N = t
		an = bQ
		ao = ap
		goto M
	}
	aB = bQ
	aC = ap
	goto j
t:
	P = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(P)+144))
	*(*int32)(unsafe.Add(a, uint32(P)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(P)+128))
	*(*int32)(unsafe.Add(a, uint32(P)+128)) = dh - 1
	v = g
	goto c
}
func Fn20349(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, g, al, B, C, q, am, an, D, ao, b, E, F, G, H, ap int32
	var aq, d, i, r, I, ar, as, J, j, at, K, au, L, av, c, e int32
	var s, N, t, O, P, h, Q, k, R, u, S, T, v, l, U, V int32
	var W, X, Y, aw, Z, aa, w, x, ax, y, ay, az, ab, ac, aA, n int32
	var ad, aB, o, aC, aD, aE, ae, aF, af, aG, p, aH, aI, aJ, ag, ah int32
	var aK, ai, aL, aj, aM, f int32
	var z, aN, A int64
	ak = m.G0
	g = ak - 32
	m.G0 = g
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if al != 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if B&2 == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if l1 == z {
		goto i
	}
	if l1 <= z {
		goto c
	}
	if B&8 != 0 {
		goto j
	}
	if z+1 != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	q = Fn20077(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	if q == 101 {
		goto c
	}
	if q != 0 {
		f = q
		goto a
	}
	Fn20079(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if aN == l1 {
		f = 0
		goto a
	}
c:
	D = Fn20339(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	switch D {
	case 0:
		goto e
	default:
		f = D
	case 16:
		goto k
	}
a:
	m.G0 = g + 32
	return f
i:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	f = C
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	f = 0
	goto a
d:
	return 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	F = E - 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = F >> (uint(l2^1) % 32)
	i = 0
	r = F
l:
	I = G + d<<1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	J = ap + (ar<<8|as)&H
	if aq != 0 {
		goto m
	}
	c = J
n:
	e = g + 24
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = base.I32_extend8_s(s)
	if 0 <= N {
		goto o
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if 0 <= t {
		goto p
	}
	O = t & 255
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	h = (P&127 | s<<14) & 2080895
	if 0 <= P {
		goto q
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	k = (Q&127 | O<<14) & 2080895
	if 0 <= Q {
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = R | h<<14
	S = base.I32_extend8_s(R)
	if 0 <= S {
		goto s
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	v = T&255 | k<<14
	l = k | h<<7
	if 0 <= T {
		goto t
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	V = U&255 | u<<14
	if 0 <= U {
		goto u
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	X = W&255 | v<<14
	Y = V & 2080895
	if 0 <= W {
		goto v
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Z = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(X<<8&532709120|(aw|Y<<(uint(Z)%32))) | base.I64_extend_i32_u(int32(uint32(S)>>3)&Z|l<<4)<<32
b:
	A = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if A < l1 {
		goto w
	}
	if A <= l1 {
		goto x
	}
	if d <= i {
		goto y
	}
	w = i
	x = d - 1
z:
	d = (w + x) >> 1
	i = w
	r = x
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	f = 0
	goto a
A:
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(aM)
	f = aj
	goto a
f:
	goto A
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E <= n {
		goto B
	}
	ae = G + n<<1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	p = ad + (aF<<(uint(af)%32)|aG)&H
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ag = aH<<16 | aI<<24 | aJ<<(uint(af)%32)
	ah = p + 3
C:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(n)
	ai = Fn20355(m, l0, ag|aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	if ai == 0 {
		goto e
	}
	aj = ai
	goto f
h:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aA == 0 {
		n = ab
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(d)
	aj = 0
	goto f
y:
	ab = i
	ac = 1
	goto h
x:
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(d)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ax == 0 {
		goto D
	}
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	az = ay | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(az)
	f = y
	goto a
m:
	j = J
E:
	at = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= at {
		goto F
	}
	K = j + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(K) < uint32(au) {
		j = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 79120
	*(*int32)(unsafe.Add(a, uint32(g))) = 8646157
	L = 11
	Fn19918(m, L, 9006668, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	f = L
	goto a
F:
	c = j + 1
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(s)
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(t)&255 | base.I64_extend_i32_u(N)&127<<7
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(h | O<<7&16256)
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(k | h<<7)
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(u|k<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(v|u<<7&266354560) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(V&-266354561|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(l)>>11))<<32
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(X&-266354561|Y<<7) | base.I64_extend_i32_u(int32(uint32(l)>>4))<<32
	goto b
w:
	aa = d + 1
	if d < r {
		w = aa
		x = r
		goto z
	}
	ab = aa
	ac = -1
	goto h
D:
	n = d
	goto g
B:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	o = ad + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+10)))
	ag = aC<<16 | aD<<24 | aE<<8
	ah = o + 11
	goto C
}
func Fn20363(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var l, d, f, h, n, o, p, q, b, r, s, t, i, u, j, v int32
	var w, x, g, y, c, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, e int32
	var T, k int64
	_, _ = K, N
	l = m.G0
	d = l - 16
	m.G0 = d
	if l1 != 0 {
		goto e
	}
	R = Fn20349(m, l0, l2, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
b:
	m.G0 = d + 16
	return e
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = int64(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	k = T*40 + 72
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != 0 {
		goto f
	}
	p = Fn19930(m, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
g:
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	s = r + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(s)
	Fn20346(m, base.I32_wrap_i64(l2), l1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 74102
	*(*int32)(unsafe.Add(a, uint32(d))) = 8646157
	j = 11
	Fn19918(m, j, 9006668, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if c == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(z) <= uint32(b) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(A) <= uint32(b) {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(C) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	e = g
	goto b
f:
	n = Fn19943(m, h, k)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto g
	}
a:
	return 0
h:
	e = 7
	goto b
m:
	w = Fn20333(m, l0, b, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
	goto k
i:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if uint32(i) <= uint32(u) {
		goto m
	}
	goto j
c:
	G = *(*int32)(unsafe.Add(a, _consts[51]))
	if G != 0 {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[P].(func(*base.Module, int32))(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = g
	goto b
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if E == 0 {
		goto c
	}
	Fn19923(m, c, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = g
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	e = g
	goto b
n:
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25704416
	L = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = L - I
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = O - 1
	goto o
}
func Fn20743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, bn, c, b, ad, t, D, bo, bp, bq, br, g, ae, u, E, h int32
	var l, bs, i, n, bt, F, af, o, ag, bu, bv, ah, G, ai, p, aj int32
	var ak, H, al, q, I, bw, J, am, an, ao, bx, by, bz, j, k, v int32
	var K, ap, bA, bB, w, L, aq, bC, bD, bE, N, bF, bG, bH, bI, x int32
	var ar, bJ, as, at, d, au, av, O, aw, ax, ay, P, az, bK, bL, aA int32
	var aB, aC, aD, aE, aF, y, bM, bN, Q, R, S, aG, bO, bP, aH, aI int32
	var aJ, aK, aL, aM, bQ, bR, bS, bT, z, r, aN, aO, bU, aP, aQ, aR int32
	var aS, bV, aT, aU, bW, A, bX, bY, aV, bZ, b0, aW, b1, b2, b3, b4 int32
	var b5, b6, b7, aX, aY, aZ, a0, T, a1, b8, a2, a3, U, V, W, X int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, a4, ci, a5, cj, a6, a7, s int32
	var ck, a8, a9, Y, ba, Z, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var bb, B, bc, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, bd, cF, aa int32
	var be, f, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, bf, bg, bh, cX, ab, e, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, bi, ac int32
	var bj, bk, bl, bm int64
	_, _, _, _, _, _, _, _ = cp, cr, cz, cB, cR, cT, c9, db
	C = 0
	bj = 0
	bn = m.G0
	c = bn - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bj
	if l1 == C {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = t * 12
	bk = base.I64_extend_i32_u(D)
	if b != 0 {
		goto C
	}
	bq = Fn19930(m, bk)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	g = bq
D:
	if g == 0 {
		goto k
	}
	if D == 0 {
		goto k
	}
	base.MemoryFill(m, g, int32(0), D)
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	ae = 32767
	if ae <= t {
		goto E
	}
	u = t
F:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(u)
	E = l0 + 40
	if t <= 0 {
		bg = g
		bh = E
		goto l
	}
	h = g
	l = C
G:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if bs != 0 {
		Y = l
		goto m
	}
	i = l1 + 8 + l<<4
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n != 0 {
		goto H
	}
I:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if af&532480 == 0 {
		p = F
		goto n
	}
	o = F
	ag = af
J:
	if ag&524288 != 0 {
		goto K
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bv != 114 {
		p = o
		goto n
	}
	ah = o + 12
L:
	G = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ai&532480 != 0 {
		o = G
		ag = ai
		goto J
	}
	p = G
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aj == 142 {
		goto M
	}
	q = p
	I = aj
N:
	if I != 60 {
		goto O
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	j = bz
c:
	if j == 0 {
		goto f
	}
	k = j
o:
	v = 0
P:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v+k))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[56]))))
	if K == ap {
		goto Q
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[57]))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[57]))))
	if bA == bB {
		goto p
	}
	w = 0
R:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w+k))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[58]))))
	if L == aq {
		goto S
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[57]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[57]))))
	if bC != bD {
		goto T
	}
U:
	w = w + 1
	goto R
g:
	m.G0 = ac + 48
	return
h:
	if e == 0 {
		goto d
	}
	if b == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(cY) <= uint32(e) {
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(cZ) <= uint32(e) {
		goto V
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(e) < uint32(c1) {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
d:
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(l3))) = bi
	ac = ab
	goto g
l:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	cX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cX == 0 {
		ac = c
		goto g
	}
	ab = c
	e = bg
	goto h
B:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ad)
	bg = C
	bh = l0 + 40
	goto l
C:
	bo = Fn19943(m, b, bk)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		g = bo
		goto D
	}
a:
	return
E:
	u = ae
	goto F
m:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Z != 0 {
		goto W
	}
X:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bb
	if ba != 0 {
		goto Y
	}
Z:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if cF == bd {
		ac = c
		goto g
	}
	if Y == 0 {
		ab = c
		e = g
		goto h
	}
	aa = g
	be = Y
aa:
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	if f == 0 {
		goto e
	}
	if b == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(cG) <= uint32(f) {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(cH) <= uint32(f) {
		goto ab
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(f) < uint32(cJ) {
		goto t
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
e:
	bf = be - 1
	if bf != 0 {
		aa = aa + 12
		be = bf
		goto aa
	}
	ab = c
	e = g
	goto h
ac:
	Y = u
	goto m
i:
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(V)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if b9&1 != 0 {
		goto ad
	}
ae:
	if X != 0 {
		goto b
	}
	cc = Fn20167(m, c+24, W, i)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != i {
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ce != 0 {
		goto b
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cf != 0 {
		goto b
	}
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(cg)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < ch {
		goto af
	}
ag:
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(a4)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ci + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if a5 == a4 {
		goto b
	}
	Fn19984(m, a5, 8397351, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 7
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+168))
	if a7 == 0 {
		goto b
	}
	s = a7
ah:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	ck = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = ck + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+168))
	if a8 != 0 {
		s = a8
		goto ah
	}
b:
	a9 = l + 1
	if a9 != u {
		h = h + 12
		l = a9
		goto G
	}
	goto ac
j:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	V = U
	W = U
	X = 1
	goto i
u:
	d = at
ai:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au == 0 {
		goto aj
	}
	av = au
	O = d + 1
	aw = 0
ak:
	ax = (aw + av&223) * -1640531535
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ay != 0 {
		av = ay
		O = O + 1
		aw = ax
		goto ak
	}
	P = ax
al:
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if az != 0 {
		goto am
	}
	aB = c + 24 | 4
	aC = c + 32
an:
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aD != 0 {
		goto ao
	}
	aL = *(*int32)(unsafe.Add(a, _consts[59]))
	if aL == 0 {
		goto v
	}
	aM = aL
ap:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+9)))
	if bQ&128 != 0 {
		goto aq
	}
ar:
	bT = Fn28022(m, d)
	a = m.M
	z = bT & 1073741823
	switch z {
	case 0:
		aS = z
		goto as
	case 1:
		goto at
	default:
	}
	r = z - 1
au:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r+d))))
	if uint32((aN-58)&255) <= 245 {
		aP = r
		aQ = aN
		goto av
	}
	aO = 1
	if 2 < r+aO {
		r = r - aO
		goto au
	}
at:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = 0
	aQ = bU
av:
	if aQ&255 == 58 {
		goto aw
	}
	aR = z
ax:
	aS = aR
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aT = bV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	aU = Fn20114(m, b, 8430671, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+296))
	if bX != 0 {
		goto ay
	}
az:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+372))
	if aV == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bZ == 9 {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aW = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aW
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+380))
	if uint32(aW) < uint32(b1) {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+376))
	b3 = m.T0[aV].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b5 + 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
w:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 4 <= uint32(b6) {
		goto aA
	}
aB:
	if aU == 0 {
		goto j
	}
	d = aU
	goto ai
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l + 1
	ar = Fn20114(m, b, 8951049, c+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = as
	if ar == as {
		goto j
	}
	at = ar
	goto u
H:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bt&3 == 0 {
		k = n
		goto o
	}
	goto I
K:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ah = bu + 8
	goto L
M:
	ak = p
aC:
	H = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if al == 142 {
		ak = H
		goto aC
	}
	q = H
	I = al
	goto N
O:
	if I != 168 {
		j = n
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	if bw&3 != 0 {
		j = n
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if J == 0 {
		j = n
		goto c
	}
	am = int32(*(*int16)(unsafe.Add(a, uint32(q)+32)))
	if 0 <= am {
		ao = am
		goto y
	}
	an = int32(*(*int16)(unsafe.Add(a, uint32(J)+32)))
	if 0 <= an {
		ao = an
		goto y
	}
	k = 8890828
	goto o
y:
	bx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx+ao*12)))
	j = by
	goto c
p:
	v = v + 1
	goto P
Q:
	if K == 0 {
		goto f
	}
	goto p
T:
	bE = Fn28022(m, k)
	a = m.M
	N = bE + 1
	bl = base.I64_extend_i32_u(N)
	if b != 0 {
		goto aD
	}
	bH = Fn19930(m, bl)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	x = bH
aE:
	if x == 0 {
		goto aF
	}
	if N != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	at = x
	goto u
S:
	if L != 0 {
		goto U
	}
	goto f
aD:
	bF = Fn19943(m, b, bl)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	x = bF
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto j
aG:
	base.MemoryCopy(m, x, k, N)
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aX == 0 {
		goto aJ
	}
	aZ = 0
	a0 = aX
	T = d + 1
	a1 = aZ
aK:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a0&255)+uint32(_consts[57]))))
	a2 = b8 + a1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a3 != 0 {
		a0 = a3
		T = T + 1
		a1 = a2
		goto aK
	}
	V = a2
	W = d
	X = aZ
	goto i
aj:
	P = 0
	goto al
am:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = base.I32_rem_u_s(P, bK)
	aA = az + bL<<3
	aB = aA
	aC = aA + 4
	goto an
v:
	goto aI
ao:
	aE = aC
	aF = aD
aL:
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if P != bM {
		goto z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Q = bN
	R = d
aM:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == aG {
		goto aN
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[57]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[57]))))
	if bO != bP {
		goto z
	}
aO:
	aH = 1
	Q = Q + aH
	R = R + aH
	goto aM
A:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK != 0 {
		aM = aK
		goto ap
	}
	goto v
aP:
	aJ = 25704900
	goto A
z:
	aI = aF - 1
	if aI != 0 {
		aE = y
		aF = aI
		goto aL
	}
	goto aP
aN:
	if S != 0 {
		goto aO
	}
	aJ = y
	goto A
aq:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	bS = bR | 1024
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(bS)
	goto ar
aw:
	aR = aP
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bY + 1
	goto az
aA:
	Fn19950(m, 4, c+44)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto aB
aJ:
	aY = 0
	V = aY
	W = d
	X = aY
	goto i
ad:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	cb = ca | 1024
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(cb)
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto ag
W:
	cl = *(*int32)(unsafe.Add(a, _consts[51]))
	if cl != 0 {
		goto aQ
	}
aR:
	ct = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[ct].(func(*base.Module, int32))(m, Z)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto X
aQ:
	cm = *(*int32)(unsafe.Add(a, _consts[53]))
	cn = m.T0[cm].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 25704416
	cq = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = cq - cn
	cr = 25704452
	cs = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = cs - 1
	goto aR
Y:
	B = ba
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	cv = *(*int32)(unsafe.Add(a, _consts[51]))
	if cv != 0 {
		goto aT
	}
aU:
	cD = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[cD].(func(*base.Module, int32))(m, B)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bc != 0 {
		B = bc
		goto aS
	}
	goto Z
aT:
	cw = *(*int32)(unsafe.Add(a, _consts[53]))
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = 25704416
	cA = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = cA - cx
	cB = 25704452
	cC = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = cC - 1
	goto aU
s:
	cN = *(*int32)(unsafe.Add(a, _consts[51]))
	if cN != 0 {
		goto aV
	}
aW:
	cV = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[cV].(func(*base.Module, int32))(m, f)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto e
t:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if cL == 0 {
		goto s
	}
	Fn19923(m, b, f)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto e
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	goto e
aV:
	cO = *(*int32)(unsafe.Add(a, _consts[53]))
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = 25704416
	cS = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = cS - cP
	cT = 25704452
	cU = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = cU - 1
	goto aW
q:
	c5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if c5 != 0 {
		goto aX
	}
aY:
	dd = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[dd].(func(*base.Module, int32))(m, e)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto d
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if c3 == 0 {
		goto q
	}
	Fn19923(m, b, e)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto d
V:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	goto d
aX:
	c6 = *(*int32)(unsafe.Add(a, _consts[53]))
	c7 = m.T0[c6].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = 25704416
	da = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = da - c7
	db = 25704452
	dc = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = dc - 1
	goto aY
}
func Fn21084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h8, h9, eL, ia, ib, R, ic, ce, eM, bd, eN, cf, b, T, id, ie int32
	var ig, ay, az, cg, be, ih, ch, ci, ii, ij, eO, eP, U, cj, bf, eQ int32
	var ik, eR, eS, il, im, in, eT, bg, eU, eV, ck, cl, eW, io, cm, eX int32
	var cn, C, ip, iq, ir, is, it, iu, iv, iw, eY, co, eZ, c, V, ix int32
	var iy, iz, aA, aB, cp, bh, iA, cq, cr, iB, iC, e0, e1, W, cs, bi int32
	var e2, iD, e3, e4, iE, iF, iG, e5, bj, e6, e7, ct, cu, e8, iH, cv int32
	var e9, cw, D, iI, iJ, iK, iL, iM, iN, iO, iP, fa, cx, fb, d, fc int32
	var iQ, iR, iS, aC, aD, cy, bk, iT, cz, cA, iU, iV, fd, fe, X, cB int32
	var bl, ff, iW, fg, fh, iX, iY, iZ, fi, bm, fj, fk, cC, cD, fl, i0 int32
	var cE, fm, cF, E, i1, i2, i3, i4, i5, i6, i7, i8, fn, cG, cH, cI int32
	var fo, i9, aE, Y, bn, cJ, aF, Z, cK, fp, ja, jb, fq, jc, fr, cL int32
	var e, jd, je, jf, aG, aH, cM, bo, jg, cN, cO, jh, ji, fs, ft, aa int32
	var cP, bp, fu, jj, fv, fw, jk, jl, jm, fx, bq, fy, fz, cQ, cR, fA int32
	var jn, cS, fB, cT, F, jo, jp, jq, jr, js, jt, ju, jv, fC, cU, fD int32
	var cV, br, ab, bs, ac, fE, jw, jx, fF, jy, fG, cW, f, jz, jA, jB int32
	var aI, aJ, cX, bt, jC, cY, cZ, jD, jE, fH, fI, ad, c0, bu, fJ, jF int32
	var fK, fL, jG, jH, jI, fM, bv, fN, fO, c1, c2, fP, jJ, c3, fQ, c4 int32
	var G, jK, jL, jM, jN, jO, jP, jQ, jR, fR, c5, c6, c7, c8, jS, aK int32
	var ae, bw, c9, jT, H, af, da, fS, jU, jV, fT, jW, fU, db, g, jX int32
	var jY, jZ, aL, aM, dc, bx, j0, dd, de, j1, j2, fV, fW, ag, df, by int32
	var fX, j3, fY, fZ, j4, j5, j6, f0, bz, f1, f2, dg, dh, f3, j7, di int32
	var f4, dj, I, j8, j9, ka, kb, kc, kd, ke, kf, f5, dk, f6, bA, bB int32
	var ah, bC, ai, f7, kg, kh, f8, ki, f9, dl, h, kj, kk, kl, aN, aO int32
	var dm, bD, km, dn, do, kn, ko, ga, gb, aj, dp, bE, gc, kp, gd, ge int32
	var kq, kr, ks, gf, bF, gg, gh, dq, dr, gi, kt, ds, gj, dt, J, ku int32
	var kv, kw, kx, ky, kz, kA, kB, gk, du, gl, dv, bG, ak, bH, al, gm int32
	var kC, kD, gn, kE, gp, dw, i, kF, kG, kH, aP, aQ, dx, bI, kI, dy int32
	var dz, kJ, kK, gq, gr, am, dA, bJ, gs, kL, gt, gu, kM, kN, kO, gv int32
	var bK, gw, gx, dB, dC, gy, kP, dD, gz, dE, K, kQ, kR, kS, kT, kU int32
	var kV, kW, kX, gA, dF, an, S, aR, dG, gB, kY, kZ, gC, k0, gD, dH int32
	var j, gE, k1, k2, k3, aS, aT, dI, bL, k4, dJ, dK, k5, k6, gF, gG int32
	var ao, dL, bM, gH, k7, gI, gJ, k8, k9, la, gK, bN, gL, gM, dM, dN int32
	var gN, lb, dO, gO, dP, L, lc, ld, le, lf, lg, lh, li, lj, gP, dQ int32
	var gQ, bO, bP, ap, bQ, gR, lk, ll, gS, lm, gT, dR, k, gU, ln, lo int32
	var lp, aU, aV, dS, bR, lq, dT, dU, lr, ls, gV, gW, aq, dV, bS, gX int32
	var lt, gY, gZ, lu, lv, lw, g0, bT, g1, g2, dW, dX, g3, lx, dY, g4 int32
	var dZ, N, ly, lz, lA, lB, lC, lD, lE, lF, g5, d0, g6, bU, bV, ar int32
	var bW, as, g7, lG, lH, g8, lI, g9, d1, l, lJ, lK, lL, aW, aX, d2 int32
	var bX, lM, d3, d4, lN, lO, ha, hb, at, d5, bY, hc, lP, hd, he, lQ int32
	var lR, lS, hf, bZ, hg, hh, d6, d7, hi, lT, d8, hj, d9, O, lU, lV int32
	var lW, lX, lY, lZ, l2, l3, hk, ea, hl, b0, b1, au, b2, hm, l4, l5 int32
	var hn, l6, ho, eb, n, hp, l7, l8, l9, aY, aZ, ec, b3, ma, ed, ee int32
	var mb, mc, hq, hr, av, ef, b4, hs, md, ht, hu, me, mf, mg, hv, b5 int32
	var hw, hx, eg, eh, hy, mh, ei, hz, ej, P, mi, mj, mk, ml, mm, mn int32
	var mo, mp, hA, ek, hB, el, b6, aw, b7, hC, mq, mr, hD, ms, hE, em int32
	var o, hF, mt, mu, mv, a0, a1, en, b8, mw, eo, ep, mx, my, hG, hH int32
	var ax, eq, b9, hI, mz, hJ, hK, mA, mB, mC, hL, ca, hM, hN, er, es int32
	var hO, mD, et, hP, eu, Q, mE, mF, mG, mH, mI, mJ, mK, mL, hQ, ev int32
	var cb, cc, cd, hR, mM, ew, hS, ex, hT, mN, hU, a2, mO, mP, mQ, mR int32
	var mS, mT, mU, mV, mW, mX, mY int32
	var mZ, u, ey, hV, v, ez, hW, p, eA, hX, a3, w, eB, hY, a4, x int64
	var eC, hZ, a5, y, eD, h0, a6, z, eE, h1, a7, A, eF, h2, m0, q int64
	var a8, eG, h3, r, a9, eH, h4, ba, B, eI, h5, s, bb, eJ, h6, t int64
	var bc, eK, h7 int64
	_, _ = mT, mV
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h8 != 0 {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eL = *(*int32)(unsafe.Add(a, uint32(h9)+116))
	ia = Fn19928(m)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ia == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	ce = 0
	cH = ce
	cI = ce
	fo = ce
C:
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if 0 < i9 {
		goto D
	}
	hU = cH
	a2 = cI
E:
	Fn21122(m, l0, 10, a2, hU)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	mP = *(*int32)(unsafe.Add(a, _consts[51]))
	if mP != 0 {
		goto F
	}
G:
	mX = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[mX].(func(*base.Module, int32))(m, a2)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
b:
	return
H:
	eM = 0
	if eM < eL {
		goto I
	}
	bd = eM
J:
	eN = 8
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(uint32((bd^base.I32_rotr(bd, int32(16)))&-16711936)>>(uint(eN)%32)) ^ base.I32_rotr(bd, eN)
	mZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if mZ == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16777471
	cf = 8
L:
	b = cf + R
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(T) <= 127 {
		goto M
	}
	if uint32(T) <= 16383 {
		goto N
	}
	u = base.I64_extend_i32_s(T)
	if uint64(u) <= 72057594037927935 {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	cn = base.I32_wrap_i64(u)
	C = 128
	ip = int32(uint32(cn)>>8) | C
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ip)
	iq = int32(uint32(cn)>>15) | C
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(iq)
	ir = int32(uint32(cn)>>22) | C
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ir)
	is = base.I32_wrap_i64(int64(uint64(u)>>29)) | C
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(is)
	it = base.I32_wrap_i64(int64(uint64(u)>>36)) | C
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(it)
	iu = base.I32_wrap_i64(int64(uint64(u)>>43)) | C
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(iu)
	iv = base.I32_wrap_i64(int64(uint64(u)>>50)) | C
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(iv)
	iw = base.I32_wrap_i64(int64(uint64(u)>>57)) | C
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(iw)
	eY = 9
P:
	co = eY
c:
	eZ = co + cf
	c = R + eZ
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(V) <= 127 {
		goto Q
	}
	if uint32(V) <= 16383 {
		goto R
	}
	v = base.I64_extend_i32_s(V)
	if uint64(v) <= 72057594037927935 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	cw = base.I32_wrap_i64(v)
	D = 128
	iI = int32(uint32(cw)>>8) | D
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(iI)
	iJ = int32(uint32(cw)>>15) | D
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(iJ)
	iK = int32(uint32(cw)>>22) | D
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(iK)
	iL = base.I32_wrap_i64(int64(uint64(v)>>29)) | D
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(iL)
	iM = base.I32_wrap_i64(int64(uint64(v)>>36)) | D
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(iM)
	iN = base.I32_wrap_i64(int64(uint64(v)>>43)) | D
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(iN)
	iO = base.I32_wrap_i64(int64(uint64(v)>>50)) | D
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(iO)
	iP = base.I32_wrap_i64(int64(uint64(v)>>57)) | D
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(iP)
	fa = 9
T:
	cx = fa
d:
	fb = cx + eZ
	d = R + fb
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(p) <= 127 {
		goto U
	}
	if uint64(p) <= 16383 {
		goto V
	}
	if uint64(p) <= 72057594037927935 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	cF = base.I32_wrap_i64(p)
	E = 128
	i1 = int32(uint32(cF)>>8) | E
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(i1)
	i2 = int32(uint32(cF)>>15) | E
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(i2)
	i3 = int32(uint32(cF)>>22) | E
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(i3)
	i4 = base.I32_wrap_i64(int64(uint64(p)>>29)) | E
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(i4)
	i5 = base.I32_wrap_i64(int64(uint64(p)>>36)) | E
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(i5)
	i6 = base.I32_wrap_i64(int64(uint64(p)>>43)) | E
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(i6)
	i7 = base.I32_wrap_i64(int64(uint64(p)>>50)) | E
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(i7)
	i8 = base.I32_wrap_i64(int64(uint64(p)>>57)) | E
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i8)
	fn = 9
X:
	cG = fn
e:
	cH = cG + fb
	cI = R
	fo = 64
	goto C
a:
	return
A:
	R = Fn19932(m, 0, 64)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if R != 0 {
		goto H
	}
	goto B
I:
	bd = eL
	goto J
K:
	cf = 4
	goto L
M:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	co = 1
	goto c
N:
	id = T & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(id)
	ie = int32(uint32(T)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ie)
	co = 2
	goto c
O:
	ig = m.G0
	ay = ig - 16
	ey = u
	az = 1
	cg = ay + 3
	be = 0
Y:
	ih = base.I32_wrap_i64(ey) | 128
	*(*uint8)(unsafe.Add(a, uint32(be+(ay+6)))) = uint8(ih)
	ch = 1
	ci = be + ch
	hV = int64(uint64(ey) >> 7)
	if hV != 0 {
		ey = hV
		az = az + ch
		cg = cg + ch
		be = ci
		goto Y
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+6)))
	ij = ii & 127
	*(*uint8)(unsafe.Add(a, uint32(ay)+6)) = uint8(ij)
	eO = az & 3
	eP = 0
	if 4 <= uint32(az) {
		goto Z
	}
	eU = be
	eV = eP
aa:
	ck = b + eV
	cl = ay + 6 + eU
	eW = eO
ab:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(io)
	cm = 1
	eX = eW - cm
	if eX != 0 {
		ck = ck + cm
		cl = cl - cm
		eW = eX
		goto ab
	}
ac:
	eY = ci
	goto P
Z:
	U = cg
	cj = eP
ad:
	bf = b + cj
	eQ = 3
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(U+eQ))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(ik)
	eR = 1
	eS = 2
	il = int32(*(*uint8)(unsafe.Add(a, uint32(U+eS))))
	*(*uint8)(unsafe.Add(a, uint32(bf+eR))) = uint8(il)
	im = int32(*(*uint8)(unsafe.Add(a, uint32(U+eR))))
	*(*uint8)(unsafe.Add(a, uint32(bf+eS))) = uint8(im)
	in = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(bf+eQ))) = uint8(in)
	eT = 4
	bg = cj + eT
	if az&-4 != bg {
		U = U - eT
		cj = bg
		goto ad
	}
	if eO == 0 {
		goto ac
	}
	eU = bg ^ -1 + ci
	eV = bg
	goto aa
Q:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	cx = 1
	goto d
R:
	ix = V & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ix)
	iy = int32(uint32(V)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(iy)
	cx = 2
	goto d
S:
	iz = m.G0
	aA = iz - 16
	ez = v
	aB = 1
	cp = aA + 3
	bh = 0
ae:
	iA = base.I32_wrap_i64(ez) | 128
	*(*uint8)(unsafe.Add(a, uint32(bh+(aA+6)))) = uint8(iA)
	cq = 1
	cr = bh + cq
	hW = int64(uint64(ez) >> 7)
	if hW != 0 {
		ez = hW
		aB = aB + cq
		cp = cp + cq
		bh = cr
		goto ae
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+6)))
	iC = iB & 127
	*(*uint8)(unsafe.Add(a, uint32(aA)+6)) = uint8(iC)
	e0 = aB & 3
	e1 = 0
	if 4 <= uint32(aB) {
		goto af
	}
	e6 = bh
	e7 = e1
ag:
	ct = c + e7
	cu = aA + 6 + e6
	e8 = e0
ah:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(iH)
	cv = 1
	e9 = e8 - cv
	if e9 != 0 {
		ct = ct + cv
		cu = cu - cv
		e8 = e9
		goto ah
	}
ai:
	fa = cr
	goto T
af:
	W = cp
	cs = e1
aj:
	bi = c + cs
	e2 = 3
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(W+e2))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(iD)
	e3 = 1
	e4 = 2
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(W+e4))))
	*(*uint8)(unsafe.Add(a, uint32(bi+e3))) = uint8(iE)
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(W+e3))))
	*(*uint8)(unsafe.Add(a, uint32(bi+e4))) = uint8(iF)
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(bi+e2))) = uint8(iG)
	e5 = 4
	bj = cs + e5
	if aB&-4 != bj {
		W = W - e5
		cs = bj
		goto aj
	}
	if e0 == 0 {
		goto ai
	}
	e6 = bj ^ -1 + cr
	e7 = bj
	goto ag
U:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
	cG = 1
	goto e
V:
	fc = base.I32_wrap_i64(p)
	iQ = fc & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iQ)
	iR = int32(uint32(fc)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iR)
	cG = 2
	goto e
W:
	iS = m.G0
	aC = iS - 16
	eA = p
	aD = 1
	cy = aC + 3
	bk = 0
ak:
	iT = base.I32_wrap_i64(eA) | 128
	*(*uint8)(unsafe.Add(a, uint32(bk+(aC+6)))) = uint8(iT)
	cz = 1
	cA = bk + cz
	hX = int64(uint64(eA) >> 7)
	if hX != 0 {
		eA = hX
		aD = aD + cz
		cy = cy + cz
		bk = cA
		goto ak
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+6)))
	iV = iU & 127
	*(*uint8)(unsafe.Add(a, uint32(aC)+6)) = uint8(iV)
	fd = aD & 3
	fe = 0
	if 4 <= uint32(aD) {
		goto al
	}
	fj = bk
	fk = fe
am:
	cC = d + fk
	cD = aC + 6 + fj
	fl = fd
an:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(i0)
	cE = 1
	fm = fl - cE
	if fm != 0 {
		cC = cC + cE
		cD = cD - cE
		fl = fm
		goto an
	}
ao:
	fn = cA
	goto X
al:
	X = cy
	cB = fe
ap:
	bl = d + cB
	ff = 3
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(X+ff))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(iW)
	fg = 1
	fh = 2
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(X+fh))))
	*(*uint8)(unsafe.Add(a, uint32(bl+fg))) = uint8(iX)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(X+fg))))
	*(*uint8)(unsafe.Add(a, uint32(bl+fh))) = uint8(iY)
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(bl+ff))) = uint8(iZ)
	fi = 4
	bm = cB + fi
	if aD&-4 != bm {
		X = X - fi
		cB = bm
		goto ap
	}
	if fd == 0 {
		goto ao
	}
	fj = bm ^ -1 + cA
	fk = bm
	goto am
D:
	aE = cH
	Y = fo
	bn = cI
	cJ = 0
aq:
	aF = l1 + 32 + cJ*12
	Z = *(*int32)(unsafe.Add(a, uint32(aF)))
	cK = aE + 9
	if uint32(Y) < uint32(cK) {
		goto ar
	}
	fr = Y
	cL = bn
as:
	e = aE + cL
	if uint32(Z) <= 127 {
		goto at
	}
	if uint32(Z) <= 16383 {
		goto au
	}
	w = base.I64_extend_i32_s(Z)
	if uint64(w) <= 72057594037927935 {
		goto av
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(w)
	cT = base.I32_wrap_i64(w)
	F = 128
	jo = int32(uint32(cT)>>8) | F
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(jo)
	jp = int32(uint32(cT)>>15) | F
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(jp)
	jq = int32(uint32(cT)>>22) | F
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(jq)
	jr = base.I32_wrap_i64(int64(uint64(w)>>29)) | F
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(jr)
	js = base.I32_wrap_i64(int64(uint64(w)>>36)) | F
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(js)
	jt = base.I32_wrap_i64(int64(uint64(w)>>43)) | F
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(jt)
	ju = base.I32_wrap_i64(int64(uint64(w)>>50)) | F
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ju)
	jv = base.I32_wrap_i64(int64(uint64(w)>>57)) | F
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(jv)
	fC = 9
aw:
	cU = fC
f:
	fD = cU + aE
	cV = fD + 9
	br = fD
	ab = fr
	bs = cL
ax:
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if uint32(ab) < uint32(cV) {
		goto ay
	}
	fG = ab
	cW = bs
az:
	f = br + cW
	if uint32(ac) <= 127 {
		goto aA
	}
	if uint32(ac) <= 16383 {
		goto aB
	}
	x = base.I64_extend_i32_s(ac)
	if uint64(x) <= 72057594037927935 {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(x)
	c4 = base.I32_wrap_i64(x)
	G = 128
	jK = int32(uint32(c4)>>8) | G
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(jK)
	jL = int32(uint32(c4)>>15) | G
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(jL)
	jM = int32(uint32(c4)>>22) | G
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(jM)
	jN = base.I32_wrap_i64(int64(uint64(x)>>29)) | G
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(jN)
	jO = base.I32_wrap_i64(int64(uint64(x)>>36)) | G
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(jO)
	jP = base.I32_wrap_i64(int64(uint64(x)>>43)) | G
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(jP)
	jQ = base.I32_wrap_i64(int64(uint64(x)>>50)) | G
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(jQ)
	jR = base.I32_wrap_i64(int64(uint64(x)>>57)) | G
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(jR)
	fR = 9
aD:
	c5 = fR
g:
	c6 = c5 + br
	c7 = fG
	c8 = cW
aE:
	jS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if 0 < jS {
		goto aF
	}
	ew = c6
	hS = c7
	ex = c8
aG:
	hT = cJ + 1
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if hT < mN {
		aE = ew
		Y = hS
		bn = ex
		cJ = hT
		goto aq
	}
	hU = ew
	a2 = ex
	goto E
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	cV = cK
	br = aE
	ab = Y
	bs = bn
	goto ax
ar:
	if Y != 0 {
		goto aH
	}
	fp = 64
aI:
	a3 = base.I64_extend_i32_s(fp)
aJ:
	if uint64(a3) < uint64(base.I64_extend_i32_u(cK)) {
		a3 = a3 << 1
		goto aJ
	}
	ja = Fn19928(m)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja != 0 {
		goto h
	}
	fq = Fn19932(m, bn, a3)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if fq == 0 {
		goto h
	}
	fr = base.I32_wrap_i64(a3)
	cL = fq
	goto as
aH:
	fp = Y
	goto aI
at:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Z)
	cU = 1
	goto f
au:
	jd = Z & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(jd)
	je = int32(uint32(Z)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(je)
	cU = 2
	goto f
av:
	jf = m.G0
	aG = jf - 16
	eB = w
	aH = 1
	cM = aG + 3
	bo = 0
aK:
	jg = base.I32_wrap_i64(eB) | 128
	*(*uint8)(unsafe.Add(a, uint32(bo+(aG+6)))) = uint8(jg)
	cN = 1
	cO = bo + cN
	hY = int64(uint64(eB) >> 7)
	if hY != 0 {
		eB = hY
		aH = aH + cN
		cM = cM + cN
		bo = cO
		goto aK
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	ji = jh & 127
	*(*uint8)(unsafe.Add(a, uint32(aG)+6)) = uint8(ji)
	fs = aH & 3
	ft = 0
	if 4 <= uint32(aH) {
		goto aL
	}
	fy = bo
	fz = ft
aM:
	cQ = e + fz
	cR = aG + 6 + fy
	fA = fs
aN:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(jn)
	cS = 1
	fB = fA - cS
	if fB != 0 {
		cQ = cQ + cS
		cR = cR - cS
		fA = fB
		goto aN
	}
aO:
	fC = cO
	goto aw
aL:
	aa = cM
	cP = ft
aP:
	bp = e + cP
	fu = 3
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(aa+fu))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(jj)
	fv = 1
	fw = 2
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(aa+fw))))
	*(*uint8)(unsafe.Add(a, uint32(bp+fv))) = uint8(jk)
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aa+fv))))
	*(*uint8)(unsafe.Add(a, uint32(bp+fw))) = uint8(jl)
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(bp+fu))) = uint8(jm)
	fx = 4
	bq = cP + fx
	if aH&-4 != bq {
		aa = aa - fx
		cP = bq
		goto aP
	}
	if fs == 0 {
		goto aO
	}
	fy = bq ^ -1 + cO
	fz = bq
	goto aM
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	c6 = br
	c7 = ab
	c8 = bs
	goto aE
ay:
	if ab != 0 {
		goto aQ
	}
	fE = 64
aR:
	a4 = base.I64_extend_i32_s(fE)
aS:
	if uint64(a4) < uint64(base.I64_extend_i32_u(cV)) {
		a4 = a4 << 1
		goto aS
	}
	jw = Fn19928(m)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if jw != 0 {
		goto i
	}
	fF = Fn19932(m, bs, a4)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if fF == 0 {
		goto i
	}
	fG = base.I32_wrap_i64(a4)
	cW = fF
	goto az
aQ:
	fE = ab
	goto aR
aA:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ac)
	c5 = 1
	goto g
aB:
	jz = ac & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(jz)
	jA = int32(uint32(ac)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(jA)
	c5 = 2
	goto g
aC:
	jB = m.G0
	aI = jB - 16
	eC = x
	aJ = 1
	cX = aI + 3
	bt = 0
aT:
	jC = base.I32_wrap_i64(eC) | 128
	*(*uint8)(unsafe.Add(a, uint32(bt+(aI+6)))) = uint8(jC)
	cY = 1
	cZ = bt + cY
	hZ = int64(uint64(eC) >> 7)
	if hZ != 0 {
		eC = hZ
		aJ = aJ + cY
		cX = cX + cY
		bt = cZ
		goto aT
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+6)))
	jE = jD & 127
	*(*uint8)(unsafe.Add(a, uint32(aI)+6)) = uint8(jE)
	fH = aJ & 3
	fI = 0
	if 4 <= uint32(aJ) {
		goto aU
	}
	fN = bt
	fO = fI
aV:
	c1 = f + fO
	c2 = aI + 6 + fN
	fP = fH
aW:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(jJ)
	c3 = 1
	fQ = fP - c3
	if fQ != 0 {
		c1 = c1 + c3
		c2 = c2 - c3
		fP = fQ
		goto aW
	}
aX:
	fR = cZ
	goto aD
aU:
	ad = cX
	c0 = fI
aY:
	bu = f + c0
	fJ = 3
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ad+fJ))))
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(jF)
	fK = 1
	fL = 2
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ad+fL))))
	*(*uint8)(unsafe.Add(a, uint32(bu+fK))) = uint8(jG)
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ad+fK))))
	*(*uint8)(unsafe.Add(a, uint32(bu+fL))) = uint8(jH)
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(bu+fJ))) = uint8(jI)
	fM = 4
	bv = c0 + fM
	if aJ&-4 != bv {
		ad = ad - fM
		c0 = bv
		goto aY
	}
	if fH == 0 {
		goto aX
	}
	fN = bv ^ -1 + cZ
	fO = bv
	goto aV
aF:
	aK = c6
	ae = c7
	bw = c8
	c9 = 0
aZ:
	jT = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	H = jT + c9*56
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	da = aK + 9
	if uint32(ae) < uint32(da) {
		goto a0
	}
	fU = ae
	db = bw
a1:
	g = aK + db
	if uint32(af) <= 127 {
		goto a2
	}
	if uint32(af) <= 16383 {
		goto a3
	}
	y = base.I64_extend_i32_s(af)
	if uint64(y) <= 72057594037927935 {
		goto a4
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(y)
	dj = base.I32_wrap_i64(y)
	I = 128
	j8 = int32(uint32(dj)>>8) | I
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(j8)
	j9 = int32(uint32(dj)>>15) | I
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(j9)
	ka = int32(uint32(dj)>>22) | I
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(ka)
	kb = base.I32_wrap_i64(int64(uint64(y)>>29)) | I
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(kb)
	kc = base.I32_wrap_i64(int64(uint64(y)>>36)) | I
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(kc)
	kd = base.I32_wrap_i64(int64(uint64(y)>>43)) | I
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(kd)
	ke = base.I32_wrap_i64(int64(uint64(y)>>50)) | I
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ke)
	kf = base.I32_wrap_i64(int64(uint64(y)>>57)) | I
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(kf)
	f5 = 9
a5:
	dk = f5
j:
	f6 = dk + aK
	bA = f6 + 9
	bB = f6
	ah = fU
	bC = db
a6:
	ai = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(ah) < uint32(bA) {
		goto a7
	}
	f9 = ah
	dl = bC
a8:
	h = bB + dl
	if uint32(ai) <= 127 {
		goto a9
	}
	if uint32(ai) <= 16383 {
		goto ba
	}
	z = base.I64_extend_i32_s(ai)
	if uint64(z) <= 72057594037927935 {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(z)
	dt = base.I32_wrap_i64(z)
	J = 128
	ku = int32(uint32(dt)>>8) | J
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(ku)
	kv = int32(uint32(dt)>>15) | J
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(kv)
	kw = int32(uint32(dt)>>22) | J
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(kw)
	kx = base.I32_wrap_i64(int64(uint64(z)>>29)) | J
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(kx)
	ky = base.I32_wrap_i64(int64(uint64(z)>>36)) | J
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(ky)
	kz = base.I32_wrap_i64(int64(uint64(z)>>43)) | J
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(kz)
	kA = base.I32_wrap_i64(int64(uint64(z)>>50)) | J
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(kA)
	kB = base.I32_wrap_i64(int64(uint64(z)>>57)) | J
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(kB)
	gk = 9
bc:
	du = gk
k:
	gl = du + bB
	dv = gl + 9
	bG = gl
	ak = f9
	bH = dl
bd:
	al = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(ak) < uint32(dv) {
		goto be
	}
	gp = ak
	dw = bH
bf:
	i = bG + dw
	if uint32(al) <= 127 {
		goto bg
	}
	if uint32(al) <= 16383 {
		goto bh
	}
	A = base.I64_extend_i32_s(al)
	if uint64(A) <= 72057594037927935 {
		goto bi
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(A)
	dE = base.I32_wrap_i64(A)
	K = 128
	kQ = int32(uint32(dE)>>8) | K
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(kQ)
	kR = int32(uint32(dE)>>15) | K
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(kR)
	kS = int32(uint32(dE)>>22) | K
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(kS)
	kT = base.I32_wrap_i64(int64(uint64(A)>>29)) | K
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(kT)
	kU = base.I32_wrap_i64(int64(uint64(A)>>36)) | K
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(kU)
	kV = base.I32_wrap_i64(int64(uint64(A)>>43)) | K
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(kV)
	kW = base.I32_wrap_i64(int64(uint64(A)>>50)) | K
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(kW)
	kX = base.I32_wrap_i64(int64(uint64(A)>>57)) | K
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(kX)
	gA = 9
bj:
	dF = gA
l:
	an = dF + bG
	S = gp
	aR = dw
bk:
	m0 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if m0 == 0 {
		cb = an
		cc = S
		cd = aR
		goto m
	}
	q = *(*int64)(unsafe.Add(a, uint32(H)+16))
	dG = an + 9
	if uint32(S) < uint32(dG) {
		goto bl
	}
	gD = S
	dH = aR
bm:
	j = an + dH
	if uint64(q) <= 127 {
		goto bn
	}
	if uint64(q) <= 16383 {
		goto bo
	}
	if uint64(q) <= 72057594037927935 {
		goto bp
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(q)
	dP = base.I32_wrap_i64(q)
	L = 128
	lc = int32(uint32(dP)>>8) | L
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(lc)
	ld = int32(uint32(dP)>>15) | L
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(ld)
	le = int32(uint32(dP)>>22) | L
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(le)
	lf = base.I32_wrap_i64(int64(uint64(q)>>29)) | L
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(lf)
	lg = base.I32_wrap_i64(int64(uint64(q)>>36)) | L
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(lg)
	lh = base.I32_wrap_i64(int64(uint64(q)>>43)) | L
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(lh)
	li = base.I32_wrap_i64(int64(uint64(q)>>50)) | L
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(li)
	lj = base.I32_wrap_i64(int64(uint64(q)>>57)) | L
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(lj)
	gP = 9
bq:
	dQ = gP
n:
	gQ = dQ + an
	bO = gQ + 9
	bP = gQ
	ap = gD
	bQ = dH
br:
	r = *(*int64)(unsafe.Add(a, uint32(H)+24))
	if uint32(ap) < uint32(bO) {
		goto bs
	}
	gT = ap
	dR = bQ
bt:
	k = bP + dR
	if uint64(r) <= 127 {
		goto bu
	}
	if uint64(r) <= 16383 {
		goto bv
	}
	if uint64(r) <= 72057594037927935 {
		goto bw
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(r)
	dZ = base.I32_wrap_i64(r)
	N = 128
	ly = int32(uint32(dZ)>>8) | N
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(ly)
	lz = int32(uint32(dZ)>>15) | N
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(lz)
	lA = int32(uint32(dZ)>>22) | N
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(lA)
	lB = base.I32_wrap_i64(int64(uint64(r)>>29)) | N
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(lB)
	lC = base.I32_wrap_i64(int64(uint64(r)>>36)) | N
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(lC)
	lD = base.I32_wrap_i64(int64(uint64(r)>>43)) | N
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(lD)
	lE = base.I32_wrap_i64(int64(uint64(r)>>50)) | N
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(lE)
	lF = base.I32_wrap_i64(int64(uint64(r)>>57)) | N
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(lF)
	g5 = 9
bx:
	d0 = g5
o:
	g6 = d0 + bP
	bU = g6 + 9
	bV = g6
	ar = gT
	bW = dR
by:
	as = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(ar) < uint32(bU) {
		goto bz
	}
	g9 = ar
	d1 = bW
bA:
	l = bV + d1
	if uint32(as) <= 127 {
		goto bB
	}
	if uint32(as) <= 16383 {
		goto bC
	}
	B = base.I64_extend_i32_s(as)
	if uint64(B) <= 72057594037927935 {
		goto bD
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(B)
	d9 = base.I32_wrap_i64(B)
	O = 128
	lU = int32(uint32(d9)>>8) | O
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(lU)
	lV = int32(uint32(d9)>>15) | O
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(lV)
	lW = int32(uint32(d9)>>22) | O
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(lW)
	lX = base.I32_wrap_i64(int64(uint64(B)>>29)) | O
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(lX)
	lY = base.I32_wrap_i64(int64(uint64(B)>>36)) | O
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(lY)
	lZ = base.I32_wrap_i64(int64(uint64(B)>>43)) | O
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(lZ)
	l2 = base.I32_wrap_i64(int64(uint64(B)>>50)) | O
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(l2)
	l3 = base.I32_wrap_i64(int64(uint64(B)>>57)) | O
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(l3)
	hk = 9
bE:
	ea = hk
p:
	hl = ea + bV
	b0 = hl + 9
	b1 = hl
	au = g9
	b2 = d1
bF:
	s = *(*int64)(unsafe.Add(a, uint32(H)+40))
	if uint32(au) < uint32(b0) {
		goto bG
	}
	ho = au
	eb = b2
bH:
	n = b1 + eb
	if uint64(s) <= 127 {
		goto bI
	}
	if uint64(s) <= 16383 {
		goto bJ
	}
	if uint64(s) <= 72057594037927935 {
		goto bK
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(s)
	ej = base.I32_wrap_i64(s)
	P = 128
	mi = int32(uint32(ej)>>8) | P
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(mi)
	mj = int32(uint32(ej)>>15) | P
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(mj)
	mk = int32(uint32(ej)>>22) | P
	*(*uint8)(unsafe.Add(a, uint32(n)+5)) = uint8(mk)
	ml = base.I32_wrap_i64(int64(uint64(s)>>29)) | P
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(ml)
	mm = base.I32_wrap_i64(int64(uint64(s)>>36)) | P
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(mm)
	mn = base.I32_wrap_i64(int64(uint64(s)>>43)) | P
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(mn)
	mo = base.I32_wrap_i64(int64(uint64(s)>>50)) | P
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(mo)
	mp = base.I32_wrap_i64(int64(uint64(s)>>57)) | P
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(mp)
	hA = 9
bL:
	ek = hA
q:
	hB = ek + b1
	el = hB + 9
	b6 = hB
	aw = ho
	b7 = eb
bM:
	t = *(*int64)(unsafe.Add(a, uint32(H)+48))
	if uint32(aw) < uint32(el) {
		goto bN
	}
	hE = aw
	em = b7
bO:
	o = b6 + em
	if uint64(t) <= 127 {
		goto bP
	}
	if uint64(t) <= 16383 {
		goto bQ
	}
	if uint64(t) <= 72057594037927935 {
		goto bR
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(t)
	eu = base.I32_wrap_i64(t)
	Q = 128
	mE = int32(uint32(eu)>>8) | Q
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(mE)
	mF = int32(uint32(eu)>>15) | Q
	*(*uint8)(unsafe.Add(a, uint32(o)+6)) = uint8(mF)
	mG = int32(uint32(eu)>>22) | Q
	*(*uint8)(unsafe.Add(a, uint32(o)+5)) = uint8(mG)
	mH = base.I32_wrap_i64(int64(uint64(t)>>29)) | Q
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(mH)
	mI = base.I32_wrap_i64(int64(uint64(t)>>36)) | Q
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(mI)
	mJ = base.I32_wrap_i64(int64(uint64(t)>>43)) | Q
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(mJ)
	mK = base.I32_wrap_i64(int64(uint64(t)>>50)) | Q
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(mK)
	mL = base.I32_wrap_i64(int64(uint64(t)>>57)) | Q
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(mL)
	hQ = 9
bS:
	ev = hQ
r:
	cb = ev + b6
	cc = hE
	cd = em
m:
	hR = c9 + 1
	mM = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if hR < mM {
		aK = cb
		ae = cc
		bw = cd
		c9 = hR
		goto aZ
	}
	ew = cb
	hS = cc
	ex = cd
	goto aG
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	bA = da
	bB = aK
	ah = ae
	bC = bw
	goto a6
a0:
	if ae != 0 {
		goto bT
	}
	fS = 64
bU:
	a5 = base.I64_extend_i32_s(fS)
bV:
	if uint64(a5) < uint64(base.I64_extend_i32_u(da)) {
		a5 = a5 << 1
		goto bV
	}
	jU = Fn19928(m)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU != 0 {
		goto s
	}
	fT = Fn19932(m, bw, a5)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if fT == 0 {
		goto s
	}
	fU = base.I32_wrap_i64(a5)
	db = fT
	goto a1
bT:
	fS = ae
	goto bU
a2:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(af)
	dk = 1
	goto j
a3:
	jX = af & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(jX)
	jY = int32(uint32(af)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(jY)
	dk = 2
	goto j
a4:
	jZ = m.G0
	aL = jZ - 16
	eD = y
	aM = 1
	dc = aL + 3
	bx = 0
bW:
	j0 = base.I32_wrap_i64(eD) | 128
	*(*uint8)(unsafe.Add(a, uint32(bx+(aL+6)))) = uint8(j0)
	dd = 1
	de = bx + dd
	h0 = int64(uint64(eD) >> 7)
	if h0 != 0 {
		eD = h0
		aM = aM + dd
		dc = dc + dd
		bx = de
		goto bW
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+6)))
	j2 = j1 & 127
	*(*uint8)(unsafe.Add(a, uint32(aL)+6)) = uint8(j2)
	fV = aM & 3
	fW = 0
	if 4 <= uint32(aM) {
		goto bX
	}
	f1 = bx
	f2 = fW
bY:
	dg = g + f2
	dh = aL + 6 + f1
	f3 = fV
bZ:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(j7)
	di = 1
	f4 = f3 - di
	if f4 != 0 {
		dg = dg + di
		dh = dh - di
		f3 = f4
		goto bZ
	}
b0:
	f5 = de
	goto a5
bX:
	ag = dc
	df = fW
b1:
	by = g + df
	fX = 3
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+fX))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(j3)
	fY = 1
	fZ = 2
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+fZ))))
	*(*uint8)(unsafe.Add(a, uint32(by+fY))) = uint8(j4)
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+fY))))
	*(*uint8)(unsafe.Add(a, uint32(by+fZ))) = uint8(j5)
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(by+fX))) = uint8(j6)
	f0 = 4
	bz = df + f0
	if aM&-4 != bz {
		ag = ag - f0
		df = bz
		goto b1
	}
	if fV == 0 {
		goto b0
	}
	f1 = bz ^ -1 + de
	f2 = bz
	goto bY
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	dv = bA
	bG = bB
	ak = ah
	bH = bC
	goto bd
a7:
	if ah != 0 {
		goto b2
	}
	f7 = 64
b3:
	a6 = base.I64_extend_i32_s(f7)
b4:
	if uint64(a6) < uint64(base.I64_extend_i32_u(bA)) {
		a6 = a6 << 1
		goto b4
	}
	kg = Fn19928(m)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if kg != 0 {
		goto t
	}
	f8 = Fn19932(m, bC, a6)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if f8 == 0 {
		goto t
	}
	f9 = base.I32_wrap_i64(a6)
	dl = f8
	goto a8
b2:
	f7 = ah
	goto b3
a9:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ai)
	du = 1
	goto k
ba:
	kj = ai & 127
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(kj)
	kk = int32(uint32(ai)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(kk)
	du = 2
	goto k
bb:
	kl = m.G0
	aN = kl - 16
	eE = z
	aO = 1
	dm = aN + 3
	bD = 0
b5:
	km = base.I32_wrap_i64(eE) | 128
	*(*uint8)(unsafe.Add(a, uint32(bD+(aN+6)))) = uint8(km)
	dn = 1
	do = bD + dn
	h1 = int64(uint64(eE) >> 7)
	if h1 != 0 {
		eE = h1
		aO = aO + dn
		dm = dm + dn
		bD = do
		goto b5
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+6)))
	ko = kn & 127
	*(*uint8)(unsafe.Add(a, uint32(aN)+6)) = uint8(ko)
	ga = aO & 3
	gb = 0
	if 4 <= uint32(aO) {
		goto b6
	}
	gg = bD
	gh = gb
b7:
	dq = h + gh
	dr = aN + 6 + gg
	gi = ga
b8:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(kt)
	ds = 1
	gj = gi - ds
	if gj != 0 {
		dq = dq + ds
		dr = dr - ds
		gi = gj
		goto b8
	}
b9:
	gk = do
	goto bc
b6:
	aj = dm
	dp = gb
ca:
	bE = h + dp
	gc = 3
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(aj+gc))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(kp)
	gd = 1
	ge = 2
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ge))))
	*(*uint8)(unsafe.Add(a, uint32(bE+gd))) = uint8(kq)
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(aj+gd))))
	*(*uint8)(unsafe.Add(a, uint32(bE+ge))) = uint8(kr)
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(bE+gc))) = uint8(ks)
	gf = 4
	bF = dp + gf
	if aO&-4 != bF {
		aj = aj - gf
		dp = bF
		goto ca
	}
	if ga == 0 {
		goto b9
	}
	gg = bF ^ -1 + do
	gh = bF
	goto b7
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	an = bG
	S = ak
	aR = bH
	goto bk
be:
	if ak != 0 {
		goto cb
	}
	gm = 64
cc:
	a7 = base.I64_extend_i32_s(gm)
cd:
	if uint64(a7) < uint64(base.I64_extend_i32_u(dv)) {
		a7 = a7 << 1
		goto cd
	}
	kC = Fn19928(m)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		goto u
	}
	gn = Fn19932(m, bH, a7)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if gn == 0 {
		goto u
	}
	gp = base.I32_wrap_i64(a7)
	dw = gn
	goto bf
cb:
	gm = ak
	goto cc
bg:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(al)
	dF = 1
	goto l
bh:
	kF = al & 127
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(kF)
	kG = int32(uint32(al)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(kG)
	dF = 2
	goto l
bi:
	kH = m.G0
	aP = kH - 16
	eF = A
	aQ = 1
	dx = aP + 3
	bI = 0
ce:
	kI = base.I32_wrap_i64(eF) | 128
	*(*uint8)(unsafe.Add(a, uint32(bI+(aP+6)))) = uint8(kI)
	dy = 1
	dz = bI + dy
	h2 = int64(uint64(eF) >> 7)
	if h2 != 0 {
		eF = h2
		aQ = aQ + dy
		dx = dx + dy
		bI = dz
		goto ce
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+6)))
	kK = kJ & 127
	*(*uint8)(unsafe.Add(a, uint32(aP)+6)) = uint8(kK)
	gq = aQ & 3
	gr = 0
	if 4 <= uint32(aQ) {
		goto cf
	}
	gw = bI
	gx = gr
cg:
	dB = i + gx
	dC = aP + 6 + gw
	gy = gq
ch:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(kP)
	dD = 1
	gz = gy - dD
	if gz != 0 {
		dB = dB + dD
		dC = dC - dD
		gy = gz
		goto ch
	}
ci:
	gA = dz
	goto bj
cf:
	am = dx
	dA = gr
cj:
	bJ = i + dA
	gs = 3
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(am+gs))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(kL)
	gt = 1
	gu = 2
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(am+gu))))
	*(*uint8)(unsafe.Add(a, uint32(bJ+gt))) = uint8(kM)
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(am+gt))))
	*(*uint8)(unsafe.Add(a, uint32(bJ+gu))) = uint8(kN)
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(bJ+gs))) = uint8(kO)
	gv = 4
	bK = dA + gv
	if aQ&-4 != bK {
		am = am - gv
		dA = bK
		goto cj
	}
	if gq == 0 {
		goto ci
	}
	gw = bK ^ -1 + dz
	gx = bK
	goto cg
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	bO = dG
	bP = an
	ap = S
	bQ = aR
	goto br
bl:
	if S != 0 {
		goto ck
	}
	gB = 64
cl:
	a8 = base.I64_extend_i32_s(gB)
cm:
	if uint64(a8) < uint64(base.I64_extend_i32_u(dG)) {
		a8 = a8 << 1
		goto cm
	}
	kY = Fn19928(m)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if kY != 0 {
		goto v
	}
	gC = Fn19932(m, aR, a8)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if gC == 0 {
		goto v
	}
	gD = base.I32_wrap_i64(a8)
	dH = gC
	goto bm
ck:
	gB = S
	goto cl
bn:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	dQ = 1
	goto n
bo:
	gE = base.I32_wrap_i64(q)
	k1 = gE & 127
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(k1)
	k2 = int32(uint32(gE)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k2)
	dQ = 2
	goto n
bp:
	k3 = m.G0
	aS = k3 - 16
	eG = q
	aT = 1
	dI = aS + 3
	bL = 0
cn:
	k4 = base.I32_wrap_i64(eG) | 128
	*(*uint8)(unsafe.Add(a, uint32(bL+(aS+6)))) = uint8(k4)
	dJ = 1
	dK = bL + dJ
	h3 = int64(uint64(eG) >> 7)
	if h3 != 0 {
		eG = h3
		aT = aT + dJ
		dI = dI + dJ
		bL = dK
		goto cn
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+6)))
	k6 = k5 & 127
	*(*uint8)(unsafe.Add(a, uint32(aS)+6)) = uint8(k6)
	gF = aT & 3
	gG = 0
	if 4 <= uint32(aT) {
		goto co
	}
	gL = bL
	gM = gG
cp:
	dM = j + gM
	dN = aS + 6 + gL
	gN = gF
cq:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(lb)
	dO = 1
	gO = gN - dO
	if gO != 0 {
		dM = dM + dO
		dN = dN - dO
		gN = gO
		goto cq
	}
cr:
	gP = dK
	goto bq
co:
	ao = dI
	dL = gG
cs:
	bM = j + dL
	gH = 3
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+gH))))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(k7)
	gI = 1
	gJ = 2
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+gJ))))
	*(*uint8)(unsafe.Add(a, uint32(bM+gI))) = uint8(k8)
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+gI))))
	*(*uint8)(unsafe.Add(a, uint32(bM+gJ))) = uint8(k9)
	la = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(bM+gH))) = uint8(la)
	gK = 4
	bN = dL + gK
	if aT&-4 != bN {
		ao = ao - gK
		dL = bN
		goto cs
	}
	if gF == 0 {
		goto cr
	}
	gL = bN ^ -1 + dK
	gM = bN
	goto cp
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	bU = bO
	bV = bP
	ar = ap
	bW = bQ
	goto by
bs:
	if ap != 0 {
		goto ct
	}
	gR = 64
cu:
	a9 = base.I64_extend_i32_s(gR)
cv:
	if uint64(a9) < uint64(base.I64_extend_i32_u(bO)) {
		a9 = a9 << 1
		goto cv
	}
	lk = Fn19928(m)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if lk != 0 {
		goto w
	}
	gS = Fn19932(m, bQ, a9)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if gS == 0 {
		goto w
	}
	gT = base.I32_wrap_i64(a9)
	dR = gS
	goto bt
ct:
	gR = ap
	goto cu
bu:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(r)
	d0 = 1
	goto o
bv:
	gU = base.I32_wrap_i64(r)
	ln = gU & 127
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(ln)
	lo = int32(uint32(gU)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(lo)
	d0 = 2
	goto o
bw:
	lp = m.G0
	aU = lp - 16
	eH = r
	aV = 1
	dS = aU + 3
	bR = 0
cw:
	lq = base.I32_wrap_i64(eH) | 128
	*(*uint8)(unsafe.Add(a, uint32(bR+(aU+6)))) = uint8(lq)
	dT = 1
	dU = bR + dT
	h4 = int64(uint64(eH) >> 7)
	if h4 != 0 {
		eH = h4
		aV = aV + dT
		dS = dS + dT
		bR = dU
		goto cw
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+6)))
	ls = lr & 127
	*(*uint8)(unsafe.Add(a, uint32(aU)+6)) = uint8(ls)
	gV = aV & 3
	gW = 0
	if 4 <= uint32(aV) {
		goto cx
	}
	g1 = bR
	g2 = gW
cy:
	dW = k + g2
	dX = aU + 6 + g1
	g3 = gV
cz:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(lx)
	dY = 1
	g4 = g3 - dY
	if g4 != 0 {
		dW = dW + dY
		dX = dX - dY
		g3 = g4
		goto cz
	}
cA:
	g5 = dU
	goto bx
cx:
	aq = dS
	dV = gW
cB:
	bS = k + dV
	gX = 3
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(aq+gX))))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(lt)
	gY = 1
	gZ = 2
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(aq+gZ))))
	*(*uint8)(unsafe.Add(a, uint32(bS+gY))) = uint8(lu)
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(aq+gY))))
	*(*uint8)(unsafe.Add(a, uint32(bS+gZ))) = uint8(lv)
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(bS+gX))) = uint8(lw)
	g0 = 4
	bT = dV + g0
	if aV&-4 != bT {
		aq = aq - g0
		dV = bT
		goto cB
	}
	if gV == 0 {
		goto cA
	}
	g1 = bT ^ -1 + dU
	g2 = bT
	goto cy
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	b0 = bU
	b1 = bV
	au = ar
	b2 = bW
	goto bF
bz:
	if ar != 0 {
		goto cC
	}
	g7 = 64
cD:
	ba = base.I64_extend_i32_s(g7)
cE:
	if uint64(ba) < uint64(base.I64_extend_i32_u(bU)) {
		ba = ba << 1
		goto cE
	}
	lG = Fn19928(m)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG != 0 {
		goto x
	}
	g8 = Fn19932(m, bW, ba)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if g8 == 0 {
		goto x
	}
	g9 = base.I32_wrap_i64(ba)
	d1 = g8
	goto bA
cC:
	g7 = ar
	goto cD
bB:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(as)
	ea = 1
	goto p
bC:
	lJ = as & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(lJ)
	lK = int32(uint32(as)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(lK)
	ea = 2
	goto p
bD:
	lL = m.G0
	aW = lL - 16
	eI = B
	aX = 1
	d2 = aW + 3
	bX = 0
cF:
	lM = base.I32_wrap_i64(eI) | 128
	*(*uint8)(unsafe.Add(a, uint32(bX+(aW+6)))) = uint8(lM)
	d3 = 1
	d4 = bX + d3
	h5 = int64(uint64(eI) >> 7)
	if h5 != 0 {
		eI = h5
		aX = aX + d3
		d2 = d2 + d3
		bX = d4
		goto cF
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+6)))
	lO = lN & 127
	*(*uint8)(unsafe.Add(a, uint32(aW)+6)) = uint8(lO)
	ha = aX & 3
	hb = 0
	if 4 <= uint32(aX) {
		goto cG
	}
	hg = bX
	hh = hb
cH:
	d6 = l + hh
	d7 = aW + 6 + hg
	hi = ha
cI:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	*(*uint8)(unsafe.Add(a, uint32(d6))) = uint8(lT)
	d8 = 1
	hj = hi - d8
	if hj != 0 {
		d6 = d6 + d8
		d7 = d7 - d8
		hi = hj
		goto cI
	}
cJ:
	hk = d4
	goto bE
cG:
	at = d2
	d5 = hb
cK:
	bY = l + d5
	hc = 3
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(at+hc))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(lP)
	hd = 1
	he = 2
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(at+he))))
	*(*uint8)(unsafe.Add(a, uint32(bY+hd))) = uint8(lQ)
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(at+hd))))
	*(*uint8)(unsafe.Add(a, uint32(bY+he))) = uint8(lR)
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(bY+hc))) = uint8(lS)
	hf = 4
	bZ = d5 + hf
	if aX&-4 != bZ {
		at = at - hf
		d5 = bZ
		goto cK
	}
	if ha == 0 {
		goto cJ
	}
	hg = bZ ^ -1 + d4
	hh = bZ
	goto cH
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	el = b0
	b6 = b1
	aw = au
	b7 = b2
	goto bM
bG:
	if au != 0 {
		goto cL
	}
	hm = 64
cM:
	bb = base.I64_extend_i32_s(hm)
cN:
	if uint64(bb) < uint64(base.I64_extend_i32_u(b0)) {
		bb = bb << 1
		goto cN
	}
	l4 = Fn19928(m)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if l4 != 0 {
		goto y
	}
	hn = Fn19932(m, b2, bb)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if hn == 0 {
		goto y
	}
	ho = base.I32_wrap_i64(bb)
	eb = hn
	goto bH
cL:
	hm = au
	goto cM
bI:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(s)
	ek = 1
	goto q
bJ:
	hp = base.I32_wrap_i64(s)
	l7 = hp & 127
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(l7)
	l8 = int32(uint32(hp)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(l8)
	ek = 2
	goto q
bK:
	l9 = m.G0
	aY = l9 - 16
	eJ = s
	aZ = 1
	ec = aY + 3
	b3 = 0
cO:
	ma = base.I32_wrap_i64(eJ) | 128
	*(*uint8)(unsafe.Add(a, uint32(b3+(aY+6)))) = uint8(ma)
	ed = 1
	ee = b3 + ed
	h6 = int64(uint64(eJ) >> 7)
	if h6 != 0 {
		eJ = h6
		aZ = aZ + ed
		ec = ec + ed
		b3 = ee
		goto cO
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+6)))
	mc = mb & 127
	*(*uint8)(unsafe.Add(a, uint32(aY)+6)) = uint8(mc)
	hq = aZ & 3
	hr = 0
	if 4 <= uint32(aZ) {
		goto cP
	}
	hw = b3
	hx = hr
cQ:
	eg = n + hx
	eh = aY + 6 + hw
	hy = hq
cR:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(mh)
	ei = 1
	hz = hy - ei
	if hz != 0 {
		eg = eg + ei
		eh = eh - ei
		hy = hz
		goto cR
	}
cS:
	hA = ee
	goto bL
cP:
	av = ec
	ef = hr
cT:
	b4 = n + ef
	hs = 3
	md = int32(*(*uint8)(unsafe.Add(a, uint32(av+hs))))
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(md)
	ht = 1
	hu = 2
	me = int32(*(*uint8)(unsafe.Add(a, uint32(av+hu))))
	*(*uint8)(unsafe.Add(a, uint32(b4+ht))) = uint8(me)
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(av+ht))))
	*(*uint8)(unsafe.Add(a, uint32(b4+hu))) = uint8(mf)
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(b4+hs))) = uint8(mg)
	hv = 4
	b5 = ef + hv
	if aZ&-4 != b5 {
		av = av - hv
		ef = b5
		goto cT
	}
	if hq == 0 {
		goto cS
	}
	hw = b5 ^ -1 + ee
	hx = b5
	goto cQ
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	cb = b6
	cc = aw
	cd = b7
	goto m
bN:
	if aw != 0 {
		goto cU
	}
	hC = 64
cV:
	bc = base.I64_extend_i32_s(hC)
cW:
	if uint64(bc) < uint64(base.I64_extend_i32_u(el)) {
		bc = bc << 1
		goto cW
	}
	mq = Fn19928(m)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq != 0 {
		goto z
	}
	hD = Fn19932(m, b7, bc)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if hD == 0 {
		goto z
	}
	hE = base.I32_wrap_i64(bc)
	em = hD
	goto bO
cU:
	hC = aw
	goto cV
bP:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(t)
	ev = 1
	goto r
bQ:
	hF = base.I32_wrap_i64(t)
	mt = hF & 127
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(mt)
	mu = int32(uint32(hF)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(mu)
	ev = 2
	goto r
bR:
	mv = m.G0
	a0 = mv - 16
	eK = t
	a1 = 1
	en = a0 + 3
	b8 = 0
cX:
	mw = base.I32_wrap_i64(eK) | 128
	*(*uint8)(unsafe.Add(a, uint32(b8+(a0+6)))) = uint8(mw)
	eo = 1
	ep = b8 + eo
	h7 = int64(uint64(eK) >> 7)
	if h7 != 0 {
		eK = h7
		a1 = a1 + eo
		en = en + eo
		b8 = ep
		goto cX
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+6)))
	my = mx & 127
	*(*uint8)(unsafe.Add(a, uint32(a0)+6)) = uint8(my)
	hG = a1 & 3
	hH = 0
	if 4 <= uint32(a1) {
		goto cY
	}
	hM = b8
	hN = hH
cZ:
	er = o + hN
	es = a0 + 6 + hM
	hO = hG
c0:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(mD)
	et = 1
	hP = hO - et
	if hP != 0 {
		er = er + et
		es = es - et
		hO = hP
		goto c0
	}
c1:
	hQ = ep
	goto bS
cY:
	ax = en
	eq = hH
c2:
	b9 = o + eq
	hI = 3
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(ax+hI))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(mz)
	hJ = 1
	hK = 2
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(ax+hK))))
	*(*uint8)(unsafe.Add(a, uint32(b9+hJ))) = uint8(mA)
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(ax+hJ))))
	*(*uint8)(unsafe.Add(a, uint32(b9+hK))) = uint8(mB)
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(b9+hI))) = uint8(mC)
	hL = 4
	ca = eq + hL
	if a1&-4 != ca {
		ax = ax - hL
		eq = ca
		goto c2
	}
	if hG == 0 {
		goto c1
	}
	hM = ca ^ -1 + ep
	hN = ca
	goto cZ
F:
	mQ = *(*int32)(unsafe.Add(a, _consts[53]))
	mR = m.T0[mQ].(func(*base.Module, int32) int32)(m, a2)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = 25704416
	mU = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = mU - mR
	mV = 25704452
	mW = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = mW - 1
	goto G
}
func Fn21508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ff, O, H, b, P, fg, cz, fh, cA, fi, fj, cB, cC, fk, cD int32
	var fl, fm, fn, fo, Q, fp, cE, fq, fr, fs, cF, ft, R, cG, fu, fv int32
	var cH, fw, fx, fy, fz, cI, fA, fB, I, q, aI, cJ, aJ, aK, aL, aM int32
	var cK, fC, fD, fE, cL, aN, aO, S, cM, aP, aQ, aR, fF, fG, fH, T int32
	var fI, aS, cN, aT, aU, aV, aW, cO, fJ, fK, fL, cP, aX, aY, U, cQ int32
	var aZ, a0, a1, fM, fN, fO, V, fP, cR, a2, fQ, fR, cS, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, a3, cT, a4, a5, a6, a7, cU, f0, f1, f2, cV int32
	var a8, a9, W, cW, ba, bb, bc, f3, f4, f5, X, bd, f6, cX, f7, f8 int32
	var be, cY, f9, J, cZ, c0, c1, c2, c3, c4, Y, c5, c6, bf, c7, ga int32
	var bg, c8, bh, bi, bj, bk, c9, gb, gc, gd, da, bl, bm, Z, db, bn int32
	var bo, bp, ge, gf, gg, aa, bq, gh, dc, gi, gj, dd, ab, r, gk, f int32
	var gl, gm, de, df, br, ac, gn, gp, gq, gr, dg, gs, dh, di, dj, s int32
	var gt, dk, gu, gv, gw, gx, gy, dl, gz, ad, gA, gB, gC, bs, dm, bt int32
	var bu, bv, bw, dn, gD, gE, gF, do, bx, by, ae, dp, bz, bA, bB, gG int32
	var gH, gI, af, dq, ag, t, gJ, g, gK, gL, dr, ds, bC, ah, gM, gN int32
	var gO, gP, dt, gQ, du, dv, dw, u, gR, dx, gS, gT, gU, gV, dy, ai int32
	var v, gW, h, gX, gY, dz, dA, bD, aj, gZ, g0, g1, g2, dB, g3, dC int32
	var dD, dE, w, g4, g5, g6, dF, g7, g8, g9, ha, dG, ak, x, hb, i int32
	var hc, hd, dH, dI, bE, al, he, hf, hg, hh, dJ, hi, dK, dL, dM, y int32
	var hj, hk, hl, dN, hm, hn, ho, hp, dO, dP, bF, F, bG, K, dQ, bH int32
	var dR, dS, am, an, dT, dU, hq, hr, hs, dV, dW, dX, ht, bI, hu, dY int32
	var hv, hw, hx, hy, c, hz, o, bJ, dZ, bK, bL, bM, bN, d0, hA, hB int32
	var hC, d1, bO, bP, ao, d2, bQ, bR, bS, hD, hE, hF, ap, hG, bT, d3 int32
	var bU, bV, bW, bX, d4, hH, hI, hJ, d5, bY, bZ, aq, d6, b0, b1, b2 int32
	var hK, hL, hM, ar, hN, d7, b3, hO, hP, d8, hQ, hR, hS, hT, hU, hV int32
	var hW, hX, b4, d9, b5, b6, b7, b8, ea, hY, hZ, h0, eb, b9, ca, as int32
	var ec, cb, cc, cd, h1, h2, h3, at, ed, au, h4, ee, h5, h6, ce, ef int32
	var h7, L, eg, eh, ei, ej, ek, el, av, em, en, cf, eo, h8, ep, aw int32
	var z, h9, j, ia, ib, eq, er, cg, ax, ic, id, ie, ig, es, ih, et int32
	var eu, ev, A, ii, ij, ch, ew, ci, cj, ck, cl, ex, ik, il, im, ey int32
	var cm, cn, ay, ez, co, cp, cq, in, io, ip, az, eA, aA, iq, eB, ir int32
	var is, p, eC, aB, it, k, iu, iv, eD, eE, cr, aC, iw, ix, iy, iz int32
	var eF, iA, eG, eH, eI, B, iB, eJ, iC, iD, iE, eK, iF, aD, iG, iH int32
	var iI, eL, aE, C, iJ, l, iK, iL, eM, eN, cs, aF, iM, iN, iO, iP int32
	var eO, iQ, eP, eQ, eR, D, iR, iS, E, eS, eT, ct, G, cu, N, eU int32
	var cv, eV, eW, aG, aH, eX, eY, iT, iU, iV, eZ, e0, e1, iW, e2, e int32
	var cw, iX, iY, iZ, n int32
	var e3, cx, e4, i0, e5, e6, e7, e8, e9, cy, fa, i1, fb, fc, fd, fe int64
	d = 0
	ff = m.G0
	O = ff - 16
	m.G0 = O
	H = l2 + 4
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	P = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = fg + cz
	Fn21513(m, l1, cz, b, P)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	cA = Fn21601(m, l1, b, P)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto b
	}
	if cA != 0 {
		n = cA
		goto d
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if fj == 1 {
		goto X
	}
	cB = 20
Y:
	cC = Fn21886(m, l1, cB, b, P)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto b
	}
	if cC != 0 {
		n = cC
		goto d
	}
	cD = Fn21602(m, l1, P, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
	if cD != 0 {
		n = cD
		goto d
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch fm - 10 {
	case 0, 3:
		goto Z
	default:
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+4)))
	if fB&1 != 0 {
		goto aa
	}
	hz = m.G0
	o = hz - 48
	m.G0 = o
	bJ = 9159140
	dZ = 17
	if b == 0 {
		goto ab
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bK == 0 {
		goto ac
	}
	bL = b + 1
	bM = bJ
	bN = dZ
	d0 = bK
ad:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[60]))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[60]))))
	if hA != hC {
		goto ae
	}
	d1 = 1
	bO = bM + d1
	bP = bN - d1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if ao == 0 {
		bQ = bO
		bR = ao
		bS = bP
		goto H
	}
	d2 = 1
	if bN != d2 {
		bL = bL + d2
		bM = bO
		bN = bP
		d0 = ao
		goto ad
	}
	bQ = bO
	bR = ao
	bS = bP
H:
	if bS == 0 {
		goto af
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[60]))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[60]))))
	ap = base.B2i32(hD == hF)
p:
	if ap == 0 {
		goto I
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if hG != 401 {
		goto I
	}
	d7 = 0
ag:
	b3 = Fn21586(m, b)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto b
	}
	if b3 == 0 {
		goto ah
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if hP&8 == 0 {
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if d8 != 0 {
		goto ai
	}
	if l0 == 0 {
		goto m
	}
aj:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	if hS <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = b
	Fn21519(m, l1, l0, 9264059, o+32)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto b
	}
m:
	hU = Fn21591(m, l1, d7, b3)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto b
	}
	hW = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[hW].(func(*base.Module, int32))(m, b3)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto b
	}
	e = hU
c:
	m.G0 = o + 48
	cw = e
ak:
	if cw != 0 {
		n = cw
		goto d
	}
	iX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if iX != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	n = 0
d:
	m.G0 = O + 16
	return n
b:
	return 0
X:
	cB = 28
	goto Y
Z:
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if fn != 407 {
		goto e
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2076)))
	if fo&64 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = 2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+112))
	if e3 != 0 {
		goto an
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	cF = fs & 134217728
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+124)))
	if ft&1 != 0 {
		goto ao
	}
	if cF == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cH != 0 {
		goto ap
	}
	if l0 == 0 {
		goto e
	}
aq:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if fy <= 0 {
		goto e
	}
	Fn21519(m, l1, l0, 8930357, 0)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto b
	}
e:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = cI
	n = cI
	goto d
an:
	Q = 0
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fp&8 == Q {
		n = Q
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cE != 0 {
		goto ar
	}
as:
	*(*int64)(unsafe.Add(a, uint32(O))) = e3
	Fn21517(m, l1, 8411582, O)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	n = Q
	goto d
ar:
	fq = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if fq <= 0 {
		n = Q
		goto d
	}
	goto as
ao:
	R = 0
	if cF == R {
		n = R
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cG != 0 {
		goto at
	}
au:
	Fn21517(m, l1, 8411644, 0)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto b
	}
	n = R
	goto d
at:
	fu = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if fu <= 0 {
		n = R
		goto d
	}
	goto au
ap:
	if l0 == 0 {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if 0 < fw {
		goto aq
	}
	goto e
aa:
	I = m.G0
	q = I + -64
	m.G0 = q
	aI = 9159140
	cJ = 17
	if b == 0 {
		goto av
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aJ == 0 {
		goto aw
	}
	aK = b + 1
	aL = aI
	aM = cJ
	cK = aJ
ax:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[60]))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[60]))))
	if fC != fE {
		goto ay
	}
	cL = 1
	aN = aL + cL
	aO = aM - cL
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if S == 0 {
		aP = aN
		aQ = S
		aR = aO
		goto J
	}
	cM = 1
	if aM != cM {
		aK = aK + cM
		aL = aN
		aM = aO
		cK = S
		goto ax
	}
	aP = aN
	aQ = S
	aR = aO
J:
	if aR == 0 {
		goto az
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[60]))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+uint32(_consts[60]))))
	T = base.B2i32(fF == fH)
q:
	if T == 0 {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if fI != 401 {
		goto K
	}
	cR = 0
aA:
	a2 = Fn21586(m, b)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto b
	}
	if a2 == 0 {
		goto aB
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fR&8 == 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cS != 0 {
		goto aC
	}
	if l0 == 0 {
		goto n
	}
aD:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	if fU <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = b
	Fn21519(m, l1, l0, 9264089, I+-16)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
n:
	fW = Fn21591(m, l1, cR, a2)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[fY].(func(*base.Module, int32))(m, a2)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto b
	}
	c = fW
a:
	m.G0 = q - -64
	cw = c
	goto ak
L:
	a3 = 9159038
	cT = 15
	if b == 0 {
		goto aE
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a4 == 0 {
		goto aF
	}
	a5 = b + 1
	a6 = a3
	a7 = cT
	cU = a4
aG:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[60]))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[60]))))
	if f0 != f2 {
		goto aH
	}
	cV = 1
	a8 = a6 + cV
	a9 = a7 - cV
	W = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if W == 0 {
		ba = a8
		bb = W
		bc = a9
		goto M
	}
	cW = 1
	if a7 != cW {
		a5 = a5 + cW
		a6 = a8
		a7 = a9
		cU = W
		goto aG
	}
	ba = a8
	bb = W
	bc = a9
M:
	if bc == 0 {
		goto aI
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[60]))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+uint32(_consts[60]))))
	X = base.B2i32(f3 == f5)
r:
	if X != 0 {
		goto aJ
	}
	bg = 9159072
	c8 = 18
	if b == 0 {
		goto aK
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bh == 0 {
		goto aL
	}
	bi = b + 1
	bj = bg
	bk = c8
	c9 = bh
aM:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[60]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[60]))))
	if gb != gd {
		goto aN
	}
	da = 1
	bl = bj + da
	bm = bk - da
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if Z == 0 {
		bn = bl
		bo = Z
		bp = bm
		goto N
	}
	db = 1
	if bk != db {
		bi = bi + db
		bj = bl
		bk = bm
		c9 = Z
		goto aM
	}
	bn = bl
	bo = Z
	bp = bm
N:
	if bp == 0 {
		goto aO
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[60]))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[60]))))
	aa = base.B2i32(ge == gg)
s:
	if aa != 0 {
		goto aP
	}
	bs = 9158892
	dm = 17
	if b == 0 {
		goto aQ
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bt == 0 {
		goto aR
	}
	bu = b + 1
	bv = bs
	bw = dm
	dn = bt
aS:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[60]))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[60]))))
	if gD != gF {
		goto aT
	}
	do = 1
	bx = bv + do
	by = bw - do
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if ae == 0 {
		bz = bx
		bA = ae
		bB = by
		goto O
	}
	dp = 1
	if bw != dp {
		bu = bu + dp
		bv = bx
		bw = by
		dn = ae
		goto aS
	}
	bz = bx
	bA = ae
	bB = by
O:
	if bB == 0 {
		goto aU
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[60]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[60]))))
	af = base.B2i32(gG == gI)
t:
	if af != 0 {
		goto aV
	}
	dy = 11
	ai = 5
	v = 0
	gW = m.G0
	h = gW - 32
	m.G0 = h
	gX = Fn21954(m, b, 9158822, dy)
	a = m.M
	if gX == v {
		w = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b + dy
	gY = Fn22198(m, h+28, h+20, 9352412)
	a = m.M
	if gY != 0 {
		w = v
		goto f
	}
	Fn22199(m, h+20)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(dz) < uint32(ai) {
		w = v
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = dA
	bD = dA
	aj = dz
aW:
	gZ = Fn21954(m, bD, 8799028, ai)
	a = m.M
	if gZ == 0 {
		goto u
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e8 = int64(*(*uint8)(unsafe.Add(a, uint32(g0+ai))))
	if 44 < uint64(e8) {
		goto u
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(e8)%64)))&1 == 0 {
		goto u
	}
	w = 1
f:
	m.G0 = h + 32
	if w != 0 {
		goto aX
	}
	dG = 17
	ak = 5
	x = 0
	hb = m.G0
	i = hb - 32
	m.G0 = i
	hc = Fn21954(m, b, 9158816, dG)
	a = m.M
	if hc == x {
		y = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = b + dG
	hd = Fn22198(m, i+28, i+20, 9352412)
	a = m.M
	if hd != 0 {
		y = x
		goto g
	}
	Fn22199(m, i+20)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(dH) < uint32(ak) {
		y = x
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dI
	bE = dI
	al = dH
aY:
	he = Fn21954(m, bE, 8799028, ak)
	a = m.M
	if he == 0 {
		goto v
	}
	hf = *(*int32)(unsafe.Add(a, uint32(i)+28))
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(hf+ak))))
	if 44 < uint64(e9) {
		goto v
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(e9)%64)))&1 == 0 {
		goto v
	}
	y = 1
g:
	m.G0 = i + 32
	if y != 0 {
		goto aZ
	}
	dO = 9226089
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dP == 0 {
		goto a0
	}
	bF = b + 1
	F = dO
	bG = 6
	K = dP
a1:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if K != dQ {
		am = F
		an = K
		goto w
	}
	if dQ == 0 {
		am = F
		an = K
		goto w
	}
	if bG == 0 {
		am = F
		an = K
		goto w
	}
	bH = 1
	dR = F + bH
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dS != 0 {
		bF = bF + bH
		F = dR
		bG = bG - bH
		K = dS
		goto a1
	}
	am = dR
	an = 0
w:
	dT = am
	dU = an
a2:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if dU-hq != 0 {
		c = d
		goto a
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if hr&254 != 48 {
		c = d
		goto a
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if hs != 32 {
		c = d
		goto a
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if 9 < uint32((dV-48)&255) {
		c = d
		goto a
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if 9 < uint32((dW-48)&255) {
		c = d
		goto a
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if 9 < uint32((dX-48)&255) {
		c = d
		goto a
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32((ht-48)&255) < 10 {
		c = d
		goto a
	}
	bI = dV*100 + dW*10 + dX - 5328
	*(*int32)(unsafe.Add(a, uint32(l1)+2248)) = bI
	*(*int32)(unsafe.Add(a, uint32(l1)+192)) = bI
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if hu&8 == 0 {
		c = d
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dY != 0 {
		goto a3
	}
	if l0 == 0 {
		c = d
		goto a
	}
a4:
	hw = *(*int32)(unsafe.Add(a, uint32(l0)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	if hx <= 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	Fn21519(m, l1, l0, 8960259, q)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto b
	}
a5:
	c = d
	goto a
K:
	aS = 9159120
	cN = 19
	if b == 0 {
		goto a6
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aT == 0 {
		goto a7
	}
	aU = b + 1
	aV = aS
	aW = cN
	cO = aT
a8:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[60]))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+uint32(_consts[60]))))
	if fJ != fL {
		goto a9
	}
	cP = 1
	aX = aV + cP
	aY = aW - cP
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if U == 0 {
		aZ = aX
		a0 = U
		a1 = aY
		goto P
	}
	cQ = 1
	if aW != cQ {
		aU = aU + cQ
		aV = aX
		aW = aY
		cO = U
		goto a8
	}
	aZ = aX
	a0 = U
	a1 = aY
P:
	if a1 == 0 {
		goto ba
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[60]))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+uint32(_consts[60]))))
	V = base.B2i32(fM == fO)
x:
	if V == 0 {
		goto L
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if fP != 407 {
		goto L
	}
	cR = 1
	goto aA
av:
	T = base.B2i32(b|aI == 0) & 1
	goto q
aw:
	aP = aI
	aQ = aJ
	aR = cJ
	goto J
ay:
	T = 0
	goto q
az:
	T = 1
	goto q
a6:
	V = base.B2i32(b|aS == 0) & 1
	goto x
a7:
	aZ = aS
	a0 = aT
	a1 = cN
	goto P
a9:
	V = 0
	goto x
ba:
	V = 1
	goto x
aB:
	c = 27
	goto a
aC:
	if l0 == 0 {
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if 0 < fS {
		goto aD
	}
	goto n
aE:
	X = base.B2i32(b|a3 == 0) & 1
	goto r
aF:
	ba = a3
	bb = a4
	bc = cT
	goto M
aH:
	X = 0
	goto r
aI:
	X = 1
	goto r
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if base.B2i32(bd != 101)&base.B2i32(99 < uint32(bd-200)) == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = b + 15
	be = I + -4
	cY = l2 + 112
	f9 = *(*int32)(unsafe.Add(a, uint32(be)))
	J = f9
bc:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(cZ != 32)&base.B2i32(cZ != 9) == 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(cY))) = 0
	c1 = 8
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32((c2-58)&255) < 246 {
		bf = c1
		goto Q
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[62]))))
	if c3 == 0 {
		bf = c1
		goto Q
	}
	c4 = c3
	Y = J + 1
	cx = 0
be:
	e4 = base.I64_extend_i32_u(c4) & 15
	i0 = base.I64_div_u_s(e4^9223372036854775806, int64(10))
	if i0 < cx {
		goto bf
	}
	e5 = cx*10 + e4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 246 <= uint32((c5-58)&255) {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(be))) = Y
	*(*int64)(unsafe.Add(a, uint32(cY))) = e5
	bf = 0
Q:
	c7 = bf
bi:
	if c7 == 0 {
		goto a5
	}
	Fn21514(m, l1, 8783318, 0)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto b
	}
	c = 8
	goto a
bb:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if f6&8 == 0 {
		c = d
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cX != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bd
	Fn21517(m, l1, 8799727, I+-32)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto b
	}
	c = d
	goto a
bj:
	f7 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if f7 <= 0 {
		c = d
		goto a
	}
	goto bk
bd:
	c0 = J + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = c0
	J = c0
	goto bc
bf:
	c7 = 7
	goto bi
bg:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[62]))))
	if c6 != 0 {
		c4 = c6
		Y = Y + 1
		cx = e5
		goto be
	}
	goto bh
aK:
	aa = base.B2i32(b|bg == 0) & 1
	goto s
aL:
	bn = bg
	bo = bh
	bp = c8
	goto N
aN:
	aa = 0
	goto s
aO:
	aa = 1
	goto s
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if base.B2i32(bq != 101)&base.B2i32(99 < uint32(bq-200)) == 0 {
		goto bl
	}
	dd = 18
	ab = 7
	r = 0
	gk = m.G0
	f = gk - 32
	m.G0 = f
	gl = Fn21954(m, b, 9159072, dd)
	a = m.M
	if gl == r {
		s = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b + dd
	gm = Fn22198(m, f+28, f+20, 9352412)
	a = m.M
	if gm != 0 {
		s = r
		goto h
	}
	Fn22199(m, f+20)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(de) < uint32(ab) {
		s = r
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = df
	br = df
	ac = de
bm:
	gn = Fn21954(m, br, 8930517, ab)
	a = m.M
	if gn == 0 {
		goto y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(gp+ab))))
	if 44 < uint64(e6) {
		goto y
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(e6)%64)))&1 == 0 {
		goto y
	}
	s = 1
h:
	m.G0 = f + 32
	if s == 0 {
		c = d
		goto a
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gt&8 == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dk != 0 {
		goto bn
	}
	if l0 == 0 {
		goto o
	}
bo:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	if gw <= 0 {
		goto o
	}
	Fn21519(m, l1, l0, 8930473, 0)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto b
	}
o:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+124)))
	dl = 1
	gz = gy | dl
	*(*uint8)(unsafe.Add(a, uint32(l2)+124)) = uint8(gz)
	ad = l2 + 48
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+32)) = uint8(gA)
	Fn22167(m, l2+64)
	a = m.M
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+50)))
	gC = gB&254 | dl
	*(*uint8)(unsafe.Add(a, uint32(ad)+50)) = uint8(gC)
	c = d
	goto a
bl:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gh&8 == 0 {
		c = d
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dc != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bq
	Fn21517(m, l1, 8799780, I+-48)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto b
	}
	c = d
	goto a
bp:
	gi = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if gi <= 0 {
		c = d
		goto a
	}
	goto bq
br:
	s = r
	goto h
y:
	gq = Fn22184(m, f+28, f+12, ac, 44)
	a = m.M
	if gq != 0 {
		s = r
		goto h
	}
	gr = Fn22188(m, f+28, 44)
	a = m.M
	if gr != 0 {
		s = r
		goto h
	}
bs:
	dg = f + 28
	Fn22194(m, dg)
	a = m.M
	gs = Fn22188(m, dg, 44)
	a = m.M
	if gs == 0 {
		goto bs
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	di = dh - br
	if uint32(ac) < uint32(di) {
		s = r
		goto h
	}
	dj = ac - di
	if uint32(ab) <= uint32(dj) {
		br = dh
		ac = dj
		goto bm
	}
	goto br
bn:
	if l0 == 0 {
		goto o
	}
	gu = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if 0 < gu {
		goto bo
	}
	goto o
aQ:
	af = base.B2i32(b|bs == 0) & 1
	goto t
aR:
	bz = bs
	bA = bt
	bB = dm
	goto O
aT:
	af = 0
	goto t
aU:
	af = 1
	goto t
aV:
	dq = 17
	ag = 2
	t = 0
	gJ = m.G0
	g = gJ - 32
	m.G0 = g
	gK = Fn21954(m, b, 9158892, dq)
	a = m.M
	if gK == t {
		u = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b + dq
	gL = Fn22198(m, g+28, g+20, 9352412)
	a = m.M
	if gL != 0 {
		u = t
		goto i
	}
	Fn22199(m, g+20)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(dr) < uint32(ag) {
		u = t
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ds
	bC = ds
	ah = dr
bt:
	gM = Fn21954(m, bC, 9203884, ag)
	a = m.M
	if gM == 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(gN+ag))))
	if 44 < uint64(e7) {
		goto z
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(e7)%64)))&1 == 0 {
		goto z
	}
	u = 1
i:
	m.G0 = g + 32
	if l1 == 0 {
		c = d
		goto a
	}
	if u == 0 {
		c = d
		goto a
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gR&8 == 0 {
		c = d
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dx != 0 {
		goto bu
	}
	if l0 == 0 {
		c = d
		goto a
	}
bv:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+8))
	if gU <= 0 {
		c = d
		goto a
	}
	Fn21519(m, l1, l0, 9203841, 0)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto b
	}
	c = d
	goto a
bw:
	u = t
	goto i
z:
	gO = Fn22184(m, g+28, g+12, ah, 44)
	a = m.M
	if gO != 0 {
		u = t
		goto i
	}
	gP = Fn22188(m, g+28, 44)
	a = m.M
	if gP != 0 {
		u = t
		goto i
	}
bx:
	dt = g + 28
	Fn22194(m, dt)
	a = m.M
	gQ = Fn22188(m, dt, 44)
	a = m.M
	if gQ == 0 {
		goto bx
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dv = du - bC
	if uint32(ah) < uint32(dv) {
		u = t
		goto i
	}
	dw = ah - dv
	if uint32(ag) <= uint32(dw) {
		bC = du
		ah = dw
		goto bt
	}
	goto bw
bu:
	if l0 == 0 {
		c = d
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if 0 < gS {
		goto bv
	}
	c = d
	goto a
by:
	w = v
	goto f
u:
	g1 = Fn22184(m, h+28, h+12, aj, 44)
	a = m.M
	if g1 != 0 {
		w = v
		goto f
	}
	g2 = Fn22188(m, h+28, 44)
	a = m.M
	if g2 != 0 {
		w = v
		goto f
	}
bz:
	dB = h + 28
	Fn22194(m, dB)
	a = m.M
	g3 = Fn22188(m, dB, 44)
	a = m.M
	if g3 == 0 {
		goto bz
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dD = dC - bD
	if uint32(aj) < uint32(dD) {
		w = v
		goto f
	}
	dE = aj - dD
	if uint32(ai) <= uint32(dE) {
		bD = dC
		aj = dE
		goto aW
	}
	goto by
aX:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+124)))
	g5 = g4 | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+124)) = uint8(g5)
	if l1 == 0 {
		c = d
		goto a
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if g6&8 == 0 {
		c = d
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dF != 0 {
		goto bA
	}
	if l0 == 0 {
		c = d
		goto a
	}
bB:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	if g9 <= 0 {
		c = d
		goto a
	}
	Fn21519(m, l1, l0, 8798991, 0)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto b
	}
	c = d
	goto a
bA:
	if l0 == 0 {
		c = d
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if 0 < g7 {
		goto bB
	}
	c = d
	goto a
bC:
	y = x
	goto g
v:
	hg = Fn22184(m, i+28, i+12, al, 44)
	a = m.M
	if hg != 0 {
		y = x
		goto g
	}
	hh = Fn22188(m, i+28, 44)
	a = m.M
	if hh != 0 {
		y = x
		goto g
	}
bD:
	dJ = i + 28
	Fn22194(m, dJ)
	a = m.M
	hi = Fn22188(m, dJ, 44)
	a = m.M
	if hi == 0 {
		goto bD
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dL = dK - bE
	if uint32(al) < uint32(dL) {
		y = x
		goto g
	}
	dM = al - dL
	if uint32(ak) <= uint32(dM) {
		bE = dK
		al = dM
		goto aY
	}
	goto bC
aZ:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+124)))
	hk = hj | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+124)) = uint8(hk)
	if l1 == 0 {
		c = d
		goto a
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if hl&8 == 0 {
		c = d
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dN != 0 {
		goto bE
	}
	if l0 == 0 {
		c = d
		goto a
	}
bF:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	if ho <= 0 {
		c = d
		goto a
	}
	Fn21519(m, l1, l0, 8798942, 0)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto b
	}
	c = d
	goto a
bE:
	if l0 == 0 {
		c = d
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if 0 < hm {
		goto bF
	}
	c = d
	goto a
a0:
	dT = dO
	dU = 0
	goto a2
a3:
	if l0 == 0 {
		c = d
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if 0 < hv {
		goto a4
	}
	c = d
	goto a
R:
	b4 = 9159038
	d9 = 15
	if b == 0 {
		goto bG
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b5 == 0 {
		goto bH
	}
	b6 = b + 1
	b7 = b4
	b8 = d9
	ea = b5
bI:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[60]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[60]))))
	if hY != h0 {
		goto bJ
	}
	eb = 1
	b9 = b7 + eb
	ca = b8 - eb
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if as == 0 {
		cb = b9
		cc = as
		cd = ca
		goto S
	}
	ec = 1
	if b8 != ec {
		b6 = b6 + ec
		b7 = b9
		b8 = ca
		ea = as
		goto bI
	}
	cb = b9
	cc = as
	cd = ca
S:
	if cd == 0 {
		goto bK
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[60]))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[60]))))
	at = base.B2i32(h1 == h3)
A:
	if at != 0 {
		goto bL
	}
	ep = 11
	aw = 5
	z = 0
	h9 = m.G0
	j = h9 - 32
	m.G0 = j
	ia = Fn21954(m, b, 9158822, ep)
	a = m.M
	if ia == z {
		A = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = b + ep
	ib = Fn22198(m, j+28, j+20, 9352412)
	a = m.M
	if ib != 0 {
		A = z
		goto j
	}
	Fn22199(m, j+20)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(eq) < uint32(aw) {
		A = z
		goto j
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = er
	cg = er
	ax = eq
bM:
	ic = Fn21954(m, cg, 8799028, aw)
	a = m.M
	if ic == 0 {
		goto B
	}
	id = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(id+aw))))
	if 44 < uint64(fc) {
		goto B
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(fc)%64)))&1 == 0 {
		goto B
	}
	A = 1
j:
	m.G0 = j + 32
	if A != 0 {
		goto bN
	}
	ch = 9159072
	ew = 18
	if b == 0 {
		goto bO
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ci == 0 {
		goto bP
	}
	cj = b + 1
	ck = ch
	cl = ew
	ex = ci
bQ:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[60]))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[60]))))
	if ik != im {
		goto bR
	}
	ey = 1
	cm = ck + ey
	cn = cl - ey
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ay == 0 {
		co = cm
		cp = ay
		cq = cn
		goto T
	}
	ez = 1
	if cl != ez {
		cj = cj + ez
		ck = cm
		cl = cn
		ex = ay
		goto bQ
	}
	co = cm
	cp = ay
	cq = cn
T:
	if cq == 0 {
		goto bS
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[60]))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io)+uint32(_consts[60]))))
	az = base.B2i32(in == ip)
C:
	if az != 0 {
		goto bT
	}
	eL = 17
	aE = 5
	C = 0
	iJ = m.G0
	l = iJ - 32
	m.G0 = l
	iK = Fn21954(m, b, 9158816, eL)
	a = m.M
	if iK == C {
		D = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = b + eL
	iL = Fn22198(m, l+28, l+20, 9352412)
	a = m.M
	if iL != 0 {
		D = C
		goto k
	}
	Fn22199(m, l+20)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(eM) < uint32(aE) {
		D = C
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = eN
	cs = eN
	aF = eM
bU:
	iM = Fn21954(m, cs, 8799028, aE)
	a = m.M
	if iM == 0 {
		goto D
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(iN+aE))))
	if 44 < uint64(fe) {
		goto D
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(fe)%64)))&1 == 0 {
		goto D
	}
	D = 1
k:
	m.G0 = l + 32
	if D == 0 {
		goto bV
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+124)))
	iS = iR | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+124)) = uint8(iS)
bW:
	e = 0
	goto c
I:
	bT = 9159120
	d3 = 19
	if b == 0 {
		goto bX
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bU == 0 {
		goto bY
	}
	bV = b + 1
	bW = bT
	bX = d3
	d4 = bU
bZ:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[60]))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[60]))))
	if hH != hJ {
		goto b0
	}
	d5 = 1
	bY = bW + d5
	bZ = bX - d5
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if aq == 0 {
		b0 = bY
		b1 = aq
		b2 = bZ
		goto U
	}
	d6 = 1
	if bX != d6 {
		bV = bV + d6
		bW = bY
		bX = bZ
		d4 = aq
		goto bZ
	}
	b0 = bY
	b1 = aq
	b2 = bZ
U:
	if b2 == 0 {
		goto b1
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[60]))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[60]))))
	ar = base.B2i32(hK == hM)
E:
	if ar == 0 {
		goto R
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if hN != 407 {
		goto R
	}
	d7 = 1
	goto ag
ab:
	ap = base.B2i32(b|bJ == 0) & 1
	goto p
ac:
	bQ = bJ
	bR = bK
	bS = dZ
	goto H
ae:
	ap = 0
	goto p
af:
	ap = 1
	goto p
bX:
	ar = base.B2i32(b|bT == 0) & 1
	goto E
bY:
	b0 = bT
	b1 = bU
	b2 = d3
	goto U
b0:
	ar = 0
	goto E
b1:
	ar = 1
	goto E
ah:
	e = 27
	goto c
ai:
	if l0 == 0 {
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if 0 < hQ {
		goto aj
	}
	goto m
bV:
	E = 0
	eS = 9226089
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eT == 0 {
		goto b2
	}
	ct = b + 1
	G = eS
	cu = 6
	N = eT
b3:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if N != eU {
		aG = G
		aH = N
		goto F
	}
	if eU == 0 {
		aG = G
		aH = N
		goto F
	}
	if cu == 0 {
		aG = G
		aH = N
		goto F
	}
	cv = 1
	eV = G + cv
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if eW != 0 {
		ct = ct + cv
		G = eV
		cu = cu - cv
		N = eW
		goto b3
	}
	aG = eV
	aH = 0
F:
	eX = aG
	eY = aH
b4:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if eY-iT != 0 {
		e = E
		goto c
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if iU&254 != 48 {
		e = E
		goto c
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if iV != 32 {
		e = E
		goto c
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if 9 < uint32((eZ-48)&255) {
		e = E
		goto c
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if 9 < uint32((e0-48)&255) {
		e = E
		goto c
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if 9 < uint32((e1-48)&255) {
		e = E
		goto c
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32((iW-48)&255) < 10 {
		e = E
		goto c
	}
	e2 = eZ*100 + e0*10 + e1 - 5328
	*(*int32)(unsafe.Add(a, uint32(l1)+2248)) = e2
	*(*int32)(unsafe.Add(a, uint32(l1)+192)) = e2
	e = E
	goto c
bG:
	at = base.B2i32(b|b4 == 0) & 1
	goto A
bH:
	cb = b4
	cc = b5
	cd = d9
	goto S
bJ:
	at = 0
	goto A
bK:
	at = 1
	goto A
bL:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if uint32(ed-200) <= 99 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = b + 15
	ce = o + 44
	ef = l2 + 112
	h7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	L = h7
b6:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(eg != 32)&base.B2i32(eg != 9) == 0 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(ef))) = 0
	ei = 8
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((ej-58)&255) < 246 {
		cf = ei
		goto V
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[62]))))
	if ek == 0 {
		cf = ei
		goto V
	}
	el = ek
	av = L + 1
	cy = 0
b8:
	fa = base.I64_extend_i32_u(el) & 15
	i1 = base.I64_div_u_s(fa^9223372036854775806, int64(10))
	if i1 < cy {
		goto b9
	}
	fb = cy*10 + fa
	em = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if 246 <= uint32((em-58)&255) {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(ce))) = av
	*(*int64)(unsafe.Add(a, uint32(ef))) = fb
	cf = 0
V:
	eo = cf
cc:
	if eo == 0 {
		goto bW
	}
	Fn21514(m, l1, 8783318, 0)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto b
	}
	e = 8
	goto c
b5:
	au = 0
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if h4&8 == au {
		e = au
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ee != 0 {
		goto cd
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ed
	Fn21517(m, l1, 8799626, o+16)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto b
	}
	e = au
	goto c
cd:
	h5 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if h5 <= 0 {
		e = au
		goto c
	}
	goto ce
b7:
	eh = L + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eh
	L = eh
	goto b6
b9:
	eo = 7
	goto cc
ca:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[62]))))
	if en != 0 {
		el = en
		av = av + 1
		cy = fb
		goto b8
	}
	goto cb
cf:
	A = z
	goto j
B:
	ie = Fn22184(m, j+28, j+12, ax, 44)
	a = m.M
	if ie != 0 {
		A = z
		goto j
	}
	ig = Fn22188(m, j+28, 44)
	a = m.M
	if ig != 0 {
		A = z
		goto j
	}
cg:
	es = j + 28
	Fn22194(m, es)
	a = m.M
	ih = Fn22188(m, es, 44)
	a = m.M
	if ih == 0 {
		goto cg
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eu = et - cg
	if uint32(ax) < uint32(eu) {
		A = z
		goto j
	}
	ev = ax - eu
	if uint32(aw) <= uint32(ev) {
		cg = et
		ax = ev
		goto bM
	}
	goto cf
bN:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+124)))
	ij = ii | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+124)) = uint8(ij)
	e = 0
	goto c
bO:
	az = base.B2i32(b|ch == 0) & 1
	goto C
bP:
	co = ch
	cp = ci
	cq = ew
	goto T
bR:
	az = 0
	goto C
bS:
	az = 1
	goto C
bT:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if uint32(eA-200) <= 99 {
		goto ch
	}
	p = 0
	eC = 18
	aB = 7
	it = m.G0
	k = it - 32
	m.G0 = k
	iu = Fn21954(m, b, 9159072, eC)
	a = m.M
	if iu == p {
		B = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = b + eC
	iv = Fn22198(m, k+28, k+20, 9352412)
	a = m.M
	if iv != 0 {
		B = p
		goto l
	}
	Fn22199(m, k+20)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(eD) < uint32(aB) {
		B = p
		goto l
	}
	eE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = eE
	cr = eE
	aC = eD
ci:
	iw = Fn21954(m, cr, 8930517, aB)
	a = m.M
	if iw == 0 {
		goto G
	}
	ix = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(ix+aB))))
	if 44 < uint64(fd) {
		goto G
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17596481021441))>>(uint(fd)%64)))&1 == 0 {
		goto G
	}
	B = 1
l:
	m.G0 = k + 32
	if B == 0 {
		e = p
		goto c
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if iB&8 == 0 {
		goto W
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if eJ != 0 {
		goto cj
	}
ck:
	Fn21517(m, l1, 8930447, 0)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto b
	}
W:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+124)))
	eK = 1
	iF = iE | eK
	*(*uint8)(unsafe.Add(a, uint32(l2)+124)) = uint8(iF)
	aD = l2 + 48
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	iG = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+32)) = uint8(iG)
	Fn22167(m, l2+64)
	a = m.M
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+50)))
	iI = iH&254 | eK
	*(*uint8)(unsafe.Add(a, uint32(aD)+50)) = uint8(iI)
	e = p
	goto c
ch:
	aA = 0
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if iq&8 == aA {
		e = aA
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if eB != 0 {
		goto cl
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(o))) = eA
	Fn21517(m, l1, 8799675, o)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto b
	}
	e = aA
	goto c
cl:
	ir = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if ir <= 0 {
		e = aA
		goto c
	}
	goto cm
cn:
	B = p
	goto l
G:
	iy = Fn22184(m, k+28, k+12, aC, 44)
	a = m.M
	if iy != 0 {
		B = p
		goto l
	}
	iz = Fn22188(m, k+28, 44)
	a = m.M
	if iz != 0 {
		B = p
		goto l
	}
co:
	eF = k + 28
	Fn22194(m, eF)
	a = m.M
	iA = Fn22188(m, eF, 44)
	a = m.M
	if iA == 0 {
		goto co
	}
	eG = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eH = eG - cr
	if uint32(aC) < uint32(eH) {
		B = p
		goto l
	}
	eI = aC - eH
	if uint32(aB) <= uint32(eI) {
		cr = eG
		aC = eI
		goto ci
	}
	goto cn
cj:
	iC = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if iC <= 0 {
		goto W
	}
	goto ck
cp:
	D = C
	goto k
D:
	iO = Fn22184(m, l+28, l+12, aF, 44)
	a = m.M
	if iO != 0 {
		D = C
		goto k
	}
	iP = Fn22188(m, l+28, 44)
	a = m.M
	if iP != 0 {
		D = C
		goto k
	}
cq:
	eO = l + 28
	Fn22194(m, eO)
	a = m.M
	iQ = Fn22188(m, eO, 44)
	a = m.M
	if iQ == 0 {
		goto cq
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l)+28))
	eQ = eP - cs
	if uint32(aF) < uint32(eQ) {
		D = C
		goto k
	}
	eR = aF - eQ
	if uint32(aE) <= uint32(eR) {
		cs = eP
		aF = eR
		goto bU
	}
	goto cp
b2:
	eX = eS
	eY = 0
	goto b4
al:
	iY = *(*int32)(unsafe.Add(a, uint32(H)))
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(iY))) = uint8(iZ)
	goto am
}
func Fn22063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b6, b, h, b7, b8, an, f, b9, ca, ao, cb, cc, cd, ce, cf, ap int32
	var j, cg, ch, ci, cj, aq, ck, cl, cm, ar, cn, co, cp, cq, l, as int32
	var G, cr, at, cs, au, ct, av, aw, ax, cu, cv, ay, cw, az, aA, aB int32
	var cx, w, aC, e, d, cy, cz, cA, cB, aD, aE, aF, aG, q, aH, x int32
	var aI, H, aJ, I, aK, aL, J, aM, k, K, aN, aO, aP, r, aQ, i int32
	var aR, L, aS, aT, N, n, aU, aV, aW, s, aX, aY, aZ, a0, O, a1 int32
	var a2, a3, P, a4, y, a5, a6, Q, R, o, S, a7, a8, cC, T, U int32
	var a9, t, ba, V, bb, bc, bd, be, W, cD, z, X, bf, Y, bg, bh int32
	var Z, A, aa, ab, bi, bj, bk, bl, cE, cF, ac, bm, bn, bo, bp, bq int32
	var br, ad, cG, B, ae, bs, af, bt, bu, ag, C, ah, ai, bv, bw, bx int32
	var by, cH, cI, aj, bz, bA, c, bB, cJ, bC, cK, bD, cL, bE, bF, cM int32
	var bG, bH, bI, cN, u, bJ, cO, ak, bK, bL, bM, D, bN, bO, bP, bQ int32
	var E, bR, v, F, bS, cP, cQ, g, cR, bT, bU, cS, cT, bV, cU, cV int32
	var al, am, bW, bX, cW, p, cX, bY, cY, bZ, cZ, b0, b1, b2, c0, c1 int32
	var b3, c2, c3, c4, b4, b5, c5 int32
	var c6, c7 int64
	b6 = m.G0
	b = b6 - 592
	m.G0 = b
	base.MemoryFill(m, b+100, int32(0), int32(484))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 2147483647
	h = Fn21540(m, l0, 8631999)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	if h == 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+296))
	an = l1 + 1704
r:
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	if f != 0 {
		goto s
	}
t:
	if f == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if ap != cg {
		goto v
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+71)))
	ar = 1
	cn = cm - ar
	*(*uint8)(unsafe.Add(a, uint32(f)+71)) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f)+69)))
	cp = co | ar
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	l = 0
	as = f + 71
	G = cq
w:
	if l2 != 0 {
		goto x
	}
	if uint32(G-300) <= 4294967195 {
		goto y
	}
	w = 12
	aC = h + 276
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	d = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if uint32(d) < uint32(w) {
		goto z
	}
	if e == 0 {
		k = w
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cy != 0 {
		k = w
		goto d
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cz != 0 {
		k = w
		goto d
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	switch cA & 15 {
	case 0:
		goto A
	default:
	case 3:
		k = 14
		goto d
	}
	k = 8
d:
	*(*int32)(unsafe.Add(a, uint32(j+l<<2)+8)) = k
	bB = k
B:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cJ&8 == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bC != 0 {
		goto C
	}
D:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+300))
	cL = *(*int32)(unsafe.Add(a, uint32(bB<<2)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL
	if bD == 28 {
		goto E
	}
	bE = 8641315
F:
	if bD == 1 {
		goto G
	}
	bF = bE
H:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	Fn21517(m, l0, 8574057, b+32)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b4 == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b5 == -1 {
		goto l
	}
	Fn21974(m, b4+48, b5)
	a = m.M
l:
	Fn21539(m, l0, 8631999)
	a = m.M
	c5 = m.ExcPending
	if c5 == 0 {
		m.G0 = b + 592
		return
	}
c:
	return
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if b9 != b8 {
		an = f
		goto r
	}
	goto t
u:
	if l1 == 0 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ca&8 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ao != 0 {
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, _consts[64]))
	if cd <= 0 {
		goto b
	}
J:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+296))
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	Fn21525(m, l1, 8800147, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	goto b
I:
	cb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if cb <= 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, _consts[64]))
	if 0 < cc {
		goto J
	}
	goto b
v:
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ap == ch {
		cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+71)))
		aq = 1
		ck = cj - aq
		*(*uint8)(unsafe.Add(a, uint32(f)+71)) = uint8(ck)
		cl = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
		l = aq
		as = f + 71
		G = cl
		goto w
	}
	Fn21514(m, l1, 8818153, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(j+l<<2)+8)) = 15
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cr&8 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if at != 0 {
		goto K
	}
L:
	au = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if uint32(l2) <= 101 {
		goto M
	}
	av = 8590163
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	if au == 28 {
		goto O
	}
	aw = 8641315
P:
	if au == 1 {
		goto Q
	}
	ax = aw
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	Fn21517(m, l0, 8571921, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	goto b
K:
	cs = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if cs <= 0 {
		goto b
	}
	goto L
M:
	ct = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[65])))
	av = ct
	goto N
O:
	aw = 9137606
	goto P
Q:
	ax = 9137951
	goto R
y:
	*(*int32)(unsafe.Add(a, uint32(j+l<<2)+8)) = 15
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cv&8 == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ay != 0 {
		goto S
	}
T:
	az = *(*int32)(unsafe.Add(a, uint32(h)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	if az == 28 {
		goto U
	}
	aA = 8641315
V:
	if az == 1 {
		goto W
	}
	aB = aA
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	Fn21517(m, l0, 8955773, b+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	goto b
S:
	cw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if cw <= 0 {
		goto b
	}
	goto T
U:
	aA = 9137606
	goto V
W:
	aB = 9137951
	goto X
Y:
	bG = j + l<<2
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if bH != 1 {
		goto Z
	}
	bI = 8
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if cN == 0 {
		goto e
	}
	u = bI + f
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bJ != 0 {
		goto ab
	}
ac:
	ak = b + 100
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+20)))
	D = 0
	bN = Fn28022(m, bL)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(ak)+480))
	if bO <= D {
		goto ad
	}
	bQ = bN + 1
	E = ak
	bR = bO
	v = D
	F = D
	bS = D
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	if cP != 28 {
		goto af
	}
	al = bR
	am = v
	bW = F
ag:
	bX = bS + 1
	if bX < al {
		E = E + 20
		bR = al
		v = am
		F = bW
		bS = bX
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	p = 0
m:
	if p == 0 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cX&8 == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bY != 0 {
		goto ah
	}
ai:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if uint32(p) <= 101 {
		goto aj
	}
	b0 = 8590163
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	if bZ == 28 {
		goto al
	}
	b1 = 8641315
am:
	if bZ == 1 {
		goto an
	}
	b2 = b1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	Fn21517(m, l0, 8572516, b - -64)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(bG+8))) = 16
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = p
e:
	if l0 == 0 {
		goto b
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if c1&8 == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if b3 != 0 {
		goto ap
	}
n:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	Fn21517(m, l0, 8635725, b+48)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(j+l<<2)+8)) = c
	if l0 == 0 {
		goto b
	}
	bB = c
	goto B
o:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	aO = 8
	aP = aN<<(uint(aO)%32) | int32(uint32(aN)>>(uint(aO)%32))
	if aP&65535 != 0 {
		goto aq
	}
	V = K
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = V
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	bc = 8
	bd = bb<<(uint(bc)%32) | int32(uint32(bb)>>(uint(bc)%32))
	if bd&65535 != 0 {
		goto as
	}
	bn = V
at:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	bp = 8
	bq = bo<<(uint(bp)%32) | int32(uint32(bo)>>(uint(bp)%32))
	if bq&65535 != 0 {
		goto au
	}
	bA = bn
av:
	if bA == d {
		goto Y
	}
	c = 7
	goto a
z:
	k = 4
	goto d
A:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+300))
	aD = 12
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aF = 8
	aG = aE<<(uint(aF)%32) | int32(uint32(aE)>>(uint(aF)%32))
	if aG&65535 == 0 {
		K = aD
		goto o
	}
	q = aD
	aH = aG
p:
	x = 2
	aI = q + 1
	if uint32(d) < uint32(aI) {
		c = x
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q+e))))
	aJ = H & 192
	if aJ != 0 {
		goto aw
	}
	I = aI + H
	if uint32(d) < uint32(I) {
		c = x
		goto a
	}
	if H != 0 {
		q = I
		goto p
	}
	aL = I
ax:
	J = aL + 4
	if uint32(d) < uint32(J) {
		c = x
		goto a
	}
	aM = aH - 1
	if aM&65535 != 0 {
		q = J
		aH = aM
		goto p
	}
	K = J
	goto o
ay:
	aK = q + 2
	if uint32(d) < uint32(aK) {
		c = x
		goto a
	}
	aL = aK
	goto ax
aw:
	if aJ == 192 {
		goto ay
	}
	c = 1
	goto a
aq:
	r = K
	aQ = aP
q:
	i = 2
	aR = r + 1
	if uint32(d) < uint32(aR) {
		c = i
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	aS = L & 192
	if aS != 0 {
		goto az
	}
	N = aR + L
	if uint32(d) < uint32(N) {
		c = i
		goto a
	}
	if L != 0 {
		r = N
		goto q
	}
	n = N
aA:
	aU = n + 2
	if uint32(d) < uint32(aU) {
		c = i
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(n+e))))
	aW = 8
	s = (aV<<(uint(aW)%32) | int32(uint32(aV)>>(uint(aW)%32))) & 65535
	if s == 5 {
		goto g
	}
	if s == 39 {
		goto g
	}
	if s == cB {
		goto g
	}
	c = 9
	goto a
aB:
	V = R
	goto ar
az:
	if aS != 192 {
		goto aC
	}
	aT = r + 2
	if uint32(aT) <= uint32(d) {
		n = aT
		goto aA
	}
	c = i
	goto a
aC:
	c = 1
	goto a
g:
	aX = n + 4
	if uint32(d) < uint32(aX) {
		c = i
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aU+e))))
	aZ = 8
	if (aY<<(uint(aZ)%32)|int32(uint32(aY)>>(uint(aZ)%32)))&65535 != 1 {
		goto aD
	}
	a0 = n + 8
	if uint32(d) < uint32(a0) {
		c = i
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+aX)))
	a1 = 8
	a2 = int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(a1)%32)) ^ base.I32_rotr(O, a1)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if uint32(a2) < uint32(a3) {
		goto aE
	}
	P = a3
aF:
	if 86400 <= uint32(P) {
		goto aG
	}
	a4 = P
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = a4
	y = n + 10
	if uint32(d) < uint32(y) {
		c = i
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e+a0))))
	a6 = 8
	Q = (a5<<(uint(a6)%32) | int32(uint32(a5)>>(uint(a6)%32))) & 65535
	R = y + Q
	if uint32(d) < uint32(R) {
		c = i
		goto a
	}
	o = b + 100
	if s != 28 {
		goto aI
	}
	if Q != 16 {
		t = 6
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+480))
	if 23 < T {
		goto i
	}
	U = o + T*20
	*(*int32)(unsafe.Add(a, uint32(U))) = 28
	a9 = y + e
	c6 = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(o)+480)) = T + 1
i:
	t = 0
h:
	if t != 0 {
		c = t
		goto a
	}
	ba = aQ - 1
	if ba&65535 != 0 {
		r = R
		aQ = ba
		goto q
	}
	goto aB
aD:
	c = 10
	goto a
aE:
	P = a2
	goto aF
aG:
	a4 = 86400
	goto aH
aI:
	if s != 1 {
		goto i
	}
	if Q != 4 {
		t = 6
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+480))
	if 23 < S {
		goto i
	}
	a7 = o + S*20
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	cC = *(*int32)(unsafe.Add(a, uint32(y+e)))
	*(*int32)(unsafe.Add(a, uint32(o)+480)) = S + a8
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cC
	t = 0
	goto h
as:
	be = bd
aJ:
	W = b + 588
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	z = cD
aK:
	X = 2
	bf = z + 1
	if uint32(d) < uint32(bf) {
		A = X
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	bg = Y & 192
	if bg != 0 {
		goto aL
	}
	Z = Y + bf
	if uint32(d) < uint32(Z) {
		A = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = Z
	if Y != 0 {
		z = Z
		goto aK
	}
aM:
	A = 0
j:
	aa = A
aN:
	if aa != 0 {
		c = aa
		goto a
	}
	ab = 2
	bi = *(*int32)(unsafe.Add(a, uint32(b)+588))
	bj = bi + 8
	if uint32(d) < uint32(bj) {
		c = ab
		goto a
	}
	bk = bi + 10
	if uint32(d) < uint32(bk) {
		c = ab
		goto a
	}
	bl = bj + e
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+1))))
	ac = cE<<8 | cF + bk
	if uint32(d) < uint32(ac) {
		c = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ac
	bm = be - 1
	if bm&65535 != 0 {
		be = bm
		goto aJ
	}
	bn = ac
	goto at
aL:
	if bg != 192 {
		goto aO
	}
	bh = z + 2
	if uint32(d) < uint32(bh) {
		A = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bh
	goto aM
aO:
	aa = 1
	goto aN
au:
	br = bq
aP:
	ad = b + 588
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = cG
aQ:
	ae = 2
	bs = B + 1
	if uint32(d) < uint32(bs) {
		C = ae
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+B))))
	bt = af & 192
	if bt != 0 {
		goto aR
	}
	ag = af + bs
	if uint32(d) < uint32(ag) {
		C = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag
	if af != 0 {
		B = ag
		goto aQ
	}
aS:
	C = 0
k:
	ah = C
aT:
	if ah != 0 {
		c = ah
		goto a
	}
	ai = 2
	bv = *(*int32)(unsafe.Add(a, uint32(b)+588))
	bw = bv + 8
	if uint32(d) < uint32(bw) {
		c = ai
		goto a
	}
	bx = bv + 10
	if uint32(d) < uint32(bx) {
		c = ai
		goto a
	}
	by = bw + e
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(by+1))))
	aj = cH<<8 | cI + bx
	if uint32(d) < uint32(aj) {
		c = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aj
	bz = br - 1
	if bz&65535 != 0 {
		br = bz
		goto aP
	}
	bA = aj
	goto av
aR:
	if bt != 192 {
		goto aU
	}
	bu = B + 2
	if uint32(d) < uint32(bu) {
		C = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	goto aS
aU:
	ah = 1
	goto aT
C:
	cK = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if cK <= 0 {
		goto b
	}
	goto D
E:
	bE = 9137606
	goto F
G:
	bF = 9137951
	goto H
Z:
	if bH != 28 {
		goto e
	}
	bI = 12
	goto aa
ab:
	Fn21426(m, bJ)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto ac
ad:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	p = bP
	goto m
aV:
	Fn21426(m, v)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	p = 27
	goto m
af:
	cQ = *(*int32)(unsafe.Add(a, _consts[66]))
	g = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, 1, bN+49)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto c
	}
	if g == 0 {
		goto aV
	}
	bT = g + 48
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 32
	if bQ != 0 {
		goto aW
	}
aX:
	if F != 0 {
		goto aY
	}
aZ:
	if v != 0 {
		goto a0
	}
	bU = g
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 25769803777
	cS = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+32)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cS
	bV = 8
	cU = (bM<<(uint(bV)%32) | int32(uint32(bM)>>(uint(bV)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(cU)
	cV = *(*int32)(unsafe.Add(a, uint32(ak)+480))
	al = cV
	am = bU
	bW = g
	goto ag
aW:
	base.MemoryCopy(m, bT, bL, bQ)
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = g
	goto aZ
a0:
	bU = v
	goto a1
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if cY <= 0 {
		goto f
	}
	goto ai
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[65])))
	b0 = cZ
	goto ak
al:
	b1 = 9137606
	goto am
an:
	b2 = 9137951
	goto ao
ap:
	c2 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if c2 <= 0 {
		goto b
	}
	goto n
	goto n
}
func Fn23612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, fw, q, fx, W, a2, X, A, fy, fz, b, j, r, fA, Y, cj int32
	var c, fB, o, au, av, ck, cl, Z, fC, a3, fD, cm, cn, co, h, aa int32
	var cp, B, fE, fF, aw, cq, fG, cr, a4, a5, fH, cs, ct, C, fI, cu int32
	var a6, a7, fJ, cv, cw, a8, ab, D, fK, a9, ba, cx, fL, fM, fN, cy int32
	var E, fO, bb, F, fP, fQ, fR, fS, fT, fU, fV, fW, fX, v, w, x int32
	var fY, G, H, ac, cz, cA, cB, cC, cD, fZ, I, ax, cE, f0, y, ay int32
	var J, bc, cF, cG, f1, k, az, f2, cH, aA, K, aB, aC, bd, cI, be int32
	var aD, bf, cJ, f3, cK, f4, cL, f5, f6, bg, ad, cM, bh, cN, cO, bi int32
	var bj, f7, f8, cP, cQ, cR, cS, cT, cU, cV, L, aE, aF, aG, bk, cW int32
	var bl, aH, bm, cX, f9, cY, ga, cZ, gb, gc, bn, ae, c0, bo, c1, c2 int32
	var bp, bq, gd, ge, c3, c4, c5, c6, c7, c8, c9, af, br, da, db, dc int32
	var dd, de, df, dg, dh, di, ag, bs, aI, bt, dj, dk, dl, bu, N, dm int32
	var dn, do, bv, dp, i, dq, bw, dr, p, ds, s, dt, gf, du, gg, dv int32
	var gh, dw, gi, dx, gj, dy, gk, dz, gl, gm, dA, dB, dC, gn, dD, gp int32
	var dE, bx, gq, gr, aJ, ah, dF, gs, gt, dG, aK, gu, dH, dI, dJ, by int32
	var dK, aL, ai, bz, bA, d, dL, aj, ak, gv, al, dM, bB, bC, am, bD int32
	var dN, gw, gx, O, dO, gy, dP, dQ, gz, aM, bE, dR, dS, bF, dT, aN int32
	var dU, bG, aO, an, ao, dV, gA, gB, dW, dX, dY, P, dZ, gC, d0, d1 int32
	var gD, aP, bH, aQ, ap, d2, d3, aR, gE, bI, bJ, d4, d5, bK, d6, aS int32
	var d7, d8, d9, bL, gF, bM, ea, eb, gG, ec, aq, e, bN, bO, bP, ed int32
	var Q, gH, bQ, f, gI, gJ, g, aT, R, bR, ee, bS, bT, ef, gK, bU int32
	var eg, eh, ei, ej, ek, el, l, n, em, gL, en, gM, eo, gN, ep, gO int32
	var eq, gP, er, gQ, es, gR, et, gS, aU, eu, gT, gU, gV, gW, ev, aV int32
	var aW, ew, ex, ey, bV, ez, gX, bW, eA, gY, gZ, S, eB, eC, g0, eD int32
	var eE, g1, eF, eG, g2, eH, eI, g3, eJ, aX, eK, eL, eM, eN, eO, eP int32
	var bX, eQ, g4, eR, bY, eS, eT, eU, eV, ar, bZ, eW, as, at, b0, eX int32
	var eY, eZ, T, e0, e1, e2, b1, e3, b2, b3, g5, e4, e5, e6, e7, e8 int32
	var e9, aY, t, u, fa, g6, fb, g7, fc, g8, fd, g9, fe, ha, ff, hb int32
	var fg, hc, aZ, hd, fh, fi, he, b4, hf, fj, b5, hg, a0, fk, fl, fm int32
	var hh, fn, hi, hj, b6, b7, b8, fo, fp, b9, hk, ca, fq, fr, hl, hm int32
	var hn, ho, cb, cc, cd, hp, hq, hr, U, hs, ce, ht, hu, hv, hw, hx int32
	var hy, hz, cf, hA, a1, hB, hC, hD, cg int32
	var hE, hF, hG, V, fs, ch, hH, ft, fu, fv, hI, ci int64
	_, _ = fY, gv
	z = 0
	fw = m.G0
	q = fw - 96
	m.G0 = q
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if fx == z {
		cg = q
		goto l
	}
	W = q + 8
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(W))) = q + 20
	X = q + 68
	*(*uint8)(unsafe.Add(a, uint32(X)+24)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(X))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = a2
	A = Fn23609(m, l0, W, l2)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fz {
		a1 = q
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = A + 60
	fA = m.G0
	Y = fA - 16
	m.G0 = Y
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cj
	c = Y + 12
	fB = m.G0
	o = fB - 256
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+252)) = cj
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ck = (au ^ av) & 128
	cl = av | au
	if cl&112 != 0 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w < v {
		goto z
	}
	x = w
A:
	fY = base.B2i32(v < w)
	if v < w {
		goto B
	}
	G = b
C:
	if v < w {
		goto D
	}
	H = j
E:
	if v < w {
		goto F
	}
	ac = w
G:
	if 3 <= ac {
		goto H
	}
	if x <= 49 {
		goto I
	}
	dD = x
J:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[67]))))
	dE = dD + gp
	if 146 <= uint32(dE) {
		goto K
	}
	aJ = x
	ah = o
	dF = z
L:
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(gs)
	if aJ <= 49 {
		goto M
	}
	dG = aJ
N:
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if aK <= 49 {
		goto O
	}
	dH = aK
P:
	dI = 9
	dJ = G + dI
	by = H + dI
	dK = 0
	aL = 1
	ai = dK
	bz = dK
Q:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ai+by))))
	if bA != 0 {
		goto R
	}
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+ah))) = uint8(gF)
	bM = aL + 1
S:
	ea = 1
	eb = ai + ea
	if uint32(by+eb) < uint32(by+dH) {
		aL = bM
		ai = eb
		bz = bz - ea
		goto Q
	}
	ec = bM
T:
	aq = ec
	e = ah
	bN = dF
	bO = z
	bP = z
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ck)
	if uint32(aq+e-1) < uint32(e) {
		f = aq
		goto i
	}
	ed = e - 1
	Q = aq
U:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ed))))
	if gH != 0 {
		f = Q
		goto i
	}
	if Q == 1 {
		f = Q
		goto i
	}
	bQ = Q - 1
	if uint32(e) <= uint32(ed+bQ) {
		Q = bQ
		goto U
	}
	f = bQ
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	gI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gI + gJ
	g = o + 252
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	R = f - aT
	if R <= 0 {
		goto V
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gV + R
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gW | 2048
	ev = 1
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV <= ev {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	if aT < 0 {
		goto e
	}
	aW = ev
X:
	if R == 1 {
		ar = e
		bZ = aW
		eW = 0
		goto Y
	}
	ew = f + (aT ^ -1)
	ex = 3
	ey = ew & ex
	if uint32(ex) <= uint32(R-2) {
		goto Z
	}
	eN = e
	eO = aW
aa:
	eP = ey
	bX = eN
	eQ = eO
ab:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if g4 != 0 {
		goto ac
	}
	bY = eQ
ad:
	eS = 1
	eT = eP - eS
	if eT != 0 {
		eP = eT
		bX = bX + eS
		eQ = bY
		goto ab
	}
	eU = bY
ae:
	eV = R - 1
	ar = e + eV
	bZ = eU
	eW = eV
Y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = R - eW
	b0 = at - 1
	if b0 == 0 {
		goto af
	}
	fi = b0 << 2
	he = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[68])))
	b4 = int32(uint32(he*int32(uint32(as)>>(uint(b0)%32))) >> 17)
	hf = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[69])))
	if b4*hf != as {
		goto ag
	}
	fj = bZ
ah:
	b5 = int32(uint32(b4*6554) >> 16)
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b5*-10+b4)+uint32(_consts[70]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = fj + hg
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 <= 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	fk = 1 - at
	if a0-fk <= 0 {
		goto b
	}
	fl = 1
	fm = 2
	hh = *(*int32)(unsafe.Add(a, uint32(fk<<(uint(fm)%32))+uint32(_consts[69])))
	fn = at << (uint(fm) % 32)
	hi = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[69])))
	hj = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[68])))
	b6 = ar + fl
	b7 = b + 9
	b8 = a0 - fl
	fo = b5
ai:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	b9 = int32(uint32(int32(uint32(fp)>>(uint(at)%32))*hj) >> 17)
	hk = (fp-b9*hi)*hh + fo
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(hk)
	if b8 <= 0 {
		goto b
	}
	ca = 1
	fq = b7 + ca
	*(*uint8)(unsafe.Add(a, uint32(fq))) = uint8(b9)
	fr = b8 - ca
	if 0 < at+fr {
		b6 = b6 + ca
		b7 = fq
		b8 = fr
		fo = b9
		goto ai
	}
b:
	hm = *(*int32)(unsafe.Add(a, uint32(g)))
	if hm == 0 {
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hn | 32
f:
	Fn23944(m, b, r, o+252, c)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	cb = bN
	cc = bO
	cd = bP
aj:
	if cb != 0 {
		goto ak
	}
al:
	if cc != 0 {
		goto am
	}
an:
	if cd == 0 {
		goto c
	}
	Fn25474(m, cd)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
c:
	m.G0 = o + 256
	U = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if U != 0 {
		goto ao
	}
ap:
	m.G0 = Y + 16
	hu = *(*int32)(unsafe.Add(a, uint32(A)+80))
	if hu != 0 {
		goto aq
	}
ar:
	hv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hv {
		a1 = q
		goto m
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if hw == 1 {
		goto as
	}
at:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cf
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ci
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ci
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(cf)
	Fn23615(m, l0, A, l2)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	a1 = q
m:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if hB == 0 {
		cg = a1
		goto l
	}
	hC = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn25474(m, hC)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	cg = a1
l:
	m.G0 = cg + 96
	return
a:
	return
y:
	if cl&48 != 0 {
		goto au
	}
	if av&64 != 0 {
		goto j
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if fR != 0 {
		goto j
	}
	if av&48 != 0 {
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)))
	if fS == 1 {
		goto av
	}
j:
	if au&64 != 0 {
		goto g
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if fT != 0 {
		goto g
	}
	if au&48 != 0 {
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, uint32(j)))
	if fU != 1 {
		goto g
	}
av:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fV | 128
	goto c
au:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Z&16 != 0 {
		goto aw
	}
	if j == 0 {
		h = b
		aa = Z
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a3&16 != 0 {
		goto ax
	}
	cm = Z & 32
	if cm != 0 {
		goto ay
	}
	cn = a3
az:
	if cm != 0 {
		goto aA
	}
	co = j
aB:
	h = co
	aa = cn
k:
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if cp <= B {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aa)
	C = b + 9
	if B <= 49 {
		goto aD
	}
	cu = B
aE:
	a6 = C
	a7 = h + 9
aF:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(fJ)
	cv = 1
	cw = a6 + cv
	if uint32(cw) < uint32(C+cu) {
		a6 = cw
		a7 = a7 + cv
		goto aF
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 49 < a8 {
		F = a8
		goto d
	}
	ab = a8
aG:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[67]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D <= ab {
		goto h
	}
	if ab <= 0 {
		goto aH
	}
	a9 = 1
	ba = D + C - a9
	cx = ab - D + a9
	if cx != a9 {
		goto aI
	}
aJ:
	if uint32(ba) < uint32(C) {
		goto aK
	}
	cy = b + 8
	E = D
aL:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(E+cy))))
	if fO != 0 {
		F = E
		goto d
	}
	if E == 1 {
		F = E
		goto d
	}
	bb = E - 1
	if uint32(C) <= uint32(cy+bb) {
		E = bb
		goto aL
	}
	F = bb
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	fQ = fP&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fQ)
	goto c
aw:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fC | 1073741952
	h = b
	aa = Z
	goto k
ax:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fD | 1073741952
	h = j
	aa = a3
	goto k
ay:
	cn = Z
	goto az
aA:
	co = b
	goto aB
aC:
	if b == h {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	fE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(fF)
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw < 2 {
		goto h
	}
	cq = 10
	if uint32(aw) <= 49 {
		goto aM
	}
	cr = aw
aN:
	a4 = h + cq
	a5 = b + cq
aO:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(fH)
	cs = 1
	ct = a4 + cs
	if uint32(ct) < uint32(cr+(h+9)) {
		a4 = ct
		a5 = a5 + cs
		goto aO
	}
	goto h
aM:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[67]))))
	cr = fG
	goto aN
aD:
	if B == 0 {
		ab = B
		goto aG
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[67]))))
	cu = fI
	goto aE
aH:
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(fK)
	F = 1
	goto d
aI:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	fM = *(*int32)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[69])))
	fN = base.I32_rem_u_s(fL, fM)
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(fN)
	goto aJ
aK:
	F = D
	goto d
g:
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(fW)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	fX = ck | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fX)
	goto c
z:
	x = v
	goto A
B:
	G = j
	goto C
D:
	H = b
	goto E
F:
	ac = v
	goto G
H:
	cz = 8
	cA = 9
	cB = base.I32_div_u_s(ac+cz, cA)
	cC = base.I32_div_s(x+cz, cA)
	if 91 <= x {
		goto aP
	}
	I = o + 208
	ax = z
aQ:
	if 91 <= uint32(ac) {
		goto aR
	}
	y = o + 160
	ay = z
aS:
	J = cB + cC
	bc = base.I32_div_s(J+7, int32(8))
	cF = (J + bc) << 3
	if cF < 161 {
		goto aT
	}
	cG = Fn25472(m, cF)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	k = cG
	az = cG
aU:
	if I == 0 {
		goto p
	}
	if y == 0 {
		goto p
	}
	if k != 0 {
		goto aV
	}
p:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f2 | 16
	cb = az
	cc = ay
	cd = ax
	goto aj
aP:
	cD = Fn25472(m, cC<<2)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	I = cD
	ax = cD
	goto aQ
aR:
	cE = Fn25472(m, cB<<2)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	y = cE
	ay = cE
	goto aS
aT:
	k = o
	az = 0
	goto aU
aV:
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < cH {
		goto aW
	}
	cU = I
aX:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < cV {
		goto aY
	}
	c8 = y
aZ:
	c9 = 3
	af = bc<<(uint(c9)%32) + k
	br = c8 - 4
	da = J << (uint(c9) % 32)
	if J <= 0 {
		goto q
	}
	db = bc << 3
	dc = db + k
	dd = dc + da
	de = dc + 8
	if uint32(de) < uint32(dd) {
		goto a0
	}
	df = de
a1:
	dg = (k^-1+df-db)&-8 + 8
	if dg == 0 {
		goto q
	}
	base.MemoryFill(m, af, int32(0), dg)
q:
	dh = da + af
	if uint32(y) <= uint32(br) {
		goto a2
	}
a3:
	if J <= 0 {
		goto a4
	}
	i = k
	dq = k
	bw = af
a5:
	dr = 8
	p = *(*int32)(unsafe.Add(a, uint32(bw)))
	ds = base.I32_div_u_s(p, int32(100000000))
	*(*uint8)(unsafe.Add(a, uint32(i+dr))) = uint8(ds)
	s = 246
	dt = base.I32_div_u_s(p, int32(10000000))
	gf = ds*s + dt
	*(*uint8)(unsafe.Add(a, uint32(i+7))) = uint8(gf)
	du = base.I32_div_u_s(p, int32(1000000))
	gg = dt*s + du
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(gg)
	dv = base.I32_div_u_s(p, int32(100000))
	gh = du*s + dv
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(gh)
	dw = base.I32_div_u_s(p, int32(10000))
	gi = dv*s + dw
	*(*uint8)(unsafe.Add(a, uint32(i+4))) = uint8(gi)
	dx = base.I32_div_u_s(p, int32(1000))
	gj = dw*s + dx
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(gj)
	dy = base.I32_div_u_s(p, int32(100))
	gk = dx*s + dy
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(gk)
	dz = base.I32_div_u_s(p, int32(10))
	gl = dy*s + dz
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(gl)
	gm = p + dz*s
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gm)
	dA = 9
	dB = dq + dA
	dC = bw + dr
	if uint32(dC) < uint32(dh) {
		i = i + dA
		dq = dB
		bw = dC
		goto a5
	}
	aq = dB - k
	e = k
	bN = az
	bO = ay
	bP = ax
	goto n
aW:
	aA = G + 9
	K = I
	aB = cH
a6:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	bd = aB - 1
	if bd == aC {
		goto a7
	}
	cI = 8
	if uint32(cI) <= uint32(bd) {
		goto a8
	}
	be = bd
a9:
	aD = 23917152
	bf = 0
	cJ = aC
ba:
	f3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	cK = bf + aA
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	cL = cJ + f3*f4
	*(*int32)(unsafe.Add(a, uint32(K))) = cL
	f5 = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cK+1))))
	bg = cL + f5*f6
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	ad = bf + 2
	if (be+1)&30 != ad {
		aD = aD + 8
		bf = ad
		cJ = bg
		goto ba
	}
	cM = ad + aA
	bh = aB - ad
	if be&1 != 0 {
		goto bb
	}
	cN = ad
	cO = bg
	bi = cM
	bj = bh
bc:
	f7 = *(*int32)(unsafe.Add(a, uint32(cN<<2)+uint32(_consts[69])))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*int32)(unsafe.Add(a, uint32(K))) = cO + f7*f8
	cP = 1
	cQ = bj
	cR = bi + cP
	cS = bj - cP
bd:
	cT = K + 4
	if 1 < cQ {
		aA = cR
		K = cT
		aB = cS
		goto a6
	}
	cU = cT
	goto aX
bb:
	cQ = bh + 1
	cR = cM
	cS = bh
	goto bd
a7:
	cN = 0
	cO = aC
	bi = aA
	bj = aB
	goto bc
a8:
	be = cI
	goto a9
aY:
	L = y
	aE = H + 9
	aF = cV
be:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	bk = aF - 1
	if bk == aG {
		goto bf
	}
	cW = 8
	if uint32(cW) <= uint32(bk) {
		goto bg
	}
	bl = bk
bh:
	aH = 23917152
	bm = 0
	cX = aG
bi:
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	cY = bm + aE
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	cZ = cX + f9*ga
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	gb = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cY+1))))
	bn = cZ + gb*gc
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	ae = bm + 2
	if (bl+1)&30 != ae {
		aH = aH + 8
		bm = ae
		cX = bn
		goto bi
	}
	c0 = ae + aE
	bo = aF - ae
	if bl&1 != 0 {
		goto bj
	}
	c1 = ae
	c2 = bn
	bp = c0
	bq = bo
bk:
	gd = *(*int32)(unsafe.Add(a, uint32(c1<<2)+uint32(_consts[69])))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*int32)(unsafe.Add(a, uint32(L))) = c2 + gd*ge
	c3 = 1
	c4 = bq
	c5 = bp + c3
	c6 = bq - c3
bl:
	c7 = L + 4
	if 1 < c4 {
		L = c7
		aE = c5
		aF = c6
		goto be
	}
	c8 = c7
	goto aZ
bj:
	c4 = bo + 1
	c5 = c0
	c6 = bo
	goto bl
bf:
	c1 = 0
	c2 = aG
	bp = aE
	bq = aF
	goto bk
bg:
	bl = cW
	goto bh
a0:
	df = dd
	goto a1
a2:
	di = cU - 4
	ag = y
	bs = 18
bm:
	if uint32(I) <= uint32(di) {
		goto bn
	}
bo:
	dk = 1
	dl = base.B2i32(ag != br) & base.B2i32(dk < bs)
	if dl != 0 {
		goto bp
	}
	bu = 18
bq:
	if dl != 0 {
		bv = bu
		goto r
	}
	if J <= 0 {
		bv = bu
		goto r
	}
	N = af
br:
	V = *(*int64)(unsafe.Add(a, uint32(N)))
	if 1000000000 <= uint64(V) {
		goto bs
	}
bt:
	do = N + 8
	if uint32(do) < uint32(dh) {
		N = do
		goto br
	}
	bv = 18
r:
	dp = ag + 4
	if uint32(dp) <= uint32(br) {
		ag = dp
		bs = bv
		goto bm
	}
	goto a3
bn:
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	aI = af + (ag-y)<<1
	bt = I
bu:
	hF = *(*int64)(unsafe.Add(a, uint32(aI)))
	hG = int64(*(*uint32)(unsafe.Add(a, uint32(bt))))
	*(*int64)(unsafe.Add(a, uint32(aI))) = hF + hE*hG
	dj = bt + 4
	if uint32(dj) <= uint32(di) {
		aI = aI + 8
		bt = dj
		goto bu
	}
	goto bo
bp:
	bu = bs - dk
	goto bq
bs:
	fs = base.I64_div_u_s(V, int64(1000000000))
	if 1000000000000000000 <= uint64(V) {
		goto bv
	}
	ft = V
	fu = fs
bw:
	fv = fu & 4294967295
	*(*int64)(unsafe.Add(a, uint32(N))) = fv*-1000000000 + ft
	dn = N + 8
	hI = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(dn))) = hI + fv
	goto bt
bv:
	dm = N + 16
	ch = base.I64_div_u_s(V, int64(1000000000000000000))
	hH = *(*int64)(unsafe.Add(a, uint32(dm)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = ch + hH
	ft = ch*-1000000000000000000 + V
	fu = ch*3294967296 + fs
	goto bw
a4:
	aq = 0
	e = k
	bN = az
	bO = ay
	bP = ax
	goto n
bx:
	ec = 1
	goto T
by:
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gG | 16
	goto c
I:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[67]))))
	dD = gn
	goto J
K:
	bx = Fn25472(m, dE)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if bx == 0 {
		goto by
	}
	gr = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = gr
	ah = bx
	dF = bx
	goto L
M:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67]))))
	dG = gt
	goto N
O:
	if aK == 0 {
		goto bx
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[67]))))
	dH = gu
	goto P
R:
	d = ai + ah
	dL = aL + bz
	aj = dG + d
	ak = dL + d
	gv = base.B2i32(uint32(ak) < uint32(aj))
	if uint32(ak) < uint32(aj) {
		goto bz
	}
	al = ak
bA:
	dM = 0
	if uint32(ak) < uint32(aj) {
		goto bB
	}
	bB = aj
bC:
	if uint32(d) < uint32(bB) {
		goto bD
	}
	dT = dJ
	aN = d
	dU = d
	bG = dM
bE:
	if uint32(aN) < uint32(al) {
		goto bF
	}
	aQ = aN
	ap = bG
bG:
	if ap != 0 {
		goto bH
	}
	d8 = aQ
	d9 = d
bI:
	bL = d8 - d9
s:
	bM = bL + ai
	goto S
bz:
	al = aj
	goto bA
bB:
	bB = ak
	goto bC
bD:
	bC = dJ
	am = d
	bD = d
	dN = dM
bJ:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	O = dN + gw + bA*gx
	if uint32(O) <= 9 {
		goto bK
	}
	if 0 <= O {
		goto bL
	}
	dP = O + 100
	dQ = int32(uint32(int32(uint32(dP)>>1)*26215) >> 17)
	gz = dQ*246 + dP
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(gz)
	aM = dQ - 10
t:
	bE = 1
	dR = bC + bE
	dS = bD + bE
	bF = am + bE
	if uint32(bF) < uint32(bB) {
		bC = dR
		am = bF
		bD = dS
		dN = aM
		goto bJ
	}
	dT = dR
	aN = bF
	dU = dS
	bG = aM
	goto bE
bK:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(O)
	aM = 0
	goto t
bL:
	dO = int32(uint32(int32(uint32(O)>>1)*26215) >> 17)
	gy = dO*246 + O
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(gy)
	aM = dO
	goto t
bF:
	aO = dT
	an = aN
	ao = dU
	dV = bG
bM:
	if uint32(ao) < uint32(d+dL) {
		goto bN
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dW = aO + 1
	dX = ao
	dY = bA * gB
bO:
	P = dV + dY
	if uint32(P) <= 9 {
		goto bP
	}
	if 0 <= P {
		goto bQ
	}
	d0 = P + 100
	d1 = int32(uint32(int32(uint32(d0)>>1)*26215) >> 17)
	gD = d1*246 + d0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(gD)
	aP = d1 - 10
u:
	bH = an + 1
	if uint32(bH) < uint32(al) {
		aO = dW
		an = bH
		ao = dX
		dV = aP
		goto bM
	}
	aQ = bH
	ap = aP
	goto bG
bN:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	dW = aO
	dX = ao + 1
	dY = gA
	goto bO
bP:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(P)
	aP = 0
	goto u
bQ:
	dZ = int32(uint32(int32(uint32(P)>>1)*26215) >> 17)
	gC = dZ*246 + P
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(gC)
	aP = dZ
	goto u
bR:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ap)
	bL = aQ + 1 - d
	goto s
bH:
	if 0 < ap {
		goto bR
	}
	d2 = 1
	if uint32(d) < uint32(al) {
		goto bS
	}
	d6 = d2
	aS = d
bT:
	d7 = d6 + (ap ^ -1)
	if d7 == 0 {
		goto bU
	}
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(d7)
	d8 = d
	d9 = aS + 1
	goto bI
bS:
	d3 = d2
	aR = d
bV:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bI = 9
	bJ = d3 - gE + bI
	d4 = base.B2i32(bI < bJ)
	if bI < bJ {
		goto bW
	}
	d5 = bJ
bX:
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(d5)
	bK = aR + 1
	if uint32(bK) < uint32(al) {
		d3 = d4
		aR = bK
		goto bV
	}
	d6 = d4
	aS = bK
	goto bT
bW:
	d5 = 0
	goto bX
bU:
	bL = d - aS
	goto s
V:
	bR = b + 9
	if e != bR {
		goto bY
	}
bZ:
	gT = *(*int32)(unsafe.Add(a, uint32(g)))
	if gT == 0 {
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gU | 2080
	goto f
bY:
	if f <= 0 {
		goto v
	}
	ee = f & 7
	if ee == 0 {
		goto b0
	}
	bS = e
	bT = bR
	ef = ee
b1:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(gK)
	bU = 1
	eg = bS + bU
	eh = bT + bU
	ei = ef - bU
	if ei != 0 {
		bS = eg
		bT = eh
		ef = ei
		goto b1
	}
	ej = eg
	ek = eh
	el = f & -8
b2:
	if uint32(f) < 8 {
		goto v
	}
	l = ej
	n = ek
	em = el + 8
b3:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(gL)
	en = 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l+en))))
	*(*uint8)(unsafe.Add(a, uint32(n+en))) = uint8(gM)
	eo = 2
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l+eo))))
	*(*uint8)(unsafe.Add(a, uint32(n+eo))) = uint8(gN)
	ep = 3
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l+ep))))
	*(*uint8)(unsafe.Add(a, uint32(n+ep))) = uint8(gO)
	eq = 4
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l+eq))))
	*(*uint8)(unsafe.Add(a, uint32(n+eq))) = uint8(gP)
	er = 5
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+er))))
	*(*uint8)(unsafe.Add(a, uint32(n+er))) = uint8(gQ)
	es = 6
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l+es))))
	*(*uint8)(unsafe.Add(a, uint32(n+es))) = uint8(gR)
	et = 7
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l+et))))
	*(*uint8)(unsafe.Add(a, uint32(n+et))) = uint8(gS)
	aU = 8
	eu = em - aU
	if aU < eu {
		l = l + aU
		n = n + aU
		em = eu
		goto b3
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto bZ
b0:
	ej = e
	ek = bR
	el = f
	goto b2
Z:
	S = e
	eB = aW
	eC = ew & -4
b4:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if g0 != 0 {
		goto b5
	}
	eE = eB
b6:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if g1 != 0 {
		goto b7
	}
	eG = eE
b8:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if g2 != 0 {
		goto b9
	}
	eI = eG
ca:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	if g3 != 0 {
		goto cb
	}
	aX = eI
cc:
	eK = 4
	eL = S + eK
	eM = eC - eK
	if eM != 0 {
		S = eL
		eB = aX
		eC = eM
		goto b4
	}
	if ey == 0 {
		eU = aX
		goto ae
	}
	eN = eL
	eO = aX
	goto aa
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(gZ)
	goto f
e:
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gY | 32
	goto w
cd:
	if aV == 1 {
		goto e
	}
	if 0 < f {
		goto ce
	}
cf:
	if aV == 0 {
		goto w
	}
	goto e
W:
	if aT < 0 {
		goto cd
	}
	aW = aV
	goto X
ce:
	bV = e
	ez = f + 1
cg:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if gX != 0 {
		goto ch
	}
	bW = 1
	eA = ez - bW
	if bW < eA {
		bV = bV + bW
		ez = eA
		goto cg
	}
	goto cf
ch:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto e
b5:
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	eE = eD
	goto b6
b7:
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	eG = eF
	goto b8
b9:
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eH
	eI = eH
	goto ca
cb:
	eJ = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	aX = eJ
	goto cc
ac:
	eR = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	bY = eR
	goto ad
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(hl)
	goto b
af:
	if 5 <= uint32(as) {
		goto ci
	}
	if as == 0 {
		goto cj
	}
	eZ = 3
ck:
	*(*int32)(unsafe.Add(a, uint32(g))) = eZ
cj:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if T <= 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	e0 = b + 9
	e1 = T & 7
	if e1 == 0 {
		goto cl
	}
	e2 = ar
	b1 = e0
	e3 = e1
cm:
	b2 = 1
	b3 = e2 + b2
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(g5)
	e4 = b1 + b2
	e5 = e3 - b2
	if e5 != 0 {
		e2 = b3
		b1 = e4
		e3 = e5
		goto cm
	}
	e6 = b3
	e7 = e4
	e8 = T & -8
cn:
	if uint32(T) < 8 {
		goto b
	}
	e9 = e8 + 8
	aY = 0
co:
	t = e7 + aY
	u = e6 + aY
	fa = 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+fa))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(g6)
	fb = 2
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+fb))))
	*(*uint8)(unsafe.Add(a, uint32(t+fa))) = uint8(g7)
	fc = 3
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(u+fc))))
	*(*uint8)(unsafe.Add(a, uint32(t+fb))) = uint8(g8)
	fd = 4
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+fd))))
	*(*uint8)(unsafe.Add(a, uint32(t+fc))) = uint8(g9)
	fe = 5
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(u+fe))))
	*(*uint8)(unsafe.Add(a, uint32(t+fd))) = uint8(ha)
	ff = 6
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(u+ff))))
	*(*uint8)(unsafe.Add(a, uint32(t+fe))) = uint8(hb)
	fg = 7
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(u+fg))))
	*(*uint8)(unsafe.Add(a, uint32(t+ff))) = uint8(hc)
	aZ = 8
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(u+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(t+fg))) = uint8(hd)
	fh = e9 - aZ
	if aZ < fh {
		e9 = fh
		aY = aY + aZ
		goto co
	}
	goto b
ci:
	eX = 5
	if as != eX {
		goto cp
	}
	eY = bZ + eX
cq:
	eZ = eY
	goto ck
cp:
	eY = 7
	goto cq
cl:
	e6 = ar
	e7 = e0
	e8 = T
	goto cn
ag:
	fj = 1
	goto ah
ak:
	Fn25474(m, cb)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto al
am:
	Fn25474(m, cc)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto an
ao:
	if U&221 == 0 {
		ce = U
		goto x
	}
	if U&1073741824 != 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	hs = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(hs)
	ce = U
x:
	ht = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ht | ce
	goto ap
cr:
	ce = U & -1073741825
	goto x
aq:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto ar
as:
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, hx)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(hz)
	goto at
}
func Fn24823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, ei, Y, bt, b1, ej, Z, ek, a3, b2, el, bu, a4, b3, b4, bv int32
	var b5, b6, b7, a5, em, b8, b9, ca, a6, cb, en, bw, a7, bx, cc, eo int32
	var aa, ep, a8, cd, eq, by, a9, ce, cf, bz, cg, ch, ci, ba, er, cj int32
	var ck, cl, bb, cm, es, bA, bc, bB, cn, et, ab, eu, bd, co, ev, bC int32
	var be, cp, cq, bD, cr, cs, ct, bf, ew, cu, cv, cw, bg, cx, ex, bE int32
	var bh, aR, bF, c, ey, bG, bH, cy, ez, cz, eA, cA, eB, h, eC, cB int32
	var cC, cD, eD, cE, cF, cG, bI, cH, eE, cI, cJ, k, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, cK, l, eP, ac, eQ, L, eR, cL, cM, cN int32
	var bJ, cO, eS, cP, cQ, n, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var cR, o, e3, bi, cS, e4, p, bj, cT, Q, bK, cU, aw, e5, bL, bM int32
	var e6, cV, e7, cW, cX, bN, cY, e8, cZ, c0, q, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, c1, r, fj, bk, fk, ax, fl, c2, c3, c4, bO int32
	var c5, fm, c6, c7, s, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, c8 int32
	var t, fx, bl, ay, fy, R, S, fz, bP, bQ, fA, c9, fB, da, db, bR int32
	var dc, fC, dd, de, u, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, df int32
	var v, fN, bm, fO, az, fP, dg, dh, di, bS, dj, fQ, dk, dl, w, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, dm, x, f1, bn, dn, f2, do int32
	var dp, N, T, U, aS, aA, f3, dq, dr, g, f4, d, ds, dt, f5, du int32
	var dv, y, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, dw, z, gg, b int32
	var dx, aB, dy, bT, dz, gh, dA, dB, A, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, dC, B, gt, aC, gu, ad, dD, bU, dE, gv, dF, dG, C int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, dH, D, gG, ae, dI, dJ int32
	var dK, gH, af, dL, bV, dM, gI, dN, dO, E, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, dP, F, gT, aD, gU, aE, dQ, bW, dR, gV, dS, dT int32
	var G, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, dU, H, g6, aT, dV int32
	var g7, aF, dW, bX, dX, g8, dY, dZ, I, g9, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, d0, J, hj, bo, bY, hk, bp, aU, aG, aH, aI, aV, aW int32
	var aX, aY, K, aZ, aJ, i, aK, j, e, bq, V, W, X, O, ag, d1 int32
	var d2, d3, ah, ai, aj, ak, d4, d5, al, am, an, ao, d6, d7, ap, aq int32
	var ar, as, d8, d9, at, au, av, br, ea, eb, bZ, b0, a0, a1, a2, aL int32
	var aM, aN, aO, hl, ec, ed, P, bs, hm, ee, ef, eg, eh, aP, aQ int32
	_ = hm
	f = 0
	ei = m.G0
	Y = ei - 16
	m.G0 = Y
	bt = f
ah:
	b1 = bt + 2
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+uint32(_consts[71]))))
	if ej != 0 {
		bt = b1
		goto ah
	}
	Z = (b1 - 2) >> 1
	ek = m.G0
	a3 = ek - 16
	m.G0 = a3
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if b2&1 != 0 {
		a7 = 255
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = base.I32_extend16_s(b2)
	if bu < 0 {
		goto ai
	}
	a4 = bu >> 5
aj:
	if l2 < a4 {
		goto ak
	}
	b3 = a4
al:
	b4 = 0
	if b4 <= l2 {
		goto am
	}
	bv = b4
an:
	b5 = a4 - bv
	if Z < b5 {
		goto ao
	}
	b6 = b5
ap:
	b7 = 0
	if b7 <= Z {
		goto aq
	}
	a5 = b7
ar:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bu&2 != 0 {
		goto as
	}
	b8 = em
at:
	b9 = bv<<1 + b8
	ca = 23941120
	if b9 != ca {
		goto au
	}
	if Z < 0 {
		goto av
	}
	bw = Z
aw:
	if a5 == bw {
		goto G
	}
	a7 = int32(uint32(a5-bw)>>24) | 1
y:
	m.G0 = a3 + 16
	if base.I32_extend8_s(a7) == 0 {
		aR = Z
		goto H
	}
	bx = 0
ax:
	cc = bx + 2
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+uint32(_consts[72]))))
	if eo != 0 {
		bx = cc
		goto ax
	}
	aa = (cc - 2) >> 1
	ep = m.G0
	a8 = ep - 16
	m.G0 = a8
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if cd&1 != 0 {
		bc = 255
		goto z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = base.I32_extend16_s(cd)
	if by < 0 {
		goto ay
	}
	a9 = by >> 5
az:
	if l2 < a9 {
		goto aA
	}
	ce = a9
aB:
	cf = 0
	if cf <= l2 {
		goto aC
	}
	bz = cf
aD:
	cg = a9 - bz
	if aa < cg {
		goto aE
	}
	ch = cg
aF:
	ci = 0
	if ci <= aa {
		goto aG
	}
	ba = ci
aH:
	er = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if by&2 != 0 {
		goto aI
	}
	cj = er
aJ:
	ck = bz<<1 + cj
	cl = 23941128
	if ck != cl {
		goto aK
	}
	if aa < 0 {
		goto aL
	}
	bA = aa
aM:
	if ba == bA {
		goto I
	}
	bc = int32(uint32(ba-bA)>>24) | 1
z:
	m.G0 = a8 + 16
	if base.I32_extend8_s(bc) == 0 {
		aR = aa
		goto H
	}
	bB = 0
aN:
	cn = bB + 2
	et = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+uint32(_consts[73]))))
	if et != 0 {
		bB = cn
		goto aN
	}
	ab = (cn - 2) >> 1
	eu = m.G0
	bd = eu - 16
	m.G0 = bd
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if co&1 != 0 {
		bh = 255
		goto A
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = base.I32_extend16_s(co)
	if bC < 0 {
		goto aO
	}
	be = bC >> 5
aP:
	if l2 < be {
		goto aQ
	}
	cp = be
aR:
	cq = 0
	if cq <= l2 {
		goto aS
	}
	bD = cq
aT:
	cr = be - bD
	if ab < cr {
		goto aU
	}
	cs = cr
aV:
	ct = 0
	if ct <= ab {
		goto aW
	}
	bf = ct
aX:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bC&2 != 0 {
		goto aY
	}
	cu = ew
aZ:
	cv = bD<<1 + cu
	cw = 23941136
	if cv != cw {
		goto a0
	}
	if ab < 0 {
		goto a1
	}
	bE = ab
a2:
	if bf == bE {
		goto J
	}
	bh = int32(uint32(bf-bE)>>24) | 1
A:
	m.G0 = bd + 16
	if base.I32_extend8_s(bh) != 0 {
		aP = f
		aQ = f
		goto p
	}
	aR = ab
H:
	if aR == 0 {
		aP = f
		aQ = f
		goto p
	}
	bF = l2 + aR
	c = bF + 1
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bG < 0 {
		goto a3
	}
	bH = bG >> 5
a4:
	if bH <= c {
		goto a5
	}
	if uint32(bH) <= uint32(bF) {
		goto a6
	}
	cy = 1
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bG&2 != 0 {
		goto a7
	}
	cz = ez
a8:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<(uint(cy)%32)+cz))))
	switch eA - 43 {
	case 0:
		cA = cy
		goto K
	default:
		aP = 0
		aQ = f
	case 2:
		goto a9
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ
	m.G0 = Y + 16
	return aP
ai:
	a4 = el
	goto aj
ak:
	b3 = l2
	goto al
am:
	bv = b3
	goto an
ao:
	b6 = Z
	goto ap
aq:
	a5 = b6
	goto ar
G:
	a7 = 0
	goto y
as:
	b8 = l1 + 6
	goto at
au:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a6
	cb = Fn26940(m, b9, a5, ca, Z, 65536, a6, a6, a3+12)
	a = m.M
	if cb == a6 {
		goto G
	}
	a7 = int32(uint32(cb)>>24) | 1
	goto y
av:
	en = Fn26959(m, 23941120)
	a = m.M
	bw = en
	goto aw
ay:
	a9 = eq
	goto az
aA:
	ce = l2
	goto aB
aC:
	bz = ce
	goto aD
aE:
	ch = aa
	goto aF
aG:
	ba = ch
	goto aH
I:
	bc = 0
	goto z
aI:
	cj = l1 + 6
	goto aJ
aK:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = bb
	cm = Fn26940(m, ck, ba, cl, aa, 65536, bb, bb, a8+12)
	a = m.M
	if cm == bb {
		goto I
	}
	bc = int32(uint32(cm)>>24) | 1
	goto z
aL:
	es = Fn26959(m, 23941128)
	a = m.M
	bA = es
	goto aM
aO:
	be = ev
	goto aP
aQ:
	cp = l2
	goto aR
aS:
	bD = cp
	goto aT
aU:
	cs = ab
	goto aV
aW:
	bf = cs
	goto aX
J:
	bh = 0
	goto A
aY:
	cu = l1 + 6
	goto aZ
a0:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bg
	cx = Fn26940(m, cv, bf, cw, ab, 65536, bg, bg, bd+12)
	a = m.M
	if cx == bg {
		goto J
	}
	bh = int32(uint32(cx)>>24) | 1
	goto A
a1:
	ex = Fn26959(m, 23941136)
	a = m.M
	bE = ex
	goto a2
a3:
	bH = ey
	goto a4
a5:
	aP = 0
	aQ = f
	goto p
a6:
	aP = 0
	aQ = f
	goto p
K:
	eB = m.G0
	h = eB - 16
	m.G0 = h
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	cC = Y + 12
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cE < cD {
		goto ba
	}
	cF = cE >> 5
bb:
	if cF <= c {
		goto L
	}
	cG = h + 4
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(cG))) = bI
	cH = -1
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cI < bI {
		goto bc
	}
	cJ = cI >> 5
bd:
	if cJ <= c {
		ac = cH
		goto M
	}
	k = Fn26731(m, l1, c)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if k == eF {
		l = bI
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if eG == k {
		goto be
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if eH == k {
		goto bf
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if eI == k {
		goto bg
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if eJ == k {
		goto bh
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if eK == k {
		goto bi
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if eL == k {
		goto bj
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if eM == k {
		goto bk
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if eN == k {
		goto bl
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if eO == k {
		goto bm
	}
	cK = Fn26120(m, k)
	a = m.M
	if 9 < uint32(cK) {
		ac = cH
		goto M
	}
	l = cK
a:
	eP = Fn26734(m, l1, c, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG))) = eP - c
	ac = l
M:
	if ac < 0 {
		goto L
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = eQ + c
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cL < 0 {
		goto bn
	}
	cM = cL >> 5
bo:
	if cM <= L {
		goto bp
	}
	cN = h + 4
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = bJ
	cO = -1
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cP < bJ {
		goto bq
	}
	cQ = cP >> 5
br:
	if cQ <= L {
		bi = cO
		goto N
	}
	n = Fn26731(m, l1, L)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if n == eT {
		o = bJ
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if eU == n {
		goto bs
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if eV == n {
		goto bt
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if eW == n {
		goto bu
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if eX == n {
		goto bv
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if eY == n {
		goto bw
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if eZ == n {
		goto bx
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if e0 == n {
		goto by
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if e1 == n {
		goto bz
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if e2 == n {
		goto bA
	}
	cR = Fn26120(m, n)
	a = m.M
	if 9 < uint32(cR) {
		bi = cO
		goto N
	}
	o = cR
b:
	e3 = Fn26734(m, l1, L, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN))) = e3 - L
	bi = o
N:
	if bi < 0 {
		goto bB
	}
	cS = bi + ac*10
	if uint32(cS) <= 23 {
		goto bC
	}
	p = L
	bj = ac
B:
	cT = 0
	if p == c {
		aS = cT
		goto C
	}
	Q = p + 1
	if cB < 0 {
		goto bD
	}
	bK = cB >> 5
bE:
	if bK <= Q {
		goto bF
	}
	aw = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bL < aw {
		goto bG
	}
	bM = bL >> 5
bH:
	if uint32(p) < uint32(bM) {
		goto bI
	}
	cW = 65535
bJ:
	if cW&65535 != 58 {
		goto bK
	}
	if bM <= Q {
		goto v
	}
	cX = h + 8
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(cX))) = bN
	cY = -1
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cZ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cZ < bN {
		goto bL
	}
	c0 = cZ >> 5
bM:
	if c0 <= Q {
		bk = cY
		goto O
	}
	q = Fn26731(m, l1, Q)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if q == e9 {
		r = bN
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if fa == q {
		goto bN
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if fb == q {
		goto bO
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if fc == q {
		goto bP
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if fd == q {
		goto bQ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if fe == q {
		goto bR
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if ff == q {
		goto bS
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if fg == q {
		goto bT
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if fh == q {
		goto bU
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if fi == q {
		goto bV
	}
	c1 = Fn26120(m, q)
	a = m.M
	if 9 < uint32(c1) {
		bk = cY
		goto O
	}
	r = c1
c:
	fj = Fn26734(m, l1, Q, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX))) = fj - Q
	bk = r
O:
	if bk < 0 {
		goto v
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = fk + Q
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if c2 < 0 {
		goto bW
	}
	c3 = c2 >> 5
bX:
	if c3 <= ax {
		goto v
	}
	c4 = h + 8
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c4))) = bO
	c5 = -1
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if c6 < bO {
		goto bY
	}
	c7 = c6 >> 5
bZ:
	if c7 <= ax {
		bl = c5
		goto P
	}
	s = Fn26731(m, l1, ax)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if s == fn {
		t = bO
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if fo == s {
		goto b0
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if fp == s {
		goto b1
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if fq == s {
		goto b2
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if fr == s {
		goto b3
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if fs == s {
		goto b4
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if ft == s {
		goto b5
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if fu == s {
		goto b6
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if fv == s {
		goto b7
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if fw == s {
		goto b8
	}
	c8 = Fn26120(m, s)
	a = m.M
	if 9 < uint32(c8) {
		bl = c5
		goto P
	}
	t = c8
d:
	fx = Fn26734(m, l1, ax, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4))) = fx - ax
	bl = t
P:
	if bl < 0 {
		goto v
	}
	ay = bl + bk*10
	if uint32(ay) < 60 {
		goto b9
	}
v:
	N = p
	T = aw
	U = -1
n:
	if N == c {
		aS = cT
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = N - c
	aS = U*60000 + bj*3600000 + T
C:
	m.G0 = h + 16
	aA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dq < 0 {
		goto ca
	}
	dr = dq >> 5
cb:
	if aA != dr-c {
		goto cc
	}
	eg = aA
	eh = aS
cd:
	aP = eh * cA
	aQ = eg + aR + 1
	goto p
a9:
	cA = -1
	goto K
a7:
	cz = l1 + 6
	goto a8
bC:
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = e4 + L
	bj = cS
	goto B
L:
	aS = 0
	goto C
ba:
	cF = eD
	goto bb
bc:
	cJ = eE
	goto bd
be:
	l = 1
	goto a
bf:
	l = 2
	goto a
bg:
	l = 3
	goto a
bh:
	l = 4
	goto a
bi:
	l = 5
	goto a
bj:
	l = 6
	goto a
bk:
	l = 7
	goto a
bl:
	l = 8
	goto a
bm:
	l = 9
	goto a
bn:
	cM = eR
	goto bo
bp:
	p = L
	bj = ac
	goto B
bq:
	cQ = eS
	goto br
bs:
	o = 1
	goto b
bt:
	o = 2
	goto b
bu:
	o = 3
	goto b
bv:
	o = 4
	goto b
bw:
	o = 5
	goto b
bx:
	o = 6
	goto b
by:
	o = 7
	goto b
bz:
	o = 8
	goto b
bA:
	o = 9
	goto b
bB:
	p = L
	bj = ac
	goto B
bD:
	bK = eC
	goto bE
bF:
	cU = 0
	N = p
	T = cU
	U = cU
	goto n
bG:
	bM = e5
	goto bH
bI:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bL&2 != 0 {
		goto ce
	}
	cV = e6
cf:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1+cV))))
	cW = e7
	goto bJ
ce:
	cV = l1 + 6
	goto cf
bK:
	N = p
	T = aw
	U = 0
	goto n
b9:
	fy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = fy + ax
	if R == Q {
		N = p
		T = aw
		U = ay
		goto n
	}
	S = R + 1
	if bK <= S {
		goto cg
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bP < 0 {
		goto ch
	}
	bQ = bP >> 5
ci:
	if uint32(R) < uint32(bQ) {
		goto cj
	}
	da = 65535
ck:
	if da&65535 != 58 {
		goto cl
	}
	if bQ <= S {
		goto w
	}
	db = h + 12
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = bR
	dc = -1
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dd < bR {
		goto cm
	}
	de = dd >> 5
cn:
	if de <= S {
		bm = dc
		goto Q
	}
	u = Fn26731(m, l1, S)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if u == fD {
		v = bR
		goto e
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if fE == u {
		goto co
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if fF == u {
		goto cp
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if fG == u {
		goto cq
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if fH == u {
		goto cr
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if fI == u {
		goto cs
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if fJ == u {
		goto ct
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if fK == u {
		goto cu
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if fL == u {
		goto cv
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if fM == u {
		goto cw
	}
	df = Fn26120(m, u)
	a = m.M
	if 9 < uint32(df) {
		bm = dc
		goto Q
	}
	v = df
e:
	fN = Fn26734(m, l1, S, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db))) = fN - S
	bm = v
Q:
	if bm < 0 {
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = fO + S
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dg = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dg < 0 {
		goto cx
	}
	dh = dg >> 5
cy:
	if dh <= az {
		goto w
	}
	di = h + 12
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(di))) = bS
	dj = -1
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dk < bS {
		goto cz
	}
	dl = dk >> 5
cA:
	if dl <= az {
		bn = dj
		goto R
	}
	w = Fn26731(m, l1, az)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if w == fR {
		x = bS
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if fS == w {
		goto cB
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if fT == w {
		goto cC
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if fU == w {
		goto cD
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if fV == w {
		goto cE
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if fW == w {
		goto cF
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if fX == w {
		goto cG
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if fY == w {
		goto cH
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if fZ == w {
		goto cI
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if f0 == w {
		goto cJ
	}
	dm = Fn26120(m, w)
	a = m.M
	if 9 < uint32(dm) {
		bn = dj
		goto R
	}
	x = dm
f:
	f1 = Fn26734(m, l1, az, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di))) = f1 - az
	bn = x
R:
	if bn < 0 {
		goto w
	}
	dn = bn + bm*10
	if uint32(dn) < 60 {
		goto cK
	}
w:
	N = R
	T = -1000
	U = ay
	goto n
bL:
	c0 = e8
	goto bM
bN:
	r = 1
	goto c
bO:
	r = 2
	goto c
bP:
	r = 3
	goto c
bQ:
	r = 4
	goto c
bR:
	r = 5
	goto c
bS:
	r = 6
	goto c
bT:
	r = 7
	goto c
bU:
	r = 8
	goto c
bV:
	r = 9
	goto c
bW:
	c3 = fl
	goto bX
bY:
	c7 = fm
	goto bZ
b0:
	t = 1
	goto d
b1:
	t = 2
	goto d
b2:
	t = 3
	goto d
b3:
	t = 4
	goto d
b4:
	t = 5
	goto d
b5:
	t = 6
	goto d
b6:
	t = 7
	goto d
b7:
	t = 8
	goto d
b8:
	t = 9
	goto d
cg:
	N = R
	T = aw
	U = ay
	goto n
ch:
	bQ = fz
	goto ci
cj:
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bP&2 != 0 {
		goto cL
	}
	c9 = fA
cM:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1+c9))))
	da = fB
	goto ck
cL:
	c9 = l1 + 6
	goto cM
cl:
	N = R
	T = aw
	U = ay
	goto n
cK:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	do = f2 + az
	if S == do {
		goto cN
	}
	dp = do
cO:
	N = dp
	T = dn * 1000
	U = ay
	goto n
cm:
	de = fC
	goto cn
co:
	v = 1
	goto e
cp:
	v = 2
	goto e
cq:
	v = 3
	goto e
cr:
	v = 4
	goto e
cs:
	v = 5
	goto e
ct:
	v = 6
	goto e
cu:
	v = 7
	goto e
cv:
	v = 8
	goto e
cw:
	v = 9
	goto e
cx:
	dh = fP
	goto cy
cz:
	dl = fQ
	goto cA
cB:
	x = 1
	goto f
cC:
	x = 2
	goto f
cD:
	x = 3
	goto f
cE:
	x = 4
	goto f
cF:
	x = 5
	goto f
cG:
	x = 6
	goto f
cH:
	x = 7
	goto f
cI:
	x = 8
	goto f
cJ:
	x = 9
	goto f
cN:
	dp = R
	goto cO
ca:
	dr = f3
	goto cb
cc:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = g
	f4 = m.G0
	d = f4 - 48
	m.G0 = d
	ds = d + 12
	*(*int32)(unsafe.Add(a, uint32(ds))) = g
	dt = -1
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	du = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if du < g {
		goto cP
	}
	dv = du >> 5
cQ:
	if dv <= c {
		b = dt
		goto S
	}
	y = Fn26731(m, l1, c)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if y == f6 {
		z = g
		goto g
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if f7 == y {
		goto cR
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if f8 == y {
		goto cS
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if f9 == y {
		goto cT
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if ga == y {
		goto cU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if gb == y {
		goto cV
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if gc == y {
		goto cW
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if gd == y {
		goto cX
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if ge == y {
		goto cY
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if gf == y {
		goto cZ
	}
	dw = Fn26120(m, y)
	a = m.M
	if 9 < uint32(dw) {
		b = dt
		goto S
	}
	z = dw
g:
	gg = Fn26734(m, l1, c, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds))) = gg - c
	b = z
S:
	if 0 <= b {
		goto c0
	}
	ec = g
	ed = 0
c1:
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = ed
	P = ec
m:
	m.G0 = d + 48
	bs = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hm = base.B2i32(bs < aA)
	if bs < aA {
		goto c2
	}
	ee = P
c3:
	if bs < aA {
		goto c4
	}
	ef = bs
c5:
	eg = ef
	eh = ee
	goto cd
cP:
	dv = f5
	goto cQ
cR:
	z = 1
	goto g
cS:
	z = 2
	goto g
cT:
	z = 3
	goto g
cU:
	z = 4
	goto g
cV:
	z = 5
	goto g
cW:
	z = 6
	goto g
cX:
	z = 7
	goto g
cY:
	z = 8
	goto g
cZ:
	z = 9
	goto g
c0:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dx
	aB = c + dx
	dy = d + 12
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(dy))) = bT
	dz = -1
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dA = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dA < bT {
		goto c6
	}
	dB = dA >> 5
c7:
	if dB <= aB {
		aC = dz
		goto T
	}
	A = Fn26731(m, l1, aB)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if A == gi {
		B = bT
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if gj == A {
		goto c8
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if gk == A {
		goto c9
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if gl == A {
		goto da
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if gm == A {
		goto db
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if gn == A {
		goto dc
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if gp == A {
		goto dd
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if gq == A {
		goto de
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if gr == A {
		goto df
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if gs == A {
		goto dg
	}
	dC = Fn26120(m, A)
	a = m.M
	if 9 < uint32(dC) {
		aC = dz
		goto T
	}
	B = dC
h:
	gt = Fn26734(m, l1, aB, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy))) = gt - aB
	aC = B
T:
	if aC < 0 {
		goto dh
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = gu + aB
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad - c
	dD = d + 12
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(dD))) = bU
	dE = -1
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dF < bU {
		goto di
	}
	dG = dF >> 5
dj:
	if dG <= ad {
		ae = dE
		goto U
	}
	C = Fn26731(m, l1, ad)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if C == gw {
		D = bU
		goto i
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if gx == C {
		goto dk
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if gy == C {
		goto dl
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if gz == C {
		goto dm
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if gA == C {
		goto dn
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if gB == C {
		goto do
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if gC == C {
		goto dp
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if gD == C {
		goto dq
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if gE == C {
		goto dr
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if gF == C {
		goto ds
	}
	dH = Fn26120(m, C)
	a = m.M
	if 9 < uint32(dH) {
		ae = dE
		goto U
	}
	D = dH
i:
	gG = Fn26734(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD))) = gG - ad
	ae = D
U:
	if 0 <= ae {
		goto dt
	}
	dI = ad
	dJ = -1
	dK = 2
du:
	aU = l1
	aG = dI
	aH = g
	aI = dJ
	aV = g
	aW = g
	aX = f
	aY = f
	K = dK
x:
	aZ = 10
	aJ = aG*aZ + aH
	i = aC*aZ + aI
	aK = aH*aZ + aU
	j = aI*aZ + aG
	e = b*aZ + aC
	bq = 0
	switch K - 1 {
	case 0:
		goto dv
	case 1:
		goto dw
	case 2:
		goto dx
	case 3:
		goto dy
	case 4:
		goto dz
	case 5:
		goto dA
	default:
		V = bq
		W = bq
		X = g
	}
o:
	if 23 < V {
		goto D
	}
	if 59 < W {
		goto D
	}
	if 59 < X {
		goto D
	}
	aL = V
	aM = W
	aN = X
	aO = K
q:
	hl = *(*int32)(unsafe.Add(a, uint32(aO<<2+d+12)))
	ec = aM*60000 + aL*3600000 + aN*1000
	ed = hl
	goto c1
dt:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = gH + ad
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af - c
	dL = d + 12
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(dL))) = bV
	dM = -1
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dN < bV {
		goto dB
	}
	dO = dN >> 5
dC:
	if dO <= af {
		aD = dM
		goto V
	}
	E = Fn26731(m, l1, af)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if E == gJ {
		F = bV
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if gK == E {
		goto dD
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if gL == E {
		goto dE
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if gM == E {
		goto dF
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if gN == E {
		goto dG
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if gO == E {
		goto dH
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if gP == E {
		goto dI
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if gQ == E {
		goto dJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if gR == E {
		goto dK
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if gS == E {
		goto dL
	}
	dP = Fn26120(m, E)
	a = m.M
	if 9 < uint32(dP) {
		aD = dM
		goto V
	}
	F = dP
j:
	gT = Fn26734(m, l1, af, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL))) = gT - af
	aD = F
V:
	if aD < 0 {
		goto dM
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = gU + af
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aE - c
	dQ = d + 12
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bW
	dR = -1
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dS < bW {
		goto dN
	}
	dT = dS >> 5
dO:
	if dT <= aE {
		aT = dR
		goto W
	}
	G = Fn26731(m, l1, aE)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if G == gW {
		H = bW
		goto k
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if gX == G {
		goto dP
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if gY == G {
		goto dQ
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if gZ == G {
		goto dR
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if g0 == G {
		goto dS
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if g1 == G {
		goto dT
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if g2 == G {
		goto dU
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if g3 == G {
		goto dV
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if g4 == G {
		goto dW
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if g5 == G {
		goto dX
	}
	dU = Fn26120(m, G)
	a = m.M
	if 9 < uint32(dU) {
		aT = dR
		goto W
	}
	H = dU
k:
	g6 = Fn26734(m, l1, aE, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ))) = g6 - aE
	aT = H
W:
	if aT < 0 {
		goto dY
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = g7 + aE
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF - c
	dW = d + 12
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(dW))) = bX
	dX = -1
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dY < bX {
		goto dZ
	}
	dZ = dY >> 5
d0:
	if dZ <= aF {
		bo = dX
		goto X
	}
	I = Fn26731(m, l1, aF)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if I == g9 {
		J = bX
		goto l
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if ha == I {
		goto d1
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if hb == I {
		goto d2
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if hc == I {
		goto d3
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if hd == I {
		goto d4
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if he == I {
		goto d5
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if hf == I {
		goto d6
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if hg == I {
		goto d7
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if hh == I {
		goto d8
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if hi == I {
		goto d9
	}
	d0 = Fn26120(m, I)
	a = m.M
	if 9 < uint32(d0) {
		bo = dX
		goto X
	}
	J = d0
l:
	hj = Fn26734(m, l1, aF, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW))) = hj - aF
	bo = J
X:
	if bo < 0 {
		goto ea
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hk + aF - c
	bp = 1
	aU = bo
	aG = aD
	aH = aT
	aI = ae
	aV = bp
	aW = bp
	aX = bp
	aY = bp
	K = 6
	goto x
c6:
	dB = gh
	goto c7
c8:
	B = 1
	goto h
c9:
	B = 2
	goto h
da:
	B = 3
	goto h
db:
	B = 4
	goto h
dc:
	B = 5
	goto h
dd:
	B = 6
	goto h
de:
	B = 7
	goto h
df:
	B = 8
	goto h
dg:
	B = 9
	goto h
dh:
	dI = g
	dJ = aB
	dK = 1
	goto du
di:
	dG = gv
	goto dj
dk:
	D = 1
	goto i
dl:
	D = 2
	goto i
dm:
	D = 3
	goto i
dn:
	D = 4
	goto i
do:
	D = 5
	goto i
dp:
	D = 6
	goto i
dq:
	D = 7
	goto i
dr:
	D = 8
	goto i
ds:
	D = 9
	goto i
dB:
	dO = gI
	goto dC
dD:
	F = 1
	goto j
dE:
	F = 2
	goto j
dF:
	F = 3
	goto j
dG:
	F = 4
	goto j
dH:
	F = 5
	goto j
dI:
	F = 6
	goto j
dJ:
	F = 7
	goto j
dK:
	F = 8
	goto j
dL:
	F = 9
	goto j
dM:
	aU = l1
	aG = -1
	aH = af
	aI = ae
	aV = 1
	aW = g
	aX = f
	aY = f
	K = 3
	goto x
dN:
	dT = gV
	goto dO
dP:
	H = 1
	goto k
dQ:
	H = 2
	goto k
dR:
	H = 3
	goto k
dS:
	H = 4
	goto k
dT:
	H = 5
	goto k
dU:
	H = 6
	goto k
dV:
	H = 7
	goto k
dW:
	H = 8
	goto k
dX:
	H = 9
	goto k
dY:
	dV = 1
	aU = l1
	aG = aD
	aH = -1
	aI = ae
	aV = dV
	aW = dV
	aX = f
	aY = f
	K = 4
	goto x
dZ:
	dZ = g8
	goto d0
d1:
	J = 1
	goto l
d2:
	J = 2
	goto l
d3:
	J = 3
	goto l
d4:
	J = 4
	goto l
d5:
	J = 5
	goto l
d6:
	J = 6
	goto l
d7:
	J = 7
	goto l
d8:
	J = 8
	goto l
d9:
	J = 9
	goto l
ea:
	bY = 1
	aU = -1
	aG = aD
	aH = aT
	aI = ae
	aV = bY
	aW = bY
	aX = bY
	aY = f
	K = 5
	goto x
dA:
	V = e
	W = j
	X = aK
	goto o
dz:
	V = b
	W = i
	X = aJ
	goto o
dy:
	V = e
	W = j
	X = g
	goto o
dx:
	V = b
	W = i
	X = g
	goto o
dw:
	V = e
	W = bq
	X = g
	goto o
dv:
	V = b
	W = bq
	X = g
	goto o
D:
	O = 0
	if aC < O {
		P = O
		goto m
	}
	ag = 0
	d1 = 1
	d2 = K - d1
	switch d2 - d1 {
	case 0:
		goto eb
	case 1:
		goto ec
	case 2:
		goto ed
	case 3:
		goto ee
	case 4:
		goto ef
	case 5:
		goto eg
	default:
		ah = ag
		ai = ag
		aj = ag
	}
r:
	if 23 < ah {
		goto Y
	}
	if 59 < ai {
		goto Y
	}
	if aj < 60 {
		aL = ah
		aM = ai
		aN = aj
		aO = d2
		goto q
	}
Y:
	if aV == 0 {
		P = O
		goto m
	}
	ak = 0
	d4 = K - 2
	switch d4 - 1 {
	case 0:
		goto eh
	case 1:
		goto ei
	case 2:
		goto ej
	case 3:
		goto ek
	case 4:
		goto el
	case 5:
		goto em
	default:
		al = ak
		am = ak
		an = ak
	}
s:
	if 23 < al {
		goto Z
	}
	if 59 < am {
		goto Z
	}
	if an < 60 {
		aL = al
		aM = am
		aN = an
		aO = d4
		goto q
	}
Z:
	if aW == 0 {
		P = O
		goto m
	}
	ao = 0
	d6 = K - 3
	switch d6 - 1 {
	case 0:
		goto en
	case 1:
		goto eo
	case 2:
		goto ep
	case 3:
		goto eq
	case 4:
		goto er
	case 5:
		goto es
	default:
		ap = ao
		aq = ao
		ar = ao
	}
t:
	if 23 < ap {
		goto aa
	}
	if 59 < aq {
		goto aa
	}
	if ar < 60 {
		aL = ap
		aM = aq
		aN = ar
		aO = d6
		goto q
	}
aa:
	if aX == 0 {
		P = O
		goto m
	}
	as = 0
	d8 = K - 4
	switch d8 - 1 {
	case 0:
		goto et
	case 1:
		goto eu
	case 2:
		goto ev
	case 3:
		goto ew
	case 4:
		goto ex
	case 5:
		goto ey
	default:
		at = as
		au = as
		av = as
	}
u:
	if 23 < at {
		goto ab
	}
	if 59 < au {
		goto ab
	}
	if av < 60 {
		aL = at
		aM = au
		aN = av
		aO = d8
		goto q
	}
ab:
	if aY == 0 {
		P = O
		goto m
	}
	br = 0
	ea = K - 5
	switch ea - 1 {
	case 0:
		goto ez
	case 1:
		goto eA
	case 2:
		goto eB
	case 3:
		goto eC
	case 4:
		goto eD
	case 5:
		goto eE
	default:
		a0 = br
		a1 = br
		a2 = br
	}
E:
	if 23 < a0 {
		P = O
		goto m
	}
	if 59 < a1 {
		P = O
		goto m
	}
	if 60 <= a2 {
		P = O
		goto m
	}
	aL = a0
	aM = a1
	aN = a2
	aO = ea
	goto q
ac:
	ah = d3
	ai = ag
	aj = ag
	goto r
eb:
	d3 = b
	goto ac
ec:
	d3 = e
	goto ac
ed:
	ah = b
	ai = i
	aj = ag
	goto r
ee:
	ah = e
	ai = j
	aj = ag
	goto r
ef:
	ah = b
	ai = i
	aj = aJ
	goto r
eg:
	ah = e
	ai = j
	aj = aK
	goto r
ad:
	al = d5
	am = ak
	an = ak
	goto s
eh:
	d5 = b
	goto ad
ei:
	d5 = e
	goto ad
ej:
	al = b
	am = i
	an = ak
	goto s
ek:
	al = e
	am = j
	an = ak
	goto s
el:
	al = b
	am = i
	an = aJ
	goto s
em:
	al = e
	am = j
	an = aK
	goto s
ae:
	ap = d7
	aq = ao
	ar = ao
	goto t
en:
	d7 = b
	goto ae
eo:
	d7 = e
	goto ae
ep:
	ap = b
	aq = i
	ar = ao
	goto t
eq:
	ap = e
	aq = j
	ar = ao
	goto t
er:
	ap = b
	aq = i
	ar = aJ
	goto t
es:
	ap = e
	aq = j
	ar = aK
	goto t
af:
	at = d9
	au = as
	av = as
	goto u
et:
	d9 = b
	goto af
eu:
	d9 = e
	goto af
ev:
	at = b
	au = i
	av = as
	goto u
ew:
	at = e
	au = j
	av = as
	goto u
ex:
	at = b
	au = i
	av = aJ
	goto u
ey:
	at = e
	au = j
	av = aK
	goto u
F:
	a0 = bZ
	a1 = b0
	a2 = br
	goto E
ag:
	bZ = eb
	b0 = 0
	goto F
ez:
	eb = b
	goto ag
eA:
	eb = e
	goto ag
eB:
	bZ = b
	b0 = i
	goto F
eC:
	bZ = e
	b0 = j
	goto F
eD:
	a0 = b
	a1 = i
	a2 = aJ
	goto E
eE:
	a0 = e
	a1 = j
	a2 = aK
	goto E
c2:
	ee = aS
	goto c3
c4:
	ef = aA
	goto c5
}
func Fn26311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, ay, W, cr, g, cs, v, ct, be, r, n, aQ, F, az, w int32
	var p, s, aR, ac, bf, bg, bh, aS, h, t, aT, i, X, aU, aA, cu int32
	var cv, bi, cw, aV, aW, bj, aX, bk, aY, bl, bm, cx, cy, cz, aZ, a0 int32
	var bn, bo, bp, bq, br, bs, bt, o, ad, cA, bu, bv, a1, a2, a3, a4 int32
	var a5, b, G, f, H, e, I, c, J, aB, K, u, ae, Y, L, N int32
	var a6, q, a7, cB, bw, cC, bx, by, bz, cD, cE, cF, bA, cG, bB, cH int32
	var bC, bD, bE, cI, cJ, bF, bG, bH, bI, cK, cL, cM, bJ, cN, bK, cO int32
	var bL, bM, bN, cP, cQ, bO, bP, bQ, cR, cS, cT, O, x, P, bR, aC int32
	var a8, cU, bS, Q, y, R, aD, bT, aE, cV, Z, S, aa, aF, bU, bV int32
	var aG, cW, bW, bX, bY, af, aH, aI, ag, aJ, aK, ah, aL, cX, bZ, z int32
	var A, aM, T, ai, ab, aN, aj, cY, cZ, b0, a9, ba, c0, c1, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aO, ak int32
	var aP, al, bb, bc, am, an, ao, ap, aq, ar, as, at, l, j, B, C int32
	var D, U, E, V, c2, ch, bd, ci, c3, au, av, c4, cj, ck, c5, cl int32
	var cm, cn, c6, c7, aw, ax, c8, c9, co, cp, cq int32
	k = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(ay) < 268435456 {
		goto B
	}
	W = 24293824
C:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay&16777216 != 0 {
		goto D
	}
	be = 1
E:
	r = cr
	n = cs
	aQ = be
	F = k
	az = k
	w = ct
	p = int32(uint32(ay) >> 16)
	s = ay
	aR = k
	ac = k
j:
	if aQ == 0 {
		goto F
	}
	if uint32(v) <= uint32(w) {
		b9 = w
		goto k
	}
	o = w
G:
	if uint32(g) <= uint32(n) {
		goto H
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if 128 <= uint32(ad) {
		goto l
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+W))))
	if cA == 0 {
		goto l
	}
	bu = 0
	if p&255 == bu {
		z = r
		A = n
		aM = ad
		T = F
		ai = s
		ab = o
		aN = ac
		aj = bu
		goto e
	}
	af = r
	aH = n
	aI = ad
	ag = F
	aJ = o
	aK = p
	ah = s
	aL = ac
m:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ah&255)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cX)
	bZ = aH + 1
	if af == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ag - 1
	z = af + 4
	A = bZ
	aM = aI
	T = ag
	ai = ah
	ab = aJ
	aN = aL
	aj = aK
e:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[75]))))
	if cY == 255 {
		a9 = z
		ba = A
		goto n
	}
	if uint32(g) <= uint32(A) {
		goto J
	}
	cZ = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cZ)
	b0 = A + 1
	if z == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T - 1
	a9 = z + 4
	ba = b0
n:
	r = a9
	n = ba
	aQ = 0
	F = T
	az = T
	w = ab
	p = aj
	s = ai
	aR = ab
	ac = aN
	goto j
B:
	W = 24293696
	goto C
D:
	be = 0
	goto E
a:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if c2 == 0 {
		goto o
	}
	if uint32(C) < uint32(v) {
		goto o
	}
	if U == 0 {
		goto L
	}
	if D&255 != 0 {
		goto M
	}
N:
	au = l
	av = j
O:
	if uint32(g) <= uint32(av) {
		cl = au
		cm = av
		goto p
	}
	c4 = 45
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(c4)
	cj = av + 1
	if au != 0 {
		goto P
	}
	aw = 0
	ax = cj
c:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	co = aw
	cp = ax
	cq = c8&-268435456 | 16777216
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cq
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	l = am
	j = an
	B = ao
	C = ap
	D = aq
	U = ar
	E = as
	V = at
	goto a
q:
	bb = 16777216
	bc = 0
	if uint32(v) <= uint32(al) {
		l = aO
		j = ak
		B = aP
		C = al
		D = p
		U = bc
		E = s
		V = bb
		goto a
	}
	if uint32(ak) < uint32(g) {
		l = aO
		j = ak
		B = aP
		C = al
		D = p
		U = bc
		E = s
		V = bb
		goto a
	}
	am = aO
	an = ak
	ao = aP
	ap = al
	aq = p
	ar = bc
	as = s
	at = bb
	goto b
r:
	aO = cd
	ak = ce
	aP = cf
	al = cg
	goto q
s:
	cd = ca
	ce = cb
	cf = cc
	cg = X + 2
	goto r
R:
	l = r
	j = n
	B = F
	C = b9
	D = p
	U = 1
	E = s
	V = k
	goto a
F:
	bf = v - w
	bg = bf >> 1
	bh = g - n
	if bg < bh {
		goto S
	}
	aS = bh
T:
	if aS <= 0 {
		cd = r
		ce = n
		cf = az
		cg = w
		goto r
	}
	h = r
	t = n
	aT = bf - 2
	i = az
	X = w
	aU = aS
U:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if 127 < uint32(aA) {
		goto t
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aA+W))))
	if cu != 0 {
		goto V
	}
	if aA != 43 {
		goto t
	}
	cv = 43
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cv)
	bi = t + 1
	if uint32(bi) < uint32(g) {
		goto W
	}
	if h != 0 {
		goto X
	}
	bl = i
	bm = 0
Y:
	cx = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cx)
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aO = bm
	ak = bi
	aP = bl
	al = X + 2
	goto q
S:
	aS = bg
	goto T
u:
	r = bt
	n = t + 1
	aQ = 1
	F = i
	az = i
	w = X
	p = 0
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	bt = h + 4
	goto u
v:
	bs = 2
	h = bo
	t = bp
	aT = aT - bs
	i = bq
	X = X + bs
	aU = br
	goto U
w:
	bn = t + 1
	if aU < 2 {
		ca = a0
		cb = bn
		cc = aZ
		goto s
	}
	bo = a0
	bp = bn
	bq = aZ
	br = aU - 1
	goto v
aa:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	aZ = i + 1
	a0 = h + 4
	goto w
t:
	cz = 43
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cz)
	if h != 0 {
		goto Z
	}
	bt = 0
	goto u
V:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aA)
	if h != 0 {
		goto aa
	}
	aZ = i
	a0 = 0
	goto w
W:
	cw = 45
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(cw)
	if h != 0 {
		goto ab
	}
	aV = i
	aW = 0
ac:
	bj = aT >> 1
	aX = t + 2
	bk = g - aX
	if bj < bk {
		goto ad
	}
	aY = bk
ae:
	if 0 < aY {
		bo = aW
		bp = aX
		bq = aV
		br = aY
		goto v
	}
	ca = aW
	cb = aX
	cc = aV
	goto s
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	aV = i + 1
	aW = h + 8
	goto ac
ad:
	aY = bj
	goto ae
X:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	bl = i + 1
	bm = h + 4
	goto Y
k:
	goto R
x:
	am = b1
	an = b2
	ao = b8
	ap = b7
	aq = b3
	ar = b4
	as = b5
	at = b6
	goto b
f:
	G = r
	H = n
	I = ad
	J = F
	K = a2
	ae = a3
	L = s
	a6 = a4
	a7 = a5
	b = G
	f = H
	e = I
	c = J
	aB = K
	u = ae
	Y = L
	N = a6
	q = a7
g:
	switch aB {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(Y&255|int32(uint32(e)>>12))+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cM)
	bJ = f + 1
	if uint32(bJ) < uint32(g) {
		goto ah
	}
	if b != 0 {
		goto ai
	}
	bO = c
	bP = 0
aj:
	bQ = 63
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e&bQ)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&bQ)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cS)
	cT = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	O = bP
	x = bJ
	P = bO
h:
	if uint32(N) < uint32(v) {
		goto ak
	}
	bS = 0
	l = O
	j = x
	B = P
	C = N
	D = bS
	U = 1
	E = bS
	V = k
	goto a
al:
	b9 = a1
	goto k
H:
	am = r
	an = n
	ao = F
	ap = o
	aq = p
	ar = 1
	as = s
	at = k
	goto b
l:
	switch p & 255 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	a1 = o + 2
	if uint32(a1) < uint32(v) {
		o = a1
		goto G
	}
	goto al
ao:
	bv = 2
	a2 = bv
	a3 = o
	a4 = o + bv
	a5 = ac
	goto f
an:
	a2 = 1
	a3 = o
	a4 = aR
	a5 = o + 2
	goto f
am:
	a2 = 0
	a3 = o + 2
	a4 = aR
	a5 = ac
	goto f
y:
	G = Q
	H = y
	I = aE
	J = R
	K = 2
	ae = bY
	L = aD
	a6 = q + bT
	b = G
	f = H
	e = I
	c = J
	aB = K
	u = ae
	Y = L
	N = a6
	goto g
z:
	G = Z
	H = S
	I = aG
	J = aa
	K = 1
	L = aF
	a7 = bV
	b = G
	f = H
	e = I
	c = J
	aB = K
	Y = L
	q = a7
	goto g
A:
	G = O
	H = x
	I = aC
	J = P
	K = 0
	ae = N + 2
	L = bX
	b = G
	f = H
	e = I
	c = J
	aB = K
	u = ae
	Y = L
	goto g
i:
	aF = e << 2 & 60
	if uint32(u) < uint32(v) {
		goto ap
	}
	bW = 1
	l = Z
	j = S
	B = aa
	C = u
	D = bW
	U = bW
	E = aF
	V = k
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Z = b + 8
	S = bx
	aa = c + 1
	goto i
d:
	aD = e << 4 & 48
	if uint32(q) < uint32(v) {
		goto ar
	}
	l = Q
	j = y
	B = R
	C = q
	D = 2
	U = 1
	E = aD
	V = k
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Q = b + 12
	y = bC
	R = c + 1
	goto d
ag:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(Y&255|int32(uint32(e)>>14))+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cF)
	bA = f + 1
	if uint32(bA) < uint32(g) {
		goto at
	}
	if b != 0 {
		goto au
	}
	bF = c
	bG = 0
av:
	bH = 2
	bI = 63
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(bH)%32))&bI)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>8)&bI)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Q = bG
	y = bA
	R = bF
	goto d
af:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>10))+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cB)
	bw = f + 1
	if uint32(bw) < uint32(g) {
		goto aw
	}
	if b != 0 {
		goto ax
	}
	by = c
	bz = 0
ay:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&63)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cD)
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Z = bz
	S = bw
	aa = by
	goto i
aw:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&63)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cC)
	bx = f + 2
	if b != 0 {
		goto aq
	}
	Z = 0
	S = bx
	aa = c
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	by = c + 1
	bz = b + 4
	goto ay
at:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>8)&63)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cG)
	bB = f + 2
	if uint32(bB) < uint32(g) {
		goto az
	}
	if b != 0 {
		goto aA
	}
	bD = c
	bE = 0
aB:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>2)&63)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cI)
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Q = bE
	y = bB
	R = bD
	goto d
az:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>2)&63)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cH)
	bC = f + 3
	if b != 0 {
		goto as
	}
	Q = 0
	y = bC
	R = c
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bD = c + 1
	bE = b + 8
	goto aB
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bF = c + 1
	bG = b + 4
	goto av
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	O = b + 12
	x = bL
	P = c + 1
	goto h
ah:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&63)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cN)
	bK = f + 2
	if uint32(bK) < uint32(g) {
		goto aD
	}
	if b != 0 {
		goto aE
	}
	bM = c
	bN = 0
aF:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e&63)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cP)
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	O = bN
	x = bK
	P = bM
	goto h
aD:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e&63)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cO)
	bL = f + 3
	if b != 0 {
		goto aC
	}
	O = 0
	x = bL
	P = c
	goto h
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bM = c + 1
	bN = b + 8
	goto aF
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	bO = c + 1
	bP = b + 4
	goto aj
ak:
	if uint32(g) <= uint32(x) {
		goto aG
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if 128 <= uint32(aC) {
		bX = Y
		goto A
	}
	a8 = 0
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aC+W))))
	if cU != 0 {
		z = O
		A = x
		aM = aC
		T = P
		ai = a8
		ab = N
		aN = q
		aj = a8
		goto e
	}
	bX = a8
	goto A
aG:
	bR = 0
	b1 = O
	b2 = x
	b3 = bR
	b4 = 1
	b5 = bR
	b6 = k
	b7 = N
	b8 = P
	goto x
ar:
	if uint32(g) <= uint32(y) {
		goto aH
	}
	bT = 2
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if 128 <= uint32(aE) {
		bY = u
		goto y
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aE+W))))
	if cV != 0 {
		af = Q
		aH = y
		aI = aE
		ag = R
		aJ = q
		aK = bT
		ah = aD
		aL = q
		goto m
	}
	bY = q
	goto y
aH:
	am = Q
	an = y
	ao = R
	ap = q
	aq = 2
	ar = 1
	as = aD
	at = k
	goto b
ap:
	if uint32(g) <= uint32(S) {
		goto aI
	}
	bV = u + 2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if 128 <= uint32(aG) {
		goto z
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aG+W))))
	if cW != 0 {
		af = Z
		aH = S
		aI = aG
		ag = aa
		aJ = u
		aK = 1
		ah = aF
		aL = bV
		goto m
	}
	goto z
aI:
	bU = 1
	am = Z
	an = S
	ao = aa
	ap = u
	aq = bU
	ar = bU
	as = aF
	at = k
	goto b
I:
	z = 0
	A = bZ
	aM = aI
	T = ag
	ai = ah
	ab = aJ
	aN = aL
	aj = aK
	goto e
J:
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(c0)
	c1 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(c1)
	b1 = z
	b2 = A
	b3 = aj
	b4 = 0
	b5 = ai
	b6 = 16777216
	b7 = ab
	b8 = T
	goto x
K:
	a9 = 0
	ba = b0
	goto n
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	co = l
	cp = j
	cq = c9&-268435456 | (V | E&255 | base.I32_extend8_s(D)<<16)
	goto Q
L:
	aw = l
	ax = j
	goto c
p:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(d)+63)))
	c6 = cn + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(c6)
	c7 = 45
	*(*uint8)(unsafe.Add(a, uint32(cn+d+76))) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aw = cl
	ax = cm
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(au))) = B - 1
	aw = au + 4
	ax = cj
	goto c
aJ:
	ck = 0
	if uint32(g) <= uint32(bd) {
		cl = ck
		cm = bd
		goto p
	}
	c5 = 45
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(c5)
	aw = ck
	ax = j + 2
	goto c
M:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(E&255)+uint32(_consts[74]))))
	if !(uint32(j) < uint32(g)) {
		ci = int32(*(*int8)(unsafe.Add(a, uint32(d)+63)))
		c3 = ci + 1
		*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(c3)
		*(*uint8)(unsafe.Add(a, uint32(ci+d+76))) = uint8(ch)
		*(*int32)(unsafe.Add(a, uint32(l1))) = 15
		goto N
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ch)
	bd = j + 1
	if l == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B - 1
	au = l + 4
	av = bd
	goto O
}
func Fn27301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, bM, b, S, aA, bN, T, H, aB, o, aC, U, V, aD, W, aE int32
	var w, j, bO, bP, A, aF, aG, bQ, X, B, i, I, aH, C, c, p int32
	var Y, aI, x, bR, bS, aJ, bT, Z, aa, bU, ab, aK, ac, aL, J, aM int32
	var ad, aN, ae, K, y, bV, bW, aO, bX, bY, af, q, aP, aQ, ag, bZ int32
	var g, aR, aS, ah, aT, b0, b1, ai, aU, r, aV, s, aW, aX, aj, b2 int32
	var aY, aZ, k, L, b3, ak, b4, a0, b5, b6, a1, a2, b7, a3, a4, b8 int32
	var b9, a5, D, a6, z, a7, al, t, E, am, an, N, l, a8, ca, cb int32
	var a9, F, ba, cc, n, cd, ce, bb, cf, cg, ch, ci, cj, bc, ck, cl int32
	var cm, G, bd, be, bf, bg, ao, bh, bi, bj, bk, bl, h, ap, bm, O int32
	var cn, co, cp, cq, bn, aq, bo, bp, cr, cs, bq, ct, cu, ar, br, bs int32
	var cv, cw, bt, cx, cy, cz, cA, bu, d, as, bv, cB, cC, bw, bx, cD int32
	var cE, cF, at, au, cG, cH, cI, cJ, by, av, bz, P, bA, bB, bC, Q int32
	var bD, f, e, aw, cK, cL, bE, bF, cM, cN, cO, ax, ay, cP, cQ, cR int32
	var cS, bG, az, bH, R, bI, bJ, bK, bL, u int32
	v = 0
	bM = m.G0
	b = bM - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	S = l0
E:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if 0 < aA {
		S = S + 1
		goto E
	}
	if aA == 0 {
		goto F
	}
	aB = Fn28022(m, l0)
	a = m.M
	if aB != 0 {
		goto G
	}
	C = v
H:
	c = Fn28044(m, C<<2+4)
	a = m.M
	if c == 0 {
		goto d
	}
	if C != 0 {
		goto I
	}
J:
	Fn28045(m, c)
	a = m.M
	u = -3
c:
	m.G0 = b + 16
	return u
d:
	u = -1
	goto c
F:
	bN = Fn28022(m, l0)
	a = m.M
	T = bN + 1
	H = Fn28044(m, T)
	a = m.M
	if H == 0 {
		goto q
	}
	if T == 0 {
		goto q
	}
	base.MemoryCopy(m, H, l0, T)
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H == 0 {
		goto d
	}
	u = v
	goto c
G:
	o = l0
	aC = v
	U = aB
K:
	V = -2
	aD = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= aD {
		goto L
	}
	W = aD & 255
	if W&224 == 192 {
		goto M
	}
	if W&240 == 224 {
		goto N
	}
	if W&248 == 240 {
		goto O
	}
	aE = 1
P:
	w = aE
h:
	if uint32(U) < uint32(w) {
		u = V
		goto c
	}
	j = 0
	switch w - 1 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto R
	default:
		i = j
	}
b:
	if i == 0 {
		u = V
		goto c
	}
	I = aC + 1
	aH = U - w
	if aH != 0 {
		o = o + w
		aC = I
		U = aH
		goto K
	}
	if I < 0 {
		u = V
		goto c
	}
	if 268435454 < uint32(I) {
		goto d
	}
	C = I
	goto H
L:
	w = 1
	goto h
M:
	w = 2
	goto h
N:
	w = 3
	goto h
O:
	aE = 4
	goto P
e:
	i = base.B2i32(uint32(B&255) < 245)
	goto b
t:
	if base.I32_extend8_s(X) < -62 {
		i = j
		goto b
	}
	B = X
	goto e
Q:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	X = bQ
	goto t
r:
	A = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch aF - 224 {
	case 0:
		goto S
	default:
	case 13:
		goto T
	case 16:
		goto U
	case 20:
		goto V
	}
	if A <= -65 {
		X = aF
		goto t
	}
	i = j
	goto b
s:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	if -65 < bP {
		i = j
		goto b
	}
	goto r
R:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	if -65 < bO {
		i = j
		goto b
	}
	goto s
V:
	if -113 < A {
		i = j
		goto b
	}
	B = 244
	goto e
U:
	if uint32((A - -64)&255) < 208 {
		i = j
		goto b
	}
	B = 240
	goto e
T:
	if -97 < A {
		i = j
		goto b
	}
	B = 237
	goto e
S:
	aG = 224
	if uint32(aG) <= uint32((A - -64)&255) {
		B = aG
		goto e
	}
	i = j
	goto b
W:
	ag = 0
	bZ = m.G0
	g = bZ - 16
	m.G0 = g
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR == ag {
		r = v
		goto u
	}
	aS = aR
	ah = c + 4
	aT = v
X:
	b0 = Fn27308(m, aS, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = b0 + aT
	if uint32(ai) <= 268435455 {
		goto Y
	}
	h = ag
i:
	m.G0 = g + 16
	if h == 0 {
		goto Z
	}
	if q <= 0 {
		goto v
	}
	ap = c
	bm = q
aa:
	O = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	if 1114112 <= uint32(O) {
		goto w
	}
	cn = Fn27996(m, b+12, 24332512, 36, 8, 18314)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	if uint32(O-983038) <= 4293984802 {
		goto w
	}
	cp = Fn27996(m, b+12, 24332800, 396, 8, 18314)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto f
	}
w:
	bn = bm - 1
	if bn != 0 {
		ap = ap + 4
		bm = bn
		goto aa
	}
	aq = c
	bo = q
ab:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	if 4294903488 < uint32(bp-65277) {
		goto ac
	}
ad:
	bq = bo - 1
	if bq != 0 {
		aq = aq + 4
		bo = bq
		goto ab
	}
v:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu != 0 {
		goto ae
	}
	bC = 1
af:
	Q = Fn28044(m, bC)
	a = m.M
	if Q == 0 {
		goto ag
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bD != 0 {
		goto ah
	}
	bK = Q
ai:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(bL)
	Fn28045(m, c)
	a = m.M
	Fn28045(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	u = bL
	goto c
I:
	p = l0
	Y = 0
aj:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	x = aI & 255
	if 0 <= aI {
		ab = x
		goto x
	}
	if x&224 == 192 {
		goto ak
	}
	if x&240 == 224 {
		goto al
	}
	if x&248 != 240 {
		ab = -1
		goto x
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aJ = 63
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	Z = 3
	aa = x<<18&1835008 | bS&aJ<<12 | bT&aJ<<6
y:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(p+Z))))
	ab = aa | bU&63
x:
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = ab
	aK = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= aK {
		goto am
	}
	ac = aK & 255
	if ac&224 == 192 {
		goto an
	}
	if ac&240 == 224 {
		goto ao
	}
	if ac&248 == 240 {
		goto ap
	}
	aL = 1
aq:
	J = aL
j:
	aM = Y + 4
	if C<<2 != aM {
		p = J + p
		Y = aM
		goto aj
	}
	ad = 0
	aN = C << 2
	*(*int32)(unsafe.Add(a, uint32(c+aN))) = ad
	ae = ad
	K = ad
ar:
	y = *(*int32)(unsafe.Add(a, uint32(ae+c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if 4294955166 < uint32(y-12289) {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if uint32(y-65280) <= 4294902188 {
		goto au
	}
	aO = 8
	bX = Fn27996(m, b+12, 24332448, aO, aO, 18314)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		q = K
		goto av
	}
	af = y
z:
	*(*int32)(unsafe.Add(a, uint32(c+K<<2))) = af
	q = K + 1
av:
	aP = ae + 4
	if aN != aP {
		ae = aP
		K = q
		goto ar
	}
	aQ = c + q<<2
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	if q != 0 {
		goto W
	}
	goto J
ak:
	Z = 1
	aa = x << 6 & 1984
	goto y
al:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	Z = 2
	aa = x<<12&61440 | bR&63<<6
	goto y
am:
	J = 1
	goto j
an:
	J = 2
	goto j
ao:
	J = 3
	goto j
ap:
	aL = 4
	goto aq
as:
	bV = Fn27996(m, b+12, 24332400, 6, 8, 18314)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		af = 32
		goto z
	}
	goto at
a:
	return 0
au:
	af = y
	goto z
u:
	aV = r<<2 + 4
	s = Fn28044(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	if s == 0 {
		h = ag
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW != 0 {
		goto aw
	}
ax:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(s+r<<2))) = aZ
	if r == aZ {
		goto ay
	}
	if r != 1 {
		goto az
	}
aA:
	z = Fn28044(m, aV)
	a = m.M
	if z == 0 {
		goto aB
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	al = 1
	if r != al {
		goto aC
	}
	bk = al
aD:
	*(*int32)(unsafe.Add(a, uint32(z+bk<<2))) = 0
	bl = z
aE:
	Fn28045(m, s)
	a = m.M
	h = bl
	goto i
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aU != 0 {
		aS = aU
		ah = ah + 4
		aT = ai
		goto X
	}
	r = ai
	goto u
aw:
	aX = aW
	aj = c + 4
aF:
	Fn27309(m, aX, 1, g+8, g+4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aY != 0 {
		aX = aY
		aj = aj + 4
		goto aF
	}
	goto ax
ay:
	h = s
	goto i
az:
	k = 1
aG:
	L = s + k<<2
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = L - 4
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b4
	a0 = Fn27996(m, g+12, 24339120, 6843, 8, 18315)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if a0 != 0 {
		goto aH
	}
	a1 = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b3
	a2 = Fn27996(m, g+12, 24339120, 6843, 8, 18315)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if a2 == 0 {
		D = k
		goto g
	}
	a3 = a1 & 255
	if a3 == 0 {
		D = k
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	if a4 == 0 {
		D = k
		goto g
	}
	if uint32(a3) <= uint32(a4) {
		D = k
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = b9
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if 1 < k {
		goto aJ
	}
	a5 = k
aK:
	D = a5
g:
	a6 = D + 1
	if a6 < r {
		k = a6
		goto aG
	}
	goto aA
aH:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	a1 = b6
	goto aI
aJ:
	a5 = k - 2
	goto aK
aB:
	bl = 0
	goto aE
aC:
	t = a7
	E = al
	am = 1
	an = -1
	N = v
aL:
	l = *(*int32)(unsafe.Add(a, uint32(s+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	a8 = Fn27996(m, g+12, 24339120, 6843, 8, 18315)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if a8 != 0 {
		goto aM
	}
	a9 = 0
aN:
	F = a9 & 255
	if F <= an {
		goto A
	}
	if 18 < uint32(t-4352) {
		goto B
	}
	if 20 < uint32(l-4449) {
		goto B
	}
	G = (l+t*21)*28 - 2639516
k:
	*(*int32)(unsafe.Add(a, uint32(z+N<<2))) = G
	bg = G
	ao = E
	bh = an
	bi = N
aO:
	bj = am + 1
	if bj != r {
		t = bg
		E = ao
		am = bj
		an = bh
		N = bi
		goto aL
	}
	bk = ao
	goto aD
A:
	*(*int32)(unsafe.Add(a, uint32(z+E<<2))) = l
	if F != 0 {
		goto aP
	}
	bd = -1
aQ:
	if F != 0 {
		goto aR
	}
	be = E
aS:
	if F != 0 {
		goto aT
	}
	bf = l
aU:
	bg = bf
	ao = E + 1
	bh = bd
	bi = be
	goto aO
aM:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	a9 = cb
	goto aN
B:
	ba = t - 44032
	if 11172 <= uint32(ba) {
		goto C
	}
	cc = base.I32_rem_u_s(ba&65535, int32(28))
	if cc != 0 {
		goto C
	}
	if !(26 < uint32(l-4520)) {
		G = t + l - 4519
		goto k
	}
C:
	n = 0
aV:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[76]))))
	if cd&191 != 2 {
		goto l
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[77]))))
	bb = ce << 2
	cf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[78])))
	if t != cf {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[79])))
	if l != cg {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	G = ch
	goto k
aW:
	cm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	G = cm
	goto k
l:
	if n == 54736 {
		goto A
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))))
	if ci&191 != 2 {
		goto D
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[83]))))
	bc = cj << 2
	ck = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[78])))
	if t != ck {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[79])))
	if l == cl {
		goto aW
	}
D:
	n = n + 16
	goto aV
aP:
	bd = F
	goto aQ
aR:
	be = N
	goto aS
aT:
	bf = t
	goto aU
Z:
	Fn28045(m, c)
	a = m.M
	goto d
ag:
	Fn28045(m, c)
	a = m.M
	Fn28045(m, h)
	a = m.M
	goto d
f:
	Fn28045(m, c)
	a = m.M
	Fn28045(m, h)
	a = m.M
	u = -3
	goto c
aX:
	ct = *(*int32)(unsafe.Add(a, uint32(aQ-4)))
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = c
	br = q
aY:
	bs = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	if 4293853250 < uint32(bs-1114110) {
		goto aZ
	}
a0:
	bt = br - 1
	if bt != 0 {
		ar = ar + 4
		br = bt
		goto aY
	}
	cx = Fn27303(m, cu)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto f
	}
	cz = Fn27303(m, ct)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto f
	}
	goto v
ac:
	cr = Fn27996(m, b+12, 24335968, 34, 8, 18314)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto aX
	}
	goto ad
aZ:
	cv = Fn27996(m, b+12, 24336240, 360, 8, 18314)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto f
	}
	goto a0
ae:
	d = bu
	as = h + 4
	bv = 0
a1:
	if uint32(d) <= 127 {
		goto a2
	}
	if uint32(d) <= 2047 {
		goto a3
	}
	if uint32(d) <= 65535 {
		goto a4
	}
	at = 63
	au = 128
	cG = d&at | au
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(cG)
	cH = int32(uint32(d)>>6)&at | au
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(cH)
	cI = int32(uint32(d)>>12)&at | au
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(cI)
	cJ = int32(uint32(d)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cJ)
m:
	by = int32(*(*int8)(unsafe.Add(a, uint32(b+12))))
	if 0 <= by {
		goto a5
	}
	av = by & 255
	if av&224 == 192 {
		goto a6
	}
	if av&240 == 224 {
		goto a7
	}
	if av&248 == 240 {
		goto a8
	}
	bz = 1
a9:
	P = bz
n:
	bA = P + bv
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB != 0 {
		d = bB
		as = as + 4
		bv = bA
		goto a1
	}
	bC = bA + 1
	goto af
a2:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	goto m
a3:
	cB = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(cB)
	cC = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cC)
	goto m
a4:
	bw = 63
	bx = 128
	cD = d&bw | bx
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(cD)
	cE = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cE)
	cF = int32(uint32(d)>>6)&bw | bx
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(cF)
	goto m
a5:
	P = 1
	goto n
a6:
	P = 2
	goto n
a7:
	P = 3
	goto n
a8:
	bz = 4
	goto a9
ah:
	f = Q
	e = bD
	aw = h + 4
ba:
	if uint32(e) <= 127 {
		goto bb
	}
	if uint32(e) <= 2047 {
		goto bc
	}
	if uint32(e) <= 65535 {
		goto bd
	}
	ax = 63
	ay = 128
	cP = e&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(cP)
	cQ = int32(uint32(e)>>6)&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cQ)
	cR = int32(uint32(e)>>12)&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cR)
	cS = int32(uint32(e)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cS)
o:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= bG {
		goto be
	}
	az = bG & 255
	if az&224 == 192 {
		goto bf
	}
	if az&240 == 224 {
		goto bg
	}
	if az&248 == 240 {
		goto bh
	}
	bH = 1
bi:
	R = bH
p:
	bI = R + f
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bJ != 0 {
		f = bI
		e = bJ
		aw = aw + 4
		goto ba
	}
	bK = bI
	goto ai
bb:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	goto o
bc:
	cK = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cK)
	cL = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cL)
	goto o
bd:
	bE = 63
	bF = 128
	cM = e&bE | bF
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cM)
	cN = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cN)
	cO = int32(uint32(e)>>6)&bE | bF
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cO)
	goto o
be:
	R = 1
	goto p
bf:
	R = 2
	goto p
bg:
	R = 3
	goto p
bh:
	bH = 4
	goto bi
}
func Fn27859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cp = Fn28006(m, aa, g+32, 10)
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
	cc = *(*int32)(unsafe.Add(a, _consts[84]))
	if cc != 0 {
		goto aj
	}
	cd = 25711880
	*(*int32)(unsafe.Add(a, _consts[84])) = cd
	ce = cd
ak:
	aB = Fn27881(m, F+b9, ce)
	a = m.M
	aC = Fn28022(m, aB)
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
	c4 = Fn27873(m, Q)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	c6 = Fn27873(m, c5)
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
	bF = *(*int32)(unsafe.Add(a, _consts[84]))
	if bF != 0 {
		goto aF
	}
	bG = 25711880
	*(*int32)(unsafe.Add(a, _consts[84])) = bG
	bH = bG
aG:
	cU = Fn27881(m, 131114, bH)
	a = m.M
	bI = Fn27859(m, b, cU, l2)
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
	bB = *(*int32)(unsafe.Add(a, _consts[84]))
	if bB != 0 {
		goto aH
	}
	bC = 25711880
	*(*int32)(unsafe.Add(a, _consts[84])) = bC
	bD = bC
aI:
	cS = Fn27881(m, 131113, bD)
	a = m.M
	bE = Fn27859(m, b, cS, l2)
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
	bz = Fn27859(m, b, 9053134, l2)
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
	bw = Fn27859(m, b, 9079592, l2)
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
	bs = *(*int32)(unsafe.Add(a, _consts[84]))
	if bs != 0 {
		goto aN
	}
	bt = 25711880
	*(*int32)(unsafe.Add(a, _consts[84])) = bt
	bu = bt
aO:
	cL = Fn27881(m, 131115, bu)
	a = m.M
	bv = Fn27859(m, b, cL, l2)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a9 != 0 {
		goto aP
	}
	ba = 25711880
	*(*int32)(unsafe.Add(a, _consts[84])) = ba
	bb = ba
aQ:
	ag = Fn27881(m, 131110, bb)
	a = m.M
	ah = Fn28022(m, ag)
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
	cz = Fn27873(m, I)
	a = m.M
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	cB = Fn27873(m, cA)
	a = m.M
	bh = cz - cB
aU:
	if bh == 0 {
		goto aV
	}
	bi = *(*int32)(unsafe.Add(a, _consts[84]))
	if bi != 0 {
		goto aW
	}
	bj = 25711880
	*(*int32)(unsafe.Add(a, _consts[84])) = bj
	bk = bj
aX:
	am = Fn27881(m, 131111, bk)
	a = m.M
	an = Fn28022(m, am)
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
	cG = Fn27873(m, K)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cI = Fn27873(m, cH)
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
	a8 = Fn27859(m, g, 8954124, l2)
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
	aU = Fn27859(m, b, 8415648, l2)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[84]))
	if aQ != 0 {
		goto bb
	}
	aR = 25711880
	*(*int32)(unsafe.Add(a, _consts[84])) = aR
	aS = aR
bc:
	cs = Fn27881(m, 131112, aS)
	a = m.M
	aT = Fn27859(m, b, cs, l2)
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
	cx = Fn27873(m, t)
	a = m.M
	cy = Fn27873(m, ak)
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
	cE = Fn27873(m, v)
	a = m.M
	cF = Fn27873(m, aq)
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
	c2 = Fn27873(m, y)
	a = m.M
	c3 = Fn27873(m, aF)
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
